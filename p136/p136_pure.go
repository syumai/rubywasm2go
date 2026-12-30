package p136

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p126"
	"math"
	"unsafe"
)

func Fn52(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ac, ad, ae, af, ag, f, ah, ai, aj, ak, al, am, c, y, g int32
	var F, G, h, an, ao, ap, aq, ar, as, at, n, au, av, o, p, H int32
	var aw, ax, I, z, ay, az, aA, q, j, k, r, aB, J, aC, K, aD int32
	var aE, d, aF, aG, L, aH, s, e, t, aI, N, u, v, aJ, aK, O int32
	var aL, w, aM, P, x, Q, R, aN, aO, S, T, U, V, aP, W, X int32
	var Y, Z, aQ, aa, aR, aS, aT, aU, aV, aW, aX, aY, ab, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, A, B, C, D, E, a8, a9, ba, bb, bc int32
	var bd, i, be, bf, bg int32
	var bh, bi, bj, bk int64
	l = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	c = l0
	y = l2
	g = l3
	F = l
	G = l
	h = l
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	n = l
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	j = y
	k = F
	r = G
h:
	aB = m.G1
	if j != 0 {
		goto i
	}
	J = 1
j:
	if J != 0 {
		goto k
	}
	L = g
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	e = L
	t = k
n:
	aI = m.G1
	if aI == 0 {
		goto o
	}
	u = t
	v = h
p:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	w = u
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	P = c
t:
	x = P
	Q = w
	R = v
u:
	aN = m.G1
	if aN == 0 {
		goto v
	}
w:
	S = x
	T = e
	U = Q
	V = R
x:
	aP = m.G1
	if aP == 0 {
		goto y
	}
	W = S
	X = T
	Y = U
	Z = V
z:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
B:
	a7 = m.G1
	if a7 == 0 {
		goto C
	}
	m.StepsLeft = b
	return
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ah
	y = am
	g = ai
	F = aj
	G = ak
	h = al
	goto d
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = E
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = D
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 24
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
	n = at
	goto f
g:
	av = m.G0
	o = av - 16
	m.G0 = o
	p = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	H = o + 12
	if l1 != 1 {
		q = p
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	if aw == 0 {
		q = p
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = y
	*(*int32)(unsafe.Add(a, _consts[2])) = base.B2i32(l4 == 1)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ax != 0 {
		goto D
	}
	I = 25355761
E:
	*(*int32)(unsafe.Add(a, _consts[3])) = I
	z = 0
	m.StepsLeft = b - 1
	ay = Fn12357(m, 6, z, z)
	a = m.M
	b = m.StepsLeft
	if ay == z {
		q = p
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(H))) = az
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	q = aA
b:
	j = q
	k = H
	r = o
	goto h
D:
	I = g
	goto E
i:
	J = aB
	goto j
k:
	aC = m.G1
	K = 0
	if base.B2i32(aC == K)|base.B2i32(n == K) != 0 {
		goto F
	}
	d = g
G:
	aF = m.G1
	if aF == 0 {
		goto H
	}
	L = d
	goto l
F:
	m.StepsLeft = b - 1
	aD = Fn12412(m, 32)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		A = c
		B = g
		C = k
		D = h
		E = 0
		goto a
	}
	d = aD
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -9223371899415822305
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(aG)
	bh = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(d)+23)) = bk
	S = c
	T = d
	U = k
	V = h
	goto x
m:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if 2147483639 <= uint32(s) {
		W = c
		X = s
		Y = k
		Z = h
		goto z
	}
	e = s
	t = base.B2i32(10 < uint32(s))
	goto n
o:
	if t != 0 {
		N = e & 2147483640
		u = N + 8
		v = N
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(e)
	x = c
	Q = t
	R = h
	goto u
q:
	m.StepsLeft = b - 1
	aK = Fn12412(m, u)
	a = m.M
	b = m.StepsLeft
	O = 1
	aL = m.G1
	if aL == O {
		A = c
		B = e
		C = u
		D = v
		E = O
		goto a
	}
	w = aK
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v - 2147483640
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	P = w
	goto t
v:
	if e != 0 {
		goto I
	}
J:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(x+e))) = uint8(aO)
	m.StepsLeft = b - 1
	Fn12698(m, j)
	a = m.M
	b = m.StepsLeft
	goto w
I:
	base.MemoryCopy(m, x, j, e)
	goto J
y:
	m.G0 = r + 16
	m.StepsLeft = b
	return
A:
	aa = 0
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto K
	}
	ab = aa
L:
	if base.B2i32(aR == aa)|base.B2i32(ab == 0) != 0 {
		goto M
	}
N:
	a0 = m.G1
	if a0 == 0 {
		goto O
	}
P:
	a6 = m.G1
	if a6 == 1 {
		A = W
		B = X
		C = Y
		D = Z
		E = 2
		goto a
	}
	goto B
Q:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	goto P
K:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	ab = aY
	goto L
M:
	m.StepsLeft = b - 1
	Fn50(m, 25249240)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto Q
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn93(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, V, W, X, Y, Z, r, aa, ab, ac, ad, c, i, j, I, ae int32
	var af, ag, ah, ai, aj, ak, k, al, e, am, an, J, K, f, C, g int32
	var ao, s, D, E, ap, L, aq, ar, F, as, N, at, d, au, t, av int32
	var aw, ax, u, G, ay, O, az, aA, h, l, n, o, aB, aC, aD, P int32
	var Q, H, R, aE, aF, v, aG, aH, aI, p, S, aJ, aK, aL, T, U int32
	var aM, w, x, y, z, A, aN, aO, aP, aQ, aR, aS, B, aT, aU, aV int32
	q = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	c = l0
	i = q
	j = q
	I = q
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	k = q
f:
	al = m.G1
	if al != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	f = i
	C = j
	g = e
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	E = C
l:
	ap = m.G1
	L = 0
	if base.B2i32(ap == L)|base.B2i32(k == L) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	F = E
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	u = c
	G = F
r:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	h = u
	l = f
	n = G
	o = g
b:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	P = h
	Q = l
	H = n
	R = o
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	v = P
A:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
	p = v
	S = H
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = aa
	i = ad
	j = ab
	I = ac
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = A
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(B))) = w
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = x
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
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
	k = ak
	goto f
g:
	e = I
	goto h
i:
	if e != 0 {
		h = c
		l = i
		n = j
		o = e
		goto b
	}
	if c&3 != 0 {
		h = c
		l = i
		n = j
		o = e
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		h = c
		l = i
		n = j
		o = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = J & -2
	f = J
	C = K
	g = K
	goto j
k:
	s = C
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 25588688 {
		F = s
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if D != 0 {
		s = D
		goto G
	}
	E = D
	goto l
m:
	m.StepsLeft = b - 1
	Fn5081(m, g, 25588688)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		w = c
		x = f
		y = E
		z = g
		A = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = c + 20
	if f&1 == 0 {
		goto H
	}
	d = N
I:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+381)))
	if au == 1 {
		P = d
		Q = f
		H = F
		R = g
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 328
	t = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if t != 0 {
		goto J
	}
K:
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	u = ax
	G = t
	goto r
H:
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	d = at
	goto I
J:
	av = *(*int32)(unsafe.Add(a, uint32(d)+356))
	aw = *(*int32)(unsafe.Add(a, uint32(av+t<<4-12)))
	if aw == 0 {
		p = d
		S = t
		goto E
	}
	goto K
s:
	m.StepsLeft = b - 1
	Fn5041(m, u, 25256967, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	az = m.G1
	if az == O {
		w = u
		x = f
		y = G
		z = g
		A = O
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn5082(m, h, 25217170)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		w = h
		x = l
		y = n
		z = o
		A = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	v = aF
	goto A
B:
	m.StepsLeft = b - 1
	Fn5041(m, v, 25168854, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		w = v
		x = Q
		y = H
		z = R
		A = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+340))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+336))
	T = 1
	U = aL - T
	aM = *(*int32)(unsafe.Add(a, uint32(aK+U<<2)))
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = S - T
	*(*int32)(unsafe.Add(a, uint32(p)+336)) = U
	m.StepsLeft = b
	return aM
}
func Fn103(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aE, aF, aG, aH, aI, B, aJ, aK, aL, C, o, N, aM, aN, aO int32
	var aP, aQ, aR, aS, d, aT, aU, p, q, c, aV, O, D, aW, aX, aY int32
	var aZ, a0, P, a1, a2, r, Q, a3, a4, a5, a6, a7, a8, a9, R, ba int32
	var S, e, T, bb, bc, bd, U, be, bf, E, bg, V, bh, bi, bj, bk int32
	var bl, bm, bn, W, bo, bp, bq, X, br, Y, bs, bt, Z, bu, aa, ab int32
	var s, t, ac, ad, bv, bw, ae, bx, af, j, by, bz, F, bA, bB, bC int32
	var k, l, bD, ag, bE, ah, bF, bG, bH, bI, bJ, ai, bK, bL, n, aj int32
	var bM, bN, bO, bP, bQ, bR, bS, ak, bT, bU, G, bV, al, bW, bX, am int32
	var bY, bZ, b0, b1, b2, b3, b4, an, b5, b6, b7, ao, b8, u, b9, ca int32
	var v, cb, cc, cd, H, ce, ap, w, cf, cg, ch, x, ci, aq, cj, ck int32
	var I, cl, y, cm, J, cn, co, cp, cq, cr, ar, cs, ct, z, as, cu int32
	var cv, cw, cx, cy, cz, cA, at, cB, au, f, av, cC, cD, cE, aw, cF int32
	var cG, K, cH, ax, cI, cJ, cK, cL, cM, cN, cO, ay, cP, cQ, cR, az int32
	var cS, aA, aB, cT, cU, aC, aD, cV, g, h, i, cW, cX, cY, cZ, c0 int32
	var c1, L, c2, c3, c4 int32
	A = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	C = l0
	o = A
	N = A
h:
	aM = m.G1
	if aM == 2 {
		goto i
	}
	d = A
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	q = C
	c = N
l:
	aV = m.G1
	O = 0
	if base.B2i32(aV == O)|base.B2i32(d == O) != 0 {
		goto m
	}
	Y = q
n:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 127
	ab = int32(uint32(bu)>>22) & aa
	s = ab
	t = Z
	ac = base.B2i32(ab != aa)
p:
	if ac != 0 {
		goto q
	}
	ad = 1
r:
	if ad != 0 {
		goto s
	}
	j = s
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	F = t
v:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	k = j
	l = F
x:
	bD = m.G1
	if k != 0 {
		goto y
	}
	ag = 1
z:
	if ag != 0 {
		goto A
	}
	ap = k
	w = l
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	x = ap
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
	I = x
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	y = I
H:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 5) != 0 {
		goto I
	}
	aA = y
J:
	aB = aA
K:
	cT = m.G1
	if cT == 0 {
		goto L
	}
	aC = aB
M:
	aD = aC
N:
	cV = m.G1
	if cV == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = aJ
	o = aK
	N = aL
	goto h
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = i
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	m.StepsLeft = b
	return 0
i:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	d = aS
	goto j
k:
	aU = m.G0
	p = aU - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = C
	q = p + 12
	c = p
	goto l
m:
	D = 0
	aW = m.G1
	if aW == 2 {
		goto P
	}
	r = q
	Q = D
Q:
	a3 = m.G1
	if a3 == 2 {
		goto R
	}
	R = D
S:
	ba = m.G1
	if ba == 0 {
		goto T
	}
	e = Q
	T = D
U:
	bb = m.G1
	if bb == 0 {
		goto V
	}
W:
	bd = m.G1
	U = 0
	if base.B2i32(bd == U)|base.B2i32(R == U) != 0 {
		goto X
	}
	E = e
Y:
	bg = m.G1
	if bg == 0 {
		goto Z
	}
aa:
	V = E
ab:
	bh = m.G1
	if bh == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	br = m.G1
	if br == 1 {
		g = q
		h = o
		i = 0
		goto a
	}
	Y = X
	goto n
P:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	r = a1
	Q = a2
	goto Q
ad:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = e
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	X = 0
	goto b
R:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	R = a9
	goto S
T:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	e = S
	T = base.B2i32(S == 0)
	goto U
V:
	if T != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if bc&31 == 5 {
		V = e
		goto ab
	}
c:
	goto W
X:
	m.StepsLeft = b - 1
	be = Fn7627(m, e, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto ad
	}
	E = be
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	goto aa
ac:
	X = V
	goto b
o:
	s = Y
	t = o
	ac = o
	goto p
q:
	ad = bs
	goto r
s:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(d == 1) != 0 {
		goto ae
	}
	af = s
af:
	j = af
	goto t
ae:
	m.StepsLeft = b - 1
	bw = Fn4566(m, t)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bx = m.G1
	if bx == ae {
		g = s
		h = t
		i = ae
		goto a
	}
	af = bw
	goto af
u:
	bz = *(*int32)(unsafe.Add(a, _consts[11]))
	F = base.B2i32(bz == j)
	goto v
w:
	if F != 0 {
		aB = j
		goto K
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, _consts[12]))
	k = base.B2i32(bC != j)
	l = bB
	goto x
y:
	ag = bD
	goto z
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto ag
	}
	u = k
ah:
	b9 = m.G1
	if b9 == 0 {
		goto ai
	}
	v = l
aj:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(d == 3) != 0 {
		goto ak
	}
	H = u
al:
	ce = m.G1
	if ce == 0 {
		aD = H
		goto N
	}
	ap = H
	w = v
	goto B
ag:
	ah = 0
	bF = m.G1
	if bF == 2 {
		goto am
	}
	n = l
	aj = ah
an:
	bM = m.G1
	if bM == 2 {
		goto ao
	}
	ak = ah
ap:
	bT = m.G1
	if bT == 0 {
		goto aq
	}
	G = aj
ar:
	bV = m.G1
	al = 0
	if base.B2i32(bV == al)|base.B2i32(ak == al) != 0 {
		goto as
	}
	am = n
at:
	bY = m.G1
	if bY == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		g = k
		h = l
		i = 2
		goto a
	}
	u = ao
	goto ah
am:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ai)))
	bL = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	n = bK
	aj = bL
	goto an
av:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(an))) = n
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = G
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	ao = 0
	goto d
ao:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ak = bS
	goto ap
aq:
	m.StepsLeft = b - 1
	bU = Fn7584(m, n)
	a = m.M
	b = m.StepsLeft
	G = bU
	goto ar
as:
	m.StepsLeft = b - 1
	bW = Fn9515(m, G, n)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto av
	}
	am = bW
	goto at
au:
	ao = am
	goto d
ai:
	ca = *(*int32)(unsafe.Add(a, _consts[11]))
	v = ca
	goto aj
ak:
	m.StepsLeft = b - 1
	cc = Fn4598(m, u, v)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		g = u
		h = v
		i = 3
		goto a
	}
	H = cc
	goto al
C:
	cg = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	ch = *(*int32)(unsafe.Add(a, _consts[14]))
	x = ch
	goto D
E:
	aq = 1
	m.StepsLeft = b - 1
	cj = Fn10839(m, w, x, aq, c)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aq {
		g = x
		h = w
		i = 4
		goto a
	}
	I = cj
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	y = c + 12
	goto H
I:
	J = 0
	cn = m.G1
	if cn == 2 {
		goto aw
	}
	z = y
	as = J
ax:
	cu = m.G1
	if cu == 2 {
		goto ay
	}
	at = J
az:
	cB = m.G1
	if cB == 0 {
		goto aA
	}
	f = as
	av = J
aB:
	cC = m.G1
	if cC == 0 {
		goto aC
	}
aD:
	cE = m.G1
	aw = 0
	if base.B2i32(cE == aw)|base.B2i32(at == aw) != 0 {
		goto aE
	}
	K = f
aF:
	cH = m.G1
	if cH == 0 {
		goto aG
	}
aH:
	ax = K
aI:
	cI = m.G1
	if cI == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		g = y
		h = w
		i = 5
		goto a
	}
	aA = az
	goto J
aw:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 8
	cr = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ar)))
	ct = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	z = cs
	as = ct
	goto ax
aK:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = f
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	az = 0
	goto e
ay:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	at = cA
	goto az
aA:
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	f = au
	av = base.B2i32(au == 0)
	goto aB
aC:
	if av != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD&31 == 5 {
		ax = f
		goto aI
	}
f:
	goto aD
aE:
	m.StepsLeft = b - 1
	cF = Fn7627(m, f, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aK
	}
	K = cF
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	goto aH
aJ:
	az = ax
	goto e
L:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = cU
	goto M
O:
	m.G0 = c + 16
	m.StepsLeft = b
	return aD
}
func Fn120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, c, h int32
	var i, Y, t, u, k, aL, aM, aN, aO, aP, aQ, aR, l, aS, aT, n int32
	var aU, Z, aV, aa, v, aW, aX, aY, aZ, a0, o, a1, a2, a3, a4, a5 int32
	var J, K, w, ab, ac, a6, a7, a8, a9, ba, bb, bc, ad, bd, be, L int32
	var ae, bf, bg, bh, N, O, bi, af, bj, bk, ag, bl, bm, bn, bo, bp int32
	var bq, br, p, bs, bt, bu, ah, bv, f, bw, ai, bx, by, q, bz, aj int32
	var d, x, bA, bB, ak, bC, r, bD, y, al, bE, am, P, Q, R, bF int32
	var S, an, bG, z, s, A, bH, bI, bJ, T, bK, ao, ap, aq, U, ar int32
	var as, bL, at, bM, bN, bO, bP, bQ, au, bR, bS, V, av, bT, bU, bV int32
	var bW, bX, bY, bZ, aw, b0, b1, B, b2, W, X, b3, ax, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, ay, cc, cd, ce, cf, cg, C, D, E, F, G int32
	var H, I, ch, ci, cj, ck, cl, cm, g, cn, co, cp int32
	var cq, cr int64
	j = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	c = l0
	h = l1
	i = l2
	Y = j
	t = j
	u = j
	k = j
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	l = j
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	n = Y
i:
	aU = m.G1
	if n != 0 {
		goto j
	}
	Z = 1
k:
	if Z != 0 {
		goto l
	}
	am = n
	P = t
	Q = u
	R = k
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	z = h
	s = i
	A = am
o:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	T = A
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	ao = z
	ap = s
	aq = T
	U = P
	ar = Q
	as = R
s:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 3) != 0 {
		goto t
	}
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 28
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aE
	h = aK
	i = aF
	Y = aG
	t = aH
	u = aI
	k = aJ
	goto e
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = I
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 28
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
	l = aR
	goto g
h:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.B2i32(aT != 1)
	goto i
j:
	Z = aU
	goto k
l:
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(l == aa) != 0 {
		goto w
	}
	f = u
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	d = n
	x = t
z:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
	r = k
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	am = d
	P = x
	Q = f
	R = r
	goto m
w:
	v = 0
	aW = m.G1
	if aW == 2 {
		goto D
	}
	J = v
	K = 16
	w = 25588624
	ab = v
	ac = v
E:
	a6 = m.G1
	if a6 == 2 {
		goto F
	}
	ad = v
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
	N = ab
	O = ac
I:
	bi = m.G1
	af = 0
	if base.B2i32(bi == af)|base.B2i32(ad == af) != 0 {
		goto J
	}
	ag = w
K:
	bl = m.G1
	if bl == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bv = m.G1
	if bv == 1 {
		C = h
		D = i
		E = n
		F = t
		G = u
		H = k
		I = 0
		goto a
	}
	f = ah
	goto x
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	J = a1
	K = a2
	w = a3
	ab = a5
	ac = a4
	goto E
M:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
	ah = 0
	goto b
F:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ad = bc
	goto G
H:
	be = m.G0
	L = be - 16
	m.G0 = L
	m.StepsLeft = b - 1
	ae = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ae
	bf = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+328)))
	N = bh
	O = L
	goto I
J:
	m.StepsLeft = b - 1
	bj = Fn5618(m, N, J, K, w)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto M
	}
	ag = bj
	goto K
L:
	m.G0 = O + 16
	ah = ag
	goto b
y:
	ai = f + 20
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bx&1 == 0 {
		goto N
	}
	q = ai
O:
	cq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(q))) = cr
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = bz << 1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aj
	d = q
	x = aj
	goto z
N:
	by = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = by
	goto O
A:
	m.StepsLeft = b - 1
	bB = Fn5704(m, x, 4)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bC = m.G1
	if bC == ak {
		C = h
		D = i
		E = d
		F = x
		G = f
		H = k
		I = ak
		goto a
	}
	r = bB
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1073741824 <= uint32(y) {
		ao = h
		ap = i
		aq = d
		U = y
		ar = f
		as = r
		goto s
	}
	if y == 0 {
		goto c
	}
	al = y << 2
	if al == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, r, bE, al)
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.StepsLeft = b
	return d
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 0 {
		goto P
	}
	an = 128
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = bG
	s = an
	A = S
	goto o
P:
	an = S << 1
	goto Q
p:
	m.StepsLeft = b - 1
	bI = Fn5803(m, z, s, 4, A)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		C = z
		D = s
		E = A
		F = P
		G = Q
		H = R
		I = 2
		goto a
	}
	T = bI
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	m.StepsLeft = b
	return c
t:
	at = 0
	bM = m.G1
	if bM == 2 {
		goto R
	}
	V = 4
	av = at
S:
	bT = m.G1
	if bT == 2 {
		goto T
	}
	aw = at
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	W = V
	X = av
W:
	b3 = m.G1
	ax = 0
	if base.B2i32(b3 == ax)|base.B2i32(aw == ax) != 0 {
		goto X
	}
Y:
	b5 = m.G1
	if b5 == 0 {
		goto Z
	}
aa:
	cf = m.G1
	if cf == 1 {
		C = ao
		D = ap
		E = aq
		F = U
		G = ar
		H = as
		I = 3
		goto a
	}
	goto u
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	bS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	V = bR
	av = bS
	goto S
ab:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = W
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = X
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	goto aa
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aw = bZ
	goto U
V:
	b1 = m.G0
	B = b1 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U
	b2 = *(*int32)(unsafe.Add(a, _consts[10]))
	W = b2
	X = B
	goto W
X:
	m.StepsLeft = b - 1
	Fn5041(m, W, 25349861, X)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cv, cw, cx, cy, cz, R, cA, cB, cC, cD, c, al, aU, am, cE int32
	var cF, cG, cH, cI, cJ, cK, an, cL, S, cM, cN, T, aV, U, cO, V int32
	var cP, W, cQ, aW, X, cR, ao, u, aX, aY, aZ, a0, ap, a1, a2, a3 int32
	var aq, a4, a5, cS, G, ar, as, d, a6, e, cT, a7, cU, at, a8, a9 int32
	var n, ba, o, H, bb, bc, bd, be, bf, bg, bh, bi, bj, cV, bk, bl int32
	var v, w, f, au, cW, av, Y, I, x, aw, cX, Z, cY, aa, cZ, bm int32
	var ab, c0, ax, y, bn, bo, bp, bq, ay, br, bs, bt, az, bu, bv, c1 int32
	var J, aA, aB, g, bw, h, c2, bx, c3, aC, by, bz, p, bA, q, K int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, c4, bK, bL, z, A, i, aD int32
	var c5, aE, ac, ad, c6, ae, c7, af, c8, bM, ag, c9, aF, B, bN, bO int32
	var bP, bQ, aG, bR, bS, bT, aH, bU, bV, da, L, bW, t, aI, j, bX int32
	var k, db, bY, dc, aJ, bZ, b0, r, b1, s, N, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, dd, cb, cc, C, D, l, ah, de, aK, cd, ce, O int32
	var df, dg, cf, cg, dh, di, dj, dk, dl, dm, dn, ch, do, dp, dq, dr int32
	var ds, dt, du, ci, dv, dw, E, aL, dx, cj, dy, dz, dA, dB, dC, dD int32
	var dE, dF, ck, dG, dH, dI, dJ, dK, dL, dM, aM, dN, cl, dO, dP, dQ int32
	var dR, dS, dT, dU, cm, dV, dW, dX, dY, dZ, d0, d1, cn, d2, d3, F int32
	var aN, d4, co, d5, d6, d7, d8, d9, ea, eb, ec, cp, ed, ee, ef, eg int32
	var eh, cq, ei, ej, aO, aP, aQ, aR, ek, cr, ai, aS, aj, el, cs, P int32
	var em, ct, cu, en, eo, ep, eq, er, es, ak, et, eu, ev int32
	var aT int64
	_, _, _, _, _, _, _, _ = cT, cU, c2, c3, db, dc, dy, d5
	Q = 0
	cv = m.G1
	if cv == 2 {
		goto B
	}
	c = l1
	al = Q
	aU = Q
	am = Q
C:
	cE = m.G1
	if cE == 2 {
		goto D
	}
	an = Q
E:
	cL = m.G1
	if cL != 0 {
		goto F
	}
	S = base.B2i32(l0 == 0)
G:
	cM = m.G1
	if S|cM == 0 {
		goto H
	}
	dg = m.G1
	cf = 0
	if base.B2i32(dg == cf)|base.B2i32(an == cf) != 0 {
		goto I
	}
J:
	dM = m.G1
	if dM == 0 {
		goto K
	}
	aM = S
L:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(an == 1) != 0 {
		goto M
	}
N:
	ej = m.G1
	if ej == 0 {
		goto O
	}
	aO = c
	aP = al
	aQ = aM
	aR = am
q:
	ek = m.G1
	if ek != 0 {
		goto P
	}
	cr = aQ
Q:
	ai = cr
	aS = aP
	aj = aR
r:
	el = m.G1
	if el == 0 {
		goto R
	}
	P = aS
g:
	em = m.G1
	if em == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c = cA
	al = cD
	aU = cB
	am = cC
	goto C
s:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = cu
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = c
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	m.StepsLeft = b
	return 0
D:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	an = cK
	goto E
F:
	S = aU
	goto G
H:
	cN = base.B2i32(l3 == 0)
	if l3 == 0 {
		aM = cN
		goto L
	}
	T = 0
	aV = base.B2i32(c == T)
	if aV == T {
		goto T
	}
	I = aV
	x = T
U:
	if l2 != 0 {
		goto V
	}
	ad = T
W:
	if l4 < 0 {
		goto X
	}
	t = l4
Y:
	if t != 0 {
		goto Z
	}
aa:
	l = 1
a:
	ah = l
t:
	de = base.B2i32(ah == 0)
	if ah == 0 {
		aO = de
		aP = I
		aQ = ad
		aR = x
		goto q
	}
	aK = 1
	cd = t + aK
	if uint32(aK) < uint32(cd) {
		goto ab
	}
	ce = aK
ac:
	m.StepsLeft = b - 1
	O = Fn12695(m, ce)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		aO = O
		aP = I
		aQ = ad
		aR = x
		goto q
	}
	if t != 0 {
		goto ad
	}
ae:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(O+t))) = uint8(df)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	P = 1
	goto g
T:
	U = 0
	if c&3 == U {
		u = c
		goto h
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cO == 0 {
		goto af
	}
	V = c + 1
	if V&3 == 0 {
		u = V
		goto h
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cP == 0 {
		G = V
		goto i
	}
	W = c + 2
	if W&3 == 0 {
		u = W
		goto h
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cQ == 0 {
		G = W
		goto i
	}
	aW = 3
	X = c + aW
	if X&aW == 0 {
		u = X
		goto h
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cR == 0 {
		G = X
		goto i
	}
	ao = c + 4
	if ao&3 != 0 {
		G = ao
		goto i
	}
	u = ao
h:
	aX = u - 5
	aY = u - 4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 4
	a0 = aX + aZ
	ap = aY + aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	a2 = -2139062144
	if (16843008-a1|a1)&a2 == a2 {
		aX = a0
		aY = ap
		goto ag
	}
	a3 = a0
	aq = ap
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 1
	a5 = a3 + a4
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cS != 0 {
		a3 = a5
		aq = aq + a4
		goto ah
	}
	G = a5
i:
	ar = G - c
ai:
	if ar != 0 {
		goto aj
	}
ak:
	f = 1
b:
	au = f
u:
	if au == 0 {
		P = U
		goto g
	}
	m.StepsLeft = b - 1
	cW = Fn12681(m, c)
	a = m.M
	b = m.StepsLeft
	av = cW + 1
	m.StepsLeft = b - 1
	Y = Fn12694(m, av)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto v
	}
	if av == 0 {
		goto v
	}
	base.MemoryCopy(m, Y, c, av)
v:
	if Y == 0 {
		P = U
		goto g
	}
	I = U
	x = Y
	goto U
af:
	ar = 0
	goto ai
aj:
	as = c + ar
	d = c
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if a6 < 0 {
		goto am
	}
	bb = d + 1
	if uint32(bb) <= uint32(as) {
		w = bb
		goto d
	}
	au = 0
	goto u
d:
	if uint32(w) < uint32(as) {
		d = w
		goto al
	}
	goto ak
an:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bc&192 != 128 {
		f = o
		goto b
	}
	bd = ba << 6
	if n == 2 {
		v = bd
		goto n
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if be&192 != 128 {
		f = o
		goto b
	}
	bf = (bc&63 | bd) << 6
	if n == 3 {
		v = bf
		goto n
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if bg&192 != 128 {
		f = o
		goto b
	}
	bh = (be&63 | bf) << 6
	if n == 4 {
		v = bh
		goto n
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bi&192 != 128 {
		f = o
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if bj&192 != 128 {
		f = o
		goto b
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	if -65 < cV {
		f = o
		goto b
	}
	bk = 63
	bl = 6
	v = (bj&bk | (bi<<(uint(bl)%32)&4032 | (bg&bk|bh)<<12)) << (uint(bl) % 32)
n:
	if n != 2 {
		goto w
	}
	if uint32(v) <= 127 {
		goto w
	}
	w = H
	goto d
am:
	e = a6 & 255
	if e&224 != 192 {
		goto ao
	}
	n = 2
	ba = e & 31
ap:
	o = 0
	H = d + n
	if uint32(as) < uint32(H) {
		f = o
		goto b
	}
	if 2 <= uint32(n) {
		goto an
	}
	w = H
	goto d
ao:
	cT = base.B2i32(e&248 == 240)
	if e&248 == 240 {
		goto aq
	}
	a7 = 0
ar:
	cU = base.B2i32(e&240 == 224)
	if e&240 == 224 {
		goto as
	}
	at = a7
at:
	if e&240 == 224 {
		goto au
	}
	if e&248 == 240 {
		goto av
	}
	a8 = 0
aw:
	a9 = a8
ax:
	if at != 0 {
		n = at
		ba = a9
		goto ap
	}
	au = 0
	goto u
aq:
	a7 = 4
	goto ar
as:
	at = 3
	goto at
au:
	a9 = e & 15
	goto ax
av:
	a8 = e & 7
	goto aw
w:
	if n != 3 {
		goto ay
	}
	if !(uint32(v) <= 2047) {
		w = H
		goto d
	}
ay:
	if n != 4 {
		f = o
		goto b
	}
	if uint32(v) < 65536 {
		f = o
		goto b
	}
	w = H
	goto d
V:
	aw = 0
	if l2&3 == aw {
		y = l2
		goto j
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cX == 0 {
		goto az
	}
	Z = l2 + 1
	if Z&3 == 0 {
		y = Z
		goto j
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cY == 0 {
		J = Z
		goto k
	}
	aa = l2 + 2
	if aa&3 == 0 {
		y = aa
		goto j
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cZ == 0 {
		J = aa
		goto k
	}
	bm = 3
	ab = l2 + bm
	if ab&bm == 0 {
		y = ab
		goto j
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c0 == 0 {
		J = ab
		goto k
	}
	ax = l2 + 4
	if ax&3 != 0 {
		J = ax
		goto k
	}
	y = ax
j:
	bn = y - 5
	bo = y - 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 4
	bq = bn + bp
	ay = bo + bp
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	bs = -2139062144
	if (16843008-br|br)&bs == bs {
		bn = bq
		bo = ay
		goto aA
	}
	bt = bq
	az = ay
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = 1
	bv = bt + bu
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if c1 != 0 {
		bt = bv
		az = az + bu
		goto aB
	}
	J = bv
k:
	aA = J - l2
aC:
	if aA != 0 {
		goto aD
	}
aE:
	i = 1
c:
	aD = i
x:
	if aD == 0 {
		ai = aw
		aS = I
		aj = x
		goto r
	}
	m.StepsLeft = b - 1
	c5 = Fn12681(m, l2)
	a = m.M
	b = m.StepsLeft
	aE = c5 + 1
	m.StepsLeft = b - 1
	ac = Fn12694(m, aE)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto y
	}
	if aE == 0 {
		goto y
	}
	base.MemoryCopy(m, ac, l2, aE)
y:
	if ac == 0 {
		ai = aw
		aS = I
		aj = x
		goto r
	}
	ad = ac
	goto W
az:
	aA = 0
	goto aC
aD:
	aB = l2 + aA
	g = l2
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if bw < 0 {
		goto aG
	}
	bB = g + 1
	if uint32(bB) <= uint32(aB) {
		A = bB
		goto e
	}
	aD = 0
	goto x
e:
	if uint32(A) < uint32(aB) {
		g = A
		goto aF
	}
	goto aE
aH:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bC&192 != 128 {
		i = q
		goto c
	}
	bD = bA << 6
	if p == 2 {
		z = bD
		goto o
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if bE&192 != 128 {
		i = q
		goto c
	}
	bF = (bC&63 | bD) << 6
	if p == 3 {
		z = bF
		goto o
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if bG&192 != 128 {
		i = q
		goto c
	}
	bH = (bE&63 | bF) << 6
	if p == 4 {
		z = bH
		goto o
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bI&192 != 128 {
		i = q
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if bJ&192 != 128 {
		i = q
		goto c
	}
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	if -65 < c4 {
		i = q
		goto c
	}
	bK = 63
	bL = 6
	z = (bJ&bK | (bI<<(uint(bL)%32)&4032 | (bG&bK|bH)<<12)) << (uint(bL) % 32)
o:
	if p != 2 {
		goto z
	}
	if uint32(z) <= 127 {
		goto z
	}
	A = K
	goto e
aG:
	h = bw & 255
	if h&224 != 192 {
		goto aI
	}
	p = 2
	bA = h & 31
aJ:
	q = 0
	K = g + p
	if uint32(aB) < uint32(K) {
		i = q
		goto c
	}
	if 2 <= uint32(p) {
		goto aH
	}
	A = K
	goto e
aI:
	c2 = base.B2i32(h&248 == 240)
	if h&248 == 240 {
		goto aK
	}
	bx = 0
aL:
	c3 = base.B2i32(h&240 == 224)
	if h&240 == 224 {
		goto aM
	}
	aC = bx
aN:
	if h&240 == 224 {
		goto aO
	}
	if h&248 == 240 {
		goto aP
	}
	by = 0
aQ:
	bz = by
aR:
	if aC != 0 {
		p = aC
		bA = bz
		goto aJ
	}
	aD = 0
	goto x
aK:
	bx = 4
	goto aL
aM:
	aC = 3
	goto aN
aO:
	bz = h & 15
	goto aR
aP:
	by = h & 7
	goto aQ
z:
	if p != 3 {
		goto aS
	}
	if !(uint32(z) <= 2047) {
		A = K
		goto e
	}
aS:
	if p != 4 {
		i = q
		goto c
	}
	if uint32(z) < 65536 {
		i = q
		goto c
	}
	A = K
	goto e
X:
	if l3&3 == 0 {
		B = l3
		goto l
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if c6 == 0 {
		goto aT
	}
	ae = l3 + 1
	if ae&3 == 0 {
		B = ae
		goto l
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if c7 == 0 {
		L = ae
		goto m
	}
	af = l3 + 2
	if af&3 == 0 {
		B = af
		goto l
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if c8 == 0 {
		L = af
		goto m
	}
	bM = 3
	ag = l3 + bM
	if ag&bM == 0 {
		B = ag
		goto l
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if c9 == 0 {
		L = ag
		goto m
	}
	aF = l3 + 4
	if aF&3 != 0 {
		L = aF
		goto m
	}
	B = aF
l:
	bN = B - 5
	bO = B - 4
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 4
	bQ = bN + bP
	aG = bO + bP
	bR = *(*int32)(unsafe.Add(a, uint32(aG)))
	bS = -2139062144
	if (16843008-bR|bR)&bS == bS {
		bN = bQ
		bO = aG
		goto aU
	}
	bT = bQ
	aH = aG
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 1
	bV = bT + bU
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if da != 0 {
		bT = bV
		aH = aH + bU
		goto aV
	}
	L = bV
m:
	bW = L - l3
aW:
	t = bW
	goto Y
aT:
	bW = 0
	goto aW
Z:
	aI = l3 + t
	j = l3
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if bX < 0 {
		goto aY
	}
	b2 = j + 1
	if uint32(b2) <= uint32(aI) {
		D = b2
		goto f
	}
	ah = 0
	goto t
f:
	if uint32(D) < uint32(aI) {
		j = D
		goto aX
	}
	goto aa
aZ:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if b3&192 != 128 {
		l = s
		goto a
	}
	b4 = b1 << 6
	if r == 2 {
		C = b4
		goto p
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if b5&192 != 128 {
		l = s
		goto a
	}
	b6 = (b3&63 | b4) << 6
	if r == 3 {
		C = b6
		goto p
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if b7&192 != 128 {
		l = s
		goto a
	}
	b8 = (b5&63 | b6) << 6
	if r == 4 {
		C = b8
		goto p
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if b9&192 != 128 {
		l = s
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if ca&192 != 128 {
		l = s
		goto a
	}
	dd = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	if -65 < dd {
		l = s
		goto a
	}
	cb = 63
	cc = 6
	C = (ca&cb | (b9<<(uint(cc)%32)&4032 | (b7&cb|b8)<<12)) << (uint(cc) % 32)
p:
	if r != 2 {
		goto A
	}
	if uint32(C) <= 127 {
		goto A
	}
	D = N
	goto f
aY:
	k = bX & 255
	if k&224 != 192 {
		goto a0
	}
	r = 2
	b1 = k & 31
a1:
	s = 0
	N = j + r
	if uint32(aI) < uint32(N) {
		l = s
		goto a
	}
	if 2 <= uint32(r) {
		goto aZ
	}
	D = N
	goto f
a0:
	db = base.B2i32(k&248 == 240)
	if k&248 == 240 {
		goto a2
	}
	bY = 0
a3:
	dc = base.B2i32(k&240 == 224)
	if k&240 == 224 {
		goto a4
	}
	aJ = bY
a5:
	if k&240 == 224 {
		goto a6
	}
	if k&248 == 240 {
		goto a7
	}
	bZ = 0
a8:
	b0 = bZ
a9:
	if aJ != 0 {
		r = aJ
		b1 = b0
		goto a1
	}
	ah = 0
	goto t
a2:
	bY = 4
	goto a3
a4:
	aJ = 3
	goto a5
a6:
	b0 = k & 15
	goto a9
a7:
	bZ = k & 7
	goto a8
A:
	if r != 3 {
		goto ba
	}
	if !(uint32(C) <= 2047) {
		D = N
		goto f
	}
ba:
	if r != 4 {
		l = s
		goto a
	}
	if uint32(C) < 65536 {
		l = s
		goto a
	}
	D = N
	goto f
ab:
	ce = cd
	goto ac
ad:
	base.MemoryCopy(m, O, l3, t)
	goto ae
I:
	cg = 0
	dh = m.G1
	if dh == 2 {
		goto bb
	}
	ch = cg
bc:
	do = m.G1
	if do == 2 {
		goto bd
	}
	ci = cg
be:
	dv = m.G1
	if dv == 0 {
		goto bf
	}
	aL = ch
bg:
	dx = m.G1
	cj = 0
	if base.B2i32(dx == cj)|base.B2i32(ci == cj) != 0 {
		goto bh
	}
bi:
	dA = m.G1
	if dA == 0 {
		goto bj
	}
bk:
	dL = m.G1
	if dL == 1 {
		ct = S
		cu = 0
		goto s
	}
	goto J
bb:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	ch = dn
	goto bc
bl:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + ck
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aL
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + ck
	goto bk
bd:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ci = du
	goto be
bf:
	dw = m.G0
	E = dw - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 832
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 25254751
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 25298811
	*(*int32)(unsafe.Add(a, uint32(E))) = 25178575
	aL = E
	goto bg
bh:
	m.StepsLeft = b - 1
	dy = Fn12636(m, 28475152, 25402112, aL)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto bl
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn12489(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cl = 0
	dO = m.G1
	if dO == 2 {
		goto bm
	}
	cm = cl
bn:
	dV = m.G1
	if dV == 2 {
		goto bo
	}
	cn = cl
bp:
	d2 = m.G1
	if d2 == 0 {
		goto bq
	}
	aN = cm
br:
	d4 = m.G1
	co = 0
	if base.B2i32(d4 == co)|base.B2i32(cn == co) != 0 {
		goto bs
	}
bt:
	d7 = m.G1
	if d7 == 0 {
		goto bu
	}
bv:
	cq = 1
	ei = m.G1
	if ei == cq {
		ct = aM
		cu = cq
		goto s
	}
	goto N
bm:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	cm = dU
	goto bn
bw:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	cp = 4
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + cp
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aN
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + cp
	goto bv
bo:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	cn = d1
	goto bp
bq:
	d3 = m.G0
	F = d3 - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 833
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 25254751
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 25298811
	*(*int32)(unsafe.Add(a, uint32(F))) = 25257512
	aN = F
	goto br
bs:
	m.StepsLeft = b - 1
	d5 = Fn12636(m, 28475152, 25402112, aN)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto bw
	}
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn12489(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cr = aO
	goto Q
R:
	if aj != 0 {
		goto bx
	}
by:
	cs = 0
	if ai == cs {
		P = cs
		goto g
	}
	m.StepsLeft = b - 1
	Fn12698(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
bx:
	m.StepsLeft = b - 1
	Fn12698(m, aj)
	a = m.M
	b = m.StepsLeft
	goto by
S:
	m.StepsLeft = b
	return P
}
func Fn351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aV, aW, aX, aY, aZ, t, a0, a1, a2, a3, a4, f, d, al, O int32
	var P, a5, a6, a7, a8, a9, ba, bb, g, bc, D, bd, am, be, bf, an int32
	var Q, ao, bg, bh, u, E, v, bi, bj, ap, R, bk, bl, bm, bn, bo int32
	var aq, bp, bq, h, ar, br, bs, bt, bu, bv, bw, bx, S, by, as, F int32
	var at, bz, G, bA, au, bB, bC, T, bD, w, av, bE, bF, U, bG, bH int32
	var aw, bI, ax, bJ, ay, az, aA, bK, bL, bM, bN, bO, bP, aB, bQ, bR int32
	var bS, V, bT, H, bU, aC, c, e, bV, bW, W, X, aD, bX, x, Y int32
	var i, bY, bZ, aE, b0, j, b1, aF, b2, b3, b4, b5, b6, aG, b7, b8 int32
	var I, aH, b9, Z, ca, cb, cc, cd, ce, cf, cg, ch, aI, ci, cj, aa int32
	var ck, aJ, cl, cm, ab, cn, co, cp, cq, cr, cs, aK, ct, cu, cv, aL int32
	var cw, k, cx, cy, cz, cA, J, cB, cC, cD, l, y, z, A, B, cE int32
	var aM, cF, cG, cH, cI, cJ, ac, cK, cL, cM, K, ad, ae, cN, cO, cP int32
	var cQ, cR, cS, cT, af, cU, aN, cV, cW, ag, cX, aO, cY, cZ, aP, aQ int32
	var c0, c1, c2, c3, c4, c5, ah, c6, c7, c8, c9, da, ai, aR, aj, aS int32
	var ak, aT, db, L, dc, dd, de, aU, df, n, o, p, q, r, s, dg int32
	var dh, di, dj, dk, dl, C, dm, dn, do int32
	N = 0
	aV = m.G1
	if aV == 2 {
		goto i
	}
	f = l0
	d = l1
	al = l2
	O = N
	P = N
j:
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	g = N
l:
	bc = m.G1
	if bc != 0 {
		goto m
	}
	D = base.B2i32(f <= 0)
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	u = D
	E = O
	v = P
p:
	bi = m.G1
	if bi|E == 0 {
		goto q
	}
	bj = m.G1
	ap = 0
	if base.B2i32(bj == ap)|base.B2i32(g == ap) != 0 {
		goto r
	}
	H = E
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	c = f
	e = H
d:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	x = d
	Y = u
	i = v
v:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	j = Y
x:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	k = x
z:
	cx = m.G1
	if cx == 0 {
		goto A
	}
	J = c
B:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	cD = m.G1
	if cD == 0 {
		goto E
	}
	l = J
	y = k
	z = j
	A = e
	B = i
b:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	da = m.G1
	if da == 0 {
		goto H
	}
	ai = l
	aR = y
	aj = z
	aS = A
	ak = B
I:
	if uint32(ai) < 2 {
		goto J
	}
	aT = ak
K:
	db = m.G1
	if db != 0 {
		goto L
	}
	L = aT
M:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	aU = L
O:
	df = m.G1
	if df == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = a0
	d = a4
	al = a1
	O = a2
	P = a3
	goto j
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = s
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 20
	m.StepsLeft = b
	return 0
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	g = bb
	goto l
m:
	D = al
	goto n
o:
	if D != 0 {
		l = f
		y = d
		z = D
		A = O
		B = P
		goto b
	}
	am = 2
	be = *(*int32)(unsafe.Add(a, uint32(f<<(uint(am)%32)+d-4)))
	bf = m.G0
	an = 16
	Q = bf - an
	m.G0 = Q
	m.StepsLeft = b - 1
	ao = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ao
	bg = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	m.StepsLeft = b - 1
	bh = Fn10785(m, bg)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + an
	u = be
	E = bh
	v = am
	goto p
q:
	c = f
	e = 2
	goto d
r:
	R = 0
	bk = m.G1
	if bk == 2 {
		goto Q
	}
	h = u
	ar = R
R:
	br = m.G1
	if br == 2 {
		goto S
	}
	S = R
T:
	by = m.G1
	if by == 0 {
		goto U
	}
	F = ar
	at = R
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	G = F
X:
	bA = m.G1
	au = 0
	if base.B2i32(bA == au)|base.B2i32(S == au) != 0 {
		goto Y
	}
	T = h
Z:
	bD = m.G1
	if bD == 0 {
		goto aa
	}
	w = T
	av = G
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	U = av
ad:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(S == 1) != 0 {
		goto ae
	}
	ax = w
af:
	bJ = m.G1
	if bJ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bT = m.G1
	if bT == 1 {
		n = f
		o = d
		p = u
		q = E
		r = v
		s = 0
		goto a
	}
	H = V
	goto s
Q:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	h = bp
	ar = bq
	goto R
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aA
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	V = 0
	goto c
S:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	S = bx
	goto T
U:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	F = as
	at = as & 32768
	goto V
W:
	if at != 0 {
		w = h
		av = F
		goto ab
	}
	G = int32(uint32(F)>>16) & 15
	goto X
Y:
	m.StepsLeft = b - 1
	bB = Fn5961(m, h, G)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ay = h
		az = G
		aA = 0
		goto e
	}
	T = bB
	goto Z
aa:
	V = T
	goto c
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(w+28)))
	U = bF
	goto ad
ae:
	m.StepsLeft = b - 1
	bH = Fn5961(m, w, U)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bI = m.G1
	if bI == aw {
		ay = w
		az = U
		aA = aw
		goto e
	}
	ax = bH
	goto af
ag:
	V = ax
	goto c
t:
	aC = f - 1
	if aC != 0 {
		c = aC
		e = H
		goto d
	}
	l = 0
	y = d
	z = u
	A = H
	B = v
	goto b
u:
	if 2 <= uint32(c) {
		goto ah
	}
	W = v
	X = 1
ai:
	aD = base.B2i32(X != c)
	if X != c {
		l = c
		y = d
		z = aD
		A = e
		B = W
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	x = bX
	Y = aD
	i = W
	goto v
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = bW
	X = 2
	goto ai
w:
	m.StepsLeft = b - 1
	bZ = Fn475(m, x, e)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b0 = m.G1
	if b0 == aE {
		n = c
		o = x
		p = Y
		q = e
		r = i
		s = aE
		goto a
	}
	j = bZ
	goto x
y:
	aF = 0
	b2 = m.G1
	if b2 == 2 {
		goto aj
	}
	I = j
	aH = aF
ak:
	b9 = m.G1
	if b9 != 0 {
		goto al
	}
	Z = 0
am:
	ca = m.G1
	cb = m.G1
	if cb == 2 {
		goto an
	}
	aI = aF
ao:
	if base.B2i32(ca == 0)|base.B2i32(aI == 0) != 0 {
		goto ap
	}
	aa = I
aq:
	ck = m.G1
	if ck == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		n = c
		o = x
		p = j
		q = e
		r = i
		s = 2
		goto a
	}
	k = aL
	goto z
as:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = I
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = Z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	aL = 0
	goto f
aj:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	I = b7
	aH = b8
	goto ak
al:
	Z = aH
	goto am
an:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aI = ch
	goto ao
ap:
	m.StepsLeft = b - 1
	ci = Fn4566(m, I)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto as
	}
	aa = ci
	goto aq
ar:
	if aa < 0 {
		ab = Z
		goto g
	}
	aJ = aa & 16777215
	cl = *(*int32)(unsafe.Add(a, _consts[15]))
	if cl <= aJ {
		ab = 0
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aJ<<4)+uint32(_consts[16])))
	ab = cm
g:
	aL = ab
	goto f
A:
	cy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cy == 1 {
		goto at
	}
au:
	cA = *(*int32)(unsafe.Add(a, _consts[10]))
	J = cA
	goto B
at:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	if cz&1 == 0 {
		ai = c
		aR = k
		aj = j
		aS = e
		ak = i
		goto I
	}
	goto au
C:
	m.StepsLeft = b - 1
	Fn5041(m, J, 25251853, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		n = J
		o = k
		p = j
		q = e
		r = i
		s = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aM = 2
	cF = m.G1
	if cF == aM {
		goto av
	}
	K = l
	ad = 1
	ae = aM
aw:
	cN = m.G1
	if cN == 2 {
		goto ax
	}
	af = 0
ay:
	cU = m.G1
	aN = 0
	if base.B2i32(cU == aN)|base.B2i32(af == aN) != 0 {
		goto az
	}
	ag = K
aA:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(af == 1) != 0 {
		goto aB
	}
aC:
	cZ = m.G1
	if cZ == 0 {
		goto aD
	}
aE:
	c9 = m.G1
	if c9 == 1 {
		n = l
		o = y
		p = z
		q = A
		r = B
		s = 4
		goto a
	}
	goto G
av:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(ac)))
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	K = cK
	ad = cL
	ae = cM
	goto aw
h:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aQ
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	goto aE
ax:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	af = cT
	goto ay
az:
	m.StepsLeft = b - 1
	cV = Fn10805(m, K, ad, ae)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aP = K
		aQ = 0
		goto h
	}
	ag = cV
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5215(m, ag)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cY = m.G1
	if cY == aO {
		aP = ag
		aQ = aO
		goto h
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aT = 6
	goto K
L:
	L = ai
	goto M
N:
	m.StepsLeft = b - 1
	dd = Fn541(m, aj, L)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		n = L
		o = aR
		p = aj
		q = aS
		r = ak
		s = 5
		goto a
	}
	aU = dd
	goto O
P:
	m.StepsLeft = b
	return aU
}
func Fn378(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aa, ab, ac, ad, ae, i, af, ag, ah, ai, aj, c, K, L, o int32
	var p, ak, al, am, an, ao, ap, aq, j, ar, as, N, k, g, at, au int32
	var O, P, D, f, h, av, y, E, F, aw, Q, ax, ay, R, az, S int32
	var T, aA, U, d, G, aB, aC, V, aD, q, aE, aF, aG, W, X, aH int32
	var aI, aJ, aK, aL, aM, aN, Y, r, z, A, B, aO, aP, aQ, s, t int32
	var u, v, w, aR, aS, aT, aU, aV, aW, l, aX, aY, aZ int32
	var a0, e, a1, H, I, a2, Z, J, C, x float64
	n = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	c = l0
	K = n
	L = n
	e = float64(0)
	o = n
	p = n
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	j = n
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	k = K
	g = L
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	D = k
	f = o
	h = p
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	F = D
l:
	aw = m.G1
	Q = 0
	if base.B2i32(aw == Q)|base.B2i32(j == Q) != 0 {
		goto m
	}
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	R = F
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	d = c
	G = R
r:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = G
t:
	aE = m.G1
	aF = m.G1
	if aF != 0 {
		goto u
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	W = aG & 128
v:
	if W != 0 {
		goto w
	}
	X = 1
x:
	if X != 0 {
		goto y
	}
	I = e
z:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	Z = I
B:
	J = Z
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	r = d
	z = q
	C = J
	A = f
	B = h
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 4) != 0 {
		goto E
	}
F:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 28
	ae = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a0 = *(*float64)(unsafe.Add(a, uint32(i)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = af
	K = aj
	L = ag
	e = a0
	o = ah
	p = ai
	goto d
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = w
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 28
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
	j = aq
	goto f
g:
	as = m.G0
	N = as - 16
	m.G0 = N
	k = base.B2i32(c == 0)
	g = N
	goto h
i:
	if k != 0 {
		r = c
		z = k
		C = e
		A = o
		B = p
		goto b
	}
	if c&3 != 0 {
		r = c
		z = k
		C = e
		A = o
		B = p
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&31 != 12 {
		r = c
		z = k
		C = e
		A = o
		B = p
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = O & -2
	D = P
	f = P
	h = O
	goto j
k:
	y = D
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 25600644 {
		R = y
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if E != 0 {
		y = E
		goto H
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn5081(m, f, 25600644)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		s = c
		t = F
		x = e
		u = f
		v = h
		w = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	S = c + 20
	T = h & 1
	if T != 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	U = aA
J:
	d = U
	G = T
	goto r
I:
	U = S
	goto J
s:
	m.StepsLeft = b - 1
	aC = Fn479(m, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	aD = m.G1
	if aD == V {
		s = d
		t = G
		x = e
		u = f
		v = h
		w = V
		goto a
	}
	q = aC
	goto t
u:
	W = f
	goto v
w:
	X = aE
	goto x
y:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 2) != 0 {
		goto K
	}
	H = e
L:
	aJ = m.G1
	if aJ == 0 {
		J = H
		goto C
	}
	I = H
	goto z
K:
	m.StepsLeft = b - 1
	a1 = Fn483(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		s = d
		t = q
		x = e
		u = f
		v = h
		w = 2
		goto a
	}
	H = a1
	goto L
A:
	m.StepsLeft = b - 1
	a2 = Fn486(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		s = d
		t = q
		x = I
		u = f
		v = h
		w = 3
		goto a
	}
	Z = a2
	goto B
D:
	m.StepsLeft = b - 1
	Fn487(m, q, J, g+12, g+8, g+4)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + 16
	Y = 1
	m.StepsLeft = b
	return aN<<(uint(Y)%32) | Y
E:
	m.StepsLeft = b - 1
	Fn5082(m, r, 25261287)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = r
		t = z
		x = C
		u = A
		v = B
		w = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Z, aa, ab, ac, ad, n, ae, af, ag, ah, e, i, x, H, ai int32
	var aj, ak, al, am, an, ao, d, ap, aq, I, J, j, ar, as, K, o int32
	var at, L, N, au, av, c, aw, ax, p, ay, az, O, aA, q, aB, aC int32
	var aD, k, aE, P, aF, Q, aG, aH, y, aI, r, aJ, R, aK, aL, s int32
	var aM, aN, aO, z, aP, l, t, aQ, S, aR, aS, aT, aU, aV, A, aW int32
	var aX, aY, u, B, C, aZ, a0, a1, a2, a3, a4, a5, D, a6, T, a7 int32
	var a8, E, a9, U, ba, bb, V, W, bc, bd, be, bf, bg, bh, F, bi int32
	var bj, bk, bl, bm, X, Y, bn, bo, G, bp, bq, br, f, g, h, bs int32
	var bt, bu, bv, bw, bx, v, by, bz, bA int32
	w = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	e = l0
	i = l1
	x = l2
	H = w
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	d = w
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	J = w
	j = H
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	o = e
k:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(d == L) != 0 {
		goto l
	}
	c = i
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	p = o
o:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	q = p
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	k = q
s:
	aE = m.G1
	if k != 0 {
		goto t
	}
	P = 1
u:
	if P != 0 {
		goto v
	}
	r = k
w:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	s = r
y:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 4) != 0 {
		goto z
	}
	z = s
A:
	aP = m.G1
	if aP == 0 {
		goto B
	}
	l = z
	t = c
b:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
D:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	X = l
	Y = t
F:
	bn = m.G1
	if bn == 0 {
		goto G
	}
	G = X
H:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(d == 6) != 0 {
		goto I
	}
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = ae
	i = af
	x = ag
	H = ah
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = h
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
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
	d = ao
	goto g
h:
	aq = m.G0
	I = aq - 16
	m.G0 = I
	J = base.B2i32(e < 0)
	j = I
	goto i
j:
	if J != 0 {
		l = e
		t = i
		goto b
	}
	if e != 0 {
		goto L
	}
	K = 3
M:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25
	o = K
	goto k
L:
	if e != 1 {
		l = e
		t = i
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	K = as
	goto M
l:
	N = 1
	m.StepsLeft = b - 1
	au = Fn10839(m, o, 42, N, j)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == N {
		f = o
		g = i
		h = 0
		goto a
	}
	c = au
	goto m
n:
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	p = ax
	goto o
p:
	m.StepsLeft = b - 1
	az = Fn7603(m, c, p)
	a = m.M
	b = m.StepsLeft
	O = 1
	aA = m.G1
	if aA == O {
		f = p
		g = c
		h = O
		goto a
	}
	q = az
	goto q
r:
	aC = base.B2i32(q == 0)
	if q == 0 {
		X = aC
		Y = c
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, _consts[19]))
	k = aD
	goto s
t:
	P = aE
	goto u
v:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
	y = k
O:
	aI = m.G1
	if aI == 0 {
		goto P
	}
Q:
	r = y
	goto w
N:
	Q = 2
	m.StepsLeft = b - 1
	aG = Fn9951(m, 25328193, Q)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		f = k
		g = c
		h = Q
		goto a
	}
	y = aG
	goto O
P:
	*(*int32)(unsafe.Add(a, _consts[19])) = y
	goto Q
x:
	R = 0
	m.StepsLeft = b - 1
	aK = Fn10839(m, c, r, R, R)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		f = r
		g = c
		h = 3
		goto a
	}
	s = aK
	goto y
z:
	m.StepsLeft = b - 1
	aN = Fn403(m, x, s)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		f = s
		g = c
		h = 4
		goto a
	}
	z = aN
	goto A
B:
	m.G0 = j + 16
	m.StepsLeft = b
	return z
C:
	S = 0
	aR = m.G1
	if aR == 2 {
		goto R
	}
	u = l
	B = S
	C = 1
S:
	aZ = m.G1
	if aZ == 2 {
		goto T
	}
	D = S
U:
	a6 = m.G1
	T = 0
	if base.B2i32(a6 == T)|base.B2i32(D == T) != 0 {
		goto V
	}
	E = u
W:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(D == 1) != 0 {
		goto X
	}
Y:
	bb = m.G1
	if bb == 0 {
		goto Z
	}
aa:
	bl = m.G1
	if bl == 1 {
		f = l
		g = t
		h = 5
		goto a
	}
	goto D
R:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	u = aW
	B = aX
	C = aY
	goto S
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = W
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(F))) = V
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	goto aa
T:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	D = a5
	goto U
V:
	m.StepsLeft = b - 1
	a7 = Fn10805(m, u, B, C)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		V = u
		W = 0
		goto c
	}
	E = a7
	goto W
X:
	m.StepsLeft = b - 1
	Fn5215(m, E)
	a = m.M
	b = m.StepsLeft
	U = 1
	ba = m.G1
	if ba == U {
		V = E
		W = U
		goto c
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bo = *(*int32)(unsafe.Add(a, _consts[17]))
	G = bo
	goto H
I:
	m.StepsLeft = b - 1
	Fn5041(m, G, 25298112, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		f = G
		g = Y
		h = 6
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn488(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, aq, ar, as, at, au, f, av, aw, ax, ay, az, b, O, P, Q int32
	var w, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, R, S, x, h, n int32
	var aJ, y, aK, aL, z, aM, T, aN, aO, U, aP, aQ, V, i, j, d int32
	var aR, W, aS, aT, X, Y, aU, e, Z, aV, aa, ab, ac, ad, aW, aX int32
	var C, D, aY, ae, af, ag, ah, aZ, a0, E, ai, aj, ak, al, am, an int32
	var a1, A, a2, a3, a4, F, G, H, a5, a6, a7, a8, I, a9, ba, J int32
	var bb, ao, o, p, q, r, bc, bd, be, bf, bg, bh, k, bi, bj, bk int32
	var bl, s, bm, K, L, bn, t, bo, N, B, bp, ap, u, bq, v float64
	l = 0
	aq = m.G1
	if aq == 2 {
		goto c
	}
	b = l0
	O = l
	s = float64(0)
	P = l
	Q = l
	w = l
d:
	aA = m.G1
	if aA == 2 {
		goto e
	}
	g = l
f:
	aH = m.G1
	if aH == 0 {
		goto g
	}
	x = O
	h = P
	n = Q
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	y = x
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	z = y
l:
	aM = m.G1
	T = 0
	if base.B2i32(aM == T)|base.B2i32(g == T) != 0 {
		goto m
	}
	K = s
n:
	aO = m.G1
	if aO == 0 {
		J = z
		u = K
		goto b
	}
	U = z
	L = K
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	i = U
	j = n
	d = w
q:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	t = L
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	A = i
u:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	N = t
w:
	a4 = m.G1
	if a4 == 0 {
		J = A
		u = N
		goto b
	}
	F = A
	B = N
	G = j
	H = d
x:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	a7 = m.G1
	if a7 == 0 {
		goto A
	}
	I = F
B:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
	ap = B
D:
	J = I
	u = ap
b:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 28
	au = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bl = *(*float64)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = av
	O = az
	s = bl
	P = aw
	Q = ax
	w = ay
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = r
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = q
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 28
	m.StepsLeft = c
	return 0
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto f
g:
	aI = m.G0
	R = aI - 16
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	x = S
	h = R
	n = S & 128
	goto h
i:
	if n != 0 {
		F = x
		B = s
		G = n
		H = w
		goto x
	}
	y = base.B2i32(x&1 == 0)
	goto j
k:
	if y != 0 {
		U = y
		L = s
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = aL
	goto l
m:
	m.StepsLeft = c - 1
	bm = Fn483(m, b)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		o = z
		v = s
		p = n
		q = w
		r = 0
		goto a
	}
	K = bm
	goto n
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = int32(uint32(V)>>17) & 31
	j = aQ
	d = int32(uint32(V)>>22) & 15
	goto q
r:
	m.StepsLeft = c - 1
	bn = Fn483(m, b)
	a = m.M
	c = m.StepsLeft
	W = 1
	aS = m.G1
	if aS == W {
		o = i
		v = L
		p = j
		q = d
		r = W
		goto a
	}
	t = bn
	goto s
t:
	X = h + 12
	Y = h + 8
	aU = base.B2i32(d < 3)
	e = j - aU
	if base.F64_eq(t, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto F
	}
	if d < 3 {
		goto G
	}
	D = d
H:
	aY = base.I32_div_s(D*979-2919, int32(32))
	ae = e * 1461
	af = 2
	if e < 0 {
		goto I
	}
	ag = int32(uint32(ae) >> (uint(af) % 32))
J:
	if e < 0 {
		goto K
	}
	a0 = base.I32_div_u_s(e, int32(100))
	E = a0
L:
	ai = i + aY + ag - E + E>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(ai), t) != 0 {
		goto M
	}
	al = ai
	am = 1
N:
	*(*int32)(unsafe.Add(a, uint32(Y))) = am
	*(*int32)(unsafe.Add(a, uint32(X))) = al
O:
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1 | 1
	A = an
	goto u
F:
	if d < 3 {
		goto P
	}
	Z = d
Q:
	aV = base.I32_div_s(Z*979-2919, int32(32))
	aa = e * 1461
	ab = 2
	if e < 0 {
		goto R
	}
	ac = int32(uint32(aa) >> (uint(ab) % 32))
S:
	if e < 0 {
		goto T
	}
	aX = base.I32_div_u_s(e, int32(100))
	C = aX
U:
	*(*int32)(unsafe.Add(a, uint32(X))) = i + aV + ac - C + C>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	goto O
P:
	Z = d + 12
	goto Q
R:
	ac = aa >> (uint(ab) % 32)
	goto S
T:
	ad = -1
	aW = base.I32_div_u_s(e^ad, int32(100))
	C = aW ^ ad
	goto U
G:
	D = d + 12
	goto H
I:
	ag = ae >> (uint(af) % 32)
	goto J
K:
	ah = -1
	aZ = base.I32_div_u_s(e^ah, int32(100))
	E = aZ ^ ah
	goto L
M:
	aj = 0
	if d < 3 {
		goto V
	}
	ak = aj
W:
	al = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(j+ak+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(D+1), float64(30.6001)))), base.F64_convert_i32_s(i)), float64(-1524)))
	am = aj
	goto N
V:
	ak = -1
	goto W
v:
	m.StepsLeft = c - 1
	bo = Fn483(m, b)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		o = A
		v = t
		p = j
		q = d
		r = 2
		goto a
	}
	N = bo
	goto w
y:
	m.StepsLeft = c - 1
	Fn489(m, b)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		o = F
		v = B
		p = G
		q = H
		r = 3
		goto a
	}
	goto z
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = a8
	goto B
C:
	m.StepsLeft = c - 1
	bp = Fn486(m, b)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		o = I
		v = B
		p = G
		q = H
		r = 4
		goto a
	}
	ap = bp
	goto D
E:
	bq = *(*float64)(unsafe.Add(a, _consts[20]))
	m.G0 = h + 16
	if base.F64_eq(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto X
	}
	ao = base.F64_lt(base.F64_convert_i32_s(J), u)
Y:
	m.StepsLeft = c
	return ao
X:
	ao = base.F64_eq(u, bq)
	goto Y
}
func Fn496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, am, an, ao, ap, aq, f, ar, as, at, au, av, aw, I, c, V int32
	var W, l, n, ax, ay, az, aA, aB, aC, aD, o, aE, aF, p, g, d int32
	var aG, aH, X, Y, J, h, i, aI, s, K, L, aJ, Z, aK, aL, aa int32
	var aM, ab, aN, ac, t, u, aO, aP, ad, aQ, v, aR, aS, e, aT, N int32
	var aU, aV, aW, aX, aY, w, aZ, a0, a1, a2, x, O, ae, af, a3, a4 int32
	var a5, a6, a7, a8, a9, ag, ba, bb, bc, P, Q, bd, ah, be, bf, ai int32
	var bg, bh, bi, bj, bk, bl, bm, y, bn, bo, bp, aj, bq, R, br, bs int32
	var S, bt, ak, T, U, al, bu, q, bv, bw, z, bx, r, A, B, C int32
	var by, bz, bA, D, E, F, G, H, bB, bC, bD, bE, bF, bG, j, bH int32
	var bI, bJ int32
	k = 0
	am = m.G1
	if am == 2 {
		goto f
	}
	I = l0
	c = l1
	V = k
	W = k
	l = k
	n = k
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	o = k
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	g = V
	d = W
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	J = g
	h = l
	i = n
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	L = J
o:
	aJ = m.G1
	Z = 0
	if base.B2i32(aJ == Z)|base.B2i32(o == Z) != 0 {
		goto p
	}
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	aa = L
s:
	aM = m.G1
	if aM == 0 {
		goto t
	}
	t = c
	u = aa
u:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	v = u
w:
	aR = m.G1
	if aR == 0 {
		goto x
	}
	e = t
y:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	R = v
A:
	br = m.G1
	if br == 0 {
		goto B
	}
	r = e
	A = R
	B = h
	C = i
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(o == 3) != 0 {
		goto C
	}
D:
	bA = m.G1
	if bA == 0 {
		goto E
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
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	av = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = ar
	c = aw
	V = at
	W = as
	l = au
	n = av
	goto g
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = H
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = G
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 24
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
	aF = m.G0
	p = aF - 128
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 16
	g = base.B2i32(c == 0)
	d = p
	goto k
l:
	if g != 0 {
		r = c
		A = g
		B = l
		C = n
		goto c
	}
	if c&3 != 0 {
		r = c
		A = g
		B = l
		C = n
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&31 != 12 {
		r = c
		A = g
		B = l
		C = n
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = X & -2
	J = Y
	h = X
	i = Y
	goto m
n:
	s = J
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 25600644 {
		aa = s
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if K != 0 {
		s = K
		goto F
	}
	L = K
	goto o
p:
	m.StepsLeft = b - 1
	Fn5081(m, i, 25600644)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		D = c
		E = L
		F = h
		G = i
		H = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ab = c + 20
	if h&1 == 0 {
		goto G
	}
	ac = ab
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25600936
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	t = d + 12
	u = d + 4
	goto u
G:
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aN
	goto H
v:
	m.StepsLeft = b - 1
	aP = Fn528(m, t, I, u)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aQ = m.G1
	if aQ == ad {
		D = t
		E = u
		F = h
		G = i
		H = ad
		goto a
	}
	v = aP
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 124
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = aS
	goto y
z:
	N = 0
	aU = m.G1
	if aU == 2 {
		goto I
	}
	x = e
	O = v
	ae = N
	af = N
J:
	a3 = m.G1
	if a3 == 2 {
		goto K
	}
	ag = N
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
	P = ae
	Q = af
N:
	bd = m.G1
	ah = 0
	if base.B2i32(bd == ah)|base.B2i32(ag == ah) != 0 {
		goto O
	}
	ai = x
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bq = m.G1
	if bq == 1 {
		D = e
		E = v
		F = h
		G = i
		H = 2
		goto a
	}
	R = aj
	goto A
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = aZ
	O = a0
	ae = a2
	af = a1
	goto J
R:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	aj = 0
	goto e
K:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ag = a9
	goto L
M:
	bb = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	bc = Fn4618(m)
	a = m.M
	b = m.StepsLeft
	P = bb
	Q = bc
	goto N
O:
	m.StepsLeft = b - 1
	be = Fn9478(m, P, x, O, Q)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto R
	}
	ai = be
	goto P
Q:
	aj = ai
	goto e
B:
	if d+16 != e {
		goto S
	}
T:
	m.G0 = d + 128
	m.StepsLeft = b
	return R
S:
	bs = m.G0
	S = bs - 16
	m.G0 = S
	if e == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	if bt != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn12697(m, e)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = S + 16
	goto T
U:
	ak = *(*int32)(unsafe.Add(a, _consts[23]))
	if ak == 0 {
		goto V
	}
	q = ak
W:
	if q == 0 {
		z = q
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[24]))
	if bv != 0 {
		z = q
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn5705(m, bw, e)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	bx = Fn5587(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, bx, e)
	a = m.M
	b = m.StepsLeft
	goto d
V:
	m.StepsLeft = b - 1
	T = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	U = 0
	if T == U {
		z = U
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if al == 0 {
		z = U
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(al+12)))
	q = bu
	goto W
C:
	m.StepsLeft = b - 1
	Fn5082(m, r, 25261287)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		D = r
		E = A
		F = B
		G = C
		H = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, cr, cs, ct, cu, cv, V, cw, cx, cy, cz, u, W, aU, X, cA int32
	var cB, cC, cD, cE, cF, cG, e, cH, bq, aV, cI, cJ, cK, cL, cM, Y int32
	var cN, cO, cP, cQ, f, c, br, bs, cR, cS, cT, cU, cV, cW, cX, aW int32
	var cY, bt, v, o, cZ, c0, aX, aY, w, c1, bu, bv, aZ, bw, c2, a0 int32
	var c3, a1, a2, c4, c5, Z, aa, a3, ab, c6, bx, c7, c8, by, x, y int32
	var p, z, c9, bz, bA, bB, bC, da, db, a4, dc, bD, dd, de, bE, bF int32
	var bG, bH, bI, df, dg, dh, di, dj, dk, ac, dl, dm, dn, bJ, do, h int32
	var dp, bK, a5, dq, dr, ds, dt, du, ad, dv, dw, dx, dy, g, d, bL int32
	var bM, dz, dA, dB, dC, dD, dE, dF, a6, dG, bN, A, q, dH, dI, a7 int32
	var a8, B, dJ, bO, bP, a9, bQ, dK, ba, dL, bb, bc, dM, dN, ae, af int32
	var bd, ag, dO, bR, dP, dQ, bS, C, D, r, E, dR, bT, bU, bV, bW int32
	var dS, dT, be, dU, bX, dV, dW, bY, bZ, b0, b1, b2, dX, dY, dZ, d0 int32
	var d1, d2, ah, d3, d4, d5, b3, b4, d6, i, d7, ai, d8, d9, L, ea int32
	var b5, eb, ec, ed, bf, ee, bg, ef, eg, N, eh, O, ei, ej, ek, el int32
	var em, F, en, eo, ep, eq, er, es, bh, G, aj, b6, ak, al, et, eu int32
	var ev, ew, ex, ey, ez, P, eA, eB, am, an, s, eC, b7, eD, eE, b8 int32
	var eF, eG, ao, eH, b9, eI, eJ, bi, ca, eK, eL, cb, cc, eM, ap, aq int32
	var ar, eN, eO, eP, Q, eQ, bj, eR, eS, as, eT, eU, eV, at, eW, cd int32
	var au, av, aw, ax, ay, eX, eY, eZ, e0, e1, e2, H, e3, e4, e5, ce int32
	var e6, az, e7, e8, e9, cf, cg, aA, fa, fb, R, fc, ch, fd, fe, ff int32
	var bk, fg, bl, fh, fi, aB, fj, S, fk, fl, fm, fn, fo, I, fp, fq int32
	var fr, fs, ft, fu, bm, J, aC, ci, aD, aE, fv, fw, fx, fy, fz, fA int32
	var fB, T, fC, fD, aF, aG, t, fE, cj, fF, fG, ck, fH, fI, aH, fJ int32
	var cl, fK, fL, bn, cm, fM, fN, cn, co, fO, aI, aJ, aK, fP, fQ, fR int32
	var U, fS, bo, fT, fU, aL, fV, fW, fX, aM, fY, cp, aN, aO, aP, aQ int32
	var aR, fZ, f0, f1, f2, f3, f4, K, f5, f6, f7, cq, f8, bp, f9, ga int32
	var gb, gc, j, k, l, n, gd, ge, gf, gg, gh, gi, aS, gj, gk, gl int32
	_ = ga
	aT = 0
	cr = m.G1
	if cr == 2 {
		goto n
	}
	u = l0
	W = l1
	aU = aT
	X = aT
o:
	cA = m.G1
	if cA == 2 {
		goto p
	}
	e = aT
q:
	cH = m.G1
	bq = 0
	if base.B2i32(cH == bq)|base.B2i32(e == bq) != 0 {
		goto r
	}
	h = aU
s:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	i = X
u:
	d7 = m.G1
	if d7 != 0 {
		goto v
	}
	ai = base.B2i32(h == 2)
w:
	d8 = m.G1
	if d8 == 0 {
		goto x
	}
	L = ai
y:
	ea = m.G1
	if L != 0 {
		goto z
	}
	b5 = 1
A:
	if b5 != 0 {
		goto B
	}
	bg = L
C:
	ef = m.G1
	if ef == 0 {
		goto D
	}
	N = bg
E:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	az = h
G:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	cf = N
I:
	cg = cf
	aA = az
J:
	fa = m.G1
	if fa == 0 {
		goto K
	}
	R = cg
L:
	fc = m.G1
	if R != 0 {
		goto M
	}
	ch = 1
N:
	if ch != 0 {
		goto O
	}
	bl = R
P:
	fh = m.G1
	if fh == 0 {
		goto Q
	}
	aB = bl
R:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	bp = aA
T:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
V:
	gc = m.G1
	if gc == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	cx = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(V)+4))
	u = cw
	W = cz
	aU = cx
	X = cy
	goto o
a:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = n
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = j
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = l
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 16
	m.StepsLeft = b
	return 0
p:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	e = cG
	goto q
r:
	aV = 0
	cI = m.G1
	if cI == 2 {
		goto X
	}
	f = 1
	c = u
	br = aV
	bs = aV
Y:
	cR = m.G1
	if cR == 2 {
		goto Z
	}
	aW = aV
aa:
	cY = m.G1
	if cY == 0 {
		goto ab
	}
	v = br
	o = bs
ac:
	cZ = m.G1
	if cZ == 0 {
		goto ad
	}
	Z = f
	aa = c
	a3 = v
	ab = o
ae:
	c6 = m.G1
	bx = 0
	if base.B2i32(c6 == bx)|base.B2i32(aW == bx) != 0 {
		goto af
	}
	by = a3
ag:
	x = Z
	y = aa
	p = by
	z = ab
b:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	bz = x
	bA = y
	bB = p
	bC = z
ai:
	da = m.G1
	if da == 0 {
		goto aj
	}
	a4 = bz
ak:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(aW == 1) != 0 {
		goto al
	}
am:
	de = m.G1
	if de == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	do = m.G1
	if do == 1 {
		j = u
		k = aU
		l = X
		n = 0
		goto a
	}
	h = bJ
	goto s
X:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	f = cN
	c = cQ
	br = cO
	bs = cP
	goto Y
g:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bI
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bE
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bH
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bJ = 0
	goto f
Z:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aW = cX
	goto aa
ab:
	bt = 2
	v = bt
	o = base.B2i32(c == bt)
	goto ac
ad:
	if o != 0 {
		x = f
		y = c
		p = v
		z = o
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if c0 == 0 {
		bz = f
		bA = c
		bB = v
		bC = o
		goto ai
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aX <= f {
		x = f
		y = c
		p = v
		z = o
		goto b
	}
	if f < 0 {
		goto ao
	}
	w = f
ap:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c1&32 == 0 {
		goto aq
	}
	bw = 2
	c2 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c2+w<<(uint(bw)%32))))
	if a0 == -1 {
		x = w
		y = c
		p = bw
		z = a0
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	a1 = a0
	a2 = c3
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a2+w<<2)))
	Z = c5 - a1
	aa = c4
	a3 = a2
	ab = a1
	goto ae
ao:
	aY = f + aX
	if aY <= 0 {
		x = aY
		y = c
		p = v
		z = o
		goto b
	}
	w = aY
	goto ap
aq:
	bu = 2
	bv = c + 36
	aZ = *(*int32)(unsafe.Add(a, uint32(bv+w<<(uint(bu)%32))))
	if aZ == -1 {
		x = w
		y = c
		p = bu
		z = aZ
		goto b
	}
	a1 = aZ
	a2 = bv + aX<<2
	goto ar
af:
	m.StepsLeft = b - 1
	c7 = Fn9595(m, aa, ab, Z)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		bE = Z
		bF = aa
		bG = a3
		bH = ab
		bI = 0
		goto g
	}
	by = c7
	goto ag
ah:
	bJ = p
	goto f
aj:
	db = *(*int32)(unsafe.Add(a, _consts[17]))
	a4 = db
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5041(m, a4, 25300002, 0)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dd = m.G1
	if dd == bD {
		bE = a4
		bF = bA
		bG = bB
		bH = bC
		bI = bD
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bK = 2
	a5 = 0
	dq = m.G1
	if dq == bK {
		goto as
	}
	g = bK
	d = u
	bL = a5
	bM = a5
at:
	dz = m.G1
	if dz == 2 {
		goto au
	}
	a6 = a5
av:
	dG = m.G1
	if dG == 0 {
		goto aw
	}
	A = bL
	q = bM
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	ae = g
	af = d
	bd = A
	ag = q
az:
	dO = m.G1
	bR = 0
	if base.B2i32(dO == bR)|base.B2i32(a6 == bR) != 0 {
		goto aA
	}
	bS = bd
aB:
	C = ae
	D = af
	r = bS
	E = ag
c:
	dR = m.G1
	if dR == 0 {
		goto aC
	}
	bT = C
	bU = D
	bV = r
	bW = E
aD:
	dS = m.G1
	if dS == 0 {
		goto aE
	}
	be = bT
aF:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(a6 == 1) != 0 {
		goto aG
	}
aH:
	dW = m.G1
	if dW == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b4 = 1
	d6 = m.G1
	if d6 == b4 {
		j = u
		k = h
		l = X
		n = b4
		goto a
	}
	i = b3
	goto u
as:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(ad)))
	dw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g = dv
	d = dy
	bL = dw
	bM = dx
	goto at
i:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = b2
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = b1
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	b3 = 0
	goto h
au:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a6 = dF
	goto av
aw:
	bN = 2
	A = bN
	q = base.B2i32(d == bN)
	goto ax
ay:
	if q != 0 {
		C = g
		D = d
		r = A
		E = q
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if dI == 0 {
		bT = g
		bU = d
		bV = A
		bW = q
		goto aD
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if a7 <= g {
		C = g
		D = d
		r = A
		E = q
		goto c
	}
	if g < 0 {
		goto aJ
	}
	B = g
aK:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dJ&32 == 0 {
		goto aL
	}
	bQ = 2
	dK = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ba = *(*int32)(unsafe.Add(a, uint32(dK+B<<(uint(bQ)%32))))
	if ba == -1 {
		C = B
		D = d
		r = bQ
		E = ba
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bb = ba
	bc = dL
aM:
	dM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dN = *(*int32)(unsafe.Add(a, uint32(bc+B<<2)))
	ae = dN - bb
	af = dM
	bd = bc
	ag = bb
	goto az
aJ:
	a8 = g + a7
	if a8 <= 0 {
		C = a8
		D = d
		r = A
		E = q
		goto c
	}
	B = a8
	goto aK
aL:
	bO = 2
	bP = d + 36
	a9 = *(*int32)(unsafe.Add(a, uint32(bP+B<<(uint(bO)%32))))
	if a9 == -1 {
		C = B
		D = d
		r = bO
		E = a9
		goto c
	}
	bb = a9
	bc = bP + a7<<2
	goto aM
aA:
	m.StepsLeft = b - 1
	dP = Fn9595(m, af, ag, ae)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bY = ae
		bZ = af
		b0 = bd
		b1 = ag
		b2 = 0
		goto i
	}
	bS = dP
	goto aB
aC:
	b3 = r
	goto h
aE:
	dT = *(*int32)(unsafe.Add(a, _consts[17]))
	be = dT
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5041(m, be, 25300002, 0)
	a = m.M
	b = m.StepsLeft
	bX = 1
	dV = m.G1
	if dV == bX {
		bY = be
		bZ = bU
		b0 = bV
		b1 = bW
		b2 = bX
		goto i
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ai = u
	goto w
x:
	if ai != 0 {
		cg = ai
		aA = h
		goto J
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[25]))
	L = d9
	goto y
z:
	b5 = ea
	goto A
B:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 2) != 0 {
		goto aN
	}
	bf = L
aO:
	ee = m.G1
	if ee == 0 {
		goto aP
	}
aQ:
	bg = bf
	goto C
aN:
	m.StepsLeft = b - 1
	ec = Fn9951(m, 25227723, 3)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = L
		k = h
		l = i
		n = 2
		goto a
	}
	bf = ec
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[25])) = bf
	goto aQ
D:
	m.StepsLeft = b - 1
	eg = Fn9959(m, bg)
	a = m.M
	b = m.StepsLeft
	N = eg
	goto E
F:
	O = 0
	ei = m.G1
	if ei == 2 {
		goto aR
	}
	bh = h
	G = 10
	aj = O
	b6 = O
	ak = O
	al = O
aS:
	et = m.G1
	if et == 2 {
		goto aT
	}
	P = O
aU:
	eA = m.G1
	if eA == 0 {
		goto aV
	}
	an = bh
	s = b6
aW:
	eC = m.G1
	b7 = 0
	if base.B2i32(eC == b7)|base.B2i32(P == b7) != 0 {
		goto aX
	}
	b8 = an
aY:
	eF = m.G1
	if eF == 0 {
		goto aZ
	}
	ao = b8
a0:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(P == 1) != 0 {
		goto a1
	}
a2:
	eJ = m.G1
	if eJ == 0 {
		goto a3
	}
	ap = ao
	aq = ak
	ar = al
a4:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(P == 2) != 0 {
		goto a5
	}
	Q = ap
a6:
	eQ = m.G1
	if eQ != 0 {
		goto a7
	}
	bj = base.B2i32(aj == 0)
a8:
	eR = m.G1
	if eR == 0 {
		goto a9
	}
	as = Q
ba:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(P == 3) != 0 {
		goto bb
	}
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	at = as
j:
	eW = m.G1
	if eW == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e6 = m.G1
	if e6 == 1 {
		j = N
		k = h
		l = i
		n = 3
		goto a
	}
	az = ce
	goto G
aR:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 24
	em = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(F)))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	er = *(*int32)(unsafe.Add(a, uint32(F)+20))
	es = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bh = en
	G = es
	aj = eo
	b6 = ep
	ak = eq
	al = er
	goto aS
d:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ay
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ax
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 24
	ce = 0
	goto k
aT:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	P = ez
	goto aU
aV:
	eB = m.G0
	am = eB - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bh
	an = am + 12
	s = am
	goto aW
aX:
	m.StepsLeft = b - 1
	eD = Fn9573(m, an)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		au = an
		av = G
		aw = ak
		ax = al
		ay = 0
		goto d
	}
	b8 = eD
	goto aY
aZ:
	eG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ao = eG
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn9578(m, ao)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eI = m.G1
	if eI == b9 {
		au = ao
		av = G
		aw = ak
		ax = al
		ay = b9
		goto d
	}
	goto a2
a3:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ca = bi + 16
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	if eK&32 != 0 {
		goto bf
	}
	cb = ca
bg:
	if aj != 0 {
		goto bh
	}
	cc = s + 8
bi:
	eM = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	ap = eM
	aq = cb
	ar = cc
	goto a4
bf:
	eL = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = eL
	goto bg
bh:
	cc = 0
	goto bi
a5:
	m.StepsLeft = b - 1
	eO = Fn4213(m, aq, ap, ar, 0, G, 7)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		au = ap
		av = G
		aw = aq
		ax = ar
		ay = 2
		goto d
	}
	Q = eO
	goto a6
a7:
	bj = G
	goto a8
a9:
	if bj != 0 {
		at = Q
		goto j
	}
	if Q != 2 {
		at = Q
		goto j
	}
	eS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	as = eS
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4220(m, as)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		au = as
		av = bj
		aw = aq
		ax = ar
		ay = 3
		goto d
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.G0 = s + 16
	if at == 2 {
		goto bj
	}
	cd = at
bk:
	ce = cd
	goto k
bj:
	cd = 1
	goto bk
H:
	m.StepsLeft = b - 1
	e8 = Fn5995(m, W, N, az)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		j = N
		k = az
		l = i
		n = 4
		goto a
	}
	cf = e8
	goto I
K:
	fb = *(*int32)(unsafe.Add(a, _consts[26]))
	R = fb
	goto L
M:
	ch = fc
	goto N
O:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 5) != 0 {
		goto bl
	}
	bk = R
bm:
	fg = m.G1
	if fg == 0 {
		goto bn
	}
bo:
	bl = bk
	goto P
bl:
	m.StepsLeft = b - 1
	fe = Fn9951(m, 25170189, 4)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		j = R
		k = aA
		l = i
		n = 5
		goto a
	}
	bk = fe
	goto bm
bn:
	*(*int32)(unsafe.Add(a, _consts[26])) = bk
	goto bo
Q:
	m.StepsLeft = b - 1
	fi = Fn9959(m, bl)
	a = m.M
	b = m.StepsLeft
	aB = fi
	goto R
S:
	S = 0
	fk = m.G1
	if fk == 2 {
		goto bp
	}
	bm = i
	J = 10
	aC = S
	ci = S
	aD = S
	aE = S
bq:
	fv = m.G1
	if fv == 2 {
		goto br
	}
	T = S
bs:
	fC = m.G1
	if fC == 0 {
		goto bt
	}
	aG = bm
	t = ci
bu:
	fE = m.G1
	cj = 0
	if base.B2i32(fE == cj)|base.B2i32(T == cj) != 0 {
		goto bv
	}
	ck = aG
bw:
	fH = m.G1
	if fH == 0 {
		goto bx
	}
	aH = ck
by:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(T == 1) != 0 {
		goto bz
	}
bA:
	fL = m.G1
	if fL == 0 {
		goto bB
	}
	aI = aH
	aJ = aD
	aK = aE
bC:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(T == 2) != 0 {
		goto bD
	}
	U = aI
bE:
	fS = m.G1
	if fS != 0 {
		goto bF
	}
	bo = base.B2i32(aC == 0)
bG:
	fT = m.G1
	if fT == 0 {
		goto bH
	}
	aL = U
bI:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(T == 3) != 0 {
		goto bJ
	}
bK:
	fX = m.G1
	if fX == 0 {
		goto bL
	}
	aM = aL
l:
	fY = m.G1
	if fY == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f8 = m.G1
	if f8 == 1 {
		j = aB
		k = aA
		l = i
		n = 6
		goto a
	}
	bp = cq
	goto T
bp:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 24
	fo = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	fq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(I)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bm = fp
	J = fu
	aC = fq
	ci = fr
	aD = fs
	aE = ft
	goto bq
e:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = aR
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aQ
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 24
	cq = 0
	goto m
br:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	T = fB
	goto bs
bt:
	fD = m.G0
	aF = fD - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bm
	aG = aF + 12
	t = aF
	goto bu
bv:
	m.StepsLeft = b - 1
	fF = Fn9573(m, aG)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		aN = aG
		aO = J
		aP = aD
		aQ = aE
		aR = 0
		goto e
	}
	ck = fF
	goto bw
bx:
	fI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aH = fI
	goto by
bz:
	m.StepsLeft = b - 1
	Fn9578(m, aH)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fK = m.G1
	if fK == cl {
		aN = aH
		aO = J
		aP = aD
		aQ = aE
		aR = cl
		goto e
	}
	goto bA
bB:
	bn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cm = bn + 16
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	if fM&32 != 0 {
		goto bN
	}
	cn = cm
bO:
	if aC != 0 {
		goto bP
	}
	co = t + 8
bQ:
	fO = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	aI = fO
	aJ = cn
	aK = co
	goto bC
bN:
	fN = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = fN
	goto bO
bP:
	co = 0
	goto bQ
bD:
	m.StepsLeft = b - 1
	fQ = Fn4213(m, aJ, aI, aK, 0, J, 7)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		aN = aI
		aO = J
		aP = aJ
		aQ = aK
		aR = 2
		goto e
	}
	U = fQ
	goto bE
bF:
	bo = J
	goto bG
bH:
	if bo != 0 {
		aM = U
		goto l
	}
	if U != 2 {
		aM = U
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aL = fU
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4220(m, aL)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		aN = aL
		aO = bo
		aP = aJ
		aQ = aK
		aR = 3
		goto e
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.G0 = t + 16
	if aM == 2 {
		goto bR
	}
	cp = aM
bS:
	cq = cp
	goto m
bR:
	cp = 1
	goto bS
U:
	m.StepsLeft = b - 1
	ga = Fn5995(m, W, aB, bp)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		j = aB
		k = bp
		l = i
		n = 7
		goto a
	}
	goto V
W:
	m.StepsLeft = b
	return 1
}
func Fn556(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, cp, cq, cr, cs, ct, W, cu, cv, cw, cx, t, X, Y, aS, cy int32
	var cz, cA, cB, cC, cD, cE, e, cF, bp, aT, cG, cH, cI, cJ, cK, Z int32
	var cL, cM, cN, cO, f, c, bq, br, cP, cQ, cR, cS, cT, cU, cV, aU int32
	var cW, bs, u, n, cX, cY, aV, aW, v, cZ, bt, bu, aX, bv, c0, aY int32
	var c1, aZ, a0, c2, c3, aa, ab, a1, ac, c4, bw, c5, c6, bx, w, x int32
	var o, y, c7, by, bz, bA, bB, c8, c9, a2, da, bC, db, dc, bD, bE int32
	var bF, bG, bH, dd, de, df, dg, dh, di, ad, dj, dk, dl, bI, dm, z int32
	var dn, bJ, a3, do, dp, dq, dr, ds, ae, dt, du, dv, dw, g, d, bK int32
	var bL, dx, dy, dz, dA, dB, dC, dD, a4, dE, bM, A, p, dF, dG, a5 int32
	var a6, B, dH, bN, bO, a7, bP, dI, a8, dJ, a9, ba, dK, dL, af, ag int32
	var bb, ah, dM, bQ, dN, dO, bR, C, D, q, E, dP, bS, bT, bU, bV int32
	var dQ, dR, bc, dS, bW, dT, dU, bX, bY, bZ, b0, b1, dV, dW, dX, dY int32
	var dZ, d0, ai, d1, d2, d3, b2, b3, d4, h, d5, d6, N, d7, b4, d8 int32
	var d9, ea, bd, eb, be, ec, ed, O, ee, P, ef, eg, eh, ei, ej, F int32
	var ek, el, em, en, eo, ep, bf, G, aj, b5, ak, al, eq, er, es, et int32
	var eu, ev, ew, Q, ex, ey, am, an, r, ez, b6, eA, eB, b7, eC, eD int32
	var ao, eE, b8, eF, eG, bg, b9, eH, eI, ca, cb, eJ, ap, aq, ar, eK int32
	var eL, eM, R, eN, bh, eO, eP, as, eQ, eR, eS, at, eT, cc, au, av int32
	var aw, ax, ay, eU, eV, eW, eX, eY, eZ, H, e0, e1, e2, cd, e3, I int32
	var e4, e5, e6, ce, e7, bi, e8, e9, S, fa, cf, fb, fc, fd, bj, fe int32
	var bk, ff, fg, az, fh, T, fi, fj, fk, fl, fm, J, fn, fo, fp, fq int32
	var fr, fs, bl, K, aA, cg, aB, aC, ft, fu, fv, fw, fx, fy, fz, U int32
	var fA, fB, aD, aE, s, fC, ch, fD, fE, ci, fF, fG, aF, fH, cj, fI int32
	var fJ, bm, ck, fK, fL, cl, cm, fM, aG, aH, aI, fN, fO, fP, V, fQ int32
	var bn, fR, fS, aJ, fT, fU, fV, aK, fW, cn, aL, aM, aN, aO, aP, fX int32
	var fY, fZ, f0, f1, f2, L, f3, f4, f5, co, f6, bo, f7, f8, f9, ga int32
	var i, j, k, l, gb, gc, gd, ge, gf, gg, aQ, gh, gi, gj int32
	_ = f8
	aR = 0
	cp = m.G1
	if cp == 2 {
		goto o
	}
	t = l0
	X = l1
	Y = aR
	aS = aR
p:
	cy = m.G1
	if cy == 2 {
		goto q
	}
	e = aR
r:
	cF = m.G1
	bp = 0
	if base.B2i32(cF == bp)|base.B2i32(e == bp) != 0 {
		goto s
	}
	z = aS
t:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	h = t
v:
	d5 = m.G1
	if d5 == 0 {
		goto w
	}
	N = Y
x:
	d7 = m.G1
	if N != 0 {
		goto y
	}
	b4 = 1
z:
	if b4 != 0 {
		goto A
	}
	be = N
B:
	ec = m.G1
	if ec == 0 {
		goto C
	}
	O = be
D:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	I = z
F:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	ce = O
H:
	e7 = m.G1
	if e7 != 0 {
		goto I
	}
	bi = base.B2i32(h == 2)
J:
	e8 = m.G1
	if e8 == 0 {
		goto K
	}
	S = bi
L:
	fa = m.G1
	if S != 0 {
		goto M
	}
	cf = 1
N:
	if cf != 0 {
		goto O
	}
	bk = S
P:
	ff = m.G1
	if ff == 0 {
		goto Q
	}
	az = bk
R:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	bo = h
T:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
f:
	ga = m.G1
	if ga == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	cv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	t = cu
	X = cx
	Y = cv
	aS = cw
	goto p
a:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = l
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = k
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 16
	m.StepsLeft = b
	return 0
q:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	e = cE
	goto r
s:
	aT = 0
	cG = m.G1
	if cG == 2 {
		goto W
	}
	f = 1
	c = t
	bq = aT
	br = aT
X:
	cP = m.G1
	if cP == 2 {
		goto Y
	}
	aU = aT
Z:
	cW = m.G1
	if cW == 0 {
		goto aa
	}
	u = bq
	n = br
ab:
	cX = m.G1
	if cX == 0 {
		goto ac
	}
	aa = f
	ab = c
	a1 = u
	ac = n
ad:
	c4 = m.G1
	bw = 0
	if base.B2i32(c4 == bw)|base.B2i32(aU == bw) != 0 {
		goto ae
	}
	bx = a1
af:
	w = aa
	x = ab
	o = bx
	y = ac
b:
	c7 = m.G1
	if c7 == 0 {
		goto ag
	}
	by = w
	bz = x
	bA = o
	bB = y
ah:
	c8 = m.G1
	if c8 == 0 {
		goto ai
	}
	a2 = by
aj:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aU == 1) != 0 {
		goto ak
	}
al:
	dc = m.G1
	if dc == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		i = t
		j = Y
		k = aS
		l = 0
		goto a
	}
	z = bI
	goto t
W:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f = cL
	c = cO
	bq = cM
	br = cN
	goto X
h:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bH
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bD
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	bI = 0
	goto g
Y:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aU = cV
	goto Z
aa:
	bs = 2
	u = bs
	n = base.B2i32(c == bs)
	goto ab
ac:
	if n != 0 {
		w = f
		x = c
		o = u
		y = n
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if cY == 0 {
		by = f
		bz = c
		bA = u
		bB = n
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aV <= f {
		w = f
		x = c
		o = u
		y = n
		goto b
	}
	if f < 0 {
		goto an
	}
	v = f
ao:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cZ&32 == 0 {
		goto ap
	}
	bv = 2
	c0 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aY = *(*int32)(unsafe.Add(a, uint32(c0+v<<(uint(bv)%32))))
	if aY == -1 {
		w = v
		x = c
		o = bv
		y = aY
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aZ = aY
	a0 = c1
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(a0+v<<2)))
	aa = c3 - aZ
	ab = c2
	a1 = a0
	ac = aZ
	goto ad
an:
	aW = f + aV
	if aW <= 0 {
		w = aW
		x = c
		o = u
		y = n
		goto b
	}
	v = aW
	goto ao
ap:
	bt = 2
	bu = c + 36
	aX = *(*int32)(unsafe.Add(a, uint32(bu+v<<(uint(bt)%32))))
	if aX == -1 {
		w = v
		x = c
		o = bt
		y = aX
		goto b
	}
	aZ = aX
	a0 = bu + aV<<2
	goto aq
ae:
	m.StepsLeft = b - 1
	c5 = Fn9595(m, ab, ac, aa)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		bD = aa
		bE = ab
		bF = a1
		bG = ac
		bH = 0
		goto h
	}
	bx = c5
	goto af
ag:
	bI = o
	goto g
ai:
	c9 = *(*int32)(unsafe.Add(a, _consts[17]))
	a2 = c9
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5041(m, a2, 25300002, 0)
	a = m.M
	b = m.StepsLeft
	bC = 1
	db = m.G1
	if db == bC {
		bD = a2
		bE = bz
		bF = bA
		bG = bB
		bH = bC
		goto h
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bJ = 2
	a3 = 0
	do = m.G1
	if do == bJ {
		goto ar
	}
	g = bJ
	d = t
	bK = a3
	bL = a3
as:
	dx = m.G1
	if dx == 2 {
		goto at
	}
	a4 = a3
au:
	dE = m.G1
	if dE == 0 {
		goto av
	}
	A = bK
	p = bL
aw:
	dF = m.G1
	if dF == 0 {
		goto ax
	}
	af = g
	ag = d
	bb = A
	ah = p
ay:
	dM = m.G1
	bQ = 0
	if base.B2i32(dM == bQ)|base.B2i32(a4 == bQ) != 0 {
		goto az
	}
	bR = bb
aA:
	C = af
	D = ag
	q = bR
	E = ah
c:
	dP = m.G1
	if dP == 0 {
		goto aB
	}
	bS = C
	bT = D
	bU = q
	bV = E
aC:
	dQ = m.G1
	if dQ == 0 {
		goto aD
	}
	bc = bS
aE:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(a4 == 1) != 0 {
		goto aF
	}
aG:
	dU = m.G1
	if dU == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b3 = 1
	d4 = m.G1
	if d4 == b3 {
		i = t
		j = Y
		k = z
		l = b3
		goto a
	}
	h = b2
	goto v
ar:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	g = dt
	d = dw
	bK = du
	bL = dv
	goto as
j:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = b1
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bX
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	b2 = 0
	goto i
at:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	a4 = dD
	goto au
av:
	bM = 2
	A = bM
	p = base.B2i32(d == bM)
	goto aw
ax:
	if p != 0 {
		C = g
		D = d
		q = A
		E = p
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if dG == 0 {
		bS = g
		bT = d
		bU = A
		bV = p
		goto aC
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if a5 <= g {
		C = g
		D = d
		q = A
		E = p
		goto c
	}
	if g < 0 {
		goto aI
	}
	B = g
aJ:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dH&32 == 0 {
		goto aK
	}
	bP = 2
	dI = *(*int32)(unsafe.Add(a, uint32(d+44)))
	a8 = *(*int32)(unsafe.Add(a, uint32(dI+B<<(uint(bP)%32))))
	if a8 == -1 {
		C = B
		D = d
		q = bP
		E = a8
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d+48)))
	a9 = a8
	ba = dJ
aL:
	dK = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dL = *(*int32)(unsafe.Add(a, uint32(ba+B<<2)))
	af = dL - a9
	ag = dK
	bb = ba
	ah = a9
	goto ay
aI:
	a6 = g + a5
	if a6 <= 0 {
		C = a6
		D = d
		q = A
		E = p
		goto c
	}
	B = a6
	goto aJ
aK:
	bN = 2
	bO = d + 36
	a7 = *(*int32)(unsafe.Add(a, uint32(bO+B<<(uint(bN)%32))))
	if a7 == -1 {
		C = B
		D = d
		q = bN
		E = a7
		goto c
	}
	a9 = a7
	ba = bO + a5<<2
	goto aL
az:
	m.StepsLeft = b - 1
	dN = Fn9595(m, ag, ah, af)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		bX = af
		bY = ag
		bZ = bb
		b0 = ah
		b1 = 0
		goto j
	}
	bR = dN
	goto aA
aB:
	b2 = q
	goto i
aD:
	dR = *(*int32)(unsafe.Add(a, _consts[17]))
	bc = dR
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5041(m, bc, 25300002, 0)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dT = m.G1
	if dT == bW {
		bX = bc
		bY = bT
		bZ = bU
		b0 = bV
		b1 = bW
		goto j
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	d6 = *(*int32)(unsafe.Add(a, _consts[27]))
	N = d6
	goto x
y:
	b4 = d7
	goto z
A:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 2) != 0 {
		goto aM
	}
	bd = N
aN:
	eb = m.G1
	if eb == 0 {
		goto aO
	}
aP:
	be = bd
	goto B
aM:
	m.StepsLeft = b - 1
	d9 = Fn9951(m, 25227723, 3)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		i = h
		j = N
		k = z
		l = 2
		goto a
	}
	bd = d9
	goto aN
aO:
	*(*int32)(unsafe.Add(a, _consts[27])) = bd
	goto aP
C:
	m.StepsLeft = b - 1
	ed = Fn9959(m, be)
	a = m.M
	b = m.StepsLeft
	O = ed
	goto D
E:
	P = 0
	ef = m.G1
	if ef == 2 {
		goto aQ
	}
	bf = z
	G = 10
	aj = P
	b5 = P
	ak = P
	al = P
aR:
	eq = m.G1
	if eq == 2 {
		goto aS
	}
	Q = P
aT:
	ex = m.G1
	if ex == 0 {
		goto aU
	}
	an = bf
	r = b5
aV:
	ez = m.G1
	b6 = 0
	if base.B2i32(ez == b6)|base.B2i32(Q == b6) != 0 {
		goto aW
	}
	b7 = an
aX:
	eC = m.G1
	if eC == 0 {
		goto aY
	}
	ao = b7
aZ:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(Q == 1) != 0 {
		goto a0
	}
a1:
	eG = m.G1
	if eG == 0 {
		goto a2
	}
	ap = ao
	aq = ak
	ar = al
a3:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(Q == 2) != 0 {
		goto a4
	}
	R = ap
a5:
	eN = m.G1
	if eN != 0 {
		goto a6
	}
	bh = base.B2i32(aj == 0)
a7:
	eO = m.G1
	if eO == 0 {
		goto a8
	}
	as = R
a9:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(Q == 3) != 0 {
		goto ba
	}
bb:
	eS = m.G1
	if eS == 0 {
		goto bc
	}
	at = as
k:
	eT = m.G1
	if eT == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e3 = m.G1
	if e3 == 1 {
		i = h
		j = O
		k = z
		l = 3
		goto a
	}
	I = cd
	goto F
aQ:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 24
	ej = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	el = *(*int32)(unsafe.Add(a, uint32(F)+8))
	em = *(*int32)(unsafe.Add(a, uint32(F)+12))
	en = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bf = ek
	G = ep
	aj = el
	b5 = em
	ak = en
	al = eo
	goto aR
d:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ay
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ax
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 24
	cd = 0
	goto l
aS:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	Q = ew
	goto aT
aU:
	ey = m.G0
	am = ey - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bf
	an = am + 12
	r = am
	goto aV
aW:
	m.StepsLeft = b - 1
	eA = Fn9573(m, an)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		au = an
		av = G
		aw = ak
		ax = al
		ay = 0
		goto d
	}
	b7 = eA
	goto aX
aY:
	eD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = eD
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn9578(m, ao)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eF = m.G1
	if eF == b8 {
		au = ao
		av = G
		aw = ak
		ax = al
		ay = b8
		goto d
	}
	goto a1
a2:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b9 = bg + 16
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1)))
	if eH&32 != 0 {
		goto be
	}
	ca = b9
bf:
	if aj != 0 {
		goto bg
	}
	cb = r + 8
bh:
	eJ = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	ap = eJ
	aq = ca
	ar = cb
	goto a3
be:
	eI = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = eI
	goto bf
bg:
	cb = 0
	goto bh
a4:
	m.StepsLeft = b - 1
	eL = Fn4213(m, aq, ap, ar, 0, G, 7)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		au = ap
		av = G
		aw = aq
		ax = ar
		ay = 2
		goto d
	}
	R = eL
	goto a5
a6:
	bh = G
	goto a7
a8:
	if bh != 0 {
		at = R
		goto k
	}
	if R != 2 {
		at = R
		goto k
	}
	eP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	as = eP
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn4220(m, as)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		au = as
		av = bh
		aw = aq
		ax = ar
		ay = 3
		goto d
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.G0 = r + 16
	if at == 2 {
		goto bi
	}
	cc = at
bj:
	cd = cc
	goto l
bi:
	cc = 1
	goto bj
G:
	m.StepsLeft = b - 1
	e5 = Fn5995(m, X, O, I)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		i = h
		j = O
		k = I
		l = 4
		goto a
	}
	ce = e5
	goto H
I:
	bi = ce
	goto J
K:
	if bi != 0 {
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[28]))
	S = e9
	goto L
M:
	cf = fa
	goto N
O:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 5) != 0 {
		goto bk
	}
	bj = S
bl:
	fe = m.G1
	if fe == 0 {
		goto bm
	}
bn:
	bk = bj
	goto P
bk:
	m.StepsLeft = b - 1
	fc = Fn9951(m, 25170189, 4)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = h
		j = S
		k = I
		l = 5
		goto a
	}
	bj = fc
	goto bl
bm:
	*(*int32)(unsafe.Add(a, _consts[28])) = bj
	goto bn
Q:
	m.StepsLeft = b - 1
	fg = Fn9959(m, bk)
	a = m.M
	b = m.StepsLeft
	az = fg
	goto R
S:
	T = 0
	fi = m.G1
	if fi == 2 {
		goto bo
	}
	bl = h
	K = 10
	aA = T
	cg = T
	aB = T
	aC = T
bp:
	ft = m.G1
	if ft == 2 {
		goto bq
	}
	U = T
br:
	fA = m.G1
	if fA == 0 {
		goto bs
	}
	aE = bl
	s = cg
bt:
	fC = m.G1
	ch = 0
	if base.B2i32(fC == ch)|base.B2i32(U == ch) != 0 {
		goto bu
	}
	ci = aE
bv:
	fF = m.G1
	if fF == 0 {
		goto bw
	}
	aF = ci
bx:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(U == 1) != 0 {
		goto by
	}
bz:
	fJ = m.G1
	if fJ == 0 {
		goto bA
	}
	aG = aF
	aH = aB
	aI = aC
bB:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(U == 2) != 0 {
		goto bC
	}
	V = aG
bD:
	fQ = m.G1
	if fQ != 0 {
		goto bE
	}
	bn = base.B2i32(aA == 0)
bF:
	fR = m.G1
	if fR == 0 {
		goto bG
	}
	aJ = V
bH:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(U == 3) != 0 {
		goto bI
	}
bJ:
	fV = m.G1
	if fV == 0 {
		goto bK
	}
	aK = aJ
m:
	fW = m.G1
	if fW == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f6 = m.G1
	if f6 == 1 {
		i = h
		j = az
		k = I
		l = 6
		goto a
	}
	bo = co
	goto T
bo:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 24
	fm = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(J)))
	fo = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(J)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bl = fn
	K = fs
	aA = fo
	cg = fp
	aB = fq
	aC = fr
	goto bp
e:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = aP
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aO
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 24
	co = 0
	goto n
bq:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	U = fz
	goto br
bs:
	fB = m.G0
	aD = fB - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bl
	aE = aD + 12
	s = aD
	goto bt
bu:
	m.StepsLeft = b - 1
	fD = Fn9573(m, aE)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		aL = aE
		aM = K
		aN = aB
		aO = aC
		aP = 0
		goto e
	}
	ci = fD
	goto bv
bw:
	fG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aF = fG
	goto bx
by:
	m.StepsLeft = b - 1
	Fn9578(m, aF)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fI = m.G1
	if fI == cj {
		aL = aF
		aM = K
		aN = aB
		aO = aC
		aP = cj
		goto e
	}
	goto bz
bA:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ck = bm + 16
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	if fK&32 != 0 {
		goto bM
	}
	cl = ck
bN:
	if aA != 0 {
		goto bO
	}
	cm = s + 8
bP:
	fM = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	aG = fM
	aH = cl
	aI = cm
	goto bB
bM:
	fL = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = fL
	goto bN
bO:
	cm = 0
	goto bP
bC:
	m.StepsLeft = b - 1
	fO = Fn4213(m, aH, aG, aI, 0, K, 7)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		aL = aG
		aM = K
		aN = aH
		aO = aI
		aP = 2
		goto e
	}
	V = fO
	goto bD
bE:
	bn = K
	goto bF
bG:
	if bn != 0 {
		aK = V
		goto m
	}
	if V != 2 {
		aK = V
		goto m
	}
	fS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aJ = fS
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4220(m, aJ)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		aL = aJ
		aM = bn
		aN = aH
		aO = aI
		aP = 3
		goto e
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	m.G0 = s + 16
	if aK == 2 {
		goto bQ
	}
	cn = aK
bR:
	co = cn
	goto n
bQ:
	cn = 1
	goto bR
U:
	m.StepsLeft = b - 1
	f8 = Fn5995(m, X, az, bo)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		i = bo
		j = az
		k = I
		l = 7
		goto a
	}
	goto f
V:
	m.StepsLeft = b
	return 1
}
func Fn769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, al, am, an, ao, ap, l, aq, ar, as, at, e, j, f, I, au int32
	var av, aw, ax, ay, az, aA, d, aB, aC, J, K, k, aD, aE, L, N int32
	var aF, aG, aH, aI, aJ, z, aK, aL, aM, n, A, B, aN, aO, aP, aQ int32
	var aR, aS, aT, C, aU, O, aV, aW, D, aX, P, aY, aZ, Q, R, a0 int32
	var a1, a2, a3, a4, a5, E, a6, a7, a8, a9, ba, bb, bc, bd, o, p int32
	var be, S, bf, T, bg, q, bh, bi, r, bj, U, bk, bl, V, bm, bn int32
	var s, bo, W, bp, bq, t, br, bs, u, bt, X, bu, bv, Y, bw, F int32
	var G, bx, Z, by, bz, bA, bB, bC, bD, bE, c, bF, bG, bH, bI, bJ int32
	var bK, bL, aa, bM, ab, bN, bO, ac, ad, bP, ae, bQ, bR, af, v, bS int32
	var bT, bU, bV, bW, bX, ag, bY, bZ, b0, b1, b2, ah, b3, w, b4, b5 int32
	var H, b6, ai, b7, b8, aj, ak, b9, g, h, i, ca, cb, cc, cd, ce int32
	var cf, x, cg, ch, ci int32
	y = 0
	al = m.G1
	if al == 2 {
		goto e
	}
	e = l0
	j = l1
	f = l2
	I = y
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	d = y
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	K = y
	k = I
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
l:
	aE = m.G1
	L = 0
	if base.B2i32(aE == L)|base.B2i32(d == L) != 0 {
		goto m
	}
n:
	ba = m.G1
	if ba == 0 {
		goto o
	}
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	o = e
	p = j
r:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	q = p
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	r = o
v:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	V = r
x:
	bm = m.G1
	if bm == 0 {
		goto y
	}
	s = V
z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	t = s
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	u = q
D:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
	Y = u
F:
	bw = m.G1
	if bw == 0 {
		ak = t
		goto G
	}
	F = t
	G = Y
H:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(d == 5) != 0 {
		goto I
	}
	w = F
J:
	b4 = m.G1
	if b4 == 0 {
		goto K
	}
	H = G
L:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
	aj = w
N:
	ak = aj
G:
	b9 = m.G1
	if b9 == 0 {
		goto O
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
	l = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = aq
	j = ar
	f = as
	I = at
	goto f
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = i
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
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
	d = aA
	goto h
i:
	aC = m.G0
	J = aC - 16
	m.G0 = J
	K = base.B2i32(e < 0)
	k = J
	goto j
k:
	if K != 0 {
		goto P
	}
	switch e {
	case 0:
		F = e
		G = j
		goto H
	case 1:
		goto p
	default:
	}
P:
	goto l
m:
	N = 0
	aF = m.G1
	if aF == 2 {
		goto Q
	}
	n = e
	A = N
	B = 1
R:
	aN = m.G1
	if aN == 2 {
		goto S
	}
	C = N
T:
	aU = m.G1
	O = 0
	if base.B2i32(aU == O)|base.B2i32(C == O) != 0 {
		goto U
	}
	D = n
V:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(C == 1) != 0 {
		goto W
	}
X:
	aZ = m.G1
	if aZ == 0 {
		goto Y
	}
Z:
	a9 = m.G1
	if a9 == 1 {
		g = e
		h = j
		i = 0
		goto a
	}
	goto n
Q:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+8))
	n = aK
	A = aL
	B = aM
	goto R
c:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = R
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	goto Z
S:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	C = aT
	goto T
U:
	m.StepsLeft = b - 1
	aV = Fn10805(m, n, A, B)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		Q = n
		R = 0
		goto c
	}
	D = aV
	goto V
W:
	m.StepsLeft = b - 1
	Fn5215(m, D)
	a = m.M
	b = m.StepsLeft
	P = 1
	aY = m.G1
	if aY == P {
		Q = D
		R = P
		goto c
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = *(*int32)(unsafe.Add(a, _consts[29]))
	o = bc
	p = bd
	goto r
s:
	S = 0
	m.StepsLeft = b - 1
	bf = Fn10839(m, f, p, S, S)
	a = m.M
	b = m.StepsLeft
	T = 1
	bg = m.G1
	if bg == T {
		g = o
		h = p
		i = T
		goto a
	}
	q = bf
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	bi = *(*int32)(unsafe.Add(a, _consts[30]))
	r = bi
	goto v
w:
	U = 1
	m.StepsLeft = b - 1
	bk = Fn10839(m, f, r, U, k)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == U {
		g = r
		h = q
		i = 2
		goto a
	}
	V = bk
	goto x
y:
	bn = *(*int32)(unsafe.Add(a, _consts[31]))
	s = bn
	goto z
A:
	W = 0
	m.StepsLeft = b - 1
	bp = Fn10839(m, f, s, W, W)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		g = s
		h = q
		i = 3
		goto a
	}
	t = bp
	goto B
C:
	bs = *(*int32)(unsafe.Add(a, _consts[29]))
	u = bs
	goto D
E:
	X = 0
	m.StepsLeft = b - 1
	bu = Fn10839(m, f, u, X, X)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = t
		h = u
		i = 4
		goto a
	}
	Y = bu
	goto F
I:
	Z = 0
	by = m.G1
	if by == 2 {
		goto aa
	}
	c = f
ab:
	bF = m.G1
	if bF == 2 {
		goto ac
	}
	aa = Z
ad:
	bM = m.G1
	if bM != 0 {
		goto ae
	}
	ab = base.B2i32(c == 0)
af:
	bN = m.G1
	if bN == 0 {
		goto ag
	}
ah:
	bP = m.G1
	ae = 0
	if base.B2i32(bP == ae)|base.B2i32(aa == ae) != 0 {
		goto ai
	}
	af = c
aj:
	v = af
b:
	bS = m.G1
	if bS == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b3 = m.G1
	if b3 == 1 {
		g = F
		h = G
		i = 5
		goto a
	}
	w = ah
	goto J
aa:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	c = bE
	goto ab
al:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ag
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + ag
	ah = 0
	goto d
ac:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aa = bL
	goto ad
ae:
	ab = Z
	goto af
ag:
	if ab != 0 {
		v = c
		goto b
	}
	if c&3 != 0 {
		v = c
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = bO & 31
	if int32(1)<<(uint(ac)%32)&1098768 != 0 {
		goto am
	}
	ad = 0
an:
	if ad != 0 {
		v = c
		goto b
	}
	goto ah
am:
	ad = base.B2i32(uint32(ac) <= 20)
	goto an
ai:
	m.StepsLeft = b - 1
	bQ = Fn7592(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto al
	}
	af = bQ
	goto aj
ak:
	ah = v
	goto d
K:
	b5 = *(*int32)(unsafe.Add(a, _consts[31]))
	H = b5
	goto L
M:
	ai = 0
	m.StepsLeft = b - 1
	b7 = Fn10839(m, w, H, ai, ai)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = w
		h = H
		i = 6
		goto a
	}
	aj = b7
	goto N
O:
	m.G0 = k + 16
	m.StepsLeft = b
	return ak
}
func Fn1049(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, aO, d, i, ag int32
	var ah, O, ai, aP, aQ, aR, aS, aT, aU, aV, s, aW, aX, aj, ak, j int32
	var w, t, aY, al, u, x, aZ, e, a0, am, an, a1, a2, k, a3, P int32
	var f, ao, a4, y, Q, R, a5, ap, a6, a7, l, v, aq, S, a8, T int32
	var z, A, a9, ba, bb, ar, B, U, V, W, bc, as, at, n, C, X int32
	var Y, bd, D, be, Z, bf, bg, bh, bi, bj, o, bk, bl, bm, bn, bo int32
	var bp, g, E, aa, F, au, av, bq, br, bs, bt, bu, bv, bw, aw, bx int32
	var by, ax, G, b, bz, ay, az, bA, aA, ab, ac, ad, bB, aB, bC, bD int32
	var ae, bE, bF, bG, af, bH, bI, bJ, bK, bL, bM, bN, p, bO, bP, bQ int32
	var aC, bR, aD, bS, bT, H, I, J, K, L, N, bU, bV, bW, bX, bY int32
	var bZ, q, b0, b1, b2 int32
	r = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	d = l0
	i = l1
	ag = r
	ah = r
	O = r
	ai = r
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	s = r
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	j = ag
	w = ah
	t = ai
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	u = w
	x = O
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	e = x
o:
	a0 = m.G1
	am = 0
	if base.B2i32(a0 == am)|base.B2i32(s == am) != 0 {
		goto p
	}
	k = u
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	y = d
	Q = j
	R = k
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	l = y
	v = Q
	aq = R
	S = e
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	z = aq
	A = S
y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
	ar = v
A:
	B = l
	U = ar
	V = z
	W = A
b:
	bc = m.G1
	if bc == 0 {
		goto B
	}
	at = U
C:
	n = B
	C = at
	X = V
	Y = W
c:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	D = i
E:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
	aD = D
G:
	bS = m.G1
	if bS == 0 {
		goto H
	}
I:
	m.StepsLeft = c
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aJ
	i = aO
	ag = aK
	ah = aL
	O = aM
	ai = aN
	goto g
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = N
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = t
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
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
	s = aV
	goto i
j:
	aX = m.G0
	aj = aX - 16
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+52))
	j = ak
	w = base.B2i32(4294963199 < uint32(ak-4085))
	t = aj
	goto k
l:
	if w != 0 {
		n = d
		C = j
		X = w
		Y = O
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = al
	x = base.B2i32(al == 0)
	goto m
n:
	if x != 0 {
		l = d
		v = j
		aq = u
		S = x
		goto w
	}
	e = d + 56
	goto o
p:
	an = 1
	m.StepsLeft = c - 1
	a1 = Fn12642(m, e, an, j, u)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == an {
		H = d
		I = i
		J = j
		K = u
		L = e
		N = 0
		goto a
	}
	k = a1
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(P) <= uint32(k) {
		B = d
		U = P
		V = k
		W = e
		goto b
	}
	f = P - k
	if f != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	ao = base.B2i32(4294963199 < uint32(f-4085))
	if 4294963199 < uint32(f-4085) {
		n = d
		C = f
		X = ao
		Y = e
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
	y = a4
	Q = f
	R = ao
	goto s
J:
	base.MemoryCopy(m, e, k+e, f)
	goto K
t:
	m.StepsLeft = c - 1
	Fn5041(m, y, 25218770, 0)
	a = m.M
	c = m.StepsLeft
	ap = 1
	a6 = m.G1
	if a6 == ap {
		H = y
		I = i
		J = Q
		K = R
		L = e
		N = ap
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if T == 0 {
		B = l
		U = v
		V = T
		W = S
		goto b
	}
	z = T
	A = l + 56
	goto y
z:
	m.StepsLeft = c - 1
	ba = Fn9523(m, z, A, v)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		H = l
		I = i
		J = v
		K = z
		L = A
		N = 2
		goto a
	}
	ar = ba
	goto A
B:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = as
	at = as
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	D = n + C + 56
	goto E
F:
	Z = 0
	bf = m.G1
	if bf == 2 {
		goto L
	}
	g = D
	E = 11
	aa = 25173002
	F = t
	au = Z
	av = Z
M:
	bq = m.G1
	if bq == 2 {
		goto N
	}
	aw = Z
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	G = au
	b = av
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	ac = E
	ad = G
S:
	bB = m.G1
	aB = 0
	if base.B2i32(bB == aB)|base.B2i32(aw == aB) != 0 {
		goto T
	}
	ae = ad
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
W:
	af = ae
d:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = m.G1
	if bR == 1 {
		H = n
		I = D
		J = C
		K = X
		L = Y
		N = 3
		goto a
	}
	aD = aC
	goto G
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	g = bk
	E = bl
	aa = bm
	F = bn
	au = bp
	av = bo
	goto M
Y:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	aC = 0
	goto e
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aw = bw
	goto O
P:
	by = m.G0
	ax = by - 32
	m.G0 = ax
	G = base.B2i32(g == 0)
	b = ax
	goto Q
R:
	if G == 0 {
		goto Z
	}
	az = G
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	bA = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4431
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	if g != 0 {
		goto ab
	}
	ab = aA
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = b + 4
	ad = az
	goto S
Z:
	ay = -1
	if E <= 0 {
		af = ay
		goto d
	}
	az = ay
	goto aa
ab:
	ab = E - 1
	goto ac
T:
	m.StepsLeft = c - 1
	bC = Fn9365(m, ac, aa, F)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto Y
	}
	ae = bC
	goto U
V:
	if g == 0 {
		af = ae
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(bG)
	goto W
X:
	m.G0 = b + 32
	aC = af
	goto e
H:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = bT + aD
	m.G0 = t + 16
	goto I
}
func Fn1053(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, aO, d, i, ag int32
	var ah, O, ai, aP, aQ, aR, aS, aT, aU, aV, s, aW, aX, aj, ak, j int32
	var w, t, aY, al, u, x, aZ, e, a0, am, an, a1, a2, k, a3, P int32
	var f, ao, a4, y, Q, R, a5, ap, a6, a7, l, v, aq, S, a8, T int32
	var z, A, a9, ba, bb, ar, B, U, V, W, bc, as, at, n, C, X int32
	var Y, bd, D, be, Z, bf, bg, bh, bi, bj, o, bk, bl, bm, bn, bo int32
	var bp, g, E, aa, F, au, av, bq, br, bs, bt, bu, bv, bw, aw, bx int32
	var by, ax, G, b, bz, ay, az, bA, aA, ab, ac, ad, bB, aB, bC, bD int32
	var ae, bE, bF, bG, af, bH, bI, bJ, bK, bL, bM, bN, p, bO, bP, bQ int32
	var aC, bR, aD, bS, bT, H, I, J, K, L, N, bU, bV, bW, bX, bY int32
	var bZ, q, b0, b1, b2 int32
	r = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	d = l0
	i = l1
	ag = r
	ah = r
	O = r
	ai = r
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	s = r
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	j = ag
	w = ah
	t = ai
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	u = w
	x = O
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	e = x
o:
	a0 = m.G1
	am = 0
	if base.B2i32(a0 == am)|base.B2i32(s == am) != 0 {
		goto p
	}
	k = u
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	y = d
	Q = j
	R = k
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	l = y
	v = Q
	aq = R
	S = e
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	z = aq
	A = S
y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
	ar = v
A:
	B = l
	U = ar
	V = z
	W = A
b:
	bc = m.G1
	if bc == 0 {
		goto B
	}
	at = U
C:
	n = B
	C = at
	X = V
	Y = W
c:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	D = i
E:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
	aD = D
G:
	bS = m.G1
	if bS == 0 {
		goto H
	}
I:
	m.StepsLeft = c
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aJ
	i = aO
	ag = aK
	ah = aL
	O = aM
	ai = aN
	goto g
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = N
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = t
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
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
	s = aV
	goto i
j:
	aX = m.G0
	aj = aX - 16
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+52))
	j = ak
	w = base.B2i32(4294963199 < uint32(ak-4084))
	t = aj
	goto k
l:
	if w != 0 {
		n = d
		C = j
		X = w
		Y = O
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = al
	x = base.B2i32(al == 0)
	goto m
n:
	if x != 0 {
		l = d
		v = j
		aq = u
		S = x
		goto w
	}
	e = d + 56
	goto o
p:
	an = 1
	m.StepsLeft = c - 1
	a1 = Fn12642(m, e, an, j, u)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == an {
		H = d
		I = i
		J = j
		K = u
		L = e
		N = 0
		goto a
	}
	k = a1
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(P) <= uint32(k) {
		B = d
		U = P
		V = k
		W = e
		goto b
	}
	f = P - k
	if f != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	ao = base.B2i32(4294963199 < uint32(f-4084))
	if 4294963199 < uint32(f-4084) {
		n = d
		C = f
		X = ao
		Y = e
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
	y = a4
	Q = f
	R = ao
	goto s
J:
	base.MemoryCopy(m, e, k+e, f)
	goto K
t:
	m.StepsLeft = c - 1
	Fn5041(m, y, 25218770, 0)
	a = m.M
	c = m.StepsLeft
	ap = 1
	a6 = m.G1
	if a6 == ap {
		H = y
		I = i
		J = Q
		K = R
		L = e
		N = ap
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if T == 0 {
		B = l
		U = v
		V = T
		W = S
		goto b
	}
	z = T
	A = l + 56
	goto y
z:
	m.StepsLeft = c - 1
	ba = Fn9523(m, z, A, v)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		H = l
		I = i
		J = v
		K = z
		L = A
		N = 2
		goto a
	}
	ar = ba
	goto A
B:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = as
	at = as
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	D = n + C + 56
	goto E
F:
	Z = 0
	bf = m.G1
	if bf == 2 {
		goto L
	}
	g = D
	E = 12
	aa = 25297081
	F = t
	au = Z
	av = Z
M:
	bq = m.G1
	if bq == 2 {
		goto N
	}
	aw = Z
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	G = au
	b = av
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	ac = E
	ad = G
S:
	bB = m.G1
	aB = 0
	if base.B2i32(bB == aB)|base.B2i32(aw == aB) != 0 {
		goto T
	}
	ae = ad
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
W:
	af = ae
d:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = m.G1
	if bR == 1 {
		H = n
		I = D
		J = C
		K = X
		L = Y
		N = 3
		goto a
	}
	aD = aC
	goto G
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	g = bk
	E = bl
	aa = bm
	F = bn
	au = bp
	av = bo
	goto M
Y:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	aC = 0
	goto e
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aw = bw
	goto O
P:
	by = m.G0
	ax = by - 32
	m.G0 = ax
	G = base.B2i32(g == 0)
	b = ax
	goto Q
R:
	if G == 0 {
		goto Z
	}
	az = G
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	bA = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4431
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	if g != 0 {
		goto ab
	}
	ab = aA
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = b + 4
	ad = az
	goto S
Z:
	ay = -1
	if E <= 0 {
		af = ay
		goto d
	}
	az = ay
	goto aa
ab:
	ab = E - 1
	goto ac
T:
	m.StepsLeft = c - 1
	bC = Fn9365(m, ac, aa, F)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto Y
	}
	ae = bC
	goto U
V:
	if g == 0 {
		af = ae
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(bG)
	goto W
X:
	m.G0 = b + 32
	aC = af
	goto e
H:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = bT + aD
	m.G0 = t + 16
	goto I
}
func Fn1058(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, aO, d, i, ag int32
	var ah, O, ai, aP, aQ, aR, aS, aT, aU, aV, s, aW, aX, aj, ak, j int32
	var w, t, aY, al, u, x, aZ, e, a0, am, an, a1, a2, k, a3, P int32
	var f, ao, a4, y, Q, R, a5, ap, a6, a7, l, v, aq, S, a8, T int32
	var z, A, a9, ba, bb, ar, B, U, V, W, bc, as, at, n, C, X int32
	var Y, bd, D, be, Z, bf, bg, bh, bi, bj, o, bk, bl, bm, bn, bo int32
	var bp, g, E, aa, F, au, av, bq, br, bs, bt, bu, bv, bw, aw, bx int32
	var by, ax, G, b, bz, ay, az, bA, aA, ab, ac, ad, bB, aB, bC, bD int32
	var ae, bE, bF, bG, af, bH, bI, bJ, bK, bL, bM, bN, p, bO, bP, bQ int32
	var aC, bR, aD, bS, bT, H, I, J, K, L, N, bU, bV, bW, bX, bY int32
	var bZ, q, b0, b1, b2 int32
	r = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	d = l0
	i = l1
	ag = r
	ah = r
	O = r
	ai = r
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	s = r
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	j = ag
	w = ah
	t = ai
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	u = w
	x = O
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	e = x
o:
	a0 = m.G1
	am = 0
	if base.B2i32(a0 == am)|base.B2i32(s == am) != 0 {
		goto p
	}
	k = u
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	y = d
	Q = j
	R = k
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	l = y
	v = Q
	aq = R
	S = e
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	z = aq
	A = S
y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
	ar = v
A:
	B = l
	U = ar
	V = z
	W = A
b:
	bc = m.G1
	if bc == 0 {
		goto B
	}
	at = U
C:
	n = B
	C = at
	X = V
	Y = W
c:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	D = i
E:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
	aD = D
G:
	bS = m.G1
	if bS == 0 {
		goto H
	}
I:
	m.StepsLeft = c
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aJ
	i = aO
	ag = aK
	ah = aL
	O = aM
	ai = aN
	goto g
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = N
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = t
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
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
	s = aV
	goto i
j:
	aX = m.G0
	aj = aX - 16
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+52))
	j = ak
	w = base.B2i32(4294963199 < uint32(ak-4085))
	t = aj
	goto k
l:
	if w != 0 {
		n = d
		C = j
		X = w
		Y = O
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = al
	x = base.B2i32(al == 0)
	goto m
n:
	if x != 0 {
		l = d
		v = j
		aq = u
		S = x
		goto w
	}
	e = d + 56
	goto o
p:
	an = 1
	m.StepsLeft = c - 1
	a1 = Fn12642(m, e, an, j, u)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == an {
		H = d
		I = i
		J = j
		K = u
		L = e
		N = 0
		goto a
	}
	k = a1
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(P) <= uint32(k) {
		B = d
		U = P
		V = k
		W = e
		goto b
	}
	f = P - k
	if f != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	ao = base.B2i32(4294963199 < uint32(f-4085))
	if 4294963199 < uint32(f-4085) {
		n = d
		C = f
		X = ao
		Y = e
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
	y = a4
	Q = f
	R = ao
	goto s
J:
	base.MemoryCopy(m, e, k+e, f)
	goto K
t:
	m.StepsLeft = c - 1
	Fn5041(m, y, 25218770, 0)
	a = m.M
	c = m.StepsLeft
	ap = 1
	a6 = m.G1
	if a6 == ap {
		H = y
		I = i
		J = Q
		K = R
		L = e
		N = ap
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if T == 0 {
		B = l
		U = v
		V = T
		W = S
		goto b
	}
	z = T
	A = l + 56
	goto y
z:
	m.StepsLeft = c - 1
	ba = Fn9523(m, z, A, v)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		H = l
		I = i
		J = v
		K = z
		L = A
		N = 2
		goto a
	}
	ar = ba
	goto A
B:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = as
	at = as
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	D = n + C + 56
	goto E
F:
	Z = 0
	bf = m.G1
	if bf == 2 {
		goto L
	}
	g = D
	E = 11
	aa = 25173122
	F = t
	au = Z
	av = Z
M:
	bq = m.G1
	if bq == 2 {
		goto N
	}
	aw = Z
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	G = au
	b = av
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	ac = E
	ad = G
S:
	bB = m.G1
	aB = 0
	if base.B2i32(bB == aB)|base.B2i32(aw == aB) != 0 {
		goto T
	}
	ae = ad
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
W:
	af = ae
d:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = m.G1
	if bR == 1 {
		H = n
		I = D
		J = C
		K = X
		L = Y
		N = 3
		goto a
	}
	aD = aC
	goto G
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	g = bk
	E = bl
	aa = bm
	F = bn
	au = bp
	av = bo
	goto M
Y:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	aC = 0
	goto e
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aw = bw
	goto O
P:
	by = m.G0
	ax = by - 32
	m.G0 = ax
	G = base.B2i32(g == 0)
	b = ax
	goto Q
R:
	if G == 0 {
		goto Z
	}
	az = G
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	bA = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4431
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	if g != 0 {
		goto ab
	}
	ab = aA
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = b + 4
	ad = az
	goto S
Z:
	ay = -1
	if E <= 0 {
		af = ay
		goto d
	}
	az = ay
	goto aa
ab:
	ab = E - 1
	goto ac
T:
	m.StepsLeft = c - 1
	bC = Fn9365(m, ac, aa, F)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto Y
	}
	ae = bC
	goto U
V:
	if g == 0 {
		af = ae
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(bG)
	goto W
X:
	m.G0 = b + 32
	aC = af
	goto e
H:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = bT + aD
	m.G0 = t + 16
	goto I
}
func Fn1196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, an, c, w int32
	var i, H, I, J, j, ao, ap, aq, ar, as, at, au, k, av, aw, K int32
	var L, l, x, g, ax, ay, az, n, o, aA, N, O, aB, aC, aD, aE int32
	var aF, p, aG, aH, aI, aJ, q, y, z, P, aK, aL, aM, aN, aO, aP int32
	var aQ, Q, aR, aS, A, aT, R, aU, aV, S, aW, aX, aY, aZ, a0, a1 int32
	var a2, r, a3, a4, a5, T, a6, s, a7, a8, a9, t, u, ba, bb, U int32
	var bc, B, bd, be, V, bf, W, X, Y, C, Z, bg, bh, v, bi, bj int32
	var bk, b, bl, aa, bm, bn, D, E, F, G, bo, bp, bq, br, bs, bt int32
	var f, bu, bv, bw int32
	var ab, bx, by int64
	h = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	c = l0
	w = l1
	i = l2
	H = h
	I = h
	J = h
	j = h
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	k = h
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	l = H
	x = I
	g = J
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	n = l
	o = x
j:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(k == N) != 0 {
		goto k
	}
	s = o
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	t = n
	u = j
n:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	B = t
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	W = B
	X = s
r:
	Y = W
	C = X
	Z = u
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
	v = Y
u:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	b = v
w:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 28
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ah
	w = an
	i = ai
	H = aj
	I = ak
	J = al
	j = am
	goto d
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = G
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = F
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 28
	m.StepsLeft = d
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
	goto f
g:
	aw = m.G0
	K = aw - 16
	m.G0 = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+224))
	l = base.B2i32(L&8 == 0)
	x = L
	g = K
	goto h
i:
	if l != 0 {
		Y = l
		C = x
		Z = j
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+156))
	az = *(*int32)(unsafe.Add(a, uint32(c)+272))
	n = az
	o = ay
	goto j
k:
	O = 0
	aB = m.G1
	if aB == 2 {
		goto y
	}
	q = 25180016
	y = 27
	z = o
	P = O
z:
	aK = m.G1
	if aK == 2 {
		goto A
	}
	Q = O
B:
	aR = m.G1
	if aR == 0 {
		goto C
	}
	A = P
D:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(Q == R) != 0 {
		goto E
	}
	S = q
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a6 = m.G1
	if a6 == 1 {
		D = n
		E = o
		F = j
		G = 0
		goto a
	}
	s = T
	goto l
y:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aG
	y = aH
	z = aI
	P = aJ
	goto z
H:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = A
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	T = 0
	goto b
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = aQ
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, _consts[21]))
	A = aS
	goto D
E:
	m.StepsLeft = d - 1
	aU = Fn9478(m, A, q, y, z)
	a = m.M
	d = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto H
	}
	S = aU
	goto F
G:
	T = S
	goto b
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	a9 = *(*int32)(unsafe.Add(a, _consts[33]))
	t = a9
	u = a8
	goto n
o:
	m.StepsLeft = d - 1
	bb = Fn10839(m, u, t, 2, g)
	a = m.M
	d = m.StepsLeft
	U = 1
	bc = m.G1
	if bc == U {
		D = t
		E = s
		F = u
		G = U
		goto a
	}
	B = bb
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = B
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	V = be | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(V)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+224))
	W = V
	X = bf
	goto r
t:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+204))
	v = bh
	goto u
v:
	m.StepsLeft = d - 1
	bj = Fn7371(m, v, 29, 40, 4)
	a = m.M
	d = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		D = v
		E = C
		F = Z
		G = 2
		goto a
	}
	b = bj
	goto w
x:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ab
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 7424
	bx = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = int32(uint32(C)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aa + 1
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm&32767 | bn<<15
	m.G0 = g + 16
	m.StepsLeft = d
	return b
}
func Fn1317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, a3, d, h, p int32
	var at, au, av, a4, a5, a6, a7, a8, a9, ba, i, bb, bc, aw, ax, e int32
	var q, c, bd, ay, be, az, bf, bg, j, bh, bi, bj, H, bk, X, bl int32
	var bm, bn, bo, bp, r, bq, br, bs, bt, bu, I, J, s, aA, Y, bv int32
	var bw, bx, by, bz, bA, bB, K, bC, bD, Z, t, bE, aB, bF, bG, L int32
	var bH, bI, bJ, u, N, bK, aC, bL, bM, aD, bN, aa, bO, ab, bP, bQ int32
	var aE, bR, bS, bT, ac, ad, ae, af, bU, bV, bW, bX, bY, bZ, v, b0 int32
	var b1, b2, aF, b3, ag, ah, b4, aG, aH, ai, b5, aI, k, aJ, aK, b6 int32
	var aL, b7, w, l, b8, b9, n, ca, cb, cc, f, cd, ce, aM, O, cf int32
	var aj, cg, ch, ci, cj, ck, x, cl, cm, cn, co, cp, P, Q, y, aN int32
	var ak, cq, cr, cs, ct, cu, cv, cw, R, cx, cy, al, z, cz, aO, cA int32
	var cB, S, cC, cD, cE, A, T, cF, aP, cG, cH, aQ, cI, am, cJ, an int32
	var cK, cL, aR, cM, cN, cO, ao, ap, aq, ar, cP, cQ, cR, cS, cT, cU int32
	var B, cV, cW, cX, cY, cZ, U, as, c0, c1, V, W, c2, aS, c3, C int32
	var D, E, F, c4, c5, c6, c7, c8, c9, o, da, db, dc int32
	_, _ = bR, cM
	G = 0
	aT = m.G1
	if aT == 2 {
		goto h
	}
	d = l0
	h = l1
	p = l2
	at = G
	au = G
	av = G
i:
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	i = G
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	e = at
	q = au
	c = av
m:
	bd = m.G1
	if q != 0 {
		goto n
	}
	ay = 1
o:
	if ay == 0 {
		ag = e
		ah = q
		goto e
	}
	be = m.G1
	az = 0
	if base.B2i32(be == az)|base.B2i32(i == az) != 0 {
		goto p
	}
	j = q
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	H = e
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	ag = H
	ah = j
e:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
	aH = h
	ai = ag
w:
	b5 = m.G1
	if ai != 0 {
		goto x
	}
	aI = 1
y:
	if aI != 0 {
		goto z
	}
A:
	c3 = m.G1
	if c3 == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aY
	h = a3
	p = aZ
	at = a0
	au = a1
	av = a2
	goto i
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = F
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = c
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = ba
	goto k
l:
	bc = m.G0
	aw = bc - 32
	m.G0 = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+24))
	e = ax
	q = base.B2i32(ax == 0)
	c = aw
	goto m
n:
	ay = bd
	goto o
p:
	m.StepsLeft = b - 1
	bf = Fn7970(m, d, e, p)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		C = h
		D = e
		E = q
		F = 0
		goto a
	}
	j = bf
	goto q
r:
	if j == 0 {
		ag = e
		ah = j
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	H = c + 16
	goto s
t:
	X = 0
	bl = m.G1
	if bl == 2 {
		goto D
	}
	I = d
	J = 25367790
	s = H
	aA = X
	Y = X
E:
	bv = m.G1
	if bv == 2 {
		goto F
	}
	K = X
G:
	bC = m.G1
	if bC == 0 {
		goto H
	}
	t = aA
I:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(K == aB) != 0 {
		goto J
	}
	L = J
K:
	bH = m.G1
	if bH == 0 {
		goto L
	}
	u = s
	N = Y
M:
	bK = m.G1
	if u != 0 {
		goto N
	}
	aC = 1
O:
	if aC != 0 {
		goto P
	}
	ab = u
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
S:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(K == 2) != 0 {
		goto T
	}
U:
	bT = m.G1
	if bT == 0 {
		goto V
	}
f:
	aF = 1
	b3 = m.G1
	if b3 == aF {
		C = h
		D = H
		E = j
		F = aF
		goto a
	}
	goto u
D:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	br = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	I = bq
	J = bu
	s = br
	aA = bs
	Y = bt
	goto E
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = af
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ae
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	goto f
F:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	K = bB
	goto G
H:
	bD = m.G0
	Z = bD - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = s
	t = Z
	goto I
J:
	m.StepsLeft = b - 1
	bF = Fn9370(m, J, s)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		ac = J
		ad = s
		ae = Y
		af = 0
		goto b
	}
	L = bF
	goto K
L:
	m.StepsLeft = b - 1
	bI = Fn1344(m, I)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, _consts[34]))
	u = bJ
	N = bI
	goto M
N:
	aC = bK
	goto O
P:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(K == 1) != 0 {
		goto W
	}
	aa = u
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
Z:
	ab = aa
	goto Q
W:
	m.StepsLeft = b - 1
	bM = Fn9951(m, 25213011, 13)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bN = m.G1
	if bN == aD {
		ac = L
		ad = u
		ae = N
		af = aD
		goto b
	}
	aa = bM
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[34])) = aa
	goto Z
R:
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	goto S
T:
	aE = 1
	m.StepsLeft = b - 1
	bR = Fn10839(m, N, ab, aE, t)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aE {
		ac = L
		ad = ab
		ae = N
		af = 2
		goto b
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn1295(m, I)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + 16
	goto f
v:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aH = aG
	ai = base.B2i32(aG == 0)
	goto w
x:
	aI = b5
	goto y
z:
	k = aH
	aJ = ai
	aK = ah
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = m.G1
	if b6 == 0 {
		goto ab
	}
	w = aJ
	l = aK
ac:
	b8 = m.G1
	if b8 == 0 {
		goto ad
	}
	n = w
ae:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(i == 2) != 0 {
		goto af
	}
	f = l
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	O = n
ai:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 3) != 0 {
		goto aj
	}
ak:
	cZ = m.G1
	if cZ == 0 {
		V = O
		W = f
		goto c
	}
	U = O
	as = f
al:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 4) != 0 {
		goto am
	}
an:
	V = U
	W = as
c:
	c2 = m.G1
	if c2 == 0 {
		goto ao
	}
ap:
	goto A
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	w = aL
	l = int32(uint32(b7)>>8)&127 - 63
	goto ac
ad:
	switch l {
	case 0:
	case 1:
		U = w
		as = l
		goto al
	default:
		V = w
		W = l
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	n = b9
	goto ae
af:
	m.StepsLeft = b - 1
	cb = Fn7970(m, d, n, p)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		C = k
		D = n
		E = l
		F = 2
		goto a
	}
	f = cb
	goto ag
ah:
	if f == 0 {
		V = n
		W = f
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	O = aM
	goto ai
aj:
	aj = 0
	cg = m.G1
	if cg == 2 {
		goto aq
	}
	P = d
	Q = 25367790
	y = c
	aN = aj
	ak = aj
ar:
	cq = m.G1
	if cq == 2 {
		goto as
	}
	R = aj
at:
	cx = m.G1
	if cx == 0 {
		goto au
	}
	z = aN
av:
	cz = m.G1
	aO = 0
	if base.B2i32(cz == aO)|base.B2i32(R == aO) != 0 {
		goto aw
	}
	S = Q
ax:
	cC = m.G1
	if cC == 0 {
		goto ay
	}
	A = y
	T = ak
az:
	cF = m.G1
	if A != 0 {
		goto aA
	}
	aP = 1
aB:
	if aP != 0 {
		goto aC
	}
	an = A
aD:
	cK = m.G1
	if cK == 0 {
		goto aE
	}
aF:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(R == 2) != 0 {
		goto aG
	}
aH:
	cO = m.G1
	if cO == 0 {
		goto aI
	}
g:
	cY = m.G1
	if cY == 1 {
		C = k
		D = O
		E = f
		F = 3
		goto a
	}
	goto ak
aq:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 20
	ck = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	co = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	P = cl
	Q = cp
	y = cm
	aN = cn
	ak = co
	goto ar
d:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ar
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aq
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 20
	goto g
as:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	R = cw
	goto at
au:
	cy = m.G0
	al = cy - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = y
	z = al
	goto av
aw:
	m.StepsLeft = b - 1
	cA = Fn9370(m, Q, y)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ao = Q
		ap = y
		aq = ak
		ar = 0
		goto d
	}
	S = cA
	goto ax
ay:
	m.StepsLeft = b - 1
	cD = Fn1344(m, P)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, _consts[34]))
	A = cE
	T = cD
	goto az
aA:
	aP = cF
	goto aB
aC:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(R == 1) != 0 {
		goto aJ
	}
	am = A
aK:
	cJ = m.G1
	if cJ == 0 {
		goto aL
	}
aM:
	an = am
	goto aD
aJ:
	m.StepsLeft = b - 1
	cH = Fn9951(m, 25213011, 13)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cI = m.G1
	if cI == aQ {
		ao = S
		ap = A
		aq = T
		ar = aQ
		goto d
	}
	am = cH
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[34])) = am
	goto aM
aE:
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	goto aF
aG:
	aR = 1
	m.StepsLeft = b - 1
	cM = Fn10839(m, T, an, aR, z)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == aR {
		ao = S
		ap = an
		aq = T
		ar = 2
		goto d
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1295(m, P)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + 16
	goto g
am:
	m.StepsLeft = b - 1
	Fn1317(m, d, U, p)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		C = k
		D = U
		E = as
		F = 4
		goto a
	}
	goto an
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if aS != 0 {
		k = aS
		aJ = V
		aK = W
		goto aa
	}
	goto ap
B:
	m.G0 = c + 32
	goto C
}
func Fn1346(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, am, an, ao, ap, aq, g, ar, as, at, au, av, aw, d, I, J int32
	var K, L, N, ax, ay, az, aA, aB, aC, aD, x, aE, aF, n, aG, aH int32
	var aI, O, aJ, y, h, o, p, aK, P, z, Q, aL, A, R, S, T int32
	var i, U, q, e, aM, aN, r, aO, l, aP, V, aQ, aR, s, aS, W int32
	var B, aT, t, X, C, D, Y, Z, aU, j, aa, ab, E, F, aV, ac int32
	var u, ad, aW, ae, G, v, aX, aY, af, aZ, H, a0, w, a1, ag, c int32
	var a2, ah, a3, ai, aj, ak, al, a4, a5, a6, a7, a8, a9, k, ba, bb int32
	var bc int32
	f = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	d = l0
	I = f
	J = f
	K = f
	L = f
	N = f
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	x = f
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	n = I
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	y = n
	h = J
	o = K
	p = N
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	T = y
	i = L
m:
	U = T
	q = h
	e = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = m.G1
	if aM == 0 {
		goto o
	}
	r = U
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	l = r
r:
	aP = m.G1
	V = 0
	if base.B2i32(aP == V)|base.B2i32(x == V) != 0 {
		goto s
	}
	s = q
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	W = l
	B = s
v:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	D = W
	Y = B
	Z = e
x:
	aU = m.G1
	if aU == 0 {
		c = D
		goto a
	}
	j = D
	aa = Y
	ab = Z
y:
	E = aa
	F = ab
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto A
	}
	G = E
	v = F
B:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(x == 1) != 0 {
		goto C
	}
	H = G
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	w = j
b:
	a1 = m.G1
	if a1 != 0 {
		goto F
	}
	ag = 2
G:
	c = ag
a:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
I:
	ah = c
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ar
	I = aw
	J = av
	K = as
	L = at
	N = au
	goto e
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = al
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = p
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	x = aD
	goto g
h:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	n = aF
	goto i
j:
	if n != 0 {
		ah = n
		goto J
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, _consts[35]))
	y = base.B2i32(aJ != O)
	h = aH
	o = aI
	p = O
	goto k
l:
	if y == 0 {
		goto L
	}
	S = 1
	if h <= 0 {
		c = S
		goto a
	}
	T = S
	i = h + o
	goto m
L:
	if h <= 0 {
		c = 1
		goto a
	}
	P = h
	z = o
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	aL = base.B2i32(Q < 0)
	if Q < 0 {
		w = aL
		goto b
	}
	A = 1
	R = P - A
	if R != 0 {
		P = R
		z = z + A
		goto M
	}
	c = A
	goto a
o:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	r = base.B2i32(0 <= aN)
	goto p
q:
	if r != 0 {
		W = r
		B = q
		goto v
	}
	l = 3
	goto r
s:
	m.StepsLeft = b - 1
	aQ = Fn4610(m, e, i, p)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ai = l
		aj = q
		ak = e
		al = 0
		goto c
	}
	s = aQ
	goto t
u:
	if s <= 0 {
		c = l
		goto a
	}
	j = l
	aa = s
	ab = e
	goto y
w:
	t = 1
	X = e + t
	C = B - t
	if C != 0 {
		U = t
		q = C
		e = X
		goto n
	}
	D = t
	Y = C
	Z = X
	goto x
A:
	ac = E + F
	if uint32(i) <= uint32(ac) {
		w = j
		goto b
	}
	u = ac
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aW = base.B2i32(ad < 0)
	if ad < 0 {
		goto O
	}
	ae = u + 1
	if i != ae {
		u = ae
		goto N
	}
	w = j
	goto b
O:
	G = aW
	v = u
	goto B
C:
	m.StepsLeft = b - 1
	aY = Fn4610(m, v, i, p)
	a = m.M
	b = m.StepsLeft
	af = 1
	aZ = m.G1
	if aZ == af {
		ai = j
		aj = G
		ak = v
		al = af
		goto c
	}
	H = aY
	goto D
E:
	if H <= 0 {
		c = j
		goto a
	}
	E = H
	F = v
	goto z
F:
	ag = w
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	goto I
K:
	m.StepsLeft = b
	return ah
}
func Fn1562(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aN, aO, aP, aQ, aR, w, aS, aT, aU, aV, x, d, N, O, aW int32
	var aX, aY, aZ, a0, a1, a2, h, a3, ad, y, a4, a5, a6, a7, a8, z int32
	var a9, ba, bb, bc, e, j, r, ae, bd, be, bf, bg, bh, bi, bj, P int32
	var bk, k, bl, bm, af, ag, ah, A, B, bn, Q, ai, bo, aj, bp, bq int32
	var br, ak, bs, al, C, D, bt, bu, R, bv, am, bw, bx, an, ao, ap int32
	var aq, by, bz, bA, bB, bC, bD, E, bE, bF, bG, ar, bH, c, bI, as int32
	var s, f, bJ, at, bK, bL, bM, au, bN, av, bO, bP, aw, t, u, bQ int32
	var bR, S, g, ax, bS, ay, az, T, F, bT, U, bU, bV, bW, bX, bY int32
	var V, bZ, b0, b1, v, aA, aB, b2, b3, b4, b5, b6, b7, b8, aC, b9 int32
	var aD, ca, G, H, cb, aE, W, cc, cd, i, ce, X, aF, cf, aG, aH int32
	var cg, ch, ci, cj, ck, cl, Y, cm, cn, co, aI, cp, Z, cq, aJ, aa int32
	var cr, cs, I, ct, cu, cv, aK, ab, cw, cx, J, cy, cz, cA, aL, aM int32
	var cB, cC, ac, cD, cE, cF, l, n, o, p, q, cG, cH, cI, cJ, cK int32
	var cL, K, cM, cN, cO int32
	L = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	x = l0
	d = l1
	N = L
	O = L
g:
	aW = m.G1
	if aW == 2 {
		goto h
	}
	h = L
i:
	a3 = m.G1
	ad = 0
	if base.B2i32(a3 == ad)|base.B2i32(h == ad) != 0 {
		goto j
	}
	c = N
k:
	bI = m.G1
	if bI == 0 {
		goto l
	}
	s = x
	f = O
m:
	bJ = m.G1
	if bJ != 0 {
		goto n
	}
	if f != 0 {
		aJ = s
		aa = d
		goto o
	}
	at = base.B2i32(d&1 == 0)
p:
	bK = m.G1
	if at|bK == 0 {
		goto q
	}
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	av = d
s:
	bO = m.G1
	if bO == 0 {
		goto t
	}
	aw = s
u:
	t = aw
	u = av
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	T = t
	F = u
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	Z = T
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	aJ = Z
	aa = F
o:
	cr = m.G1
	if cr == 0 {
		goto B
	}
	I = aJ
C:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	cv = m.G1
	if cv == 0 {
		goto F
	}
	aK = I
	ab = aa
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	J = aK
I:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	aL = J
	aM = ab
M:
	cB = m.G1
	if cB == 0 {
		goto N
	}
	ac = aL
O:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
Q:
	cF = m.G1
	if cF == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = aS
	d = aV
	N = aT
	O = aU
	goto g
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = q
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = p
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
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
	h = a2
	goto i
j:
	y = 0
	a4 = m.G1
	if a4 == 2 {
		goto S
	}
	e = x
	j = 25743612
	r = y
	ae = y
T:
	bd = m.G1
	if bd == 2 {
		goto U
	}
	P = y
V:
	bk = m.G1
	if bk != 0 {
		goto W
	}
	k = base.B2i32(e == 0)
X:
	bl = m.G1
	if bl == 0 {
		goto Y
	}
	ah = y
	A = r
	B = k
Z:
	bn = m.G1
	if bn == 0 {
		goto aa
	}
ab:
	bo = m.G1
	aj = 0
	if base.B2i32(bo == aj)|base.B2i32(P == aj) != 0 {
		goto ac
	}
ad:
	bq = m.G1
	if bq == 0 {
		goto ae
	}
af:
	br = m.G1
	if br == 0 {
		goto ag
	}
	C = A
	D = B
b:
	bt = m.G1
	if bt == 0 {
		goto ah
	}
	R = j
ai:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(P == 1) != 0 {
		goto aj
	}
ak:
	bx = m.G1
	if bx == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		l = x
		n = d
		o = N
		p = O
		q = 0
		goto a
	}
	c = ar
	goto k
S:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 16
	a8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e = a9
	j = ba
	r = bc
	ae = bb
	goto T
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aq
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	ar = 0
	goto c
U:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	P = bj
	goto V
W:
	k = ae
	goto X
Y:
	if k != 0 {
		C = r
		D = k
		goto b
	}
	if e&3 != 0 {
		C = r
		D = k
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm&31 != 12 {
		C = r
		D = k
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ag = af & -2
	ah = ag
	A = af
	B = ag
	goto Z
aa:
	Q = ah
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == Q {
		goto af
	}
	ai = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if ai != 0 {
		Q = ai
		goto am
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5081(m, B, j)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		an = j
		ao = A
		ap = B
		aq = 0
		goto d
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ak = e + 20
	if A&1 != 0 {
		goto an
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bs
ao:
	ar = al
	goto c
an:
	al = ak
	goto ao
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	R = bu
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5082(m, e, R)
	a = m.M
	b = m.StepsLeft
	am = 1
	bw = m.G1
	if bw == am {
		an = R
		ao = C
		ap = D
		aq = am
		goto d
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = as
	f = base.B2i32(as == 2)
	goto m
n:
	at = f
	goto p
q:
	t = s
	u = d >> 1
	goto v
r:
	m.StepsLeft = b - 1
	bM = Fn7412(m, d)
	a = m.M
	b = m.StepsLeft
	au = 1
	bN = m.G1
	if bN == au {
		l = s
		n = d
		o = c
		p = f
		q = au
		goto a
	}
	av = bM
	goto s
t:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = bP
	goto u
w:
	if u < 0 {
		goto ap
	}
	g = u
aq:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bS = base.B2i32(ax < g)
	if ax < g {
		aL = bS
		aM = g
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	ay = base.B2i32(1073741823 < uint32(g))
	if ay == 0 {
		goto ar
	}
	T = ay
	F = g
	goto x
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	S = bR + u
	if S < 0 {
		aK = t
		ab = S
		goto G
	}
	g = S
	goto aq
ar:
	az = 1
	m.StepsLeft = b
	return g<<(uint(az)%32) | az
y:
	U = 0
	bU = m.G1
	if bU == 2 {
		goto as
	}
	v = F
	aA = U
	aB = U
at:
	b2 = m.G1
	if b2 == 2 {
		goto au
	}
	aC = U
av:
	b9 = m.G1
	if b9 == 0 {
		goto aw
	}
	G = aA
	H = aB
ax:
	cb = m.G1
	aE = 0
	if base.B2i32(cb == aE)|base.B2i32(aC == aE) != 0 {
		goto ay
	}
	i = G
az:
	ce = m.G1
	if ce == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = m.G1
	if cp == 1 {
		l = T
		n = F
		o = c
		p = f
		q = 2
		goto a
	}
	Z = aI
	goto z
as:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	b0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	v = bZ
	aA = b0
	aB = b1
	goto at
aB:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = H
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 12
	aI = 0
	goto e
au:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aC = b8
	goto av
aw:
	aD = v >> 31
	ca = *(*int32)(unsafe.Add(a, _consts[36]))
	G = ca
	H = aD ^ v - aD
	goto ax
ay:
	W = 1
	m.StepsLeft = b - 1
	cc = Fn4179(m, G, W, W)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == W {
		goto aB
	}
	i = cc
	goto az
aA:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X&16384 != 0 {
		goto aC
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = H
	aG = X
	aH = 1
aD:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aH
	if v < 0 {
		goto aE
	}
aF:
	aI = i
	goto e
aC:
	aF = X&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	aG = aF
	aH = H
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(i))) = aG & -8193
	goto aF
A:
	m.StepsLeft = b
	return Z
B:
	cs = *(*int32)(unsafe.Add(a, _consts[10]))
	I = cs
	goto C
D:
	m.StepsLeft = b - 1
	Fn5041(m, I, 25186588, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		l = I
		n = aa
		o = c
		p = f
		q = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cx = *(*int32)(unsafe.Add(a, _consts[37]))
	J = cx
	goto I
J:
	m.StepsLeft = b - 1
	Fn5041(m, J, 25273850, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		l = J
		n = ab
		o = c
		p = f
		q = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cC = *(*int32)(unsafe.Add(a, _consts[37]))
	ac = cC
	goto O
P:
	m.StepsLeft = b - 1
	Fn5041(m, ac, 25273850, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		l = ac
		n = aM
		o = c
		p = f
		q = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1834(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ah, ai, aj, ak, al, A, am, an, ao, ap, c, l, n, R, aq int32
	var ar, as, at, au, av, aw, f, ax, g, ay, az, S, T, I, h, e int32
	var aA, B, J, K, aB, U, aC, aD, V, aE, W, aF, i, C, o, j int32
	var aG, aH, D, aI, X, aJ, d, p, E, q, aK, aL, F, aM, Y, aN int32
	var aO, Z, aP, aa, ab, L, aQ, k, r, s, t, aR, aS, aT, ac, N int32
	var O, P, aU, aV, G, aW, aX, aY, ad, ae, af, ag, aZ, a0, Q, a1 int32
	var a2, a3, u, v, w, x, y, a4, a5, a6, a7, a8, a9, H, ba, bb int32
	var bc int32
	z = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	c = l0
	l = z
	n = z
	R = z
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = z
g:
	ax = m.G1
	if ax != 0 {
		goto h
	}
	g = base.B2i32(c == 0)
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	I = l
	h = n
	e = g
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	K = I
m:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(f == U) != 0 {
		goto n
	}
o:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	V = K
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	p = c
	E = V
	q = h
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	F = p
u:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	Z = F
y:
	aP = m.G1
	if aP != 0 {
		goto z
	}
	aa = 0
A:
	ab = Z
	L = aa
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	k = ab
	r = L
	s = q
	t = e
c:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	ac = k
	N = r
	O = s
	P = t
G:
	aU = m.G1
	if aU == 0 {
		goto H
	}
	G = ac
I:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	aY = m.G1
	if aY == 0 {
		goto L
	}
	ad = G
	ae = N
	af = O
	ag = P
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
	Q = ad
O:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	a3 = m.G1
	if a3 == 0 {
		goto R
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
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c = am
	l = an
	n = ap
	R = ao
	goto e
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = y
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = w
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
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
	f = aw
	goto g
h:
	g = R
	goto i
j:
	if g != 0 {
		k = c
		r = l
		s = n
		t = g
		goto c
	}
	if c&3 != 0 {
		k = c
		r = l
		s = n
		t = g
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 != 12 {
		k = c
		r = l
		s = n
		t = g
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = S & -2
	I = T
	h = S
	e = T
	goto k
l:
	B = I
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27705592 {
		V = B
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if J != 0 {
		B = J
		goto S
	}
	K = J
	goto m
n:
	m.StepsLeft = b - 1
	Fn5081(m, e, 27705592)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		u = c
		v = K
		w = h
		x = e
		y = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	W = c + 20
	if h&1 == 0 {
		goto T
	}
	i = W
U:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C&1 == 0 {
		ac = i
		N = C
		O = h
		P = e
		goto G
	}
	if C&64 != 0 {
		ad = i
		ae = C
		af = h
		ag = e
		goto M
	}
	o = i + 20
	j = -2
	if o == 0 {
		d = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aG == 0 {
		d = j
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if aH == 0 {
		d = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if D == 0 {
		d = j
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI != o {
		d = j
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if 31 < uint32(X-16180) {
		d = j
		goto a
	}
	if X != 16193 {
		d = 0
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+64))
	d = base.B2i32(aJ == 0)
a:
	p = i
	E = 6
	q = d
	goto s
T:
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	i = aF
	goto U
t:
	switch q {
	case 0:
		Z = p
		goto y
	case 1:
		ab = p
		L = E
		goto B
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+44))
	F = aL
	goto u
v:
	m.StepsLeft = b - 1
	Fn1888(m, q, F)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aN = m.G1
	if aN == Y {
		u = F
		v = E
		w = q
		x = e
		y = Y
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aa = E
	goto A
C:
	m.StepsLeft = b
	return L
D:
	m.StepsLeft = b - 1
	Fn5082(m, k, 25238049)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		u = k
		v = r
		w = s
		x = t
		y = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aV = *(*int32)(unsafe.Add(a, _consts[38]))
	G = aV
	goto I
J:
	m.StepsLeft = b - 1
	Fn5041(m, G, 25169620, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		u = G
		v = N
		w = O
		x = P
		y = 3
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a0 = *(*int32)(unsafe.Add(a, _consts[39]))
	Q = a0
	goto O
P:
	m.StepsLeft = b - 1
	Fn5041(m, Q, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		u = Q
		v = ae
		w = af
		x = ag
		y = 4
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1891(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, az, aA, aB, aC, aD, n, aE, aF, aG, aH, c, U, V, o, aI int32
	var aJ, aK, aL, aM, aN, aO, h, aP, aQ, F, aR, aS, W, G, X, aT int32
	var aU, Y, p, i, aV, Z, aW, aa, q, aX, aY, aZ, a0, a1, H, a2 int32
	var a3, a4, r, I, ab, a5, a6, a7, a8, a9, ba, bb, ac, bc, bd, J int32
	var be, ad, ae, bf, bg, af, bh, bi, bj, bk, bl, bm, bn, K, bo, bp int32
	var bq, ag, br, L, bs, e, bt, ah, j, s, bu, ai, bv, bw, t, bx int32
	var N, by, u, v, O, bz, aj, bA, bB, w, ak, bC, bD, al, bE, am int32
	var an, ao, k, P, x, bF, bG, bH, y, bI, ap, bJ, bK, bL, bM, bN int32
	var aq, bO, bP, f, g, bQ, bR, bS, bT, bU, bV, bW, ar, bX, as, bY int32
	var bZ, at, b0, b1, b2, b3, b4, b5, b6, b7, au, b8, b9, ca, cb, d int32
	var Q, R, cc, S, cd, av, T, aw, ce, cf, ax, cg, ch, ci, cj, ay int32
	var z, ck, A, B, C, D, cl, cm, cn, co, cp, cq, E, cr, cs, ct int32
	_ = ch
	l = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	c = l0
	U = l
	V = l
	o = l
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	h = l
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	F = U
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	p = F
	i = V
n:
	aV = m.G1
	if i != 0 {
		goto o
	}
	Z = 1
p:
	if Z != 0 {
		goto q
	}
	e = p
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	j = i
	s = o
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	u = e
	v = j
	O = s
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	an = u
	ao = v
z:
	k = an
	P = ao
	x = O
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
	y = P
C:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	d = k
	Q = y
	R = x
d:
	cc = m.G1
	if cc == 0 {
		goto F
	}
	ax = Q
G:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	cj = m.G1
	if cj != 0 {
		goto J
	}
	ay = 2
K:
	z = ay
c:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aE
	U = aH
	V = aF
	o = aG
	goto h
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = D
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	m.StepsLeft = b
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	h = aO
	goto j
k:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	F = aQ & 20
	goto l
m:
	if F == 0 {
		goto M
	}
N:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = Y
	i = base.B2i32(Y != 2)
	goto n
M:
	aS = m.G0
	W = 16
	G = aS - W
	m.G0 = G
	m.StepsLeft = b - 1
	X = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = X
	aT = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	aU = Fn10786(m, aT)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + W
	if aU != 0 {
		z = 2
		goto c
	}
	goto N
o:
	Z = aV
	goto p
q:
	aW = m.G1
	aa = 0
	if base.B2i32(aW == aa)|base.B2i32(h == aa) != 0 {
		goto O
	}
	L = p
P:
	bs = m.G1
	if bs == 0 {
		d = L
		Q = i
		R = o
		goto d
	}
	e = L
	goto r
O:
	q = 0
	aX = m.G1
	if aX == 2 {
		goto Q
	}
	r = q
	I = q
	ab = q
R:
	a5 = m.G1
	if a5 == 2 {
		goto S
	}
	ac = q
T:
	bc = m.G1
	if bc == 0 {
		goto U
	}
	J = ab
V:
	be = m.G1
	ad = 0
	if base.B2i32(be == ad)|base.B2i32(ac == ad) != 0 {
		goto W
	}
	af = r
X:
	bh = m.G1
	if bh == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = m.G1
	if br == 1 {
		A = p
		B = i
		C = o
		D = 0
		goto b
	}
	L = ag
	goto P
Q:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	r = a2
	I = a3
	ab = a4
	goto R
Z:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ae
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(K))) = r
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	ag = 0
	goto e
S:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ac = bb
	goto T
U:
	bd = *(*int32)(unsafe.Add(a, _consts[21]))
	J = bd
	goto V
W:
	ae = 0
	m.StepsLeft = b - 1
	bf = Fn9509(m, J, r, I, ae)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto Z
	}
	af = bf
	goto X
Y:
	ag = af
	goto e
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = ah
	s = base.B2i32(ah == 0)
	goto t
u:
	if s != 0 {
		k = e
		P = j
		x = s
		goto A
	}
	ai = e + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bv&32 != 0 {
		goto aa
	}
	t = ai
ab:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = bx - j
	if N != 0 {
		goto ac
	}
ad:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = N
	v = by
	O = t
	goto v
aa:
	bw = *(*int32)(unsafe.Add(a, uint32(ai)))
	t = bw
	goto ab
ac:
	base.MemoryCopy(m, t, j+t, N)
	goto ad
w:
	m.StepsLeft = b - 1
	Fn9519(m, v, u)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bA = m.G1
	if bA == aj {
		A = u
		B = v
		C = O
		D = aj
		goto b
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = w + 16
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if bC&32 != 0 {
		goto ae
	}
	al = ak
af:
	bE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	am = al + bE
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	an = w
	ao = am
	goto z
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bD
	goto af
B:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bG&32 != 0 {
		d = k
		Q = P
		R = x
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, _consts[21]))
	y = bH
	goto C
D:
	ap = 0
	bJ = m.G1
	if bJ == 2 {
		goto ag
	}
	f = k
	g = y
ah:
	bQ = m.G1
	if bQ == 2 {
		goto ai
	}
	ar = ap
aj:
	bX = m.G1
	if bX != 0 {
		goto ak
	}
	as = base.B2i32(f == 0)
al:
	bY = m.G1
	if bY == 0 {
		goto am
	}
an:
	bZ = m.G1
	at = 0
	if base.B2i32(bZ == at)|base.B2i32(ar == at) != 0 {
		goto ao
	}
a:
	b1 = m.G1
	if b1 == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cb = m.G1
	if cb == 1 {
		A = k
		B = y
		C = x
		D = 2
		goto b
	}
	goto E
ag:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	bP = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	f = bO
	g = bP
	goto ah
ap:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(au))) = f
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	goto f
ai:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ar = bW
	goto aj
ak:
	as = ap
	goto al
am:
	if as != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = g
	if g == 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5611(m, f, g)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ap
	}
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S & -33
	if S&16 != 0 {
		z = d
		goto c
	}
	cd = m.G0
	av = 16
	T = cd - av
	m.G0 = T
	m.StepsLeft = b - 1
	aw = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aw
	ce = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	cf = Fn10786(m, ce)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + av
	if base.B2i32(cf != 0) == 0 {
		z = d
		goto c
	}
	ax = S
	goto G
H:
	m.StepsLeft = b - 1
	ch = Fn11038(m, d)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		A = d
		B = ax
		C = R
		D = 3
		goto b
	}
	goto I
J:
	ay = d
	goto K
L:
	m.StepsLeft = b
	return z
}
func Fn1912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cO, cP, cQ, cR, cS, x, cT, cU, cV, cW, cX, cY, f, g, k int32
	var be, bf, as, cZ, c0, c1, c2, c3, c4, c5, y, c6, c7, bg, c8, T int32
	var i, c9, bh, at, da, bi, db, dc, bj, au, U, dd, bk, de, df, o int32
	var V, dg, dh, av, bl, bm, bn, di, aw, dj, ax, bo, bp, dk, dl, ay int32
	var bq, br, bs, dm, dn, bt, z, u, A, az, bu, bv, v, bw, bx, by int32
	var bz, bA, do, W, E, h, dp, F, dq, G, dr, H, I, ds, bB, dt int32
	var X, du, dv, dw, dx, bC, dy, Y, dz, dA, dB, dC, bD, dD, Z, dE int32
	var dF, dG, dH, bE, dI, aa, dJ, dK, dL, dM, bF, bG, bH, bI, w, bJ int32
	var bK, bL, bM, dN, dO, dP, dQ, dR, bN, c, d, e, dS, bO, dT, bP int32
	var dU, bQ, dV, bR, dW, bS, dX, bT, dY, bU, dZ, bV, d0, bW, d1, bX int32
	var d2, bY, d3, bZ, d4, b0, d5, b1, d6, b2, d7, b3, d8, b4, d9, b5 int32
	var ea, b6, eb, aA, aB, ab, aC, l, b7, ec, q, p, ed, n, b8, ee int32
	var ef, b9, eg, eh, ca, ei, ej, cb, ek, el, cc, em, en, cd, eo, ep int32
	var ce, cf, eq, er, cg, ch, aD, ac, r, s, es, et, aE, eu, ci, ev int32
	var aF, ew, ex, aG, ey, ez, aH, eA, eB, aI, eC, eD, aJ, eE, eF, t int32
	var cj, aK, ck, eG, cl, aL, cm, eH, eI, eJ, ad, ae, aM, af, eK, aN int32
	var eL, eM, eN, eO, eP, B, eQ, eR, eS, eT, eU, eV, aO, aP, aQ, aR int32
	var cn, co, eW, eX, eY, eZ, e0, e1, e2, cp, e3, e4, aS, cq, aT, aU int32
	var e5, cr, e6, e7, e8, e9, fa, fb, fc, fd, fe, C, ff, fg, fh, cs int32
	var fi, fj, aV, ct, aW, aX, fk, ag, fl, fm, fn, fo, fp, ah, fq, fr int32
	var fs, ft, j, cu, cv, cw, fu, fv, fw, fx, fy, fz, fA, J, fB, fC int32
	var cx, cy, aY, aZ, K, fD, a0, cz, fE, a1, a2, fF, cA, fG, fH, a3 int32
	var fI, fJ, fK, ai, aj, fL, a4, fM, fN, cB, fO, fP, fQ, fR, ak, al int32
	var fS, fT, fU, a5, fV, fW, fX, a6, a7, fY, cC, fZ, f0, f1, am, an int32
	var ao, ap, f2, f3, f4, f5, f6, f7, aq, f8, f9, ga, gb, gc, a8, a9 int32
	var gd, ge, ar, gf, gg, gh, cD, ba, cE, gi, bb, gj, gk, gl, gm, gn int32
	var cF, gp, gq, L, cG, gr, gs, gt, gu, gv, gw, gx, bc, gy, gz, cH int32
	var N, cI, gA, gB, cJ, gC, gD, gE, gF, bd, gG, cK, gH, gI, cL, cM int32
	var gJ, gK, gL, gM, gN, gO, cN, gP, gQ, gR, gS, gT, O, P, Q, R int32
	var gU, gV, gW, gX, gY, gZ, D, g0, g1, g2 int32
	_, _ = e6, fZ
	S = 0
	cO = m.G1
	if cO == 2 {
		goto l
	}
	f = l0
	g = l1
	k = l2
	be = S
	bf = S
	as = S
m:
	cZ = m.G1
	if cZ == 2 {
		goto n
	}
	y = S
o:
	c6 = m.G1
	if c6 == 0 {
		goto p
	}
	T = be
	i = bf
q:
	c9 = m.G1
	if T != 0 {
		goto r
	}
	bh = 1
s:
	at = 0
	da = m.G1
	if base.B2i32(da == at)|base.B2i32(y == at) != 0 {
		goto t
	}
	bi = at
u:
	if bi != 0 {
		goto v
	}
w:
	dc = m.G1
	if dc == 0 {
		goto x
	}
	au = T
	U = as
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	aM = au
	af = U
A:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(y == 1) != 0 {
		goto B
	}
C:
	fj = m.G1
	if fj == 0 {
		goto D
	}
	ct = aM
E:
	aW = ct
	aX = af
F:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(y == 2) != 0 {
		goto G
	}
H:
	gc = m.G1
	if gc == 0 {
		goto I
	}
	a8 = aW
	a9 = aX
J:
	gd = m.G1
	if gd == 0 {
		goto K
	}
	ar = f
L:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(y == 3) != 0 {
		goto M
	}
N:
	gh = m.G1
	if gh == 0 {
		goto O
	}
	cD = ar
	ba = a8
	cE = a9
P:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(y == 4) != 0 {
		goto Q
	}
R:
	gT = m.G1
	if gT == 0 {
		goto S
	}
	m.StepsLeft = b
	return
l:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 24
	cS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	cU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	f = cT
	g = cU
	k = cV
	be = cW
	bf = cX
	as = cY
	goto m
b:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = R
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = O
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = Q
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 24
	m.StepsLeft = b
	return
n:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	y = c5
	goto o
p:
	c7 = m.G0
	bg = c7 - 32
	m.G0 = bg
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	T = c8 & 1
	i = bg
	goto q
r:
	bh = c9
	goto s
t:
	bi = bh
	goto u
v:
	m.StepsLeft = b - 1
	Fn1942(m, f)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		O = f
		P = T
		Q = as
		R = 0
		goto b
	}
	goto w
x:
	bj = 0
	au = base.B2i32(bj < k)
	U = bj
	goto y
z:
	if au == 0 {
		goto T
	}
U:
	df = *(*int32)(unsafe.Add(a, uint32(f)+112))
	o = 0
	if g == o {
		goto V
	}
	V = df ^ -1
	if 23 <= uint32(k) {
		goto W
	}
	aA = V
	aB = g
	ab = k
X:
	if 8 <= uint32(ab) {
		goto Y
	}
	ac = aA
	r = aB
	s = ab
Z:
	if s == 0 {
		t = ac
		goto a
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	et = *(*int32)(unsafe.Add(a, uint32((es^ac)&255<<2)+uint32(_consts[40])))
	aE = et ^ int32(uint32(ac)>>8)
	if s == 1 {
		t = aE
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ci = 2
	ev = *(*int32)(unsafe.Add(a, uint32((eu^aE)&255<<(uint(ci)%32))+uint32(_consts[40])))
	aF = ev ^ int32(uint32(aE)>>8)
	if s == ci {
		t = aF
		goto a
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	ex = *(*int32)(unsafe.Add(a, uint32((ew^aF)&255<<2)+uint32(_consts[40])))
	aG = ex ^ int32(uint32(aF)>>8)
	if s == 3 {
		t = aG
		goto a
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	ez = *(*int32)(unsafe.Add(a, uint32((ey^aG)&255<<2)+uint32(_consts[40])))
	aH = ez ^ int32(uint32(aG)>>8)
	if s == 4 {
		t = aH
		goto a
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	eB = *(*int32)(unsafe.Add(a, uint32((eA^aH)&255<<2)+uint32(_consts[40])))
	aI = eB ^ int32(uint32(aH)>>8)
	if s == 5 {
		t = aI
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	eD = *(*int32)(unsafe.Add(a, uint32((eC^aI)&255<<2)+uint32(_consts[40])))
	aJ = eD ^ int32(uint32(aI)>>8)
	if s == 6 {
		t = aJ
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	eF = *(*int32)(unsafe.Add(a, uint32((eE^aJ)&255<<2)+uint32(_consts[40])))
	t = eF ^ int32(uint32(aJ)>>8)
a:
	cj = t ^ -1
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = cj
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = 0
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = int32(uint32(aK)>>6) & 2
	if aK&16 == ck {
		goto ab
	}
	ad = aK
	ae = U
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ae
	if ad&64 != 0 {
		a8 = ad
		a9 = ae
		goto J
	}
	aM = ad
	af = ae
	goto A
T:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	de = base.B2i32(bk&128 == 0)
	if bk&128 == 0 {
		aW = de
		aX = U
		goto F
	}
	goto U
V:
	cj = 0
	goto aa
W:
	if g&3 == 0 {
		z = V
		u = g
		A = k
		goto d
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dh = *(*int32)(unsafe.Add(a, uint32((dg^V)&255<<2)+uint32(_consts[40])))
	av = dh ^ int32(uint32(V)>>8)
	bl = 1
	bm = g + bl
	bn = k - bl
	if bn == 0 {
		goto f
	}
	if bm&3 == 0 {
		goto f
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aw = 2
	dj = *(*int32)(unsafe.Add(a, uint32((di^av)&255<<(uint(aw)%32))+uint32(_consts[40])))
	ax = dj ^ int32(uint32(av)>>8)
	bo = g + aw
	bp = k - aw
	if bp == 0 {
		goto g
	}
	if bo&3 == 0 {
		goto g
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	dl = *(*int32)(unsafe.Add(a, uint32((dk^ax)&255<<2)+uint32(_consts[40])))
	ay = dl ^ int32(uint32(ax)>>8)
	bq = 3
	br = g + bq
	bs = k - bq
	if bs == 0 {
		goto h
	}
	if br&3 == 0 {
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	dn = *(*int32)(unsafe.Add(a, uint32((dm^ay)&255<<2)+uint32(_consts[40])))
	bt = 4
	z = dn ^ int32(uint32(ay)>>8)
	u = g + bt
	A = k - bt
d:
	az = base.I32_div_u_s(A, int32(20))
	bu = az - 1
	if bu == 0 {
		goto ad
	}
	bv = z
	v = u
	bw = o
	bx = o
	by = o
	bz = o
	bA = bu
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	W = do ^ bv
	E = 22
	h = 1020
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(E)%32))&h)+uint32(_consts[41])))
	F = 14
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(F)%32))&h)+uint32(_consts[42])))
	G = 6
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(G)%32))&h)+uint32(_consts[43])))
	H = 255
	I = 2
	ds = *(*int32)(unsafe.Add(a, uint32(W&H<<(uint(I)%32))+uint32(_consts[44])))
	bB = dp ^ (dq ^ (dr ^ ds))
	dt = *(*int32)(unsafe.Add(a, uint32(v+16)))
	X = dt ^ bz
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(E)%32))&h)+uint32(_consts[41])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(F)%32))&h)+uint32(_consts[42])))
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(G)%32))&h)+uint32(_consts[43])))
	dx = *(*int32)(unsafe.Add(a, uint32(X&H<<(uint(I)%32))+uint32(_consts[44])))
	bC = du ^ (dv ^ (dw ^ dx))
	dy = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Y = dy ^ by
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(E)%32))&h)+uint32(_consts[41])))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(F)%32))&h)+uint32(_consts[42])))
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(G)%32))&h)+uint32(_consts[43])))
	dC = *(*int32)(unsafe.Add(a, uint32(Y&H<<(uint(I)%32))+uint32(_consts[44])))
	bD = dz ^ (dA ^ (dB ^ dC))
	dD = *(*int32)(unsafe.Add(a, uint32(v+8)))
	Z = dD ^ bw
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(E)%32))&h)+uint32(_consts[41])))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(F)%32))&h)+uint32(_consts[42])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(G)%32))&h)+uint32(_consts[43])))
	dH = *(*int32)(unsafe.Add(a, uint32(Z&H<<(uint(I)%32))+uint32(_consts[44])))
	bE = dE ^ (dF ^ (dG ^ dH))
	dI = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aa = dI ^ bx
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(E)%32))&h)+uint32(_consts[41])))
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(F)%32))&h)+uint32(_consts[42])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(G)%32))&h)+uint32(_consts[43])))
	dM = *(*int32)(unsafe.Add(a, uint32(aa&H<<(uint(I)%32))+uint32(_consts[44])))
	bF = dJ ^ (dK ^ (dL ^ dM))
	bG = bA - 1
	if bG != 0 {
		bv = bB
		v = v + 20
		bw = bE
		bx = bF
		by = bD
		bz = bC
		bA = bG
		goto ae
	}
	bH = 20
	bI = bB
	w = u + az*bH - bH
	bJ = bE
	bK = bF
	bL = bD
	bM = bC
af:
	dN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	bN = dR ^ bI
	c = 8
	d = 255
	e = 2
	dS = *(*int32)(unsafe.Add(a, uint32(bN&d<<(uint(e)%32))+uint32(_consts[40])))
	bO = int32(uint32(bN)>>(uint(c)%32)) ^ dS
	dT = *(*int32)(unsafe.Add(a, uint32(bO&d<<(uint(e)%32))+uint32(_consts[40])))
	bP = int32(uint32(bO)>>(uint(c)%32)) ^ dT
	dU = *(*int32)(unsafe.Add(a, uint32(bP&d<<(uint(e)%32))+uint32(_consts[40])))
	bQ = int32(uint32(bP)>>(uint(c)%32)) ^ dU
	dV = *(*int32)(unsafe.Add(a, uint32(bQ&d<<(uint(e)%32))+uint32(_consts[40])))
	bR = dQ ^ (dV ^ bK) ^ int32(uint32(bQ)>>(uint(c)%32))
	dW = *(*int32)(unsafe.Add(a, uint32(bR&d<<(uint(e)%32))+uint32(_consts[40])))
	bS = int32(uint32(bR)>>(uint(c)%32)) ^ dW
	dX = *(*int32)(unsafe.Add(a, uint32(bS&d<<(uint(e)%32))+uint32(_consts[40])))
	bT = int32(uint32(bS)>>(uint(c)%32)) ^ dX
	dY = *(*int32)(unsafe.Add(a, uint32(bT&d<<(uint(e)%32))+uint32(_consts[40])))
	bU = int32(uint32(bT)>>(uint(c)%32)) ^ dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bU&d<<(uint(e)%32))+uint32(_consts[40])))
	bV = dP ^ (dZ ^ bJ) ^ int32(uint32(bU)>>(uint(c)%32))
	d0 = *(*int32)(unsafe.Add(a, uint32(bV&d<<(uint(e)%32))+uint32(_consts[40])))
	bW = int32(uint32(bV)>>(uint(c)%32)) ^ d0
	d1 = *(*int32)(unsafe.Add(a, uint32(bW&d<<(uint(e)%32))+uint32(_consts[40])))
	bX = int32(uint32(bW)>>(uint(c)%32)) ^ d1
	d2 = *(*int32)(unsafe.Add(a, uint32(bX&d<<(uint(e)%32))+uint32(_consts[40])))
	bY = int32(uint32(bX)>>(uint(c)%32)) ^ d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bY&d<<(uint(e)%32))+uint32(_consts[40])))
	bZ = dO ^ (d3 ^ bL) ^ int32(uint32(bY)>>(uint(c)%32))
	d4 = *(*int32)(unsafe.Add(a, uint32(bZ&d<<(uint(e)%32))+uint32(_consts[40])))
	b0 = int32(uint32(bZ)>>(uint(c)%32)) ^ d4
	d5 = *(*int32)(unsafe.Add(a, uint32(b0&d<<(uint(e)%32))+uint32(_consts[40])))
	b1 = int32(uint32(b0)>>(uint(c)%32)) ^ d5
	d6 = *(*int32)(unsafe.Add(a, uint32(b1&d<<(uint(e)%32))+uint32(_consts[40])))
	b2 = int32(uint32(b1)>>(uint(c)%32)) ^ d6
	d7 = *(*int32)(unsafe.Add(a, uint32(b2&d<<(uint(e)%32))+uint32(_consts[40])))
	b3 = dN ^ (d7 ^ bM) ^ int32(uint32(b2)>>(uint(c)%32))
	d8 = *(*int32)(unsafe.Add(a, uint32(b3&d<<(uint(e)%32))+uint32(_consts[40])))
	b4 = int32(uint32(b3)>>(uint(c)%32)) ^ d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b4&d<<(uint(e)%32))+uint32(_consts[40])))
	b5 = int32(uint32(b4)>>(uint(c)%32)) ^ d9
	ea = *(*int32)(unsafe.Add(a, uint32(b5&d<<(uint(e)%32))+uint32(_consts[40])))
	b6 = int32(uint32(b5)>>(uint(c)%32)) ^ ea
	eb = *(*int32)(unsafe.Add(a, uint32(b6&d<<(uint(e)%32))+uint32(_consts[40])))
	aA = int32(uint32(b6)>>(uint(c)%32)) ^ eb
	aB = w + 20
	ab = A + az*-20
	goto X
f:
	z = av
	u = bm
	A = bn
	goto d
g:
	z = ax
	u = bo
	A = bp
	goto d
h:
	z = ay
	u = br
	A = bs
	goto d
ad:
	bI = z
	w = u
	bJ = o
	bK = o
	bL = o
	bM = o
	goto af
Y:
	aC = aA
	l = aB
	b7 = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	q = 255
	p = 2
	ed = *(*int32)(unsafe.Add(a, uint32((ec^aC)&q<<(uint(p)%32))+uint32(_consts[40])))
	n = 8
	b8 = ed ^ int32(uint32(aC)>>(uint(n)%32))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	ef = *(*int32)(unsafe.Add(a, uint32((ee^b8)&q<<(uint(p)%32))+uint32(_consts[40])))
	b9 = int32(uint32(b8)>>(uint(n)%32)) ^ ef
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l+p))))
	eh = *(*int32)(unsafe.Add(a, uint32((eg^b9)&q<<(uint(p)%32))+uint32(_consts[40])))
	ca = int32(uint32(b9)>>(uint(n)%32)) ^ eh
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	ej = *(*int32)(unsafe.Add(a, uint32((ei^ca)&q<<(uint(p)%32))+uint32(_consts[40])))
	cb = int32(uint32(ca)>>(uint(n)%32)) ^ ej
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	el = *(*int32)(unsafe.Add(a, uint32((ek^cb)&q<<(uint(p)%32))+uint32(_consts[40])))
	cc = int32(uint32(cb)>>(uint(n)%32)) ^ el
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	en = *(*int32)(unsafe.Add(a, uint32((em^cc)&q<<(uint(p)%32))+uint32(_consts[40])))
	cd = int32(uint32(cc)>>(uint(n)%32)) ^ en
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	ep = *(*int32)(unsafe.Add(a, uint32((eo^cd)&q<<(uint(p)%32))+uint32(_consts[40])))
	ce = int32(uint32(cd)>>(uint(n)%32)) ^ ep
	cf = 7
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l+cf))))
	er = *(*int32)(unsafe.Add(a, uint32((eq^ce)&q<<(uint(p)%32))+uint32(_consts[40])))
	cg = int32(uint32(ce)>>(uint(n)%32)) ^ er
	ch = l + n
	aD = b7 - n
	if uint32(cf) < uint32(aD) {
		aC = cg
		l = ch
		b7 = aD
		goto ag
	}
	ac = cg
	r = ch
	s = aD
	goto Z
ab:
	eG = m.G0
	cl = 16
	aL = eG - cl
	m.G0 = aL
	m.StepsLeft = b - 1
	cm = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cm
	eH = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	m.StepsLeft = b - 1
	eI = Fn10786(m, eH)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + cl
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = eJ
	ae = base.B2i32(base.B2i32(eI != 0) != 0)
	goto ac
B:
	aN = 0
	eL = m.G1
	if eL == 2 {
		goto ah
	}
	aO = 1192
	aP = i
	aQ = 1193
	aR = i
	cn = aN
	co = aN
ai:
	eW = m.G1
	if eW == 2 {
		goto aj
	}
	cp = aN
ak:
	e3 = m.G1
	if e3 == 0 {
		goto al
	}
	aT = cn
	aU = co
am:
	e5 = m.G1
	cr = 0
	if base.B2i32(e5 == cr)|base.B2i32(cp == cr) != 0 {
		goto an
	}
ao:
	e8 = m.G1
	if e8 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cs = 1
	fi = m.G1
	if fi == cs {
		O = f
		P = aM
		Q = af
		R = cs
		goto b
	}
	goto C
ah:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 24
	eP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(B)))
	eR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aO = eQ
	aP = eR
	aQ = eS
	aR = eT
	cn = eV
	co = eU
	goto ai
aq:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aT
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 24
	goto i
aj:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cp = e2
	goto ak
al:
	e4 = m.G0
	aS = e4 - 16
	m.G0 = aS
	m.StepsLeft = b - 1
	cq = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = cq
	aT = cq
	aU = aS
	goto am
an:
	m.StepsLeft = b - 1
	e6 = Fn5258(m, aT, aO, aP, aQ, aR)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto aq
	}
	goto ao
ap:
	m.G0 = aU + 16
	goto i
D:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aV != 0 {
		cD = f
		ba = aV
		cE = af
		goto P
	}
	ct = aV
	goto E
G:
	ag = 0
	fl = m.G1
	if fl == 2 {
		goto ar
	}
	j = f
	cu = ag
	cv = ag
	cw = ag
as:
	fu = m.G1
	if fu == 2 {
		goto at
	}
	J = ag
au:
	fB = m.G1
	if fB == 0 {
		goto av
	}
	aY = cu
	aZ = cv
	K = cw
aw:
	fD = m.G1
	if fD == 0 {
		goto ax
	}
	a1 = aY
	a2 = aZ
ay:
	fF = m.G1
	cA = 0
	if base.B2i32(fF == cA)|base.B2i32(J == cA) != 0 {
		goto az
	}
	a3 = a1
aA:
	fI = m.G1
	if fI == 0 {
		goto aB
	}
	ai = a3
	aj = a2
aC:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(J == 1) != 0 {
		goto aD
	}
	cB = ai
aE:
	fO = m.G1
	if fO == 0 {
		goto aF
	}
	ak = cB
	al = aj
aG:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(J == 2) != 0 {
		goto aH
	}
	a5 = ak
aI:
	fV = m.G1
	if fV == 0 {
		goto aJ
	}
	a6 = j
	a7 = a5
aK:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(J == 3) != 0 {
		goto aL
	}
c:
	f1 = m.G1
	if f1 == 0 {
		goto aM
	}
j:
	gb = m.G1
	if gb == 1 {
		O = f
		P = aW
		Q = aX
		R = 2
		goto b
	}
	goto H
ar:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 16
	fp = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(ah)))
	fr = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	j = fq
	cu = ft
	cv = fr
	cw = fs
	goto as
e:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = ap
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = K
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	goto j
at:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	J = fA
	goto au
av:
	fC = m.G0
	cx = fC - 16
	m.G0 = cx
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = cy
	aZ = base.B2i32(cy == 2)
	K = cx
	goto aw
ax:
	if aZ != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	fE = base.B2i32(cz <= a0)
	if cz <= a0 {
		goto c
	}
	a1 = fE
	a2 = a0
	goto ay
az:
	m.StepsLeft = b - 1
	fG = Fn1891(m, j)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		am = j
		an = a1
		ao = a2
		ap = 0
		goto e
	}
	a3 = fG
	goto aA
aB:
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+80))
	*(*int32)(unsafe.Add(a, uint32(K))) = a3
	fK = *(*int32)(unsafe.Add(a, _consts[45]))
	ai = fK
	aj = fJ
	goto aC
aD:
	a4 = 1
	m.StepsLeft = b - 1
	fM = Fn10839(m, aj, ai, a4, K)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == a4 {
		am = j
		an = ai
		ao = aj
		ap = a4
		goto e
	}
	cB = fM
	goto aE
aF:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if fP&128 == 0 {
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[46]))
	fR = *(*int32)(unsafe.Add(a, uint32(j)+80))
	ak = fR
	al = fQ
	goto aG
aH:
	m.StepsLeft = b - 1
	fT = Fn10987(m, ak, al)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		am = j
		an = ak
		ao = al
		ap = 2
		goto e
	}
	a5 = fT
	goto aI
aJ:
	if a5 == 0 {
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, _consts[46]))
	fX = *(*int32)(unsafe.Add(a, uint32(j)+80))
	a6 = fX
	a7 = fW
	goto aK
aL:
	cC = 0
	m.StepsLeft = b - 1
	fZ = Fn10839(m, a6, a7, cC, cC)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		am = a6
		an = a7
		ao = al
		ap = 3
		goto e
	}
	goto c
aM:
	m.G0 = K + 16
	goto j
I:
	m.G0 = i + 32
	m.StepsLeft = b
	return
K:
	ge = *(*int32)(unsafe.Add(a, _consts[39]))
	ar = ge
	goto L
M:
	m.StepsLeft = b - 1
	Fn5041(m, ar, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		O = ar
		P = a8
		Q = a9
		R = 3
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bb = 0
	gj = m.G1
	if gj == 2 {
		goto aN
	}
	L = ba
	cG = bb
aO:
	gr = m.G1
	if gr == 2 {
		goto aP
	}
	bc = bb
aQ:
	gy = m.G1
	if gy == 0 {
		goto aR
	}
	N = cG
	cI = bb
aS:
	gA = m.G1
	if gA == 0 {
		goto aT
	}
aU:
	gB = m.G1
	cJ = 0
	if base.B2i32(gB == cJ)|base.B2i32(bc == cJ) != 0 {
		goto aV
	}
aW:
	gD = m.G1
	if gD == 0 {
		goto aX
	}
aY:
	gE = m.G1
	if gE == 0 {
		goto aZ
	}
	bd = N
a0:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(bc == 1) != 0 {
		goto a1
	}
a2:
	gI = m.G1
	if gI == 0 {
		goto a3
	}
a4:
	gS = m.G1
	if gS == 1 {
		O = cD
		P = ba
		Q = cE
		R = 4
		goto b
	}
	goto R
aN:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 8
	gn = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cF)))
	gq = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	L = gp
	cG = gq
	goto aO
k:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cM
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = L
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = cL
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	goto a4
aP:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bc = gx
	goto aQ
aR:
	gz = m.G0
	cH = gz - 16
	m.G0 = cH
	N = cH
	cI = base.B2i32(4294967287 < uint32(L-9))
	goto aS
aT:
	if cI != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5071(m, 25295301, N)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		cL = N
		cM = 0
		goto k
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	gF = Fn5225(m)
	a = m.M
	b = m.StepsLeft
	bd = gF
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5250(m, bd, L)
	a = m.M
	b = m.StepsLeft
	cK = 1
	gH = m.G1
	if gH == cK {
		cL = bd
		cM = cK
		goto k
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1941(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a2, a3, a4, a5, a6, H, a7, a8, a9, c, aj, ak, ba, bb, bc int32
	var bd, be, bf, bg, f, bh, bi, bj, al, am, d, s, an, ao, bk, ap int32
	var bl, bm, bn, aq, t, bo, ar, bp, as, I, at, bq, br, bs, au, av int32
	var n, bt, aw, bu, J, bv, bw, bx, by, bz, g, bA, bB, bC, bD, bE int32
	var bF, K, L, N, u, ax, ay, bG, bH, bI, bJ, bK, bL, bM, az, bN int32
	var bO, O, aA, P, Q, bP, aB, bQ, bR, aC, bS, bT, bU, bV, bW, bX int32
	var bY, h, bZ, b0, b1, aD, aE, b2, aF, b3, aG, b4, aH, R, b5, b6 int32
	var b7, b8, aI, S, b9, v, ca, cb, cc, cd, ce, w, cf, cg, ch, ci int32
	var e, aJ, aK, aL, cj, ck, cl, cm, cn, co, cp, o, cq, cr, aM, aN int32
	var T, U, p, cs, V, aO, ct, W, X, cu, aP, cv, cw, Y, cx, cy int32
	var cz, x, y, cA, Z, cB, cC, aQ, cD, cE, cF, cG, z, A, cH, cI int32
	var cJ, aa, cK, cL, cM, ab, ac, cN, aR, cO, cP, cQ, B, C, D, E int32
	var cR, cS, cT, cU, cV, cW, F, cX, cY, cZ, c0, c1, ad, c2, c3, G int32
	var c4, c5, c6, aS, ae, c7, af, c8, c9, da, db, dc, aT, dd, de, q int32
	var aU, df, dg, dh, di, dj, dk, dl, ag, dm, dn, aV, r, aW, do, dp int32
	var aX, dq, dr, ds, dt, ah, du, aY, dv, dw, aZ, a0, dx, dy, dz, dA int32
	var dB, dC, a1, dD, dE, dF, dG, dH, i, j, k, dI, dJ, dK, dL, dM int32
	var dN, ai, dO, dP, dQ int32
	_ = cO
	l = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	c = l0
	aj = l
	ak = l
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	f = l
j:
	bh = m.G1
	bi = m.G1
	if bi != 0 {
		goto k
	}
	bj = m.G0
	al = bj - 32
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	d = al
	s = am
	an = am & 256
l:
	if an != 0 {
		goto m
	}
	ao = 1
n:
	if ao != 0 {
		goto o
	}
	t = s
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	n = t
r:
	bt = m.G1
	if n != 0 {
		goto s
	}
	aw = 1
t:
	if aw != 0 {
		goto u
	}
	ad = n
v:
	c2 = m.G1
	if c2 == 0 {
		goto w
	}
	G = c
x:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 4) != 0 {
		goto y
	}
z:
	c6 = m.G1
	if c6 == 0 {
		goto A
	}
	aS = G
	ae = ad
B:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 5) != 0 {
		goto C
	}
D:
	dH = m.G1
	if dH == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c = a7
	aj = a9
	ak = a8
	goto h
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = k
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = i
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = d
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	m.StepsLeft = b
	return 0
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	f = bg
	goto j
k:
	d = aj
	s = ak
	an = l
	goto l
m:
	ao = bh
	goto n
o:
	bk = m.G1
	ap = 0
	if base.B2i32(bk == ap)|base.B2i32(f == ap) != 0 {
		goto F
	}
G:
	bm = m.G1
	if bm != 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bn
I:
	t = aq
	goto p
F:
	m.StepsLeft = b - 1
	Fn1942(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		i = c
		j = s
		k = 0
		goto a
	}
	goto G
H:
	aq = s
	goto I
q:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25404089
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if t&16 == ar {
		goto J
	}
	au = t
	av = l
K:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = av
	n = au & 64
	goto r
J:
	bp = m.G0
	as = 16
	I = bp - as
	m.G0 = I
	m.StepsLeft = b - 1
	at = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = at
	bq = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	br = Fn10786(m, bq)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + as
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	au = bs
	av = base.B2i32(base.B2i32(br != 0) != 0)
	goto K
s:
	aw = bt
	goto t
u:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	aF = n
M:
	b3 = m.G1
	if b3 == 0 {
		goto N
	}
	R = aF
O:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
Q:
	b7 = m.G1
	if b7 == 0 {
		goto R
	}
	S = R
S:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
U:
	c1 = m.G1
	if c1 == 0 {
		goto V
	}
	ad = S
	goto v
L:
	J = 0
	bv = m.G1
	if bv == 2 {
		goto W
	}
	K = 1192
	L = d
	N = 1193
	u = d
	ax = J
	ay = J
X:
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	az = J
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	P = ax
	Q = ay
ab:
	bP = m.G1
	aB = 0
	if base.B2i32(bP == aB)|base.B2i32(az == aB) != 0 {
		goto ac
	}
	aC = u
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = 1
	b2 = m.G1
	if b2 == aE {
		i = c
		j = n
		k = aE
		goto a
	}
	aF = aD
	goto M
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	K = bA
	L = bB
	N = bC
	u = bD
	ax = bF
	ay = bE
	goto X
af:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	aD = 0
	goto d
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	az = bM
	goto Z
aa:
	bO = m.G0
	O = bO - 16
	m.G0 = O
	m.StepsLeft = b - 1
	aA = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aA
	P = aA
	Q = O
	goto ab
ac:
	m.StepsLeft = b - 1
	bQ = Fn5258(m, P, K, L, N, u)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto af
	}
	aC = bQ
	goto ad
ae:
	m.G0 = Q + 16
	aD = aC
	goto d
N:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aG != 0 {
		aS = c
		ae = aG
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	R = aH
	goto O
P:
	m.StepsLeft = b - 1
	Fn1901(m, c, d, 8)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		i = c
		j = R
		k = 2
		goto a
	}
	goto Q
R:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = b8 | 512
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	S = aI
	goto S
T:
	v = 0
	ca = m.G1
	if ca == 2 {
		goto ag
	}
	e = c
	aJ = v
	aK = v
	aL = v
ah:
	cj = m.G1
	if cj == 2 {
		goto ai
	}
	o = v
aj:
	cq = m.G1
	if cq == 0 {
		goto ak
	}
	T = aJ
	U = aK
	p = aL
al:
	cs = m.G1
	if cs == 0 {
		goto am
	}
	W = T
	X = U
an:
	cu = m.G1
	aP = 0
	if base.B2i32(cu == aP)|base.B2i32(o == aP) != 0 {
		goto ao
	}
	Y = W
ap:
	cx = m.G1
	if cx == 0 {
		goto aq
	}
	x = Y
	y = X
ar:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(o == 1) != 0 {
		goto as
	}
	aQ = x
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
	z = aQ
	A = y
av:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(o == 2) != 0 {
		goto aw
	}
	aa = z
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
	ab = e
	ac = aa
az:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(o == 3) != 0 {
		goto aA
	}
b:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
e:
	c0 = m.G1
	if c0 == 1 {
		i = c
		j = S
		k = 3
		goto a
	}
	goto U
ag:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = cf
	aJ = ci
	aK = cg
	aL = ch
	goto ah
c:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = E
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = p
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	goto e
ai:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	o = cp
	goto aj
ak:
	cr = m.G0
	aM = cr - 16
	m.G0 = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = aN
	U = base.B2i32(aN == 2)
	p = aM
	goto al
am:
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ct = base.B2i32(aO <= V)
	if aO <= V {
		goto b
	}
	W = ct
	X = V
	goto an
ao:
	m.StepsLeft = b - 1
	cv = Fn1891(m, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		B = e
		C = W
		D = X
		E = 0
		goto c
	}
	Y = cv
	goto ap
aq:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	cz = *(*int32)(unsafe.Add(a, _consts[45]))
	x = cz
	y = cy
	goto ar
as:
	Z = 1
	m.StepsLeft = b - 1
	cB = Fn10839(m, y, x, Z, p)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == Z {
		B = e
		C = x
		D = y
		E = Z
		goto c
	}
	aQ = cB
	goto at
au:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cE&128 == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, _consts[46]))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+80))
	z = cG
	A = cF
	goto av
aw:
	m.StepsLeft = b - 1
	cI = Fn10987(m, z, A)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		B = e
		C = z
		D = A
		E = 2
		goto c
	}
	aa = cI
	goto ax
ay:
	if aa == 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, _consts[46]))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+80))
	ab = cM
	ac = cL
	goto az
aA:
	aR = 0
	m.StepsLeft = b - 1
	cO = Fn10839(m, ab, ac, aR, aR)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		B = ab
		C = ac
		D = A
		E = 3
		goto c
	}
	goto b
aB:
	m.G0 = p + 16
	goto e
V:
	m.G0 = d + 32
	m.StepsLeft = b
	return 2
w:
	c3 = *(*int32)(unsafe.Add(a, _consts[39]))
	G = c3
	goto x
y:
	m.StepsLeft = b - 1
	Fn5041(m, G, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = G
		j = ad
		k = 4
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	af = 0
	c8 = m.G1
	if c8 == 2 {
		goto aC
	}
	q = ae
	aU = af
aD:
	df = m.G1
	if df == 2 {
		goto aE
	}
	ag = af
aF:
	dm = m.G1
	if dm == 0 {
		goto aG
	}
	r = aU
	aW = af
aH:
	do = m.G1
	if do == 0 {
		goto aI
	}
aJ:
	dp = m.G1
	aX = 0
	if base.B2i32(dp == aX)|base.B2i32(ag == aX) != 0 {
		goto aK
	}
aL:
	dr = m.G1
	if dr == 0 {
		goto aM
	}
aN:
	ds = m.G1
	if ds == 0 {
		goto aO
	}
	ah = r
aP:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ag == 1) != 0 {
		goto aQ
	}
aR:
	dw = m.G1
	if dw == 0 {
		goto aS
	}
aT:
	dG = m.G1
	if dG == 1 {
		i = aS
		j = ae
		k = 5
		goto a
	}
	goto D
aC:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 8
	dc = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(aT)))
	de = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	q = dd
	aU = de
	goto aD
f:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = q
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	goto aT
aE:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ag = dl
	goto aF
aG:
	dn = m.G0
	aV = dn - 16
	m.G0 = aV
	r = aV
	aW = base.B2i32(4294967287 < uint32(q-9))
	goto aH
aI:
	if aW != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5071(m, 25295301, r)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aZ = r
		a0 = 0
		goto f
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	dt = Fn5225(m)
	a = m.M
	b = m.StepsLeft
	ah = dt
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5250(m, ah, q)
	a = m.M
	b = m.StepsLeft
	aY = 1
	dv = m.G1
	if dv == aY {
		aZ = ah
		a0 = aY
		goto f
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1979(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aF, aG, aH, aI, aJ, l, aK, aL, aM, aN, aO, c, X, e, K int32
	var f, aP, aQ, aR, aS, aT, aU, aV, g, aW, aX, x, aY, Y, aZ, a0 int32
	var a1, a2, a3, Z, a4, a5, y, L, a6, a7, a8, a9, ba, bb, bc, bd int32
	var aa, be, bf, ab, bg, bh, bi, bj, bk, bl, bm, ac, bn, bo, bp, ad int32
	var bq, N, br, ae, z, d, bs, af, ag, bt, ah, ai, n, O, h, bu int32
	var A, P, Q, bv, aj, bw, bx, B, by, ak, R, C, S, bz, bA, al int32
	var am, an, ao, D, bB, bC, ap, E, aq, ar, F, T, bD, as, bE, bF int32
	var bG, bH, bI, at, bJ, bK, G, au, bL, bM, bN, bO, bP, bQ, bR, av int32
	var bS, bT, H, bU, aw, U, bV, bW, i, bX, ax, bY, ay, bZ, b0, b1 int32
	var b2, b3, b4, az, b5, b6, b7, aA, b8, V, b9, j, I, o, p, ca int32
	var cb, J, cc, cd, ce, aB, aC, aD, aE, cf, cg, W, ch, ci, cj, q int32
	var r, s, t, u, v, ck, cl, cm, cn, co, cp, w, cq, cr, cs int32
	k = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	c = l0
	X = k
	e = k
	K = k
	f = k
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	g = k
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	x = X
j:
	aY = m.G1
	Y = 0
	if base.B2i32(aY == Y)|base.B2i32(g == Y) != 0 {
		goto k
	}
	N = x
l:
	br = m.G1
	if br == 0 {
		goto m
	}
	z = N
	d = K
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	n = z
	O = e
	h = f
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	Q = O
r:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	B = Q
v:
	by = m.G1
	if by == 0 {
		goto w
	}
	F = c
	T = n
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	V = F
z:
	b9 = m.G1
	if b9 == 0 {
		goto A
	}
	j = V
	I = T
	o = B
	p = h
b:
	ca = m.G1
	if ca == 0 {
		goto B
	}
	J = I
C:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	aB = j
	aC = J
	aD = o
	aE = p
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
	W = aB
I:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	cj = m.G1
	if cj == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aK
	X = aO
	e = aL
	K = aM
	f = aN
	goto f
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = v
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	m.StepsLeft = b
	return 0
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	g = aV
	goto h
i:
	aX = *(*int32)(unsafe.Add(a, _consts[47]))
	x = aX
	goto j
k:
	aZ = m.G1
	if aZ == 2 {
		goto M
	}
	y = c
	L = x
N:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto O
	}
	aa = 0
P:
	if base.B2i32(a6 == 0)|base.B2i32(aa == 0) != 0 {
		goto Q
	}
	ab = y
R:
	bg = m.G1
	if bg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bq = m.G1
	if bq == 1 {
		q = c
		r = x
		s = e
		t = K
		u = f
		v = 0
		goto a
	}
	N = ad
	goto l
M:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	y = a4
	L = a5
	goto N
T:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = L
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	ad = 0
	goto c
O:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	aa = bd
	goto P
Q:
	m.StepsLeft = b - 1
	be = Fn10647(m, y, L, 2)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto T
	}
	ab = be
	goto R
S:
	ad = ab
	goto c
m:
	if N&-3 != 0 {
		goto U
	}
	ae = 27705876
V:
	z = base.B2i32(c == 0)
	d = ae
	goto n
U:
	ae = 27705812
	goto V
o:
	if z != 0 {
		j = c
		I = z
		o = e
		p = f
		goto b
	}
	af = c & 3
	if af != 0 {
		j = c
		I = af
		o = e
		p = f
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = base.B2i32(ag&31 != 12)
	if ag&31 != 12 {
		j = c
		I = bt
		o = e
		p = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = ah & -2
	n = ai
	O = ai
	h = ah
	goto p
q:
	A = O
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == d {
		B = A
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if P != 0 {
		A = P
		goto W
	}
	Q = P
	goto r
s:
	m.StepsLeft = b - 1
	Fn5081(m, n, d)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bw = m.G1
	if bw == aj {
		q = c
		r = n
		s = Q
		t = d
		u = h
		v = aj
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ak = c + 20
	if h&1 == 0 {
		goto X
	}
	C = ak
Y:
	S = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	al = bz - bA
	am = C + 8
	if am != S {
		goto Z
	}
	E = al
aa:
	aq = base.B2i32(1073741823 < uint32(E))
	if aq == 0 {
		goto ab
	}
	F = E
	T = aq
	goto x
X:
	R = *(*int32)(unsafe.Add(a, uint32(ak)))
	if R == 0 {
		aB = R
		aC = n
		aD = B
		aE = h
		goto G
	}
	C = R
	goto Y
Z:
	an = S
	ao = al
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(an)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	ap = bB - bC + ao
	if am != D {
		an = D
		ao = ap
		goto ac
	}
	E = ap
	goto aa
ab:
	ar = 1
	m.StepsLeft = b
	return E<<(uint(ar)%32) | ar
y:
	as = 0
	bE = m.G1
	if bE == 2 {
		goto ad
	}
	G = F
	au = as
ae:
	bL = m.G1
	if bL == 2 {
		goto af
	}
	av = as
ag:
	bS = m.G1
	if bS == 0 {
		goto ah
	}
	H = au
ai:
	bU = m.G1
	aw = 0
	if base.B2i32(bU == aw)|base.B2i32(av == aw) != 0 {
		goto aj
	}
	i = H
ak:
	bX = m.G1
	if bX == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		q = F
		r = T
		s = B
		t = d
		u = h
		v = 2
		goto a
	}
	V = aA
	goto z
ad:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 8
	bI = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(at)))
	bK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	G = bJ
	au = bK
	goto ae
am:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(az))) = G
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = H
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	aA = 0
	goto d
af:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	av = bR
	goto ag
ah:
	bT = *(*int32)(unsafe.Add(a, _consts[36]))
	H = bT
	goto ai
aj:
	U = 1
	m.StepsLeft = b - 1
	bV = Fn4179(m, H, U, U)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == U {
		goto am
	}
	i = bV
	goto ak
al:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if ax&16384 != 0 {
		goto an
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = G
	ay = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ay
	aA = i
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(i))) = ax&-16744449 | 32768
	ay = G
	goto ao
A:
	m.StepsLeft = b
	return V
B:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	J = cb
	goto C
D:
	m.StepsLeft = b - 1
	Fn5082(m, j, J)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		q = j
		r = J
		s = o
		t = d
		u = p
		v = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cg = *(*int32)(unsafe.Add(a, _consts[10]))
	W = cg
	goto I
J:
	m.StepsLeft = b - 1
	Fn5041(m, W, 25186681, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		q = W
		r = aC
		s = aD
		t = d
		u = aE
		v = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1988(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ao, ap, aq, ar, as, k, at, au, av, aw, ax, c, R, G, e int32
	var f, ay, az, aA, aB, aC, aD, aE, g, aF, aG, y, aH, S, aI, aJ int32
	var aK, aL, aM, T, aN, aO, z, H, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var U, aX, aY, V, aZ, a0, a1, a2, a3, a4, a5, W, a6, a7, a8, X int32
	var a9, I, ba, Y, A, d, bb, Z, aa, bc, ab, ac, J, l, h, bd int32
	var B, K, L, be, ad, bf, bg, N, bh, ae, O, P, af, n, o, C int32
	var bi, bj, D, bk, ag, bl, bm, ah, ai, aj, bn, E, i, p, q, bo int32
	var bp, F, bq, br, bs, ak, al, am, an, bt, bu, Q, bv, bw, bx, r int32
	var s, t, u, v, w, by, bz, bA, bB, bC, bD, x, bE, bF, bG int32
	j = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	c = l0
	R = j
	G = j
	e = j
	f = j
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	g = j
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
	y = R
i:
	aH = m.G1
	S = 0
	if base.B2i32(aH == S)|base.B2i32(g == S) != 0 {
		goto j
	}
	I = y
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	A = I
	d = G
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	J = A
	l = e
	h = f
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	L = J
q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
	N = L
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
	n = N
	o = d
	C = l
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	D = C
y:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	ah = n
A:
	ai = ah
	aj = D
B:
	bn = m.G1
	if bn == 0 {
		goto C
	}
	E = ai
	i = o
	p = aj
	q = h
b:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	F = E
E:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	bs = m.G1
	if bs == 0 {
		goto H
	}
	ak = F
	al = i
	am = p
	an = q
I:
	bt = m.G1
	if bt == 0 {
		goto J
	}
	Q = c
K:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	bx = m.G1
	if bx == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = at
	R = ax
	G = au
	e = av
	f = aw
	goto e
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = w
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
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
	g = aE
	goto g
h:
	aG = *(*int32)(unsafe.Add(a, _consts[47]))
	y = aG
	goto i
j:
	aI = m.G1
	if aI == 2 {
		goto O
	}
	z = c
	H = y
P:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto Q
	}
	U = 0
R:
	if base.B2i32(aP == 0)|base.B2i32(U == 0) != 0 {
		goto S
	}
	V = z
T:
	aZ = m.G1
	if aZ == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a9 = m.G1
	if a9 == 1 {
		r = c
		s = y
		t = G
		u = e
		v = f
		w = 0
		goto a
	}
	I = X
	goto k
O:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 8
	aM = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	aO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	z = aN
	H = aO
	goto P
V:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = H
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	X = 0
	goto c
Q:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	U = aW
	goto R
S:
	m.StepsLeft = b - 1
	aX = Fn10647(m, z, H, 2)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto V
	}
	V = aX
	goto T
U:
	X = V
	goto c
l:
	if I&-3 != 0 {
		goto W
	}
	Y = 27705876
X:
	A = base.B2i32(c == 0)
	d = Y
	goto m
W:
	Y = 27705812
	goto X
n:
	if A != 0 {
		E = A
		i = d
		p = e
		q = f
		goto b
	}
	Z = c & 3
	if Z != 0 {
		E = Z
		i = d
		p = e
		q = f
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = base.B2i32(aa&31 != 12)
	if aa&31 != 12 {
		E = bc
		i = d
		p = e
		q = f
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = ab & -2
	J = ac
	l = ac
	h = ab
	goto o
p:
	B = J
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == d {
		N = B
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if K != 0 {
		B = K
		goto Y
	}
	L = K
	goto q
r:
	m.StepsLeft = b - 1
	Fn5081(m, l, d)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bf = m.G1
	if bf == ad {
		r = c
		s = L
		t = d
		u = l
		v = h
		w = ad
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ae = c + 20
	if h&1 == 0 {
		goto Z
	}
	P = ae
aa:
	af = *(*int32)(unsafe.Add(a, uint32(P)+52))
	n = af
	o = P
	C = base.B2i32(af == 2)
	goto w
Z:
	O = *(*int32)(unsafe.Add(a, uint32(ae)))
	if O == 0 {
		ak = N
		al = O
		am = l
		an = h
		goto I
	}
	P = O
	goto aa
x:
	if C != 0 {
		ai = n
		aj = C
		goto B
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)+60))
	D = bj
	goto y
z:
	ag = 1
	m.StepsLeft = b - 1
	bl = Fn1966(m, o, n, D, ag)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == ag {
		r = c
		s = n
		t = o
		u = D
		v = h
		w = 2
		goto a
	}
	ah = bl
	goto A
C:
	m.StepsLeft = b
	return c
D:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	F = bp
	goto E
F:
	m.StepsLeft = b - 1
	Fn5082(m, c, F)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		r = c
		s = F
		t = i
		u = p
		v = q
		w = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bu = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = bu
	goto K
L:
	m.StepsLeft = b - 1
	Fn5041(m, Q, 25186681, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		r = Q
		s = ak
		t = al
		u = am
		v = an
		w = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2007(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, V, W, X, Y, Z, f, aa, ab, ac, ad, ae, b, g, D, v int32
	var E, af, ag, ah, ai, aj, ak, al, h, am, F, an, w, o, d, ao int32
	var G, ap, p, i, aq, H, ar, I, J, x, as, at, au, K, j, av int32
	var aw, L, N, ax, ay, az, q, e, aA, r, aB, O, aC, y, aD, aE int32
	var z, aF, aG, P, aH, aI, k, aJ, aK, Q, R, aL, S, aM, aN, A int32
	var aO, aP, T, aQ, U, B, C, aR, aS, s, t, u, aT, aU, aV, aW int32
	var aX, aY, l, aZ, a0, a1 int32
	n = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	b = l0
	g = l1
	D = n
	v = n
	E = n
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	h = n
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	o = D
	d = E
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	p = o
	i = v
k:
	aq = m.G1
	H = 0
	if i&base.B2i32(aq == H) == H {
		goto l
	}
	j = p
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	L = j
	N = i
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	q = L
	e = N
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	r = q
s:
	aB = m.G1
	if r != 0 {
		goto t
	}
	O = 1
u:
	if O != 0 {
		goto v
	}
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	k = r
y:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto z
	}
	Q = base.B2i32(4 < uint32(k))
A:
	if Q != 0 {
		goto B
	}
	R = 1
C:
	if R != 0 {
		goto D
	}
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	U = k
G:
	B = U
	C = e
b:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
c:
	m.StepsLeft = c
	return
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = aa
	g = ab
	D = ac
	v = ae
	E = ad
	goto e
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = u
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = c
	return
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
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F&32768 == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+28)))
	w = an
J:
	o = base.B2i32(15 < uint32(w))
	d = w
	goto i
I:
	w = int32(uint32(F)>>16) & 15
	goto J
j:
	if o != 0 {
		L = o
		N = v
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = G
	i = base.B2i32(G != ap)
	goto k
l:
	ar = m.G1
	I = 0
	if base.B2i32(ar == I)|base.B2i32(h == I) != 0 {
		goto K
	}
L:
	at = m.G1
	if at != 0 {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = au
N:
	j = K
	goto m
K:
	J = 0
	x = 1
	m.StepsLeft = c - 1
	Fn1967(m, b, J, x, x)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == x {
		s = p
		t = i
		u = J
		goto a
	}
	goto L
M:
	K = p
	goto N
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 1
	aw = d | 128
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aw)
	B = j
	C = i
	goto b
p:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = ay - az
	e = base.B2i32(65535 < uint32(d))
	goto q
r:
	if e != 0 {
		k = q
		goto y
	}
	r = base.B2i32(2 < uint32(q))
	goto s
t:
	O = aB
	goto u
v:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 1) != 0 {
		goto O
	}
P:
	goto w
O:
	y = 1
	m.StepsLeft = c - 1
	Fn1967(m, b, 0, 3, y)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == y {
		s = r
		t = e
		u = y
		goto a
	}
	goto P
x:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 1
	aF = 222
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = 8
	aH = (d<<(uint(P)%32) | int32(uint32(d)>>(uint(P)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI + 2
	B = z
	C = e
	goto b
z:
	Q = k
	goto A
B:
	R = aJ
	goto C
D:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
R:
	goto E
Q:
	S = 1
	m.StepsLeft = c - 1
	Fn1967(m, b, 0, 5, S)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == S {
		s = k
		t = e
		u = 2
		goto a
	}
	goto R
F:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 1
	aO = 223
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = 16711935
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.I32_rotr(d, int32(24))&T | base.I32_rotr(d&T, int32(8))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ + 4
	U = A
	goto G
H:
	m.StepsLeft = c - 1
	Fn5949(m, g, 1261, b)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		s = B
		t = C
		u = 3
		goto a
	}
	goto c
	goto c
}
func Fn2017(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, aN, g, h, d, W int32
	var X, aO, aP, aQ, aR, aS, aT, aU, e, aV, Y, c, H, aW, Z, aX int32
	var aa, x, aY, s, aZ, ab, I, a0, ac, a1, a2, y, ad, J, z, a3 int32
	var ae, a4, a5, i, A, K, a6, L, a7, a8, a9, ba, bb, af, bc, bd int32
	var j, ag, be, bf, bg, bh, bi, bj, bk, N, bl, ah, B, ai, bm, C int32
	var bn, aj, bo, bp, O, bq, t, ak, br, bs, P, bt, bu, al, bv, am int32
	var bw, an, ao, ap, bx, by, bz, bA, bB, bC, aq, bD, bE, bF, Q, bG int32
	var f, bH, u, bI, bJ, bK, bL, ar, D, bM, R, bN, bO, bP, bQ, bR int32
	var as, bS, bT, k, at, bU, bV, bW, bX, bY, bZ, b0, S, b1, au, E int32
	var av, b2, F, b3, aw, b4, b5, T, b6, v, ax, b7, b8, U, b9, ca int32
	var ay, cb, az, cc, aA, aB, aC, cd, ce, cf, cg, ch, ci, aD, cj, ck int32
	var cl, V, cm, l, cn, co, cp, cq, cr, n, o, p, q, cs, ct, cu int32
	var cv, cw, cx, w, cy, cz, cA int32
	G = 0
	aE = m.G1
	if aE == 2 {
		goto i
	}
	g = l0
	h = l1
	d = l2
	W = G
	X = G
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	e = G
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	c = W
	H = X
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	x = H
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	s = x
r:
	aZ = m.G1
	if s != 0 {
		goto s
	}
	ab = 1
t:
	I = 0
	a0 = m.G1
	if base.B2i32(a0 == I)|base.B2i32(e == I) != 0 {
		goto u
	}
	ac = I
v:
	if ac != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	J = h
	z = c
z:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	i = J
	A = z
	K = s
D:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	f = A
F:
	bH = m.G1
	if bH == 0 {
		goto G
	}
	u = K
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
J:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
c:
	bL = m.G1
	if bL == 0 {
		goto L
	}
	D = f
M:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	l = D
O:
	cn = m.G1
	if cn == 0 {
		goto P
	}
Q:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
U:
	cr = m.G1
	if cr == 0 {
		goto V
	}
b:
	m.StepsLeft = b
	return
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = aJ
	h = aN
	d = aK
	W = aL
	X = aM
	goto j
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = p
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	m.StepsLeft = b
	return
k:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	e = aU
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	c = Y
	H = base.B2i32(Y&-3 == 0)
	goto n
o:
	if H != 0 {
		goto U
	}
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	Z = 0
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&2048 == Z {
		aa = Z
		goto W
	}
f:
	aa = 6
W:
	x = base.B2i32(aa == 0)
	goto p
q:
	if x != 0 {
		i = h
		A = c
		K = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	s = c & 3
	goto r
s:
	ab = aZ
	goto t
u:
	ac = ab
	goto v
w:
	m.StepsLeft = b - 1
	Fn5611(m, g, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		n = h
		o = c
		p = s
		q = 0
		goto a
	}
	goto x
y:
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	if y == 0 {
		goto b
	}
	ad = y & 3
	if ad != 0 {
		goto b
	}
	J = ad
	z = y
	goto z
A:
	m.StepsLeft = b - 1
	Fn5611(m, g, z)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a4 = m.G1
	if a4 == ae {
		n = J
		o = z
		p = s
		q = ae
		goto a
	}
	goto B
C:
	m.StepsLeft = b
	return
E:
	L = 0
	a7 = m.G1
	if a7 == 2 {
		goto X
	}
	j = A
	ag = L
Y:
	be = m.G1
	if be == 2 {
		goto Z
	}
	N = L
aa:
	bl = m.G1
	if bl == 0 {
		goto ab
	}
	B = ag
	ai = L
ac:
	bm = m.G1
	if bm == 0 {
		goto ad
	}
	C = B
ae:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(N == aj) != 0 {
		goto af
	}
	O = j
ag:
	bq = m.G1
	if bq == 0 {
		goto ah
	}
	t = O
	ak = C
ai:
	br = m.G1
	if br == 0 {
		goto aj
	}
	P = ak
ak:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
	am = t
am:
	bw = m.G1
	if bw == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bG = m.G1
	if bG == 1 {
		n = i
		o = A
		p = K
		q = 2
		goto a
	}
	f = Q
	goto F
X:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 8
	bb = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	bd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j = bc
	ag = bd
	goto Y
g:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ap
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	Q = 0
	goto d
Z:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	N = bk
	goto aa
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	B = ah
	ai = ah & 32768
	goto ac
ad:
	if ai != 0 {
		t = j
		ak = B
		goto ai
	}
	C = int32(uint32(B)>>16) & 15
	goto ae
af:
	m.StepsLeft = b - 1
	bo = Fn5961(m, j, C)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		an = j
		ao = C
		ap = 0
		goto g
	}
	O = bo
	goto ag
ah:
	Q = O
	goto d
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(t+28)))
	P = bs
	goto ak
al:
	m.StepsLeft = b - 1
	bu = Fn5961(m, t, P)
	a = m.M
	b = m.StepsLeft
	al = 1
	bv = m.G1
	if bv == al {
		an = t
		ao = P
		ap = al
		goto g
	}
	am = bu
	goto am
an:
	Q = am
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	u = base.B2i32(f == 0)
	goto H
I:
	if u != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5611(m, g, f)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		n = i
		o = f
		p = u
		q = 3
		goto a
	}
	goto c
L:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ar != 2 {
		D = ar
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	m.StepsLeft = b
	return
N:
	R = 0
	bN = m.G1
	if bN == 2 {
		goto ao
	}
	k = D
	at = R
ap:
	bU = m.G1
	if bU == 2 {
		goto aq
	}
	S = R
ar:
	b1 = m.G1
	if b1 == 0 {
		goto as
	}
	E = at
	av = R
at:
	b2 = m.G1
	if b2 == 0 {
		goto au
	}
	F = E
av:
	b3 = m.G1
	aw = 0
	if base.B2i32(b3 == aw)|base.B2i32(S == aw) != 0 {
		goto aw
	}
	T = k
ax:
	b6 = m.G1
	if b6 == 0 {
		goto ay
	}
	v = T
	ax = F
az:
	b7 = m.G1
	if b7 == 0 {
		goto aA
	}
	U = ax
aB:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(S == 1) != 0 {
		goto aC
	}
	az = v
aD:
	cc = m.G1
	if cc == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cm = m.G1
	if cm == 1 {
		n = i
		o = D
		p = u
		q = 4
		goto a
	}
	l = V
	goto O
ao:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	bT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = bS
	at = bT
	goto ap
h:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aC
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	V = 0
	goto e
aq:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	S = b0
	goto ar
as:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	E = au
	av = au & 32768
	goto at
au:
	if av != 0 {
		v = k
		ax = E
		goto az
	}
	F = int32(uint32(E)>>16) & 15
	goto av
aw:
	m.StepsLeft = b - 1
	b4 = Fn5961(m, k, F)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aA = k
		aB = F
		aC = 0
		goto h
	}
	T = b4
	goto ax
ay:
	V = T
	goto e
aA:
	b8 = *(*int32)(unsafe.Add(a, uint32(v+28)))
	U = b8
	goto aB
aC:
	m.StepsLeft = b - 1
	ca = Fn5961(m, v, U)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cb = m.G1
	if cb == ay {
		aA = v
		aB = U
		aC = ay
		goto h
	}
	az = ca
	goto aD
aE:
	V = az
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	if l == 0 {
		goto b
	}
	if l&3 != 0 {
		goto b
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5611(m, g, l)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		n = i
		o = l
		p = u
		q = 5
		goto a
	}
	goto S
T:
	m.StepsLeft = b
	return
V:
	*(*int64)(unsafe.Add(a, uint32(d))) = 8589934594
	goto b
}
func Fn2025(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ay, az, aA, aB, aC, z, aD, aE, aF, aG, e, ac, r, s, aH int32
	var aI, aJ, aK, aL, aM, aN, h, aO, o, aP, aQ, ad, ae, t, J, g int32
	var aR, A, K, L, aS, af, aT, aU, N, aV, ag, O, P, ah, f, B int32
	var p, aW, aX, u, aY, Q, aZ, a0, a1, R, a2, a3, a4, a5, a6, S int32
	var a7, a8, a9, c, ai, aj, ba, bb, bc, bd, be, bf, bg, ak, bh, bi int32
	var al, T, C, bj, bk, bl, am, bm, bn, D, U, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, V, bx, by, bz, bA, bB, E, bC, bD, bE, F, bF int32
	var W, bG, bH, bI, bJ, bK, X, bL, bM, bN, d, an, ao, bO, bP, bQ int32
	var bR, bS, bT, bU, ap, bV, bW, aq, Y, G, bX, bY, bZ, ar, b0, b1 int32
	var H, Z, b2, b3, b4, b5, b6, b7, b8, b9, ca, aa, cb, cc, cd, ce int32
	var cf, q, v, w, x, cg, ch, ci, as, at, au, av, cj, ck, ab, cl int32
	var cm, cn, i, j, k, l, n, co, cp, cq, cr, cs, ct, I, cu, cv int32
	var cw int32
	var aw, ax int64
	_ = aZ
	y = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	e = l0
	ac = y
	r = y
	s = y
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	h = y
h:
	aO = m.G1
	if aO != 0 {
		goto i
	}
	o = base.B2i32(e == 0)
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	t = o
	J = r
	g = s
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	L = J
n:
	aS = m.G1
	af = 0
	if base.B2i32(aS == af)|base.B2i32(h == af) != 0 {
		goto o
	}
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	N = L
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	f = e
	B = t
	p = N
t:
	aW = m.G1
	if aW == 0 {
		goto u
	}
	u = B
v:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	E = u
B:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	F = p
D:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(h == 4) != 0 {
		goto E
	}
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	q = f
	v = E
	w = F
	x = g
b:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 5) != 0 {
		goto H
	}
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	as = q
	at = v
	au = w
	av = x
K:
	cj = m.G1
	if cj == 0 {
		goto L
	}
	ab = as
M:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 6) != 0 {
		goto N
	}
O:
	cn = m.G1
	if cn == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	aE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e = aD
	ac = aG
	r = aF
	s = aE
	goto f
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = n
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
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
	h = aN
	goto h
i:
	o = ac
	goto j
k:
	if o != 0 {
		q = e
		v = o
		w = r
		x = s
		goto b
	}
	if e&3 != 0 {
		q = e
		v = o
		w = r
		x = s
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aQ&31 != 12 {
		q = e
		v = o
		w = r
		x = s
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = ad & -2
	t = ae
	J = ae
	g = ad
	goto l
m:
	A = J
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 27705940 {
		N = A
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if K != 0 {
		A = K
		goto Q
	}
	L = K
	goto n
o:
	m.StepsLeft = b - 1
	Fn5081(m, t, 27705940)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		i = e
		j = t
		k = L
		l = g
		n = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ag = e + 20
	if g&1 == 0 {
		goto R
	}
	P = ag
S:
	ah = *(*int32)(unsafe.Add(a, uint32(P)+52))
	f = P
	B = base.B2i32(ah == 2)
	p = ah
	goto t
R:
	O = *(*int32)(unsafe.Add(a, uint32(ag)))
	if O == 0 {
		as = O
		at = t
		au = N
		av = g
		goto K
	}
	P = O
	goto S
u:
	if B != 0 {
		E = B
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+60))
	u = aX
	goto v
w:
	Q = 1
	m.StepsLeft = b - 1
	aZ = Fn1966(m, f, p, u, Q)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == Q {
		i = f
		j = u
		k = p
		l = g
		n = Q
		goto a
	}
	goto x
y:
	R = 0
	a2 = m.G1
	if a2 == 2 {
		goto T
	}
	c = f
	ai = R
	aj = R
U:
	ba = m.G1
	if ba == 2 {
		goto V
	}
	ak = R
W:
	bh = m.G1
	if bh == 0 {
		goto X
	}
	al = ai
	T = aj
Y:
	C = al
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto aa
	}
ab:
	bl = m.G1
	am = 0
	if base.B2i32(bl == am)|base.B2i32(ak == am) != 0 {
		goto ac
	}
ad:
	bn = m.G1
	if bn == 0 {
		goto ae
	}
af:
	bq = m.G1
	if bq == 0 {
		goto ag
	}
c:
	bA = m.G1
	if bA == 1 {
		i = f
		j = u
		k = p
		l = g
		n = 2
		goto a
	}
	goto z
T:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	a8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c = a7
	ai = a8
	aj = a9
	goto U
ah:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(V))) = c
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = T
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	goto c
V:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ak = bg
	goto W
X:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	al = bi
	T = c + 8
	goto Y
aa:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bk == C+8 {
		goto ai
	}
aj:
	goto ab
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto aj
ac:
	m.StepsLeft = b - 1
	Fn1955(m, C)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto ah
	}
	goto ad
ae:
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if D == T {
		goto af
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = U
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	C = U
	goto Z
ag:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aw
	goto c
A:
	m.StepsLeft = b
	return 2
C:
	m.StepsLeft = b - 1
	bD = Fn1968(m, f)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = f
		j = E
		k = p
		l = g
		n = 3
		goto a
	}
	F = bD
	goto D
E:
	W = 0
	bG = m.G1
	if bG == 2 {
		goto ak
	}
	d = f
	an = W
	ao = W
al:
	bO = m.G1
	if bO == 2 {
		goto am
	}
	ap = W
an:
	bV = m.G1
	if bV == 0 {
		goto ao
	}
	aq = an
	Y = ao
ap:
	G = aq
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = m.G1
	if bX == 0 {
		goto ar
	}
as:
	bZ = m.G1
	ar = 0
	if base.B2i32(bZ == ar)|base.B2i32(ap == ar) != 0 {
		goto at
	}
au:
	b1 = m.G1
	if b1 == 0 {
		goto av
	}
aw:
	b4 = m.G1
	if b4 == 0 {
		goto ax
	}
d:
	ce = m.G1
	if ce == 1 {
		i = f
		j = E
		k = F
		l = g
		n = 4
		goto a
	}
	goto F
ak:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	bM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(X)+8))
	d = bL
	an = bM
	ao = bN
	goto al
ay:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Y
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	goto d
am:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ap = bU
	goto an
ao:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aq = bW
	Y = d + 8
	goto ap
ar:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bY == G+8 {
		goto az
	}
aA:
	goto as
az:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	goto aA
at:
	m.StepsLeft = b - 1
	Fn1955(m, G)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ay
	}
	goto au
av:
	H = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if H == Y {
		goto aw
	}
	Z = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Z
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	G = Z
	goto aq
ax:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ax
	goto d
G:
	m.StepsLeft = b
	return F
H:
	m.StepsLeft = b - 1
	Fn5082(m, q, 25217716)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		i = q
		j = v
		k = w
		l = x
		n = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ck = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = ck
	goto M
N:
	m.StepsLeft = b - 1
	Fn5041(m, ab, 25186653, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		i = ab
		j = at
		k = au
		l = av
		n = 6
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2176(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ag, ah, ai, aj, ak, n, al, am, an, ao, ap, c, d, o, P int32
	var p, aq, ar, as, at, au, av, aw, e, ax, f, ay, az, Q, R, F int32
	var q, z, aA, A, G, H, aB, S, aC, aD, T, aE, U, aF, g, r int32
	var V, W, I, aG, X, aH, s, B, t, aI, Y, aJ, aK, C, aL, aM int32
	var aN, aO, u, v, w, aP, aQ, aR, J, K, L, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, D, a0, a1, a2, a3, a4, a5, a6, N, a7, Z, a8, a9 int32
	var E, ba, bb, aa, bc, ab, bd, ac, ad, be, bf, bg, bh, bi, ae, bj int32
	var bk, bl, bm, bn, af, bo, O, bp, bq, br, h, i, j, k, l, bs int32
	var bt, bu, bv, bw, bx, x, by, bz, bA int32
	y = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	c = l0
	d = l1
	o = y
	P = y
	p = y
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	e = y
i:
	ax = m.G1
	if ax != 0 {
		goto j
	}
	f = base.B2i32(c == 0)
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	F = o
	q = f
	z = p
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	H = F
o:
	aB = m.G1
	S = 0
	if base.B2i32(aB == S)|base.B2i32(e == S) != 0 {
		goto p
	}
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	T = H
s:
	aE = m.G1
	if aE == 0 {
		goto t
	}
	s = T
	B = q
	t = z
u:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aK = m.G1
	if aK == 0 {
		goto x
	}
	C = B
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
A:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
b:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	u = s
	v = C
	w = t
c:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	J = u
	K = v
	L = w
G:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	O = c
I:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
K:
	br = m.G1
	if br == 0 {
		goto L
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
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = al
	d = ap
	o = am
	P = an
	p = ao
	goto g
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = l
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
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
	e = aw
	goto i
j:
	f = P
	goto k
l:
	if f != 0 {
		u = o
		v = f
		w = p
		goto c
	}
	if c&3 != 0 {
		u = o
		v = f
		w = p
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 != 12 {
		u = o
		v = f
		w = p
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	F = R
	q = R
	z = Q
	goto m
n:
	A = F
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 27706260 {
		T = A
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if G != 0 {
		A = G
		goto M
	}
	H = G
	goto o
p:
	m.StepsLeft = b - 1
	Fn5081(m, q, 27706260)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		h = c
		i = H
		j = q
		k = z
		l = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	U = c + 20
	if z&1 == 0 {
		goto N
	}
	g = U
O:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 0 {
		J = g
		K = q
		L = r
		goto G
	}
	if d != 2 {
		goto P
	}
	V = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+392)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+388)) = V
	W = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if W != 0 {
		goto R
	}
S:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	s = g
	B = aH
	t = 0
	goto u
N:
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	g = aF
	goto O
P:
	V = 1379
	goto Q
R:
	I = W
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 2
	*(*uint8)(unsafe.Add(a, uint32(I)+152)) = uint8(aG)
	X = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if X != 0 {
		I = X
		goto T
	}
	goto S
v:
	m.StepsLeft = b - 1
	Fn2123(m, B, t)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aJ = m.G1
	if aJ == Y {
		h = c
		i = s
		j = B
		k = t
		l = Y
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = d
	C = base.B2i32(d == 0)
	goto y
z:
	if C != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn5611(m, c, d)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		h = c
		i = s
		j = C
		k = t
		l = 2
		goto a
	}
	goto b
C:
	m.StepsLeft = b
	return c
D:
	m.StepsLeft = b - 1
	Fn5082(m, c, 25263604)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		h = c
		i = u
		j = v
		k = w
		l = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aT = m.G1
	if aT == 2 {
		goto U
	}
	D = 25228942
V:
	a0 = m.G1
	if a0 == 2 {
		goto W
	}
	N = 0
X:
	a7 = m.G1
	Z = 0
	if base.B2i32(a7 == Z)|base.B2i32(N == Z) != 0 {
		goto Y
	}
	E = D
Z:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(N == 1) != 0 {
		goto aa
	}
	ab = E
ab:
	bd = m.G1
	if bd == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bo = m.G1
	if bo == 1 {
		h = c
		i = J
		j = K
		k = L
		l = 4
		goto a
	}
	O = af
	goto I
U:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	D = aZ
	goto V
e:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + ae
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ac
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ae
	af = 0
	goto d
W:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	N = a6
	goto X
Y:
	m.StepsLeft = b - 1
	a8 = Fn9504(m, D)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		ac = D
		ad = 0
		goto e
	}
	E = a8
	goto Z
aa:
	m.StepsLeft = b - 1
	bb = Fn10571(m, E)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bc = m.G1
	if bc == aa {
		ac = E
		ad = aa
		goto e
	}
	ab = bb
	goto ab
ac:
	af = ab
	goto d
J:
	m.StepsLeft = b - 1
	Fn5041(m, O, 25263492, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		h = O
		i = J
		j = K
		k = L
		l = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2222(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aD, aE, aF, aG, aH, G, aI, aJ, aK, c, o, X, aL, aM, aN int32
	var aO, aP, aQ, aR, d, aS, l, aT, aU, Y, Z, aa, e, f, aV, H int32
	var ab, aW, ac, aX, aY, aZ, ad, a0, t, a1, a2, u, a3, v, ae, w int32
	var a4, I, a5, a6, a7, a8, a9, J, ba, bb, bc, p, af, ag, bd, be int32
	var bf, bg, bh, bi, bj, ah, bk, ai, bl, x, y, bm, aj, K, bn, bo int32
	var g, bp, L, ak, bq, al, am, br, bs, bt, bu, bv, bw, N, bx, by int32
	var bz, an, ao, bA, O, bB, n, q, r, bC, bD, bE, P, z, A, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, B, bN, bO, bP, bQ, bR, bS, bT, Q int32
	var bU, ap, bV, bW, C, bX, bY, aq, bZ, ar, b0, as, at, b1, b2, b3 int32
	var b4, b5, au, b6, b7, b8, b9, ca, av, cb, D, cc, cd, ce, R, S int32
	var T, cf, cg, ch, ci, cj, ck, cl, cm, E, cn, co, cp, cq, cr, cs int32
	var ct, U, cu, aw, cv, cw, F, cx, cy, ax, cz, ay, cA, az, aA, cB int32
	var cC, cD, cE, cF, aB, cG, cH, cI, cJ, cK, aC, cL, V, cM, cN, cO int32
	var h, i, j, k, cP, cQ, cR, cS, cT, cU, W, cV, cW, cX int32
	s = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	o = s
	X = s
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	d = s
k:
	aS = m.G1
	if aS != 0 {
		goto l
	}
	l = base.B2i32(c == 0)
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	aa = s
	e = o
	f = l
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
q:
	aW = m.G1
	ac = 0
	if base.B2i32(aW == ac)|base.B2i32(d == ac) != 0 {
		goto r
	}
s:
	aY = m.G1
	if aY == 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	w = c
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	O = w
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	n = O
	q = e
	r = f
b:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	P = n
	z = q
	A = r
D:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	D = P
F:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	R = D
	S = z
	T = A
J:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
	V = R
L:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
N:
	cO = m.G1
	if cO == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c = aI
	o = aK
	X = aJ
	goto i
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = i
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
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
	d = aR
	goto k
l:
	l = X
	goto m
n:
	if l != 0 {
		n = c
		q = o
		r = l
		goto b
	}
	if c&3 != 0 {
		n = c
		q = o
		r = l
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		n = c
		q = o
		r = l
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	aa = Z
	e = Y
	f = Z
	goto o
p:
	H = aa
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 27706328 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if ab != 0 {
		H = ab
		goto P
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn5081(m, f, 27706328)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		h = c
		i = e
		j = f
		k = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ad = c + 20
	if e&1 == 0 {
		goto Q
	}
	t = ad
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+52)))
	if a2&2 != 0 {
		P = t
		z = e
		A = f
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		R = u
		S = e
		T = f
		goto J
	}
	if u == 0 {
		goto S
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+144)))
	v = a3
T:
	if 0 <= v+1073741824 {
		goto U
	}
	w = v
	goto w
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	t = a0
	goto R
S:
	v = 0
	goto T
U:
	ae = 1
	m.StepsLeft = b
	return v<<(uint(ae)%32) | ae
x:
	I = 0
	a5 = m.G1
	if a5 == 2 {
		goto V
	}
	p = w
	af = I
	ag = I
W:
	bd = m.G1
	if bd == 2 {
		goto X
	}
	ah = I
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	x = af
	y = ag
aa:
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(ah == aj) != 0 {
		goto ab
	}
	g = x
ac:
	bp = m.G1
	if bp == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = 1
	bA = m.G1
	if bA == ao {
		h = w
		i = e
		j = f
		k = ao
		goto a
	}
	O = an
	goto y
V:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+8))
	p = ba
	af = bb
	ag = bc
	goto W
ae:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = y
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	an = 0
	goto c
X:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ah = bj
	goto Y
Z:
	ai = p >> 31
	bl = *(*int32)(unsafe.Add(a, _consts[36]))
	x = bl
	y = ai ^ p - ai
	goto aa
ab:
	K = 1
	m.StepsLeft = b - 1
	bn = Fn4179(m, x, K, K)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == K {
		goto ae
	}
	g = bn
	goto ac
ad:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L&16384 != 0 {
		goto af
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = y
	al = L
	am = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = am
	if p < 0 {
		goto ah
	}
ai:
	an = g
	goto c
af:
	ak = L&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = ak
	am = y
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = al & -8193
	goto ai
z:
	m.StepsLeft = b
	return O
A:
	m.StepsLeft = b - 1
	Fn5082(m, n, 25181723)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = n
		i = q
		j = r
		k = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bG = m.G1
	if bG == 2 {
		goto aj
	}
	B = 25228942
ak:
	bN = m.G1
	if bN == 2 {
		goto al
	}
	Q = 0
am:
	bU = m.G1
	ap = 0
	if base.B2i32(bU == ap)|base.B2i32(Q == ap) != 0 {
		goto an
	}
	C = B
ao:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(Q == 1) != 0 {
		goto ap
	}
	ar = C
aq:
	b0 = m.G1
	if b0 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		h = P
		i = z
		j = A
		k = 3
		goto a
	}
	D = av
	goto F
aj:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	B = bM
	goto ak
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = at
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + au
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = as
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + au
	av = 0
	goto d
al:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	Q = bT
	goto am
an:
	m.StepsLeft = b - 1
	bV = Fn9504(m, B)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		as = B
		at = 0
		goto e
	}
	C = bV
	goto ao
ap:
	m.StepsLeft = b - 1
	bY = Fn10571(m, C)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bZ = m.G1
	if bZ == aq {
		as = C
		at = aq
		goto e
	}
	ar = bY
	goto aq
ar:
	av = ar
	goto d
G:
	m.StepsLeft = b - 1
	Fn5041(m, D, 25263521, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = D
		i = z
		j = A
		k = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cg = m.G1
	if cg == 2 {
		goto as
	}
	E = 25228942
at:
	cn = m.G1
	if cn == 2 {
		goto au
	}
	U = 0
av:
	cu = m.G1
	aw = 0
	if base.B2i32(cu == aw)|base.B2i32(U == aw) != 0 {
		goto aw
	}
	F = E
ax:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(U == 1) != 0 {
		goto ay
	}
	ay = F
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		h = R
		i = S
		j = T
		k = 5
		goto a
	}
	V = aC
	goto L
as:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = cm
	goto at
g:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aA
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aB
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = az
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aB
	aC = 0
	goto f
au:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	U = ct
	goto av
aw:
	m.StepsLeft = b - 1
	cv = Fn9504(m, E)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		az = E
		aA = 0
		goto g
	}
	F = cv
	goto ax
ay:
	m.StepsLeft = b - 1
	cy = Fn10571(m, F)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cz = m.G1
	if cz == ax {
		az = F
		aA = ax
		goto g
	}
	ay = cy
	goto az
aA:
	aC = ay
	goto f
M:
	m.StepsLeft = b - 1
	Fn5041(m, V, 25180777, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		h = V
		i = S
		j = T
		k = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aD, aE, aF, aG, aH, G, aI, aJ, aK, c, o, X, aL, aM, aN int32
	var aO, aP, aQ, aR, d, aS, l, aT, aU, Y, Z, aa, e, f, aV, H int32
	var ab, aW, ac, aX, aY, aZ, ad, a0, t, a1, a2, u, a3, v, ae, w int32
	var a4, I, a5, a6, a7, a8, a9, J, ba, bb, bc, p, af, ag, bd, be int32
	var bf, bg, bh, bi, bj, ah, bk, ai, bl, x, y, bm, aj, K, bn, bo int32
	var g, bp, L, ak, bq, al, am, br, bs, bt, bu, bv, bw, N, bx, by int32
	var bz, an, ao, bA, O, bB, n, q, r, bC, bD, bE, P, z, A, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, B, bN, bO, bP, bQ, bR, bS, bT, Q int32
	var bU, ap, bV, bW, C, bX, bY, aq, bZ, ar, b0, as, at, b1, b2, b3 int32
	var b4, b5, au, b6, b7, b8, b9, ca, av, cb, D, cc, cd, ce, R, S int32
	var T, cf, cg, ch, ci, cj, ck, cl, cm, E, cn, co, cp, cq, cr, cs int32
	var ct, U, cu, aw, cv, cw, F, cx, cy, ax, cz, ay, cA, az, aA, cB int32
	var cC, cD, cE, cF, aB, cG, cH, cI, cJ, cK, aC, cL, V, cM, cN, cO int32
	var h, i, j, k, cP, cQ, cR, cS, cT, cU, W, cV, cW, cX int32
	s = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	o = s
	X = s
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	d = s
k:
	aS = m.G1
	if aS != 0 {
		goto l
	}
	l = base.B2i32(c == 0)
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	aa = s
	e = o
	f = l
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
q:
	aW = m.G1
	ac = 0
	if base.B2i32(aW == ac)|base.B2i32(d == ac) != 0 {
		goto r
	}
s:
	aY = m.G1
	if aY == 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	w = c
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	O = w
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	n = O
	q = e
	r = f
b:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	P = n
	z = q
	A = r
D:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	D = P
F:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	R = D
	S = z
	T = A
J:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
	V = R
L:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
N:
	cO = m.G1
	if cO == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c = aI
	o = aK
	X = aJ
	goto i
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = i
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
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
	d = aR
	goto k
l:
	l = X
	goto m
n:
	if l != 0 {
		n = c
		q = o
		r = l
		goto b
	}
	if c&3 != 0 {
		n = c
		q = o
		r = l
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		n = c
		q = o
		r = l
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	aa = Z
	e = Y
	f = Z
	goto o
p:
	H = aa
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 27706328 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if ab != 0 {
		H = ab
		goto P
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn5081(m, f, 27706328)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		h = c
		i = e
		j = f
		k = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ad = c + 20
	if e&1 == 0 {
		goto Q
	}
	t = ad
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+52)))
	if a2&2 != 0 {
		P = t
		z = e
		A = f
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		R = u
		S = e
		T = f
		goto J
	}
	if u == 0 {
		goto S
	}
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(u)+16)))
	v = a3
T:
	if 0 <= v+1073741824 {
		goto U
	}
	w = v
	goto w
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	t = a0
	goto R
S:
	v = 0
	goto T
U:
	ae = 1
	m.StepsLeft = b
	return v<<(uint(ae)%32) | ae
x:
	I = 0
	a5 = m.G1
	if a5 == 2 {
		goto V
	}
	p = w
	af = I
	ag = I
W:
	bd = m.G1
	if bd == 2 {
		goto X
	}
	ah = I
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	x = af
	y = ag
aa:
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(ah == aj) != 0 {
		goto ab
	}
	g = x
ac:
	bp = m.G1
	if bp == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = 1
	bA = m.G1
	if bA == ao {
		h = w
		i = e
		j = f
		k = ao
		goto a
	}
	O = an
	goto y
V:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+8))
	p = ba
	af = bb
	ag = bc
	goto W
ae:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = y
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	an = 0
	goto c
X:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ah = bj
	goto Y
Z:
	ai = p >> 31
	bl = *(*int32)(unsafe.Add(a, _consts[36]))
	x = bl
	y = ai ^ p - ai
	goto aa
ab:
	K = 1
	m.StepsLeft = b - 1
	bn = Fn4179(m, x, K, K)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == K {
		goto ae
	}
	g = bn
	goto ac
ad:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L&16384 != 0 {
		goto af
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = y
	al = L
	am = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = am
	if p < 0 {
		goto ah
	}
ai:
	an = g
	goto c
af:
	ak = L&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = ak
	am = y
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = al & -8193
	goto ai
z:
	m.StepsLeft = b
	return O
A:
	m.StepsLeft = b - 1
	Fn5082(m, n, 25181723)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = n
		i = q
		j = r
		k = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bG = m.G1
	if bG == 2 {
		goto aj
	}
	B = 25228942
ak:
	bN = m.G1
	if bN == 2 {
		goto al
	}
	Q = 0
am:
	bU = m.G1
	ap = 0
	if base.B2i32(bU == ap)|base.B2i32(Q == ap) != 0 {
		goto an
	}
	C = B
ao:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(Q == 1) != 0 {
		goto ap
	}
	ar = C
aq:
	b0 = m.G1
	if b0 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		h = P
		i = z
		j = A
		k = 3
		goto a
	}
	D = av
	goto F
aj:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	B = bM
	goto ak
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = at
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + au
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = as
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + au
	av = 0
	goto d
al:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	Q = bT
	goto am
an:
	m.StepsLeft = b - 1
	bV = Fn9504(m, B)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		as = B
		at = 0
		goto e
	}
	C = bV
	goto ao
ap:
	m.StepsLeft = b - 1
	bY = Fn10571(m, C)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bZ = m.G1
	if bZ == aq {
		as = C
		at = aq
		goto e
	}
	ar = bY
	goto aq
ar:
	av = ar
	goto d
G:
	m.StepsLeft = b - 1
	Fn5041(m, D, 25263521, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = D
		i = z
		j = A
		k = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cg = m.G1
	if cg == 2 {
		goto as
	}
	E = 25228942
at:
	cn = m.G1
	if cn == 2 {
		goto au
	}
	U = 0
av:
	cu = m.G1
	aw = 0
	if base.B2i32(cu == aw)|base.B2i32(U == aw) != 0 {
		goto aw
	}
	F = E
ax:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(U == 1) != 0 {
		goto ay
	}
	ay = F
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		h = R
		i = S
		j = T
		k = 5
		goto a
	}
	V = aC
	goto L
as:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = cm
	goto at
g:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aA
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aB
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = az
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aB
	aC = 0
	goto f
au:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	U = ct
	goto av
aw:
	m.StepsLeft = b - 1
	cv = Fn9504(m, E)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		az = E
		aA = 0
		goto g
	}
	F = cv
	goto ax
ay:
	m.StepsLeft = b - 1
	cy = Fn10571(m, F)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cz = m.G1
	if cz == ax {
		az = F
		aA = ax
		goto g
	}
	ay = cy
	goto az
aA:
	aC = ay
	goto f
M:
	m.StepsLeft = b - 1
	Fn5041(m, V, 25180777, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		h = V
		i = S
		j = T
		k = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2335(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, e, A, B, C int32
	var D, ai, aj, ak, al, am, an, ao, j, ap, E, u, F, aq, G, H int32
	var I, J, k, ar, as, K, b, d, l, n, at, au, av, L, aw, N int32
	var O, P, o, ax, Q, ay, az, h, aA, aB, p, aC, aD, q, aE, aF int32
	var R, aG, v, aH, aI, S, aJ, aK, T, U, V, W, w, aL, aM, r int32
	var aN, aO, s, t, aP, X, aQ, x, y, z, aR, aS, aT, aU, aV, aW int32
	var i, aX, aY, aZ int32
	_, _ = aI, aJ
	f = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	e = l0
	A = f
	B = f
	C = f
	D = f
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	j = f
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	u = B
	F = D
i:
	aq = m.G1
	if u != 0 {
		goto j
	}
	G = 1
k:
	if G != 0 {
		goto l
	}
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
o:
	m.StepsLeft = c
	return
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = ad
	A = ah
	B = ae
	C = af
	D = ag
	goto e
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = z
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 20
	m.StepsLeft = c
	return
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	j = ao
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	u = base.B2i32(E == 0)
	F = E
	goto i
j:
	G = aq
	goto k
l:
	H = A
	I = u
	J = C
	k = F
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ar = m.G1
	if ar == 0 {
		goto q
	}
	b = H
	d = I
	l = J
	n = k
r:
	at = m.G1
	if at == 0 {
		goto s
	}
	o = l
t:
	ax = m.G1
	Q = 0
	if base.B2i32(ax == Q)|base.B2i32(j == Q) != 0 {
		goto u
	}
v:
	az = m.G1
	if az == 0 {
		s = b
		t = o
		goto b
	}
	h = o
c:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	p = b
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
	q = p
z:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	v = q
B:
	aH = m.G1
	if aH == 0 {
		goto C
	}
	U = v
	V = h
D:
	W = U
	w = V
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	r = W
G:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
I:
	s = r
	t = w
b:
	aP = m.G1
	if n != 0 {
		goto J
	}
	X = 1
K:
	if X == 0 {
		H = s
		I = d
		J = t
		k = n
		goto p
	}
	goto m
q:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = K
	d = k
	l = base.B2i32(K == 0)
	n = as
	goto r
s:
	if l != 0 {
		h = l
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(au) <= uint32(d) {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(av) <= uint32(d) {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(aw)) {
		N = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = N
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		s = b
		t = N
		goto b
	}
L:
	O = *(*int32)(unsafe.Add(a, uint32(b)+552))
	P = base.B2i32(O == 0)
	if O == 0 {
		h = P
		goto c
	}
	o = P
	goto t
M:
	L = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	s = b
	t = L
	goto b
u:
	m.StepsLeft = c - 1
	Fn2247(m, b, d)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		x = b
		y = o
		z = 0
		goto a
	}
	goto v
w:
	aB = *(*int32)(unsafe.Add(a, _consts[48]))
	p = base.B2i32(aB == 0)
	goto x
y:
	if p != 0 {
		W = p
		w = h
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, _consts[49]))
	q = aD
	goto z
A:
	m.StepsLeft = c - 1
	aF = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	R = 1
	aG = m.G1
	if aG == R {
		x = q
		y = h
		z = R
		goto a
	}
	v = aF
	goto B
C:
	aI = 28480488
	S = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = S - v
	aJ = 28480524
	aK = *(*int32)(unsafe.Add(a, _consts[51]))
	T = aK - 1
	*(*int32)(unsafe.Add(a, _consts[51])) = T
	U = T
	V = S
	goto D
F:
	aM = *(*int32)(unsafe.Add(a, _consts[52]))
	r = aM
	goto G
H:
	m.StepsLeft = c - 1
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		x = r
		y = w
		z = 2
		goto a
	}
	goto I
J:
	X = aP
	goto K
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	goto o
}
func Fn2389(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, G, H, I, J, K, i, L, N, O, P, e, y, s, t, Q int32
	var R, S, T, U, V, W, f, X, Y, j, Z, z, u, aa, A, ab int32
	var ac, ad, v, ae, B, af, d, b, g, ag, ah, ai, aj, ak, al, am int32
	var an, C, ao, ap, aq, ar, k, as, at, l, au, av, aw, w, ax, ay int32
	var az, aA, aB, D, E, F, aC, aD, x, aE, aF, aG, aH, n, o, p int32
	var q, aI, aJ, aK, aL, aM, aN, r, aO, aP, aQ int32
	_, _ = ay, aA
	h = 0
	G = m.G1
	if G == 2 {
		goto e
	}
	e = l0
	y = h
	s = h
	t = h
f:
	Q = m.G1
	if Q == 2 {
		goto g
	}
	f = h
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	j = y
j:
	Z = m.G1
	if j != 0 {
		goto k
	}
	z = 1
l:
	u = 0
	aa = m.G1
	if base.B2i32(aa == u)|base.B2i32(f == u) != 0 {
		goto m
	}
	A = u
n:
	if A != 0 {
		goto o
	}
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	v = j
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	d = v
	b = s
	g = t
t:
	ag = m.G1
	if ag == 0 {
		goto u
	}
v:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	ap = m.G1
	if ap == 0 {
		goto a
	}
c:
	aq = m.G1
	if aq == 0 {
		goto y
	}
	k = d
z:
	as = m.G1
	if as == 0 {
		goto A
	}
	l = k
B:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	w = l
D:
	ax = m.G1
	if ax == 0 {
		goto E
	}
	E = w
F:
	F = E
G:
	aC = m.G1
	if aC == 0 {
		goto H
	}
	x = F
I:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
a:
	aG = m.G1
	if aG == 0 {
		goto K
	}
d:
	aH = m.G1
	if aH == 0 {
		goto L
	}
M:
	m.StepsLeft = c
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = L
	y = P
	s = N
	t = O
	goto f
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = q
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	m.StepsLeft = c
	return
g:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	f = W
	goto h
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	j = base.B2i32(Y&144 == 0)
	goto j
k:
	z = Z
	goto l
m:
	A = z
	goto n
o:
	m.StepsLeft = c - 1
	Fn2321(m, e)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		n = j
		o = s
		p = t
		q = 0
		goto b
	}
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	v = base.B2i32(ad == 0)
	goto r
s:
	if v != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = *(*int32)(unsafe.Add(a, uint32(e)+32))
	d = B
	b = af
	g = base.B2i32(B == 0)
	goto t
u:
	if g != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ah) <= uint32(b) {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ai) <= uint32(b) {
		goto O
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(ak)) {
		al = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = al
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		goto a
	}
N:
	am = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if am == 0 {
		goto c
	}
	goto v
O:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	goto a
w:
	m.StepsLeft = c - 1
	Fn2247(m, d, b)
	a = m.M
	c = m.StepsLeft
	C = 1
	ao = m.G1
	if ao == C {
		n = d
		o = b
		p = g
		q = C
		goto b
	}
	goto x
y:
	if b == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[48]))
	k = base.B2i32(ar == 0)
	goto z
A:
	if k != 0 {
		F = k
		goto G
	}
	at = *(*int32)(unsafe.Add(a, _consts[49]))
	l = at
	goto B
C:
	m.StepsLeft = c - 1
	av = m.T0[l].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		n = l
		o = b
		p = g
		q = 2
		goto b
	}
	w = av
	goto D
E:
	ay = 28480488
	az = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = az - w
	aA = 28480524
	aB = *(*int32)(unsafe.Add(a, _consts[51]))
	D = aB - 1
	*(*int32)(unsafe.Add(a, _consts[51])) = D
	E = D
	goto F
H:
	aD = *(*int32)(unsafe.Add(a, _consts[52]))
	x = aD
	goto I
J:
	m.StepsLeft = c - 1
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		n = x
		o = b
		p = g
		q = 3
		goto b
	}
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto M
}
func Fn2508(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, ar, as, c, k int32
	var l, C, D, s, E, at, au, av, aw, ax, ay, az, F, aA, G, H int32
	var I, J, aB, K, L, aC, aD, N, aE, O, P, Q, aF, t, R, S int32
	var aG, T, U, g, n, aH, aI, o, V, W, X, Y, Z, aa, u, p int32
	var ab, h, ac, aJ, aK, ad, aL, v, q, aM, r, aN, w, i, aO, aP int32
	var x, ae, y, z, aQ, af, aR, aS, aT, aU, ag, j, A, aV, B, aW int32
	var aX, aY, aZ, a0, a1, a2, e, a3, a4, a5 int32
	f = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	c = l0
	k = l1
	l = l2
	C = f
	D = f
	s = f
	E = f
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	F = f
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	t = k
	R = D
	S = s
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	Z = t
	aa = R
	u = S
l:
	p = Z
	ab = C
	h = aa
	ac = E
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
	v = ab
	q = ac
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	y = p
	z = q
q:
	aQ = m.G1
	af = 0
	if base.B2i32(aQ == af)|base.B2i32(F == af) != 0 {
		goto r
	}
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	ag = y
u:
	j = ag
	A = z
b:
	aV = m.G1
	if aV == 0 {
		goto v
	}
a:
	m.StepsLeft = b
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 28
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = am
	k = an
	l = ao
	C = as
	D = ap
	s = aq
	E = ar
	goto f
w:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 28
	m.StepsLeft = b
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	F = az
	goto h
i:
	G = 0
	H = base.B2i32(k < G)
	if H == G {
		goto x
	}
	P = H
	Q = s
y:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = aF
	R = P
	S = Q
	goto j
x:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I+k<<4)+12))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(J)+78)))
	K = 8
	L = aB | K
	*(*uint16)(unsafe.Add(a, uint32(J)+78)) = uint16(L)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD & -17
	N = *(*int32)(unsafe.Add(a, uint32(I)+28))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(N)+78)))
	O = aE | K
	*(*uint16)(unsafe.Add(a, uint32(N)+78)) = uint16(O)
	P = O
	Q = L
	goto y
k:
	if t != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U != 0 {
		goto z
	}
	W = T
A:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Y <= X {
		goto a
	}
	Z = Y
	aa = 0
	u = W
	goto l
z:
	g = U
	n = T
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == l {
		o = n
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+151)))
	if aH != 2 {
		o = n
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+156))
	o = n | aI
c:
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V != 0 {
		g = V
		n = o
		goto B
	}
	W = o
	goto A
n:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(aK+h<<4)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+78)))
	v = ad
	q = base.B2i32(aL&8 == 0)
	goto o
p:
	if q != 0 {
		j = p
		A = q
		goto b
	}
	r = int32(1) << (uint(h) % 32)
	if u&r != 0 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 0 {
		goto D
	}
	ae = w
E:
	y = ae
	z = r
	goto q
C:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(aN)
	j = p
	A = r
	goto b
D:
	i = w
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == l {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if r&aO == 0 {
		goto d
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+152)) = uint8(aP)
d:
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if x != 0 {
		i = x
		goto F
	}
	ae = x
	goto E
r:
	m.StepsLeft = b - 1
	Fn2355(m, v)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto w
	}
	goto s
t:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aT & -17
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = aU
	goto u
v:
	B = h + 1
	aW = base.B2i32(B < j)
	if B < j {
		p = j
		ab = aW
		h = B
		ac = A
		goto m
	}
	goto a
	goto a
}
func Fn2948(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, U, V, W, X, i, Y, Z, aa, ab, c, A, w, x, ac int32
	var ad, ae, af, ag, ah, ai, e, aj, ak, j, al, B, C, f, k, D int32
	var am, an, l, ao, E, ap, aq, F, n, G, H, I, J, K, L, N int32
	var o, ar, O, d, g, as, at, au, av, aw, ax, ay, az, P, aA, aB int32
	var aC, aD, p, aE, aF, q, aG, aH, aI, y, aJ, aK, aL, aM, aN, Q int32
	var R, S, aO, aP, z, aQ, aR, r, s, t, u, aS, aT, aU, aV, aW int32
	var aX, v, aY, aZ, a0 int32
	_, _ = aK, aM
	h = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	c = l0
	A = h
	w = h
	x = h
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	e = h
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	j = A
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	B = j
	C = w
k:
	f = B
	k = C
	D = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = m.G1
	if am == 0 {
		goto m
	}
	l = D
n:
	ao = m.G1
	E = 0
	if base.B2i32(ao == E)|base.B2i32(e == E) != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	I = f
	J = k
	K = l
r:
	L = I
	N = J
	o = K
s:
	ar = m.G1
	if ar == 0 {
		goto t
	}
	d = L
	g = N
u:
	as = m.G1
	if as == 0 {
		goto v
	}
w:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
b:
	aC = m.G1
	if aC == 0 {
		goto A
	}
	p = d
B:
	aE = m.G1
	if aE == 0 {
		goto C
	}
	q = p
D:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	y = q
F:
	aJ = m.G1
	if aJ == 0 {
		goto G
	}
	R = y
H:
	S = R
I:
	aO = m.G1
	if aO == 0 {
		goto J
	}
	z = S
K:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
c:
	m.StepsLeft = b
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = Y
	A = ab
	w = Z
	x = aa
	goto e
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = u
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	m.StepsLeft = b
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = ai
	goto g
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = base.B2i32(ak <= 0)
	goto i
j:
	if j != 0 {
		L = j
		N = w
		o = x
		goto s
	}
	B = c + 8
	C = 0
	goto k
m:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	l = an
	goto n
o:
	m.StepsLeft = b - 1
	Fn2949(m, l)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		r = f
		s = k
		t = l
		u = 0
		goto a
	}
	goto p
q:
	F = f + 4
	n = k + 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = base.B2i32(n < G)
	if n < G {
		f = F
		k = n
		D = H
		goto l
	}
	I = F
	J = n
	K = H
	goto r
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	d = O
	g = base.B2i32(O == 0)
	goto u
v:
	if g != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(at) <= uint32(c) {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(au) <= uint32(c) {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(aw)) {
		ax = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = ax
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
M:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if ay == 0 {
		goto b
	}
	goto w
N:
	av = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn2247(m, d, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aA = m.G1
	if aA == P {
		r = d
		s = g
		t = o
		u = P
		goto a
	}
	goto y
z:
	m.StepsLeft = b
	return
A:
	aD = *(*int32)(unsafe.Add(a, _consts[48]))
	p = base.B2i32(aD == 0)
	goto B
C:
	if p != 0 {
		S = p
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, _consts[49]))
	q = aF
	goto D
E:
	m.StepsLeft = b - 1
	aH = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		r = q
		s = g
		t = o
		u = 2
		goto a
	}
	y = aH
	goto F
G:
	aK = 28480488
	aL = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = aL - y
	aM = 28480524
	aN = *(*int32)(unsafe.Add(a, _consts[51]))
	Q = aN - 1
	*(*int32)(unsafe.Add(a, _consts[51])) = Q
	R = Q
	goto H
J:
	aP = *(*int32)(unsafe.Add(a, _consts[52]))
	z = aP
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		r = z
		s = g
		t = o
		u = 3
		goto a
	}
	goto c
	goto c
}
func Fn3074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, J, K, L, N, g, O, P, Q, R, b, j, k, l, S, T int32
	var U, V, W, X, Y, Z, t, n, aa, ab, ac, u, ad, o, d, ae int32
	var af, ag, ah, v, p, w, x, h, e, y, z, ai, aj, ak, A, al int32
	var am, an, q, B, C, D, r, E, F, ao, ap, aq, f, G, H, s int32
	var ar, as, at, au, av, aw, ax, ay, i, az, aA, aB int32
	_ = aa
	I = m.G1
	if I == 2 {
		goto b
	}
	b = l0
	j = l1
	k = l2
	l = l3
c:
	S = m.G1
	T = m.G1
	if T == 2 {
		goto d
	}
	t = 0
e:
	if base.B2i32(S == 0)|base.B2i32(t == 0) != 0 {
		goto f
	}
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
i:
	m.StepsLeft = c
	return
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = O
	j = P
	k = Q
	l = R
	goto c
j:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = n
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
	m.StepsLeft = c
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	t = Z
	goto e
f:
	n = 0
	m.StepsLeft = c - 1
	aa = Fn3050(m, b, 153, j, n, n, k, -7)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto j
	}
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < u {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if 0 < d {
		goto m
	}
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+112))
	if H != 0 {
		goto o
	}
	s = G
p:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(s)+27)))
	as = ar | 2
	*(*uint16)(unsafe.Add(a, uint32(s)+27)) = uint16(as)
	goto i
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(ad+u*20-18))) = uint16(l)
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+9)))
	if ag != 0 {
		goto q
	}
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d == 1 {
		goto s
	}
	p = v | 3
	w = 2
	if d == w {
		f = p
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if d != 3 {
		goto t
	}
	D = p
	r = w
u:
	E = int32(1) << (uint(r) % 32)
	F = int32(int64(D) | int64(E))
	ao = *(*int32)(unsafe.Add(a, uint32(x+r<<4)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if ap == 0 {
		f = F
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = int32(int64(E) | int64(aq))
	f = F
a:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	goto n
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ah | 1
	goto r
s:
	f = v | 1
	goto a
t:
	h = x + 52
	e = 2
	y = p
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = int32(1) << (uint(e) % 32)
	ai = *(*int32)(unsafe.Add(a, uint32(h-16)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+9)))
	if aj != 0 {
		goto w
	}
x:
	A = int32(2) << (uint(e) % 32)
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+9)))
	if am != 0 {
		goto y
	}
z:
	q = int32(int64(A) | int64(int32(int64(z)|int64(y))))
	B = 2
	C = e + B
	if e-B != d&2147483646-4 {
		h = h + 32
		e = C
		y = q
		goto v
	}
	if d&1 == 0 {
		f = q
		goto a
	}
	D = q
	r = C
	goto u
w:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = int32(int64(ak) | int64(z))
	goto x
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = int32(int64(an) | int64(A))
	goto z
o:
	s = H
	goto p
}
func Fn3311(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ah, ai, aj, ak, al, e, am, an, ao, ap, aq, ar, as, d, c int32
	var D, E, s, t, u, at, au, av, aw, ax, ay, az, v, aA, aB, f int32
	var i, aC, aD, F, w, aE, aF, o, aG, j, aH, G, H, I, x, y int32
	var aI, p, J, aJ, z, aK, K, k, A, l, aL, L, aM, N, O, P int32
	var n, Q, R, B, aN, S, T, aO, U, aP, V, aQ, aR, q, r, aS int32
	var aT, W, aU, X, aV, C, Y, aW, aX, aY, Z, aa, ab, ac, ad, ae int32
	var af, ag, aZ, a0, a1, a2, a3, a4, g, a5, a6, a7 int32
	h = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	d = l0
	c = l1
	D = h
	E = h
	s = h
	t = h
	u = h
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	v = h
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	f = D
	i = E
j:
	aC = m.G1
	if aC|i == 0 {
		goto k
	}
	aD = m.G1
	F = 0
	if base.B2i32(aD == F)|base.B2i32(v == F) != 0 {
		goto l
	}
	o = i
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	H = d
	I = o
o:
	x = H
	y = I
c:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	p = x
	J = y
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	k = c
	A = f
	l = J
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	O = A
	P = u
u:
	n = O
	Q = s
	R = t
	B = P
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto w
	}
	q = Q
	r = R
x:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(v == 1) != 0 {
		goto y
	}
	X = q
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
a:
	aX = m.G1
	if aX == 0 {
		goto B
	}
b:
	m.StepsLeft = b
	return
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
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+24))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = am
	c = as
	D = an
	E = ao
	s = ap
	t = aq
	u = ar
	goto f
d:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ag
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = af
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 28
	m.StepsLeft = b
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	v = az
	goto h
i:
	if d == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	f = d + 60
	i = aB
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	x = d
	y = i
	goto c
l:
	w = 0
	m.StepsLeft = b - 1
	aE = Fn3296(m, w, i, c, w)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		Z = d
		aa = c
		ab = f
		ac = i
		ad = s
		ae = t
		af = u
		ag = w
		goto d
	}
	o = aE
	goto m
n:
	if o != 0 {
		p = d
		J = o
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	aH = base.B2i32(j == 0)
	if j == 0 {
		x = j
		y = aH
		goto c
	}
	G = c + 36
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = G
	H = j
	I = G
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	m.StepsLeft = b
	return
r:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if z|K == 0 {
		goto b
	}
	k = z
	A = base.B2i32(z == 0)
	l = K
	goto s
t:
	if A != 0 {
		goto a
	}
	if l == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if L != aM {
		goto a
	}
	if L <= 0 {
		goto b
	}
	N = 0
	O = N
	P = N
	goto u
w:
	S = k + n
	T = 16
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S+T))))
	U = n + l
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U+T))))
	if aO != aP {
		goto a
	}
	V = 8
	aQ = *(*int32)(unsafe.Add(a, uint32(U+V)))
	aR = *(*int32)(unsafe.Add(a, uint32(S+V)))
	q = aR
	r = aQ
	goto x
y:
	m.StepsLeft = b - 1
	aT = Fn3288(m, 0, q, r, -1)
	a = m.M
	b = m.StepsLeft
	W = 1
	aU = m.G1
	if aU == W {
		Z = p
		aa = k
		ab = n
		ac = l
		ad = q
		ae = r
		af = B
		ag = W
		goto d
	}
	X = aT
	goto z
A:
	if X != 0 {
		goto a
	}
	C = B + 1
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = base.B2i32(Y <= C)
	if Y <= C {
		goto b
	}
	n = n + 16
	Q = aW
	R = r
	B = C
	goto v
B:
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aY | 33554432
	goto b
}
func Fn3596(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ak, al, am, an, ao, k, ap, aq, ar, as, at, f, c, L, N int32
	var g, au, av, aw, ax, ay, az, aA, h, aB, aC, O, aD, u, d, aE int32
	var P, aF, Q, R, aG, aH, aI, aJ, aK, S, aL, aM, i, C, aN, aO int32
	var aP, aQ, aR, aS, aT, D, aU, aV, T, aW, l, U, V, aX, W, aY int32
	var aZ, a0, a1, a2, E, a3, X, a4, e, F, a5, a6, a7, a8, Y, a9 int32
	var Z, G, ba, aa, bb, bc, ab, ac, n, bd, ad, ae, af, ag, be, bf int32
	var bg, bh, bi, bj, ah, bk, bl, bm, bn, bo, bp, bq, br, v, bs, bt int32
	var w, bu, ai, bv, bw, x, y, bx, aj, by, bz, H, z, bA, bB, bC int32
	var A, B, bD, bE, bF, j, I, J, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var K, bO, bP, bQ, bR, o, p, q, r, bS, bT, bU, bV, bW, bX, s int32
	var bY, bZ, b0 int32
	_ = bJ
	t = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	f = l0
	c = l1
	L = t
	N = t
	g = t
g:
	au = m.G1
	if au == 2 {
		goto h
	}
	h = t
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	u = L
	d = N
k:
	aE = m.G1
	if u != 0 {
		goto l
	}
	P = 1
m:
	if P != 0 {
		goto n
	}
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	v = u
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	w = v
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	x = w
	y = g
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	bz = m.G1
	if bz == 0 {
		goto x
	}
	H = x
	z = y
d:
	bA = m.G1
	if bA == 0 {
		goto y
	}
	A = c
	B = H
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	bF = m.G1
	if bF == 0 {
		goto c
	}
	j = A
	I = B
	J = z
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
E:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
I:
	bN = m.G1
	if bN == 0 {
		goto J
	}
c:
	bR = m.G1
	if bR == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = ap
	c = aq
	L = ar
	N = as
	g = at
	goto g
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = r
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
	m.StepsLeft = b
	return
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	h = aA
	goto i
j:
	aC = m.G0
	O = aC - 128
	m.G0 = O
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	u = base.B2i32(aD == 0)
	d = O
	goto k
l:
	P = aE
	goto m
n:
	aF = m.G1
	Q = 0
	if base.B2i32(aF == Q)|base.B2i32(h == Q) != 0 {
		goto M
	}
N:
	bo = m.G1
	if bo == 0 {
		goto c
	}
	goto o
M:
	R = 0
	aG = m.G1
	if aG == 2 {
		goto O
	}
	i = f
	C = R
P:
	aN = m.G1
	if aN == 2 {
		goto Q
	}
	D = R
R:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto S
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	l = T
	U = base.B2i32(aW&144 == 0)
T:
	if U != 0 {
		goto U
	}
	V = 1
V:
	if V != 0 {
		goto W
	}
X:
	a1 = m.G1
	if a1 == 0 {
		goto Y
	}
Z:
	E = l
aa:
	a3 = m.G1
	if a3 == 0 {
		goto ab
	}
	e = i
	F = E
ac:
	a5 = m.G1
	if a5 == 0 {
		goto ad
	}
	G = F
ae:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(D == 1) != 0 {
		goto af
	}
ag:
	bc = m.G1
	if bc == 0 {
		goto ah
	}
a:
	bn = m.G1
	if bn == 1 {
		o = c
		p = u
		q = g
		r = 0
		goto b
	}
	goto N
O:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	aM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i = aL
	C = aM
	goto P
e:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ag
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	goto a
Q:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	D = aT
	goto R
S:
	l = C
	U = C
	goto T
U:
	V = aU
	goto V
W:
	aX = m.G1
	W = 0
	if base.B2i32(aX == W)|base.B2i32(D == W) != 0 {
		goto ai
	}
aj:
	aZ = m.G1
	if aZ == 0 {
		goto ak
	}
	goto X
ai:
	m.StepsLeft = b - 1
	Fn2321(m, l)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		ae = i
		af = l
		ag = 0
		goto e
	}
	goto aj
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	E = a0
	goto aa
Y:
	a2 = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(a2)
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 7
	X = *(*int32)(unsafe.Add(a, uint32(E)+20))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+83)))
	e = X
	F = a4
	goto ac
ad:
	if F != 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if a6 != 0 {
		goto a
	}
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < a8 {
		goto al
	}
am:
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(Y)
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = a9 + 1
	Z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if Z == Y {
		goto a
	}
	G = Z
	goto ae
al:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto am
af:
	m.StepsLeft = b - 1
	Fn2316(m, G, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bb = m.G1
	if bb == aa {
		ae = e
		af = G
		ag = aa
		goto e
	}
	goto ag
ah:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 7
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	if ac == 0 {
		goto a
	}
	n = ac
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 7
	bd = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bd + 1
	ad = *(*int32)(unsafe.Add(a, uint32(n)+164))
	if ad != 0 {
		n = ad
		goto an
	}
	goto a
p:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+8)))
	v = base.B2i32(br&16 == 0)
	goto q
r:
	if v != 0 {
		j = c
		I = v
		J = g
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = base.B2i32(bt == 0)
	goto s
t:
	if w != 0 {
		H = w
		z = g
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if ai != 0 {
		H = ai
		z = g
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	x = bw
	y = bv
	goto u
v:
	m.StepsLeft = b - 1
	Fn2405(m, f, x, y, 0, 1424)
	a = m.M
	b = m.StepsLeft
	aj = 1
	by = m.G1
	if by == aj {
		o = c
		p = x
		q = y
		r = aj
		goto b
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto c
y:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = bC
	B = bB
	goto z
A:
	m.StepsLeft = b - 1
	Fn2405(m, f, B, A, 0, -1)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = A
		p = B
		q = z
		r = 2
		goto b
	}
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	bH = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bH)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 26
	goto E
F:
	m.StepsLeft = b - 1
	bJ = Fn2941(m, j, 0, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		o = j
		p = I
		q = J
		r = 3
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2942(m, d, j, f)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = j
		p = I
		q = J
		r = 4
		goto b
	}
	goto I
J:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = 74
	*(*uint8)(unsafe.Add(a, uint32(K)+19)) = uint8(bO)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(K)+16)))
	bQ = bP | 2048
	*(*uint16)(unsafe.Add(a, uint32(K)+16)) = uint16(bQ)
	goto c
K:
	m.G0 = d + 128
	goto L
}
func Fn3681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, O, P, Q, R, S, e, T, U, V, W, X, v, f, w, D int32
	var x, Y, Z, aa, ab, ac, ad, ae, n, af, o, E, ag, y, c, d int32
	var ah, F, ai, aj, p, ak, al, i, q, am, an, ao, r, ap, z, aq int32
	var ar, G, g, as, at, H, au, av, s, aw, ax, ay, j, az, aA, k int32
	var aB, aC, aD, aE, aF, A, B, C, aG, aH, aI, aJ, aK, aL, h, aM int32
	var aN, aO int32
	var I, aP, aQ, J, K, aR, aS, l, t, L, N int64
	u = 0
	I = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	v = l0
	f = l1
	w = l2
	D = u
	J = I
	K = I
	x = u
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	n = u
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	y = v
	c = w
	d = D
	l = J
	t = K
j:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(n == F) != 0 {
		goto k
	}
	p = y
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	i = p
	q = x
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	r = i
p:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	G = r
r:
	g = G
b:
	as = m.G1
	if as == 0 {
		goto s
	}
t:
	H = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = m.G1
	if au == 0 {
		goto v
	}
	s = H
w:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
	j = s
y:
	az = m.G1
	if az == 0 {
		goto z
	}
A:
	k = j
a:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 36
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	aQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	W = *(*int32)(unsafe.Add(a, uint32(e)+32))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = T
	f = X
	w = U
	D = V
	J = aP
	K = aQ
	x = W
	goto f
c:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = C
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = B
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 36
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
	n = ae
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	E = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	aR = *(*int64)(unsafe.Add(a, uint32(f)+40))
	aS = *(*int64)(unsafe.Add(a, uint32(f)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	y = E
	c = ag
	d = o
	l = aS
	t = aR
	goto j
k:
	m.StepsLeft = b - 1
	ai = Fn3687(m, d, c)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		A = y
		B = x
		C = 0
		goto c
	}
	p = ai
	goto l
m:
	if p != 0 {
		k = p
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = 0
	q = al
	goto n
o:
	if q != 0 {
		g = i
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if an == 0 {
		goto C
	}
	if L <= l {
		g = i
		goto b
	}
D:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = ao
	goto p
C:
	if L < l {
		goto D
	}
	g = i
	goto b
q:
	z = 1
	m.StepsLeft = b - 1
	aq = m.T0[r].(func(*base.Module, int32, int32, int32, int64) int32)(m, d, c, z, l)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == z {
		A = r
		B = q
		C = z
		goto c
	}
	G = aq
	goto r
s:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at == 0 {
		k = g
		goto a
	}
	if g != 0 {
		k = g
		goto a
	}
	goto t
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = av
	goto w
x:
	m.StepsLeft = b - 1
	ax = m.T0[s].(func(*base.Module, int32, int32, int32, int64) int32)(m, d, c, 0, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		A = s
		B = q
		C = 2
		goto c
	}
	j = ax
	goto y
z:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aA == 0 {
		k = j
		goto a
	}
	if j == 0 {
		H = j
		goto u
	}
	goto A
B:
	N = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC == 0 {
		goto E
	}
	if t <= N {
		goto d
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
d:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aD | base.B2i32(aF != 0) | 78
	m.StepsLeft = b
	return k
E:
	if t < N {
		goto F
	}
	goto d
	goto d
}
func Fn3740(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, p, C, q, D, E, e, f, F, G, r, s, H, g, t, u int32
	var v, c, w, x, I, k, J, l, n, h, y, z, K, A, o, L int32
	var i, B, d int32
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch j - 39 {
	case 0:
		goto i
	case 1, 2, 3, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		l = l0
		goto c
	case 4, 6:
		goto j
	case 39:
		goto d
	case 49:
		goto e
	default:
	}
	switch j - 110 {
	case 0:
		goto d
	default:
		l = l0
	case 10:
		goto e
	}
c:
	n = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = n + 1
	y = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if 245 < uint32((y-58)&255) {
		n = h
		goto k
	}
	z = h - 1
	if y&255 != 46 {
		i = z
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if uint32((K-58)&255) < 246 {
		i = z
		goto f
	}
	A = h
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = A + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if 245 < uint32((L-58)&255) {
		A = o
		goto l
	}
	i = o
f:
	if l0 != i {
		goto m
	}
	B = 0
n:
	d = B
a:
	m.StepsLeft = a
	return d
g:
	m.StepsLeft = a
	return 0
j:
	l = l0 + 1
	goto c
i:
	c = l0 + 1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if w != 39 {
		goto p
	}
	x = c + 1
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if I != 39 {
		d = x
		goto a
	}
	k = x
q:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(k)+1)))
	if J != 0 {
		c = k + 1
		goto o
	}
	d = 0
	goto a
e:
	s = 0
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if H != 39 {
		d = s
		goto a
	}
	g = s
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = l0 + g
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t+2))))
	if uint32((u-48)&255) < 10 {
		goto h
	}
	switch u&255 - 39 {
	case 0:
		goto s
	default:
		goto g
	case 26, 27, 28, 29, 30, 31, 58, 59, 60, 61, 62, 63:
		goto h
	}
d:
	p = l0 + 4
	if j&223 != 78 {
		goto t
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if C&223 != 85 {
		goto u
	}
	q = 108
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if D&223 != 76 {
		goto v
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	if E&223 == 76 {
		d = p
		goto a
	}
	e = l0 + 3
	f = q
b:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F)+uint32(_consts[53]))))
	if f == G {
		goto w
	}
	r = 0
x:
	m.StepsLeft = a
	return r
t:
	e = l0
	f = 110
	goto b
u:
	e = l0 + 1
	f = 117
	goto b
v:
	e = l0 + 2
	f = q
	goto b
w:
	r = p
	goto x
s:
	if (g+2)&1 != 0 {
		goto y
	}
	v = t + 3
z:
	m.StepsLeft = a
	return v
h:
	g = g + 1
	goto r
y:
	v = 0
	goto z
p:
	if w != 0 {
		k = c
		goto q
	}
	goto g
m:
	B = i
	goto n
}
func Fn3869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a3, k, b, a4, S, T, B, U, V, W, e, C, X, Y, Z, D int32
	var aa, l, ab, r, ac, E, ad, ae, F, s, af, ag, ah, ai, aj, ak int32
	var a5, al, f, a6, t, n, c, a7, am, G, a8, a9, ba, an, ao, ap int32
	var g, H, aq, ar, as, I, at, o, au, u, av, J, aw, ax, K, v int32
	var ay, az, aA, aB, aC, aD, bb, aE, h, bc, w, p, aF, aG, d, L int32
	var aH, N, aI, aJ, aK, i, O, aL, aM, aN, P, aO, q, aP, x, aQ int32
	var Q, aR, aS, R, y, aT, aU, aV, aW, aX, aY, bd, aZ, j, be, z int32
	var A, a0, a1, a2 int32
	a3 = m.G0
	k = a3 - 16
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a4) <= uint32(b) {
		S = -1
		*(*int32)(unsafe.Add(a, uint32(l2))) = S
		a2 = S
	} else {
		T = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		B = T & 255
		if 0 <= T {
			t = 1
			n = B
		} else {
			U = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
			V = U & 255
			if 0 <= U {
				t = 2
				n = B<<7&16256 | V
			} else {
				W = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
				if 0 <= W {
					t = 3
					n = V<<7&16256 | B<<14&2080768 | W
				} else {
					e = k + 8
					C = int32(*(*int8)(unsafe.Add(a, uint32(b))))
					if 0 <= C {
						*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(C) & 255
						f = 1
					} else {
						X = 255
						Y = C & X
						Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
						D = Z & X
						if 0 <= Z {
							*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(Y<<7&16256 | D)
							f = 2
						} else {
							aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
							l = (aa&127 | Y<<14) & 2080895
							if 0 <= aa {
								*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(l | D<<7&16256)
								f = 3
							} else {
								ab = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
								r = (D<<14 | ab&127) & 2080895
								if 0 <= ab {
									*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(r | l<<7)
									f = 4
								} else {
									ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
									E = ac | l<<14
									ad = base.I32_extend8_s(ac)
									if 0 <= ad {
										*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(E|r<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
										f = 5
									} else {
										ae = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
										F = ae&255 | r<<14
										s = r | l<<7
										if 0 <= ae {
											*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(F|E<<7&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
											f = 6
										} else {
											af = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
											ag = af&255 | E<<14
											if 0 <= af {
												ah = 7
												*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ag&-266354561|F<<(uint(ah)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>11))<<32
												f = ah
											} else {
												ai = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
												aj = ai&255 | F<<14
												ak = ag & 2080895
												if 0 <= ai {
													*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(aj&-266354561|ak<<7) | base.I64_extend_i32_u(int32(uint32(s)>>4))<<32
													f = 8
												} else {
													a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
													al = 15
													*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(aj<<8&532709120|(a5|ak<<(uint(al)%32))) | base.I64_extend_i32_u(int32(uint32(ad)>>3)&al|s<<4)<<32
													f = 9
												}
											}
										}
									}
								}
							}
						}
					}
					a6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
					t = f
					n = a6 & 2147483647
				}
			}
		}
		c = t + b
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		if n != 1 {
			a7 = *(*int32)(unsafe.Add(a, uint32(l3)))
			a0 = n
			a1 = a7
		} else {
			am = int32(*(*int8)(unsafe.Add(a, uint32(c))))
			G = am & 255
			a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
			a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
			ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
			if 0 <= am {
				w = 1
				p = G
			} else {
				an = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
				ao = an & 255
				if 0 <= an {
					w = 2
					p = G<<7&16256 | ao
				} else {
					ap = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
					if 0 <= ap {
						w = 3
						p = ao<<7&16256 | G<<14&2080768 | ap
					} else {
						g = k + 8
						H = int32(*(*int8)(unsafe.Add(a, uint32(c))))
						if 0 <= H {
							*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(H) & 255
							h = 1
						} else {
							aq = 255
							ar = H & aq
							as = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
							I = as & aq
							if 0 <= as {
								*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ar<<7&16256 | I)
								h = 2
							} else {
								at = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
								o = (at&127 | ar<<14) & 2080895
								if 0 <= at {
									*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(o | I<<7&16256)
									h = 3
								} else {
									au = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
									u = (I<<14 | au&127) & 2080895
									if 0 <= au {
										*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(u | o<<7)
										h = 4
									} else {
										av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
										J = av | o<<14
										aw = base.I32_extend8_s(av)
										if 0 <= aw {
											*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(J|u<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
											h = 5
										} else {
											ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
											K = ax&255 | u<<14
											v = u | o<<7
											if 0 <= ax {
												*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(K|J<<7&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
												h = 6
											} else {
												ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
												az = ay&255 | J<<14
												if 0 <= ay {
													aA = 7
													*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(az&-266354561|K<<(uint(aA)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>11))<<32
													h = aA
												} else {
													aB = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
													aC = aB&255 | K<<14
													aD = az & 2080895
													if 0 <= aB {
														*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aC&-266354561|aD<<7) | base.I64_extend_i32_u(int32(uint32(v)>>4))<<32
														h = 8
													} else {
														bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
														aE = 15
														*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aC<<8&532709120|(bb|aD<<(uint(aE)%32))) | base.I64_extend_i32_u(int32(uint32(aw)>>3)&aE|v<<4)<<32
														h = 9
													}
												}
											}
										}
									}
								}
							}
						}
						bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
						w = h
						p = bc & 2147483647
					}
				}
			}
			aF = ba - 1
			if p < aF {
				aG = p
			} else {
				aG = aF
			}
			*(*int32)(unsafe.Add(a, uint32(l2))) = aG
			d = w + c
			*(*int32)(unsafe.Add(a, uint32(l1))) = d
			L = 0
			*(*int32)(unsafe.Add(a, uint32(l3))) = L
			aH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
			N = aH & 255
			if L <= aH {
				z = 1
				A = N
			} else {
				aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
				aJ = aI & 255
				if 0 <= aI {
					z = 2
					A = N<<7&16256 | aJ
				} else {
					aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
					if 0 <= aK {
						z = 3
						A = aJ<<7&16256 | N<<14&2080768 | aK
					} else {
						i = k + 8
						O = int32(*(*int8)(unsafe.Add(a, uint32(d))))
						if 0 <= O {
							*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(O) & 255
							j = 1
						} else {
							aL = 255
							aM = O & aL
							aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
							P = aN & aL
							if 0 <= aN {
								*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aM<<7&16256 | P)
								j = 2
							} else {
								aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
								q = (aO&127 | aM<<14) & 2080895
								if 0 <= aO {
									*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(q | P<<7&16256)
									j = 3
								} else {
									aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
									x = (P<<14 | aP&127) & 2080895
									if 0 <= aP {
										*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(x | q<<7)
										j = 4
									} else {
										aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
										Q = aQ | q<<14
										aR = base.I32_extend8_s(aQ)
										if 0 <= aR {
											*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(Q|x<<7) | base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
											j = 5
										} else {
											aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
											R = aS&255 | x<<14
											y = x | q<<7
											if 0 <= aS {
												*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(R|Q<<7&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
												j = 6
											} else {
												aT = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
												aU = aT&255 | Q<<14
												if 0 <= aT {
													aV = 7
													*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aU&-266354561|R<<(uint(aV)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
													j = aV
												} else {
													aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
													aX = aW&255 | R<<14
													aY = aU & 2080895
													if 0 <= aW {
														*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX&-266354561|aY<<7) | base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
														j = 8
													} else {
														bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
														aZ = 15
														*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX<<8&532709120|(bd|aY<<(uint(aZ)%32))) | base.I64_extend_i32_u(int32(uint32(aR)>>3)&aZ|y<<4)<<32
														j = 9
													}
												}
											}
										}
									}
								}
							}
						}
						be = *(*int32)(unsafe.Add(a, uint32(k)+8))
						z = j
						A = be & 2147483647
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l1))) = z + d
			a0 = A
			a1 = L
		}
		a2 = a0 + a1 - 2
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = a2
	m.G0 = k + 16
	return
}
func Fn3971(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, al, am int32
	var h, i, o, C, D, p, E, q, r, an, ao, ap, aq, ar, as, at int32
	var s, au, av, F, aw, e, j, t, ax, G, ay, az, c, aA, u, aB int32
	var H, v, w, I, x, J, k, aC, K, y, aD, aE, L, l, n, aF int32
	var z, A, aG, N, aH, B, aI, O, aJ, P, aK, Q, R, S, T, U int32
	var V, W, X, Y, aL, aM, aN, aO, aP, aQ, f, aR, aS, aT int32
	g = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	h = l0
	i = l1
	o = g
	C = g
	D = g
	p = g
	E = g
	q = g
	r = g
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	s = g
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	e = C
	j = D
	t = E
i:
	ax = m.G1
	G = 0
	if base.B2i32(ax == G)|base.B2i32(s == G) != 0 {
		goto j
	}
	c = o
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	u = i
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	H = j
	v = q
	w = r
o:
	I = u
	x = H
	J = p
	k = t
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = m.G1
	if aC == 0 {
		goto q
	}
	l = I
	n = J
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	A = n
t:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	B = A
a:
	aI = m.G1
	if aI == 0 {
		goto w
	}
b:
	aK = m.G1
	if aK == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 36
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = *(*int32)(unsafe.Add(a, uint32(d)+32))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = ae
	i = am
	o = af
	C = ag
	D = ah
	p = ai
	E = aj
	q = ak
	r = al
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
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = X
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 36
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
	s = at
	goto g
h:
	av = m.G0
	F = av - 16
	m.G0 = F
	aw = *(*int32)(unsafe.Add(a, _consts[54]))
	e = F
	j = aw
	t = 0
	goto i
j:
	m.StepsLeft = b - 1
	ay = Fn3969(m, j, h)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		R = i
		S = o
		T = j
		U = p
		V = t
		W = q
		X = r
		Y = 0
		goto c
	}
	c = ay
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	u = base.B2i32(h <= 0)
	goto m
n:
	if u != 0 {
		goto b
	}
	H = h
	v = c + 12
	w = c + 20
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K + 4
	y = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aD&32 != 0 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	L = aE
z:
	*(*int32)(unsafe.Add(a, uint32(L+k))) = y
	l = y
	n = base.B2i32(y == 0)
	goto r
y:
	L = v
	goto z
s:
	if n != 0 {
		B = n
		goto a
	}
	z = l & 3
	if z != 0 {
		B = z
		goto a
	}
	A = z
	goto t
u:
	m.StepsLeft = b - 1
	Fn5611(m, c, l)
	a = m.M
	b = m.StepsLeft
	N = 1
	aH = m.G1
	if aH == N {
		R = l
		S = c
		T = x
		U = A
		V = k
		W = v
		X = w
		Y = N
		goto c
	}
	goto v
w:
	O = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = x - 1
	if P != 0 {
		I = aJ
		x = P
		J = B
		k = k + 4
		goto p
	}
	goto b
x:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&8192 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
B:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q&-4161537 | h<<15
	goto B
}
func Fn4039(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, H, I, J, K, L, t, N, O, b, u, P, Q, R, S, T int32
	var U, V, g, W, e, X, Y, h, i, v, w, Z, x, aa, ab, ac int32
	var y, d, ad, j, ae, z, af, ag, k, A, f, B, ah, p, C, ai int32
	var aj, D, ak, al, q, l, am, E, an, F, ao, ap, n, aq, ar, as int32
	var r, s, at, au, av, aw, ax, ay, G, az, aA, aB int32
	o = 0
	H = m.G1
	if H == 2 {
		goto e
	}
	b = l0
	u = o
f:
	P = m.G1
	if P == 2 {
		goto g
	}
	g = o
h:
	W = m.G1
	if W != 0 {
		goto i
	}
	e = base.B2i32(b == 0)
j:
	X = m.G1
	Y = m.G1
	if Y != 0 {
		goto k
	}
	if e != 0 {
		n = e
		goto a
	}
	if b&3 != 0 {
		n = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h&2048 != 0 {
		n = h
		goto a
	}
	i = h
	v = base.B2i32(h&16415 != 16389)
l:
	if v != 0 {
		goto m
	}
	w = 1
n:
	if w != 0 {
		goto o
	}
	d = i
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	l = d
r:
	am = m.G1
	if l != 0 {
		goto s
	}
	E = 1
t:
	if E != 0 {
		goto u
	}
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	n = l
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	as = m.G1
	if as == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = N
	u = O
	goto f
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = r
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 8
	m.StepsLeft = c
	return 0
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
	goto h
i:
	e = u
	goto j
k:
	i = e
	v = o
	goto l
m:
	w = X
	goto n
o:
	Z = m.G1
	x = 0
	if base.B2i32(Z == x)|base.B2i32(g == x) != 0 {
		goto A
	}
B:
	ab = m.G1
	if ab != 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	y = ac
D:
	d = y
	goto p
A:
	m.StepsLeft = c - 1
	Fn9522(m, b)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		r = i
		s = 0
		goto b
	}
	goto B
C:
	y = i
	goto D
q:
	if d&4096 != 0 {
		goto E
	}
	if d&8192 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	f = d
G:
	if f&8192 != 0 {
		goto H
	}
	if f&16777216 != 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+16)))
	q = al
d:
	l = base.B2i32(q < 33)
	goto r
E:
	j = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if j == 0 {
		k = d
		goto c
	}
	if j&3 != 0 {
		k = d
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ae&8 != 0 {
		k = d
		goto c
	}
	z = j + 16
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = af - 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	k = ag
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = k&-4173825 | 8192
	m.StepsLeft = c
	return b
F:
	A = d & -4165633
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	f = A
	goto G
H:
	if f&31 == 26 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = ah
K:
	C = 66584576
	if p&C != C {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+16))))
	D = aj - 12
M:
	q = int32(uint32(D) >> 2)
	goto d
J:
	if f&131072 != 0 {
		goto N
	}
	B = 1610612736
O:
	p = B
	goto K
N:
	B = 1879048193
	goto O
L:
	D = int32(uint32(p)>>17) & 508
	goto M
I:
	ak = *(*int32)(unsafe.Add(a, uint32(b+12)))
	q = ak
	goto d
s:
	E = am
	goto t
u:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(g == 1) != 0 {
		goto P
	}
Q:
	goto v
P:
	m.StepsLeft = c - 1
	Fn3987(m, b, 32)
	a = m.M
	c = m.StepsLeft
	F = 1
	ao = m.G1
	if ao == F {
		r = l
		s = F
		goto b
	}
	goto Q
w:
	m.StepsLeft = c
	return b
x:
	m.StepsLeft = c - 1
	Fn5185(m, b)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		r = n
		s = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aB, aC, aD, aE, aF, B, aG, aH, aI, aJ, j, d, c, R, aK int32
	var aL, aM, aN, aO, aP, aQ, i, aR, ac, aS, ad, aT, aU, S, aV, f int32
	var aW, k, aX, T, g, aY, ae, aZ, af, a0, a1, ag, a2, a3, a4, a5 int32
	var a6, l, a7, a8, a9, ba, bb, C, D, n, U, ah, bc, bd, be, bf int32
	var bg, bh, bi, o, bj, p, bk, ai, q, E, bl, bm, aj, bn, bo, ak int32
	var h, bp, al, bq, r, V, br, am, F, G, H, bs, bt, an, bu, W int32
	var bv, I, X, Y, bw, ao, bx, by, ap, aq, ar, bz, bA, Z, bB, bC int32
	var bD, J, K, L, N, bE, bF, bG, bH, bI, bJ, s, bK, bL, bM, as int32
	var bN, e, bO, bP, O, P, at, au, bQ, bR, bS, bT, av, t, bU, aa int32
	var aw, ax, bV, ay, az, bW, bX, aA, u, v, w, bY, bZ, b0, x, y int32
	var z, A, b1, b2, b3, b4, b5, b6, Q, b7, b8, b9 int32
	ab = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	j = l0
	d = l1
	c = l2
	R = ab
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	i = ab
h:
	aR = m.G1
	if j != 0 {
		goto i
	}
	ac = 1
j:
	if ac != 0 {
		goto k
	}
	f = j
l:
	aW = m.G1
	if aW != 0 {
		goto m
	}
	k = base.B2i32(c == 0)
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	g = k
p:
	aY = m.G1
	if g != 0 {
		goto q
	}
	ae = 1
r:
	if ae != 0 {
		goto s
	}
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	e = d
v:
	bO = m.G1
	bP = m.G1
	if bP != 0 {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&2048 != 0 {
		u = O
		v = e
		w = g
		goto b
	}
	P = O
	at = base.B2i32(O&16415 != 16389)
x:
	if at != 0 {
		goto y
	}
	au = 1
z:
	if au != 0 {
		goto A
	}
	t = P
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	u = t
	v = e
	w = g
b:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 4) != 0 {
		goto D
	}
E:
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	aH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = aG
	d = aJ
	c = aH
	R = aI
	goto f
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = A
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = z
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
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
	i = aQ
	goto h
i:
	ac = aR
	goto j
k:
	aS = m.G1
	ad = 0
	if base.B2i32(aS == ad)|base.B2i32(i == ad) != 0 {
		goto G
	}
	S = j
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	f = S
	goto l
G:
	m.StepsLeft = b - 1
	aT = Fn3992(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		x = j
		y = d
		z = R
		A = 0
		goto a
	}
	S = aT
	goto H
I:
	m.StepsLeft = b
	return S
m:
	k = R
	goto n
o:
	if k != 0 {
		u = f
		v = d
		w = k
		goto b
	}
	if c&3 != 0 {
		u = f
		v = d
		w = k
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&2048 != 0 {
		u = f
		v = d
		w = T
		goto b
	}
	g = base.B2i32(T&16415 != 16389)
	goto p
q:
	ae = aY
	goto r
s:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
K:
	goto t
J:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	a0 = m.G1
	if a0 == af {
		x = f
		y = d
		z = g
		A = af
		goto a
	}
	goto K
u:
	ag = 0
	a2 = m.G1
	if a2 == 2 {
		goto L
	}
	C = f
	D = d
	n = c
	U = 1
	ah = ag
M:
	bc = m.G1
	if bc == 2 {
		goto N
	}
	o = ag
O:
	bj = m.G1
	if bj != 0 {
		goto P
	}
	p = base.B2i32(2 <= uint32(C))
Q:
	bk = m.G1
	if bk == 0 {
		goto R
	}
	q = C
	E = D
S:
	bl = m.G1
	if bl|E == 0 {
		h = q >> 1
		goto T
	}
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(o == aj) != 0 {
		goto U
	}
	ak = p
V:
	h = ak
T:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	F = q
	G = E
	H = h
X:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(o == 1) != 0 {
		goto Y
	}
	W = F
Z:
	bv = m.G1
	if bv == 0 {
		goto aa
	}
	I = W
	X = G
	Y = H
ab:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(o == 2) != 0 {
		goto ac
	}
ad:
	by = m.G1
	if by == 0 {
		goto ae
	}
	ap = I
	aq = X
	ar = Y
af:
	bz = m.G1
	if bz == 0 {
		goto ag
	}
	Z = ap
ah:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(o == 3) != 0 {
		goto ai
	}
aj:
	bD = m.G1
	if bD == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G1
	if bN == 1 {
		x = f
		y = d
		z = g
		A = 2
		goto a
	}
	e = as
	goto v
L:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = a7
	D = bb
	n = a8
	U = a9
	ah = ba
	goto M
c:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = N
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	as = 0
	goto d
N:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	o = bi
	goto O
P:
	p = ah
	goto Q
R:
	if p != 0 {
		I = C
		X = D
		Y = p
		goto ab
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	q = ai
	E = base.B2i32(ai&1 == 0)
	goto S
U:
	m.StepsLeft = b - 1
	bn = Fn7412(m, q)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		J = q
		K = E
		L = p
		N = 0
		goto c
	}
	ak = bn
	goto V
W:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if al&8192 != 0 {
		goto al
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n+12)))
	r = bq
am:
	if h <= r {
		goto an
	}
	V = r
ao:
	br = *(*int32)(unsafe.Add(a, _consts[54]))
	if U != 0 {
		goto ap
	}
	am = 0
aq:
	F = am
	G = V
	H = br
	goto X
al:
	r = int32(uint32(al)>>15) & 127
	goto am
an:
	if h < 0 {
		ap = r
		aq = h
		ar = h
		goto af
	}
	V = h
	goto ao
ap:
	am = r - V
	goto aq
Y:
	m.StepsLeft = b - 1
	bt = Fn4001(m, n, H, F, G)
	a = m.M
	b = m.StepsLeft
	an = 1
	bu = m.G1
	if bu == an {
		J = F
		K = G
		L = H
		N = an
		goto c
	}
	W = bt
	goto Z
aa:
	as = W
	goto d
ac:
	ao = 1
	m.StepsLeft = b - 1
	Fn10804(m, I, 0, ao)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == ao {
		J = I
		K = X
		L = Y
		N = 2
		goto c
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bA = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = bA
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5041(m, Z, 25254220, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		J = Z
		K = aq
		L = ar
		N = 3
		goto c
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	P = f
	at = g
	goto x
y:
	au = bO
	goto z
A:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(i == 3) != 0 {
		goto ar
	}
as:
	bS = m.G1
	if bS != 0 {
		goto at
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bT
au:
	t = av
	goto B
ar:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		x = P
		y = e
		z = g
		A = 3
		goto a
	}
	goto as
at:
	av = P
	goto au
C:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = 8192
	ax = aa & aw
	if t&aw != 0 {
		goto av
	}
	az = c + 12
	bW = *(*int32)(unsafe.Add(a, uint32(az)))
	if ax != 0 {
		goto aw
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aA = bX
ax:
	*(*int32)(unsafe.Add(a, uint32(az))) = bW - aA
	m.StepsLeft = b
	return e
av:
	if ax != 0 {
		goto ay
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ay = bV
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = t&4161536 - ay<<15 | t&-4161537
	m.StepsLeft = b
	return e
ay:
	ay = int32(uint32(aa)>>15) & 127
	goto az
aw:
	aA = int32(uint32(aa)>>15) & 127
	goto ax
D:
	m.StepsLeft = b - 1
	Fn5185(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		x = u
		y = v
		z = w
		A = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4266(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, az, aA, aB, aC, aD, h, aE, aF, aG, aH, aI, aJ, e, i, ab int32
	var ac, K, L, aK, aL, aM, aN, aO, aP, aQ, o, aR, aS, ad, t, p int32
	var aT, ae, af, ag, aU, u, N, q, j, aV, ah, O, aW, aX, c, aY int32
	var P, ai, aZ, Q, v, aj, d, ak, w, x, a0, a1, al, am, an, R int32
	var S, a2, ao, a3, a4, a5, a6, a7, y, a8, a9, ba, bb, T, U, V int32
	var ap, bc, bd, be, bf, bg, bh, bi, W, bj, bk, k, z, A, f, bl int32
	var aq, ar, bm, bn, bo, bp, X, bq, Y, br, bs, as, bt, at, au, bu int32
	var bv, bw, bx, by, bz, B, bA, bB, bC, av, aw, bD, Z, bE, g, C int32
	var r, s, bF, D, bG, bH, bI, bJ, aa, bK, bL, bM, ax, ay, bN, E int32
	var F, G, H, I, J, bO, bP, bQ, bR, bS, bT, l, bU, bV, bW int32
	n = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	e = l0
	i = l1
	ab = n
	ac = n
	K = n
	L = n
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	o = n
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	t = ab
	p = ac
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	u = i
	N = t
	q = K
	j = L
m:
	aV = m.G1
	ah = 0
	if base.B2i32(aV == ah)|base.B2i32(o == ah) != 0 {
		goto n
	}
	c = u
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	d = c
	ak = N
	w = q
	x = j
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	S = ak
s:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	Z = d
u:
	bE = m.G1
	if bE == 0 {
		ay = Z
		goto v
	}
	g = Z
	C = S
	r = w
	s = x
b:
	bF = m.G1
	if bF != 0 {
		goto w
	}
	D = p + 12
x:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
z:
	bI = m.G1
	if bI == 0 {
		goto A
	}
	aa = e
B:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(o == 3) != 0 {
		goto C
	}
	ax = g
D:
	ay = ax
v:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = aE
	i = aJ
	ab = aF
	ac = aG
	K = aH
	L = aI
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = J
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = I
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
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
	aS = m.G0
	ad = aS - 16
	m.G0 = ad
	t = base.B2i32(i&1 == 0)
	p = ad
	goto k
l:
	if t != 0 {
		d = i
		ak = t
		w = K
		x = L
		goto q
	}
	ae = i >> 1
	af = i >> 31
	ag = ae ^ af
	aU = *(*int32)(unsafe.Add(a, _consts[36]))
	u = aU
	N = ag
	q = ag - af
	j = ae
	goto m
n:
	O = 1
	m.StepsLeft = b - 1
	aW = Fn4179(m, u, O, O)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == O {
		E = e
		F = u
		G = N
		H = q
		I = j
		J = 0
		goto a
	}
	c = aW
	goto o
p:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&16384 != 0 {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = q
	Q = P
	v = 1
G:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = v
	if 0 <= j {
		g = c
		C = Q
		r = v
		s = j
		goto b
	}
	aj = Q & -8193
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	g = c
	C = aj
	r = v
	s = j
	goto b
F:
	ai = P&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	Q = ai
	v = q
	goto G
r:
	a1 = base.B2i32(d == 0)
	if d == 0 {
		R = a1
		goto c
	}
	al = d & 2
	if al != 0 {
		R = al
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = base.B2i32(am&31 == 10)
	if am&31 == 10 {
		g = d
		C = an
		r = w
		s = x
		goto b
	}
	R = an
c:
	S = R
	goto s
t:
	ao = 0
	a3 = m.G1
	if a3 == 2 {
		goto H
	}
	T = e
	U = d
	V = 37
	ap = ao
I:
	bc = m.G1
	if bc == 2 {
		goto J
	}
	W = ao
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	z = T
	A = U
	f = ap
M:
	bl = m.G1
	aq = 0
	if base.B2i32(bl == aq)|base.B2i32(W == aq) != 0 {
		goto N
	}
O:
	bn = m.G1
	if bn == 0 {
		goto P
	}
	X = z
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(W == 1) != 0 {
		goto R
	}
	as = A
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = 1
	bD = m.G1
	if bD == aw {
		E = e
		F = d
		G = S
		H = w
		I = x
		J = aw
		goto a
	}
	Z = av
	goto u
H:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	T = a8
	U = a9
	V = ba
	ap = bb
	goto I
e:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = au
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(B))) = at
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	av = 0
	goto d
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	W = bi
	goto K
L:
	bk = m.G0
	k = bk - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	z = k + 12
	A = k + 8
	f = k
	goto M
N:
	ar = 1
	m.StepsLeft = b - 1
	Fn7391(m, z, A, ar)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == ar {
		at = z
		au = 0
		goto e
	}
	goto O
P:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = bp
	goto Q
R:
	Y = 1
	m.StepsLeft = b - 1
	br = Fn10839(m, X, V, Y, f)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == Y {
		at = X
		au = Y
		goto e
	}
	as = br
	goto S
T:
	m.G0 = f + 16
	av = as
	goto d
w:
	D = C
	goto x
y:
	m.StepsLeft = b - 1
	Fn4264(m, e, g, 0, D)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		E = e
		F = g
		G = D
		H = r
		I = s
		J = 2
		goto a
	}
	goto z
A:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aa = bJ
	goto B
C:
	m.StepsLeft = b - 1
	bL = Fn4198(m, aa)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		E = aa
		F = g
		G = D
		H = r
		I = s
		J = 3
		goto a
	}
	ax = bL
	goto D
E:
	m.G0 = p + 16
	m.StepsLeft = b
	return ay
}
func Fn4291(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, X, Y, Z, aa, ab, t, ac, ad, d, u, ae, af, ag, ah, ai int32
	var aj, ak, l, al, v, g, w, am, an, ao, n, c, x, y, f, z int32
	var A, B, ap, o, aq, ar, as, p, C, D, E, F, q, G, H, at int32
	var I, J, i, K, L, au, j, h, av, N, r, aw, ax, e, ay, O int32
	var az, P, Q, R, aA, aB, s, aC, S, aD, aE, T, U, V, aF, aG int32
	var aH, aI, aJ, aK, W, aL, aM, aN int32
	k = 0
	X = m.G1
	if X == 2 {
		goto b
	}
	d = l0
	u = k
c:
	ae = m.G1
	if ae == 2 {
		goto d
	}
	l = k
e:
	al = m.G1
	if al == 0 {
		goto f
	}
	g = u
	w = k
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	j = d
	h = g
i:
	av = m.G1
	N = 0
	if base.B2i32(av == N)|base.B2i32(l == N) != 0 {
		goto j
	}
	e = j
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	Q = e
	R = h
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	s = Q
o:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 8
	ab = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = ac
	u = ad
	goto c
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = V
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(W))) = T
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	m.StepsLeft = b
	return 0
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	l = ak
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	g = v
	w = base.B2i32(v&8192 == 0)
	goto g
h:
	if w != 0 {
		Q = d
		R = g
		goto m
	}
	if g&16384 == 0 {
		goto s
	}
	n = d + 12
	c = int32(uint32(g)>>15) & 511
t:
	if c == 0 {
		goto u
	}
	x = c & 3
	y = 0
	if 4 <= uint32(c) {
		goto v
	}
	E = y
	F = c
w:
	q = n + F<<2 - 4
	G = E
	H = x
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	I = G + base.I32_popcnt(at)
	J = H - 1
	if J != 0 {
		q = q - 4
		G = I
		H = J
		goto x
	}
	i = I
y:
	if 1073741823 < uint32(i) {
		goto z
	}
	K = i
A:
	L = 1
	m.StepsLeft = b
	return K<<(uint(L)%32) | L
z:
	au = *(*int32)(unsafe.Add(a, _consts[36]))
	j = au
	h = i
	goto i
s:
	an = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = an
	c = ao
	goto t
u:
	K = 0
	goto A
v:
	f = n + c<<2 - 16
	z = y
	A = c
	B = c & -4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 4
	aq = *(*int32)(unsafe.Add(a, uint32(f+o)))
	ar = *(*int32)(unsafe.Add(a, uint32(f+8)))
	as = *(*int32)(unsafe.Add(a, uint32(f+12)))
	p = base.I32_popcnt(ap) + (base.I32_popcnt(aq) + (base.I32_popcnt(ar) + (base.I32_popcnt(as) + z)))
	C = A - o
	D = B - o
	if D != 0 {
		f = f - 16
		z = p
		A = C
		B = D
		goto B
	}
	if x == 0 {
		i = p
		goto y
	}
	E = p
	F = C
	goto w
j:
	r = 1
	m.StepsLeft = b - 1
	aw = Fn4179(m, j, r, r)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == r {
		T = j
		U = h
		V = 0
		goto a
	}
	e = aw
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O&16384 != 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(az))) = h
	P = 1
D:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = P
	m.StepsLeft = b
	return e
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = O&-16744449 | 32768
	P = h
	goto D
n:
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	s = aB
	goto o
p:
	m.StepsLeft = b - 1
	Fn5041(m, s, 25194028, 0)
	a = m.M
	b = m.StepsLeft
	S = 1
	aD = m.G1
	if aD == S {
		T = s
		U = R
		V = S
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4571(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ak, al, am, an, ao, q, ap, aq, ar, as, z, P, Q, A, at int32
	var au, av, aw, ax, ay, az, d, aA, aB, r, l, n, o, aC, R, B int32
	var aD, aE, aF, aG, aH, S, aI, aJ, s, T, aK, aL, aM, aN, aO, aP int32
	var aQ, U, aR, V, e, W, aS, aT, aU, X, aV, aW, C, aX, Y, aY int32
	var aZ, a0, a1, a2, a3, a4, Z, a5, a6, a7, aa, a8, c, a9, ba, ab int32
	var bb, t, bc, ac, bd, be, u, bf, v, f, bg, bh, D, E, bi, F int32
	var bj, bk, bl, bm, bn, G, bo, bp, bq, w, ad, ae, br, bs, bt, bu int32
	var bv, bw, bx, af, by, bz, H, I, J, bA, ag, bB, bC, ah, bD, bE int32
	var bF, bG, bH, bI, bJ, K, bK, bL, bM, ai, bN, g, bO, bP, bQ, bR int32
	var L, bS, N, bT, bU, x, bV, bW, bX, aj, bY, bZ, O, b0, b1, b2 int32
	var h, i, j, k, b3, b4, b5, b6, b7, b8, y, b9, ca, cb int32
	p = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	z = l0
	P = p
	Q = p
	A = p
h:
	at = m.G1
	if at == 2 {
		goto i
	}
	d = p
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	l = z
	n = P
	o = Q
l:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(d == R) != 0 {
		goto m
	}
	c = A
n:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	t = n
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	v = l
	f = t
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	E = v
t:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
	g = E
v:
	bO = m.G1
	if bO|g == 0 {
		aj = g
		goto w
	}
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	L = g
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	N = L
b:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	x = N
B:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	aj = x
w:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	O = aj
G:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(d == 5) != 0 {
		goto H
	}
I:
	b2 = m.G1
	if b2 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	z = ap
	P = as
	Q = aq
	A = ar
	goto h
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = k
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	m.StepsLeft = b
	return 0
i:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	d = az
	goto j
k:
	aB = m.G0
	r = aB - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	l = 0
	n = r + 12
	o = r
	goto l
m:
	B = 0
	aD = m.G1
	if aD == 2 {
		goto K
	}
	s = n
	T = B
L:
	aK = m.G1
	if aK == 2 {
		goto M
	}
	U = B
N:
	aR = m.G1
	if aR == 0 {
		goto O
	}
	e = T
	W = B
P:
	aS = m.G1
	if aS == 0 {
		goto Q
	}
R:
	aU = m.G1
	X = 0
	if base.B2i32(aU == X)|base.B2i32(U == X) != 0 {
		goto S
	}
	C = e
T:
	aX = m.G1
	if aX == 0 {
		goto U
	}
V:
	Y = C
W:
	aY = m.G1
	if aY == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = m.G1
	if a8 == 1 {
		h = l
		i = n
		j = A
		k = 0
		goto a
	}
	c = aa
	goto n
K:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	s = aI
	T = aJ
	goto L
Y:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = s
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = e
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 8
	aa = 0
	goto c
M:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	U = aQ
	goto N
O:
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	e = V
	W = base.B2i32(V == 0)
	goto P
Q:
	if W != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT&31 == 5 {
		Y = e
		goto W
	}
d:
	goto R
S:
	m.StepsLeft = b - 1
	aV = Fn7627(m, e, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto Y
	}
	C = aV
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	goto V
X:
	aa = Y
	goto c
o:
	m.StepsLeft = b - 1
	ba = Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bb = m.G1
	if bb == ab {
		h = l
		i = n
		j = c
		k = ab
		goto a
	}
	t = ba
	goto p
q:
	if t < 0 {
		u = l
		goto e
	}
	ac = t & 16777215
	bd = *(*int32)(unsafe.Add(a, _consts[15]))
	if bd <= ac {
		u = 0
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[16])))
	u = be
e:
	bf = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = u
	f = base.B2i32(bf != 1)
	goto r
s:
	if f != 0 {
		N = v
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v+71))))
	D = bh & 1
	if D != 0 {
		N = D
		goto b
	}
	E = D
	goto t
u:
	F = 0
	bj = m.G1
	if bj == 2 {
		goto Z
	}
	w = c
	ad = F
	ae = F
aa:
	br = m.G1
	if br == 2 {
		goto ab
	}
	af = F
ac:
	by = m.G1
	if by == 0 {
		goto ad
	}
	I = ad
	J = ae
ae:
	bA = m.G1
	ag = 0
	if base.B2i32(bA == ag)|base.B2i32(af == ag) != 0 {
		goto af
	}
	ah = w
ag:
	bD = m.G1
	if bD == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = m.G1
	if bN == 1 {
		h = E
		i = f
		j = c
		k = 2
		goto a
	}
	g = ai
	goto v
Z:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	w = bo
	ad = bq
	ae = bp
	goto aa
ai:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = w
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	ai = 0
	goto f
ab:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	af = bx
	goto ac
ad:
	bz = m.G0
	H = bz - 16
	m.G0 = H
	I = H + 12
	J = H
	goto ae
af:
	m.StepsLeft = b - 1
	bB = Fn9583(m, w, I)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto ai
	}
	ah = bB
	goto ag
ah:
	m.G0 = J + 16
	ai = ah
	goto f
x:
	m.StepsLeft = b - 1
	bQ = Fn4567(m, g)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		h = g
		i = f
		j = c
		k = 3
		goto a
	}
	L = bQ
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	m.G0 = o + 16
	m.StepsLeft = b
	return L
A:
	bU = *(*int32)(unsafe.Add(a, _consts[10]))
	x = bU
	goto B
C:
	m.StepsLeft = b - 1
	Fn5041(m, x, 25361463, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = x
		i = f
		j = c
		k = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bZ = *(*int32)(unsafe.Add(a, _consts[10]))
	O = bZ
	goto G
H:
	m.StepsLeft = b - 1
	Fn5041(m, O, 25356898, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = O
		i = f
		j = c
		k = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ao, ap, aq, ar, as, j, at, au, av, aw, ax, ay, O, f, k int32
	var t, P, Q, az, aA, aB, aC, aD, aE, aF, g, aG, aH, aI, c, u int32
	var v, aJ, aK, aL, R, F, aM, aN, aO, aP, aQ, w, aR, aS, aT, aU int32
	var h, x, S, G, aV, aW, aX, aY, aZ, a0, a1, H, a2, a3, y, a4 int32
	var T, a5, a6, d, a7, I, a8, a9, U, ba, bb, V, bc, W, X, Y int32
	var bd, be, bf, bg, bh, bi, z, bj, bk, bl, J, bm, Z, r, bn, bo int32
	var aa, bp, ab, bq, ac, br, ad, A, B, bs, ae, bt, bu, bv, e, bw int32
	var bx, C, by, s, bz, af, bA, bB, bC, bD, bE, ag, bF, bG, D, ah int32
	var bH, bI, bJ, bK, bL, bM, bN, ai, bO, bP, K, bQ, aj, bR, bS, ak int32
	var bT, bU, bV, bW, bX, bY, bZ, al, b0, b1, b2, am, b3, i, b4, b5 int32
	var b6, b7, L, an, b8, b9, ca, E, cb, l, n, o, p, cc, cd, ce int32
	var cf, cg, ch, q, ci, cj, ck int32
	_ = b9
	N = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	O = l0
	f = l1
	k = l2
	t = l3
	P = l4
	Q = N
i:
	az = m.G1
	if az == 2 {
		goto j
	}
	g = N
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	c = O
	u = P
	v = Q
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
o:
	aL = m.G1
	R = 0
	if base.B2i32(aL == R)|base.B2i32(g == R) != 0 {
		goto p
	}
	Z = u
q:
	r = Z
e:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	ab = k
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	A = ab
	B = r
u:
	bs = m.G1
	if A != 0 {
		goto v
	}
	ae = 1
w:
	if ae == 0 {
		E = B
		goto b
	}
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	e = B
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	C = A
A:
	by = m.G1
	if by == 0 {
		goto B
	}
	s = C
C:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	i = c
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
G:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	b7 = m.G1
	if b7 == 0 {
		goto J
	}
	L = i
	an = s
K:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	E = e
b:
	cb = m.G1
	if cb == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = at
	f = ay
	k = au
	t = av
	P = aw
	Q = ax
	goto i
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = p
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = v
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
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
	g = aF
	goto k
l:
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c = aI
	u = 2
	v = aH
	goto m
n:
	switch k {
	case 0:
		r = u
		goto e
	case 1:
		goto O
	default:
	}
	goto o
O:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	r = aK
	goto e
p:
	F = 0
	aM = m.G1
	if aM == 2 {
		goto P
	}
	h = k
	x = t
	S = F
	G = F
Q:
	aV = m.G1
	if aV == 2 {
		goto R
	}
	H = F
S:
	a2 = m.G1
	if a2 == 0 {
		goto T
	}
	y = S
U:
	a4 = m.G1
	T = 0
	if base.B2i32(a4 == T)|base.B2i32(H == T) != 0 {
		goto V
	}
	d = y
W:
	a7 = m.G1
	if a7 != 0 {
		goto X
	}
	I = base.B2i32(h <= 0)
Y:
	a8 = m.G1
	if a8 == 0 {
		goto Z
	}
aa:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(H == 1) != 0 {
		goto ab
	}
ac:
	bb = m.G1
	if bb == 0 {
		goto ad
	}
c:
	bc = m.G1
	if bc == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bm = m.G1
	if bm == 1 {
		l = c
		n = k
		o = u
		p = 0
		goto a
	}
	Z = J
	goto q
P:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = aR
	x = aU
	S = aS
	G = aT
	goto Q
f:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	J = 0
	goto d
R:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	H = a1
	goto S
T:
	a3 = *(*int32)(unsafe.Add(a, _consts[54]))
	y = a3
	goto U
V:
	m.StepsLeft = b - 1
	a5 = Fn3969(m, y, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		W = y
		X = G
		Y = 0
		goto f
	}
	d = a5
	goto W
X:
	I = G
	goto Y
Z:
	if I != 0 {
		goto c
	}
	if x == 0 {
		goto c
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3973(m, d, 0, h, x, d)
	a = m.M
	b = m.StepsLeft
	U = 1
	ba = m.G1
	if ba == U {
		W = d
		X = I
		Y = U
		goto f
	}
	goto ac
ad:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V&-4161537 | h<<15
	J = d
	goto d
ae:
	J = d
	goto d
r:
	m.StepsLeft = b - 1
	bo = Fn3989(m, c, r)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bp = m.G1
	if bp == aa {
		l = c
		n = k
		o = r
		p = aa
		goto a
	}
	ab = bo
	goto s
t:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&8192 != 0 {
		goto af
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ad = br
ag:
	A = base.B2i32(ad != v)
	B = 2
	goto u
af:
	ad = int32(uint32(ac)>>15) & 127
	goto ag
v:
	ae = bs
	goto w
x:
	m.StepsLeft = b - 1
	bu = Fn11038(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		l = c
		n = A
		o = B
		p = 2
		goto a
	}
	e = bu
	goto y
z:
	bx = *(*int32)(unsafe.Add(a, uint32(f+8)))
	C = base.B2i32(bx == 0)
	goto A
B:
	if C != 0 {
		L = c
		an = C
		goto K
	}
	s = f + 4
	goto C
D:
	af = 0
	bA = m.G1
	if bA == 2 {
		goto ah
	}
	D = v
	ah = af
ai:
	bH = m.G1
	if bH == 2 {
		goto aj
	}
	ai = af
ak:
	bO = m.G1
	if bO == 0 {
		goto al
	}
	K = ah
am:
	bQ = m.G1
	aj = 0
	if base.B2i32(bQ == aj)|base.B2i32(ai == aj) != 0 {
		goto an
	}
	ak = D
ao:
	bT = m.G1
	if bT == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b3 = m.G1
	if b3 == 1 {
		l = c
		n = s
		o = e
		p = 3
		goto a
	}
	i = am
	goto E
ah:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	bG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	D = bF
	ah = bG
	goto ai
aq:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(al))) = D
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = K
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
	am = 0
	goto g
aj:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ai = bN
	goto ak
al:
	bP = *(*int32)(unsafe.Add(a, _consts[54]))
	K = bP
	goto am
an:
	m.StepsLeft = b - 1
	bR = Fn3969(m, K, D)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto aq
	}
	ak = bR
	goto ao
ap:
	am = ak
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if i == 0 {
		E = e
		goto b
	}
	if i&3 != 0 {
		E = e
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn5611(m, f, i)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		l = i
		n = s
		o = e
		p = 4
		goto a
	}
	goto I
J:
	m.StepsLeft = b
	return e
L:
	m.StepsLeft = b - 1
	b9 = Fn4039(m, L)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		l = L
		n = an
		o = e
		p = 5
		goto a
	}
	goto M
N:
	m.StepsLeft = b
	return E
}
func Fn4791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, bP, bQ, bR, bS, w, bT, bU, bV, bW, bX, aO, f, c, x, aP int32
	var bY, bZ, b0, b1, b2, b3, b4, g, b5, b6, aQ, H, j, b7, b8, b9 int32
	var aR, ae, ca, cb, cc, cd, ce, I, cf, cg, ch, ci, h, J, aS, af int32
	var cj, ck, cl, cm, cn, co, cp, ag, cq, cr, K, cs, aT, ct, cu, d int32
	var cv, ah, cw, cx, aU, cy, cz, aV, cA, aW, aX, aY, cB, cC, cD, cE int32
	var cF, cG, L, cH, cI, cJ, ai, cK, aZ, N, cL, cM, O, P, cN, cO int32
	var cP, cQ, cR, cS, Q, cT, cU, cV, cW, R, aj, ak, al, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, a0, a1, c5, c6, a2, c7, c8, c9, da, db, dc int32
	var dd, S, de, df, dg, a3, a4, dh, am, di, dj, a5, a6, a7, an, a8 int32
	var dk, dl, dm, i, k, l, dn, a9, do, n, dp, dq, dr, ds, dt, T int32
	var du, dv, dw, dx, ao, ba, bb, bc, dy, dz, dA, dB, dC, dD, dE, ap int32
	var dF, dG, bd, U, aq, dH, be, bf, bg, o, p, bh, ar, V, bi, dI int32
	var bj, dJ, as, bk, W, y, at, au, z, A, av, aw, dK, bl, bm, dL int32
	var dM, X, bn, dN, ax, dO, Y, Z, dP, dQ, bo, dR, bp, bq, br, dS int32
	var dT, dU, dV, dW, dX, aa, dY, dZ, d0, bs, d1, ay, d2, az, d3, bt int32
	var d4, B, bu, d5, d6, d7, aA, d8, aB, d9, e, ea, eb, ec, ed, ee int32
	var C, ef, eg, eh, ei, ej, aC, aD, bv, bw, bx, ek, el, em, en, eo int32
	var ep, eq, aE, er, es, by, aF, aG, et, bz, bA, bB, bC, q, aH, aI int32
	var aJ, bD, eu, bE, ev, aK, bF, ab, aL, aM, D, aN, ew, bG, bH, ex int32
	var ey, ac, ez, E, eA, bI, eB, bJ, eC, bK, bL, eD, eE, eF, eG, eH int32
	var eI, F, eJ, eK, eL, bM, eM, bN, ad, eN, eO, eP, eQ, r, s, t int32
	var u, v, eR, eS, eT, eU, eV, eW, G, eX, eY, eZ int32
	_ = eO
	bO = m.G1
	if bO == 2 {
		goto o
	}
	aO = l0
	f = l1
	c = l2
	x = l3
	aP = l4
p:
	bY = m.G1
	if bY == 2 {
		goto q
	}
	g = 0
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	H = aO
	j = aP
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
v:
	b9 = m.G1
	aR = 0
	if base.B2i32(b9 == aR)|base.B2i32(g == aR) != 0 {
		goto w
	}
	aZ = H
x:
	N = aZ
f:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	O = N
	P = x
z:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	am = O
B:
	di = m.G1
	if di == 0 {
		goto C
	}
	an = am
	a8 = P
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	i = an
	k = f
	l = a8
F:
	dn = m.G1
	if l != 0 {
		goto G
	}
	a9 = 1
H:
	if a9 != 0 {
		goto I
	}
	az = c
J:
	d3 = m.G1
	bt = 1
	d4 = m.G1
	if d4 != 0 {
		goto K
	}
	B = base.B2i32(az != bt)
L:
	if B != 0 {
		goto M
	}
	bu = bt
N:
	if bu != 0 {
		goto O
	}
	aB = B
P:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	bN = aB
R:
	ad = bN
g:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
h:
	eQ = m.G1
	if eQ == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aO = bT
	f = bU
	c = bV
	x = bW
	aP = bX
	goto p
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = v
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(G))) = r
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = j
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	m.StepsLeft = b
	return 0
q:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	g = b4
	goto r
s:
	b6 = m.G0
	aQ = b6 - 16
	m.G0 = aQ
	H = 2
	j = aQ
	goto t
u:
	switch c {
	case 0:
		N = H
		goto f
	case 1:
		goto U
	default:
	}
	goto v
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	N = b8
	goto f
w:
	ae = 0
	ca = m.G1
	if ca == 2 {
		goto V
	}
	h = c
	J = x
	aS = ae
	af = ae
W:
	cj = m.G1
	if cj == 2 {
		goto X
	}
	ag = ae
Y:
	cq = m.G1
	if cq == 0 {
		goto Z
	}
	K = aS
aa:
	cs = m.G1
	aT = 0
	if base.B2i32(cs == aT)|base.B2i32(ag == aT) != 0 {
		goto ab
	}
	d = K
ac:
	cv = m.G1
	if cv != 0 {
		goto ad
	}
	ah = base.B2i32(h <= 0)
ae:
	cw = m.G1
	if cw == 0 {
		goto af
	}
ag:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(ag == 1) != 0 {
		goto ah
	}
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
d:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cK = m.G1
	if cK == 1 {
		r = H
		s = f
		t = c
		u = x
		v = 0
		goto a
	}
	aZ = ai
	goto x
V:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	cg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = cf
	J = ci
	aS = cg
	af = ch
	goto W
i:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aY
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(L))) = h
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aX
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	ai = 0
	goto e
X:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ag = cp
	goto Y
Z:
	cr = *(*int32)(unsafe.Add(a, _consts[54]))
	K = cr
	goto aa
ab:
	m.StepsLeft = b - 1
	ct = Fn3969(m, K, h)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		aW = K
		aX = af
		aY = 0
		goto i
	}
	d = ct
	goto ac
ad:
	ah = af
	goto ae
af:
	if ah != 0 {
		goto d
	}
	if J == 0 {
		goto d
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3973(m, d, 0, h, J, d)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cy = m.G1
	if cy == aU {
		aW = d
		aX = ah
		aY = aU
		goto i
	}
	goto ai
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV&-4161537 | h<<15
	ai = d
	goto e
ak:
	ai = d
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = N
	cM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	O = cM
	P = j + 12
	goto z
A:
	cO = m.G1
	if cO == 2 {
		goto al
	}
	R = O
	aj = 141
	ak = 1
	al = P
am:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto an
	}
	a0 = 0
ao:
	if base.B2i32(cX == 0)|base.B2i32(a0 == 0) != 0 {
		goto ap
	}
	a2 = R
aq:
	c7 = m.G1
	if c7 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a4 = 1
	dh = m.G1
	if dh == a4 {
		r = O
		s = f
		t = c
		u = P
		v = a4
		goto a
	}
	am = a3
	goto B
al:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	cU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cT
	aj = cU
	ak = cV
	al = cW
	goto am
as:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = al
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	a3 = 0
	goto j
an:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a0 = c4
	goto ao
ap:
	a1 = 1
	m.StepsLeft = b - 1
	c5 = Fn10872(m, R, aj, ak, al, a1)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == a1 {
		goto as
	}
	a2 = c5
	goto aq
ar:
	a3 = a2
	goto j
C:
	dj = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a5 = -3
	a6 = 0
	a7 = base.B2i32(dj&a5 != a6)
	an = a7 ^ base.B2i32(am&a5 != a6)
	a8 = a7
	goto D
E:
	if an != 0 {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i = dm
	k = dl
	l = base.B2i32(c < 2)
	goto F
G:
	a9 = dn
	goto H
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 2) != 0 {
		goto at
	}
	ay = c
au:
	d2 = m.G1
	if d2 == 0 {
		ad = ay
		goto g
	}
	az = ay
	goto J
at:
	n = 0
	dp = m.G1
	if dp == 2 {
		goto av
	}
	ao = i
	ba = n
	bb = n
	bc = n
aw:
	dy = m.G1
	if dy == 2 {
		goto ax
	}
	ap = n
ay:
	dF = m.G1
	if dF == 0 {
		goto az
	}
	o = ao
	p = ba
	bh = n
	ar = bb
	V = bc
	bi = n
aA:
	dI = m.G1
	if dI == 0 {
		goto aB
	}
	av = o
	aw = p
aC:
	dK = m.G1
	bl = 0
	if base.B2i32(dK == bl)|base.B2i32(ap == bl) != 0 {
		goto aD
	}
aE:
	dM = m.G1
	if dM == 0 {
		goto aF
	}
	X = av
	bn = aw
aG:
	dN = m.G1
	if dN != 0 {
		goto aH
	}
	ax = V + 12
aI:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ap == 1) != 0 {
		goto aJ
	}
	bo = X
aK:
	dR = m.G1
	if dR == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d1 = m.G1
	if d1 == 1 {
		r = i
		s = k
		t = c
		u = l
		v = 2
		goto a
	}
	ay = bs
	goto au
av:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	dv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ao = du
	ba = dv
	bb = dx
	bc = dw
	goto aw
l:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = br
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bp
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ar
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bs = 0
	goto k
ax:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ap = dE
	goto ay
az:
	dG = m.G0
	bd = 16
	U = dG - bd
	m.G0 = U
	aq = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ao
	dH = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	be = *(*int32)(unsafe.Add(a, uint32(dH+bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = bf & 2147418113
	o = be
	p = bg
	bh = base.B2i32(bg == 858980353)
	ar = aq
	V = U
	bi = bf
	goto aA
aB:
	if bh != 0 {
		z = o
		A = p
		goto b
	}
	if p == 1145307137 {
		z = o
		A = p
		goto b
	}
	if bi&2 == 0 {
		goto aM
	}
	W = o
	y = p
aN:
	if y == 858980353 {
		z = W
		A = y
		goto b
	}
	at = base.B2i32(y == 1145307137)
	if y == 1145307137 {
		z = W
		A = at
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(W-4)))
	if au != 0 {
		X = au
		bn = at
		goto aG
	}
	z = au
	A = at
b:
	av = z
	aw = A
	goto aC
aM:
	bj = o
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bj-4)))
	as = dJ & -4
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	if bk&2 == 0 {
		bj = as
		goto aO
	}
	W = as
	y = bk & 2147418113
	goto aN
aD:
	bm = 0
	m.StepsLeft = b - 1
	Fn10826(m, 25235161, 2, bm)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bp = av
		bq = aw
		br = bm
		goto l
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ax = bn
	goto aI
aJ:
	Y = 1
	Z = 0
	m.StepsLeft = b - 1
	dP = Fn11037(m, ar, X, Y, ax, Z, Z, Z, Z, Y)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == Y {
		bp = X
		bq = ax
		br = Y
		goto l
	}
	bo = dP
	goto aK
aL:
	m.G0 = V + 16
	bs = bo
	goto k
K:
	B = az
	goto L
M:
	bu = d3
	goto N
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 3) != 0 {
		goto aP
	}
	aA = B
aQ:
	d8 = m.G1
	if d8 == 0 {
		ad = aA
		goto g
	}
	aB = aA
	goto P
aP:
	m.StepsLeft = b - 1
	d6 = Fn11038(m, i)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		r = i
		s = k
		t = B
		u = l
		v = 3
		goto a
	}
	aA = d6
	goto aQ
Q:
	e = 0
	ea = m.G1
	if ea == 2 {
		goto aR
	}
	aC = e
	aD = e
	bv = e
	bw = e
	bx = e
aS:
	ek = m.G1
	if ek == 2 {
		goto aT
	}
	aE = e
aU:
	er = m.G1
	if er == 0 {
		goto aV
	}
	bC = e
	q = bv
	aH = bw
	aI = e
	aJ = bx
	bD = e
aW:
	eu = m.G1
	if eu == 0 {
		goto aX
	}
	aN = q
aY:
	ew = m.G1
	bG = 0
	if base.B2i32(ew == bG)|base.B2i32(aE == bG) != 0 {
		goto aZ
	}
a0:
	ey = m.G1
	if ey == 0 {
		goto a1
	}
	ac = aN
a2:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(aE == 1) != 0 {
		goto a3
	}
	bJ = ac
a4:
	eC = m.G1
	if eC == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eM = m.G1
	if eM == 1 {
		r = i
		s = k
		t = aB
		u = l
		v = 4
		goto a
	}
	bN = bM
	goto R
aR:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 20
	ee = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(C)))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aC = ef
	aD = eg
	bv = eh
	bw = ej
	bx = ei
	goto aS
n:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bL
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aC
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aH
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	bM = 0
	goto m
aT:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aE = eq
	goto aU
aV:
	es = m.G0
	by = 16
	aF = es - by
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	et = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(et+by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = bA & 2147418113
	bC = base.B2i32(bB == 858980353)
	q = bz
	aH = aG
	aI = bB
	aJ = aF
	bD = bA
	goto aW
aX:
	if bC != 0 {
		D = q
		goto c
	}
	if aI == 1145307137 {
		D = q
		goto c
	}
	if bD&2 == 0 {
		goto a6
	}
	ab = q
	aL = aI
a7:
	if aL == 858980353 {
		D = ab
		goto c
	}
	if aL == 1145307137 {
		D = ab
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ab-4)))
	if aM != 0 {
		ac = aM
		goto a2
	}
	D = aM
c:
	aN = D
	goto aY
a6:
	bE = q
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bE-4)))
	aK = ev & -4
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bF&2 == 0 {
		bE = aK
		goto a8
	}
	ab = aK
	aL = bF & 2147418113
	goto a7
aZ:
	bH = 0
	m.StepsLeft = b - 1
	Fn10826(m, 25235161, 2, bH)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bK = aN
		bL = bH
		goto n
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	E = 0
	m.StepsLeft = b - 1
	eA = Fn11037(m, aH, ac, aC, aD, E, E, E, E, E)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eB = m.G1
	if eB == bI {
		bK = ac
		bL = bI
		goto n
	}
	bJ = eA
	goto a4
a5:
	m.G0 = aJ + 16
	bM = bJ
	goto m
S:
	m.StepsLeft = b - 1
	eO = Fn3989(m, k, ad)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		r = i
		s = k
		t = ad
		u = l
		v = 5
		goto a
	}
	goto h
T:
	m.G0 = j + 16
	m.StepsLeft = b
	return 2
}
func Fn4898(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ak, al, am, an, ao, k, ap, aq, ar, as, at, c, l, A, X int32
	var n, au, av, aw, ax, ay, az, aA, g, aB, h, aC, N, Y, Z, O int32
	var d, e, o, aD, B, P, Q, aE, aa, aF, aG, ab, aH, ac, aI, f int32
	var C, aJ, i, D, E, aK, R, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	var aT, S, T, U, V, aU, aV, aW, aX, aY, aZ, a0, a1, ad, ae, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, G, bb, bc, bd, af, be, bf, p int32
	var q, r, s, bg, bh, bi, H, I, J, K, bj, bk, L, bl, bm, bn int32
	var W, ag, ah, ai, aj, bo, bp, bq, t, u, v, w, x, y, br, bs int32
	var bt, bu, bv, bw, z, bx, by, bz int32
	_ = a2
	j = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	l = j
	A = j
	X = j
	n = j
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	g = j
h:
	aB = m.G1
	if aB != 0 {
		goto i
	}
	h = base.B2i32(c == 0)
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	O = l
	d = A
	e = h
	o = n
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	Q = O
n:
	aE = m.G1
	aa = 0
	if base.B2i32(aE == aa)|base.B2i32(g == aa) != 0 {
		goto o
	}
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	ab = Q
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	i = ab
	D = e
	E = o
t:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	bf = m.G1
	if bf == 0 {
		goto w
	}
	p = i
	q = d
	r = D
	s = E
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	H = p
	I = q
	J = r
	K = s
c:
	bj = m.G1
	if bj == 0 {
		goto A
	}
	L = c
B:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	W = L
	ag = H
	ah = I
	ai = J
	aj = K
F:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	bq = m.G1
	if bq == 0 {
		goto I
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
	k = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = ap
	l = aq
	A = at
	X = ar
	n = as
	goto f
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(z))) = t
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = v
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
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
	h = X
	goto j
k:
	if h != 0 {
		p = l
		q = A
		r = h
		s = n
		goto b
	}
	if c&3 != 0 {
		p = l
		q = A
		r = h
		s = n
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&31 != 12 {
		p = l
		q = N
		r = h
		s = n
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Z = Y & -2
	O = Z
	d = N
	e = Z
	o = Y
	goto l
m:
	B = O
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27747120 {
		ab = B
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if P != 0 {
		B = P
		goto J
	}
	Q = P
	goto n
o:
	m.StepsLeft = b - 1
	Fn5081(m, e, 27747120)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		t = c
		u = Q
		v = d
		w = e
		x = o
		y = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ac = c + 20
	if o&1 == 0 {
		goto K
	}
	f = ac
L:
	if f == 0 {
		H = f
		I = d
		J = e
		K = o
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C == 10 {
		H = f
		I = d
		J = e
		K = C
		goto c
	}
	if d&2048 != 0 {
		W = c
		ag = f
		ah = d
		ai = e
		aj = C
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[56]))
	i = f
	D = aJ
	E = C
	goto t
K:
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	f = aI
	goto L
u:
	R = 0
	aL = m.G1
	if aL == 2 {
		goto M
	}
	S = E
	T = D
	U = R
	V = R
N:
	aU = m.G1
	aV = m.G1
	if aV == 2 {
		goto O
	}
	ad = R
P:
	if base.B2i32(aU == 0)|base.B2i32(ad == 0) != 0 {
		goto Q
	}
R:
	a4 = m.G1
	if a4 == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = 1
	be = m.G1
	if be == af {
		t = c
		u = i
		v = d
		w = D
		x = E
		y = af
		goto a
	}
	goto v
M:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	aR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	S = aQ
	T = aR
	U = aS
	V = aT
	goto N
S:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ae
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(G))) = S
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = V
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	goto d
O:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ad = a1
	goto P
Q:
	ae = 0
	m.StepsLeft = b - 1
	a2 = Fn10854(m, S, T, U, V, 10, ae)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto S
	}
	goto R
w:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = 0
	*(*int64)(unsafe.Add(a, uint32(i+20))) = 42949672970
	*(*int64)(unsafe.Add(a, uint32(i+12))) = 8589934592
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn5082(m, c, 25212517)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		t = c
		u = p
		v = q
		w = r
		x = s
		y = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bk = *(*int32)(unsafe.Add(a, _consts[10]))
	L = bk
	goto B
C:
	m.StepsLeft = b - 1
	Fn5041(m, L, 25212480, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		t = L
		u = H
		v = I
		w = J
		x = K
		y = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn5185(m, W)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		t = W
		u = ag
		v = ah
		w = ai
		x = aj
		y = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, bg, bh, bi, bj, bk, t, bl, bm, bn, bo, bp, i, j, c, az int32
	var B, bq, br, bs, bt, bu, bv, bw, f, bx, C, by, bz, aA, P, aB int32
	var bA, aC, aD, aE, bB, aF, bC, bD, D, d, Q, g, bE, aG, R, bF int32
	var bG, bH, bI, bJ, u, bK, bL, bM, bN, bO, S, T, E, aH, aI, bP int32
	var bQ, bR, bS, bT, bU, bV, aJ, bW, bX, U, aK, bY, bZ, b0, V, W int32
	var b1, aL, b2, b3, aM, b4, b5, b6, b7, b8, b9, ca, v, cb, cc, cd int32
	var aN, ce, e, cf, aO, cg, ch, X, Y, ci, F, cj, ck, cl, cm, cn int32
	var k, co, cp, cq, cr, cs, ct, Z, G, aa, w, ab, aP, cu, cv, cw int32
	var cx, cy, cz, cA, ac, cB, cC, h, ad, H, ae, x, cD, aQ, af, cE int32
	var aR, aS, cF, cG, ag, cH, aT, ah, ai, cI, cJ, aU, cK, aV, cL, aW int32
	var aX, aY, aZ, cM, cN, cO, cP, cQ, cR, l, cS, cT, cU, a0, a1, cV int32
	var a2, cW, cX, y, cY, I, cZ, c0, z, c1, c2, J, c3, c4, c5, c6 int32
	var c7, c8, aj, c9, da, db, K, ak, al, dc, dd, de, df, dg, dh, di int32
	var am, dj, a3, dk, dl, dm, a4, dn, do, a5, dp, dq, dr, ds, dt, du int32
	var an, dv, dw, dx, dy, dz, L, ao, ap, aq, ar, dA, a6, dB, dC, dD int32
	var dE, dF, as, dG, dH, dI, N, at, au, dJ, dK, dL, dM, dN, dO, dP int32
	var av, dQ, a7, dR, dS, aw, dT, a8, dU, dV, a9, ba, dW, dX, dY, dZ int32
	var d0, d1, ax, d2, d3, d4, d5, d6, bb, bc, bd, be, bf, d7, d8, ay int32
	var d9, ea, eb, n, o, p, q, r, s, ec, ed, ee, ef, eg, eh, A int32
	var ei, ej, ek int32
	_ = dm
	O = 0
	bg = m.G1
	if bg == 2 {
		goto h
	}
	i = l0
	j = l1
	c = l2
	az = O
	B = O
i:
	bq = m.G1
	if bq == 2 {
		goto j
	}
	f = O
k:
	bx = m.G1
	if bx != 0 {
		goto l
	}
	C = base.B2i32(uint32(i-3) <= 4294967293)
m:
	by = m.G1
	if by == 0 {
		goto n
	}
	D = i
	d = j
	Q = C
	g = B
o:
	bE = m.G1
	aG = 0
	if base.B2i32(bE == aG)|base.B2i32(f == aG) != 0 {
		goto p
	}
	e = D
q:
	cf = m.G1
	if cf == 0 {
		goto r
	}
	Y = Q
s:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	a2 = Y
u:
	cW = m.G1
	if cW == 0 {
		goto v
	}
	y = a2
w:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	z = e
y:
	c1 = m.G1
	if c1 == 0 {
		goto z
	}
	J = c
A:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	dz = m.G1
	if dz == 0 {
		goto D
	}
	L = z
	ao = d
	ap = J
	aq = y
	ar = g
E:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	d6 = m.G1
	if d6 == 0 {
		goto H
	}
	bb = L
	bc = ao
	bd = ap
	be = aq
	bf = ar
I:
	d7 = m.G1
	if d7 == 0 {
		goto J
	}
	ay = bb
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = bl
	j = bp
	c = bm
	az = bn
	B = bo
	goto i
a:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = s
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = r
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 20
	m.StepsLeft = b
	return 0
j:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	f = bw
	goto k
l:
	C = az
	goto m
n:
	if C != 0 {
		L = i
		ao = j
		ap = c
		aq = C
		ar = B
		goto E
	}
	bz = m.G0
	aA = 16
	P = bz - aA
	m.G0 = P
	m.StepsLeft = b - 1
	aB = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aB
	bA = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	m.StepsLeft = b - 1
	aC = Fn10786(m, bA)
	a = m.M
	b = m.StepsLeft
	m.G0 = P + aA
	aD = base.B2i32(base.B2i32(aC != 0) == 0)
	if base.B2i32(aC != 0) == 0 {
		bb = i
		bc = j
		bd = c
		be = aD
		bf = B
		goto I
	}
	aE = 2
	if uint32(aE) <= uint32(i) {
		goto O
	}
	aF = aE
P:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	bD = *(*int32)(unsafe.Add(a, _consts[57]))
	D = bD
	d = bC
	Q = aD
	g = aF
	goto o
O:
	bB = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aF = bB
	goto P
p:
	R = 0
	bF = m.G1
	if bF == 2 {
		goto Q
	}
	S = D
	T = 8
	E = 27747352
	aH = R
	aI = R
R:
	bP = m.G1
	if bP == 2 {
		goto S
	}
	aJ = R
T:
	bW = m.G1
	if bW == 0 {
		goto U
	}
	V = aH
	W = aI
V:
	b1 = m.G1
	aL = 0
	if base.B2i32(b1 == aL)|base.B2i32(aJ == aL) != 0 {
		goto W
	}
	aM = E
X:
	b4 = m.G1
	if b4 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ce = m.G1
	if ce == 1 {
		n = D
		o = d
		p = c
		q = Q
		r = g
		s = 0
		goto a
	}
	e = aN
	goto q
Q:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	S = bK
	T = bL
	E = bM
	aH = bO
	aI = bN
	goto R
Z:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = V
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aN = 0
	goto b
S:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aJ = bV
	goto T
U:
	bX = m.G0
	U = bX - 16
	m.G0 = U
	m.StepsLeft = b - 1
	aK = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aK
	bY = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+328)))
	V = b0
	W = U
	goto V
W:
	m.StepsLeft = b - 1
	b2 = Fn5618(m, V, S, T, E)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto Z
	}
	aM = b2
	goto X
Y:
	m.G0 = W + 16
	aN = aM
	goto b
r:
	aO = e + 20
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if cg&1 == 0 {
		goto aa
	}
	X = aO
ab:
	*(*int32)(unsafe.Add(a, uint32(X))) = 10
	Y = X
	goto s
aa:
	ch = *(*int32)(unsafe.Add(a, uint32(aO)))
	X = ch
	goto ab
t:
	F = 0
	cj = m.G1
	if cj == 2 {
		goto ac
	}
	Z = e
	G = 3281
	aa = F
	w = 2447
	ab = d
	aP = F
ad:
	cu = m.G1
	if cu == 2 {
		goto ae
	}
	ac = F
af:
	cB = m.G1
	if cB == 0 {
		goto ag
	}
	H = Z
	ae = aa
	x = aP
ah:
	cD = m.G1
	if H != 0 {
		goto ai
	}
	aQ = 1
aj:
	af = 0
	cE = m.G1
	if base.B2i32(cE == af)|base.B2i32(ac == af) != 0 {
		goto ak
	}
	aR = af
al:
	if aR != 0 {
		goto am
	}
	ag = ae
an:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
	ah = H
	ai = G
ap:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ac == 1) != 0 {
		goto aq
	}
	aV = w
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = 1
	cV = m.G1
	if cV == a1 {
		n = e
		o = d
		p = c
		q = Y
		r = g
		s = a1
		goto a
	}
	a2 = a0
	goto u
ac:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 24
	cn = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Z = co
	G = cp
	aa = cq
	w = cr
	ab = cs
	aP = ct
	goto ad
d:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aZ
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 24
	a0 = 0
	goto c
ae:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ac = cA
	goto af
ag:
	cC = m.G0
	h = cC - 32
	m.G0 = h
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	H = base.B2i32(w == ad)
	ae = ad
	x = h
	goto ah
ai:
	aQ = cD
	goto aj
ak:
	aR = aQ
	goto al
am:
	aS = 0
	m.StepsLeft = b - 1
	cF = Fn8055(m, w, ab, aS, -1)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aW = H
		aX = G
		aY = ae
		aZ = aS
		goto d
	}
	ag = cF
	goto an
ao:
	aT = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aT
	ah = x + 8
	ai = aT
	goto ap
aq:
	m.StepsLeft = b - 1
	cJ = Fn11046(m, 5023, ah, ag, ai)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cK = m.G1
	if cK == aU {
		aW = ah
		aX = ai
		aY = ag
		aZ = aU
		goto d
	}
	aV = cJ
	goto ar
as:
	m.G0 = x + 32
	a0 = aV
	goto c
v:
	cX = *(*int32)(unsafe.Add(a, _consts[58]))
	y = cX
	goto w
x:
	I = 0
	m.StepsLeft = b - 1
	cZ = Fn4877(m, c, e, y, I, I, I, g, I)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		n = e
		o = d
		p = c
		q = y
		r = g
		s = 2
		goto a
	}
	z = cZ
	goto y
z:
	c2 = *(*int32)(unsafe.Add(a, _consts[59]))
	J = c2
	goto A
B:
	c4 = m.G1
	if c4 == 2 {
		goto at
	}
	K = z
	ak = J
	al = d
au:
	dc = m.G1
	if dc == 2 {
		goto av
	}
	am = 0
aw:
	dj = m.G1
	a3 = 0
	if base.B2i32(dj == a3)|base.B2i32(am == a3) != 0 {
		goto ax
	}
ay:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(am == 1) != 0 {
		goto az
	}
aA:
	do = m.G1
	if do == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dy = m.G1
	if dy == 1 {
		n = z
		o = d
		p = J
		q = y
		r = g
		s = 3
		goto a
	}
	goto C
at:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	da = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	db = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	K = c9
	ak = da
	al = db
	goto au
f:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a5
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(an))) = K
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = al
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	goto e
av:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	am = di
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn10663(m, K)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		a5 = 0
		goto f
	}
	goto ay
az:
	m.StepsLeft = b - 1
	dm = Fn10667(m, K, ak, al)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dn = m.G1
	if dn == a4 {
		a5 = a4
		goto f
	}
	goto aA
D:
	m.StepsLeft = b
	return z
F:
	a6 = 2
	dB = m.G1
	if dB == a6 {
		goto aB
	}
	N = L
	at = 1
	au = a6
aC:
	dJ = m.G1
	if dJ == 2 {
		goto aD
	}
	av = 0
aE:
	dQ = m.G1
	a7 = 0
	if base.B2i32(dQ == a7)|base.B2i32(av == a7) != 0 {
		goto aF
	}
	aw = N
aG:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(av == 1) != 0 {
		goto aH
	}
aI:
	dV = m.G1
	if dV == 0 {
		goto aJ
	}
aK:
	d5 = m.G1
	if d5 == 1 {
		n = L
		o = ao
		p = ap
		q = aq
		r = ar
		s = 4
		goto a
	}
	goto G
aB:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(as)))
	dH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(as)+8))
	N = dG
	at = dH
	au = dI
	goto aC
g:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = ba
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = a9
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = au
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	goto aK
aD:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	av = dP
	goto aE
aF:
	m.StepsLeft = b - 1
	dR = Fn10805(m, N, at, au)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		a9 = N
		ba = 0
		goto g
	}
	aw = dR
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5215(m, aw)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dU = m.G1
	if dU == a8 {
		a9 = aw
		ba = a8
		goto g
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	d8 = *(*int32)(unsafe.Add(a, _consts[10]))
	ay = d8
	goto K
L:
	m.StepsLeft = b - 1
	Fn5041(m, ay, 25243860, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		n = ay
		o = bc
		p = bd
		q = be
		r = bf
		s = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ba, bb, bc, bd, be, e, bf, bg, bh, bi, bj, bk, bl, c, d int32
	var x, al, am, K, L, bm, bn, bo, bp, bq, br, bs, j, bt, bu, an int32
	var y, f, bv, N, ao, bw, ap, O, aq, bx, by, z, o, P, bz, ar int32
	var Q, bA, bB, bC, bD, bE, as, bF, bG, k, at, bH, bI, bJ, bK, bL int32
	var bM, bN, R, bO, au, A, av, bP, B, bQ, aw, bR, bS, S, bT, p int32
	var ax, bU, bV, T, bW, bX, ay, bY, az, bZ, aA, aB, aC, b0, b1, b2 int32
	var b3, b4, b5, aD, b6, b7, b8, U, b9, V, ca, aE, aF, aG, cb, C int32
	var aH, aI, aJ, aK, aL, g, W, h, cc, cd, D, l, ce, X, cf, cg int32
	var Y, ch, ci, cj, ck, cl, cm, aM, cn, co, E, Z, cp, cq, cr, cs int32
	var ct, cu, cv, cw, aN, aO, cx, cy, aP, cz, cA, cB, cC, cD, cE, cF int32
	var aQ, cG, cH, cI, aR, cJ, aS, cK, aT, q, F, cL, cM, G, cN, cO int32
	var cP, cQ, cR, cS, aa, cT, cU, cV, H, ab, I, cW, cX, cY, cZ, c0 int32
	var c1, c2, ac, c3, aU, c4, c5, c6, aV, c7, c8, aW, c9, da, db, dc int32
	var dd, de, ad, df, dg, dh, aX, di, aY, aZ, a0, dj, ae, a1, a2, a3 int32
	var a4, dk, a5, dl, dm, dn, do, dp, af, dq, dr, ds, J, ag, ah, dt int32
	var du, dv, dw, dx, dy, dz, ai, dA, a6, dB, dC, aj, dD, a7, dE, dF int32
	var a8, a9, dG, dH, dI, dJ, dK, dL, ak, dM, dN, dO, dP, dQ, r, s int32
	var t, u, v, w, dR, dS, dT, dU, dV, dW, i, dX, dY, dZ int32
	_ = c6
	n = 0
	ba = m.G1
	if ba == 2 {
		goto i
	}
	c = l0
	d = l1
	x = l2
	al = n
	am = n
	K = n
	L = n
j:
	bm = m.G1
	if bm == 2 {
		goto k
	}
	j = n
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	y = al
	f = am
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	z = y
	o = K
	P = L
p:
	bz = m.G1
	ar = 0
	if base.B2i32(bz == ar)|base.B2i32(j == ar) != 0 {
		goto q
	}
	V = P
r:
	ca = m.G1
	if ca == 0 {
		g = z
		W = o
		h = V
		goto c
	}
	aE = z
	aF = o
	aG = V
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	aJ = aE
	aK = aF
	aL = aG
u:
	g = aJ
	W = aK
	h = aL
c:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	D = c
	l = W
w:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	Y = D
y:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	aS = Y
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	q = aS
	F = d
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
	G = F
E:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	aY = q
G:
	aZ = aY
	a0 = G
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	ae = aZ
	a1 = a0
	a2 = g
	a3 = l
	a4 = h
J:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
L:
	dQ = m.G1
	if dQ == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bf
	d = bl
	x = bg
	al = bh
	am = bi
	K = bj
	L = bk
	goto j
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = w
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = v
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 28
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
	j = bs
	goto l
m:
	bu = m.G0
	an = bu - 16
	m.G0 = an
	y = base.B2i32(c <= 0)
	f = an
	goto n
o:
	if y != 0 {
		aE = y
		aF = K
		aG = L
		goto s
	}
	N = 2
	ao = *(*int32)(unsafe.Add(a, uint32(c<<(uint(N)%32)+d-4)))
	bw = m.G0
	ap = 16
	O = bw - ap
	m.G0 = O
	m.StepsLeft = b - 1
	aq = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aq
	bx = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	m.StepsLeft = b - 1
	by = Fn10785(m, bx)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + ap
	if by != 0 {
		z = c - 1
		o = ao
		P = N
		goto p
	}
	g = c
	W = ao
	h = N
	goto c
q:
	Q = 0
	bA = m.G1
	if bA == 2 {
		goto N
	}
	k = o
	at = Q
O:
	bH = m.G1
	if bH == 2 {
		goto P
	}
	R = Q
Q:
	bO = m.G1
	if bO == 0 {
		goto R
	}
	A = at
	av = Q
S:
	bP = m.G1
	if bP == 0 {
		goto T
	}
	B = A
U:
	bQ = m.G1
	aw = 0
	if base.B2i32(bQ == aw)|base.B2i32(R == aw) != 0 {
		goto V
	}
	S = k
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	p = S
	ax = B
Y:
	bU = m.G1
	if bU == 0 {
		goto Z
	}
	T = ax
aa:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(R == 1) != 0 {
		goto ab
	}
	az = p
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b9 = m.G1
	if b9 == 1 {
		r = c
		s = d
		t = z
		u = o
		v = P
		w = 0
		goto a
	}
	V = U
	goto r
N:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(as)))
	bG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = bF
	at = bG
	goto O
d:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aC
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	U = 0
	goto b
P:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	R = bN
	goto Q
R:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	A = au
	av = au & 32768
	goto S
T:
	if av != 0 {
		p = k
		ax = A
		goto Y
	}
	B = int32(uint32(A)>>16) & 15
	goto U
V:
	m.StepsLeft = b - 1
	bR = Fn5961(m, k, B)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aA = k
		aB = B
		aC = 0
		goto d
	}
	S = bR
	goto W
X:
	U = S
	goto b
Z:
	bV = *(*int32)(unsafe.Add(a, uint32(p+28)))
	T = bV
	goto aa
ab:
	m.StepsLeft = b - 1
	bX = Fn5961(m, p, T)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bY = m.G1
	if bY == ay {
		aA = p
		aB = T
		aC = ay
		goto d
	}
	az = bX
	goto ac
ad:
	U = az
	goto b
t:
	C = 0
	aH = 2
	aI = base.B2i32(c < C)
	if c < C {
		ae = c
		a1 = d
		a2 = C
		a3 = aI
		a4 = aH
		goto J
	}
	aJ = C
	aK = aI
	aL = aH
	goto u
v:
	cd = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cd
	D = f + 12
	l = f + 8
	goto w
x:
	X = 1
	m.StepsLeft = b - 1
	cf = Fn4457(m, h, D, 0, X, l)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == X {
		r = D
		s = d
		t = g
		u = l
		v = h
		w = X
		goto a
	}
	Y = cf
	goto y
z:
	ci = m.G1
	if ci == 2 {
		goto ae
	}
	E = g
	Z = d
af:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto ag
	}
	aN = 0
ah:
	if base.B2i32(cp == 0)|base.B2i32(aN == 0) != 0 {
		goto ai
	}
	aP = E
aj:
	cz = m.G1
	if cz == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cJ = m.G1
	if cJ == 1 {
		r = Y
		s = d
		t = g
		u = l
		v = h
		w = 2
		goto a
	}
	aS = aR
	goto A
ae:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(aM)))
	co = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	E = cn
	Z = co
	goto af
al:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aO
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = E
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = Z
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	aR = 0
	goto e
ag:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aN = cw
	goto ah
ai:
	aO = 0
	m.StepsLeft = b - 1
	cx = Fn10941(m, E, Z, aO)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto al
	}
	aP = cx
	goto aj
ak:
	aR = aP
	goto e
B:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = aT
	F = base.B2i32(aT == 10)
	goto C
D:
	if F != 0 {
		aZ = q
		a0 = F
		goto H
	}
	cM = *(*int32)(unsafe.Add(a, _consts[61]))
	G = cM
	goto E
F:
	cO = m.G1
	if cO == 2 {
		goto am
	}
	H = x
	ab = G
	I = q
an:
	cW = m.G1
	if cW == 2 {
		goto ao
	}
	ac = 0
ap:
	c3 = m.G1
	aU = 0
	if base.B2i32(c3 == aU)|base.B2i32(ac == aU) != 0 {
		goto aq
	}
ar:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(ac == 1) != 0 {
		goto as
	}
at:
	c8 = m.G1
	if c8 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	di = m.G1
	if di == 1 {
		r = q
		s = G
		t = g
		u = l
		v = h
		w = 3
		goto a
	}
	aY = aX
	goto G
am:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aa)))
	cU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	H = cT
	ab = cU
	I = cV
	goto an
g:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = aW
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = H
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = I
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	aX = 0
	goto f
ao:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ac = c2
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn10663(m, H)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aW = 0
		goto g
	}
	goto ar
as:
	m.StepsLeft = b - 1
	c6 = Fn10667(m, H, ab, I)
	a = m.M
	b = m.StepsLeft
	aV = 1
	c7 = m.G1
	if c7 == aV {
		aW = aV
		goto g
	}
	goto at
au:
	aX = I
	goto f
I:
	m.G0 = f + 16
	m.StepsLeft = b
	return x
K:
	a5 = 0
	dl = m.G1
	if dl == 2 {
		goto av
	}
	J = ae
	ag = a5
	ah = -1
aw:
	dt = m.G1
	if dt == 2 {
		goto ax
	}
	ai = a5
ay:
	dA = m.G1
	a6 = 0
	if base.B2i32(dA == a6)|base.B2i32(ai == a6) != 0 {
		goto az
	}
	aj = J
aA:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(ai == 1) != 0 {
		goto aB
	}
aC:
	dF = m.G1
	if dF == 0 {
		goto aD
	}
aE:
	dP = m.G1
	if dP == 1 {
		r = ae
		s = a1
		t = a2
		u = a3
		v = a4
		w = 4
		goto a
	}
	goto L
av:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(af)))
	dr = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(af)+8))
	J = dq
	ag = dr
	ah = ds
	goto aw
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = a9
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a8
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ah
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto aE
ax:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	ai = dz
	goto ay
az:
	m.StepsLeft = b - 1
	dB = Fn10805(m, J, ag, ah)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		a8 = J
		a9 = 0
		goto h
	}
	aj = dB
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5215(m, aj)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dE = m.G1
	if dE == a7 {
		a8 = aj
		a9 = a7
		goto h
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5175(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bh, bi, bj, bk, bl, D, bm, bn, bo, bp, E, ay, az, aA, bq int32
	var br, bs, bt, bu, bv, bw, j, bx, by, aB, bz, bA, aC, h, F, c int32
	var X, bB, bC, aD, aE, aF, bD, Y, G, Z, aa, ab, bE, aG, bF, bG int32
	var bH, bI, bJ, aH, bK, bL, ac, H, bM, bN, bO, bP, bQ, bR, bS, aI int32
	var bT, bU, aJ, bV, aK, bW, bX, bY, bZ, b0, b1, b2, b3, aL, b4, b5 int32
	var b6, b7, b8, ad, e, aM, b9, ca, I, q, cb, cc, aN, cd, J, ce int32
	var K, k, cf, ae, cg, ch, ci, cj, ck, l, cl, cm, cn, co, cp, cq int32
	var i, L, af, N, aO, aP, cr, cs, ct, cu, cv, cw, cx, aQ, cy, cz int32
	var aR, O, d, cA, aS, aT, cB, aU, ag, ah, ai, cC, aV, cD, cE, aj int32
	var cF, cG, cH, ak, cI, cJ, cK, cL, cM, cN, cO, n, cP, cQ, cR, aW int32
	var cS, aX, cT, r, cU, al, cV, cW, cX, cY, cZ, P, c0, c1, c2, c3 int32
	var f, s, aY, aZ, c4, c5, c6, c7, c8, c9, da, o, db, dc, dd, t int32
	var Q, de, a0, df, dg, R, dh, di, p, dj, dk, a1, dl, g, dm, am int32
	var dn, an, a2, ao, do, dp, dq, ap, dr, aq, a3, ds, a4, S, dt, du int32
	var dv, dw, ar, dx, dy, dz, u, v, w, x, dA, dB, dC, dD, dE, dF int32
	var T, dG, dH, dI, a5, dJ, as, dK, a6, a7, a8, dL, dM, a9, ba, U int32
	var bb, dN, at, dO, dP, dQ, dR, dS, dT, au, dU, dV, dW, V, av, aw int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, bc, bd, d5, d6, be, d7, d8, d9 int32
	var ea, eb, ec, ed, ax, ee, ef, eg, bf, eh, bg, ei, y, z, A, B int32
	var ej, ek, el, em, en, eo, W, ep, eq, er int32
	C = 0
	bh = m.G1
	if bh == 2 {
		goto i
	}
	E = l0
	ay = C
	az = C
	aA = C
j:
	bq = m.G1
	if bq == 2 {
		goto k
	}
	j = C
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	h = E
	F = ay
	c = az
	X = aA
n:
	bB = m.G1
	if bB == 0 {
		goto o
	}
	Z = h
	aa = F
	ab = X
p:
	bE = m.G1
	aG = 0
	if base.B2i32(bE == aG)|base.B2i32(j == aG) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	ad = Z
	e = aa
	aM = ab
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	I = ad
	q = aM
v:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	J = I
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	K = J
	k = q
z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	aX = K
B:
	cT = m.G1
	if cT != 0 {
		goto C
	}
	r = c + 31
D:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	as = e
F:
	dK = m.G1
	if dK == 0 {
		ba = r
		U = as
		bb = k
		goto G
	}
	a6 = r
	a7 = as
	a8 = k
H:
	dL = m.G1
	if dL == 0 {
		goto I
	}
	a9 = a7
J:
	ba = a6
	U = a9
	bb = a8
G:
	dN = m.G1
	if dN != 0 {
		goto K
	}
	at = c + 24
L:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
	bg = U
N:
	ei = m.G1
	if ei == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = bm
	ay = bp
	az = bn
	aA = bo
	goto j
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = B
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = A
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 16
	m.StepsLeft = b
	return 0
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	j = bw
	goto l
m:
	by = m.G0
	aB = by - 48
	m.G0 = aB
	bz = *(*int32)(unsafe.Add(a, _consts[62]))
	bA = 28745332
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	if E != 0 {
		goto P
	}
	aC = 2
Q:
	h = aC
	F = bz
	c = aB
	X = bA
	goto n
P:
	aC = E
	goto Q
o:
	if F != 0 {
		ad = h
		e = F
		aM = X
		goto t
	}
	bC = base.B2i32(h == 2)
	if h == 2 {
		Y = h
		G = 25404089
		goto c
	}
	aD = h + 16
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aF = base.B2i32(aE&32 == 0)
	if aE&32 == 0 {
		Y = aF
		G = aD
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	Y = aF
	G = bD
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	Z = Y
	aa = G
	ab = bC
	goto p
q:
	bF = m.G1
	if bF == 2 {
		goto R
	}
	ac = 25342176
	H = c
S:
	bM = m.G1
	if bM == 2 {
		goto T
	}
	aI = 0
U:
	bT = m.G1
	if bT == 0 {
		goto V
	}
W:
	bV = m.G1
	aK = 0
	if base.B2i32(bV == aK)|base.B2i32(aI == aK) != 0 {
		goto X
	}
Y:
	bX = m.G1
	if bX == 0 {
		goto Z
	}
aa:
	b7 = m.G1
	if b7 == 1 {
		y = Z
		z = aa
		A = ab
		B = 0
		goto a
	}
	goto r
R:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(aH)))
	bL = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ac = bK
	H = bL
	goto S
ab:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ac
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = H
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	goto aa
T:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aI = bS
	goto U
V:
	bU = m.G0
	aJ = bU - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = H
	goto W
X:
	m.StepsLeft = b - 1
	Fn5069(m, ac, H)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	ca = *(*int32)(unsafe.Add(a, _consts[63]))
	I = ca
	q = c + 44
	goto v
w:
	m.StepsLeft = b - 1
	cc = Fn9388(m, I, e, q)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cd = m.G1
	if cd == aN {
		y = I
		z = e
		A = q
		B = aN
		goto a
	}
	J = cc
	goto x
y:
	if J != 0 {
		a6 = J
		a7 = e
		a8 = q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	K = c + 31
	k = c + 16
	goto z
A:
	ae = 0
	cg = m.G1
	if cg == 2 {
		goto ac
	}
	i = K
	L = 13
	af = 25294055
	N = k
	aO = ae
	aP = ae
ad:
	cr = m.G1
	if cr == 2 {
		goto ae
	}
	aQ = ae
af:
	cy = m.G1
	if cy == 0 {
		goto ag
	}
	O = aO
	d = aP
ah:
	cA = m.G1
	if cA == 0 {
		goto ai
	}
	ah = L
	ai = O
aj:
	cC = m.G1
	aV = 0
	if base.B2i32(cC == aV)|base.B2i32(aQ == aV) != 0 {
		goto ak
	}
	aj = ai
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
an:
	ak = aj
d:
	cI = m.G1
	if cI == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		y = K
		z = e
		A = k
		B = 2
		goto a
	}
	aX = aW
	goto B
ac:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 24
	ck = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	i = cl
	L = cm
	af = cn
	N = co
	aO = cq
	aP = cp
	goto ad
ap:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ai
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	aW = 0
	goto e
ae:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aQ = cx
	goto af
ag:
	cz = m.G0
	aR = cz - 32
	m.G0 = aR
	O = base.B2i32(i == 0)
	d = aR
	goto ah
ai:
	if O == 0 {
		goto aq
	}
	aT = O
ar:
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	cB = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4431
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aU
	if i != 0 {
		goto as
	}
	ag = aU
at:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	ah = d + 4
	ai = aT
	goto aj
aq:
	aS = -1
	if L <= 0 {
		ak = aS
		goto d
	}
	aT = aS
	goto ar
as:
	ag = L - 1
	goto at
ak:
	m.StepsLeft = b - 1
	cD = Fn9365(m, ah, af, N)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto ap
	}
	aj = cD
	goto al
am:
	if i == 0 {
		ak = aj
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(cH)
	goto an
ao:
	m.G0 = d + 32
	aW = ak
	goto e
C:
	r = aX
	goto D
E:
	al = 0
	cV = m.G1
	if cV == 2 {
		goto au
	}
	f = e
	s = r
	aY = al
	aZ = al
av:
	c4 = m.G1
	if c4 == 2 {
		goto aw
	}
	o = al
ax:
	db = m.G1
	if db == 0 {
		goto ay
	}
	t = aY
	Q = aZ
az:
	de = m.G1
	a0 = 0
	if base.B2i32(de == a0)|base.B2i32(o == a0) != 0 {
		goto aA
	}
	R = s
aB:
	dh = m.G1
	if dh == 0 {
		goto aC
	}
	p = Q
aD:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(o == 1) != 0 {
		goto aE
	}
	g = R
aF:
	dm = m.G1
	if dm != 0 {
		goto aG
	}
	am = base.B2i32(f != 26)
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
	ao = am
aJ:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(o == 2) != 0 {
		goto aK
	}
	ap = ao
aL:
	dr = m.G1
	if dr == 0 {
		S = ap
		goto aM
	}
	aq = ap
f:
	a3 = 1
	ds = m.G1
	if ds != 0 {
		goto aN
	}
	a4 = f<<(uint(a3)%32) | a3
aO:
	S = a4
aM:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(o == 3) != 0 {
		goto aP
	}
aQ:
	dv = m.G1
	if dv == 0 {
		goto aR
	}
	ar = S
aS:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(o == 4) != 0 {
		goto aT
	}
aU:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dJ = m.G1
	if dJ == 1 {
		y = r
		z = e
		A = k
		B = 3
		goto a
	}
	as = a5
	goto F
au:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	c1 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	f = c0
	s = c3
	aY = c1
	aZ = c2
	goto av
b:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = x
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = w
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	a5 = 0
	goto g
aw:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	o = da
	goto ax
ay:
	dc = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	dd = Fn12681(m, s)
	a = m.M
	b = m.StepsLeft
	t = dc
	Q = dd
	goto az
aA:
	m.StepsLeft = b - 1
	df = Fn9951(m, s, Q)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		u = s
		v = t
		w = Q
		x = 0
		goto b
	}
	R = df
	goto aB
aC:
	di = *(*int32)(unsafe.Add(a, _consts[65]))
	p = di
	goto aD
aE:
	m.StepsLeft = b - 1
	dk = Fn4397(m, t, R, p)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dl = m.G1
	if dl == a1 {
		u = R
		v = t
		w = p
		x = a1
		goto b
	}
	g = dk
	goto aF
aG:
	am = t
	goto aH
aI:
	if am != 0 {
		goto aW
	}
	an = 28501368
aX:
	*(*int32)(unsafe.Add(a, uint32(an))) = g
	aq = an
	goto f
aY:
	a2 = base.B2i32(0 <= f+1073741824)
	if 0 <= f+1073741824 {
		aq = a2
		goto f
	}
	ao = a2
	goto aJ
aW:
	if f != 6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = g
	an = 28501364
	goto aX
aK:
	m.StepsLeft = b - 1
	dp = Fn4200(m, f)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		u = g
		v = ao
		w = p
		x = 2
		goto b
	}
	ap = dp
	goto aL
aN:
	a4 = aq
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn10741(m, g, 25226260, S)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		u = g
		v = S
		w = p
		x = 3
		goto b
	}
	goto aQ
aR:
	dw = *(*int32)(unsafe.Add(a, _consts[63]))
	ar = dw
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn9397(m, ar, f, g)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		u = g
		v = ar
		w = p
		x = 4
		goto b
	}
	goto aU
aV:
	a5 = g
	goto g
I:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a9 = dM
	goto J
K:
	at = ba
	goto L
M:
	dP = m.G1
	if dP == 2 {
		goto aZ
	}
	V = 1
	av = at
	aw = U
a0:
	dX = m.G1
	dY = m.G1
	if dY == 2 {
		goto a1
	}
	bc = 0
a2:
	if base.B2i32(dX == 0)|base.B2i32(bc == 0) != 0 {
		goto a3
	}
	be = V
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eh = m.G1
	if eh == 1 {
		y = at
		z = U
		A = bb
		B = 4
		goto a
	}
	bg = bf
	goto N
aZ:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	dV = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(au)+8))
	V = dU
	av = dV
	aw = dW
	goto a0
a6:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bd
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = V
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	bf = 0
	goto h
a1:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bc = d4
	goto a2
a3:
	bd = 0
	m.StepsLeft = b - 1
	d5 = Fn7617(m, V, av, aw, bd)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a6
	}
	be = d5
	goto a4
a5:
	bf = be
	goto h
O:
	m.G0 = c + 48
	m.StepsLeft = b
	return bg
}
func Fn5248(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, G, H, ak, al, am, an, ao, ap, I, aq, ar, a4, a5, a6 int32
	var a7, a8, a9, ba, q, bb, bc, J, K, as, at, L, bd, N, O, be int32
	var bf, P, bg, au, r, s, bh, Q, bi, av, j, t, aw, bj, bk, ax int32
	var bl, c, R, k, g, S, T, U, V, bm, ay, u, bn, bo, bp, bq int32
	var br, W, bs, bt, bu, h, az, aA, bv, bw, bx, by, bz, bA, bB, aB int32
	var bC, bD, bE, aC, bF, X, Y, aD, bG, bH, Z, bI, aE, aF, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, aa, bS, bT, bU, bV, bW, bX, aG, bY int32
	var v, w, bZ, b0, b1, b2, x, y, b3, aH, b4, aI, aJ, b5, aK, b6 int32
	var b7, b8, b9, ca, l, cb, cc, cd, ce, cf, i, z, n, ab, aL, cg int32
	var ch, ci, cj, ck, cl, cm, A, cn, co, o, B, C, cp, aM, cq, cr int32
	var D, cs, ct, E, F, cu, aN, cv, cw, cx, cy, cz, cA, ac, ad, ae int32
	var cB, cC, cD, cE, cF, cG, p, cH, cI, cJ, cK, cL, af, ag, ah, ai int32
	var aj, cM, cN, cO, cP, cQ, cR, e, cS, cT, cU int32
	_ = bJ
	f = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	G = l0
	H = l1
	ak = f
	al = f
	am = f
	an = f
	ao = f
	ap = f
	I = f
	aq = f
	ar = f
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	q = f
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	c = ak
	R = al
	k = am
	g = an
	S = ao
	T = ap
	U = aq
	V = ar
k:
	bm = m.G1
	ay = 0
	if base.B2i32(bm == ay)|base.B2i32(q == ay) != 0 {
		goto l
	}
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	v = T
	w = I
o:
	bZ = m.G1
	if bZ == 0 {
		goto p
	}
	x = c
	y = k
q:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
s:
	aI = x
	aJ = y
t:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(q == 2) != 0 {
		goto u
	}
v:
	cL = m.G1
	if cL == 0 {
		goto w
	}
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 44
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	G = aT
	H = aU
	ak = aV
	al = a3
	am = aW
	an = aX
	ao = aY
	ap = aZ
	I = a0
	aq = a1
	ar = a2
	goto g
b:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aj
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = R
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 44
	m.StepsLeft = b
	return
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	q = ba
	goto i
j:
	bc = m.G0
	J = bc - 48
	m.G0 = J
	K = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = K
	as = K + 8
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	L = *(*int32)(unsafe.Add(a, uint32(at+16)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bd&2 == 0 {
		goto x
	}
	au = L
y:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(au-8)))
	if s == r {
		j = r
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	switch int32(uint32(bh)>>12)&31 - 2 {
	case 0:
		goto z
	default:
		j = r
	case 4:
		goto A
	}
a:
	t = j
B:
	aw = 12
	bj = *(*int32)(unsafe.Add(a, uint32(t+aw)))
	bk = *(*int32)(unsafe.Add(a, uint32(at+aw)))
	ax = t + 16
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	c = J
	R = bl
	k = t
	g = K
	S = bk
	T = ax
	U = as
	V = bj
	goto k
x:
	N = L
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N-8)))
	if O != 0 {
		goto D
	}
E:
	bf = *(*int32)(unsafe.Add(a, uint32(N-4)))
	P = bf & -4
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bg&2 == 0 {
		N = P
		goto C
	}
	au = P
	goto y
D:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if be&126976 == 24576 {
		j = O
		goto a
	}
	goto E
z:
	Q = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if Q == 0 {
		j = r
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bi&126976 == 24576 {
		goto F
	}
	av = 0
G:
	j = av
	goto a
A:
	t = s
	goto B
F:
	av = Q
	goto G
l:
	u = 0
	bn = m.G1
	if bn == 2 {
		goto H
	}
	h = g
	az = u
	aA = u
I:
	bv = m.G1
	if bv == 2 {
		goto J
	}
	aB = u
K:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	X = az
	Y = aA
	aD = u
M:
	bG = m.G1
	if bG == 0 {
		goto N
	}
	Z = h
O:
	bI = m.G1
	aE = 0
	if base.B2i32(bI == aE)|base.B2i32(aB == aE) != 0 {
		goto P
	}
d:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
e:
	bV = m.G1
	if bV == 1 {
		af = c
		ag = k
		ah = T
		ai = I
		aj = 0
		goto b
	}
	goto m
H:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	bt = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(W)+8))
	h = bs
	az = bu
	aA = bt
	goto I
R:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aF
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	goto e
J:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aB = bB
	goto K
L:
	bD = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aC = h + 8
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	X = bF
	Y = aC
	aD = base.B2i32(bD&(bE^-1) == 0)
	goto M
N:
	if aD != 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h+28)))
	Z = bH
	goto O
P:
	aF = 0
	m.StepsLeft = b - 1
	bJ = Fn10035(m, Z, aF)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto R
	}
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 28
	goto e
n:
	bX = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aG+20))))
	v = aG
	w = base.B2i32(bY&64 == 0)
	goto o
p:
	if w != 0 {
		aI = c
		aJ = k
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b2
	x = c + 4
	y = v + 16
	goto q
r:
	m.StepsLeft = b - 1
	Fn11463(m, x, y, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b4 = m.G1
	if b4 == aH {
		af = x
		ag = y
		ah = v
		ai = w
		aj = aH
		goto b
	}
	goto s
u:
	aK = 0
	b6 = m.G1
	if b6 == 2 {
		goto S
	}
	i = g
	z = 6
	n = G
	ab = H
	aL = aK
T:
	cg = m.G1
	if cg == 2 {
		goto U
	}
	A = aK
V:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	B = ab
	C = aL
X:
	cp = m.G1
	aM = 0
	if base.B2i32(cp == aM)|base.B2i32(A == aM) != 0 {
		goto Y
	}
	D = n
Z:
	cs = m.G1
	if cs == 0 {
		goto aa
	}
	E = D
	F = B
ab:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(A == 1) != 0 {
		goto ac
	}
ad:
	cw = m.G1
	if cw == 0 {
		goto ae
	}
af:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(A == 2) != 0 {
		goto ag
	}
ah:
	cA = m.G1
	if cA == 0 {
		goto ai
	}
aj:
	cK = m.G1
	if cK == 1 {
		af = aI
		ag = aJ
		ah = v
		ai = w
		aj = 2
		goto b
	}
	goto v
S:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = cb
	z = cf
	n = cc
	ab = cd
	aL = ce
	goto T
c:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ae
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = C
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	goto aj
U:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	A = cm
	goto V
W:
	co = m.G0
	o = co - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	B = o + 8
	C = o
	goto X
Y:
	m.StepsLeft = b - 1
	cq = Fn5309(m, i, n, B)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ac = n
		ad = B
		ae = 0
		goto c
	}
	D = cq
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	ct = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = ct
	F = D
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5310(m, i, z, F, E)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cv = m.G1
	if cv == aN {
		ac = E
		ad = F
		ae = aN
		goto c
	}
	goto ad
ae:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(i+84))) = uint8(cx)
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5250(m, i, z)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		ac = E
		ad = F
		ae = 2
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bd, be, bf, bg, bh, d, bi, bj, bk, bl, bm, bn, bo, l, c int32
	var e, aw, ax, ay, E, bp, bq, br, bs, bt, bu, bv, n, bw, bx, az int32
	var aA, by, F, r, o, bz, bA, G, bB, aB, f, bC, bD, bE, bF, bG int32
	var g, bH, bI, bJ, bK, bL, bM, bN, h, aC, aD, aE, aF, aG, aH, bO int32
	var bP, bQ, bR, bS, bT, bU, aI, bV, bW, aJ, bX, aK, H, X, Y, Z int32
	var aa, ab, bY, aL, bZ, b0, s, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var i, ca, cb, cc, aM, cd, j, ce, aN, cf, ac, t, u, cg, ch, aO int32
	var ci, cj, ck, aP, cl, cm, cn, I, J, K, co, aQ, cp, cq, cr, cs int32
	var ct, v, cu, cv, cw, cx, cy, ad, ae, af, ag, aR, cz, cA, cB, cC int32
	var cD, cE, cF, aS, cG, cH, p, ah, ai, cI, aT, aU, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, w, cR, cS, cT, cU, cV, aV, aj, ak, al, am, cW int32
	var cX, cY, L, N, cZ, O, c0, c1, c2, c3, c4, P, c5, c6, c7, c8 int32
	var Q, aW, aX, aY, c9, da, db, dc, dd, de, df, an, dg, dh, ao, R int32
	var S, ap, di, aZ, dj, dk, T, dl, dm, a0, a1, dn, do, a2, dp, a3 int32
	var a4, dq, a5, a6, dr, ds, dt, du, dv, dw, U, dx, dy, dz, a7, dA int32
	var aq, dB, V, dC, ar, x, dD, as, a8, dE, dF, at, a9, dG, dH, au int32
	var ba, dI, dJ, bb, W, dK, av, bc, dL, dM, dN, y, z, A, B, C int32
	var D, dO, dP, dQ, dR, dS, dT, k, dU, dV, dW int32
	q = 0
	bd = m.G1
	if bd == 2 {
		goto i
	}
	l = l0
	c = l1
	e = l2
	aw = q
	ax = q
	ay = q
	E = q
j:
	bp = m.G1
	if bp == 2 {
		goto k
	}
	n = q
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	F = aw
	r = ax
	o = ay
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	G = F
p:
	bB = m.G1
	aB = 0
	if base.B2i32(bB == aB)|base.B2i32(n == aB) != 0 {
		goto q
	}
	j = r
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	t = G
	u = E
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
b:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	I = c
	J = e
	K = t
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
A:
	cV = m.G1
	if cV == 0 {
		goto B
	}
	aV = I
	aj = J
	ak = K
	al = j
	am = u
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	L = aV
	N = aj
E:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(n == 3) != 0 {
		goto F
	}
	aq = ak
G:
	dB = m.G1
	if dB == 0 {
		goto H
	}
I:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(n == 4) != 0 {
		goto J
	}
K:
	dN = m.G1
	if dN == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = bi
	c = bo
	e = bj
	aw = bk
	ax = bl
	ay = bm
	E = bn
	goto j
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = D
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = C
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 28
	m.StepsLeft = b
	return 0
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	n = bv
	goto l
m:
	bx = m.G0
	az = bx - 16
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	F = aA
	r = by & 15
	o = az
	goto n
o:
	if r != 0 {
		aV = c
		aj = e
		ak = F
		al = r
		am = E
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = bA
	goto p
q:
	f = 0
	bC = m.G1
	if bC == 2 {
		goto M
	}
	h = G
	aC = f
	aD = f
	aE = f
	aF = f
	aG = f
	aH = f
N:
	bO = m.G1
	if bO == 2 {
		goto O
	}
	aI = f
P:
	bV = m.G1
	if bV == 0 {
		goto Q
	}
	H = aC
	X = aD
	Y = aE
	Z = aF
	aa = aG
	ab = aH
R:
	bY = m.G1
	aL = 0
	if base.B2i32(bY == aL)|base.B2i32(aI == aL) != 0 {
		goto S
	}
	s = H
T:
	b1 = m.G1
	if b1 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		y = c
		z = e
		A = G
		B = r
		C = E
		D = 0
		goto a
	}
	j = aM
	goto r
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 28
	bG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	h = bH
	aC = bI
	aD = bN
	aE = bJ
	aF = bK
	aG = bL
	aH = bM
	goto N
V:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = X
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 28
	aM = 0
	goto c
O:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aI = bU
	goto P
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	bX = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	H = aK & 2097152
	X = aK & 524288
	Y = bW
	Z = aJ & 7
	aa = int32(uint32(aJ)>>3) & 1
	ab = bX
	goto R
S:
	m.StepsLeft = b - 1
	bZ = Fn10788(m, Y, Z, aa, ab, X, H)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto V
	}
	s = bZ
	goto T
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if b2 != 2 {
		goto W
	}
X:
	aM = s
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 2
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b3 & -1048577
	goto X
s:
	aN = 4
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(cf+aN)))
	*(*int32)(unsafe.Add(a, uint32(j+aN))) = ac
	t = ac
	u = base.B2i32(ac == 0)
	goto t
u:
	if u != 0 {
		goto b
	}
	if t&3 != 0 {
		goto b
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn5611(m, j, t)
	a = m.M
	b = m.StepsLeft
	aO = 1
	ci = m.G1
	if ci == aO {
		y = c
		z = e
		A = t
		B = j
		C = u
		D = aO
		goto a
	}
	goto b
x:
	ck = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aP = 8
	cl = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+aP)))
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	I = int32(uint32(cn)>>18) & 3
	J = ck
	K = cm
	goto y
z:
	aQ = 0
	cp = m.G1
	if cp == 2 {
		goto Y
	}
	ad = J
	ae = l
	af = K
	ag = I
	aR = aQ
Z:
	cz = m.G1
	if cz == 2 {
		goto aa
	}
	aS = aQ
ab:
	cG = m.G1
	if cG == 0 {
		goto ac
	}
	ah = af
	ai = aR
ad:
	cI = m.G1
	aT = 0
	if base.B2i32(cI == aT)|base.B2i32(aS == aT) != 0 {
		goto ae
	}
af:
	cK = m.G1
	if cK == 0 {
		goto ag
	}
d:
	cU = m.G1
	if cU == 1 {
		y = I
		z = J
		A = K
		B = j
		C = u
		D = 2
		goto a
	}
	goto A
Y:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ad = cu
	ae = cv
	af = cw
	ag = cx
	aR = cy
	goto Z
ah:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aU
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ai
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	goto d
aa:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aS = cF
	goto ab
ac:
	cH = m.G0
	p = cH - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = af
	ah = p + 4
	ai = p
	goto ad
ae:
	aU = 0
	m.StepsLeft = b - 1
	Fn10920(m, ad, ae, aU, ah, ag)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto ah
	}
	goto af
ag:
	m.G0 = ai + 16
	goto d
B:
	m.G0 = o + 16
	m.StepsLeft = b
	return 0
D:
	cX = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	cY = *(*int32)(unsafe.Add(a, _consts[10]))
	L = cY
	N = cX
	goto E
F:
	O = 0
	c0 = m.G1
	if c0 == 2 {
		goto ai
	}
	Q = N
	aW = O
	aX = O
	aY = O
aj:
	c9 = m.G1
	if c9 == 2 {
		goto ak
	}
	an = O
al:
	dg = m.G1
	if dg == 0 {
		goto am
	}
	R = aW
	S = aX
	ap = aY
an:
	di = m.G1
	aZ = 0
	if base.B2i32(di == aZ)|base.B2i32(an == aZ) != 0 {
		goto ao
	}
	T = Q
ap:
	dl = m.G1
	dm = m.G1
	if dm != 0 {
		goto aq
	}
	a0 = base.B2i32(T == 2)
ar:
	if a0 != 0 {
		goto as
	}
	a1 = 1
at:
	if a1 != 0 {
		goto au
	}
	a4 = R
av:
	dq = m.G1
	if dq == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dA = m.G1
	if dA == 1 {
		y = L
		z = N
		A = ak
		B = al
		C = am
		D = 3
		goto a
	}
	aq = a7
	goto G
ai:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = c5
	aW = c7
	aX = c8
	aY = c6
	goto aj
f:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = a6
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a5
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = R
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	a7 = 0
	goto e
ak:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	an = df
	goto al
am:
	dh = m.G0
	ao = dh - 16
	m.G0 = ao
	R = 2
	S = ao + 15
	ap = ao
	goto an
ao:
	m.StepsLeft = b - 1
	dj = Fn10564(m, Q, S, 4924)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		a5 = Q
		a6 = 0
		goto f
	}
	T = dj
	goto ap
aq:
	a0 = S
	goto ar
as:
	a1 = dl
	goto at
au:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(an == 1) != 0 {
		goto ax
	}
	a3 = R
ay:
	a4 = a3
	goto av
ax:
	m.StepsLeft = b - 1
	do = Fn9518(m, T)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dp = m.G1
	if dp == a2 {
		a5 = T
		a6 = a2
		goto f
	}
	a3 = do
	goto ay
aw:
	m.G0 = ap + 16
	a7 = a4
	goto e
H:
	V = 0
	dC = m.G0
	ar = dC - 16
	if 174 < uint32(l) {
		goto az
	}
	x = l
aA:
	if x == 0 {
		av = V
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(dD) <= uint32(x) {
		av = V
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = as
	a8 = as + 20
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if dE&1 == 0 {
		goto aB
	}
	at = a8
aC:
	a9 = int32(uint32(x) >> 9)
	dG = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(dG) <= uint32(a9) {
		W = V
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = *(*int32)(unsafe.Add(a, uint32(dH+a9<<2)))
	if au == 0 {
		W = V
		goto h
	}
	ba = au + 20
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if dI&1 == 0 {
		goto aD
	}
	bb = ba
aE:
	W = bb + x&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ar + 12
	if W == 0 {
		goto aF
	}
	dK = *(*int32)(unsafe.Add(a, uint32(W+4)))
	av = dK
g:
	bc = av
aG:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	goto I
az:
	x = int32(uint32(l) >> 4)
	goto aA
aB:
	dF = *(*int32)(unsafe.Add(a, uint32(a8)))
	at = dF
	goto aC
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = dJ
	goto aE
aF:
	bc = 0
	goto aG
J:
	m.StepsLeft = b - 1
	Fn5041(m, L, 25385057, o)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		y = L
		z = N
		A = aq
		B = al
		C = am
		D = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ba, bb, bc, bd, be, G, bf, bg, bh, bi, as, d, at, h, bj int32
	var bk, bl, bm, bn, bo, bp, f, bq, br, ae, g, af, bs, au, bt, bu int32
	var u, bv, av, bw, aw, bx, by, ag, bz, v, bA, ah, bB, bC, bD, bE int32
	var bF, w, bG, bH, bI, bJ, bK, H, ai, aj, ak, al, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, ax, ay, bT, bU, az, bV, bW, bX, bY, bZ, b0, b1 int32
	var x, b2, b3, b4, aA, aB, b5, am, b6, I, b7, an, b8, b9, ca, cb int32
	var cc, aC, cd, ce, J, aD, cf, cg, ch, ci, cj, ck, cl, aE, cm, aF int32
	var i, aG, cn, co, cp, aH, cq, cr, ao, cs, aI, ct, cu, cv, cw, cx int32
	var cy, cz, aJ, cA, cB, cC, aK, cD, aL, cE, cF, aM, K, L, cG, N int32
	var cH, cI, cJ, cK, cL, O, cM, cN, cO, cP, c, aN, aO, y, cQ, cR int32
	var cS, cT, cU, cV, cW, q, cX, cY, aP, aQ, P, ap, cZ, aR, aq, c0 int32
	var aS, c1, c2, e, c3, Q, c4, R, aT, aU, z, ar, c5, c6, aV, c7 int32
	var A, c8, c9, da, S, T, db, dc, dd, aW, j, r, s, t, de, df int32
	var dg, U, dh, di, dj, aX, dk, B, C, D, E, F, dl, dm, dn, do int32
	var dp, dq, V, dr, ds, dt, aY, du, k, dv, dw, aZ, dx, dy, W, dz int32
	var X, dA, a0, dB, dC, Y, dD, a1, dE, dF, dG, dH, dI, a2, dJ, dK int32
	var Z, a3, dL, dM, dN, dO, dP, dQ, dR, a4, dS, dT, aa, ab, dU, a5 int32
	var dV, dW, a6, dX, dY, dZ, d0, d1, d2, d3, a7, d4, d5, d6, a8, d7 int32
	var a9, d8, l, n, o, p, d9, ea, eb, ec, ed, ee, ac, ef, eg, eh int32
	ad = 0
	ba = m.G1
	if ba == 2 {
		goto j
	}
	as = l0
	d = l1
	at = ad
	h = ad
k:
	bj = m.G1
	if bj == 2 {
		goto l
	}
	f = ad
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	g = as
	af = at
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	u = af
q:
	bv = m.G1
	if u != 0 {
		goto r
	}
	av = 1
s:
	if av != 0 {
		goto t
	}
	v = u
u:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	am = d
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	I = am
y:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	aL = I
A:
	cE = m.G1
	if cE == 0 {
		goto B
	}
	aM = aL
C:
	K = aM
	L = v
D:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	k = K
F:
	dv = m.G1
	if dv == 0 {
		goto G
	}
H:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	W = L
J:
	dz = m.G1
	if dz != 0 {
		goto K
	}
	X = g + 8
L:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
	Y = k
N:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
	a9 = Y
P:
	d8 = m.G1
	if d8 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+4))
	as = bf
	d = bi
	at = bg
	h = bh
	goto k
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = p
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = o
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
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
	f = bp
	goto m
n:
	br = m.G0
	ae = br - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = d
	g = ae
	af = base.B2i32(d == 0)
	goto o
p:
	if af != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = base.B2i32(au&31 == 5)
	if au&31 == 5 {
		K = d
		L = bt
		goto D
	}
d:
	bu = *(*int32)(unsafe.Add(a, _consts[69]))
	u = bu
	goto q
r:
	av = bv
	goto s
t:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(f == aw) != 0 {
		goto R
	}
	ag = u
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
U:
	v = ag
	goto u
R:
	m.StepsLeft = b - 1
	bx = Fn9951(m, 25246324, 7)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		l = d
		n = u
		o = h
		p = 0
		goto a
	}
	ag = bx
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[69])) = ag
	goto U
v:
	ah = 0
	bB = m.G1
	if bB == 2 {
		goto V
	}
	H = d
	ai = v
	aj = ah
	ak = ah
	al = d
W:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto X
	}
	ax = ah
Y:
	if base.B2i32(bL == 0)|base.B2i32(ax == 0) != 0 {
		goto Z
	}
	az = H
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = 1
	b5 = m.G1
	if b5 == aB {
		l = d
		n = v
		o = h
		p = aB
		goto a
	}
	am = aA
	goto w
V:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 20
	bF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(w)+16))
	H = bG
	ai = bH
	aj = bI
	ak = bJ
	al = bK
	goto W
ac:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ay
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = al
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	aA = 0
	goto e
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ax = bS
	goto Y
Z:
	ay = 0
	m.StepsLeft = b - 1
	bT = Fn10854(m, H, ai, aj, ak, al, ay)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto ac
	}
	az = bT
	goto aa
ab:
	aA = az
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	I = g + 12
	goto y
z:
	an = 0
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	J = I
	aD = an
ae:
	cf = m.G1
	if cf == 2 {
		goto af
	}
	aE = an
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
	i = aD
	aG = an
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
ak:
	cp = m.G1
	aH = 0
	if base.B2i32(cp == aH)|base.B2i32(aE == aH) != 0 {
		goto al
	}
	ao = i
am:
	cs = m.G1
	if cs == 0 {
		goto an
	}
ao:
	aI = ao
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cD = m.G1
	if cD == 1 {
		l = I
		n = v
		o = h
		p = 2
		goto a
	}
	aL = aK
	goto A
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aC)))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	J = cd
	aD = ce
	goto ae
ar:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = J
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = i
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aK = 0
	goto f
af:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aE = cl
	goto ag
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	i = aF
	aG = base.B2i32(aF == 0)
	goto ai
aj:
	if aG != 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	if co&31 == 5 {
		aI = i
		goto ap
	}
g:
	goto ak
al:
	m.StepsLeft = b - 1
	cq = Fn7627(m, i, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ar
	}
	ao = cq
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(J))) = ao
	goto ao
aq:
	aK = aI
	goto f
B:
	cF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = cF
	goto C
E:
	N = 0
	cH = m.G1
	if cH == 2 {
		goto as
	}
	c = K
	aN = N
	aO = N
	y = N
at:
	cQ = m.G1
	if cQ == 2 {
		goto au
	}
	q = N
av:
	cX = m.G1
	if cX == 0 {
		goto aw
	}
	P = aN
	ap = aO
ax:
	cZ = m.G1
	if P != 0 {
		goto ay
	}
	aR = 1
az:
	aq = 0
	c0 = m.G1
	if base.B2i32(c0 == aq)|base.B2i32(q == aq) != 0 {
		goto aA
	}
	aS = aq
aB:
	if aS != 0 {
		goto aC
	}
	e = ap
aD:
	c3 = m.G1
	if c3 != 0 {
		goto aE
	}
	Q = base.B2i32(e&-3 == 0)
aF:
	c4 = m.G1
	if c4 == 0 {
		goto aG
	}
	z = Q
	ar = y
aH:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(q == 1) != 0 {
		goto aI
	}
	A = ar
aJ:
	c8 = m.G1
	if c8 == 0 {
		goto aK
	}
	S = z
	T = e
aL:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 2) != 0 {
		goto aM
	}
	aW = c
aN:
	j = aW
	r = S
	s = T
	t = A
c:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(q == 3) != 0 {
		goto aO
	}
	U = j
aP:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(q == 4) != 0 {
		goto aQ
	}
	aX = U
aR:
	dk = m.G1
	if dk == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	du = m.G1
	if du == 1 {
		l = K
		n = L
		o = h
		p = 3
		goto a
	}
	k = aY
	goto F
as:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	cN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c = cM
	aN = cP
	aO = cO
	y = cN
	goto at
b:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = F
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(V))) = B
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = E
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	aY = 0
	goto h
au:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	q = cW
	goto av
aw:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = 127
	aQ = int32(uint32(cY)>>22) & aP
	P = base.B2i32(aQ != aP)
	ap = aQ
	goto ax
ay:
	aR = cZ
	goto az
aA:
	aS = aR
	goto aB
aC:
	m.StepsLeft = b - 1
	c1 = Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		B = c
		C = P
		D = ap
		E = y
		F = 0
		goto b
	}
	e = c1
	goto aD
aE:
	Q = P
	goto aF
aG:
	if Q != 0 {
		j = c
		r = Q
		s = e
		t = y
		goto c
	}
	m.StepsLeft = b - 1
	R = Fn4622(m)
	a = m.M
	b = m.StepsLeft
	if R == e {
		j = c
		r = R
		s = e
		t = y
		goto c
	}
	m.StepsLeft = b - 1
	aT = Fn4628(m)
	a = m.M
	b = m.StepsLeft
	aU = base.B2i32(aT == 0)
	if aT == 0 {
		j = c
		r = R
		s = e
		t = aU
		goto c
	}
	z = R
	ar = aU
	goto aH
aI:
	m.StepsLeft = b - 1
	c6 = Fn9499(m, c)
	a = m.M
	b = m.StepsLeft
	aV = 1
	c7 = m.G1
	if c7 == aV {
		B = c
		C = z
		D = e
		E = ar
		F = aV
		goto b
	}
	A = c6
	goto aJ
aK:
	if A != 0 {
		j = c
		r = z
		s = e
		t = A
		goto c
	}
	m.StepsLeft = b - 1
	c9 = Fn4573(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	da = Fn4573(m, z)
	a = m.M
	b = m.StepsLeft
	S = da
	T = c9
	goto aL
aM:
	m.StepsLeft = b - 1
	dc = Fn9524(m, c, T, S)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		B = c
		C = S
		D = T
		E = A
		F = 2
		goto b
	}
	aW = dc
	goto aN
aO:
	m.StepsLeft = b - 1
	df = Fn5403(m, j)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		B = j
		C = r
		D = s
		E = t
		F = 3
		goto b
	}
	U = df
	goto aP
aQ:
	m.StepsLeft = b - 1
	di = Fn9532(m, U)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		B = U
		C = r
		D = s
		E = t
		F = 4
		goto b
	}
	aX = di
	goto aR
aS:
	aY = aX
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	goto H
I:
	aZ = 1
	m.StepsLeft = b - 1
	dx = Fn5437(m, k, aZ)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == aZ {
		l = k
		n = L
		o = h
		p = 4
		goto a
	}
	W = dx
	goto J
K:
	X = h
	goto L
M:
	a0 = 1
	m.StepsLeft = b - 1
	dB = Fn5495(m, a0, X, k)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == a0 {
		l = k
		n = W
		o = X
		p = 5
		goto a
	}
	Y = dB
	goto N
O:
	a1 = 0
	dE = m.G1
	if dE == 2 {
		goto aT
	}
	Z = Y
	a3 = a1
aU:
	dL = m.G1
	if dL == 2 {
		goto aV
	}
	a4 = a1
aW:
	dS = m.G1
	if dS == 0 {
		goto aX
	}
	ab = a3
aY:
	dU = m.G1
	a5 = 0
	if base.B2i32(dU == a5)|base.B2i32(a4 == a5) != 0 {
		goto aZ
	}
	a6 = Z
a0:
	dX = m.G1
	if dX == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d7 = m.G1
	if d7 == 1 {
		l = Y
		n = W
		o = X
		p = 6
		goto a
	}
	a9 = a8
	goto P
aT:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 8
	dI = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	dK = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Z = dJ
	a3 = dK
	goto aU
a2:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = Z
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = ab
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	a8 = 0
	goto i
aV:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	a4 = dR
	goto aW
aX:
	dT = m.G0
	aa = dT - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	ab = aa
	goto aY
aZ:
	m.StepsLeft = b - 1
	dV = Fn3971(m, 2, ab)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a2
	}
	a6 = dV
	goto a0
a1:
	m.G0 = ab + 16
	a8 = a6
	goto i
Q:
	m.G0 = g + 16
	m.StepsLeft = b
	return a9
}
func Fn5557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, bm, bn, bo, bp, bq, I, br, bs, bt, bu, d, ak, aG, aH, bv int32
	var bw, bx, by, bz, bA, bB, g, bC, bD, al, e, J, bE, bF, bG, s int32
	var bH, aI, bI, aJ, bJ, bK, am, bL, t, bM, an, bN, bO, bP, bQ, bR int32
	var u, bS, bT, bU, bV, bW, K, ao, ap, aq, ar, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, aK, aL, b5, b6, aM, b7, b8, b9, ca, cb, cc, cd, v int32
	var ce, cf, cg, aN, aO, ch, as, ci, L, cj, at, ck, cl, cm, cn, co int32
	var aP, cp, cq, N, aQ, cr, cs, ct, cu, cv, cw, cx, aR, cy, aS, h int32
	var aT, cz, cA, cB, aU, cC, cD, au, cE, aV, cF, cG, cH, cI, cJ, cK int32
	var cL, aW, cM, cN, cO, aX, cP, aY, cQ, cR, aZ, O, P, cS, Q, cT int32
	var cU, cV, cW, cX, R, cY, cZ, c0, c1, c, a0, a1, w, c2, c3, c4 int32
	var c5, c6, c7, c8, k, c9, da, a2, a3, S, av, db, a4, aw, dc, a5 int32
	var dd, de, f, df, T, dg, U, a6, a7, x, ax, dh, di, a8, dj, y int32
	var dk, dl, dm, V, W, dn, do, dp, a9, i, l, n, o, dq, dr, ds int32
	var X, dt, du, dv, ba, dw, z, A, B, C, D, dx, dy, dz, dA, dB int32
	var dC, Y, dD, dE, dF, bb, dG, ay, dH, az, Z, dI, aa, dJ, dK, dL int32
	var dM, dN, aA, dO, dP, dQ, E, bc, bd, dR, dS, dT, dU, dV, dW, dX int32
	var F, dY, dZ, be, bf, j, bg, G, d0, d1, d2, bh, d3, d4, aB, d5 int32
	var ab, d6, H, d7, d8, bi, d9, ac, ea, bj, eb, ad, ec, ed, ee, aC int32
	var ef, aD, eg, eh, ei, ae, af, ag, ej, ek, el, em, en, eo, aE, ep int32
	var eq, er, bk, es, aF, et, ah, eu, ev, ew, bl, ex, p, q, r, ey int32
	var ez, eA, eB, eC, eD, ai, eE, eF, eG int32
	aj = 0
	bm = m.G1
	if bm == 2 {
		goto l
	}
	d = l0
	ak = l1
	aG = aj
	aH = aj
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	g = aj
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	e = aG
	J = aH
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	s = J
s:
	bH = m.G1
	if s != 0 {
		goto t
	}
	aI = 1
u:
	if aI != 0 {
		goto v
	}
	t = s
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	as = d
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
	L = as
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aY = L
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	aZ = aY
E:
	O = aZ
	P = t
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	ay = O
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	Z = ay
J:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	aF = Z
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	ah = aF
N:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	bl = ah
P:
	ex = m.G1
	if ex == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = br
	ak = bu
	aG = bs
	aH = bt
	goto m
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = r
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = p
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = q
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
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
	al = bD - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = d
	e = al
	J = base.B2i32(d == 0)
	goto q
r:
	if J != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF&31 == 5 {
		O = d
		P = J
		goto F
	}
e:
	bG = *(*int32)(unsafe.Add(a, _consts[69]))
	s = bG
	goto s
t:
	aI = bH
	goto u
v:
	bI = m.G1
	aJ = 0
	if base.B2i32(bI == aJ)|base.B2i32(g == aJ) != 0 {
		goto R
	}
	am = s
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
U:
	t = am
	goto w
R:
	m.StepsLeft = b - 1
	bJ = Fn9951(m, 25246324, 7)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		p = d
		q = s
		r = 0
		goto a
	}
	am = bJ
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[69])) = am
	goto U
x:
	an = 0
	bN = m.G1
	if bN == 2 {
		goto V
	}
	K = d
	ao = t
	ap = an
	aq = an
	ar = d
W:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto X
	}
	aK = an
Y:
	if base.B2i32(bX == 0)|base.B2i32(aK == 0) != 0 {
		goto Z
	}
	aM = K
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = 1
	ch = m.G1
	if ch == aO {
		p = d
		q = t
		r = aO
		goto a
	}
	as = aN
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
	K = bS
	ao = bT
	ap = bU
	aq = bV
	ar = bW
	goto W
ac:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aL
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ar
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aN = 0
	goto f
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aK = b4
	goto Y
Z:
	aL = 0
	m.StepsLeft = b - 1
	b5 = Fn10854(m, K, ao, ap, aq, ar, aL)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ac
	}
	aM = b5
	goto aa
ab:
	aN = aM
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	L = e + 4
	goto A
B:
	at = 0
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	N = L
	aQ = at
ae:
	cr = m.G1
	if cr == 2 {
		goto af
	}
	aR = at
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	h = aQ
	aT = at
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
ak:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(aR == aU) != 0 {
		goto al
	}
	au = h
am:
	cE = m.G1
	if cE == 0 {
		goto an
	}
ao:
	aV = au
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
		p = L
		q = t
		r = 2
		goto a
	}
	aY = aX
	goto C
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aP)))
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	N = cp
	aQ = cq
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
	aW = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aX = 0
	goto g
af:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aR = cx
	goto ag
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	h = aS
	aT = base.B2i32(aS == 0)
	goto ai
aj:
	if aT != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if cA&31 == 5 {
		aV = h
		goto ap
	}
h:
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn7627(m, h, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ar
	}
	au = cC
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	goto ao
aq:
	aX = aV
	goto g
D:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = cR
	goto E
G:
	Q = 0
	cT = m.G1
	if cT == 2 {
		goto as
	}
	c = O
	a0 = Q
	a1 = Q
	w = Q
at:
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	k = Q
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	S = a0
	av = a1
ax:
	db = m.G1
	if S != 0 {
		goto ay
	}
	a4 = 1
az:
	aw = 0
	dc = m.G1
	if base.B2i32(dc == aw)|base.B2i32(k == aw) != 0 {
		goto aA
	}
	a5 = aw
aB:
	if a5 != 0 {
		goto aC
	}
	f = av
aD:
	df = m.G1
	if df != 0 {
		goto aE
	}
	T = base.B2i32(f&-3 == 0)
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	x = T
	ax = w
aH:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 1) != 0 {
		goto aI
	}
	y = ax
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	V = x
	W = f
aL:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 2) != 0 {
		goto aM
	}
	a9 = c
aN:
	i = a9
	l = V
	n = W
	o = y
c:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 3) != 0 {
		goto aO
	}
	X = i
aP:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto aQ
	}
	ba = X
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
		p = O
		q = P
		r = 3
		goto a
	}
	ay = bb
	goto H
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c = cY
	a0 = c1
	a1 = c0
	w = cZ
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
	Y = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = C
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	bb = 0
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
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = 127
	a3 = int32(uint32(da)>>22) & a2
	S = base.B2i32(a3 != a2)
	av = a3
	goto ax
ay:
	a4 = db
	goto az
aA:
	a5 = a4
	goto aB
aC:
	m.StepsLeft = b - 1
	dd = Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		z = c
		A = S
		B = av
		C = w
		D = 0
		goto b
	}
	f = dd
	goto aD
aE:
	T = S
	goto aF
aG:
	if T != 0 {
		i = c
		l = T
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	U = Fn4622(m)
	a = m.M
	b = m.StepsLeft
	if U == f {
		i = c
		l = U
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn4628(m)
	a = m.M
	b = m.StepsLeft
	a7 = base.B2i32(a6 == 0)
	if a6 == 0 {
		i = c
		l = U
		n = f
		o = a7
		goto c
	}
	x = U
	ax = a7
	goto aH
aI:
	m.StepsLeft = b - 1
	di = Fn9499(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dj = m.G1
	if dj == a8 {
		z = c
		A = x
		B = f
		C = ax
		D = a8
		goto b
	}
	y = di
	goto aJ
aK:
	if y != 0 {
		i = c
		l = x
		n = f
		o = y
		goto c
	}
	m.StepsLeft = b - 1
	dl = Fn4573(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn4573(m, x)
	a = m.M
	b = m.StepsLeft
	V = dm
	W = dl
	goto aL
aM:
	m.StepsLeft = b - 1
	do = Fn9524(m, c, W, V)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = c
		A = V
		B = W
		C = y
		D = 2
		goto b
	}
	a9 = do
	goto aN
aO:
	m.StepsLeft = b - 1
	dr = Fn5403(m, i)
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
	X = dr
	goto aP
aQ:
	m.StepsLeft = b - 1
	du = Fn9532(m, X)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		z = X
		A = l
		B = n
		C = o
		D = 4
		goto b
	}
	ba = du
	goto aR
aS:
	bb = ba
	goto i
I:
	az = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	Z = az
	goto J
K:
	aa = 0
	dJ = m.G1
	if dJ == 2 {
		goto aT
	}
	E = Z
	bc = aa
	bd = aa
aU:
	dR = m.G1
	if dR == 2 {
		goto aV
	}
	F = aa
aW:
	dY = m.G1
	if dY == 0 {
		goto aX
	}
	j = bc
	bg = aa
	G = bd
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
a0:
	d2 = m.G1
	bh = 0
	if base.B2i32(d2 == bh)|base.B2i32(F == bh) != 0 {
		goto a1
	}
	aB = j
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
a4:
	ab = aB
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
	ac = ab
a9:
	ea = m.G1
	if ea == 0 {
		goto ba
	}
	ad = ac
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
	aC = ad
bf:
	ef = m.G1
	if ef == 0 {
		goto bg
	}
	aD = aC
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
		p = Z
		q = P
		r = 4
		goto a
	}
	aF = bk
	goto L
aT:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	dP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	E = dO
	bc = dP
	bd = dQ
	goto aU
d:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ag
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ae
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = G
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bk = 0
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
	be = dZ - 16
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	j = bf
	bg = base.B2i32(bf == 0)
	G = be
	goto aY
aZ:
	if bg != 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d1&31 == 5 {
		ab = j
		goto a5
	}
k:
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn7627(m, j, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ae = E
		af = j
		ag = 0
		goto d
	}
	aB = d3
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	goto a4
a6:
	H = E
	goto a7
a8:
	m.StepsLeft = b - 1
	d8 = Fn9583(m, ab, H)
	a = m.M
	b = m.StepsLeft
	bi = 1
	d9 = m.G1
	if d9 == bi {
		ae = H
		af = ab
		ag = bi
		goto d
	}
	ac = d8
	goto a9
ba:
	if ac != 0 {
		aC = ac
		goto bf
	}
	bj = *(*int32)(unsafe.Add(a, _consts[10]))
	eb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eb != 0 {
		aD = bj
		goto bh
	}
	ad = bj
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5041(m, ad, 25257825, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ae = H
		af = ad
		ag = 2
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = G + 16
	bk = aC
	goto j
bi:
	m.StepsLeft = b - 1
	Fn5041(m, aD, 25220861, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		ae = H
		af = aD
		ag = 3
		goto d
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aF
	ah = e + 4
	goto N
O:
	m.StepsLeft = b - 1
	ev = Fn10156(m, 2791, ah, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ah
		q = P
		r = 5
		goto a
	}
	bl = ev
	goto P
Q:
	m.G0 = e + 16
	m.StepsLeft = b
	return bl
}
func Fn5558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, bm, bn, bo, bp, bq, I, br, bs, bt, bu, d, ak, aG, aH, bv int32
	var bw, bx, by, bz, bA, bB, g, bC, bD, al, e, J, bE, bF, bG, s int32
	var bH, aI, bI, aJ, bJ, bK, am, bL, t, bM, an, bN, bO, bP, bQ, bR int32
	var u, bS, bT, bU, bV, bW, K, ao, ap, aq, ar, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, aK, aL, b5, b6, aM, b7, b8, b9, ca, cb, cc, cd, v int32
	var ce, cf, cg, aN, aO, ch, as, ci, L, cj, at, ck, cl, cm, cn, co int32
	var aP, cp, cq, N, aQ, cr, cs, ct, cu, cv, cw, cx, aR, cy, aS, h int32
	var aT, cz, cA, cB, aU, cC, cD, au, cE, aV, cF, cG, cH, cI, cJ, cK int32
	var cL, aW, cM, cN, cO, aX, cP, aY, cQ, cR, aZ, O, P, cS, Q, cT int32
	var cU, cV, cW, cX, R, cY, cZ, c0, c1, c, a0, a1, w, c2, c3, c4 int32
	var c5, c6, c7, c8, k, c9, da, a2, a3, S, av, db, a4, aw, dc, a5 int32
	var dd, de, f, df, T, dg, U, a6, a7, x, ax, dh, di, a8, dj, y int32
	var dk, dl, dm, V, W, dn, do, dp, a9, i, l, n, o, dq, dr, ds int32
	var X, dt, du, dv, ba, dw, z, A, B, C, D, dx, dy, dz, dA, dB int32
	var dC, Y, dD, dE, dF, bb, dG, ay, dH, az, Z, dI, aa, dJ, dK, dL int32
	var dM, dN, aA, dO, dP, dQ, E, bc, bd, dR, dS, dT, dU, dV, dW, dX int32
	var F, dY, dZ, be, bf, j, bg, G, d0, d1, d2, bh, d3, d4, aB, d5 int32
	var ab, d6, H, d7, d8, bi, d9, ac, ea, bj, eb, ad, ec, ed, ee, aC int32
	var ef, aD, eg, eh, ei, ae, af, ag, ej, ek, el, em, en, eo, aE, ep int32
	var eq, er, bk, es, aF, et, ah, eu, ev, ew, bl, ex, p, q, r, ey int32
	var ez, eA, eB, eC, eD, ai, eE, eF, eG int32
	aj = 0
	bm = m.G1
	if bm == 2 {
		goto l
	}
	d = l0
	ak = l1
	aG = aj
	aH = aj
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	g = aj
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	e = aG
	J = aH
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	s = J
s:
	bH = m.G1
	if s != 0 {
		goto t
	}
	aI = 1
u:
	if aI != 0 {
		goto v
	}
	t = s
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	as = d
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
	L = as
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aY = L
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	aZ = aY
E:
	O = aZ
	P = t
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	ay = O
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	Z = ay
J:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	aF = Z
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	ah = aF
N:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	bl = ah
P:
	ex = m.G1
	if ex == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = br
	ak = bu
	aG = bs
	aH = bt
	goto m
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = r
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = p
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = q
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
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
	al = bD - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = d
	e = al
	J = base.B2i32(d == 0)
	goto q
r:
	if J != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF&31 == 5 {
		O = d
		P = J
		goto F
	}
e:
	bG = *(*int32)(unsafe.Add(a, _consts[69]))
	s = bG
	goto s
t:
	aI = bH
	goto u
v:
	bI = m.G1
	aJ = 0
	if base.B2i32(bI == aJ)|base.B2i32(g == aJ) != 0 {
		goto R
	}
	am = s
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
U:
	t = am
	goto w
R:
	m.StepsLeft = b - 1
	bJ = Fn9951(m, 25246324, 7)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		p = d
		q = s
		r = 0
		goto a
	}
	am = bJ
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[69])) = am
	goto U
x:
	an = 0
	bN = m.G1
	if bN == 2 {
		goto V
	}
	K = d
	ao = t
	ap = an
	aq = an
	ar = d
W:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto X
	}
	aK = an
Y:
	if base.B2i32(bX == 0)|base.B2i32(aK == 0) != 0 {
		goto Z
	}
	aM = K
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = 1
	ch = m.G1
	if ch == aO {
		p = d
		q = t
		r = aO
		goto a
	}
	as = aN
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
	K = bS
	ao = bT
	ap = bU
	aq = bV
	ar = bW
	goto W
ac:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aL
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ar
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aN = 0
	goto f
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aK = b4
	goto Y
Z:
	aL = 0
	m.StepsLeft = b - 1
	b5 = Fn10854(m, K, ao, ap, aq, ar, aL)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ac
	}
	aM = b5
	goto aa
ab:
	aN = aM
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	L = e + 4
	goto A
B:
	at = 0
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	N = L
	aQ = at
ae:
	cr = m.G1
	if cr == 2 {
		goto af
	}
	aR = at
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	h = aQ
	aT = at
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
ak:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(aR == aU) != 0 {
		goto al
	}
	au = h
am:
	cE = m.G1
	if cE == 0 {
		goto an
	}
ao:
	aV = au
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
		p = L
		q = t
		r = 2
		goto a
	}
	aY = aX
	goto C
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aP)))
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	N = cp
	aQ = cq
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
	aW = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aX = 0
	goto g
af:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aR = cx
	goto ag
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	h = aS
	aT = base.B2i32(aS == 0)
	goto ai
aj:
	if aT != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if cA&31 == 5 {
		aV = h
		goto ap
	}
h:
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn7627(m, h, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ar
	}
	au = cC
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	goto ao
aq:
	aX = aV
	goto g
D:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = cR
	goto E
G:
	Q = 0
	cT = m.G1
	if cT == 2 {
		goto as
	}
	c = O
	a0 = Q
	a1 = Q
	w = Q
at:
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	k = Q
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	S = a0
	av = a1
ax:
	db = m.G1
	if S != 0 {
		goto ay
	}
	a4 = 1
az:
	aw = 0
	dc = m.G1
	if base.B2i32(dc == aw)|base.B2i32(k == aw) != 0 {
		goto aA
	}
	a5 = aw
aB:
	if a5 != 0 {
		goto aC
	}
	f = av
aD:
	df = m.G1
	if df != 0 {
		goto aE
	}
	T = base.B2i32(f&-3 == 0)
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	x = T
	ax = w
aH:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 1) != 0 {
		goto aI
	}
	y = ax
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	V = x
	W = f
aL:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 2) != 0 {
		goto aM
	}
	a9 = c
aN:
	i = a9
	l = V
	n = W
	o = y
c:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 3) != 0 {
		goto aO
	}
	X = i
aP:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto aQ
	}
	ba = X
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
		p = O
		q = P
		r = 3
		goto a
	}
	ay = bb
	goto H
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c = cY
	a0 = c1
	a1 = c0
	w = cZ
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
	Y = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = C
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	bb = 0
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
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = 127
	a3 = int32(uint32(da)>>22) & a2
	S = base.B2i32(a3 != a2)
	av = a3
	goto ax
ay:
	a4 = db
	goto az
aA:
	a5 = a4
	goto aB
aC:
	m.StepsLeft = b - 1
	dd = Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		z = c
		A = S
		B = av
		C = w
		D = 0
		goto b
	}
	f = dd
	goto aD
aE:
	T = S
	goto aF
aG:
	if T != 0 {
		i = c
		l = T
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	U = Fn4622(m)
	a = m.M
	b = m.StepsLeft
	if U == f {
		i = c
		l = U
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn4628(m)
	a = m.M
	b = m.StepsLeft
	a7 = base.B2i32(a6 == 0)
	if a6 == 0 {
		i = c
		l = U
		n = f
		o = a7
		goto c
	}
	x = U
	ax = a7
	goto aH
aI:
	m.StepsLeft = b - 1
	di = Fn9499(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dj = m.G1
	if dj == a8 {
		z = c
		A = x
		B = f
		C = ax
		D = a8
		goto b
	}
	y = di
	goto aJ
aK:
	if y != 0 {
		i = c
		l = x
		n = f
		o = y
		goto c
	}
	m.StepsLeft = b - 1
	dl = Fn4573(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn4573(m, x)
	a = m.M
	b = m.StepsLeft
	V = dm
	W = dl
	goto aL
aM:
	m.StepsLeft = b - 1
	do = Fn9524(m, c, W, V)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = c
		A = V
		B = W
		C = y
		D = 2
		goto b
	}
	a9 = do
	goto aN
aO:
	m.StepsLeft = b - 1
	dr = Fn5403(m, i)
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
	X = dr
	goto aP
aQ:
	m.StepsLeft = b - 1
	du = Fn9532(m, X)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		z = X
		A = l
		B = n
		C = o
		D = 4
		goto b
	}
	ba = du
	goto aR
aS:
	bb = ba
	goto i
I:
	az = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	Z = az
	goto J
K:
	aa = 0
	dJ = m.G1
	if dJ == 2 {
		goto aT
	}
	E = Z
	bc = aa
	bd = aa
aU:
	dR = m.G1
	if dR == 2 {
		goto aV
	}
	F = aa
aW:
	dY = m.G1
	if dY == 0 {
		goto aX
	}
	j = bc
	bg = aa
	G = bd
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
a0:
	d2 = m.G1
	bh = 0
	if base.B2i32(d2 == bh)|base.B2i32(F == bh) != 0 {
		goto a1
	}
	aB = j
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
a4:
	ab = aB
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
	ac = ab
a9:
	ea = m.G1
	if ea == 0 {
		goto ba
	}
	ad = ac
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
	aC = ad
bf:
	ef = m.G1
	if ef == 0 {
		goto bg
	}
	aD = aC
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
		p = Z
		q = P
		r = 4
		goto a
	}
	aF = bk
	goto L
aT:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	dP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	E = dO
	bc = dP
	bd = dQ
	goto aU
d:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ag
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ae
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = G
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bk = 0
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
	be = dZ - 16
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	j = bf
	bg = base.B2i32(bf == 0)
	G = be
	goto aY
aZ:
	if bg != 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d1&31 == 5 {
		ab = j
		goto a5
	}
k:
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn7627(m, j, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ae = E
		af = j
		ag = 0
		goto d
	}
	aB = d3
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	goto a4
a6:
	H = E
	goto a7
a8:
	m.StepsLeft = b - 1
	d8 = Fn9583(m, ab, H)
	a = m.M
	b = m.StepsLeft
	bi = 1
	d9 = m.G1
	if d9 == bi {
		ae = H
		af = ab
		ag = bi
		goto d
	}
	ac = d8
	goto a9
ba:
	if ac != 0 {
		aC = ac
		goto bf
	}
	bj = *(*int32)(unsafe.Add(a, _consts[10]))
	eb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eb != 0 {
		aD = bj
		goto bh
	}
	ad = bj
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5041(m, ad, 25257825, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ae = H
		af = ad
		ag = 2
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = G + 16
	bk = aC
	goto j
bi:
	m.StepsLeft = b - 1
	Fn5041(m, aD, 25220861, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		ae = H
		af = aD
		ag = 3
		goto d
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aF
	ah = e + 4
	goto N
O:
	m.StepsLeft = b - 1
	ev = Fn10156(m, 2792, ah, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ah
		q = P
		r = 5
		goto a
	}
	bl = ev
	goto P
Q:
	m.G0 = e + 16
	m.StepsLeft = b
	return bl
}
func Fn5742(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aD, aE, aF, aG, aH, k, aI, aJ, aK, aL, e, L, N, y, aM int32
	var aN, aO, aP, aQ, aR, aS, z, aT, aU, O, aV, l, d, aW, n, aX int32
	var P, f, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, p, Q, R, S int32
	var a7, a8, a9, ba, bb, bc, bd, T, be, bf, A, U, V, W, X, Y int32
	var bg, q, bh, Z, r, aa, s, bi, ab, bj, ac, ad, ae, af, ag, bk int32
	var B, C, bl, ah, D, bm, bn, bo, bp, bq, br, bs, bt, t, bu, bv int32
	var bw, bx, ai, by, aj, u, v, bz, ak, bA, bB, E, F, w, g, al int32
	var bC, am, an, ao, bD, G, ap, H, I, aq, bE, h, bF, bG, i, bH int32
	var bI, ar, bJ, bK, bL, bM, as, bN, at, au, J, av, bO, aw, bP, bQ int32
	var bR, bS, bT, bU, c, bV, ax, bW, bX, K, bY, ay, bZ, az, aA, aB int32
	var aC, b0, b1, b2, b3, b4, b5, x, b6, b7, b8 int32
	var b9 int64
	_, _ = bA, bR
	j = 0
	aD = m.G1
	if aD == 2 {
		goto j
	}
	e = l0
	L = j
	N = j
	y = j
k:
	aM = m.G1
	if aM == 2 {
		goto l
	}
	z = j
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	l = L
	d = N
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	n = l
q:
	aX = m.G1
	P = 0
	if base.B2i32(aX == P)|base.B2i32(z == P) != 0 {
		goto r
	}
s:
	ai = n
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	u = ai
	v = y
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	J = e
	av = u
x:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(z == 1) != 0 {
		goto y
	}
z:
	bQ = m.G1
	if bQ == 0 {
		goto A
	}
b:
	bT = m.G1
	if bT == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = aI
	L = aL
	N = aJ
	y = aK
	goto k
c:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aC
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aB
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	m.StepsLeft = b
	return
l:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	z = aS
	goto m
n:
	aU = m.G0
	O = aU - 16
	m.G0 = O
	aV = *(*int32)(unsafe.Add(a, _consts[23]))
	l = aV
	d = O
	goto o
p:
	if l != 0 {
		ai = l
		goto t
	}
	n = d + 8
	goto q
r:
	f = 0
	aY = m.G1
	if aY == 2 {
		goto D
	}
	p = n
	Q = f
	R = f
	S = f
E:
	a7 = m.G1
	if a7 == 2 {
		goto F
	}
	T = f
G:
	be = m.G1
	if be == 0 {
		goto H
	}
	Z = f
	r = Q
	aa = R
	s = S
I:
	bi = m.G1
	if bi == 0 {
		goto J
	}
	C = aa
K:
	bl = m.G1
	ah = 0
	if base.B2i32(bl == ah)|base.B2i32(T == ah) != 0 {
		goto L
	}
d:
	bn = m.G1
	if bn == 0 {
		goto M
	}
e:
	bx = m.G1
	if bx == 1 {
		az = e
		aA = n
		aB = y
		aC = 0
		goto c
	}
	goto s
D:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = a3
	Q = a6
	R = a4
	S = a5
	goto E
N:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = D
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	goto e
F:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	T = bd
	goto G
H:
	bf = m.G0
	A = bf - 16
	m.G0 = A
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	V = *(*int32)(unsafe.Add(a, _consts[23]))
	if V != 0 {
		q = V
		goto f
	}
	m.StepsLeft = b - 1
	W = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if Y == X {
		q = X
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	q = bg
f:
	bh = *(*int32)(unsafe.Add(a, uint32(U+44)))
	Z = base.B2i32(q != bh)
	r = A
	aa = q
	s = U
	goto I
J:
	if Z == 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, _consts[23]))
	if ad != 0 {
		B = ad
		goto g
	}
	m.StepsLeft = b - 1
	ae = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if ag == af {
		B = af
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	B = bk
g:
	C = B
	goto K
O:
	ab = s + 48
	bj = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bj + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	goto d
L:
	D = 0
	m.StepsLeft = b - 1
	Fn11442(m, C, s, D, D, p)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto N
	}
	goto d
M:
	m.G0 = r + 16
	goto e
u:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	u = base.B2i32(aj == 0)
	v = aj
	goto v
w:
	if u != 0 {
		goto b
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	bA = 28501648
	bB = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = bB + 1
	E = *(*int32)(unsafe.Add(a, _consts[22]))
	F = *(*int32)(unsafe.Add(a, uint32(E+584)))
	if F == ak {
		G = u
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(E+580)))
	g = w
	al = F
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if bC != v {
		goto Q
	}
	an = F - 1
	ao = an*12 + w
	bD = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bD
	b9 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(g))) = b9
	*(*int32)(unsafe.Add(a, uint32(E+584))) = an
	G = w
h:
	ap = *(*int32)(unsafe.Add(a, _consts[23]))
	if ap == 0 {
		goto R
	}
	h = ap
S:
	if h == 0 {
		i = h
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[24]))
	if bF != 0 {
		i = h
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h+328)))
	au = bG
T:
	J = au
	av = G
	goto x
Q:
	am = al - 1
	if am != 0 {
		g = g + 12
		al = am
		goto P
	}
	G = w
	goto h
a:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if bH == 1 {
		goto U
	}
V:
	if i == 0 {
		goto W
	}
	as = i + 328
X:
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bN
Y:
	au = at
	goto T
R:
	H = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	I = 0
	if H == I {
		i = I
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if aq == 0 {
		i = I
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	h = bE
	goto S
U:
	bI = *(*int32)(unsafe.Add(a, _consts[22]))
	ar = bI + 616
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bJ != 0 {
		as = ar
		goto X
	}
	goto V
W:
	bK = *(*int32)(unsafe.Add(a, _consts[22]))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+32)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+328)))
	at = bM
	goto Y
y:
	m.StepsLeft = b - 1
	Fn5743(m, J, v)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bP = m.G1
	if bP == aw {
		az = J
		aA = av
		aB = v
		aC = aw
		goto c
	}
	goto z
A:
	bR = 28501648
	bS = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = bS - 1
	goto b
B:
	bU = *(*int32)(unsafe.Add(a, _consts[23]))
	if bU == 0 {
		goto Z
	}
aa:
	m.G0 = d + 16
	goto C
Z:
	c = *(*int32)(unsafe.Add(a, _consts[22]))
	bV = *(*int32)(unsafe.Add(a, uint32(c+184)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if bV != ax {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+188)))
	bX = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if bW != bX {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10057(m, c, ax)
	a = m.M
	b = m.StepsLeft
i:
	K = c + 48
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	ay = bY - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ay
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if bZ == 0 {
		goto ab
	}
ac:
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, c+40)
	a = m.M
	b = m.StepsLeft
	goto ac
}
func Fn5834(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, Y, Z, D, aa, aN int32
	var aO, aP, aQ, aR, aS, aT, e, aU, aV, E, F, ab, l, aW, s, ac int32
	var aX, n, G, aY, H, t, I, aZ, a0, ad, a1, a2, a3, a4, ae, a5 int32
	var af, ag, a6, ah, ai, aj, J, o, u, K, a7, ak, al, a8, a9, ba int32
	var bb, bc, bd, be, am, bf, bg, bh, bi, bj, bk, bl, an, bm, bn, v int32
	var bo, ao, bp, bq, L, br, bs, bt, bu, bv, bw, ap, bx, by, bz, bA int32
	var bB, aq, bC, d, bD, bE, ar, bF, p, bG, bH, as, bI, at, w, q int32
	var bJ, bK, bL, N, bM, bN, bO, f, bP, bQ, bR, au, x, O, bS, P int32
	var bT, bU, bV, bW, bX, Q, bY, bZ, b0, y, av, aw, b1, b2, b3, b4 int32
	var b5, b6, b7, R, b8, b9, c, S, ca, cb, z, g, T, cc, ax, cd int32
	var ce, U, cf, A, V, cg, ch, ay, ci, az, cj, aA, aB, aC, ck, cl int32
	var cm, cn, co, cp, W, cq, cr, cs, aD, ct, X, cu, cv, cw, cx, h int32
	var i, j, k, cy, cz, cA, cB, cC, cD, B, cE, cF, cG int32
	_ = cv
	C = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	Y = l0
	Z = l1
	D = C
	aa = C
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	e = C
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	J = Y
	o = Z
	u = D
	K = aa
k:
	a7 = m.G1
	ak = 0
	if base.B2i32(a7 == ak)|base.B2i32(e == ak) != 0 {
		goto l
	}
	d = J
m:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	p = u
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	w = o
	q = p
q:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	N = w
s:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 3) != 0 {
		goto t
	}
	f = N
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	x = f
	O = q
w:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 4) != 0 {
		goto x
	}
	X = O
y:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 5) != 0 {
		goto z
	}
A:
	cx = m.G1
	if cx == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Y = aJ
	Z = aM
	D = aK
	aa = aL
	goto g
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = k
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = K
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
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
	e = aT
	goto i
j:
	aV = m.G0
	E = aV - 16
	m.G0 = E
	F = 0
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	if ab == F {
		goto C
	}
	n = ab
	G = D
D:
	if n != 0 {
		goto E
	}
F:
	H = n
	t = n
	I = G
b:
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if aZ == 1 {
		goto G
	}
H:
	if t == 0 {
		goto I
	}
	ae = t + 328
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = a5
K:
	ah = H
	ai = I
	aj = af
L:
	J = ah
	o = aj
	u = ai
	K = E
	goto k
M:
	ag = n + 328
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = ag
	ai = G
	aj = a6
	goto L
C:
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	aW = base.B2i32(l == 0)
	if l == 0 {
		H = l
		t = F
		I = aW
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ac = base.B2i32(s == 0)
	if s == 0 {
		H = s
		t = F
		I = ac
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s+12)))
	n = aX
	G = ac
	goto D
E:
	aY = *(*int32)(unsafe.Add(a, _consts[24]))
	if aY == 0 {
		goto M
	}
	goto F
G:
	a0 = *(*int32)(unsafe.Add(a, _consts[22]))
	ad = a0 + 616
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a1 != 0 {
		ae = ad
		goto J
	}
	goto H
I:
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+32)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+328)))
	af = a4
	goto K
l:
	al = 0
	a8 = m.G1
	if a8 == 2 {
		goto N
	}
	am = al
O:
	bf = m.G1
	if bf == 2 {
		goto P
	}
	an = al
Q:
	bm = m.G1
	if bm == 0 {
		goto R
	}
	v = am
S:
	bo = m.G1
	ao = 0
	if base.B2i32(bo == ao)|base.B2i32(an == ao) != 0 {
		goto T
	}
	L = v
U:
	br = m.G1
	if br == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bC = m.G1
	if bC == 1 {
		h = J
		i = o
		j = u
		k = 0
		goto a
	}
	d = aq
	goto m
N:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	am = be
	goto O
W:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + ap
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = v
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + ap
	aq = 0
	goto c
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	an = bl
	goto Q
R:
	bn = *(*int32)(unsafe.Add(a, _consts[72]))
	v = bn
	goto S
T:
	m.StepsLeft = b - 1
	bp = Fn5607(m, v, 8, 40)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto W
	}
	L = bp
	goto U
V:
	*(*int64)(unsafe.Add(a, uint32(L+12))) = 2
	aq = L
	goto c
n:
	m.StepsLeft = b - 1
	bE = Fn9951(m, 25242141, 22)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bF = m.G1
	if bF == ar {
		h = d
		i = o
		j = u
		k = ar
		goto a
	}
	p = bE
	goto o
p:
	if p&1 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bH = Fn9959(m, p)
	a = m.M
	b = m.StepsLeft
	as = bH
Y:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	if bI != 0 {
		goto Z
	}
	at = 0
aa:
	w = at
	q = as
	goto q
X:
	as = p<<8 | 14
	goto Y
Z:
	at = 6
	goto aa
r:
	m.StepsLeft = b - 1
	bK = Fn5995(m, d, q, w)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		h = d
		i = w
		j = q
		k = 2
		goto a
	}
	N = bK
	goto s
t:
	m.StepsLeft = b - 1
	bN = Fn9951(m, 25230961, 14)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		h = d
		i = N
		j = q
		k = 3
		goto a
	}
	f = bN
	goto u
v:
	bQ = base.B2i32(f&1 == 0)
	if f&1 == 0 {
		goto ab
	}
	au = f<<8 | 14
ac:
	x = au
	O = bQ
	goto w
ab:
	m.StepsLeft = b - 1
	bR = Fn9959(m, f)
	a = m.M
	b = m.StepsLeft
	au = bR
	goto ac
x:
	P = 0
	bT = m.G1
	if bT == 2 {
		goto ad
	}
	y = 25182811
	av = P
	aw = P
ae:
	b1 = m.G1
	if b1 == 2 {
		goto af
	}
	R = P
ag:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
	z = y
	g = av
	T = aw
ai:
	cc = m.G1
	ax = 0
	if base.B2i32(cc == ax)|base.B2i32(R == ax) != 0 {
		goto aj
	}
	U = z
ak:
	cf = m.G1
	if cf == 0 {
		goto al
	}
	A = U
	V = T
am:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(R == 1) != 0 {
		goto an
	}
	az = A
ao:
	cj = m.G1
	if cj == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ct = m.G1
	if ct == 1 {
		h = d
		i = x
		j = O
		k = 4
		goto a
	}
	X = aD
	goto y
ad:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	y = bY
	av = b0
	aw = bZ
	goto ae
e:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aC
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aA
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aB
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	aD = 0
	goto d
af:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	R = b7
	goto ag
ah:
	b9 = m.G0
	c = b9 - 32
	m.G0 = c
	m.StepsLeft = b - 1
	S = Fn12681(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	ca = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ca
	cb = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(cb)
	z = c + 4
	g = c
	T = S
	goto ai
aj:
	m.StepsLeft = b - 1
	cd = Fn9482(m, z)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aA = z
		aB = T
		aC = 0
		goto e
	}
	U = cd
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = U
	A = g + 4
	V = g + 30
	goto am
an:
	m.StepsLeft = b - 1
	ch = Fn9456(m, 28507696, A, V)
	a = m.M
	b = m.StepsLeft
	ay = 1
	ci = m.G1
	if ci == ay {
		aA = A
		aB = V
		aC = ay
		goto e
	}
	az = ch
	goto ao
ap:
	m.G0 = g + 32
	aD = az
	goto d
z:
	m.StepsLeft = b - 1
	cv = Fn5995(m, d, x, X)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = d
		i = x
		j = X
		k = 5
		goto a
	}
	goto A
B:
	m.G0 = K + 16
	m.StepsLeft = b
	return d
}
func Fn5921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Y, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, aj, j, c int32
	var O, P, k, v, l, ak, al, am, an, ao, ap, aq, p, ar, Q, w int32
	var e, as, R, S, at, x, f, au, av, q, aw, T, ax, ay, n, az int32
	var aA, aB, y, z, aC, U, aD, aE, A, r, s, t, aF, V, o, K int32
	var aG, W, aH, u, g, aI, aJ, B, aK, aL, aM, X, aN, aO, aP, L int32
	var N, aQ, aR, aS, aT, C, D, E, F, G, H, I, J, aU, aV, aW int32
	var aX, aY, aZ, h, a0, a1, a2 int32
	i = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	j = l0
	c = l1
	O = i
	P = i
	k = i
	v = i
	l = i
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	p = i
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	w = O
	e = P
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	x = w
	f = v
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	q = x
m:
	aw = m.G1
	T = 0
	if base.B2i32(aw == T)|base.B2i32(p == T) != 0 {
		goto n
	}
o:
	ay = m.G1
	if ay == 0 {
		A = q
		r = k
		s = f
		t = l
		goto b
	}
	n = q
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	y = k
	z = l
r:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
v:
	A = n
	r = y
	s = f
	t = z
b:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	o = j
	K = e
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
	u = A
	g = K
z:
	aI = m.G1
	if aI == 0 {
		goto A
	}
	B = c
B:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	X = B
F:
	aN = m.G1
	if aN == 0 {
		goto G
	}
	L = X
	N = s
H:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
J:
	aS = m.G1
	if aS == 0 {
		goto K
	}
c:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 28
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	j = ad
	c = ae
	O = af
	P = ag
	k = aj
	v = ah
	l = ai
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = J
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = G
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 28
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
	p = aq
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(j+8)))
	w = base.B2i32(Q == 0)
	e = Q
	goto i
j:
	if w != 0 {
		A = w
		r = k
		s = v
		t = l
		goto b
	}
	R = e & 3
	if R != 0 {
		A = R
		r = k
		s = v
		t = l
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	x = at
	f = S
	goto k
l:
	if x != 0 {
		n = x
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	q = av
	goto m
n:
	m.StepsLeft = b - 1
	Fn5671(m, q, e)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		C = j
		D = c
		E = q
		F = e
		G = k
		H = f
		I = l
		J = 0
		goto a
	}
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	y = aB
	z = aA
	goto r
s:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, e, y)
	a = m.M
	b = m.StepsLeft
	U = 1
	aD = m.G1
	if aD == U {
		C = j
		D = c
		E = n
		F = e
		G = y
		H = f
		I = z
		J = U
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	goto v
w:
	V = *(*int32)(unsafe.Add(a, uint32(j+12)))
	o = V
	K = base.B2i32(V == 0)
	goto x
y:
	if K != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	u = W
	g = aH
	goto z
A:
	if g != 0 {
		X = c
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aJ
	goto B
C:
	m.StepsLeft = b - 1
	Fn5671(m, B, o)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		C = o
		D = B
		E = u
		F = g
		G = r
		H = s
		I = t
		J = 2
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	L = aP
	N = aO
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, o, L)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		C = o
		D = L
		E = u
		F = g
		G = r
		H = N
		I = t
		J = 3
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	goto c
L:
	m.StepsLeft = b
	return 0
}
func Fn5998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, K, L, N, O, P, g, Q, R, S, T, U, V, W, X, l int32
	var n, b, e, D, E, F, G, Y, Z, aa, ab, ac, ad, ae, p, af int32
	var ag, ah, ai, aj, d, t, z, A, ak, H, al, am, i, an, ao, ap int32
	var B, u, aq, I, ar, J, as, at, au, av, f, aw, q, C, ax, ay int32
	var r, s, az, j, k, aA, aB, aC, v, w, x, y, aD, aE, aF, aG int32
	var aH, aI, h, aJ, aK, aL int32
	o = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	l = l0
	n = l1
	b = l2
	e = l3
	D = o
	E = o
	F = o
	G = o
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	p = o
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	d = D
	t = E
	z = F
	A = G
j:
	ak = m.G1
	H = 0
	if base.B2i32(ak == H)|base.B2i32(p == H) != 0 {
		goto k
	}
	i = t
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	u = e
n:
	aq = m.G1
	if u != 0 {
		goto o
	}
	I = 1
p:
	if I != 0 {
		goto q
	}
r:
	at = m.G1
	if at == 0 {
		goto s
	}
	f = u
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	C = b
v:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	r = C
	s = f
b:
	az = m.G1
	if az == 0 {
		goto y
	}
	j = r
	k = s
a:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(p == 3) != 0 {
		goto z
	}
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 32
	P = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = *(*int32)(unsafe.Add(a, uint32(g)+20))
	V = *(*int32)(unsafe.Add(a, uint32(g)+24))
	W = *(*int32)(unsafe.Add(a, uint32(g)+28))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = Q
	n = X
	b = R
	e = S
	D = T
	E = U
	F = V
	G = W
	goto f
c:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = y
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = A
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 32
	m.StepsLeft = c
	return 0
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	p = ae
	goto h
i:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = aj
	t = ai
	z = ag
	A = ah
	goto j
k:
	m.StepsLeft = c - 1
	al = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, n, b, e)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		v = b
		w = e
		x = t
		y = 0
		goto c
	}
	i = al
	goto l
m:
	switch i {
	case 0:
	default:
		r = b
		s = e
		goto b
	case 2:
		f = e
		goto t
	}
	if e == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if A != ao {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if z == ap {
		r = b
		s = e
		goto b
	}
d:
	if d == 0 {
		j = b
		k = e
		goto a
	}
	if d&3 != 0 {
		j = b
		k = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&2048 != 0 {
		j = b
		k = B
		goto a
	}
	u = base.B2i32(B&16415 != 16389)
	goto n
o:
	I = aq
	goto p
q:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
D:
	goto r
C:
	m.StepsLeft = c - 1
	Fn9522(m, d)
	a = m.M
	c = m.StepsLeft
	J = 1
	as = m.G1
	if as == J {
		v = b
		w = u
		x = i
		y = J
		goto c
	}
	goto D
s:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = au
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = av
	m.StepsLeft = c
	return i
u:
	if f == 0 {
		r = b
		s = f
		goto b
	}
	if d == 0 {
		j = b
		k = f
		goto a
	}
	if d&3 != 0 {
		j = b
		k = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q&2048 != 0 {
		j = q
		k = f
		goto a
	}
	if q&16415 != 16389 {
		r = q
		s = f
		goto b
	}
	C = q
	goto v
w:
	m.StepsLeft = c - 1
	Fn9522(m, d)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		v = C
		w = f
		x = i
		y = 2
		goto c
	}
	goto x
y:
	m.StepsLeft = c
	return i
z:
	m.StepsLeft = c - 1
	Fn5185(m, d)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = j
		w = k
		x = i
		y = 3
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6122(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bC, bD, bE, bF, bG, v, bH, bI, bJ, bK, ay, Y, o, p, bL int32
	var bM, bN, bO, bP, bQ, bR, c, bS, bT, w, i, x, bU, az, Z, bV int32
	var bW, bX, bY, bZ, aA, b0, b1, y, aB, b2, b3, b4, b5, b6, b7, b8 int32
	var aC, b9, aD, j, aE, ca, cb, cc, aF, cd, ce, aa, cf, aG, cg, ch int32
	var ci, cj, ck, cl, cm, aH, cn, co, cp, aI, cq, aJ, cr, cs, z, ct int32
	var cu, aK, cv, n, cw, ab, cx, cy, cz, cA, cB, aL, cC, cD, ac, aM int32
	var cE, ad, cF, cG, cH, cI, cJ, cK, cL, cM, aN, cN, cO, ae, cP, aO int32
	var cQ, cR, af, cS, cT, cU, cV, cW, cX, aP, cY, cZ, c0, aQ, c1, k int32
	var c2, c3, A, c4, B, c5, q, c6, c7, c8, c9, da, C, db, dc, dd int32
	var de, D, aR, aS, aT, df, dg, dh, di, dj, dk, dl, aU, dm, dn, ag int32
	var aV, aW, aX, aY, aZ, do, E, dp, a0, F, a1, G, dq, a2, dr, a3 int32
	var a4, a5, a6, a7, ds, ah, ai, dt, a8, aj, du, dv, dw, dx, dy, dz int32
	var dA, dB, H, dC, dD, dE, dF, I, dG, r, dH, dI, dJ, dK, dL, dM int32
	var dN, l, dO, dP, dQ, dR, dS, dT, dU, dV, a9, dW, dX, ba, ak, dY int32
	var al, bb, am, an, dZ, bc, d0, bd, s, d1, d2, d3, d4, d5, be, d6 int32
	var d7, d8, d9, ea, ao, eb, t, ec, ed, J, ee, ef, eg, eh, ei, K int32
	var ej, ek, el, em, L, ap, aq, ar, en, eo, ep, eq, er, es, et, as int32
	var eu, ev, N, ew, bf, bg, ex, ey, u, ez, eA, eB, eC, at, au, av int32
	var eD, eE, bh, eF, bi, eG, bj, bk, bl, bm, bn, eH, eI, eJ, eK, eL int32
	var eM, O, eN, eO, eP, bo, eQ, bp, P, eR, eS, d, eT, bq, eU, eV int32
	var aw, eW, br, eX, Q, eY, eZ, e0, R, e1, ax, e2, e3, S, e4, bs int32
	var e5, e6, e7, e8, e9, bt, fa, fb, T, bu, fc, fd, fe, ff, fg, fh int32
	var fi, bv, fj, fk, U, V, fl, bw, fm, fn, bx, fo, fp, fq, fr, fs int32
	var ft, fu, by, fv, fw, fx, bz, fy, bA, bB, fz, e, f, g, h, fA int32
	var fB, fC, fD, fE, fF, W, fG, fH, fI int32
	X = 0
	bC = m.G1
	if bC == 2 {
		goto p
	}
	ay = l0
	Y = l1
	o = X
	p = X
q:
	bL = m.G1
	if bL == 2 {
		goto r
	}
	c = X
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	i = ay
	x = Y
u:
	bU = m.G1
	az = 0
	if base.B2i32(bU == az)|base.B2i32(c == az) != 0 {
		goto v
	}
	aJ = x
w:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	z = aJ
y:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(c == 1) != 0 {
		goto z
	}
	n = z
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(c == 2) != 0 {
		goto B
	}
	k = p
C:
	c2 = m.G1
	if c2 == 0 {
		goto D
	}
	A = o
E:
	c4 = m.G1
	if c4 == 0 {
		goto F
	}
	B = A
G:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(c == 3) != 0 {
		goto H
	}
I:
	I = B
J:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(c == 4) != 0 {
		goto K
	}
	t = n
L:
	ec = m.G1
	if ec|t != 0 {
		goto M
	}
	P = 2
N:
	eR = m.G1
	if eR == 0 {
		goto O
	}
	Q = t
P:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(c == 6) != 0 {
		goto Q
	}
	R = k
R:
	e1 = m.G1
	if e1 != 0 {
		goto S
	}
	ax = base.B2i32(R == 2)
T:
	e2 = m.G1
	if e2 == 0 {
		goto U
	}
	S = Q
V:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(c == 7) != 0 {
		goto W
	}
	bA = S
X:
	bB = bA
Y:
	fz = m.G1
	if fz == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = bH
	Y = bK
	o = bI
	p = bJ
	goto q
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = h
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = g
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	m.StepsLeft = b
	return 0
r:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	c = bR
	goto s
t:
	bT = m.G0
	w = bT - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Y
	i = w
	x = w + 8
	goto u
v:
	Z = 0
	bV = m.G1
	if bV == 2 {
		goto aa
	}
	y = x
	aB = Z
ab:
	b2 = m.G1
	if b2 == 2 {
		goto ac
	}
	aC = Z
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
	j = aB
	aE = Z
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
ah:
	cc = m.G1
	aF = 0
	if base.B2i32(cc == aF)|base.B2i32(aC == aF) != 0 {
		goto ai
	}
	aa = j
aj:
	cf = m.G1
	if cf == 0 {
		goto ak
	}
al:
	aG = aa
am:
	cg = m.G1
	if cg == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G1
	if cq == 1 {
		e = x
		f = o
		g = p
		h = 0
		goto a
	}
	aJ = aI
	goto w
aa:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	y = b0
	aB = b1
	goto ab
ao:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = y
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = j
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	aI = 0
	goto d
ac:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aC = b8
	goto ad
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	j = aD
	aE = base.B2i32(aD == 0)
	goto af
ag:
	if aE != 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if cb&31 == 5 {
		aG = j
		goto am
	}
e:
	goto ah
ai:
	m.StepsLeft = b - 1
	cd = Fn7627(m, j, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ao
	}
	aa = cd
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	goto al
an:
	aI = aG
	goto d
x:
	cs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = cs
	goto y
z:
	m.StepsLeft = b - 1
	cu = Fn6156(m, z, 25268630)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cv = m.G1
	if cv == aK {
		e = z
		f = o
		g = p
		h = aK
		goto a
	}
	n = cu
	goto A
B:
	ab = 0
	cx = m.G1
	if cx == 2 {
		goto ap
	}
	ac = ab
	aM = ab
aq:
	cE = m.G1
	if cE != 0 {
		goto ar
	}
	ad = 0
as:
	cF = m.G1
	cG = m.G1
	if cG == 2 {
		goto at
	}
	aN = ab
au:
	if base.B2i32(cF == 0)|base.B2i32(aN == 0) != 0 {
		goto av
	}
	ae = ac
aw:
	cP = m.G1
	if cP == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c1 = m.G1
	if c1 == 1 {
		e = n
		f = o
		g = p
		h = 2
		goto a
	}
	k = aQ
	goto C
ap:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aL)))
	cD = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ac = cD
	aM = cC
	goto aq
ay:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ad
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ac
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	aQ = 0
	goto f
ar:
	ad = aM
	goto as
at:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aN = cM
	goto au
av:
	m.StepsLeft = b - 1
	cN = Fn4620(m)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto ay
	}
	ae = cN
	goto aw
ax:
	if ae < 0 {
		af = ad
		goto g
	}
	aO = ae & 16777215
	cQ = *(*int32)(unsafe.Add(a, _consts[15]))
	if cQ <= aO {
		af = 0
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aO<<4)+uint32(_consts[16])))
	af = cR
g:
	aQ = af
	goto f
D:
	c3 = *(*int32)(unsafe.Add(a, _consts[23]))
	A = c3
	goto E
F:
	if A != 0 {
		I = A
		goto J
	}
	B = i + 12
	goto G
H:
	q = 0
	c6 = m.G1
	if c6 == 2 {
		goto az
	}
	D = B
	aR = q
	aS = q
	aT = q
aA:
	df = m.G1
	if df == 2 {
		goto aB
	}
	aU = q
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
	a0 = q
	F = aR
	a1 = aS
	G = aT
aE:
	dq = m.G1
	if dq == 0 {
		goto aF
	}
	ai = a1
aG:
	dt = m.G1
	a8 = 0
	if base.B2i32(dt == a8)|base.B2i32(aU == a8) != 0 {
		goto aH
	}
h:
	dv = m.G1
	if dv == 0 {
		goto aI
	}
i:
	dF = m.G1
	if dF == 1 {
		e = n
		f = B
		g = k
		h = 3
		goto a
	}
	goto I
az:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(C)))
	dc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	de = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = db
	aR = de
	aS = dc
	aT = dd
	goto aA
aJ:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aj
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	goto i
aB:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aU = dl
	goto aC
aD:
	dn = m.G0
	ag = dn - 16
	m.G0 = ag
	aV = *(*int32)(unsafe.Add(a, _consts[22]))
	aW = *(*int32)(unsafe.Add(a, _consts[23]))
	if aW != 0 {
		E = aW
		goto j
	}
	m.StepsLeft = b - 1
	aX = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	if aZ == aY {
		E = aY
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	E = do
j:
	dp = *(*int32)(unsafe.Add(a, uint32(aV+44)))
	a0 = base.B2i32(E != dp)
	F = ag
	a1 = E
	G = aV
	goto aE
aF:
	if a0 == 0 {
		goto aK
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[23]))
	if a4 != 0 {
		ah = a4
		goto k
	}
	m.StepsLeft = b - 1
	a5 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a5
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	if a7 == a6 {
		ah = a6
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	ah = ds
k:
	ai = ah
	goto aG
aK:
	a2 = G + 48
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = dr + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	goto h
aH:
	aj = 0
	m.StepsLeft = b - 1
	Fn11442(m, ai, G, aj, aj, D)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aJ
	}
	goto h
aI:
	m.G0 = F + 16
	goto i
K:
	r = 0
	dH = m.G1
	if dH == 2 {
		goto aL
	}
	l = n
aM:
	dO = m.G1
	dP = m.G1
	if dP == 2 {
		goto aN
	}
	a9 = r
aO:
	if base.B2i32(dO == 0)|base.B2i32(a9 == 0) != 0 {
		goto aP
	}
aQ:
	dX = m.G1
	if dX == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eb = m.G1
	if eb == 1 {
		e = n
		f = I
		g = k
		h = 4
		goto a
	}
	t = ao
	goto L
aL:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	l = dN
	goto aM
aS:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + be
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = l
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + be
	ao = 0
	goto c
aN:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	a9 = dV
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn12510(m)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto aS
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	ba = Fn12673(m, l, 61)
	a = m.M
	b = m.StepsLeft
	if l == ba {
		goto aT
	}
	ak = ba - l
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ak+l))))
	if dY != 0 {
		s = r
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[73]))
	if al == 0 {
		s = r
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	if bb == 0 {
		s = r
		goto b
	}
	am = bb
	an = al + 4
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dZ = Fn12683(m, l, am, ak)
	a = m.M
	b = m.StepsLeft
	if dZ == 0 {
		goto aV
	}
aW:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if bd != 0 {
		am = bd
		an = an + 4
		goto aU
	}
	s = r
b:
	ao = s
	goto c
aT:
	ao = 0
	goto c
aX:
	s = bc + 1
	goto b
aV:
	bc = am + ak
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if d0 == 61 {
		goto aX
	}
	goto aW
M:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(c == 5) != 0 {
		goto aY
	}
	bp = I
aZ:
	P = bp
	goto N
aY:
	J = 0
	ee = m.G1
	if ee == 2 {
		goto a0
	}
	L = t
	ap = J
	aq = J
	ar = J
a1:
	en = m.G1
	if en == 2 {
		goto a2
	}
	as = J
a3:
	eu = m.G1
	if eu == 0 {
		goto a4
	}
	N = L
a5:
	ew = m.G1
	bf = 0
	if base.B2i32(ew == bf)|base.B2i32(as == bf) != 0 {
		goto a6
	}
a7:
	ey = m.G1
	if ey == 0 {
		goto a8
	}
	u = N
a9:
	ez = m.G1
	if ez == 0 {
		goto ba
	}
	at = ap
	au = aq
	av = ar
bb:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(as == 1) != 0 {
		goto bc
	}
	bi = u
bd:
	eG = m.G1
	if eG == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eQ = m.G1
	if eQ == 1 {
		e = t
		f = I
		g = k
		h = 5
		goto a
	}
	bp = bo
	goto aZ
a0:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	ek = *(*int32)(unsafe.Add(a, uint32(K)+4))
	el = *(*int32)(unsafe.Add(a, uint32(K)+8))
	em = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = ej
	ap = em
	aq = ek
	ar = el
	goto a1
m:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bn
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bk
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bo = 0
	goto l
a2:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	as = et
	goto a3
a4:
	if L != 0 {
		u = L
		goto a9
	}
	ev = *(*int32)(unsafe.Add(a, _consts[10]))
	N = ev
	goto a5
a6:
	bg = 0
	m.StepsLeft = b - 1
	Fn5041(m, N, 25235084, bg)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bj = N
		bk = ap
		bl = aq
		bm = ar
		bn = bg
		goto m
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	eA = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	eB = Fn12681(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eC = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	at = eB
	au = eC
	av = eA
	goto bb
bc:
	m.StepsLeft = b - 1
	eE = Fn9478(m, av, u, at, au)
	a = m.M
	b = m.StepsLeft
	bh = 1
	eF = m.G1
	if eF == bh {
		bj = u
		bk = at
		bl = au
		bm = av
		bn = bh
		goto m
	}
	bi = eE
	goto bd
be:
	bo = bi
	goto l
O:
	eS = *(*int32)(unsafe.Add(a, _consts[23]))
	if eS == 0 {
		goto bf
	}
bg:
	Q = 2
	goto P
bf:
	d = *(*int32)(unsafe.Add(a, _consts[22]))
	eT = *(*int32)(unsafe.Add(a, uint32(d+184)))
	bq = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if eT != bq {
		goto n
	}
	eU = *(*int32)(unsafe.Add(a, uint32(d+188)))
	eV = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if eU != eV {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10057(m, d, bq)
	a = m.M
	b = m.StepsLeft
n:
	aw = d + 48
	eW = *(*int32)(unsafe.Add(a, uint32(aw)))
	br = eW - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = br
	*(*int32)(unsafe.Add(a, uint32(i+12))) = br
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eX == 0 {
		goto bh
	}
bi:
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto bi
Q:
	m.StepsLeft = b - 1
	eZ = Fn6030(m, P, k)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		e = Q
		f = P
		g = k
		h = 6
		goto a
	}
	R = eZ
	goto R
S:
	ax = P
	goto T
U:
	if ax != 0 {
		bB = Q
		goto Y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = e3
	goto V
W:
	bs = 0
	e5 = m.G1
	if e5 == 2 {
		goto bj
	}
	T = R
	bu = bs
bk:
	fc = m.G1
	if fc == 2 {
		goto bl
	}
	bv = bs
bm:
	fj = m.G1
	if fj == 0 {
		goto bn
	}
	V = bu
bo:
	fl = m.G1
	bw = 0
	if base.B2i32(fl == bw)|base.B2i32(bv == bw) != 0 {
		goto bp
	}
	bx = T
bq:
	fo = m.G1
	if fo == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fy = m.G1
	if fy == 1 {
		e = S
		f = ax
		g = R
		h = 7
		goto a
	}
	bA = bz
	goto X
bj:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 8
	e9 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(bt)))
	fb = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	T = fa
	bu = fb
	goto bk
bs:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = 0
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(by))) = T
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = V
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 8
	bz = 0
	goto o
bl:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bv = fi
	goto bm
bn:
	fk = m.G0
	U = fk - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = S
	V = U
	goto bo
bp:
	m.StepsLeft = b - 1
	fm = Fn3971(m, 2, V)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto bs
	}
	bx = fm
	goto bq
br:
	m.G0 = V + 16
	bz = bx
	goto o
Z:
	m.G0 = i + 16
	m.StepsLeft = b
	return bB
}
func Fn6318(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bW, bX, bY, bZ, b0, A, b1, b2, b3, b4, c, av, aw, ax, b5 int32
	var b6, b7, b8, b9, ca, cb, u, cc, ay, az, B, C, D, cd, aA, ce int32
	var aB, h, cf, cg, ch, ci, cj, i, ck, cl, cm, cn, co, cp, d, aC int32
	var U, aD, aE, aF, cq, cr, cs, ct, cu, cv, cw, aG, cx, cy, cz, aH int32
	var aI, aJ, cA, V, aK, W, cB, aL, aM, E, v, X, aN, cC, cD, cE int32
	var Y, cF, aO, cG, cH, cI, aP, aQ, cJ, Z, aR, cK, cL, cM, aS, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, j, cV, cW, cX, cY, cZ, c0, aT, aU int32
	var F, G, H, c1, aV, c2, k, c3, c4, c5, c6, c7, l, c8, c9, da int32
	var db, dc, dd, e, aW, aa, aX, aY, aZ, de, df, dg, dh, di, dj, dk int32
	var a0, dl, dm, dn, a1, a2, a3, do, ab, a4, ac, dp, a5, a6, I, w int32
	var ad, a7, dq, dr, ds, ae, dt, a8, du, dv, dw, a9, ba, dx, af, bb int32
	var dy, dz, dA, bc, dB, dC, dD, dE, dF, dG, dH, dI, n, dJ, dK, dL int32
	var bd, dM, dN, dO, be, dP, dQ, bf, bg, J, K, L, dR, bh, dS, o int32
	var dT, dU, dV, dW, dX, p, dY, dZ, d0, d1, d2, d3, f, bi, ag, bj int32
	var bk, bl, d4, d5, d6, d7, d8, d9, ea, bm, eb, ec, ed, bn, bo, bp int32
	var ee, ah, bq, ai, ef, br, bs, N, x, aj, bt, eg, eh, ei, ak, ej int32
	var bu, ek, el, em, bv, bw, en, al, bx, eo, ep, eq, by, er, es, et int32
	var eu, ev, ew, ex, ey, q, ez, eA, eB, eC, eD, eE, bz, bA, eF, bB int32
	var bC, bD, am, an, ao, eG, bE, eH, r, eI, eJ, eK, eL, eM, s, eN int32
	var eO, eP, eQ, eR, eS, g, bF, ap, bG, bH, bI, eT, eU, eV, eW, eX int32
	var eY, eZ, bJ, e0, e1, e2, bK, bL, bM, e3, aq, bN, ar, e4, bO, bP int32
	var O, y, as, bQ, e5, e6, e7, at, e8, bR, e9, fa, fb, bS, bT, fc int32
	var au, bU, fd, fe, ff, bV, fg, fh, fi, fj, fk, fl, fm, fn, t, fo int32
	var fp, fq, fr, fs, ft, P, Q, R, S, fu, fv, fw, fx, fy, fz, T int32
	var fA, fB, fC int32
	z = 0
	bW = m.G1
	if bW == 2 {
		goto j
	}
	c = l0
	av = z
	aw = z
	ax = z
k:
	b5 = m.G1
	if b5 == 2 {
		goto l
	}
	u = z
m:
	cc = m.G1
	if cc == 0 {
		goto n
	}
	B = av
	C = aw
	D = ax
o:
	cd = m.G1
	aA = 0
	if B&base.B2i32(cd == aA) == aA {
		goto p
	}
q:
	c0 = m.G1
	if c0 == 0 {
		goto r
	}
	F = B
	G = C
	H = D
s:
	c1 = m.G1
	aV = 0
	if F&base.B2i32(c1 == aV) == aV {
		goto t
	}
u:
	dO = m.G1
	if dO == 0 {
		goto v
	}
	J = F
	K = G
	L = H
w:
	dR = m.G1
	bh = 0
	if J&base.B2i32(dR == bh) == bh {
		goto x
	}
y:
	eE = m.G1
	if eE == 0 {
		goto z
	}
	am = J
	an = K
	ao = L
A:
	eG = m.G1
	bE = 0
	if am&base.B2i32(eG == bE) == bE {
		goto B
	}
C:
	ft = m.G1
	if ft == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
j:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c = b1
	av = b4
	aw = b2
	ax = b3
	goto k
a:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = S
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = P
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	m.StepsLeft = b
	return
l:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	u = cb
	goto m
n:
	ay = c + 84
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	B = base.B2i32(az == 0)
	C = ay
	D = az
	goto o
p:
	ce = m.G1
	aB = 0
	if base.B2i32(ce == aB)|base.B2i32(u == aB) != 0 {
		goto F
	}
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
I:
	goto q
F:
	h = 0
	cf = m.G1
	if cf == 2 {
		goto J
	}
	d = D
	aC = h
	U = h
	aD = h
	aE = h
	aF = h
K:
	cq = m.G1
	if cq == 2 {
		goto L
	}
	aG = h
M:
	cx = m.G1
	if cx == 0 {
		goto N
	}
	V = aC
	aK = U
	W = aF
O:
	cB = m.G1
	if cB == 0 {
		goto P
	}
	aL = V
	aM = aK
	E = aE
Q:
	v = aL
	X = aM
	aN = aD
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto S
	}
	Y = aN
T:
	cF = m.G1
	aO = 0
	if base.B2i32(cF == aO)|base.B2i32(aG == aO) != 0 {
		goto U
	}
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
b:
	cL = m.G1
	if cL == 0 {
		goto X
	}
c:
	cY = m.G1
	if cY == 1 {
		P = B
		Q = C
		R = D
		S = 0
		goto a
	}
	goto G
J:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 24
	cj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	co = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = ck
	aC = cp
	U = cl
	aD = cm
	aE = cn
	aF = co
	goto K
Y:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	goto c
L:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aG = cw
	goto M
N:
	cy = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if cy != 0 {
		goto Z
	}
	aI = U
aa:
	aJ = d + 60
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	V = base.B2i32(cA <= 0)
	aK = aI
	W = aJ
	goto O
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5805(m, cz, aH)
	a = m.M
	b = m.StepsLeft
	aI = aH
	goto aa
P:
	if V != 0 {
		goto b
	}
	aL = 16
	aM = 0
	E = d + 48
	goto Q
S:
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+v-16)))
	Y = cE
	goto T
U:
	m.StepsLeft = b - 1
	Fn10463(m, Y)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto Y
	}
	goto V
W:
	cI = *(*int32)(unsafe.Add(a, uint32(E)))
	aP = cI + v
	aQ = *(*int32)(unsafe.Add(a, uint32(aP-12)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.StepsLeft = b - 1
	Fn5805(m, aQ, cJ-aQ)
	a = m.M
	b = m.StepsLeft
	Z = X + 1
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	cK = base.B2i32(Z < aR)
	if Z < aR {
		v = v + 24
		X = Z
		aN = cK
		goto R
	}
	goto b
X:
	cM = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn5805(m, aS, cM-aS)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(d+48)))
	cO = *(*int32)(unsafe.Add(a, uint32(d+56)))
	m.StepsLeft = b - 1
	Fn5805(m, cN, cO*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5805(m, d, 108)
	a = m.M
	b = m.StepsLeft
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	goto I
r:
	aT = c + 104
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	F = base.B2i32(aU == 0)
	G = aT
	H = aU
	goto s
t:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(u == 1) != 0 {
		goto ab
	}
ac:
	dN = m.G1
	if dN == 0 {
		goto ad
	}
ae:
	goto u
ab:
	k = 0
	c3 = m.G1
	if c3 == 2 {
		goto af
	}
	e = H
	aW = k
	aa = k
	aX = k
	aY = k
	aZ = k
ag:
	de = m.G1
	if de == 2 {
		goto ah
	}
	a0 = k
ai:
	dl = m.G1
	if dl == 0 {
		goto aj
	}
	ab = aW
	a4 = aa
	ac = aZ
ak:
	dp = m.G1
	if dp == 0 {
		goto al
	}
	a5 = ab
	a6 = a4
	I = aY
am:
	w = a5
	ad = a6
	a7 = aX
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = m.G1
	if dq == 0 {
		goto ao
	}
	ae = a7
ap:
	dt = m.G1
	a8 = 0
	if base.B2i32(dt == a8)|base.B2i32(a0 == a8) != 0 {
		goto aq
	}
ar:
	dv = m.G1
	if dv == 0 {
		goto as
	}
d:
	dz = m.G1
	if dz == 0 {
		goto at
	}
e:
	bd = 1
	dM = m.G1
	if dM == bd {
		P = F
		Q = G
		R = H
		S = bd
		goto a
	}
	goto ac
af:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 24
	c7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	da = *(*int32)(unsafe.Add(a, uint32(l)+12))
	db = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = c8
	aW = dd
	aa = c9
	aX = da
	aY = db
	aZ = dc
	goto ag
au:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ac
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 24
	goto e
ah:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a0 = dk
	goto ai
aj:
	dm = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if dm != 0 {
		goto av
	}
	a2 = aa
aw:
	a3 = e + 60
	do = *(*int32)(unsafe.Add(a, uint32(a3)))
	ab = base.B2i32(do <= 0)
	a4 = a2
	ac = a3
	goto ak
av:
	dn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn5805(m, dn, a1)
	a = m.M
	b = m.StepsLeft
	a2 = a1
	goto aw
al:
	if ab != 0 {
		goto d
	}
	a5 = 16
	a6 = 0
	I = e + 48
	goto am
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+w-16)))
	ae = ds
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn10463(m, ae)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto au
	}
	goto ar
as:
	dw = *(*int32)(unsafe.Add(a, uint32(I)))
	a9 = dw + w
	ba = *(*int32)(unsafe.Add(a, uint32(a9-12)))
	dx = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	Fn5805(m, ba, dx-ba)
	a = m.M
	b = m.StepsLeft
	af = ad + 1
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	dy = base.B2i32(af < bb)
	if af < bb {
		w = w + 24
		ad = af
		a7 = dy
		goto an
	}
	goto d
at:
	dA = *(*int32)(unsafe.Add(a, uint32(e+44)))
	bc = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn5805(m, bc, dA-bc)
	a = m.M
	b = m.StepsLeft
	dB = *(*int32)(unsafe.Add(a, uint32(e+48)))
	dC = *(*int32)(unsafe.Add(a, uint32(e+56)))
	m.StepsLeft = b - 1
	Fn5805(m, dB, dC*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5805(m, e, 108)
	a = m.M
	b = m.StepsLeft
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto ae
v:
	be = c + 12
	dP = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = dP&-4101 | 4
	dQ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c+80))) = 2
	*(*int64)(unsafe.Add(a, uint32(c+72))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+68))) = dQ
	bf = c + 84
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	J = base.B2i32(bg == 0)
	K = bf
	L = bg
	goto w
x:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(u == 2) != 0 {
		goto ax
	}
ay:
	eD = m.G1
	if eD == 0 {
		goto az
	}
aA:
	goto y
ax:
	o = 0
	dT = m.G1
	if dT == 2 {
		goto aB
	}
	f = L
	bi = o
	ag = o
	bj = o
	bk = o
	bl = o
aC:
	d4 = m.G1
	if d4 == 2 {
		goto aD
	}
	bm = o
aE:
	eb = m.G1
	if eb == 0 {
		goto aF
	}
	ah = bi
	bq = ag
	ai = bl
aG:
	ef = m.G1
	if ef == 0 {
		goto aH
	}
	br = ah
	bs = bq
	N = bk
aI:
	x = br
	aj = bs
	bt = bj
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = m.G1
	if eg == 0 {
		goto aK
	}
	ak = bt
aL:
	ej = m.G1
	bu = 0
	if base.B2i32(ej == bu)|base.B2i32(bm == bu) != 0 {
		goto aM
	}
aN:
	el = m.G1
	if el == 0 {
		goto aO
	}
f:
	ep = m.G1
	if ep == 0 {
		goto aP
	}
g:
	eC = m.G1
	if eC == 1 {
		P = J
		Q = K
		R = L
		S = 2
		goto a
	}
	goto ay
aB:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 24
	dX = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = dY
	bi = d3
	ag = dZ
	bj = d0
	bk = d1
	bl = d2
	goto aC
aQ:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ai
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 24
	goto g
aD:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bm = ea
	goto aE
aF:
	ec = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if ec != 0 {
		goto aR
	}
	bo = ag
aS:
	bp = f + 60
	ee = *(*int32)(unsafe.Add(a, uint32(bp)))
	ah = base.B2i32(ee <= 0)
	bq = bo
	ai = bp
	goto aG
aR:
	ed = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bn = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn5805(m, ed, bn)
	a = m.M
	b = m.StepsLeft
	bo = bn
	goto aS
aH:
	if ah != 0 {
		goto f
	}
	br = 16
	bs = 0
	N = f + 48
	goto aI
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(N)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh+x-16)))
	ak = ei
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10463(m, ak)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aQ
	}
	goto aN
aO:
	em = *(*int32)(unsafe.Add(a, uint32(N)))
	bv = em + x
	bw = *(*int32)(unsafe.Add(a, uint32(bv-12)))
	en = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.StepsLeft = b - 1
	Fn5805(m, bw, en-bw)
	a = m.M
	b = m.StepsLeft
	al = aj + 1
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	eo = base.B2i32(al < bx)
	if al < bx {
		x = x + 24
		aj = al
		bt = eo
		goto aJ
	}
	goto f
aP:
	eq = *(*int32)(unsafe.Add(a, uint32(f+44)))
	by = *(*int32)(unsafe.Add(a, uint32(f+32)))
	m.StepsLeft = b - 1
	Fn5805(m, by, eq-by)
	a = m.M
	b = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(f+48)))
	es = *(*int32)(unsafe.Add(a, uint32(f+56)))
	m.StepsLeft = b - 1
	Fn5805(m, er, es*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5805(m, f, 108)
	a = m.M
	b = m.StepsLeft
	goto g
az:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto aA
z:
	bz = c + 88
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA != 0 {
		goto aT
	}
aU:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = bB
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	bC = c + 104
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	am = base.B2i32(bD == bB)
	an = bC
	ao = bD
	goto A
aT:
	eF = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn5805(m, bA, eF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	goto aU
B:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(u == 3) != 0 {
		goto aV
	}
aW:
	fs = m.G1
	if fs == 0 {
		goto aX
	}
aY:
	goto C
aV:
	r = 0
	eI = m.G1
	if eI == 2 {
		goto aZ
	}
	g = ao
	bF = r
	ap = r
	bG = r
	bH = r
	bI = r
a0:
	eT = m.G1
	if eT == 2 {
		goto a1
	}
	bJ = r
a2:
	e0 = m.G1
	if e0 == 0 {
		goto a3
	}
	aq = bF
	bN = ap
	ar = bI
a4:
	e4 = m.G1
	if e4 == 0 {
		goto a5
	}
	bO = aq
	bP = bN
	O = bH
a6:
	y = bO
	as = bP
	bQ = bG
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = m.G1
	if e5 == 0 {
		goto a8
	}
	at = bQ
a9:
	e8 = m.G1
	bR = 0
	if base.B2i32(e8 == bR)|base.B2i32(bJ == bR) != 0 {
		goto ba
	}
bb:
	fa = m.G1
	if fa == 0 {
		goto bc
	}
h:
	fe = m.G1
	if fe == 0 {
		goto bd
	}
i:
	fr = m.G1
	if fr == 1 {
		P = am
		Q = an
		R = ao
		S = 3
		goto a
	}
	goto aW
aZ:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 24
	eM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(s)))
	eO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = eN
	bF = eS
	ap = eO
	bG = eP
	bH = eQ
	bI = eR
	goto a0
be:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ar
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	goto i
a1:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bJ = eZ
	goto a2
a3:
	e1 = *(*int32)(unsafe.Add(a, uint32(g+52)))
	if e1 != 0 {
		goto bf
	}
	bL = ap
bg:
	bM = g + 60
	e3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	aq = base.B2i32(e3 <= 0)
	bN = bL
	ar = bM
	goto a4
bf:
	e2 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bK = *(*int32)(unsafe.Add(a, uint32(g+24)))
	m.StepsLeft = b - 1
	Fn5805(m, e2, bK)
	a = m.M
	b = m.StepsLeft
	bL = bK
	goto bg
a5:
	if aq != 0 {
		goto h
	}
	bO = 16
	bP = 0
	O = g + 48
	goto a6
a8:
	e6 = *(*int32)(unsafe.Add(a, uint32(O)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+y-16)))
	at = e7
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn10463(m, at)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto be
	}
	goto bb
bc:
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	bS = fb + y
	bT = *(*int32)(unsafe.Add(a, uint32(bS-12)))
	fc = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.StepsLeft = b - 1
	Fn5805(m, bT, fc-bT)
	a = m.M
	b = m.StepsLeft
	au = as + 1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)))
	fd = base.B2i32(au < bU)
	if au < bU {
		y = y + 24
		as = au
		bQ = fd
		goto a7
	}
	goto h
bd:
	ff = *(*int32)(unsafe.Add(a, uint32(g+44)))
	bV = *(*int32)(unsafe.Add(a, uint32(g+32)))
	m.StepsLeft = b - 1
	Fn5805(m, bV, ff-bV)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(g+48)))
	fh = *(*int32)(unsafe.Add(a, uint32(g+56)))
	m.StepsLeft = b - 1
	Fn5805(m, fg, fh*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5805(m, g, 108)
	a = m.M
	b = m.StepsLeft
	goto i
aX:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	goto aY
D:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 0
	goto E
}
func Fn6369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a4, a5, a6, a7, a8, n, a9, ba, bb, bc, bd, g, c, s, am int32
	var an, be, bf, bg, bh, bi, bj, bk, d, bl, bm, ao, h, K, ap, bn int32
	var t, bo, u, bp, bq, br, bs, bt, v, bu, bv, bw, bx, w, L, N int32
	var O, by, bz, bA, bB, bC, bD, bE, P, bF, bG, x, bH, aq, ar, bI int32
	var bJ, o, bK, bL, bM, bN, Q, R, S, bO, bP, as, bQ, at, bR, au int32
	var av, aw, ax, ay, bS, bT, bU, bV, bW, bX, y, bY, bZ, b0, az, b1 int32
	var e, b2, b3, aA, aB, b4, z, b5, b6, b7, b8, b9, ca, T, cb, cc int32
	var cd, U, A, V, ce, cf, cg, ch, ci, cj, ck, W, cl, aC, cm, cn int32
	var X, co, aD, cp, cq, aE, aF, cr, cs, ct, cu, cv, cw, Y, cx, cy int32
	var cz, aG, cA, cB, aH, cC, aI, aJ, aK, aL, B, f, cD, cE, C, p int32
	var cF, cG, cH, cI, cJ, cK, Z, cL, cM, cN, D, aa, ab, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, aM, aN, cW, cX, aO, cY, cZ, c0, c1, c2, c3 int32
	var c4, ac, c5, c6, c7, aP, c8, E, c9, da, db, dc, dd, de, df, dg int32
	var ad, dh, di, dj, dk, dl, dm, dn, do, aQ, dp, dq, dr, ds, dt, du int32
	var dv, aR, dw, dx, dy, dz, dA, dB, dC, aS, F, G, dD, dE, H, dF int32
	var dG, dH, dI, dJ, dK, ae, dL, dM, dN, af, I, ag, dO, dP, dQ, dR int32
	var dS, dT, dU, ah, dV, aT, dW, dX, ai, dY, aU, dZ, d0, aV, aW, d1 int32
	var d2, d3, d4, d5, d6, aj, d7, d8, d9, ea, eb, ak, aX, aY, ec, ed int32
	var ee, ef, eg, eh, ei, aZ, ej, ek, al, J, el, em, en, eo, ep, eq int32
	var er, a0, es, et, a1, eu, a2, ev, ew, ex, ey, ez, eA, eB, eC, a3 int32
	var eD, eE, eF, eG, eH, i, j, k, l, eI, eJ, eK, eL, eM, eN, q int32
	var eO, eP, eQ int32
	r = 0
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	g = l0
	c = l1
	s = l2
	am = r
	an = r
i:
	be = m.G1
	if be == 2 {
		goto j
	}
	d = r
k:
	bl = m.G1
	if bl != 0 {
		goto l
	}
	bm = m.G0
	ao = bm - 16
	m.G0 = ao
	h = ao
	K = 2
	ap = base.B2i32(s == 0)
m:
	bn = m.G1
	t = 0
	bo = m.G1
	if base.B2i32(ap&base.B2i32(bn == t) == t)&(base.B2i32(bo == t)|base.B2i32(d == t)) != 0 {
		goto n
	}
	e = K
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	z = g
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	cB = m.G1
	if cB == 0 {
		goto v
	}
	aH = z
w:
	cC = m.G1
	if cC != 0 {
		goto x
	}
	aI = base.B2i32(c != 6)
	if aI == 0 {
		B = aI
		f = 28502804
		goto b
	}
	aJ = base.B2i32(c != 26)
	if c != 26 {
		aS = aJ
		F = c
		G = e
		goto y
	}
	aK = aJ
	aL = 28502808
z:
	B = aK
	f = aL
b:
	cD = m.G1
	if cD == 0 {
		goto A
	}
	C = B
	p = c
B:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	E = C
D:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	dC = m.G1
	if dC == 0 {
		goto G
	}
	aS = E
	F = p
	G = f
y:
	dD = m.G1
	if dD == 0 {
		goto H
	}
	H = aS
I:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	eb = m.G1
	if eb == 0 {
		goto L
	}
	ak = H
	aX = F
	aY = G
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
O:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	eH = m.G1
	if eH == 0 {
		goto R
	}
	m.StepsLeft = b
	return
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+16))
	g = a9
	c = ba
	s = bb
	am = bd
	an = bc
	goto i
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = l
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 20
	m.StepsLeft = b
	return
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	d = bk
	goto k
l:
	h = am
	K = an
	ap = r
	goto m
n:
	u = 0
	bp = m.G1
	if bp == 2 {
		goto S
	}
	w = s
	L = u
	N = u
	O = u
T:
	by = m.G1
	if by == 2 {
		goto U
	}
	P = u
V:
	bF = m.G1
	if bF == 0 {
		goto W
	}
	x = w
X:
	bH = m.G1
	aq = 0
	if base.B2i32(bH == aq)|base.B2i32(P == aq) != 0 {
		goto Y
	}
Z:
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	o = x
ab:
	bK = m.G1
	if bK == 0 {
		goto ac
	}
	Q = L
	R = N
	S = O
ad:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(P == 1) != 0 {
		goto ae
	}
	at = o
af:
	bR = m.G1
	if bR == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b1 = m.G1
	if b1 == 1 {
		i = g
		j = c
		k = K
		l = 0
		goto a
	}
	e = az
	goto o
S:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bu
	L = bx
	N = bv
	O = bw
	goto T
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ay
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = av
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	az = 0
	goto c
U:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	P = bE
	goto V
W:
	if w != 0 {
		o = w
		goto ab
	}
	bG = *(*int32)(unsafe.Add(a, _consts[10]))
	x = bG
	goto X
Y:
	ar = 0
	m.StepsLeft = b - 1
	Fn5041(m, x, 25235084, ar)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		au = x
		av = L
		aw = N
		ax = O
		ay = ar
		goto d
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bL = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	bM = Fn12681(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bN = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	Q = bM
	R = bN
	S = bL
	goto ad
ae:
	m.StepsLeft = b - 1
	bP = Fn9478(m, S, o, Q, R)
	a = m.M
	b = m.StepsLeft
	as = 1
	bQ = m.G1
	if bQ == as {
		au = o
		av = Q
		aw = R
		ax = S
		ay = as
		goto d
	}
	at = bP
	goto af
ag:
	az = at
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	goto q
r:
	switch g {
	case 0:
		aH = g
		goto w
	case 1:
	default:
		ak = g
		aX = c
		aY = e
		goto M
	}
	aA = base.B2i32(c != 6)
	if aA == 0 {
		B = aA
		f = 28502792
		goto b
	}
	aB = base.B2i32(c != 26)
	if aB == 0 {
		B = aB
		f = 28502796
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[74]))
	z = b4
	goto s
t:
	b6 = m.G1
	if b6 == 2 {
		goto ah
	}
	U = z
	A = c
	V = e
ai:
	ce = m.G1
	if ce == 2 {
		goto aj
	}
	W = 0
ak:
	cl = m.G1
	aC = 0
	if base.B2i32(cl == aC)|base.B2i32(W == aC) != 0 {
		goto al
	}
	X = A
am:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(W == 1) != 0 {
		goto an
	}
ao:
	cq = m.G1
	if cq == 0 {
		goto ap
	}
aq:
	aG = 1
	cA = m.G1
	if cA == aG {
		i = z
		j = c
		k = e
		l = aG
		goto a
	}
	goto u
ah:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = cb
	A = cc
	V = cd
	goto ai
e:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aF
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 12
	goto aq
aj:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	W = ck
	goto ak
al:
	m.StepsLeft = b - 1
	cm = Fn5169(m, A, V)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aE = A
		aF = 0
		goto e
	}
	X = cm
	goto am
an:
	m.StepsLeft = b - 1
	Fn5178(m, X, U)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cp = m.G1
	if cp == aD {
		aE = X
		aF = aD
		goto e
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aK = aH
	aL = e
	goto z
A:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	C = h + 12
	p = cE
	goto B
C:
	cG = m.G1
	if cG == 2 {
		goto ar
	}
	D = 1
	aa = C
	ab = p
as:
	cO = m.G1
	cP = m.G1
	if cP == 2 {
		goto at
	}
	aM = 0
au:
	if base.B2i32(cO == 0)|base.B2i32(aM == 0) != 0 {
		goto av
	}
	aO = D
aw:
	cY = m.G1
	if cY == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c8 = m.G1
	if c8 == 1 {
		i = C
		j = p
		k = f
		l = 2
		goto a
	}
	E = aP
	goto D
ar:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	D = cL
	aa = cM
	ab = cN
	goto as
ay:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aN
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = D
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	aP = 0
	goto f
at:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aM = cV
	goto au
av:
	aN = 0
	m.StepsLeft = b - 1
	cW = Fn7617(m, D, aa, ab, aN)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto ay
	}
	aO = cW
	goto aw
ax:
	aP = aO
	goto f
E:
	da = m.G1
	if da == 2 {
		goto az
	}
	ad = E
aA:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto aB
	}
	aQ = 0
aC:
	if base.B2i32(dh == 0)|base.B2i32(aQ == 0) != 0 {
		goto aD
	}
aE:
	dq = m.G1
	if dq == 0 {
		goto aF
	}
aG:
	dB = m.G1
	if dB == 1 {
		i = E
		j = p
		k = f
		l = 3
		goto a
	}
	goto F
az:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	ad = dg
	goto aA
aH:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + aR
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = ad
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + aR
	goto aG
aB:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aQ = do
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5239(m, ad, 6, 10)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aH
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dE = *(*int32)(unsafe.Add(a, _consts[75]))
	H = dE
	goto I
J:
	dG = m.G1
	if dG == 2 {
		goto aI
	}
	af = H
	I = F
	ag = G
aJ:
	dO = m.G1
	if dO == 2 {
		goto aK
	}
	ah = 0
aL:
	dV = m.G1
	aT = 0
	if base.B2i32(dV == aT)|base.B2i32(ah == aT) != 0 {
		goto aM
	}
	ai = I
aN:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(ah == 1) != 0 {
		goto aO
	}
aP:
	d0 = m.G1
	if d0 == 0 {
		goto aQ
	}
aR:
	ea = m.G1
	if ea == 1 {
		i = H
		j = F
		k = G
		l = 4
		goto a
	}
	goto K
aI:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 12
	dK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(ae)))
	dM = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = dL
	I = dM
	ag = dN
	goto aJ
g:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aW
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ag
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	goto aR
aK:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	ah = dU
	goto aL
aM:
	m.StepsLeft = b - 1
	dW = Fn5169(m, I, ag)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		aV = I
		aW = 0
		goto g
	}
	ai = dW
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5178(m, ai, af)
	a = m.M
	b = m.StepsLeft
	aU = 1
	dZ = m.G1
	if dZ == aU {
		aV = ai
		aW = aU
		goto g
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	goto O
P:
	ee = m.G1
	if ee == 2 {
		goto aS
	}
	al = 25296365
	J = h
aT:
	el = m.G1
	if el == 2 {
		goto aU
	}
	a0 = 0
aV:
	es = m.G1
	if es == 0 {
		goto aW
	}
aX:
	eu = m.G1
	a2 = 0
	if base.B2i32(eu == a2)|base.B2i32(a0 == a2) != 0 {
		goto aY
	}
aZ:
	ew = m.G1
	if ew == 0 {
		goto a0
	}
a1:
	eG = m.G1
	if eG == 1 {
		i = ak
		j = aX
		k = aY
		l = 5
		goto a
	}
	goto Q
aS:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 8
	ei = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ek = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	al = ej
	J = ek
	goto aT
a2:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = J
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 8
	goto a1
aU:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	a0 = er
	goto aV
aW:
	et = m.G0
	a1 = et - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = J
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5069(m, al, J)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto a2
	}
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ay, az, aA, aB, aC, k, aD, aE, aF, aG, aH, aI, h, d, v int32
	var ac, ad, I, aJ, aK, aL, aM, aN, aO, aP, i, aQ, aR, J, ae, aS int32
	var K, af, aT, aU, y, j, aV, aW, L, ag, aX, ah, aY, aZ, z, ai int32
	var aj, a0, ak, w, A, a1, al, N, a2, a3, a4, a5, a6, l, a7, a8 int32
	var a9, ba, bb, bc, B, O, P, Q, R, am, bd, be, bf, bg, bh, bi int32
	var bj, an, bk, bl, S, bm, ao, bn, bo, ap, bp, bq, br, bs, bt, bu int32
	var bv, n, bw, bx, by, aq, bz, T, bA, c, C, D, bB, ar, bC, bD int32
	var U, as, bE, e, V, f, g, bF, bG, bH, E, bI, F, bJ, bK, bL int32
	var W, bM, bN, bO, G, bP, X, Y, H, Z, aa, bQ, at, au, av, aw int32
	var ax, bR, bS, ab, bT, bU, bV, o, p, q, r, s, t, bW, bX, bY int32
	var bZ, b0, b1, u, b2, b3, b4 int32
	x = 0
	ay = m.G1
	if ay == 2 {
		goto d
	}
	h = l0
	d = l1
	v = l2
	ac = x
	ad = x
	I = x
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	i = x
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	y = ac
	j = ad
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	w = y
	A = I
k:
	a1 = m.G1
	al = 0
	if base.B2i32(a1 == al)|base.B2i32(i == al) != 0 {
		goto l
	}
	T = v
m:
	bA = m.G1
	if bA == 0 {
		X = h
		Y = d
		H = T
		Z = w
		aa = A
		goto b
	}
	c = T
	C = w
	D = A
n:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	e = h
	V = d
	f = C
	g = D
r:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	E = V
t:
	bI = m.G1
	if base.B2i32(bI == 0)&base.B2i32(E == 2) != 0 {
		X = e
		Y = E
		H = c
		Z = f
		aa = g
		goto b
	}
	F = E
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 3) != 0 {
		goto v
	}
	W = F
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 4) != 0 {
		goto x
	}
	G = W
y:
	bP = m.G1
	if base.B2i32(bP == 0)&base.B2i32(G != 2) != 0 {
		F = G
		goto u
	}
	X = e
	Y = G
	H = c
	Z = f
	aa = g
b:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	at = X
	au = Y
	av = H
	aw = Z
	ax = aa
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	ab = at
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 5) != 0 {
		goto D
	}
E:
	bV = m.G1
	if bV == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = aD
	d = aI
	v = aE
	ac = aF
	ad = aG
	I = aH
	goto e
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = t
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 24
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
	i = aP
	goto g
h:
	aR = m.G0
	J = 16
	ae = aR - J
	m.G0 = ae
	aS = m.G0
	K = aS - J
	m.G0 = K
	m.StepsLeft = b - 1
	af = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = af
	aT = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	aU = Fn10786(m, aT)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + J
	y = base.B2i32(aU != 0)
	j = ae
	goto i
j:
	if y != 0 {
		c = v
		C = y
		D = I
		goto n
	}
	aW = m.G0
	L = aW - 16
	m.G0 = L
	m.StepsLeft = b - 1
	ag = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ag
	aX = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	ah = Fn10810(m, aX)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto G
	}
	z = 0
H:
	m.G0 = L + 16
	ai = 0
	aj = base.B2i32(z&1 == ai)
	if aj == ai {
		goto I
	}
	m.StepsLeft = b - 1
	a0 = Fn9959(m, z)
	a = m.M
	b = m.StepsLeft
	ak = a0
J:
	w = ak
	A = aj
	goto k
G:
	aY = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+32)))
	z = aZ
	goto H
I:
	ak = z<<8 | 14
	goto J
l:
	N = 0
	a2 = m.G1
	if a2 == 2 {
		goto K
	}
	B = v
	O = w
	P = h
	Q = d
	R = N
	am = N
L:
	bd = m.G1
	if bd == 2 {
		goto M
	}
	an = N
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	S = am
P:
	bm = m.G1
	ao = 0
	if base.B2i32(bm == ao)|base.B2i32(an == ao) != 0 {
		goto Q
	}
	ap = B
R:
	bp = m.G1
	if bp == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		o = h
		p = d
		q = v
		r = w
		s = A
		t = 0
		goto a
	}
	T = aq
	goto m
K:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	B = a7
	O = a8
	P = a9
	Q = ba
	R = bb
	am = bc
	goto L
T:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = S
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 24
	aq = 0
	goto c
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	an = bj
	goto N
O:
	m.StepsLeft = b - 1
	bl = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	S = bl
	goto P
Q:
	m.StepsLeft = b - 1
	bn = Fn4875(m, B, O, P, Q, R, S)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto T
	}
	ap = bn
	goto R
S:
	aq = ap
	goto c
o:
	m.StepsLeft = b - 1
	Fn6527(m, h, d, j, c)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bC = m.G1
	if bC == ar {
		o = h
		p = d
		q = c
		r = C
		s = D
		t = ar
		goto a
	}
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if U == 0 {
		at = U
		au = d
		av = c
		aw = C
		ax = D
		goto A
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = U
	V = as
	f = bE
	g = as & 1
	goto r
s:
	m.StepsLeft = b - 1
	bG = Fn6293(m, f, e, g, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		o = e
		p = V
		q = c
		r = f
		s = g
		t = 2
		goto a
	}
	E = bG
	goto t
v:
	m.StepsLeft = b - 1
	bK = Fn11038(m, F)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		o = e
		p = F
		q = c
		r = f
		s = g
		t = 3
		goto a
	}
	W = bK
	goto w
x:
	m.StepsLeft = b - 1
	bN = Fn6293(m, f, e, g, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		o = e
		p = W
		q = c
		r = f
		s = g
		t = 4
		goto a
	}
	G = bN
	goto y
z:
	m.G0 = j + 16
	m.StepsLeft = b
	return H
B:
	bS = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = bS
	goto C
D:
	m.StepsLeft = b - 1
	Fn5041(m, ab, 25266250, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		o = ab
		p = au
		q = av
		r = aw
		s = ax
		t = 5
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aK, aL, aM, aN, aO, A, aP, aQ, aR, g, B, U, aS, aT, aU int32
	var aV, aW, aX, aY, d, aZ, a0, C, a1, a2, h, c, V, a3, a4, W int32
	var a5, a6, s, a7, X, Y, o, Z, a8, t, a9, D, ba, bb, bc, bd int32
	var be, aa, bf, bg, u, ab, bh, bi, bj, bk, bl, bm, bn, ac, bo, ad int32
	var e, ae, bp, bq, br, af, bs, bt, E, bu, ag, bv, bw, bx, by, bz int32
	var bA, bB, ah, bC, bD, bE, ai, aj, bF, ak, bG, bH, al, F, am, bI int32
	var bJ, v, bK, bL, an, w, p, bM, G, bN, bO, bP, bQ, bR, i, bS int32
	var bT, bU, bV, bW, bX, H, I, J, x, ao, ap, bY, bZ, b0, b1, b2 int32
	var b3, b4, aq, b5, b6, K, ar, L, N, b7, as, b8, b9, at, ca, cb int32
	var cc, cd, ce, cf, cg, j, ch, ci, cj, au, ck, O, cl, q, av, cm int32
	var cn, y, co, aw, cp, cq, cr, cs, ct, ax, cu, cv, f, ay, cw, cx int32
	var cy, cz, cA, cB, cC, az, cD, cE, P, cF, cG, Q, cH, aA, aB, cI int32
	var cJ, aC, aD, cK, cL, cM, cN, cO, cP, cQ, aE, cR, cS, cT, aF, cU int32
	var r, cV, cW, cX, cY, aG, R, aH, cZ, aI, aJ, c0, c1, S, c2, c3 int32
	var c4, k, l, n, c5, c6, c7, c8, c9, da, T, db, dc, dd int32
	z = 0
	aK = m.G1
	if aK == 2 {
		goto f
	}
	g = l0
	B = l1
	U = z
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	d = z
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	h = B
	c = U
	V = z
k:
	a3 = m.G1
	if a3|V == 0 {
		goto l
	}
	a4 = m.G1
	W = 0
	if base.B2i32(a4 == W)|base.B2i32(d == W) != 0 {
		goto m
	}
	s = h
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	Y = s
p:
	o = g
	Z = Y
q:
	a8 = m.G1
	if a8 != 0 {
		goto r
	}
	t = c + 28
s:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	ak = t
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	v = ak
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	w = o
	p = v
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	O = w
A:
	cl = m.G1
	if cl == 0 {
		R = O
		aH = p
		goto B
	}
	q = O
	av = p
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	y = av
E:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	r = y
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
I:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	aG = q
K:
	R = aG
	aH = r
B:
	cZ = m.G1
	if cZ == 0 {
		goto L
	}
	aI = R
	aJ = aH
M:
	c0 = m.G1
	if c0 == 0 {
		goto N
	}
	S = aI
O:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	c4 = m.G1
	if c4 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	g = aP
	B = aQ
	U = aR
	goto g
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = n
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = c
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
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
	d = aY
	goto i
j:
	a0 = m.G0
	C = a0 - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = B
	a1 = *(*int32)(unsafe.Add(a, _consts[76]))
	a2 = *(*int32)(unsafe.Add(a, _consts[77]))
	h = a2
	c = C
	V = base.B2i32(a1 != g)
	goto k
l:
	o = h
	Z = h
	goto q
m:
	m.StepsLeft = b - 1
	a5 = Fn7614(m, g, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		k = g
		l = h
		n = 0
		goto a
	}
	s = a5
	goto n
o:
	X = base.B2i32(s&-3 == 0)
	if s&-3 == 0 {
		aI = g
		aJ = X
		goto M
	}
	Y = X
	goto p
r:
	t = Z
	goto s
t:
	D = 0
	ba = m.G1
	if ba == 2 {
		goto S
	}
	u = t
	ab = D
T:
	bh = m.G1
	if bh == 2 {
		goto U
	}
	ac = D
V:
	bo = m.G1
	if bo == 0 {
		goto W
	}
	e = ab
	ae = D
X:
	bp = m.G1
	if bp == 0 {
		goto Y
	}
Z:
	br = m.G1
	af = 0
	if base.B2i32(br == af)|base.B2i32(ac == af) != 0 {
		goto aa
	}
	E = e
ab:
	bu = m.G1
	if bu == 0 {
		goto ac
	}
ad:
	ag = E
ae:
	bv = m.G1
	if bv == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aj = 1
	bF = m.G1
	if bF == aj {
		k = o
		l = t
		n = aj
		goto a
	}
	ak = ai
	goto u
S:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	u = bf
	ab = bg
	goto T
ag:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = u
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = e
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	ai = 0
	goto b
U:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ac = bn
	goto V
W:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	e = ad
	ae = base.B2i32(ad == 0)
	goto X
Y:
	if ae != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq&31 == 5 {
		ag = e
		goto ae
	}
c:
	goto Z
aa:
	m.StepsLeft = b - 1
	bs = Fn7627(m, e, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto ag
	}
	E = bs
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	goto ad
af:
	ai = ag
	goto b
v:
	bH = m.G0
	al = 16
	F = bH - al
	m.G0 = F
	m.StepsLeft = b - 1
	am = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	bI = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	bJ = Fn10786(m, bI)
	a = m.M
	b = m.StepsLeft
	m.G0 = F + al
	v = base.B2i32(base.B2i32(bJ != 0) == 0)
	goto w
x:
	if v != 0 {
		q = o
		av = v
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	bL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bL
	an = c + 8
	w = an
	p = an
	goto y
z:
	G = 0
	bN = m.G1
	if bN == 2 {
		goto ah
	}
	H = 3307
	I = w
	J = 3308
	x = p
	ao = G
	ap = G
ai:
	bY = m.G1
	if bY == 2 {
		goto aj
	}
	aq = G
ak:
	b5 = m.G1
	if b5 == 0 {
		goto al
	}
	L = ao
	N = ap
am:
	b7 = m.G1
	as = 0
	if base.B2i32(b7 == as)|base.B2i32(aq == as) != 0 {
		goto an
	}
	at = x
ao:
	ca = m.G1
	if ca == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ck = m.G1
	if ck == 1 {
		k = w
		l = p
		n = 2
		goto a
	}
	O = au
	goto A
ah:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = bS
	I = bT
	J = bU
	x = bV
	ao = bX
	ap = bW
	goto ai
aq:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	au = 0
	goto d
aj:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aq = b4
	goto ak
al:
	b6 = m.G0
	K = b6 - 16
	m.G0 = K
	m.StepsLeft = b - 1
	ar = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ar
	L = ar
	N = K
	goto am
an:
	m.StepsLeft = b - 1
	b8 = Fn5258(m, L, H, I, J, x)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aq
	}
	at = b8
	goto ao
ap:
	m.G0 = N + 16
	au = at
	goto d
D:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = cn
	goto E
F:
	aw = 0
	cp = m.G1
	if cp == 2 {
		goto ar
	}
	f = y
	ay = aw
as:
	cw = m.G1
	if cw == 2 {
		goto at
	}
	az = aw
au:
	cD = m.G1
	if cD == 0 {
		goto av
	}
	P = ay
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	Q = P
ay:
	cH = m.G1
	aA = 0
	if base.B2i32(cH == aA)|base.B2i32(az == aA) != 0 {
		goto az
	}
	aC = f
aA:
	aD = aC
aB:
	cK = m.G1
	if cK == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cU = m.G1
	if cU == 1 {
		k = q
		l = y
		n = 3
		goto a
	}
	r = aF
	goto G
ar:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ax)))
	cv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	f = cu
	ay = cv
	goto as
aD:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = f
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Q
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	aF = 0
	goto e
at:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	az = cC
	goto au
av:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	P = base.B2i32(cE&18432 == 2048)
	goto aw
ax:
	if P != 0 {
		aD = f
		goto aB
	}
	m.StepsLeft = b - 1
	cG = Fn7584(m, f)
	a = m.M
	b = m.StepsLeft
	Q = cG
	goto ay
az:
	aB = 1
	m.StepsLeft = b - 1
	cI = Fn9485(m, Q, f, aB)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == aB {
		goto aD
	}
	aC = cI
	goto aA
aC:
	aF = aD
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	goto I
J:
	m.StepsLeft = b - 1
	cX = Fn6587(m, q, r, 128)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = q
		l = r
		n = 4
		goto a
	}
	aG = cX
	goto K
L:
	m.G0 = c + 32
	m.StepsLeft = b
	return R
N:
	c1 = *(*int32)(unsafe.Add(a, _consts[17]))
	S = c1
	goto O
P:
	m.StepsLeft = b - 1
	Fn5041(m, S, 25376544, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		k = S
		l = aJ
		n = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6615(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, O, P, Q, R, S, t, T, U, V, c, g, z, W, X, Y int32
	var Z, aa, ab, ac, h, ad, e, ae, af, A, B, C, n, f, ag, u int32
	var D, ah, E, ai, aj, ak, F, al, d, i, am, G, an, H, I, ao int32
	var ap, j, k, aq, J, ar, as, v, w, at, au, o, av, aw, ax, K int32
	var L, N, ay, az, x, aA, aB, aC, p, q, r, s, aD, aE, aF, aG int32
	var aH, aI, y, aJ, aK, aL int32
	l = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	c = l0
	g = l
	z = l
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	h = l
g:
	ad = m.G1
	if ad != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	C = l
	n = g
	f = e
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
m:
	ah = m.G1
	E = 0
	if base.B2i32(ah == E)|base.B2i32(h == E) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	j = n
	k = f
b:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	v = j
	w = k
v:
	at = m.G1
	if at == 0 {
		goto w
	}
	o = c
x:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	K = o
	L = v
	N = w
B:
	ay = m.G1
	if ay == 0 {
		goto C
	}
	x = K
D:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
F:
	aC = m.G1
	if aC == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+4))
	V = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = T
	g = V
	z = U
	goto e
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = s
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = q
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	m.StepsLeft = b
	return 0
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	h = ac
	goto g
h:
	e = z
	goto i
j:
	if e != 0 {
		j = g
		k = e
		goto b
	}
	if c&3 != 0 {
		j = g
		k = e
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		j = g
		k = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = A & -2
	C = B
	n = A
	f = B
	goto k
l:
	u = C
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27750640 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if D != 0 {
		u = D
		goto H
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5081(m, f, 27750640)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		p = c
		q = n
		r = f
		s = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	F = c + 20
	if n&1 == 0 {
		goto I
	}
	d = F
J:
	i = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if i&512 != 0 {
		v = i
		w = f
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if am != 0 {
		K = c
		L = i
		N = f
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G == 0 {
		goto c
	}
	if i&2 != 0 {
		goto K
	}
	H = i
L:
	if H&4 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(I-8)))
	if ao != ap {
		goto M
	}
	m.StepsLeft = b - 1
	Fn12697(m, I-24)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 8589934592
	m.StepsLeft = b
	return c
I:
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	d = al
	goto J
K:
	m.StepsLeft = b - 1
	Fn12698(m, G)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(d+8)))
	H = an
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[62])) = 28
	goto c
s:
	m.StepsLeft = b - 1
	Fn5082(m, c, 25218793)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		p = c
		q = j
		r = k
		s = J
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	au = *(*int32)(unsafe.Add(a, _consts[78]))
	o = au
	goto x
y:
	m.StepsLeft = b - 1
	Fn5041(m, o, 25375535, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		p = o
		q = v
		r = w
		s = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	az = *(*int32)(unsafe.Add(a, _consts[79]))
	x = az
	goto D
E:
	m.StepsLeft = b - 1
	Fn5041(m, x, 25376835, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		p = x
		q = L
		r = N
		s = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6688(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, al, am, an, ao, ap, e, aq, ar, as, at, au, av, aw, j, P int32
	var Q, R, S, G, T, ax, ay, az, aA, aB, aC, aD, k, aE, aF, q int32
	var U, aG, aH, aI, r, l, c, n, s, t, aJ, V, aK, aL, aM, aN int32
	var u, g, v, aO, W, aP, aQ, H, X, Y, h, o, i, w, aR, x int32
	var aS, Z, aa, ab, p, ac, y, aT, aU, ad, z, aV, aW, aX, I, aY int32
	var ae, af, J, ag, ah, ai, aj, ak, aZ, K, L, N, a0, a1, O, a2 int32
	var a3, a4, A, B, C, D, E, F, a5, a6, a7, a8, a9, ba, f, bb int32
	var bc, bd int32
	d = 0
	al = m.G1
	if al == 2 {
		goto c
	}
	j = l0
	P = d
	Q = d
	R = d
	S = d
	G = d
	T = d
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	k = d
f:
	aE = m.G1
	if aE == 0 {
		goto g
	}
	r = j
	l = P
	c = Q
	n = R
	s = S
	t = T
h:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(k == V) != 0 {
		goto i
	}
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	u = r
	g = s
	v = G
l:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	h = u
	o = l
	i = n
	w = v
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	x = o
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	aa = h
	ab = x
t:
	p = aa
	ac = ab
	y = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if aT == 0 {
		goto v
	}
	z = ac
w:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	I = z
y:
	aY = m.G1
	if aY == 0 {
		goto z
	}
	ag = p
	ah = y
A:
	ai = ag
	aj = I
	ak = ah
B:
	aZ = m.G1
	if aZ == 0 {
		goto C
	}
	K = ai
	L = aj
	N = ak
b:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	O = K
E:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 28
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = aq
	P = aw
	Q = ar
	R = as
	S = at
	G = au
	T = av
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = F
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 28
	m.StepsLeft = b
	return 0
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	k = aD
	goto f
g:
	aF = m.G0
	q = aF - 16
	m.G0 = q
	U = 8
	aG = *(*int32)(unsafe.Add(a, uint32(j+U)))
	aH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	r = q + 12
	l = aH
	c = q
	n = aG
	s = q + U
	t = aI
	goto h
i:
	m.StepsLeft = b - 1
	Fn6604(m, t, r, s)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		A = r
		B = l
		C = n
		D = s
		E = G
		F = 0
		goto a
	}
	goto j
k:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, _consts[80]))
	u = aN
	g = aM
	v = c + 4
	goto l
m:
	m.StepsLeft = b - 1
	Fn6687(m, u, g, l, n, v, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	aP = m.G1
	if aP == W {
		A = u
		B = l
		C = n
		D = g
		E = v
		F = W
		goto a
	}
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = H + X
	h = H
	o = Y
	i = X
	w = base.B2i32(uint32(Y) < uint32(H))
	goto p
q:
	if w != 0 {
		K = h
		L = o
		N = i
		goto b
	}
	if uint32(g) < uint32(o) {
		K = h
		L = o
		N = i
		goto b
	}
	x = base.B2i32(i == 0)
	goto r
s:
	if x != 0 {
		ai = h
		aj = x
		ak = i
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = Z + h
	ab = Z
	goto t
v:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = 1
	z = aU<<(uint(ad)%32) | ad
	goto w
x:
	m.StepsLeft = b - 1
	aW = Fn11038(m, z)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		A = p
		B = z
		C = y
		D = g
		E = w
		F = 2
		goto a
	}
	I = aW
	goto y
z:
	ae = 1
	af = p + ae
	J = y - ae
	if J != 0 {
		p = af
		ac = I
		y = J
		goto u
	}
	ag = af
	ah = J
	goto A
C:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
D:
	a1 = *(*int32)(unsafe.Add(a, _consts[10]))
	O = a1
	goto E
F:
	m.StepsLeft = b - 1
	Fn5041(m, O, 25375766, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		A = O
		B = L
		C = N
		D = g
		E = w
		F = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6782(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aG, aH, aI, aJ, aK, i, aL, aM, aN, aO, aP, t, F, Y, G int32
	var H, aQ, aR, aS, aT, aU, aV, aW, g, aX, aY, Z, c, aZ, aa, u int32
	var a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, I, J, v, ab, ac int32
	var ba, bb, bc, bd, be, bf, bg, ad, bh, bi, K, ae, bj, bk, bl, L int32
	var N, bm, af, bn, bo, ag, bp, bq, br, bs, bt, bu, bv, k, bw, bx int32
	var by, ah, bz, d, bA, ai, bB, aj, bC, ak, w, e, O, bD, P, bE int32
	var bF, bG, bH, bI, al, bJ, bK, x, am, bL, bM, bN, bO, bP, bQ, bR int32
	var an, bS, ao, f, ap, bT, bU, bV, aq, bW, bX, Q, bY, ar, bZ, b0 int32
	var b1, b2, b3, b4, b5, as, b6, b7, b8, at, au, b9, av, ca, R, aw int32
	var cb, cc, ax, cd, y, z, ce, cf, cg, S, l, A, ch, ci, cj, ck int32
	var cl, ay, cm, cn, T, B, co, U, cp, cq, cr, cs, ct, C, cu, cv int32
	var cw, cx, D, V, az, aA, cy, cz, cA, cB, cC, cD, cE, aB, cF, cG int32
	var cH, W, X, cI, aC, cJ, cK, aD, cL, cM, cN, cO, cP, cQ, cR, E int32
	var cS, cT, cU, aE, cV, aF, cW, n, o, p, q, r, cX, cY, cZ, c0 int32
	var c1, c2, s, c3, c4, c5 int32
	h = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	t = l0
	F = h
	Y = h
	G = h
	H = h
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	g = h
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	c = Y
l:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(g == aa) != 0 {
		goto m
	}
	d = H
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	w = t
	e = F
	O = G
p:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	av = w
r:
	ca = m.G1
	if ca == 0 {
		goto s
	}
	y = av
	z = O
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	l = y
	A = z
x:
	ch = m.G1
	if ch == 0 {
		goto y
	}
z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
b:
	ck = m.G1
	if ck == 0 {
		goto B
	}
	T = l
	B = e
C:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 4) != 0 {
		goto D
	}
	aF = B
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	t = aL
	F = aP
	Y = aM
	G = aN
	H = aO
	goto h
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = r
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 20
	m.StepsLeft = b
	return 0
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	g = aW
	goto j
k:
	aY = m.G0
	Z = aY - 16
	m.G0 = Z
	c = Z
	goto l
m:
	u = 0
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	I = u
	J = 72
	v = 27750784
	ab = u
	ac = u
H:
	ba = m.G1
	if ba == 2 {
		goto I
	}
	ad = u
J:
	bh = m.G1
	if bh == 0 {
		goto K
	}
	L = ab
	N = ac
L:
	bm = m.G1
	af = 0
	if base.B2i32(bm == af)|base.B2i32(ad == af) != 0 {
		goto M
	}
	ag = v
N:
	bp = m.G1
	if bp == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		n = t
		o = F
		p = G
		q = H
		r = 0
		goto a
	}
	d = ah
	goto n
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	I = a5
	J = a6
	v = a7
	ab = a9
	ac = a8
	goto H
P:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	ah = 0
	goto c
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ad = bg
	goto J
K:
	bi = m.G0
	K = bi - 16
	m.G0 = K
	m.StepsLeft = b - 1
	ae = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ae
	bj = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	L = bl
	N = K
	goto L
M:
	m.StepsLeft = b - 1
	bn = Fn5618(m, L, I, J, v)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto P
	}
	ag = bn
	goto N
O:
	m.G0 = N + 16
	ah = ag
	goto c
o:
	ai = d + 20
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	aj = bB & 1
	if aj == 0 {
		goto Q
	}
	ak = ai
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	w = c + 12
	e = ak
	O = aj
	goto p
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = bC
	goto R
q:
	P = 0
	bE = m.G1
	if bE == 2 {
		goto S
	}
	x = w
	am = P
T:
	bL = m.G1
	if bL == 2 {
		goto U
	}
	an = P
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	f = am
	ap = P
X:
	bT = m.G1
	if bT == 0 {
		goto Y
	}
Z:
	bV = m.G1
	aq = 0
	if base.B2i32(bV == aq)|base.B2i32(an == aq) != 0 {
		goto aa
	}
	Q = f
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
ad:
	ar = Q
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = 1
	b9 = m.G1
	if b9 == au {
		n = w
		o = e
		p = O
		q = d
		r = au
		goto a
	}
	av = at
	goto r
S:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 8
	bI = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(al)))
	bK = *(*int32)(unsafe.Add(a, uint32(al)+4))
	x = bJ
	am = bK
	goto T
ag:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(as))) = x
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = f
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	at = 0
	goto d
U:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	an = bR
	goto V
W:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	f = ao
	ap = base.B2i32(ao == 0)
	goto X
Y:
	if ap != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if bU&31 == 5 {
		ar = f
		goto ae
	}
e:
	goto Z
aa:
	m.StepsLeft = b - 1
	bW = Fn7627(m, f, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ag
	}
	Q = bW
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	goto ad
af:
	at = ar
	goto d
s:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = R + 16
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if cb&32 != 0 {
		goto ah
	}
	ax = aw
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(R+12)))
	y = cd
	z = ax
	goto t
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = cc
	goto ai
u:
	m.StepsLeft = b - 1
	Fn6774(m, e, d, z, y)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		n = y
		o = e
		p = z
		q = d
		r = 2
		goto a
	}
	goto v
w:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e+40))) = S
	l = S
	A = base.B2i32(S == 0)
	goto x
y:
	if A != 0 {
		goto b
	}
	if l&3 != 0 {
		goto b
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn5611(m, d, l)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		n = l
		o = e
		p = A
		q = d
		r = 3
		goto a
	}
	goto b
B:
	cl = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	cm = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	cn = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	T = cl + cm
	B = cn
	goto C
D:
	U = 0
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	D = T
	V = B
	az = U
	aA = U
ak:
	cy = m.G1
	if cy == 2 {
		goto al
	}
	aB = U
am:
	cF = m.G1
	if cF == 0 {
		goto an
	}
	W = az
	X = aA
ao:
	cI = m.G1
	aC = 0
	if base.B2i32(cI == aC)|base.B2i32(aB == aC) != 0 {
		goto ap
	}
	aD = D
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cV = m.G1
	if cV == 1 {
		n = T
		o = B
		p = A
		q = d
		r = 4
		goto a
	}
	aF = aE
	goto E
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = cu
	V = cv
	az = cx
	aA = cw
	goto ak
as:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = W
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	aE = 0
	goto f
al:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aB = cE
	goto am
an:
	cG = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	cH = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	W = cG
	X = cH
	goto ao
ap:
	m.StepsLeft = b - 1
	cJ = Fn9478(m, W, D, V, X)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto as
	}
	aD = cJ
	goto aq
ar:
	aE = aD
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.G0 = c + 16
	m.StepsLeft = b
	return aF
}
func Fn7005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aa, ab, ac, ad, ae, l, af, ag, ah, n, w, x, ai, aj, ak int32
	var al, am, an, ao, o, ap, aq, y, z, A, B, C, c, d, f, D int32
	var E, F, ar, as, g, at, G, H, I, p, q, J, K, L, N, O int32
	var r, P, Q, au, R, S, T, i, j, h, av, aw, k, ax, U, ay int32
	var az, V, aA, aB, aC, s, t, aD, aE, u, aF, W, aG, aH, X, Y int32
	var Z, aI, aJ, aK, aL, aM, aN, v, aO, aP, aQ int32
	e = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	n = l0
	w = l1
	x = e
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	o = e
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	c = n
	d = w
	f = x
	D = e
	E = e
	F = e
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	j = c
	h = d
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	k = j
m:
	ax = m.G1
	U = 0
	if base.B2i32(ax == U)|base.B2i32(o == U) != 0 {
		goto n
	}
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	V = k
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	s = V
	t = h
a:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	u = s
t:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	aH = m.G1
	if aH == 0 {
		goto w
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
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = af
	w = ag
	x = ah
	goto e
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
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
	o = ao
	goto g
h:
	aq = m.G0
	y = aq - 16
	m.G0 = y
	z = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A + l2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	c = C
	d = z
	f = y
	D = C & 1
	E = A
	F = B
	goto i
j:
	if D == 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(at) < uint32(l2+1) {
		s = c
		t = d
		goto a
	}
	i = int32(uint32(c) >> 1)
c:
	j = base.B2i32(uint32(i) < 6)
	h = i
	goto k
y:
	G = g - 1
	H = 3
	I = G & H
	if uint32(g-2) < uint32(H) {
		goto z
	}
	p = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = p + 4
	if G&-4 != q {
		p = q
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(q+F-3)))
	K = 16711935
	L = base.I32_rotr(J&K, int32(8)) | base.I32_rotr(J, int32(24))&K
	if I == 0 {
		i = L
		goto c
	}
	N = L
	O = p + 5
B:
	r = E + (O + l2)
	P = N
	Q = I
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	R = au | P<<8
	S = 1
	T = Q - S
	if T != 0 {
		r = r + S
		P = R
		Q = T
		goto C
	}
	i = R
	goto c
x:
	as = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != 0 {
		goto D
	}
	g = 9
E:
	if uint32(g+l2) <= uint32(as) {
		goto y
	}
	s = c
	t = d
	goto a
D:
	g = base.I32_ctz(c) + 1
	goto E
z:
	N = int32(uint32(c) >> (uint(g) % 32))
	O = 1
	goto B
l:
	if j != 0 {
		V = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	k = aw
	goto m
n:
	m.StepsLeft = b - 1
	Fn5041(m, k, 25359363, f)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		X = k
		Y = h
		Z = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aB = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[81])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.G0 = f + 16
	m.StepsLeft = b
	return aC
s:
	aE = *(*int32)(unsafe.Add(a, _consts[82]))
	u = aE
	goto t
u:
	m.StepsLeft = b - 1
	Fn5041(m, u, 25279141, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	aG = m.G1
	if aG == W {
		X = u
		Y = t
		Z = W
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, L, d, o, u, N, g, O, P, v, Q, h, R, S, w int32
	var T, x, U, i, y, V, c, p, W, q, X, z, A, Y, j, Z int32
	var aa, B, ab, C, e, D, ac, E, f, r, F, ad, k, ae, af, G int32
	var ag, l, ah, ai, H, aj, I, ak, n, J, al, K int32
	s = 0
	t = l0 + 16
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if L != 0 {
		d = l4
		o = s
		u = s
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			N = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			g = *(*int32)(unsafe.Add(a, uint32(N+o)))
			O = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
			if O == 128 {
				P = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
				if P&4 != 0 {
					i = d
				} else {
					v = 2
					Q = *(*int32)(unsafe.Add(a, uint32(l3+84)))
					h = *(*int32)(unsafe.Add(a, uint32(g+16)))
					R = *(*int32)(unsafe.Add(a, uint32(Q+h<<(uint(v)%32)-4)))
					*(*int32)(unsafe.Add(a, uint32(l2+4+d<<(uint(v)%32)))) = R
					S = *(*int32)(unsafe.Add(a, uint32(l1)))
					if 0 <= h {
						x = h - 1
					} else {
						w = 4
						T = *(*int32)(unsafe.Add(a, uint32(l1+w)))
						x = T + h&2147483647 - w
					}
					*(*int32)(unsafe.Add(a, uint32(S+x<<2))) = d
					i = d + 1
				}
			} else {
				m.StepsLeft = b - 1
				U = Fn7047(m, g, l1, l2, l3, d)
				a = m.M
				b = m.StepsLeft
				i = U
			}
			y = u + 1
			V = *(*int32)(unsafe.Add(a, uint32(t)))
			if uint32(y) < uint32(V) {
				d = i
				o = o + 4
				u = y
				continue
			}
			break
			break
		}
		c = i
	} else {
		c = l4
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if p == 0 {
		e = c
	} else {
		W = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
		if W != 140 {
			e = c
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(p+24)))
			if q == 0 {
				e = c
			} else {
				X = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
				if X&4 != 0 {
					e = c
				} else {
					z = 2
					A = 4
					Y = *(*int32)(unsafe.Add(a, uint32(l3+84)))
					j = *(*int32)(unsafe.Add(a, uint32(q+16)))
					Z = *(*int32)(unsafe.Add(a, uint32(Y+j<<(uint(z)%32)-A)))
					*(*int32)(unsafe.Add(a, uint32(l2+c<<(uint(z)%32)+A))) = Z
					aa = *(*int32)(unsafe.Add(a, uint32(l1)))
					if 0 <= j {
						C = j - 1
					} else {
						B = 4
						ab = *(*int32)(unsafe.Add(a, uint32(l1+B)))
						C = ab + j&2147483647 - B
					}
					*(*int32)(unsafe.Add(a, uint32(aa+C<<2))) = c
					e = c + 1
				}
			}
		}
	}
	D = l0 + 28
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if ac != 0 {
		E = 0
		f = e
		r = E
		F = E
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ad = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			k = *(*int32)(unsafe.Add(a, uint32(ad+r)))
			ae = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
			if ae == 128 {
				af = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
				if af&4 != 0 {
					n = f
				} else {
					G = 2
					ag = *(*int32)(unsafe.Add(a, uint32(l3+84)))
					l = *(*int32)(unsafe.Add(a, uint32(k+16)))
					ah = *(*int32)(unsafe.Add(a, uint32(ag+l<<(uint(G)%32)-4)))
					*(*int32)(unsafe.Add(a, uint32(l2+4+f<<(uint(G)%32)))) = ah
					ai = *(*int32)(unsafe.Add(a, uint32(l1)))
					if 0 <= l {
						I = l - 1
					} else {
						H = 4
						aj = *(*int32)(unsafe.Add(a, uint32(l1+H)))
						I = aj + l&2147483647 - H
					}
					*(*int32)(unsafe.Add(a, uint32(ai+I<<2))) = f
					n = f + 1
				}
			} else {
				m.StepsLeft = b - 1
				ak = Fn7047(m, k, l1, l2, l3, f)
				a = m.M
				b = m.StepsLeft
				n = ak
			}
			J = F + 1
			al = *(*int32)(unsafe.Add(a, uint32(D)))
			if uint32(J) < uint32(al) {
				f = n
				r = r + 4
				F = J
				continue
			}
			break
			break
		}
		K = n
	} else {
		K = e
	}
	m.StepsLeft = b
	return K
}
func Fn7193(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, l, aH, aI, aJ, aK, f, Z, aa, ab, aL int32
	var aM, aN, aO, aP, aQ, aR, n, aS, aT, A, ac, ad, o, g, ae, af int32
	var p, ag, aU, B, C, ah, ai, q, D, aj, E, r, c, aV, aW, aX int32
	var h, F, d, aY, aZ, ak, G, a0, al, am, a1, a2, a3, a4, a5, H int32
	var a6, a7, a8, i, s, an, a9, ba, bb, bc, bd, be, bf, t, bg, bh int32
	var I, u, bi, ao, bj, bk, v, bl, bm, w, bn, bo, ap, bp, J, bq int32
	var aq, br, bs, K, L, N, O, bt, bu, bv, bw, bx, by, P, bz, bA int32
	var bB, bC, bD, j, bE, Q, bF, bG, bH, bI, bJ, ar, bK, bL, R, as int32
	var bM, bN, bO, bP, bQ, bR, bS, at, bT, bU, S, bV, x, e, au, bW int32
	var av, aw, T, y, U, bX, ax, bY, bZ, ay, b0, b1, b2, b3, b4, b5 int32
	var b6, az, b7, b8, b9, aA, aB, ca, V, cb, cc, cd, W, X, Y, ce int32
	var cf, cg, ch, ci, cj, z, ck, cl, cm int32
	_, _ = aU, aZ
	k = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	f = l0
	Z = k
	aa = k
	ab = k
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	n = k
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	h = Z
	F = aa
	d = ab
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	G = F
m:
	a0 = m.G1
	al = 0
	if base.B2i32(a0 == al)|base.B2i32(n == al) != 0 {
		goto n
	}
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	j = G
q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	V = f
s:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
u:
	cd = m.G1
	if cd == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = aH
	Z = aK
	aa = aI
	ab = aJ
	goto g
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = Y
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	m.StepsLeft = b
	return 0
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	n = aR
	goto i
j:
	aT = m.G0
	A = aT - 16
	m.G0 = A
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ac == 0 {
		goto w
	}
	ad = l1
	o = 0
	g = l1 + 1
	ae = ac
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto y
	}
	af = g - 1
z:
	p = ae & 255
	if p != 46 {
		goto A
	}
	ag = af
B:
	aU = base.B2i32(p == 47)
	if p == 47 {
		goto C
	}
	B = ag
D:
	if p == 47 {
		goto E
	}
	C = ad
F:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ai = g + 1
	if ah != 0 {
		ad = C
		o = B
		g = ai
		ae = ah
		goto x
	}
	q = C
	D = B
	aj = ai - 1
G:
	if D != 0 {
		goto H
	}
	E = aj
I:
	r = E - q
	c = A - (r+21)&-16
	m.G0 = c
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if q == E {
		goto c
	}
	if r == 0 {
		goto c
	}
	base.MemoryCopy(m, c+5, q, r)
c:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(r+c+5))) = uint8(aX)
	*(*int32)(unsafe.Add(a, _consts[85])) = 25287145
	h = 0
	F = c
	d = A
	goto k
w:
	q = l1
	D = 0
	aj = l1
	goto G
y:
	af = o
	goto z
A:
	ag = o
	goto B
C:
	B = 0
	goto D
E:
	C = g
	goto F
H:
	E = D
	goto I
l:
	if h == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 25287168
	j = F
	goto q
K:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	G = ak
	goto m
J:
	aZ = 28745040
	ak = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	goto K
n:
	am = 0
	a1 = m.G1
	if a1 == 2 {
		goto L
	}
	i = 25208285
	s = d
	an = am
M:
	a9 = m.G1
	if a9 == 2 {
		goto N
	}
	t = am
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	u = an
Q:
	bi = m.G1
	ao = 0
	if base.B2i32(bi == ao)|base.B2i32(t == ao) != 0 {
		goto R
	}
	v = s
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	w = u
U:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(t == 1) != 0 {
		goto V
	}
	J = i
W:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(t == 2) != 0 {
		goto X
	}
Y:
	bs = m.G1
	if bs == 0 {
		goto Z
	}
aa:
	bC = m.G1
	if bC == 1 {
		W = f
		X = G
		Y = 0
		goto a
	}
	goto o
L:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i = a6
	s = a8
	an = a7
	goto M
b:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = O
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(P))) = K
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	goto aa
N:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	t = bf
	goto O
P:
	bh = m.G0
	I = bh - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = s
	u = I
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn4621(m)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		K = i
		L = s
		N = u
		O = 0
		goto b
	}
	v = bj
	goto S
T:
	bm = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = bm
	goto U
V:
	m.StepsLeft = b - 1
	bo = Fn9361(m, v, i, w)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bp = m.G1
	if bp == ap {
		K = i
		L = v
		N = w
		O = ap
		goto b
	}
	J = bo
	goto W
X:
	aq = 2
	m.StepsLeft = b - 1
	Fn5164(m, aq, J)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		K = J
		L = v
		N = w
		O = aq
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Q = 0
	bF = m.G1
	if bF == 2 {
		goto ab
	}
	R = h
	as = Q
ac:
	bM = m.G1
	if bM == 2 {
		goto ad
	}
	at = Q
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	x = R
	e = as
	au = Q
ag:
	bW = m.G1
	if bW == 0 {
		goto ah
	}
	U = x
ai:
	bX = m.G1
	ax = 0
	if base.B2i32(bX == ax)|base.B2i32(at == ax) != 0 {
		goto aj
	}
ak:
	bZ = m.G1
	if bZ == 0 {
		goto al
	}
	ay = U
am:
	b0 = m.G1
	if b0 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = 1
	ca = m.G1
	if ca == aB {
		W = f
		X = j
		Y = aB
		goto a
	}
	V = aA
	goto s
ab:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	bL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	R = bK
	as = bL
	goto ac
ao:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(az))) = U
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = e
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	aA = 0
	goto d
ad:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	at = bS
	goto ae
af:
	bU = m.G0
	S = bU - 16
	m.G0 = S
	m.StepsLeft = b - 1
	bV = Fn12385(m, R, j)
	a = m.M
	b = m.StepsLeft
	x = bV
	e = S
	au = S
	goto ag
ah:
	if x != 0 {
		ay = x
		goto am
	}
	m.StepsLeft = b - 1
	av = Fn7195(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aw = Fn12681(m, av)
	a = m.M
	b = m.StepsLeft
	T = au - (aw+16)&-16
	m.G0 = T
	y = aw + 1
	if y == 0 {
		goto e
	}
	if y == 0 {
		goto e
	}
	base.MemoryCopy(m, T, av, y)
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	U = y
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5163(m, 25208285, e)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ao
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.G0 = e + 16
	aA = ay
	goto d
t:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		W = V
		X = j
		Y = 2
		goto a
	}
	goto u
v:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn7229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aO, aP, aQ, aR, aS, i, aT, aU, aV, aW, aX, d, e, V, E int32
	var F, aY, aZ, a0, a1, a2, a3, a4, g, a5, a6, u, c, a7, W, G int32
	var a8, a9, ba, bb, bc, X, bd, be, Y, Z, bf, bg, bh, bi, bj, bk int32
	var bl, aa, bm, bn, ab, bo, v, w, bp, bq, ac, x, br, ad, bs, bt int32
	var ae, H, bu, bv, bw, bx, by, bz, bA, af, bB, bC, bD, ag, bE, f int32
	var bF, ah, j, bG, bH, bI, y, z, bJ, bK, ai, bL, I, bM, h, A int32
	var k, bN, J, bO, bP, bQ, bR, bS, K, bT, bU, bV, L, aj, ak, bW int32
	var bX, bY, bZ, b0, b1, b2, al, b3, b4, am, N, an, ao, ap, b5, O int32
	var aq, b6, ar, b7, B, P, b8, as, b9, at, au, ca, cb, cc, av, aw int32
	var cd, ce, cf, cg, ch, ci, cj, ck, Q, cl, cm, cn, co, cp, ax, cq int32
	var cr, ay, az, aA, cs, ct, aB, C, R, l, cu, cv, cw, S, cx, cy int32
	var aC, T, aD, aE, cz, aF, cA, cB, cC, cD, cE, cF, cG, U, cH, cI int32
	var cJ, cK, cL, cM, cN, aG, cO, cP, aH, aI, aJ, D, aK, aL, cQ, aM int32
	var cR, cS, cT, cU, cV, cW, cX, cY, aN, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, n, o, p, q, r, c7, c8, c9, da, db, dc, s, dd, de, df int32
	_ = cR
	t = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	d = l0
	e = l1
	V = t
	E = t
	F = t
h:
	aY = m.G1
	if aY == 2 {
		goto i
	}
	g = t
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	c = V
l:
	a7 = m.G1
	W = 0
	if base.B2i32(a7 == W)|base.B2i32(g == W) != 0 {
		goto m
	}
	f = E
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	j = F
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	y = f
	z = j
r:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	I = d
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
v:
	h = I
	A = y
	k = z
b:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	C = h
	R = e
	l = A
z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	S = C
B:
	cx = m.G1
	cy = m.G1
	if cy != 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = aC
	aD = base.B2i32(aC == 0)
D:
	if aD != 0 {
		goto E
	}
	aE = 1
F:
	if aE != 0 {
		goto G
	}
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = aT
	e = aX
	V = aU
	E = aV
	F = aW
	goto h
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = r
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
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
	g = a4
	goto j
k:
	a6 = m.G0
	u = a6 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	c = u
	goto l
m:
	G = 0
	a8 = m.G1
	if a8 == 2 {
		goto J
	}
	Y = G
	Z = G
K:
	bf = m.G1
	if bf == 2 {
		goto L
	}
	aa = G
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	v = Y
	w = Z
O:
	bp = m.G1
	if bp == 0 {
		goto P
	}
	x = v
Q:
	br = m.G1
	ad = 0
	if base.B2i32(br == ad)|base.B2i32(aa == ad) != 0 {
		goto R
	}
	ae = x
S:
	H = ae
c:
	bu = m.G1
	if bu == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		n = d
		o = e
		p = E
		q = F
		r = 0
		goto a
	}
	f = ag
	goto n
J:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 8
	bc = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	be = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bd
	Z = be
	goto K
U:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(af))) = x
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = w
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	ag = 0
	goto d
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	aa = bl
	goto M
N:
	bn = m.G0
	ab = bn - 16
	m.G0 = ab
	bo = *(*int32)(unsafe.Add(a, _consts[86]))
	v = bo
	w = ab
	goto O
P:
	if v == 0 {
		goto V
	}
	bq = *(*int32)(unsafe.Add(a, _consts[87]))
	if bq == 0 {
		H = v
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ac
	x = ac
	goto Q
V:
	H = 28490368
	goto c
R:
	m.StepsLeft = b - 1
	bs = Fn11154(m, x)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto U
	}
	ae = bs
	goto S
T:
	m.G0 = w + 16
	ag = H
	goto d
o:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	j = base.B2i32(f == ah)
	goto p
q:
	if j != 0 {
		h = d
		A = f
		k = j
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if bH != 1 {
		h = d
		A = f
		k = j
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	y = bI
	z = c + 4
	goto r
s:
	m.StepsLeft = b - 1
	bK = Fn4318(m, y, d, z)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bL = m.G1
	if bL == ai {
		n = d
		o = e
		p = y
		q = z
		r = ai
		goto a
	}
	I = bK
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	goto v
w:
	J = 0
	bO = m.G1
	if bO == 2 {
		goto W
	}
	L = 1
	aj = J
	ak = J
X:
	bW = m.G1
	if bW == 2 {
		goto Y
	}
	al = J
Z:
	b3 = m.G1
	if b3 == 0 {
		goto aa
	}
	B = aj
	P = ak
ab:
	b8 = m.G1
	if B != 0 {
		goto ac
	}
	as = 1
ad:
	if as != 0 {
		goto ae
	}
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
e:
	co = m.G1
	if co == 1 {
		n = h
		o = e
		p = A
		q = k
		r = 2
		goto a
	}
	goto x
W:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	bU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = bT
	aj = bU
	ak = bV
	goto X
ah:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = au
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	goto e
Y:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	al = b2
	goto Z
aa:
	b4 = m.G0
	am = 16
	N = b4 - am
	m.G0 = N
	an = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+am)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if b5&128 != 0 {
		goto ai
	}
	ar = ap
aj:
	m.StepsLeft = b - 1
	b7 = Fn10813(m, ar)
	a = m.M
	b = m.StepsLeft
	B = b7
	P = N
	goto ab
ai:
	O = ao + 44
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if b6&128 != 0 {
		O = O + 28
		goto ak
	}
	ar = aq
	goto aj
ac:
	as = b8
	goto ad
ae:
	b9 = m.G1
	at = 0
	if base.B2i32(b9 == at)|base.B2i32(al == at) != 0 {
		goto al
	}
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	goto af
al:
	au = 0
	m.StepsLeft = b - 1
	Fn5071(m, 25272390, au)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ah
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	av = 16
	aw = B + av
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ce = L&7 | cd&240
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ce)
	m.G0 = P + av
	goto e
y:
	ax = h + 16
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cq&32 != 0 {
		goto ao
	}
	ay = ax
ap:
	az = e + 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cs = base.B2i32(aA&32 == 0)
	if aA&32 == 0 {
		goto aq
	}
	ct = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = ct
ar:
	C = aB
	R = cs
	l = ay
	goto z
ao:
	cr = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = cr
	goto ap
aq:
	aB = az
	goto ar
A:
	m.StepsLeft = b - 1
	cv = Fn7193(m, l, C)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		n = C
		o = R
		p = l
		q = k
		r = 3
		goto a
	}
	S = cv
	goto B
C:
	T = R
	aD = l
	goto D
E:
	aE = cx
	goto F
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 4) != 0 {
		goto as
	}
at:
	c5 = m.G1
	if c5 != 0 {
	}
	goto H
as:
	aF = 0
	cA = m.G1
	if cA == 2 {
		goto au
	}
	U = T
av:
	cH = m.G1
	if cH == 2 {
		goto aw
	}
	aG = aF
ax:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto ay
	}
	aH = U + 20
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ
	D = aI
	aK = base.B2i32(aI == aJ)
az:
	if aK != 0 {
		goto aA
	}
	aL = 1
aB:
	if aL != 0 {
		goto aC
	}
f:
	c4 = m.G1
	if c4 == 1 {
		n = S
		o = T
		p = l
		q = k
		r = 4
		goto a
	}
	goto at
au:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	U = cG
	goto av
aD:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + aN
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = D
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + aN
	goto f
aw:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aG = cN
	goto ax
ay:
	D = U
	aK = aF
	goto az
aA:
	aL = cO
	goto aB
aC:
	cQ = m.G1
	aM = 0
	if base.B2i32(cQ == aM)|base.B2i32(aG == aM) != 0 {
		goto aE
	}
aF:
	cT = m.G1
	if cT == 0 {
		goto aG
	}
aH:
	goto f
aE:
	m.StepsLeft = b - 1
	cR = Fn12523(m, D)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aD
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5708(m, D)
	a = m.M
	b = m.StepsLeft
	goto aH
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.G0 = c + 16
	m.StepsLeft = b
	return S
}
func Fn7798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, I, J, K, L, N, f, O, P, Q, R, S, T, U, h, i int32
	var o, p, j, e, q, V, W, X, Y, Z, aa, ab, r, ac, ad, k int32
	var ae, v, af, ag, c, ah, w, x, ai, aj, l, s, ak, al, am, n int32
	var t, an, ao, y, ap, b, aq, ar, z, as, A, B, at, C, D, E int32
	var F, au, av, aw, ax, ay, az, g, aA, aB, aC int32
	var G, aD, aE, H, aF, aG int64
	u = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	h = l0
	i = l1
	o = l2
	p = l3
	j = l4
	e = l5
	q = u
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	r = u
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	k = i
g:
	ae = m.G1
	v = 0
	if base.B2i32(ae == v)|base.B2i32(r == v) != 0 {
		goto h
	}
	c = j
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	l = k
	s = c
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	n = s
	t = q
m:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	b = n
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 28
	N = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	T = *(*int32)(unsafe.Add(a, uint32(f)+24))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = O
	i = U
	o = P
	p = Q
	j = R
	e = S
	q = T
	goto c
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 28
	m.StepsLeft = d
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	r = ab
	goto e
f:
	if i != 0 {
		l = i
		s = j
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h+204)))
	k = ad
	goto g
h:
	m.StepsLeft = d - 1
	af = Fn7371(m, k, 108, 24, 4)
	a = m.M
	d = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		C = k
		D = j
		E = q
		F = 0
		goto a
	}
	c = af
	goto i
j:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = G
	*(*int64)(unsafe.Add(a, uint32(c+12))) = G
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 27648
	aD = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aE
	w = h + 208
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = x
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai&32767 | aj<<15
	m.StepsLeft = d
	return c
l:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(h+204)))
	n = am
	t = al
	goto m
n:
	m.StepsLeft = d - 1
	ao = Fn7371(m, n, 35, 40, 4)
	a = m.M
	d = m.StepsLeft
	y = 1
	ap = m.G1
	if ap == y {
		C = l
		D = n
		E = t
		F = y
		goto a
	}
	b = ao
	goto o
p:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = H
	*(*int64)(unsafe.Add(a, uint32(b+12))) = H
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8960
	aF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aG
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ar & 32767
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z | as<<15
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(t)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	*(*int32)(unsafe.Add(a, uint32(b+28))) = p
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	A = h + 208
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = B
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z | at&-32768
	m.StepsLeft = d
	return b
}
func Fn8372(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bl, bm, bn, bo, bp, t, bq, br, bs, bt, c, as, at, au, bu int32
	var bv, bw, bx, by, bz, bA, h, bB, av, q, g, H, bC, aw, u, bD int32
	var I, ax, ay, d, i, bE, az, bF, aA, bG, bH, aB, bI, bJ, bK, J int32
	var bL, bM, bN, bO, bP, K, bQ, bR, bS, e, L, aC, bT, bU, bV, bW int32
	var bX, bY, bZ, N, b0, b1, b2, b3, v, b4, O, aD, b5, w, P, Q int32
	var j, b6, aE, b7, b8, R, b9, ca, aF, cb, S, T, aG, aH, aI, U int32
	var V, cc, cd, aJ, ce, aK, aL, aM, cf, cg, ch, ci, cj, ck, W, cl int32
	var cm, cn, co, cp, cq, cr, X, Y, cs, r, ct, Z, aN, aa, aO, cu int32
	var x, cv, ab, cw, cx, aP, aQ, cy, cz, cA, y, aR, cB, ac, cC, aS int32
	var aT, aU, aV, cD, ad, cE, ae, aW, aX, cF, aY, af, aZ, cG, cH, cI int32
	var cJ, cK, a0, cL, ag, z, a1, a2, cM, cN, cO, A, ah, a3, cP, a4 int32
	var cQ, s, ai, cR, aj, cS, cT, cU, cV, cW, ak, cX, cY, cZ, B, a5 int32
	var a6, c0, c1, c2, c3, c4, c5, c6, al, c7, c8, am, a7, c9, k, C int32
	var da, D, db, a8, dc, dd, a9, de, an, df, ba, dg, dh, di, bb, bc int32
	var dj, dk, dl, dm, dn, do, ao, dp, dq, dr, bd, ds, ap, dt, du, be int32
	var dv, dw, dx, dy, dz, dA, dB, l, dC, dD, dE, dF, dG, dH, dI, E int32
	var dJ, dK, dL, bf, bg, dM, bh, dN, dO, dP, bi, dQ, dR, dS, dT, aq int32
	var dU, dV, dW, dX, dY, bj, dZ, d0, d1, d2, d3, d4, ar, d5, bk, f int32
	var d6, n, o, p, d7, d8, d9, ea, eb, ec, F, ed, ee, ef int32
	_ = cd
	G = 0
	bl = m.G1
	if bl == 2 {
		goto u
	}
	c = l0
	as = l1
	at = G
	au = G
v:
	bu = m.G1
	if bu == 2 {
		goto w
	}
	h = G
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	q = as
	g = at
	H = au
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	u = H
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	d = q
	i = g
D:
	bE = m.G1
	if d != 0 {
		goto E
	}
	az = 1
F:
	if az != 0 {
		goto G
	}
H:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	cr = m.G1
	if cr == 0 {
		ar = d
		goto h
	}
	X = d
	Y = i
i:
	cs = m.G1
	if cs == 0 {
		goto M
	}
	s = X
	ai = Y
N:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
	ap = ai
P:
	dt = m.G1
	if dt|ap == 0 {
		f = s
		goto a
	}
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
R:
	ar = s
h:
	d5 = m.G1
	if d5 != 0 {
		goto S
	}
	bk = 1
T:
	f = bk
a:
	d6 = m.G1
	if d6 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	br = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bq
	as = bt
	at = br
	au = bs
	goto v
b:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = p
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = u
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	m.StepsLeft = b
	return 0
w:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	h = bA
	goto x
y:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	q = 1
	g = av
	H = av & 256
	goto z
A:
	if H != 0 {
		f = q
		goto a
	}
	aw = 0
	u = base.B2i32(c == aw) | base.B2i32(c&3 != aw)
	goto B
C:
	if u != 0 {
		X = q
		Y = g
		goto i
	}
	if g&127007 == 53274 {
		f = q
		goto a
	}
	I = g & 31
	if I != 28 {
		goto V
	}
	ay = g
W:
	d = base.B2i32(I != 7)
	i = ay
	goto D
V:
	ax = base.B2i32(g&30 != 2)
	if g&30 != 2 {
		X = I
		Y = ax
		goto i
	}
	ay = ax
	goto W
E:
	az = bE
	goto F
G:
	bF = m.G1
	aA = 0
	if base.B2i32(bF == aA)|base.B2i32(h == aA) != 0 {
		goto X
	}
Y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 1) != 0 {
		goto Z
	}
aa:
	bJ = m.G1
	if bJ == 0 {
		ar = d
		goto h
	}
	goto H
X:
	m.StepsLeft = b - 1
	Fn3962(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		n = d
		o = i
		p = 0
		goto b
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8321(m, c)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bI = m.G1
	if bI == aB {
		n = d
		o = i
		p = aB
		goto b
	}
	goto aa
I:
	J = 0
	bL = m.G1
	if bL == 2 {
		goto ab
	}
	e = c
	L = J
	aC = J
ac:
	bT = m.G1
	if bT == 2 {
		goto ad
	}
	N = J
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
	v = aC
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	Q = L
	j = v
ai:
	b6 = m.G1
	aE = 0
	if base.B2i32(b6 == aE)|base.B2i32(N == aE) != 0 {
		goto aj
	}
	R = Q
ak:
	b9 = m.G1
	if b9 == 0 {
		goto al
	}
	aH = R
	aI = j
am:
	U = aH
	V = aI
j:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(N == 1) != 0 {
		goto an
	}
c:
	co = m.G1
	if co == 1 {
		n = d
		o = i
		p = 2
		goto b
	}
	goto J
ab:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	bR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	e = bQ
	L = bS
	aC = bR
	goto ac
k:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aM
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(W))) = e
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aK
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	goto c
ad:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	N = bZ
	goto ae
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b1&31 != 1 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[23]))
	if b2 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	b3 = Fn5646(m, e)
	a = m.M
	b = m.StepsLeft
	v = base.B2i32(b3 == 0)
	goto ag
ah:
	if v != 0 {
		U = L
		V = v
		goto j
	}
	if e == 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O&31 != 26 {
		goto d
	}
	if O&127002 == 53274 {
		goto d
	}
	if O&131072 != 0 {
		goto ao
	}
	aD = 1610612736
ap:
	w = aD
aq:
	P = w & 335544320
	if P != 0 {
		U = P
		V = w
		goto j
	}
	Q = P
	j = w
	goto ai
d:
	b5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = b5
	goto aq
ao:
	aD = 1879048193
	goto ap
aj:
	m.StepsLeft = b - 1
	b7 = Fn9302(m, j)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aK = Q
		aL = j
		aM = 0
		goto k
	}
	R = b7
	goto ak
al:
	if R&67108864 != 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, _consts[88]))
	aF = ca + j&524287*20
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aF+16))))
	S = int32(uint32(j)>>19) & 255
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aF+17))))
	if uint32(T) < uint32(S) {
		goto ar
	}
	aG = T
as:
	if uint32(aG) <= uint32(cb) {
		goto c
	}
	aH = T
	aI = S
	goto am
ar:
	aG = S
	goto as
an:
	m.StepsLeft = b - 1
	cd = Fn5631(m, e)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	ce = m.G1
	if ce == aJ {
		aK = U
		aL = V
		aM = aJ
		goto k
	}
	goto c
K:
	m.StepsLeft = b - 1
	Fn8321(m, c)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		n = d
		o = i
		p = 3
		goto b
	}
	goto L
M:
	r = 0
	ct = m.G0
	Z = ct - 16
	m.G0 = Z
	if c == r {
		y = r
		goto e
	}
	if c&3 != 0 {
		y = r
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, _consts[23]))
	if aN == 0 {
		goto at
	}
	x = aN
au:
	if x != 0 {
		goto av
	}
aw:
	ab = x
l:
	m.StepsLeft = b - 1
	cw = Fn5587(m, ab)
	a = m.M
	b = m.StepsLeft
	aP = cw
ax:
	aQ = 0
	cy = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if cy == aQ {
		y = aQ
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+36)))
	y = base.B2i32(aP != cA)
e:
	m.G0 = Z + 16
	if y != 0 {
		goto ay
	}
az:
	z = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&2048 == 0 {
		f = z
		goto a
	}
	a2 = 1
	if c == 0 {
		A = a2
		goto f
	}
	if c&3 != 0 {
		A = a2
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cM&31 - 11 {
	case 0:
		A = 0
		goto f
	case 1:
		goto aA
	default:
	}
	A = 1
f:
	ah = A
aB:
	if u|ah != 0 {
		goto aC
	}
	if a1&31 != 12 {
		f = z
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cP&-2+60))))
	cQ = base.B2i32(a4&128 == 0)
	if a4&128 == 0 {
		f = z
		goto a
	}
	s = z
	ai = cQ
	goto N
aD:
	cx = *(*int32)(unsafe.Add(a, uint32(x+328)))
	aP = cx
	goto ax
at:
	m.StepsLeft = b - 1
	aa = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	if aa == 0 {
		ab = r
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if aO == 0 {
		ab = r
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	x = cu
	goto au
av:
	cv = *(*int32)(unsafe.Add(a, _consts[24]))
	if cv == 0 {
		goto aD
	}
	goto aw
ay:
	aR = 2
	cB = m.G0
	ac = cB - 16
	m.G0 = ac
	cC = *(*int32)(unsafe.Add(a, _consts[22]))
	aS = *(*int32)(unsafe.Add(a, _consts[23]))
	if aS != 0 {
		ad = aS
		goto m
	}
	m.StepsLeft = b - 1
	aT = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aT
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	if aV == aU {
		ad = aU
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	ad = cD
m:
	cE = *(*int32)(unsafe.Add(a, uint32(cC+44)))
	m.G0 = ac + 16
	if base.B2i32(cE == ad) == 0 {
		f = aR
		goto a
	}
	ae = 0
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	aX = aW + 584
	cF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cF == ae {
		ag = ae
		goto n
	}
	aY = 0
	af = aY
	aZ = aY
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if cG == 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aW+580)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+af)))
	cJ = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+36)))
	if cI == cK {
		goto o
	}
	a0 = aZ + 1
	cL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(a0) < uint32(cL) {
		af = af + 12
		aZ = a0
		goto aE
	}
	ag = ae
n:
	if ag == 0 {
		f = aR
		goto a
	}
	goto az
aF:
	ag = 1
	goto n
o:
	goto aF
aA:
	cN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN&-2+60)))
	ah = int32(uint32(cO)>>8) & 1
	goto aB
aC:
	if ah != 0 {
		goto aG
	}
	a3 = 2
aH:
	m.StepsLeft = b
	return a3
aG:
	a3 = 0
	goto aH
O:
	aj = 0
	cS = m.G1
	if cS == 2 {
		goto aI
	}
	B = c
	a5 = aj
	a6 = aj
aJ:
	c0 = m.G1
	if c0 == 2 {
		goto aK
	}
	al = aj
aL:
	c7 = m.G1
	if c7 == 0 {
		goto aM
	}
	k = a5
	C = a6
aN:
	da = m.G1
	if da == 0 {
		goto aO
	}
	D = C
aP:
	db = m.G1
	a8 = 0
	if base.B2i32(db == a8)|base.B2i32(al == a8) != 0 {
		goto aQ
	}
aR:
	dd = m.G1
	if dd == 0 {
		goto p
	}
	a9 = D
aS:
	de = m.G1
	if de != 0 {
		goto aT
	}
	an = k + 12
aU:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(al == 1) != 0 {
		goto aV
	}
p:
	dh = m.G1
	if dh == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ds = m.G1
	if ds == 1 {
		n = s
		o = ai
		p = 4
		goto b
	}
	ap = bd
	goto P
aI:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	B = cX
	a5 = cZ
	a6 = cY
	goto aJ
r:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bc
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = B
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = k
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	bd = 0
	goto q
aK:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	al = c6
	goto aL
aM:
	c8 = m.G0
	am = c8 - 16
	m.G0 = am
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a7
	m.StepsLeft = b - 1
	c9 = Fn11440(m)
	a = m.M
	b = m.StepsLeft
	k = am
	C = base.B2i32(c9 == a7)
	goto aN
aO:
	if C != 0 {
		a9 = C
		goto aS
	}
	D = k + 12
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5786(m, B, 3996, D)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bb = D
		bc = 0
		goto r
	}
	goto aR
aT:
	an = a9
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5784(m, B, 3996, an)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dg = m.G1
	if dg == ba {
		bb = an
		bc = ba
		goto r
	}
	goto p
aW:
	di = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.G0 = k + 16
	bd = base.B2i32(di == 0)
	goto q
Q:
	be = 0
	dv = m.G1
	if dv == 2 {
		goto aX
	}
	l = c
aY:
	dC = m.G1
	if dC == 2 {
		goto aZ
	}
	E = be
a0:
	dJ = m.G1
	dK = m.G1
	if dK != 0 {
		goto a1
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l)))
	bf = base.B2i32(dL&31 != 7)
a2:
	if bf != 0 {
		goto a3
	}
	bg = 1
a4:
	if bg != 0 {
		goto a5
	}
a6:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(E == 1) != 0 {
		goto a7
	}
s:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(E == 2) != 0 {
		goto a8
	}
a9:
	dT = m.G1
	if dT == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d4 = m.G1
	if d4 == 1 {
		n = s
		o = ap
		p = 5
		goto b
	}
	goto R
aX:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	l = dB
	goto aY
g:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = aq
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bj
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = l
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bj
	goto t
aZ:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	E = dI
	goto a0
a1:
	bf = be
	goto a2
a3:
	bg = dJ
	goto a4
a5:
	dM = m.G1
	bh = 0
	if base.B2i32(dM == bh)|base.B2i32(E == bh) != 0 {
		goto ba
	}
bb:
	dO = m.G1
	if dO == 0 {
		goto s
	}
	goto a6
ba:
	m.StepsLeft = b - 1
	Fn3962(m, l)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aq = 0
		goto g
	}
	goto bb
a7:
	m.StepsLeft = b - 1
	Fn8371(m, l)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dQ = m.G1
	if dQ == bi {
		aq = bi
		goto g
	}
	goto s
a8:
	m.StepsLeft = b - 1
	Fn8321(m, l)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		aq = 2
		goto g
	}
	goto a9
S:
	bk = ar
	goto T
U:
	m.StepsLeft = b
	return f
}
func Fn8433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ad, ae, af, ag, ah, q, ai, aj, ak, al, am, e, o, A, B int32
	var C, an, ao, ap, aq, ar, as, at, f, au, N, v, av, aw, ax, ay int32
	var az, r, aA, aB, aC, aD, aE, D, E, w, O, P, aF, aG, aH, aI int32
	var aJ, aK, aL, Q, aM, aN, F, R, aO, aP, aQ, G, H, aR, S, aS int32
	var aT, T, aU, aV, aW, aX, aY, aZ, a0, s, a1, a2, a3, U, a4, c int32
	var a5, V, a6, W, a7, X, d, I, a8, Y, a9, ba, g, bb, bc, bd int32
	var be, x, bf, J, K, bg, bh, n, bi, bj, bk, p, bl, bm, bn, y int32
	var bo, bp, bq, z, br, bs, Z, aa, bt, bu, bv, bw, bx, by, bz, bA int32
	var L, bB, bC, bD, bE, bF, bG, bH, bI, ab, bJ, bK, bL, bM, bN, bO int32
	var bP, ac, bQ, bR, bS, bT, bU, bV, bW, bX, h, i, j, k, l, bY int32
	var bZ, b0, b1, b2, b3, t, b4, b5, b6 int32
	u = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	e = l0
	o = l1
	A = u
	B = u
	C = u
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	f = u
h:
	au = m.G1
	N = 0
	if base.B2i32(au == N)|base.B2i32(f == N) != 0 {
		goto i
	}
	c = A
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	d = B
	I = C
l:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
n:
	ba = m.G1
	if ba == 0 {
		goto o
	}
	g = I
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
r:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
b:
	be = m.G1
	if be == 0 {
		goto t
	}
	x = e
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	K = x
w:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
y:
	n = K
c:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 4) != 0 {
		goto z
	}
	p = c
A:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 5) != 0 {
		goto B
	}
	y = d
C:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 6) != 0 {
		goto D
	}
	z = p
E:
	br = m.G1
	bs = m.G1
	if bs != 0 {
		goto F
	}
	Z = base.B2i32(y&-3 == 0)
G:
	if Z != 0 {
		goto H
	}
	aa = 1
I:
	if aa != 0 {
		goto J
	}
K:
	bX = m.G1
	if bX == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	al = *(*int32)(unsafe.Add(a, uint32(q)+16))
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = ai
	o = am
	A = aj
	B = ak
	C = al
	goto f
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = l
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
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
	f = at
	goto h
i:
	v = 0
	av = m.G1
	if av == 2 {
		goto M
	}
	D = v
	E = 28
	w = 27856384
	O = v
	P = v
N:
	aF = m.G1
	if aF == 2 {
		goto O
	}
	Q = v
P:
	aM = m.G1
	if aM == 0 {
		goto Q
	}
	G = O
	H = P
R:
	aR = m.G1
	S = 0
	if base.B2i32(aR == S)|base.B2i32(Q == S) != 0 {
		goto S
	}
	T = w
T:
	aU = m.G1
	if aU == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = m.G1
	if a4 == 1 {
		h = e
		i = A
		j = B
		k = C
		l = 0
		goto a
	}
	c = U
	goto j
M:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	D = aA
	E = aB
	w = aC
	O = aE
	P = aD
	goto N
V:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = G
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 20
	U = 0
	goto d
O:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	Q = aL
	goto P
Q:
	aN = m.G0
	F = aN - 16
	m.G0 = F
	m.StepsLeft = b - 1
	R = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = R
	aO = *(*int32)(unsafe.Add(a, uint32(R+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+328)))
	G = aQ
	H = F
	goto R
S:
	m.StepsLeft = b - 1
	aS = Fn5618(m, G, D, E, w)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto V
	}
	T = aS
	goto T
U:
	m.G0 = H + 16
	U = T
	goto d
k:
	V = c + 20
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	W = a6 & 1
	if W != 0 {
		goto W
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	X = a7
X:
	d = X
	I = W
	goto l
W:
	X = V
	goto X
m:
	m.StepsLeft = b - 1
	Fn8321(m, c)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a9 = m.G1
	if a9 == Y {
		h = e
		i = c
		j = d
		k = I
		l = Y
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = e
	g = base.B2i32(e == 0)
	goto p
q:
	if g != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5611(m, c, e)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		h = e
		i = c
		j = d
		k = g
		l = 2
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = o
	x = base.B2i32(o == 0)
	goto u
v:
	if x != 0 {
		n = x
		goto c
	}
	J = o & 3
	if J != 0 {
		n = J
		goto c
	}
	K = J
	goto w
x:
	m.StepsLeft = b - 1
	Fn5611(m, c, o)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		h = K
		i = c
		j = d
		k = g
		l = 3
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	bj = Fn8411(m, c, d, 4020)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = n
		i = c
		j = d
		k = g
		l = 4
		goto a
	}
	p = bj
	goto A
B:
	m.StepsLeft = b - 1
	bm = Fn3992(m, p)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		h = n
		i = p
		j = d
		k = g
		l = 5
		goto a
	}
	y = bm
	goto C
D:
	m.StepsLeft = b - 1
	bp = Fn3992(m, p)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		h = n
		i = p
		j = y
		k = g
		l = 6
		goto a
	}
	z = bp
	goto E
F:
	Z = n
	goto G
H:
	aa = br
	goto I
J:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	goto K
Y:
	bu = m.G1
	if bu == 2 {
		goto ab
	}
	L = z
ac:
	bB = m.G1
	bC = m.G1
	if bC == 2 {
		goto ad
	}
	ab = 0
ae:
	if base.B2i32(bB == 0)|base.B2i32(ab == 0) != 0 {
		goto af
	}
ag:
	bK = m.G1
	if bK == 0 {
		goto ah
	}
ai:
	bV = m.G1
	if bV == 1 {
		h = n
		i = z
		j = y
		k = g
		l = 7
		goto a
	}
	goto Z
ab:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	L = bA
	goto ac
aj:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + ac
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = L
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + ac
	goto ai
ad:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ab = bI
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5239(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto aj
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b
	return z
}
func Fn8469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, U, V, W, X, Y, d, Z, aa, ab, ac, ad, A, o, c, e int32
	var B, ae, af, ag, ah, ai, aj, ak, C, al, am, D, p, f, an, ao int32
	var q, r, E, j, ap, F, g, k, aq, G, s, ar, H, t, u, v int32
	var w, as, I, at, au, x, J, av, K, L, N, aw, y, O, ax, ay int32
	var az, aA, z, P, h, l, Q, aB, aC, aD, aE, R, S, T, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, i, aO, aP, aQ int32
	n = 0
	U = m.G1
	if U == 2 {
		goto f
	}
	A = l0
	o = l1
	c = l2
	e = n
	B = n
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	C = n
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	p = A
	f = B
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	u = p
	v = o
	w = e
m:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(C == I) != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
	x = v
	J = w
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = Z
	o = aa
	c = ab
	e = ad
	B = ac
	goto g
s:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
	m.StepsLeft = b
	return 0
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	C = ak
	goto i
j:
	am = m.G0
	D = am - 16
	m.G0 = D
	p = base.B2i32(c == 0)
	f = D
	goto k
l:
	if p != 0 {
		j = e
		goto b
	}
	if c&3 != 0 {
		j = e
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&31 != 12 {
		j = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 27856960 {
		x = o
		J = q
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if E != 0 {
		r = E
		goto t
	}
	j = q
b:
	ap = *(*int32)(unsafe.Add(a, _consts[17]))
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	g = c + 4
a:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto u
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aq&8220 != 0 {
		goto v
	}
	H = k
w:
	t = H
x:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	u = ap
	v = t
	w = j
	goto m
c:
	switch c {
	case 0:
		g = 28506244
		goto a
	default:
	case 2:
		goto y
	case 6:
		goto z
	}
	if c&1 != 0 {
		goto A
	}
	F = 28507740
B:
	g = F
	goto a
z:
	g = 28506240
	goto a
y:
	g = 28506236
	goto a
A:
	F = 28506172
	goto B
u:
	t = 0
	goto x
v:
	G = k
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(G+20)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if ar&8220 != 0 {
		G = s
		goto C
	}
	H = s
	goto w
n:
	m.StepsLeft = b - 1
	Fn5041(m, u, 25350469, f)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto s
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	K = 20
	L = c + K
	N = *(*int32)(unsafe.Add(a, uint32(x+K)))
	if J&1 == 0 {
		goto D
	}
	y = L
E:
	O = *(*int32)(unsafe.Add(a, _consts[55]))
	if O != 0 {
		goto F
	}
G:
	aA = *(*int32)(unsafe.Add(a, uint32(N+120)))
	if aA != 10 {
		goto d
	}
	z = N + 108
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if P == z {
		goto d
	}
	h = P
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = h - 8
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if aB != aC {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h-4)))
	aE = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if aD != aE {
		goto e
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(h+R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	*(*int32)(unsafe.Add(a, uint32(l+R))) = S
	m.StepsLeft = b - 1
	Fn5805(m, Q, 16)
	a = m.M
	b = m.StepsLeft
e:
	if l != z {
		h = l
		goto H
	}
d:
	T = *(*int32)(unsafe.Add(a, _consts[55]))
	if T != 0 {
		goto I
	}
J:
	m.G0 = f + 16
	m.StepsLeft = b
	return x
D:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	y = aw
	goto E
F:
	ax = *(*int32)(unsafe.Add(a, uint32(O+28)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+320))) = uint8(az)
	goto G
I:
	aF = *(*int32)(unsafe.Add(a, uint32(T+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+320))) = uint8(aH)
	goto J
}
func Fn8515(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	e := m.StepsLeft
	a := m.M
	var o, p, q, r, s, t, j, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H, I, J, k, K, L, N, b, ay, O, az, P int64
	var aA, Q, aB, R, aC, S, aD, T, aE, l, U, f, V, W, g, X int64
	var d, Y, Z, h, aa, ab, ac, ad, i, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, c, n, ax int32
	o = *(*int64)(unsafe.Add(a, uint32(l0)))
	p = o ^ 7816392313619706465
	q = o ^ 8317987319222330741
	aw = l2 & -8
	c = l1 + aw
	r = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	s = r ^ 8387220255154660723
	t = r ^ 7237128888997146477
	if aw != 0 {
		goto g
	}
	k = t
	K = p
	L = q
	N = s
h:
	b = base.I64_extend_i32_u(l2) << 56
	switch l2&7 - 1 {
	case 0:
		T = b
		goto a
	case 1:
		S = b
		goto b
	case 2:
		R = b
		goto c
	case 3:
		Q = b
		goto d
	case 4:
		P = b
		goto e
	case 5:
		O = b
		goto f
	case 6:
		goto i
	default:
		l = b
	}
j:
	U = l ^ N
	f = 16
	V = K + U
	W = base.I64_rotl(U, f) ^ V
	g = 21
	X = k + L
	d = 32
	Y = W + base.I64_rotl(X, d)
	Z = base.I64_rotl(W, g) ^ Y
	h = 13
	aa = X ^ base.I64_rotl(k, h)
	ab = V + aa
	ac = base.I64_rotl(ab, d) ^ 255 + Z
	ad = base.I64_rotl(Z, f) ^ ac
	i = 17
	ae = ab ^ base.I64_rotl(aa, i)
	af = ae + (l ^ Y)
	ag = base.I64_rotl(af, d) + ad
	ah = base.I64_rotl(ad, g) ^ ag
	ai = af ^ base.I64_rotl(ae, h)
	aj = ai + ac
	ak = base.I64_rotl(aj, d) + ah
	al = base.I64_rotl(ah, f) ^ ak
	am = base.I64_rotl(ai, i) ^ aj
	an = am + ag
	ao = base.I64_rotl(an, d) + al
	ap = base.I64_rotl(al, g) ^ ao
	aq = base.I64_rotl(am, h) ^ an
	ar = aq + ak
	as = base.I64_rotl(ar, d) + ap
	at = base.I64_rotl(aq, i) ^ ar
	au = base.I64_rotl(at, h) ^ (at + ao)
	av = au + as
	m.StepsLeft = e
	return base.I64_rotl(base.I64_rotl(ap, f)^as, g) ^ base.I64_rotl(au, i) ^ base.I64_rotl(av, d) ^ av
g:
	n = l1
	j = t
	u = p
	v = q
	w = s
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	x = *(*int64)(unsafe.Add(a, uint32(n)))
	y = x ^ w
	z = y + u
	A = j + v
	B = A ^ base.I64_rotl(j, int64(13))
	C = z + B
	D = C ^ base.I64_rotl(B, int64(17))
	E = base.I64_rotl(y, int64(16)) ^ z
	F = 32
	G = E + base.I64_rotl(A, F)
	H = base.I64_rotl(E, int64(21)) ^ G
	I = base.I64_rotl(C, F)
	J = x ^ G
	ax = n + 8
	if ax != c {
		n = ax
		j = D
		u = I
		v = J
		w = H
		goto k
	}
	k = D
	K = I
	L = J
	N = H
	goto h
a:
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = T | aE
	goto j
b:
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	T = aD<<8 | S
	goto a
c:
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	S = aC<<16 | R
	goto b
d:
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	R = aB<<24 | Q
	goto c
e:
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	Q = aA<<32 | P
	goto d
f:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	P = az<<40 | O
	goto e
i:
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	O = ay<<48 | b
	goto f
}
func Fn8571(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ap, aq, ar, as, at, e, au, av, aw, ax, ay, az, c, C, D int32
	var h, E, F, aA, aB, aC, aD, aE, aF, aG, i, aH, j, y, aI, aJ int32
	var G, aK, aL, aM, H, aN, l, z, A, n, aO, I, aP, aQ, aR, aS int32
	var aT, aU, aV, o, aW, aX, aY, aZ, a0, a1, a2, a3, J, a4, a5, K int32
	var a6, L, a7, a8, a9, ba, bb, N, bc, bd, be, bf, bg, O, bh, f int32
	var P, bi, p, bj, bk, bl, Q, bm, R, q, bn, bo, bp, S, bq, r int32
	var br, bs, bt, bu, bv, bw, bx, by, s, bz, bA, bB, bC, bD, bE, bF int32
	var bG, T, bH, bI, U, bJ, V, bK, bL, bM, bN, bO, W, bP, bQ, bR int32
	var bS, bT, X, bU, k, Y, bV, t, bW, bX, bY, bZ, Z, aa, b0, b1 int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, B, u int32
	var v, w, x, b2, b3, b4, b5, b6, b7, g, b8, b9, ca int32
	d = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	c = l0
	C = d
	D = d
	h = d
	E = d
	F = d
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	i = d
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	l = C
	z = D
	A = E
	n = F
i:
	aO = m.G1
	I = 0
	if base.B2i32(aO == I)|base.B2i32(i == I) != 0 {
		goto j
	}
	f = l
k:
	P = 1
	bi = m.G1
	if bi != 0 {
		goto l
	}
	p = base.B2i32(f&P == 0)
m:
	bj = m.G1
	if p|bj == 0 {
		q = f >> (uint(P) % 32)
		goto n
	}
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	R = p
p:
	q = R
n:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	r = f
r:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	k = r
t:
	Y = 1
	bV = m.G1
	if bV != 0 {
		goto u
	}
	t = base.B2i32(k&Y == 0)
v:
	bW = m.G1
	if t|bW == 0 {
		aa = k >> (uint(Y) % 32)
		goto w
	}
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
	Z = t
y:
	aa = Z
w:
	b0 = m.G1
	if b0 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = au
	C = az
	D = av
	h = aw
	E = ax
	F = ay
	goto e
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = x
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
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
	j = 0
	y = base.B2i32(c&3 == j) & base.B2i32(c != j)
	aI = base.B2i32(y == j)
	if y == j {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	G = int32(uint32(aJ) >> 31)
B:
	aK = *(*int32)(unsafe.Add(a, _consts[90]))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if aL&4064 != 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+20)))
	H = aM
D:
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	l = aN
	z = aI
	A = y
	n = aK + G
	goto i
A:
	G = j
	goto B
C:
	H = c + 16
	goto D
j:
	aP = m.G1
	if aP == 2 {
		goto E
	}
	o = l
F:
	aW = m.G1
	aX = m.G1
	if aX == 2 {
		goto G
	}
	J = 0
H:
	if base.B2i32(aW == 0)|base.B2i32(J == 0) != 0 {
		goto I
	}
	K = o
J:
	a6 = m.G1
	if a6 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = m.G1
	if bh == 1 {
		u = l
		v = z
		w = h
		x = 0
		goto a
	}
	f = O
	goto k
E:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	o = aV
	goto F
L:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + N
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = o
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + N
	O = 0
	goto b
G:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	J = a3
	goto H
I:
	m.StepsLeft = b - 1
	a4 = Fn5939(m, o, 2887)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto L
	}
	K = a4
	goto J
K:
	L = 1
	O = K<<(uint(L)%32) | L
	goto b
l:
	p = z
	goto m
o:
	m.StepsLeft = b - 1
	bl = Fn7412(m, f)
	a = m.M
	b = m.StepsLeft
	Q = 1
	bm = m.G1
	if bm == Q {
		u = f
		v = p
		w = h
		x = Q
		goto a
	}
	R = bl
	goto p
q:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if bo&4064 != 0 {
		goto M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+20)))
	S = bp
N:
	bq = *(*int32)(unsafe.Add(a, uint32(S+4)))
	r = bq
	goto r
M:
	S = c + 16
	goto N
s:
	bs = m.G1
	if bs == 2 {
		goto O
	}
	s = r
P:
	bz = m.G1
	bA = m.G1
	if bA == 2 {
		goto Q
	}
	T = 0
R:
	if base.B2i32(bz == 0)|base.B2i32(T == 0) != 0 {
		goto S
	}
	U = s
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bU = m.G1
	if bU == 1 {
		u = r
		v = q
		w = h
		x = 2
		goto a
	}
	k = X
	goto t
O:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	s = by
	goto P
V:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + W
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = s
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + W
	X = 0
	goto c
Q:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	T = bG
	goto R
S:
	m.StepsLeft = b - 1
	bH = Fn5939(m, s, 2887)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto V
	}
	U = bH
	goto T
U:
	V = 1
	X = U<<(uint(V)%32) | V
	goto c
u:
	t = h
	goto v
x:
	m.StepsLeft = b - 1
	bY = Fn7412(m, k)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		u = k
		v = q
		w = t
		x = 3
		goto a
	}
	Z = bY
	goto y
z:
	if A != 0 {
		goto W
	}
	ab = 0
X:
	ac = n + q
	ad = int32(uint32(ac*-862048943)>>15) | ac*1520566272 ^ n
	ae = int32(uint32(ad*461845907)>>21) | ad*967612416
	af = ae + aa
	ag = int32(uint32(af*-862048943)>>15) | af*1520566272 ^ ae
	ah = int32(uint32(ag*461845907)>>21) | ag*967612416
	ai = ah + ab
	aj = int32(uint32(ai*-862048943)>>15) | ai*1520566272 ^ ah
	ak = int32(uint32(aj*461845907)>>21) | aj*967612416
	al = 16
	am = (int32(uint32(ak)>>(uint(al)%32)) ^ ak) * -2048144789
	an = (int32(uint32(am)>>13) ^ am) * -1028477387
	ao = int32(uint32(an)>>(uint(al)%32)) ^ an
	B = 1
	m.StepsLeft = b
	return (int32(uint32(ao)>>(uint(B)%32))&1073741824|ao&1073741823)<<(uint(B)%32) | B
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = int32(uint32(b1)>>7) & 16777216
	goto X
}
func Fn8768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a0, a1, a2, a3, a4, e, a5, a6, a7, a8, a9, ba, bb, bc, f int32
	var x, d, A, an, ao, ap, B, bd, be, bf, bg, bh, bi, bj, i, bk int32
	var bl, S, bm, aq, C, l, D, bn, ar, T, bo, bp, bq, br, bs, n int32
	var bt, bu, bv, bw, bx, by, U, E, F, G, as, at, bz, bA, bB, bC int32
	var bD, bE, bF, V, bG, bH, W, au, bI, bJ, bK, H, I, X, bL, av int32
	var aw, bM, bN, g, bO, bP, ax, J, K, Y, bQ, ay, az, aA, bR, aB int32
	var aC, aD, aE, bS, aF, bT, bU, aG, aH, aI, aJ, bV, bW, bX, bY, bZ int32
	var b0, o, b1, b2, b3, aK, b4, c, b5, aL, aM, j, b6, aN, b7, aO int32
	var b8, p, b9, aP, ca, aQ, cb, cc, cd, ce, cf, L, cg, ch, ci, cj int32
	var N, Z, aa, aR, ck, cl, cm, cn, co, cp, cq, aS, cr, cs, ab, ct int32
	var aT, cu, cv, aU, cw, cx, cy, cz, cA, cB, cC, O, cD, cE, cF, aV int32
	var cG, P, cH, cI, cJ, k, cK, Q, cL, ac, ad, cM, cN, ae, cO, af int32
	var ag, cP, cQ, cR, cS, cT, cU, y, cV, cW, cX, cY, cZ, R, ah, ai int32
	var aj, ak, c0, c1, c2, c3, c4, c5, c6, al, c7, aW, c8, c9, am, da int32
	var aX, db, dc, aY, aZ, dd, de, df, dg, dh, di, z, dj, dk, dl, dm int32
	var dn, q, r, s, t, u, v, do, dp, dq, dr, ds, dt, h, du, dv int32
	var dw int32
	w = 0
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	f = l0
	x = l1
	d = l2
	A = l3
	an = w
	ao = w
	ap = w
	B = w
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	i = w
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	C = an
	l = ao
	D = ap
m:
	bn = m.G1
	ar = 0
	if base.B2i32(bn == ar)|base.B2i32(i == ar) != 0 {
		goto n
	}
	c = C
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	j = D
q:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	p = B
s:
	b9 = m.G1
	if p != 0 {
		goto t
	}
	aP = 1
u:
	if aP != 0 {
		goto v
	}
	af = f
	ag = d
w:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 5) != 0 {
		goto x
	}
y:
	dn = m.G1
	if dn == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 32
	a4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = a5
	x = bc
	d = a6
	A = a7
	an = a9
	ao = a8
	ap = ba
	B = bb
	goto i
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = v
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = u
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 32
	m.StepsLeft = b
	return 0
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	i = bj
	goto k
l:
	bl = m.G0
	S = bl - 96
	m.G0 = S
	bm = *(*int32)(unsafe.Add(a, _consts[91]))
	aq = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(S))) = aq
	C = bm
	l = S
	D = aq
	goto m
n:
	T = 0
	bo = m.G1
	if bo == 2 {
		goto A
	}
	U = D
	E = C
	F = 6
	G = 424
	as = T
	at = T
B:
	bz = m.G1
	if bz == 2 {
		goto C
	}
	V = T
D:
	bG = m.G1
	if bG == 0 {
		goto E
	}
	H = U
	I = as
	X = at
F:
	bL = m.G1
	av = 0
	if base.B2i32(bL == av)|base.B2i32(V == av) != 0 {
		goto G
	}
	g = H
H:
	bO = m.G1
	bP = m.G1
	if bP != 0 {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if g&3 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J&31 != 26 {
		goto b
	}
	if J&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J & -131078
	az = J
	aA = ax
J:
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	aB = az
	aC = aA
	aD = base.B2i32(bR&64 == 0)
K:
	if aD != 0 {
		goto L
	}
	aE = 1
M:
	if aE != 0 {
		goto N
	}
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		q = f
		r = d
		s = C
		t = D
		u = B
		v = 0
		goto a
	}
	c = aK
	goto o
A:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+20))
	by = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = bt
	E = by
	F = bu
	G = bv
	as = bw
	at = bx
	goto B
d:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aJ
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = X
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 24
	aK = 0
	goto c
C:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	V = bF
	goto D
E:
	bH = m.G0
	W = bH - 16
	m.G0 = W
	au = 12
	bI = *(*int32)(unsafe.Add(a, uint32(U+28)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+au)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+328)))
	H = bK
	I = W
	X = W + au
	goto F
G:
	aw = 1
	m.StepsLeft = b - 1
	bM = Fn5604(m, H, E, F, aw, G, X)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aw {
		aG = H
		aH = F
		aI = G
		aJ = 0
		goto d
	}
	g = bM
	goto H
I:
	aB = F
	aC = G
	aD = E
	goto K
b:
	K = int32(uint32(ax-12) >> 2)
	Y = 127
	bQ = base.B2i32(uint32(K) < uint32(Y))
	if uint32(K) < uint32(Y) {
		goto Q
	}
	ay = Y
R:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ay<<19 | 1610612736
	az = bQ
	aA = K
	goto J
Q:
	ay = K
	goto R
L:
	aE = bO
	goto M
N:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(V == 1) != 0 {
		goto S
	}
T:
	goto O
S:
	m.StepsLeft = b - 1
	Fn5605(m, g)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bT = m.G1
	if bT == aF {
		aG = g
		aH = aB
		aI = aC
		aJ = aF
		goto d
	}
	goto T
P:
	m.G0 = I + 16
	aK = g
	goto c
p:
	aL = c + 12
	aM = 0
	base.MemoryFill(m, aL, aM, int32(408))
	base.MemoryFill(m, l, aM, int32(90))
	j = aL
	goto q
r:
	aN = 0
	m.StepsLeft = b - 1
	b7 = Fn8766(m, c, f, x, d, A, l, aN, aN)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b8 = m.G1
	if b8 == aO {
		q = f
		r = d
		s = c
		t = j
		u = B
		v = aO
		goto a
	}
	p = b7
	goto s
t:
	aP = b9
	goto u
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	P = f
V:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
	k = d
X:
	cK = m.G1
	if cK == 0 {
		goto Y
	}
	Q = P
Z:
	cL = m.G1
	if cL == 0 {
		goto aa
	}
	ad = Q
ab:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(i == 4) != 0 {
		goto ac
	}
ad:
	ae = ad
e:
	cO = m.G1
	if cO == 0 {
		goto ae
	}
	af = ae
	ag = k
	goto w
U:
	aQ = 0
	cb = m.G1
	if cb == 2 {
		goto af
	}
	N = f
	Z = x
	aa = d
	aR = aQ
ag:
	ck = m.G1
	if ck == 2 {
		goto ah
	}
	aS = aQ
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	ab = aR
ak:
	ct = m.G1
	aT = 0
	if base.B2i32(ct == aT)|base.B2i32(aS == aT) != 0 {
		goto al
	}
	aU = N
am:
	cw = m.G1
	if cw == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cG = m.G1
	if cG == 1 {
		q = f
		r = d
		s = c
		t = j
		u = p
		v = 2
		goto a
	}
	P = aV
	goto V
af:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 16
	cf = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(L)))
	ch = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cg
	Z = ch
	aa = ci
	aR = cj
	goto ag
ao:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ab
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	aV = 0
	goto f
ah:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aS = cq
	goto ai
aj:
	cs = *(*int32)(unsafe.Add(a, _consts[21]))
	ab = cs
	goto ak
al:
	m.StepsLeft = b - 1
	cu = Fn9478(m, ab, N, Z, aa)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto ao
	}
	aU = cu
	goto am
an:
	aV = aU
	goto f
W:
	m.StepsLeft = b - 1
	cI = Fn9477(m, P)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		q = P
		r = d
		s = c
		t = j
		u = p
		v = 3
		goto a
	}
	k = cI
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	Q = base.B2i32(k == 0)
	goto Z
aa:
	if Q != 0 {
		ae = Q
		goto e
	}
	ac = k & 3
	if ac != 0 {
		ae = ac
		goto e
	}
	ad = ac
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5611(m, c, k)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		q = ad
		r = k
		s = c
		t = j
		u = p
		v = 4
		goto a
	}
	goto ad
ae:
	m.G0 = l + 96
	m.StepsLeft = b
	return c
x:
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	R = af
	ah = x
	ai = ag
	aj = A
	ak = l
aq:
	c0 = m.G1
	if c0 == 2 {
		goto ar
	}
	al = 0
as:
	c7 = m.G1
	aW = 0
	if base.B2i32(c7 == aW)|base.B2i32(al == aW) != 0 {
		goto at
	}
	am = R
au:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(al == 1) != 0 {
		goto av
	}
aw:
	dc = m.G1
	if dc == 0 {
		goto ax
	}
ay:
	dm = m.G1
	if dm == 1 {
		q = af
		r = ag
		s = c
		t = j
		u = p
		v = 5
		goto a
	}
	goto y
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 20
	cU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	R = cV
	ah = cW
	ai = cX
	aj = cY
	ak = cZ
	goto aq
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aZ
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ak
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	goto ay
ar:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	al = c6
	goto as
at:
	m.StepsLeft = b - 1
	c8 = Fn8759(m, R, ah, ai, aj, ak)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aY = R
		aZ = 0
		goto g
	}
	am = c8
	goto au
av:
	m.StepsLeft = b - 1
	Fn5215(m, am)
	a = m.M
	b = m.StepsLeft
	aX = 1
	db = m.G1
	if db == aX {
		aY = am
		aZ = aX
		goto g
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bf, bg, bh, bi, bj, e, bk, bl, bm, bn, bo, bp, bq, j, w int32
	var k, N, an, ao, ap, br, bs, bt, bu, bv, bw, bx, f, by, bz, O int32
	var bA, aq, x, l, P, bB, ar, Q, bC, bD, bE, bF, bG, n, bH, bI int32
	var bJ, bK, bL, bM, R, y, z, A, as, at, bN, bO, bP, bQ, bR, bS int32
	var bT, S, bU, bV, T, au, bW, bX, bY, B, C, U, bZ, av, aw, b0 int32
	var b1, d, b2, b3, ax, D, E, V, b4, ay, az, aA, b5, aB, aC, aD int32
	var aE, b6, aF, b7, b8, aG, aH, aI, aJ, b9, ca, cb, cc, cd, ce, o int32
	var cf, cg, ch, aK, ci, g, cj, aL, ck, aM, cl, F, cm, cn, co, cp int32
	var cq, W, cr, cs, ct, G, X, aN, cu, cv, cw, cx, cy, cz, cA, aO int32
	var cB, cC, Y, cD, aP, aQ, cE, cF, aR, cG, cH, cI, cJ, cK, cL, cM int32
	var Z, cN, cO, cP, aS, aT, cQ, aU, c, cR, cS, cT, aa, cU, ab, cV int32
	var aV, cW, cX, aW, cY, u, p, cZ, aX, c0, c1, c2, c3, c4, aY, c5 int32
	var c6, H, aZ, c7, ac, c8, c9, da, db, dc, dd, de, df, a0, dg, dh int32
	var ad, di, a1, dj, dk, ae, dl, dm, dn, do, dp, dq, a2, dr, ds, dt int32
	var a3, du, I, dv, dw, dx, af, dy, ag, dz, dA, dB, dC, dD, ah, dE int32
	var dF, dG, h, a4, a5, dH, dI, dJ, dK, dL, dM, dN, ai, dO, dP, a6 int32
	var aj, J, dQ, dR, K, dS, a7, dT, dU, ak, dV, dW, L, dX, a8, dY int32
	var dZ, al, d0, a9, ba, bb, bc, d1, d2, d3, d4, d5, d6, am, d7, d8 int32
	var d9, ea, eb, bd, be, ec, q, r, s, t, ed, ee, ef, eg, eh, ei int32
	var i, ej, ek, el int32
	v = 0
	bf = m.G1
	if bf == 2 {
		goto k
	}
	j = l0
	w = l1
	k = l2
	N = l3
	an = v
	ao = v
	ap = v
l:
	br = m.G1
	if br == 2 {
		goto m
	}
	f = v
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	x = an
	l = ao
	P = ap
p:
	bB = m.G1
	ar = 0
	if base.B2i32(bB == ar)|base.B2i32(f == ar) != 0 {
		goto q
	}
	g = x
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
t:
	ck = m.G1
	if j != 0 {
		goto u
	}
	aM = 1
v:
	if aM != 0 {
		goto w
	}
	c = j
x:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	aa = k
z:
	cU = m.G1
	if cU != 0 {
		goto A
	}
	ab = base.B2i32(aa == 0)
B:
	cV = m.G1
	if cV == 0 {
		goto C
	}
	u = ab
	p = g
D:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	I = c
F:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	af = I
H:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
J:
	eb = m.G1
	if eb != 0 {
		goto K
	}
	bd = 2
L:
	be = bd
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 28
	bj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = bk
	w = bq
	k = bl
	N = bm
	an = bn
	ao = bo
	ap = bp
	goto l
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = t
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = P
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 28
	m.StepsLeft = b
	return 0
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	f = bx
	goto n
o:
	bz = m.G0
	O = bz - 96
	m.G0 = O
	bA = *(*int32)(unsafe.Add(a, _consts[91]))
	aq = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	x = bA
	l = O
	P = aq
	goto p
q:
	Q = 0
	bC = m.G1
	if bC == 2 {
		goto O
	}
	R = P
	y = x
	z = 6
	A = 424
	as = Q
	at = Q
P:
	bN = m.G1
	if bN == 2 {
		goto Q
	}
	S = Q
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
	B = R
	C = as
	U = at
T:
	bZ = m.G1
	av = 0
	if base.B2i32(bZ == av)|base.B2i32(S == av) != 0 {
		goto U
	}
	d = B
V:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto W
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if d&3 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&31 != 26 {
		goto b
	}
	if D&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D & -131078
	az = D
	aA = ax
X:
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	aB = az
	aC = aA
	aD = base.B2i32(b5&64 == 0)
Y:
	if aD != 0 {
		goto Z
	}
	aE = 1
aa:
	if aE != 0 {
		goto ab
	}
ac:
	b8 = m.G1
	if b8 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ci = m.G1
	if ci == 1 {
		q = j
		r = k
		s = x
		t = 0
		goto a
	}
	g = aK
	goto r
O:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = bH
	y = bM
	z = bI
	A = bJ
	as = bK
	at = bL
	goto P
d:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aJ
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = U
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 24
	aK = 0
	goto c
Q:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	S = bT
	goto R
S:
	bV = m.G0
	T = bV - 16
	m.G0 = T
	au = 12
	bW = *(*int32)(unsafe.Add(a, uint32(R+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+au)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+328)))
	B = bY
	C = T
	U = T + au
	goto T
U:
	aw = 1
	m.StepsLeft = b - 1
	b0 = Fn5604(m, B, y, z, aw, A, U)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aw {
		aG = B
		aH = z
		aI = A
		aJ = 0
		goto d
	}
	d = b0
	goto V
W:
	aB = z
	aC = A
	aD = y
	goto Y
b:
	E = int32(uint32(ax-12) >> 2)
	V = 127
	b4 = base.B2i32(uint32(E) < uint32(V))
	if uint32(E) < uint32(V) {
		goto ae
	}
	ay = V
af:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ay<<19 | 1610612736
	az = b4
	aA = E
	goto X
ae:
	ay = E
	goto af
Z:
	aE = b2
	goto aa
ab:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(S == 1) != 0 {
		goto ag
	}
ah:
	goto ac
ag:
	m.StepsLeft = b - 1
	Fn5605(m, d)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b7 = m.G1
	if b7 == aF {
		aG = d
		aH = aB
		aI = aC
		aJ = aF
		goto d
	}
	goto ah
ad:
	m.G0 = C + 16
	aK = d
	goto c
s:
	aL = 0
	base.MemoryFill(m, g+12, aL, int32(408))
	base.MemoryFill(m, l, aL, int32(90))
	goto t
u:
	aM = ck
	goto v
w:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 1) != 0 {
		goto ai
	}
	aU = j
aj:
	c = aU
	goto x
ai:
	F = 0
	cm = m.G1
	if cm == 2 {
		goto ak
	}
	G = F
	X = F
	aN = F
al:
	cu = m.G1
	if cu == 2 {
		goto am
	}
	aO = F
an:
	cB = m.G1
	if cB == 0 {
		goto ao
	}
	Y = aN
ap:
	cD = m.G1
	aP = 0
	if base.B2i32(cD == aP)|base.B2i32(aO == aP) != 0 {
		goto aq
	}
	aR = G
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = 1
	cQ = m.G1
	if cQ == aT {
		q = j
		r = k
		s = g
		t = aT
		goto a
	}
	aU = aS
	goto aj
ak:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 12
	cq = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	cs = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(W)+8))
	G = cr
	X = cs
	aN = ct
	goto al
at:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aQ
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = G
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	aS = 0
	goto e
am:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aO = cA
	goto an
ao:
	cC = *(*int32)(unsafe.Add(a, _consts[21]))
	Y = cC
	goto ap
aq:
	aQ = 0
	m.StepsLeft = b - 1
	cE = Fn9509(m, Y, G, X, aQ)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto at
	}
	aR = cE
	goto ar
as:
	aS = aR
	goto e
y:
	m.StepsLeft = b - 1
	cS = Fn8763(m, g, c, w, l, k, N)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		q = c
		r = k
		s = g
		t = 2
		goto a
	}
	aa = cS
	goto z
A:
	ab = aa
	goto B
C:
	if ab != 0 {
		be = g
		goto M
	}
	aV = c + 16
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cW&32 != 0 {
		goto au
	}
	aW = aV
av:
	cY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	u = cY
	p = aW
	goto D
au:
	cX = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cX
	goto av
E:
	aX = 0
	c0 = m.G1
	if c0 == 2 {
		goto aw
	}
	H = c
	aZ = aX
ax:
	c7 = m.G1
	if c7 != 0 {
		goto ay
	}
	ac = 0
az:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aA
	}
	a0 = aX
aB:
	if base.B2i32(c8 == 0)|base.B2i32(a0 == 0) != 0 {
		goto aC
	}
	ad = H
aD:
	di = m.G1
	if di == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	du = m.G1
	if du == 1 {
		q = c
		r = u
		s = p
		t = 3
		goto a
	}
	I = a3
	goto F
aF:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = H
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ac
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	a3 = 0
	goto f
aw:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	H = c5
	aZ = c6
	goto ax
ay:
	ac = aZ
	goto az
aA:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	a0 = df
	goto aB
aC:
	m.StepsLeft = b - 1
	dg = Fn4566(m, H)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aF
	}
	ad = dg
	goto aD
aE:
	if ad < 0 {
		ae = ac
		goto g
	}
	a1 = ad & 16777215
	dj = *(*int32)(unsafe.Add(a, _consts[15]))
	if dj <= a1 {
		ae = 0
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a1<<4)+uint32(_consts[16])))
	ae = dk
g:
	a3 = ae
	goto f
G:
	m.StepsLeft = b - 1
	dw = Fn8759(m, p, u, I, w, l)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		q = I
		r = u
		s = p
		t = 4
		goto a
	}
	af = dw
	goto H
I:
	ag = 0
	dz = m.G1
	if dz == 2 {
		goto aG
	}
	h = af
	a4 = ag
	a5 = ag
aH:
	dH = m.G1
	if dH == 2 {
		goto aI
	}
	ai = ag
aJ:
	dO = m.G1
	if dO == 0 {
		goto aK
	}
	aj = a4
	J = a5
aL:
	dQ = m.G1
	if dQ == 0 {
		goto aM
	}
	K = aj
aN:
	dS = m.G1
	a7 = 0
	if base.B2i32(dS == a7)|base.B2i32(ai == a7) != 0 {
		goto aO
	}
	ak = K
aP:
	dV = m.G1
	if dV == 0 {
		goto aQ
	}
	L = h
aR:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ai == 1) != 0 {
		goto aS
	}
aT:
	dZ = m.G1
	if dZ == 0 {
		goto aU
	}
	al = L
h:
	d0 = m.G1
	if d0 == 0 {
		goto aV
	}
i:
	ea = m.G1
	if ea == 1 {
		q = af
		r = u
		s = p
		t = 5
		goto a
	}
	goto J
aG:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(ah)))
	dF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = dE
	a4 = dG
	a5 = dF
	goto aH
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bc
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = J
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	goto i
aI:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	ai = dN
	goto aJ
aK:
	dP = m.G0
	a6 = dP - 16
	m.G0 = a6
	aj = base.B2i32(h == 2)
	J = a6
	goto aL
aM:
	if aj != 0 {
		al = h
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, _consts[93]))
	K = dR
	goto aN
aO:
	m.StepsLeft = b - 1
	dT = Fn7603(m, h, K)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		ba = h
		bb = K
		bc = 0
		goto j
	}
	ak = dT
	goto aP
aQ:
	if ak != 0 {
		al = h
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, _consts[17]))
	L = dW
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5041(m, L, 25377151, 0)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dY = m.G1
	if dY == a8 {
		ba = L
		bb = ak
		bc = a8
		goto j
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	a9 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9+76))) = al
	m.G0 = J + 16
	goto i
K:
	bd = p
	goto L
N:
	m.G0 = l + 96
	m.StepsLeft = b
	return be
}
func Fn8823(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, av, aw, ax, ay, az, g, aA, aB, aC, aD, aE, b, p, D, Z int32
	var h, aF, aG, aH, aI, aJ, aK, aL, i, aM, aN, aa, j, aO, ab, aP int32
	var aQ, d, aR, aS, f, aT, E, aU, F, q, aV, ac, G, aW, ad, H int32
	var aX, aY, aZ, ae, af, I, ag, J, ah, ai, r, K, L, a0, N, a1 int32
	var a2, a3, a4, a5, O, a6, a7, a8, k, aj, ak, a9, ba, bb, bc, bd int32
	var be, bf, al, bg, am, bh, s, t, bi, an, P, bj, bk, e, bl, Q int32
	var ao, bm, ap, aq, bn, bo, bp, bq, br, bs, R, bt, bu, bv, ar, as int32
	var bw, at, u, v, l, bx, au, S, T, U, by, bz, w, bA, bB, bC int32
	var V, x, W, X, bD, bE, Y, bF, bG, bH, y, z, A, B, C, bI int32
	var bJ, bK, bL, bM, bN, n, bO, bP, bQ int32
	o = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	b = l0
	p = l1
	D = o
	Z = o
	h = o
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	i = o
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	j = Z
j:
	aO = m.G1
	ab = 0
	if base.B2i32(aO == ab)|base.B2i32(i == ab) != 0 {
		goto k
	}
	d = p
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	f = D
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	F = f
	q = h
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	r = b
	K = d
	L = F
r:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	at = L
t:
	u = r
	v = K
	l = at
b:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	au = u
	S = v
	T = l
	U = q
v:
	by = m.G1
	if by == 0 {
		goto w
	}
	w = au
x:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	V = w
	x = S
	W = T
	X = U
c:
	bD = m.G1
	if bD == 0 {
		goto B
	}
	Y = V
C:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	bH = m.G1
	if bH == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = aA
	p = aE
	D = aB
	Z = aC
	h = aD
	goto f
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = C
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	m.StepsLeft = c
	return 0
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	i = aL
	goto h
i:
	aN = m.G0
	aa = aN - 16
	m.G0 = aa
	j = aa
	goto j
k:
	m.StepsLeft = c - 1
	aP = Fn8727(m, b, p)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		y = b
		z = p
		A = D
		B = h
		C = 0
		goto a
	}
	d = aP
	goto l
m:
	aS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	f = base.B2i32(aS == 0)
	goto n
o:
	if f != 0 {
		au = b
		S = d
		T = f
		U = h
		goto v
	}
	if d < 0 {
		V = b
		x = d
		W = f
		X = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if E <= d {
		V = b
		x = d
		W = f
		X = E
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	F = aU & 32
	q = E
	goto p
q:
	if F == 0 {
		goto G
	}
	H = 2
	aX = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+d<<(uint(H)%32))))
	if aY < 0 {
		u = b
		v = d
		l = H
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	ae = H
	af = aZ
H:
	I = *(*int32)(unsafe.Add(a, uint32(af+d<<2)))
	ag = 0
	J = base.B2i32(I+1073741824 < ag)
	if J == ag {
		goto I
	}
	r = I
	K = J
	L = ae
	goto r
G:
	ac = 2
	G = b + 36
	aW = *(*int32)(unsafe.Add(a, uint32(G+d<<(uint(ac)%32))))
	if aW < 0 {
		u = G
		v = d
		l = ac
		goto b
	}
	ad = q << 2
	ae = ad
	af = ad + G
	goto H
I:
	ah = 1
	ai = I << (uint(ah) % 32)
	u = ai
	v = J
	l = ai | ah
	goto b
s:
	N = 0
	a1 = m.G1
	if a1 == 2 {
		goto J
	}
	k = r
	aj = N
	ak = N
K:
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	al = N
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	s = aj
	t = ak
O:
	bi = m.G1
	an = 0
	if base.B2i32(bi == an)|base.B2i32(al == an) != 0 {
		goto P
	}
	e = s
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = 1
	bw = m.G1
	if bw == as {
		y = r
		z = K
		A = L
		B = q
		C = as
		goto a
	}
	at = ar
	goto t
J:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	k = a6
	aj = a7
	ak = a8
	goto K
S:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(R))) = k
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = t
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	ar = 0
	goto d
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	al = bf
	goto M
N:
	am = k >> 31
	bh = *(*int32)(unsafe.Add(a, _consts[36]))
	s = bh
	t = am ^ k - am
	goto O
P:
	P = 1
	m.StepsLeft = c - 1
	bj = Fn4179(m, s, P, P)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == P {
		goto S
	}
	e = bj
	goto Q
R:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto T
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = t
	ap = Q
	aq = 1
U:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aq
	if k < 0 {
		goto V
	}
W:
	ar = e
	goto d
T:
	ao = Q&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	ap = ao
	aq = t
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap & -8193
	goto W
u:
	m.G0 = j + 16
	m.StepsLeft = c
	return l
w:
	bz = *(*int32)(unsafe.Add(a, _consts[17]))
	w = bz
	goto x
y:
	m.StepsLeft = c - 1
	Fn5041(m, w, 25300002, 0)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		y = w
		z = S
		A = T
		B = U
		C = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	bE = *(*int32)(unsafe.Add(a, _consts[94]))
	Y = bE
	goto C
D:
	m.StepsLeft = c - 1
	Fn5041(m, Y, 25198862, j)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		y = Y
		z = x
		A = W
		B = X
		C = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8824(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aq, ar, as, at, au, i, av, aw, ax, ay, az, b, v, C, W int32
	var f, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, X, j, aJ, Y, aK int32
	var aL, d, aM, aN, h, aO, aP, aQ, aR, Z, aa, aS, k, l, aT, aU int32
	var aV, ab, aW, D, aX, E, ac, F, ad, ae, w, G, aY, H, aZ, a0 int32
	var a1, a2, a3, I, a4, a5, a6, n, af, ag, a7, a8, a9, ba, bb, bc int32
	var bd, ah, be, ai, bf, x, y, bg, aj, J, bh, bi, e, bj, K, ak int32
	var bk, al, am, bl, bm, bn, bo, bp, bq, L, br, bs, bt, an, bu, ao int32
	var N, O, z, bv, ap, P, Q, R, bw, bx, A, by, bz, bA, S, B int32
	var T, U, bB, bC, V, bD, bE, bF, o, p, q, r, s, bG, bH, bI int32
	var bJ, bK, bL, t, bM, bN, bO int32
	u = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	b = l0
	v = l1
	C = u
	W = u
	f = u
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = u
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	j = W
j:
	aJ = m.G1
	Y = 0
	if base.B2i32(aJ == Y)|base.B2i32(g == Y) != 0 {
		goto k
	}
	d = v
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	h = C
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	k = h
	l = f
p:
	aT = m.G1
	if l&base.B2i32(aT == 0) != 0 {
		N = b
		O = d
		z = k
		goto b
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	D = b
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	w = D
	G = d
t:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	ao = k
v:
	N = w
	O = G
	z = ao
b:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	ap = N
	P = O
	Q = z
	R = l
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	A = ap
z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	bA = m.G1
	if bA == 0 {
		goto C
	}
	S = A
	B = P
	T = Q
	U = R
c:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	V = S
E:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 4) != 0 {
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
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = av
	v = az
	C = aw
	W = ax
	f = ay
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = s
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	m.StepsLeft = c
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto h
i:
	aI = m.G0
	X = aI - 16
	m.G0 = X
	j = X
	goto j
k:
	m.StepsLeft = c - 1
	aK = Fn8727(m, b, v)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		o = b
		p = v
		q = C
		r = f
		s = 0
		goto a
	}
	d = aK
	goto l
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = base.B2i32(aN == 0)
	goto n
o:
	if h != 0 {
		ap = b
		P = d
		Q = h
		R = f
		goto x
	}
	if d < 0 {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aP <= d {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aQ&32 != 0 {
		goto I
	}
	Z = b + 36
J:
	aa = 2
	aS = *(*int32)(unsafe.Add(a, uint32(Z+d<<(uint(aa)%32))))
	k = aa
	l = base.B2i32(aS < 0)
	goto p
I:
	aR = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Z = aR
	goto J
q:
	m.StepsLeft = c - 1
	aV = Fn8846(m, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aW = m.G1
	if aW == ab {
		o = b
		p = d
		q = k
		r = l
		s = ab
		goto a
	}
	D = aV
	goto r
s:
	E = *(*int32)(unsafe.Add(a, uint32(d<<3+D)))
	ac = 0
	F = base.B2i32(E+1073741824 < ac)
	if F != ac {
		w = E
		G = F
		goto t
	}
	ad = 1
	ae = E << (uint(ad) % 32)
	N = ae
	O = F
	z = ae | ad
	goto b
u:
	H = 0
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	n = w
	af = H
	ag = H
L:
	a7 = m.G1
	if a7 == 2 {
		goto M
	}
	ah = H
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	x = af
	y = ag
P:
	bg = m.G1
	aj = 0
	if base.B2i32(bg == aj)|base.B2i32(ah == aj) != 0 {
		goto Q
	}
	e = x
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		o = w
		p = G
		q = k
		r = l
		s = 2
		goto a
	}
	ao = an
	goto v
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	n = a4
	af = a5
	ag = a6
	goto L
T:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	an = 0
	goto d
M:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = bd
	goto N
O:
	ai = n >> 31
	bf = *(*int32)(unsafe.Add(a, _consts[36]))
	x = bf
	y = ai ^ n - ai
	goto P
Q:
	J = 1
	m.StepsLeft = c - 1
	bh = Fn4179(m, x, J, J)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == J {
		goto T
	}
	e = bh
	goto R
S:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K&16384 != 0 {
		goto U
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = y
	al = K
	am = 1
V:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = am
	if n < 0 {
		goto W
	}
X:
	an = e
	goto d
U:
	ak = K&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	al = ak
	am = y
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = al & -8193
	goto X
w:
	m.G0 = j + 16
	m.StepsLeft = c
	return z
y:
	bx = *(*int32)(unsafe.Add(a, _consts[17]))
	A = bx
	goto z
A:
	m.StepsLeft = c - 1
	Fn5041(m, A, 25300002, 0)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		o = A
		p = P
		q = Q
		r = R
		s = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	bC = *(*int32)(unsafe.Add(a, _consts[94]))
	V = bC
	goto E
F:
	m.StepsLeft = c - 1
	Fn5041(m, V, 25198862, j)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = V
		p = B
		q = T
		r = U
		s = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8825(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aq, ar, as, at, au, i, av, aw, ax, ay, az, b, v, C, W int32
	var f, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, X, j, aJ, Y, aK int32
	var aL, d, aM, aN, h, aO, aP, aQ, aR, Z, aa, aS, k, l, aT, aU int32
	var aV, ab, aW, D, aX, E, ac, F, ad, ae, w, G, aY, H, aZ, a0 int32
	var a1, a2, a3, I, a4, a5, a6, n, af, ag, a7, a8, a9, ba, bb, bc int32
	var bd, ah, be, ai, bf, x, y, bg, aj, J, bh, bi, e, bj, K, ak int32
	var bk, al, am, bl, bm, bn, bo, bp, bq, L, br, bs, bt, an, bu, ao int32
	var N, O, z, bv, ap, P, Q, R, bw, bx, A, by, bz, bA, S, B int32
	var T, U, bB, bC, V, bD, bE, bF, o, p, q, r, s, bG, bH, bI int32
	var bJ, bK, bL, t, bM, bN, bO int32
	u = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	b = l0
	v = l1
	C = u
	W = u
	f = u
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = u
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	j = W
j:
	aJ = m.G1
	Y = 0
	if base.B2i32(aJ == Y)|base.B2i32(g == Y) != 0 {
		goto k
	}
	d = v
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	h = C
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	k = h
	l = f
p:
	aT = m.G1
	if l&base.B2i32(aT == 0) != 0 {
		N = b
		O = d
		z = k
		goto b
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	D = b
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	w = D
	G = d
t:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	ao = k
v:
	N = w
	O = G
	z = ao
b:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	ap = N
	P = O
	Q = z
	R = l
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	A = ap
z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	bA = m.G1
	if bA == 0 {
		goto C
	}
	S = A
	B = P
	T = Q
	U = R
c:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	V = S
E:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 4) != 0 {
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
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = av
	v = az
	C = aw
	W = ax
	f = ay
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = s
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	m.StepsLeft = c
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto h
i:
	aI = m.G0
	X = aI - 16
	m.G0 = X
	j = X
	goto j
k:
	m.StepsLeft = c - 1
	aK = Fn8727(m, b, v)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		o = b
		p = v
		q = C
		r = f
		s = 0
		goto a
	}
	d = aK
	goto l
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = base.B2i32(aN == 0)
	goto n
o:
	if h != 0 {
		ap = b
		P = d
		Q = h
		R = f
		goto x
	}
	if d < 0 {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aP <= d {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aQ&32 != 0 {
		goto I
	}
	Z = b + 36
J:
	aa = 2
	aS = *(*int32)(unsafe.Add(a, uint32(Z+d<<(uint(aa)%32))))
	k = aa
	l = base.B2i32(aS < 0)
	goto p
I:
	aR = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Z = aR
	goto J
q:
	m.StepsLeft = c - 1
	aV = Fn8846(m, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aW = m.G1
	if aW == ab {
		o = b
		p = d
		q = k
		r = l
		s = ab
		goto a
	}
	D = aV
	goto r
s:
	E = *(*int32)(unsafe.Add(a, uint32(d<<3+D+4)))
	ac = 0
	F = base.B2i32(E+1073741824 < ac)
	if F != ac {
		w = E
		G = F
		goto t
	}
	ad = 1
	ae = E << (uint(ad) % 32)
	N = ae
	O = F
	z = ae | ad
	goto b
u:
	H = 0
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	n = w
	af = H
	ag = H
L:
	a7 = m.G1
	if a7 == 2 {
		goto M
	}
	ah = H
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	x = af
	y = ag
P:
	bg = m.G1
	aj = 0
	if base.B2i32(bg == aj)|base.B2i32(ah == aj) != 0 {
		goto Q
	}
	e = x
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		o = w
		p = G
		q = k
		r = l
		s = 2
		goto a
	}
	ao = an
	goto v
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	n = a4
	af = a5
	ag = a6
	goto L
T:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	an = 0
	goto d
M:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = bd
	goto N
O:
	ai = n >> 31
	bf = *(*int32)(unsafe.Add(a, _consts[36]))
	x = bf
	y = ai ^ n - ai
	goto P
Q:
	J = 1
	m.StepsLeft = c - 1
	bh = Fn4179(m, x, J, J)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == J {
		goto T
	}
	e = bh
	goto R
S:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K&16384 != 0 {
		goto U
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = y
	al = K
	am = 1
V:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = am
	if n < 0 {
		goto W
	}
X:
	an = e
	goto d
U:
	ak = K&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	al = ak
	am = y
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = al & -8193
	goto X
w:
	m.G0 = j + 16
	m.StepsLeft = c
	return z
y:
	bx = *(*int32)(unsafe.Add(a, _consts[17]))
	A = bx
	goto z
A:
	m.StepsLeft = c - 1
	Fn5041(m, A, 25300002, 0)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		o = A
		p = P
		q = Q
		r = R
		s = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	bC = *(*int32)(unsafe.Add(a, _consts[94]))
	V = bC
	goto E
F:
	m.StepsLeft = c - 1
	Fn5041(m, V, 25198862, j)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = V
		p = B
		q = T
		r = U
		s = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, h, i, q, r, d, s, j, k, D, E, t, F, G int32
	var u, v, H, l, w, x, f, e, y, I, J, z, A, K, n, B int32
	var C, g int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if int32(1)<<(uint(o)%32)&2031 == 0 {
		goto h
	}
	c = l0
	p = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
	switch p - 5 {
	case 0:
		A = 8
		goto d
	case 1:
		goto j
	case 2:
		goto k
	case 3, 4:
		goto l
	default:
		g = h
	}
b:
	m.StepsLeft = a
	return g
h:
	m.StepsLeft = a
	return 1
e:
	B = 1
	C = *(*int32)(unsafe.Add(b, uint32(n)))
	if B<<(uint(C)%32)&2031 != 0 {
		c = n
		p = C
		goto i
	}
	g = B
	goto b
d:
	K = *(*int32)(unsafe.Add(b, uint32(c+A)))
	n = K
	goto e
k:
	J = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if J&78823 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(b, uint32(c+8)))
	if z != 0 {
		n = z
		goto e
	}
	g = h
	goto b
j:
	I = *(*int32)(unsafe.Add(b, uint32(c+8)))
	if I&l1 != 0 {
		A = 24
		goto d
	}
	m.StepsLeft = a
	return 1
l:
	i = c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(i+4)))
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if int32(1)<<(uint(r)%32)&2031 == 0 {
		goto o
	}
	d = q
	s = r
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	switch s - 5 {
	case 0:
		v = 8
		goto f
	case 1:
		goto q
	case 2:
		goto r
	case 3, 4:
		goto s
	default:
		f = j
	}
c:
	e = f
a:
	if e != 0 {
		goto t
	}
	y = *(*int32)(unsafe.Add(b, uint32(i+8)))
	if y != 0 {
		i = y
		goto n
	}
	g = h
	goto b
o:
	e = 1
	goto a
g:
	w = 1
	x = *(*int32)(unsafe.Add(b, uint32(l)))
	if w<<(uint(x)%32)&2031 != 0 {
		d = l
		s = x
		goto p
	}
	f = w
	goto c
f:
	H = *(*int32)(unsafe.Add(b, uint32(d+v)))
	l = H
	goto g
r:
	G = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if G&78823 == 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(b, uint32(d+8)))
	if u != 0 {
		l = u
		goto g
	}
	f = j
	goto c
q:
	F = *(*int32)(unsafe.Add(b, uint32(d+8)))
	if F&l1 != 0 {
		v = 24
		goto f
	}
	e = 1
	goto a
s:
	k = d
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(k+4)))
	m.StepsLeft = a - 1
	E = Fn8887(m, D, l1)
	b = m.M
	a = m.StepsLeft
	if E != 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(b, uint32(k+8)))
	if t != 0 {
		k = t
		goto v
	}
	f = j
	goto c
w:
	e = 1
	goto a
u:
	e = 1
	goto a
t:
	m.StepsLeft = a
	return 1
m:
	m.StepsLeft = a
	return 1
}
func Fn9111(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aZ, a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var g, ad, h, ae, af, t, i, j, k, bd, be, bf, bg, bh, bi, bj int32
	var q, bk, ag, ah, N, r, bl, O, ai, aj, bm, u, P, f, bn, ak int32
	var al, bo, bp, bq, br, bs, am, bt, bu, v, an, bv, bw, bx, by, bz int32
	var bA, bB, ao, bC, bD, Q, bE, ap, bF, bG, aq, bH, bI, bJ, bK, bL int32
	var bM, bN, ar, bO, bP, bQ, as, bR, l, bS, at, bT, au, av, aw, n int32
	var ax, s, ay, az, bU, aA, bV, R, bW, bX, bY, w, o, p, bZ, aB int32
	var b0, b1, b2, b3, b4, x, b5, b6, b7, b8, y, S, T, aC, b9, ca int32
	var cb, cc, cd, ce, cf, aD, cg, ch, U, ci, aE, cj, ck, aF, cl, cm int32
	var cn, co, cp, cq, cr, z, cs, ct, cu, aG, aH, cv, A, cw, cx, cy int32
	var cz, aI, B, aJ, aK, aL, aM, aN, V, W, C, X, Y, Z, aa, cA int32
	var ab, aO, aP, aQ, aR, aS, aT, cB, cC, cD, cE, cF, cG, cH, aU, cI int32
	var cJ, ac, D, cK, cL, cM, cN, cO, cP, cQ, aV, cR, cS, aW, cT, aX int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, aY, c2, c3, c4, c5, c6, E, F int32
	var G, H, I, J, K, L, c7, c8, c9, da, db, dc, e, dd, de, df int32
	_ = cx
	c = 0
	aZ = m.G1
	if aZ == 2 {
		goto e
	}
	g = l0
	ad = c
	h = c
	ae = c
	af = c
	t = c
	i = c
	j = c
	k = c
f:
	bd = m.G1
	if bd == 2 {
		goto g
	}
	q = c
h:
	bk = m.G1
	if bk == 0 {
		goto i
	}
	N = ad
	r = af
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	u = N
	P = ae
	f = t
l:
	bn = m.G1
	ak = 0
	if base.B2i32(bn == ak)|base.B2i32(q == ak) != 0 {
		goto m
	}
	l = P
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	av = u
	aw = i
p:
	n = av
	ax = h
	s = aw
	ay = j
	az = k
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto r
	}
	w = ax
	o = ay
	p = az
s:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	A = w
u:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
w:
	cz = m.G1
	if cz == 0 {
		goto x
	}
	aL = n
	aM = A
	aN = s
y:
	V = aL
	W = aM
	C = l
	X = f
	Y = aN
	Z = o
	aa = p
b:
	cA = m.G1
	if cA == 0 {
		goto z
	}
	ab = V
	aO = W
	aP = C
	aQ = X
	aR = Y
	aS = Z
	aT = aa
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
C:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 36
	a3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = a4
	ad = bc
	h = bb
	ae = a5
	af = a6
	t = a7
	i = a8
	j = a9
	k = ba
	goto f
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = L
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 36
	m.StepsLeft = b
	return 0
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	q = bj
	goto h
i:
	ag = m.G0
	ah = ag - 16
	m.G0 = ah
	N = ag
	r = ah
	goto j
k:
	if g == 0 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = base.B2i32(O != 2)
	if O != 2 {
		ab = O
		aO = h
		aP = ai
		aQ = t
		aR = i
		aS = j
		aT = k
		goto A
	}
	aj = g + 8
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	u = bm
	P = ai
	f = aj
	goto l
G:
	V = N
	W = h
	C = 2
	X = t
	Y = i
	Z = j
	aa = k
	goto b
m:
	al = 0
	bo = m.G1
	if bo == 2 {
		goto H
	}
	v = u
	an = al
I:
	bv = m.G1
	if bv == 2 {
		goto J
	}
	ao = al
K:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	Q = an
M:
	bE = m.G1
	ap = 0
	if base.B2i32(bE == ap)|base.B2i32(ao == ap) != 0 {
		goto N
	}
	aq = v
O:
	bH = m.G1
	if bH == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bR = m.G1
	if bR == 1 {
		E = u
		F = h
		G = P
		H = f
		I = i
		J = j
		K = k
		L = 0
		goto a
	}
	l = as
	goto n
H:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	bu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	v = bt
	an = bu
	goto I
Q:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = v
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = Q
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 8
	as = 0
	goto c
J:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ao = bB
	goto K
L:
	bD = *(*int32)(unsafe.Add(a, _consts[54]))
	Q = bD
	goto M
N:
	m.StepsLeft = b - 1
	bF = Fn3969(m, Q, v)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Q
	}
	aq = bF
	goto O
P:
	as = aq
	goto c
o:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	bT = base.B2i32(at <= 0)
	if at <= 0 {
		V = bT
		W = h
		C = l
		X = f
		Y = i
		Z = j
		aa = k
		goto b
	}
	au = 0
	av = au
	aw = au
	goto p
r:
	aA = 4
	bV = *(*int32)(unsafe.Add(a, uint32(g+aA)))
	R = *(*int32)(unsafe.Add(a, uint32(n+bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(R+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(R+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(R+aA)))
	w = bY
	o = bW
	p = bX
	goto s
t:
	aB = 0
	b0 = m.G1
	if b0 == 2 {
		goto R
	}
	y = o
	S = p
	T = w
	aC = aB
S:
	b9 = m.G1
	if b9 == 2 {
		goto T
	}
	aD = aB
U:
	cg = m.G1
	if cg == 0 {
		goto V
	}
	U = aC
W:
	ci = m.G1
	aE = 0
	if base.B2i32(ci == aE)|base.B2i32(aD == aE) != 0 {
		goto X
	}
	aF = y
Y:
	cl = m.G1
	if cl == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = 1
	cv = m.G1
	if cv == aH {
		E = n
		F = w
		G = l
		H = f
		I = s
		J = o
		K = p
		L = aH
		goto a
	}
	A = aG
	goto u
R:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = b5
	S = b6
	T = b7
	aC = b8
	goto S
aa:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = U
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	aG = 0
	goto d
T:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aD = cf
	goto U
V:
	ch = *(*int32)(unsafe.Add(a, _consts[21]))
	U = ch
	goto W
X:
	m.StepsLeft = b - 1
	cj = Fn9478(m, U, y, S, T)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aa
	}
	aF = cj
	goto Y
Z:
	aG = aF
	goto d
v:
	m.StepsLeft = b - 1
	cx = Fn3989(m, l, A)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		E = n
		F = A
		G = l
		H = f
		I = s
		J = o
		K = p
		L = 2
		goto a
	}
	goto w
x:
	aI = n + 4
	B = s + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = base.B2i32(B < aJ)
	if B < aJ {
		n = aI
		ax = aK
		s = B
		ay = o
		az = p
		goto q
	}
	aL = aI
	aM = aK
	aN = B
	goto y
z:
	m.G0 = r + 16
	m.StepsLeft = b
	return C
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	goto C
D:
	cD = m.G1
	if cD == 2 {
		goto ab
	}
	ac = 25197962
	D = r
ac:
	cK = m.G1
	if cK == 2 {
		goto ad
	}
	aV = 0
ae:
	cR = m.G1
	if cR == 0 {
		goto af
	}
ag:
	cT = m.G1
	aX = 0
	if base.B2i32(cT == aX)|base.B2i32(aV == aX) != 0 {
		goto ah
	}
ai:
	cV = m.G1
	if cV == 0 {
		goto aj
	}
ak:
	c5 = m.G1
	if c5 == 1 {
		E = ab
		F = aO
		G = aP
		H = aQ
		I = aR
		J = aS
		K = aT
		L = 3
		goto a
	}
	goto E
ab:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(aU)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ac = cI
	D = cJ
	goto ac
al:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ac
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = D
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	goto ak
ad:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aV = cQ
	goto ae
af:
	cS = m.G0
	aW = cS - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = D
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5069(m, ac, D)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto al
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5072(m)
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
func Fn9274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bk, bl, bm, bn, bo, w, bp, bq, br, bs, d, at, x, au, bt int32
	var bu, bv, bw, bx, by, bz, e, bA, bB, av, aw, p, bC, y, c, bD int32
	var ax, z, bE, bF, bG, bH, bI, A, bJ, bK, bL, bM, B, ay, az, aA int32
	var bN, bO, bP, bQ, bR, bS, bT, R, bU, bV, S, C, D, T, bW, aB int32
	var bX, bY, E, bZ, b0, aC, aD, b1, b2, aE, b3, aF, aG, b4, aH, aI int32
	var b5, b6, b7, b8, b9, ca, F, cb, cc, cd, aJ, ce, q, cf, f, cg int32
	var G, ch, H, ci, cj, ck, cl, cm, r, cn, co, cp, cq, cr, U, I int32
	var aK, V, aL, cs, ct, cu, cv, cw, cx, cy, W, cz, aM, X, Y, Z int32
	var cA, aN, cB, cC, g, cD, aO, cE, cF, aP, aa, cG, aQ, cH, cI, aR int32
	var aS, aT, cJ, cK, cL, cM, cN, cO, s, cP, cQ, cR, aU, aV, cS, J int32
	var cT, cU, K, cV, aW, cW, cX, cY, cZ, c0, ab, c1, c2, c3, h, ac int32
	var ad, c4, c5, c6, c7, c8, c9, da, ae, db, dc, dd, aX, aY, af, aZ int32
	var a0, ag, de, a1, df, dg, ah, dh, di, ai, dj, dk, a2, dl, a3, dm int32
	var a4, a5, dn, do, dp, dq, dr, ds, aj, dt, du, dv, a6, dw, ak, dx int32
	var t, L, dy, dz, N, dA, dB, dC, dD, dE, u, dF, dG, dH, dI, dJ int32
	var al, O, a7, am, a8, dK, dL, dM, dN, dO, dP, dQ, an, dR, a9, ao int32
	var ap, aq, dS, ba, dT, dU, i, dV, bb, dW, dX, bc, ar, dY, bd, dZ int32
	var d0, be, bf, bg, d1, d2, d3, d4, d5, d6, v, d7, d8, d9, bh, ea int32
	var j, eb, P, ec, ed, ee, bi, ef, eg, bj, eh, k, l, n, o, ei int32
	var ej, ek, el, em, en, Q, eo, ep, eq int32
	_ = ef
	as = 0
	bk = m.G1
	if bk == 2 {
		goto l
	}
	d = l0
	at = l1
	x = l2
	au = as
m:
	bt = m.G1
	if bt == 2 {
		goto n
	}
	e = as
o:
	bA = m.G1
	if bA == 0 {
		goto p
	}
	y = at
	c = au
q:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(e == ax) != 0 {
		goto r
	}
	q = y
s:
	cf = m.G1
	if cf != 0 {
		goto t
	}
	f = base.B2i32(x == 0)
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	G = d
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	J = G
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	K = q
A:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	ak = K
C:
	dx = m.G1
	if dx == 0 {
		bj = ak
		goto D
	}
	t = J
	L = ak
E:
	dy = m.G1
	if dy == 0 {
		goto F
	}
G:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	j = L
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	P = f
K:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bj = j
D:
	eh = m.G1
	if eh == 0 {
		goto P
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
	w = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	br = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bp
	at = bs
	x = bq
	au = br
	goto m
a:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = o
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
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
	e = bz
	goto o
p:
	bB = m.G0
	av = bB - 32
	m.G0 = av
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	p = d + 4
b:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	y = bC
	c = av
	goto q
c:
	switch d {
	case 0:
		p = 28506244
		goto b
	default:
	case 2:
		goto Q
	case 6:
		goto R
	}
	if d&1 != 0 {
		goto S
	}
	aw = 28507740
T:
	p = aw
	goto b
R:
	p = 28506240
	goto b
Q:
	p = 28506236
	goto b
S:
	aw = 28506172
	goto T
r:
	z = 0
	bE = m.G1
	if bE == 2 {
		goto U
	}
	B = y
	ay = z
	az = z
	aA = z
V:
	bN = m.G1
	if bN == 2 {
		goto W
	}
	R = z
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	C = ay
	D = az
	T = aA
Z:
	bW = m.G1
	aB = 0
	if base.B2i32(bW == aB)|base.B2i32(R == aB) != 0 {
		goto aa
	}
	E = B
ab:
	bZ = m.G1
	b0 = m.G1
	if b0 != 0 {
		goto ac
	}
	aC = base.B2i32(E == 2)
ad:
	if aC != 0 {
		goto ae
	}
	aD = 1
af:
	if aD != 0 {
		goto ag
	}
	aG = C
ah:
	b4 = m.G1
	if b4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ce = m.G1
	if ce == 1 {
		k = d
		l = y
		n = x
		o = 0
		goto a
	}
	q = aJ
	goto s
U:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = bJ
	ay = bL
	az = bM
	aA = bK
	goto V
e:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aI
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aH
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = C
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	aJ = 0
	goto d
W:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	R = bT
	goto X
Y:
	bV = m.G0
	S = bV - 16
	m.G0 = S
	C = 2
	D = S + 15
	T = S
	goto Z
aa:
	m.StepsLeft = b - 1
	bX = Fn10564(m, B, D, 4924)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aH = B
		aI = 0
		goto e
	}
	E = bX
	goto ab
ac:
	aC = D
	goto ad
ae:
	aD = bZ
	goto af
ag:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(R == 1) != 0 {
		goto aj
	}
	aF = C
ak:
	aG = aF
	goto ah
aj:
	m.StepsLeft = b - 1
	b2 = Fn9518(m, E)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b3 = m.G1
	if b3 == aE {
		aH = E
		aI = aE
		goto e
	}
	aF = b2
	goto ak
ai:
	m.G0 = T + 16
	aJ = aG
	goto d
t:
	f = x
	goto u
v:
	if f != 0 {
		t = d
		L = q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	G = c + 16
	goto w
x:
	H = 0
	ci = m.G1
	if ci == 2 {
		goto al
	}
	U = 25303273
	I = G
	aK = H
	V = H
	aL = H
am:
	cs = m.G1
	if cs == 2 {
		goto an
	}
	W = H
ao:
	cz = m.G1
	if cz == 0 {
		goto ap
	}
	Y = aK
	Z = aL
aq:
	cA = m.G1
	aN = 0
	if base.B2i32(cA == aN)|base.B2i32(W == aN) != 0 {
		goto ar
	}
	g = Y
as:
	cD = m.G1
	if cD == 0 {
		goto at
	}
	aa = V
au:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(W == 1) != 0 {
		goto av
	}
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = 1
	cS = m.G1
	if cS == aV {
		k = G
		l = q
		n = f
		o = aV
		goto a
	}
	J = aU
	goto y
al:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	co = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	U = cn
	I = cr
	aK = co
	V = cp
	aL = cq
	goto am
g:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aT
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Z
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	aU = 0
	goto f
an:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	W = cy
	goto ao
ap:
	aM = m.G0
	X = aM - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = I
	Y = aM
	Z = X
	goto aq
ar:
	m.StepsLeft = b - 1
	cB = Fn9516(m, 120)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		aR = Y
		aS = V
		aT = 0
		goto g
	}
	g = cB
	goto as
at:
	aO = g + 16
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cE&32 != 0 {
		goto ay
	}
	aP = aO
az:
	aa = aP
	goto au
ay:
	cF = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cF
	goto az
av:
	m.StepsLeft = b - 1
	Fn9367(m, g, aa, U, I)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cH = m.G1
	if cH == aQ {
		aR = g
		aS = aa
		aT = aQ
		goto g
	}
	goto aw
ax:
	m.G0 = Z + 16
	aU = g
	goto f
z:
	cU = *(*int32)(unsafe.Add(a, _consts[95]))
	K = cU
	goto A
B:
	aW = 0
	cW = m.G1
	if cW == 2 {
		goto aA
	}
	h = J
	ac = K
	ad = aW
aB:
	c4 = m.G1
	if c4 == 2 {
		goto aC
	}
	ae = aW
aD:
	db = m.G1
	dc = m.G1
	if dc != 0 {
		goto aE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = 127
	aY = int32(uint32(dd)>>22) & aX
	af = aY
	aZ = base.B2i32(aY != aX)
aF:
	if aZ != 0 {
		goto aG
	}
	a0 = 1
aH:
	ag = 0
	de = m.G1
	if base.B2i32(de == ag)|base.B2i32(ae == ag) != 0 {
		goto aI
	}
	a1 = ag
aJ:
	if a1 != 0 {
		goto aK
	}
	ah = af
aL:
	dh = m.G1
	if dh == 0 {
		goto aM
	}
	ai = ah
aN:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(ae == 1) != 0 {
		goto aO
	}
	a3 = h
aP:
	dm = m.G1
	if dm == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dw = m.G1
	if dw == 1 {
		k = J
		l = K
		n = f
		o = 2
		goto a
	}
	ak = a6
	goto C
aA:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h = c1
	ac = c3
	ad = c2
	goto aB
i:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = a5
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = h
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a4
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	a6 = 0
	goto h
aC:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	ae = da
	goto aD
aE:
	af = ad
	aZ = ad
	goto aF
aG:
	a0 = db
	goto aH
aI:
	a1 = a0
	goto aJ
aK:
	m.StepsLeft = b - 1
	df = Fn4566(m, h)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		a4 = af
		a5 = 0
		goto i
	}
	ah = df
	goto aL
aM:
	m.StepsLeft = b - 1
	di = Fn4573(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = di
	goto aN
aO:
	m.StepsLeft = b - 1
	dk = Fn9514(m, h, ai, ac, 0, 2)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dl = m.G1
	if dl == a2 {
		a4 = ai
		a5 = a2
		goto i
	}
	a3 = dk
	goto aP
aQ:
	a6 = a3
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	goto G
H:
	N = 0
	dA = m.G1
	if dA == 2 {
		goto aR
	}
	al = 25303330
	O = c
	a7 = N
	am = N
	a8 = N
aS:
	dK = m.G1
	if dK == 2 {
		goto aT
	}
	an = N
aU:
	dR = m.G1
	if dR == 0 {
		goto aV
	}
	ap = a7
	aq = a8
aW:
	dS = m.G1
	ba = 0
	if base.B2i32(dS == ba)|base.B2i32(an == ba) != 0 {
		goto aX
	}
	i = ap
aY:
	dV = m.G1
	if dV == 0 {
		goto aZ
	}
	ar = am
a0:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(an == 1) != 0 {
		goto a1
	}
a2:
	d0 = m.G1
	if d0 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = m.G1
	if ea == 1 {
		k = t
		l = L
		n = f
		o = 3
		goto a
	}
	j = bh
	goto I
aR:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 20
	dE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	dG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	al = dF
	O = dJ
	a7 = dG
	am = dH
	a8 = dI
	goto aS
k:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bg
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aq
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	bh = 0
	goto j
aT:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	an = dQ
	goto aU
aV:
	a9 = m.G0
	ao = a9 - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = O
	ap = a9
	aq = ao
	goto aW
aX:
	m.StepsLeft = b - 1
	dT = Fn9516(m, 120)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		be = ap
		bf = am
		bg = 0
		goto k
	}
	i = dT
	goto aY
aZ:
	bb = i + 16
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if dW&32 != 0 {
		goto a4
	}
	bc = bb
a5:
	ar = bc
	goto a0
a4:
	dX = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = dX
	goto a5
a1:
	m.StepsLeft = b - 1
	Fn9367(m, i, ar, al, O)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dZ = m.G1
	if dZ == bd {
		be = i
		bf = ar
		bg = bd
		goto k
	}
	goto a2
a3:
	m.G0 = aq + 16
	bh = i
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	P = c + 24
	goto K
L:
	m.StepsLeft = b - 1
	Fn9194(m, t, 4405, P)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		k = t
		l = j
		n = P
		o = 4
		goto a
	}
	goto M
N:
	bi = 1
	m.StepsLeft = b - 1
	ef = Fn9523(m, j, 25303294, bi)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == bi {
		k = t
		l = j
		n = P
		o = 5
		goto a
	}
	goto O
P:
	m.G0 = c + 32
	m.StepsLeft = b
	return bj
}
func Fn9397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, J, K, L, N, O, f, P, Q, R, S, c, g, o, t, T int32
	var U, V, W, X, Y, Z, p, aa, ab, ac, h, ad, u, ae, af, i int32
	var ag, v, ah, ai, w, q, x, y, z, aj, A, r, j, B, e, C int32
	var ak, D, E, F, d, al, am, an, ao, k, G, l, H, I, ap, aq int32
	var ar, as, at, au, n, av, aw, ax int32
	s = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	g = l1
	o = l2
	t = s
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	p = s
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	h = t
h:
	ad = m.G1
	u = 0
	if base.B2i32(ad == u)|base.B2i32(p == u) != 0 {
		goto i
	}
	i = h
j:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(p == 1) != 0 {
		goto k
	}
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = P
	g = Q
	o = R
	t = S
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = I
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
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
	p = Z
	goto f
g:
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	h = ac
	goto h
i:
	m.StepsLeft = b - 1
	ae = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		H = h
		I = 0
		goto b
	}
	i = ae
	goto j
k:
	m.StepsLeft = b - 1
	Fn9392(m, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	ah = m.G1
	if ah == v {
		H = i
		I = v
		goto b
	}
	goto l
m:
	w = c + 16
	q = *(*int32)(unsafe.Add(a, uint32(w)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = q + x
	y = 12
	z = c + y
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aj + x
	A = *(*int32)(unsafe.Add(a, uint32(c+20)))
	r = A + q*y
	if i != -1 {
		goto o
	}
	j = 0
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r+8))) = o
	*(*int32)(unsafe.Add(a, uint32(r+4))) = g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(B) {
		goto q
	}
r:
	goto n
o:
	j = i
	goto p
q:
	e = int32(int64(A) + int64(int32(12)<<(uint(B)%32)))
	C = -1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	E = j
	F = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = E & int32(int64(C<<(uint(ak)%32))^int64(C))
	switch D {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+d<<2)))
	k = ao
a:
	if 2 <= uint32(k) {
		goto w
	}
	l = q + 2
	switch D {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e+d<<2))) = l
	goto r
v:
	an = *(*int32)(unsafe.Add(a, uint32(e+d<<2)))
	k = an
	goto a
u:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e+d<<1))))
	k = am
	goto a
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	k = al
	goto a
w:
	G = int32(uint32(F) >> 11)
	E = G + d*5 + 1
	F = G
	goto s
z:
	*(*int32)(unsafe.Add(a, uint32(e+d<<2))) = l
	m.StepsLeft = b
	return
y:
	*(*uint16)(unsafe.Add(a, uint32(e+d<<1))) = uint16(l)
	m.StepsLeft = b
	return
x:
	*(*uint8)(unsafe.Add(a, uint32(d+e))) = uint8(l)
	m.StepsLeft = b
	return
}
func Fn9550(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD, c, P, Q int32
	var l, n, o, aE, aF, aG, aH, aI, aJ, aK, p, aL, R, r, d, aM int32
	var s, aN, S, T, U, B, C, aO, V, aP, h, i, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, q, aY, aZ, a0, a1, a2, a3, a4, W, a5, a6, a7 int32
	var D, a8, X, Y, a9, ba, bb, bc, bd, be, bf, Z, bg, bh, bi, bj int32
	var bk, aa, bl, bm, ab, bn, bo, bp, bq, br, bs, bt, e, bu, bv, bw int32
	var bx, by, bz, bA, E, bB, F, bC, bD, ac, ad, ae, G, bE, af, bF int32
	var bG, bH, ag, bI, bJ, ah, bK, bL, bM, bN, bO, ai, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, aj, ak, j, bX, H, bY, bZ, b0, I, J, K, L int32
	var b1, al, am, t, u, b2, an, b3, b4, b5, ao, N, b6, ap, aq, b7 int32
	var b8, O, b9, ar, as, ca, v, w, x, y, z, A, cb, cc, cd, ce int32
	var cf, cg, k, ch, ci, cj int32
	f = 0
	at = m.G1
	if at == 2 {
		goto j
	}
	c = l0
	P = f
	Q = f
	l = f
	n = f
	o = f
k:
	aE = m.G1
	if aE == 2 {
		goto l
	}
	p = f
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	r = P
	d = Q
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	s = r
q:
	aN = m.G1
	if aN == 0 {
		goto r
	}
	B = s
	C = d
s:
	aO = m.G1
	V = 0
	if base.B2i32(aO == V)|base.B2i32(p == V) != 0 {
		goto t
	}
u:
	h = B
	i = C
c:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(p == 2) != 0 {
		goto x
	}
y:
	bV = m.G1
	if bV == 0 {
		goto z
	}
	aj = i
A:
	ak = h
	j = aj
B:
	bX = m.G1
	if bX != 0 {
		goto C
	}
	H = base.B2i32(j&8192 == 0)
D:
	bY = m.G1
	if bY == 0 {
		goto E
	}
	I = H
	J = l
	K = n
	L = o
F:
	b1 = m.G1
	if b1 == 0 {
		goto G
	}
	t = I
	u = j
H:
	b2 = m.G1
	if t != 0 {
		goto I
	}
	an = 1
J:
	if an != 0 {
		goto K
	}
	N = u
L:
	b6 = m.G1
	if b6 == 0 {
		goto M
	}
	ar = t
N:
	as = ar
O:
	ca = m.G1
	if ca == 0 {
		goto P
	}
d:
	m.StepsLeft = b
	return
j:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ay
	P = aD
	Q = aC
	l = az
	n = aA
	o = aB
	goto k
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = A
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = z
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	m.StepsLeft = b
	return
l:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	p = aK
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	r = base.B2i32(R&542720 == 0)
	d = R
	goto o
p:
	if r != 0 {
		ak = r
		j = d
		goto B
	}
	s = base.B2i32(c == 0)
	goto q
r:
	if s != 0 {
		h = s
		i = d
		goto c
	}
	S = c & 3
	if S != 0 {
		h = S
		i = d
		goto c
	}
	T = base.B2i32(d&16415 != 16389)
	if d&16415 != 16389 {
		h = T
		i = d
		goto c
	}
	U = d & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	B = T
	C = U
	goto s
t:
	m.StepsLeft = b - 1
	Fn5187(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		v = B
		w = C
		x = l
		y = n
		z = o
		A = 0
		goto a
	}
	goto u
v:
	aR = m.G1
	if aR == 2 {
		goto Q
	}
	q = c
R:
	aY = m.G1
	if aY == 2 {
		goto S
	}
	W = 0
T:
	a5 = m.G1
	if a5 == 0 {
		goto U
	}
	D = q
V:
	a8 = m.G1
	X = 0
	if base.B2i32(a8 == X)|base.B2i32(W == X) != 0 {
		goto W
	}
X:
	ba = m.G1
	if ba == 0 {
		goto Y
	}
b:
	aa = 1
	bl = m.G1
	if bl == aa {
		v = h
		w = i
		x = l
		y = n
		z = o
		A = aa
		goto a
	}
	goto w
Q:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	q = aX
	goto R
Z:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = Y
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + Z
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = D
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + Z
	goto b
S:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	W = a4
	goto T
U:
	if q == 0 {
		goto b
	}
	if q&3 != 0 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if a6&8 == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[82]))
	D = a7
	goto V
W:
	Y = 0
	m.StepsLeft = b - 1
	Fn5041(m, D, 25291315, Y)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto Z
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ab = 0
	bn = m.G1
	if bn == 2 {
		goto aa
	}
	e = c
ab:
	bu = m.G1
	if bu == 2 {
		goto ac
	}
	E = ab
ad:
	bB = m.G1
	if bB != 0 {
		goto ae
	}
	F = base.B2i32(e == 0)
af:
	bC = m.G1
	bD = m.G1
	if bD != 0 {
		goto ag
	}
	if F != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac&2048 != 0 {
		goto e
	}
	ad = base.B2i32(ac&16415 != 16389)
ah:
	if ad != 0 {
		goto ai
	}
	ae = 1
aj:
	G = 0
	bE = m.G1
	if base.B2i32(bE == G)|base.B2i32(E == G) != 0 {
		goto ak
	}
	af = G
al:
	if af != 0 {
		goto am
	}
an:
	bG = m.G1
	if bG == 0 {
		goto f
	}
e:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(E == 1) != 0 {
		goto ao
	}
ap:
	bJ = m.G1
	if bJ == 0 {
		goto aq
	}
f:
	bU = m.G1
	if bU == 1 {
		v = h
		w = i
		x = l
		y = n
		z = o
		A = 2
		goto a
	}
	goto y
aa:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	e = bt
	goto ab
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ah
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + ai
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + ai
	goto f
ac:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	E = bA
	goto ad
ae:
	F = ab
	goto af
ag:
	ad = F
	goto ah
ai:
	ae = bC
	goto aj
ak:
	af = ae
	goto al
am:
	m.StepsLeft = b - 1
	Fn9522(m, e)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		ah = 0
		goto g
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5185(m, e)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bI = m.G1
	if bI == ag {
		ah = ag
		goto g
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = bW
	goto A
C:
	H = ak
	goto D
E:
	if H != 0 {
		goto d
	}
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	if j&1073745920 != 0 {
		goto d
	}
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = 1
	J = bZ
	K = b0
	L = base.B2i32(uint32(j&532676608) < 12582912)
	goto F
G:
	if L != 0 {
		as = I
		goto O
	}
	al = 127
	am = int32(uint32(j)>>22) & al
	t = base.B2i32(am != al)
	u = am
	goto H
I:
	an = b2
	goto J
K:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(p == 3) != 0 {
		goto ar
	}
	ao = u
as:
	N = ao
	goto L
ar:
	m.StepsLeft = b - 1
	b4 = Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		v = t
		w = u
		x = J
		y = K
		z = L
		A = 3
		goto a
	}
	ao = b4
	goto as
M:
	ap = 0
	if N < ap {
		O = ap
		goto i
	}
	aq = N & 16777215
	b7 = *(*int32)(unsafe.Add(a, _consts[15]))
	if b7 <= aq {
		O = 0
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aq<<4)+uint32(_consts[16])))
	O = b8
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	ar = b9
	goto N
P:
	m.StepsLeft = b - 1
	Fn5805(m, K, as+J)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	goto d
}
func Fn9622(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ap, aq, ar, as, at, g, au, av, aw, ax, ay, az, c, d, H int32
	var I, J, K, aA, aB, aC, aD, aE, aF, aG, l, aH, s, f, aI, L int32
	var N, O, P, aJ, aK, aL, aM, t, aN, aO, u, v, Q, h, i, R int32
	var aP, w, x, y, S, aQ, aR, T, z, U, A, k, aS, V, aT, W int32
	var aU, aV, B, aW, aX, X, Y, n, o, aY, Z, aZ, a0, aa, a1, ab int32
	var p, a2, a3, ac, ad, q, r, a4, ae, a5, a6, a7, af, ag, a8, ah int32
	var ai, aj, a9, ak, al, am, ba, an, ao, C, bb, D, E, F, G, bc int32
	var bd, be, bf, bg, bh, j, bi, bj, bk int32
	e = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	c = l0
	d = l1
	H = e
	I = e
	J = e
	K = e
d:
	aA = m.G1
	if aA == 2 {
		goto e
	}
	l = e
f:
	aH = m.G1
	if aH == 0 {
		goto g
	}
	s = H
	f = J
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	v = s
	Q = e
	h = I
	i = K
	R = e
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	k = v
l:
	aS = m.G1
	if k != 0 {
		goto m
	}
	V = 1
n:
	if V != 0 {
		goto o
	}
	ai = k
	aj = f
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	al = ai
	am = aj
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	ao = am
t:
	C = ao
b:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = au
	d = av
	H = aw
	I = az
	J = ay
	K = ax
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = G
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = h
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	m.StepsLeft = b
	return 0
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	l = aG
	goto f
g:
	s = base.B2i32(c == d)
	f = 0
	goto h
i:
	if s != 0 {
		C = f
		goto b
	}
	L = 16
	N = c + L
	O = d + L
	P = 12
	aJ = *(*int32)(unsafe.Add(a, uint32(d+P)))
	aK = *(*int32)(unsafe.Add(a, uint32(c+P)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aL&32 != 0 {
		goto v
	}
	t = N
w:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aN&32 != 0 {
		goto x
	}
	u = O
y:
	v = t
	Q = base.B2i32(t == u)
	h = aJ
	i = aK
	R = u
	goto j
v:
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	t = aM
	goto w
x:
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	u = aO
	goto y
k:
	if Q == 0 {
		goto z
	}
A:
	k = base.B2i32(h != i)
	goto l
z:
	if i < h {
		goto B
	}
	w = h
C:
	if w != 0 {
		goto D
	}
E:
	A = 0
F:
	if A != 0 {
		al = A
		am = f
		goto r
	}
	goto A
B:
	w = i
	goto C
D:
	x = v
	y = R
	S = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	T = aQ - aR
	if T != 0 {
		A = T
		goto F
	}
	z = 1
	U = S - z
	if U != 0 {
		x = x + z
		y = y + z
		S = U
		goto G
	}
	goto E
m:
	V = aS
	goto n
o:
	aT = m.G1
	W = 0
	if base.B2i32(aT == W)|base.B2i32(l == W) != 0 {
		goto H
	}
	B = k
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	n = B
	o = f
K:
	aY = m.G1
	if n != 0 {
		goto L
	}
	Z = 1
M:
	if Z != 0 {
		goto N
	}
	p = o
O:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
	q = c
	r = n
Q:
	a4 = m.G1
	if r != 0 {
		goto R
	}
	ae = 1
S:
	if ae != 0 {
		goto T
	}
	ag = q
U:
	a8 = m.G1
	if a8 == 0 {
		goto V
	}
	ai = r
	aj = p
	goto p
H:
	m.StepsLeft = b - 1
	aU = Fn9621(m, c, d)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		D = c
		E = k
		F = f
		G = 0
		goto a
	}
	B = aU
	goto I
J:
	if B != 0 {
		C = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	X = 127
	Y = int32(uint32(aX)>>22) & X
	n = base.B2i32(Y != X)
	o = Y
	goto K
L:
	Z = aY
	goto M
N:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto W
	}
	ab = o
X:
	p = ab
	goto O
W:
	m.StepsLeft = b - 1
	a0 = Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a1 = m.G1
	if a1 == aa {
		D = c
		E = n
		F = o
		G = aa
		goto a
	}
	ab = a0
	goto X
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = 127
	ad = int32(uint32(a3)>>22) & ac
	q = ad
	r = base.B2i32(ad != ac)
	goto Q
R:
	ae = a4
	goto S
T:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(l == 2) != 0 {
		goto Y
	}
	af = q
Z:
	ag = af
	goto U
Y:
	m.StepsLeft = b - 1
	a6 = Fn4566(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		D = q
		E = r
		F = p
		G = 2
		goto a
	}
	af = a6
	goto Z
V:
	if ag < p {
		goto aa
	}
	ah = -1
ab:
	m.StepsLeft = b
	return ah
aa:
	ah = 1
	goto ab
q:
	if h < i {
		goto ac
	}
	ak = -1
ad:
	m.StepsLeft = b
	return ak
ac:
	ak = 1
	goto ad
s:
	if al <= 0 {
		goto ae
	}
	an = 1
af:
	ao = an
	goto t
ae:
	an = -1
	goto af
u:
	m.StepsLeft = b
	return C
}
func Fn9785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, am, an, ao, ap, aq, r, ar, as, at, au, av, c, f, J, K int32
	var i, aw, ax, ay, az, aA, aB, aC, g, aD, L, w, d, aE, x, aF int32
	var N, O, P, B, C, aG, Q, aH, j, k, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, s, aQ, aR, aS, aT, aU, aV, aW, R, aX, aY, aZ, D, a0 int32
	var S, T, a1, a2, a3, a4, a5, a6, a7, U, a8, a9, ba, bb, bc, V int32
	var bd, be, W, bf, bg, bh, bi, bj, bk, bl, h, bm, bn, bo, bp, bq int32
	var br, bs, E, bt, F, bu, bv, X, Y, Z, G, bw, aa, bx, by, bz int32
	var ab, bA, bB, ac, bC, bD, bE, bF, bG, ad, bH, bI, bJ, bK, bL, bM int32
	var H, I, bN, bO, bP, e, bQ, bR, ae, bS, af, ag, t, y, z, bT int32
	var ah, bU, bV, bW, ai, A, bX, bY, aj, ak, bZ, b0, b1, b2, al, b3 int32
	var b4, b5, l, n, o, p, q, b6, b7, b8, b9, ca, cb, u, cc, cd int32
	var ce int32
	_ = b0
	v = 0
	am = m.G1
	if am == 2 {
		goto i
	}
	c = l0
	f = l1
	J = v
	K = v
	i = v
j:
	aw = m.G1
	if aw == 2 {
		goto k
	}
	g = v
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	w = J
	d = K
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	x = w
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	B = x
	C = d
r:
	aG = m.G1
	Q = 0
	if base.B2i32(aG == Q)|base.B2i32(g == Q) != 0 {
		goto s
	}
t:
	j = B
	k = C
c:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	H = j
	I = k
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
	e = H
A:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	t = f
	y = I
	z = i
C:
	bT = m.G1
	ah = 0
	if z&base.B2i32(bT == ah) == ah {
		goto D
	}
	A = y
E:
	bX = m.G1
	bY = m.G1
	if bY != 0 {
		goto F
	}
	aj = base.B2i32(t == A)
G:
	if aj != 0 {
		goto H
	}
	ak = 1
I:
	if ak == 0 {
		goto d
	}
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
K:
	b2 = m.G1
	if b2 == 0 {
		goto L
	}
d:
	b5 = m.G1
	if b5 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	as = *(*int32)(unsafe.Add(a, uint32(r)+8))
	at = *(*int32)(unsafe.Add(a, uint32(r)+12))
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = ar
	f = av
	J = as
	K = at
	i = au
	goto j
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	m.StepsLeft = b
	return 0
k:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	w = base.B2i32(L&542720 == 0)
	d = L
	goto n
o:
	if w != 0 {
		H = w
		I = d
		goto y
	}
	x = base.B2i32(c == 0)
	goto p
q:
	if x != 0 {
		j = x
		k = d
		goto c
	}
	N = c & 3
	if N != 0 {
		j = N
		k = d
		goto c
	}
	O = base.B2i32(d&16415 != 16389)
	if d&16415 != 16389 {
		j = O
		k = d
		goto c
	}
	P = d & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = O
	C = P
	goto r
s:
	m.StepsLeft = b - 1
	Fn5187(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		l = f
		n = B
		o = C
		p = i
		q = 0
		goto a
	}
	goto t
u:
	aJ = m.G1
	if aJ == 2 {
		goto N
	}
	s = c
O:
	aQ = m.G1
	if aQ == 2 {
		goto P
	}
	R = 0
Q:
	aX = m.G1
	if aX == 0 {
		goto R
	}
	D = s
S:
	a0 = m.G1
	S = 0
	if base.B2i32(a0 == S)|base.B2i32(R == S) != 0 {
		goto T
	}
U:
	a2 = m.G1
	if a2 == 0 {
		goto V
	}
b:
	V = 1
	bd = m.G1
	if bd == V {
		l = f
		n = j
		o = k
		p = i
		q = V
		goto a
	}
	goto v
N:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	s = aP
	goto O
W:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = T
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + U
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = D
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + U
	goto b
P:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	R = aW
	goto Q
R:
	if s == 0 {
		goto b
	}
	if s&3 != 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if aY&8 == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[82]))
	D = aZ
	goto S
T:
	T = 0
	m.StepsLeft = b - 1
	Fn5041(m, D, 25291315, T)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto W
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	W = 0
	bf = m.G1
	if bf == 2 {
		goto X
	}
	h = c
Y:
	bm = m.G1
	if bm == 2 {
		goto Z
	}
	E = W
aa:
	bt = m.G1
	if bt != 0 {
		goto ab
	}
	F = base.B2i32(h == 0)
ac:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto ad
	}
	if F != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X&2048 != 0 {
		goto e
	}
	Y = base.B2i32(X&16415 != 16389)
ae:
	if Y != 0 {
		goto af
	}
	Z = 1
ag:
	G = 0
	bw = m.G1
	if base.B2i32(bw == G)|base.B2i32(E == G) != 0 {
		goto ah
	}
	aa = G
ai:
	if aa != 0 {
		goto aj
	}
ak:
	by = m.G1
	if by == 0 {
		goto g
	}
e:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(E == 1) != 0 {
		goto al
	}
am:
	bB = m.G1
	if bB == 0 {
		goto an
	}
g:
	bM = m.G1
	if bM == 1 {
		l = f
		n = j
		o = k
		p = i
		q = 2
		goto a
	}
	goto x
X:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	h = bl
	goto Y
h:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ac
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ad
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = h
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ad
	goto g
Z:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	E = bs
	goto aa
ab:
	F = W
	goto ac
ad:
	Y = F
	goto ae
af:
	Z = bu
	goto ag
ah:
	aa = Z
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn9522(m, h)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		ac = 0
		goto h
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5185(m, h)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bA = m.G1
	if bA == ab {
		ac = ab
		goto h
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	bO = Fn4570(m, f)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		l = f
		n = H
		o = I
		p = i
		q = 3
		goto a
	}
	e = bO
	goto A
B:
	if e == 0 {
		goto ao
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+68)))
	ae = bR & 16777215
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 127
	ag = int32(uint32(bS)>>22) & af
	t = ae
	y = ag
	z = base.B2i32(ag != af)
	goto C
ao:
	ae = 0
	goto ap
D:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 4) != 0 {
		goto aq
	}
	ai = y
ar:
	A = ai
	goto E
aq:
	m.StepsLeft = b - 1
	bV = Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		l = t
		n = e
		o = y
		p = z
		q = 4
		goto a
	}
	ai = bV
	goto ar
F:
	aj = A
	goto G
H:
	ak = bX
	goto I
J:
	m.StepsLeft = b - 1
	b0 = Fn4598(m, c, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = t
		n = e
		o = A
		p = z
		q = 5
		goto a
	}
	goto K
L:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto f
	}
	if al&3145728 != 1048576 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if b3 != 1 {
		goto f
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if b4&1 == 0 {
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = al & -3145729
	goto d
M:
	m.StepsLeft = b
	return c
}
func Fn10132(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, ak, j, J, K int32
	var L, k, l, al, am, an, ao, ap, aq, ar, n, as, at, N, O, c int32
	var f, g, au, av, P, Q, D, r, h, aw, s, E, F, ax, R, ay int32
	var az, S, aA, T, aB, U, aC, aD, t, o, p, aE, V, aF, aG, W int32
	var aH, G, aI, u, aJ, X, aK, H, aL, Y, aM, aN, I, aO, Z, q int32
	var v, w, x, aP, aQ, aR, y, z, A, B, C, aS, aT, aU, aV, aW int32
	var aX, i, aY, aZ, a0 int32
	d = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	j = l0
	J = d
	K = d
	L = d
	k = d
	l = d
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	n = d
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	c = J
	f = K
	g = L
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	D = f
	r = k
	h = l
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	F = D
l:
	ax = m.G1
	R = 0
	if base.B2i32(ax == R)|base.B2i32(n == R) != 0 {
		goto m
	}
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	S = F
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	t = c
	o = S
	p = r
r:
	aE = m.G1
	if o != 0 {
		goto s
	}
	V = 1
t:
	if V != 0 {
		goto u
	}
	u = o
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	H = t
x:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	I = H
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	q = I
	v = u
	w = p
	x = h
b:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = af
	J = ak
	K = ag
	L = ah
	k = ai
	l = aj
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = C
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 24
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
	n = ar
	goto f
g:
	at = m.G0
	N = at - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	c = O
	f = base.B2i32(O == 0)
	g = N
	goto h
i:
	if f != 0 {
		q = c
		v = f
		w = k
		x = l
		goto b
	}
	if c&3 != 0 {
		q = c
		v = f
		w = k
		x = l
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 12 {
		q = c
		v = f
		w = k
		x = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	D = Q
	r = P
	h = Q
	goto j
k:
	s = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 27866496 {
		S = s
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if E != 0 {
		s = E
		goto E
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn5081(m, h, 27866496)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		y = c
		z = F
		A = r
		B = h
		C = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = c + 20
	if r&1 == 0 {
		goto F
	}
	U = T
G:
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[96]))
	t = U
	o = aD
	p = aC
	goto r
F:
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aB
	goto G
s:
	V = aE
	goto t
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(n == 1) != 0 {
		goto H
	}
	G = o
I:
	aI = m.G1
	if aI == 0 {
		goto J
	}
K:
	u = G
	goto v
H:
	m.StepsLeft = b - 1
	aG = Fn9951(m, 25183583, 4)
	a = m.M
	b = m.StepsLeft
	W = 1
	aH = m.G1
	if aH == W {
		y = t
		z = o
		A = p
		B = h
		C = W
		goto a
	}
	G = aG
	goto I
J:
	*(*int32)(unsafe.Add(a, _consts[96])) = G
	goto K
w:
	X = *(*int32)(unsafe.Add(a, uint32(t+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	H = X
	goto x
y:
	Y = 2
	m.StepsLeft = b - 1
	aM = Fn10839(m, p, u, Y, g)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		y = H
		z = u
		A = p
		B = h
		C = Y
		goto a
	}
	I = aM
	goto z
A:
	m.G0 = g + 16
	if I&-3 != 0 {
		goto L
	}
	Z = 0
M:
	m.StepsLeft = b
	return Z
L:
	Z = 6
	goto M
B:
	m.StepsLeft = b - 1
	Fn5082(m, q, 25209562)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		y = q
		z = v
		A = w
		B = x
		C = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bp, bq, br, bs, bt, e, bu, bv, bw, bx, by, t, Z, az, aA int32
	var aB, bz, bA, bB, bC, bD, bE, bF, u, bG, bH, aa, aC, E, i, F int32
	var bI, aD, G, v, bJ, ab, H, j, ac, aE, bK, ad, bL, aF, aG, bM int32
	var bN, bO, bP, bQ, ae, bR, bS, c, aH, bT, bU, bV, bW, bX, bY, bZ int32
	var k, b0, af, b1, b2, aI, aJ, ag, b3, aK, b4, b5, aL, b6, b7, l int32
	var b8, b9, aM, ca, cb, cc, cd, ce, cf, cg, ch, ci, aN, cj, ck, aO int32
	var cl, w, x, cm, cn, co, cp, cq, cr, ah, cs, ct, cu, cv, cw, ai int32
	var aP, aQ, aR, aS, aT, cx, aU, I, n, o, cy, J, cz, cA, cB, cC int32
	var cD, K, cE, cF, cG, cH, d, p, y, aV, cI, cJ, cK, cL, cM, cN int32
	var cO, aj, cP, q, cQ, cR, aW, aX, aY, L, N, cS, ak, aZ, cT, a0 int32
	var cU, cV, cW, a1, cX, a2, O, P, cY, cZ, al, c0, a3, c1, c2, a4 int32
	var a5, a6, a7, c3, c4, c5, c6, c7, c8, Q, c9, da, db, a8, a9, dc int32
	var R, dd, de, df, am, dg, an, ba, bb, dh, bc, di, dj, dk, dl, dm int32
	var ao, dn, do, dp, S, ap, aq, dq, dr, ds, dt, du, dv, dw, ar, dx int32
	var bd, dy, dz, as, dA, be, dB, dC, bf, bg, dD, dE, dF, dG, dH, dI int32
	var at, dJ, dK, dL, dM, dN, T, U, V, W, dO, dP, dQ, dR, dS, dT int32
	var f, dU, dV, dW int32
	var dX, g, dY, h, dZ, d0, au, av, d1, aw, ax, bh, d2, z, r, A float64
	var bi, B, bj, X float64
	var d3, s, bk, bl, bm, bn, ay, C, bo, Y int64
	D = 0
	bp = m.G1
	if bp == 2 {
		goto i
	}
	t = l0
	Z = l2
	az = D
	aA = D
	aB = D
	g = float64(0)
	s = 0
j:
	bz = m.G1
	if bz == 2 {
		goto k
	}
	u = D
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	E = az
	i = aA
	F = aB
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
	G = t
	v = F
p:
	bJ = m.G1
	if bJ != 0 {
		goto q
	}
	if G != 0 {
		I = G
		n = E
		o = v
		B = g
		C = s
		goto e
	}
	ab = 2
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == ab {
		I = H
		n = ab
		o = v
		B = g
		C = s
		goto e
	}
	j = H
	ac = ab
	aE = base.B2i32(H&1 == 0)
r:
	bK = m.G1
	if aE|bK == 0 {
		goto s
	}
	bL = m.G1
	aF = 0
	if base.B2i32(bL == aF)|base.B2i32(u == aF) != 0 {
		goto t
	}
	A = g
u:
	cw = m.G1
	if cw != 0 {
		goto v
	}
	if base.F64_le(A, float64(0)) != 0 {
		goto w
	}
	bl = base.I64_trunc_sat_f64_u(base.F64_mul(A, float64(1e+09)))
x:
	ai = base.F64_ge(A, float64(9.223372036854776e+18))
	if ai != 0 {
		goto y
	}
	bm = bl
z:
	if ai != 0 {
		goto A
	}
	aP = i + 8
B:
	aQ = ai
	bn = bm
	aR = aP
C:
	aS = aQ
	bi = A
	ay = bn
	aT = aR
D:
	cx = m.G1
	if cx == 0 {
		goto E
	}
	aU = aS
F:
	I = j
	n = aU
	o = aT
	B = bi
	C = ay
e:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(u == 1) != 0 {
		goto G
	}
	R = I
H:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(u == 2) != 0 {
		goto I
	}
	am = R
J:
	dg = m.G1
	if dg == 0 {
		goto K
	}
	an = am
	ba = n
	bb = o
	bj = B
	bo = C
L:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(u == 3) != 0 {
		goto M
	}
N:
	dN = m.G1
	if dN == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 36
	bt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dX = *(*float64)(unsafe.Add(a, uint32(e)+20))
	d3 = *(*int64)(unsafe.Add(a, uint32(e)+28))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = bu
	Z = by
	az = bv
	aA = bw
	aB = bx
	g = dX
	s = d3
	goto j
c:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = W
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*float64)(unsafe.Add(a, uint32(f)+20)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = Y
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 36
	m.StepsLeft = b
	return 0
k:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	u = bF
	goto l
m:
	bH = m.G0
	aa = bH - 16
	m.G0 = aa
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	aC = 2
	E = aC
	i = aa
	F = base.B2i32(uint32(aC) <= uint32(t))
	goto n
o:
	if F != 0 {
		an = t
		ba = E
		bb = F
		bj = g
		bo = s
		goto L
	}
	aD = 0
	G = base.B2i32(t == aD)
	v = aD
	goto p
q:
	j = G
	ac = E
	aE = l1
	goto r
s:
	ad = j >> 1
	if 0 < ad {
		goto P
	}
	bk = 0
Q:
	aS = ad
	bi = g
	ay = bk
	aT = i + 8
	goto D
P:
	bk = base.I64_extend_i32_s(ad) * 1000000000
	goto Q
t:
	aG = 0
	bM = m.G1
	if bM == 2 {
		goto R
	}
	c = j
	aH = aG
	h = float64(0)
S:
	bT = m.G1
	if bT == 2 {
		goto T
	}
	k = aG
U:
	b0 = m.G1
	if b0 != 0 {
		goto V
	}
	af = base.B2i32(c == 0)
W:
	b1 = m.G1
	if b1 == 0 {
		goto X
	}
	ag = af
Y:
	b3 = m.G1
	aK = 0
	if base.B2i32(b3 == aK)|base.B2i32(k == aK) != 0 {
		goto Z
	}
aa:
	b5 = m.G1
	if b5 == 0 {
		goto ab
	}
	aL = ag
ac:
	b6 = m.G1
	if b6 == 0 {
		goto ad
	}
	l = aL
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
ag:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 1) != 0 {
		goto ah
	}
	au = h
ai:
	cb = m.G1
	if cb == 0 {
		goto aj
	}
	av = au
ak:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(k == 2) != 0 {
		goto al
	}
	aw = av
am:
	ce = m.G1
	if ce == 0 {
		goto an
	}
	ax = aw
ao:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(k == 3) != 0 {
		goto ap
	}
aq:
	ch = m.G1
	if ch == 0 {
		goto ar
	}
	bh = ax
as:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(k == 4) != 0 {
		goto at
	}
	aO = c
au:
	cl = m.G1
	if cl == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cv = m.G1
	if cv == 1 {
		T = j
		U = ac
		V = v
		X = g
		Y = s
		W = 0
		goto c
	}
	A = r
	goto u
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	dY = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c = bR
	aH = bS
	h = dY
	goto S
b:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = x
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = c
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = w
	*(*float64)(unsafe.Add(a, uint32(ah)+8)) = z
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	r = float64(0)
	goto a
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	k = bZ
	goto U
V:
	af = aH
	goto W
X:
	if af == 0 {
		goto aw
	}
ax:
	aI = 0
	aJ = base.B2i32(c&1 == aI)
	if aJ == aI {
		goto ay
	}
	ag = aJ
	goto Y
aw:
	b2 = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aL = b2
		goto ac
	}
	goto ax
ay:
	r = base.F64_convert_i32_s(c >> 1)
	goto a
Z:
	m.StepsLeft = b - 1
	Fn5103(m, c, 25187701)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		w = ag
		z = h
		x = 0
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	l = b7&31 - 4
	goto ae
af:
	switch l {
	case 0:
		goto az
	case 1:
		ax = h
		goto ao
	default:
		bh = h
		goto as
	case 6:
	case 11:
		av = h
		goto ak
	}
	goto ag
az:
	dZ = *(*float64)(unsafe.Add(a, uint32(c+12)))
	r = dZ
	goto a
ah:
	m.StepsLeft = b - 1
	d0 = Fn4238(m, c)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ca = m.G1
	if ca == aM {
		w = l
		z = h
		x = aM
		goto b
	}
	au = d0
	goto ai
aj:
	r = au
	goto a
al:
	m.StepsLeft = b - 1
	d1 = Fn7650(m, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		w = l
		z = av
		x = 2
		goto b
	}
	aw = d1
	goto am
an:
	r = aw
	goto a
ap:
	m.StepsLeft = b - 1
	Fn5103(m, c, 25187701)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		w = l
		z = ax
		x = 3
		goto b
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aN = 4
	m.StepsLeft = b - 1
	cj = Fn7627(m, c, aN, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		w = l
		z = bh
		x = aN
		goto b
	}
	aO = cj
	goto au
av:
	d2 = *(*float64)(unsafe.Add(a, uint32(aO+12)))
	r = d2
	goto a
v:
	aQ = ac
	bn = s
	aR = v
	goto C
w:
	bl = 0
	goto x
y:
	bm = -1
	goto z
A:
	aP = 0
	goto B
E:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ay
	aU = j
	goto F
G:
	J = 0
	cz = m.G1
	if cz == 2 {
		goto aA
	}
	d = Z
	p = 27870416
	y = J
	aV = J
aB:
	cI = m.G1
	if cI == 2 {
		goto aC
	}
	aj = J
aD:
	cP = m.G1
	if cP != 0 {
		goto aE
	}
	q = base.B2i32(d == 0)
aF:
	cQ = m.G1
	if cQ == 0 {
		goto aG
	}
	aY = J
	L = y
	N = q
aH:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
aJ:
	cT = m.G1
	a0 = 0
	if base.B2i32(cT == a0)|base.B2i32(aj == a0) != 0 {
		goto aK
	}
aL:
	cV = m.G1
	if cV == 0 {
		goto aM
	}
aN:
	cW = m.G1
	if cW == 0 {
		goto aO
	}
	O = L
	P = N
d:
	cY = m.G1
	if cY == 0 {
		goto aP
	}
	al = p
aQ:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(aj == 1) != 0 {
		goto aR
	}
aS:
	c2 = m.G1
	if c2 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = 1
	dc = m.G1
	if dc == a9 {
		T = I
		U = n
		V = o
		X = B
		Y = C
		W = a9
		goto c
	}
	R = a8
	goto H
aA:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	cF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(K)+12))
	d = cE
	p = cF
	y = cH
	aV = cG
	goto aB
g:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = a7
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a5
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	a8 = 0
	goto f
aC:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aj = cO
	goto aD
aE:
	q = aV
	goto aF
aG:
	if q != 0 {
		O = y
		P = q
		goto d
	}
	if d&3 != 0 {
		O = y
		P = q
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if cR&31 != 12 {
		O = y
		P = q
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aX = aW & -2
	aY = aX
	L = aW
	N = aX
	goto aH
aI:
	ak = aY
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == ak {
		goto aN
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aZ != 0 {
		ak = aZ
		goto aU
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5081(m, N, p)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		a4 = p
		a5 = L
		a6 = N
		a7 = 0
		goto g
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	a1 = d + 20
	if L&1 != 0 {
		goto aV
	}
	cX = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = cX
aW:
	a8 = a2
	goto f
aV:
	a2 = a1
	goto aW
aP:
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	al = cZ
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5082(m, d, al)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	c1 = m.G1
	if c1 == a3 {
		a4 = al
		a5 = O
		a6 = P
		a7 = a3
		goto g
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	de = Fn10274(m, R, n, o)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		T = R
		U = n
		V = o
		X = B
		Y = C
		W = 2
		goto c
	}
	am = de
	goto J
K:
	m.G0 = i + 16
	m.StepsLeft = b
	return am
M:
	bc = 0
	di = m.G1
	if di == 2 {
		goto aX
	}
	S = an
	ap = bc
	aq = 1
aY:
	dq = m.G1
	if dq == 2 {
		goto aZ
	}
	ar = bc
a0:
	dx = m.G1
	bd = 0
	if base.B2i32(dx == bd)|base.B2i32(ar == bd) != 0 {
		goto a1
	}
	as = S
a2:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ar == 1) != 0 {
		goto a3
	}
a4:
	dC = m.G1
	if dC == 0 {
		goto a5
	}
a6:
	dM = m.G1
	if dM == 1 {
		T = an
		U = ba
		V = bb
		X = bj
		Y = bo
		W = 3
		goto c
	}
	goto N
aX:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(ao)))
	do = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	S = dn
	ap = do
	aq = dp
	goto aY
h:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bg
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bf
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	goto a6
aZ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ar = dw
	goto a0
a1:
	m.StepsLeft = b - 1
	dy = Fn10805(m, S, ap, aq)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		bf = S
		bg = 0
		goto h
	}
	as = dy
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5215(m, as)
	a = m.M
	b = m.StepsLeft
	be = 1
	dB = m.G1
	if dB == be {
		bf = as
		bg = be
		goto h
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10382(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a2, a3, a4, a5, a6, t, a7, a8, a9, ba, bb, c, S, T, U int32
	var V, bc, bd, be, bf, bg, bh, bi, h, bj, ap, u, bk, bl, bm, bn int32
	var bo, v, bp, bq, br, bs, bt, d, w, x, aq, ar, bu, bv, bw, bx int32
	var by, bz, bA, J, bB, bC, as, k, y, bD, bE, at, au, W, z, A int32
	var bF, K, X, Y, bG, av, bH, bI, aw, bJ, ax, bK, L, bL, B, C int32
	var D, bM, ay, bN, bO, az, aA, aB, bP, bQ, bR, Z, bS, bT, bU, aa int32
	var ab, ac, ad, bV, bW, bX, bY, bZ, b0, E, b1, b2, b3, aC, b4, f int32
	var b5, aD, aE, i, N, j, b6, g, b7, b8, b9, aF, ca, ae, cb, O int32
	var cc, cd, ce, af, cf, P, cg, ch, ci, aG, Q, F, cj, ck, G, cl int32
	var aH, cm, aI, cn, co, cp, cq, cr, ag, cs, ct, cu, R, ah, aJ, cv int32
	var cw, cx, cy, cz, cA, cB, aK, cC, cD, ai, cE, aL, cF, cG, aM, cH int32
	var cI, cJ, cK, cL, cM, cN, aj, cO, cP, cQ, aN, cR, ak, cS, aO, cT int32
	var aP, aQ, e, al, am, cU, cV, aR, an, cW, aS, cX, cY, cZ, c0, c1 int32
	var aT, c2, c3, H, aU, c4, c5, c6, c7, c8, c9, da, aV, db, dc, ao int32
	var dd, aW, de, df, aX, dg, dh, di, dj, dk, dl, dm, aY, dn, do, dp int32
	var aZ, dq, a0, a1, dr, l, n, o, p, q, r, ds, dt, du, dv, dw int32
	var dx, I, dy, dz, dA int32
	s = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	S = s
	T = s
	U = s
	V = s
i:
	bc = m.G1
	if bc == 2 {
		goto j
	}
	h = s
k:
	bj = m.G1
	ap = 0
	if base.B2i32(bj == ap)|base.B2i32(h == ap) != 0 {
		goto l
	}
	f = T
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	i = S
	N = U
	j = V
o:
	b6 = m.G1
	if b6 == 0 {
		goto p
	}
	g = N
q:
	b7 = m.G1
	if b7 == 0 {
		goto r
	}
s:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	ae = c
u:
	cb = m.G1
	if cb == 0 {
		Q = ae
		F = g
		goto b
	}
	O = ae
v:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	af = O
x:
	cf = m.G1
	if cf == 0 {
		Q = af
		F = g
		goto b
	}
	P = af
y:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	aG = P
A:
	Q = aG
	F = g
b:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	G = Q
C:
	cl = m.G1
	if G != 0 {
		goto D
	}
	aH = 1
E:
	if aH != 0 {
		goto F
	}
	aO = G
G:
	cT = m.G1
	if cT == 0 {
		goto H
	}
	e = aO
	al = i
	am = f
I:
	cU = m.G1
	if cU == 0 {
		goto J
	}
	an = al
K:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	a0 = an
M:
	a1 = a0
N:
	dr = m.G1
	if dr == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a7
	S = bb
	T = a8
	U = a9
	V = ba
	goto i
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = r
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = q
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 20
	m.StepsLeft = b
	return 0
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	h = bi
	goto k
l:
	u = 0
	bk = m.G1
	if bk == 2 {
		goto P
	}
	d = c
	w = u
	x = u
	aq = u
	ar = u
Q:
	bu = m.G1
	if bu == 2 {
		goto R
	}
	J = u
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	k = aq
	y = ar
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	W = w
	z = x
	A = k
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	Y = W
Y:
	bG = m.G1
	av = 0
	if base.B2i32(bG == av)|base.B2i32(J == av) != 0 {
		goto Z
	}
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	aw = Y
ac:
	bJ = m.G1
	if bJ == 0 {
		goto ad
	}
	B = aw
	C = z
	D = A
c:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(J == 1) != 0 {
		goto ae
	}
af:
	bO = m.G1
	if bO == 0 {
		goto ag
	}
	az = B
	aA = C
	aB = D
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
	Z = az
aj:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(J == 2) != 0 {
		goto ak
	}
al:
	bU = m.G1
	if bU == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b4 = m.G1
	if b4 == 1 {
		l = c
		n = S
		o = T
		p = U
		q = V
		r = 0
		goto a
	}
	f = aC
	goto m
P:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	br = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = bp
	w = bq
	x = bt
	aq = br
	ar = bs
	goto Q
d:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ad
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ab
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	aC = 0
	goto e
R:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	J = bA
	goto S
T:
	bC = m.G0
	as = bC - 16
	m.G0 = as
	k = base.B2i32(d == 0)
	y = as
	goto U
V:
	if k != 0 {
		B = w
		C = x
		D = k
		goto c
	}
	if d&3 != 0 {
		B = w
		C = x
		D = k
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE&31 != 12 {
		B = w
		C = x
		D = k
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+16)))
	au = at & -2
	W = au
	z = at
	A = au
	goto W
X:
	K = W
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27866864 {
		aw = K
		goto ac
	}
	X = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if X != 0 {
		K = X
		goto an
	}
	Y = X
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5081(m, A, 27866864)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		aa = Y
		ab = z
		ac = A
		ad = 0
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ax = d + 20
	if z&1 == 0 {
		goto ao
	}
	L = ax
ap:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(L+28))))
	if bL&14336 == 6144 {
		az = L
		aA = z
		aB = A
		goto ah
	}
	m.G0 = y + 16
	aC = L
	goto e
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(ax)))
	L = bK
	goto ap
ae:
	m.StepsLeft = b - 1
	Fn5082(m, d, 25267095)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bN = m.G1
	if bN == ay {
		aa = B
		ab = C
		ac = D
		ad = ay
		goto d
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bQ = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	bR = Fn7584(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	Z = bQ
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5041(m, Z, 25386344, y)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aa = Z
		ab = aA
		ac = aB
		ad = 2
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aD = f + 28
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	i = aD
	N = aE
	j = aE & 16384
	goto o
p:
	if j != 0 {
		Q = c
		F = N
		goto b
	}
	g = int32(uint32(N)>>11)&7 - 1
	goto q
r:
	switch g {
	case 0:
	case 1:
		O = c
		goto v
	default:
		P = c
		goto y
	}
	goto s
t:
	m.StepsLeft = b - 1
	b9 = Fn10327(m, c)
	a = m.M
	b = m.StepsLeft
	aF = 1
	ca = m.G1
	if ca == aF {
		l = c
		n = i
		o = f
		p = g
		q = j
		r = aF
		goto a
	}
	ae = b9
	goto u
w:
	m.StepsLeft = b - 1
	cd = Fn10345(m, O)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		l = O
		n = i
		o = f
		p = g
		q = j
		r = 2
		goto a
	}
	af = cd
	goto x
z:
	m.StepsLeft = b - 1
	ch = Fn10346(m, P)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		l = P
		n = i
		o = f
		p = g
		q = j
		r = 3
		goto a
	}
	aG = ch
	goto A
B:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	G = base.B2i32(ck&14336 != 2048)
	goto C
D:
	aH = cl
	goto E
F:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 4) != 0 {
		goto aq
	}
	ak = G
ar:
	cS = m.G1
	if cS == 0 {
		goto as
	}
	aO = ak
	goto G
aq:
	aI = 0
	cn = m.G1
	if cn == 2 {
		goto at
	}
	R = 25327039
	ah = 3
	aJ = aI
au:
	cv = m.G1
	if cv == 2 {
		goto av
	}
	aK = aI
aw:
	cC = m.G1
	if cC == 0 {
		goto ax
	}
	ai = aJ
ay:
	cE = m.G1
	aL = 0
	if base.B2i32(cE == aL)|base.B2i32(aK == aL) != 0 {
		goto az
	}
	aM = R
aA:
	cH = m.G1
	if cH == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		l = G
		n = i
		o = f
		p = F
		q = j
		r = 4
		goto a
	}
	ak = aN
	goto ar
at:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	ct = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	R = cs
	ah = ct
	aJ = cu
	goto au
aC:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = R
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	aN = 0
	goto f
av:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aK = cB
	goto aw
ax:
	cD = *(*int32)(unsafe.Add(a, _consts[21]))
	ai = cD
	goto ay
az:
	m.StepsLeft = b - 1
	cF = Fn9509(m, ai, R, ah, 2)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aC
	}
	aM = cF
	goto aA
aB:
	aN = aM
	goto f
as:
	m.StepsLeft = b
	return ak
H:
	aP = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aQ = 2
	e = aP
	al = aQ
	am = base.B2i32(aP == aQ)
	goto I
J:
	if am != 0 {
		a1 = al
		goto N
	}
	if e == 0 {
		goto aD
	}
	if e&3 != 0 {
		goto aE
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = base.B2i32(cV&31 == 5)
	if aR == 0 {
		goto aF
	}
	an = aR
	goto K
aD:
	m.StepsLeft = b
	return e
aE:
	m.StepsLeft = b
	return e
aF:
	m.StepsLeft = b
	return e
L:
	aS = 0
	cX = m.G1
	if cX == 2 {
		goto aG
	}
	H = e
	aU = aS
aH:
	c4 = m.G1
	if c4 == 2 {
		goto aI
	}
	aV = aS
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	ao = aU
aL:
	dd = m.G1
	aW = 0
	if base.B2i32(dd == aW)|base.B2i32(aV == aW) != 0 {
		goto aM
	}
	aX = H
aN:
	dg = m.G1
	if dg == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dq = m.G1
	if dq == 1 {
		l = e
		n = an
		o = am
		p = F
		q = j
		r = 5
		goto a
	}
	a0 = aZ
	goto M
aG:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	H = c2
	aU = c3
	goto aH
aP:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = H
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ao
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	aZ = 0
	goto g
aI:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aV = da
	goto aJ
aK:
	m.StepsLeft = b - 1
	dc = Fn7584(m, H)
	a = m.M
	b = m.StepsLeft
	ao = dc
	goto aL
aM:
	m.StepsLeft = b - 1
	de = Fn9515(m, ao, H)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aP
	}
	aX = de
	goto aN
aO:
	aZ = aX
	goto g
O:
	m.StepsLeft = b
	return a1
}
func Fn10527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var q, I, ak, al, am, an, ao, bb, bc, bd, be, bf, bg, bh, k, bi int32
	var bj, J, ap, K, L, r, l, bk, N, aq, bl, ar, O, as, bm, bn int32
	var i, at, au, P, Q, R, s, bo, av, S, bp, bq, br, bs, bt, aw int32
	var bu, bv, j, ax, bw, bx, by, bz, bA, bB, bC, T, bD, ay, t, az int32
	var bE, u, bF, aA, bG, bH, U, bI, n, aB, bJ, bK, V, bL, bM, aC int32
	var bN, aD, bO, aE, aF, aG, bP, bQ, bR, bS, bT, bU, aH, bV, bW, bX int32
	var W, bY, aI, d, f, v, w, bZ, b0, aJ, x, X, Y, Z, aa, b1 int32
	var aK, aL, b2, b3, b4, b5, b6, ab, b7, b8, b9, y, ac, ad, ca, cb int32
	var cc, cd, ce, cf, cg, ae, ch, aM, ci, cj, af, ck, aN, cl, cm, aO int32
	var aP, cn, co, cp, cq, cr, cs, ag, ct, cu, cv, aQ, cw, cx, aR, o int32
	var aS, p, aT, cy, aU, ah, z, A, cz, B, cA, cB, cC, aV, cD, cE int32
	var aW, ai, aj, cF, cG, cH, aX, cI, C, D, E, F, G, H, cJ, cK int32
	var cL, cM, cN, cO, g, cP, cQ, cR int32
	h = 0
	aY = m.G1
	if aY == 2 {
		goto f
	}
	c = l0
	q = l1
	I = l2
	ak = h
	al = h
	am = h
	an = h
	ao = h
g:
	bb = m.G1
	if bb == 2 {
		goto h
	}
	k = h
i:
	bi = m.G1
	if bi == 0 {
		goto j
	}
	K = ak
	L = al
	r = am
	l = an
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	P = K
	Q = L
	R = r
	s = ao
m:
	bo = m.G1
	av = 0
	if base.B2i32(bo == av)|base.B2i32(k == av) != 0 {
		goto n
	}
	aI = R
o:
	d = P
	f = Q
	v = aI
	w = s
c:
	bZ = m.G1
	if bZ == 0 {
		goto p
	}
	aJ = c
q:
	x = aJ
	X = d
	Y = f
	Z = v
	aa = w
r:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	cx = m.G1
	if cx == 0 {
		goto u
	}
	aR = x
	o = X
	aS = Y
	p = Z
	aT = aa
v:
	cy = m.G1
	if cy == 0 {
		goto w
	}
	ah = aR
	z = aS
	A = aT
x:
	cz = m.G1
	if cz == 0 {
		goto y
	}
	B = ah
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	aV = B
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	aW = z
D:
	ai = aV
	aj = aW
E:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	aX = o
G:
	cI = m.G1
	if cI == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a3
	q = ba
	I = a4
	ak = a5
	al = a6
	am = a8
	an = a7
	ao = a9
	goto g
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = H
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = G
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 32
	m.StepsLeft = b
	return 0
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	k = bh
	goto i
j:
	bj = m.G0
	J = bj - 16
	m.G0 = J
	ap = 2
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ap
	K = base.B2i32(c <= 0)
	L = 1
	r = ap
	l = J
	goto k
l:
	if K == 0 {
		goto I
	}
	i = 0
	at = base.B2i32(i <= c)
	if i <= c {
		d = i
		f = i
		v = r
		w = at
		goto c
	}
	x = c
	X = i
	Y = i
	Z = r
	aa = at
	goto r
J:
	au = c - 1
	P = au
	Q = base.B2i32(au != 0)
	R = N
	s = aq
	goto m
I:
	N = 2
	aq = *(*int32)(unsafe.Add(a, uint32(c<<(uint(N)%32)+q-4)))
	bl = m.G0
	ar = 16
	O = bl - ar
	m.G0 = O
	m.StepsLeft = b - 1
	as = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = as
	bm = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bn = Fn10785(m, bm)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + ar
	if bn != 0 {
		goto J
	}
	d = c
	f = L
	v = N
	w = aq
	goto c
n:
	S = 0
	bp = m.G1
	if bp == 2 {
		goto K
	}
	j = s
	ax = S
L:
	bw = m.G1
	if bw == 2 {
		goto M
	}
	T = S
N:
	bD = m.G1
	if bD == 0 {
		goto O
	}
	t = ax
	az = S
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
	u = t
R:
	bF = m.G1
	aA = 0
	if base.B2i32(bF == aA)|base.B2i32(T == aA) != 0 {
		goto S
	}
	U = j
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	n = U
	aB = u
V:
	bJ = m.G1
	if bJ == 0 {
		goto W
	}
	V = aB
X:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(T == 1) != 0 {
		goto Y
	}
	aD = n
Z:
	bO = m.G1
	if bO == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bY = m.G1
	if bY == 1 {
		C = c
		D = P
		E = Q
		F = R
		G = s
		H = 0
		goto a
	}
	aI = W
	goto o
K:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(aw)))
	bv = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	j = bu
	ax = bv
	goto L
d:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aG
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	W = 0
	goto b
M:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	T = bC
	goto N
O:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	t = ay
	az = ay & 32768
	goto P
Q:
	if az != 0 {
		n = j
		aB = t
		goto V
	}
	u = int32(uint32(t)>>16) & 15
	goto R
S:
	m.StepsLeft = b - 1
	bG = Fn5961(m, j, u)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		aE = j
		aF = u
		aG = 0
		goto d
	}
	U = bG
	goto T
U:
	W = U
	goto b
W:
	bK = *(*int32)(unsafe.Add(a, uint32(n+28)))
	V = bK
	goto X
Y:
	m.StepsLeft = b - 1
	bM = Fn5961(m, n, V)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bN = m.G1
	if bN == aC {
		aE = n
		aF = V
		aG = aC
		goto d
	}
	aD = bM
	goto Z
aa:
	W = aD
	goto b
p:
	b0 = base.B2i32(d == f+base.B2i32(uint32(f) < uint32(d)))
	if d == f+base.B2i32(uint32(f) < uint32(d)) {
		aR = b0
		o = d
		aS = f
		p = v
		aT = w
		goto v
	}
	aJ = d
	goto q
s:
	aK = 0
	aL = 2
	b2 = m.G1
	if b2 == aL {
		goto ab
	}
	y = x
	ac = aK
	ad = aL
ac:
	ca = m.G1
	if ca == 2 {
		goto ad
	}
	ae = aK
ae:
	ch = m.G1
	aM = 0
	if base.B2i32(ch == aM)|base.B2i32(ae == aM) != 0 {
		goto af
	}
	af = y
ag:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(ae == 1) != 0 {
		goto ah
	}
ai:
	cm = m.G1
	if cm == 0 {
		goto aj
	}
ak:
	aQ = 1
	cw = m.G1
	if cw == aQ {
		C = x
		D = X
		E = Y
		F = Z
		G = aa
		H = aQ
		goto a
	}
	goto t
ab:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	y = b7
	ac = b8
	ad = b9
	goto ac
e:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aP
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	goto ak
ad:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ae = cg
	goto ae
af:
	m.StepsLeft = b - 1
	ci = Fn10805(m, y, ac, ad)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aO = y
		aP = 0
		goto e
	}
	af = ci
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5215(m, af)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cl = m.G1
	if cl == aN {
		aO = af
		aP = aN
		goto e
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aU = 2
	ah = 0
	z = aU
	A = base.B2i32(p == aU)
	goto x
y:
	if A != 0 {
		ai = ah
		aj = z
		goto E
	}
	B = l + 12
	goto z
A:
	m.StepsLeft = b - 1
	cB = Fn10483(m, p, B, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		C = B
		D = o
		E = z
		F = p
		G = A
		H = 2
		goto a
	}
	aV = cB
	goto B
C:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = cE
	goto D
F:
	m.StepsLeft = b - 1
	cG = Fn10487(m, o, q, I, ai, aj)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		C = ai
		D = o
		E = aj
		F = p
		G = A
		H = 3
		goto a
	}
	aX = cG
	goto G
H:
	m.G0 = l + 16
	m.StepsLeft = b
	return aX
}
func Fn10676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, d int32
	var f, D, s, i, af, ag, ah, aV, aW, aX, aY, aZ, a0, a1, t, a2 int32
	var E, a3, ai, F, a4, aj, a5, G, u, v, a6, H, j, g, p, a7 int32
	var ak, w, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, bi, I, x int32
	var J, al, am, an, bj, bk, bl, bm, bn, bo, bp, ao, bq, br, K, bs int32
	var bt, ap, aq, y, L, N, O, P, bu, ar, as, bv, bw, at, bx, by int32
	var bz, bA, bB, bC, bD, l, bE, bF, bG, au, bH, h, bI, z, n, bJ int32
	var bK, av, aw, ax, ay, az, aA, q, A, aB, aC, bL, aD, o, B, bM int32
	var Q, R, bN, aE, bO, C, bP, aF, S, aG, aH, T, U, V, W, bQ int32
	var X, bR, bS, bT, bU, Y, Z, aa, ab, ac, ad, ae, bV, bW, bX, bY int32
	var bZ, b0, e, b1, b2, b3 int32
	r = 0
	aI = m.G1
	if aI == 2 {
		goto g
	}
	d = l0
	f = l1
	D = l2
	s = l3
	i = l4
	af = r
	ag = r
	ah = r
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	t = r
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	H = D
	j = af
	g = ag
	p = ah
l:
	a7 = m.G1
	ak = 0
	if base.B2i32(a7 == ak)|base.B2i32(t == ak) != 0 {
		goto m
	}
	h = H
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
	z = d
	n = s
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	ay = z
	az = f
	aA = j
r:
	q = ay
	A = az
	aB = aA
	aC = p
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL == 0 {
		goto t
	}
	o = aB
	B = aC
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	R = B
w:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
y:
	C = R
d:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	aG = q
	aH = A
A:
	T = aG
	U = aH
	V = o
	W = C
e:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	X = T
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(t == 2) != 0 {
		goto F
	}
a:
	bU = m.G1
	if bU == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 32
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aN
	f = aU
	D = aO
	s = aP
	i = aQ
	af = aR
	ag = aS
	ah = aT
	goto h
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ae
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ad
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 32
	m.StepsLeft = b
	return 0
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	t = a1
	goto j
k:
	E = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[88]))
	ai = a3 + D&524287*20 + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = base.B2i32(F&256 == E)
	if F&256 == E {
		u = E
		v = a4
		goto c
	}
	aj = 1
	a5 = base.B2i32(d == 0)
	if d == 0 {
		u = aj
		v = a5
		goto c
	}
	G = d & 3
	if G != 0 {
		u = aj
		v = G
		goto c
	}
	u = base.B2i32(F&30 != 2)
	v = G
c:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	H = ai
	j = u
	g = a6
	p = v
	goto l
m:
	w = 0
	a8 = m.G1
	if a8 == 2 {
		goto H
	}
	I = d
	x = s
	J = j
	al = w
	am = w
	an = w
I:
	bj = m.G1
	if bj == 2 {
		goto J
	}
	ao = w
K:
	bq = m.G1
	if bq == 0 {
		goto L
	}
	y = x
	L = J
	N = al
	O = am
	P = an
M:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(ao == ar) != 0 {
		goto N
	}
	at = y
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bH = m.G1
	if bH == 1 {
		Y = d
		Z = f
		aa = H
		ab = s
		ac = j
		ad = p
		ae = 0
		goto b
	}
	h = au
	goto n
H:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+20))
	I = bd
	x = be
	J = bf
	al = bi
	am = bg
	an = bh
	goto I
Q:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = N
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	au = 0
	goto f
J:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ao = bp
	goto K
L:
	br = m.G0
	K = br - 16
	m.G0 = K
	bs = *(*int32)(unsafe.Add(a, _consts[88]))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+x&524287*20+17))))
	m.StepsLeft = b - 1
	ap = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ap
	if J != 0 {
		goto R
	}
	aq = 53274
S:
	y = x & -1610612737
	L = aq
	N = ap
	O = K
	P = bt<<2 + 12
	goto M
R:
	aq = 53530
	goto S
N:
	as = 1
	m.StepsLeft = b - 1
	bv = Fn5603(m, N, I, L, y, as, P)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == as {
		goto Q
	}
	at = bv
	goto O
P:
	m.G0 = O + 16
	au = at
	goto f
o:
	z = base.B2i32(f == 0)
	n = h + 12
	goto p
q:
	if z != 0 {
		T = z
		U = f
		V = j
		W = p
		goto e
	}
	bK = base.B2i32(g == 0)
	if g == 0 {
		T = bK
		U = f
		V = j
		W = p
		goto e
	}
	av = g << 2
	aw = 0
	ax = base.B2i32(av == aw)
	if ax == aw {
		goto T
	}
U:
	ay = n
	az = g
	aA = ax
	goto r
T:
	base.MemoryCopy(m, n, f+12, av)
	goto U
t:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	o = aD
	B = base.B2i32(aD == 0)
	goto u
v:
	if B != 0 {
		C = B
		goto d
	}
	Q = o & 3
	if Q != 0 {
		C = Q
		goto d
	}
	R = Q
	goto w
x:
	m.StepsLeft = b - 1
	Fn5611(m, h, o)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bO = m.G1
	if bO == aE {
		Y = q
		Z = A
		aa = h
		ab = n
		ac = o
		ad = R
		ae = aE
		goto b
	}
	goto y
z:
	aF = q + 4
	S = A - 1
	if S != 0 {
		q = aF
		A = S
		aB = o
		aC = C
		goto s
	}
	aG = aF
	aH = S
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(n+g<<2))) = i
	X = base.B2i32(i == 0)
	goto C
D:
	if X != 0 {
		goto a
	}
	if i&3 != 0 {
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn5611(m, h, i)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		Y = X
		Z = U
		aa = h
		ab = n
		ac = V
		ad = W
		ae = 2
		goto b
	}
	goto a
G:
	m.StepsLeft = b
	return h
}
func Fn11111(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ao, ap, aq, ar, as, g, at, au, av, aw, ax, ay, c, J, K int32
	var q, L, r, az, aA, aB, aC, aD, aE, aF, j, aG, aH, N, C, O int32
	var aI, aJ, D, aK, k, d, l, aL, P, aM, Q, aN, aO, E, aP, R int32
	var aQ, S, n, s, aR, T, F, aS, U, V, W, t, u, o, aT, aU int32
	var aV, aW, aX, aY, X, aZ, a0, v, G, a1, a2, a3, a4, a5, a6, a7 int32
	var Y, a8, Z, H, a9, aa, ba, bb, ab, bc, bd, be, bf, bg, bh, bi int32
	var ac, bj, bk, bl, ad, ae, bm, p, bn, bo, e, bp, bq, br, bs, bt int32
	var bu, h, af, ag, bv, bw, bx, ah, by, bz, w, bA, bB, ai, bC, aj int32
	var ak, al, bD, bE, bF, bG, bH, bI, bJ, bK, I, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, am, bT, bU, bV, bW, bX, bY, bZ, an, b0, b1, b2, b3 int32
	var b4, b5, b6, x, y, z, A, B, b7, b8, b9, ca, cb, cc, i, cd int32
	var ce, cf int32
	f = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	c = l0
	J = f
	K = f
	q = f
	L = f
	r = f
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	j = f
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	k = J
	d = K
	l = L
k:
	aL = m.G1
	if k != 0 {
		goto l
	}
	P = 1
m:
	if P != 0 {
		goto n
	}
	R = k
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	t = R
	u = q
	o = r
q:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	p = t
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	e = u
u:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	br = m.G1
	if br == 0 {
		goto x
	}
y:
	h = p
	af = e
	ag = o
z:
	bv = m.G1
	bw = m.G1
	if bw != 0 {
		goto A
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bx&8 != 0 {
		goto B
	}
	ai = d
C:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aj = ai
	ak = base.B2i32(bC&1 == 0)
D:
	if ak != 0 {
		goto E
	}
	al = 1
F:
	if al != 0 {
		goto G
	}
H:
	b6 = m.G1
	if b6 == 0 {
		goto I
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
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = at
	J = ax
	K = ay
	q = au
	L = av
	r = aw
	goto g
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = B
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	m.StepsLeft = b
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	j = aF
	goto i
j:
	aH = m.G0
	N = 16
	C = aH - N
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	O = c + 20
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+N))))
	if aI&1 == 0 {
		goto J
	}
	D = O
K:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	k = base.B2i32(aK != 1)
	d = D
	l = C
	goto k
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	D = aJ
	goto K
l:
	P = aL
	goto m
n:
	aM = m.G1
	Q = 0
	if base.B2i32(aM == Q)|base.B2i32(j == Q) != 0 {
		goto L
	}
	E = k
M:
	aP = m.G1
	if aP == 0 {
		h = E
		af = q
		ag = r
		goto z
	}
	R = E
	goto o
L:
	m.StepsLeft = b - 1
	aN = Fn8054(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		x = k
		y = d
		z = q
		A = r
		B = 0
		goto a
	}
	E = aN
	goto M
p:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	n = c + 4
b:
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s == 0 {
		goto N
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aR&8220 != 0 {
		goto O
	}
	U = s
P:
	V = U
Q:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	t = V
	u = W & 255
	o = W
	goto q
c:
	switch c {
	case 0:
		n = 28506244
		goto b
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if c&1 != 0 {
		goto T
	}
	S = 28507740
U:
	n = S
	goto b
S:
	n = 28506240
	goto b
R:
	n = 28506236
	goto b
T:
	S = 28506172
	goto U
N:
	V = 0
	goto Q
O:
	T = s
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(T+20)))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if aS&8220 != 0 {
		T = F
		goto V
	}
	U = F
	goto P
r:
	aU = m.G1
	if aU == 2 {
		goto W
	}
	v = t
	G = u
X:
	a1 = m.G1
	if a1 == 2 {
		goto Y
	}
	Y = 0
Z:
	a8 = m.G1
	if a8 == 0 {
		goto aa
	}
	H = G
ab:
	a9 = m.G1
	aa = 0
	if base.B2i32(a9 == aa)|base.B2i32(Y == aa) != 0 {
		goto ac
	}
	ab = v
ad:
	bc = m.G1
	if bc == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = 1
	bm = m.G1
	if bm == ae {
		x = t
		y = d
		z = u
		A = o
		B = ae
		goto a
	}
	p = ad
	goto s
W:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	v = aZ
	G = a0
	goto X
af:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = v
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = H
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	ad = 0
	goto d
Y:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Y = a7
	goto Z
aa:
	if G&-2 == 2 {
		goto ag
	}
	Z = 16
ah:
	H = Z
	goto ab
ag:
	Z = 8
	goto ah
ac:
	m.StepsLeft = b - 1
	ba = Fn5617(m, v, H, 27855584)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto af
	}
	ab = ba
	goto ad
ae:
	ad = ab
	goto d
t:
	bo = *(*int32)(unsafe.Add(a, uint32(p+20)))
	e = bo
	goto u
v:
	m.StepsLeft = b - 1
	Fn11110(m, p, e, d)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		x = p
		y = d
		z = e
		A = o
		B = 2
		goto a
	}
	goto w
x:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bs)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	bu = o&768 | bt&64767
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bu)
	goto y
A:
	aj = d
	ak = c
	goto D
B:
	ah = h + 20
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if by&1 == 0 {
		goto ai
	}
	w = ah
aj:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	bB = bA | 2048
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bB)
	ai = w
	goto C
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = bz
	goto aj
E:
	al = bv
	goto F
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 3) != 0 {
		goto ak
	}
al:
	goto H
ak:
	bE = m.G1
	if bE == 2 {
		goto am
	}
	I = h
an:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto ao
	}
	am = 0
ap:
	if base.B2i32(bL == 0)|base.B2i32(am == 0) != 0 {
		goto aq
	}
ar:
	bU = m.G1
	if bU == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b5 = m.G1
	if b5 == 1 {
		x = h
		y = aj
		z = af
		A = ag
		B = 3
		goto a
	}
	goto al
am:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	I = bK
	goto an
as:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + an
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = I
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + an
	goto e
ao:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	am = bS
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn8321(m, I)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto as
	}
	goto ar
I:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	m.G0 = l + 16
	m.StepsLeft = b
	return h
}
func Fn11351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, h, O, b, k, l, n, o, p, q, r, s int32
	var t, u, v, aF, aG, aH, aI, aJ, aK, aL, w, aM, aN, i, aO, aP int32
	var x, y, P, Q, R, aQ, S, T, aR, j, z, aS, U, V, aT, aU int32
	var g, A, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, B int32
	var C, D, E, F, G, H, I, J, K, L, N, a8, a9, W, ba, X int32
	var bb, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, bc int32
	var bd, be, bf, bg, bh, d, bi, bj, bk int32
	e = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	h = l0
	O = l1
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
d:
	aF = m.G1
	if aF == 2 {
		goto e
	}
	w = e
f:
	aM = m.G1
	if aM == 0 {
		goto g
	}
	i = O
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	j = h
	z = i
j:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(w == U) != 0 {
		goto k
	}
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	g = j
	A = z
a:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	B = A
	C = b
	D = l
	E = n
	F = o
	G = p
	H = q
	I = r
	J = s
	K = t
	L = u
	N = v
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(w == 1) != 0 {
		goto p
	}
	X = g
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 56
	aq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h = ar
	O = as
	b = at
	k = au
	l = aE
	n = av
	o = aw
	p = ax
	q = ay
	r = az
	s = aA
	t = aB
	u = aC
	v = aD
	goto d
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = al
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ab
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 56
	m.StepsLeft = f
	return 0
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	w = aL
	goto f
g:
	aN = *(*int32)(unsafe.Add(a, _consts[23]))
	i = aN
	goto h
i:
	if i != 0 {
		g = h
		A = i
		goto a
	}
	aP = m.G0
	x = 16
	y = aP - x
	m.G0 = y
	m.StepsLeft = f - 1
	P = Fn11098(m)
	a = m.M
	f = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P+28)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q+x)))
	S = *(*int32)(unsafe.Add(a, uint32(aQ+32)))
	m.G0 = y + x
	T = base.B2i32(S == R)
	if S == R {
		g = h
		A = T
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[97]))
	j = aR
	z = T
	goto j
k:
	V = 0
	m.StepsLeft = f - 1
	Fn5041(m, j, 25209633, V)
	a = m.M
	f = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		Y = j
		Z = z
		aa = b
		ab = l
		ac = n
		ad = o
		ae = p
		af = q
		ag = r
		ah = s
		ai = t
		aj = u
		ak = v
		al = V
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	B = aW
	C = a7
	D = a6
	E = aX
	F = aY
	G = aZ
	H = a0
	I = a1
	J = a2
	K = a3
	L = a4
	N = a5
	goto o
p:
	m.StepsLeft = f - 1
	a9 = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, B, E, F, G, H, I, J, K, L, N, D, C)
	a = m.M
	f = m.StepsLeft
	W = 1
	ba = m.G1
	if ba == W {
		Y = g
		Z = B
		aa = C
		ab = D
		ac = E
		ad = F
		ae = G
		af = H
		ag = I
		ah = J
		ai = K
		aj = L
		ak = N
		al = W
		goto b
	}
	X = a9
	goto q
r:
	m.StepsLeft = f
	return X
}
func Fn11371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, Q, R, S, T, U, b, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, g, y, c, h, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, am, an, ao, ap, aq, ar, as int32
	var N, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var aJ, O, aK, aL, P, aM, aN, aO, aP, aQ, aR, aS, d, aT, aU, aV int32
	e = 0
	Q = m.G1
	if Q == 2 {
		goto a
	}
	g = l0
	y = l1
	c = l2
	h = l3
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
	I = e
	J = e
	K = e
	L = e
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	N = e
d:
	at = m.G1
	if at == 0 {
		goto e
	}
	i = y
	j = c
	k = z
	l = A
	n = B
	o = C
	p = D
	q = E
	r = F
	s = G
	t = H
	u = I
	v = J
	w = K
	x = L
f:
	aJ = m.G1
	O = 0
	if base.B2i32(aJ == O)|base.B2i32(N == O) != 0 {
		goto g
	}
	P = g
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 68
	U = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = V
	y = W
	c = X
	h = Y
	z = al
	A = Z
	B = aa
	C = ab
	D = ac
	E = ad
	F = ae
	G = af
	H = ag
	I = ah
	J = ai
	K = aj
	L = ak
	goto b
j:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 68
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	N = as
	goto d
e:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aD = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aE = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aG = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aH = *(*int32)(unsafe.Add(a, uint32(c+52)))
	aI = *(*int32)(unsafe.Add(a, uint32(c+56)))
	i = au
	j = aI
	k = aH
	l = av
	n = aw
	o = ax
	p = ay
	q = az
	r = aA
	s = aB
	t = aC
	u = aD
	v = aE
	w = aF
	x = aG
	goto f
g:
	m.StepsLeft = f - 1
	aK = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, t, u, v, w, x, k, j)
	a = m.M
	f = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto j
	}
	P = aK
	goto h
i:
	m.StepsLeft = f
	return P
}
func Fn11404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, s, t int32
	var J, aq, ab, ar, ac, be, bf, bg, bh, bi, bj, bk, h, bl, bm, as int32
	var c, u, bn, at, K, bo, bp, bq, br, bs, L, bt, bu, bv, bw, d int32
	var i, v, au, bx, by, bz, bA, bB, bC, bD, ad, bE, j, bF, bG, av int32
	var aw, ax, N, O, bH, ae, ay, bI, az, bJ, bK, bL, aA, bM, aB, P int32
	var Q, bN, bO, af, bP, aC, bQ, bR, aD, aE, aF, aG, bS, bT, bU, bV int32
	var bW, bX, R, bY, bZ, b0, aH, b1, S, b2, aI, ag, k, b3, aJ, b4 int32
	var f, w, l, b5, aK, b6, aL, b7, n, b8, b9, o, ca, aM, cb, p int32
	var cc, cd, ce, cf, cg, x, ch, ci, cj, ck, cl, aN, aO, aP, ah, T int32
	var cm, cn, co, cp, cq, cr, cs, U, ct, cu, aQ, cv, cw, y, V, W int32
	var cx, aR, cy, aS, cz, cA, ai, cB, X, cC, aT, Y, cD, cE, aU, cF int32
	var z, cG, aV, aW, aj, ak, cH, cI, cJ, aX, cK, aY, cL, al, am, an int32
	var ao, cM, cN, cO, cP, cQ, cR, A, cS, cT, cU, aZ, cV, ap, cW, B int32
	var cX, Z, cY, a0, cZ, c0, aa, c1, c2, c3, c4, c5, a1, c6, q, c7 int32
	var C, D, E, F, G, H, I, c8, c9, da, db, dc, dd, g, de, df int32
	var dg int32
	r = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	s = l0
	t = l1
	J = l2
	aq = r
	ab = r
	ar = r
	ac = r
i:
	be = m.G1
	if be == 2 {
		goto j
	}
	h = r
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	c = aq
	u = ar
m:
	bn = m.G1
	at = 0
	if base.B2i32(bn == at)|base.B2i32(h == at) != 0 {
		goto n
	}
	S = ab
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	ag = J
	k = ac
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	f = ag
	w = S
	l = u
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	n = t
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
	o = s
w:
	ca = m.G1
	if o != 0 {
		goto x
	}
	aM = 1
y:
	if aM != 0 {
		goto z
	}
	B = l
A:
	cX = m.G1
	if cX != 0 {
		goto B
	}
	Z = c + 4
C:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	aa = f
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	a1 = B
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
K:
	q = a1
a:
	c7 = m.G1
	if c7 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = a7
	t = bd
	J = a8
	aq = a9
	ab = ba
	ar = bb
	ac = bc
	goto i
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = I
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 28
	m.StepsLeft = b
	return 0
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	h = bk
	goto k
l:
	bm = m.G0
	as = bm - 16
	m.G0 = as
	c = as
	u = 2
	goto m
n:
	K = 0
	bo = m.G1
	if bo == 2 {
		goto M
	}
	d = J
	i = 27870416
	v = K
	au = K
N:
	bx = m.G1
	if bx == 2 {
		goto O
	}
	ad = K
P:
	bE = m.G1
	if bE != 0 {
		goto Q
	}
	j = base.B2i32(d == 0)
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	ax = K
	N = v
	O = j
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
V:
	bI = m.G1
	az = 0
	if base.B2i32(bI == az)|base.B2i32(ad == az) != 0 {
		goto W
	}
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
Z:
	bL = m.G1
	if bL == 0 {
		goto aa
	}
	P = N
	Q = O
c:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
	af = i
ac:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(ad == 1) != 0 {
		goto ad
	}
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b1 = m.G1
	if b1 == 1 {
		C = s
		D = t
		E = J
		F = ab
		G = u
		H = ac
		I = 0
		goto b
	}
	S = aH
	goto o
M:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	bu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d = bt
	i = bu
	v = bw
	au = bv
	goto N
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aG
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aE
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	aH = 0
	goto e
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ad = bD
	goto P
Q:
	j = au
	goto R
S:
	if j != 0 {
		P = v
		Q = j
		goto c
	}
	if d&3 != 0 {
		P = v
		Q = j
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&31 != 12 {
		P = v
		Q = j
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aw = av & -2
	ax = aw
	N = av
	O = aw
	goto T
U:
	ae = ax
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ae {
		goto Z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if ay != 0 {
		ae = ay
		goto ag
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn5081(m, O, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		aD = i
		aE = N
		aF = O
		aG = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aA = d + 20
	if N&1 != 0 {
		goto ah
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bM
ai:
	aH = aB
	goto e
ah:
	aB = aA
	goto ai
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	af = bO
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5082(m, d, af)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bQ = m.G1
	if bQ == aC {
		aD = af
		aE = P
		aF = Q
		aG = aC
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S+160))))
	ag = aI
	k = aI & 16
	goto q
r:
	if k != 0 {
		q = u
		goto a
	}
	aJ = 3
	if ag&aJ == aJ {
		q = u
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S+24)))
	f = b4
	w = c + 12
	l = 2
	goto s
t:
	aK = 0
	m.StepsLeft = b - 1
	b6 = Fn11405(m, f, s, t, aK, aK, w)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b7 = m.G1
	if b7 == aL {
		C = s
		D = t
		E = f
		F = w
		G = l
		H = k
		I = aL
		goto b
	}
	n = b6
	goto u
v:
	if n < 0 {
		q = l
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = b9
	goto w
x:
	aM = ca
	goto y
z:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 2) != 0 {
		goto aj
	}
	ap = l
ak:
	cW = m.G1
	if cW == 0 {
		q = ap
		goto a
	}
	B = ap
	goto A
aj:
	p = 0
	cc = m.G1
	if cc == 2 {
		goto al
	}
	aN = p
	aO = p
	aP = p
	ah = p
	T = p
am:
	cm = m.G1
	if cm == 2 {
		goto an
	}
	U = p
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
	y = aN
	V = aO
	W = aP
aq:
	cx = m.G1
	if V != 0 {
		goto ar
	}
	aR = 1
as:
	if aR != 0 {
		goto at
	}
	X = y
au:
	cC = m.G1
	if cC == 0 {
		goto av
	}
	Y = V
aw:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(U == 1) != 0 {
		goto ax
	}
	z = X
ay:
	cG = m.G1
	if cG == 0 {
		goto az
	}
	aj = Y
	ak = T
aA:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(U == 2) != 0 {
		goto aB
	}
	aX = ah
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
aE:
	aY = z
aF:
	cL = m.G1
	if cL == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cV = m.G1
	if cV == 1 {
		C = o
		D = n
		E = f
		F = w
		G = l
		H = k
		I = 2
		goto b
	}
	ap = aZ
	goto ak
al:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(x)))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aN = ch
	aO = cl
	aP = ci
	ah = ck
	T = cj
	goto am
d:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ao
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(A))) = al
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ah
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	aZ = 0
	goto g
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	U = cs
	goto ao
ap:
	cu = m.G0
	aQ = cu - 16
	m.G0 = aQ
	cv = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	cw = Fn5760(m, 24)
	a = m.M
	b = m.StepsLeft
	y = cv
	V = base.B2i32(cw == 0)
	W = aQ
	goto aq
ar:
	aR = cx
	goto as
at:
	cy = m.G1
	aS = 0
	if base.B2i32(cy == aS)|base.B2i32(U == aS) != 0 {
		goto aH
	}
	ai = y
aI:
	cB = m.G1
	if cB == 0 {
		aY = ai
		goto aF
	}
	X = ai
	goto au
aH:
	m.StepsLeft = b - 1
	cz = Fn5607(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		al = y
		am = V
		an = T
		ao = 0
		goto d
	}
	ai = cz
	goto aI
av:
	m.StepsLeft = b - 1
	aT = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aT
	Y = aT
	goto aw
ax:
	m.StepsLeft = b - 1
	cE = Fn5606(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cF = m.G1
	if cF == aU {
		al = X
		am = Y
		an = T
		ao = aU
		goto d
	}
	z = cE
	goto ay
az:
	aV = z + 20
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = z + 12
	*(*int64)(unsafe.Add(a, uint32(aW))) = 0
	aj = aV
	ak = aW
	goto aA
aB:
	m.StepsLeft = b - 1
	cI = Fn5704(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		al = z
		am = aj
		an = ak
		ao = 2
		goto d
	}
	aX = cI
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX
	goto aE
aG:
	m.G0 = W + 16
	aZ = aY
	goto g
B:
	Z = w
	goto C
D:
	a0 = 0
	m.StepsLeft = b - 1
	cZ = Fn11392(m, f, n, o, Z, a0, a0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		C = o
		D = n
		E = f
		F = Z
		G = B
		H = k
		I = 3
		goto b
	}
	aa = cZ
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c2 != 0 {
		q = B
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	c4 = Fn11394(m, aa)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		C = o
		D = n
		E = aa
		F = Z
		G = B
		H = k
		I = 4
		goto b
	}
	a1 = c4
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	goto K
L:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
}
func Fn11406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, s, t int32
	var J, aq, ab, ar, ac, be, bf, bg, bh, bi, bj, bk, h, bl, bm, as int32
	var c, u, bn, at, K, bo, bp, bq, br, bs, L, bt, bu, bv, bw, d int32
	var i, v, au, bx, by, bz, bA, bB, bC, bD, ad, bE, j, bF, bG, av int32
	var aw, ax, N, O, bH, ae, ay, bI, az, bJ, bK, bL, aA, bM, aB, P int32
	var Q, bN, bO, af, bP, aC, bQ, bR, aD, aE, aF, aG, bS, bT, bU, bV int32
	var bW, bX, R, bY, bZ, b0, aH, b1, S, b2, aI, ag, k, b3, aJ, b4 int32
	var f, w, l, b5, aK, b6, aL, b7, n, b8, b9, o, ca, aM, cb, p int32
	var cc, cd, ce, cf, cg, x, ch, ci, cj, ck, cl, aN, aO, aP, ah, T int32
	var cm, cn, co, cp, cq, cr, cs, U, ct, cu, aQ, cv, cw, y, V, W int32
	var cx, aR, cy, aS, cz, cA, ai, cB, X, cC, aT, Y, cD, cE, aU, cF int32
	var z, cG, aV, aW, aj, ak, cH, cI, cJ, aX, cK, aY, cL, al, am, an int32
	var ao, cM, cN, cO, cP, cQ, cR, A, cS, cT, cU, aZ, cV, ap, cW, B int32
	var cX, Z, cY, a0, cZ, c0, aa, c1, c2, c3, c4, c5, a1, c6, q, c7 int32
	var C, D, E, F, G, H, I, c8, c9, da, db, dc, dd, g, de, df int32
	var dg int32
	r = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	s = l0
	t = l1
	J = l2
	aq = r
	ab = r
	ar = r
	ac = r
i:
	be = m.G1
	if be == 2 {
		goto j
	}
	h = r
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	c = aq
	u = ar
m:
	bn = m.G1
	at = 0
	if base.B2i32(bn == at)|base.B2i32(h == at) != 0 {
		goto n
	}
	S = ab
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	ag = J
	k = ac
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	f = ag
	w = S
	l = u
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	n = t
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
	o = s
w:
	ca = m.G1
	if o != 0 {
		goto x
	}
	aM = 1
y:
	if aM != 0 {
		goto z
	}
	B = l
A:
	cX = m.G1
	if cX != 0 {
		goto B
	}
	Z = c + 4
C:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	aa = f
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	a1 = B
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
K:
	q = a1
a:
	c7 = m.G1
	if c7 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = a7
	t = bd
	J = a8
	aq = a9
	ab = ba
	ar = bb
	ac = bc
	goto i
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = I
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 28
	m.StepsLeft = b
	return 0
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	h = bk
	goto k
l:
	bm = m.G0
	as = bm - 16
	m.G0 = as
	c = as
	u = 2
	goto m
n:
	K = 0
	bo = m.G1
	if bo == 2 {
		goto M
	}
	d = J
	i = 27870416
	v = K
	au = K
N:
	bx = m.G1
	if bx == 2 {
		goto O
	}
	ad = K
P:
	bE = m.G1
	if bE != 0 {
		goto Q
	}
	j = base.B2i32(d == 0)
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	ax = K
	N = v
	O = j
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
V:
	bI = m.G1
	az = 0
	if base.B2i32(bI == az)|base.B2i32(ad == az) != 0 {
		goto W
	}
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
Z:
	bL = m.G1
	if bL == 0 {
		goto aa
	}
	P = N
	Q = O
c:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
	af = i
ac:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(ad == 1) != 0 {
		goto ad
	}
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b1 = m.G1
	if b1 == 1 {
		C = s
		D = t
		E = J
		F = ab
		G = u
		H = ac
		I = 0
		goto b
	}
	S = aH
	goto o
M:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	bu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d = bt
	i = bu
	v = bw
	au = bv
	goto N
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aG
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aE
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	aH = 0
	goto e
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ad = bD
	goto P
Q:
	j = au
	goto R
S:
	if j != 0 {
		P = v
		Q = j
		goto c
	}
	if d&3 != 0 {
		P = v
		Q = j
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&31 != 12 {
		P = v
		Q = j
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aw = av & -2
	ax = aw
	N = av
	O = aw
	goto T
U:
	ae = ax
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ae {
		goto Z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if ay != 0 {
		ae = ay
		goto ag
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn5081(m, O, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		aD = i
		aE = N
		aF = O
		aG = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aA = d + 20
	if N&1 != 0 {
		goto ah
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bM
ai:
	aH = aB
	goto e
ah:
	aB = aA
	goto ai
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	af = bO
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5082(m, d, af)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bQ = m.G1
	if bQ == aC {
		aD = af
		aE = P
		aF = Q
		aG = aC
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S+160))))
	ag = aI
	k = aI & 16
	goto q
r:
	if k != 0 {
		q = u
		goto a
	}
	aJ = 3
	if ag&aJ == aJ {
		q = u
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S+24)))
	f = b4
	w = c + 12
	l = 2
	goto s
t:
	aK = 0
	m.StepsLeft = b - 1
	b6 = Fn11405(m, f, s, t, aK, aK, w)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b7 = m.G1
	if b7 == aL {
		C = s
		D = t
		E = f
		F = w
		G = l
		H = k
		I = aL
		goto b
	}
	n = b6
	goto u
v:
	if n < 0 {
		q = l
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = b9
	goto w
x:
	aM = ca
	goto y
z:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 2) != 0 {
		goto aj
	}
	ap = l
ak:
	cW = m.G1
	if cW == 0 {
		q = ap
		goto a
	}
	B = ap
	goto A
aj:
	p = 0
	cc = m.G1
	if cc == 2 {
		goto al
	}
	aN = p
	aO = p
	aP = p
	ah = p
	T = p
am:
	cm = m.G1
	if cm == 2 {
		goto an
	}
	U = p
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
	y = aN
	V = aO
	W = aP
aq:
	cx = m.G1
	if V != 0 {
		goto ar
	}
	aR = 1
as:
	if aR != 0 {
		goto at
	}
	X = y
au:
	cC = m.G1
	if cC == 0 {
		goto av
	}
	Y = V
aw:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(U == 1) != 0 {
		goto ax
	}
	z = X
ay:
	cG = m.G1
	if cG == 0 {
		goto az
	}
	aj = Y
	ak = T
aA:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(U == 2) != 0 {
		goto aB
	}
	aX = ah
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
aE:
	aY = z
aF:
	cL = m.G1
	if cL == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cV = m.G1
	if cV == 1 {
		C = o
		D = n
		E = f
		F = w
		G = l
		H = k
		I = 2
		goto b
	}
	ap = aZ
	goto ak
al:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(x)))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aN = ch
	aO = cl
	aP = ci
	ah = ck
	T = cj
	goto am
d:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ao
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(A))) = al
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ah
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	aZ = 0
	goto g
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	U = cs
	goto ao
ap:
	cu = m.G0
	aQ = cu - 16
	m.G0 = aQ
	cv = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	cw = Fn5760(m, 24)
	a = m.M
	b = m.StepsLeft
	y = cv
	V = base.B2i32(cw == 0)
	W = aQ
	goto aq
ar:
	aR = cx
	goto as
at:
	cy = m.G1
	aS = 0
	if base.B2i32(cy == aS)|base.B2i32(U == aS) != 0 {
		goto aH
	}
	ai = y
aI:
	cB = m.G1
	if cB == 0 {
		aY = ai
		goto aF
	}
	X = ai
	goto au
aH:
	m.StepsLeft = b - 1
	cz = Fn5607(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		al = y
		am = V
		an = T
		ao = 0
		goto d
	}
	ai = cz
	goto aI
av:
	m.StepsLeft = b - 1
	aT = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aT
	Y = aT
	goto aw
ax:
	m.StepsLeft = b - 1
	cE = Fn5606(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cF = m.G1
	if cF == aU {
		al = X
		am = Y
		an = T
		ao = aU
		goto d
	}
	z = cE
	goto ay
az:
	aV = z + 20
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = z + 12
	*(*int64)(unsafe.Add(a, uint32(aW))) = 0
	aj = aV
	ak = aW
	goto aA
aB:
	m.StepsLeft = b - 1
	cI = Fn5704(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		al = z
		am = aj
		an = ak
		ao = 2
		goto d
	}
	aX = cI
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX
	goto aE
aG:
	m.G0 = W + 16
	aZ = aY
	goto g
B:
	Z = w
	goto C
D:
	a0 = 0
	m.StepsLeft = b - 1
	cZ = Fn11392(m, f, n, o, Z, a0, a0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		C = o
		D = n
		E = f
		F = Z
		G = B
		H = k
		I = 3
		goto b
	}
	aa = cZ
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c2 != 0 {
		q = B
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	c4 = Fn11397(m, aa)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		C = o
		D = n
		E = aa
		F = Z
		G = B
		H = k
		I = 4
		goto b
	}
	a1 = c4
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	goto K
L:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
}
func Fn11926(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ah, ai, aj, ak, al, g, am, an, ao, ap, aq, ar, t, b, C int32
	var D, n, j, as, at, au, av, aw, ax, ay, u, az, E, aA, d, k int32
	var aB, aC, l, F, G, e, h, H, o, p, aD, aE, v, I, J, q int32
	var K, aF, L, aG, aH, N, O, r, aI, P, Q, aJ, aK, R, S, s int32
	var w, T, U, aL, x, y, z, A, aM, V, aN, aO, aP, aQ, aR, aS int32
	var aT, W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, B, a3, Y, Z int32
	var a4, a5, a6, a7, a8, a9, ba, bb, aa, bc, bd, be, bf, bg, ab, bh int32
	var bi, ac, ad, ae, af, ag, bj, bk, bl, bm, bn, bo, i, bp, bq, br int32
	_ = a4
	f = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	t = l0
	b = l1
	C = f
	D = f
	n = f
	j = f
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	u = f
g:
	az = m.G1
	if az == 0 {
		goto h
	}
	d = C
	k = D
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	e = d
	h = k
	H = f
	o = n
	p = j
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
m:
	aF = m.G1
	L = 0
	if base.B2i32(aF == L)|base.B2i32(u == L) != 0 {
		goto n
	}
	N = h
o:
	O = e
	r = N
p:
	aI = m.G1
	if aI == 0 {
		goto q
	}
	S = O
r:
	s = S
	w = r
	T = o
	U = p
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	x = s
	y = w
	z = T
	A = U
a:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(u == 1) != 0 {
		goto u
	}
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 24
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = am
	b = ar
	C = an
	D = ao
	n = ap
	j = aq
	goto e
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = af
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = c
	return 0
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	u = ay
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+40)))
	d = E
	k = base.B2i32(E == aA)
	goto i
j:
	if k == 0 {
		goto x
	}
	if d < 0 {
		x = d
		y = k
		z = n
		A = j
		goto a
	}
	if d != 0 {
		goto y
	}
	l = 64
z:
	if 1073741824 <= uint32(l) {
		x = d
		y = k
		z = l
		A = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	e = G
	h = l << 2
	H = base.B2i32(G == 0)
	o = l
	p = F
	goto k
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b+32)))
	s = d
	w = aC
	T = n
	U = j
	goto s
y:
	l = d << 1
	goto z
l:
	if H != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	I = aE - v
	J = v + e
	q = (-12 - J) & 3
	if uint32(I) < uint32(q) {
		goto c
	}
	if !(uint32(I-q) < uint32(h)) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = q + (v + h)
		K = J + 12
		O = K
		r = q + K
		goto p
	}
c:
	goto m
n:
	m.StepsLeft = c - 1
	aG = Fn11570(m, p, h, 4)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		ac = e
		ad = h
		ae = o
		af = p
		ag = 0
		goto b
	}
	N = aG
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if P != 0 {
		goto A
	}
	R = 0
B:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = o
	*(*int32)(unsafe.Add(a, uint32(b+32))) = r
	S = R
	goto r
A:
	Q = P << 2
	if Q != 0 {
		goto C
	}
D:
	aK = *(*int32)(unsafe.Add(a, uint32(b+36)))
	R = aK
	goto B
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	base.MemoryCopy(m, r, aJ, Q)
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(w+s<<2))) = t
	m.StepsLeft = c
	return 0
u:
	V = 0
	aN = m.G1
	if aN == 2 {
		goto E
	}
	W = V
F:
	aU = m.G1
	if aU == 2 {
		goto G
	}
	X = V
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	B = W
J:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto K
	}
L:
	a6 = m.G1
	if a6 == 0 {
		goto M
	}
N:
	ab = 1
	bh = m.G1
	if bh == ab {
		ac = x
		ad = y
		ae = z
		af = A
		ag = ab
		goto b
	}
	goto v
E:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	W = aT
	goto F
O:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + aa
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = B
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + aa
	goto N
G:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto H
I:
	a2 = *(*int32)(unsafe.Add(a, _consts[98]))
	B = a2
	goto J
K:
	Z = 1
	m.StepsLeft = c - 1
	a4 = Fn12642(m, 25393233, 33, Z, B)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == Z {
		goto O
	}
	goto L
M:
	m.StepsLeft = c - 1
	Fn12489(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12018(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, b, l, U, V, W, X, Y, Z, aa, C, D, aY, aZ, a0 int32
	var a1, a2, a3, a4, E, a5, a6, n, ab, a7, ac, ad, o, ae, a8, a9 int32
	var af, ba, p, i, q, r, s, F, G, H, bb, bc, ag, bd, t, u int32
	var v, be, ah, bf, bg, bh, bi, bj, w, bk, bl, bm, bn, x, I, J int32
	var K, bo, bp, bq, br, bs, bt, bu, bv, ai, aj, bw, bx, ak, by, bz int32
	var bA, bB, bC, bD, bE, y, bF, bG, bH, al, bI, L, bJ, am, an, N int32
	var O, ao, ap, aq, bK, bL, z, bM, bN, bO, bP, bQ, j, bR, bS, bT int32
	var bU, bV, bW, A, P, Q, R, S, ar, bX, bY, bZ, b0, b1, b2, b3 int32
	var as, b4, at, g, au, b5, b6, T, av, aw, B, b7, ax, b8, b9, ay int32
	var h, ca, cb, cc, cd, ce, cf, cg, ch, k, ci, cj, ck, az, aA, cl int32
	var aB, cm, aC, aD, aE, aF, aG, aH, cn, co, cp, cq, cr, cs, d, ct int32
	var cu, cv int32
	var cw, cx int64
	e = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	b = l0
	l = l1
	U = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	C = e
	D = e
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	E = e
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	p = l
	i = U
	q = V
	r = W
	s = X
	F = Y
	G = Z
	H = aa
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	t = r
	u = C
	v = D
l:
	be = m.G1
	ah = 0
	if base.B2i32(be == ah)|base.B2i32(E == ah) != 0 {
		goto m
	}
	L = q
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	an = b
p:
	N = an
	O = L
	ao = t
	ap = u
	aq = v
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
s:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(E == 1) != 0 {
		goto t
	}
	aB = N
u:
	cm = m.G1
	if cm == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 44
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
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = aN
	l = aX
	U = aO
	V = aP
	W = aQ
	X = aR
	Y = aS
	Z = aT
	aa = aU
	C = aV
	D = aW
	goto f
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aH
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aG
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 44
	m.StepsLeft = f
	return 0
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	E = a4
	goto h
i:
	a6 = m.G0
	n = a6 - 16
	m.G0 = n
	ab = b + 28
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l+8)))
	o = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ae = ad - o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	a8 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o - a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	af = b + 32
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	p = o
	i = n
	q = ae
	r = base.B2i32(ba != o)
	s = ad
	F = ac
	G = a9
	H = af
	goto j
k:
	if r != 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if s == bc {
		ag = b + 40
		bd = *(*int32)(unsafe.Add(a, uint32(ag)))
		N = ag
		O = bd
		ao = r
		ap = C
		aq = D
		goto q
	}
w:
	t = b + 40
	u = b + 4
	v = b + 364
	goto l
m:
	bf = m.G1
	if bf == 2 {
		goto x
	}
	x = u
	I = v
	J = p
	K = q
y:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto z
	}
	ai = 0
A:
	if base.B2i32(bo == 0)|base.B2i32(ai == 0) != 0 {
		goto B
	}
	ak = x
C:
	by = m.G1
	if by == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bI = m.G1
	if bI == 1 {
		aC = b
		aD = q
		aE = t
		aF = u
		aG = v
		aH = 0
		goto a
	}
	L = al
	goto n
x:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bk
	I = bl
	J = bm
	K = bn
	goto y
E:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aj
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	al = 0
	goto b
z:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ai = bv
	goto A
B:
	aj = 0
	m.StepsLeft = f - 1
	bw = Fn11624(m, x, I, J, K, aj)
	a = m.M
	f = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto E
	}
	ak = bw
	goto C
D:
	al = ak
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	am = b + 36
	*(*int32)(unsafe.Add(a, uint32(am))) = s
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	an = am
	goto p
r:
	cw = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = cw
	goto s
t:
	z = 0
	bM = m.G1
	if bM == 2 {
		goto F
	}
	A = G
	P = F
	Q = z
	R = i
	S = O
	ar = z
G:
	bX = m.G1
	if bX == 2 {
		goto H
	}
	as = z
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	g = ar
	au = z
K:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
M:
	b7 = m.G1
	ax = 0
	if base.B2i32(b7 == ax)|base.B2i32(as == ax) != 0 {
		goto N
	}
	ay = g
O:
	h = ay
P:
	ca = m.G1
	if ca == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 1
	cl = m.G1
	if cl == aA {
		aC = N
		aD = O
		aE = ao
		aF = ap
		aG = aq
		aH = aA
		goto a
	}
	aB = az
	goto u
F:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = bR
	P = bW
	Q = bS
	R = bT
	S = bU
	ar = bV
	goto G
R:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = g
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	az = 0
	goto c
H:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b3
	goto I
J:
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	g = at
	au = base.B2i32(at == 0)
	goto K
L:
	if au != 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	T = *(*int32)(unsafe.Add(a, uint32(g+8)))
	av = b6 - T
	aw = g + T
	B = (-12 - aw) & 3
	if uint32(av) < uint32(B) {
		goto d
	}
	if !(uint32(av-B) < 20) {
		*(*int32)(unsafe.Add(a, uint32(g+8))) = B + T + 20
		h = B + (aw + 12)
		goto P
	}
d:
	goto M
N:
	m.StepsLeft = f - 1
	b8 = Fn11570(m, A, 20, 4)
	a = m.M
	f = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto R
	}
	ay = b8
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(Q)
	cb = 63
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cb)
	cx = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cx
	az = h
	goto c
v:
	m.G0 = i + 16
	m.StepsLeft = f
	return aB
}
func Fn12089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aw, ax, ay, az, aA, e, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var d, o, l, p, X, Y, D, q, r, aK, aL, aM, aN, aO, aP, aQ int32
	var s, aR, Z, aa, b, E, aS, ab, ac, aT, aU, n, aV, t, aW, aX int32
	var aY, u, v, w, x, aZ, ad, a0, ae, af, ag, ah, a1, F, a2, ai int32
	var y, a3, aj, a4, ak, a5, a6, a7, z, G, H, al, a8, A, a9, ba int32
	var bb, bc, bd, h, be, bf, bg, bh, bi, bj, bk, bl, B, I, J, K int32
	var L, N, O, am, bm, bn, bo, bp, bq, br, bs, an, bt, ao, j, ap int32
	var bu, bv, P, aq, ar, C, bw, as, bx, by, at, f, bz, bA, bB, bC int32
	var bD, bE, bF, bG, i, bH, bI, bJ, au, bK, av, bL, Q, R, S, T int32
	var U, V, W, bM, bN, bO, bP, bQ, bR, g, bS, bT, bU int32
	var bV, bW, bX, bY int64
	k = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	d = l0
	o = l1
	l = l2
	p = l3
	X = k
	Y = k
	D = k
	q = k
	r = k
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	s = k
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	b = X
	E = Y
i:
	aS = m.G1
	ab = 0
	if base.B2i32(aS == ab)|base.B2i32(s == ab) != 0 {
		goto j
	}
	n = E
k:
	aV = m.G1
	if aV != 0 {
		goto l
	}
	t = base.B2i32(n == 0)
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	u = n
	v = t
	w = q
	x = r
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
q:
	ae = u
	af = v
	ag = w
	ah = x
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	z = d
	G = l
	H = ae
	al = af
t:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 2) != 0 {
		goto u
	}
	av = z
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aB
	o = aJ
	l = aC
	p = aD
	X = aE
	Y = aF
	D = aG
	q = aH
	r = aI
	goto e
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = W
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = V
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 36
	m.StepsLeft = c
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	s = aQ
	goto g
h:
	Z = m.G0
	aa = Z - 32
	m.G0 = aa
	b = aa
	E = Z
	goto i
j:
	ac = 1
	m.StepsLeft = c - 1
	aT = Fn12083(m, d, o, ac)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == ac {
		Q = d
		R = l
		S = E
		T = D
		U = q
		V = r
		W = 0
		goto a
	}
	n = aT
	goto k
l:
	t = D
	goto m
n:
	if t != 0 {
		ae = n
		af = t
		ag = q
		ah = r
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aY = *(*int32)(unsafe.Add(a, uint32(n+12)))
	u = aY
	v = d + 4
	w = d + 276
	x = aX
	goto o
p:
	m.StepsLeft = c - 1
	Fn11636(m, v, w, x, u, 295)
	a = m.M
	c = m.StepsLeft
	ad = 1
	a0 = m.G1
	if a0 == ad {
		Q = d
		R = l
		S = u
		T = v
		U = w
		V = x
		W = ad
		goto a
	}
	goto q
s:
	F = d + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	ai = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	y = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(l+y)))
	aj = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3 - aj
	a4 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj - a4
	ak = *(*int32)(unsafe.Add(a, uint32(o+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	a5 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(p+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5 + (a6 - ak)
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	z = a7
	G = b + y
	H = ai
	al = F
	goto t
u:
	A = 0
	a9 = m.G1
	if a9 == 2 {
		goto x
	}
	B = z
	I = H
	J = A
	K = G
	L = o
	N = p
	O = b
	am = A
y:
	bm = m.G1
	if bm == 2 {
		goto z
	}
	an = A
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	j = am
	ap = A
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
E:
	bw = m.G1
	as = 0
	if base.B2i32(bw == as)|base.B2i32(an == as) != 0 {
		goto F
	}
	at = j
G:
	f = at
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bK = m.G1
	if bK == 1 {
		Q = z
		R = G
		S = H
		T = al
		U = ag
		V = ah
		W = 2
		goto a
	}
	av = au
	goto v
x:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = be
	I = bl
	J = bf
	K = bg
	L = bh
	N = bi
	O = bj
	am = bk
	goto y
J:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 32
	au = 0
	goto b
z:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	an = bs
	goto A
B:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	j = ao
	ap = base.B2i32(ao == 0)
	goto C
D:
	if ap != 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	P = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aq = bv - P
	ar = j + P
	C = (-12 - ar) & 3
	if uint32(aq) < uint32(C) {
		goto c
	}
	if !(uint32(aq-C) < 32) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = C + P + 32
		f = C + (ar + 12)
		goto H
	}
c:
	goto E
F:
	m.StepsLeft = c - 1
	bx = Fn11570(m, B, 32, 4)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto J
	}
	at = bx
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(J)
	bA = 4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bA)
	bX = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bY
	au = f
	goto b
w:
	m.G0 = b + 32
	m.StepsLeft = c
	return av
}
func Fn12090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aw, ax, ay, az, aA, e, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var d, o, l, p, X, Y, D, q, r, aK, aL, aM, aN, aO, aP, aQ int32
	var s, aR, Z, aa, b, E, aS, ab, ac, aT, aU, n, aV, t, aW, aX int32
	var aY, u, v, w, x, aZ, ad, a0, ae, af, ag, ah, a1, F, a2, ai int32
	var y, a3, aj, a4, ak, a5, a6, a7, z, G, H, al, a8, A, a9, ba int32
	var bb, bc, bd, h, be, bf, bg, bh, bi, bj, bk, bl, B, I, J, K int32
	var L, N, O, am, bm, bn, bo, bp, bq, br, bs, an, bt, ao, j, ap int32
	var bu, bv, P, aq, ar, C, bw, as, bx, by, at, f, bz, bA, bB, bC int32
	var bD, bE, bF, bG, i, bH, bI, bJ, au, bK, av, bL, Q, R, S, T int32
	var U, V, W, bM, bN, bO, bP, bQ, bR, g, bS, bT, bU int32
	var bV, bW, bX, bY int64
	k = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	d = l0
	o = l1
	l = l2
	p = l3
	X = k
	Y = k
	D = k
	q = k
	r = k
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	s = k
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	b = X
	E = Y
i:
	aS = m.G1
	ab = 0
	if base.B2i32(aS == ab)|base.B2i32(s == ab) != 0 {
		goto j
	}
	n = E
k:
	aV = m.G1
	if aV != 0 {
		goto l
	}
	t = base.B2i32(n == 0)
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	u = n
	v = t
	w = q
	x = r
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
q:
	ae = u
	af = v
	ag = w
	ah = x
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	z = d
	G = l
	H = ae
	al = af
t:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 2) != 0 {
		goto u
	}
	av = z
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aB
	o = aJ
	l = aC
	p = aD
	X = aE
	Y = aF
	D = aG
	q = aH
	r = aI
	goto e
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = W
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = V
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 36
	m.StepsLeft = c
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	s = aQ
	goto g
h:
	Z = m.G0
	aa = Z - 32
	m.G0 = aa
	b = aa
	E = Z
	goto i
j:
	ac = 1
	m.StepsLeft = c - 1
	aT = Fn12083(m, d, o, ac)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == ac {
		Q = d
		R = l
		S = E
		T = D
		U = q
		V = r
		W = 0
		goto a
	}
	n = aT
	goto k
l:
	t = D
	goto m
n:
	if t != 0 {
		ae = n
		af = t
		ag = q
		ah = r
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aY = *(*int32)(unsafe.Add(a, uint32(n+12)))
	u = aY
	v = d + 4
	w = d + 276
	x = aX
	goto o
p:
	m.StepsLeft = c - 1
	Fn11636(m, v, w, x, u, 295)
	a = m.M
	c = m.StepsLeft
	ad = 1
	a0 = m.G1
	if a0 == ad {
		Q = d
		R = l
		S = u
		T = v
		U = w
		V = x
		W = ad
		goto a
	}
	goto q
s:
	F = d + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	ai = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	y = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(l+y)))
	aj = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3 - aj
	a4 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj - a4
	ak = *(*int32)(unsafe.Add(a, uint32(o+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	a5 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(p+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5 + (a6 - ak)
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	z = a7
	G = b + y
	H = ai
	al = F
	goto t
u:
	A = 0
	a9 = m.G1
	if a9 == 2 {
		goto x
	}
	B = z
	I = H
	J = A
	K = G
	L = o
	N = p
	O = b
	am = A
y:
	bm = m.G1
	if bm == 2 {
		goto z
	}
	an = A
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	j = am
	ap = A
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
E:
	bw = m.G1
	as = 0
	if base.B2i32(bw == as)|base.B2i32(an == as) != 0 {
		goto F
	}
	at = j
G:
	f = at
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bK = m.G1
	if bK == 1 {
		Q = z
		R = G
		S = H
		T = al
		U = ag
		V = ah
		W = 2
		goto a
	}
	av = au
	goto v
x:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = be
	I = bl
	J = bf
	K = bg
	L = bh
	N = bi
	O = bj
	am = bk
	goto y
J:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 32
	au = 0
	goto b
z:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	an = bs
	goto A
B:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	j = ao
	ap = base.B2i32(ao == 0)
	goto C
D:
	if ap != 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	P = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aq = bv - P
	ar = j + P
	C = (-12 - ar) & 3
	if uint32(aq) < uint32(C) {
		goto c
	}
	if !(uint32(aq-C) < 32) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = C + P + 32
		f = C + (ar + 12)
		goto H
	}
c:
	goto E
F:
	m.StepsLeft = c - 1
	bx = Fn11570(m, B, 32, 4)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto J
	}
	at = bx
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(J)
	bA = 115
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bA)
	bX = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bY
	au = f
	goto b
w:
	m.G0 = b + 32
	m.StepsLeft = c
	return av
}
func Fn12129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, V, W, X, Y, Z, d, aa, ab, ac, ad, ae, af, ag, ah, f int32
	var i, j, g, h, x, y, n, ai, aj, ak, al, am, an, ao, o, ap int32
	var z, A, b, p, aq, B, C, ar, as, D, E, q, at, r, F, au int32
	var G, H, av, aw, ax, ay, I, az, J, K, L, l, s, t, u, v int32
	var aA, w, aB, aC, N, aD, O, P, Q, R, S, T, aE, aF, aG, aH int32
	var aI, aJ, e, aK, aL, aM int32
	var U, aN, aO, aP int64
	k = 0
	V = m.G1
	if V == 2 {
		goto b
	}
	f = l0
	i = l1
	j = l2
	g = l3
	h = l4
	x = k
	y = k
	n = k
c:
	ai = m.G1
	if ai == 2 {
		goto d
	}
	o = k
e:
	ap = m.G1
	if ap == 0 {
		goto f
	}
	b = x
	p = y
g:
	aq = m.G1
	B = 0
	if base.B2i32(aq == B)|base.B2i32(o == B) != 0 {
		goto h
	}
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	l = f
	s = i
	t = g
	u = p
	v = n
k:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(o == 1) != 0 {
		goto l
	}
	N = l
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 32
	Z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = aa
	i = ah
	j = ab
	g = ac
	h = ad
	x = ae
	y = af
	n = ag
	goto c
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = T
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = S
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 32
	m.StepsLeft = c
	return 0
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	o = ao
	goto e
f:
	z = m.G0
	A = z + -64
	m.G0 = A
	b = A
	p = z
	goto g
h:
	C = 0
	m.StepsLeft = c - 1
	Fn12104(m, f, j, C)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		O = f
		P = i
		Q = g
		R = p
		S = n
		T = C
		goto a
	}
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(i+4)))
	E = *(*int32)(unsafe.Add(a, uint32(f+172)))
	q = D - E
	if h != 0 {
		goto o
	}
p:
	r = j
q:
	F = f + 28
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	G = au + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	H = 8
	av = *(*int32)(unsafe.Add(a, uint32(i+H)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av - D
	aw = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(r+H)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw + ax - q
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	I = 0
	if g != 0 {
		goto r
	}
	K = I
	L = I
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	aN = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	aP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	l = b + 24
	s = b + 16
	t = b + 8
	u = ay
	v = G
	goto k
o:
	at = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if at != 0 {
		r = h
		goto q
	}
	goto p
r:
	az = *(*int32)(unsafe.Add(a, uint32(g+8)))
	J = *(*int32)(unsafe.Add(a, uint32(g+4)))
	K = J - E
	L = az - J
	goto s
l:
	w = 1
	m.StepsLeft = c - 1
	aB = Fn11746(m, u, v, w, l, s, j, t, h, 0, b)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == w {
		O = l
		P = s
		Q = t
		R = u
		S = v
		T = w
		goto a
	}
	N = aB
	goto m
n:
	m.G0 = b - -64
	m.StepsLeft = c
	return N
}
func Fn12172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, d, ak, al, am, an, ao, ap, aq, c, t int32
	var D, k, n, E, l, ar, as, at, au, av, aw, ax, u, ay, az, i int32
	var aA, e, aB, v, F, G, H, f, o, j, p, aC, aD, w, I, J int32
	var q, K, aE, L, aF, aG, N, O, r, aH, aI, P, aJ, Q, s, R int32
	var x, S, aK, y, z, A, B, aL, T, aM, aN, aO, aP, aQ, aR, aS int32
	var U, aT, aU, aV, aW, aX, aY, aZ, V, a0, a1, C, a2, W, X, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, Y, bb, bc, bd, be, bf, Z, bg, bh int32
	var aa, ab, ac, ad, ae, bi, bj, bk, bl, bm, bn, g, bo, bp, bq int32
	var br int64
	_ = a3
	h = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	c = l1
	t = l2
	D = h
	k = h
	n = h
	E = h
	l = h
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	u = h
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	i = E
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	H = l0
	f = D
	o = k
	j = n
	p = l
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
n:
	aE = m.G1
	L = 0
	if base.B2i32(aE == L)|base.B2i32(u == L) != 0 {
		goto o
	}
	N = j
p:
	O = f
	r = N
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	Q = O
s:
	s = Q
	R = o
	x = r
	S = p
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	y = s
	z = R
	A = x
	B = S
a:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(u == 1) != 0 {
		goto v
	}
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	m.StepsLeft = b
	return
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 28
	aj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = ak
	t = al
	D = am
	k = aq
	n = an
	E = ao
	l = ap
	goto f
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ae
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ab
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 28
	m.StepsLeft = b
	return
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	u = ax
	goto h
i:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	i = az
	goto j
k:
	if i != 0 {
		goto y
	}
	v = 4
z:
	F = l0 + 16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = base.B2i32(G == 0)
	f = G
	o = F
	j = v << 3
	p = v
	goto l
y:
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if e != aB {
		goto A
	}
	if e < 0 {
		y = e
		z = k
		A = n
		B = l
		goto a
	}
	if 268435456 <= uint32(e) {
		y = e
		z = k
		A = n
		B = l
		goto a
	}
	v = e << 1
	goto z
A:
	s = e
	R = k
	x = i
	S = l
	goto t
m:
	if H != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	I = aD - w
	J = f + w
	q = (-12 - J) & 3
	if uint32(I) < uint32(q) {
		goto c
	}
	if !(uint32(I-q) < uint32(j)) {
		K = f + 8
		*(*int32)(unsafe.Add(a, uint32(K))) = j + w + q
		O = K
		r = J + 12 + q
		goto q
	}
c:
	goto n
o:
	m.StepsLeft = b - 1
	aF = Fn11570(m, o, j, 4)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		aa = f
		ab = o
		ac = j
		ad = p
		ae = 0
		goto b
	}
	N = aF
	goto p
r:
	if i == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	P = aI << 3
	if P == 0 {
		goto d
	}
	base.MemoryCopy(m, r, i, P)
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Q = aJ
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = s + 1
	br = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(x+s<<3))) = br
	m.StepsLeft = b
	return
v:
	T = 0
	aM = m.G1
	if aM == 2 {
		goto B
	}
	U = T
C:
	aT = m.G1
	if aT == 2 {
		goto D
	}
	V = T
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	C = U
G:
	a2 = m.G1
	W = 0
	if base.B2i32(a2 == W)|base.B2i32(V == W) != 0 {
		goto H
	}
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
K:
	Z = 1
	bg = m.G1
	if bg == Z {
		aa = y
		ab = z
		ac = A
		ad = B
		ae = Z
		goto b
	}
	goto w
B:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	U = aS
	goto C
L:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + Y
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + Y
	goto K
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	V = aZ
	goto E
F:
	a1 = *(*int32)(unsafe.Add(a, _consts[98]))
	C = a1
	goto G
H:
	X = 1
	m.StepsLeft = b - 1
	a3 = Fn12642(m, 25393233, 33, X, C)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == X {
		goto L
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn12489(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12604(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, h, i int64
	var j, b, k, l, e, z, A, n, o, p, B, C, D, E, F, G float64
	var H, I, J, q, K, r, s, L, N, O, c, t, u, v, f, P float64
	var Q, R, S, T, U, V, w float64
	var x, y, g int32
	d = base.I64_reinterpret_f64(l0)
	if uint64(d-4606800540372828160) <= 581272283906047 {
		goto a
	}
	x = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if uint32(x-32752) <= 4294934559 {
		goto b
	}
	h = d
c:
	i = h - 4604367669032910848
	g = base.I32_wrap_i64(int64(uint64(i)>>46)) & 63 << 4
	K = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	r = base.F64_add(K, base.F64_convert_i64_s(i>>52))
	s = *(*float64)(unsafe.Add(a, _consts[99]))
	L = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	N = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	O = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	c = base.F64_mul(L, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(h-i&-4503599627370496), N), O))
	t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	u = base.F64_mul(s, t)
	v = base.F64_add(r, u)
	f = base.F64_mul(c, c)
	P = *(*float64)(unsafe.Add(a, _consts[115]))
	Q = *(*float64)(unsafe.Add(a, _consts[116]))
	R = *(*float64)(unsafe.Add(a, _consts[117]))
	S = *(*float64)(unsafe.Add(a, _consts[118]))
	T = *(*float64)(unsafe.Add(a, _consts[119]))
	U = *(*float64)(unsafe.Add(a, _consts[120]))
	V = *(*float64)(unsafe.Add(a, _consts[110]))
	w = base.F64_add(v, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(base.F64_mul(f, f), base.F64_add(base.F64_mul(c, P), Q)), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(c, R), S)), base.F64_add(base.F64_mul(c, T), U)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(c, t), s), base.F64_mul(V, c)), base.F64_add(u, base.F64_sub(r, v)))))
d:
	return w
a:
	j = *(*float64)(unsafe.Add(a, _consts[99]))
	b = base.F64_add(l0, float64(-1))
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(b) & -4294967296)
	l = base.F64_mul(j, k)
	e = base.F64_mul(b, b)
	z = *(*float64)(unsafe.Add(a, _consts[100]))
	A = *(*float64)(unsafe.Add(a, _consts[101]))
	n = base.F64_mul(e, base.F64_add(base.F64_mul(b, z), A))
	o = base.F64_add(l, n)
	p = base.F64_mul(e, e)
	B = *(*float64)(unsafe.Add(a, _consts[102]))
	C = *(*float64)(unsafe.Add(a, _consts[103]))
	D = *(*float64)(unsafe.Add(a, _consts[104]))
	E = *(*float64)(unsafe.Add(a, _consts[105]))
	F = *(*float64)(unsafe.Add(a, _consts[106]))
	G = *(*float64)(unsafe.Add(a, _consts[107]))
	H = *(*float64)(unsafe.Add(a, _consts[108]))
	I = *(*float64)(unsafe.Add(a, _consts[109]))
	J = *(*float64)(unsafe.Add(a, _consts[110]))
	return base.F64_add(o, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, B), C)), base.F64_add(base.F64_mul(b, D), E))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, F), G)), base.F64_add(base.F64_mul(b, H), I)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(b, k), j), base.F64_mul(b, J)), base.F64_add(n, base.F64_sub(l, o)))))
b:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto e
	}
	if d == 9218868437227405312 {
		w = l0
		goto d
	}
	y = 32752
	if base.B2i32(x&y != y)&base.B2i32(0 <= d) == 0 {
		goto f
	}
	h = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - 234187180623265792
	goto c
e:
	return math.Float64frombits(uint64(0xfff0000000000000))
f:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
}
