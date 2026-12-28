package p105

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p95"
	"math"
	"unsafe"
)

func Fn43(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, v, w, x, y, z, A, B, k, C, D, E, F, G, H int32
	var I, l, J, K, L, N, O, P, Q, n, R, S, e, f, T, o int32
	var U, V, W, X, Y, g, Z, aa, ab, p, d, h, ac, ad, ae, af int32
	var ag, ah, ai, q, aj, ak, r, al, i, am, s, an, ao, ap, aq, ar int32
	var as, at, au, av, j, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, t int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	_ = an
	c = 0
	u = m.G1
	v = m.G1
	if v == 2 {
		goto a
	}
	k = 0
b:
	if base.B2i32(u == c)|base.B2i32(k == 0) != 0 {
		goto c
	}
d:
	aM = m.G1
	if aM == 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	m.StepsLeft = b
	return
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	k = B
	goto b
c:
	C = m.G1
	if C == 2 {
		goto g
	}
	l = c
h:
	J = m.G1
	if J == 2 {
		goto i
	}
	n = c
j:
	R = m.G1
	if R == 0 {
		goto k
	}
	f = l
l:
	T = m.G1
	o = 0
	if base.B2i32(T == o)|base.B2i32(n == o) != 0 {
		goto m
	}
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
p:
	aL = m.G1
	if aL == 1 {
		goto f
	}
	goto d
g:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	l = I
	goto h
q:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + t
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = f
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + t
	goto p
i:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	n = Q
	goto j
k:
	S = m.G0
	e = S - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 16844653
	f = e
	goto l
m:
	U = m.G1
	if U == 2 {
		goto r
	}
	p = c
	d = f
	h = 16946135
s:
	ac = m.G1
	if ac == 2 {
		goto t
	}
	q = c
u:
	aj = m.G1
	if aj == 0 {
		goto v
	}
	i = p
w:
	am = m.G1
	s = 0
	if base.B2i32(am == s)|base.B2i32(q == s) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
A:
	az = m.G1
	if az == 1 {
		goto q
	}
	goto n
r:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = ab
	d = aa
	h = Z
	goto s
B:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	goto A
t:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	q = ai
	goto u
v:
	ak = m.G0
	r = ak - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = d
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	i = al
	goto w
x:
	m.StepsLeft = b - 1
	an = Fn8028(m, i, h, d)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto B
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn79(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, G, H, I, J, K, n, L, N, O, c, f, v, P, Q, R int32
	var S, T, U, V, l, W, e, X, Y, w, x, g, h, y, Z, o int32
	var z, aa, A, ab, ac, ad, B, ae, d, af, ag, ah, ai, aj, i, j int32
	var ak, C, al, am, D, E, F, an, ao, p, ap, aq, ar, q, r, s int32
	var t, as, at, au, av, aw, ax, u, ay, az, aA int32
	k = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	c = l0
	f = k
	v = k
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	l = k
g:
	W = m.G1
	if W != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	g = f
	h = e
	y = k
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
m:
	aa = m.G1
	A = 0
	if base.B2i32(aa == A)|base.B2i32(l == A) != 0 {
		goto n
	}
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	i = g
	j = h
a:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	am = m.G1
	if am == 0 {
		goto u
	}
	D = c
	E = i
	F = j
v:
	an = m.G1
	if an == 0 {
		goto w
	}
	p = D
x:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 2) != 0 {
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
d:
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
	f = O
	v = N
	goto e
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
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	l = V
	goto g
h:
	e = v
	goto i
j:
	if e != 0 {
		i = f
		j = e
		goto a
	}
	if c&3 != 0 {
		i = f
		j = e
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		i = f
		j = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = w & -2
	g = w
	h = x
	y = x
	goto k
l:
	o = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17161200 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if z != 0 {
		o = z
		goto B
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, h, 17161200)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		q = c
		r = g
		s = h
		t = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	B = c + 20
	if g&1 == 0 {
		goto C
	}
	d = B
D:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+381)))
	if af == 1 {
		D = d
		E = g
		F = h
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 328
	ag = *(*int32)(unsafe.Add(a, uint32(d)+336))
	if ag == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+356))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+352))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<4-12)))
	if aj != 0 {
		goto c
	}
	m.StepsLeft = b
	return 6
C:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	d = ae
	goto D
c:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16818215)
	a = m.M
	b = m.StepsLeft
	C = 1
	al = m.G1
	if al == C {
		q = c
		r = i
		s = j
		t = C
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	p = ao
	goto x
y:
	m.StepsLeft = b - 1
	Fn2345(m, p, 16779849, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		q = p
		r = E
		s = F
		t = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aL, aM, aN, aO, aP, f, aQ, aR, aS, aT, aU, o, c, Z, aa int32
	var p, aV, aW, aX, aY, aZ, a0, a1, q, a2, a3, ab, r, d, a4, a5 int32
	var a6, ac, E, ad, a7, s, F, a8, ae, G, a9, ba, bb, bc, bd, t int32
	var be, bf, bg, bh, u, g, af, ag, bi, bj, bk, bl, bm, bn, bo, H int32
	var bp, bq, I, ah, v, J, br, ai, aj, bs, bt, h, bu, bv, ak, bw int32
	var bx, by, al, am, an, bz, bA, bB, bC, bD, bE, w, bF, bG, bH, ao int32
	var bI, K, bJ, x, e, L, bK, ap, bL, bM, bN, bO, bP, aq, bQ, bR int32
	var y, ar, bS, bT, bU, bV, bW, bX, bY, as, bZ, b0, N, b1, at, O int32
	var b2, b3, au, b4, b5, b6, b7, b8, b9, ca, av, cb, cc, cd, aw, ax int32
	var ce, i, cf, ay, cg, ch, z, ci, P, cj, Q, ck, cl, cm, cn, co int32
	var A, cp, cq, cr, cs, B, j, az, aA, ct, cu, cv, cw, cx, cy, cz int32
	var R, cA, cB, S, aB, C, T, cC, aC, aD, cD, cE, k, cF, cG, aE int32
	var cH, cI, cJ, aF, aG, aH, cK, cL, cM, cN, cO, cP, D, cQ, cR, cS int32
	var aI, cT, aJ, cU, aK, cV, U, V, W, X, Y, cW, cX, cY, cZ, c0 int32
	var c1, l, c2, c3, c4 int32
	n = 0
	aL = m.G1
	if aL == 2 {
		goto j
	}
	o = l0
	c = l1
	Z = n
	aa = n
	p = n
k:
	aV = m.G1
	if aV == 2 {
		goto l
	}
	q = n
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	r = Z
	d = aa
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	s = o
	F = r
q:
	a8 = m.G1
	ae = 0
	if base.B2i32(a8 == ae)|base.B2i32(q == ae) != 0 {
		goto r
	}
	K = c
s:
	bJ = m.G1
	if bJ == 0 {
		aK = K
		goto t
	}
	x = s
	e = K
	L = F
u:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
	i = p
w:
	cf = m.G1
	if cf == 0 {
		goto x
	}
	P = L
y:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	aJ = e
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
C:
	aK = aJ
t:
	cV = m.G1
	if cV == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = aQ
	c = aU
	Z = aR
	aa = aS
	p = aT
	goto k
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = Y
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = X
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	m.StepsLeft = b
	return 0
l:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	q = a1
	goto m
n:
	a3 = m.G0
	ab = a3 - 144
	m.G0 = ab
	r = base.B2i32(127 < c)
	d = ab
	goto o
p:
	if r != 0 {
		x = o
		e = c
		L = r
		goto u
	}
	a5 = base.B2i32(c == 0)
	if c == 0 {
		E = a5
		goto b
	}
	a6 = base.B2i32(c == 0)
	if c == 0 {
		E = a6
		goto b
	}
	ac = d + 16
	base.MemoryCopy(m, ac, o, c)
	E = ac
b:
	ad = d + 16
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ad))) = uint8(a7)
	s = ad
	F = E
	goto q
r:
	G = 0
	a9 = m.G1
	if a9 == 2 {
		goto E
	}
	u = s
	g = 10
	af = G
	ag = G
F:
	bi = m.G1
	if bi == 2 {
		goto G
	}
	H = G
H:
	bp = m.G1
	if bp == 0 {
		goto I
	}
	v = af
	J = ag
J:
	br = m.G1
	ai = 0
	if base.B2i32(br == ai)|base.B2i32(H == ai) != 0 {
		goto K
	}
	h = v
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
N:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(H == 1) != 0 {
		goto O
	}
P:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
c:
	by = m.G1
	if by == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bI = m.G1
	if bI == 1 {
		U = s
		V = c
		W = F
		X = p
		Y = 0
		goto a
	}
	K = ao
	goto s
E:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = be
	g = bh
	af = bf
	ag = bg
	goto F
e:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = an
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = u
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = J
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	ao = 0
	goto d
G:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	H = bo
	goto H
I:
	bq = m.G0
	I = bq - 16
	m.G0 = I
	if g != 0 {
		goto S
	}
	ah = 0
T:
	v = ah
	J = I
	goto J
S:
	ah = I + 12
	goto T
K:
	aj = 0
	m.StepsLeft = b - 1
	bs = Fn1633(m, u, -1, v, aj, g, 7)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		am = v
		an = aj
		goto e
	}
	h = bs
	goto L
M:
	if g != 0 {
		goto c
	}
	if h != 2 {
		goto c
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn2393(m, u)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bw = m.G1
	if bw == ak {
		am = h
		an = ak
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = J + 16
	if h == 2 {
		goto U
	}
	al = h
V:
	ao = al
	goto d
U:
	al = 1
	goto V
v:
	ap = 0
	bL = m.G1
	if bL == 2 {
		goto W
	}
	y = e
	ar = ap
X:
	bS = m.G1
	if bS == 2 {
		goto Y
	}
	as = ap
Z:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
	N = ar
ab:
	b1 = m.G1
	at = 0
	if base.B2i32(b1 == at)|base.B2i32(as == at) != 0 {
		goto ac
	}
	au = y
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = 1
	ce = m.G1
	if ce == ax {
		U = x
		V = e
		W = L
		X = p
		Y = ax
		goto a
	}
	i = aw
	goto w
W:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	bR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	y = bQ
	ar = bR
	goto X
af:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = O
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(av))) = y
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = N
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	aw = 0
	goto f
Y:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	as = bY
	goto Z
aa:
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	N = b0
	goto ab
ac:
	O = 0
	m.StepsLeft = b - 1
	b2 = Fn5881(m, O, O, y, N)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto af
	}
	au = b2
	goto ad
ae:
	aw = au
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	ay = i + 16
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if cg&32 != 0 {
		goto ag
	}
	z = ay
ah:
	if e != 0 {
		goto ai
	}
aj:
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(e+z))) = uint8(ci)
	P = z
	goto y
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(ay)))
	z = ch
	goto ah
ai:
	base.MemoryCopy(m, z, x, e)
	goto aj
z:
	Q = 0
	ck = m.G1
	if ck == 2 {
		goto ak
	}
	B = P
	j = 10
	az = Q
	aA = Q
al:
	ct = m.G1
	if ct == 2 {
		goto am
	}
	R = Q
an:
	cA = m.G1
	if cA == 0 {
		goto ao
	}
	C = az
	T = aA
ap:
	cC = m.G1
	aC = 0
	if base.B2i32(cC == aC)|base.B2i32(R == aC) != 0 {
		goto aq
	}
	k = C
ar:
	cF = m.G1
	if cF == 0 {
		goto as
	}
at:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(R == 1) != 0 {
		goto au
	}
av:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
g:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		U = x
		V = e
		W = P
		X = i
		Y = 2
		goto a
	}
	aJ = aI
	goto A
ak:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	cq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = cp
	j = cs
	az = cq
	aA = cr
	goto al
i:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aH
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(D))) = B
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = T
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	aI = 0
	goto h
am:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	R = cz
	goto an
ao:
	cB = m.G0
	S = cB - 16
	m.G0 = S
	if j != 0 {
		goto ay
	}
	aB = 0
az:
	C = aB
	T = S
	goto ap
ay:
	aB = S + 12
	goto az
aq:
	aD = 0
	m.StepsLeft = b - 1
	cD = Fn1633(m, B, -1, C, aD, j, 7)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		aG = C
		aH = aD
		goto i
	}
	k = cD
	goto ar
as:
	if j != 0 {
		goto g
	}
	if k != 2 {
		goto g
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn2393(m, B)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cH = m.G1
	if cH == aE {
		aG = k
		aH = aE
		goto i
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.G0 = T + 16
	if k == 2 {
		goto aA
	}
	aF = k
aB:
	aI = aF
	goto h
aA:
	aF = 1
	goto aB
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 16
	goto C
D:
	m.G0 = d + 144
	m.StepsLeft = b
	return aK
}
func Fn274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, aP, aQ, aR, aS, aT, y, aU, aV, aW, e, z, N, aX, aY, aZ int32
	var a0, a1, a2, a3, o, a4, ao, a5, a6, ap, O, p, h, a7, aq, a8 int32
	var ar, as, a9, ba, bb, bc, bd, P, be, bf, c, at, bg, bh, bi, bj int32
	var bk, bl, bm, i, bn, Q, bo, bp, au, av, R, bq, aw, br, bs, ax int32
	var bt, bu, j, bv, bw, ay, bx, by, bz, bA, bB, bC, bD, bE, bF, az int32
	var bG, bH, aA, bI, q, r, bJ, bK, bL, bM, bN, bO, S, bP, bQ, bR int32
	var bS, bT, aB, aC, aD, aE, T, U, bU, s, bV, bW, bX, bY, bZ, t int32
	var b0, b1, b2, b3, b4, u, k, aF, aG, V, b5, b6, b7, b8, b9, ca int32
	var cb, A, cc, cd, aH, ce, cf, W, f, cg, B, ch, aI, ci, cj, C int32
	var ck, cl, D, cm, cn, aJ, co, X, cp, cq, cr, Y, Z, aa, cs, aK int32
	var ct, cu, cv, ab, ac, ad, ae, af, cw, cx, cy, cz, cA, cB, v, cC int32
	var cD, cE, aL, cF, cG, w, cH, cI, cJ, ag, cK, E, ah, cL, aM, cM int32
	var cN, F, G, H, cO, cP, cQ, cR, cS, cT, I, cU, cV, cW int32
	var cX, J, K, cY, g, cZ, c0, ai, aj, c1, ak, al, aN, c2, x, l float64
	var d, aO, n, am, L float64
	_ = ct
	an = 0
	aP = m.G1
	if aP == 2 {
		goto j
	}
	e = l0
	z = l1
	N = l2
	J = float64(0)
k:
	aX = m.G1
	if aX == 2 {
		goto l
	}
	o = an
m:
	a4 = m.G1
	if a4 != 0 {
		goto n
	}
	ao = base.B2i32(e < 0)
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	p = e
	h = z
	K = J
q:
	a7 = m.G1
	if p != 0 {
		goto r
	}
	aq = 1
s:
	if aq == 0 {
		w = p
		n = K
		goto d
	}
	a8 = m.G1
	ar = 0
	if base.B2i32(a8 == ar)|base.B2i32(o == ar) != 0 {
		goto t
	}
	d = K
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
	U = p
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
y:
	cG = m.G1
	if cG != 0 {
		goto z
	}
	aO = float64(2.299161e+06)
A:
	w = U
	n = aO
d:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	ag = w
C:
	cK = m.G1
	if cK == 0 {
		goto D
	}
	E = ag
	ah = h
	am = n
f:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cX = *(*float64)(unsafe.Add(a, uint32(y)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = aU
	z = aW
	N = aV
	J = cX
	goto k
c:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = H
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(I)+12)) = L
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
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
	o = a3
	goto m
n:
	ao = an
	goto o
p:
	if ao != 0 {
		E = e
		ah = z
		am = J
		goto f
	}
	if e == 0 {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = base.B2i32(e == 1)
	O = a6
I:
	if ap == 0 {
		E = e
		ah = O
		am = J
		goto f
	}
	p = base.B2i32(e <= 0)
	h = O
	K = float64(2.299161e+06)
	goto q
H:
	ap = 1
	O = 2
	goto I
r:
	aq = a7
	goto s
t:
	as = 0
	a9 = m.G1
	if a9 == 2 {
		goto J
	}
	c = h
	at = as
	g = float64(0)
K:
	bg = m.G1
	if bg == 2 {
		goto L
	}
	i = as
M:
	bn = m.G1
	if bn != 0 {
		goto N
	}
	Q = base.B2i32(c == 0)
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	R = Q
Q:
	bq = m.G1
	aw = 0
	if base.B2i32(bq == aw)|base.B2i32(i == aw) != 0 {
		goto R
	}
S:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	ax = R
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
	j = ax
W:
	bv = m.G1
	if bv == 0 {
		goto X
	}
Y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 1) != 0 {
		goto Z
	}
	ai = g
aa:
	by = m.G1
	if by == 0 {
		goto ab
	}
	aj = ai
ac:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 2) != 0 {
		goto ad
	}
	ak = aj
ae:
	bB = m.G1
	if bB == 0 {
		goto af
	}
	al = ak
ag:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 3) != 0 {
		goto ah
	}
ai:
	bE = m.G1
	if bE == 0 {
		goto aj
	}
	aN = al
ak:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 4) != 0 {
		goto al
	}
	aA = c
am:
	bI = m.G1
	if bI == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bS = m.G1
	if bS == 1 {
		F = p
		G = h
		L = K
		H = 0
		goto c
	}
	d = l
	goto u
J:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	bf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cY = *(*float64)(unsafe.Add(a, uint32(P)+8))
	c = be
	at = bf
	g = cY
	goto K
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = r
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = q
	*(*float64)(unsafe.Add(a, uint32(S)+8)) = x
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	l = float64(0)
	goto a
L:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	i = bm
	goto M
N:
	Q = at
	goto O
P:
	if Q == 0 {
		goto ao
	}
ap:
	au = 0
	av = base.B2i32(c&1 == au)
	if av == au {
		goto aq
	}
	R = av
	goto Q
ao:
	bp = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		ax = bp
		goto U
	}
	goto ap
aq:
	l = base.F64_convert_i32_s(c >> 1)
	goto a
R:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		q = R
		x = g
		r = 0
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	j = bu&31 - 4
	goto W
X:
	switch j {
	case 0:
		goto ar
	case 1:
		al = g
		goto ag
	default:
		aN = g
		goto ak
	case 6:
	case 11:
		aj = g
		goto ac
	}
	goto Y
ar:
	cZ = *(*float64)(unsafe.Add(a, uint32(c+12)))
	l = cZ
	goto a
Z:
	m.StepsLeft = b - 1
	c0 = Fn1650(m, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bx = m.G1
	if bx == ay {
		q = j
		x = g
		r = ay
		goto b
	}
	ai = c0
	goto aa
ab:
	l = ai
	goto a
ad:
	m.StepsLeft = b - 1
	c1 = Fn4468(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		q = j
		x = aj
		r = 2
		goto b
	}
	ak = c1
	goto ae
af:
	l = ak
	goto a
ah:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		q = j
		x = al
		r = 3
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	az = 4
	m.StepsLeft = b - 1
	bG = Fn4447(m, c, az, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		q = j
		x = aN
		r = az
		goto b
	}
	aA = bG
	goto am
an:
	c2 = *(*float64)(unsafe.Add(a, uint32(aA+12)))
	l = c2
	goto a
v:
	aB = base.F64_ne(d, d)
	if aB != 0 {
		T = aB
		goto g
	}
	aC = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if aC != 0 {
		w = aC
		n = d
		goto d
	}
	aD = base.F64_lt(d, float64(2.298874e+06))
	if aD != 0 {
		T = aD
		goto g
	}
	aE = base.B2i32(base.F64_gt(d, float64(2.426355e+06)) == 0)
	if base.F64_gt(d, float64(2.426355e+06)) == 0 {
		w = aE
		n = d
		goto d
	}
	T = aE
g:
	U = T
	goto w
x:
	s = 0
	bV = m.G1
	if bV == 2 {
		goto as
	}
	u = 16878822
	k = s
	aF = s
	aG = s
	V = s
at:
	b5 = m.G1
	if b5 == 2 {
		goto au
	}
	A = s
av:
	cc = m.G1
	if cc == 0 {
		goto aw
	}
	W = aF
	f = aG
ax:
	cg = m.G1
	if cg == 0 {
		goto ay
	}
	B = W
az:
	ch = m.G1
	aI = 0
	if base.B2i32(ch == aI)|base.B2i32(A == aI) != 0 {
		goto aA
	}
	C = B
aB:
	ck = m.G1
	if ck == 0 {
		goto aC
	}
	D = V
aD:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(A == 1) != 0 {
		goto aE
	}
	X = k
aF:
	cp = m.G1
	if cp == 0 {
		goto aG
	}
	Y = u
	Z = X
	aa = C
aH:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(A == 2) != 0 {
		goto aI
	}
h:
	cv = m.G1
	if cv == 0 {
		goto aJ
	}
i:
	aL = 1
	cF = m.G1
	if cF == aL {
		F = U
		G = h
		L = d
		H = aL
		goto c
	}
	goto y
as:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 20
	bZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = b0
	k = b4
	aF = b1
	aG = b2
	V = b3
	goto at
e:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = af
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ab
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ae
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	goto i
au:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	A = cb
	goto av
aw:
	cd = m.G0
	aH = cd - 16
	m.G0 = aH
	m.StepsLeft = b - 1
	ce = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	W = base.B2i32(cf&-3 == 0)
	f = aH
	goto ax
ay:
	if W != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	B = f + 8
	goto az
aA:
	m.StepsLeft = b - 1
	ci = Fn7181(m, B)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		ab = u
		ac = k
		ad = B
		ae = V
		af = 0
		goto e
	}
	C = ci
	goto aB
aC:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = cl
	goto aD
aE:
	m.StepsLeft = b - 1
	cn = Fn2352(m, 0, C, D, u, k)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	co = m.G1
	if co == aJ {
		ab = u
		ac = k
		ad = C
		ae = D
		af = aJ
		goto e
	}
	X = cn
	goto aF
aG:
	cq = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	cr = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = cq
	Z = cr
	aa = f + 12
	goto aH
aI:
	aK = 1
	m.StepsLeft = b - 1
	ct = Fn7065(m, Y, Z, aK, aa)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aK {
		ab = Y
		ac = Z
		ad = aa
		ae = D
		af = 2
		goto e
	}
	goto h
aJ:
	m.G0 = f + 16
	goto i
z:
	aO = d
	goto A
B:
	m.StepsLeft = b - 1
	cI = Fn366(m, N, n)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		F = w
		G = h
		L = n
		H = 2
		goto c
	}
	ag = cI
	goto C
D:
	m.StepsLeft = b
	return ag
E:
	aM = 1
	m.StepsLeft = b - 1
	Fn6954(m, E, 0, aM)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == aM {
		F = E
		G = ah
		L = am
		H = 3
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn328(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ag, ah, ai, aj, ak, n, al, am, an, ao, c, h, L, i, ap int32
	var aq, ar, as, at, au, av, j, aw, e, ax, ay, N, O, B, d, f int32
	var az, o, C, D, aA, P, aB, aC, Q, aD, aE, R, S, aF, E, aG int32
	var g, p, T, U, aH, V, aI, aJ, aK, W, X, Y, Z, F, q, aL int32
	var aa, aM, aN, aO, aP, aQ, G, aR, aS, aT, r, H, ab, aU, aV, aW int32
	var aX, aY, aZ, a0, ac, a1, a2, I, a3, ad, a4, a5, ae, a6, a7, a8 int32
	var a9, ba, bb, bc, J, bd, be, bf, af, bg, K, bh, k, s, t, u int32
	var bi, bj, bk, v, w, x, y, z, bl, bm, bn, bo, bp, bq, A, br int32
	var bs, bt int32
	l = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	h = l
	L = l
	i = l
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	j = l
g:
	aw = m.G1
	if aw != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	B = h
	d = e
	f = i
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	D = B
m:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(j == P) != 0 {
		goto n
	}
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	Q = D
q:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto r
	}
	R = c + 20
	S = 1
	if f&S == 0 {
		goto s
	}
	E = R
t:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	g = E
	p = S
	T = base.B2i32(aG&128 == 0)
u:
	if T != 0 {
		goto v
	}
	U = 1
w:
	if U != 0 {
		goto x
	}
	F = g
	q = p
y:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	K = F
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
	k = K
	s = q
	t = d
	u = f
b:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bk = m.G1
	if bk == 0 {
		goto E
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
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = al
	h = ao
	L = am
	i = an
	goto e
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = z
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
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
	e = L
	goto i
j:
	if e != 0 {
		k = c
		s = h
		t = e
		u = i
		goto b
	}
	if c&3 != 0 {
		k = c
		s = h
		t = e
		u = i
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		k = c
		s = h
		t = e
		u = i
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = N & -2
	B = O
	d = O
	f = N
	goto k
l:
	o = B
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17163796 {
		Q = o
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if C != 0 {
		o = C
		goto F
	}
	D = C
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, d, 17163796)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = c
		w = D
		x = d
		y = f
		z = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g = c
	p = Q
	T = d
	goto u
s:
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	E = aF
	goto t
v:
	U = aD
	goto w
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto G
	}
H:
	aJ = m.G1
	if aJ != 0 {
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	W = 1
	X = aK << (uint(W) % 32)
	Y = X
	Z = X | W
J:
	F = Y
	q = Z
	goto y
G:
	m.StepsLeft = b - 1
	Fn365(m, g)
	a = m.M
	b = m.StepsLeft
	V = 1
	aI = m.G1
	if aI == V {
		v = g
		w = p
		x = d
		y = f
		z = V
		goto a
	}
	goto H
I:
	Y = g
	Z = p
	goto J
z:
	aa = 0
	aM = m.G1
	if aM == 2 {
		goto K
	}
	r = q
	H = 172801
	ab = aa
L:
	aU = m.G1
	if aU == 2 {
		goto M
	}
	ac = aa
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
	I = ab
P:
	a3 = m.G1
	ad = 0
	if base.B2i32(a3 == ad)|base.B2i32(ac == ad) != 0 {
		goto Q
	}
	ae = r
R:
	a6 = m.G1
	if a6 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		v = F
		w = q
		x = d
		y = f
		z = 2
		goto a
	}
	K = af
	goto A
K:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	r = aR
	H = aS
	ab = aT
	goto L
T:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	af = 0
	goto c
M:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ac = a0
	goto N
O:
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	I = a2
	goto P
Q:
	m.StepsLeft = b - 1
	a4 = Fn5224(m, I, r, H)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto T
	}
	ae = a4
	goto R
S:
	af = ae
	goto c
B:
	m.StepsLeft = b
	return K
C:
	m.StepsLeft = b - 1
	Fn2372(m, k, 16855314)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		v = k
		w = s
		x = t
		y = u
		z = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn355(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, ah, ai, aj, ak, al, h, am, an, ao, b, t, u, ap, aq, ar int32
	var as, at, au, av, v, aw, ax, w, x, i, y, c, ay, az, aA, n int32
	var z, A, f, B, C, o, D, E, aB, F, G, e, aC, H, aD, aE int32
	var I, J, K, L, p, N, O, P, Q, R, S, T, q, aF, aG, U int32
	var V, W, aH, X, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var j, aU, aV, aW int32
	var aX, r, aY, k, l, Y, Z, aa, ab, ac, ad, s, ae, af float64
	var ag int64
	g = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	b = l0
	t = g
	u = g
	r = float64(0)
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	v = g
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	i = t
	y = g
	c = u
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	e = i
j:
	aC = m.G1
	H = 0
	if base.B2i32(aC == H)|base.B2i32(v == H) != 0 {
		goto k
	}
	k = r
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
a:
	aN = m.G1
	if aN == 0 {
		goto n
	}
o:
	m.StepsLeft = d
	return
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*float64)(unsafe.Add(a, uint32(h)+12))
	b = am
	t = an
	u = ao
	r = aX
	goto d
p:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(j)+12)) = r
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	m.StepsLeft = d
	return
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	v = av
	goto f
g:
	ax = m.G0
	w = ax - 16
	m.G0 = w
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	i = x
	y = x & 4
	c = w
	goto h
i:
	if y != 0 {
		goto a
	}
	if i&2 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i | 2
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = 63
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = n&z - A + int32(uint32(n)>>12)&31*3600 + int32(uint32(n)>>6)&z*60
	B = 86400
	if 86399 < uint32(f) {
		goto r
	}
	C = f
s:
	if f < 0 {
		goto t
	}
	o = C
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	D = o
	E = A
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = D + E
	if F < 0 {
		goto w
	}
	G = base.B2i32(86399 < uint32(F))
x:
	e = aB + G
	goto j
q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = aA
	E = az
	goto v
r:
	C = f - B
	goto s
t:
	o = f + B
	goto u
w:
	G = -1
	goto x
k:
	m.StepsLeft = d - 1
	aY = Fn360(m, b)
	a = m.M
	d = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto p
	}
	k = aY
	goto l
m:
	I = c + 12
	J = c + 8
	K = c + 4
	l = base.F64_convert_i32_s(e)
	if uint32(e-538000001) < 3392967295 {
		goto b
	}
	if base.B2i32(base.F64_le(k, l) == 0)&base.F64_ne(k, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	L = e << 2
	p = L - 6884477
	if p < 0 {
		goto y
	}
	Q = 146097
	R = base.I32_div_u_s(p, Q)
	S = p - R*Q
	T = R
z:
	ag = base.I64_extend_i32_u(S|3) * 2939745
	q = base.I32_wrap_i64(ag)
	aF = base.B2i32(3598247879 < uint32(q))
	*(*int32)(unsafe.Add(a, uint32(I))) = base.I32_wrap_i64(int64(uint64(ag)>>32)) + T*100 + aF
	aG = base.I32_div_u_s(q, int32(11758980))
	U = aG*2141 + 197913
	V = int32(uint32(U) >> 16)
	if 3598247879 < uint32(q) {
		goto A
	}
	W = V
B:
	*(*int32)(unsafe.Add(a, uint32(J))) = W
	aH = base.I32_div_u_s(U&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(K))) = aH + 1
C:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ | 4
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK&131071 | aL<<22 | aM<<17
	goto a
b:
	if base.F64_gt(k, l) != 0 {
		goto D
	}
	Y = base.F64_floor(base.F64_div(base.F64_add(l, float64(-1.86721625e+06)), float64(36524.25)))
	Z = base.F64_sub(base.F64_add(Y, base.F64_convert_i32_s(e+1)), base.F64_floor(base.F64_mul(Y, float64(0.25))))
E:
	aa = base.F64_add(Z, float64(1524))
	ab = float64(365.25)
	ac = base.F64_floor(base.F64_div(base.F64_add(aa, float64(-122.1)), ab))
	ad = base.F64_sub(aa, base.F64_floor(base.F64_mul(ac, ab)))
	s = base.F64_floor(base.F64_div(ad, float64(30.6001)))
	X = base.F64_le(s, float64(13))
	if X != 0 {
		goto F
	}
	ae = float64(-4715)
G:
	*(*int32)(unsafe.Add(a, uint32(I))) = base.I32_trunc_sat_f64_s(base.F64_add(ac, ae))
	if X != 0 {
		goto H
	}
	af = float64(-13)
I:
	*(*int32)(unsafe.Add(a, uint32(J))) = base.I32_trunc_sat_f64_s(base.F64_add(s, af))
	*(*int32)(unsafe.Add(a, uint32(K))) = base.I32_trunc_sat_f64_s(base.F64_sub(ad, base.F64_floor(base.F64_mul(s, float64(30.6001)))))
	goto C
y:
	N = 6884476 - L
	O = 146097
	P = base.I32_div_u_s(N, O)
	S = P*O - N + 146096
	T = P ^ -1
	goto z
A:
	W = V - 12
	goto B
D:
	Z = l
	goto E
F:
	ae = float64(-4716)
	goto G
H:
	af = float64(-1)
	goto I
n:
	m.G0 = c + 16
	goto o
}
func Fn460(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bf, bg, bh, bi, bj, w, bk, bl, bm, bn, x, ao, ap, R, bo int32
	var bp, bq, br, bs, bt, bu, j, bv, bw, S, c, y, bx, aq, ar, as int32
	var by, bz, d, bA, k, l, z, T, g, U, A, bB, at, h, au, av int32
	var V, aw, ax, bC, ay, W, X, bD, Y, az, Z, aa, aA, bE, i, n int32
	var aB, aC, o, aD, B, aE, aF, ab, ac, C, aG, p, D, q, aH, bF int32
	var bG, ad, bH, bI, bJ, bK, bL, ae, bM, bN, bO, r, aI, aJ, bP, bQ int32
	var bR, bS, bT, bU, bV, aK, bW, aL, bX, E, F, bY, aM, af, bZ, b0 int32
	var e, b1, ag, aN, b2, aO, aP, b3, b4, b5, b6, b7, b8, ah, b9, ca int32
	var cb, aQ, aR, cc, aS, s, cd, aT, t, aU, ce, aV, cf, ai, cg, ch int32
	var ci, cj, ck, aj, cl, cm, cn, u, aW, aX, co, cp, cq, cr, cs, ct int32
	var cu, aY, cv, aZ, cw, G, H, cx, a0, ak, cy, cz, f, cA, al, a1 int32
	var cB, a2, a3, cC, cD, cE, cF, cG, cH, am, cI, cJ, cK, a4, cL, a5 int32
	var an, cM, a6, cN, cO, cP, cQ, cR, a7, cS, cT, I, a8, cU, cV, cW int32
	var cX, cY, cZ, c0, a9, c1, c2, J, K, c3, ba, c4, c5, bb, c6, c7 int32
	var c8, c9, da, db, dc, bc, dd, de, df, bd, dg, be, dh, L, N, O int32
	var P, di, dj, dk, dl, dm, dn, Q, do, dp, dq int32
	v = 0
	bf = m.G1
	if bf == 2 {
		goto j
	}
	x = l0
	ao = v
	ap = v
	R = v
k:
	bo = m.G1
	if bo == 2 {
		goto l
	}
	j = v
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	c = ao
	y = ap
o:
	bx = m.G1
	aq = 0
	if base.B2i32(bx == aq)|base.B2i32(j == aq) != 0 {
		goto p
	}
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	p = x
	D = y
	q = R
s:
	aH = 1
	bF = m.G1
	if bF|D == 0 {
		s = p<<(uint(aH)%32) | aH
		goto t
	}
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	aS = p
v:
	s = aS
t:
	cd = m.G1
	if cd != 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = aT
	aU = base.B2i32(aT+1073741824 < 0)
x:
	ce = m.G1
	if aU|ce == 0 {
		goto y
	}
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	a5 = t
A:
	an = a5
B:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	be = s
D:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = bk
	ao = bn
	ap = bm
	R = bl
	goto k
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = P
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	m.StepsLeft = b
	return 0
l:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	j = bu
	goto m
n:
	bw = m.G0
	S = bw - 32
	m.G0 = S
	c = S
	y = S + 24
	goto o
p:
	ar = 0
	as = 1
	m.StepsLeft = b - 1
	Fn514(m, y, x, ar, as)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == as {
		L = x
		N = y
		O = R
		P = ar
		goto a
	}
	goto q
r:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bA
	k = c + 12
	l = c + 8
	z = 0
	if k|l == z {
		goto c
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if base.B2i32(uint32(T) <= 3)&base.B2i32(T != 2) != 0 {
		goto b
	}
	switch T - 65533 {
	case 0, 2:
		goto b
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < g {
		goto F
	}
	if g == 0 {
		goto b
	}
	h = g
G:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if av != 0 {
		goto H
	}
	ay = au
I:
	W = h - 1
	X = *(*int32)(unsafe.Add(a, uint32(d+16+W<<2)))
	bD = base.I32_rem_u_s(X, int32(10))
	if X == 0 {
		i = z
		goto d
	}
	if bD != 0 {
		i = z
		goto d
	}
	Y = X
	az = z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = az + 1
	aa = 10
	aA = base.I32_div_u_s(Y, aa)
	bE = base.I32_rem_u_s(aA, aa)
	if uint32(Y) < uint32(aa) {
		i = Z
		goto d
	}
	if bE == 0 {
		Y = aA
		az = Z
		goto J
	}
	i = Z
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = 9
	if n != 0 {
		goto K
	}
	aC = aB
L:
	if n < 0 {
		goto M
	}
	o = aC
N:
	if k != 0 {
		goto O
	}
P:
	if l == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac < 0 {
		C = W*9 - i + o
		goto e
	}
	if h <= ac {
		C = 0
		goto e
	}
	C = (h-ac)*9 - i
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = C
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 16
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = aG
	D = base.B2i32(aG+1073741824 < 0)
	q = l
	goto s
b:
	if k != 0 {
		goto Q
	}
R:
	if l == 0 {
		goto c
	}
	C = 0
	goto e
F:
	U = g<<2 + d + 12
	A = g
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if bB != 0 {
		h = A
		goto G
	}
	at = 1
	if at < A {
		U = U - 4
		A = A - at
		goto S
	}
	goto b
H:
	V = av
	aw = au
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = aw + 1
	bC = base.I32_div_u_s(V, int32(10))
	if 9 < uint32(V) {
		V = bC
		aw = ax
		goto T
	}
	ay = ax
	goto I
K:
	aC = ay
	goto L
M:
	o = n*-9 + aB
	goto N
O:
	aD = 0
	if aD < n {
		goto U
	}
	B = aD
V:
	if h < B {
		goto W
	}
	if g <= 0 {
		ab = o
		goto f
	}
	if uint32(B) < uint32(h) {
		goto X
	}
	aF = 0
Y:
	ab = o + W*9 - aF
f:
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	goto P
U:
	B = n
	goto V
W:
	aE = 9
	ab = B*aE + o - aE
	goto f
X:
	aF = i
	goto Y
Q:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto R
u:
	ad = 0
	bH = m.G1
	if bH == 2 {
		goto Z
	}
	r = p
	aI = ad
	aJ = ad
aa:
	bP = m.G1
	if bP == 2 {
		goto ab
	}
	aK = ad
ac:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
	E = aI
	F = aJ
ae:
	bY = m.G1
	aM = 0
	if base.B2i32(bY == aM)|base.B2i32(aK == aM) != 0 {
		goto af
	}
	e = E
ag:
	b1 = m.G1
	if b1 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = 1
	cc = m.G1
	if cc == aR {
		L = p
		N = D
		O = q
		P = aR
		goto a
	}
	aS = aQ
	goto v
Z:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(ae)))
	bN = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	r = bM
	aI = bN
	aJ = bO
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
	ah = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = r
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = F
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aQ = 0
	goto g
ab:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aK = bV
	goto ac
ad:
	aL = r >> 31
	bX = *(*int32)(unsafe.Add(a, _consts[6]))
	E = bX
	F = aL ^ r - aL
	goto ae
af:
	af = 1
	m.StepsLeft = b - 1
	bZ = Fn1604(m, E, af, af)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == af {
		goto ai
	}
	e = bZ
	goto ag
ah:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag&16384 != 0 {
		goto aj
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = F
	aO = ag
	aP = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aP
	if r < 0 {
		goto al
	}
am:
	aQ = e
	goto g
aj:
	aN = ag&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	aO = aN
	aP = F
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = aO & -8193
	goto am
w:
	t = D
	aU = q
	goto x
y:
	aV = 1
	an = t<<(uint(aV)%32) | aV
	goto B
z:
	ai = 0
	cg = m.G1
	if cg == 2 {
		goto an
	}
	u = t
	aW = ai
	aX = ai
ao:
	co = m.G1
	if co == 2 {
		goto ap
	}
	aY = ai
aq:
	cv = m.G1
	if cv == 0 {
		goto ar
	}
	G = aW
	H = aX
as:
	cx = m.G1
	a0 = 0
	if base.B2i32(cx == a0)|base.B2i32(aY == a0) != 0 {
		goto at
	}
	f = G
au:
	cA = m.G1
	if cA == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cL = m.G1
	if cL == 1 {
		L = s
		N = t
		O = q
		P = 2
		goto a
	}
	a5 = a4
	goto A
an:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	cm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	u = cl
	aW = cm
	aX = cn
	goto ao
aw:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = H
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	a4 = 0
	goto h
ap:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aY = cu
	goto aq
ar:
	aZ = u >> 31
	cw = *(*int32)(unsafe.Add(a, _consts[6]))
	G = cw
	H = aZ ^ u - aZ
	goto as
at:
	ak = 1
	m.StepsLeft = b - 1
	cy = Fn1604(m, G, ak, ak)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == ak {
		goto aw
	}
	f = cy
	goto au
av:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al&16384 != 0 {
		goto ax
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = H
	a2 = al
	a3 = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = a3
	if u < 0 {
		goto az
	}
aA:
	a4 = f
	goto h
ax:
	a1 = al&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	a2 = a1
	a3 = H
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 & -8193
	goto aA
C:
	a6 = 0
	cN = m.G1
	if cN == 2 {
		goto aB
	}
	I = an
	a8 = a6
aC:
	cU = m.G1
	if cU == 2 {
		goto aD
	}
	a9 = a6
aE:
	c1 = m.G1
	if c1 == 0 {
		goto aF
	}
	K = a8
aG:
	c3 = m.G1
	ba = 0
	if base.B2i32(c3 == ba)|base.B2i32(a9 == ba) != 0 {
		goto aH
	}
	bb = I
aI:
	c6 = m.G1
	if c6 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dg = m.G1
	if dg == 1 {
		L = s
		N = an
		O = q
		P = 3
		goto a
	}
	be = bd
	goto D
aB:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(a7)))
	cT = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	I = cS
	a8 = cT
	goto aC
aK:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = I
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = K
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	bd = 0
	goto i
aD:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a9 = c0
	goto aE
aF:
	c2 = m.G0
	J = c2 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = s
	K = J
	goto aG
aH:
	m.StepsLeft = b - 1
	c4 = Fn1416(m, 2, K)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aK
	}
	bb = c4
	goto aI
aJ:
	m.G0 = K + 16
	bd = bb
	goto i
E:
	m.G0 = c + 32
	m.StepsLeft = b
	return be
}
func Fn478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, o, e, J, K int32
	var L, al, am, an, ao, ap, aq, ar, h, as, at, i, p, c, y, au int32
	var N, O, av, aw, z, ax, q, ay, az, aA, P, aB, A, aC, j, aD int32
	var aE, k, aF, Q, aG, aH, aI, B, aJ, C, aK, R, aL, aM, aN, aO int32
	var aP, r, aQ, aR, aS, aT, D, E, F, S, aU, aV, aW, aX, aY, aZ int32
	var a0, G, a1, a2, f, s, t, d, a3, T, a4, a5, a6, a7, H, a8 int32
	var I, a9, ba, U, bb, V, W, bc, bd, be, bf, bg, bh, u, bi, bj int32
	var bk, X, bl, Y, Z, bm, v, w, x, bn, bo, bp, bq, br, bs, l int32
	var bt, bu, bv int32
	var bw, aa int64
	n = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	o = l0
	e = l1
	J = n
	K = n
	L = n
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	h = n
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	p = J
	c = K
	y = L
i:
	au = m.G1
	N = 0
	if base.B2i32(au == N)|base.B2i32(h == N) != 0 {
		goto j
	}
	z = p
k:
	ax = m.G1
	if ax != 0 {
		goto l
	}
	q = base.B2i32(z == 0)
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
o:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	A = e
q:
	aC = m.G1
	if aC == 0 {
		Z = A
		goto r
	}
	j = A
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	k = q
u:
	aF = m.G1
	if k != 0 {
		goto v
	}
	Q = 1
w:
	if Q != 0 {
		goto x
	}
	C = k
y:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	Y = j
A:
	Z = Y
r:
	bm = m.G1
	if bm == 0 {
		goto B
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
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = ag
	e = ak
	J = ah
	K = ai
	L = aj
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
	l = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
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
	h = ar
	goto g
h:
	at = m.G0
	i = at - 32
	m.G0 = i
	bw = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bw
	p = i + 24
	c = i
	y = i + 16
	goto i
j:
	O = 1
	m.StepsLeft = b - 1
	av = Fn523(m, o, e, p, y, O)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == O {
		v = e
		w = p
		x = 0
		goto a
	}
	z = av
	goto k
l:
	q = z
	goto m
n:
	if q != 0 {
		j = e
		goto s
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	goto o
p:
	m.StepsLeft = b - 1
	aA = Fn511(m, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		v = e
		w = q
		x = P
		goto a
	}
	A = aA
	goto q
t:
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	k = aE
	goto u
v:
	Q = aF
	goto w
x:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	B = k
D:
	aJ = m.G1
	if aJ == 0 {
		goto E
	}
F:
	C = B
	goto y
C:
	m.StepsLeft = b - 1
	aH = Fn6292(m, 16819528, 9)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		v = j
		w = k
		x = 2
		goto a
	}
	B = aH
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[8])) = B
	goto F
z:
	R = 0
	aL = m.G1
	if aL == 2 {
		goto G
	}
	D = o
	E = j
	F = C
	S = R
H:
	aU = m.G1
	if aU == 2 {
		goto I
	}
	G = R
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
	s = D
	t = E
	d = S
L:
	a3 = m.G1
	T = 0
	if base.B2i32(a3 == T)|base.B2i32(G == T) != 0 {
		goto M
	}
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
	H = s
P:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(G == 1) != 0 {
		goto Q
	}
	U = t
R:
	bb = m.G1
	if bb == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = m.G1
	if bl == 1 {
		v = j
		w = C
		x = 3
		goto a
	}
	Y = X
	goto A
G:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = aQ
	E = aR
	F = aS
	S = aT
	goto H
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = W
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	X = 0
	goto b
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	G = a0
	goto J
K:
	a2 = m.G0
	f = a2 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	s = f + 12
	t = f + 8
	d = f
	goto L
M:
	m.StepsLeft = b - 1
	Fn4236(m, s, t)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		V = s
		W = 0
		goto c
	}
	goto N
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = a7
	goto P
Q:
	I = 1
	m.StepsLeft = b - 1
	a9 = Fn6978(m, H, F, I, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == I {
		V = H
		W = I
		goto c
	}
	U = a9
	goto R
S:
	m.G0 = d + 16
	X = U
	goto b
B:
	m.G0 = c + 32
	m.StepsLeft = b
	return Z
}
func Fn547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, g, Q, e, k, R, f, S, l, n, u, d, T, o, c int32
	var v, w, x, y, z, A, B, C, D, p, h, q, E, i, F, r int32
	var G, H, s, j, U, I, t int32
	var J, K, V, W, L, N int64
	_ = R
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if O == 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if Q != 0 {
		goto a
	}
	if 1 < g {
		goto a
	}
f:
	m.StepsLeft = b - 1
	e = Fn8209(m, 24)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	J = 4294967296
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = J
	m.StepsLeft = b
	return e
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = base.B2i32(k < g)
	if k < g {
		goto h
	}
	f = l0
i:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if k < g {
		goto j
	}
	l = l1
k:
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = n + u
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = S + base.B2i32(T < d)
	m.StepsLeft = b - 1
	c = Fn8209(m, int32(int64(int32(4)<<(uint(o)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(1) << (uint(o) % 32)
	v = d << 2
	w = c + 20
	if d <= 0 {
		goto b
	}
	x = c + v + 20
	y = c + 24
	if uint32(y) < uint32(x) {
		goto m
	}
	z = y
n:
	A = (z-c-21)&-4 + 4
	if A == 0 {
		goto b
	}
	base.MemoryFill(m, w, int32(0), A)
b:
	if 0 < n {
		goto o
	}
p:
	if d <= 0 {
		t = d
		goto c
	}
	s = c + v + 16
	j = d
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if U != 0 {
		t = j
		goto c
	}
	I = 1
	if I < j {
		s = s - 4
		j = j - I
		goto q
	}
	t = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	m.StepsLeft = b
	return c
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P < 2 {
		goto f
	}
	goto e
g:
	m.StepsLeft = b
	return 0
h:
	f = l1
	goto i
j:
	l = l0
	goto k
l:
	m.StepsLeft = b
	return 0
m:
	z = x
	goto n
o:
	B = 20
	C = l + B
	D = 2
	p = f + B
	h = w
	q = C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if E != 0 {
		goto s
	}
t:
	G = 4
	H = q + G
	if uint32(H) < uint32(C+n<<(uint(D)%32)) {
		h = h + G
		q = H
		goto r
	}
	goto p
s:
	i = 0
	K = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = i + h
	V = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(i+p))))
	L = K + V + W*base.I64_extend_i32_u(E)
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(L)
	N = int64(uint64(L) >> 32)
	r = i + 4
	if uint32(p+r) < uint32(p+u<<(uint(D)%32)) {
		i = r
		K = N
		goto u
	}
	*(*uint32)(unsafe.Add(a, uint32(r+h))) = uint32(N)
	goto t
}
func Fn549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, r, s, e, t, u, v, w, f, i, x, d, k, c, y, l int32
	var n, o, R, p, z, g, h, A, B, C, j, D, E, F, q, G int32
	var H, S, I int32
	var J, K, T, U, L, N, O, V, P int64
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	s = Q - r
	if s != 0 {
		i = s
		goto a
	}
	e = r<<2 + 16
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	u = *(*int32)(unsafe.Add(b, uint32(l1+e)))
	if t != u {
		goto c
	}
	w = 4
	if 24 < e+w {
		e = e - w
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn8209(m, 24)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = 0
	J = 4294967296
	*(*int64)(unsafe.Add(b, uint32(f)+12)) = J
	*(*int64)(unsafe.Add(b, uint32(f)+4)) = J
	m.StepsLeft = a
	return f
a:
	x = 0
	if i < x {
		goto e
	}
	d = l0
f:
	k = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	c = Fn8209(m, int32(int64(int32(4)<<(uint(k)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto g
	}
	I = 0
h:
	m.StepsLeft = a
	return I
c:
	if uint32(t) < uint32(u) {
		goto i
	}
	v = 1
j:
	i = v
	goto a
i:
	v = -1
	goto j
d:
	m.StepsLeft = a
	return 0
e:
	d = l1
	goto f
g:
	y = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = int32(1) << (uint(k) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = int32(uint32(i) >> 31)
	if i < y {
		goto k
	}
	l = l1
l:
	n = 20
	o = l + n
	R = *(*int32)(unsafe.Add(b, uint32(l)+16))
	p = c + n
	z = *(*int32)(unsafe.Add(b, uint32(d)+16))
	g = x
	K = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int64(*(*uint32)(unsafe.Add(b, uint32(g+d+20))))
	U = int64(*(*uint32)(unsafe.Add(b, uint32(g+o))))
	L = T - (K + U)
	*(*uint32)(unsafe.Add(b, uint32(p+g))) = uint32(L)
	N = int64(uint64(L)>>32) & 1
	h = g + 4
	if uint32(o+h) < uint32(o+R<<2) {
		g = h
		K = N
		goto m
	}
	A = d + n + z<<2
	B = h + d
	if uint32(A) <= uint32(B+20) {
		goto n
	}
	C = p + h
	j = 0
	O = N
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = j + B
	V = int64(*(*uint32)(unsafe.Add(b, uint32(D+20))))
	P = V - O
	*(*uint32)(unsafe.Add(b, uint32(C+j))) = uint32(P)
	E = j + 4
	if uint32(D+24) < uint32(A) {
		j = E
		O = int64(uint64(P)>>32) & 1
		goto o
	}
	F = C + E
p:
	q = F - 4
	G = z + 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 1
	S = *(*int32)(unsafe.Add(b, uint32(q)))
	if S == 0 {
		q = q - 4
		G = H
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = H
	I = c
	goto h
k:
	l = l0
	goto l
n:
	F = p + h
	goto p
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, f, g int32
	var h, p, q, r, L, am, an, ao, ap, aq, ar, as, z, at, s, au int32
	var N, O, A, av, P, t, aw, ax, ay, az, aA, i, aB, aC, aD, aE int32
	var aF, j, u, k, Q, B, aG, aH, aI, aJ, aK, aL, aM, v, aN, aO int32
	var C, l, aP, R, aQ, aR, w, aS, aT, aU, n, x, aV, S, aW, aX int32
	var T, aY, D, aZ, E, a0, a1, U, a2, a3, a4, a5, a6, F, G, H int32
	var I, a7, a8, a9, ba, bb, bc, o, bd, be, bf, bg, J, bh, bi, y int32
	var bj, bk, V, bl, b, bm, W, bn, bo, X, Y, bp, bq, br, bs, bt int32
	var bu, e, bv, bw, bx int32
	var Z, by, bz, bA, bB, bC, bD, bE, bF int64
	_ = a2
	K = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	f = l0
	g = l1
	h = l2
	p = l3
	q = l4
	r = l5
	L = K
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	z = K
h:
	at = m.G1
	if at != 0 {
		goto i
	}
	s = base.B2i32(g == 0)
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	A = s
l:
	av = m.G1
	P = 0
	if base.B2i32(av == P)|base.B2i32(z == P) != 0 {
		goto m
	}
n:
	J = A
b:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	y = J
p:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(z == 1) != 0 {
		goto q
	}
	b = y
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 28
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f = af
	g = ag
	h = ah
	p = ai
	q = aj
	r = ak
	L = al
	goto f
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = Y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 28
	m.StepsLeft = c
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	z = as
	goto h
i:
	s = L
	goto j
k:
	if s != 0 {
		J = s
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = base.B2i32(N&32512 != 20224)
	if N&32512 != 20224 {
		J = O
		goto b
	}
	A = O
	goto l
m:
	t = 0
	aw = m.G1
	if aw == 2 {
		goto t
	}
	j = f
	u = 16832218
	k = t
	Q = t
	B = t
u:
	aG = m.G1
	if aG == 2 {
		goto v
	}
	v = t
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
	l = Q
y:
	aP = m.G1
	R = 0
	if base.B2i32(aP == R)|base.B2i32(v == R) != 0 {
		goto z
	}
	w = u
A:
	aS = m.G1
	if aS == 0 {
		goto B
	}
	n = k
	x = B
C:
	aV = m.G1
	if n != 0 {
		goto D
	}
	S = 1
E:
	if S != 0 {
		goto F
	}
	E = n
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
I:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(v == 2) != 0 {
		goto J
	}
K:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
d:
	bg = m.G1
	if bg == 1 {
		X = A
		Y = 0
		goto c
	}
	goto n
t:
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
	j = aB
	u = aF
	k = aC
	Q = aD
	B = aE
	goto u
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = I
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = H
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	goto d
v:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	v = aM
	goto w
x:
	aO = m.G0
	C = aO - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	l = C
	goto y
z:
	m.StepsLeft = c - 1
	aQ = Fn5802(m, u, k)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		F = u
		G = k
		H = B
		I = 0
		goto a
	}
	w = aQ
	goto A
B:
	aT = *(*int32)(unsafe.Add(a, uint32(j)+256))
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	n = aU
	x = aT
	goto C
D:
	S = aV
	goto E
F:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(v == 1) != 0 {
		goto M
	}
	D = n
N:
	aZ = m.G1
	if aZ == 0 {
		goto O
	}
P:
	E = D
	goto G
M:
	m.StepsLeft = c - 1
	aX = Fn6292(m, 16814462, 13)
	a = m.M
	c = m.StepsLeft
	T = 1
	aY = m.G1
	if aY == T {
		F = w
		G = n
		H = x
		I = T
		goto a
	}
	D = aX
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[9])) = D
	goto P
H:
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	goto I
J:
	U = 1
	m.StepsLeft = c - 1
	a2 = Fn6978(m, x, E, U, l)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == U {
		F = w
		G = E
		H = x
		I = 2
		goto a
	}
	goto K
L:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+240)))
	a6 = a5 | 4096
	*(*uint16)(unsafe.Add(a, uint32(j)+240)) = uint16(a6)
	m.G0 = l + 16
	goto d
o:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+204))
	y = bi
	goto p
q:
	m.StepsLeft = c - 1
	bk = Fn4221(m, y, 47, 76)
	a = m.M
	c = m.StepsLeft
	V = 1
	bl = m.G1
	if bl == V {
		X = y
		Y = V
		goto c
	}
	b = bk
	goto r
s:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = Z
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 12032
	by = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	W = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = W + 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn&32767 | bo<<15
	bA = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bF
	m.StepsLeft = c
	return b
}
func Fn819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, Y, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, b, e, p int32
	var F, G, H, aj, ak, al, am, an, ao, ap, q, aq, I, J, r, K int32
	var g, ar, L, i, as, N, at, au, s, av, aw, ax, t, u, v, ay int32
	var j, k, w, x, az, O, P, aA, aB, aC, aD, aE, l, aF, aG, aH int32
	var aI, n, y, z, Q, aJ, aK, aL, aM, aN, aO, aP, R, aQ, aR, A int32
	var aS, S, aT, aU, T, aV, aW, aX, aY, aZ, a0, a1, o, a2, a3, a4 int32
	var U, a5, B, a6, a7, a8, C, D, a9, E, ba, bb, bc, bd, be, bf int32
	var V, W, X, bg, bh, bi, bj, bk, bl, f, bm, bn, bo int32
	_ = ba
	h = 0
	Y = m.G1
	if Y == 2 {
		goto e
	}
	b = l0
	e = l1
	p = l2
	F = h
	G = h
	H = h
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	q = h
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	r = p
	K = F
	g = G
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	j = e
	k = r
	w = K
	x = H
l:
	az = m.G1
	O = 0
	if base.B2i32(az == O)|base.B2i32(q == O) != 0 {
		goto m
	}
	B = j
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	C = B
	D = w
p:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
a:
	bf = m.G1
	if bf == 0 {
		goto t
	}
u:
	m.StepsLeft = c
	return
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = ad
	e = ai
	p = ae
	F = af
	G = ag
	H = ah
	goto f
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = X
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	m.StepsLeft = c
	return
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	q = ap
	goto h
i:
	I = m.G0
	J = I - 16
	m.G0 = J
	r = base.B2i32(p != 150)
	K = I
	g = J
	goto j
k:
	if r != 0 {
		goto a
	}
	L = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+144))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != as {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = base.B2i32(N != i)
	if N != i {
		t = L
		u = at
		v = 0
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + av
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s + ax
	t = aw
	u = s
	v = au
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+156))
	j = ay
	k = t
	w = u
	x = v
	goto l
v:
	t = L
	u = i
	v = 0
	goto c
m:
	P = 0
	aA = m.G1
	if aA == 2 {
		goto w
	}
	n = 16829138
	y = 41
	z = j
	Q = P
x:
	aJ = m.G1
	if aJ == 2 {
		goto y
	}
	R = P
z:
	aQ = m.G1
	if aQ == 0 {
		goto A
	}
	A = Q
B:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(R == S) != 0 {
		goto C
	}
	T = n
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a5 = m.G1
	if a5 == 1 {
		V = j
		W = w
		X = 0
		goto b
	}
	B = U
	goto n
w:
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
	y = aG
	z = aH
	Q = aI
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
	o = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	U = 0
	goto d
y:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aP
	goto z
A:
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	A = aR
	goto B
C:
	m.StepsLeft = c - 1
	aT = Fn5881(m, A, n, y, z)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto F
	}
	T = aT
	goto D
E:
	U = T
	goto d
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	a8 = *(*int32)(unsafe.Add(a, _consts[11]))
	C = a8
	D = a7
	goto p
q:
	E = 1
	m.StepsLeft = c - 1
	ba = Fn6978(m, D, C, E, g)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == E {
		V = C
		W = D
		X = E
		goto b
	}
	goto r
s:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	be = bd | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(be)
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	goto a
t:
	m.G0 = g + 16
	goto u
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aA, aB, aC, aD, aE, e, aF, aG, aH, aI, aJ, aK, i, I, c int32
	var ac, ad, ae, aL, aM, aN, aO, aP, aQ, aR, j, aS, aT, af, aU, ag int32
	var f, d, k, aV, J, aW, l, aX, ah, aY, aZ, K, a0, L, ai, N int32
	var a1, O, P, g, a2, Q, a3, a4, a5, a6, a7, aj, a8, a9, ak, al int32
	var ba, bb, bc, bd, be, bf, bg, am, bh, bi, an, bj, ao, x, n, bk int32
	var bl, ap, bm, bn, bo, bp, bq, br, bs, bt, bu, aq, bv, bw, bx, ar int32
	var as, by, at, y, o, z, bz, bA, R, bB, bC, bD, bE, bF, p, bG int32
	var bH, bI, bJ, bK, q, A, r, au, S, bL, bM, bN, bO, bP, bQ, bR int32
	var B, bS, bT, T, s, bU, av, bV, bW, C, bX, bY, bZ, t, D, b0 int32
	var aw, b1, b2, ax, b3, U, b4, V, b5, b6, ay, b7, b8, b9, ca, cb int32
	var W, X, Y, Z, cc, cd, ce, cf, cg, ch, u, ci, cj, ck, cl, v int32
	var aa, ab, cm, cn, co, az, cp, E, F, G, H, cq, cr, cs, ct, cu int32
	var cv, h, cw, cx, cy int32
	_ = b7
	w = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	i = l0
	I = l1
	c = l2
	ac = w
	ad = w
	ae = w
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	j = w
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	f = ac
	d = ad
	k = ae
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	l = d
n:
	aX = m.G1
	ah = 0
	if base.B2i32(aX == ah)|base.B2i32(j == ah) != 0 {
		goto o
	}
	K = c
p:
	a0 = m.G1
	if a0 == 0 {
		v = K
		aa = f
		ab = l
		goto c
	}
	L = K
	ai = f
	N = l
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	O = L
	P = ai
	g = N
s:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	at = P
u:
	y = O
	o = at
	z = g
d:
	bz = m.G1
	if bz == 0 {
		goto v
	}
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	v = y
	aa = o
	ab = z
c:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	az = v
A:
	cp = m.G1
	if cp == 0 {
		goto B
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
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = aF
	I = aK
	c = aG
	ac = aH
	ad = aI
	ae = aJ
	goto h
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = H
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 24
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
	j = aR
	goto j
k:
	aT = m.G0
	af = aT - 16
	m.G0 = af
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = int32(uint32(aU)>>8) & 127
	f = ag - 63
	d = ag
	k = af
	goto l
m:
	switch f {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	J = 16897772
	switch d - 113 {
	case 0:
		y = c
		o = J
		z = d
		goto d
	case 1:
		L = c
		ai = J
		N = d
		goto q
	default:
		O = c
		P = J
		g = d
		goto s
	}
C:
	l = c + 4
	goto n
D:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW&-32513 | 26112
	v = c
	aa = f
	ab = d
	goto c
o:
	m.StepsLeft = b - 1
	aY = Fn892(m, i, c, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		E = c
		F = f
		G = l
		H = 0
		goto a
	}
	K = aY
	goto p
r:
	y = L
	o = 16894198
	z = N
	goto d
t:
	Q = 0
	a3 = m.G1
	if a3 == 2 {
		goto E
	}
	ak = Q
	al = Q
F:
	ba = m.G1
	if ba == 2 {
		goto G
	}
	am = Q
H:
	bh = m.G1
	if bh == 0 {
		goto I
	}
	x = ak
	n = al
J:
	bk = m.G1
	if bk == 0 {
		goto K
	}
L:
	bl = m.G1
	ap = 0
	if base.B2i32(bl == ap)|base.B2i32(am == ap) != 0 {
		goto M
	}
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
P:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = 1
	by = m.G1
	if by == as {
		E = O
		F = P
		G = g
		H = as
		goto a
	}
	at = ar
	goto u
E:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 8
	a7 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = a9
	al = a8
	goto F
R:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = n
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = x
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	ar = 0
	goto e
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	am = bg
	goto H
I:
	bi = m.G0
	an = bi - 16
	m.G0 = an
	if uint32(g) <= 111 {
		goto S
	}
	ao = 0
T:
	x = ao
	n = an
	goto J
S:
	bj = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[12])))
	ao = bj
	goto T
K:
	if x != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	goto L
M:
	m.StepsLeft = b - 1
	Fn2365(m, 16884778, n)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto R
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.G0 = n + 16
	ar = x
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	goto w
x:
	R = 0
	bB = m.G1
	if bB == 2 {
		goto U
	}
	q = i
	A = 16808197
	r = k
	au = R
	S = R
V:
	bL = m.G1
	if bL == 2 {
		goto W
	}
	B = R
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	s = au
Z:
	bU = m.G1
	av = 0
	if base.B2i32(bU == av)|base.B2i32(B == av) != 0 {
		goto aa
	}
	C = A
ab:
	bX = m.G1
	if bX == 0 {
		goto ac
	}
	t = r
	D = S
ad:
	b0 = m.G1
	if t != 0 {
		goto ae
	}
	aw = 1
af:
	if aw != 0 {
		goto ag
	}
	V = t
ah:
	b5 = m.G1
	if b5 == 0 {
		goto ai
	}
aj:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(B == 2) != 0 {
		goto ak
	}
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
f:
	cl = m.G1
	if cl == 1 {
		E = y
		F = o
		G = z
		H = 2
		goto a
	}
	goto y
U:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 20
	bF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = bG
	A = bK
	r = bH
	au = bI
	S = bJ
	goto V
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = Z
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Y
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	goto f
W:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	B = bR
	goto X
Y:
	bT = m.G0
	T = bT - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = r
	s = T
	goto Z
aa:
	m.StepsLeft = b - 1
	bV = Fn5802(m, A, r)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		W = A
		X = r
		Y = S
		Z = 0
		goto b
	}
	C = bV
	goto ab
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(q)+256))
	bZ = *(*int32)(unsafe.Add(a, _consts[9]))
	t = bZ
	D = bY
	goto ad
ae:
	aw = b0
	goto af
ag:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(B == 1) != 0 {
		goto an
	}
	U = t
ao:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
aq:
	V = U
	goto ah
an:
	m.StepsLeft = b - 1
	b2 = Fn6292(m, 16814462, 13)
	a = m.M
	b = m.StepsLeft
	ax = 1
	b3 = m.G1
	if b3 == ax {
		W = C
		X = t
		Y = D
		Z = ax
		goto b
	}
	U = b2
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[9])) = U
	goto aq
ai:
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	goto aj
ak:
	ay = 1
	m.StepsLeft = b - 1
	b7 = Fn6978(m, D, V, ay, s)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == ay {
		W = C
		X = V
		Y = D
		Z = 2
		goto b
	}
	goto al
am:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(q)+240)))
	cb = ca | 4096
	*(*uint16)(unsafe.Add(a, uint32(q)+240)) = uint16(cb)
	m.G0 = s + 16
	goto f
z:
	m.StepsLeft = b - 1
	cn = Fn815(m, i, I, v)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		E = v
		F = aa
		G = ab
		H = 3
		goto a
	}
	az = cn
	goto A
B:
	m.G0 = k + 16
	m.StepsLeft = b
	return az
}
func Fn927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aW, aX, aY, aZ, a0, w, a1, a2, a3, a4, d, x, ak, al, a5 int32
	var a6, a7, a8, a9, ba, bb, n, bc, bd, y, z, am, an, Z, g, h int32
	var be, aa, ao, A, ab, ap, B, ac, bf, C, o, p, bg, bh, D, bi int32
	var aq, bj, bk, bl, E, bm, ar, bn, bo, bp, bq, br, F, bs, bt, bu int32
	var bv, G, ad, ae, as, bw, bx, by, bz, bA, bB, bC, at, bD, bE, af int32
	var bF, au, bG, bH, av, bI, bJ, bK, bL, bM, bN, bO, H, bP, bQ, bR int32
	var aw, ax, bS, ag, bT, bU, bV, I, q, bW, ay, bX, bY, az, bZ, b0 int32
	var aA, ah, b1, r, b2, b3, b4, b5, b6, i, b7, b8, b9, ca, cb, cc int32
	var c, f, aB, aC, aD, aE, cd, ce, cf, cg, ch, ci, cj, s, ck, cl int32
	var aF, aG, aH, e, j, J, t, cm, K, cn, co, u, k, cp, aI, cq int32
	var cr, v, cs, ct, aJ, cu, L, cv, cw, N, cx, aK, cy, cz, ai, cA int32
	var cB, cC, cD, aL, aM, aN, aO, cE, aP, aQ, aR, aS, cF, cG, aj, cH int32
	var cI, cJ, O, P, Q, R, S, T, cK, cL, cM, cN, cO, cP, l, cQ int32
	var cR, cS, cT, cU, aT, aU, cV, cW, aV, cX, U, V, W, cY, cZ, c0 int32
	var c1, c2, c3, X, c4, c5, c6 int32
	_ = cC
	Y = 0
	aW = m.G1
	if aW == 2 {
		goto g
	}
	d = l0
	x = l1
	ak = Y
	al = Y
h:
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	n = Y
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	C = x
	o = ak
	p = al
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
	D = C
n:
	bi = m.G1
	aq = 0
	if base.B2i32(bi == aq)|base.B2i32(n == aq) != 0 {
		goto o
	}
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	E = D
r:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	ag = E
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	I = ag
	q = p
v:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	az = I
x:
	bZ = m.G1
	if bZ == 0 {
		goto y
	}
	ah = az
z:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	aT = ah
	aU = q
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
F:
	aV = aU
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = a1
	x = a4
	ak = a2
	al = a3
	goto h
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = W
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	m.StepsLeft = b
	return 0
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	n = bb
	goto j
k:
	bd = m.G0
	y = 16
	z = bd - y
	m.G0 = z
	am = *(*int32)(unsafe.Add(a, uint32(d)+40))
	an = z + 12
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	Z = 2
	g = 0
	h = am
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(be)+uint32(_consts[13]))))
	if aa == -1 {
		goto I
	}
	if y <= aa {
		goto J
	}
	ao = y * g
	A = ao + aa
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(y)*base.I64_extend_i32_u(g))>>32) == 0)&base.B2i32(uint32(ao) <= uint32(A)) == 0 {
		goto K
	}
L:
	ab = h + 1
	if Z < 0 {
		g = A
		h = ab
		goto c
	}
	ap = Z - 1
	if ap != 0 {
		Z = ap
		g = A
		h = ab
		goto c
	}
	B = A
	ac = ab
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = ac - am
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = B
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	C = bf
	o = z
	p = B
	goto l
I:
	B = g
	ac = h
	goto d
J:
	B = g
	ac = h
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	goto L
m:
	if C != 0 {
		aT = C
		aU = p
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+156))
	D = bh
	goto n
o:
	m.StepsLeft = b - 1
	Fn910(m, d, D, 2)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		U = D
		V = p
		W = 0
		goto a
	}
	goto p
q:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+156))
	E = bl
	goto r
s:
	ar = 0
	bn = m.G1
	if bn == 2 {
		goto M
	}
	G = 16858119
	ad = 18
	ae = E
	as = ar
N:
	bw = m.G1
	if bw == 2 {
		goto O
	}
	at = ar
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	af = as
R:
	bF = m.G1
	au = 0
	if base.B2i32(bF == au)|base.B2i32(at == au) != 0 {
		goto S
	}
	av = G
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = 1
	bS = m.G1
	if bS == ax {
		U = E
		V = p
		W = ax
		goto a
	}
	ag = aw
	goto t
M:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	bt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bs
	ad = bt
	ae = bu
	as = bv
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
	H = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = af
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	aw = 0
	goto e
O:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	at = bC
	goto P
Q:
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	af = bE
	goto R
S:
	m.StepsLeft = b - 1
	bG = Fn5881(m, af, G, ad, ae)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto V
	}
	av = bG
	goto T
U:
	aw = av
	goto e
u:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	bV = *(*int32)(unsafe.Add(a, _consts[11]))
	I = bV
	q = bU
	goto v
w:
	ay = 1
	m.StepsLeft = b - 1
	bX = Fn6978(m, q, I, ay, o)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == ay {
		U = I
		V = q
		W = 2
		goto a
	}
	az = bX
	goto x
y:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	aA = b0 | 4096
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(aA)
	ah = aA
	goto z
A:
	r = 0
	b2 = m.G1
	if b2 == 2 {
		goto W
	}
	c = d
	f = 321
	aB = r
	aC = r
	aD = r
	aE = r
X:
	cd = m.G1
	if cd == 2 {
		goto Y
	}
	s = r
Z:
	ck = m.G1
	if ck == 0 {
		goto aa
	}
	e = aB
	j = aC
	J = aD
	t = aE
ab:
	cm = m.G1
	if cm == 0 {
		goto ac
	}
	K = J
ad:
	cn = m.G1
	if cn == 0 {
		goto ae
	}
	u = j
	k = K
af:
	cp = m.G1
	aI = 0
	if base.B2i32(cp == aI)|base.B2i32(s == aI) != 0 {
		goto ag
	}
	v = e
ah:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(s == 1) != 0 {
		goto ai
	}
	L = u
aj:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
	N = f
al:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(s == 2) != 0 {
		goto am
	}
	ai = v
an:
	cA = m.G1
	if cA == 0 {
		goto ao
	}
ap:
	aL = N
	aM = ai
	aN = L
	aO = k
aq:
	cE = m.G1
	if cE == 0 {
		goto ar
	}
	aP = aL
	aQ = aM
	aR = aN
	aS = aO
as:
	cF = m.G1
	if cF == 0 {
		goto at
	}
	aj = c
au:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(s == 3) != 0 {
		goto av
	}
aw:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
f:
	cT = m.G1
	if cT == 1 {
		U = ah
		V = q
		W = 3
		goto a
	}
	goto B
W:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = b7
	f = cc
	aB = b8
	aC = b9
	aD = ca
	aE = cb
	goto X
b:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = T
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 24
	goto f
Y:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	s = cj
	goto Z
aa:
	cl = m.G0
	aF = cl - 16
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e = aG
	j = aH
	J = base.B2i32(uint32(aH) < uint32(aG))
	t = aF
	goto ab
ac:
	if J != 0 {
		aP = f
		aQ = e
		aR = j
		aS = J
		goto as
	}
	K = base.B2i32(uint32(j) <= uint32(e))
	goto ad
ae:
	if K != 0 {
		aL = f
		aM = e
		aN = j
		aO = K
		goto aq
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+156))
	u = j - e
	k = co
	goto af
ag:
	m.StepsLeft = b - 1
	cq = Fn5900(m, e, u, k)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		O = c
		P = f
		Q = e
		R = u
		S = k
		T = 0
		goto b
	}
	v = cq
	goto ah
ai:
	m.StepsLeft = b - 1
	ct = Fn619(m, f)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cu = m.G1
	if cu == aJ {
		O = c
		P = f
		Q = v
		R = u
		S = k
		T = aJ
		goto b
	}
	L = ct
	goto aj
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	N = cw
	goto al
am:
	aK = 1
	m.StepsLeft = b - 1
	cy = Fn6978(m, N, L, aK, t)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aK {
		O = c
		P = N
		Q = v
		R = L
		S = k
		T = 2
		goto b
	}
	ai = cy
	goto an
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	cC = Fn4709(m, c, cB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ai
	cD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cD
	goto ap
ar:
	m.G0 = t + 16
	goto f
at:
	cG = *(*int32)(unsafe.Add(a, _consts[14]))
	aj = cG
	goto au
av:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16838326, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		O = aj
		P = aP
		Q = aQ
		R = aR
		S = aS
		T = 3
		goto b
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aV = 0
	goto G
E:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cW + aT
	goto F
H:
	m.G0 = o + 16
	m.StepsLeft = b
	return aV
}
func Fn982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, c, e, r, s, H, I, f, k, t, u, g, v, J, w int32
	var x, y, K, z, h, l, A, n, L, B, C, i, o, D, E, N int32
	var p, F, O, P, Q, G int32
	var j int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + base.B2i32(4294967287 < uint32(d))
	e = l0 + 28
	r = 63
	s = int32(uint32(d)>>3) & r
	if s == r {
		H = 128
		*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(H)
		m.StepsLeft = b - 1
		Fn979(m, l0, l0+28)
		a = m.M
		b = m.StepsLeft
		I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		f = I
		k = 1
		t = 0
	} else {
		f = q
		k = 0
		t = s
	}
	u = k ^ 1
	if u != 0 {
		base.MemoryCopy(m, t+e, k+16777230, u)
	} else {
	}
	if f&504 == 448 {
		n = f
	} else {
		g = f
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			v = g + 8
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
			J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J + base.B2i32(4294967287 < uint32(g))
			w = 63
			x = int32(uint32(g)>>3) & w
			if x == w {
				y = 0
				*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(y)
				m.StepsLeft = b - 1
				Fn979(m, l0, e)
				a = m.M
				b = m.StepsLeft
				K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				z = y
				h = K
				l = 1
			} else {
				z = x
				h = v
				l = 0
			}
			A = l ^ 1
			if A != 0 {
				base.MemoryCopy(m, z+e, l+17275816, A)
			} else {
			}
			if h&504 != 448 {
				g = h
				continue
			}
			break
			break
		}
		n = h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n - -64
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L + base.B2i32(4294967231 < uint32(n))
	B = 8
	j = base.I64_extend_i32_u(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = base.I64_extend_i32_u(int32(uint32(c)>>24)) | (base.I64_extend_i32_u(int32(uint32(c)>>(uint(B)%32))&65280) | (base.I64_extend_i32_u(c<<(uint(B)%32)&16711680) | (base.I64_extend_i32_u(c<<24) | (j<<56 | j&65280<<40 | (j&16711680<<24 | j&4278190080<<8)))))
	m.StepsLeft = b - 1
	Fn979(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if l1 != 0 {
		C = 0
		i = C
		o = C
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			D = l1 + i
			E = l0 + i&-4
			N = *(*int32)(unsafe.Add(a, uint32(E)))
			p = 16
			F = o & p
			O = int32(uint32(N) >> (uint(F^24) % 32))
			*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(O)
			P = *(*int32)(unsafe.Add(a, uint32(E)))
			Q = int32(uint32(P) >> (uint(F^p) % 32))
			*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(Q)
			G = i + 2
			if G != 20 {
				i = G
				o = o + p
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 1
}
func Fn1038(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bd, be, bf, bg, bh, H, bi, bj, bk, bl, e, aw, I, i, bm int32
	var bn, bo, bp, bq, br, bs, p, bt, bu, ax, V, ay, bv, bw, q, bx int32
	var az, by, aA, aB, bz, bA, bB, bC, bD, aC, bE, bF, c, aD, bG, bH int32
	var bI, bJ, bK, bL, bM, j, bN, r, bO, W, s, bP, aE, X, bQ, aF int32
	var bR, bS, bT, aG, bU, f, bV, bW, bX, aH, bY, t, bZ, b0, b1, Y int32
	var b2, b3, J, b4, b5, b6, Z, aa, b7, b8, ab, b9, ca, cb, u, v int32
	var w, cc, cd, ce, cf, cg, ch, aI, ci, cj, ck, aJ, cl, K, cm, cn int32
	var aK, ac, aL, aM, k, g, aN, co, x, cp, aO, cq, cr, aP, ad, cs int32
	var L, y, ct, cu, aQ, cv, ae, cw, aR, cx, cy, cz, cA, cB, aS, cC int32
	var cD, d, aT, cE, cF, cG, cH, cI, cJ, cK, l, cL, z, cM, af, A int32
	var cN, aU, ag, cO, aV, cP, cQ, cR, aW, cS, h, cT, cU, cV, aX, cW int32
	var B, cX, cY, cZ, ah, c0, c1, N, c2, c3, c4, ai, aj, c5, c6, ak int32
	var c7, c8, c9, C, D, E, da, db, dc, dd, de, df, aY, dg, dh, di int32
	var aZ, dj, O, dk, al, a0, am, an, ao, dl, a1, a2, a3, dm, dn, ap int32
	var a4, do, a5, dp, dq, a6, dr, aq, ds, F, dt, du, dv, dw, dx, n int32
	var dy, dz, dA, dB, dC, dD, P, ar, as, at, au, a7, dE, dF, dG, dH int32
	var dI, dJ, dK, a8, dL, dM, av, dN, a9, dO, dP, ba, dQ, dR, dS, dT int32
	var dU, dV, dW, o, dX, dY, dZ, bb, d0, bc, d1, Q, R, S, T, d2 int32
	var d3, d4, d5, d6, d7, U, d8, d9, ea int32
	G = 0
	bd = m.G1
	if bd == 2 {
		goto l
	}
	e = l0
	aw = G
	I = G
	i = G
m:
	bm = m.G1
	if bm == 2 {
		goto n
	}
	p = G
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	q = aw
q:
	bx = m.G1
	if q != 0 {
		goto r
	}
	az = 1
s:
	if az != 0 {
		goto t
	}
	a1 = q
	a2 = I
	a3 = i
u:
	dm = m.G1
	if dm == 0 {
		goto v
	}
	aq = a1
w:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(p == 3) != 0 {
		goto x
	}
	bc = e
y:
	d1 = m.G1
	if d1 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e = bi
	aw = bj
	I = bl
	i = bk
	goto m
c:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = T
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(U))) = e
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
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
	p = bs
	goto o
p:
	bu = m.G0
	ax = 16
	V = bu - ax
	m.G0 = V
	ay = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ay
	bv = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bw = Fn6941(m, bv)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + ax
	q = base.B2i32(base.B2i32(bw != 0) == 0)
	goto q
r:
	az = bx
	goto s
t:
	by = m.G1
	aA = 0
	if base.B2i32(by == aA)|base.B2i32(p == aA) != 0 {
		goto A
	}
	K = I
B:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	ac = aK
	aL = base.B2i32(aK == 2)
D:
	if aL != 0 {
		goto E
	}
	aM = 1
F:
	if aM == 0 {
		am = ac
		an = K
		ao = i
		goto f
	}
	k = ac
	g = K
	aN = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto H
	}
	L = k
	y = aN
I:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(p == 1) != 0 {
		goto J
	}
	ae = L
K:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(p == 2) != 0 {
		goto L
	}
	O = g
M:
	dk = m.G1
	if dk == 0 {
		goto N
	}
	a0 = ae
O:
	am = a0
	an = O
	ao = y
f:
	dl = m.G1
	if dl == 0 {
		goto P
	}
	a1 = am
	a2 = an
	a3 = ao
	goto u
A:
	aB = 0
	bz = m.G1
	if bz == 2 {
		goto Q
	}
	c = e
	aD = aB
R:
	bG = m.G1
	if bG == 2 {
		goto S
	}
	j = aB
T:
	bN = m.G1
	if bN != 0 {
		goto U
	}
	r = base.B2i32(c == 0)
V:
	bO = m.G1
	if bO == 0 {
		goto W
	}
	s = r
X:
	bP = m.G1
	if s != 0 {
		goto Y
	}
	aE = 1
Z:
	X = 0
	bQ = m.G1
	if base.B2i32(bQ == X)|base.B2i32(j == X) != 0 {
		goto aa
	}
	aF = X
ab:
	if aF != 0 {
		goto ac
	}
ad:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 1) != 0 {
		goto ae
	}
	f = s
af:
	bV = m.G1
	if bV == 0 {
		goto ag
	}
	t = f
d:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 2) != 0 {
		goto ah
	}
ai:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	Y = t
ak:
	b2 = m.G1
	if b2 == 0 {
		goto al
	}
	J = c
am:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 3) != 0 {
		goto an
	}
ao:
	b6 = m.G1
	if b6 == 0 {
		goto ap
	}
	Z = J
	aa = Y
g:
	b7 = m.G1
	if b7 == 0 {
		goto aq
	}
	ab = Z
ar:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 4) != 0 {
		goto as
	}
at:
	cb = m.G1
	if cb == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cl = m.G1
	if cl == 1 {
		Q = q
		R = I
		S = i
		T = 0
		goto c
	}
	K = aJ
	goto B
Q:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aC)))
	bF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	c = bE
	aD = bF
	goto R
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = w
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = u
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = v
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	aJ = 0
	goto h
S:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	j = bM
	goto T
U:
	r = aD
	goto V
W:
	if r != 0 {
		t = r
		goto d
	}
	if c&3 != 0 {
		t = r
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&2048 != 0 {
		t = W
		goto d
	}
	s = base.B2i32(W&16415 != 16389)
	goto X
Y:
	aE = bP
	goto Z
aa:
	aF = aE
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		u = c
		v = s
		w = 0
		goto a
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	bT = Fn2373(m, c, 17279996)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bU = m.G1
	if bU == aG {
		u = c
		v = s
		w = aG
		goto a
	}
	f = bT
	goto af
ag:
	if f == 0 {
		Y = f
		goto ak
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bW&1 == 0 {
		Z = c
		aa = f
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+16)))
	bY = base.B2i32(aH&1 == 0)
	if aH&1 == 0 {
		Z = bY
		aa = f
		goto g
	}
	aJ = f
	goto h
ah:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		u = c
		v = t
		w = 2
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	b3 = *(*int32)(unsafe.Add(a, _consts[16]))
	J = b3
	goto am
an:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		u = J
		v = Y
		w = 3
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	b8 = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = b8
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16847198, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		u = ab
		v = aa
		w = 4
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ac = q
	aL = i
	goto D
E:
	aM = cm
	goto F
H:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cp <= x {
		am = k
		an = g
		ao = x
		goto f
	}
	aO = k + 16
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cq&32 != 0 {
		goto av
	}
	aP = aO
aw:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x + ad
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aP+x))))
	L = cs<<(uint(ad)%32) | ad
	y = x
	goto I
av:
	cr = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cr
	goto aw
J:
	m.StepsLeft = b - 1
	cu = Fn7129(m, L)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cv = m.G1
	if cv == aQ {
		Q = L
		R = g
		S = y
		T = aQ
		goto c
	}
	ae = cu
	goto K
L:
	aR = 0
	cx = m.G1
	if cx == 2 {
		goto ax
	}
	d = e
	aT = aR
ay:
	cE = m.G1
	if cE == 2 {
		goto az
	}
	l = aR
aA:
	cL = m.G1
	if cL != 0 {
		goto aB
	}
	z = base.B2i32(d == 0)
aC:
	cM = m.G1
	if cM == 0 {
		goto aD
	}
	A = z
aE:
	cN = m.G1
	if A != 0 {
		goto aF
	}
	aU = 1
aG:
	ag = 0
	cO = m.G1
	if base.B2i32(cO == ag)|base.B2i32(l == ag) != 0 {
		goto aH
	}
	aV = ag
aI:
	if aV != 0 {
		goto aJ
	}
aK:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(l == 1) != 0 {
		goto aL
	}
	h = A
aM:
	cT = m.G1
	if cT == 0 {
		goto aN
	}
	B = h
e:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 2) != 0 {
		goto aO
	}
aP:
	cZ = m.G1
	if cZ == 0 {
		goto aQ
	}
	ah = B
aR:
	c0 = m.G1
	if c0 == 0 {
		goto aS
	}
	N = d
aT:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(l == 3) != 0 {
		goto aU
	}
aV:
	c4 = m.G1
	if c4 == 0 {
		goto aW
	}
	ai = N
	aj = ah
i:
	c5 = m.G1
	if c5 == 0 {
		goto aX
	}
	ak = ai
aY:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(l == 4) != 0 {
		goto aZ
	}
a0:
	c9 = m.G1
	if c9 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dj = m.G1
	if dj == 1 {
		Q = ae
		R = g
		S = y
		T = 2
		goto c
	}
	O = aZ
	goto M
ax:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aS)))
	cD = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	d = cC
	aT = cD
	goto ay
b:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = E
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = C
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = D
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	aZ = 0
	goto j
az:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	l = cK
	goto aA
aB:
	z = aT
	goto aC
aD:
	if z != 0 {
		B = z
		goto e
	}
	if d&3 != 0 {
		B = z
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af&2048 != 0 {
		B = af
		goto e
	}
	A = base.B2i32(af&16415 != 16389)
	goto aE
aF:
	aU = cN
	goto aG
aH:
	aV = aU
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		C = d
		D = A
		E = 0
		goto b
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	cR = Fn2373(m, d, 17279996)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cS = m.G1
	if cS == aW {
		C = d
		D = A
		E = aW
		goto b
	}
	h = cR
	goto aM
aN:
	if h == 0 {
		ah = h
		goto aR
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cU&1 == 0 {
		ai = d
		aj = h
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+16)))
	cW = base.B2i32(aX&1 == 0)
	if aX&1 == 0 {
		ai = cW
		aj = h
		goto i
	}
	aZ = h
	goto j
aO:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		C = d
		D = B
		E = 2
		goto b
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	c1 = *(*int32)(unsafe.Add(a, _consts[16]))
	N = c1
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2345(m, N, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		C = N
		D = ah
		E = 3
		goto b
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	c6 = *(*int32)(unsafe.Add(a, _consts[16]))
	ak = c6
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2345(m, ak, 16847198, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		C = ak
		D = aj
		E = 4
		goto b
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if al != 2 {
		k = al
		g = O
		aN = y
		goto G
	}
	a0 = al
	goto O
P:
	m.StepsLeft = b
	return e
v:
	dn = m.G0
	ap = dn - 16
	m.G0 = ap
	a4 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a4
	do = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	m.StepsLeft = b - 1
	a5 = Fn6958(m, do)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto a2
	}
	a6 = 0
a3:
	m.G0 = ap + 16
	m.StepsLeft = b - 1
	dr = Fn6298(m, a6)
	a = m.M
	b = m.StepsLeft
	aq = dr
	goto w
a2:
	dp = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+32)))
	a6 = dq
	goto a3
x:
	F = 0
	dt = m.G1
	if dt == 2 {
		goto a4
	}
	P = e
	ar = aq
	as = F
	at = F
	au = F
	a7 = F
a5:
	dE = m.G1
	if dE == 2 {
		goto a6
	}
	a8 = F
a7:
	dL = m.G1
	if dL == 0 {
		goto a8
	}
	av = a7
a9:
	dN = m.G1
	a9 = 0
	if base.B2i32(dN == a9)|base.B2i32(a8 == a9) != 0 {
		goto ba
	}
	ba = P
bb:
	dQ = m.G1
	if dQ == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d0 = m.G1
	if d0 == 1 {
		Q = aq
		R = a2
		S = a3
		T = 3
		goto c
	}
	bc = bb
	goto y
a4:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 24
	dx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(n)))
	dz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	P = dy
	ar = dz
	as = dA
	at = dB
	au = dC
	a7 = dD
	goto a5
bd:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = av
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 24
	bb = 0
	goto k
a6:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	a8 = dK
	goto a7
a8:
	m.StepsLeft = b - 1
	dM = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	av = dM
	goto a9
ba:
	m.StepsLeft = b - 1
	dO = Fn2194(m, P, ar, as, at, au, av)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto bd
	}
	ba = dO
	goto bb
bc:
	bb = ba
	goto k
z:
	m.StepsLeft = b
	return bc
}
func Fn1113(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aS, aT, aU, aV, aW, p, aX, aY, aZ, a0, q, K, L, aj, a1 int32
	var e, a2, a3, a4, a5, a6, a7, a8, r, a9, ak, s, ba, bb, bc, bd int32
	var be, t, bf, bg, bh, bi, d, g, j, al, bj, bk, bl, bm, bn, bo int32
	var bp, N, bq, h, br, bs, am, an, ao, u, v, bt, O, ap, bu, aq int32
	var bv, bw, bx, ar, by, as, w, x, bz, bA, P, bB, at, bC, bD, au int32
	var av, aw, ax, bE, bF, bG, bH, bI, bJ, y, bK, bL, bM, ay, bN, c int32
	var bO, az, z, i, bP, bQ, A, bR, bS, B, bT, Q, bU, bV, aA, R int32
	var S, bW, bX, T, k, C, bY, aB, U, aC, D, V, W, X, bZ, Y int32
	var b0, b1, b2, b3, b4, Z, b5, b6, b7, l, aD, aE, b8, b9, ca, cb int32
	var cc, cd, ce, aF, cf, aG, cg, E, F, ch, aH, aa, ci, cj, f, ck int32
	var ab, aI, cl, aJ, aK, cm, cn, co, cp, cq, cr, ac, cs, ct, cu, aL int32
	var aM, cv, aN, G, H, I, n, cw, aO, aP, aQ, aR, cx, cy, ad, cz int32
	var cA, cB, ae, af, ag, ah, ai, cC, cD, cE, cF, cG, cH, J, cI, cJ int32
	var cK int32
	o = 0
	aS = m.G1
	if aS == 2 {
		goto g
	}
	q = l0
	K = o
	L = o
	aj = o
h:
	a1 = m.G1
	if a1 != 0 {
		goto i
	}
	e = 2
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	r = o
l:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(r == ak) != 0 {
		goto m
	}
	c = q
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	z = K
	i = L
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
	A = z
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	D = c
	V = A
	W = i
	X = e
t:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	aN = X
v:
	G = D
	H = V
	I = W
	n = aN
a:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	aO = G
	aP = H
	aQ = I
	aR = n
x:
	cx = m.G1
	if cx == 0 {
		goto y
	}
	ad = aO
z:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(r == 2) != 0 {
		goto A
	}
B:
	cB = m.G1
	if cB == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ai
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ah
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	m.StepsLeft = b
	return 0
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aX
	K = aY
	L = aZ
	aj = a0
	goto h
i:
	e = aj
	goto j
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	r = a8
	goto l
m:
	s = 0
	ba = m.G1
	if ba == 2 {
		goto D
	}
	d = q
	g = 17280060
	j = s
	al = s
E:
	bj = m.G1
	if bj == 2 {
		goto F
	}
	N = s
G:
	bq = m.G1
	if bq != 0 {
		goto H
	}
	h = base.B2i32(d == 0)
I:
	br = m.G1
	if br == 0 {
		goto J
	}
	ao = s
	u = j
	v = h
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
M:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(N == aq) != 0 {
		goto N
	}
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	w = u
	x = v
c:
	bz = m.G1
	if bz == 0 {
		goto S
	}
	P = g
T:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(N == 1) != 0 {
		goto U
	}
V:
	bD = m.G1
	if bD == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G1
	if bN == 1 {
		ae = q
		af = K
		ag = L
		ah = e
		ai = 0
		goto b
	}
	c = ay
	goto n
D:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d = bf
	g = bg
	j = bi
	al = bh
	goto E
e:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ax
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = av
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	ay = 0
	goto d
F:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	N = bp
	goto G
H:
	h = al
	goto I
J:
	if h != 0 {
		w = j
		x = h
		goto c
	}
	if d&3 != 0 {
		w = j
		x = h
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 != 12 {
		w = j
		x = h
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	an = am & -2
	ao = an
	u = am
	v = an
	goto K
L:
	O = ao
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == O {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if ap != 0 {
		O = ap
		goto X
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn2371(m, v, g)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		au = g
		av = u
		aw = v
		ax = 0
		goto e
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ar = d + 20
	if u&1 != 0 {
		goto Y
	}
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = by
Z:
	ay = as
	goto d
Y:
	as = ar
	goto Z
S:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	P = bA
	goto T
U:
	m.StepsLeft = b - 1
	Fn2372(m, d, P)
	a = m.M
	b = m.StepsLeft
	at = 1
	bC = m.G1
	if bC == at {
		au = P
		av = w
		aw = x
		ax = at
		goto e
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = base.B2i32(az == 2)
	i = az
	goto p
q:
	if z != 0 {
		aO = c
		aP = z
		aQ = i
		aR = e
		goto x
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = base.B2i32(bQ&1 == 0)
	goto r
s:
	if A != 0 {
		G = c
		H = A
		I = i
		n = e
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if bT == 1 {
		goto aa
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = aA + B
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if S < R {
		G = c
		H = R
		I = S
		n = e
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	T = R
	k = S
	C = aA + bX
ab:
	bY = base.B2i32(C < k)
	if C < k {
		goto ac
	}
	aB = k
ad:
	U = aB - T
	if 0 <= U+1073741824 {
		goto ae
	}
	D = U
	V = T
	W = k
	X = bY
	goto t
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Q < B {
		G = c
		H = B
		I = Q
		n = e
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	T = B
	k = Q
	C = bV
	goto ab
ac:
	aB = C
	goto ad
ae:
	aC = 1
	m.StepsLeft = b
	return U<<(uint(aC)%32) | aC
u:
	Y = 0
	b0 = m.G1
	if b0 == 2 {
		goto af
	}
	l = D
	aD = Y
	aE = Y
ag:
	b8 = m.G1
	if b8 == 2 {
		goto ah
	}
	aF = Y
ai:
	cf = m.G1
	if cf == 0 {
		goto aj
	}
	E = aD
	F = aE
ak:
	ch = m.G1
	aH = 0
	if base.B2i32(ch == aH)|base.B2i32(aF == aH) != 0 {
		goto al
	}
	f = E
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = 1
	cv = m.G1
	if cv == aM {
		ae = D
		af = V
		ag = W
		ah = X
		ai = aM
		goto b
	}
	aN = aL
	goto v
af:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	l = b5
	aD = b6
	aE = b7
	goto ag
ao:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = l
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = F
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	aL = 0
	goto f
ah:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aF = ce
	goto ai
aj:
	aG = l >> 31
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	E = cg
	F = aG ^ l - aG
	goto ak
al:
	aa = 1
	m.StepsLeft = b - 1
	ci = Fn1604(m, E, aa, aa)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == aa {
		goto ao
	}
	f = ci
	goto am
an:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if ab&16384 != 0 {
		goto ap
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = F
	aJ = ab
	aK = 1
aq:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aK
	if l < 0 {
		goto ar
	}
as:
	aL = f
	goto f
ap:
	aI = ab&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	aJ = aI
	aK = F
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ & -8193
	goto as
w:
	m.StepsLeft = b
	return n
y:
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = cy
	goto z
A:
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16794769, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		ae = ad
		af = aP
		ag = aQ
		ah = aR
		ai = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1116(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aP, aQ, aR, aS, aT, n, aU, aV, aW, aX, o, O, P, ae, aY int32
	var f, aZ, a0, a1, a2, a3, a4, a5, i, a6, af, p, a7, a8, a9, ba int32
	var bb, q, bc, bd, be, bf, d, g, j, ag, bg, bh, bi, bj, bk, bl int32
	var bm, Q, bn, h, bo, bp, ah, ai, aj, r, s, bq, R, ak, br, al int32
	var bs, bt, bu, am, bv, an, t, u, bw, bx, S, by, ao, bz, bA, ap int32
	var aq, ar, as, bB, bC, bD, bE, bF, bG, v, bH, bI, bJ, at, bK, c int32
	var bL, au, w, e, bM, bN, x, bO, bP, av, bQ, bR, y, T, aw, ax int32
	var bS, bT, ay, k, z, bU, U, bV, bW, bX, bY, bZ, A, b0, b1, b2 int32
	var b3, B, V, az, aA, b4, b5, b6, b7, b8, b9, ca, aB, cb, cc, cd int32
	var W, X, ce, aC, cf, cg, aD, ch, ci, cj, ck, cl, cm, cn, C, co int32
	var cp, cq, aE, aF, cr, D, cs, ct, E, cu, cv, cw, cx, cy, cz, aG int32
	var cA, cB, Y, F, cC, cD, cE, cF, cG, cH, cI, Z, cJ, aH, cK, cL int32
	var aa, cM, cN, aI, cO, aJ, aK, cP, cQ, cR, cS, cT, cU, aL, cV, cW int32
	var cX, cY, ab, ac, G, cZ, aM, aN, aO, c0, c1, ad, c2, c3, c4, H int32
	var I, J, K, L, c5, c6, c7, c8, c9, da, N, db, dc, dd int32
	_ = cN
	l = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	o = l0
	O = l
	P = l
	ae = l
j:
	aY = m.G1
	if aY != 0 {
		goto k
	}
	f = 2
l:
	aZ = m.G1
	if aZ == 2 {
		goto m
	}
	i = l
n:
	a6 = m.G1
	af = 0
	if base.B2i32(a6 == af)|base.B2i32(i == af) != 0 {
		goto o
	}
	c = o
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	w = O
	e = P
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	x = w
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	k = x
	z = f
v:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	D = z
x:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	E = c
z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	ab = E
	ac = k
	G = D
c:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
	aM = ab
	aN = ac
	aO = G
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	ad = aM
F:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	c4 = m.G1
	if c4 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = L
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(N))) = H
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	m.StepsLeft = b
	return 0
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = aU
	O = aV
	P = aW
	ae = aX
	goto j
k:
	f = ae
	goto l
m:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	i = a5
	goto n
o:
	p = 0
	a7 = m.G1
	if a7 == 2 {
		goto J
	}
	d = o
	g = 17280060
	j = p
	ag = p
K:
	bg = m.G1
	if bg == 2 {
		goto L
	}
	Q = p
M:
	bn = m.G1
	if bn != 0 {
		goto N
	}
	h = base.B2i32(d == 0)
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	aj = p
	r = j
	s = h
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
S:
	br = m.G1
	al = 0
	if base.B2i32(br == al)|base.B2i32(Q == al) != 0 {
		goto T
	}
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
	t = r
	u = s
b:
	bw = m.G1
	if bw == 0 {
		goto Y
	}
	S = g
Z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(Q == 1) != 0 {
		goto aa
	}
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
		H = o
		I = O
		J = f
		K = P
		L = 0
		goto a
	}
	c = at
	goto p
J:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	be = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = bc
	g = bd
	j = bf
	ag = be
	goto K
e:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = as
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aq
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	at = 0
	goto d
L:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	Q = bm
	goto M
N:
	h = ag
	goto O
P:
	if h != 0 {
		t = j
		u = h
		goto b
	}
	if d&3 != 0 {
		t = j
		u = h
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if bp&31 != 12 {
		t = j
		u = h
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ai = ah & -2
	aj = ai
	r = ah
	s = ai
	goto Q
R:
	R = aj
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == R {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if ak != 0 {
		R = ak
		goto ad
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn2371(m, s, g)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		ap = g
		aq = r
		ar = s
		as = 0
		goto e
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	am = d + 20
	if r&1 != 0 {
		goto ae
	}
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bv
af:
	at = an
	goto d
ae:
	an = am
	goto af
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	S = bx
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2372(m, d, S)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bz = m.G1
	if bz == ao {
		ap = S
		aq = t
		ar = u
		as = ao
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = base.B2i32(au == 2)
	e = au
	goto r
s:
	if w != 0 {
		aM = c
		aN = w
		aO = f
		goto D
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	x = base.B2i32(bN&1 == 0)
	goto t
u:
	if x != 0 {
		ab = c
		ac = x
		G = f
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if bQ == 0 {
		goto ag
	}
	y = av
ah:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T < 0 {
		ab = c
		ac = y
		G = f
		goto c
	}
	if y < T {
		goto ai
	}
	aw = T
aj:
	ax = e + 16
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bS&32 != 0 {
		goto ak
	}
	ay = ax
al:
	k = aw
	z = ay
	goto v
ag:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = bR + av
	goto ah
ai:
	aw = y
	goto aj
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bT
	goto al
w:
	U = 0
	bV = m.G1
	if bV == 2 {
		goto am
	}
	B = z
	V = k
	az = U
	aA = U
an:
	b4 = m.G1
	if b4 == 2 {
		goto ao
	}
	aB = U
ap:
	cb = m.G1
	if cb == 0 {
		goto aq
	}
	W = az
	X = aA
ar:
	ce = m.G1
	aC = 0
	if base.B2i32(ce == aC)|base.B2i32(aB == aC) != 0 {
		goto as
	}
	aD = B
at:
	ch = m.G1
	if ch == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = 1
	cr = m.G1
	if cr == aF {
		H = c
		I = k
		J = z
		K = e
		L = aF
		goto a
	}
	D = aE
	goto x
am:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = b0
	V = b1
	az = b3
	aA = b2
	goto an
av:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = W
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	aE = 0
	goto f
ao:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aB = ca
	goto ap
aq:
	cc = *(*int32)(unsafe.Add(a, _consts[2]))
	cd = *(*int32)(unsafe.Add(a, _consts[10]))
	W = cd
	X = cc
	goto ar
as:
	m.StepsLeft = b - 1
	cf = Fn5881(m, W, B, V, X)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto av
	}
	aD = cf
	goto at
au:
	aE = aD
	goto f
y:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = ct
	goto z
A:
	cv = m.G1
	if cv == 2 {
		goto aw
	}
	Y = D
	F = E
ax:
	cC = m.G1
	if cC == 2 {
		goto ay
	}
	Z = 0
az:
	cJ = m.G1
	aH = 0
	if base.B2i32(cJ == aH)|base.B2i32(Z == aH) != 0 {
		goto aA
	}
	aa = F
aB:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(Z == 1) != 0 {
		goto aC
	}
g:
	cY = m.G1
	if cY == 1 {
		H = E
		I = k
		J = D
		K = e
		L = 2
		goto a
	}
	goto B
aw:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aG)))
	cB = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Y = cA
	F = cB
	goto ax
h:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aK
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Y
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	goto g
ay:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	Z = cI
	goto az
aA:
	m.StepsLeft = b - 1
	cK = Fn1919(m, F)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aJ = F
		aK = 0
		goto h
	}
	aa = cK
	goto aB
aC:
	m.StepsLeft = b - 1
	cN = Fn1948(m, Y, aa)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cO = m.G1
	if cO == aI {
		aJ = aa
		aK = aI
		goto h
	}
	goto g
C:
	m.StepsLeft = b
	return G
E:
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = c1
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16794769, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		H = ad
		I = aN
		J = aO
		K = e
		L = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1117(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aO, aP, aQ, aR, aS, o, aT, aU, aV, aW, p, O, P, ad, aX int32
	var f, aY, aZ, a0, a1, a2, a3, a4, i, a5, ae, q, a6, a7, a8, a9 int32
	var ba, r, bb, bc, bd, be, d, g, j, af, bf, bg, bh, bi, bj, bk int32
	var bl, Q, bm, h, bn, bo, ag, ah, ai, s, t, bp, R, aj, bq, ak int32
	var br, bs, bt, al, bu, am, u, v, bv, bw, S, bx, an, by, bz, ao int32
	var ap, aq, ar, bA, bB, bC, bD, bE, bF, w, bG, bH, bI, as, bJ, c int32
	var bK, at, x, e, bL, bM, y, bN, bO, au, bP, bQ, k, av, aw, bR int32
	var bS, ax, l, z, bT, T, bU, bV, bW, bX, bY, A, bZ, b0, b1, b2 int32
	var B, U, ay, az, b3, b4, b5, b6, b7, b8, b9, aA, ca, cb, cc, V int32
	var W, cd, aB, ce, cf, aC, cg, ch, ci, cj, ck, cl, cm, C, cn, co int32
	var cp, aD, aE, cq, D, cr, cs, E, ct, cu, cv, cw, cx, cy, aF, cz int32
	var cA, X, F, cB, cC, cD, cE, cF, cG, cH, Y, cI, aG, cJ, cK, Z int32
	var cL, cM, aH, cN, aI, aJ, cO, cP, cQ, cR, cS, cT, aK, cU, cV, cW int32
	var cX, aa, ab, G, cY, aL, aM, aN, cZ, c0, ac, c1, c2, c3, H, I int32
	var J, K, L, c4, c5, c6, c7, c8, c9, N, da, db, dc int32
	_ = cM
	n = 0
	aO = m.G1
	if aO == 2 {
		goto i
	}
	p = l0
	O = n
	P = n
	ad = n
j:
	aX = m.G1
	if aX != 0 {
		goto k
	}
	f = 2
l:
	aY = m.G1
	if aY == 2 {
		goto m
	}
	i = n
n:
	a5 = m.G1
	ae = 0
	if base.B2i32(a5 == ae)|base.B2i32(i == ae) != 0 {
		goto o
	}
	c = p
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	x = O
	e = P
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	y = x
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	l = y
	z = f
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	D = z
x:
	cr = m.G1
	if cr == 0 {
		goto y
	}
	E = c
z:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	aa = E
	ab = l
	G = D
c:
	cY = m.G1
	if cY == 0 {
		goto C
	}
	aL = aa
	aM = ab
	aN = G
D:
	cZ = m.G1
	if cZ == 0 {
		goto E
	}
	ac = aL
F:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	c3 = m.G1
	if c3 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = L
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(N))) = H
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	m.StepsLeft = b
	return 0
i:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = aT
	O = aU
	P = aV
	ad = aW
	goto j
k:
	f = ad
	goto l
m:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	i = a4
	goto n
o:
	q = 0
	a6 = m.G1
	if a6 == 2 {
		goto J
	}
	d = p
	g = 17280060
	j = q
	af = q
K:
	bf = m.G1
	if bf == 2 {
		goto L
	}
	Q = q
M:
	bm = m.G1
	if bm != 0 {
		goto N
	}
	h = base.B2i32(d == 0)
O:
	bn = m.G1
	if bn == 0 {
		goto P
	}
	ai = q
	s = j
	t = h
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
S:
	bq = m.G1
	ak = 0
	if base.B2i32(bq == ak)|base.B2i32(Q == ak) != 0 {
		goto T
	}
U:
	bs = m.G1
	if bs == 0 {
		goto V
	}
W:
	bt = m.G1
	if bt == 0 {
		goto X
	}
	u = s
	v = t
b:
	bv = m.G1
	if bv == 0 {
		goto Y
	}
	S = g
Z:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(Q == 1) != 0 {
		goto aa
	}
ab:
	bz = m.G1
	if bz == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		H = p
		I = O
		J = f
		K = P
		L = 0
		goto a
	}
	c = as
	goto p
J:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	be = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d = bb
	g = bc
	j = be
	af = bd
	goto K
e:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ap
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	as = 0
	goto d
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	Q = bl
	goto M
N:
	h = af
	goto O
P:
	if h != 0 {
		u = j
		v = h
		goto b
	}
	if d&3 != 0 {
		u = j
		v = h
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo&31 != 12 {
		u = j
		v = h
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ah = ag & -2
	ai = ah
	s = ag
	t = ah
	goto Q
R:
	R = ai
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == R {
		goto W
	}
	aj = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aj != 0 {
		R = aj
		goto ad
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn2371(m, t, g)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		ao = g
		ap = s
		aq = t
		ar = 0
		goto e
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	al = d + 20
	if s&1 != 0 {
		goto ae
	}
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bu
af:
	as = am
	goto d
ae:
	am = al
	goto af
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	S = bw
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2372(m, d, S)
	a = m.M
	b = m.StepsLeft
	an = 1
	by = m.G1
	if by == an {
		ao = S
		ap = u
		aq = v
		ar = an
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = base.B2i32(at == 2)
	e = at
	goto r
s:
	if x != 0 {
		aL = c
		aM = x
		aN = f
		goto D
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = base.B2i32(bM&1 == 0)
	goto t
u:
	if y != 0 {
		aa = c
		ab = y
		G = f
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	au = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if bP == 0 {
		goto ag
	}
	k = au
ah:
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if av < k {
		aa = c
		ab = k
		G = f
		goto c
	}
	aw = e + 16
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bR&32 != 0 {
		goto ai
	}
	ax = aw
aj:
	l = av - k
	z = ax + k
	goto v
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = bQ + au
	goto ah
ai:
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bS
	goto aj
w:
	T = 0
	bU = m.G1
	if bU == 2 {
		goto ak
	}
	B = z
	U = l
	ay = T
	az = T
al:
	b3 = m.G1
	if b3 == 2 {
		goto am
	}
	aA = T
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
	V = ay
	W = az
ap:
	cd = m.G1
	aB = 0
	if base.B2i32(cd == aB)|base.B2i32(aA == aB) != 0 {
		goto aq
	}
	aC = B
ar:
	cg = m.G1
	if cg == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = 1
	cq = m.G1
	if cq == aE {
		H = c
		I = l
		J = z
		K = e
		L = aE
		goto a
	}
	D = aD
	goto x
ak:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bZ
	U = b0
	ay = b2
	az = b1
	goto al
at:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = V
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 16
	aD = 0
	goto f
am:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aA = b9
	goto an
ao:
	cb = *(*int32)(unsafe.Add(a, _consts[2]))
	cc = *(*int32)(unsafe.Add(a, _consts[10]))
	V = cc
	W = cb
	goto ap
aq:
	m.StepsLeft = b - 1
	ce = Fn5881(m, V, B, U, W)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto at
	}
	aC = ce
	goto ar
as:
	aD = aC
	goto f
y:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = cs
	goto z
A:
	cu = m.G1
	if cu == 2 {
		goto au
	}
	X = D
	F = E
av:
	cB = m.G1
	if cB == 2 {
		goto aw
	}
	Y = 0
ax:
	cI = m.G1
	aG = 0
	if base.B2i32(cI == aG)|base.B2i32(Y == aG) != 0 {
		goto ay
	}
	Z = F
az:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(Y == 1) != 0 {
		goto aA
	}
g:
	cX = m.G1
	if cX == 1 {
		H = E
		I = l
		J = D
		K = e
		L = 2
		goto a
	}
	goto B
au:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aF)))
	cA = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	X = cz
	F = cA
	goto av
h:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aJ
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = X
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	goto g
aw:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	Y = cH
	goto ax
ay:
	m.StepsLeft = b - 1
	cJ = Fn1919(m, F)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aI = F
		aJ = 0
		goto h
	}
	Z = cJ
	goto az
aA:
	m.StepsLeft = b - 1
	cM = Fn1948(m, X, Z)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cN = m.G1
	if cN == aH {
		aI = Z
		aJ = aH
		goto h
	}
	goto g
C:
	m.StepsLeft = b
	return G
E:
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = c0
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16794769, 0)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		H = ac
		I = aM
		J = aN
		K = e
		L = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, s, g, t, l, u, v, h, w, n, x, d, o, p, y, z int32
	var q, r, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	d = 17872784
	o = 34
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == p {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != z {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	r = p
j:
	i = r
	j = 1
	k = 8
b:
	*(*int32)(unsafe.Add(a, uint32(k+l3))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = s + 32
	g = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = v - 32
	h = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if w != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
f:
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	r = y
	goto j
i:
	q = o - 1
	if q == 0 {
		b = 0
		goto a
	}
	d = d + 8
	o = q
	goto g
}
func Fn1278(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, O, P, Q, R, S, g, T, U, V, W, X, c, y, h, i int32
	var D, Y, Z, aa, ab, ac, ad, ae, j, af, d, ag, ah, E, F, z int32
	var e, f, ai, q, A, B, aj, G, ak, al, H, am, I, an, r, ao int32
	var s, ap, J, aq, ar, k, l, n, as, at, au, K, L, N, av, aw int32
	var C, ax, ay, az, t, u, v, w, x, aA, aB, aC, aD, aE, aF, o int32
	var aG, aH, aI int32
	p = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	c = l0
	y = l1
	h = p
	i = p
	D = p
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	j = p
f:
	af = m.G1
	if af != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	z = h
	e = i
	f = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	B = z
l:
	aj = m.G1
	G = 0
	if base.B2i32(aj == G)|base.B2i32(j == G) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	H = B
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	s = H
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	k = s
	l = e
	n = f
b:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	au = m.G1
	if au == 0 {
		goto x
	}
	K = k
	L = l
	N = n
y:
	av = m.G1
	if av == 0 {
		goto z
	}
	C = c
A:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	az = m.G1
	if az == 0 {
		goto D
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
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = T
	y = U
	h = V
	i = X
	D = W
	goto d
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = x
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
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
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		k = h
		l = i
		n = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = E & -2
	z = F
	e = E
	f = F
	goto j
k:
	q = z
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17887224 {
		H = q
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if A != 0 {
		q = A
		goto E
	}
	B = A
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, f, 17887224)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		t = c
		u = B
		v = e
		w = f
		x = 0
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
	r = I
G:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ao&1 == 0 {
		K = r
		L = e
		N = f
		goto y
	}
	s = r
	goto r
F:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	r = an
	goto G
s:
	m.StepsLeft = b - 1
	Fn1352(m, s, y, 0)
	a = m.M
	b = m.StepsLeft
	J = 1
	aq = m.G1
	if aq == J {
		t = c
		u = s
		v = e
		w = f
		x = J
		goto a
	}
	goto t
u:
	m.StepsLeft = b
	return c
v:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16834528)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		t = c
		u = k
		v = l
		w = n
		x = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	C = aw
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, C, 16780507, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		t = C
		u = K
		v = L
		w = N
		x = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1303(m *base.Module, l0 int32, l1 int32) int32 {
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
	if at == 17887312 {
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
	Fn2371(m, t, 17887312)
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
	Fn2372(m, h, 16861593)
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
	cz = *(*int32)(unsafe.Add(a, _consts[18]))
	ab = cz
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16834585, 0)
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
	cE = *(*int32)(unsafe.Add(a, _consts[19]))
	aw = cE
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16798448, 0)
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
	db = Fn4447(m, ag, 5, 16845851, 3377)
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
	dF = Fn4410(m, F)
	a = m.M
	b = m.StepsLeft
	ay = dF
	goto aN
aO:
	m.StepsLeft = b - 1
	dH = Fn5911(m, ay, F)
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
	ec = Fn5882(m, c, ao)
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
	eg = *(*int32)(unsafe.Add(a, _consts[18]))
	aK = eg
	goto E
F:
	m.StepsLeft = b - 1
	Fn2345(m, aK, 16832587, 0)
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
func Fn1360(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, L, N, O, P, Q, s, R, S, T, c, g, y, U, V, W int32
	var X, Y, Z, aa, h, ab, d, ac, ad, z, A, B, e, f, ae, t int32
	var C, af, D, ag, ah, ai, E, aj, i, F, j, k, ak, G, al, am int32
	var H, u, v, an, ao, n, ap, aq, ar, I, J, K, as, at, w, au int32
	var av, aw, o, p, q, r, ax, ay, az, aA, aB, aC, x, aD, aE, aF int32
	l = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	g = l
	y = l
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	h = l
f:
	ab = m.G1
	if ab != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	B = l
	e = g
	f = d
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
l:
	af = m.G1
	D = 0
	if base.B2i32(af == D)|base.B2i32(h == D) != 0 {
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
	j = e
	k = f
b:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	am = m.G1
	if am == 0 {
		goto t
	}
	H = c
	u = j
	v = k
u:
	an = m.G1
	if an == 0 {
		goto v
	}
	n = H
w:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	ar = m.G1
	if ar == 0 {
		goto z
	}
	I = n
	J = u
	K = v
A:
	as = m.G1
	if as == 0 {
		goto B
	}
	w = I
C:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	aw = m.G1
	if aw == 0 {
		goto F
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
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(s)+4))
	T = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = R
	g = T
	y = S
	goto d
a:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = r
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 12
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
	h = aa
	goto f
g:
	d = y
	goto h
i:
	if d != 0 {
		j = g
		k = d
		goto b
	}
	if c&3 != 0 {
		j = g
		k = d
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad&31 != 12 {
		j = g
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
	t = B
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17887312 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if C != 0 {
		t = C
		goto G
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, f, 17887312)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		o = c
		p = e
		q = f
		r = 0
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
		goto H
	}
	i = E
I:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F&1 == 0 {
		H = i
		u = e
		v = f
		goto u
	}
	if F&64 != 0 {
		I = i
		J = e
		K = f
		goto A
	}
	m.StepsLeft = b
	return i
H:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	i = aj
	goto I
r:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16861593)
	a = m.M
	b = m.StepsLeft
	G = 1
	al = m.G1
	if al == G {
		o = c
		p = j
		q = k
		r = G
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ao = *(*int32)(unsafe.Add(a, _consts[18]))
	n = ao
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, n, 16834585, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		o = n
		p = u
		q = v
		r = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	at = *(*int32)(unsafe.Add(a, _consts[19]))
	w = at
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, w, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		o = w
		p = J
		q = K
		r = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1365(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aj, ak, al, am, an, g, ao, ap, aq, ar, as, c, U, h, i int32
	var j, at, au, av, aw, ax, ay, az, k, aA, d, aB, aC, V, W, r int32
	var I, e, aD, l, X, J, K, L, aE, Y, aF, aG, Z, aa, aH, ab int32
	var aI, N, aJ, aK, s, n, o, aL, ac, aM, ad, aN, t, aO, aP, ae int32
	var aQ, aR, aS, aT, aU, u, aV, aW, aX, aY, v, p, O, P, aZ, a0 int32
	var a1, a2, a3, a4, a5, w, a6, af, ag, a7, a8, x, a9, ba, ah, bb int32
	var Q, bc, ai, bd, R, S, T, be, bf, bg, bh, bi, bj, y, bk, bl int32
	var bm, bn, bo, z, A, B, C, bp, bq, br, D, E, F, G, H, bs int32
	var bt, bu, bv, bw, bx, q, by, bz, bA int32
	f = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	c = l0
	U = f
	h = f
	i = f
	j = f
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	k = f
h:
	aA = m.G1
	if aA != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	r = d
	I = h
	e = j
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	K = I
	L = i
n:
	aE = m.G1
	Y = 0
	if base.B2i32(aE == Y)|base.B2i32(k == Y) != 0 {
		goto o
	}
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	Z = K
	aa = L
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	s = r
	n = Z
	o = aa
t:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	t = s
v:
	aO = m.G1
	if aO == 0 {
		goto w
	}
x:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	bo = m.G1
	if bo == 0 {
		goto A
	}
	z = t
	A = n
	B = o
	C = e
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	br = m.G1
	if br == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	c = ao
	U = as
	h = ap
	i = aq
	j = ar
	goto f
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = H
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = G
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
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
	k = az
	goto h
i:
	d = U
	goto j
k:
	if d != 0 {
		z = d
		A = h
		B = i
		C = j
		goto b
	}
	if c&3 != 0 {
		z = d
		A = h
		B = i
		C = j
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		z = d
		A = h
		B = i
		C = j
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = V & -2
	r = W
	I = W
	e = V
	goto l
m:
	l = I
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = base.B2i32(l == 17887312)
	if l == 17887312 {
		Z = l
		aa = X
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if J != 0 {
		l = J
		goto E
	}
	K = J
	L = X
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, r, 17887312)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		D = r
		E = K
		F = L
		G = e
		H = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ab = c + 20
	if e&1 == 0 {
		goto F
	}
	N = ab
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+80))
	aK = *(*int32)(unsafe.Add(a, _consts[20]))
	s = aK
	n = N
	o = aJ
	goto t
F:
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	N = aI
	goto G
u:
	ac = 0
	m.StepsLeft = b - 1
	aM = Fn6978(m, o, s, ac, ac)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aN = m.G1
	if aN == ad {
		D = s
		E = n
		F = o
		G = e
		H = ad
		goto a
	}
	t = aM
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(n)+148)) = t
	goto x
y:
	ae = 0
	aQ = m.G1
	if aQ == 2 {
		goto H
	}
	v = c
	p = 16842298
	O = 932
	P = ae
I:
	aZ = m.G1
	if aZ == 2 {
		goto J
	}
	w = ae
K:
	a6 = m.G1
	af = 0
	if base.B2i32(a6 == af)|base.B2i32(w == af) != 0 {
		goto L
	}
	x = v
M:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(w == 1) != 0 {
		goto N
	}
	Q = p
O:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(w == 2) != 0 {
		goto P
	}
d:
	bn = m.G1
	if bn == 1 {
		D = t
		E = n
		F = o
		G = e
		H = 2
		goto a
	}
	goto z
H:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 16
	aU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = aV
	p = aW
	O = aX
	P = aY
	goto I
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = T
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	goto d
J:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	w = a5
	goto K
L:
	ag = 0
	m.StepsLeft = b - 1
	a7 = Fn1784(m, v, ag, 10)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		R = v
		S = p
		T = ag
		goto c
	}
	x = a7
	goto M
N:
	m.StepsLeft = b - 1
	ba = Fn6293(m, p)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bb = m.G1
	if bb == ah {
		R = x
		S = p
		T = ah
		goto c
	}
	Q = ba
	goto O
P:
	ai = 1
	m.StepsLeft = b - 1
	Fn7035(m, x, Q, O, P, ai)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == ai {
		R = x
		S = Q
		T = 2
		goto c
	}
	goto d
A:
	m.StepsLeft = b
	return 2
B:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16861593)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		D = z
		E = A
		F = B
		G = C
		H = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1382(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bw, bx, by, bz, bA, X, bB, bC, bD, f, J, K, bE, bF, bG int32
	var bH, bI, bJ, bK, w, bL, aq, bM, bN, bO, ar, bP, n, bQ, L, Y int32
	var as, bR, bS, bT, at, h, s, k, N, bU, bV, Z, au, av, aw, bW int32
	var aa, bX, ab, ax, ay, bY, bZ, ac, az, aA, aB, b0, b1, aC, x, t int32
	var y, ad, aD, aE, u, aF, aG, aH, aI, aJ, b2, O, z, g, b3, A int32
	var b4, B, b5, C, D, b6, aK, b7, P, b8, b9, ca, cb, aL, cc, Q int32
	var cd, ce, cf, cg, aM, ch, R, ci, cj, ck, cl, aN, cm, S, cn, co int32
	var cp, cq, aO, aP, aQ, aR, v, aS, aT, aU, aV, cr, cs, ct, cu, cv int32
	var aW, c, d, e, cw, aX, cx, aY, cy, aZ, cz, a0, cA, a1, cB, a2 int32
	var cC, a3, cD, a4, cE, a5, cF, a6, cG, a7, cH, a8, cI, a9, cJ, ba int32
	var cK, bb, cL, bc, cM, bd, cN, be, cO, bf, cP, ae, af, T, ag, i int32
	var bg, cQ, o, l, cR, j, bh, cS, cT, bi, cU, cV, bj, cW, cX, bk int32
	var cY, cZ, bl, c0, c1, bm, c2, c3, bn, bo, c4, c5, bp, bq, ah, U int32
	var p, q, c6, c7, ai, c8, br, c9, aj, da, db, ak, dc, dd, al, de int32
	var df, am, dg, dh, an, di, dj, r, bs, bt, dk, E, dl, dm, dn, bu int32
	var do, dp, dq, dr, V, ds, dt, du, bv, dv, dw, ao, dx, dy, dz, F int32
	var G, H, I, dA, dB, dC, dD, dE, dF, ap, dG, dH, dI int32
	W = 0
	bw = m.G1
	if bw == 2 {
		goto g
	}
	f = l0
	J = W
	K = W
h:
	bE = m.G1
	if bE == 2 {
		goto i
	}
	w = W
j:
	bL = m.G1
	aq = 0
	if base.B2i32(bL == aq)|base.B2i32(w == aq) != 0 {
		goto k
	}
l:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(w == 1) != 0 {
		goto m
	}
	n = J
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	E = K
p:
	dl = m.G1
	if dl == 0 {
		goto q
	}
r:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(w == 2) != 0 {
		goto s
	}
t:
	dp = m.G1
	if dp == 0 {
		goto u
	}
v:
	dq = m.G1
	if dq == 0 {
		goto w
	}
	V = f
x:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(w == 3) != 0 {
		goto y
	}
z:
	du = m.G1
	if du == 0 {
		goto A
	}
	bv = V
B:
	dv = m.G1
	if dv == 0 {
		goto C
	}
	ao = bv
D:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(w == 4) != 0 {
		goto E
	}
F:
	dz = m.G1
	if dz == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	bC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(X)+8))
	f = bB
	J = bD
	K = bC
	goto h
b:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = I
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = G
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	m.StepsLeft = b
	return 0
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	w = bK
	goto j
k:
	m.StepsLeft = b - 1
	Fn1370(m, f)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		F = f
		G = J
		H = K
		I = 0
		goto b
	}
	goto l
m:
	m.StepsLeft = b - 1
	bO = Fn1346(m, f)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bP = m.G1
	if bP == ar {
		F = f
		G = J
		H = K
		I = ar
		goto b
	}
	n = bO
	goto n
o:
	L = *(*int32)(unsafe.Add(a, uint32(f)+124))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Y <= L {
		goto H
	}
	as = n + 16
	bR = *(*int32)(unsafe.Add(a, uint32(f)+112))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if bS&32 != 0 {
		goto I
	}
	at = as
J:
	h = at + L
	s = Y - L
	k = 0
	if h == k {
		goto K
	}
	N = bR ^ -1
	if 23 <= uint32(s) {
		goto L
	}
	ae = N
	af = h
	T = s
M:
	if 8 <= uint32(T) {
		goto N
	}
	U = ae
	p = af
	q = T
O:
	if q == 0 {
		r = U
		goto a
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	c7 = *(*int32)(unsafe.Add(a, uint32((c6^U)&255<<2)+uint32(_consts[21])))
	ai = c7 ^ int32(uint32(U)>>8)
	if q == 1 {
		r = ai
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	br = 2
	c9 = *(*int32)(unsafe.Add(a, uint32((c8^ai)&255<<(uint(br)%32))+uint32(_consts[21])))
	aj = c9 ^ int32(uint32(ai)>>8)
	if q == br {
		r = aj
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	db = *(*int32)(unsafe.Add(a, uint32((da^aj)&255<<2)+uint32(_consts[21])))
	ak = db ^ int32(uint32(aj)>>8)
	if q == 3 {
		r = ak
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	dd = *(*int32)(unsafe.Add(a, uint32((dc^ak)&255<<2)+uint32(_consts[21])))
	al = dd ^ int32(uint32(ak)>>8)
	if q == 4 {
		r = al
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	df = *(*int32)(unsafe.Add(a, uint32((de^al)&255<<2)+uint32(_consts[21])))
	am = df ^ int32(uint32(al)>>8)
	if q == 5 {
		r = am
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	dh = *(*int32)(unsafe.Add(a, uint32((dg^am)&255<<2)+uint32(_consts[21])))
	an = dh ^ int32(uint32(am)>>8)
	if q == 6 {
		r = an
		goto a
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	dj = *(*int32)(unsafe.Add(a, uint32((di^an)&255<<2)+uint32(_consts[21])))
	r = dj ^ int32(uint32(an)>>8)
a:
	bs = r ^ -1
P:
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = bs
	bt = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = bt
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	E = base.B2i32(dk&4 == 0)
	goto p
H:
	bt = L - Y
	goto Q
I:
	bT = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bT
	goto J
K:
	bs = 0
	goto P
L:
	if h&3 == 0 {
		x = N
		t = h
		y = s
		goto c
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bV = *(*int32)(unsafe.Add(a, uint32((bU^N)&255<<2)+uint32(_consts[21])))
	Z = bV ^ int32(uint32(N)>>8)
	au = 1
	av = h + au
	aw = s - au
	if aw == 0 {
		goto d
	}
	if av&3 == 0 {
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aa = 2
	bX = *(*int32)(unsafe.Add(a, uint32((bW^Z)&255<<(uint(aa)%32))+uint32(_consts[21])))
	ab = bX ^ int32(uint32(Z)>>8)
	ax = h + aa
	ay = s - aa
	if ay == 0 {
		goto e
	}
	if ax&3 == 0 {
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	bZ = *(*int32)(unsafe.Add(a, uint32((bY^ab)&255<<2)+uint32(_consts[21])))
	ac = bZ ^ int32(uint32(ab)>>8)
	az = 3
	aA = h + az
	aB = s - az
	if aB == 0 {
		goto f
	}
	if aA&3 == 0 {
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	b1 = *(*int32)(unsafe.Add(a, uint32((b0^ac)&255<<2)+uint32(_consts[21])))
	aC = 4
	x = b1 ^ int32(uint32(ac)>>8)
	t = h + aC
	y = s - aC
c:
	ad = base.I32_div_u_s(y, int32(20))
	aD = ad - 1
	if aD == 0 {
		goto R
	}
	aE = x
	u = t
	aF = k
	aG = k
	aH = k
	aI = k
	aJ = aD
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	O = b2 ^ aE
	z = 22
	g = 1020
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(z)%32))&g)+uint32(_consts[22])))
	A = 14
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(A)%32))&g)+uint32(_consts[23])))
	B = 6
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(B)%32))&g)+uint32(_consts[24])))
	C = 255
	D = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(O&C<<(uint(D)%32))+uint32(_consts[25])))
	aK = b3 ^ (b4 ^ (b5 ^ b6))
	b7 = *(*int32)(unsafe.Add(a, uint32(u+16)))
	P = b7 ^ aI
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(z)%32))&g)+uint32(_consts[22])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(A)%32))&g)+uint32(_consts[23])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(B)%32))&g)+uint32(_consts[24])))
	cb = *(*int32)(unsafe.Add(a, uint32(P&C<<(uint(D)%32))+uint32(_consts[25])))
	aL = b8 ^ (b9 ^ (ca ^ cb))
	cc = *(*int32)(unsafe.Add(a, uint32(u+12)))
	Q = cc ^ aH
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(z)%32))&g)+uint32(_consts[22])))
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(A)%32))&g)+uint32(_consts[23])))
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(B)%32))&g)+uint32(_consts[24])))
	cg = *(*int32)(unsafe.Add(a, uint32(Q&C<<(uint(D)%32))+uint32(_consts[25])))
	aM = cd ^ (ce ^ (cf ^ cg))
	ch = *(*int32)(unsafe.Add(a, uint32(u+8)))
	R = ch ^ aF
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(z)%32))&g)+uint32(_consts[22])))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(A)%32))&g)+uint32(_consts[23])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(B)%32))&g)+uint32(_consts[24])))
	cl = *(*int32)(unsafe.Add(a, uint32(R&C<<(uint(D)%32))+uint32(_consts[25])))
	aN = ci ^ (cj ^ (ck ^ cl))
	cm = *(*int32)(unsafe.Add(a, uint32(u+4)))
	S = cm ^ aG
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(z)%32))&g)+uint32(_consts[22])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(A)%32))&g)+uint32(_consts[23])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(B)%32))&g)+uint32(_consts[24])))
	cq = *(*int32)(unsafe.Add(a, uint32(S&C<<(uint(D)%32))+uint32(_consts[25])))
	aO = cn ^ (co ^ (cp ^ cq))
	aP = aJ - 1
	if aP != 0 {
		aE = aK
		u = u + 20
		aF = aN
		aG = aO
		aH = aM
		aI = aL
		aJ = aP
		goto S
	}
	aQ = 20
	aR = aK
	v = t + ad*aQ - aQ
	aS = aN
	aT = aO
	aU = aM
	aV = aL
T:
	cr = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	aW = cv ^ aR
	c = 8
	d = 255
	e = 2
	cw = *(*int32)(unsafe.Add(a, uint32(aW&d<<(uint(e)%32))+uint32(_consts[21])))
	aX = int32(uint32(aW)>>(uint(c)%32)) ^ cw
	cx = *(*int32)(unsafe.Add(a, uint32(aX&d<<(uint(e)%32))+uint32(_consts[21])))
	aY = int32(uint32(aX)>>(uint(c)%32)) ^ cx
	cy = *(*int32)(unsafe.Add(a, uint32(aY&d<<(uint(e)%32))+uint32(_consts[21])))
	aZ = int32(uint32(aY)>>(uint(c)%32)) ^ cy
	cz = *(*int32)(unsafe.Add(a, uint32(aZ&d<<(uint(e)%32))+uint32(_consts[21])))
	a0 = cu ^ (cz ^ aT) ^ int32(uint32(aZ)>>(uint(c)%32))
	cA = *(*int32)(unsafe.Add(a, uint32(a0&d<<(uint(e)%32))+uint32(_consts[21])))
	a1 = int32(uint32(a0)>>(uint(c)%32)) ^ cA
	cB = *(*int32)(unsafe.Add(a, uint32(a1&d<<(uint(e)%32))+uint32(_consts[21])))
	a2 = int32(uint32(a1)>>(uint(c)%32)) ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(a2&d<<(uint(e)%32))+uint32(_consts[21])))
	a3 = int32(uint32(a2)>>(uint(c)%32)) ^ cC
	cD = *(*int32)(unsafe.Add(a, uint32(a3&d<<(uint(e)%32))+uint32(_consts[21])))
	a4 = ct ^ (cD ^ aS) ^ int32(uint32(a3)>>(uint(c)%32))
	cE = *(*int32)(unsafe.Add(a, uint32(a4&d<<(uint(e)%32))+uint32(_consts[21])))
	a5 = int32(uint32(a4)>>(uint(c)%32)) ^ cE
	cF = *(*int32)(unsafe.Add(a, uint32(a5&d<<(uint(e)%32))+uint32(_consts[21])))
	a6 = int32(uint32(a5)>>(uint(c)%32)) ^ cF
	cG = *(*int32)(unsafe.Add(a, uint32(a6&d<<(uint(e)%32))+uint32(_consts[21])))
	a7 = int32(uint32(a6)>>(uint(c)%32)) ^ cG
	cH = *(*int32)(unsafe.Add(a, uint32(a7&d<<(uint(e)%32))+uint32(_consts[21])))
	a8 = cs ^ (cH ^ aU) ^ int32(uint32(a7)>>(uint(c)%32))
	cI = *(*int32)(unsafe.Add(a, uint32(a8&d<<(uint(e)%32))+uint32(_consts[21])))
	a9 = int32(uint32(a8)>>(uint(c)%32)) ^ cI
	cJ = *(*int32)(unsafe.Add(a, uint32(a9&d<<(uint(e)%32))+uint32(_consts[21])))
	ba = int32(uint32(a9)>>(uint(c)%32)) ^ cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ba&d<<(uint(e)%32))+uint32(_consts[21])))
	bb = int32(uint32(ba)>>(uint(c)%32)) ^ cK
	cL = *(*int32)(unsafe.Add(a, uint32(bb&d<<(uint(e)%32))+uint32(_consts[21])))
	bc = cr ^ (cL ^ aV) ^ int32(uint32(bb)>>(uint(c)%32))
	cM = *(*int32)(unsafe.Add(a, uint32(bc&d<<(uint(e)%32))+uint32(_consts[21])))
	bd = int32(uint32(bc)>>(uint(c)%32)) ^ cM
	cN = *(*int32)(unsafe.Add(a, uint32(bd&d<<(uint(e)%32))+uint32(_consts[21])))
	be = int32(uint32(bd)>>(uint(c)%32)) ^ cN
	cO = *(*int32)(unsafe.Add(a, uint32(be&d<<(uint(e)%32))+uint32(_consts[21])))
	bf = int32(uint32(be)>>(uint(c)%32)) ^ cO
	cP = *(*int32)(unsafe.Add(a, uint32(bf&d<<(uint(e)%32))+uint32(_consts[21])))
	ae = int32(uint32(bf)>>(uint(c)%32)) ^ cP
	af = v + 20
	T = y + ad*-20
	goto M
d:
	x = Z
	t = av
	y = aw
	goto c
e:
	x = ab
	t = ax
	y = ay
	goto c
f:
	x = ac
	t = aA
	y = aB
	goto c
R:
	aR = x
	v = t
	aS = k
	aT = k
	aU = k
	aV = k
	goto T
N:
	ag = ae
	i = af
	bg = T
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	o = 255
	l = 2
	cR = *(*int32)(unsafe.Add(a, uint32((cQ^ag)&o<<(uint(l)%32))+uint32(_consts[21])))
	j = 8
	bh = cR ^ int32(uint32(ag)>>(uint(j)%32))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	cT = *(*int32)(unsafe.Add(a, uint32((cS^bh)&o<<(uint(l)%32))+uint32(_consts[21])))
	bi = int32(uint32(bh)>>(uint(j)%32)) ^ cT
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	cV = *(*int32)(unsafe.Add(a, uint32((cU^bi)&o<<(uint(l)%32))+uint32(_consts[21])))
	bj = int32(uint32(bi)>>(uint(j)%32)) ^ cV
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	cX = *(*int32)(unsafe.Add(a, uint32((cW^bj)&o<<(uint(l)%32))+uint32(_consts[21])))
	bk = int32(uint32(bj)>>(uint(j)%32)) ^ cX
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	cZ = *(*int32)(unsafe.Add(a, uint32((cY^bk)&o<<(uint(l)%32))+uint32(_consts[21])))
	bl = int32(uint32(bk)>>(uint(j)%32)) ^ cZ
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	c1 = *(*int32)(unsafe.Add(a, uint32((c0^bl)&o<<(uint(l)%32))+uint32(_consts[21])))
	bm = int32(uint32(bl)>>(uint(j)%32)) ^ c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	c3 = *(*int32)(unsafe.Add(a, uint32((c2^bm)&o<<(uint(l)%32))+uint32(_consts[21])))
	bn = int32(uint32(bm)>>(uint(j)%32)) ^ c3
	bo = 7
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bo))))
	c5 = *(*int32)(unsafe.Add(a, uint32((c4^bn)&o<<(uint(l)%32))+uint32(_consts[21])))
	bp = int32(uint32(bn)>>(uint(j)%32)) ^ c5
	bq = i + j
	ah = bg - j
	if uint32(bo) < uint32(ah) {
		ag = bp
		i = bq
		bg = ah
		goto U
	}
	U = bp
	p = bq
	q = ah
	goto O
q:
	if E != 0 {
		goto v
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dm == 2 {
		bv = f
		goto B
	}
	goto r
s:
	bu = 2
	m.StepsLeft = b - 1
	Fn1371(m, f, bu)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		F = f
		G = n
		H = E
		I = bu
		goto b
	}
	goto t
u:
	m.StepsLeft = b
	return n
w:
	dr = *(*int32)(unsafe.Add(a, _consts[18]))
	V = dr
	goto x
y:
	m.StepsLeft = b - 1
	Fn2345(m, V, 16862125, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		F = V
		G = n
		H = E
		I = 3
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dw = *(*int32)(unsafe.Add(a, _consts[26]))
	ao = dw
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16872958, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		F = ao
		G = n
		H = E
		I = 4
		goto b
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1428(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, F, G, H, I, J, d, K, L, N, O, P, Q, b, e, j int32
	var p, q, r, R, S, T, U, V, W, X, k, Y, Z, s, t, u int32
	var v, aa, w, i, f, l, ab, x, y, ac, ad, n, ae, af, ag, z int32
	var o, ah, ai, A, aj, ak, B, C, D, E, al, am, an, ao, ap, aq int32
	var g, ar, as, at int32
	h = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	b = l0
	e = l1
	j = h
	p = h
	q = h
	r = h
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	k = h
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	i = p
	f = q
	l = r
h:
	ab = m.G1
	x = 0
	if base.B2i32(ab == x)|base.B2i32(k == x) != 0 {
		goto i
	}
	n = j
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	o = l
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
a:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 24
	J = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = K
	e = L
	j = Q
	p = N
	q = O
	r = P
	goto d
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = E
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 24
	m.StepsLeft = c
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
	Z = m.G0
	s = Z - 16
	m.G0 = s
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = 0
	v = base.B2i32(t&8192 == u)
	if v == u {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
	w = aa
r:
	i = w
	f = s
	l = v
	goto h
q:
	w = int32(uint32(t)>>15) & 127
	goto r
i:
	y = 1
	m.StepsLeft = c - 1
	ac = Fn1429(m, b, y)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == y {
		C = j
		D = l
		E = 0
		goto b
	}
	n = ac
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if af&32 != 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+20)))
	z = ag
t:
	*(*int32)(unsafe.Add(a, uint32(z+i<<2))) = e
	o = base.B2i32(e == 0)
	goto l
s:
	z = b + 12
	goto t
m:
	if o != 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = c - 1
	Fn2819(m, n, e)
	a = m.M
	c = m.StepsLeft
	A = 1
	aj = m.G1
	if aj == A {
		C = n
		D = o
		E = A
		goto b
	}
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B&8192 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = i + 1
v:
	m.G0 = f + 16
	m.StepsLeft = c
	return b
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = i<<15 + 32768 | B&-4161537
	goto v
}
func Fn1471(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, P, Q, R, S, T, h, U, V, W, X, d, A, B, t, Y int32
	var Z, aa, ab, ac, ad, ae, f, af, C, ag, D, ah, i, e, ai, E int32
	var aj, ak, c, al, F, am, an, G, j, u, ao, H, ap, aq, I, k int32
	var l, ar, J, K, v, w, as, at, au, x, av, L, y, aw, N, z int32
	var ax, ay, az, O, aA, n, o, p, q, r, aB, aC, aD, aE, aF, aG int32
	var s, aH, aI, aJ int32
	g = 0
	P = m.G1
	if P == 2 {
		goto b
	}
	d = l0
	A = g
	B = g
	t = g
c:
	Y = m.G1
	if Y == 2 {
		goto d
	}
	f = g
e:
	af = m.G1
	if af == 0 {
		goto f
	}
	i = A
	e = B
g:
	ai = m.G1
	E = 0
	if base.B2i32(ai == E)|base.B2i32(f == E) != 0 {
		goto h
	}
	c = i
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	j = d
	u = t
k:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	k = j
	l = u
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	v = k
	w = e
q:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
	x = v
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	L = x
	y = w
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	z = L
w:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
	O = z
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = U
	A = X
	B = V
	t = W
	goto c
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = r
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	m.StepsLeft = b
	return 0
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	f = ae
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&8192 != 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	D = ag
B:
	ah = *(*int32)(unsafe.Add(a, _consts[27]))
	i = ah
	e = D
	goto g
A:
	D = int32(uint32(C)>>15) & 127
	goto B
h:
	m.StepsLeft = b - 1
	aj = Fn1414(m, i, e)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		n = d
		o = i
		p = e
		q = t
		r = 0
		goto a
	}
	c = aj
	goto i
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	am = base.B2i32(F&32 == 0)
	if F&32 == 0 {
		goto C
	}
	G = d + 12
D:
	j = G
	u = am
	goto k
C:
	an = *(*int32)(unsafe.Add(a, uint32(d+20)))
	G = an
	goto D
l:
	m.StepsLeft = b - 1
	Fn1418(m, c, 0, e, j, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	ap = m.G1
	if ap == H {
		n = j
		o = c
		p = e
		q = u
		r = H
		goto a
	}
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	k = I
	l = base.B2i32(I&8192 == 0)
	goto o
p:
	if l != 0 {
		L = k
		y = e
		goto u
	}
	J = e << 15
	K = J | k&-4161537
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	v = K
	w = J
	goto q
r:
	m.StepsLeft = b - 1
	at = Fn1468(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		n = v
		o = c
		p = w
		q = l
		r = 2
		goto a
	}
	x = at
	goto s
t:
	m.StepsLeft = b
	return x
v:
	N = c + 12
	*(*int32)(unsafe.Add(a, uint32(N))) = y
	z = N
	goto w
x:
	m.StepsLeft = b - 1
	ay = Fn1468(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		n = z
		o = c
		p = y
		q = l
		r = 3
		goto a
	}
	O = ay
	goto y
z:
	m.StepsLeft = b
	return O
}
func Fn1479(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, O, P, Q, R, S, e, T, U, V, W, X, Y, d, i, w int32
	var x, j, k, Z, aa, ab, ac, ad, ae, af, l, ag, y, z, n, f int32
	var ah, A, ai, aj, b, ak, o, B, al, C, p, q, r, am, D, an int32
	var E, ao, ap, F, G, s, t, u, v, aq, H, ar, as, at, I, J int32
	var K, L, N, au, av, aw, ax, ay, az, g, aA, aB, aC int32
	h = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	d = l0
	i = l1
	w = h
	x = h
	j = h
	k = h
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	l = h
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	n = w
	f = x
h:
	ah = m.G1
	A = 0
	if base.B2i32(ah == A)|base.B2i32(l == A) != 0 {
		goto i
	}
	b = i
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	p = n
	q = j
	r = k
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	s = b
	t = p
	u = q
	v = r
n:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
p:
	as = m.G1
	if as == 0 {
		goto q
	}
a:
	at = m.G1
	if at == 0 {
		goto r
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
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = T
	i = Y
	w = U
	x = V
	j = W
	k = X
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = N
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = L
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 24
	m.StepsLeft = c
	return 0
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	l = af
	goto f
g:
	y = m.G0
	z = y - 16
	m.G0 = z
	n = y
	f = z
	goto h
i:
	m.StepsLeft = c - 1
	ai = Fn4447(m, i, 7, 16780924, 3361)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		I = i
		J = n
		K = j
		L = k
		N = 0
		goto b
	}
	b = ai
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	B = o & 8192
	if B != 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+12)))
	C = al
t:
	p = base.B2i32(C <= 0)
	q = o
	r = B
	goto l
s:
	C = int32(uint32(o)>>15) & 127
	goto t
m:
	if p != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&8192 != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+12)))
	E = an
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	if r != 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ap = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = ao
	G = ap
x:
	s = base.B2i32(d == b)
	t = E
	u = G
	v = F
	goto n
u:
	E = int32(uint32(D)>>15) & 127
	goto v
w:
	F = b + 12
	G = int32(uint32(q)>>15) & 127
	goto x
o:
	m.StepsLeft = c - 1
	Fn1480(m, d, t, 0, v, u, s)
	a = m.M
	c = m.StepsLeft
	H = 1
	ar = m.G1
	if ar == H {
		I = s
		J = t
		K = u
		L = v
		N = H
		goto b
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto a
r:
	m.G0 = f + 16
	m.StepsLeft = c
	return d
}
func Fn1506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, L, N, O, P, Q, f, R, S, T, U, V, g, i, d, z int32
	var A, W, X, Y, Z, aa, ab, ac, j, ad, B, ae, C, af, k, e int32
	var ag, D, ah, ai, c, aj, ak, al, E, l, am, F, an, ao, G, r int32
	var ap, H, s, n, I, o, aq, ar, p, as, at, au, t, av, J, K int32
	var aw, u, v, w, x, y, ax, ay, az, aA, aB, aC, h, aD, aE, aF int32
	q = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	g = l0
	i = l1
	d = l2
	z = q
	A = q
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	j = q
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	k = z
	e = A
g:
	ag = m.G1
	D = 0
	if base.B2i32(ag == D)|base.B2i32(j == D) != 0 {
		goto h
	}
	c = k
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	l = d
k:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	r = l
o:
	ap = m.G1
	if r != 0 {
		goto p
	}
	H = 1
q:
	if H != 0 {
		goto r
	}
	K = c
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 20
	Q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = R
	i = V
	d = S
	z = T
	A = U
	goto c
a:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = y
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
	m.StepsLeft = b
	return 0
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	j = ac
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&8192 != 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	C = ae
v:
	af = *(*int32)(unsafe.Add(a, _consts[27]))
	k = af
	e = C
	goto g
u:
	C = int32(uint32(B)>>15) & 127
	goto v
h:
	m.StepsLeft = b - 1
	ah = Fn1414(m, k, e)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = g
		v = i
		w = d
		x = k
		y = 0
		goto a
	}
	c = ah
	goto i
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ak&32 != 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+20)))
	E = al
x:
	l = E
	goto k
w:
	E = d + 12
	goto x
l:
	m.StepsLeft = b - 1
	Fn1418(m, c, 0, e, l, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	an = m.G1
	if an == F {
		u = g
		v = i
		w = l
		x = c
		y = F
		goto a
	}
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&8192 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
z:
	r = base.B2i32(g <= 0)
	goto o
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = G&-4161537 | e<<15
	goto z
p:
	H = ap
	goto q
r:
	s = g
	n = i
	I = r
	o = c
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = m.G1
	if aq == 0 {
		goto B
	}
	p = I
C:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	t = o
E:
	av = m.G1
	if av == 0 {
		goto F
	}
G:
	K = t
	goto s
B:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	p = ar
	goto C
D:
	m.StepsLeft = b - 1
	at = Fn1540(m, o, p)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		u = s
		v = n
		w = p
		x = o
		y = 2
		goto a
	}
	t = at
	goto E
F:
	J = s - 1
	if J != 0 {
		s = J
		n = n + 4
		I = p
		o = t
		goto A
	}
	goto G
t:
	m.StepsLeft = b
	return K
}
func Fn1532(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aC, aD, aE, aF, aG, o, aH, aI, aJ, aK, i, ad, ae, G, aL int32
	var aM, aN, aO, aP, aQ, aR, j, aS, aT, H, af, aU, I, ag, aV, aW int32
	var p, d, aX, aY, J, ah, aZ, ai, a0, a1, q, aj, ak, a2, al, k int32
	var r, a3, am, s, a4, a5, a6, a7, a8, e, a9, ba, bb, bc, bd, be int32
	var t, K, L, N, O, an, bf, bg, bh, bi, bj, bk, bl, ao, bm, bn int32
	var P, bo, ap, bp, bq, aq, br, bs, bt, bu, bv, bw, bx, f, by, bz int32
	var bA, ar, bB, Q, bC, c, u, v, bD, R, S, w, T, bE, as, bF int32
	var at, bG, bH, au, x, y, bI, U, bJ, bK, bL, bM, bN, g, bO, bP int32
	var bQ, bR, bS, bT, V, W, X, Y, av, aw, bU, bV, bW, bX, bY, bZ int32
	var b0, ax, b1, b2, Z, ay, aa, ab, b3, az, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, h, cd, ce, cf, cg, ac, aA, aB, ch, l, z, A, ci int32
	var cj, ck, B, C, D, E, cl, cm, cn, co, cp, cq, F, cr, cs, ct int32
	_ = b4
	n = 0
	aC = m.G1
	if aC == 2 {
		goto e
	}
	i = l0
	ad = n
	ae = n
	G = n
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	j = n
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	p = ad
	d = ae
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	k = p
	r = G
l:
	a3 = m.G1
	am = 0
	if base.B2i32(a3 == am)|base.B2i32(j == am) != 0 {
		goto m
	}
	Q = i
n:
	bC = m.G1
	if bC == 0 {
		ac = Q
		aA = k
		aB = r
		goto o
	}
	c = Q
	u = k
	v = r
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	w = u
	T = v
r:
	bE = m.G1
	if w != 0 {
		goto s
	}
	as = 1
t:
	if as != 0 {
		goto u
	}
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	x = w
	y = T
x:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	ac = c
	aA = x
	aB = y
o:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	l = ac
	z = aA
	A = aB
b:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	ck = m.G1
	if ck == 0 {
		goto D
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
	o = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = aH
	ad = aK
	ae = aI
	G = aJ
	goto f
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = E
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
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
	j = aR
	goto h
i:
	aT = m.G0
	H = 16
	af = aT - H
	m.G0 = af
	aU = m.G0
	I = aU - H
	m.G0 = I
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ag
	aV = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	aW = Fn6941(m, aV)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + H
	p = base.B2i32(aW != 0)
	d = af
	goto j
k:
	if p != 0 {
		c = i
		u = p
		v = G
		goto p
	}
	aY = m.G0
	J = aY - 16
	m.G0 = J
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ah
	aZ = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	m.StepsLeft = b - 1
	ai = Fn6958(m, aZ)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto E
	}
	q = 0
F:
	m.G0 = J + 16
	aj = 0
	ak = base.B2i32(q&1 == aj)
	if ak == aj {
		goto G
	}
	m.StepsLeft = b - 1
	a2 = Fn6298(m, q)
	a = m.M
	b = m.StepsLeft
	al = a2
H:
	k = al
	r = ak
	goto l
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	q = a1
	goto F
G:
	al = q<<8 | 14
	goto H
m:
	s = 0
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	t = i
	K = k
	L = s
	N = s
	O = 949
	an = s
J:
	bf = m.G1
	if bf == 2 {
		goto K
	}
	ao = s
L:
	bm = m.G1
	if bm == 0 {
		goto M
	}
	P = an
N:
	bo = m.G1
	ap = 0
	if base.B2i32(bo == ap)|base.B2i32(ao == ap) != 0 {
		goto O
	}
	aq = t
P:
	br = m.G1
	if br == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		B = i
		C = k
		D = r
		E = 0
		goto a
	}
	Q = ar
	goto n
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	be = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = a9
	K = ba
	L = bb
	N = bc
	O = bd
	an = be
	goto J
R:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	ar = 0
	goto c
K:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ao = bl
	goto L
M:
	m.StepsLeft = b - 1
	bn = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	P = bn
	goto N
O:
	m.StepsLeft = b - 1
	bp = Fn2194(m, t, K, L, N, O, P)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto R
	}
	aq = bp
	goto P
Q:
	ar = aq
	goto c
q:
	if c == 0 {
		l = c
		z = u
		A = v
		goto b
	}
	if c&3 != 0 {
		l = c
		z = u
		A = v
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = R & 2048
	if S != 0 {
		l = c
		z = R
		A = S
		goto b
	}
	w = base.B2i32(R&16415 != 16389)
	T = S
	goto r
s:
	as = bE
	goto t
u:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 1) != 0 {
		goto S
	}
T:
	goto v
S:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	at = 1
	bG = m.G1
	if bG == at {
		B = c
		C = w
		D = T
		E = at
		goto a
	}
	goto T
w:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	au = d + 4
	x = au
	y = au
	goto x
y:
	U = 0
	bJ = m.G1
	if bJ == 2 {
		goto U
	}
	V = 1060
	W = x
	X = 1059
	Y = y
	av = U
	aw = U
V:
	bU = m.G1
	if bU == 2 {
		goto W
	}
	ax = U
X:
	b1 = m.G1
	if b1 == 0 {
		goto Y
	}
	aa = av
	ab = aw
Z:
	b3 = m.G1
	az = 0
	if base.B2i32(b3 == az)|base.B2i32(ax == az) != 0 {
		goto aa
	}
ab:
	b6 = m.G1
	if b6 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		B = c
		C = x
		D = y
		E = 2
		goto a
	}
	goto z
U:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	V = bO
	W = bP
	X = bQ
	Y = bR
	av = bT
	aw = bS
	goto V
ad:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aa
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	goto d
W:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ax = b0
	goto X
Y:
	b2 = m.G0
	Z = b2 - 16
	m.G0 = Z
	ay = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ay
	aa = ay
	ab = Z
	goto Z
aa:
	m.StepsLeft = b - 1
	b4 = Fn2501(m, aa, V, W, X, Y)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ad
	}
	goto ab
ac:
	m.G0 = ab + 16
	goto d
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return ac
B:
	m.StepsLeft = b - 1
	Fn2455(m, l)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		B = l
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
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, T, U, V, W, X, i, Y, Z, aa, ab, e, d, c, B, ac int32
	var ad, ae, af, ag, ah, ai, j, aj, k, ak, C, g, D, al, am, E int32
	var an, ao, F, f, ap, G, aq, ar, H, l, t, I, J, as, n, K int32
	var o, h, p, at, q, au, av, L, aw, N, O, u, ax, v, P, Q int32
	var R, ay, S, az, aA, w, x, y, z, A, aB, aC, aD, aE, aF, aG int32
	var r, aH, aI, aJ int32
	s = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	e = l0
	d = l1
	c = l2
	B = s
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	j = s
f:
	aj = m.G1
	if aj != 0 {
		goto g
	}
	k = base.B2i32(e <= 0)
h:
	ak = m.G1
	if ak != 0 {
		goto i
	}
	if k != 0 {
		v = e
		P = d
		Q = c
		R = k
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	g = C
	D = base.B2i32(C&1 == 0)
k:
	al = m.G1
	if D|al == 0 {
		goto l
	}
	am = m.G1
	E = 0
	if base.B2i32(am == E)|base.B2i32(j == E) != 0 {
		goto m
	}
	F = g
n:
	f = F
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	o = e
	h = c
	p = f
q:
	at = m.G1
	if at == 0 {
		goto r
	}
	q = d
s:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	N = h
u:
	O = q
	u = N
v:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	v = o
	P = O
	Q = u
	R = p
j:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = Y
	d = Z
	c = aa
	B = ab
	goto d
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = A
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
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
	j = ai
	goto f
g:
	k = B
	goto h
i:
	g = k
	D = s
	goto k
l:
	f = g >> 1
	goto o
m:
	m.StepsLeft = b - 1
	an = Fn4254(m, g)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		w = e
		x = d
		y = c
		z = g
		A = 0
		goto a
	}
	F = an
	goto n
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&8192 != 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	H = aq
	l = ar
B:
	t = 2
	if l == 0 {
		n = t
		goto b
	}
	if f < 0 {
		goto C
	}
	if l <= f {
		n = t
		goto b
	}
	J = f
D:
	as = *(*int32)(unsafe.Add(a, uint32(H+J<<2)))
	n = as
b:
	K = e - 1
	o = K
	h = n
	p = base.B2i32(K == 0)
	goto q
A:
	H = c + 12
	l = int32(uint32(G)>>15) & 127
	goto B
C:
	I = f + l
	if 0 <= I {
		J = I
		goto D
	}
	n = t
	goto b
r:
	if p != 0 {
		O = d
		u = h
		goto v
	}
	q = d + 4
	goto s
t:
	m.StepsLeft = b - 1
	av = Fn4473(m, o, q, h)
	a = m.M
	b = m.StepsLeft
	L = 1
	aw = m.G1
	if aw == L {
		w = o
		x = q
		y = h
		z = p
		A = L
		goto a
	}
	N = av
	goto u
w:
	m.StepsLeft = b
	return u
x:
	S = 1
	m.StepsLeft = b - 1
	Fn6954(m, v, S, -1)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == S {
		w = v
		x = P
		y = Q
		z = R
		A = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, aN, K, f, n int32
	var ac, o, p, aO, aP, aQ, aR, aS, aT, aU, h, aV, aW, q, r, c int32
	var aX, ad, L, aY, aZ, a0, a1, a2, ae, a3, a4, s, af, a5, a6, a7 int32
	var a8, a9, ba, bb, ag, bc, ah, d, ai, bd, be, bf, aj, bg, bh, N int32
	var bi, ak, bj, bk, bl, bm, bn, bo, bp, al, bq, br, bs, am, bt, an int32
	var bu, bv, t, bw, O, bx, by, bz, bA, bB, P, bC, bD, bE, u, ao int32
	var Q, bF, bG, bH, bI, bJ, bK, bL, v, bM, bN, ap, i, bO, aq, bP int32
	var bQ, j, bR, w, bS, x, bT, bU, bV, y, bW, ar, bX, bY, z, bZ int32
	var b0, b1, R, b2, b3, b4, S, T, U, b5, b6, b7, b8, b9, ca, V int32
	var cb, cc, cd, as, ce, cf, W, at, cg, ch, au, av, ci, A, B, C int32
	var cj, ck, cl, k, cm, X, cn, co, D, cp, aw, cq, cr, cs, ct, cu int32
	var ax, cv, cw, Y, ay, cx, cy, cz, cA, cB, cC, cD, az, cE, cF, Z int32
	var cG, aa, ab, cH, aA, cI, cJ, cK, cL, cM, cN, cO, cP, aB, cQ, cR int32
	var cS, cT, cU, E, cV, aC, F, G, H, I, J, cW, cX, cY, cZ, c0 int32
	var c1, g, c2, c3, c4 int32
	l = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	K = l0
	f = l1
	n = l2
	ac = l
	o = l
	p = l
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	h = l
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	r = K
	c = ac
m:
	aX = m.G1
	ad = 0
	if base.B2i32(aX == ad)|base.B2i32(h == ad) != 0 {
		goto n
	}
	an = r
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	t = an
q:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	A = t
	B = o
	C = p
u:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	k = A
w:
	cm = m.G1
	if cm != 0 {
		goto x
	}
	X = base.B2i32(n == 0)
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	D = k
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
	E = D
c:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = aI
	f = aN
	n = aJ
	ac = aK
	o = aL
	p = aM
	goto i
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = J
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	m.StepsLeft = b
	return 0
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	h = aU
	goto k
l:
	aW = m.G0
	q = aW - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	r = q + 12
	c = q
	goto m
n:
	L = 0
	aY = m.G1
	if aY == 2 {
		goto F
	}
	s = r
	af = L
G:
	a5 = m.G1
	if a5 == 2 {
		goto H
	}
	ag = L
I:
	bc = m.G1
	if bc == 0 {
		goto J
	}
	d = af
	ai = L
K:
	bd = m.G1
	if bd == 0 {
		goto L
	}
M:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(ag == aj) != 0 {
		goto N
	}
	N = d
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
Q:
	ak = N
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bt = m.G1
	if bt == 1 {
		F = r
		G = f
		H = o
		I = p
		J = 0
		goto a
	}
	an = am
	goto o
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	s = a3
	af = a4
	goto G
T:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(al))) = s
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = d
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	am = 0
	goto d
H:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ag = bb
	goto I
J:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	d = ah
	ai = base.B2i32(ah == 0)
	goto K
L:
	if ai != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if be&31 == 5 {
		ak = d
		goto R
	}
e:
	goto M
N:
	m.StepsLeft = b - 1
	bg = Fn4447(m, d, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto T
	}
	N = bg
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(s))) = N
	goto Q
S:
	am = ak
	goto d
p:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = bv
	goto q
r:
	O = 0
	bx = m.G1
	if bx == 2 {
		goto U
	}
	u = t
	ao = O
	Q = O
V:
	bF = m.G1
	if bF == 2 {
		goto W
	}
	v = O
X:
	bM = m.G1
	if bM == 0 {
		goto Y
	}
	i = ao
Z:
	bO = m.G1
	aq = 0
	if base.B2i32(bO == aq)|base.B2i32(v == aq) != 0 {
		goto aa
	}
	j = u
ab:
	bR = m.G1
	if bR != 0 {
		goto ac
	}
	w = base.B2i32(j == -1)
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
	y = j
af:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(v == 1) != 0 {
		goto ag
	}
ah:
	bY = m.G1
	if bY == 0 {
		goto ai
	}
	z = y
f:
	bZ = m.G1
	if bZ == 0 {
		goto aj
	}
	R = z
ak:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(v == 2) != 0 {
		goto al
	}
am:
	b4 = m.G1
	if b4 == 0 {
		goto an
	}
g:
	as = 1
	ce = m.G1
	if ce == as {
		F = t
		G = f
		H = o
		I = p
		J = as
		goto a
	}
	goto s
U:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 12
	bB = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	bD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	u = bC
	ao = bE
	Q = bD
	goto V
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = U
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(V))) = S
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = T
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	goto g
W:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	v = bL
	goto X
Y:
	bN = m.G0
	ap = bN - 16
	m.G0 = ap
	i = ap
	goto Z
aa:
	m.StepsLeft = b - 1
	bP = Fn1919(m, u)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		S = u
		T = Q
		U = 0
		goto b
	}
	j = bP
	goto ab
ac:
	w = Q
	goto ad
ae:
	if w != 0 {
		bV = *(*int32)(unsafe.Add(a, _consts[28]))
		y = bV
		goto af
	}
	if 3 <= uint32(j) {
		goto ao
	}
ap:
	m.G0 = i + 16
	goto g
ao:
	m.StepsLeft = b - 1
	x = Fn1926(m, j)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if bT != 1 {
		z = x
		goto f
	}
	m.StepsLeft = b - 1
	bU = Fn1916(m, x)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		z = x
		goto f
	}
	goto ap
ag:
	m.StepsLeft = b - 1
	Fn2345(m, y, 16795006, 0)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bX = m.G1
	if bX == ar {
		S = y
		T = w
		U = ar
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	b0 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	b1 = *(*int32)(unsafe.Add(a, _consts[29]))
	R = b1
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, R, 16808549, i)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		S = R
		T = w
		U = 2
		goto b
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = W + 16
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if cg&32 != 0 {
		goto aq
	}
	au = at
ar:
	if n != 0 {
		goto as
	}
	av = c + 8
at:
	ci = *(*int32)(unsafe.Add(a, uint32(W+12)))
	A = ci
	B = au
	C = av
	goto u
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(at)))
	au = ch
	goto ar
as:
	av = 0
	goto at
v:
	m.StepsLeft = b - 1
	ck = Fn1633(m, B, A, C, 0, f, 7)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		F = A
		G = f
		H = B
		I = C
		J = 2
		goto a
	}
	k = ck
	goto w
x:
	X = f
	goto y
z:
	if X != 0 {
		E = k
		goto c
	}
	if k != 2 {
		E = k
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = co
	goto A
B:
	aw = 0
	cq = m.G1
	if cq == 2 {
		goto au
	}
	Y = D
	ay = aw
av:
	cx = m.G1
	if cx == 2 {
		goto aw
	}
	az = aw
ax:
	cE = m.G1
	if cE == 0 {
		goto ay
	}
	aa = Y
	ab = ay
az:
	cH = m.G1
	aA = 0
	if base.B2i32(cH == aA)|base.B2i32(az == aA) != 0 {
		goto aA
	}
aB:
	cJ = m.G1
	if cJ == 0 {
		goto aC
	}
aD:
	cT = m.G1
	if cT == 1 {
		F = D
		G = X
		H = B
		I = C
		J = 3
		goto a
	}
	goto C
au:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(ax)))
	cw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Y = cv
	ay = cw
	goto av
aE:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aa
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ab
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 8
	goto aD
aw:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	az = cD
	goto ax
ay:
	cF = m.G0
	Z = cF - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = cG
	ab = Z
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2345(m, aa, 16957545, ab)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = c + 16
	if E == 2 {
		goto aF
	}
	aC = E
aG:
	m.StepsLeft = b
	return aC
aF:
	aC = 1
	goto aG
}
func Fn1652(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, V, W, X, Y, Z, f, aa, ab, ac, g, r, A, ad, ae, af int32
	var ag, ah, ai, aj, k, ak, al, B, s, h, am, C, l, t, D, E int32
	var F, G, H, I, u, an, J, ao, ap, n, aq, ar, K, as, o, at int32
	var au, av, i, aw, L, N, e, ax, v, w, ay, az, aA, aB, aC, aD int32
	var j, aE, aF, aG int32
	var O, aH, aI, P, Q, x, b, R, p, S, aJ, y, q float64
	var d, T, U int64
	z = 0
	O = float64(0)
	V = m.G1
	if V == 2 {
		goto d
	}
	g = l0
	r = l1
	A = z
	P = O
	Q = O
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	k = z
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	s = r
	h = A
	b = P
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	u = s
	y = b
	q = Q
k:
	an = m.G1
	J = 0
	if base.B2i32(an == J)|base.B2i32(k == J) != 0 {
		goto l
	}
	n = u
m:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
	o = n
o:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
	i = o
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	N = i
s:
	e = N
a:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 28
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aI = *(*float64)(unsafe.Add(a, uint32(f)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aa
	r = ac
	A = ab
	P = aH
	Q = aI
	goto e
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = w
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = h
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 28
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
	k = aj
	goto g
h:
	al = m.G0
	B = al - 16
	m.G0 = B
	x = *(*float64)(unsafe.Add(a, uint32(r+12)))
	s = base.F64_eq(x, x)
	h = B
	b = x
	goto i
j:
	if s == 0 {
		goto u
	}
	if base.F64_eq(base.F64_abs(b), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	l = h + 8
	d = base.I64_reinterpret_f64(b)
	t = base.I32_wrap_i64(int64(uint64(d)>>52)) & 2047
	D = t - 1023
	if 1075 <= uint32(t) {
		goto w
	}
	if uint32(t) <= 1022 {
		goto x
	}
	T = base.I64_extend_i32_u(D)
	if d<<(uint(T)%64)&4503599627370495 == 0 {
		goto y
	}
	U = int64(-4503599627370496) >> (uint(T) % 64) & d
	*(*int64)(unsafe.Add(a, uint32(l))) = U
	R = base.F64_sub(b, base.F64_reinterpret_i64(U))
z:
	p = R
c:
	E = 0
	F = base.B2i32(g&1 == E)
	if F == E {
		goto A
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+8))
	u = F
	y = aJ
	q = p
	goto k
u:
	e = 2
	goto a
v:
	if base.F64_gt(b, float64(0)) != 0 {
		goto B
	}
	C = 3
C:
	e = C
	goto a
B:
	C = -1
	goto C
w:
	*(*float64)(unsafe.Add(a, uint32(l))) = b
	if base.B2i32(D == 1024)&base.B2i32(d&4503599627370495 != 0) != 0 {
		R = b
		goto z
	}
	p = base.F64_reinterpret_i64(d & int64(-9223372036854775807-1))
	goto c
x:
	*(*int64)(unsafe.Add(a, uint32(l))) = d & int64(-9223372036854775807-1)
	p = b
	goto c
y:
	*(*float64)(unsafe.Add(a, uint32(l))) = b
	p = base.F64_reinterpret_i64(d & int64(-9223372036854775807-1))
	goto c
A:
	G = 1
	S = base.F64_convert_i32_s(g >> (uint(G) % 32))
	if base.F64_gt(S, b) != 0 {
		goto D
	}
	H = G
E:
	if base.F64_gt(b, S) != 0 {
		goto F
	}
	I = H
G:
	e = I
	goto a
D:
	H = 3
	goto E
F:
	I = -1
	goto G
l:
	m.StepsLeft = c - 1
	ao = Fn1649(m, y)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = u
		w = 0
		goto b
	}
	n = ao
	goto m
n:
	m.StepsLeft = c - 1
	ar = Fn1619(m, n)
	a = m.M
	c = m.StepsLeft
	K = 1
	as = m.G1
	if as == K {
		v = n
		w = K
		goto b
	}
	o = ar
	goto o
p:
	m.StepsLeft = c - 1
	au = Fn1653(m, g, o)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == 1 {
		v = o
		w = 2
		goto b
	}
	i = au
	goto q
r:
	if base.F64_eq(q, float64(0)) != 0 {
		e = i
		goto a
	}
	if i != 1 {
		e = i
		goto a
	}
	if base.F64_lt(q, float64(0)) != 0 {
		goto H
	}
	L = -1
I:
	N = L
	goto s
H:
	L = 3
	goto I
t:
	m.G0 = h + 16
	m.StepsLeft = c
	return e
}
func Fn1684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, Y, Z, aa, ab, ac, p, ad, ae, af, ag, D, q, G, g, ah int32
	var ai, aj, ak, al, am, an, e, ao, H, ap, r, I, d, c, J, aq int32
	var s, ar, K, L, N, t, as, O, P, at, au, u, av, aw, Q, ax int32
	var E, ay, f, h, az, aA, aB, i, aC, R, S, v, w, T, aD, U int32
	var F, V, W, x, y, z, aE, aF, aG, A, aH, aI, aJ, X, aK, j int32
	var k, l, n, o, aL, aM, aN, aO, aP, aQ, B, aR, aS, aT int32
	C = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	D = l0
	q = l1
	G = C
	g = C
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	e = C
f:
	ao = m.G1
	H = 1
	ap = m.G1
	if ap != 0 {
		goto g
	}
	r = q & H
h:
	if r != 0 {
		goto i
	}
	I = H
j:
	if I != 0 {
		goto k
	}
	v = D
	w = q
	T = r
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	x = w
	y = T
	z = g
n:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 3) != 0 {
		goto o
	}
	A = v
p:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 4) != 0 {
		goto q
	}
	X = A
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+8))
	af = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+4))
	D = ad
	q = ag
	G = ae
	g = af
	goto d
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = o
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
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
	e = an
	goto f
g:
	r = G
	goto h
i:
	I = ao
	goto j
k:
	d = D
	c = q
	J = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = m.G1
	if aq != 0 {
		goto u
	}
	s = base.B2i32(c == 0)
v:
	ar = m.G1
	if ar == 0 {
		goto w
	}
	t = s
x:
	as = m.G1
	O = 0
	if base.B2i32(as == O)|base.B2i32(e == O) != 0 {
		goto y
	}
	u = d
z:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	E = u
B:
	ay = m.G1
	if ay == 0 {
		goto C
	}
	f = E
	h = t
b:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	i = c
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
	S = h
G:
	v = f
	w = i
	T = S
	goto l
u:
	s = J
	goto v
w:
	if s != 0 {
		f = d
		h = s
		goto b
	}
	K = c & 2
	if K != 0 {
		f = d
		h = K
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = base.B2i32(L&31 != 10)
	if L&31 != 10 {
		f = d
		h = N
		goto b
	}
	t = N
	goto x
y:
	P = 1
	m.StepsLeft = b - 1
	at = Fn1685(m, d, P, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == P {
		j = d
		k = c
		l = t
		n = g
		o = 0
		goto a
	}
	u = at
	goto z
A:
	m.StepsLeft = b - 1
	aw = Fn1619(m, u)
	a = m.M
	b = m.StepsLeft
	Q = 1
	ax = m.G1
	if ax == Q {
		j = u
		k = c
		l = t
		n = g
		o = Q
		goto a
	}
	E = aw
	goto B
C:
	m.StepsLeft = b
	return E
D:
	m.StepsLeft = b - 1
	aA = Fn4451(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		j = f
		k = c
		l = h
		n = g
		o = 2
		goto a
	}
	i = aA
	goto E
F:
	R = base.B2i32(i&1 == 0)
	if i&1 == 0 {
		d = f
		c = i
		J = R
		goto t
	}
	S = R
	goto G
m:
	U = w >> 1
	F = 31
	V = w >> (uint(F) % 32)
	W = U ^ V - V
	x = W & F
	y = int32(uint32(W) >> 5)
	z = int32(uint32(U^-1) >> (uint(F) % 32))
	goto n
o:
	m.StepsLeft = b - 1
	aF = Fn1678(m, v, z, y, x)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		j = v
		k = x
		l = y
		n = z
		o = 3
		goto a
	}
	A = aF
	goto p
q:
	m.StepsLeft = b - 1
	aI = Fn1619(m, A)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		j = A
		k = x
		l = y
		n = z
		o = 4
		goto a
	}
	X = aI
	goto r
s:
	m.StepsLeft = b
	return X
}
func Fn1686(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, X, Y, Z, aa, ab, q, ac, ad, ae, af, D, r, G, g, ag int32
	var ah, ai, aj, ak, al, am, e, an, H, ao, s, I, d, c, J, ap int32
	var t, aq, K, L, N, u, ar, O, P, as, at, v, au, av, Q, aw int32
	var E, ax, f, h, ay, az, aA, i, aB, R, S, w, j, T, aC, F int32
	var U, V, x, y, z, aD, aE, aF, A, aG, aH, aI, W, aJ, k, l int32
	var n, o, p, aK, aL, aM, aN, aO, aP, B, aQ, aR, aS int32
	C = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	D = l0
	r = l1
	G = C
	g = C
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	e = C
f:
	an = m.G1
	H = 1
	ao = m.G1
	if ao != 0 {
		goto g
	}
	s = r & H
h:
	if s != 0 {
		goto i
	}
	I = H
j:
	if I != 0 {
		goto k
	}
	w = D
	j = r
	T = s
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
	x = j
	y = T
	z = g
n:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 3) != 0 {
		goto o
	}
	A = w
p:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 4) != 0 {
		goto q
	}
	W = A
r:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	af = *(*int32)(unsafe.Add(a, uint32(q)+4))
	D = ac
	r = af
	G = ad
	g = ae
	goto d
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = p
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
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
	e = am
	goto f
g:
	s = G
	goto h
i:
	I = an
	goto j
k:
	d = D
	c = r
	J = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = m.G1
	if ap != 0 {
		goto u
	}
	t = base.B2i32(c == 0)
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	u = t
x:
	ar = m.G1
	O = 0
	if base.B2i32(ar == O)|base.B2i32(e == O) != 0 {
		goto y
	}
	v = d
z:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	E = v
B:
	ax = m.G1
	if ax == 0 {
		goto C
	}
	f = E
	h = u
b:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	i = c
E:
	aB = m.G1
	if aB == 0 {
		goto F
	}
	S = h
G:
	w = f
	j = i
	T = S
	goto l
u:
	t = J
	goto v
w:
	if t != 0 {
		f = d
		h = t
		goto b
	}
	K = c & 2
	if K != 0 {
		f = d
		h = K
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = base.B2i32(L&31 != 10)
	if L&31 != 10 {
		f = d
		h = N
		goto b
	}
	u = N
	goto x
y:
	P = 0
	m.StepsLeft = b - 1
	as = Fn1685(m, d, P, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		k = d
		l = c
		n = u
		o = g
		p = P
		goto a
	}
	v = as
	goto z
A:
	m.StepsLeft = b - 1
	av = Fn1619(m, v)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aw = m.G1
	if aw == Q {
		k = v
		l = c
		n = u
		o = g
		p = Q
		goto a
	}
	E = av
	goto B
C:
	m.StepsLeft = b
	return E
D:
	m.StepsLeft = b - 1
	az = Fn4451(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		k = f
		l = c
		n = h
		o = g
		p = 2
		goto a
	}
	i = az
	goto E
F:
	R = base.B2i32(i&1 == 0)
	if i&1 == 0 {
		d = f
		c = i
		J = R
		goto t
	}
	S = R
	goto G
m:
	F = 31
	U = j >> (uint(F) % 32)
	V = j>>1 ^ U - U
	x = V & F
	y = int32(uint32(j) >> (uint(F) % 32))
	z = int32(uint32(V) >> 5)
	goto n
o:
	m.StepsLeft = b - 1
	aE = Fn1678(m, w, y, z, x)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		k = w
		l = x
		n = y
		o = z
		p = 3
		goto a
	}
	A = aE
	goto p
q:
	m.StepsLeft = b - 1
	aH = Fn1619(m, A)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		k = A
		l = x
		n = y
		o = z
		p = 4
		goto a
	}
	W = aH
	goto r
s:
	m.StepsLeft = b
	return W
}
func Fn1699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var D, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab, ac int32
	var n, o, p, q, r, s, t, u, E, ad, ae, af, ag, ah, ai, aj int32
	var v, ak, al, b, g, h, i, j, k, l, d, am, F, an, ao, w int32
	var ap, aq, ar, as, at, au, av, x, y, z, A, B, C, aw, G, ax int32
	var ay, H, I, J, K, L, N, O, az, aA, aB, aC, aD, aE, e, aF int32
	var aG, aH int32
	D = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	n = l0
	o = l1
	p = l2
	q = l3
	r = l4
	s = l5
	t = l6
	u = l7
	E = D
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	v = D
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	g = n
	h = o
	i = p
	j = q
	k = r
	l = s
	d = E
h:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(v == F) != 0 {
		goto i
	}
	w = g
j:
	ap = m.G1
	if ap == 0 {
		goto k
	}
	x = w
	y = h
	z = i
	A = j
	B = k
	C = l
l:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(v == 1) != 0 {
		goto m
	}
a:
	ay = m.G1
	if ay == 0 {
		goto n
	}
o:
	m.StepsLeft = f
	return
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 36
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = U
	o = ac
	p = V
	q = W
	r = X
	s = Y
	t = Z
	u = aa
	E = ab
	goto d
b:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = O
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 36
	m.StepsLeft = f
	return
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	v = aj
	goto f
g:
	al = m.G0
	b = al - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	g = b + 28
	h = b + 24
	i = b + 20
	j = b + 16
	k = b + 12
	l = b + 8
	d = b
	goto h
i:
	m.StepsLeft = f - 1
	an = Fn1609(m, g, h, i, j, k, l)
	a = m.M
	f = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		H = g
		I = h
		J = i
		K = j
		L = k
		N = l
		O = 0
		goto b
	}
	w = an
	goto j
k:
	if w != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+28))
	x = av
	y = aq
	z = ar
	A = as
	B = at
	C = au
	goto l
m:
	m.StepsLeft = f - 1
	Fn1610(m, x, y, z, A, B, C, t, u)
	a = m.M
	f = m.StepsLeft
	G = 1
	ax = m.G1
	if ax == G {
		H = x
		I = y
		J = z
		K = A
		L = B
		N = C
		O = G
		goto b
	}
	goto a
n:
	m.G0 = d + 32
	goto o
}
func Fn1725(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ai, aj, ak, al, am, C, an, ao, D, k, ap, aq, ar, as, at int32
	var au, av, E, aw, ax, F, t, G, ay, H, az, u, aA, I, aB, aC int32
	var aD, aE, aF, J, aG, aH, e, K, aI, aJ, aK, aL, aM, aN, aO, v int32
	var aP, aQ, w, f, aR, L, x, aS, aT, aU, aV, aW, y, aX, aY, aZ int32
	var c, N, O, a0, a1, a2, a3, a4, a5, a6, g, a7, a8, P, l, d int32
	var a9, ba, bb, h, bc, Q, bd, R, be, bf, z, bg, i, bh, S, bi int32
	var T, bj, A, bk, n, bl, bm, bn, U, bo, bp, V, o, W, bq, br int32
	var bs, X, bt, p, q, r, bu, bv, bw, bx, by, bz, B, bA, bB, bC int32
	var Y, bD, j, bE, Z, bF, bG, aa, bH, ab, bI, ac, ad, bJ, bK, bL int32
	var bM, bN, bO, ae, bP, bQ, bR, af, bS, ag, bT, bU, bV, bW, bX, bY int32
	var bZ, ah, b0, b1, b2 int32
	s = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	D = l0
	k = l1
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	E = s
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	u = D
k:
	aA = m.G1
	I = 0
	if base.B2i32(aA == I)|base.B2i32(E == I) != 0 {
		goto l
	}
	ag = k
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	ao = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = an
	k = ao
	goto g
o:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = u
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = k
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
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
	E = av
	goto i
j:
	ax = m.G0
	F = 16
	t = ax - F
	m.G0 = t
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = G
	ay = *(*int32)(unsafe.Add(a, uint32(G+8)))
	H = *(*int32)(unsafe.Add(a, uint32(ay+F)))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = az | 4096
	u = t
	goto k
l:
	aB = m.G1
	if aB == 2 {
		goto p
	}
	e = k
	K = s
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	v = s
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	f = K
u:
	aR = m.G1
	L = 0
	if base.B2i32(aR == L)|base.B2i32(v == L) != 0 {
		goto v
	}
	j = e
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
y:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(v == 1) != 0 {
		goto z
	}
	ab = j
A:
	bI = m.G1
	if bI == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bS = m.G1
	if bS == 1 {
		goto o
	}
	ag = af
	goto m
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	aH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e = aG
	K = aH
	goto q
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ad
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = f
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	af = 0
	goto b
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	v = aO
	goto s
t:
	aQ = m.G0
	w = aQ - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	f = w
	goto u
v:
	x = 0
	aS = m.G1
	if aS == 2 {
		goto C
	}
	c = e
	N = x
	O = x
D:
	a0 = m.G1
	if a0 == 2 {
		goto E
	}
	g = x
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	l = N
	d = O
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	h = l
J:
	bc = m.G1
	if h != 0 {
		goto K
	}
	Q = 1
L:
	if Q != 0 {
		goto M
	}
	i = h
N:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 1) != 0 {
		goto O
	}
	A = c
P:
	bk = m.G1
	if bk == 0 {
		goto Q
	}
	n = A
R:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
	U = n
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
	V = U
V:
	o = V
	W = i
W:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 3) != 0 {
		goto X
	}
	X = o
Y:
	bt = m.G1
	if bt == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		ac = e
		ad = 0
		goto c
	}
	j = Y
	goto w
C:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	aY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aX
	N = aZ
	O = aY
	goto D
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = d
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	Y = 0
	goto d
E:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g = a6
	goto F
G:
	a8 = m.G0
	P = a8 - 16
	m.G0 = P
	l = base.B2i32(c == 0)
	d = P
	goto H
I:
	if l != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&31 == 5 {
		o = c
		W = l
		goto W
	}
e:
	bb = *(*int32)(unsafe.Add(a, _consts[30]))
	h = bb
	goto J
K:
	Q = bc
	goto L
M:
	bd = m.G1
	R = 0
	if base.B2i32(bd == R)|base.B2i32(g == R) != 0 {
		goto aa
	}
	z = h
ab:
	bg = m.G1
	if bg == 0 {
		goto ac
	}
ad:
	i = z
	goto N
aa:
	m.StepsLeft = b - 1
	be = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		p = c
		q = h
		r = 0
		goto a
	}
	z = be
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[30])) = z
	goto ad
O:
	S = 0
	m.StepsLeft = b - 1
	bi = Fn7116(m, c, i, S, S, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	bj = m.G1
	if bj == T {
		p = c
		q = i
		r = T
		goto a
	}
	A = bi
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	n = d + 12
	goto R
S:
	m.StepsLeft = b - 1
	bm = Fn5960(m, n)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		p = n
		q = i
		r = 2
		goto a
	}
	U = bm
	goto T
U:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = bp
	goto V
X:
	m.StepsLeft = b - 1
	br = Fn2635(m, o)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		p = o
		q = W
		r = 3
		goto a
	}
	X = br
	goto Y
Z:
	m.G0 = d + 16
	Y = X
	goto d
x:
	Z = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	goto y
z:
	m.StepsLeft = b - 1
	bG = Fn4092(m, j, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bH = m.G1
	if bH == aa {
		ac = j
		ad = aa
		goto c
	}
	ab = bG
	goto A
B:
	m.G0 = f + 16
	af = ab
	goto b
n:
	m.G0 = u + 16
	m.StepsLeft = b
	return ag
}
func Fn1741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, L, N, O, P, Q, e, R, S, T, U, l, n, f, z, V int32
	var W, X, Y, Z, aa, ab, A, ac, ad, ae, o, p, af, B, ag, ah int32
	var ai, aj, ak, g, al, am, an, ao, c, h, q, r, ap, aq, ar, as int32
	var at, au, av, s, aw, C, ax, ay, az, aA, aB, t, aC, aD, aE, u int32
	var d, v, aF, aG, aH, aI, aJ, aK, aL, D, aM, E, w, aN, F, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, x, aW, aX, aY, G, aZ, H, a0, y int32
	var a1, a2, I, a3, J, K, a4, a5, a6, a7, a8, a9, i, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, j, bl, bm, bn int32
	k = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	l = l0
	n = l1
	f = l2
	z = k
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	A = k
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	o = f
	p = z
i:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(A == B) != 0 {
		goto j
	}
k:
	be = m.G1
	if be == 0 {
		goto l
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
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = R
	n = S
	f = T
	z = U
	goto e
m:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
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
	A = ab
	goto g
h:
	ad = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	o = ae
	p = ad
	goto i
j:
	ag = m.G1
	if ag == 2 {
		goto n
	}
	c = n
	h = o
	q = p
	r = l
o:
	ap = m.G1
	if ap == 2 {
		goto p
	}
	s = k
q:
	aw = m.G1
	C = 0
	if base.B2i32(aw == C)|base.B2i32(s == C) != 0 {
		goto r
	}
	H = h
s:
	a0 = m.G1
	if a0 != 0 {
		goto t
	}
	y = base.B2i32(c == 0)
u:
	a1 = m.G1
	if a1 == 0 {
		goto v
	}
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(s == 1) != 0 {
		goto x
	}
a:
	bd = m.G1
	if bd == 1 {
		goto m
	}
	goto k
n:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = ao
	h = am
	q = al
	r = an
	goto o
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = K
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	goto a
p:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	s = av
	goto q
r:
	ax = m.G1
	if ax == 2 {
		goto y
	}
	u = h
	d = r
	v = c
z:
	aF = m.G1
	if aF == 2 {
		goto A
	}
	D = 0
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	w = d
D:
	aN = m.G1
	F = 0
	if base.B2i32(aN == F)|base.B2i32(D == F) != 0 {
		goto E
	}
F:
	aP = m.G1
	if aP == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aZ = m.G1
	if aZ == 1 {
		J = h
		K = 0
		goto b
	}
	H = G
	goto s
y:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 12
	aB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = aC
	d = aD
	v = aE
	goto z
H:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = u
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	G = 0
	goto c
A:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	D = aL
	goto B
C:
	if 174 < uint32(d) {
		goto I
	}
	E = d
J:
	w = E
	goto D
I:
	E = int32(uint32(d) >> 4)
	goto J
E:
	m.StepsLeft = b - 1
	Fn6329(m, u, w, v)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto H
	}
	goto F
G:
	G = 1
	goto c
t:
	y = H
	goto u
v:
	if y != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn2819(m, q, c)
	a = m.M
	b = m.StepsLeft
	I = 1
	a3 = m.G1
	if a3 == I {
		J = y
		K = I
		goto b
	}
	goto a
l:
	m.StepsLeft = b
	return 0
}
func Fn1746(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, b, B, p int32
	var q, C, r, ao, ap, aq, ar, as, at, au, s, av, aw, D, ax, t int32
	var i, ay, E, u, az, F, v, aA, aB, aC, aD, aE, G, aF, aG, H int32
	var I, aH, aI, aJ, aK, aL, aM, aN, J, aO, aP, K, aQ, k, l, aR int32
	var aS, L, n, aT, N, aU, aV, O, w, aW, aX, aY, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, Q, a6, f, a7, a8, a9, R, ba, g, x, bb, S int32
	var bc, o, y, z, bd, be, T, bf, U, bg, bh, V, j, W, bi, X int32
	var A, bj, bk, Y, Z, aa, ab, ac, bl, bm, bn, bo, bp, bq, h, br int32
	var bs, bt int32
	d = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	b = l0
	B = d
	p = d
	q = d
	C = d
	r = d
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	s = d
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	t = B
	i = C
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	u = t
n:
	az = m.G1
	F = 0
	if base.B2i32(az == F)|base.B2i32(s == F) != 0 {
		goto o
	}
	f = u
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	g = p
	x = q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	o = f
	y = x
	z = r
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	U = o
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	V = g
x:
	j = V
a:
	if j != 0 {
		goto y
	}
	W = b + 16
z:
	bi = m.G1
	if bi != 0 {
		goto A
	}
	X = W
B:
	A = X
b:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ai
	B = an
	p = aj
	q = al
	C = ak
	r = am
	goto h
c:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ac
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
	m.StepsLeft = c
	return 0
i:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	s = au
	goto j
k:
	aw = m.G0
	D = aw - 16
	m.G0 = D
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	t = base.B2i32(ax&1 == 0)
	i = D
	goto l
m:
	if t == 0 {
		goto D
	}
E:
	A = b + 16
	goto b
F:
	u = E
	goto n
D:
	E = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if E != 0 {
		goto F
	}
	goto E
o:
	v = 0
	aA = m.G1
	if aA == 2 {
		goto G
	}
	H = v
	I = v
H:
	aH = m.G1
	if aH == 2 {
		goto I
	}
	J = v
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	k = H
	l = I
L:
	aR = m.G1
	if aR == 0 {
		goto M
	}
	n = k
N:
	aT = m.G1
	N = 0
	if base.B2i32(aT == N)|base.B2i32(J == N) != 0 {
		goto O
	}
	O = n
P:
	w = O
d:
	aW = m.G1
	if aW == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G1
	if a6 == 1 {
		Y = u
		Z = p
		aa = q
		ab = r
		ac = 0
		goto c
	}
	f = Q
	goto p
G:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	aG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aF
	I = aG
	goto H
R:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	Q = 0
	goto e
I:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	J = aN
	goto J
K:
	aP = m.G0
	K = aP - 16
	m.G0 = K
	aQ = *(*int32)(unsafe.Add(a, _consts[31]))
	k = aQ
	l = K
	goto L
M:
	if k == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, _consts[32]))
	if aS == 0 {
		w = k
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	n = L
	goto N
S:
	w = 18637072
	goto d
O:
	m.StepsLeft = c - 1
	aU = Fn7216(m, n)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto R
	}
	O = aU
	goto P
Q:
	m.G0 = l + 16
	Q = w
	goto e
q:
	if f == 0 {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if a8 != 0 {
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if a9 == 0 {
		A = b + 16
		goto b
	}
f:
	R = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	g = R
	x = base.B2i32(ba&1 == R)
	goto r
s:
	if x != 0 {
		j = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if S == 0 {
		j = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	o = bc
	y = S
	z = i + 12
	goto t
u:
	m.StepsLeft = c - 1
	be = Fn5818(m, y, o, z)
	a = m.M
	c = m.StepsLeft
	T = 1
	bf = m.G1
	if bf == T {
		Y = o
		Z = g
		aa = y
		ab = z
		ac = T
		goto c
	}
	U = be
	goto v
w:
	if U == 0 {
		j = g
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = bh
	goto x
y:
	W = j
	goto z
A:
	X = b
	goto B
C:
	bk = *(*int32)(unsafe.Add(a, uint32(A+4)))
	m.G0 = i + 16
	m.StepsLeft = c
	return bk
}
func Fn1765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, at, au, av, aw, ax, d, ay, az, aA, aB, aC, aD, aE, E, e int32
	var k, F, G, H, t, aF, aG, aH, aI, aJ, aK, aL, l, aM, Z, aa int32
	var aN, aO, aP, aQ, aR, I, aS, aT, aU, J, K, L, aV, aW, aX, aY int32
	var aZ, a0, a1, ab, a2, u, a3, ac, a4, a5, ad, a6, a7, a8, a9, ba int32
	var bb, bc, N, bd, be, bf, ae, bg, c, bh, O, v, f, bi, P, Q int32
	var bj, af, bk, bl, bm, ag, R, n, bn, ah, S, o, w, bo, bp, bq int32
	var br, ai, bs, T, bt, U, bu, bv, bw, bx, by, p, bz, bA, bB, bC int32
	var bD, h, q, i, aj, ak, bE, bF, bG, bH, bI, bJ, bK, V, bL, bM int32
	var al, W, am, bN, bO, an, ao, x, X, r, bP, ap, bQ, bR, Y, bS int32
	var bT, aq, bU, bV, ar, as, bW, bX, bY, bZ, b0, b1, s, b2, b3, b4 int32
	var b5, b6, y, z, A, B, C, D, b7, b8, b9, ca, cb, cc, g, cd int32
	var ce, cf int32
	var cg int64
	j = 0
	at = m.G1
	if at == 2 {
		goto h
	}
	E = l0
	e = l1
	k = l2
	F = j
	G = j
	H = j
	t = j
i:
	aF = m.G1
	if aF == 2 {
		goto j
	}
	l = j
k:
	aM = m.G1
	Z = 0
	if base.B2i32(aM == Z)|base.B2i32(l == Z) != 0 {
		goto l
	}
	c = H
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	v = F
	f = G
o:
	bi = m.G1
	if bi == 0 {
		goto p
	}
	Q = v
q:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	ag = f
u:
	R = Q
	n = ag
d:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	o = R
	w = t
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
b:
	br = m.G1
	if br == 0 {
		goto A
	}
	T = e
B:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 28
	ax = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = ay
	e = aE
	k = az
	F = aA
	G = aB
	H = aC
	t = aD
	goto i
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = D
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 28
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
	l = aL
	goto k
l:
	aa = 0
	aN = m.G1
	if aN == 2 {
		goto F
	}
	J = 9
	K = aa
	L = 24
G:
	aV = m.G1
	if aV == 2 {
		goto H
	}
	ab = aa
I:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	u = J
K:
	a3 = m.G1
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(ab == ac) != 0 {
		goto L
	}
	ad = u
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = m.G1
	if bg == 1 {
		y = e
		z = F
		A = G
		B = H
		C = t
		D = 0
		goto a
	}
	c = ae
	goto m
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 12
	aR = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	aT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = aS
	K = aT
	L = aU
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
	N = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	ae = 0
	goto e
H:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ab = a1
	goto I
J:
	u = J<<12 | 256 | 26
	goto K
L:
	m.StepsLeft = b - 1
	a4 = Fn2815(m, K, u, L)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto O
	}
	ad = a4
	goto M
N:
	ae = ad
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = O
	v = base.B2i32(O == 0)
	f = O
	goto o
p:
	if v != 0 {
		R = v
		n = f
		goto d
	}
	P = f & 3
	if P != 0 {
		R = P
		n = f
		goto d
	}
	Q = P
	goto q
r:
	m.StepsLeft = b - 1
	Fn2819(m, c, f)
	a = m.M
	b = m.StepsLeft
	af = 1
	bk = m.G1
	if bk == af {
		y = e
		z = Q
		A = f
		B = c
		C = t
		D = af
		goto a
	}
	goto s
t:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = bm
	goto u
v:
	ah = 16
	S = *(*int32)(unsafe.Add(a, uint32(e+ah)))
	*(*int32)(unsafe.Add(a, uint32(c+ah))) = S
	o = S
	w = base.B2i32(S == 0)
	goto w
x:
	if w != 0 {
		goto b
	}
	if o&3 != 0 {
		goto b
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn2819(m, n, o)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		y = e
		z = o
		A = n
		B = c
		C = w
		D = 2
		goto a
	}
	goto b
A:
	ai = 8
	cg = *(*int64)(unsafe.Add(a, uint32(e+ai)))
	*(*int64)(unsafe.Add(a, uint32(c+ai))) = cg
	bs = *(*int32)(unsafe.Add(a, uint32(k+4)))
	T = bs
	goto B
C:
	U = 0
	bu = m.G1
	if bu == 2 {
		goto P
	}
	h = T
	q = E
	i = c
	aj = U
	ak = U
Q:
	bE = m.G1
	if bE == 2 {
		goto R
	}
	V = U
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	x = q
	X = aj
	r = ak
U:
	bP = m.G1
	ap = 0
	if base.B2i32(bP == ap)|base.B2i32(V == ap) != 0 {
		goto V
	}
W:
	bR = m.G1
	if bR == 0 {
		goto X
	}
	Y = x
Y:
	bS = m.G1
	if bS == 0 {
		goto Z
	}
aa:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(V == 1) != 0 {
		goto ab
	}
c:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b5 = m.G1
	if b5 == 1 {
		y = T
		z = o
		A = n
		B = c
		C = w
		D = 3
		goto a
	}
	goto D
P:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	bA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	h = bz
	q = bA
	i = bB
	aj = bD
	ak = bC
	goto Q
g:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = as
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = X
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	goto f
R:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	V = bK
	goto S
T:
	bM = m.G0
	al = 16
	W = bM - al
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = h
	am = h + 20
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(h+al))))
	if bN&1 == 0 {
		goto ad
	}
	an = am
ae:
	if 174 < uint32(q) {
		goto af
	}
	ao = q
ag:
	x = ao
	X = an
	r = W
	goto U
ad:
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bO
	goto ae
af:
	ao = int32(uint32(q) >> 4)
	goto ag
V:
	m.StepsLeft = b - 1
	Fn6329(m, X, x, i)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		ar = x
		as = 0
		goto g
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r + 12
	Y = base.B2i32(i == 0)
	goto Y
Z:
	if Y != 0 {
		goto c
	}
	if i&3 != 0 {
		goto c
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2819(m, h, i)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bU = m.G1
	if bU == aq {
		ar = Y
		as = aq
		goto g
	}
	goto c
ac:
	m.G0 = r + 16
	goto f
E:
	m.StepsLeft = b
	return 0
}
func Fn1872(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ao, ap, aq, ar, as, i, at, au, av, aw, ax, f, P, d, Q int32
	var R, ay, az, aA, aB, aC, aD, aE, j, aF, aG, C, aH, S, o, p int32
	var D, aI, T, E, aJ, aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT int32
	var F, q, r, s, U, V, aU, aV, aW, aX, aY, aZ, a0, G, a1, a2 int32
	var H, W, a3, a4, a5, t, u, I, a6, X, Y, a7, a8, e, a9, ba int32
	var Z, v, w, J, bb, aa, ab, ac, bc, ad, ae, af, ag, bd, ah, be int32
	var bf, ai, aj, ak, al, bg, bh, bi, bj, bk, bl, h, bm, bn, bo, am int32
	var bp, c, bq, k, br, bs, an, bt, bu, x, bv, K, L, bw, bx, N int32
	var by, O, bz, bA, bB, bC, bD, y, z, A, B, bE, bF, bG, bH, bI int32
	var bJ, l, bK, bL, bM int32
	n = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	f = l0
	P = n
	d = 1
	Q = n
	R = n
i:
	ay = m.G1
	if ay == 2 {
		goto j
	}
	j = n
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	o = P
	p = Q
	D = R
m:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(j == T) != 0 {
		goto n
	}
	c = o
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	k = p
q:
	br = m.G1
	if br == 0 {
		goto r
	}
s:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
c:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	x = d
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	L = x
x:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	N = L
e:
	by = m.G1
	if by != 0 {
		goto A
	}
	O = base.B2i32(c == 0)
B:
	bz = m.G1
	if bz == 0 {
		goto C
	}
D:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
a:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	f = ax
	P = au
	d = at
	Q = av
	R = aw
	goto i
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = B
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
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
	j = aE
	goto k
l:
	aG = m.G0
	C = aG - 16
	m.G0 = C
	aH = *(*int32)(unsafe.Add(a, _consts[33]))
	S = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = S
	o = aH
	p = S
	D = C
	goto m
n:
	E = 0
	aJ = m.G1
	if aJ == 2 {
		goto G
	}
	F = p
	q = o
	r = 14
	s = 20
	U = E
	V = E
H:
	aU = m.G1
	if aU == 2 {
		goto I
	}
	G = E
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
	t = F
	u = U
	I = V
L:
	a6 = m.G1
	X = 0
	if base.B2i32(a6 == X)|base.B2i32(G == X) != 0 {
		goto M
	}
	e = t
N:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if e&3 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&31 != 26 {
		goto d
	}
	if v&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v & -131078
	ab = v
	ac = Z
P:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	ad = ab
	ae = ac
	af = base.B2i32(bc&64 == 0)
Q:
	if af != 0 {
		goto R
	}
	ag = 1
S:
	if ag != 0 {
		goto T
	}
U:
	bf = m.G1
	if bf == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bp = m.G1
	if bp == 1 {
		y = o
		z = d
		A = p
		B = 0
		goto b
	}
	c = am
	goto o
G:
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
	F = aO
	q = aT
	r = aP
	s = aQ
	U = aR
	V = aS
	goto H
g:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = al
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	am = 0
	goto f
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	G = a0
	goto J
K:
	a2 = m.G0
	H = a2 - 16
	m.G0 = H
	W = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(F+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+W)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+328)))
	t = a5
	u = H
	I = H + W
	goto L
M:
	Y = 1
	m.StepsLeft = b - 1
	a7 = Fn2812(m, t, q, r, Y, s, I)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == Y {
		ai = t
		aj = r
		ak = s
		al = 0
		goto g
	}
	e = a7
	goto N
O:
	ad = r
	ae = s
	af = q
	goto Q
d:
	w = int32(uint32(Z-12) >> 2)
	J = 127
	bb = base.B2i32(uint32(w) < uint32(J))
	if uint32(w) < uint32(J) {
		goto W
	}
	aa = J
X:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aa<<19 | 1610612736
	ab = bb
	ac = w
	goto P
W:
	aa = w
	goto X
R:
	ag = a9
	goto S
T:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(G == 1) != 0 {
		goto Y
	}
Z:
	goto U
Y:
	m.StepsLeft = b - 1
	Fn2813(m, e)
	a = m.M
	b = m.StepsLeft
	ah = 1
	be = m.G1
	if be == ah {
		ai = e
		aj = ad
		ak = ae
		al = ah
		goto g
	}
	goto Z
V:
	m.G0 = u + 16
	am = e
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
	Fn2819(m, c, d)
	a = m.M
	b = m.StepsLeft
	an = 1
	bt = m.G1
	if bt == an {
		y = c
		z = d
		A = k
		B = an
		goto b
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	x = base.B2i32(f == 0)
	goto v
w:
	if x != 0 {
		N = x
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
	Fn2819(m, c, f)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		y = c
		z = L
		A = k
		B = 2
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
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bA&8 != 0 {
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		y = c
		z = O
		A = k
		B = 3
		goto b
	}
	goto a
F:
	m.G0 = D + 16
	m.StepsLeft = b
	return c
}
func Fn1896(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, V, W, X, Y, Z, n, aa, ab, ac, ad, c, d, G, H, ae int32
	var af, ag, ah, ai, aj, ak, g, al, am, o, p, an, I, ao, ap, aq int32
	var ar, as, J, at, au, q, x, av, aw, ax, ay, az, aA, aB, aC, K int32
	var aD, aE, L, aF, aG, aH, aI, aJ, aK, aL, N, aM, aN, aO, O, aP int32
	var e, aQ, r, aR, y, z, aS, P, aT, A, aU, aV, s, h, aW, aX int32
	var aY, aZ, a0, a1, Q, a2, a3, t, B, a4, a5, a6, a7, a8, a9, ba int32
	var bb, R, bc, bd, S, be, bf, bg, bh, bi, bj, bk, T, bl, bm, bn int32
	var U, bo, f, bp, u, bq, C, D, br, bs, E, bt, F, bu, bv, bw int32
	var bx, by, i, j, k, l, bz, bA, bB, bC, bD, bE, v, bF, bG, bH int32
	w = 0
	V = m.G1
	if V == 2 {
		goto g
	}
	c = l0
	d = l1
	G = w
	H = w
h:
	ae = m.G1
	if ae == 2 {
		goto i
	}
	g = w
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	o = G
	p = H
l:
	an = m.G1
	I = 0
	if base.B2i32(an == I)|base.B2i32(g == I) != 0 {
		goto m
	}
	e = o
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	r = p
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	z = r
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	A = z
c:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	s = e
	h = A
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	f = s
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	u = d
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	D = u
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	E = D
d:
	bt = m.G1
	if bt != 0 {
		goto E
	}
	F = base.B2i32(c == 0)
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
H:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
b:
	by = m.G1
	if by == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aa
	d = ad
	G = ab
	H = ac
	goto h
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = l
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	m.StepsLeft = b
	return 0
i:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	g = ak
	goto j
k:
	am = *(*int32)(unsafe.Add(a, _consts[35]))
	o = am
	p = c + 12
	goto l
m:
	ao = m.G1
	if ao == 2 {
		goto K
	}
	q = d
	x = o
L:
	av = m.G1
	aw = m.G1
	if aw == 2 {
		goto M
	}
	K = 0
N:
	if base.B2i32(av == 0)|base.B2i32(K == 0) != 0 {
		goto O
	}
	L = q
P:
	aF = m.G1
	if aF == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = m.G1
	if aP == 1 {
		i = d
		j = o
		k = p
		l = 0
		goto a
	}
	e = O
	goto n
K:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	au = *(*int32)(unsafe.Add(a, uint32(J)+4))
	q = at
	x = au
	goto L
R:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = x
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	O = 0
	goto e
M:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	K = aC
	goto N
O:
	m.StepsLeft = b - 1
	aD = Fn6838(m, q, x, 2)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto R
	}
	L = aD
	goto P
Q:
	O = L
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	r = base.B2i32(e == 0)
	goto p
q:
	if r != 0 {
		A = r
		goto c
	}
	y = e & 3
	if y != 0 {
		A = y
		goto c
	}
	z = y
	goto r
s:
	m.StepsLeft = b - 1
	Fn2819(m, c, e)
	a = m.M
	b = m.StepsLeft
	P = 1
	aT = m.G1
	if aT == P {
		i = d
		j = e
		k = z
		l = P
		goto a
	}
	goto t
u:
	aV = *(*int32)(unsafe.Add(a, _consts[36]))
	s = aV
	h = c + 16
	goto v
w:
	aX = m.G1
	if aX == 2 {
		goto S
	}
	t = d
	B = s
T:
	a4 = m.G1
	a5 = m.G1
	if a5 == 2 {
		goto U
	}
	R = 0
V:
	if base.B2i32(a4 == 0)|base.B2i32(R == 0) != 0 {
		goto W
	}
	S = t
X:
	be = m.G1
	if be == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = m.G1
	if bo == 1 {
		i = d
		j = s
		k = h
		l = 2
		goto a
	}
	f = U
	goto x
S:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = a2
	B = a3
	goto T
Z:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(T))) = t
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = B
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	U = 0
	goto f
U:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	R = bb
	goto V
W:
	m.StepsLeft = b - 1
	bc = Fn6838(m, t, B, 2)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto Z
	}
	S = bc
	goto X
Y:
	U = S
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	u = base.B2i32(f == 0)
	goto z
A:
	if u != 0 {
		E = u
		goto d
	}
	C = f & 3
	if C != 0 {
		E = C
		goto d
	}
	D = C
	goto B
C:
	m.StepsLeft = b - 1
	Fn2819(m, c, f)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		i = D
		j = f
		k = h
		l = 3
		goto a
	}
	goto D
E:
	F = E
	goto F
G:
	if F != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bv&8 != 0 {
		goto b
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		i = F
		j = f
		k = h
		l = 4
		goto a
	}
	goto b
J:
	m.StepsLeft = b
	return c
}
func Fn1969(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, X, Y, Z, aa, ab, q, ac, ad, ae, C, D, E, af, ag, ah int32
	var ai, aj, ak, al, r, am, F, G, an, i, s, e, ao, H, t, j int32
	var ap, u, aq, ar, v, f, as, I, at, au, k, av, w, aw, ax, J int32
	var K, l, x, ay, n, y, az, aA, c, L, o, N, aB, aC, O, p int32
	var z, P, Q, aD, d, R, A, S, aE, T, aF, aG, g, aH, U, V int32
	var W, aI, aJ, aK, aL, aM, aN, B, aO, aP, aQ int32
	h = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	C = h
	D = h
	E = h
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	r = h
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	i = C
	s = D
	e = E
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	t = i
	j = s
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	f = t
n:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(r == I) != 0 {
		goto o
	}
	k = j
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	J = f
	K = k
r:
	l = J
	x = K
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	n = l
	y = x
c:
	az = m.G1
	if az == 0 {
		goto u
	}
	A = n
	S = y
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
	g = A
a:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+4))
	C = ac
	D = ae
	E = ad
	goto f
d:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = W
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = e
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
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
	r = al
	goto h
i:
	F = m.G0
	G = F - 16
	m.G0 = G
	an = *(*int32)(unsafe.Add(a, _consts[37]))
	i = an
	s = F
	e = G
	goto j
k:
	if i != 0 {
		n = i
		y = s
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[39]))
	t = base.B2i32(H < 0)
	j = H
	goto l
m:
	if t != 0 {
		f = 2
		goto n
	}
	u = j & 16777215
	aq = *(*int32)(unsafe.Add(a, _consts[40]))
	if u < aq {
		goto A
	}
	v = 0
B:
	*(*int32)(unsafe.Add(a, _consts[37])) = v
	l = v
	x = u
	goto s
A:
	ar = *(*int32)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[41])))
	v = ar
	goto B
o:
	m.StepsLeft = b - 1
	at = Fn1965(m)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		U = f
		V = j
		W = 0
		goto d
	}
	k = at
	goto p
q:
	if k < 0 {
		g = f
		goto a
	}
	w = k & 16777215
	aw = *(*int32)(unsafe.Add(a, _consts[40]))
	if aw <= w {
		g = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[41])))
	J = ax
	K = w
	goto r
t:
	if l != 0 {
		n = l
		y = x
		goto c
	}
	g = 2
	goto a
u:
	aA = *(*int32)(unsafe.Add(a, uint32(n+68)))
	c = aA & 16777215
	L = base.B2i32(255 < uint32(c))
	if L == 0 {
		goto C
	}
	R = L
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	A = R
	S = c
	goto v
C:
	o = *(*int32)(unsafe.Add(a, _consts[38]))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if N&8192 != 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o+20)))
	aC = *(*int32)(unsafe.Add(a, uint32(o+12)))
	O = aB
	p = aC
F:
	z = 2
	if p == 0 {
		d = z
		goto b
	}
	if c < 0 {
		goto G
	}
	if p <= c {
		d = z
		goto b
	}
	Q = c
H:
	aD = *(*int32)(unsafe.Add(a, uint32(O+Q<<2)))
	d = aD
b:
	if d != 2 {
		g = d
		goto a
	}
	R = d
	goto D
E:
	O = o + 12
	p = int32(uint32(N)>>15) & 127
	goto F
G:
	P = p + c
	if 0 <= P {
		Q = P
		goto H
	}
	d = z
	goto b
w:
	m.StepsLeft = b - 1
	Fn2365(m, 16792454, e)
	a = m.M
	b = m.StepsLeft
	T = 1
	aF = m.G1
	if aF == T {
		U = A
		V = S
		W = T
		goto d
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn2046(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, a6, a7, a8, a9, ba, J, bb, bc, bd, o, aq, K, be, bf, bg int32
	var bh, bi, bj, bk, d, bl, bm, ar, L, as, bn, bo, t, bp, bq, N int32
	var at, br, au, bs, bt, u, av, aw, bu, ax, v, O, bv, ay, w, bw int32
	var bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, x, P, Q, R, S int32
	var az, bH, bI, bJ, bK, bL, bM, bN, aA, bO, bP, T, bQ, aB, bR, bS int32
	var aC, bT, bU, bV, bW, bX, bY, bZ, g, b0, b1, b2, aD, b3, U, b4 int32
	var p, aE, V, b5, b6, y, b7, b8, aF, b9, c, ca, cb, q, cc, cd int32
	var ce, cf, cg, ch, W, ci, cj, ck, z, X, A, cl, cm, cn, co, cp int32
	var cq, cr, Y, cs, aG, ct, cu, cv, aH, cw, cx, aI, cy, cz, cA, cB int32
	var cC, cD, Z, cE, cF, cG, aJ, cH, aK, cI, cJ, r, cK, aL, cL, cM int32
	var cN, cO, cP, cQ, cR, aM, cS, cT, cU, cV, cW, cX, cY, aN, cZ, c0 int32
	var B, c1, aO, aP, c2, c3, aQ, c4, c5, c6, c7, c8, c9, aR, da, db int32
	var dc, dd, de, aS, df, C, dg, dh, di, dj, dk, dl, aa, dm, dn, do int32
	var D, ab, ac, dp, dq, dr, ds, dt, du, dv, ad, dw, aT, dx, dy, dz int32
	var aU, dA, dB, aV, dC, dD, dE, dF, dG, dH, ae, dI, dJ, dK, dL, dM int32
	var E, dN, dO, dP, dQ, dR, h, dS, dT, dU, dV, dW, dX, af, F, ag int32
	var G, ah, aW, dY, dZ, d0, d1, d2, d3, d4, ai, d5, d6, e, aj, H int32
	var ak, s, d7, aX, al, d8, aY, aZ, d9, ea, am, eb, a0, an, ao, ec int32
	var ed, a1, ee, ef, a2, a3, a4, a5, eg, eh, ei, ej, ek, el, i, em int32
	var en, eo, ep, eq, j, k, l, n, er, es, et, eu, ev, ew, ap, ex int32
	var ey, ez int32
	_, _, _ = cv, dz, ed
	I = 0
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	o = l0
	aq = I
	K = I
k:
	be = m.G1
	if be == 2 {
		goto l
	}
	d = I
m:
	bl = m.G1
	if bl == 0 {
		goto n
	}
	t = aq
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	v = t
	O = K
q:
	bv = m.G1
	ay = 0
	if base.B2i32(bv == ay)|base.B2i32(d == ay) != 0 {
		goto r
	}
	U = o
s:
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	p = U
	aE = v
	V = O
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	y = aE
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	c = y
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	q = V
A:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	aK = p
C:
	cI = m.G1
	if cI == 0 {
		goto D
	}
	r = aK
E:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	C = q
G:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	eq = m.G1
	if eq == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	o = bb
	aq = bd
	K = bc
	goto k
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = n
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = j
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = l
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 12
	m.StepsLeft = b
	return 0
l:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	d = bk
	goto m
n:
	bm = m.G0
	ar = 16
	L = bm - ar
	m.G0 = L
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = as
	bn = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bo = Fn6941(m, bn)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + ar
	t = base.B2i32(bo != 0)
	goto o
p:
	if t != 0 {
		p = o
		aE = t
		V = K
		goto u
	}
	bq = m.G0
	N = bq - 16
	m.G0 = N
	at = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = at
	br = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	au = Fn6958(m, br)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto M
	}
	u = 0
N:
	m.G0 = N + 16
	av = 0
	aw = base.B2i32(u&1 == av)
	if aw == av {
		goto O
	}
	m.StepsLeft = b - 1
	bu = Fn6298(m, u)
	a = m.M
	b = m.StepsLeft
	ax = bu
P:
	v = ax
	O = aw
	goto q
M:
	bs = *(*int32)(unsafe.Add(a, uint32(au+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+32)))
	u = bt
	goto N
O:
	ax = u<<8 | 14
	goto P
r:
	w = 0
	bw = m.G1
	if bw == 2 {
		goto Q
	}
	x = o
	P = v
	Q = w
	R = w
	S = 1288
	az = w
R:
	bH = m.G1
	if bH == 2 {
		goto S
	}
	aA = w
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	T = az
V:
	bQ = m.G1
	aB = 0
	if base.B2i32(bQ == aB)|base.B2i32(aA == aB) != 0 {
		goto W
	}
	aC = x
X:
	bT = m.G1
	if bT == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b3 = m.G1
	if b3 == 1 {
		j = o
		k = v
		l = O
		n = 0
		goto a
	}
	U = aD
	goto s
Q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 24
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = bB
	P = bC
	Q = bD
	R = bE
	S = bF
	az = bG
	goto R
Z:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = T
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	aD = 0
	goto b
S:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aA = bN
	goto T
U:
	m.StepsLeft = b - 1
	bP = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	T = bP
	goto V
W:
	m.StepsLeft = b - 1
	bR = Fn2194(m, x, P, Q, R, S, T)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto Z
	}
	aC = bR
	goto X
Y:
	aD = aC
	goto b
t:
	m.StepsLeft = b
	return U
v:
	b6 = *(*int32)(unsafe.Add(a, _consts[42]))
	y = b6
	goto w
x:
	m.StepsLeft = b - 1
	b8 = Fn4421(m, y)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b9 = m.G1
	if b9 == aF {
		j = p
		k = y
		l = V
		n = aF
		goto a
	}
	c = b8
	goto y
z:
	cb = *(*int32)(unsafe.Add(a, _consts[43]))
	q = cb
	goto A
B:
	cd = m.G1
	if cd == 2 {
		goto aa
	}
	z = c
	X = q
	A = p
ab:
	cl = m.G1
	if cl == 2 {
		goto ac
	}
	Y = 0
ad:
	cs = m.G1
	aG = 0
	if base.B2i32(cs == aG)|base.B2i32(Y == aG) != 0 {
		goto ae
	}
af:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(Y == 1) != 0 {
		goto ag
	}
ah:
	cx = m.G1
	if cx == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cH = m.G1
	if cH == 1 {
		j = p
		k = c
		l = q
		n = 2
		goto a
	}
	aK = aJ
	goto C
aa:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	cj = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(W)+8))
	z = ci
	X = cj
	A = ck
	goto ab
d:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aI
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = A
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	aJ = 0
	goto c
ac:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	Y = cr
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn6851(m, z)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		aI = 0
		goto d
	}
	goto af
ag:
	m.StepsLeft = b - 1
	cv = Fn6854(m, z, X, A)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cw = m.G1
	if cw == aH {
		aI = aH
		goto d
	}
	goto ah
ai:
	aJ = A
	goto c
D:
	cJ = *(*int32)(unsafe.Add(a, _consts[44]))
	r = cJ
	goto E
F:
	aL = 0
	cL = m.G1
	if cL == 2 {
		goto aj
	}
	aM = aL
ak:
	cS = m.G1
	if cS == 2 {
		goto al
	}
	aN = aL
am:
	cZ = m.G1
	if cZ == 0 {
		goto an
	}
	B = aM
ao:
	c1 = m.G1
	aO = 0
	if base.B2i32(c1 == aO)|base.B2i32(aN == aO) != 0 {
		goto ap
	}
	aQ = B
aq:
	c4 = m.G1
	if c4 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	df = m.G1
	if df == 1 {
		j = r
		k = c
		l = q
		n = 3
		goto a
	}
	C = aS
	goto G
aj:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aM = cR
	goto ak
as:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aP
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + aR
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = B
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + aR
	aS = 0
	goto e
al:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aN = cY
	goto am
an:
	c0 = *(*int32)(unsafe.Add(a, _consts[45]))
	B = c0
	goto ao
ap:
	aP = 0
	m.StepsLeft = b - 1
	c2 = Fn4769(m, B, aP)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto as
	}
	aQ = c2
	goto aq
ar:
	aS = aQ
	goto e
H:
	dh = m.G1
	if dh == 2 {
		goto at
	}
	D = c
	ab = r
	ac = C
au:
	dp = m.G1
	if dp == 2 {
		goto av
	}
	ad = 0
aw:
	dw = m.G1
	aT = 0
	if base.B2i32(dw == aT)|base.B2i32(ad == aT) != 0 {
		goto ax
	}
ay:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(ad == 1) != 0 {
		goto az
	}
aA:
	dB = m.G1
	if dB == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dL = m.G1
	if dL == 1 {
		j = r
		k = c
		l = C
		n = 4
		goto a
	}
	goto I
at:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(aa)))
	dn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	do = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	D = dm
	ab = dn
	ac = do
	goto au
g:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aV
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = D
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ac
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	goto f
av:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	ad = dv
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn6851(m, D)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aV = 0
		goto g
	}
	goto ay
az:
	m.StepsLeft = b - 1
	dz = Fn6854(m, D, ab, ac)
	a = m.M
	b = m.StepsLeft
	aU = 1
	dA = m.G1
	if dA == aU {
		aV = aU
		goto g
	}
	goto aA
J:
	E = 0
	dN = m.G1
	if dN == 2 {
		goto aB
	}
	af = c
	F = 3281
	ag = E
	G = 1347
	ah = c
	aW = E
aC:
	dY = m.G1
	if dY == 2 {
		goto aD
	}
	ai = E
aE:
	d5 = m.G1
	if d5 == 0 {
		goto aF
	}
	H = af
	ak = ag
	s = aW
aG:
	d7 = m.G1
	if H != 0 {
		goto aH
	}
	aX = 1
aI:
	al = 0
	d8 = m.G1
	if base.B2i32(d8 == al)|base.B2i32(ai == al) != 0 {
		goto aJ
	}
	aY = al
aK:
	if aY != 0 {
		goto aL
	}
	am = ak
aM:
	eb = m.G1
	if eb == 0 {
		goto aN
	}
	an = H
	ao = F
aO:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(ai == 1) != 0 {
		goto aP
	}
aQ:
	ef = m.G1
	if ef == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ep = m.G1
	if ep == 1 {
		j = r
		k = c
		l = C
		n = 5
		goto a
	}
	goto K
aB:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 24
	dR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(h)))
	dT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	af = dS
	F = dT
	ag = dU
	G = dV
	ah = dW
	aW = dX
	goto aC
i:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = a5
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	goto h
aD:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	ai = d4
	goto aE
aF:
	d6 = m.G0
	e = d6 - 32
	m.G0 = e
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	H = base.B2i32(G == aj)
	ak = aj
	s = e
	goto aG
aH:
	aX = d7
	goto aI
aJ:
	aY = aX
	goto aK
aL:
	aZ = 0
	m.StepsLeft = b - 1
	d9 = Fn4766(m, G, ah, aZ, -1)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		a2 = H
		a3 = F
		a4 = ak
		a5 = aZ
		goto i
	}
	am = d9
	goto aM
aN:
	a0 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = a0
	an = s + 8
	ao = a0
	goto aO
aP:
	m.StepsLeft = b - 1
	ed = Fn7136(m, 4055, an, am, ao)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	ee = m.G1
	if ee == a1 {
		a2 = an
		a3 = ao
		a4 = am
		a5 = a1
		goto i
	}
	goto aQ
aR:
	m.G0 = s + 32
	goto h
L:
	m.StepsLeft = b
	return c
}
func Fn2052(m *base.Module, l0 int32) int32 {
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
	aL = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aL
	b0 = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	b1 = Fn6941(m, b0)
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
	cj = *(*int32)(unsafe.Add(a, _consts[46]))
	C = cj
	goto aa
ab:
	m.StepsLeft = b - 1
	cl = Fn2815(m, C, 8, 40)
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
	t = 1353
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
	cX = Fn4766(m, t, ad, aX, -1)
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
	aY = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aY
	aj = u + 8
	ak = aY
	goto as
at:
	m.StepsLeft = b - 1
	c1 = Fn7136(m, 4055, aj, ai, ak)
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
	df = Fn3138(m, d)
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
	Fn5918(m, c)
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
	Fn3086(m, c, 1936, 0)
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
		Fn5813(m, bd)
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
	Fn5845(m, L)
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
	Fn2455(m, c)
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
	ej = *(*int32)(unsafe.Add(a, _consts[47]))
	U = ej
	goto bc
bd:
	m.StepsLeft = b - 1
	el = Fn2825(m, U, 24, 18004156)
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
	er = Fn5846(m, at, 18004228, 0)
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
	A = 1354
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
	e2 = Fn4766(m, A, aw, bu, -1)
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
	bv = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = bv
	aC = B + 8
	aD = bv
	goto bz
bA:
	m.StepsLeft = b - 1
	e6 = Fn7136(m, 4055, aC, aB, aD)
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
	fz = Fn5657(m, Y)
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
	f3 = Fn5669(m, aG)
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
func Fn2093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, am, h, an, ao, ap, aq, ar, L, d, i, j, N int32
	var as, at, au, av, aw, ax, ay, n, az, aA, O, P, x, aB, y, Q int32
	var z, R, aC, o, aD, A, aE, aF, S, aG, T, aH, U, k, p, g int32
	var aI, aJ, aK, V, B, aL, aM, aN, aO, aP, q, aQ, aR, aS, aT, e int32
	var r, W, C, aU, aV, aW, aX, aY, aZ, a0, D, a1, a2, s, a3, X int32
	var a4, a5, c, a6, E, a7, a8, Y, a9, ba, Z, bb, aa, ab, ac, bc int32
	var bd, be, bf, bg, bh, t, bi, bj, bk, F, bl, ad, f, bm, ae, u int32
	var v, bn, bo, bp, af, bq, w, br, bs, G, bt, bu, bv, ag, bw, ah int32
	var bx, by, H, I, J, K, bz, bA, bB, bC, bD, bE, l, bF, bG, bH int32
	ai = m.G1
	if ai == 2 {
		goto h
	}
	L = l0
	d = l1
	i = l2
	j = l3
	N = l4
i:
	as = m.G1
	if as == 2 {
		goto j
	}
	n = 0
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	k = L
	p = d
	g = N
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
o:
	aK = m.G1
	V = 0
	if base.B2i32(aK == V)|base.B2i32(n == V) != 0 {
		goto p
	}
	ad = p
q:
	f = ad
d:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	u = i
	v = j
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	w = u
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	G = v
y:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	ag = w
A:
	bw = m.G1
	ah = 0
	if base.B2i32(bw == ah)&base.B2i32(ah <= ag) != 0 {
		goto e
	}
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
e:
	by = m.G1
	if by == 0 {
		goto D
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
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = an
	d = ao
	i = ap
	j = aq
	N = ar
	goto i
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = K
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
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
	n = ay
	goto k
l:
	aA = m.G0
	O = aA - 16
	m.G0 = O
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P&2048 != 0 {
		goto E
	}
	x = 0
	aB = m.G0
	y = aB - 16
	m.G0 = y
	Q = *(*int32)(unsafe.Add(a, _consts[48]))
	if Q == x {
		goto F
	}
	o = Q
G:
	if o != 0 {
		goto H
	}
I:
	A = o
f:
	m.StepsLeft = b - 1
	aE = Fn2800(m, A)
	a = m.M
	b = m.StepsLeft
	S = aE
J:
	m.StepsLeft = b - 1
	Fn2895(m, S, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = y + 16
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aG
K:
	if T&8192 != 0 {
		goto L
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+20)))
	U = aH
M:
	k = U
	p = 2
	g = O
	goto m
E:
	T = P
	goto K
N:
	aF = *(*int32)(unsafe.Add(a, uint32(o+328)))
	S = aF
	goto J
F:
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	if z == 0 {
		A = x
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if R == 0 {
		A = x
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R+12)))
	o = aC
	goto G
H:
	aD = *(*int32)(unsafe.Add(a, _consts[49]))
	if aD == 0 {
		goto N
	}
	goto I
L:
	U = d + 12
	goto M
n:
	switch i {
	case 0:
		f = p
		goto d
	case 1:
		goto O
	default:
	}
	goto o
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	f = aJ
	goto d
p:
	B = 0
	aL = m.G1
	if aL == 2 {
		goto P
	}
	e = i
	r = j
	W = B
	C = B
Q:
	aU = m.G1
	if aU == 2 {
		goto R
	}
	D = B
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	s = W
U:
	a3 = m.G1
	X = 0
	if base.B2i32(a3 == X)|base.B2i32(D == X) != 0 {
		goto V
	}
	c = s
W:
	a6 = m.G1
	if a6 != 0 {
		goto X
	}
	E = base.B2i32(e <= 0)
Y:
	a7 = m.G1
	if a7 == 0 {
		goto Z
	}
aa:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(D == 1) != 0 {
		goto ab
	}
ac:
	ba = m.G1
	if ba == 0 {
		goto ad
	}
b:
	bb = m.G1
	if bb == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		H = p
		I = i
		J = j
		K = 0
		goto a
	}
	ad = F
	goto q
P:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = aQ
	r = aT
	W = aR
	C = aS
	goto Q
g:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ab
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	F = 0
	goto c
R:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	D = a0
	goto S
T:
	a2 = *(*int32)(unsafe.Add(a, _consts[27]))
	s = a2
	goto U
V:
	m.StepsLeft = b - 1
	a4 = Fn1414(m, s, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		aa = s
		ab = C
		ac = 0
		goto g
	}
	c = a4
	goto W
X:
	E = C
	goto Y
Z:
	if E != 0 {
		goto b
	}
	if r == 0 {
		goto b
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1418(m, c, 0, e, r, c)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a9 = m.G1
	if a9 == Y {
		aa = c
		ab = E
		ac = Y
		goto g
	}
	goto ac
ad:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z&-4161537 | e<<15
	F = c
	goto c
ae:
	F = c
	goto c
r:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	u = ae
	v = base.B2i32(ae == 10)
	goto s
t:
	if v != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	goto u
v:
	m.StepsLeft = b - 1
	bp = Fn7131(m, 2, g)
	a = m.M
	b = m.StepsLeft
	af = 1
	bq = m.G1
	if bq == af {
		H = f
		I = u
		J = v
		K = af
		goto a
	}
	w = bp
	goto w
x:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	G = bs
	goto y
z:
	m.StepsLeft = b - 1
	bu = Fn1615(m, w, f, G)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		H = f
		I = w
		J = G
		K = 2
		goto a
	}
	ag = bu
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	goto e
D:
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn2095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, am, h, an, ao, ap, aq, ar, L, d, i, j, N int32
	var as, at, au, av, aw, ax, ay, n, az, aA, O, P, x, aB, y, Q int32
	var z, R, aC, o, aD, A, aE, aF, S, aG, T, aH, U, k, p, g int32
	var aI, aJ, aK, V, B, aL, aM, aN, aO, aP, q, aQ, aR, aS, aT, e int32
	var r, W, C, aU, aV, aW, aX, aY, aZ, a0, D, a1, a2, s, a3, X int32
	var a4, a5, c, a6, E, a7, a8, Y, a9, ba, Z, bb, aa, ab, ac, bc int32
	var bd, be, bf, bg, bh, t, bi, bj, bk, F, bl, ad, f, bm, ae, u int32
	var v, bn, bo, bp, af, bq, w, br, bs, G, bt, bu, bv, ag, bw, ah int32
	var bx, by, H, I, J, K, bz, bA, bB, bC, bD, bE, l, bF, bG, bH int32
	ai = m.G1
	if ai == 2 {
		goto h
	}
	L = l0
	d = l1
	i = l2
	j = l3
	N = l4
i:
	as = m.G1
	if as == 2 {
		goto j
	}
	n = 0
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	k = L
	p = d
	g = N
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
o:
	aK = m.G1
	V = 0
	if base.B2i32(aK == V)|base.B2i32(n == V) != 0 {
		goto p
	}
	ad = p
q:
	f = ad
d:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	u = i
	v = j
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	w = u
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	G = v
y:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	ag = w
A:
	bw = m.G1
	ah = 0
	if base.B2i32(bw == ah)&base.B2i32(ag <= ah) != 0 {
		goto e
	}
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
e:
	by = m.G1
	if by == 0 {
		goto D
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
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = an
	d = ao
	i = ap
	j = aq
	N = ar
	goto i
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = K
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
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
	n = ay
	goto k
l:
	aA = m.G0
	O = aA - 16
	m.G0 = O
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P&2048 != 0 {
		goto E
	}
	x = 0
	aB = m.G0
	y = aB - 16
	m.G0 = y
	Q = *(*int32)(unsafe.Add(a, _consts[48]))
	if Q == x {
		goto F
	}
	o = Q
G:
	if o != 0 {
		goto H
	}
I:
	A = o
f:
	m.StepsLeft = b - 1
	aE = Fn2800(m, A)
	a = m.M
	b = m.StepsLeft
	S = aE
J:
	m.StepsLeft = b - 1
	Fn2895(m, S, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = y + 16
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aG
K:
	if T&8192 != 0 {
		goto L
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+20)))
	U = aH
M:
	k = U
	p = 2
	g = O
	goto m
E:
	T = P
	goto K
N:
	aF = *(*int32)(unsafe.Add(a, uint32(o+328)))
	S = aF
	goto J
F:
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	if z == 0 {
		A = x
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if R == 0 {
		A = x
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R+12)))
	o = aC
	goto G
H:
	aD = *(*int32)(unsafe.Add(a, _consts[49]))
	if aD == 0 {
		goto N
	}
	goto I
L:
	U = d + 12
	goto M
n:
	switch i {
	case 0:
		f = p
		goto d
	case 1:
		goto O
	default:
	}
	goto o
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	f = aJ
	goto d
p:
	B = 0
	aL = m.G1
	if aL == 2 {
		goto P
	}
	e = i
	r = j
	W = B
	C = B
Q:
	aU = m.G1
	if aU == 2 {
		goto R
	}
	D = B
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	s = W
U:
	a3 = m.G1
	X = 0
	if base.B2i32(a3 == X)|base.B2i32(D == X) != 0 {
		goto V
	}
	c = s
W:
	a6 = m.G1
	if a6 != 0 {
		goto X
	}
	E = base.B2i32(e <= 0)
Y:
	a7 = m.G1
	if a7 == 0 {
		goto Z
	}
aa:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(D == 1) != 0 {
		goto ab
	}
ac:
	ba = m.G1
	if ba == 0 {
		goto ad
	}
b:
	bb = m.G1
	if bb == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		H = p
		I = i
		J = j
		K = 0
		goto a
	}
	ad = F
	goto q
P:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = aQ
	r = aT
	W = aR
	C = aS
	goto Q
g:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ab
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	F = 0
	goto c
R:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	D = a0
	goto S
T:
	a2 = *(*int32)(unsafe.Add(a, _consts[27]))
	s = a2
	goto U
V:
	m.StepsLeft = b - 1
	a4 = Fn1414(m, s, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		aa = s
		ab = C
		ac = 0
		goto g
	}
	c = a4
	goto W
X:
	E = C
	goto Y
Z:
	if E != 0 {
		goto b
	}
	if r == 0 {
		goto b
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1418(m, c, 0, e, r, c)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a9 = m.G1
	if a9 == Y {
		aa = c
		ab = E
		ac = Y
		goto g
	}
	goto ac
ad:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z&-4161537 | e<<15
	F = c
	goto c
ae:
	F = c
	goto c
r:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	u = ae
	v = base.B2i32(ae == 10)
	goto s
t:
	if v != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	goto u
v:
	m.StepsLeft = b - 1
	bp = Fn7131(m, 2, g)
	a = m.M
	b = m.StepsLeft
	af = 1
	bq = m.G1
	if bq == af {
		H = f
		I = u
		J = v
		K = af
		goto a
	}
	w = bp
	goto w
x:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	G = bs
	goto y
z:
	m.StepsLeft = b - 1
	bu = Fn1615(m, w, f, G)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		H = f
		I = w
		J = G
		K = 2
		goto a
	}
	ag = bu
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	goto e
D:
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, ap, aq, ar, as, n, at, au, av, aw, P, e, j, f, ax, ay int32
	var az, aA, aB, aC, aD, k, aE, o, aF, aG, aH, Q, E, aI, aJ, aK int32
	var aL, aM, p, aN, aO, aP, aQ, h, q, R, F, aR, aS, aT, aU, aV int32
	var aW, aX, G, aY, aZ, r, a0, S, a1, a2, d, a3, H, a4, a5, T int32
	var a6, a7, U, a8, V, W, X, a9, ba, bb, bc, bd, be, s, bf, bg int32
	var bh, I, bi, Y, c, bj, bk, bl, Z, aa, ab, ac, i, t, bm, u int32
	var bn, ad, bo, bp, bq, br, bs, bt, bu, g, bv, bw, bx, by, bz, bA int32
	var bB, ae, bC, af, bD, bE, bF, ag, bG, bH, ah, ai, bI, bJ, bK, bL int32
	var bM, bN, aj, bO, bP, bQ, bR, bS, ak, al, bT, v, bU, l, J, w int32
	var bV, bW, x, bX, bY, bZ, am, K, L, an, b0, b1, N, b2, b3, O int32
	var b4, b5, b6, b7, y, z, A, B, C, b8, b9, ca, cb, cc, cd, D int32
	var ce, cf, cg int32
	_ = b5
	ao = m.G1
	if ao == 2 {
		goto j
	}
	P = l0
	e = l1
	j = l2
	f = l3
k:
	ax = m.G1
	if ax == 2 {
		goto l
	}
	k = 0
m:
	aE = m.G1
	if aE != 0 {
		goto n
	}
	o = 2
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
q:
	aH = m.G1
	Q = 0
	if base.B2i32(aH == Q)|base.B2i32(k == Q) != 0 {
		goto r
	}
	Y = o
s:
	c = Y
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	ac = j
v:
	i = c
	t = ac
b:
	bm = m.G1
	if bm != 0 {
		goto w
	}
	u = 0
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	v = f
z:
	bU = m.G1
	if base.B2i32(bU == 0)&base.B2i32(v == 2) != 0 {
		K = i
		L = u
		an = v
		goto A
	}
	l = i
	J = u
	w = v
e:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	x = J
C:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	am = x
E:
	K = l
	L = am
	an = w
A:
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	N = L
G:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	O = e
I:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
f:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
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
	P = at
	e = au
	j = av
	f = aw
	goto k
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
	*(*int32)(unsafe.Add(a, uint32(D))) = y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	m.StepsLeft = b
	return 0
l:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	k = aD
	goto m
n:
	o = P
	goto o
p:
	switch j {
	case 0:
		i = o
		t = j
		goto b
	case 1:
		goto L
	default:
	}
	goto q
L:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	c = aG
	goto t
r:
	E = 0
	aI = m.G1
	if aI == 2 {
		goto M
	}
	h = j
	q = f
	R = E
	F = E
N:
	aR = m.G1
	if aR == 2 {
		goto O
	}
	G = E
P:
	aY = m.G1
	if aY == 0 {
		goto Q
	}
	r = R
R:
	a0 = m.G1
	S = 0
	if base.B2i32(a0 == S)|base.B2i32(G == S) != 0 {
		goto S
	}
	d = r
T:
	a3 = m.G1
	if a3 != 0 {
		goto U
	}
	H = base.B2i32(h <= 0)
V:
	a4 = m.G1
	if a4 == 0 {
		goto W
	}
X:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(G == 1) != 0 {
		goto Y
	}
Z:
	a7 = m.G1
	if a7 == 0 {
		goto aa
	}
c:
	a8 = m.G1
	if a8 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		y = o
		z = e
		A = j
		B = f
		C = 0
		goto a
	}
	Y = I
	goto s
M:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = aN
	q = aQ
	R = aO
	F = aP
	goto N
g:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = X
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = W
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	I = 0
	goto d
O:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	G = aX
	goto P
Q:
	aZ = *(*int32)(unsafe.Add(a, _consts[27]))
	r = aZ
	goto R
S:
	m.StepsLeft = b - 1
	a1 = Fn1414(m, r, h)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		V = r
		W = F
		X = 0
		goto g
	}
	d = a1
	goto T
U:
	H = F
	goto V
W:
	if H != 0 {
		goto c
	}
	if q == 0 {
		goto c
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1418(m, d, 0, h, q, d)
	a = m.M
	b = m.StepsLeft
	T = 1
	a6 = m.G1
	if a6 == T {
		V = d
		W = H
		X = T
		goto g
	}
	goto Z
aa:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U&-4161537 | h<<15
	I = d
	goto d
ab:
	I = d
	goto d
u:
	bk = base.B2i32(c&255 == 14)
	if c&255 == 14 {
		l = c
		J = bk
		w = f
		goto e
	}
	bl = base.B2i32(c == 0)
	if c == 0 {
		i = c
		t = bl
		goto b
	}
	Z = c & 3
	if Z != 0 {
		i = c
		t = Z
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = base.B2i32(aa&31 == 20)
	if aa&31 == 20 {
		l = c
		J = ab
		w = f
		goto e
	}
	ac = ab
	goto v
w:
	u = t
	goto x
y:
	ad = 0
	bo = m.G1
	if bo == 2 {
		goto ac
	}
	g = i
ad:
	bv = m.G1
	if bv == 2 {
		goto ae
	}
	ae = ad
af:
	bC = m.G1
	if bC != 0 {
		goto ag
	}
	af = base.B2i32(g == 0)
ah:
	bD = m.G1
	if bD == 0 {
		goto ai
	}
aj:
	bF = m.G1
	ag = 0
	if base.B2i32(bF == ag)|base.B2i32(ae == ag) != 0 {
		goto ak
	}
	ah = g
al:
	ai = ah
am:
	bI = m.G1
	if bI == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = 1
	bT = m.G1
	if bT == al {
		y = i
		z = e
		A = u
		B = f
		C = al
		goto a
	}
	v = ak
	goto z
ac:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	g = bu
	goto ad
ao:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + aj
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = g
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + aj
	ak = 0
	goto h
ae:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ae = bB
	goto af
ag:
	af = ad
	goto ah
ai:
	if af != 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if bE&31 == 5 {
		ai = g
		goto am
	}
i:
	goto aj
ak:
	m.StepsLeft = b - 1
	bG = Fn4449(m, g, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto ao
	}
	ah = bG
	goto al
an:
	ak = ai
	goto h
B:
	bW = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = bW
	goto C
D:
	m.StepsLeft = b - 1
	bY = Fn5335(m, x, l, 0)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		y = l
		z = e
		A = x
		B = w
		C = 2
		goto a
	}
	am = bY
	goto E
F:
	b1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	N = base.B2i32(b1 != L)
	goto G
H:
	if N != 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	O = b3
	goto I
J:
	m.StepsLeft = b - 1
	b5 = Fn1428(m, O, K)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		y = K
		z = O
		A = N
		B = an
		C = 3
		goto a
	}
	goto f
K:
	m.StepsLeft = b
	return 2
}
func Fn2231(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ab, ac, ad, ae, af, q, ag, ah, ai, aj, d, f, F, G, ak int32
	var al, am, an, ao, ap, aq, g, ar, as, H, r, i, at, au, I, av int32
	var aw, J, c, ax, s, ay, j, az, aA, y, aB, aC, aD, aE, aF, z int32
	var aG, aH, aI, k, K, L, aJ, aK, aL, aM, aN, aO, aP, N, aQ, O int32
	var aR, t, u, aS, P, A, aT, aU, e, aV, B, Q, aW, R, S, aX int32
	var aY, aZ, a0, a1, a2, C, a3, a4, a5, T, U, a6, V, W, h, a7 int32
	var a8, X, a9, ba, v, bb, Y, bc, bd, D, be, Z, aa, bf, bg, E int32
	var bh, bi, bj, l, n, o, p, bk, bl, bm, bn, bo, bp, w, bq, br int32
	var bs int32
	x = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	d = l0
	f = l1
	F = x
	G = x
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	g = x
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	r = F
	i = G
h:
	at = m.G1
	if at|r != 0 {
		goto i
	}
	c = f >> 1
j:
	ax = m.G1
	if ax != 0 {
		goto k
	}
	s = base.B2i32(c < 0)
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	j = s
n:
	az = m.G1
	if az|j != 0 {
		goto o
	}
	W = 1
	h = c<<(uint(W)%32) | W
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
r:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	v = j
t:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 3) != 0 {
		goto u
	}
	D = h
v:
	be = m.G1
	if be == 0 {
		goto w
	}
	Z = D
	aa = v
x:
	bf = m.G1
	if bf == 0 {
		goto y
	}
	E = d
z:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 4) != 0 {
		goto A
	}
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = ag
	f = aj
	F = ah
	G = ai
	goto d
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = p
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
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
	g = aq
	goto f
g:
	as = m.G0
	H = as - 16
	m.G0 = H
	r = base.B2i32(f&1 == 0)
	i = H
	goto h
i:
	au = m.G1
	I = 0
	if base.B2i32(au == I)|base.B2i32(g == I) != 0 {
		goto D
	}
	J = f
E:
	c = J
	goto j
D:
	m.StepsLeft = b - 1
	av = Fn4254(m, f)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		l = d
		n = f
		o = r
		p = 0
		goto a
	}
	J = av
	goto E
k:
	s = r
	goto l
m:
	if s != 0 {
		Z = c
		aa = s
		goto x
	}
	j = base.B2i32(1073741823 < uint32(c))
	goto n
o:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	V = c
G:
	h = V
	goto p
F:
	y = 0
	aB = m.G1
	if aB == 2 {
		goto H
	}
	k = c
	K = y
	L = y
I:
	aJ = m.G1
	if aJ == 2 {
		goto J
	}
	N = y
K:
	aQ = m.G1
	if aQ == 0 {
		goto L
	}
	t = K
	u = L
M:
	aS = m.G1
	P = 0
	if base.B2i32(aS == P)|base.B2i32(N == P) != 0 {
		goto N
	}
	e = t
O:
	aV = m.G1
	if aV == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = 1
	a6 = m.G1
	if a6 == U {
		l = d
		n = c
		o = j
		p = U
		goto a
	}
	V = T
	goto G
H:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	aH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	k = aG
	K = aH
	L = aI
	goto I
Q:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = u
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
	T = 0
	goto b
J:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	N = aP
	goto K
L:
	O = k >> 31
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	t = aR
	u = O ^ k - O
	goto M
N:
	A = 1
	m.StepsLeft = b - 1
	aT = Fn1604(m, t, A, A)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == A {
		goto Q
	}
	e = aT
	goto O
P:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B&16384 != 0 {
		goto R
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = u
	R = B
	S = 1
S:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = S
	if k < 0 {
		goto T
	}
U:
	T = e
	goto b
R:
	Q = B&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	R = Q
	S = u
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(e))) = R & -8193
	goto U
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	goto r
s:
	X = 1
	m.StepsLeft = b - 1
	a9 = Fn1416(m, X, i)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == X {
		l = d
		n = h
		o = j
		p = 2
		goto a
	}
	v = a9
	goto t
u:
	Y = 0
	m.StepsLeft = b - 1
	bc = Fn2288(m, d, Y, Y, h, v, 17889512)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		l = d
		n = h
		o = v
		p = 3
		goto a
	}
	D = bc
	goto v
w:
	m.G0 = i + 16
	m.StepsLeft = b
	return D
y:
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	E = bg
	goto z
A:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16849162, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		l = E
		n = Z
		o = aa
		p = 4
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, aM, aN, aO, aP, aQ, w, aR, aS, aT, aU, h, E, c, ad, aV int32
	var aW, aX, aY, aZ, a0, a1, e, a2, a3, ae, o, a4, af, a5, ag, F int32
	var a6, a7, a8, a9, ba, bb, bc, ah, bd, be, bf, bg, bh, bi, bj, ai int32
	var bk, bl, G, aj, bm, bn, H, ak, bo, al, bp, am, an, bq, br, bs int32
	var bt, bu, bv, bw, bx, ao, by, bz, bA, bB, bC, bD, bE, ap, bF, bG int32
	var bH, bI, bJ, bK, bL, aq, bM, bN, bO, bP, bQ, bR, bS, ar, bT, bU int32
	var x, bV, as, at, bW, bX, au, bY, bZ, b0, b1, b2, b3, av, b4, b5 int32
	var b6, b7, b8, aw, ax, b9, I, ca, i, cb, f, cc, cd, J, ay, az int32
	var ce, aA, K, aB, cf, cg, L, ch, p, ci, cj, ck, cl, cm, q, cn int32
	var co, cp, cq, cr, r, j, aC, aD, N, cs, ct, cu, cv, cw, cx, cy int32
	var y, cz, cA, aE, cB, cC, O, d, cD, z, cE, aF, cF, cG, A, cH int32
	var cI, B, cJ, cK, aG, cL, P, cM, cN, cO, Q, R, S, cP, aH, cQ int32
	var cR, cS, T, U, V, W, X, cT, cU, cV, cW, cX, cY, s, cZ, c0 int32
	var c1, c2, t, c3, c4, c5, Y, c6, u, c7, Z, c8, c9, g, da, db int32
	var aI, v, C, dc, aJ, aa, dd, aK, aL, ab, de, df, dg, k, l, n int32
	var dh, di, dj, dk, dl, dm, D, dn, do, dp int32
	_ = cQ
	ac = 0
	aM = m.G1
	if aM == 2 {
		goto l
	}
	h = l0
	E = l1
	c = l2
	ad = ac
m:
	aV = m.G1
	if aV == 2 {
		goto n
	}
	e = ac
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	o = ad
q:
	a4 = m.G1
	if h != 0 {
		goto r
	}
	af = 1
s:
	if af != 0 {
		goto t
	}
	i = h
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	L = i
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	t = L
e:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	Y = t
A:
	c6 = m.G1
	if c6 == 0 {
		goto B
	}
	u = Y
f:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
D:
	c9 = m.G1
	if c9 == 0 {
		goto E
	}
	g = u
F:
	da = m.G1
	if da == 0 {
		goto G
	}
	ab = c
H:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	dg = m.G1
	if dg == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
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
	E = aU
	c = aS
	ad = aT
	goto m
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = n
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = o
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 16
	m.StepsLeft = b
	return 0
n:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e = a1
	goto o
p:
	a3 = m.G0
	ae = a3 - 16
	m.G0 = ae
	o = ae
	goto q
r:
	af = a4
	goto s
t:
	a5 = m.G1
	ag = 0
	if base.B2i32(a5 == ag)|base.B2i32(e == ag) != 0 {
		goto L
	}
M:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
	I = h
O:
	ca = m.G1
	if ca == 0 {
		t = I
		goto e
	}
	i = I
	goto u
L:
	F = 0
	a6 = m.G1
	if a6 == 2 {
		goto P
	}
	ah = F
Q:
	bd = m.G1
	if bd == 2 {
		goto R
	}
	ai = F
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
	H = ah
	ak = F
U:
	bo = m.G1
	if ak != 0 {
		goto V
	}
	al = 1
W:
	if al != 0 {
		goto X
	}
Y:
	bs = m.G1
	if bs == 0 {
		goto Z
	}
g:
	bD = m.G1
	if bD == 1 {
		k = h
		l = c
		n = 0
		goto a
	}
	goto M
P:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ah = bc
	goto Q
aa:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = an
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + ao
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = H
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + ao
	goto g
R:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ai = bj
	goto S
T:
	bl = m.G0
	G = bl - 16
	m.G0 = G
	aj = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aj
	bm = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	bn = Fn6941(m, bm)
	a = m.M
	b = m.StepsLeft
	H = G
	ak = bn
	goto U
V:
	al = bo
	goto W
X:
	bp = m.G1
	am = 0
	if base.B2i32(bp == am)|base.B2i32(ai == am) != 0 {
		goto ab
	}
ac:
	br = m.G1
	if br == 0 {
		goto ad
	}
	goto Y
ab:
	an = 0
	m.StepsLeft = b - 1
	Fn6967(m, 16832027, 2, an)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto aa
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.G0 = H + 16
	goto g
N:
	ap = 0
	bF = m.G1
	if bF == 2 {
		goto ae
	}
	aq = ap
af:
	bM = m.G1
	if bM == 2 {
		goto ag
	}
	ar = ap
ah:
	bT = m.G1
	if bT == 0 {
		goto ai
	}
	x = aq
aj:
	bV = m.G1
	as = 0
	if base.B2i32(bV == as)|base.B2i32(ar == as) != 0 {
		goto ak
	}
	au = x
al:
	bY = m.G1
	if bY == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = 1
	b9 = m.G1
	if b9 == ax {
		k = h
		l = c
		n = ax
		goto a
	}
	I = aw
	goto O
ae:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aq = bL
	goto af
an:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = at
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + av
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = x
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + av
	aw = 0
	goto h
ag:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ar = bS
	goto ah
ai:
	bU = *(*int32)(unsafe.Add(a, _consts[45]))
	x = bU
	goto aj
ak:
	at = 0
	m.StepsLeft = b - 1
	bW = Fn4769(m, x, at)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto an
	}
	au = bW
	goto al
am:
	aw = au
	goto h
v:
	if i <= 0 {
		u = i
		goto f
	}
	if i != 1 {
		u = i
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if cc&31 != 12 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f+16)))
	J = cd & -2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17997472 {
		az = 6
		goto ap
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ay != 0 {
		J = ay
		goto ao
	}
c:
	az = 0
ap:
	if az == 0 {
		g = f
		goto F
	}
	ce = m.G0
	aA = 16
	K = ce - aA
	m.G0 = K
	aB = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aB
	cf = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	m.StepsLeft = b - 1
	cg = Fn6941(m, cf)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + aA
	if base.B2i32(cg != 0) == 0 {
		t = f
		goto e
	}
	L = f
	goto w
x:
	p = 0
	ci = m.G1
	if ci == 2 {
		goto aq
	}
	r = 16878565
	j = p
	aC = p
	aD = p
	N = p
ar:
	cs = m.G1
	if cs == 2 {
		goto as
	}
	y = p
at:
	cz = m.G1
	if cz == 0 {
		goto au
	}
	O = aC
	d = aD
av:
	cD = m.G1
	if cD == 0 {
		goto aw
	}
	z = O
ax:
	cE = m.G1
	aF = 0
	if base.B2i32(cE == aF)|base.B2i32(y == aF) != 0 {
		goto ay
	}
	A = z
az:
	cH = m.G1
	if cH == 0 {
		goto aA
	}
	B = N
aB:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(y == 1) != 0 {
		goto aC
	}
	P = j
aD:
	cM = m.G1
	if cM == 0 {
		goto aE
	}
	Q = r
	R = P
	S = A
aF:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(y == 2) != 0 {
		goto aG
	}
i:
	cS = m.G1
	if cS == 0 {
		goto aH
	}
j:
	c2 = m.G1
	if c2 == 1 {
		k = L
		l = c
		n = 2
		goto a
	}
	goto y
aq:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	co = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = cn
	j = cr
	aC = co
	aD = cp
	N = cq
	goto ar
d:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = X
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = W
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	goto j
as:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	y = cy
	goto at
au:
	cA = m.G0
	aE = cA - 16
	m.G0 = aE
	m.StepsLeft = b - 1
	cB = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	O = base.B2i32(cC == 2)
	d = aE
	goto av
aw:
	if O != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	z = d + 8
	goto ax
ay:
	m.StepsLeft = b - 1
	cF = Fn7181(m, z)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		T = r
		U = j
		V = z
		W = N
		X = 0
		goto d
	}
	A = cF
	goto az
aA:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = cI
	goto aB
aC:
	m.StepsLeft = b - 1
	cK = Fn2352(m, 0, A, B, r, j)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cL = m.G1
	if cL == aG {
		T = r
		U = j
		V = A
		W = B
		X = aG
		goto d
	}
	P = cK
	goto aD
aE:
	cN = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	cO = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = cN
	R = cO
	S = d + 12
	goto aF
aG:
	aH = 1
	m.StepsLeft = b - 1
	cQ = Fn7065(m, Q, R, aH, S)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == aH {
		T = Q
		U = R
		V = S
		W = B
		X = 2
		goto d
	}
	goto i
aH:
	m.G0 = d + 16
	goto j
z:
	m.StepsLeft = b - 1
	c4 = Fn2277(m, c, t)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		k = t
		l = c
		n = 3
		goto a
	}
	Y = c4
	goto A
B:
	m.G0 = o + 16
	m.StepsLeft = b
	return Y
C:
	Z = 1
	m.StepsLeft = b - 1
	Fn6954(m, u, Z, Z)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == Z {
		k = u
		l = c
		n = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	db = *(*int32)(unsafe.Add(a, _consts[28]))
	if g == 0 {
		goto k
	}
	if g&3 != 0 {
		goto k
	}
	v = g + 4
b:
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if C == 0 {
		goto aI
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if dc&8220 != 0 {
		goto aJ
	}
	aK = C
aK:
	aL = aK
aL:
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	ab = db
	goto H
k:
	switch g {
	case 0:
		v = 18652948
		goto b
	default:
	case 2:
		goto aM
	case 6:
		goto aN
	}
	if g&1 != 0 {
		goto aO
	}
	aI = 18654428
aP:
	v = aI
	goto b
aN:
	v = 18652944
	goto b
aM:
	v = 18652940
	goto b
aO:
	aI = 18652876
	goto aP
aI:
	aL = 0
	goto aL
aJ:
	aJ = C
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if dd&8220 != 0 {
		aJ = aa
		goto aQ
	}
	aK = aa
	goto aK
I:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16939592, o)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		k = g
		l = ab
		n = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2347(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, K, L, N, O, P, p, Q, R, S, T, c, D, E, e, U int32
	var V, W, X, Y, Z, aa, i, ab, ac, y, d, f, ad, F, G, H int32
	var q, r, ae, I, af, ag, g, ah, ai, j, k, aj, ak, J, al, s int32
	var am, an, ao, h, l, n, ap, aq, ar, z, A, B, as, at, au, C int32
	var av, aw, ax, t, u, v, w, ay, az, aA, aB, aC, aD, x, aE, aF int32
	var aG int32
	o = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	D = o
	E = o
	e = o
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	i = o
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	d = D
	f = E
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	q = c
	r = f
k:
	ae = m.G1
	I = 0
	if base.B2i32(ae == I)|base.B2i32(i == I) != 0 {
		goto l
	}
	g = q
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	j = r
	k = e
o:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	s = g
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	h = s
	l = j
	n = k
b:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	z = h
	A = l
	B = n
c:
	as = m.G1
	if as == 0 {
		goto v
	}
	C = z
w:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = Q
	D = T
	E = R
	e = S
	goto e
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = w
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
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
	i = aa
	goto g
h:
	ac = m.G0
	y = ac - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	d = y
	f = base.B2i32(c&255 == 14)
	goto i
j:
	if f == 0 {
		goto A
	}
	H = f
B:
	q = d + 12
	r = H
	goto k
A:
	if c == 0 {
		h = c
		l = f
		n = e
		goto b
	}
	if c&3 != 0 {
		h = c
		l = f
		n = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = base.B2i32(F&31 != 20)
	if F&31 != 20 {
		h = c
		l = G
		n = e
		goto b
	}
	H = G
	goto B
l:
	m.StepsLeft = b - 1
	af = Fn6310(m, q)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		t = q
		u = r
		v = e
		w = 0
		goto a
	}
	g = af
	goto m
n:
	if g == 0 {
		z = g
		A = r
		B = e
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[50]))
	j = ai
	k = d + 8
	goto o
p:
	m.StepsLeft = b - 1
	ak = Fn5818(m, j, g, k)
	a = m.M
	b = m.StepsLeft
	J = 1
	al = m.G1
	if al == J {
		t = g
		u = j
		v = k
		w = J
		goto a
	}
	s = ak
	goto q
r:
	an = base.B2i32(s == 0)
	if s == 0 {
		z = an
		A = j
		B = k
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return ao
s:
	m.StepsLeft = b - 1
	Fn2348(m, h, 20)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		t = h
		u = l
		v = n
		w = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	C = au
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, C, 16959182, d)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		t = C
		u = A
		v = B
		w = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, at, au, av, aw, ax, e, ay, az, aA, aB, aC, d, c, i, S int32
	var T, aD, aE, aF, aG, aH, aI, aJ, f, aK, aL, A, j, aM, U, aN int32
	var aO, V, k, aP, aQ, W, X, g, B, aR, Y, aS, aT, aU, aV, aW int32
	var C, aX, aY, aZ, l, D, n, a0, a1, a2, a3, a4, a5, a6, E, a7 int32
	var Z, a8, a9, ba, aa, bb, bc, ab, bd, be, bf, bg, bh, bi, F, bj int32
	var bk, bl, ac, bm, ad, bn, o, bo, bp, p, bq, br, bs, bt, bu, bv int32
	var G, bw, bx, by, q, H, r, bz, bA, bB, bC, bD, bE, bF, I, bG int32
	var ae, bH, bI, bJ, af, bK, bL, ag, bM, bN, bO, bP, bQ, bR, J, bS int32
	var bT, bU, ah, ai, bV, aj, ak, al, bW, K, bX, bY, bZ, b0, b1, s int32
	var t, b2, b3, b4, b5, b6, b7, b8, b9, u, ca, cb, cc, cd, ce, cf int32
	var cg, ch, am, ci, cj, an, ck, cl, cm, cn, co, cp, ao, cq, cr, cs int32
	var ct, cu, ap, cv, L, cw, cx, cy, cz, cA, cB, N, cC, cD, cE, v int32
	var O, P, cF, cG, cH, cI, cJ, cK, cL, Q, cM, aq, cN, cO, cP, ar int32
	var cQ, cR, as, cS, cT, cU, cV, cW, cX, R, cY, cZ, c0, c1, c2, w int32
	var x, y, c3, c4, c5, c6, c7, c8, h, c9, da, db int32
	_, _, _ = ba, bJ, cP
	z = 0
	at = m.G1
	if at == 2 {
		goto j
	}
	d = l0
	c = l1
	i = l2
	S = z
	T = z
k:
	aD = m.G1
	if aD == 2 {
		goto l
	}
	f = z
m:
	aK = m.G1
	if aK == 0 {
		goto n
	}
	g = S
	B = T
o:
	aR = m.G1
	Y = 0
	if base.B2i32(aR == Y)|base.B2i32(f == Y) != 0 {
		goto p
	}
	ad = i
q:
	bn = m.G1
	if bn != 0 {
		goto r
	}
	o = base.B2i32(c == 10)
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	p = o
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	aj = c
w:
	ak = aj
	al = p
x:
	bW = m.G1
	if bW != 0 {
		goto y
	}
	K = base.B2i32(g == 0)
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	s = K
	t = al
B:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	L = t
D:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
b:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ay
	c = aC
	i = az
	S = aA
	T = aB
	goto k
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = y
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 20
	m.StepsLeft = b
	return 0
l:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	f = aJ
	goto m
n:
	aL = m.G0
	A = aL - 16
	m.G0 = A
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	aM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	U = aM + 28
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	V = aN + aO<<2
	if uint32(U) < uint32(V) {
		goto G
	}
H:
	X = 0
I:
	g = X
	B = A
	goto o
G:
	k = U
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if aQ&128 == 0 {
		goto K
	}
	W = k + 28
	if uint32(W) < uint32(V) {
		k = W
		goto J
	}
	goto H
K:
	X = k
	goto I
p:
	aS = m.G1
	if aS == 2 {
		goto L
	}
	l = d
	D = 3761
	n = i
M:
	a0 = m.G1
	if a0 == 2 {
		goto N
	}
	E = 0
O:
	a7 = m.G1
	Z = 0
	if base.B2i32(a7 == Z)|base.B2i32(E == Z) != 0 {
		goto P
	}
Q:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(E == 1) != 0 {
		goto R
	}
S:
	bc = m.G1
	if bc == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = m.G1
	if bm == 1 {
		w = c
		x = i
		y = 0
		goto a
	}
	ad = ac
	goto q
L:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	aY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = aX
	D = aY
	n = aZ
	goto M
d:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = n
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	ac = 0
	goto c
N:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	E = a6
	goto O
P:
	m.StepsLeft = b - 1
	Fn6851(m, l)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		ab = 0
		goto d
	}
	goto Q
R:
	m.StepsLeft = b - 1
	ba = Fn6854(m, l, D, n)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bb = m.G1
	if bb == aa {
		ab = aa
		goto d
	}
	goto S
T:
	ac = n
	goto c
r:
	o = ad
	goto s
t:
	if o != 0 {
		ak = c
		al = o
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, _consts[51]))
	p = bp
	goto u
v:
	br = m.G1
	if br == 2 {
		goto U
	}
	q = d
	H = p
	r = c
V:
	bz = m.G1
	if bz == 2 {
		goto W
	}
	I = 0
X:
	bG = m.G1
	ae = 0
	if base.B2i32(bG == ae)|base.B2i32(I == ae) != 0 {
		goto Y
	}
Z:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(I == 1) != 0 {
		goto aa
	}
ab:
	bL = m.G1
	if bL == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = 1
	bV = m.G1
	if bV == ai {
		w = c
		x = p
		y = ai
		goto a
	}
	aj = ah
	goto w
U:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	bx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	by = *(*int32)(unsafe.Add(a, uint32(G)+8))
	q = bw
	H = bx
	r = by
	goto V
f:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ag
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = r
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	ah = 0
	goto e
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	I = bF
	goto X
Y:
	m.StepsLeft = b - 1
	Fn6851(m, q)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ag = 0
		goto f
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	bJ = Fn6854(m, q, H, r)
	a = m.M
	b = m.StepsLeft
	af = 1
	bK = m.G1
	if bK == af {
		ag = af
		goto f
	}
	goto ab
ac:
	ah = r
	goto e
y:
	K = ak
	goto z
A:
	if K != 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ&2147418113 == 2040070145 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	b1 = *(*int32)(unsafe.Add(a, _consts[52]))
	s = b1
	t = b0
	goto B
C:
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	u = t
ae:
	ca = m.G1
	cb = m.G1
	if cb == 2 {
		goto af
	}
	am = 0
ag:
	if base.B2i32(ca == 0)|base.B2i32(am == 0) != 0 {
		goto ah
	}
	an = u
ai:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cv = m.G1
	if cv == 1 {
		w = s
		x = t
		y = 2
		goto a
	}
	L = ap
	goto D
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	u = b9
	goto ae
ak:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + ao
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = u
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + ao
	ap = 0
	goto g
af:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	am = ch
	goto ag
ah:
	m.StepsLeft = b - 1
	ci = Fn4015(m, u)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto ak
	}
	an = ci
	goto ai
aj:
	ap = an
	goto g
E:
	cx = m.G1
	if cx == 2 {
		goto al
	}
	v = d
	O = s
	P = L
am:
	cF = m.G1
	if cF == 2 {
		goto an
	}
	Q = 0
ao:
	cM = m.G1
	aq = 0
	if base.B2i32(cM == aq)|base.B2i32(Q == aq) != 0 {
		goto ap
	}
aq:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(Q == 1) != 0 {
		goto ar
	}
as:
	cR = m.G1
	if cR == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c1 = m.G1
	if c1 == 1 {
		w = s
		x = L
		y = 3
		goto a
	}
	goto b
al:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(N)))
	cD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(N)+8))
	v = cC
	O = cD
	P = cE
	goto am
i:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = as
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	goto h
an:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	Q = cL
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn6851(m, v)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		as = 0
		goto i
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	cP = Fn6854(m, v, O, P)
	a = m.M
	b = m.StepsLeft
	ar = 1
	cQ = m.G1
	if cQ == ar {
		as = ar
		goto i
	}
	goto as
F:
	m.G0 = B + 16
	m.StepsLeft = b
	return d
}
func Fn2434(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bl, bm, bn, bo, bp, l, bq, br, bs, bt, bu, aw, ax, ay, az int32
	var aA, bv, bw, bx, by, bz, bA, bB, n, bC, aB, aC, aD, s, d, t int32
	var u, S, bD, T, aE, e, U, aF, bE, v, V, w, bF, aG, bG, o int32
	var x, y, f, W, bH, aH, aI, bI, bJ, bK, bL, bM, aJ, bN, bO, z int32
	var aK, bP, bQ, bR, bS, bT, bU, bV, aL, bW, bX, X, bY, aM, bZ, b0 int32
	var aN, b1, b2, b3, b4, b5, b6, b7, aO, b8, b9, ca, aP, cb, g, cc int32
	var cd, A, aQ, p, aR, B, ce, Y, cf, aS, C, cg, ch, aT, ci, Z int32
	var cj, aU, aa, aV, aW, ab, ac, ad, ck, h, cl, cm, cn, co, cp, i int32
	var cq, cr, cs, ct, cu, cv, c, aX, aY, D, ae, E, cw, cx, cy, cz int32
	var cA, cB, cC, af, cD, ag, cE, aZ, a0, F, ah, cF, ai, aj, ak, a1 int32
	var cG, q, G, H, I, J, cH, a2, cI, cJ, al, cK, am, an, ao, ap int32
	var aq, cL, cM, a3, cN, a4, K, cO, a5, a6, a7, a8, a9, ba, cP, cQ int32
	var cR, cS, cT, cU, j, cV, cW, cX, bb, cY, ar, cZ, bc, bd, as, be int32
	var c0, bf, c1, c2, c3, c4, c5, bg, c6, c7, at, bh, c8, c9, da, db int32
	var dc, dd, de, bi, df, dg, L, dh, au, av, di, bj, dj, dk, dl, dm int32
	var dn, do, dp, dq, bk, dr, ds, dt, du, dv, N, O, P, Q, R, dw int32
	var dx, dy, dz, dA, dB, r, dC, dD, dE int32
	k = 0
	bl = m.G1
	if bl == 2 {
		goto h
	}
	aw = l0
	ax = k
	ay = k
	az = k
	aA = k
i:
	bv = m.G1
	if bv == 2 {
		goto j
	}
	n = k
k:
	bC = m.G1
	if bC == 0 {
		goto l
	}
	s = aw
	d = ax
	t = ay
	u = az
	S = aA
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	y = s
	f = t
	W = u
o:
	bH = m.G1
	aH = 0
	if base.B2i32(bH == aH)|base.B2i32(n == aH) != 0 {
		goto p
	}
	g = W
q:
	cc = m.G1
	cd = m.G1
	if cd != 0 {
		goto r
	}
	A = base.B2i32(f == 0)
s:
	if A != 0 {
		goto t
	}
	aQ = 1
u:
	if aQ != 0 {
		goto v
	}
	ab = y
	ac = A
	ad = f
w:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
	ar = ab
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	bc = ar
	bd = ac
	as = ad
	be = g
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = bq
	ax = bu
	ay = br
	az = bs
	aA = bt
	goto i
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = R
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = S
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	m.StepsLeft = b
	return 0
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	n = bB
	goto k
l:
	aB = m.G0
	aC = *(*int32)(unsafe.Add(a, _consts[50]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	s = aB
	d = aC
	t = aD
	u = base.B2i32(1073741824 <= uint32(aD))
	S = aB
	goto m
n:
	if u != 0 {
		bc = s
		bd = d
		as = t
		be = u
		goto A
	}
	T = t << 2
	aE = (T + 15) & -16
	e = s - aE
	m.G0 = e
	if T == 0 {
		x = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if uint32(aF) <= uint32(U) {
		x = e
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+20)))
	v = bE + U*12
	V = U + 1
	w = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if bF != -1 {
		goto F
	}
	o = w
G:
	if uint32(aF) <= uint32(V) {
		x = o
		goto b
	}
	if o != T+e {
		v = v + 12
		V = V + 1
		w = o
		goto E
	}
	x = o
b:
	y = e
	f = (x - e) >> 2
	W = aE
	goto o
F:
	aG = 4
	bG = *(*int32)(unsafe.Add(a, uint32(v+aG)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	o = w + aG
	goto G
p:
	aI = 0
	bI = m.G1
	if bI == 2 {
		goto H
	}
	z = f
	aK = aI
I:
	bP = m.G1
	if bP == 2 {
		goto J
	}
	aL = aI
K:
	bW = m.G1
	if bW == 0 {
		goto L
	}
	X = aK
M:
	bY = m.G1
	aM = 0
	if base.B2i32(bY == aM)|base.B2i32(aL == aM) != 0 {
		goto N
	}
	aN = z
O:
	b1 = m.G1
	if b1 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		N = y
		O = d
		P = f
		Q = W
		R = 0
		goto a
	}
	g = aP
	goto q
H:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	z = bN
	aK = bO
	goto I
Q:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = z
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = X
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	aP = 0
	goto d
J:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aL = bV
	goto K
L:
	bX = *(*int32)(unsafe.Add(a, _consts[27]))
	X = bX
	goto M
N:
	m.StepsLeft = b - 1
	bZ = Fn1414(m, X, z)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto Q
	}
	aN = bZ
	goto O
P:
	aP = aN
	goto d
r:
	A = d
	goto s
t:
	aQ = cc
	goto u
v:
	p = y
	aR = A
	B = f
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = m.G1
	if ce == 0 {
		goto S
	}
	C = aR
T:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(n == 1) != 0 {
		goto U
	}
	Z = C
V:
	cj = m.G1
	if cj == 0 {
		goto W
	}
	aV = p
	aW = B
X:
	ab = aV
	ac = Z
	ad = aW
	goto w
S:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if Y&1 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	cf = Fn6298(m, Y)
	a = m.M
	b = m.StepsLeft
	aS = cf
Z:
	C = aS
	goto T
Y:
	aS = Y<<8 | 14
	goto Z
U:
	m.StepsLeft = b - 1
	ch = Fn1428(m, g, C)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ci = m.G1
	if ci == aT {
		N = p
		O = C
		P = B
		Q = g
		R = aT
		goto a
	}
	Z = ch
	goto V
W:
	aU = p + 4
	aa = B - 1
	if aa != 0 {
		p = aU
		aR = Z
		B = aa
		goto R
	}
	aV = aU
	aW = aa
	goto X
x:
	h = 0
	cl = m.G1
	if cl == 2 {
		goto aa
	}
	c = g
	aX = h
	aY = h
	D = h
	ae = h
	E = h
ab:
	cw = m.G1
	if cw == 2 {
		goto ac
	}
	af = h
ad:
	cD = m.G1
	if cD != 0 {
		goto ae
	}
	ag = base.B2i32(c == 0)
af:
	cE = m.G1
	if cE == 0 {
		goto ag
	}
	F = ag
	ah = aY
ah:
	cF = m.G1
	if cF == 0 {
		goto ai
	}
	q = F
	G = ah
	H = D
	I = ae
	J = E
aj:
	cH = m.G1
	a2 = 0
	if base.B2i32(cH == a2)|base.B2i32(af == a2) != 0 {
		goto ak
	}
	al = G
al:
	cK = m.G1
	if cK == 0 {
		goto am
	}
an:
	am = q
	an = al
	ao = H
	ap = I
	aq = J
e:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(af == 1) != 0 {
		goto ao
	}
	a4 = c
ap:
	K = a4
c:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cY = m.G1
	if cY == 1 {
		N = ab
		O = ac
		P = ad
		Q = g
		R = 2
		goto a
	}
	ar = bb
	goto y
aa:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 24
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = cq
	aX = cr
	aY = cv
	D = cs
	ae = ct
	E = cu
	goto ab
g:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ba
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = a9
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	bb = 0
	goto f
ac:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	af = cC
	goto ad
ae:
	ag = aX
	goto af
ag:
	if ag != 0 {
		K = c
		goto c
	}
	if c&3 != 0 {
		K = c
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = aZ & 2048
	if a0 != 0 {
		K = c
		goto c
	}
	F = aZ & 16789504
	ah = a0
	goto ah
ai:
	if F != 0 {
		am = F
		an = ah
		ao = D
		ap = ae
		aq = E
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = c + 16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak <= ai {
		am = ai
		an = ak
		ao = D
		ap = aj
		aq = E
		goto e
	}
	a1 = c + 20
	cG = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = ai
	G = ak
	H = cG
	I = aj
	J = a1
	goto aj
ak:
	m.StepsLeft = b - 1
	cI = Fn2965(m, H, q, 4, G)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		a5 = q
		a6 = G
		a7 = H
		a8 = I
		a9 = J
		ba = 0
		goto g
	}
	al = cI
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(J))) = al
	goto an
ao:
	m.StepsLeft = b - 1
	cM = Fn4430(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cN = m.G1
	if cN == a3 {
		a5 = am
		a6 = an
		a7 = ao
		a8 = ap
		a9 = aq
		ba = a3
		goto g
	}
	a4 = cM
	goto ap
aq:
	bb = K
	goto f
z:
	m.G0 = S
	m.StepsLeft = b
	return ar
B:
	bf = 0
	c1 = m.G1
	if c1 == 2 {
		goto ar
	}
	at = 4
	bh = bf
as:
	c8 = m.G1
	if c8 == 2 {
		goto at
	}
	bi = bf
au:
	df = m.G1
	if df == 0 {
		goto av
	}
	au = at
	av = bh
aw:
	di = m.G1
	bj = 0
	if base.B2i32(di == bj)|base.B2i32(bi == bj) != 0 {
		goto ax
	}
ay:
	dk = m.G1
	if dk == 0 {
		goto az
	}
aA:
	du = m.G1
	if du == 1 {
		N = bc
		O = bd
		P = as
		Q = be
		R = 3
		goto a
	}
	goto C
ar:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	at = c6
	bh = c7
	goto as
aB:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = au
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = av
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	goto aA
at:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bi = de
	goto au
av:
	dg = m.G0
	L = dg - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = as
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	au = dh
	av = L
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16929902, av)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2449(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aq, ar, as, at, au, av, aw, r, ax, ay, az, aA, aB, aC, aD int32
	var y, aE, N, aF, aG, aH, aI, aJ, z, aK, aL, aM, g, O, P, aN int32
	var aO, aP, aQ, aR, aS, aT, A, aU, aV, Q, aW, aX, h, i, aY, B int32
	var C, aZ, R, a0, a1, D, a2, E, a3, a4, a5, a6, a7, s, a8, a9 int32
	var ba, bb, d, j, S, F, bc, bd, be, bf, bg, bh, bi, e, bj, bk int32
	var T, c, bl, bm, U, bn, bo, V, G, bp, bq, t, f, br, bs, W int32
	var bt, u, bu, v, bv, bw, bx, X, by, k, bz, bA, bB, H, bC, Y int32
	var Z, bD, bE, aa, w, ab, bF, I, bG, ac, bH, bI, ad, bJ, l, n int32
	var o, p, bK, bL, bM, bN, bO, bP, x, bQ, bR, bS, ae, af, bT, ag int32
	var bU, ah, ai, bV, bW, bX, bY, bZ, b0, J, b1, b2, b3, aj, b4, K int32
	var b5, b6, b7, b8, b9, ca, cb, cc, L, cd, ce, cf, cg, ch, ci, cj int32
	var ck, ak, cl, cm, cn, co, cp, cq, cr, al, cs, ct, cu, cv, cw, am int32
	var cx, cy, an, ao, cz, cA, cB, cC, cD, ap, cE, cF, cG, cH, cI int32
	_ = aW
	q = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	r = l0
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	y = q
i:
	aE = m.G1
	N = 0
	if base.B2i32(aE == N)|base.B2i32(y == N) != 0 {
		goto j
	}
	K = r
k:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(y == 1) != 0 {
		goto l
	}
m:
	cy = m.G1
	if cy == 0 {
		goto n
	}
	m.StepsLeft = b
	return
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	r = aw
	goto g
b:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ao
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + ap
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = an
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + ap
	m.StepsLeft = b
	return
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	y = aD
	goto i
j:
	aF = m.G1
	if aF == 2 {
		goto o
	}
	g = r
	O = q
	P = q
p:
	aN = m.G1
	if aN == 2 {
		goto q
	}
	A = q
r:
	aU = m.G1
	if aU == 0 {
		goto s
	}
	h = O
	i = P
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
	C = g
v:
	aZ = m.G1
	R = 0
	if base.B2i32(aZ == R)|base.B2i32(A == R) != 0 {
		goto w
	}
x:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
	D = C
z:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(A == 1) != 0 {
		goto A
	}
	ag = i
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		an = r
		ao = 0
		goto b
	}
	K = aj
	goto k
o:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+8))
	g = aK
	O = aM
	P = aL
	goto p
d:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ai
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	aj = 0
	goto c
q:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	A = aT
	goto r
s:
	aV = m.G0
	Q = aV - 16
	m.G0 = Q
	aW = 18818292
	aX = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = 0
	h = Q
	i = aX
	goto t
u:
	if i != 0 {
		D = g
		goto z
	}
	if g != 0 {
		goto D
	}
	B = 16976656
E:
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	C = B
	goto v
D:
	B = g
	goto E
w:
	m.StepsLeft = b - 1
	Fn2365(m, 16922360, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		ah = C
		ai = 0
		goto d
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	E = 0
	a3 = m.G1
	if a3 == 2 {
		goto F
	}
	d = i
	j = D
	S = E
	F = E
G:
	bc = m.G1
	if bc == 2 {
		goto H
	}
	e = E
I:
	bj = m.G1
	if bj == 0 {
		goto J
	}
	c = S
K:
	bl = m.G1
	if bl|j != 0 {
		goto L
	}
	G = 2
M:
	bp = m.G1
	if bp == 0 {
		goto N
	}
	t = G
	f = F
O:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 1) != 0 {
		goto P
	}
	u = t
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	v = u
S:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 2) != 0 {
		goto T
	}
	X = v
U:
	by = m.G1
	if by != 0 {
		goto V
	}
	k = c + 15
W:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
	H = d
Y:
	bC = m.G1
	if bC == 0 {
		w = H
		ab = k
		goto Z
	}
	Y = H
	Z = k
aa:
	bD = m.G1
	if bD == 0 {
		goto ab
	}
	aa = Y
ac:
	w = aa
	ab = Z
Z:
	bF = m.G1
	if bF != 0 {
		goto ad
	}
	I = c + 8
ae:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
	ad = w
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = 1
	bT = m.G1
	if bT == af {
		ah = D
		ai = af
		goto d
	}
	ag = ae
	goto B
F:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = a8
	j = bb
	S = a9
	F = ba
	goto G
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = p
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	ae = 0
	goto e
H:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	e = bi
	goto I
J:
	bk = m.G0
	T = bk - 32
	m.G0 = T
	c = T
	goto K
L:
	bm = m.G1
	U = 0
	if base.B2i32(bm == U)|base.B2i32(e == U) != 0 {
		goto ai
	}
	V = j
aj:
	G = V
	goto M
ai:
	m.StepsLeft = b - 1
	bn = Fn5901(m, j)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		l = d
		n = j
		o = F
		p = 0
		goto a
	}
	V = bn
	goto aj
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	bq = *(*int32)(unsafe.Add(a, _consts[54]))
	t = bq
	f = c + 28
	goto O
P:
	m.StepsLeft = b - 1
	bs = Fn5818(m, t, d, f)
	a = m.M
	b = m.StepsLeft
	W = 1
	bt = m.G1
	if bt == W {
		l = d
		n = t
		o = f
		p = W
		goto a
	}
	u = bs
	goto Q
R:
	if u != 0 {
		Y = d
		Z = u
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	v = c + 15
	goto S
T:
	m.StepsLeft = b - 1
	bw = Fn5798(m, v, 13, 16882849, c)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		l = d
		n = v
		o = f
		p = 2
		goto a
	}
	X = bw
	goto U
V:
	k = X
	goto W
X:
	m.StepsLeft = b - 1
	bA = Fn2445(m, d, k)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		l = d
		n = k
		o = f
		p = 3
		goto a
	}
	H = bA
	goto Y
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = bE
	goto ac
ad:
	I = ab
	goto ae
af:
	ac = 1
	m.StepsLeft = b - 1
	bH = Fn4440(m, ac, I, w)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == ac {
		l = w
		n = I
		o = f
		p = 4
		goto a
	}
	ad = bH
	goto ag
ah:
	m.G0 = c + 32
	ae = ad
	goto e
C:
	m.G0 = h + 16
	aj = ag
	goto c
l:
	b6 = m.G1
	if b6 == 2 {
		goto ak
	}
	L = K
al:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto am
	}
	ak = 0
an:
	if base.B2i32(cd == 0)|base.B2i32(ak == 0) != 0 {
		goto ao
	}
ap:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
ar:
	am = 1
	cx = m.G1
	if cx == am {
		an = K
		ao = am
		goto b
	}
	goto m
ak:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto al
as:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + al
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = L
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + al
	goto ar
am:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ak = ck
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2486(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto as
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, a4, a5, a6, a7, a8, a9, j, ba, bb, bc, bd, be, bf, bg, d int32
	var bh, am, bi, u, bj, bk, v, bl, an, L, bm, bn, bo, bp, bq, N int32
	var br, bs, bt, c, ao, ap, bu, bv, bw, bx, by, bz, bA, k, bB, bC int32
	var aq, w, i, bD, bE, bF, l, bG, ar, bH, as, bI, bJ, O, bK, n int32
	var bL, at, bM, au, bN, P, bO, x, bP, bQ, bR, av, bS, bT, aw, y int32
	var ax, bU, bV, bW, ay, bX, z, A, B, bY, bZ, b0, b1, b2, b3, Q int32
	var b4, b5, b6, az, b7, R, b8, S, b9, o, ca, cb, cc, cd, ce, cf int32
	var cg, e, ch, ci, cj, ck, cl, cm, cn, co, aA, cp, cq, aB, T, cr int32
	var U, aC, V, W, cs, aD, ct, aE, p, cu, cv, cw, cx, cy, aF, cz int32
	var cA, cB, cC, cD, X, aG, cE, q, cF, aH, cG, r, cH, cI, cJ, cK int32
	var cL, cM, cN, f, cO, cP, cQ, cR, cS, cT, cU, cV, aI, cW, cX, aJ int32
	var Y, cY, Z, aK, aa, ab, cZ, aL, c0, aM, s, c1, c2, c3, c4, c5 int32
	var aN, c6, c7, c8, c9, da, ac, db, C, dc, D, dd, E, de, df, dg int32
	var dh, di, F, dj, dk, dl, dm, G, ad, ae, af, dn, do, dp, dq, dr int32
	var ds, dt, ag, du, dv, H, dw, aO, aP, dx, dy, t, dz, dA, dB, dC int32
	var ah, ai, aj, dD, dE, aQ, dF, aR, dG, aS, aT, aU, aV, aW, dH, dI int32
	var dJ, dK, dL, dM, I, dN, dO, dP, aX, dQ, aY, J, dR, aZ, dS, dT int32
	var ak, dU, K, dV, a0, dW, dX, a1, dY, dZ, al, d0, d1, d2, g, h int32
	var d3, d4, d5, d6, d7, a2, d8, d9, ea, eb, ec int32
	a3 = m.G1
	if a3 == 2 {
		goto k
	}
	j = l0
l:
	ba = m.G1
	if ba == 2 {
		goto m
	}
	d = 0
n:
	bh = m.G1
	if bh != 0 {
		goto o
	}
	am = base.B2i32(2 <= uint32(j))
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	u = j
r:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	v = u
t:
	bl = m.G1
	an = 0
	if base.B2i32(bl == an)|base.B2i32(d == an) != 0 {
		goto u
	}
	R = v
v:
	b8 = m.G1
	if b8 == 0 {
		J = R
		goto w
	}
	S = R
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	q = S
z:
	cF = m.G1
	if q != 0 {
		goto A
	}
	aH = 1
B:
	if aH != 0 {
		goto C
	}
	D = q
D:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	aY = D
F:
	J = aY
w:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
	ak = J
H:
	dU = m.G1
	if dU == 0 {
		goto I
	}
	K = ak
J:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
L:
	dX = m.G1
	if dX == 0 {
		goto M
	}
	a1 = K
N:
	dY = m.G1
	if dY == 0 {
		goto O
	}
	al = a1
P:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
R:
	d2 = m.G1
	if d2 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	j = a9
	goto l
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = h
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + a2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = g
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + a2
	m.StepsLeft = b
	return 0
m:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	d = bg
	goto n
o:
	am = l2
	goto p
q:
	if am != 0 {
		K = j
		goto J
	}
	u = base.B2i32(j != 1)
	goto r
s:
	if u != 0 {
		S = u
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = bk
	goto t
u:
	L = 0
	bm = m.G1
	if bm == 2 {
		goto T
	}
	c = v
	ao = L
	ap = L
U:
	bu = m.G1
	if bu == 2 {
		goto V
	}
	k = L
W:
	bB = m.G1
	if bB == 0 {
		goto X
	}
	w = ao
	i = ap
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
	l = w
aa:
	bG = m.G1
	if l != 0 {
		goto ab
	}
	ar = 1
ac:
	if ar != 0 {
		goto ad
	}
	n = l
ae:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(k == 1) != 0 {
		goto af
	}
	P = c
ag:
	bO = m.G1
	if bO == 0 {
		goto ah
	}
	x = P
ai:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(k == 2) != 0 {
		goto aj
	}
	av = x
ak:
	bS = m.G1
	if bS == 0 {
		goto al
	}
	aw = av
am:
	y = aw
	ax = n
an:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(k == 3) != 0 {
		goto ao
	}
	ay = y
ap:
	bX = m.G1
	if bX == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b7 = m.G1
	if b7 == 1 {
		g = v
		h = 0
		goto a
	}
	R = az
	goto v
T:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 12
	bq = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = br
	ao = bt
	ap = bs
	goto U
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = B
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = z
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	az = 0
	goto g
V:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	k = bA
	goto W
X:
	bC = m.G0
	aq = bC - 16
	m.G0 = aq
	w = base.B2i32(c == 0)
	i = aq
	goto Y
Z:
	if w != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 == 5 {
		y = c
		ax = w
		goto an
	}
h:
	bF = *(*int32)(unsafe.Add(a, _consts[30]))
	l = bF
	goto aa
ab:
	ar = bG
	goto ac
ad:
	bH = m.G1
	as = 0
	if base.B2i32(bH == as)|base.B2i32(k == as) != 0 {
		goto ar
	}
	O = l
as:
	bK = m.G1
	if bK == 0 {
		goto at
	}
au:
	n = O
	goto ae
ar:
	m.StepsLeft = b - 1
	bI = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		z = c
		A = l
		B = 0
		goto b
	}
	O = bI
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[30])) = O
	goto au
af:
	at = 0
	m.StepsLeft = b - 1
	bM = Fn7116(m, c, n, at, at, c)
	a = m.M
	b = m.StepsLeft
	au = 1
	bN = m.G1
	if bN == au {
		z = c
		A = n
		B = au
		goto b
	}
	P = bM
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	x = i + 12
	goto ai
aj:
	m.StepsLeft = b - 1
	bQ = Fn5960(m, x)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		z = x
		A = n
		B = 2
		goto b
	}
	av = bQ
	goto ak
al:
	bT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aw = bT
	goto am
ao:
	m.StepsLeft = b - 1
	bV = Fn2635(m, y)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		z = y
		A = ax
		B = 3
		goto b
	}
	ay = bV
	goto ap
aq:
	m.G0 = i + 16
	az = ay
	goto g
y:
	o = 0
	ca = m.G1
	if ca == 2 {
		goto av
	}
	e = 16904049
aw:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto ax
	}
	aA = o
ay:
	if base.B2i32(ch == 0)|base.B2i32(aA == 0) != 0 {
		goto az
	}
aA:
	cq = m.G1
	if cq == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = 1
	cE = m.G1
	if cE == aG {
		g = S
		h = aG
		goto a
	}
	q = X
	goto z
av:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	e = cg
	goto aw
aC:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aF
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = e
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aF
	X = 0
	goto e
ax:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aA = co
	goto ay
az:
	m.StepsLeft = b - 1
	Fn8079(m)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto aC
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	aB = Fn8196(m, e, 61)
	a = m.M
	b = m.StepsLeft
	if e == aB {
		goto aD
	}
	T = aB - e
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(T+e))))
	if cr != 0 {
		p = o
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[55]))
	if U == 0 {
		p = o
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if aC == 0 {
		p = o
		goto c
	}
	V = aC
	W = U + 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cs = Fn8204(m, e, V, T)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		goto aF
	}
aG:
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	if aE != 0 {
		V = aE
		W = W + 4
		goto aE
	}
	p = o
c:
	X = p
	goto e
aD:
	X = 0
	goto e
aH:
	p = aD + 1
	goto c
aF:
	aD = V + T
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if ct == 61 {
		goto aH
	}
	goto aG
A:
	aH = cF
	goto B
C:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(d == 2) != 0 {
		goto aI
	}
	C = q
aJ:
	dc = m.G1
	if dc|C == 0 {
		a1 = C
		goto N
	}
	D = C
	goto D
aI:
	r = 0
	cH = m.G1
	if cH == 2 {
		goto aK
	}
	f = 16896773
aL:
	cO = m.G1
	cP = m.G1
	if cP == 2 {
		goto aM
	}
	aI = r
aN:
	if base.B2i32(cO == 0)|base.B2i32(aI == 0) != 0 {
		goto aO
	}
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	db = m.G1
	if db == 1 {
		g = q
		h = 2
		goto a
	}
	C = ac
	goto aJ
aK:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	f = cN
	goto aL
aR:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aN
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = f
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aN
	ac = 0
	goto f
aM:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aI = cV
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn8079(m)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aR
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	aJ = Fn8196(m, f, 61)
	a = m.M
	b = m.StepsLeft
	if f == aJ {
		goto aS
	}
	Y = aJ - f
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(Y+f))))
	if cY != 0 {
		s = r
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[55]))
	if Z == 0 {
		s = r
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aK == 0 {
		s = r
		goto d
	}
	aa = aK
	ab = Z + 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cZ = Fn8204(m, f, aa, Y)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		goto aU
	}
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aM != 0 {
		aa = aM
		ab = ab + 4
		goto aT
	}
	s = r
d:
	ac = s
	goto f
aS:
	ac = 0
	goto f
aW:
	s = aL + 1
	goto d
aU:
	aL = aa + Y
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if c0 == 61 {
		goto aW
	}
	goto aV
E:
	E = 0
	de = m.G1
	if de == 2 {
		goto aX
	}
	G = D
	ad = E
	ae = E
	af = E
aY:
	dn = m.G1
	if dn == 2 {
		goto aZ
	}
	ag = E
a0:
	du = m.G1
	if du == 0 {
		goto a1
	}
	H = G
a2:
	dw = m.G1
	aO = 0
	if base.B2i32(dw == aO)|base.B2i32(ag == aO) != 0 {
		goto a3
	}
a4:
	dy = m.G1
	if dy == 0 {
		goto a5
	}
	t = H
a6:
	dz = m.G1
	if dz == 0 {
		goto a7
	}
	ah = ad
	ai = ae
	aj = af
a8:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(ag == 1) != 0 {
		goto a9
	}
	aR = t
ba:
	dG = m.G1
	if dG == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dQ = m.G1
	if dQ == 1 {
		g = D
		h = 3
		goto a
	}
	aY = aX
	goto F
aX:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(F)))
	dk = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = dj
	ad = dm
	ae = dk
	af = dl
	goto aY
j:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = aW
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aT
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 16
	aX = 0
	goto i
aZ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	ag = dt
	goto a0
a1:
	if G != 0 {
		t = G
		goto a6
	}
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	H = dv
	goto a2
a3:
	aP = 0
	m.StepsLeft = b - 1
	Fn2345(m, H, 16831967, aP)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aS = H
		aT = ad
		aU = ae
		aV = af
		aW = aP
		goto j
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	dA = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	dB = Fn8202(m, t)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = dB
	ai = dC
	aj = dA
	goto a8
a9:
	m.StepsLeft = b - 1
	dE = Fn5881(m, aj, t, ah, ai)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	dF = m.G1
	if dF == aQ {
		aS = t
		aT = ah
		aU = ai
		aV = aj
		aW = aQ
		goto j
	}
	aR = dE
	goto ba
bb:
	aX = aR
	goto i
G:
	aZ = 1
	m.StepsLeft = b - 1
	dS = Fn2590(m, J, aZ)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == aZ {
		g = J
		h = 4
		goto a
	}
	ak = dS
	goto H
I:
	m.StepsLeft = b
	return ak
K:
	a0 = 1
	m.StepsLeft = b - 1
	Fn6954(m, K, 0, a0)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == a0 {
		g = K
		h = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	al = dZ
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, al, 16793243, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		g = al
		h = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2685(m *base.Module, l0 int32, l1 int32) int32 {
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
	a8 = Fn2641(m, h, r)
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
		bs = *(*int32)(unsafe.Add(a, _consts[6]))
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
	bu = Fn1604(m, u, 2, ap)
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
	bL = *(*int32)(unsafe.Add(a, _consts[53]))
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
	b6 = *(*int32)(unsafe.Add(a, _consts[30]))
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
	b9 = Fn6292(m, 16842056, 7)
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
	*(*int32)(unsafe.Add(a, _consts[30])) = T
	goto aB
am:
	aB = 0
	m.StepsLeft = b - 1
	cd = Fn7116(m, d, n, aB, aB, d)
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
	ch = Fn5960(m, y)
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
	cm = Fn2635(m, z)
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
	D = 16848661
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
	cS = Fn2451(m, D, Z, aa)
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
	Fn2474(m, ac)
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
func Fn2731(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aI, aJ, aK, aL, aM, o, aN, aO, aP, aQ, i, e, X, Y, aR int32
	var aS, aT, aU, aV, aW, aX, f, aY, aZ, Z, g, p, a0, a1, aa, a2 int32
	var a3, a4, a5, a6, a7, a8, q, a9, ba, bb, bc, bd, be, bf, bg, ab int32
	var ac, bh, bi, ad, bj, bk, bl, bm, bn, bo, ae, bp, bq, br, bs, bt int32
	var af, bu, ag, h, bv, ah, bw, bx, by, bz, bA, bB, bC, c, bD, bE int32
	var bF, bG, bH, bI, bJ, z, bK, A, bL, bM, ai, aj, ak, B, bN, al int32
	var bO, bP, bQ, am, bR, bS, an, bT, bU, bV, bW, bX, ao, bY, bZ, b0 int32
	var b1, b2, ap, aq, b3, C, b4, ar, b5, D, d, b6, as, b7, b8, b9 int32
	var ca, cb, cc, cd, r, ce, cf, cg, ch, ci, cj, ck, s, cl, at, cm int32
	var au, cn, co, t, cp, av, aw, cq, cr, E, cs, ax, ct, cu, cv, F int32
	var cw, cx, cy, G, H, cz, cA, cB, cC, cD, ay, cE, cF, cG, cH, cI int32
	var cJ, cK, az, cL, u, cM, cN, cO, cP, cQ, cR, I, cS, cT, cU, v int32
	var J, K, cV, cW, cX, cY, cZ, c0, c1, c2, aA, aB, c3, c4, aC, c5 int32
	var c6, c7, c8, c9, da, db, L, dc, dd, de, aD, df, N, dg, O, dh int32
	var di, dj, P, Q, dk, dl, dm, dn, do, dp, R, dq, dr, ds, w, S int32
	var T, dt, du, dv, dw, dx, dy, dz, U, dA, aE, dB, dC, V, dD, aF int32
	var dE, dF, aG, aH, dG, dH, dI, dJ, dK, dL, W, dM, dN, dO, dP, dQ int32
	var dR, j, k, l, n, dS, dT, dU, dV, dW, dX, x, dY, dZ, d0 int32
	y = 0
	aI = m.G1
	if aI == 2 {
		goto j
	}
	i = l0
	e = l1
	X = y
	Y = y
k:
	aR = m.G1
	if aR == 2 {
		goto l
	}
	f = y
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	g = X
	p = Y
o:
	a0 = m.G1
	if a0|p != 0 {
		goto p
	}
	h = e >> 1
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	C = i
s:
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	D = C
	d = e
u:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	u = D
y:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	N = u
A:
	dg = m.G1
	if dg != 0 {
		goto B
	}
	O = base.B2i32(N != -1)
C:
	dh = m.G1
	if dh == 0 {
		goto D
	}
	P = O
	Q = d
E:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	dQ = m.G1
	if dQ == 0 {
		goto H
	}
I:
	dR = m.G1
	if dR == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = aN
	e = aQ
	X = aO
	Y = aP
	goto k
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = n
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	m.StepsLeft = b
	return 0
l:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	f = aX
	goto m
n:
	aZ = m.G0
	Z = aZ - 16
	m.G0 = Z
	g = Z
	p = base.B2i32(e&1 == 0)
	goto o
p:
	a1 = m.G1
	aa = 0
	if base.B2i32(a1 == aa)|base.B2i32(f == aa) != 0 {
		goto K
	}
	ag = p
L:
	h = ag
	goto q
K:
	a2 = m.G1
	if a2 == 2 {
		goto M
	}
	q = e
N:
	a9 = m.G1
	ba = m.G1
	if ba == 2 {
		goto O
	}
	ab = 0
P:
	if base.B2i32(a9 == 0)|base.B2i32(ab == 0) != 0 {
		goto Q
	}
	ad = q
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
		j = i
		k = e
		l = p
		n = 0
		goto a
	}
	ag = af
	goto L
M:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	q = a8
	goto N
T:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ac
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + ae
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = q
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ae
	af = 0
	goto d
O:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ab = bg
	goto P
Q:
	ac = 0
	m.StepsLeft = b - 1
	bh = Fn4279(m, q, ac)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto T
	}
	ad = bh
	goto R
S:
	af = ad
	goto d
r:
	ah = 0
	bw = m.G1
	if bw == 2 {
		goto U
	}
	c = i
V:
	bD = m.G1
	if bD == 2 {
		goto W
	}
	z = ah
X:
	bK = m.G1
	if bK != 0 {
		goto Y
	}
	A = base.B2i32(c == 0)
Z:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto aa
	}
	if A != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&2048 != 0 {
		goto b
	}
	aj = base.B2i32(ai&16415 != 16389)
ab:
	if aj != 0 {
		goto ac
	}
	ak = 1
ad:
	B = 0
	bN = m.G1
	if base.B2i32(bN == B)|base.B2i32(z == B) != 0 {
		goto ae
	}
	al = B
af:
	if al != 0 {
		goto ag
	}
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(z == 1) != 0 {
		goto aj
	}
ak:
	bS = m.G1
	if bS == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = 1
	b3 = m.G1
	if b3 == aq {
		j = i
		k = e
		l = h
		n = aq
		goto a
	}
	C = ap
	goto s
U:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	c = bC
	goto V
f:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = an
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ao
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + ao
	ap = 0
	goto e
W:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	z = bJ
	goto X
Y:
	A = ah
	goto Z
aa:
	aj = A
	goto ab
ac:
	ak = bL
	goto ad
ae:
	al = ak
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		an = 0
		goto f
	}
	goto ah
ai:
	ap = c
	goto e
aj:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	am = 1
	bR = m.G1
	if bR == am {
		an = am
		goto f
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ar = C + 12
	b5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	D = ar
	d = b5
	goto u
v:
	as = 0
	b7 = m.G1
	if b7 == 2 {
		goto am
	}
	r = d
an:
	ce = m.G1
	if ce == 2 {
		goto ao
	}
	s = as
ap:
	cl = m.G1
	if cl != 0 {
		goto aq
	}
	at = base.B2i32(r == 0)
ar:
	cm = m.G1
	if cm == 0 {
		goto as
	}
	t = r
at:
	cp = m.G1
	av = 0
	if base.B2i32(cp == av)|base.B2i32(s == av) != 0 {
		goto au
	}
av:
	cr = m.G1
	if cr == 0 {
		goto aw
	}
	E = t
ax:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(s == 1) != 0 {
		goto ay
	}
az:
	cu = m.G1
	if cu == 0 {
		goto aA
	}
	F = E
aB:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(s == 2) != 0 {
		goto aC
	}
aD:
	cy = m.G1
	if cy == 0 {
		goto aE
	}
g:
	cJ = m.G1
	if cJ == 1 {
		j = D
		k = d
		l = h
		n = 2
		goto a
	}
	goto w
am:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	r = cd
	goto an
c:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = H
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + ay
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = G
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + ay
	goto g
ao:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	s = ck
	goto ap
aq:
	at = as
	goto ar
as:
	if at != 0 {
		co = *(*int32)(unsafe.Add(a, _consts[16]))
		t = co
		goto at
	}
	au = *(*int32)(unsafe.Add(a, uint32(r+8)))
	cn = base.B2i32(au < 0)
	if au < 0 {
		E = cn
		goto ax
	}
	goto g
au:
	aw = 0
	m.StepsLeft = b - 1
	Fn2345(m, t, 16834645, aw)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		G = t
		H = aw
		goto c
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	ax = 1
	ct = m.G1
	if ct == ax {
		G = E
		H = ax
		goto c
	}
	goto az
aA:
	cv = *(*int32)(unsafe.Add(a, _consts[16]))
	F = cv
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2345(m, F, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		G = F
		H = 2
		goto c
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	az = 8
	cL = *(*int32)(unsafe.Add(a, uint32(d+az)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cL
	u = g + az
	goto y
z:
	cN = m.G1
	if cN == 2 {
		goto aF
	}
	v = d
	J = 1824
	K = u
aG:
	cV = m.G1
	cW = m.G1
	if cW == 2 {
		goto aH
	}
	aA = 0
aI:
	if base.B2i32(cV == 0)|base.B2i32(aA == 0) != 0 {
		goto aJ
	}
	aC = v
aK:
	c5 = m.G1
	if c5 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	df = m.G1
	if df == 1 {
		j = u
		k = d
		l = h
		n = 3
		goto a
	}
	N = aD
	goto A
aF:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(I)))
	cT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	v = cS
	J = cT
	K = cU
	goto aG
aM:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aB
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	aD = 0
	goto h
aH:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aA = c2
	goto aI
aJ:
	aB = 0
	m.StepsLeft = b - 1
	c3 = Fn6455(m, v, J, K, aB)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aM
	}
	aC = c3
	goto aK
aL:
	aD = aC
	goto h
B:
	O = N
	goto C
D:
	if O != 0 {
		goto I
	}
	di = *(*int32)(unsafe.Add(a, uint32(d+24)))
	dj = *(*int32)(unsafe.Add(a, _consts[53]))
	P = dj
	Q = di
	goto E
F:
	dl = m.G1
	if dl == 2 {
		goto aN
	}
	w = 16872258
	S = P
	T = Q
aO:
	dt = m.G1
	if dt == 2 {
		goto aP
	}
	U = 0
aQ:
	dA = m.G1
	aE = 0
	if base.B2i32(dA == aE)|base.B2i32(U == aE) != 0 {
		goto aR
	}
	V = w
aS:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(U == 1) != 0 {
		goto aT
	}
aU:
	dF = m.G1
	if dF == 0 {
		goto aV
	}
aW:
	dP = m.G1
	if dP == 1 {
		j = P
		k = Q
		l = h
		n = 4
		goto a
	}
	goto G
aN:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(R)))
	dr = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+8))
	w = dq
	S = dr
	T = ds
	goto aO
i:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aH
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = T
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto aW
aP:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	U = dz
	goto aQ
aR:
	m.StepsLeft = b - 1
	dB = Fn2451(m, w, S, T)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		aG = w
		aH = 0
		goto i
	}
	V = dB
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2474(m, V)
	a = m.M
	b = m.StepsLeft
	aF = 1
	dE = m.G1
	if dE == aF {
		aG = V
		aH = aF
		goto i
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn2742(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, w, ae, af, ag, c, i, D, ah, ai, aj int32
	var ak, al, am, an, j, ao, d, ap, aq, E, F, G, e, f, ar, x int32
	var H, as, I, at, au, av, J, aw, o, ax, y, K, p, ay, L, az int32
	var aA, aB, aC, aD, N, aE, aF, q, O, aG, aH, aI, aJ, aK, aL, aM int32
	var P, aN, aO, r, aP, Q, z, aQ, aR, g, aS, R, aT, S, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, U, V, a3, A, a4, h, k, l int32
	var a5, a6, a7, W, X, Y, a8, a9, B, ba, bb, bc, s, t, u, v int32
	var bd, be, bf, bg, bh, bi, C, bj, bk, bl int32
	n = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	i = n
	D = n
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	j = n
g:
	ao = m.G1
	if ao != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	G = n
	e = i
	f = d
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
m:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(j == I) != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	p = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	A = p
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	h = A
	k = e
	l = f
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	W = h
	X = k
	Y = l
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	B = W
B:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 3) != 0 {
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
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ae
	i = ag
	D = af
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
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	j = an
	goto g
h:
	d = D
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
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 != 12 {
		h = c
		k = i
		l = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	if x == 17890920 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if H != 0 {
		x = H
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, f, 17890920)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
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
	o = J
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o+144))))
	if ax == 0 {
		W = o
		X = e
		Y = f
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if uint32(y) <= 1073741823 {
		goto I
	}
	p = y
	goto s
G:
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aw
	goto H
I:
	K = 1
	m.StepsLeft = b
	return y<<(uint(K)%32) | K
t:
	L = 0
	az = m.G1
	if az == 2 {
		goto J
	}
	q = p
	O = L
K:
	aG = m.G1
	if aG == 2 {
		goto L
	}
	P = L
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
	r = O
O:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(P == Q) != 0 {
		goto P
	}
	g = r
Q:
	aS = m.G1
	if aS == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a3 = m.G1
	if a3 == V {
		s = p
		t = e
		u = f
		v = V
		goto a
	}
	A = U
	goto u
J:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = aE
	O = aF
	goto K
S:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto c
L:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aM
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	r = aO
	goto O
P:
	z = 1
	m.StepsLeft = b - 1
	aQ = Fn1604(m, r, z, z)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == z {
		goto S
	}
	g = aQ
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R&16384 != 0 {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = q
	S = 1
U:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = S
	U = g
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = R&-16744449 | 32768
	S = q
	goto U
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn2372(m, h, 16795558)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = h
		t = k
		u = l
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[28]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = B
		t = X
		u = Y
		v = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2744(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, w, ae, af, ag, c, i, D, ah, ai, aj int32
	var ak, al, am, an, j, ao, d, ap, aq, E, F, G, e, f, ar, x int32
	var H, as, I, at, au, av, J, aw, o, ax, y, K, p, ay, L, az int32
	var aA, aB, aC, aD, N, aE, aF, q, O, aG, aH, aI, aJ, aK, aL, aM int32
	var P, aN, aO, r, aP, Q, z, aQ, aR, g, aS, R, aT, S, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, U, V, a3, A, a4, h, k, l int32
	var a5, a6, a7, W, X, Y, a8, a9, B, ba, bb, bc, s, t, u, v int32
	var bd, be, bf, bg, bh, bi, C, bj, bk, bl int32
	n = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	i = n
	D = n
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	j = n
g:
	ao = m.G1
	if ao != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	G = n
	e = i
	f = d
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
m:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(j == I) != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	p = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	A = p
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	h = A
	k = e
	l = f
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	W = h
	X = k
	Y = l
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	B = W
B:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 3) != 0 {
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
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ae
	i = ag
	D = af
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
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	j = an
	goto g
h:
	d = D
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
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 != 12 {
		h = c
		k = i
		l = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	if x == 17890920 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if H != 0 {
		x = H
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, f, 17890920)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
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
	o = J
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o+144))))
	if ax == 0 {
		W = o
		X = e
		Y = f
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if uint32(y) <= 1073741823 {
		goto I
	}
	p = y
	goto s
G:
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aw
	goto H
I:
	K = 1
	m.StepsLeft = b
	return y<<(uint(K)%32) | K
t:
	L = 0
	az = m.G1
	if az == 2 {
		goto J
	}
	q = p
	O = L
K:
	aG = m.G1
	if aG == 2 {
		goto L
	}
	P = L
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
	r = O
O:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(P == Q) != 0 {
		goto P
	}
	g = r
Q:
	aS = m.G1
	if aS == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a3 = m.G1
	if a3 == V {
		s = p
		t = e
		u = f
		v = V
		goto a
	}
	A = U
	goto u
J:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = aE
	O = aF
	goto K
S:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto c
L:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aM
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	r = aO
	goto O
P:
	z = 1
	m.StepsLeft = b - 1
	aQ = Fn1604(m, r, z, z)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == z {
		goto S
	}
	g = aQ
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R&16384 != 0 {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = q
	S = 1
U:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = S
	U = g
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = R&-16744449 | 32768
	S = q
	goto U
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn2372(m, h, 16795558)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = h
		t = k
		u = l
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[28]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = B
		t = X
		u = Y
		v = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2745(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, w, ae, af, ag, c, i, D, ah, ai, aj int32
	var ak, al, am, an, j, ao, d, ap, aq, E, F, G, e, f, ar, x int32
	var H, as, I, at, au, av, J, aw, o, ax, y, K, p, ay, L, az int32
	var aA, aB, aC, aD, N, aE, aF, q, O, aG, aH, aI, aJ, aK, aL, aM int32
	var P, aN, aO, r, aP, Q, z, aQ, aR, g, aS, R, aT, S, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, U, V, a3, A, a4, h, k, l int32
	var a5, a6, a7, W, X, Y, a8, a9, B, ba, bb, bc, s, t, u, v int32
	var bd, be, bf, bg, bh, bi, C, bj, bk, bl int32
	n = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	i = n
	D = n
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	j = n
g:
	ao = m.G1
	if ao != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	G = n
	e = i
	f = d
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
m:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(j == I) != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	p = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	A = p
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	h = A
	k = e
	l = f
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	W = h
	X = k
	Y = l
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	B = W
B:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 3) != 0 {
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
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ae
	i = ag
	D = af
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
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	j = an
	goto g
h:
	d = D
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
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 != 12 {
		h = c
		k = i
		l = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	if x == 17890920 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if H != 0 {
		x = H
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, f, 17890920)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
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
	o = J
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o+144))))
	if ax == 0 {
		W = o
		X = e
		Y = f
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+32)))
	if uint32(y) <= 1073741823 {
		goto I
	}
	p = y
	goto s
G:
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aw
	goto H
I:
	K = 1
	m.StepsLeft = b
	return y<<(uint(K)%32) | K
t:
	L = 0
	az = m.G1
	if az == 2 {
		goto J
	}
	q = p
	O = L
K:
	aG = m.G1
	if aG == 2 {
		goto L
	}
	P = L
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
	r = O
O:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(P == Q) != 0 {
		goto P
	}
	g = r
Q:
	aS = m.G1
	if aS == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a3 = m.G1
	if a3 == V {
		s = p
		t = e
		u = f
		v = V
		goto a
	}
	A = U
	goto u
J:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = aE
	O = aF
	goto K
S:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto c
L:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aM
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	r = aO
	goto O
P:
	z = 1
	m.StepsLeft = b - 1
	aQ = Fn1604(m, r, z, z)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == z {
		goto S
	}
	g = aQ
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R&16384 != 0 {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = q
	S = 1
U:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = S
	U = g
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = R&-16744449 | 32768
	S = q
	goto U
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn2372(m, h, 16795558)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = h
		t = k
		u = l
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[28]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = B
		t = X
		u = Y
		v = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2748(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, w, ae, af, ag, c, i, D, ah, ai, aj int32
	var ak, al, am, an, j, ao, d, ap, aq, E, F, G, e, f, ar, x int32
	var H, as, I, at, au, av, J, aw, o, ax, y, K, p, ay, L, az int32
	var aA, aB, aC, aD, N, aE, aF, q, O, aG, aH, aI, aJ, aK, aL, aM int32
	var P, aN, aO, r, aP, Q, z, aQ, aR, g, aS, R, aT, S, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, U, V, a3, A, a4, h, k, l int32
	var a5, a6, a7, W, X, Y, a8, a9, B, ba, bb, bc, s, t, u, v int32
	var bd, be, bf, bg, bh, bi, C, bj, bk, bl int32
	n = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	i = n
	D = n
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	j = n
g:
	ao = m.G1
	if ao != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	G = n
	e = i
	f = d
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
m:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(j == I) != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	p = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	A = p
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	h = A
	k = e
	l = f
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	W = h
	X = k
	Y = l
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	B = W
B:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 3) != 0 {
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
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = ae
	i = ag
	D = af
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
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	j = an
	goto g
h:
	d = D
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
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 != 12 {
		h = c
		k = i
		l = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	if x == 17890920 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if H != 0 {
		x = H
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, f, 17890920)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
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
	o = J
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o+144))))
	if ax == 0 {
		W = o
		X = e
		Y = f
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+56)))
	if uint32(y) <= 1073741823 {
		goto I
	}
	p = y
	goto s
G:
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aw
	goto H
I:
	K = 1
	m.StepsLeft = b
	return y<<(uint(K)%32) | K
t:
	L = 0
	az = m.G1
	if az == 2 {
		goto J
	}
	q = p
	O = L
K:
	aG = m.G1
	if aG == 2 {
		goto L
	}
	P = L
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
	r = O
O:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(P == Q) != 0 {
		goto P
	}
	g = r
Q:
	aS = m.G1
	if aS == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a3 = m.G1
	if a3 == V {
		s = p
		t = e
		u = f
		v = V
		goto a
	}
	A = U
	goto u
J:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = aE
	O = aF
	goto K
S:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto c
L:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aM
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	r = aO
	goto O
P:
	z = 1
	m.StepsLeft = b - 1
	aQ = Fn1604(m, r, z, z)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == z {
		goto S
	}
	g = aQ
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R&16384 != 0 {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = q
	S = 1
U:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = S
	U = g
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = R&-16744449 | 32768
	S = q
	goto U
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn2372(m, h, 16795558)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = h
		t = k
		u = l
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[28]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		s = B
		t = X
		u = Y
		v = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3008(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ag, ah, ai, aj, ak, o, al, am, H, I, an, ao, ap, aq, ar int32
	var as, at, J, au, av, p, q, K, r, L, aw, g, ax, h, ay, az int32
	var N, aA, aB, aC, aD, O, aE, P, aF, d, Q, aG, e, aH, aI, aJ int32
	var f, aK, aL, aM, s, t, u, v, w, aN, R, i, aO, aP, aQ, aR int32
	var aS, j, aT, aU, aV, S, T, U, aW, aX, aY, aZ, a0, a1, a2, x int32
	var a3, a4, y, V, a5, k, l, z, a6, W, a7, a8, c, a9, A, ba int32
	var bb, bc, X, bd, be, Y, Z, aa, bf, bg, bh, bi, bj, bk, n, bl int32
	var bm, bn, ab, bo, ac, bp, bq, br, bs, bt, bu, bv, B, bw, bx, by int32
	var bz, ad, C, ae, bA, af, D, E, bB, F float64
	G = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	H = l0
	I = G
	ad = float64(0)
h:
	an = m.G1
	if an == 2 {
		goto i
	}
	J = G
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	v = H
	w = I
	E = ad
l:
	aN = m.G1
	R = 0
	if base.B2i32(aN == R)|base.B2i32(J == R) != 0 {
		goto m
	}
	ac = v
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	bz = *(*float64)(unsafe.Add(a, uint32(o)+4))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	H = al
	I = am
	ad = bz
	goto h
p:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	*(*float64)(unsafe.Add(a, uint32(B)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = w
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	m.StepsLeft = b
	return 0
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	J = at
	goto j
k:
	av = m.G0
	p = av - 16
	m.G0 = p
	q = 0
	C = float64(0)
	K = *(*int32)(unsafe.Add(a, _consts[48]))
	if K == q {
		goto q
	}
	g = K
r:
	if g != 0 {
		goto s
	}
t:
	h = g
b:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if ay == 1 {
		goto u
	}
v:
	if h == 0 {
		goto w
	}
	O = h + 328
x:
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aE
y:
	d = P
z:
	Q = *(*int32)(unsafe.Add(a, uint32(d+560)))
	aG = base.B2i32(Q == 0)
	if Q == 0 {
		u = aG
		D = C
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+584)))
	aH = base.B2i32(e == 0)
	if e == 0 {
		u = aH
		D = C
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+588)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d+568)))
	f = 0
	ae = C
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 0 {
		s = f
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+580)))
	if aK != e {
		s = f
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+576)))
	aM = base.I32_rem_u_s(aL+f, e)
	s = aM
d:
	bA = *(*float64)(unsafe.Add(a, uint32(aJ+s*104+8)))
	af = base.F64_add(ae, bA)
	t = f + 1
	if e != t {
		f = t
		ae = af
		goto A
	}
	u = t
	D = af
c:
	v = u
	w = p
	E = D
	goto l
B:
	aF = *(*int32)(unsafe.Add(a, uint32(g+328)))
	d = aF
	goto z
q:
	r = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = r
	if r == 0 {
		h = q
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if L == 0 {
		h = q
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(L+12)))
	g = aw
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, _consts[49]))
	if ax == 0 {
		goto B
	}
	goto t
u:
	az = *(*int32)(unsafe.Add(a, _consts[57]))
	N = az + 616
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if aA != 0 {
		O = N
		goto x
	}
	goto v
w:
	aB = *(*int32)(unsafe.Add(a, _consts[57]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+32)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+328)))
	P = aD
	goto y
m:
	i = 0
	aO = m.G1
	if aO == 2 {
		goto C
	}
	F = E
	S = i
	T = i
	U = i
D:
	aW = m.G1
	if aW == 2 {
		goto E
	}
	x = i
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	k = S
	l = T
	z = U
H:
	a6 = m.G1
	W = 0
	if base.B2i32(a6 == W)|base.B2i32(x == W) != 0 {
		goto I
	}
	c = k
J:
	a9 = m.G1
	if a9 == 0 {
		goto K
	}
	A = l
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
N:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
a:
	be = m.G1
	if be == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		goto p
	}
	ac = ab
	goto n
C:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aS)))
	bB = *(*float64)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = bB
	S = aV
	T = aT
	U = aU
	goto D
f:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*float64)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ab = 0
	goto e
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	x = a2
	goto F
G:
	a4 = m.G0
	y = a4 - 16
	m.G0 = y
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	a5 = *(*int32)(unsafe.Add(a, _consts[58]))
	k = V
	l = a5
	z = y
	goto H
I:
	m.StepsLeft = b - 1
	a7 = Fn2814(m, k, l, 4, 20)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		Y = k
		Z = l
		aa = 0
		goto f
	}
	c = a7
	goto J
K:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = F
	A = base.B2i32(c == 0)
	goto L
M:
	if A != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bb&8 != 0 {
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	bd = m.G1
	if bd == X {
		Y = c
		Z = A
		aa = X
		goto f
	}
	goto a
P:
	m.G0 = z + 16
	ab = c
	goto e
o:
	m.G0 = w + 16
	m.StepsLeft = b
	return ac
}
func Fn3011(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ap, aq, ar, as, at, q, au, av, aw, d, R, S, ax, ay, az int32
	var aA, aB, aC, aD, T, aE, aF, aG, aH, aI, r, s, t, aJ, U, aK int32
	var aL, aM, aN, aO, u, aP, aQ, aR, h, v, e, aS, aT, aU, aV, aW int32
	var aX, aY, i, aZ, V, w, a0, a1, a2, a3, a4, j, a5, a6, a7, a8 int32
	var x, y, z, A, a9, ba, bb, bc, bd, be, bf, B, bg, W, bh, bi int32
	var c, bj, X, bk, bl, Y, C, bm, Z, bn, bo, aa, ab, ac, bp, bq int32
	var br, bs, bt, bu, k, bv, bw, bx, ad, by, l, bz, ae, bA, bB, bC int32
	var bD, bE, D, bF, bG, bH, E, F, af, bI, bJ, bK, bL, bM, bN, bO int32
	var G, bP, bQ, f, bR, n, o, bS, ag, bT, bU, ah, bV, p, bW, H int32
	var bX, bY, ai, bZ, aj, ak, b0, b1, b2, b3, b4, b5, I, b6, b7, b8 int32
	var al, am, b9, J, ca, cb, cc, cd, ce, cf, cg, ch, K, ci, cj, ck int32
	var cl, cm, cn, co, cp, an, cq, cr, cs, ct, cu, cv, cw, ao, cx, cy int32
	var cz, cA, cB, cC, cD, L, N, O, cE, cF, cG, cH, cI, cJ, P, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, Q, cV, cW, cX int32
	g = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	d = l0
	R = g
	S = g
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	T = g
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	r = d
	s = R
	t = S
k:
	aJ = m.G1
	U = 0
	if base.B2i32(aJ == U)|base.B2i32(T == U) != 0 {
		goto l
	}
m:
	cO = m.G1
	if cO == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d = au
	R = aw
	S = av
	goto g
o:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = s
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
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
	T = aD
	goto i
j:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	r = aI
	s = aG
	t = aF
	goto k
l:
	aK = m.G1
	if aK == 2 {
		goto p
	}
	h = s
	v = r
	e = t
q:
	aS = m.G1
	if aS == 2 {
		goto r
	}
	i = g
s:
	aZ = m.G1
	V = 0
	if base.B2i32(aZ == V)|base.B2i32(i == V) != 0 {
		goto t
	}
	l = h
u:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	J = e
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	cD = m.G1
	if cD == 0 {
		goto z
	}
A:
	cN = m.G1
	if cN == 1 {
		goto o
	}
	goto m
p:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	h = aQ
	v = aR
	e = aP
	goto q
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = O
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = v
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	goto A
r:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	i = aY
	goto s
t:
	w = 0
	a0 = m.G1
	if a0 == 2 {
		goto B
	}
	x = h
	y = v
	z = w
	A = w
C:
	a9 = m.G1
	if a9 == 2 {
		goto D
	}
	B = w
E:
	bg = m.G1
	W = 0
	if base.B2i32(bg == W)|base.B2i32(B == W) != 0 {
		goto F
	}
	c = A
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	C = z
I:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(B == 1) != 0 {
		goto J
	}
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	by = m.G1
	if by == 1 {
		L = h
		N = e
		O = 0
		goto a
	}
	l = ad
	goto u
B:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = a5
	y = a8
	z = a6
	A = a7
	goto C
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ac
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ab
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	ad = 0
	goto b
D:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	B = bf
	goto E
F:
	m.StepsLeft = b - 1
	bh = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		aa = z
		ab = A
		ac = 0
		goto c
	}
	c = bh
	goto G
H:
	X = c + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bk&32 != 0 {
		goto M
	}
	Y = X
N:
	C = Y
	goto I
M:
	bl = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bl
	goto N
J:
	m.StepsLeft = b - 1
	Fn5799(m, c, C, x, y)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bn = m.G1
	if bn == Z {
		aa = C
		ab = c
		ac = Z
		goto c
	}
	goto K
L:
	ad = c
	goto b
v:
	ae = 0
	bA = m.G1
	if bA == 2 {
		goto O
	}
	E = e
	F = l
	af = ae
P:
	bI = m.G1
	if bI == 2 {
		goto Q
	}
	G = ae
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	n = F
	o = af
T:
	bS = m.G1
	ag = 0
	if base.B2i32(bS == ag)|base.B2i32(G == ag) != 0 {
		goto U
	}
	ah = n
V:
	bV = m.G1
	if bV != 0 {
		goto W
	}
	p = o + 8
X:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(G == 1) != 0 {
		goto Y
	}
	ai = p
Z:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	b9 = m.G1
	if b9 == am {
		L = l
		N = e
		O = am
		goto a
	}
	J = al
	goto w
O:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	bG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = bF
	F = bH
	af = bG
	goto P
e:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ak
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 12
	al = 0
	goto d
Q:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	G = bO
	goto R
S:
	bQ = m.G0
	f = bQ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	bR = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bR
	n = f + 8
	o = f
	goto T
U:
	m.StepsLeft = b - 1
	bT = Fn5960(m, n)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		aj = n
		ak = 0
		goto e
	}
	ah = bT
	goto V
W:
	p = ah
	goto X
Y:
	H = 1
	m.StepsLeft = b - 1
	bX = Fn4440(m, H, p, E)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == H {
		aj = p
		ak = H
		goto e
	}
	ai = bX
	goto Z
aa:
	m.G0 = o + 16
	al = ai
	goto d
x:
	cb = m.G1
	if cb == 2 {
		goto ab
	}
	K = J
ac:
	ci = m.G1
	cj = m.G1
	if cj == 2 {
		goto ad
	}
	an = 0
ae:
	if base.B2i32(ci == 0)|base.B2i32(an == 0) != 0 {
		goto af
	}
ag:
	cr = m.G1
	if cr == 0 {
		goto ah
	}
ai:
	cC = m.G1
	if cC == 1 {
		L = l
		N = J
		O = 2
		goto a
	}
	goto y
ab:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	K = ch
	goto ac
aj:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + ao
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = K
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + ao
	goto ai
ad:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	an = cp
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2486(m, K, 6, 10)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto aj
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
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3091(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ak, al, am, an, ao, f, ap, aq, ar, as, at, g, K, L, N int32
	var n, au, av, aw, ax, ay, az, aA, h, aB, O, P, o, i, d, aC int32
	var aD, p, aE, Q, R, aF, aG, c, aH, aI, q, aJ, aK, aL, aM, aN int32
	var aO, S, aP, aQ, r, C, aR, aS, aT, aU, aV, aW, aX, aY, T, aZ int32
	var a0, U, a1, a2, a3, a4, a5, a6, a7, V, a8, a9, ba, W, X, bb int32
	var j, bc, bd, Y, k, s, t, be, u, bf, bg, bh, bi, bj, bk, D int32
	var bl, bm, bn, E, F, G, bo, bp, bq, br, bs, bt, bu, bv, Z, bw int32
	var bx, by, bz, bA, bB, bC, bD, H, bE, bF, bG, bH, bI, I, bJ, bK int32
	var bL, bM, bN, bO, aa, bP, bQ, v, J, bR, bS, bT, bU, bV, bW, bX int32
	var bY, ab, bZ, b0, ac, b1, b2, b3, b4, b5, b6, b7, ad, b8, b9, ca int32
	var ae, cb, af, cc, cd, ag, ah, ai, aj, ce, w, x, y, z, A, B int32
	var cf, cg, ch, ci, cj, ck, l, cl, cm, cn int32
	_ = bw
	e = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	g = l0
	K = e
	L = e
	N = e
	n = e
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	h = e
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	o = K
	i = L
	d = N
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	p = g
l:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(h == Q) != 0 {
		goto m
	}
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
	c = p
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	q = o
r:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	j = q
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	k = i
	s = d
	t = n
v:
	be = m.G1
	if be == 0 {
		goto w
	}
	u = j
x:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	bI = m.G1
	if bI == 0 {
		goto A
	}
	I = u
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	af = I
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	ag = af
F:
	ah = c
	ai = ag
	aj = s
G:
	ce = m.G1
	if ce == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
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
	g = ap
	K = at
	L = aq
	N = ar
	n = as
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = B
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = A
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	m.StepsLeft = b
	return
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	h = aA
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(uint32(O) >> 25)
	o = O
	i = base.B2i32(P == 127)
	d = P
	goto j
k:
	if i != 0 {
		c = g
		goto p
	}
	if d != 0 {
		ah = g
		ai = o
		aj = d
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, _consts[14]))
	p = aD
	goto l
m:
	R = 0
	m.StepsLeft = b - 1
	Fn2345(m, p, 16782742, R)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		w = p
		x = o
		y = i
		z = d
		A = n
		B = R
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aI = *(*int32)(unsafe.Add(a, _consts[59]))
	q = aI
	goto r
s:
	aK = m.G1
	if aK == 2 {
		goto J
	}
	r = c
	C = q
K:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto L
	}
	T = 0
M:
	if base.B2i32(aR == 0)|base.B2i32(T == 0) != 0 {
		goto N
	}
	U = r
O:
	a1 = m.G1
	if a1 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bb = m.G1
	if bb == X {
		w = c
		x = q
		y = i
		z = d
		A = n
		B = X
		goto a
	}
	j = W
	goto t
J:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	r = aP
	C = aQ
	goto K
Q:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(V))) = r
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = C
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	W = 0
	goto b
L:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	T = aY
	goto M
N:
	m.StepsLeft = b - 1
	aZ = Fn6838(m, r, C, 2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto Q
	}
	U = aZ
	goto O
P:
	W = U
	goto b
u:
	bd = *(*int32)(unsafe.Add(a, _consts[59]))
	Y = j >> 1
	k = bd
	s = Y
	t = base.B2i32(uint32(Y) < 128)
	goto v
w:
	if t != 0 {
		I = j
		goto B
	}
	u = j | 1 - 2
	goto x
y:
	bg = m.G1
	if bg == 2 {
		goto R
	}
	E = c
	F = k
	G = u
S:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto T
	}
	Z = 0
U:
	if base.B2i32(bo == 0)|base.B2i32(Z == 0) != 0 {
		goto V
	}
c:
	bH = m.G1
	if bH == 1 {
		w = c
		x = u
		y = k
		z = s
		A = t
		B = 2
		goto a
	}
	goto z
R:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	bm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = bl
	F = bm
	G = bn
	goto S
W:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	goto c
T:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	Z = bv
	goto U
V:
	m.StepsLeft = b - 1
	bw = Fn6854(m, E, F, G)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto W
	}
	goto c
A:
	m.StepsLeft = b
	return
C:
	bK = m.G1
	if bK == 2 {
		goto X
	}
	v = c
	J = k
Y:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto Z
	}
	ab = 0
aa:
	if base.B2i32(bR == 0)|base.B2i32(ab == 0) != 0 {
		goto ab
	}
	ac = v
ac:
	b1 = m.G1
	if b1 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		w = c
		x = I
		y = k
		z = s
		A = t
		B = 3
		goto a
	}
	af = ae
	goto D
X:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	v = bP
	J = bQ
	goto Y
ae:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = v
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = J
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	ae = 0
	goto d
Z:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ab = bY
	goto aa
ab:
	m.StepsLeft = b - 1
	bZ = Fn6842(m, v, J, 2)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ae
	}
	ac = bZ
	goto ac
ad:
	ae = ac
	goto d
E:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = cd
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai&33554431 | aj<<25 - 33554432
	goto I
}
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, _consts[46]))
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
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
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
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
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
	bn = Fn2812(m, o, h, v, ad, w, I)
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
	Fn2813(m, d)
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
	bJ = Fn3098(m, e, c)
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
	Fn3152(m, p, D, B)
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
func Fn3156(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, S, T, U, V, W, d, X, Y, Z, aa, ab, ac, ad, u, l int32
	var n, v, o, p, q, ae, af, ag, ah, ai, aj, ak, r, al, w, x int32
	var s, f, am, y, z, an, ao, g, ap, A, B, C, i, t, D, h int32
	var j, aq, E, ar, as, at, F, G, H, au, av, I, k, aw, J, ax int32
	var ay, K, L, N, O, P, Q, R, az, aA, aB, aC, aD, aE, e, aF int32
	var aG, aH int32
	c = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	u = c
	l = c
	n = c
	v = c
	o = c
	p = c
	q = c
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	r = c
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	s = u
	f = v
h:
	am = m.G1
	y = 0
	if base.B2i32(am == y)|base.B2i32(r == y) != 0 {
		goto i
	}
	g = n
j:
	ap = m.G1
	if ap == 0 {
		goto k
	}
	B = l
	C = o
	i = p
	t = q
l:
	D = s
	h = B
	j = C
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = m.G1
	if aq == 0 {
		goto n
	}
	k = D
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 28
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = X
	l = Y
	n = ad
	v = Z
	o = aa
	p = ab
	q = ac
	goto d
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = R
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 28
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
	r = ak
	goto f
g:
	w = m.G0
	x = w - 16
	m.G0 = x
	s = w
	f = x
	goto h
i:
	z = 1
	m.StepsLeft = b - 1
	an = Fn3157(m, z)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == z {
		K = s
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = 0
		goto a
	}
	g = an
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	A = 0
	B = A
	C = A
	i = g + 12
	t = g + 20
	goto l
n:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E&8192 == 0 {
		goto s
	}
	if uint32(h) < uint32(int32(uint32(E)>>15)&127) {
		F = i
		goto b
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	at = *(*int32)(unsafe.Add(a, _consts[60]))
	m.G0 = f + 16
	m.StepsLeft = b
	return at
b:
	G = *(*int32)(unsafe.Add(a, uint32(F+j)))
	H = G + 16
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if au&32 != 0 {
		goto u
	}
	I = H
v:
	k = I
	goto o
s:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if ar <= h {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	F = as
	goto b
u:
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	I = av
	goto v
p:
	m.StepsLeft = b - 1
	Fn3155(m, k, 0)
	a = m.M
	b = m.StepsLeft
	J = 1
	ax = m.G1
	if ax == J {
		K = k
		L = h
		N = g
		O = j
		P = i
		Q = t
		R = J
		goto a
	}
	goto q
r:
	D = k
	h = h + 1
	j = j + 4
	goto m
}
func Fn3180(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aV, aW, aX, aY, aZ, P, a0, a1, a2, h, aj, Q, a3, a4, a5 int32
	var a6, a7, a8, a9, i, ba, bb, ak, R, al, bc, bd, p, be, bf, S int32
	var am, bg, an, bh, bi, q, ao, ap, bj, aq, r, T, bk, ar, s, bl int32
	var bm, bn, bo, bp, e, bq, br, bs, bt, bu, bv, t, U, V, W, X int32
	var as, bw, bx, by, bz, bA, bB, bC, at, bD, bE, Y, bF, au, bG, bH int32
	var av, bI, bJ, bK, bL, bM, bN, bO, f, bP, bQ, bR, aw, bS, Z, bT int32
	var c, ax, j, bU, k, bV, bW, u, v, ay, az, bX, aA, bY, bZ, b0 int32
	var aB, g, b1, b2, b3, aC, aD, aE, b4, aa, b5, b6, b7, b8, b9, ab int32
	var ca, cb, cc, d, aF, aG, cd, ce, cf, cg, ch, ci, cj, l, ck, aH int32
	var ac, n, cl, cm, w, cn, aI, co, cp, ad, cq, aJ, x, aK, cr, y int32
	var ae, af, cs, aL, ct, cu, z, o, aM, cv, aN, aO, aP, aQ, A, aR int32
	var ag, cw, aS, cx, B, C, cy, cz, D, aT, aU, cA, cB, cC, E, F int32
	var G, H, cD, cE, cF, cG, cH, cI, ah, cJ, cK, cL, cM, cN, I, cO int32
	var cP, cQ, J, K, L, N, cR, cS, cT, cU, cV, cW, ai, cX, cY, cZ int32
	_ = cB
	O = 0
	aV = m.G1
	if aV == 2 {
		goto f
	}
	h = l0
	aj = O
	Q = O
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	i = O
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	p = aj
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	r = p
	T = Q
m:
	bk = m.G1
	ar = 0
	if base.B2i32(bk == ar)|base.B2i32(i == ar) != 0 {
		goto n
	}
	Z = h
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	c = Z
	ax = r
	j = T
q:
	bU = m.G1
	if bU != 0 {
		goto r
	}
	k = base.B2i32(c == 0)
s:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto t
	}
	if k != 0 {
		I = k
		goto c
	}
	if c&3 != 0 {
		I = k
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&2048 != 0 {
		I = u
		goto c
	}
	v = u
	ay = base.B2i32(u&16415 != 16389)
u:
	if ay != 0 {
		goto v
	}
	az = 1
w:
	if az != 0 {
		goto x
	}
	g = v
y:
	b1 = m.G1
	b2 = m.G1
	if b2 != 0 {
		goto z
	}
	if g&32768 != 0 {
		goto A
	}
	aC = int32(uint32(g)>>16) & 15
B:
	aD = base.B2i32(aC == 0)
C:
	if aD != 0 {
		goto D
	}
	aE = 1
E:
	if aE != 0 {
		goto F
	}
G:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	I = g
c:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	cQ = m.G1
	if cQ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	h = a0
	aj = a2
	Q = a1
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = N
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = J
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = L
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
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
	i = a9
	goto i
j:
	bb = m.G0
	ak = 16
	R = bb - ak
	m.G0 = R
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = al
	bc = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	bd = Fn6941(m, bc)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + ak
	p = base.B2i32(bd != 0)
	goto k
l:
	if p != 0 {
		c = h
		ax = p
		j = Q
		goto q
	}
	bf = m.G0
	S = bf - 16
	m.G0 = S
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = am
	bg = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	an = Fn6958(m, bg)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto L
	}
	q = 0
M:
	m.G0 = S + 16
	ao = 0
	ap = base.B2i32(q&1 == ao)
	if ap == ao {
		goto N
	}
	m.StepsLeft = b - 1
	bj = Fn6298(m, q)
	a = m.M
	b = m.StepsLeft
	aq = bj
O:
	r = aq
	T = ap
	goto m
L:
	bh = *(*int32)(unsafe.Add(a, uint32(an+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+32)))
	q = bi
	goto M
N:
	aq = q<<8 | 14
	goto O
n:
	s = 0
	bl = m.G1
	if bl == 2 {
		goto P
	}
	t = h
	U = r
	V = s
	W = s
	X = 1934
	as = s
Q:
	bw = m.G1
	if bw == 2 {
		goto R
	}
	at = s
S:
	bD = m.G1
	if bD == 0 {
		goto T
	}
	Y = as
U:
	bF = m.G1
	au = 0
	if base.B2i32(bF == au)|base.B2i32(at == au) != 0 {
		goto V
	}
	av = t
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bS = m.G1
	if bS == 1 {
		J = h
		K = r
		L = T
		N = 0
		goto a
	}
	Z = aw
	goto o
P:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = bq
	U = br
	V = bs
	W = bt
	X = bu
	as = bv
	goto Q
Y:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Y
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
	aw = 0
	goto d
R:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	at = bC
	goto S
T:
	m.StepsLeft = b - 1
	bE = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	Y = bE
	goto U
V:
	m.StepsLeft = b - 1
	bG = Fn2194(m, t, U, V, W, X, Y)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto Y
	}
	av = bG
	goto W
X:
	aw = av
	goto d
p:
	m.StepsLeft = b
	return Z
r:
	k = ax
	goto s
t:
	v = k
	ay = j
	goto u
v:
	az = bV
	goto w
x:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 1) != 0 {
		goto Z
	}
aa:
	bZ = m.G1
	if bZ != 0 {
		goto ab
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = b0
ac:
	g = aB
	goto y
Z:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bY = m.G1
	if bY == aA {
		J = c
		K = v
		L = j
		N = aA
		goto a
	}
	goto aa
ab:
	aB = v
	goto ac
z:
	aD = g
	goto C
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = b3
	goto B
D:
	aE = b1
	goto E
F:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 2) != 0 {
		goto ad
	}
ae:
	goto G
ad:
	aa = 0
	b5 = m.G1
	if b5 == 2 {
		goto af
	}
	d = c
	aF = aa
	aG = aa
ag:
	cd = m.G1
	if cd == 2 {
		goto ah
	}
	l = aa
ai:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	ac = aF
	n = aG
ak:
	cl = m.G1
	if cl == 0 {
		goto al
	}
	w = ac
am:
	cn = m.G1
	aI = 0
	if base.B2i32(cn == aI)|base.B2i32(l == aI) != 0 {
		goto an
	}
	ad = w
ao:
	cq = m.G1
	if cq == 0 {
		goto ap
	}
	y = d
	ae = ad
	af = n
aq:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(l == 1) != 0 {
		goto ar
	}
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
	z = y
	o = ae
	aM = af
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
	aP = o
	aQ = aM
aw:
	A = z
	aR = aP
	ag = aQ
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
	B = aR
	C = ag
az:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(l == 2) != 0 {
		goto aA
	}
aB:
	D = A
	aT = B
	aU = C
aC:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(l == 3) != 0 {
		goto aD
	}
e:
	cM = m.G1
	if cM == 1 {
		J = c
		K = g
		L = j
		N = 2
		goto a
	}
	goto ae
af:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	cb = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	d = ca
	aF = cc
	aG = cb
	goto ag
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = H
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = E
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = G
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	goto e
ah:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	l = cj
	goto ai
aj:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = aH
	n = base.B2i32(uint32(aH) < 4261412864)
	goto ak
al:
	if n != 0 {
		z = d
		o = ac
		aM = n
		goto au
	}
	cm = *(*int32)(unsafe.Add(a, _consts[59]))
	w = cm
	goto am
an:
	m.StepsLeft = b - 1
	co = Fn6840(m, d, w)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		E = d
		F = w
		G = n
		H = 0
		goto b
	}
	ad = co
	goto ao
ap:
	aJ = 1
	x = ad>>(uint(aJ)%32) + aJ
	aK = base.B2i32(uint32(x) < 1073741824)
	if uint32(x) < 1073741824 {
		A = d
		aR = aK
		ag = x
		goto ax
	}
	cr = *(*int32)(unsafe.Add(a, _consts[14]))
	y = cr
	ae = aK
	af = x
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2345(m, y, 16801105, 0)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ct = m.G1
	if ct == aL {
		E = y
		F = ae
		G = af
		H = aL
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(z))) = o + 33554432
	aN = 127
	aO = base.B2i32(uint32(o) < 4227858432)
	if uint32(o) < 4227858432 {
		D = z
		aT = aO
		aU = aN
		goto aC
	}
	aP = aO
	aQ = aN
	goto aw
ay:
	aS = 1
	cx = *(*int32)(unsafe.Add(a, _consts[59]))
	B = cx
	C = ag<<(uint(aS)%32) | aS
	goto az
aA:
	m.StepsLeft = b - 1
	Fn6858(m, A, B, C)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		E = A
		F = B
		G = C
		H = 2
		goto b
	}
	goto aB
aD:
	m.StepsLeft = b - 1
	cB = Fn2502(m, 2089, D, 1930, D)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		E = D
		F = aT
		G = aU
		H = 3
		goto b
	}
	goto e
H:
	m.StepsLeft = b
	return c
I:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		J = c
		K = I
		L = j
		N = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3185(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ah, ai, aj, ak, al, y, am, an, ao, g, K, z, ap, aq, ar int32
	var as, at, au, av, h, aw, ax, L, A, N, ay, az, k, aA, aB, B int32
	var O, aC, P, aD, aE, l, Q, R, aF, S, n, C, aG, T, o, aH int32
	var aI, aJ, aK, aL, d, aM, aN, aO, aP, aQ, aR, p, D, E, F, G int32
	var U, aS, aT, aU, aV, aW, aX, aY, V, aZ, a0, H, a1, W, a2, a3 int32
	var X, a4, a5, a6, a7, a8, a9, ba, e, bb, bc, bd, Y, be, I, bf int32
	var c, Z, i, bg, j, bh, bi, q, r, aa, ab, bj, ac, bk, bl, bm int32
	var ad, f, bn, bo, bp, ae, af, ag, bq, br, bs, s, bt, bu, bv, t int32
	var u, v, w, bw, bx, by, bz, bA, bB, J, bC, bD, bE int32
	x = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	g = l0
	K = x
	z = x
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	h = x
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	k = K
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	n = k
	C = z
k:
	aG = m.G1
	T = 0
	if base.B2i32(aG == T)|base.B2i32(h == T) != 0 {
		goto l
	}
	I = g
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	c = I
	Z = n
	i = C
o:
	bg = m.G1
	if bg != 0 {
		goto p
	}
	j = base.B2i32(c == 0)
q:
	bh = m.G1
	bi = m.G1
	if bi != 0 {
		goto r
	}
	if j != 0 {
		s = j
		goto b
	}
	if c&3 != 0 {
		s = j
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&2048 != 0 {
		s = q
		goto b
	}
	r = q
	aa = base.B2i32(q&16415 != 16389)
s:
	if aa != 0 {
		goto t
	}
	ab = 1
u:
	if ab != 0 {
		goto v
	}
	f = r
w:
	bn = m.G1
	bo = m.G1
	if bo != 0 {
		goto x
	}
	if f&32768 != 0 {
		goto y
	}
	ae = int32(uint32(f)>>16) & 15
z:
	af = base.B2i32(ae == 0)
A:
	if af != 0 {
		goto B
	}
	ag = 1
C:
	if ag != 0 {
		goto D
	}
E:
	bs = m.G1
	if bs == 0 {
		goto F
	}
	s = f
b:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	bv = m.G1
	if bv == 0 {
		goto I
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
	an = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = am
	K = ao
	z = an
	goto e
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = w
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = v
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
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
	L = 16
	A = ax - L
	m.G0 = A
	N = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = N
	ay = *(*int32)(unsafe.Add(a, uint32(N+8)))
	m.StepsLeft = b - 1
	az = Fn6941(m, ay)
	a = m.M
	b = m.StepsLeft
	m.G0 = A + L
	k = base.B2i32(az != 0)
	goto i
j:
	if k != 0 {
		c = g
		Z = k
		i = z
		goto o
	}
	aB = m.G0
	B = aB - 16
	m.G0 = B
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = O
	aC = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = b - 1
	P = Fn6958(m, aC)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto J
	}
	l = 0
K:
	m.G0 = B + 16
	Q = 0
	R = base.B2i32(l&1 == Q)
	if R == Q {
		goto L
	}
	m.StepsLeft = b - 1
	aF = Fn6298(m, l)
	a = m.M
	b = m.StepsLeft
	S = aF
M:
	n = S
	C = R
	goto k
J:
	aD = *(*int32)(unsafe.Add(a, uint32(P+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+32)))
	l = aE
	goto K
L:
	S = l<<8 | 14
	goto M
l:
	o = 0
	aH = m.G1
	if aH == 2 {
		goto N
	}
	p = g
	D = n
	E = o
	F = o
	G = 1934
	U = o
O:
	aS = m.G1
	if aS == 2 {
		goto P
	}
	V = o
Q:
	aZ = m.G1
	if aZ == 0 {
		goto R
	}
	H = U
S:
	a1 = m.G1
	W = 0
	if base.B2i32(a1 == W)|base.B2i32(V == W) != 0 {
		goto T
	}
	X = p
U:
	a4 = m.G1
	if a4 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		t = g
		u = n
		v = C
		w = 0
		goto a
	}
	I = Y
	goto m
N:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = aM
	D = aN
	E = aO
	F = aP
	G = aQ
	U = aR
	goto O
W:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
	Y = 0
	goto c
P:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	V = aY
	goto Q
R:
	m.StepsLeft = b - 1
	a0 = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	H = a0
	goto S
T:
	m.StepsLeft = b - 1
	a2 = Fn2194(m, p, D, E, F, G, H)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto W
	}
	X = a2
	goto U
V:
	Y = X
	goto c
n:
	m.StepsLeft = b
	return I
p:
	j = Z
	goto q
r:
	r = j
	aa = i
	goto s
t:
	ab = bh
	goto u
v:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 1) != 0 {
		goto X
	}
Y:
	bl = m.G1
	if bl != 0 {
		goto Z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = bm
aa:
	f = ad
	goto w
X:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bk = m.G1
	if bk == ac {
		t = c
		u = r
		v = i
		w = ac
		goto a
	}
	goto Y
Z:
	ad = r
	goto aa
x:
	af = f
	goto A
y:
	bp = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ae = bp
	goto z
B:
	ag = bn
	goto C
D:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 2) != 0 {
		goto ab
	}
ac:
	goto E
ab:
	m.StepsLeft = b - 1
	Fn3086(m, c, 2068, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		t = c
		u = f
		v = i
		w = 2
		goto a
	}
	goto ac
F:
	m.StepsLeft = b
	return c
G:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		t = c
		u = s
		v = i
		w = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3222(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, S, T, U, V, W, d, X, Y, Z, aa, ab, ac, ad, u, l int32
	var n, v, o, p, q, ae, af, ag, ah, ai, aj, ak, r, al, w, x int32
	var s, f, am, y, z, an, ao, g, ap, A, B, C, i, t, D, h int32
	var j, aq, E, ar, as, at, F, G, H, au, av, I, k, aw, J, ax int32
	var ay, K, L, N, O, P, Q, R, az, aA, aB, aC, aD, aE, e, aF int32
	var aG, aH int32
	c = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	u = l0
	l = c
	n = c
	v = c
	o = c
	p = c
	q = c
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	r = c
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	s = u
	f = v
h:
	am = m.G1
	y = 0
	if base.B2i32(am == y)|base.B2i32(r == y) != 0 {
		goto i
	}
	g = n
j:
	ap = m.G1
	if ap == 0 {
		goto k
	}
	B = l
	C = o
	i = p
	t = q
l:
	D = s
	h = B
	j = C
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = m.G1
	if aq == 0 {
		goto n
	}
	k = D
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 28
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = X
	l = Y
	n = ad
	v = Z
	o = aa
	p = ab
	q = ac
	goto d
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = R
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 28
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
	r = ak
	goto f
g:
	w = m.G0
	x = w - 16
	m.G0 = x
	s = w
	f = x
	goto h
i:
	z = 1
	m.StepsLeft = b - 1
	an = Fn3157(m, z)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == z {
		K = s
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = 0
		goto a
	}
	g = an
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	A = 0
	B = A
	C = A
	i = g + 12
	t = g + 20
	goto l
n:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E&8192 == 0 {
		goto s
	}
	if uint32(h) < uint32(int32(uint32(E)>>15)&127) {
		F = i
		goto b
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	at = *(*int32)(unsafe.Add(a, _consts[60]))
	m.G0 = f + 16
	m.StepsLeft = b
	return at
b:
	G = *(*int32)(unsafe.Add(a, uint32(F+j)))
	H = G + 16
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if au&32 != 0 {
		goto u
	}
	I = H
v:
	k = I
	goto o
s:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if ar <= h {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	F = as
	goto b
u:
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	I = av
	goto v
p:
	m.StepsLeft = b - 1
	Fn3155(m, k, 0)
	a = m.M
	b = m.StepsLeft
	J = 1
	ax = m.G1
	if ax == J {
		K = k
		L = h
		N = g
		O = j
		P = i
		Q = t
		R = J
		goto a
	}
	goto q
r:
	D = k
	h = h + 1
	j = j + 4
	goto m
}
func Fn3302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, L, N, O, P, Q, c, R, S, T, U, V, W, X, q, g int32
	var r, B, C, i, j, Y, Z, aa, ab, ac, ad, ae, k, af, ag, D int32
	var l, n, ah, ai, o, aj, E, F, ak, al, h, am, G, p, an, H int32
	var ao, I, ap, e, aq, ar, s, as, at, J, au, K, t, u, av, aw int32
	var ax, v, ay, w, x, y, z, A, az, aA, aB, aC, aD, aE, d, aF int32
	var aG, aH int32
	f = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	q = l0
	g = l1
	r = l2
	B = f
	C = f
	i = f
	j = f
c:
	Y = m.G1
	if Y == 2 {
		goto d
	}
	k = f
e:
	af = m.G1
	if af == 0 {
		goto f
	}
	l = B
	n = C
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	o = q
i:
	aj = m.G1
	E = 0
	if base.B2i32(aj == E)|base.B2i32(k == E) != 0 {
		goto j
	}
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	h = o
m:
	am = m.G1
	if am == 0 {
		goto n
	}
	p = l
o:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	e = p
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	t = i
	u = j
s:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
	v = h
u:
	ay = m.G1
	if ay == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 28
	Q = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = R
	g = X
	r = S
	B = T
	C = U
	i = V
	j = W
	goto c
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = A
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 28
	m.StepsLeft = b
	return 0
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = ae
	goto e
f:
	ag = m.G0
	D = ag - 16
	m.G0 = D
	l = base.B2i32(0 <= g)
	n = D
	goto g
h:
	if l != 0 {
		h = q
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	o = ai
	goto i
j:
	F = 0
	m.StepsLeft = b - 1
	Fn2345(m, o, 16936162, F)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		w = o
		x = l
		y = i
		z = j
		A = F
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	p = G
	goto o
p:
	H = 0
	m.StepsLeft = b - 1
	ao = Fn2811(m, p, H, 32794, 1610612736, H, 16)
	a = m.M
	b = m.StepsLeft
	I = 1
	ap = m.G1
	if ap == I {
		w = h
		x = p
		y = i
		z = j
		A = I
		goto a
	}
	e = ao
	goto q
r:
	ar = m.G0
	s = ar - 16
	m.G0 = s
	as = *(*int32)(unsafe.Add(a, _consts[48]))
	if as == 0 {
		goto w
	}
x:
	m.G0 = s + 16
	J = e + 12
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(au)
	K = e + 4
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	t = J
	u = K
	goto s
w:
	at = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = at
	goto x
t:
	m.StepsLeft = b - 1
	aw = Fn2944(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		w = h
		x = e
		y = t
		z = u
		A = 2
		goto a
	}
	v = aw
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = g
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(r)
	m.G0 = n + 16
	m.StepsLeft = b
	return v
}
func Fn3357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bN, bO, bP, bQ, bR, e, bS, bT, bU, bV, bW, bX, z, A, B int32
	var aX, as, aY, bY, bZ, b0, b1, b2, b3, b4, i, b5, b6, C, D, j int32
	var b7, aZ, at, b8, b9, ca, cb, cc, k, cd, ce, cf, cg, ch, l, au int32
	var a0, a1, E, ci, cj, ck, cl, cm, cn, co, F, cp, cq, a2, n, G int32
	var cr, o, cs, a3, a4, ct, cu, av, cv, H, a5, cw, cx, I, J, cy int32
	var cz, a6, cA, a7, K, a8, a9, cB, ba, aw, ax, cC, cD, L, cE, cF int32
	var cG, bb, bc, cH, ay, az, aA, aB, cI, cJ, cK, cL, cM, cN, p, cO int32
	var cP, cQ, bd, cR, N, cS, O, cT, be, bf, q, cU, aC, cV, aD, cW int32
	var P, cX, cY, cZ, c0, c1, aE, c2, c3, c4, aF, bg, Q, c5, c6, c7 int32
	var c8, c9, da, db, bh, dc, dd, R, S, de, bi, bj, df, dg, bk, dh int32
	var bl, di, dj, dk, dl, dm, dn, aG, do, dp, dq, bm, bn, dr, aH, ds int32
	var T, dt, aI, du, dv, dw, dx, dy, r, dz, dA, dB, dC, dD, s, aJ int32
	var bo, bp, U, dE, dF, dG, dH, dI, dJ, dK, V, dL, dM, bq, t, W int32
	var dN, u, dO, br, bs, dP, dQ, aK, dR, X, bt, dS, dT, Y, Z, dU int32
	var dV, bu, dW, bv, aa, bw, bx, dX, by, aL, aM, dY, dZ, ab, d0, d1 int32
	var d2, bz, bA, d3, aN, aO, aP, aQ, d4, d5, d6, d7, d8, d9, v, ea int32
	var eb, ec, bB, ed, ac, ee, f, bC, ef, eg, ad, eh, ei, ej, ek, el int32
	var ae, em, en, eo, ep, d, aR, bD, aS, eq, er, es, et, eu, ev, ew int32
	var w, ex, ey, bE, c, ez, bF, bG, bH, eA, eB, g, eC, af, eD, bI int32
	var ag, x, eE, ah, eF, eG, bJ, eH, ai, eI, bK, bL, eJ, aT, aU, eK int32
	var eL, eM, eN, eO, eP, bM, aV, eQ, eR, eS, aW, eT, eU, eV, aj, ak int32
	var al, am, eW, eX, eY, eZ, e0, e1, an, e2, e3, e4, e5, ao, e6, ap int32
	var aq, ar, e7, e8, e9, fa, fb, fc, h, fd, fe, ff int32
	y = 0
	bN = m.G1
	if bN == 2 {
		goto j
	}
	z = l0
	A = l1
	B = l2
	aX = y
	as = y
	aY = y
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	i = y
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	D = aX
	j = aY
o:
	b7 = m.G1
	aZ = 0
	if base.B2i32(b7 == aZ)|base.B2i32(i == aZ) != 0 {
		goto p
	}
	N = D
q:
	cS = m.G1
	if cS != 0 {
		goto r
	}
	O = base.B2i32(N != -1)
s:
	cT = m.G1
	if cT == 0 {
		goto t
	}
	be = O
u:
	bf = N
	q = be
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if cU == 0 {
		goto w
	}
	aD = bf
x:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	aH = aD
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	T = q
B:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	ac = aH
D:
	ee = m.G1
	if base.B2i32(ee == 0)&base.B2i32(ac == -1) != 0 {
		bf = ac
		q = T
		goto v
	}
	f = ac
	bC = T
E:
	ef = m.G1
	if base.B2i32(ef == 0)&base.B2i32(2 < uint32(f)) != 0 {
		ao = f
		goto c
	}
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	ao = f
c:
	e6 = m.G1
	if e6 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = bS
	A = bX
	B = bT
	aX = bU
	as = bV
	aY = bW
	goto k
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ar
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 24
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
	i = b4
	goto m
n:
	b6 = m.G0
	C = b6 - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = B
	D = C + 16
	j = C
	goto o
p:
	at = 0
	b8 = m.G1
	if b8 == 2 {
		goto I
	}
	l = z
	au = A
	a0 = D
	a1 = at
	E = at
J:
	ci = m.G1
	if ci == 2 {
		goto K
	}
	F = at
L:
	cp = m.G1
	if cp == 0 {
		goto M
	}
	n = a0
	G = a1
N:
	cr = m.G1
	if cr == 0 {
		goto O
	}
	o = G
P:
	cs = m.G1
	a3 = 0
	if base.B2i32(cs == a3)|base.B2i32(F == a3) != 0 {
		goto Q
	}
	av = l
R:
	cv = m.G1
	if cv == 0 {
		K = av
		a8 = o
		a9 = E
		goto S
	}
	H = av
	a5 = o
T:
	cw = m.G1
	if cw == 0 {
		goto U
	}
	I = a5
	J = E
V:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(F == 1) != 0 {
		goto W
	}
	a7 = H
X:
	K = a7
	a8 = I
	a9 = J
S:
	cB = m.G1
	if cB == 0 {
		goto Y
	}
	aw = a8
	ax = a9
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	L = aw
ab:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(F == 2) != 0 {
		goto ac
	}
	bb = L
ad:
	bc = bb
ae:
	cH = m.G1
	if cH == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		ap = D
		aq = as
		ar = 0
		goto a
	}
	N = bd
	goto q
I:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 20
	cc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	ce = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = cd
	au = ch
	a0 = ce
	a1 = cf
	E = cg
	goto J
d:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aB
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aA
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	bd = 0
	goto f
K:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	F = co
	goto L
M:
	cq = m.G0
	a2 = cq - 16
	m.G0 = a2
	n = a2
	G = 0
	goto N
O:
	if G != 0 {
		H = l
		a5 = G
		goto T
	}
	o = n + 12
	goto P
Q:
	a4 = 1
	m.StepsLeft = b - 1
	ct = Fn8078(m, l, o, 18818324, 18818328, a4)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == a4 {
		ay = l
		az = o
		aA = E
		aB = 0
		goto d
	}
	av = ct
	goto R
U:
	cx = *(*int32)(unsafe.Add(a, _consts[61]))
	I = n + 12
	J = cx
	goto V
W:
	m.StepsLeft = b - 1
	cz = Fn8095(m, H, I, 18818324, J)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cA = m.G1
	if cA == a6 {
		ay = H
		az = I
		aA = J
		aB = a6
		goto d
	}
	a7 = cz
	goto X
Y:
	ba = -1
	aw = ba
	ax = base.B2i32(K != ba)
	goto Z
aa:
	if ax != 0 {
		cD = *(*int32)(unsafe.Add(a, _consts[62]))
		L = cD
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 44
	bc = aw
	goto ae
ac:
	m.StepsLeft = b - 1
	cF = Fn8068(m, K, L, au)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ay = K
		az = L
		aA = ax
		aB = 2
		goto d
	}
	bb = cF
	goto ad
af:
	m.G0 = n + 16
	bd = bc
	goto f
r:
	O = as
	goto s
t:
	if O != 0 {
		f = N
		bC = O
		goto E
	}
	be = 0
	goto u
w:
	aC = -1
	cV = *(*int32)(unsafe.Add(a, _consts[53]))
	if cV != 6 {
		ao = aC
		goto c
	}
	if 9999 < uint32(q) {
		ao = aC
		goto c
	}
	aD = aC
	goto x
y:
	P = 0
	cX = m.G1
	if cX == 2 {
		goto ag
	}
	aF = P
	bg = P
	Q = P
ah:
	c5 = m.G1
	if c5 == 2 {
		goto ai
	}
	bh = P
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	S = bg
al:
	de = m.G1
	bi = 0
	if base.B2i32(de == bi)|base.B2i32(bh == bi) != 0 {
		goto am
	}
	bk = aF
an:
	dh = m.G1
	if dh == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = 1
	dr = m.G1
	if dr == bn {
		ap = aD
		aq = q
		ar = bn
		goto a
	}
	aH = bm
	goto z
ag:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = c4
	bg = c3
	Q = c2
	goto ah
ap:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bj
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = Q
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	bm = 0
	goto g
ai:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bh = db
	goto aj
ak:
	dd = m.G0
	R = dd - 16
	m.G0 = R
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(Q)
	S = R
	goto al
am:
	bj = 0
	m.StepsLeft = b - 1
	df = Fn8046(m, S, bj)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto ap
	}
	bk = df
	goto an
ao:
	m.G0 = S + 16
	if bk != 0 {
		goto aq
	}
	bl = 0
ar:
	bm = bl
	goto g
aq:
	bl = Q
	goto ar
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	T = q + 1
	goto B
C:
	aI = 0
	du = m.G1
	if du == 2 {
		goto as
	}
	s = z
	aJ = A
	bo = j
	bp = aI
	U = aI
at:
	dE = m.G1
	if dE == 2 {
		goto au
	}
	V = aI
av:
	dL = m.G1
	if dL == 0 {
		goto aw
	}
	t = bo
	W = bp
ax:
	dN = m.G1
	if dN == 0 {
		goto ay
	}
	u = W
az:
	dO = m.G1
	br = 0
	if base.B2i32(dO == br)|base.B2i32(V == br) != 0 {
		goto aA
	}
	aK = s
aB:
	dR = m.G1
	if dR == 0 {
		aa = aK
		bw = u
		bx = U
		goto aC
	}
	X = aK
	bt = u
aD:
	dS = m.G1
	if dS == 0 {
		goto aE
	}
	Y = bt
	Z = U
aF:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(V == 1) != 0 {
		goto aG
	}
	bv = X
aH:
	aa = bv
	bw = Y
	bx = Z
aC:
	dX = m.G1
	if dX == 0 {
		goto aI
	}
	aL = bw
	aM = bx
aJ:
	dY = m.G1
	if dY == 0 {
		goto aK
	}
	ab = aL
aL:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(V == 2) != 0 {
		goto aM
	}
	bz = ab
aN:
	bA = bz
aO:
	d3 = m.G1
	if d3 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ed = m.G1
	if ed == 1 {
		ap = aH
		aq = T
		ar = 2
		goto a
	}
	ac = bB
	goto D
as:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	dA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = dz
	aJ = dD
	bo = dA
	bp = dB
	U = dC
	goto at
e:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aQ
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aP
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 20
	bB = 0
	goto h
au:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	V = dK
	goto av
aw:
	dM = m.G0
	bq = dM - 16
	m.G0 = bq
	t = bq
	W = 0
	goto ax
ay:
	if W != 0 {
		X = s
		bt = W
		goto aD
	}
	u = t + 12
	goto az
aA:
	bs = 1
	m.StepsLeft = b - 1
	dP = Fn8078(m, s, u, 18818324, 18818328, bs)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bs {
		aN = s
		aO = u
		aP = U
		aQ = 0
		goto e
	}
	aK = dP
	goto aB
aE:
	dT = *(*int32)(unsafe.Add(a, _consts[61]))
	Y = t + 12
	Z = dT
	goto aF
aG:
	m.StepsLeft = b - 1
	dV = Fn8095(m, X, Y, 18818324, Z)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dW = m.G1
	if dW == bu {
		aN = X
		aO = Y
		aP = Z
		aQ = bu
		goto e
	}
	bv = dV
	goto aH
aI:
	by = -1
	aL = by
	aM = base.B2i32(aa != by)
	goto aJ
aK:
	if aM != 0 {
		dZ = *(*int32)(unsafe.Add(a, _consts[62]))
		ab = dZ
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 44
	bA = aL
	goto aO
aM:
	m.StepsLeft = b - 1
	d1 = Fn8068(m, aa, ab, aJ)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		aN = aa
		aO = ab
		aP = aM
		aQ = 2
		goto e
	}
	bz = d1
	goto aN
aP:
	m.G0 = t + 16
	bB = bA
	goto h
F:
	ad = 0
	eh = m.G1
	if eh == 2 {
		goto aQ
	}
	d = f
	aR = ad
	bD = ad
	aS = ad
aR:
	eq = m.G1
	if eq == 2 {
		goto aS
	}
	w = ad
aT:
	ex = m.G1
	if ex == 0 {
		goto aU
	}
	c = bD
aV:
	ez = m.G1
	bF = 0
	if base.B2i32(ez == bF)|base.B2i32(w == bF) != 0 {
		goto aW
	}
	g = aR
aX:
	eC = m.G1
	if eC != 0 {
		goto aY
	}
	af = base.B2i32(g == -1)
aZ:
	eD = m.G1
	if eD == 0 {
		goto a0
	}
	ag = g
	x = af
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	ah = ag
a3:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(w == 1) != 0 {
		goto a4
	}
	ai = ah
a5:
	eI = m.G1
	if ai != 0 {
		goto a6
	}
	bK = 1
a7:
	if bK == 0 {
		bM = ai
		aV = x
		goto a8
	}
	bL = ai
a9:
	eJ = m.G1
	if eJ == 0 {
		goto ba
	}
	aT = bL
	aU = x
bb:
	eK = m.G1
	if eK == 0 {
		goto bc
	}
bd:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(w == 2) != 0 {
		goto be
	}
bf:
	eP = m.G1
	if eP == 0 {
		goto bg
	}
	bM = aT
	aV = aU
a8:
	eQ = m.G1
	if eQ == 0 {
		goto bh
	}
	aW = d
bi:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(w == 3) != 0 {
		goto bj
	}
bk:
	eV = m.G1
	if eV == 0 {
		goto bl
	}
i:
	e5 = m.G1
	if e5 == 1 {
		ap = f
		aq = bC
		ar = 3
		goto a
	}
	goto G
aQ:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(ae)))
	en = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	d = em
	aR = ep
	bD = en
	aS = eo
	goto aR
b:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = am
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 16
	goto i
aS:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	w = ew
	goto aT
aU:
	ey = m.G0
	bE = ey - 48
	m.G0 = bE
	c = bE
	goto aV
aW:
	bG = 1
	bH = 0
	m.StepsLeft = b - 1
	eA = Fn8038(m, d, bG, bH)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bG {
		aj = d
		ak = aR
		al = aS
		am = bH
		goto b
	}
	g = eA
	goto aX
aY:
	af = aS
	goto aZ
a0:
	if af != 0 {
		aT = g
		aU = af
		goto bb
	}
	bI = g&-2 | base.B2i32(2 < d)
	ag = base.B2i32(bI == g)
	x = bI
	goto a1
a2:
	if ag != 0 {
		bL = ag
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	ah = c + 32
	goto a3
a4:
	m.StepsLeft = b - 1
	eG = Fn8038(m, d, 2, ah)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eH = m.G1
	if eH == bJ {
		aj = d
		ak = ah
		al = x
		am = bJ
		goto b
	}
	ai = eG
	goto a5
a6:
	bK = eI
	goto a7
ba:
	m.G0 = c + 48
	goto i
bc:
	eL = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	eM = Fn8099(m, eL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2365(m, 16809397, c)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		aj = d
		ak = aT
		al = aU
		am = 2
		goto b
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	eR = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	eS = Fn8099(m, eR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eS
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	aW = c + 16
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn2365(m, 16809337, aW)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		aj = aW
		ak = bM
		al = aV
		am = 3
		goto b
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = j + 32
	m.StepsLeft = b
	return ao
}
func Fn3372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, H, ai, aj, ak, al, am, i, an, ao, ap, aq, c, d, j, p int32
	var ar, as, at, au, av, aw, ax, e, ay, I, q, J, az, aA, K, aB int32
	var L, N, r, s, aC, O, t, aD, aE, aF, aG, aH, P, aI, aJ, Q int32
	var R, aK, aL, aM, aN, aO, aP, aQ, S, aR, aS, u, T, v, w, aT int32
	var U, aU, aV, aW, aX, aY, aZ, a0, a1, V, a2, a3, a4, a5, a6, x int32
	var k, a7, a8, W, a9, X, ba, bb, Y, Z, y, bc, aa, z, bd, be int32
	var l, bf, bg, bh, A, B, bi, C, bj, bk, bl, bm, bn, ab, bo, bp int32
	var ac, ad, bq, br, bs, bt, bu, bv, bw, ae, bx, by, D, af, E, F int32
	var bz, ag, bA, bB, bC, bD, bE, bF, bG, bH, ah, bI, bJ, bK, bL, bM int32
	var bN, G, bO, bP, bQ, f, g, h, bR, bS, bT, bU, bV, bW, n, bX int32
	var bY, bZ int32
	o = 0
	H = 2
	ai = m.G1
	if ai == H {
		goto d
	}
	c = l0
	d = l1
	j = l2
	p = H
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	e = o
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	q = o
	J = o
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	K = q
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	r = c
	s = d
m:
	aC = m.G1
	O = 0
	if base.B2i32(aC == O)|base.B2i32(e == O) != 0 {
		goto n
	}
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	x = r
	k = s
q:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	X = k
s:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	Y = x
u:
	Z = Y
	y = X
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	aa = Z
	z = y
x:
	bd = m.G1
	if bd == 0 {
		goto y
	}
	l = aa
z:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	bh = m.G1
	if bh == 0 {
		goto C
	}
	A = l
	B = z
D:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	bM = m.G1
	if bM == 0 {
		goto G
	}
	G = A
H:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	bQ = m.G1
	if bQ == 0 {
		goto K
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
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = an
	d = ao
	j = ap
	p = aq
	goto e
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = h
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = p
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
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
	e = ax
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(d+12)))
	q = I
	J = base.B2i32(I == 0)
	goto i
j:
	if J != 0 {
		aa = c
		z = d
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if aA < 0 {
		A = c
		B = d
		goto D
	}
	K = base.B2i32(c == 6)
	goto k
l:
	if K != 0 {
		x = c
		k = d
		goto q
	}
	L = 2
	N = base.B2i32(c != 27)
	if c != 27 {
		Z = N
		y = L
		goto v
	}
	r = N
	s = L
	goto m
n:
	t = 0
	aD = m.G1
	if aD == 2 {
		goto L
	}
	Q = t
	R = t
M:
	aK = m.G1
	if aK == 2 {
		goto N
	}
	S = t
O:
	aR = m.G1
	if aR == 0 {
		goto P
	}
	v = Q
	w = R
Q:
	aT = m.G1
	U = 0
	if base.B2i32(aT == U)|base.B2i32(S == U) != 0 {
		goto R
	}
S:
	aV = m.G1
	if aV == 0 {
		goto T
	}
b:
	a5 = m.G1
	if a5 == 1 {
		f = r
		g = s
		h = 0
		goto a
	}
	goto o
L:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = aJ
	R = aI
	goto M
U:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = w
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = v
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	goto b
N:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	S = aQ
	goto O
P:
	aS = m.G0
	u = aS - 16
	m.G0 = u
	T = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = T
	v = T
	w = u
	goto Q
R:
	m.StepsLeft = b - 1
	Fn6440(m, v)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto U
	}
	goto S
T:
	m.G0 = w + 16
	goto b
p:
	m.StepsLeft = b
	return j
r:
	m.StepsLeft = b - 1
	a8 = Fn3375(m, k, j, p)
	a = m.M
	b = m.StepsLeft
	W = 1
	a9 = m.G1
	if a9 == W {
		f = x
		g = k
		h = W
		goto a
	}
	X = a8
	goto s
t:
	bb = 18818292
	*(*int32)(unsafe.Add(a, _consts[53])) = 6
	Y = bb
	goto u
w:
	m.StepsLeft = b
	return y
y:
	be = *(*int32)(unsafe.Add(a, _consts[16]))
	l = be
	goto z
A:
	m.StepsLeft = b - 1
	Fn2345(m, l, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		f = l
		g = z
		h = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	C = 0
	bj = m.G1
	if bj == 2 {
		goto V
	}
	ac = C
	ad = C
W:
	bq = m.G1
	if bq == 2 {
		goto X
	}
	ae = C
Y:
	bx = m.G1
	if bx == 0 {
		goto Z
	}
	E = ac
	F = ad
aa:
	bz = m.G1
	ag = 0
	if base.B2i32(bz == ag)|base.B2i32(ae == ag) != 0 {
		goto ab
	}
ac:
	bB = m.G1
	if bB == 0 {
		goto ad
	}
c:
	bL = m.G1
	if bL == 1 {
		f = A
		g = B
		h = 3
		goto a
	}
	goto F
V:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 8
	bn = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = bp
	ad = bo
	goto W
ae:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = E
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	goto c
X:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ae = bw
	goto Y
Z:
	by = m.G0
	D = by - 16
	m.G0 = D
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = af
	E = af
	F = D
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6440(m, E)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ae
	}
	goto ac
ad:
	m.G0 = F + 16
	goto c
G:
	bN = *(*int32)(unsafe.Add(a, _consts[16]))
	G = bN
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, G, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		f = G
		g = B
		h = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3389(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aD, aE, aF, aG, aH, C, aI, aJ, aK, e, ab, ac, aL, aM, aN int32
	var aO, aP, aQ, aR, f, aS, aT, aU, s, t, aV, ad, D, ae, aW, aX int32
	var aY, aZ, a0, u, a1, a2, a3, a4, d, g, v, E, a5, a6, a7, a8 int32
	var a9, ba, bb, h, bc, af, F, ag, bd, be, ah, bf, ai, aj, G, H int32
	var bg, ak, bh, bi, I, w, bj, bk, al, bl, am, bm, bn, an, ao, J int32
	var bo, ap, K, bp, bq, x, br, bs, bt, L, N, bu, bv, bw, bx, O int32
	var by, bz, bA, j, k, l, bB, bC, bD, bE, bF, bG, y, bH, bI, bJ int32
	var P, bK, c, bL, i, bM, bN, z, bO, aq, bP, bQ, Q, bR, bS, bT int32
	var ar, R, A, bU, as, at, au, bV, S, n, bW, av, bX, T, bY, U int32
	var bZ, b0, b1, b2, b3, aw, b4, b5, ax, ay, b6, b7, b8, b9, ca, cb int32
	var cc, az, cd, ce, V, aA, W, X, cf, aB, cg, ch, ci, cj, ck, cl int32
	var cm, cn, aC, co, cp, cq, cr, cs, ct, Y, cu, cv, cw, Z, cx, o int32
	var p, q, r, cy, cz, cA, cB, cC, cD, aa, cE, cF, cG int32
	B = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	e = l0
	ab = B
	ac = B
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	f = B
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	s = ab
	t = ac
k:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(f == ad) != 0 {
		goto l
	}
	c = s
m:
	bL = m.G1
	if bL != 0 {
		goto n
	}
	i = base.B2i32(c&-3 == 0)
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	z = e
q:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	Q = z
u:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	ar = c
w:
	R = Q
	A = ar
x:
	bU = m.G1
	if A != 0 {
		goto y
	}
	as = 1
z:
	if as == 0 {
		S = R
		n = A
		goto A
	}
	at = R
	au = A
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	S = at
	n = au
A:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	T = S
E:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	cs = m.G1
	if cs == 0 {
		goto H
	}
	Y = T
I:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	cw = m.G1
	if cw == 0 {
		goto L
	}
	Z = n
d:
	cx = m.G1
	if cx == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = aI
	ab = aK
	ac = aJ
	goto g
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = r
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = o
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = q
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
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
	f = aR
	goto i
j:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, _consts[53]))
	s = aU
	t = aT
	goto k
l:
	D = 0
	ae = 2
	aW = m.G1
	if aW == ae {
		goto N
	}
	d = s
	g = t
	v = 3
	E = ae
O:
	a5 = m.G1
	if a5 == 2 {
		goto P
	}
	h = D
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
	F = D
	ag = D
S:
	bd = m.G1
	if bd == 0 {
		goto T
	}
	ah = F
U:
	bf = m.G1
	if bf == 0 {
		goto V
	}
	G = d
	H = g
W:
	bg = m.G1
	ak = 0
	if base.B2i32(bg == ak)|base.B2i32(h == ak) != 0 {
		goto X
	}
Y:
	bi = m.G1
	if bi == 0 {
		goto Z
	}
	I = G
	w = H
aa:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 1) != 0 {
		goto ab
	}
	am = w
ac:
	bm = m.G1
	if bm == 0 {
		goto ad
	}
	an = I
ae:
	ao = an
	J = am
af:
	bo = m.G1
	if bo == 0 {
		goto ag
	}
	ap = ao
	K = J
ah:
	bp = m.G1
	if bp == 0 {
		goto ai
	}
	x = ap
aj:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 2) != 0 {
		goto ak
	}
al:
	bt = m.G1
	if bt == 0 {
		goto am
	}
	L = x
	N = K
an:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 3) != 0 {
		goto ao
	}
ap:
	bw = m.G1
	if bw == 0 {
		goto aq
	}
	O = L
ar:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 4) != 0 {
		goto as
	}
at:
	bA = m.G1
	if bA == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = m.G1
	if bK == 1 {
		o = e
		p = s
		q = t
		r = 0
		goto a
	}
	c = P
	goto m
N:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d = a1
	g = a2
	v = a3
	E = a4
	goto O
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = l
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = E
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	P = 0
	goto c
P:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	h = bb
	goto Q
R:
	af = *(*int32)(unsafe.Add(a, uint32(g+12)))
	F = af
	ag = base.B2i32(af == 0)
	goto S
T:
	if ag != 0 {
		ap = d
		K = g
		goto ah
	}
	be = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if be < 0 {
		L = d
		N = g
		goto an
	}
	ah = base.B2i32(d == 6)
	goto U
V:
	if ah != 0 {
		I = d
		w = g
		goto aa
	}
	ai = 2
	aj = base.B2i32(d != 27)
	if d != 27 {
		ao = aj
		J = ai
		goto af
	}
	G = aj
	H = ai
	goto W
X:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		j = G
		k = H
		l = 0
		goto b
	}
	goto Y
Z:
	P = v
	goto c
ab:
	m.StepsLeft = b - 1
	bk = Fn3375(m, w, v, E)
	a = m.M
	b = m.StepsLeft
	al = 1
	bl = m.G1
	if bl == al {
		j = I
		k = w
		l = al
		goto b
	}
	am = bk
	goto ac
ad:
	bn = 18818292
	*(*int32)(unsafe.Add(a, _consts[53])) = 6
	an = bn
	goto ae
ag:
	P = J
	goto c
ai:
	bq = *(*int32)(unsafe.Add(a, _consts[16]))
	x = bq
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2345(m, x, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		j = x
		k = K
		l = 2
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = L
		k = N
		l = 3
		goto b
	}
	goto ap
aq:
	bx = *(*int32)(unsafe.Add(a, _consts[16]))
	O = bx
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2345(m, O, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = O
		k = N
		l = 4
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i = t
	goto o
p:
	if i == 0 {
		goto av
	}
	if c != 0 {
		at = e
		au = c
		goto B
	}
	bN = *(*int32)(unsafe.Add(a, _consts[63]))
	z = bN
	goto q
av:
	if c&1 == 0 {
		Q = e
		goto u
	}
	R = e
	A = c >> 1
	goto x
r:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16949961, 0)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bP = m.G1
	if bP == aq {
		o = z
		p = c
		q = i
		r = aq
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	bS = Fn4254(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = Q
		p = c
		q = i
		r = 2
		goto a
	}
	ar = bS
	goto w
y:
	as = bU
	goto z
C:
	Z = 0
	goto d
D:
	av = *(*int32)(unsafe.Add(a, uint32(S+8)))
	bX = base.B2i32(0 <= av)
	if 0 <= av {
		Z = n
		goto d
	}
	T = bX
	goto E
F:
	U = 0
	bZ = m.G1
	if bZ == 2 {
		goto aw
	}
	ax = U
	ay = U
ax:
	b6 = m.G1
	if b6 == 2 {
		goto ay
	}
	az = U
az:
	cd = m.G1
	if cd == 0 {
		goto aA
	}
	W = ax
	X = ay
aB:
	cf = m.G1
	aB = 0
	if base.B2i32(cf == aB)|base.B2i32(az == aB) != 0 {
		goto aC
	}
aD:
	ch = m.G1
	if ch == 0 {
		goto aE
	}
e:
	cr = m.G1
	if cr == 1 {
		o = T
		p = n
		q = i
		r = 3
		goto a
	}
	goto G
aw:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = b5
	ay = b4
	goto ax
aF:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = X
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = W
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	goto e
ay:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	az = cc
	goto az
aA:
	ce = m.G0
	V = ce - 16
	m.G0 = V
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aA
	W = aA
	X = V
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn6440(m, W)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aF
	}
	goto aD
aE:
	m.G0 = X + 16
	goto e
H:
	ct = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = ct
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		o = Y
		p = n
		q = i
		r = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b
	return Z
}
func Fn3420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ae, af, ag, ah, ai, e, aj, ak, al, am, an, c, f, d, I int32
	var J, ao, ap, aq, ar, as, at, au, l, av, K, n, g, aw, ax, L int32
	var u, ay, N, v, az, aA, aB, aC, aD, O, aE, aF, P, Q, aG, aH int32
	var aI, aJ, aK, aL, aM, R, aN, aO, o, aP, w, S, aQ, aR, x, y int32
	var p, aS, T, aT, aU, z, aV, U, aW, aX, V, q, aY, aZ, a0, a1 int32
	var a2, a3, a4, W, a5, a6, a7, A, a8, h, a9, ba, bb, X, Y, bc int32
	var r, B, bd, Z, be, bf, i, C, bg, D, aa, s, j, bh, ab, ac int32
	var ad, bi, bj, E, bk, bl, bm, F, G, H, bn, bo, bp, bq, br, bs int32
	var k, bt, bu, bv int32
	t = 0
	ae = m.G1
	if ae == 2 {
		goto h
	}
	c = l0
	f = l1
	d = l2
	I = t
	J = t
i:
	ao = m.G1
	if ao == 2 {
		goto j
	}
	l = t
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	n = I
	g = J
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
o:
	ax = m.G1
	if d != 0 {
		goto p
	}
	L = 1
q:
	u = 0
	ay = m.G1
	if base.B2i32(ay == u)|base.B2i32(l == u) != 0 {
		goto r
	}
	N = u
s:
	if N != 0 {
		goto t
	}
	h = d
u:
	a9 = m.G1
	if a9 == 0 {
		goto v
	}
	r = c
	B = h
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
y:
	bf = m.G1
	if bf == 0 {
		goto z
	}
	i = r
	C = B
d:
	bg = m.G1
	if bg == 0 {
		goto A
	}
	aa = C
B:
	s = i
	j = aa
e:
	bh = m.G1
	if bh == 0 {
		goto C
	}
	ac = s
	ad = j
D:
	bi = m.G1
	if bi == 0 {
		goto E
	}
	E = ac
F:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
	m.StepsLeft = b
	return
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = aj
	f = ak
	d = al
	I = an
	J = am
	goto i
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = H
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	m.StepsLeft = b
	return
j:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	l = au
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	n = K & 4
	g = K
	goto m
n:
	if l3 != 0 {
		i = c
		C = d
		goto d
	}
	if g&5 != 1 {
		i = c
		C = d
		goto d
	}
	goto o
p:
	L = ax
	goto q
r:
	N = L
	goto s
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto J
	}
	P = v
	Q = v
K:
	aG = m.G1
	if aG == 2 {
		goto L
	}
	R = v
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
	o = Q
O:
	aP = m.G1
	if aP == 0 {
		goto P
	}
	y = P
	p = o
Q:
	aS = m.G1
	T = 0
	if base.B2i32(aS == T)|base.B2i32(R == T) != 0 {
		goto R
	}
	z = y
S:
	aV = m.G1
	if aV == 0 {
		goto T
	}
	V = p
U:
	q = V
b:
	aY = m.G1
	if aY == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = m.G1
	if a8 == 1 {
		F = c
		G = d
		H = 0
		goto a
	}
	h = A
	goto u
J:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = aF
	Q = aE
	goto K
W:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(W))) = p
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = y
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 8
	A = 0
	goto c
L:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	R = aM
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, _consts[37]))
	o = aO
	goto O
P:
	if o != 0 {
		q = o
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	if !(0 <= w) {
		y = w
		p = 0
		goto Q
	}
	S = w & 16777215
	aQ = *(*int32)(unsafe.Add(a, _consts[40]))
	if S < aQ {
		goto X
	}
	x = 0
Y:
	*(*int32)(unsafe.Add(a, _consts[37])) = x
	A = x
	goto c
X:
	aR = *(*int32)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[41])))
	x = aR
	goto Y
R:
	m.StepsLeft = b - 1
	aT = Fn1965(m)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto W
	}
	z = aT
	goto S
T:
	if z < 0 {
		q = p
		goto b
	}
	U = z & 16777215
	aW = *(*int32)(unsafe.Add(a, _consts[40]))
	if aW <= U {
		q = 0
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(U<<4)+uint32(_consts[41])))
	V = aX
	goto U
V:
	A = q
	goto c
v:
	ba = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if ba != 1 {
		Y = h
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h+71))))
	X = bb & 1
	if X != 0 {
		Y = X
		goto f
	}
	s = c
	j = base.B2i32(f&32512 == 0)
	goto e
f:
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	r = bc
	B = Y
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, r, 16866542, 0)
	a = m.M
	b = m.StepsLeft
	Z = 1
	be = m.G1
	if be == Z {
		F = r
		G = B
		H = Z
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	D = base.B2i32(f&32512 == 0)
	if f&32512 == 0 {
		s = i
		j = D
		goto e
	}
	if n != 0 {
		ac = i
		ad = D
		goto D
	}
	aa = D
	goto B
C:
	if j != 0 {
		goto g
	}
	if n != 0 {
		goto g
	}
	ab = g | 4096
Z:
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
aa:
	m.StepsLeft = b
	return
g:
	if j == 0 {
		goto aa
	}
	ab = g & -4097
	goto Z
E:
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	E = bj
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16866687, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		F = E
		G = ad
		H = 2
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3531(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, c)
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
	Fn2455(m, c)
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
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	i = al
	goto x
y:
	m.StepsLeft = b - 1
	Fn2345(m, i, 16834645, 0)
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
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	p = G
	q = o
	goto Q
R:
	m.StepsLeft = b - 1
	Fn6440(m, p)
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
	aU = *(*int32)(unsafe.Add(a, _consts[16]))
	r = aU
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, r, 17892304, 0)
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
func Fn3674(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ac, ad, ae, af, ag, j, ah, ai, aj, ak, k, x, P, y, al int32
	var am, an, ao, ap, aq, ar, l, as, at, n, au, Q, z, d, e, f int32
	var av, c, aw, R, S, o, g, p, A, ax, q, B, C, ay, T, az int32
	var aA, D, aB, U, aC, r, aD, E, V, W, F, X, Y, Z, aE, aa int32
	var G, H, I, aF, aG, s, aH, ab, aI, aJ, h, t, u, v, aK, aL int32
	var aM, J, K, L, N, O, aN, aO, aP, aQ, aR, aS, w, aT, aU, aV int32
	i = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	k = l0
	x = i
	P = i
	y = i
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	l = i
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	n = P
h:
	au = m.G1
	if n != 0 {
		goto i
	}
	Q = 1
j:
	if Q != 0 {
		goto k
	}
	F = k
	X = x
	Y = n
	Z = y
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	aa = F
	G = X
	H = Y
	I = Z
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	s = aa
p:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
r:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
	h = s
	t = G
	u = H
	v = I
a:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(l == 2) != 0 {
		goto t
	}
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = ah
	x = ak
	P = ai
	y = aj
	goto d
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = O
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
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
	l = ar
	goto f
g:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	n = base.B2i32(at&2 == 0)
	goto h
i:
	Q = au
	goto j
k:
	z = k
	d = x
	e = n
	f = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = m.G1
	if av == 0 {
		goto x
	}
	o = z
	g = d
	p = e
	A = f
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	C = A
A:
	ay = m.G1
	T = 0
	if base.B2i32(ay == T)|base.B2i32(l == T) != 0 {
		goto B
	}
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
	D = C
E:
	aB = m.G1
	if aB == 0 {
		goto F
	}
	V = o
	W = p
G:
	F = V
	X = g
	Y = W
	Z = D
	goto l
x:
	c = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if c == 2 {
		aa = c
		G = d
		H = e
		I = f
		goto n
	}
	if c == 0 {
		h = c
		t = d
		u = e
		v = f
		goto a
	}
	if c&3 != 0 {
		h = c
		t = d
		u = e
		v = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw&31 != 12 {
		h = c
		t = d
		u = e
		v = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = R & -2
	o = c
	g = R
	p = S
	A = S
	goto y
z:
	q = A
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17892528 {
		D = q
		goto E
	}
	B = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if B != 0 {
		q = B
		goto H
	}
	C = B
	goto A
B:
	m.StepsLeft = b - 1
	Fn2371(m, p, 17892528)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		J = o
		K = g
		L = p
		N = C
		O = 0
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	U = o + 20
	if g&1 == 0 {
		goto I
	}
	r = U
J:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r+9))))
	E = aD & 2
	if E != 0 {
		z = r
		d = g
		e = E
		f = D
		goto w
	}
	V = r
	W = E
	goto G
I:
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	r = aC
	goto J
m:
	m.StepsLeft = b
	return F
o:
	aG = *(*int32)(unsafe.Add(a, _consts[64]))
	s = aG
	goto p
q:
	m.StepsLeft = b - 1
	Fn2345(m, s, 16950067, 0)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aI = m.G1
	if aI == ab {
		J = s
		K = G
		L = H
		N = I
		O = ab
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn2372(m, h, 16819401)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		J = h
		K = t
		L = u
		N = v
		O = 2
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, K, L, N, O, P, e, Q, R, S, T, U, V, c, k, l int32
	var A, B, v, W, X, Y, Z, aa, ab, ac, i, ad, ae, C, d, n int32
	var af, f, g, ag, D, ah, ai, aj, o, ak, al, p, am, an, E, ao int32
	var w, ap, F, aq, ar, G, x, as, q, at, au, av, y, aw, z, H int32
	var I, ax, J, ay, az, r, s, t, u, aA, aB, aC, aD, aE, aF, h int32
	var aG, aH, aI int32
	_ = ah
	j = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	c = l0
	k = l1
	l = l2
	A = j
	B = j
	v = j
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	i = j
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	d = A
	n = B
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	f = n
	g = v
i:
	ag = m.G1
	D = 0
	if base.B2i32(ag == D)|base.B2i32(i == D) != 0 {
		goto j
	}
k:
	aj = m.G1
	if aj != 0 {
		goto l
	}
	o = base.B2i32(c != 3)
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	p = o
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	w = p
q:
	ap = m.G1
	if ap == 0 {
		x = w
		goto r
	}
	F = w
s:
	aq = m.G1
	if aq == 0 {
		goto t
	}
	G = F
u:
	x = G
r:
	as = m.G1
	if as == 0 {
		goto v
	}
	q = x
w:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	y = q
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
	z = y
	H = f
	I = g
A:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	az = m.G1
	if az == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 24
	P = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = *(*int32)(unsafe.Add(a, uint32(e)+20))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = Q
	k = V
	l = R
	A = S
	B = T
	v = U
	goto c
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = u
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 24
	m.StepsLeft = b
	return 0
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	i = ac
	goto e
f:
	ae = m.G0
	C = ae - 16
	m.G0 = C
	d = C
	n = base.B2i32(4 <= uint32(c))
	goto g
h:
	if n != 0 {
		z = c
		H = n
		I = v
		goto A
	}
	f = d + 4
	g = d + 8
	goto i
j:
	m.StepsLeft = b - 1
	ah = Fn3748(m, l, c, k, f, g)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		r = c
		s = f
		t = g
		u = 0
		goto a
	}
	goto k
l:
	o = c
	goto m
n:
	if o != 0 {
		F = o
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(k+8)))
	p = al
	goto o
p:
	m.StepsLeft = b - 1
	an = Fn1925(m, p)
	a = m.M
	b = m.StepsLeft
	E = 1
	ao = m.G1
	if ao == E {
		r = p
		s = f
		t = g
		u = E
		goto a
	}
	w = an
	goto q
t:
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	G = ar
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	q = d + 4
	goto w
x:
	m.StepsLeft = b - 1
	au = Fn3684(m, l, 2416, q)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		r = q
		s = f
		t = g
		u = 2
		goto a
	}
	y = au
	goto y
z:
	m.G0 = d + 16
	m.StepsLeft = b
	return y
B:
	J = 3
	m.StepsLeft = b - 1
	Fn6954(m, z, 0, J)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		r = z
		s = H
		t = I
		u = J
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ag, ah, ai, aj, ak, c, al, am, an, ao, ap, aq, ar, as, at int32
	var i, k, s, j, J, K, L, N, O, au, av, aw, ax, ay, az, aA int32
	var l, aB, aC, t, P, aD, u, aE, h, Q, aF, R, aG, S, T, v int32
	var w, n, x, y, aH, U, V, aI, aJ, e, aK, aL, o, aM, aN, W int32
	var aO, aP, z, aQ, aR, aS, aT, aU, A, aV, aW, aX, f, X, Y, aY int32
	var aZ, a0, a1, a2, a3, a4, B, a5, a6, Z, C, p, a7, a8, q, a9 int32
	var aa, ba, bb, D, bc, bd, r, be, ab, bf, bg, E, bh, ac, ad, ae int32
	var af, bi, bj, bk, bl, bm, bn, F, bo, bp, bq, br, bs, bt, bu, bv int32
	var G, H, I, bw, bx, by, bz, bA, bB, d, bC, bD, bE int32
	g = 0
	ag = m.G1
	if ag == 2 {
		goto h
	}
	i = l0
	k = l1
	s = l2
	j = l3
	J = g
	K = g
	L = g
	N = g
	O = g
i:
	au = m.G1
	if au == 2 {
		goto j
	}
	l = g
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	v = J
	w = K
	n = L
	x = N
	y = O
m:
	aH = m.G1
	U = 0
	if base.B2i32(aH == U)|base.B2i32(l == U) != 0 {
		goto n
	}
	e = j
o:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	o = k
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
a:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
v:
	bs = m.G1
	if bs == 0 {
		goto b
	}
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
b:
	bv = m.G1
	if bv == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
h:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 36
	ak = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = al
	k = at
	s = am
	j = an
	J = ao
	K = ap
	L = aq
	N = ar
	O = as
	goto i
c:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = I
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 36
	m.StepsLeft = b
	return
j:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	l = aA
	goto k
l:
	aC = m.G0
	t = aC - 16
	m.G0 = t
	P = i + 8
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	u = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(i+4)))
	h = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if h == 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	if Q&31 == 5 {
		S = h
		goto A
	}
d:
	if Q&8192 != 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+20)))
	R = aF
C:
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aG
A:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	if u != 6 {
		goto D
	}
	T = 0
E:
	v = u
	w = t
	n = P
	x = T
	y = S
	goto m
B:
	R = h + 12
	goto C
D:
	T = u
	goto E
n:
	V = 0
	m.StepsLeft = b - 1
	aI = Fn2344(m, x, y, k, -1, V, s, j)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		G = k
		H = j
		I = V
		goto c
	}
	e = aI
	goto o
p:
	switch v {
	case 0:
		goto w
	default:
		goto b
	case 2:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = e
	o = base.B2i32(e == 0)
	goto q
r:
	if o != 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn2819(m, i, e)
	a = m.M
	b = m.StepsLeft
	W = 1
	aO = m.G1
	if aO == W {
		G = o
		H = e
		I = W
		goto c
	}
	goto a
u:
	z = 0
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	f = e
	X = z
	Y = z
G:
	aY = m.G1
	if aY == 2 {
		goto H
	}
	B = z
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
	C = X
	p = Y
K:
	a7 = m.G1
	if a7 == 0 {
		goto L
	}
	q = C
M:
	a9 = m.G1
	aa = 0
	if base.B2i32(a9 == aa)|base.B2i32(B == aa) != 0 {
		goto N
	}
	D = q
O:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	r = f
Q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(B == 1) != 0 {
		goto R
	}
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
	E = r
e:
	bh = m.G1
	if bh == 0 {
		goto U
	}
f:
	br = m.G1
	if br == 1 {
		G = o
		H = e
		I = 2
		goto c
	}
	goto v
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 12
	aU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f = aV
	X = aX
	Y = aW
	goto G
g:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = af
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = p
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	goto f
H:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	B = a4
	goto I
J:
	a6 = m.G0
	Z = a6 - 16
	m.G0 = Z
	C = base.B2i32(f == 2)
	p = Z
	goto K
L:
	if C != 0 {
		E = f
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[65]))
	q = a8
	goto M
N:
	m.StepsLeft = b - 1
	ba = Fn4428(m, f, q)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		ad = f
		ae = q
		af = 0
		goto g
	}
	D = ba
	goto O
P:
	if D != 0 {
		E = f
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, _consts[28]))
	r = bd
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, r, 16950620, 0)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bf = m.G1
	if bf == ab {
		ad = r
		ae = D
		af = ab
		goto g
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(ac+76))) = E
	m.G0 = p + 16
	goto f
x:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 6
	goto b
y:
	m.G0 = w + 16
	goto z
}
func Fn3920(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, c, t, G, H int32
	var I, aj, ak, al, am, an, ao, ap, h, aq, ar, u, v, as, J, at int32
	var K, i, j, k, e, au, w, l, av, n, o, L, aw, ax, ay, p int32
	var az, N, aA, aB, aC, x, q, O, P, Q, aD, aE, aF, R, r, s int32
	var y, aG, aH, S, aI, aJ, T, aK, U, V, W, X, z, Y, aL, A int32
	var aM, aN, aO, aP, B, C, D, E, F, aQ, aR, aS, aT, aU, aV, f int32
	var aW, aX, aY int32
	var aZ float64
	_, _, _ = aA, aH, aN
	g = 0
	Z = m.G1
	if Z == 2 {
		goto b
	}
	c = l0
	t = l1
	G = g
	H = g
	I = g
c:
	aj = m.G1
	if aj == 2 {
		goto d
	}
	h = g
e:
	aq = m.G1
	if aq == 0 {
		goto f
	}
	i = t
	j = G
	k = H
	e = I
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	w = i
	l = e
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	n = k
k:
	o = w
	L = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = m.G1
	if aw == 0 {
		goto m
	}
	p = L
n:
	az = m.G1
	N = 0
	if base.B2i32(az == N)|base.B2i32(h == N) != 0 {
		goto o
	}
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	P = o
	Q = p
r:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	R = n
t:
	r = P
	s = R
	y = Q
u:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	aJ = m.G1
	if aJ == 0 {
		goto x
	}
	U = c
	V = s
y:
	W = U
	X = r
	z = V
	Y = y
z:
	aL = m.G1
	if aL != 0 {
		goto A
	}
	A = j + 8
B:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	aP = m.G1
	if aP == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
b:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = ae
	t = af
	G = ai
	H = ag
	I = ah
	goto c
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = F
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 20
	m.StepsLeft = b
	return
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = ap
	goto e
f:
	ar = m.G0
	u = ar - 16
	m.G0 = u
	v = 12
	aZ = *(*float64)(unsafe.Add(a, uint32(t+v)))
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = aZ
	as = *(*int32)(unsafe.Add(a, uint32(c+v)))
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(J+v)))
	K = at & 7
	i = base.B2i32(K == 0)
	j = u
	k = J
	e = K
	goto g
h:
	if i != 0 {
		W = c
		X = i
		z = k
		Y = e
		goto z
	}
	w = 8 - e
	l = base.B2i32(3 < uint32(e))
	goto i
j:
	if l != 0 {
		r = w
		s = k
		y = l
		goto u
	}
	n = c + 12
	goto k
m:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = ay
	goto n
o:
	m.StepsLeft = b - 1
	aA = Fn5919(m, p, 17892983, 4)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		B = c
		C = o
		D = n
		E = p
		F = 0
		goto a
	}
	goto p
q:
	x = 4
	q = o - x
	O = base.B2i32(uint32(x) < uint32(q))
	if uint32(x) < uint32(q) {
		o = q
		L = O
		goto l
	}
	P = q
	Q = O
	goto r
s:
	aE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	R = aF
	goto t
v:
	m.StepsLeft = b - 1
	aH = Fn5919(m, s, 17892983, r)
	a = m.M
	b = m.StepsLeft
	S = 1
	aI = m.G1
	if aI == S {
		B = c
		C = r
		D = s
		E = y
		F = S
		goto a
	}
	goto w
x:
	T = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	U = T
	V = aK
	goto y
A:
	A = W
	goto B
C:
	m.StepsLeft = b - 1
	aN = Fn5919(m, z, A, 8)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		B = A
		C = X
		D = z
		E = Y
		F = 2
		goto a
	}
	goto D
E:
	m.G0 = j + 16
	goto F
}
func Fn4090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ax, ay, az, aA, aB, p, aC, aD, aE, aF, aG, u, v, G, w int32
	var g, aH, aI, aJ, aK, aL, aM, aN, f, aO, Z, H, aP, aQ, aR, aS int32
	var aT, I, aU, aV, aW, c, aa, ab, aX, aY, aZ, a0, a1, a2, a3, x int32
	var a4, a5, ac, J, h, a6, a7, a8, q, a9, ad, ba, ae, bb, bc, K int32
	var bd, y, be, af, bf, ag, bg, L, bh, z, bi, bj, bk, ah, bl, bm int32
	var ai, aj, bn, N, O, P, bo, bp, bq, br, bs, bt, Q, bu, bv, bw int32
	var ak, bx, i, by, bz, A, bA, bB, R, S, al, am, an, bC, ao, ap int32
	var T, bD, U, bE, bF, V, bG, e, B, bH, d, bI, bJ, bK, C, bL int32
	var aq, bM, bN, ar, D, r, bO, bP, bQ, E, bR, F, W, X, bS, bT int32
	var bU, as, at, au, bV, bW, bX, bY, bZ, b0, b1, b2, Y, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, av, cb, cc, cd, ce, cf, cg, ch, aw, ci, cj int32
	var ck, cl, cm, cn, co, j, k, l, n, o, cp, cq, cr, cs, ct, cu int32
	var s, cv, cw, cx int32
	t = 0
	ax = m.G1
	if ax == 2 {
		goto f
	}
	u = l0
	v = l1
	G = t
	w = t
	g = t
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	f = t
i:
	aO = m.G1
	Z = 0
	if base.B2i32(aO == Z)|base.B2i32(f == Z) != 0 {
		goto j
	}
	i = u
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	A = G
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	T = A
o:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	V = i
q:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	e = V
	B = T
c:
	bH = m.G1
	if bH != 0 {
		goto s
	}
	d = e
t:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	C = B
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	D = C
	r = g
x:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
	E = d
z:
	bR = m.G1
	if bR|E == 0 {
		as = D
		at = E
		au = r
		goto A
	}
	F = D
	W = E
	X = r
B:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
D:
	bU = m.G1
	if bU == 0 {
		goto E
	}
	as = F
	at = W
	au = X
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 5) != 0 {
		goto F
	}
G:
	co = m.G1
	if co == 0 {
		goto H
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
	p = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	u = aC
	v = aG
	G = aD
	w = aE
	g = aF
	goto g
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = o
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = n
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 20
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
	f = aN
	goto i
j:
	H = 0
	aP = m.G1
	if aP == 2 {
		goto I
	}
	c = u
	aa = H
	ab = H
J:
	aX = m.G1
	if aX == 2 {
		goto K
	}
	x = H
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
	J = aa
	h = ab
N:
	a6 = m.G1
	if a6 == 0 {
		goto O
	}
	q = J
P:
	a9 = m.G1
	if q != 0 {
		goto Q
	}
	ad = 1
R:
	if ad != 0 {
		goto S
	}
	y = q
T:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(x == 1) != 0 {
		goto U
	}
	L = c
V:
	bh = m.G1
	if bh == 0 {
		goto W
	}
	z = L
X:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(x == 2) != 0 {
		goto Y
	}
	ah = z
Z:
	bl = m.G1
	if bl == 0 {
		goto aa
	}
	ai = ah
ab:
	aj = ai
ac:
	bn = m.G1
	if bn == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		j = u
		k = G
		l = w
		n = g
		o = 0
		goto a
	}
	i = ak
	goto k
I:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	aV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = aU
	aa = aW
	ab = aV
	goto J
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = P
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	ak = 0
	goto d
K:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	x = a3
	goto L
M:
	a5 = m.G0
	ac = a5 - 16
	m.G0 = ac
	J = base.B2i32(c == 0)
	h = ac
	goto N
O:
	if J != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 == 5 {
		aj = c
		goto ac
	}
e:
	a8 = *(*int32)(unsafe.Add(a, _consts[30]))
	q = a8
	goto P
Q:
	ad = a9
	goto R
S:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(x == ae) != 0 {
		goto ae
	}
	K = q
af:
	bd = m.G1
	if bd == 0 {
		goto ag
	}
ah:
	y = K
	goto T
ae:
	m.StepsLeft = b - 1
	bb = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		N = c
		O = q
		P = 0
		goto b
	}
	K = bb
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[30])) = K
	goto ah
U:
	af = 0
	m.StepsLeft = b - 1
	bf = Fn7116(m, c, y, af, af, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bg = m.G1
	if bg == ag {
		N = c
		O = y
		P = ag
		goto b
	}
	L = bf
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	z = h + 12
	goto X
Y:
	m.StepsLeft = b - 1
	bj = Fn5960(m, z)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		N = z
		O = y
		P = 2
		goto b
	}
	ah = bj
	goto Z
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = bm
	goto ab
ad:
	m.G0 = h + 16
	ak = aj
	goto d
l:
	bz = *(*int32)(unsafe.Add(a, _consts[48]))
	A = bz
	goto m
n:
	if A != 0 {
		e = i
		B = A
		goto c
	}
	bB = m.G0
	R = 16
	S = bB - R
	m.G0 = S
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al+28)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	bC = *(*int32)(unsafe.Add(a, uint32(am+R)))
	ao = *(*int32)(unsafe.Add(a, uint32(bC+32)))
	m.G0 = S + R
	ap = base.B2i32(ao == an)
	if ao == an {
		e = i
		B = ap
		goto c
	}
	T = ap
	goto o
p:
	U = 1
	m.StepsLeft = b - 1
	bE = Fn5051(m, i, v, U)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == U {
		j = i
		k = T
		l = w
		n = g
		o = U
		goto a
	}
	V = bE
	goto q
r:
	m.StepsLeft = b
	return V
s:
	d = w
	goto t
u:
	m.StepsLeft = b - 1
	bJ = Fn2672(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		j = e
		k = B
		l = d
		n = g
		o = 2
		goto a
	}
	C = bJ
	goto v
w:
	if C != 0 {
		F = C
		W = d
		X = g
		goto B
	}
	aq = d + 16
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bM&32 != 0 {
		goto ai
	}
	ar = aq
aj:
	D = d
	r = ar
	goto x
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bN
	goto aj
y:
	m.StepsLeft = b - 1
	bP = Fn2668(m, r)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		j = e
		k = D
		l = d
		n = r
		o = 3
		goto a
	}
	E = bP
	goto z
C:
	m.StepsLeft = b - 1
	Fn4087(m, F, v)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		j = e
		k = F
		l = W
		n = X
		o = 4
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return 6
F:
	bW = m.G1
	if bW == 2 {
		goto ak
	}
	Y = e
al:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto am
	}
	av = 0
an:
	if base.B2i32(b3 == 0)|base.B2i32(av == 0) != 0 {
		goto ao
	}
ap:
	cc = m.G1
	if cc == 0 {
		goto aq
	}
ar:
	cn = m.G1
	if cn == 1 {
		j = e
		k = as
		l = at
		n = au
		o = 5
		goto a
	}
	goto G
ak:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	Y = b2
	goto al
as:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + aw
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = Y
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aw
	goto ar
am:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	av = ca
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2453(m, Y, 16861727)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto as
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b6 = Fn6285(m, c)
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
	cc = Fn4449(m, g, 5, 16845851, 3377)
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
	cg = Fn6294(m, I)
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
	ck = *(*int32)(unsafe.Add(a, _consts[28]))
	an = ck
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, an, 16845794, t)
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
	cS = *(*int32)(unsafe.Add(a, _consts[30]))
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
	cV = Fn6292(m, 16842056, 7)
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
	*(*int32)(unsafe.Add(a, _consts[30])) = ar
	goto aK
av:
	a4 = 0
	m.StepsLeft = b - 1
	cZ = Fn7116(m, d, x, a4, a4, d)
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
	c3 = Fn5960(m, O)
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
	c8 = Fn2635(m, P)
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
	T = *(*int32)(unsafe.Add(a, _consts[15]))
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
	bf = Fn4021(m, be)
	a = m.M
	b = m.StepsLeft
	if bf&-3 != 0 {
		e = bf
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn4020(m, be)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, _consts[66]))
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
	C = 16930201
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
	dQ = Fn1966(m)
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
	dV = Fn5793(m, Y, C, Z)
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
	Fn2441(m, bm, aC)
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
	er = Fn2666(m, aa, bo)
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
	eI = Fn2657(m, ac, ab)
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
	Fn6874(m, ae, h, aI)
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
func Fn4553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, aT, aU, aV, aW, aX, P, aY, aZ, a0, af, c, e, a1, a2, a3 int32
	var a4, a5, a6, a7, f, a8, j, a9, ag, ah, Q, ba, ai, A, bb, bc int32
	var bd, be, bf, B, bg, bh, bi, bj, d, aj, ak, C, bk, bl, bm, bn int32
	var bo, bp, bq, g, br, bs, al, bt, k, h, bu, am, bv, an, bw, bx int32
	var i, by, ao, bz, R, ap, S, D, bA, bB, aq, bC, E, bD, F, T int32
	var bE, bF, bG, l, n, bH, bI, bJ, G, bK, bL, bM, bN, ar, as, at int32
	var bO, bP, U, bQ, bR, bS, o, p, q, r, bT, bU, bV, bW, bX, bY int32
	var H, bZ, b0, b1, au, b2, av, b3, b4, I, b5, s, b6, aw, b7, b8 int32
	var b9, ca, cb, ax, cc, cd, J, ay, ce, V, cf, cg, ch, ci, cj, ck int32
	var cl, cm, az, cn, co, W, cp, aA, cq, cr, X, cs, ct, cu, cv, cw int32
	var cx, aB, cy, cz, cA, aC, aD, cB, t, cC, cD, cE, Y, cF, aE, aF int32
	var aG, aH, aI, Z, cG, aJ, cH, cI, cJ, cK, cL, aK, cM, cN, u, aL int32
	var cO, cP, cQ, cR, cS, cT, cU, aM, cV, cW, aa, cX, aN, cY, cZ, aO int32
	var c0, c1, c2, c3, c4, c5, c6, aP, c7, c8, c9, aQ, da, K, db, aR int32
	var dc, dd, aS, ab, L, ac, de, N, v, O, df, dg, dh, w, x, y int32
	var z, di, dj, dk, dl, dm, dn, ad, do, dp, dq int32
	ae = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	af = l0
	c = l1
	e = ae
k:
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	f = ae
m:
	a8 = m.G1
	if a8 != 0 {
		goto n
	}
	j = base.B2i32(c == 0)
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	Q = j
q:
	ba = m.G1
	ai = 0
	if base.B2i32(ba == ai)|base.B2i32(f == ai) != 0 {
		goto r
	}
	av = Q
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	I = av
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	s = I
w:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	t = e
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	Z = s
A:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	K = Z
C:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	aS = c
E:
	ab = K
	L = aS
	ac = t
d:
	de = m.G1
	if de == 0 {
		goto F
	}
	N = ab
	v = L
	O = ac
c:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	dh = m.G1
	if dh == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	af = aY
	c = a0
	e = aZ
	goto k
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = z
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = y
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	m.StepsLeft = b
	return 0
l:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	f = a7
	goto m
n:
	j = af
	goto o
p:
	if j != 0 {
		N = j
		v = c
		O = e
		goto c
	}
	if c&3 != 0 {
		N = j
		v = c
		O = e
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = base.B2i32(ag&31 != 5)
	if ag&31 != 5 {
		N = ah
		v = c
		O = e
		goto c
	}
	Q = ah
	goto q
r:
	A = 0
	bb = m.G1
	if bb == 2 {
		goto J
	}
	d = c
	aj = A
	ak = A
	C = A
K:
	bk = m.G1
	if bk == 2 {
		goto L
	}
	g = A
M:
	br = m.G1
	if br == 0 {
		goto N
	}
	k = aj
	h = ak
O:
	bu = m.G1
	if k != 0 {
		goto P
	}
	am = 1
Q:
	if am != 0 {
		goto R
	}
	S = k
	D = C
S:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 1) != 0 {
		goto T
	}
	E = S
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	F = E
	T = D
e:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	l = F
	n = T
X:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto Y
	}
	G = d
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
ab:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 3) != 0 {
		goto ac
	}
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	ar = G
	as = l
	at = n
af:
	bO = m.G1
	if bO == 0 {
		goto ag
	}
	U = ar
ah:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 4) != 0 {
		goto ai
	}
aj:
	bS = m.G1
	if bS == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b2 = m.G1
	if b2 == 1 {
		w = Q
		x = c
		y = e
		z = 0
		goto a
	}
	av = au
	goto s
J:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = bg
	aj = bj
	ak = bh
	C = bi
	goto K
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = r
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = q
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	au = 0
	goto f
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	g = bq
	goto M
N:
	bs = m.G0
	al = bs - 16
	m.G0 = al
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	k = base.B2i32(uint32(bt&532676608) < 12582912)
	h = al
	goto O
P:
	am = bu
	goto Q
R:
	bv = m.G1
	an = 0
	if base.B2i32(bv == an)|base.B2i32(g == an) != 0 {
		goto al
	}
	i = k
am:
	by = m.G1
	if by == 0 {
		goto an
	}
	ap = C
ao:
	S = i
	D = ap
	goto S
al:
	m.StepsLeft = b - 1
	bw = Fn2637(m, d)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		o = d
		p = k
		q = C
		r = 0
		goto b
	}
	i = bw
	goto am
an:
	ao = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bz = base.B2i32(ao != 1)
	if ao != 1 {
		F = i
		T = bz
		goto e
	}
	m.StepsLeft = b - 1
	R = Fn1916(m, i)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		F = i
		T = R
		goto e
	}
	ap = R
	goto ao
T:
	m.StepsLeft = b - 1
	bB = Fn5969(m, d)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bC = m.G1
	if bC == aq {
		o = d
		p = S
		q = D
		r = aq
		goto b
	}
	E = bB
	goto U
V:
	if E == 0 {
		ar = d
		as = E
		at = D
		goto af
	}
	m.G0 = h + 16
	au = d
	goto f
W:
	bF = *(*int32)(unsafe.Add(a, _consts[29]))
	bG = *(*int32)(unsafe.Add(a, uint32(F+4)))
	l = bG
	n = bF
	goto X
Y:
	m.StepsLeft = b - 1
	bI = Fn6014(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = d
		p = l
		q = n
		r = 2
		goto b
	}
	G = bI
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, n, 16960164, h)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = G
		p = l
		q = n
		r = 3
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	U = bP
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16852061, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = U
		p = as
		q = at
		r = 4
		goto b
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = base.B2i32(b4 <= 0)
	goto u
v:
	if I != 0 {
		ab = I
		L = c
		ac = e
		goto d
	}
	s = c + 16
	goto w
x:
	aw = 0
	b7 = m.G1
	if b7 == 2 {
		goto ap
	}
	J = c
	ay = aw
aq:
	ce = m.G1
	if ce != 0 {
		goto ar
	}
	V = 0
as:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto at
	}
	az = aw
au:
	if base.B2i32(cf == 0)|base.B2i32(az == 0) != 0 {
		goto av
	}
	W = J
aw:
	cp = m.G1
	if cp == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = 1
	cB = m.G1
	if cB == aD {
		w = s
		x = c
		y = e
		z = aD
		goto a
	}
	t = aC
	goto y
ay:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = J
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = V
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	aC = 0
	goto g
ap:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ax)))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	J = cc
	ay = cd
	goto aq
ar:
	V = ay
	goto as
at:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	az = cm
	goto au
av:
	m.StepsLeft = b - 1
	cn = Fn1919(m, J)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ay
	}
	W = cn
	goto aw
ax:
	if W < 0 {
		X = V
		goto h
	}
	aA = W & 16777215
	cq = *(*int32)(unsafe.Add(a, _consts[40]))
	if cq <= aA {
		X = 0
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aA<<4)+uint32(_consts[41])))
	X = cr
h:
	aC = X
	goto g
z:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cD&32 != 0 {
		goto az
	}
	Y = s
aA:
	cF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aE = cF + Y
	aF = base.B2i32(uint32(aE) <= uint32(Y))
	if aF == 0 {
		goto aB
	}
	aI = aF
aC:
	Z = aI
	goto A
az:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = cE
	goto aA
aB:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aE-1))))
	aH = base.B2i32(aG == 47)
	if aG == 47 {
		ab = aH
		L = c
		ac = t
		goto d
	}
	aI = aH
	goto aC
B:
	aJ = 0
	cH = m.G1
	if cH == 2 {
		goto aD
	}
	u = c
	aL = aJ
aE:
	cO = m.G1
	if cO == 2 {
		goto aF
	}
	aM = aJ
aG:
	cV = m.G1
	if cV == 0 {
		goto aH
	}
	aa = aL
aI:
	cX = m.G1
	aN = 0
	if base.B2i32(cX == aN)|base.B2i32(aM == aN) != 0 {
		goto aJ
	}
	aO = u
aK:
	c0 = m.G1
	if c0 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	da = m.G1
	if da == 1 {
		w = Z
		x = c
		y = t
		z = 2
		goto a
	}
	K = aQ
	goto C
aD:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aK)))
	cN = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	u = cM
	aL = cN
	goto aE
aM:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = u
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aa
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	aQ = 0
	goto i
aF:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aM = cU
	goto aG
aH:
	m.StepsLeft = b - 1
	cW = Fn4410(m, u)
	a = m.M
	b = m.StepsLeft
	aa = cW
	goto aI
aJ:
	m.StepsLeft = b - 1
	cY = Fn5911(m, aa, u)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aM
	}
	aO = cY
	goto aK
aL:
	aQ = aO
	goto i
D:
	aR = 1
	m.StepsLeft = b - 1
	dc = Fn5919(m, K, 16923300, aR)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == aR {
		w = K
		x = c
		y = t
		z = 3
		goto a
	}
	aS = dc
	goto E
F:
	m.StepsLeft = b
	return L
G:
	m.StepsLeft = b - 1
	Fn2348(m, v, 5)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		w = N
		x = v
		y = O
		z = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4571(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, L, N, O, P, Q, f, R, S, T, U, V, c, l, u, v int32
	var w, W, X, Y, Z, aa, ab, ac, n, ad, o, p, ae, q, x, y int32
	var d, af, z, A, B, e, ag, ah, C, r, i, ai, j, aj, D, ak int32
	var al, s, am, an, t, k, ao, E, ap, aq, F, G, ar, as, at, au int32
	var H, av, I, J, K, aw, ax, ay, az, aA, aB, g, aC, aD, aE int32
	h = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	c = l0
	l = 1
	u = h
	v = h
	w = h
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	n = h
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	q = l
	x = u
	y = v
	d = w
i:
	af = m.G1
	if q != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
m:
	as = m.G1
	if as == 0 {
		goto n
	}
b:
	av = m.G1
	if av == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return
d:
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
	l = S
	u = V
	v = T
	w = U
	goto e
c:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = K
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = b
	return
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = ac
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(c+168)))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+24)))
	ae = base.B2i32(p == 0)
	if p == 0 {
		goto a
	}
	q = base.B2i32(l == 0)
	x = ae
	y = p
	d = o
	goto i
j:
	z = af
	goto k
l:
	A = q
	B = x
	e = y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = m.G1
	if ag == 0 {
		goto q
	}
	r = A
	i = B
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	j = r
t:
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(n == D) != 0 {
		goto u
	}
v:
	al = m.G1
	if al == 0 {
		goto b
	}
	s = j
w:
	am = m.G1
	if am == 0 {
		goto x
	}
	t = s
	k = i
y:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
A:
	aq = m.G1
	if aq == 0 {
		goto B
	}
C:
	ar = m.G1
	if ar == 0 {
		goto b
	}
	goto m
q:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(uint32(ah)>>8)&127 - 14
	r = C
	i = base.B2i32(uint32(C) < 3)
	goto r
s:
	if i != 0 {
		s = r
		goto w
	}
	j = e + 4
	goto t
u:
	m.StepsLeft = b - 1
	Fn4572(m, c, j, 16866496)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		I = j
		J = i
		K = 0
		goto c
	}
	goto v
x:
	an = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[67])))
	t = an
	k = e + 4
	goto y
z:
	m.StepsLeft = b - 1
	Fn4572(m, c, k, t)
	a = m.M
	b = m.StepsLeft
	E = 1
	ap = m.G1
	if ap == E {
		I = t
		J = k
		K = E
		goto c
	}
	goto A
B:
	F = e + 24
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		A = F
		B = k
		e = G
		goto p
	}
	goto C
n:
	at = *(*int32)(unsafe.Add(a, uint32(d+52)))
	au = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if at < au {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if H == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+168))) = H
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+28))) = d
	goto a
}
func Fn4591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, S, T, U, V, W, c, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var b, g, n, i, o, w, x, y, p, ag, ah, ai, aj, ak, al, am int32
	var q, an, ao, z, ap, aq, ar, A, B, as, at, j, k, r, s, au int32
	var C, av, aw, ax, ay, az, aA, aB, h, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, D, aK, aL, E, aM, aN, aO, aP, aQ, aR, F, aS, aT, aU, aV int32
	var aW, G, aX, H, aY, I, aZ, a0, J, a1, a2, a3, l, t, u, v int32
	var a4, a5, K, a6, L, a7, N, O, P, Q, R, a8, a9, ba, bb, bc int32
	var bd, d, be, bf, bg int32
	f = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	b = l0
	g = l1
	n = l2
	i = l3
	o = f
	w = f
	x = f
	y = f
	p = f
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	q = f
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	j = g
	k = w
	r = x
	s = y
h:
	au = m.G1
	C = 0
	if base.B2i32(au == C)|base.B2i32(q == C) != 0 {
		goto i
	}
	H = j
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	l = b
	t = H
	u = o
	v = p
l:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
	L = l
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
p:
	m.StepsLeft = e
	return
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 36
	W = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = X
	g = af
	n = Y
	i = Z
	o = aa
	w = ab
	x = ac
	y = ad
	p = ae
	goto d
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = R
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Q
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 36
	m.StepsLeft = e
	return
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	q = am
	goto f
g:
	ao = m.G0
	z = ao - 16
	m.G0 = z
	if g != 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ar = *(*int32)(unsafe.Add(a, uint32(b+36)))
	A = aq - ar
	B = b + 144
r:
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	at = *(*int32)(unsafe.Add(a, uint32(b+180)))
	j = at
	k = z
	r = A
	s = as
	goto h
q:
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	A = ap
	B = g + 8
	goto r
i:
	av = m.G1
	if av == 2 {
		goto s
	}
	h = j
t:
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto u
	}
	D = 0
v:
	if base.B2i32(aC == 0)|base.B2i32(D == 0) != 0 {
		goto w
	}
	E = h
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aX = m.G1
	if aX == 1 {
		N = b
		O = j
		P = o
		Q = p
		R = 0
		goto a
	}
	H = G
	goto j
s:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	h = aB
	goto t
z:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + F
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = h
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + F
	G = 0
	goto b
u:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	D = aJ
	goto v
w:
	m.StepsLeft = e - 1
	aK = Fn3383(m, h, h)
	a = m.M
	e = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto z
	}
	E = aK
	goto x
y:
	G = E
	goto b
k:
	I = b + 240
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	a0 = aZ | 4096
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	J = b + 260
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+152)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+156)))
	l = a3
	t = J
	u = a1
	v = a2
	goto l
m:
	m.StepsLeft = e - 1
	a5 = Fn2344(m, u, v, s, r, l, n, i)
	a = m.M
	e = m.StepsLeft
	K = 1
	a6 = m.G1
	if a6 == K {
		N = l
		O = t
		P = u
		Q = v
		R = K
		goto a
	}
	L = a5
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	m.G0 = k + 16
	goto p
}
func Fn4596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, C, D, E, F, G, d, H, I, J, K, L, N, O, f, h int32
	var p, q, i, r, s, P, Q, R, S, T, U, V, j, W, w, X int32
	var Y, g, Z, k, aa, l, ab, x, ac, y, ad, ae, n, af, ag, ah int32
	var b, ai, z, A, aj, ak, t, u, v, al, am, an, ao, ap, aq, e int32
	var ar, as, at int32
	var B, au, av int64
	o = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	f = l0
	h = l1
	p = l2
	q = l3
	i = l4
	r = o
	s = o
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	j = o
e:
	W = m.G1
	w = 0
	if base.B2i32(W == w)|base.B2i32(j == w) != 0 {
		goto f
	}
	g = r
g:
	Z = m.G1
	if Z != 0 {
		goto h
	}
	k = base.B2i32(g == 0)
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	l = g
k:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
m:
	y = l
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
	n = y
p:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
	b = n
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 28
	G = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = H
	h = O
	p = I
	q = J
	i = K
	r = L
	s = N
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = v
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 28
	m.StepsLeft = c
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	j = V
	goto e
f:
	m.StepsLeft = c - 1
	X = Fn4690(m, f, h)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		t = r
		u = s
		v = 0
		goto a
	}
	g = X
	goto g
h:
	k = s
	goto i
j:
	if k != 0 {
		y = g
		goto n
	}
	l = g + 4
	goto k
l:
	m.StepsLeft = c - 1
	Fn4572(m, f, l, 16830370)
	a = m.M
	c = m.StepsLeft
	x = 1
	ac = m.G1
	if ac == x {
		t = l
		u = k
		v = x
		goto a
	}
	goto m
o:
	ae = *(*int32)(unsafe.Add(a, uint32(f+204)))
	n = ae
	goto p
q:
	m.StepsLeft = c - 1
	ag = Fn4221(m, n, 37, 36)
	a = m.M
	c = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		t = n
		u = k
		v = 2
		goto a
	}
	b = ag
	goto r
s:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = B
	*(*int64)(unsafe.Add(a, uint32(b+12))) = B
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 9472
	au = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = au
	av = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = av
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = p
	*(*int32)(unsafe.Add(a, uint32(b+24))) = h
	z = f + 208
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = A
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj&32767 | ak<<15
	m.StepsLeft = c
	return b
}
func Fn4677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aL, aM, aN, aO, aP, i, aQ, aR, aS, aT, aU, aV, n, H, c int32
	var ab, ac, ad, aW, aX, aY, aZ, a0, a1, a2, o, a3, a4, ae, a5, af int32
	var j, g, p, a6, I, a7, q, a8, ag, a9, ba, J, bb, K, ah, L int32
	var bc, N, O, k, bd, P, be, bf, bg, bh, bi, ai, bj, bk, aj, ak int32
	var bl, bm, bn, bo, bp, bq, br, al, bs, bt, am, bu, an, w, r, bv int32
	var bw, ao, bx, by, bz, bA, bB, bC, bD, bE, bF, ap, bG, bH, bI, aq int32
	var ar, bJ, as, x, s, y, bK, bL, h, bM, bN, bO, bP, bQ, e, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, d, t, Q, z, R, at, au, av int32
	var S, b0, b1, b2, b3, b4, b5, b6, T, b7, b8, aw, b9, ca, cb, ax int32
	var ay, cc, cd, A, B, U, V, ce, az, cf, cg, aA, ch, aB, ci, cj int32
	var aC, ck, cl, cm, C, W, X, Y, cn, co, aD, cp, aE, cq, aF, aG int32
	var aH, aI, aJ, cr, cs, ct, cu, cv, cw, f, cx, cy, cz, cA, u, Z int32
	var aa, cB, cC, cD, aK, cE, D, E, F, G, cF, cG, cH, cI, cJ, cK int32
	var l, cL, cM, cN int32
	v = 0
	aL = m.G1
	if aL == 2 {
		goto g
	}
	n = l0
	H = l1
	c = l2
	ab = v
	ac = v
	ad = v
h:
	aW = m.G1
	if aW == 2 {
		goto i
	}
	o = v
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	j = ab
	g = ac
	p = ad
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	q = g
n:
	a8 = m.G1
	ag = 0
	if base.B2i32(a8 == ag)|base.B2i32(o == ag) != 0 {
		goto o
	}
	J = c
p:
	bb = m.G1
	if bb == 0 {
		u = J
		Z = j
		aa = q
		goto b
	}
	K = J
	ah = j
	L = q
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	N = K
	O = ah
	k = L
s:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	as = O
u:
	x = N
	s = as
	y = k
c:
	bK = m.G1
	if bK == 0 {
		goto v
	}
w:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
y:
	u = x
	Z = s
	aa = y
b:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(o == 3) != 0 {
		goto z
	}
	aK = u
A:
	cE = m.G1
	if cE == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = aQ
	H = aV
	c = aR
	ab = aS
	ac = aT
	ad = aU
	goto h
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = G
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = p
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	m.StepsLeft = b
	return 0
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	o = a2
	goto j
k:
	a4 = m.G0
	ae = a4 - 16
	m.G0 = ae
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	af = int32(uint32(a5)>>8) & 127
	j = af - 63
	g = af
	p = ae
	goto l
m:
	switch j {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	I = 16897772
	switch g - 113 {
	case 0:
		x = c
		s = I
		y = g
		goto c
	case 1:
		K = c
		ah = I
		L = g
		goto q
	default:
		N = c
		O = I
		k = g
		goto s
	}
C:
	q = c + 4
	goto n
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a7&-32513 | 26112
	u = c
	Z = j
	aa = g
	goto b
o:
	m.StepsLeft = b - 1
	a9 = Fn4700(m, n, c, q)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		D = c
		E = j
		F = q
		G = 0
		goto a
	}
	J = a9
	goto p
r:
	x = K
	s = 16894198
	y = L
	goto c
t:
	P = 0
	be = m.G1
	if be == 2 {
		goto E
	}
	aj = P
	ak = P
F:
	bl = m.G1
	if bl == 2 {
		goto G
	}
	al = P
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	w = aj
	r = ak
J:
	bv = m.G1
	if bv == 0 {
		goto K
	}
L:
	bw = m.G1
	ao = 0
	if base.B2i32(bw == ao)|base.B2i32(al == ao) != 0 {
		goto M
	}
N:
	by = m.G1
	if by == 0 {
		goto O
	}
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	bJ = m.G1
	if bJ == ar {
		D = N
		E = O
		F = k
		G = ar
		goto a
	}
	as = aq
	goto u
E:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = bk
	ak = bj
	goto F
R:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = r
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = w
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	aq = 0
	goto d
G:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	al = br
	goto H
I:
	bt = m.G0
	am = bt - 16
	m.G0 = am
	if uint32(k) <= 111 {
		goto S
	}
	an = 0
T:
	w = an
	r = am
	goto J
S:
	bu = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[12])))
	an = bu
	goto T
K:
	if w != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	goto L
M:
	m.StepsLeft = b - 1
	Fn2365(m, 16884778, r)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto R
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.G0 = r + 16
	aq = w
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	goto w
x:
	h = 0
	bM = m.G1
	if bM == 2 {
		goto U
	}
	d = n
	t = h
	Q = 16808197
	z = p
	R = h
	at = h
	au = h
	av = h
	S = h
V:
	b0 = m.G1
	if b0 == 2 {
		goto W
	}
	T = h
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
	A = t
	B = at
	U = au
	V = av
Z:
	ce = m.G1
	az = 0
	if base.B2i32(ce == az)|base.B2i32(T == az) != 0 {
		goto aa
	}
	aA = A
ab:
	ch = m.G1
	if ch == 0 {
		goto ac
	}
	C = d
	W = aA
	X = R
	Y = S
ad:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(T == 1) != 0 {
		goto ae
	}
	aE = C
af:
	cq = m.G1
	if cq == 0 {
		goto ag
	}
e:
	cA = m.G1
	if cA == 1 {
		D = x
		E = s
		F = y
		G = 2
		goto a
	}
	goto y
U:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 36
	bQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bR
	t = bZ
	Q = bS
	z = bT
	R = bU
	at = bV
	au = bW
	av = bX
	S = bY
	goto V
f:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aJ
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aI
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 36
	goto e
W:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	T = b6
	goto X
Y:
	b8 = m.G0
	aw = b8 - 16
	m.G0 = aw
	if t != 0 {
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d+40)))
	cb = *(*int32)(unsafe.Add(a, uint32(d+36)))
	ax = ca - cb
	ay = d + 144
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(ay)))
	cd = *(*int32)(unsafe.Add(a, uint32(d+180)))
	A = cd
	B = aw
	U = ax
	V = cc
	goto Z
ah:
	b9 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	ax = b9
	ay = t + 8
	goto ai
aa:
	m.StepsLeft = b - 1
	cf = Fn3384(m, A)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aF = d
		aG = A
		aH = R
		aI = S
		aJ = 0
		goto f
	}
	aA = cf
	goto ab
ac:
	aB = d + 240
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	cj = ci | 4096
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	aC = d + 260
	ck = *(*int32)(unsafe.Add(a, uint32(aC)))
	cl = *(*int32)(unsafe.Add(a, uint32(d+152)))
	cm = *(*int32)(unsafe.Add(a, uint32(d+156)))
	C = cm
	W = aC
	X = ck
	Y = cl
	goto ad
ae:
	m.StepsLeft = b - 1
	co = Fn2344(m, X, Y, V, U, C, Q, z)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cp = m.G1
	if cp == aD {
		aF = C
		aG = W
		aH = X
		aI = Y
		aJ = aD
		goto f
	}
	aE = co
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(W))) = aE
	m.G0 = B + 16
	goto e
z:
	m.StepsLeft = b - 1
	cC = Fn4616(m, n, H, u)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		D = u
		E = Z
		F = aa
		G = 3
		goto a
	}
	aK = cC
	goto A
B:
	m.G0 = p + 16
	m.StepsLeft = b
	return aK
}
func Fn4867(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ac, ad, ae, af, ag, g, ah, ai, aj, ak, al, am, h, J, z int32
	var K, A, p, an, ao, ap, aq, ar, as, at, j, au, av, q, k, aw int32
	var L, B, ax, ay, az, aA, aB, l, aC, aD, aE, aF, aG, C, D, r int32
	var N, O, aH, aI, aJ, aK, aL, aM, aN, P, aO, aP, E, Q, aQ, aR int32
	var aS, F, G, aT, R, aU, aV, S, aW, aX, aY, aZ, a0, a1, a2, n int32
	var a3, a4, a5, T, a6, c, a7, a8, a9, U, V, ba, W, bb, X, d int32
	var e, H, bc, Y, bd, be, Z, I, o, s, bf, bg, bh, bi, aa, bj int32
	var bk, bl, bm, ab, bn, t, u, v, w, x, y, bo, bp, bq, br, bs int32
	var bt, i, bu, bv, bw int32
	f = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	h = l0
	J = f
	z = f
	K = f
	A = f
	p = f
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	j = f
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	q = J
	k = K
i:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(j == L) != 0 {
		goto j
	}
	c = q
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	d = z
	e = k
	H = A
m:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	o = H
	s = p
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
s:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
b:
	bi = m.G1
	if bi == 0 {
		goto u
	}
v:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
	ab = h
x:
	bn = m.G1
	if bn == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	al = *(*int32)(unsafe.Add(a, uint32(g)+20))
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ah
	J = am
	z = aj
	K = ai
	A = ak
	p = al
	goto e
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = y
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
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
	j = at
	goto g
h:
	av = *(*int32)(unsafe.Add(a, _consts[68]))
	q = av
	k = h + 20
	goto i
j:
	B = 0
	ax = m.G1
	if ax == 2 {
		goto z
	}
	C = q
	D = 28
	r = 17997536
	N = B
	O = B
A:
	aH = m.G1
	if aH == 2 {
		goto B
	}
	P = B
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	F = N
	G = O
E:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(P == R) != 0 {
		goto F
	}
	S = r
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
		t = q
		u = z
		v = k
		w = A
		x = p
		y = 0
		goto a
	}
	c = T
	goto k
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C = aC
	D = aD
	r = aE
	N = aG
	O = aF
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
	n = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = F
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	T = 0
	goto c
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = aN
	goto C
D:
	aP = m.G0
	E = aP - 16
	m.G0 = E
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Q
	aQ = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+328)))
	F = aS
	G = E
	goto E
F:
	m.StepsLeft = b - 1
	aU = Fn2826(m, F, C, D, r)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto I
	}
	S = aU
	goto G
H:
	m.G0 = G + 16
	T = S
	goto c
l:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if a8&1 == 0 {
		goto J
	}
	U = k
K:
	V = c + 20
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	W = ba & 1
	if W != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	X = bb
M:
	d = X
	e = U
	H = W
	goto m
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	U = a9
	goto K
L:
	X = V
	goto M
n:
	m.StepsLeft = b - 1
	Fn7184(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bd = m.G1
	if bd == Y {
		t = c
		u = d
		v = e
		w = H
		x = p
		y = Y
		goto a
	}
	goto o
p:
	Z = 16
	I = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	*(*int32)(unsafe.Add(a, uint32(d+Z))) = I
	o = I
	s = base.B2i32(I == 0)
	goto q
r:
	if s != 0 {
		goto b
	}
	if o&3 != 0 {
		goto b
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn2819(m, c, o)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		t = c
		u = d
		v = e
		w = o
		x = s
		y = 2
		goto a
	}
	goto b
u:
	aa = 20
	bj = *(*int32)(unsafe.Add(a, uint32(e+aa)))
	*(*int32)(unsafe.Add(a, uint32(d+aa))) = bj
	goto v
w:
	m.StepsLeft = b - 1
	bl = Fn4414(m, h, c, 2)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		t = c
		u = d
		v = e
		w = o
		x = s
		y = 3
		goto a
	}
	ab = bl
	goto x
y:
	m.StepsLeft = b
	return ab
}
func Fn4868(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ap, aq, ar, as, at, g, au, av, aw, ax, ay, az, h, R, C int32
	var S, D, r, aA, aB, aC, aD, aE, aF, aG, j, aH, aI, s, k, aJ int32
	var T, E, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, aT, F, G, t int32
	var U, V, aU, aV, aW, aX, aY, aZ, a0, W, a1, a2, H, X, a3, a4 int32
	var a5, I, J, a6, Y, a7, a8, Z, a9, ba, bb, bc, bd, be, bf, n int32
	var bg, bh, bi, aa, bj, c, bk, bl, bm, ab, ac, bn, ad, bo, ae, d int32
	var e, K, bp, af, bq, br, ag, L, o, u, bs, bt, bu, bv, ah, bw int32
	var bx, ai, by, bz, bA, bB, bC, N, bD, bE, bF, v, p, aj, bG, bH int32
	var bI, bJ, bK, bL, bM, O, bN, bO, ak, q, bP, al, bQ, bR, bS, P int32
	var bT, bU, bV, am, bW, bX, bY, bZ, b0, b1, Q, b2, b3, b4, an, b5 int32
	var ao, b6, w, x, y, z, A, B, b7, b8, b9, ca, cb, cc, i, cd int32
	var ce, cf int32
	_ = bT
	f = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	h = l0
	R = f
	C = f
	S = f
	D = f
	r = f
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	j = f
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	s = R
	k = S
k:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(j == T) != 0 {
		goto l
	}
	c = s
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	d = C
	e = k
	K = D
o:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	o = K
	u = r
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
b:
	bv = m.G1
	if bv == 0 {
		goto w
	}
x:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
	ao = h
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+20))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = au
	R = az
	C = aw
	S = av
	D = ax
	r = ay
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
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	j = aG
	goto i
j:
	aI = *(*int32)(unsafe.Add(a, _consts[68]))
	s = aI
	k = h + 20
	goto k
l:
	E = 0
	aK = m.G1
	if aK == 2 {
		goto B
	}
	F = s
	G = 28
	t = 17997536
	U = E
	V = E
C:
	aU = m.G1
	if aU == 2 {
		goto D
	}
	W = E
E:
	a1 = m.G1
	if a1 == 0 {
		goto F
	}
	I = U
	J = V
G:
	a6 = m.G1
	Y = 0
	if base.B2i32(a6 == Y)|base.B2i32(W == Y) != 0 {
		goto H
	}
	Z = t
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bj = m.G1
	if bj == 1 {
		w = s
		x = C
		y = k
		z = D
		A = r
		B = 0
		goto a
	}
	c = aa
	goto m
B:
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
	F = aP
	G = aQ
	t = aR
	U = aT
	V = aS
	goto C
K:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = I
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	aa = 0
	goto c
D:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	W = a0
	goto E
F:
	a2 = m.G0
	H = a2 - 16
	m.G0 = H
	X = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = X
	a3 = *(*int32)(unsafe.Add(a, uint32(X+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+328)))
	I = a5
	J = H
	goto G
H:
	m.StepsLeft = b - 1
	a7 = Fn2826(m, I, F, G, t)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto K
	}
	Z = a7
	goto I
J:
	m.G0 = J + 16
	aa = Z
	goto c
n:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if bl&1 == 0 {
		goto L
	}
	ab = k
M:
	ac = c + 20
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	ad = bn & 1
	if ad != 0 {
		goto N
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = bo
O:
	d = ae
	e = ab
	K = ad
	goto o
L:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = bm
	goto M
N:
	ae = ac
	goto O
p:
	m.StepsLeft = b - 1
	Fn7184(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	af = 1
	bq = m.G1
	if bq == af {
		w = c
		x = d
		y = e
		z = K
		A = r
		B = af
		goto a
	}
	goto q
r:
	ag = 16
	L = *(*int32)(unsafe.Add(a, uint32(e+ag)))
	*(*int32)(unsafe.Add(a, uint32(d+ag))) = L
	o = L
	u = base.B2i32(L == 0)
	goto s
t:
	if u != 0 {
		goto b
	}
	if o&3 != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn2819(m, c, o)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		w = c
		x = d
		y = e
		z = o
		A = u
		B = 2
		goto a
	}
	goto b
w:
	ah = 20
	bw = *(*int32)(unsafe.Add(a, uint32(e+ah)))
	*(*int32)(unsafe.Add(a, uint32(d+ah))) = bw
	goto x
y:
	ai = 0
	by = m.G1
	if by == 2 {
		goto P
	}
	v = h
	p = c
	aj = ai
Q:
	bG = m.G1
	if bG == 2 {
		goto R
	}
	O = ai
S:
	bN = m.G1
	if bN == 0 {
		goto T
	}
	q = aj
U:
	bP = m.G1
	al = 0
	if base.B2i32(bP == al)|base.B2i32(O == al) != 0 {
		goto V
	}
W:
	bR = m.G1
	if bR == 0 {
		goto X
	}
Y:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(O == 1) != 0 {
		goto Z
	}
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b5 = m.G1
	if b5 == 1 {
		w = c
		x = d
		y = e
		z = o
		A = u
		B = 3
		goto a
	}
	ao = an
	goto z
P:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	bE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	v = bD
	p = bE
	aj = bF
	goto Q
e:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = am
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	an = 0
	goto d
R:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	O = bM
	goto S
T:
	bO = m.G0
	ak = bO - 16
	m.G0 = ak
	q = ak
	goto U
V:
	m.StepsLeft = b - 1
	Fn4415(m, p, v)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		am = 0
		goto e
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	goto Y
Z:
	P = 1
	m.StepsLeft = b - 1
	bT = Fn6978(m, p, 3329, P, q)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == P {
		am = P
		goto e
	}
	goto aa
ab:
	m.G0 = q + 16
	an = p
	goto d
A:
	m.StepsLeft = b
	return ao
}
func Fn4876(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, at, au, av, aw, ax, k, ay, az, aA, aB, c, F, ae, G, aC int32
	var aD, aE, aF, aG, aH, aI, l, aJ, aK, n, o, f, aL, af, H, aM int32
	var aN, aO, aP, aQ, p, aR, aS, aT, aU, q, g, I, J, aV, aW, aX int32
	var aY, aZ, a0, a1, h, a2, ag, a3, a4, d, a5, a6, K, i, a7, a8 int32
	var a9, r, ba, ah, bb, bc, j, bd, be, bf, L, bg, ai, bh, bi, bj int32
	var bk, s, t, u, v, bl, bm, bn, bo, bp, bq, w, br, bs, bt, aj int32
	var bu, x, bv, N, y, e, bw, bx, ak, by, bz, z, bA, al, bB, O int32
	var bC, P, am, bD, bE, A, Q, bF, bG, an, bH, R, bI, ao, B, S int32
	var bJ, bK, T, bL, bM, bN, bO, bP, bQ, U, bR, bS, bT, C, V, W int32
	var bU, bV, bW, bX, bY, bZ, b0, X, b1, ap, b2, b3, Y, b4, aq, b5 int32
	var b6, ar, as, b7, b8, b9, ca, cb, cc, Z, cd, ce, cf, cg, ch, aa int32
	var ab, ac, ad, ci, cj, ck, cl, cm, cn, D, co, cp, cq int32
	E = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	c = l0
	F = l1
	ae = E
	G = E
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	l = E
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	o = F
	f = ae
l:
	aL = m.G1
	af = 0
	if base.B2i32(aL == af)|base.B2i32(l == af) != 0 {
		goto m
	}
	x = o
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	y = x
	e = G
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	A = c
	Q = y
r:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	R = Q
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	B = A
	S = R
c:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	T = S
w:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = ay
	F = aB
	ae = az
	G = aA
	goto h
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ad
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ac
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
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
	l = aI
	goto j
k:
	aK = m.G0
	n = aK - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F
	o = n + 12
	f = n
	goto l
m:
	H = 0
	aM = m.G1
	if aM == 2 {
		goto A
	}
	q = c
	g = o
	I = H
	J = H
B:
	aV = m.G1
	if aV == 2 {
		goto C
	}
	h = H
D:
	a2 = m.G1
	ag = 0
	if base.B2i32(a2 == ag)|base.B2i32(h == ag) != 0 {
		goto E
	}
	d = I
F:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
	K = g
	i = J
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	r = K
J:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	j = r
N:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 2) != 0 {
		goto O
	}
	L = i
P:
	bg = m.G1
	if L != 0 {
		goto Q
	}
	ai = 1
R:
	if ai == 0 {
		goto d
	}
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
T:
	bj = m.G1
	if bj == 0 {
		goto U
	}
d:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bu = m.G1
	if bu == 1 {
		aa = c
		ab = o
		ac = G
		ad = 0
		goto b
	}
	x = aj
	goto n
A:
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
	q = aR
	g = aU
	I = aS
	J = aT
	goto B
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = v
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	aj = 0
	goto e
C:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	h = a1
	goto D
E:
	m.StepsLeft = b - 1
	a3 = Fn6310(m, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		s = g
		t = I
		u = J
		v = 0
		goto a
	}
	d = a3
	goto F
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	K = a6
	i = base.B2i32(d == 0)
	goto H
I:
	if i != 0 {
		j = K
		goto N
	}
	m.StepsLeft = b - 1
	a8 = Fn6307(m, d)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	a9 = Fn2362(m, d)
	a = m.M
	b = m.StepsLeft
	r = a9
	goto J
K:
	m.StepsLeft = b - 1
	Fn4516(m, 16810534, q, r)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bb = m.G1
	if bb == ah {
		s = r
		t = d
		u = i
		v = ah
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	be = Fn6320(m, j)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		s = j
		t = d
		u = i
		v = 2
		goto a
	}
	L = be
	goto P
Q:
	ai = bg
	goto R
S:
	m.StepsLeft = b - 1
	Fn4516(m, 16810534, q, j)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		s = j
		t = d
		u = L
		v = 3
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aj = d
	goto e
o:
	if x == 4049 {
		goto W
	}
	N = x
X:
	y = base.B2i32(N == 0)
	e = N
	goto p
W:
	N = 153
	goto X
q:
	if y != 0 {
		B = c
		S = y
		goto c
	}
	if e != 153 {
		goto Y
	}
Z:
	ak = c + 20
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if by&1 == 0 {
		goto aa
	}
	z = ak
ab:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bA == 3 {
		goto ac
	}
	P = z
ad:
	am = 8
	bD = *(*int32)(unsafe.Add(a, uint32(P+am)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bE
	A = f + am
	Q = P
	goto r
Y:
	bx = base.B2i32(uint32(e-4048) <= 4294967151)
	if uint32(e-4048) <= 4294967151 {
		B = c
		S = bx
		goto c
	}
	goto Z
aa:
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	z = bz
	goto ab
ac:
	al = z
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(al+4)))
	O = *(*int32)(unsafe.Add(a, uint32(bB+20)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bC == 3 {
		al = O
		goto ae
	}
	P = O
	goto ad
s:
	m.StepsLeft = b - 1
	bG = Fn4881(m, A, e, 0)
	a = m.M
	b = m.StepsLeft
	an = 1
	bH = m.G1
	if bH == an {
		aa = A
		ab = Q
		ac = e
		ad = an
		goto b
	}
	R = bG
	goto t
u:
	m.G0 = f + 16
	if R != 0 {
		goto af
	}
	ao = 0
ag:
	m.StepsLeft = b
	return ao
af:
	ao = 6
	goto ag
v:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = bK
	goto w
x:
	bM = m.G1
	if bM == 2 {
		goto ah
	}
	C = 16817060
	V = B
	W = T
ai:
	bU = m.G1
	if bU == 2 {
		goto aj
	}
	X = 0
ak:
	b1 = m.G1
	ap = 0
	if base.B2i32(b1 == ap)|base.B2i32(X == ap) != 0 {
		goto al
	}
	Y = C
am:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(X == 1) != 0 {
		goto an
	}
ao:
	b6 = m.G1
	if b6 == 0 {
		goto ap
	}
aq:
	cg = m.G1
	if cg == 1 {
		aa = B
		ab = T
		ac = e
		ad = 2
		goto b
	}
	goto y
ah:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	bS = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(U)+8))
	C = bR
	V = bS
	W = bT
	goto ai
f:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = as
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	goto aq
aj:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	X = b0
	goto ak
al:
	m.StepsLeft = b - 1
	b2 = Fn5892(m, C)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ar = C
		as = 0
		goto f
	}
	Y = b2
	goto am
an:
	m.StepsLeft = b - 1
	Fn2473(m, Y, V, W)
	a = m.M
	b = m.StepsLeft
	aq = 1
	b5 = m.G1
	if b5 == aq {
		ar = Y
		as = aq
		goto f
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4893(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aE, aF, aG, aH, aI, n, aJ, aK, aL, aM, g, O, P, o, aN int32
	var aO, aP, aQ, aR, aS, aT, d, aU, aV, p, q, e, aW, Q, B, aX int32
	var aY, aZ, a0, a1, R, a2, a3, r, S, a4, a5, a6, a7, a8, a9, ba int32
	var T, bb, U, c, V, bc, bd, be, W, bf, bg, C, bh, X, bi, bj int32
	var bk, bl, bm, bn, bo, Y, bp, bq, br, Z, bs, aa, bt, bu, ab, bv int32
	var ac, ad, s, f, ae, af, bw, bx, ag, by, ah, t, bz, ai, aj, bA int32
	var bB, D, bC, u, bD, bE, v, bF, bG, bH, ak, bI, al, w, x, bJ int32
	var am, bK, an, bL, bM, bN, bO, bP, ao, bQ, bR, h, ap, bS, bT, bU int32
	var bV, bW, bX, bY, aq, bZ, b0, E, b1, ar, b2, b3, as, b4, b5, b6 int32
	var b7, b8, b9, ca, at, cb, cc, cd, au, ce, av, F, cf, aw, G, cg int32
	var H, ch, ci, cj, ck, cl, I, cm, cn, co, y, ax, ay, cp, cq, cr int32
	var cs, ct, cu, cv, J, cw, cx, az, cy, z, K, cz, aA, cA, cB, L int32
	var cC, cD, cE, aB, cF, cG, aC, aD, cH, cI, cJ, cK, cL, cM, N, cN int32
	var cO, cP, cQ, cR, i, j, k, cS, cT, cU, cV, cW, cX, A, cY, cZ int32
	var c0 int32
	l = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	g = l0
	O = l
	P = l
	o = l
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	d = l
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	q = O
	e = P
l:
	aW = m.G1
	Q = 0
	if base.B2i32(aW == Q)|base.B2i32(d == Q) != 0 {
		goto m
	}
	aa = q
n:
	bt = m.G1
	bu = m.G1
	if bu != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 127
	ad = int32(uint32(bv)>>22) & ac
	s = ad
	f = ab
	ae = base.B2i32(ad != ac)
p:
	if ae != 0 {
		goto q
	}
	af = 1
r:
	if af != 0 {
		goto s
	}
	t = s
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	u = t
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	v = u
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	ak = v
z:
	bI = m.G1
	if bI == 0 {
		goto A
	}
	w = ak
	x = f
B:
	bJ = m.G1
	if x != 0 {
		goto C
	}
	am = 1
D:
	if am != 0 {
		goto E
	}
	F = w
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	aw = F
	G = x
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
J:
	cR = m.G1
	if cR == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = aJ
	O = aM
	P = aK
	o = aL
	goto h
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = k
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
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
	d = aT
	goto j
k:
	aV = m.G0
	p = aV - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	q = p + 12
	e = p
	goto l
m:
	B = 0
	aX = m.G1
	if aX == 2 {
		goto L
	}
	r = q
	S = B
M:
	a4 = m.G1
	if a4 == 2 {
		goto N
	}
	T = B
O:
	bb = m.G1
	if bb == 0 {
		goto P
	}
	c = S
	V = B
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
S:
	be = m.G1
	W = 0
	if base.B2i32(be == W)|base.B2i32(T == W) != 0 {
		goto T
	}
	C = c
U:
	bh = m.G1
	if bh == 0 {
		goto V
	}
W:
	X = C
X:
	bi = m.G1
	if bi == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = m.G1
	if bs == 1 {
		i = q
		j = o
		k = 0
		goto a
	}
	aa = Z
	goto n
L:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	r = a2
	S = a3
	goto M
Z:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	Z = 0
	goto b
N:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	T = ba
	goto O
P:
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	c = U
	V = base.B2i32(U == 0)
	goto Q
R:
	if V != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 == 5 {
		X = c
		goto X
	}
c:
	goto S
T:
	m.StepsLeft = b - 1
	bf = Fn4447(m, c, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto Z
	}
	C = bf
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	goto W
Y:
	Z = X
	goto b
o:
	s = aa
	f = o
	ae = o
	goto p
q:
	af = bt
	goto r
s:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 1) != 0 {
		goto aa
	}
	ah = s
ab:
	t = ah
	goto t
aa:
	m.StepsLeft = b - 1
	bx = Fn1919(m, f)
	a = m.M
	b = m.StepsLeft
	ag = 1
	by = m.G1
	if by == ag {
		i = s
		j = f
		k = ag
		goto a
	}
	ah = bx
	goto ab
u:
	ai = 0
	if t < ai {
		D = ai
		goto d
	}
	aj = t & 16777215
	bA = *(*int32)(unsafe.Add(a, _consts[40]))
	if bA <= aj {
		D = 0
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aj<<4)+uint32(_consts[41])))
	D = bB
d:
	bC = *(*int32)(unsafe.Add(a, uint32(D+12)))
	u = base.B2i32(2 <= bC)
	goto v
w:
	if u != 0 {
		aw = u
		G = f
		goto H
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = bE
	goto x
y:
	m.StepsLeft = b - 1
	bG = Fn5967(m, v)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		i = v
		j = f
		k = 2
		goto a
	}
	ak = bG
	goto z
A:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = al
	x = base.B2i32(al != g)
	goto B
C:
	am = bJ
	goto D
E:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 3) != 0 {
		goto ac
	}
	av = w
ad:
	F = av
	goto F
ac:
	an = 0
	bL = m.G1
	if bL == 2 {
		goto ae
	}
	h = g
	ap = an
af:
	bS = m.G1
	if bS == 2 {
		goto ag
	}
	aq = an
ah:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
	E = ap
aj:
	b1 = m.G1
	ar = 0
	if base.B2i32(b1 == ar)|base.B2i32(aq == ar) != 0 {
		goto ak
	}
	as = h
al:
	b4 = m.G1
	if b4 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ce = m.G1
	if ce == 1 {
		i = w
		j = x
		k = 3
		goto a
	}
	av = au
	goto ad
ae:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	bR = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = bQ
	ap = bR
	goto af
an:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(at))) = h
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = E
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	au = 0
	goto e
ag:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aq = bY
	goto ah
ai:
	m.StepsLeft = b - 1
	b0 = Fn4410(m, h)
	a = m.M
	b = m.StepsLeft
	E = b0
	goto aj
ak:
	m.StepsLeft = b - 1
	b2 = Fn5911(m, E, h)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto an
	}
	as = b2
	goto al
am:
	au = as
	goto e
G:
	m.G0 = e + 16
	m.StepsLeft = b
	return F
I:
	H = 0
	ch = m.G1
	if ch == 2 {
		goto ao
	}
	y = G
	ax = H
	ay = H
ap:
	cp = m.G1
	if cp == 2 {
		goto aq
	}
	J = H
ar:
	cw = m.G1
	if cw == 0 {
		goto as
	}
	z = ax
	K = ay
at:
	cz = m.G1
	aA = 0
	if base.B2i32(cz == aA)|base.B2i32(J == aA) != 0 {
		goto au
	}
	L = y
av:
	cC = m.G1
	if cC == 0 {
		goto aw
	}
ax:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(J == 1) != 0 {
		goto ay
	}
az:
	cG = m.G1
	if cG == 0 {
		goto aA
	}
aB:
	cQ = m.G1
	if cQ == 1 {
		i = aw
		j = G
		k = 4
		goto a
	}
	goto J
ao:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	cn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	co = *(*int32)(unsafe.Add(a, uint32(I)+4))
	y = cm
	ax = co
	ay = cn
	goto ap
f:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aD
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aC
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	goto aB
aq:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	J = cv
	goto ar
as:
	cx = m.G0
	az = cx - 16
	m.G0 = az
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	z = az
	K = cy
	goto at
au:
	m.StepsLeft = b - 1
	cA = Fn2637(m, y)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aC = y
		aD = 0
		goto f
	}
	L = cA
	goto av
aw:
	cD = *(*int32)(unsafe.Add(a, uint32(L+4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16808497, z)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cF = m.G1
	if cF == aB {
		aC = L
		aD = aB
		goto f
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5023(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, O, P, Q, R, S, e, T, U, V, W, X, i, E, F, j int32
	var k, Y, Z, aa, ab, ac, ad, ae, f, af, ag, w, G, g, x, ah int32
	var H, I, ai, aj, c, ak, al, J, am, l, an, n, y, K, L, ao int32
	var o, z, ap, A, B, p, q, aq, ar, as, C, D, at, au, av, aw int32
	var N, ax, r, s, t, u, v, ay, az, aA, aB, aC, aD, h, aE, aF int32
	var aG int32
	d = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	i = l0
	E = d
	F = d
	j = d
	k = d
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	f = d
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	g = E
	x = F
h:
	ah = m.G1
	H = 0
	if base.B2i32(ah == H)|base.B2i32(f == H) != 0 {
		goto i
	}
	c = i
j:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(f == 1) != 0 {
		goto k
	}
	l = k
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	o = g
	z = j
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	p = o
	q = z
p:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 2) != 0 {
		goto q
	}
r:
	as = m.G1
	if as == 0 {
		goto s
	}
t:
	C = p
	D = q
b:
	at = m.G1
	if at == 0 {
		goto u
	}
v:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 3) != 0 {
		goto w
	}
	N = c
x:
	ax = m.G1
	if ax == 0 {
		goto y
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
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = T
	E = U
	F = V
	j = W
	k = X
	goto d
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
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
	f = ae
	goto f
g:
	ag = m.G0
	w = ag - 16
	m.G0 = w
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = G
	g = G
	x = w
	goto h
i:
	I = 0
	m.StepsLeft = b - 1
	ai = Fn4991(m, g, i, I)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		r = i
		s = g
		t = j
		u = k
		v = I
		goto a
	}
	c = ai
	goto j
k:
	m.StepsLeft = b - 1
	al = Fn5024(m, c)
	a = m.M
	b = m.StepsLeft
	J = 1
	am = m.G1
	if am == J {
		r = c
		s = g
		t = j
		u = k
		v = J
		goto a
	}
	l = al
	goto l
m:
	n = c + 12
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	K = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(y+4))) = L
	*(*int32)(unsafe.Add(a, uint32(L))) = y
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = n
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	o = base.B2i32(ao != 1)
	z = y
	goto n
o:
	if o != 0 {
		C = o
		D = z
		goto b
	}
	A = c + 8
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		C = A
		D = B
		goto b
	}
	p = A
	q = B
	goto p
q:
	m.StepsLeft = b - 1
	Fn4982(m, q)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		r = c
		s = p
		t = q
		u = l
		v = 2
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto t
u:
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	m.StepsLeft = b - 1
	av = Fn5012(m, l)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		r = c
		s = C
		t = D
		u = l
		v = 3
		goto a
	}
	N = av
	goto x
y:
	m.G0 = x + 16
	m.StepsLeft = b
	return N
}
func Fn5136(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var w, c, g, h, i, d, j, k, l, n, o, p, q, r, x, y int32
	var z, A, B, s, e, C, D, t, P, Q, E, F, R, u, G, H int32
	var I, f, J, v, S, K, L, T, N, O int32
	w = 19650218
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	g = 4
	i = w
	j = l0 + 16
	l = 1
	c = g
	h = i
	d = j
	k = l
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		n = 30
		o = 1812433253
		p = c + (int32(uint32(h)>>(uint(n)%32))^h)*o - 3
		*(*int32)(unsafe.Add(a, uint32(d-12))) = p
		q = c + (int32(uint32(p)>>(uint(n)%32))^p)*o - 2
		*(*int32)(unsafe.Add(a, uint32(d-8))) = q
		r = c + (int32(uint32(q)>>(uint(n)%32))^q)*o - 1
		*(*int32)(unsafe.Add(a, uint32(d-4))) = r
		if base.B2i32(c == 624) == 0 {
			x = (int32(uint32(r)>>30) ^ r) * 1812433253
			*(*int32)(unsafe.Add(a, uint32(d))) = c + x
			y = 4
			g = c + y
			i = x + (k + 3)
			j = d + 16
			l = k + y
			c = g
			h = i
			d = j
			k = l
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2500))) = 1
	z = l0 + 2496
	*(*int32)(unsafe.Add(a, uint32(z))) = z
	A = 624
	if l2 <= A {
		B = A
	} else {
		B = l2
	}
	s = 1
	e = 0
	C = B
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		D = 2
		t = l0 + s<<(uint(D)%32)
		P = *(*int32)(unsafe.Add(a, uint32(l1+e<<(uint(D)%32))))
		Q = *(*int32)(unsafe.Add(a, uint32(t)))
		E = *(*int32)(unsafe.Add(a, uint32(t-4)))
		*(*int32)(unsafe.Add(a, uint32(t))) = P + e + (Q ^ (int32(uint32(E)>>30)^E)*1664525)
		F = s + 1
		if 624 <= F {
			R = *(*int32)(unsafe.Add(a, uint32(l0+2492)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = R
			u = 1
		} else {
			u = F
		}
		G = e + 1
		if G < l2 {
			H = G
		} else {
			H = 0
		}
		I = C - 1
		if I != 0 {
			s = u
			e = H
			C = I
			continue
		}
		break
		break
	}
	f = u
	J = -623
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		v = l0 + f<<2
		S = *(*int32)(unsafe.Add(a, uint32(v)))
		K = *(*int32)(unsafe.Add(a, uint32(v-4)))
		*(*int32)(unsafe.Add(a, uint32(v))) = S ^ (int32(uint32(K)>>30)^K)*1566083941 - f
		L = f + 1
		if 624 <= L {
			T = *(*int32)(unsafe.Add(a, uint32(l0+2492)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = T
			N = 1
		} else {
			N = L
		}
		O = J + 1
		if O != 0 {
			f = N
			J = O
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	m.StepsLeft = b
	return
}
func Fn5269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aR, aS, aT, aU, aV, i, aW, aX, aY, aZ, a0, d, c, aj, T int32
	var j, a1, a2, a3, a4, a5, a6, a7, k, a8, s, a9, ba, bb, ak, U int32
	var al, bc, bd, t, l, be, bf, am, V, bg, bh, bi, bj, bk, an, bl int32
	var bm, g, ao, bn, bo, bp, bq, br, bs, bt, W, bu, ap, u, aq, bv int32
	var v, bw, ar, bx, by, X, bz, n, as, bA, bB, Y, bC, bD, at, bE int32
	var au, bF, av, aw, ax, bG, bH, bI, bJ, bK, bL, ay, bM, bN, bO, Z int32
	var bP, w, bQ, az, h, e, bR, aA, aB, bS, aC, x, y, o, p, bT int32
	var aD, bU, aa, bV, bW, bX, bY, bZ, z, b0, b1, b2, b3, A, aE, B int32
	var aF, b4, b5, b6, b7, b8, b9, ca, ab, cb, cc, ac, f, ad, cd, aG int32
	var aH, ce, cf, ae, cg, af, ch, ci, C, D, cj, ck, ag, cl, aI, cm int32
	var cn, co, aJ, ah, cp, aK, aL, aM, cq, cr, cs, ct, cu, cv, E, cw int32
	var cx, cy, aN, aO, cz, aP, F, cA, cB, G, cC, cD, cE, ai, cF, q int32
	var H, I, J, K, cG, aQ, cH, cI, L, N, O, P, Q, R, cJ, cK int32
	var cL, cM, cN, cO, r, cP, cQ, cR int32
	S = 0
	aR = m.G1
	if aR == 2 {
		goto i
	}
	d = l0
	c = l1
	aj = l2
	T = S
	j = S
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	k = S
l:
	a8 = m.G1
	if a8 != 0 {
		goto m
	}
	s = base.B2i32(d <= 0)
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	t = s
	l = T
p:
	be = m.G1
	if be|l == 0 {
		goto q
	}
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(k == am) != 0 {
		goto r
	}
	w = t
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	h = d
	e = w
d:
	bR = m.G1
	if bR == 0 {
		goto u
	}
	x = h
	y = c
	o = l
	p = j
v:
	bT = m.G1
	if y != 0 {
		goto w
	}
	aD = 1
x:
	if aD != 0 {
		goto y
	}
	F = x
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	G = y
B:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	ai = F
D:
	cF = m.G1
	if cF == 0 {
		goto E
	}
	q = ai
	H = G
	I = e
	J = o
	K = p
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	cI = m.G1
	if cI == 0 {
		goto H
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = aW
	c = a0
	aj = aX
	T = aY
	j = aZ
	goto j
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = R
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Q
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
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
	k = a7
	goto l
m:
	s = aj
	goto n
o:
	if s != 0 {
		q = d
		H = c
		I = s
		J = T
		K = j
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d<<2+c-4)))
	bb = m.G0
	ak = 16
	U = bb - ak
	m.G0 = U
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = al
	bc = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	bd = Fn6940(m, bc)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + ak
	t = ba
	l = bd
	goto p
q:
	h = d
	e = 2
	goto d
r:
	V = 0
	bg = m.G1
	if bg == 2 {
		goto I
	}
	g = t
	ao = V
J:
	bn = m.G1
	if bn == 2 {
		goto K
	}
	W = V
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	u = ao
	aq = V
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	v = u
P:
	bw = m.G1
	ar = 0
	if base.B2i32(bw == ar)|base.B2i32(W == ar) != 0 {
		goto Q
	}
	X = g
R:
	bz = m.G1
	if bz == 0 {
		goto S
	}
	n = X
	as = v
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	Y = as
V:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(W == 1) != 0 {
		goto W
	}
	au = n
X:
	bF = m.G1
	if bF == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		L = d
		N = c
		O = t
		P = l
		Q = j
		R = 0
		goto a
	}
	w = Z
	goto s
I:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(an)))
	bm = *(*int32)(unsafe.Add(a, uint32(an)+4))
	g = bl
	ao = bm
	goto J
e:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ax
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	Z = 0
	goto c
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	W = bt
	goto L
M:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	u = ap
	aq = ap & 32768
	goto N
O:
	if aq != 0 {
		n = g
		as = u
		goto T
	}
	v = int32(uint32(u)>>16) & 15
	goto P
Q:
	m.StepsLeft = b - 1
	bx = Fn3097(m, g, v)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		av = g
		aw = v
		ax = 0
		goto e
	}
	X = bx
	goto R
S:
	Z = X
	goto c
U:
	bB = *(*int32)(unsafe.Add(a, uint32(n+28)))
	Y = bB
	goto V
W:
	m.StepsLeft = b - 1
	bD = Fn3097(m, n, Y)
	a = m.M
	b = m.StepsLeft
	at = 1
	bE = m.G1
	if bE == at {
		av = n
		aw = Y
		ax = at
		goto e
	}
	au = bD
	goto X
Y:
	Z = au
	goto c
t:
	az = d - 1
	if az != 0 {
		h = az
		e = w
		goto d
	}
	q = 0
	H = c
	I = w
	J = l
	K = j
	goto b
u:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = 10
	if 2 <= uint32(h) {
		goto Z
	}
	aC = aB
aa:
	x = 1
	y = base.B2i32(e == 2)
	o = aC
	p = aA
	goto v
Z:
	if h != 2 {
		q = h
		H = c
		I = e
		J = aB
		K = aA
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aC = bS
	goto aa
w:
	aD = bT
	goto x
y:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(k == 1) != 0 {
		goto ab
	}
	aP = x
ac:
	F = aP
	goto z
ab:
	aa = 0
	bV = m.G1
	if bV == 2 {
		goto ad
	}
	A = e
	aE = aa
	B = 1
	aF = aa
ae:
	b4 = m.G1
	if b4 == 2 {
		goto af
	}
	ab = aa
ag:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	f = aE
	ad = aF
ai:
	cd = m.G1
	aG = 0
	if base.B2i32(cd == aG)|base.B2i32(ab == aG) != 0 {
		goto aj
	}
	ae = A
ak:
	cg = m.G1
	if cg != 0 {
		goto al
	}
	af = base.B2i32(ae == 0)
am:
	ch = m.G1
	if ch == 0 {
		goto an
	}
	C = af
	D = B
ao:
	cj = m.G1
	if cj == 0 {
		goto ap
	}
	ag = C
aq:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(ab == 1) != 0 {
		goto ar
	}
as:
	cn = m.G1
	if cn == 0 {
		goto at
	}
au:
	co = m.G1
	if co != 0 {
		goto av
	}
	aJ = 0
aw:
	ah = aJ
f:
	cp = m.G1
	if cp == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aO = 1
	cz = m.G1
	if cz == aO {
		L = x
		N = y
		O = e
		P = o
		Q = p
		R = aO
		goto a
	}
	aP = aN
	goto ac
ad:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = b0
	aE = b3
	B = b2
	aF = b1
	goto ae
h:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aM
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ad
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	aN = 0
	goto g
af:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ab = ca
	goto ag
ah:
	cc = m.G0
	ac = cc - 16
	m.G0 = ac
	f = ac
	ad = ac + 12
	goto ai
aj:
	aH = 1
	m.StepsLeft = b - 1
	ce = Fn1828(m, A, 17900452, aH, ad)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == aH {
		aK = A
		aL = B
		aM = 0
		goto h
	}
	ae = ce
	goto ak
al:
	af = ae
	goto am
an:
	if af != 0 {
		ah = B
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = ci
	D = 1
	goto ao
ap:
	switch C {
	case 0:
		goto au
	default:
	case 6:
		ah = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16826994
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = ck
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2345(m, ag, 17900416, f)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cm = m.G1
	if cm == aI {
		aK = ag
		aL = D
		aM = aI
		goto h
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aJ = D
	goto aw
ax:
	m.G0 = f + 16
	aN = ah
	goto g
A:
	cB = *(*int32)(unsafe.Add(a, _consts[5]))
	G = cB
	goto B
C:
	m.StepsLeft = b - 1
	cD = Fn5247(m, G, p, o, F)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		L = F
		N = G
		O = e
		P = o
		Q = p
		R = 2
		goto a
	}
	ai = cD
	goto D
E:
	m.StepsLeft = b
	return ai
F:
	aQ = 1
	m.StepsLeft = b - 1
	Fn6954(m, q, aQ, 2)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == aQ {
		L = q
		N = H
		O = I
		P = J
		Q = K
		R = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5374(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aw, ax, ay, az, aA, N, aB, aC, A, p, aD, aE, aF, aG, aH int32
	var aI, aJ, e, aK, aL, f, aM, aN, q, aO, O, P, aP, aQ, B, aR int32
	var C, aS, aT, aU, aV, aW, Q, aX, aY, r, R, aZ, a0, a1, a2, a3 int32
	var a4, a5, S, a6, a7, D, a8, T, a9, ba, U, bb, bc, bd, be, bf int32
	var bg, bh, V, bi, bj, bk, W, X, bl, E, bm, c, bn, bo, s, bp int32
	var g, Y, bq, br, Z, aa, bs, ab, h, t, bt, ac, bu, bv, bw, bx int32
	var by, ad, bz, bA, u, ae, bB, bC, bD, bE, bF, bG, bH, af, bI, bJ int32
	var F, bK, ag, bL, bM, ah, bN, bO, bP, bQ, bR, bS, bT, ai, bU, bV int32
	var bW, aj, bX, i, bY, j, bZ, b0, b1, b2, b3, v, b4, b5, b6, b7 int32
	var k, ak, al, am, b8, b9, ca, cb, cc, cd, ce, an, cf, cg, G, H int32
	var ao, d, I, w, ap, ch, ci, J, cj, aq, ck, cl, cm, cn, ar, as int32
	var co, cp, cq, cr, cs, ct, cu, x, cv, cw, cx, at, cy, au, cz, y int32
	var z, cA, cB, K, cC, cD, cE, l, n, o, cF, cG, cH, cI, cJ, cK int32
	var av, cL, cM, cN int32
	_ = ck
	L = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	A = l0
	p = L
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	e = L
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	f = A
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	q = f
m:
	aO = m.G1
	O = 0
	if base.B2i32(aO == O)|base.B2i32(e == O) != 0 {
		goto n
	}
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	B = q
q:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	E = B
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	c = E
u:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	s = p
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	h = c
	t = s
y:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	i = t
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	au = h
C:
	cz = m.G1
	if cz == 0 {
		goto D
	}
	y = au
	z = i
b:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	K = y
F:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	cE = m.G1
	if cE == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	A = aB
	p = aC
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
	av = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(av))) = l
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = n
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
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
	e = aJ
	goto i
j:
	aL = *(*int32)(unsafe.Add(a, uint32(A+16)))
	f = aL
	goto k
l:
	switch f {
	case 0:
	default:
		c = f
		goto u
	case 2:
		B = f
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, _consts[28]))
	q = aN
	goto m
n:
	P = 0
	m.StepsLeft = b - 1
	Fn2345(m, q, 16887532, P)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		l = q
		n = p
		o = P
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	C = 0
	aS = m.G1
	if aS == 2 {
		goto J
	}
	r = C
	R = C
K:
	aZ = m.G1
	if aZ == 2 {
		goto L
	}
	S = C
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	D = R
O:
	a8 = m.G1
	T = 0
	if base.B2i32(a8 == T)|base.B2i32(S == T) != 0 {
		goto P
	}
	U = r
Q:
	bb = m.G1
	if bb == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = 1
	bl = m.G1
	if bl == X {
		l = B
		n = p
		o = X
		goto a
	}
	E = W
	goto s
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	r = aX
	R = aY
	goto K
S:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(V))) = r
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = D
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	W = 0
	goto c
L:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	S = a5
	goto M
N:
	a7 = *(*int32)(unsafe.Add(a, _consts[27]))
	D = a7
	goto O
P:
	m.StepsLeft = b - 1
	a9 = Fn1414(m, D, r)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto S
	}
	U = a9
	goto Q
R:
	W = U
	goto c
t:
	m.StepsLeft = b
	return E
v:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	s = base.B2i32(bo&2 == 0)
	goto w
x:
	if s != 0 {
		y = c
		z = s
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if g == 0 {
		y = c
		z = g
		goto b
	}
	Y = g + 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bq&32 != 0 {
		goto T
	}
	Z = Y
U:
	if Z == 0 {
		y = c
		z = g
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if aa == 0 {
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	ab = bs
W:
	h = c + 20
	t = ab
	goto y
T:
	br = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = br
	goto U
V:
	ab = 0
	goto W
z:
	ac = 0
	bu = m.G1
	if bu == 2 {
		goto X
	}
	u = t
	ae = ac
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	af = ac
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	F = ae
ac:
	bK = m.G1
	ag = 0
	if base.B2i32(bK == ag)|base.B2i32(af == ag) != 0 {
		goto ad
	}
	ah = u
ae:
	bN = m.G1
	if bN == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bX = m.G1
	if bX == 1 {
		l = h
		n = t
		o = 2
		goto a
	}
	i = aj
	goto A
X:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(ad)))
	bA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	u = bz
	ae = bA
	goto Y
ag:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = u
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = F
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	aj = 0
	goto d
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	af = bH
	goto aa
ab:
	bJ = *(*int32)(unsafe.Add(a, _consts[27]))
	F = bJ
	goto ac
ad:
	m.StepsLeft = b - 1
	bL = Fn1414(m, F, u)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto ag
	}
	ah = bL
	goto ae
af:
	aj = ah
	goto d
B:
	j = 0
	bZ = m.G1
	if bZ == 2 {
		goto ah
	}
	k = h
	ak = j
	al = j
	am = j
ai:
	b8 = m.G1
	if b8 == 2 {
		goto aj
	}
	an = j
ak:
	cf = m.G1
	if cf == 0 {
		goto al
	}
	d = ak
	I = al
	w = am
	ap = j
am:
	ch = m.G1
	if ch == 0 {
		goto an
	}
	J = k
ao:
	cj = m.G1
	aq = 0
	if base.B2i32(cj == aq)|base.B2i32(an == aq) != 0 {
		goto ap
	}
aq:
	cm = m.G1
	if cm == 0 {
		goto ar
	}
	ar = w
as:
	as = ar
at:
	co = m.G1
	if co == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cy = m.G1
	if cy == 1 {
		l = h
		n = i
		o = 3
		goto a
	}
	au = at
	goto C
ah:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = b4
	ak = b5
	al = b7
	am = b6
	goto ai
av:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = I
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	at = 0
	goto e
aj:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	an = ce
	goto ak
al:
	cg = m.G0
	G = cg - 32
	m.G0 = G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = H
	ao = *(*int32)(unsafe.Add(a, uint32(k+68)))
	d = G
	I = ao
	w = H
	ap = base.B2i32(ao == H)
	goto am
an:
	if ap != 0 {
		as = w
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 3302
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	ci = *(*int32)(unsafe.Add(a, uint32(k+60)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ci
	J = d + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	ck = Fn5834(m, I, 3309, J)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto av
	}
	goto aq
ar:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ar = cn
	goto as
au:
	m.G0 = d + 32
	at = as
	goto e
D:
	m.StepsLeft = b
	return i
E:
	cB = *(*int32)(unsafe.Add(a, _consts[28]))
	K = cB
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16821794, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		l = K
		n = z
		o = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5655(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, J, K, L, N, O, h, P, Q, R, S, T, c, d, i, B int32
	var j, U, V, W, X, Y, Z, aa, k, ab, e, ac, ad, C, D, y int32
	var f, g, ae, p, z, A, af, E, ag, ah, F, ai, G, aj, H, q int32
	var ak, al, I, am, l, an, ao, ap, aq, r, s, t, ar, as, at, u int32
	var v, w, x, au, av, aw, ax, ay, az, n, aA, aB, aC int32
	o = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	c = l0
	d = l1
	i = o
	B = o
	j = o
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	k = o
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	y = i
	f = e
	g = j
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	A = y
m:
	af = m.G1
	E = 0
	if base.B2i32(af == E)|base.B2i32(k == E) != 0 {
		goto n
	}
o:
	ah = m.G1
	if ah == 0 {
		goto p
	}
	F = A
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
	q = F
s:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	l = q
u:
	an = m.G1
	if an == 0 {
		goto v
	}
w:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
a:
	aq = m.G1
	if aq == 0 {
		goto y
	}
	r = l
	s = f
	t = g
c:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(k == 3) != 0 {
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
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = P
	d = T
	i = Q
	B = R
	j = S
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
	n = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 20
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
	e = B
	goto i
j:
	if e != 0 {
		r = i
		s = e
		t = j
		goto c
	}
	if c&3 != 0 {
		r = i
		s = e
		t = j
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad&31 != 12 {
		r = i
		s = e
		t = j
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	y = D
	f = D
	g = C
	goto k
l:
	p = y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 18004156 {
		F = p
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if z != 0 {
		p = z
		goto C
	}
	A = z
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, f, 18004156)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		u = A
		v = f
		w = g
		x = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	G = c + 20
	if g&1 != 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aj
E:
	q = H
	goto s
D:
	H = G
	goto E
t:
	m.StepsLeft = b - 1
	al = Fn5854(m, q, d)
	a = m.M
	b = m.StepsLeft
	I = 1
	am = m.G1
	if am == I {
		u = q
		v = f
		w = g
		x = I
		goto b
	}
	l = al
	goto u
v:
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn2819(m, c, d)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		u = l
		v = f
		w = g
		x = 2
		goto b
	}
	goto a
y:
	m.StepsLeft = b
	return base.B2i32(l == 0)
z:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = r
		v = s
		w = t
		x = 3
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5847(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, I, J, K, L, N, j, O, P, Q, b, q, d, R, S, T int32
	var U, V, W, X, k, Y, e, Z, r, s, f, t, aa, u, ab, ac int32
	var v, w, x, g, l, ad, y, ae, af, h, ag, n, z, ah, A, ai int32
	var B, C, aj, ak, o, al, D, am, an, E, F, G, H, ao, ap, aq int32
	var ar, as, at, p, au, av, aw int32
	i = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	b = l0
	q = i
	d = i
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	k = i
f:
	Y = m.G1
	if Y != 0 {
		goto g
	}
	e = base.B2i32(134217728 <= uint32(d))
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	g = e
	l = d
j:
	ad = m.G1
	y = 0
	if base.B2i32(ad == y)|base.B2i32(k == y) != 0 {
		goto k
	}
	h = l
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	B = g
	C = h
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	o = b
p:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	an = m.G1
	if an == 0 {
		goto s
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
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = O
	q = P
	d = Q
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = H
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = F
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
	m.StepsLeft = c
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
	e = q
	goto h
i:
	if e != 0 {
		B = e
		C = d
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 18005712
	r = 32 - base.I32_clz(d)
	s = 2
	if uint32(s) < uint32(r) {
		goto t
	}
	f = s
u:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	t = f << 3
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[69]))))
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(aa)
	u = int32(8) << (uint(f) % 32)
	ab = base.B2i32(uint32(d) < 16)
	if uint32(d) < 16 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70])))
	v = ac << 2
	w = v
	x = int32(int64(u) + int64(v))
w:
	g = x
	l = w
	goto j
t:
	f = r
	goto u
v:
	w = ab
	x = u
	goto w
k:
	m.StepsLeft = c - 1
	ae = Fn2944(m, g)
	a = m.M
	c = m.StepsLeft
	af = m.G1
	if af == 1 {
		E = b
		F = g
		G = l
		H = 0
		goto b
	}
	h = ae
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(n) < 5 {
		goto a
	}
	z = int32(int64(int32(8)<<(uint(n)%32)) + int64(h))
	if z == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[70])))
	A = ah << 2
	if A == 0 {
		goto a
	}
	base.MemoryFill(m, z, int32(0), A)
a:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ai)
	m.StepsLeft = c
	return b
o:
	ak = *(*int32)(unsafe.Add(a, _consts[14]))
	o = ak
	goto p
q:
	m.StepsLeft = c - 1
	Fn2345(m, o, 16847558, 0)
	a = m.M
	c = m.StepsLeft
	D = 1
	am = m.G1
	if am == D {
		E = o
		F = B
		G = C
		H = D
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5925(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aO, aP, aQ, aR, aS, h, aT, aU, aV, aW, aX, aY, c, X, Y int32
	var Z, q, I, aZ, a0, a1, a2, a3, a4, a5, l, a6, a7, J, aa, n int32
	var r, a8, ab, K, a9, ac, ad, ae, s, t, L, ba, af, N, bb, bc int32
	var bd, be, bf, i, bg, bh, bi, bj, bk, bl, O, u, v, w, ag, ah int32
	var bm, bn, bo, bp, bq, br, bs, P, bt, bu, Q, ai, bv, bw, bx, x int32
	var y, R, by, aj, ak, bz, bA, e, bB, bC, al, z, A, S, bD, am int32
	var an, ao, bE, ap, aq, ar, as, bF, at, bG, bH, au, av, aw, ax, bI int32
	var bJ, bK, bL, bM, bN, j, bO, bP, bQ, ay, bR, d, bS, az, T, bT int32
	var bU, aA, bV, o, bW, bX, bY, aB, aC, B, aD, aE, bZ, b0, b1, aF int32
	var U, b2, aG, b3, b4, b5, b6, b7, aH, b8, b9, f, C, ca, cb, cc int32
	var cd, ce, cf, cg, p, ch, V, ci, cj, aI, aJ, aK, W, ck, aL, cl int32
	var cm, cn, aM, co, cp, cq, cr, cs, ct, cu, D, cv, cw, cx, cy, cz int32
	var cA, aN, cB, cC, cD, cE, cF, cG, cH, E, F, G, H, cI, cJ, cK int32
	var cL, cM, cN, k, cO, cP, cQ int32
	_ = cn
	g = 0
	aO = m.G1
	if aO == 2 {
		goto j
	}
	c = l0
	X = g
	Y = g
	Z = g
	q = g
	I = g
k:
	aZ = m.G1
	if aZ == 2 {
		goto l
	}
	l = g
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	s = X
	t = Y
	L = Z
o:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(l == af) != 0 {
		goto p
	}
	d = s
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	T = t
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	o = q
u:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = 127
	aC = int32(uint32(bY)>>22) & aB
	B = aC
	aD = base.B2i32(aC != aB)
w:
	if aD != 0 {
		goto x
	}
	aE = 1
y:
	if aE != 0 {
		goto z
	}
	U = B
A:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
C:
	cF = m.G1
	if cF == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aT
	X = aY
	Y = aU
	Z = aV
	q = aW
	I = aX
	goto k
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = H
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = I
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	m.StepsLeft = b
	return 0
l:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = a5
	goto m
n:
	a7 = m.G0
	J = a7 - 16
	m.G0 = J
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	n = c + 4
b:
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if r == 0 {
		goto E
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if a8&8220 != 0 {
		goto F
	}
	ac = r
G:
	ad = ac
H:
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ae
	s = ad
	t = ae
	L = J
	goto o
f:
	switch c {
	case 0:
		n = 18652948
		goto b
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	if c&1 != 0 {
		goto K
	}
	aa = 18654428
L:
	n = aa
	goto b
J:
	n = 18652944
	goto b
I:
	n = 18652940
	goto b
K:
	aa = 18652876
	goto L
E:
	ad = 0
	goto H
F:
	ab = r
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if a9&8220 != 0 {
		ab = K
		goto M
	}
	ac = K
	goto G
p:
	N = 0
	bb = m.G1
	if bb == 2 {
		goto N
	}
	O = t
	u = s
	v = 8197
	w = 24
	ag = N
	ah = N
O:
	bm = m.G1
	if bm == 2 {
		goto P
	}
	P = N
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
	x = O
	y = ag
	R = ah
S:
	by = m.G1
	aj = 0
	if base.B2i32(by == aj)|base.B2i32(P == aj) != 0 {
		goto T
	}
	e = x
U:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if e&3 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z&31 != 26 {
		goto d
	}
	if z&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z & -131078
	an = z
	ao = al
W:
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	ap = an
	aq = ao
	ar = base.B2i32(bE&64 == 0)
X:
	if ar != 0 {
		goto Y
	}
	as = 1
Z:
	if as != 0 {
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
g:
	bR = m.G1
	if bR == 1 {
		E = s
		F = t
		G = q
		H = 0
		goto a
	}
	d = ay
	goto q
N:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = bg
	u = bl
	v = bh
	w = bi
	ag = bj
	ah = bk
	goto O
h:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ax
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = R
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	ay = 0
	goto g
P:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	P = bs
	goto Q
R:
	bu = m.G0
	Q = bu - 16
	m.G0 = Q
	ai = 12
	bv = *(*int32)(unsafe.Add(a, uint32(O+28)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+ai)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+328)))
	x = bx
	y = Q
	R = Q + ai
	goto S
T:
	ak = 1
	m.StepsLeft = b - 1
	bz = Fn2812(m, x, u, v, ak, w, R)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == ak {
		au = x
		av = v
		aw = w
		ax = 0
		goto h
	}
	e = bz
	goto U
V:
	ap = v
	aq = w
	ar = u
	goto X
d:
	A = int32(uint32(al-12) >> 2)
	S = 127
	bD = base.B2i32(uint32(A) < uint32(S))
	if uint32(A) < uint32(S) {
		goto ad
	}
	am = S
ae:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = am<<19 | 1610612736
	an = bD
	ao = A
	goto W
ad:
	am = A
	goto ae
Y:
	as = bB
	goto Z
aa:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(P == 1) != 0 {
		goto af
	}
ag:
	goto ab
af:
	m.StepsLeft = b - 1
	Fn2813(m, e)
	a = m.M
	b = m.StepsLeft
	at = 1
	bG = m.G1
	if bG == at {
		au = e
		av = ap
		aw = aq
		ax = at
		goto h
	}
	goto ag
ac:
	m.G0 = y + 16
	ay = e
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	az = d + 12
	*(*int64)(unsafe.Add(a, uint32(az))) = 0
	T = az
	goto s
t:
	m.StepsLeft = b - 1
	bU = Fn5884(m, d, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bV = m.G1
	if bV == aA {
		E = d
		F = T
		G = q
		H = aA
		goto a
	}
	o = bU
	goto u
v:
	B = T
	aD = I
	goto w
x:
	aE = bW
	goto y
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 2) != 0 {
		goto ah
	}
	aF = B
ai:
	U = aF
	goto A
ah:
	m.StepsLeft = b - 1
	b0 = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		E = d
		F = B
		G = o
		H = 2
		goto a
	}
	aF = b0
	goto ai
B:
	aG = 0
	b3 = m.G1
	if b3 == 2 {
		goto aj
	}
	f = o
	C = U
ak:
	ca = m.G1
	if ca == 2 {
		goto al
	}
	p = aG
am:
	ch = m.G1
	if ch != 0 {
		goto an
	}
	V = base.B2i32(f == 0)
ao:
	ci = m.G1
	cj = m.G1
	if cj != 0 {
		goto ap
	}
	if V != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI&2048 != 0 {
		goto e
	}
	aJ = base.B2i32(aI&16415 != 16389)
aq:
	if aJ != 0 {
		goto ar
	}
	aK = 1
as:
	W = 0
	ck = m.G1
	if base.B2i32(ck == W)|base.B2i32(p == W) != 0 {
		goto at
	}
	aL = W
au:
	if aL != 0 {
		goto av
	}
aw:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(p == 1) != 0 {
		goto ax
	}
ay:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(p == 2) != 0 {
		goto az
	}
aA:
	cr = m.G1
	if cr == 0 {
		goto i
	}
e:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(p == 3) != 0 {
		goto aB
	}
aC:
	cu = m.G1
	if cu == 0 {
		goto aD
	}
i:
	cE = m.G1
	if cE == 1 {
		E = d
		F = U
		G = o
		H = 3
		goto a
	}
	goto C
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	f = b8
	C = b9
	goto ak
c:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = D
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = f
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = C
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	goto i
al:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	p = cg
	goto am
an:
	V = aG
	goto ao
ap:
	aJ = V
	goto aq
ar:
	aK = ci
	goto as
at:
	aL = aK
	goto au
av:
	m.StepsLeft = b - 1
	Fn5918(m, f)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		D = 0
		goto c
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	cn = Fn1941(m, C)
	a = m.M
	b = m.StepsLeft
	aM = 1
	co = m.G1
	if co == aM {
		D = aM
		goto c
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1947(m, f, C)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		D = 2
		goto c
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2455(m, f)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		D = 3
		goto c
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cG&3145728 | cH&-3145729
	m.G0 = L + 16
	m.StepsLeft = b
	return o
}
func Fn5982(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, af, ag, ah, ai, aj, h, ak, al, am, an, ao, c, I, J, u int32
	var v, ap, aq, ar, as, at, au, av, j, aw, K, k, l, ax, L, ay int32
	var N, w, az, aA, aB, aC, aD, aE, aF, d, aG, aH, aI, aJ, aK, aL int32
	var aM, n, aN, O, x, P, aO, aP, Q, aQ, aR, R, aS, aT, aU, y int32
	var aV, aW, aX, aY, aZ, S, a0, a1, a2, a3, a4, a5, a6, e, a7, o int32
	var z, p, q, a8, T, U, r, s, a9, V, ba, bb, W, bc, X, t int32
	var bd, Y, Z, be, bf, A, aa, bg, ab, ac, B, C, bh, bi, bj, bk int32
	var ad, f, bl, ae, D, E, F, G, H, bm, bn, bo, bp, bq, br, i int32
	var bs, bt, bu int32
	g = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	c = l0
	I = g
	J = g
	u = g
	v = g
h:
	ap = m.G1
	if ap == 2 {
		goto i
	}
	j = g
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	k = I
	l = J
l:
	ax = m.G1
	if l != 0 {
		goto m
	}
	L = 1
n:
	if L == 0 {
		f = k
		goto a
	}
	ay = m.G1
	N = 0
	if base.B2i32(ay == N)|base.B2i32(j == N) != 0 {
		goto o
	}
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	o = k
	z = l
	p = u
	q = v
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	r = o
	s = z
t:
	a9 = m.G1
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
	bd = m.G1
	if bd == 0 {
		goto y
	}
	ab = t
	ac = s
z:
	B = ab
	C = ac
A:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	bj = m.G1
	if bj == 0 {
		goto D
	}
	ad = B
E:
	f = ad
a:
	bl = m.G1
	ae = 3145728
	if base.B2i32(bl == 0)&base.B2i32(f&ae == ae) != 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 20
	aj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ak
	I = ao
	J = al
	u = an
	v = am
	goto h
c:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = H
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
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
	j = av
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	k = K
	l = base.B2i32(K&1074288640 == 0)
	goto l
m:
	L = ax
	goto n
o:
	w = 0
	az = m.G1
	if az == 2 {
		goto H
	}
	d = c
I:
	aG = m.G1
	if aG == 2 {
		goto J
	}
	n = w
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
	x = w
	P = w
M:
	aO = m.G1
	if aO == 0 {
		goto N
	}
O:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(n == Q) != 0 {
		goto P
	}
b:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(n == 1) != 0 {
		goto Q
	}
R:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
d:
	a5 = m.G1
	if a5 == 1 {
		D = k
		E = l
		F = u
		G = v
		H = 0
		goto c
	}
	goto p
H:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = aF
	goto I
e:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = y
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + S
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = d
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + S
	goto d
J:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	n = aM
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
	Fn2457(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		y = 0
		goto e
	}
	goto b
Q:
	m.StepsLeft = b - 1
	Fn5950(m, d)
	a = m.M
	b = m.StepsLeft
	R = 1
	aS = m.G1
	if aS == R {
		y = R
		goto e
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5951(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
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
	a7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = e
	z = 1
	p = base.B2i32(uint32(e&532676608) < 12582912)
	q = a7
	goto r
s:
	if p != 0 {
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
	V = a9
	goto v
w:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto T
	}
	X = r
U:
	t = X
	goto x
T:
	m.StepsLeft = b - 1
	bb = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	bc = m.G1
	if bc == W {
		D = r
		E = s
		F = p
		G = q
		H = W
		goto c
	}
	X = bb
	goto U
y:
	Y = 0
	if t < Y {
		A = Y
		goto f
	}
	Z = t & 16777215
	be = *(*int32)(unsafe.Add(a, _consts[40]))
	if be <= Z {
		A = 0
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Z<<4)+uint32(_consts[41])))
	A = bf
f:
	aa = A + 12
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aa
	ac = bg
	goto z
B:
	m.StepsLeft = b - 1
	Fn5875(m, c, q, 0, C)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		D = B
		E = C
		F = p
		G = q
		H = 2
		goto c
	}
	goto C
D:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = bk
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -3145729
	goto G
}
func Fn6048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, N, O, P, Q, R, f, S, T, U, V, W, g, e, c, C int32
	var D, X, Y, Z, aa, ab, ac, ad, h, ae, af, E, i, l, ag, ah int32
	var F, ai, aj, G, n, ak, j, al, d, o, am, H, I, J, w, x int32
	var an, ao, K, ap, y, aq, p, z, ar, as, at, L, au, q, A, av int32
	var B, aw, ax, ay, r, s, t, u, az, aA, aB, aC, aD, aE, k, aF int32
	var aG, aH int32
	v = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	g = l0
	e = l1
	c = l2
	C = v
	D = v
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	h = v
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	i = C
	l = D
i:
	ag = m.G1
	if ag|l != 0 {
		goto j
	}
	n = e >> 1
k:
	ak = m.G1
	if ak != 0 {
		goto l
	}
	j = base.B2i32(n != -1)
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	d = n
	o = c
o:
	am = m.G1
	if am == 0 {
		goto p
	}
	x = o
q:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	y = d
s:
	aq = m.G1
	if aq == 0 {
		goto t
	}
u:
	p = y
	z = x
v:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	L = p
x:
	au = m.G1
	if au == 0 {
		goto b
	}
	q = L
	A = z
y:
	av = m.G1
	if av != 0 {
		goto z
	}
	B = int32(uint32(q)>>31) + q
A:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
b:
	ay = m.G1
	if ay == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = S
	e = W
	c = T
	C = U
	D = V
	goto e
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = u
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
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
	h = ad
	goto g
h:
	af = m.G0
	E = af - 16
	m.G0 = E
	i = E
	l = base.B2i32(e&1 == 0)
	goto i
j:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(h == F) != 0 {
		goto D
	}
	G = e
E:
	n = G
	goto k
D:
	m.StepsLeft = b - 1
	ai = Fn4254(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		r = e
		s = c
		t = l
		u = 0
		goto a
	}
	G = ai
	goto E
l:
	j = l
	goto m
n:
	if j != 0 {
		q = n
		A = c
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	d = c
	o = base.B2i32(c == 0)
	goto o
p:
	if o != 0 {
		w = o
		goto c
	}
	H = d & 3
	if H != 0 {
		w = H
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = base.B2i32(I&31 == 5)
	if I&31 == 5 {
		p = d
		z = J
		goto v
	}
	w = J
c:
	x = w
	goto q
r:
	m.StepsLeft = b - 1
	ao = Fn4447(m, d, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	K = 1
	ap = m.G1
	if ap == K {
		r = d
		s = x
		t = j
		u = K
		goto a
	}
	y = ao
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	goto u
w:
	m.StepsLeft = b - 1
	as = Fn5987(m, g, p)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		r = p
		s = z
		t = j
		u = 2
		goto a
	}
	L = as
	goto x
z:
	B = q
	goto A
B:
	m.StepsLeft = b - 1
	Fn6006(m, g, B, 0, A)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		r = B
		s = A
		t = j
		u = 3
		goto a
	}
	goto b
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
}
func Fn6098(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ak, al, am, an, ao, d, ap, aq, ar, as, at, au, av, e, I int32
	var s, J, t, u, v, aw, ax, ay, az, aA, aB, aC, l, aD, K, aE int32
	var L, w, N, aF, aG, n, o, aH, aI, p, aJ, O, P, aK, aL, aM int32
	var aN, aO, Q, aP, aQ, q, R, aR, aS, aT, aU, aV, aW, aX, S, aY int32
	var aZ, x, a0, T, a1, a2, U, a3, a4, a5, a6, a7, a8, a9, V, ba int32
	var bb, bc, W, bd, X, Y, f, be, Z, bf, y, r, bg, h, aa, ab int32
	var i, ac, bh, bi, bj, ad, bk, ae, j, k, bl, af, bm, bn, ag, bo int32
	var ah, bp, z, bq, br, bs, bt, A, ai, bu, bv, aj, B, C, D, E int32
	var F, G, H, bw, bx, by, bz, bA, bB, g, bC, bD, bE int32
	_ = br
	c = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	e = l0
	I = c
	s = c
	J = c
	t = c
	u = c
	v = c
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	l = c
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	n = I
	o = J
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	p = n
l:
	aJ = m.G1
	O = 0
	if base.B2i32(aJ == O)|base.B2i32(l == O) != 0 {
		goto m
	}
	X = o
n:
	Y = p
	f = X
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	y = Y
	r = u
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	h = y
	aa = t
s:
	ab = s
	i = aa
	ac = v
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto u
	}
	j = ab
	k = ac
v:
	bl = m.G1
	af = 0
	if k&base.B2i32(bl == af) == af {
		goto w
	}
	z = j
x:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
b:
	bt = m.G1
	if bt == 0 {
		goto z
	}
c:
	bv = m.G1
	if bv == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = ap
	I = aq
	s = av
	J = ar
	t = as
	u = at
	v = au
	goto f
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = H
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 28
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
	l = aC
	goto h
i:
	K = 0
	aE = m.G0
	L = 16
	w = aE - L
	m.G0 = w
	N = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = N
	aF = *(*int32)(unsafe.Add(a, uint32(N+8)))
	m.StepsLeft = b - 1
	aG = Fn6941(m, aF)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + L
	n = base.B2i32(aG != K)
	o = K
	goto j
k:
	if n != 0 {
		Y = n
		f = o
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	p = aI
	goto l
m:
	P = 0
	aK = m.G1
	if aK == 2 {
		goto B
	}
	q = p
	R = P
C:
	aR = m.G1
	if aR == 2 {
		goto D
	}
	S = P
E:
	aY = m.G1
	if aY == 0 {
		goto F
	}
	x = R
G:
	a0 = m.G1
	T = 0
	if base.B2i32(a0 == T)|base.B2i32(S == T) != 0 {
		goto H
	}
	U = q
I:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G1
	if bd == 1 {
		B = p
		C = s
		D = o
		E = t
		F = u
		G = v
		H = 0
		goto a
	}
	X = W
	goto n
B:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	q = aP
	R = aQ
	goto C
K:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = x
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	W = 0
	goto d
D:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	S = aX
	goto E
F:
	aZ = *(*int32)(unsafe.Add(a, _consts[27]))
	x = aZ
	goto G
H:
	m.StepsLeft = b - 1
	a1 = Fn1414(m, x, q)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto K
	}
	U = a1
	goto I
J:
	W = U
	goto d
p:
	Z = e + 12
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	y = base.B2i32(bf <= 0)
	r = Z
	goto q
r:
	if y != 0 {
		goto c
	}
	h = e + 16
	aa = 0
	goto s
u:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bi&32 != 0 {
		goto L
	}
	ad = h
M:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ad+i))))
	ae = 1
	j = bk<<(uint(ae)%32) | ae
	k = base.B2i32(f == 0)
	goto v
L:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = bj
	goto M
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(l == 1) != 0 {
		goto N
	}
	ah = j
O:
	bp = m.G1
	if bp == 0 {
		goto b
	}
	z = ah
	goto x
N:
	m.StepsLeft = b - 1
	bn = Fn1428(m, f, j)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bo = m.G1
	if bo == ag {
		B = h
		C = j
		D = f
		E = i
		F = r
		G = k
		H = ag
		goto a
	}
	ah = bn
	goto O
y:
	m.StepsLeft = b - 1
	br = Fn7129(m, z)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		B = h
		C = z
		D = f
		E = i
		F = r
		G = k
		H = 2
		goto a
	}
	goto b
z:
	A = i + 1
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	bu = base.B2i32(A < ai)
	if A < ai {
		ab = bu
		i = A
		ac = k
		goto t
	}
	goto c
A:
	if f != 0 {
		goto P
	}
	aj = e
Q:
	m.StepsLeft = b
	return aj
P:
	aj = f
	goto Q
}
func Fn6125(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aE, aF, aG, aH, aI, l, aJ, aK, aL, aM, d, C, D, n, aN int32
	var aO, aP, aQ, aR, aS, aT, o, aU, aa, g, aV, aW, aX, aY, aZ, h int32
	var a0, a1, a2, a3, a4, c, ab, ac, E, F, a5, a6, a7, a8, a9, ba int32
	var bb, p, bc, ad, q, r, bd, ae, be, af, bf, bg, e, bh, s, G int32
	var t, u, bi, ag, ah, v, w, bj, ai, bk, bl, aj, bm, ak, H, bn int32
	var bo, al, bp, am, an, I, J, bq, br, bs, bt, ao, f, bu, ap, K int32
	var L, N, O, P, bv, bw, bx, by, bz, bA, i, bB, bC, bD, bE, bF int32
	var aq, bG, ar, as, Q, x, bH, bI, at, bJ, y, bK, au, R, bL, av int32
	var S, j, z, bM, bN, bO, aw, ax, A, ay, az, bP, bQ, bR, aA, T int32
	var bS, aB, aC, bT, bU, U, V, bV, bW, aD, W, X, Y, Z, bX, bY int32
	var bZ, b0, b1, b2, B, b3, b4, b5 int32
	k = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	d = l0
	C = k
	D = k
	n = k
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	o = k
j:
	aU = m.G1
	aa = 0
	if base.B2i32(aU == aa)|base.B2i32(o == aa) != 0 {
		goto k
	}
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	Q = C
	x = D
n:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
	y = n
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	S = Q
	j = x
	z = y
r:
	bM = m.G1
	bN = m.G1
	if bN != 0 {
		goto s
	}
	if z == 0 {
		goto t
	}
	aw = 127
	ax = int32(uint32(S)>>22) & aw
	A = ax
	ay = base.B2i32(ax != aw)
u:
	if ay != 0 {
		goto v
	}
	az = 1
w:
	if az != 0 {
		goto x
	}
	T = A
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
b:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = aJ
	C = aM
	D = aK
	n = aL
	goto h
c:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = Z
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Y
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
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
	o = aT
	goto j
k:
	g = 0
	aV = m.G1
	if aV == 2 {
		goto B
	}
	c = d
	ab = g
	ac = g
	E = g
	F = g
C:
	a5 = m.G1
	if a5 == 2 {
		goto D
	}
	p = g
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	q = ab
	r = ac
G:
	bd = m.G1
	if r != 0 {
		goto H
	}
	ae = 1
I:
	if ae == 0 {
		f = q
		goto a
	}
	be = m.G1
	af = 0
	if base.B2i32(be == af)|base.B2i32(p == af) != 0 {
		goto J
	}
K:
	bg = m.G1
	if bg == 0 {
		goto L
	}
	s = q
	G = r
	t = E
	u = F
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	v = s
	w = G
O:
	bj = m.G1
	if w != 0 {
		goto P
	}
	ai = 1
Q:
	if ai != 0 {
		goto R
	}
	H = v
S:
	bn = m.G1
	if bn == 0 {
		goto T
	}
	am = H
	an = w
U:
	I = am
	J = an
V:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(p == 2) != 0 {
		goto W
	}
X:
	bs = m.G1
	if bs == 0 {
		goto Y
	}
	ao = I
Z:
	f = ao
a:
	bu = m.G1
	ap = 3145728
	if base.B2i32(bu == 0)&base.B2i32(f&ap == ap) != 0 {
		goto aa
	}
e:
	bE = m.G1
	if bE == 1 {
		W = C
		X = D
		Y = n
		Z = 0
		goto c
	}
	goto l
B:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = a0
	ab = a4
	ac = a1
	E = a3
	F = a2
	goto C
d:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = P
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	goto e
D:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	p = bb
	goto E
F:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	q = ad
	r = base.B2i32(ad&1074288640 == 0)
	goto G
H:
	ae = bd
	goto I
J:
	m.StepsLeft = b - 1
	Fn5885(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		K = q
		L = r
		N = E
		O = F
		P = 0
		goto d
	}
	goto K
L:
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
	bh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	s = e
	G = 1
	t = base.B2i32(uint32(e&532676608) < 12582912)
	u = bh
	goto M
N:
	if t != 0 {
		I = s
		J = G
		goto V
	}
	ag = 127
	ah = int32(uint32(s)>>22) & ag
	v = ah
	w = base.B2i32(ah != ag)
	goto O
P:
	ai = bj
	goto Q
R:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(p == 1) != 0 {
		goto ab
	}
	ak = v
ac:
	H = ak
	goto S
ab:
	m.StepsLeft = b - 1
	bl = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bm = m.G1
	if bm == aj {
		K = v
		L = w
		N = t
		O = u
		P = aj
		goto d
	}
	ak = bl
	goto ac
T:
	m.StepsLeft = b - 1
	bo = Fn1926(m, H)
	a = m.M
	b = m.StepsLeft
	al = bo + 12
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	am = al
	an = bp
	goto U
W:
	m.StepsLeft = b - 1
	Fn5875(m, c, u, 0, J)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		K = I
		L = J
		N = t
		O = u
		P = 2
		goto d
	}
	goto X
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = bt
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -3145729
	goto e
m:
	aq = d + 12
	bG = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = 0
	as = base.B2i32(ar < bG)
	if as != ar {
		Q = as
		x = aq
		goto n
	}
	m.StepsLeft = b
	return 2
o:
	m.StepsLeft = b - 1
	bI = Fn6196(m, d)
	a = m.M
	b = m.StepsLeft
	at = 1
	bJ = m.G1
	if bJ == at {
		W = Q
		X = x
		Y = n
		Z = at
		goto c
	}
	y = bI
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	au = d + 16
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R&8192 != 0 {
		goto ad
	}
	av = au
ae:
	S = R
	j = av + y
	z = base.B2i32(12582911 < uint32(R&532676608))
	goto r
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bL
	goto ae
s:
	A = S
	ay = z
	goto u
t:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bO)
	goto b
v:
	az = bM
	goto w
x:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(o == 2) != 0 {
		goto af
	}
	aA = A
ag:
	T = aA
	goto y
af:
	m.StepsLeft = b - 1
	bQ = Fn1919(m, d)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		W = A
		X = j
		Y = z
		Z = 2
		goto c
	}
	aA = bQ
	goto ag
z:
	aB = 0
	if T < aB {
		U = aB
		goto f
	}
	aC = T & 16777215
	bT = *(*int32)(unsafe.Add(a, _consts[40]))
	if bT <= aC {
		U = 0
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aC<<4)+uint32(_consts[41])))
	U = bU
f:
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bV)
	if V < 2 {
		goto b
	}
	if V == 0 {
		goto b
	}
	base.MemoryFill(m, j, int32(0), V)
	goto b
A:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD&3145728 != 1048576 {
		goto ah
	}
ai:
	m.StepsLeft = b
	return d
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = aD & -3145729
	goto ai
}
func Fn6153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, c, h, p int32
	var R, S, T, aB, aC, aD, aE, aF, aG, aH, i, aI, aJ, U, aK, aL int32
	var j, e, E, aM, V, aN, W, q, aO, aP, aQ, aR, aS, r, aT, aU int32
	var aV, aW, k, X, Y, Z, aX, aY, aZ, a0, a1, a2, a3, F, a4, a5 int32
	var f, a6, G, H, I, a7, aa, ab, a8, a9, s, ba, J, bb, bc, ac int32
	var bd, ad, ae, be, bf, bg, bh, bi, bj, t, bk, bl, bm, af, bn, ag int32
	var bo, bp, ah, bq, u, br, bs, bt, v, l, n, bu, bv, bw, bx, by int32
	var bz, w, bA, bB, bC, bD, x, K, L, N, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, ai, aj, bM, bN, ak, bO, bP, bQ, bR, bS, bT, bU, y, bV int32
	var bW, bX, al, am, bY, z, bZ, b0, b1, O, b2, P, an, ao, b3, ap int32
	var b4, b5, A, B, C, D, b6, b7, b8, b9, ca, cb, g, cc, cd, ce int32
	var Q int64
	o = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	h = l1
	p = l2
	R = o
	S = o
	T = o
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	i = o
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	j = R
	e = S
	E = T
j:
	aM = m.G1
	if j != 0 {
		goto k
	}
	V = 1
l:
	if V != 0 {
		goto m
	}
	ah = j
n:
	bq = m.G1
	if bq == 0 {
		goto o
	}
	u = ah
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	v = c
	l = h
	n = u
r:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	z = v
t:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	O = z
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	P = O
	an = l
	ao = n
x:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = av
	h = aA
	p = aw
	R = ax
	S = ay
	T = az
	goto f
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = D
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 24
	m.StepsLeft = b
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	i = aH
	goto h
i:
	aJ = m.G0
	U = aJ - 16
	m.G0 = U
	aK = *(*int32)(unsafe.Add(a, _consts[71]))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	j = aL
	e = U
	E = aK
	goto j
k:
	V = aM
	goto l
m:
	aN = m.G1
	W = 0
	if base.B2i32(aN == W)|base.B2i32(i == W) != 0 {
		goto B
	}
	ag = j
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
E:
	ah = ag
	goto n
B:
	q = 0
	aO = m.G1
	if aO == 2 {
		goto F
	}
	k = 16887148
	X = q
	Y = q
	Z = q
G:
	aX = m.G1
	if aX == 2 {
		goto H
	}
	F = q
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
	G = X
	H = Y
	I = Z
K:
	a7 = m.G1
	aa = 0
	if base.B2i32(a7 == aa)|base.B2i32(F == aa) != 0 {
		goto L
	}
	s = k
M:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(F == 1) != 0 {
		goto N
	}
	ac = s
O:
	bd = m.G1
	if bd == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bn = m.G1
	if bn == 1 {
		A = c
		B = h
		C = j
		D = 0
		goto a
	}
	ag = af
	goto C
F:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = aT
	X = aW
	Y = aU
	Z = aV
	goto G
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ae
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	af = 0
	goto b
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	F = a3
	goto I
J:
	a5 = m.G0
	f = a5 - 32
	m.G0 = f
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Q
	m.StepsLeft = b - 1
	a6 = Fn8202(m, k)
	a = m.M
	b = m.StepsLeft
	G = f
	H = f + 8
	I = a6
	goto K
L:
	ab = 0
	m.StepsLeft = b - 1
	a8 = Fn5889(m, H, k, I, ab)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		ad = k
		ae = ab
		goto c
	}
	s = a8
	goto M
N:
	J = 1
	m.StepsLeft = b - 1
	bb = Fn4092(m, s, J)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == J {
		ad = s
		ae = J
		goto c
	}
	ac = bb
	goto O
P:
	m.G0 = G + 32
	af = ac
	goto b
D:
	bp = 1
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(bp)
	goto E
o:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	u = base.B2i32(2 <= uint32(c))
	goto p
q:
	if u != 0 {
		P = c
		an = h
		ao = u
		goto x
	}
	if c != 0 {
		goto Q
	}
R:
	bt = *(*int32)(unsafe.Add(a, _consts[73]))
	v = c + 1
	l = bt
	n = e + 8
	goto r
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bs
	goto R
s:
	bv = m.G1
	if bv == 2 {
		goto S
	}
	x = l
	K = E
	L = v
	N = n
T:
	bE = m.G1
	bF = m.G1
	if bF == 2 {
		goto U
	}
	ai = 0
V:
	if base.B2i32(bE == 0)|base.B2i32(ai == 0) != 0 {
		goto W
	}
	ak = x
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	bY = m.G1
	if bY == am {
		A = v
		B = l
		C = n
		D = am
		goto a
	}
	z = al
	goto t
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bA
	K = bB
	L = bC
	N = bD
	goto T
Z:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = N
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	al = 0
	goto d
U:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ai = bL
	goto V
W:
	aj = 1
	m.StepsLeft = b - 1
	bM = Fn7002(m, x, K, L, N, aj)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aj {
		goto Z
	}
	ak = bM
	goto X
Y:
	al = ak
	goto d
u:
	m.StepsLeft = b - 1
	b0 = Fn5952(m, p, z)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		A = z
		B = l
		C = n
		D = 2
		goto a
	}
	O = b0
	goto v
w:
	m.G0 = e + 16
	m.StepsLeft = b
	return O
y:
	ap = 1
	m.StepsLeft = b - 1
	Fn6954(m, P, 0, ap)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == ap {
		A = P
		B = an
		C = ao
		D = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, i int32
	var g, k, q, C, D, E, F, an, ao, ap, aq, ar, as, at, G, au int32
	var r, av, H, I, J, K, l, L, N, aw, ax, O, P, ay, s, az int32
	var Q, R, t, f, u, j, n, v, S, aA, w, T, U, aB, o, aC int32
	var d, x, aD, V, aE, aF, y, aG, z, A, W, aH, aI, X, B, Y int32
	var Z, p, aJ, aK, aL, aM, aN, aO, aP, aQ, e, aR, aS, aT int32
	h = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	i = l0
	g = l1
	k = l2
	q = l3
	C = h
	D = h
	E = h
	F = h
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	G = h
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	Q = i
	R = g
	t = k
	f = C
	u = D
	j = E
	n = F
i:
	v = Q
	S = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	if aA == 0 {
		goto k
	}
	d = v
	x = S
l:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(G == V) != 0 {
		goto m
	}
	y = x
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
a:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = af
	g = am
	k = ag
	q = ah
	C = ai
	D = aj
	E = ak
	F = al
	goto e
q:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 32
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
	G = at
	goto g
h:
	r = i + 16
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if av&32 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if J != 0 {
		l = I
		L = J
		goto b
	}
	K = I
s:
	m.StepsLeft = b
	return k - K
b:
	N = g + 16
	aw = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	O = 0
	P = base.B2i32(ax&32 == O)
	if P == O {
		goto t
	}
	s = N
u:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Q = k - l + 1
	R = P
	t = az
	f = l
	u = s
	j = L
	n = l + aw
	goto i
r:
	H = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if H == 0 {
		K = r
		goto s
	}
	l = r
	L = H
	goto b
t:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	s = ay
	goto u
k:
	w = v
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto w
	}
	T = w - 1
	U = T + f
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aB != t&255 {
		w = T
		goto v
	}
	o = U
x:
	aC = base.B2i32(o == 0)
	if o == 0 {
		goto a
	}
	d = o
	x = aC
	goto l
w:
	o = 0
	goto x
m:
	m.StepsLeft = b - 1
	aE = Fn5463(m, q, f, d, n)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto q
	}
	y = aE
	goto n
o:
	if d != y {
		goto y
	}
	if uint32(n) < uint32(d+j) {
		goto c
	}
	if j != 0 {
		goto z
	}
A:
	Z = 0
B:
	if Z != 0 {
		goto c
	}
	m.StepsLeft = b
	return d - f
y:
	p = y - f + 1
C:
	aJ = base.B2i32(0 < p)
	if 0 < p {
		v = p
		S = aJ
		goto j
	}
	goto a
c:
	p = d - f
	goto C
z:
	z = d
	A = u
	W = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	X = aH - aI
	if X != 0 {
		Z = X
		goto B
	}
	B = 1
	Y = W - B
	if Y != 0 {
		z = z + B
		A = A + B
		W = Y
		goto D
	}
	goto A
p:
	m.StepsLeft = b
	return -1
}
func Fn6181(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aJ, aK, aL, aM, aN, p, aO, aP, aQ, aR, aS, e, ak, al, am int32
	var an, aT, aU, aV, aW, aX, aY, aZ, h, a0, a1, q, I, i, S, T int32
	var a2, ao, a3, a4, ap, a5, a6, J, a7, U, a8, a9, ba, bb, bc, V int32
	var bd, be, bf, c, aq, ar, bg, bh, bi, bj, bk, bl, bm, j, bn, K int32
	var W, bo, r, as, bp, s, X, bq, at, br, bs, k, bt, au, bu, bv int32
	var av, bw, L, bx, by, bz, t, bA, bB, bC, Y, bD, bE, bF, aw, bG int32
	var ax, f, bH, u, v, w, bI, bJ, bK, bL, bM, bN, Z, bO, bP, bQ int32
	var ay, az, bR, aa, bS, N, bT, bU, O, bV, ab, bW, bX, bY, bZ, b0 int32
	var ac, b1, b2, b3, d, aA, aB, b4, b5, b6, b7, b8, b9, ca, l, cb int32
	var P, ad, cc, x, aC, cd, y, ae, ce, aD, cf, cg, n, ch, aE, ci int32
	var cj, aF, ck, Q, cl, cm, cn, z, co, cp, cq, af, cr, cs, ct, aG int32
	var cu, aH, g, cv, A, B, C, cw, cx, cy, cz, cA, cB, ag, cC, cD int32
	var cE, aI, cF, D, cG, cH, R, cI, cJ, cK, ah, ai, cL, cM, aj, cN int32
	var cO, cP, E, F, G, cQ, cR, cS, cT, cU, cV, H, cW, cX, cY int32
	o = 0
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	e = l0
	ak = o
	al = o
	am = o
	an = o
j:
	aT = m.G1
	if aT == 2 {
		goto k
	}
	h = o
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	I = ak
	i = al
	S = am
	T = an
n:
	a2 = m.G1
	ao = 0
	if base.B2i32(a2 == ao)|base.B2i32(h == ao) != 0 {
		goto o
	}
	ap = I
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	J = ap
r:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	aa = J
t:
	bS = m.G1
	if bS != 0 {
		goto u
	}
	N = base.B2i32(aa == 0)
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	O = N
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	D = O
z:
	cG = m.G1
	if cG == 0 {
		goto A
	}
	R = e
B:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	cK = m.G1
	if cK == 0 {
		goto E
	}
	ah = R
	ai = D
f:
	cL = m.G1
	if cL == 0 {
		goto F
	}
	aj = ah
G:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
I:
	cP = m.G1
	if cP == 0 {
		goto J
	}
	m.StepsLeft = b
	return
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = aO
	ak = aS
	al = aP
	am = aQ
	an = aR
	goto j
c:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = G
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = T
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	m.StepsLeft = b
	return
k:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	h = aZ
	goto l
m:
	a1 = m.G0
	q = a1 - 16
	m.G0 = q
	I = q + 12
	i = q
	S = q + 8
	T = q + 4
	goto n
o:
	m.StepsLeft = b - 1
	a3 = Fn5171(m, e, I, S, T)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		E = e
		F = I
		G = 0
		goto c
	}
	ap = a3
	goto p
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	J = a6
	goto r
s:
	U = 0
	a8 = m.G1
	if a8 == 2 {
		goto K
	}
	c = J
	aq = U
	ar = U
L:
	bg = m.G1
	if bg == 2 {
		goto M
	}
	j = U
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
	K = aq
	W = ar
P:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	s = K
	X = W
R:
	bq = m.G1
	at = 0
	if base.B2i32(bq == at)|base.B2i32(j == at) != 0 {
		goto S
	}
	k = X
T:
	bt = m.G1
	if k != 0 {
		goto U
	}
	au = 1
V:
	if au == 0 {
		f = s
		goto a
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(j == 1) != 0 {
		goto W
	}
	L = s
X:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(j == 2) != 0 {
		goto Y
	}
	t = L
Z:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 3) != 0 {
		goto aa
	}
	Y = k
ab:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 4) != 0 {
		goto ac
	}
	aw = c
ad:
	bG = m.G1
	if bG != 0 {
		goto ae
	}
	ax = base.B2i32(aw <= 0)
af:
	f = ax
a:
	bH = m.G1
	if bH == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = 1
	bR = m.G1
	if bR == az {
		E = e
		F = J
		G = az
		goto c
	}
	aa = ay
	goto t
K:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 12
	bc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	be = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c = bd
	aq = bf
	ar = be
	goto L
d:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = w
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = c
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = v
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	ay = 0
	goto g
M:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	j = bm
	goto N
O:
	K = 1
	W = base.B2i32(c == 2)
	goto P
Q:
	if W != 0 {
		f = K
		goto a
	}
	if c&1 != 0 {
		f = K
		goto a
	}
	r = 0
	if c == r {
		f = r
		goto a
	}
	if c&2 != 0 {
		f = r
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = base.B2i32(as&31 != 10)
	if as&31 != 10 {
		f = r
		goto a
	}
	s = r
	X = bp
	goto R
S:
	m.StepsLeft = b - 1
	br = Fn4233(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		u = s
		v = X
		w = 0
		goto d
	}
	k = br
	goto T
U:
	au = bt
	goto V
W:
	m.StepsLeft = b - 1
	bv = Fn1640(m, -1)
	a = m.M
	b = m.StepsLeft
	av = 1
	bw = m.G1
	if bw == av {
		u = s
		v = k
		w = av
		goto d
	}
	L = bv
	goto X
Y:
	m.StepsLeft = b - 1
	by = Fn4307(m, c, L)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		u = L
		v = k
		w = 2
		goto d
	}
	t = by
	goto Z
aa:
	m.StepsLeft = b - 1
	bB = Fn1640(m, -1)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		u = t
		v = k
		w = 3
		goto d
	}
	Y = bB
	goto ab
ac:
	m.StepsLeft = b - 1
	bE = Fn1615(m, t, c, Y)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		u = t
		v = Y
		w = 4
		goto d
	}
	aw = bE
	goto ad
ae:
	ax = t
	goto af
ag:
	ay = f
	goto g
u:
	N = aa
	goto v
w:
	if N != 0 {
		ah = e
		ai = N
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = bU
	goto x
y:
	ab = 0
	bW = m.G1
	if bW == 2 {
		goto ah
	}
	d = O
	aA = ab
	aB = ab
ai:
	b4 = m.G1
	if b4 == 2 {
		goto aj
	}
	l = ab
ak:
	cb = m.G1
	if cb == 0 {
		goto al
	}
	P = aA
	ad = aB
am:
	cc = m.G1
	if cc == 0 {
		goto an
	}
	y = P
	ae = ad
ao:
	ce = m.G1
	aD = 0
	if base.B2i32(ce == aD)|base.B2i32(l == aD) != 0 {
		goto ap
	}
	n = ae
aq:
	ch = m.G1
	if n != 0 {
		goto ar
	}
	aE = 1
as:
	if aE == 0 {
		g = y
		goto b
	}
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(l == 1) != 0 {
		goto at
	}
	Q = y
au:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(l == 2) != 0 {
		goto av
	}
	z = Q
aw:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(l == 3) != 0 {
		goto ax
	}
	af = n
ay:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(l == 4) != 0 {
		goto az
	}
	aG = d
aA:
	cu = m.G1
	if cu != 0 {
		goto aB
	}
	aH = base.B2i32(aG <= 0)
aC:
	g = aH
b:
	cv = m.G1
	if cv == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cF = m.G1
	if cF == 1 {
		E = e
		F = O
		G = 2
		goto c
	}
	D = aI
	goto z
ah:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	d = b1
	aA = b3
	aB = b2
	goto ai
e:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = C
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = B
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	aI = 0
	goto h
aj:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	l = ca
	goto ak
al:
	P = 1
	ad = base.B2i32(d == 2)
	goto am
an:
	if ad != 0 {
		g = P
		goto b
	}
	if d&1 != 0 {
		g = P
		goto b
	}
	x = 0
	if d == x {
		g = x
		goto b
	}
	if d&2 != 0 {
		g = x
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = base.B2i32(aC&31 != 10)
	if aC&31 != 10 {
		g = x
		goto b
	}
	y = x
	ae = cd
	goto ao
ap:
	m.StepsLeft = b - 1
	cf = Fn4233(m, d)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		A = y
		B = ae
		C = 0
		goto e
	}
	n = cf
	goto aq
ar:
	aE = ch
	goto as
at:
	m.StepsLeft = b - 1
	cj = Fn1640(m, -1)
	a = m.M
	b = m.StepsLeft
	aF = 1
	ck = m.G1
	if ck == aF {
		A = y
		B = n
		C = aF
		goto e
	}
	Q = cj
	goto au
av:
	m.StepsLeft = b - 1
	cm = Fn4307(m, d, Q)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		A = Q
		B = n
		C = 2
		goto e
	}
	z = cm
	goto aw
ax:
	m.StepsLeft = b - 1
	cp = Fn1640(m, -1)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		A = z
		B = n
		C = 3
		goto e
	}
	af = cp
	goto ay
az:
	m.StepsLeft = b - 1
	cs = Fn1615(m, z, d, af)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		A = z
		B = af
		C = 4
		goto e
	}
	aG = cs
	goto aA
aB:
	aH = z
	goto aC
aD:
	aI = g
	goto h
A:
	if D == 0 {
		ah = e
		ai = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	cH = *(*int32)(unsafe.Add(a, _consts[74]))
	R = cH
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, R, 16845255, i)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		E = R
		F = D
		G = 3
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cM = *(*int32)(unsafe.Add(a, _consts[74]))
	aj = cM
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16845178, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		E = aj
		F = ai
		G = 4
		goto c
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, P, Q, R, S, T, k, U, V, W, X, l, w, f, I, Y int32
	var Z, aa, ab, ac, ad, ae, g, af, ag, h, d, ah, J, ai, aj, ak int32
	var al, am, n, an, ao, ap, aq, c, o, i, x, ar, as, at, au, av int32
	var aw, ax, K, ay, az, y, aA, L, z, aB, N, aC, aD, A, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, p, aM, aN, aO, O, aP, B, aQ, q, aR int32
	var C, aS, aT, j, aU, r, aV, D, E, aW, aX, aY, e, aZ, a0, a1 int32
	var a2, a3, F, a4, s, t, u, a5, a6, a7, a8, a9, ba, v, bb, bc int32
	var bd int32
	var G int64
	H = 0
	P = m.G1
	if P == 2 {
		goto f
	}
	l = l0
	w = l1
	f = l2
	I = H
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	g = H
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	d = I
k:
	ah = m.G1
	J = 0
	if base.B2i32(ah == J)|base.B2i32(g == J) != 0 {
		goto l
	}
	B = l
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	q = B
o:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	j = f
q:
	aU = m.G1
	if aU != 0 {
		goto r
	}
	r = base.B2i32(j&1 == 0)
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	E = j
u:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	aY = m.G1
	if aY == 0 {
		goto x
	}
	e = E
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	a3 = m.G1
	if a3 == 0 {
		goto D
	}
	F = e
b:
	a4 = m.G1
	if a4 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = U
	w = X
	f = V
	I = W
	goto g
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = u
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(v))) = s
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	m.StepsLeft = b
	return 0
h:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = ae
	goto i
j:
	ag = m.G0
	h = ag - 32
	m.G0 = h
	G = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(h))) = G
	d = h
	goto k
l:
	ai = m.G1
	if ai == 2 {
		goto F
	}
	c = d
	o = l
	i = w
	x = f
G:
	ar = m.G1
	if ar == 2 {
		goto H
	}
	K = 0
I:
	ay = m.G1
	if ay == 0 {
		goto J
	}
	y = x
K:
	aA = m.G1
	if aA == 0 {
		goto L
	}
	z = o
M:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(K == N) != 0 {
		goto N
	}
O:
	aD = m.G1
	if aD == 0 {
		goto P
	}
	A = z
c:
	aE = m.G1
	if aE == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = m.G1
	if aP == 1 {
		s = l
		t = f
		u = 0
		goto a
	}
	B = O
	goto m
F:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = an
	o = ao
	i = ap
	x = aq
	goto G
R:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = y
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
	O = 0
	goto d
H:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	K = ax
	goto I
J:
	m.StepsLeft = b - 1
	az = Fn1915(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c))) = -1073733627
	y = az
	goto K
L:
	if o != 0 {
		A = o
		goto c
	}
	L = 16976656
	if i == 0 {
		A = L
		goto c
	}
	z = L
	goto M
N:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto R
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = y<<22 | -1073733627
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
	*(*int32)(unsafe.Add(a, uint32(c+16))) = A
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aF
	O = c
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	q = d + 24 | 1
	goto o
p:
	C = 1
	m.StepsLeft = b - 1
	aS = Fn5867(m, 18620560, q, C)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == C {
		s = q
		t = f
		u = C
		goto a
	}
	j = aS
	goto q
r:
	r = q
	goto s
t:
	if r != 0 {
		e = j
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(j&-2)))
	if D&255 == 14 {
		F = D
		goto b
	}
	E = D
	goto u
v:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		s = r
		t = E
		u = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if e == 0 {
		goto e
	}
	if e&2 != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a0&31 == 20 {
		F = e
		goto b
	}
e:
	goto A
B:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		s = r
		t = e
		u = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = d + 32
	m.StepsLeft = b
	return F
}
func Fn6418(m *base.Module, l0 int32, l1 int32) int32 {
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
	ah = *(*int32)(unsafe.Add(a, _consts[57]))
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
	if p == 18008320 {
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
	Fn2371(m, j, 18008320)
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
	Fn6397(m, q, 2147483647)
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
	Fn2372(m, c, 16820626)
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
func Fn6426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, L, N, O, P, Q, g, R, S, T, U, V, d, c, h, D int32
	var i, W, X, Y, Z, aa, ab, ac, o, ad, ae, t, u, e, af, ag int32
	var E, F, G, j, k, ah, v, H, ai, I, aj, ak, al, J, am, w int32
	var p, x, an, K, ao, ap, q, l, r, s, aq, ar, as, y, z, A int32
	var B, C, at, au, av, aw, ax, ay, n, az, aA, aB int32
	var aC int64
	f = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	d = l0
	c = l1
	h = f
	D = f
	i = f
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	o = f
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	u = f
	e = D
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	G = u
	j = h
	k = i
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	I = 0
	if base.B2i32(ai == I)|base.B2i32(o == I) != 0 {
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
	p = d
	x = c
r:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	q = p
	l = x
	r = j
	s = k
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	as = m.G1
	if as == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = R
	c = S
	h = V
	D = T
	i = U
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = C
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = A
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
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
	o = ac
	goto f
g:
	ae = m.G0
	t = ae - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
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
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	j = F
	k = E
	goto j
k:
	v = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 18008384 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if H != 0 {
		v = H
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, j, 18008384)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		y = d
		z = c
		A = j
		B = k
		C = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = c + 20
	if k&1 == 0 {
		goto z
	}
	w = J
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(d+32)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	p = e + 8
	x = w
	goto r
z:
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	w = am
	goto A
s:
	m.StepsLeft = b - 1
	Fn6423(m, p)
	a = m.M
	b = m.StepsLeft
	K = 1
	ao = m.G1
	if ao == K {
		y = p
		z = x
		A = j
		B = k
		C = K
		goto b
	}
	goto t
u:
	m.G0 = e + 32
	m.StepsLeft = b
	return 2
v:
	m.StepsLeft = b - 1
	Fn2372(m, l, 16811070)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		y = q
		z = l
		A = r
		B = s
		C = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, L, N, O, P, Q, g, R, S, T, U, V, d, c, h, D int32
	var i, W, X, Y, Z, aa, ab, ac, o, ad, ae, t, u, e, af, ag int32
	var E, F, G, j, k, ah, v, H, ai, I, aj, ak, al, J, am, w int32
	var p, x, an, K, ao, ap, q, l, r, s, aq, ar, as, y, z, A int32
	var B, C, at, au, av, aw, ax, ay, n, az, aA, aB int32
	var aC int64
	f = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	d = l0
	c = l1
	h = f
	D = f
	i = f
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	o = f
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	u = f
	e = D
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	G = u
	j = h
	k = i
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	I = 0
	if base.B2i32(ai == I)|base.B2i32(o == I) != 0 {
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
	p = d
	x = c
r:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	q = p
	l = x
	r = j
	s = k
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	as = m.G1
	if as == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = R
	c = S
	h = V
	D = T
	i = U
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = C
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = A
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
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
	o = ac
	goto f
g:
	ae = m.G0
	t = ae - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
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
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	j = F
	k = E
	goto j
k:
	v = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 18008384 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if H != 0 {
		v = H
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, j, 18008384)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		y = d
		z = c
		A = j
		B = k
		C = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = c + 20
	if k&1 == 0 {
		goto z
	}
	w = J
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(d+32)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	p = e + 8
	x = w
	goto r
z:
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	w = am
	goto A
s:
	m.StepsLeft = b - 1
	Fn6428(m, p)
	a = m.M
	b = m.StepsLeft
	K = 1
	ao = m.G1
	if ao == K {
		y = p
		z = x
		A = j
		B = k
		C = K
		goto b
	}
	goto t
u:
	m.G0 = e + 32
	m.StepsLeft = b
	return 2
v:
	m.StepsLeft = b - 1
	Fn2372(m, l, 16811070)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		y = q
		z = l
		A = r
		B = s
		C = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6462(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ak, al, am, an, ao, i, ap, aq, ar, as, c, j, z, L, at int32
	var au, av, aw, ax, ay, az, g, aA, aB, aC, N, O, aD, P, k, l int32
	var Q, R, aE, S, aF, aG, e, aH, aI, T, U, n, aJ, aK, aL, aM int32
	var aN, aO, A, aP, aQ, aR, f, o, p, aS, aT, aU, aV, aW, aX, aY int32
	var V, aZ, W, a0, a1, X, q, B, a2, a3, Y, a4, a5, C, r, a6 int32
	var Z, h, aa, a7, D, E, d, a8, a9, ab, F, ba, G, H, bb, ac int32
	var bc, bd, be, bf, bg, bh, bi, bj, I, bk, bl, bm, ad, bn, bo, bp int32
	var s, bq, br, bs, ae, bt, af, bu, bv, bw, ag, bx, ah, ai, by, J int32
	var K, aj, bz, bA, bB, t, u, v, w, bC, bD, bE, bF, bG, bH, x int32
	var bI, bJ, bK int32
	_ = bc
	y = 0
	ak = m.G1
	if ak == 2 {
		goto h
	}
	c = l0
	j = l1
	z = y
	L = y
i:
	at = m.G1
	if at == 2 {
		goto j
	}
	g = y
k:
	aA = m.G1
	aB = m.G1
	if aB != 0 {
		goto l
	}
	aC = m.G0
	N = aC - 16
	m.G0 = N
	O = c + 160
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = 3
	k = O
	l = N
	Q = base.B2i32(aD&P == P)
m:
	if Q != 0 {
		goto n
	}
	R = 1
o:
	if R == 0 {
		goto a
	}
	aE = m.G1
	S = 0
	if base.B2i32(aE == S)|base.B2i32(g == S) != 0 {
		goto p
	}
	e = j
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	n = k
s:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	s = n
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	ae = e
y:
	bt = m.G1
	if bt == 0 {
		goto z
	}
	J = c
	K = ae
	aj = s
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
a:
	bB = m.G1
	if bB == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
h:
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
	j = as
	z = aq
	L = ar
	goto i
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = w
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	m.StepsLeft = b
	return
j:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	g = az
	goto k
l:
	k = z
	l = L
	Q = z
	goto m
n:
	R = aA
	goto o
p:
	m.StepsLeft = b - 1
	aF = Fn2490(m, 2, j)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		t = c
		u = j
		v = k
		w = 0
		goto b
	}
	e = aF
	goto q
r:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	T = 3
	if aI&T == T {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	n = U
	goto s
t:
	aK = m.G1
	if aK == 2 {
		goto E
	}
	f = n
	o = e
	p = 10
F:
	aS = m.G1
	if aS == 2 {
		goto G
	}
	V = 0
H:
	aZ = m.G1
	if aZ == 0 {
		goto I
	}
	E = f
	d = p
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	G = E
	H = d
L:
	bb = m.G1
	ac = 0
	if base.B2i32(bb == ac)|base.B2i32(V == ac) != 0 {
		goto M
	}
c:
	ad = 1
	bn = m.G1
	if bn == ad {
		t = c
		u = e
		v = n
		w = ad
		goto b
	}
	goto u
E:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	f = aP
	o = aQ
	p = aR
	goto F
N:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	goto c
G:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	V = aY
	goto H
I:
	if p == 10 {
		goto O
	}
	D = p
P:
	E = base.B2i32(o == D)
	d = D
	goto J
O:
	W = *(*int32)(unsafe.Add(a, uint32(f+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	X = a0 + a1<<2
	if uint32(W) < uint32(X) {
		goto Q
	}
R:
	h = 0
d:
	if h != 0 {
		goto S
	}
	aa = f + 76
T:
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	D = a7
	goto P
Q:
	q = W
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(q+16)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a2&128 != 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	Y = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+Y)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+84))))
	switch a5&31 - Y {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
e:
	Z = q + 28
	if uint32(Z) < uint32(X) {
		q = Z
		goto U
	}
	goto R
W:
	C = B - 12
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	if r == 0 {
		goto f
	}
	if r&3 != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a6&31 == 26 {
		goto e
	}
	h = C
	goto d
V:
	h = B - 12
	goto d
f:
	if r&1 == 0 {
		h = C
		goto d
	}
	goto e
S:
	aa = h
	goto T
K:
	if E != 0 {
		goto c
	}
	if d == 0 {
		F = d
		goto g
	}
	if d&3 != 0 {
		F = d
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a9&31 == 26 {
		goto X
	}
	ab = d
Y:
	F = ab
g:
	ba = *(*int32)(unsafe.Add(a, _consts[75]))
	G = ba
	H = F
	goto L
X:
	ab = 2
	goto Y
M:
	m.StepsLeft = b - 1
	bc = Fn6853(m, o, G, H)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto N
	}
	goto c
v:
	bp = *(*int32)(unsafe.Add(a, uint32(c+180)))
	s = bp
	goto w
x:
	m.StepsLeft = b - 1
	br = Fn1428(m, s, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		t = c
		u = e
		v = s
		w = 2
		goto b
	}
	ae = br
	goto y
z:
	af = c + 160
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bv = bu & 127
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ag = bw + 16
	bx = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bx | 2
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c+192)))
	if ai == 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+196)))
	J = by
	K = ai
	aj = ah
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		t = J
		u = K
		v = aj
		w = 3
		goto b
	}
	goto a
C:
	m.G0 = l + 16
	goto D
}
func Fn6474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, bz, bA, bB, bC, bD, o, bE, bF, bG, bH, bI, d, g, e, aD int32
	var j, bJ, bK, bL, bM, bN, bO, bP, p, bQ, q, bR, bS, Z, aa, bT int32
	var aE, z, bU, bV, bW, bX, bY, A, bZ, b0, b1, b2, f, k, r, aF int32
	var b3, b4, b5, b6, b7, b8, b9, ab, ca, l, cb, cc, aG, aH, aI, B int32
	var C, cd, ac, aJ, ce, aK, cf, cg, ch, aL, ci, aM, D, E, cj, ck int32
	var ad, cl, aN, cm, cn, aO, aP, aQ, aR, co, cp, cq, cr, cs, ct, F int32
	var cu, cv, cw, aS, cx, n, cy, aT, cz, c, s, cA, ae, G, aU, aV int32
	var af, aW, aX, ag, ah, ai, aY, aZ, a0, aj, ak, al, a1, a2, a3, cB int32
	var a4, cC, a5, cD, cE, a6, cF, H, cG, cH, cI, cJ, cK, am, cL, cM int32
	var cN, h, an, ao, cO, cP, cQ, cR, cS, cT, cU, ap, cV, a7, cW, cX int32
	var i, cY, aq, cZ, ar, a8, a9, ba, bb, bc, bd, be, bf, I, bg, c0 int32
	var as, c1, c2, bh, c3, c4, bi, bj, bk, bl, c5, c6, c7, c8, c9, da int32
	var at, db, dc, dd, bm, bn, de, au, df, dg, J, dh, di, dj, dk, dl int32
	var dm, av, dn, do, dp, aw, t, ax, dq, dr, ds, dt, du, dv, dw, bo int32
	var dx, bp, ay, dy, bq, dz, dA, dB, dC, dD, dE, dF, dG, az, dH, dI int32
	var dJ, br, dK, bs, bt, dL, u, K, L, dM, bu, dN, dO, dP, dQ, dR int32
	var aA, dS, dT, dU, aB, v, N, dV, dW, dX, dY, dZ, d0, d1, w, d2 int32
	var d3, bv, d4, bw, d5, d6, O, d7, d8, P, d9, ea, bx, eb, x, ec int32
	var ed, Q, ee, ef, eg, eh, ei, ej, R, S, T, ek, el, em, en, eo int32
	var ep, aC, eq, er, es, et, eu, U, V, W, X, ev, ew, ex, ey, ez int32
	var eA, y, eB, eC, eD int32
	var by int64
	_ = ef
	Y = 0
	bz = m.G1
	if bz == 2 {
		goto l
	}
	d = l0
	g = l1
	e = l2
	aD = Y
	j = Y
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	p = Y
o:
	bQ = m.G1
	if bQ != 0 {
		goto p
	}
	q = base.B2i32(d == 0)
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	aa = q
s:
	bT = m.G1
	aE = 0
	if base.B2i32(bT == aE)|base.B2i32(p == aE) != 0 {
		goto t
	}
	n = aa
u:
	cy = m.G1
	if cy == 0 {
		goto v
	}
	c = d
	s = j
w:
	cA = m.G1
	if cA|s == 0 {
		goto x
	}
	cE = m.G1
	if c != 0 {
		goto y
	}
	a6 = 1
z:
	if a6 != 0 {
		goto A
	}
	J = c
B:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
	bs = J
D:
	bt = bs
E:
	dL = m.G1
	if dL == 0 {
		goto F
	}
	u = bt
	K = n
	L = s
c:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(p == 3) != 0 {
		goto G
	}
H:
	eu = m.G1
	if eu == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = bE
	g = bI
	e = bF
	aD = bG
	j = bH
	goto m
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = X
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = W
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	m.StepsLeft = b
	return 0
n:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	p = bP
	goto o
p:
	q = aD
	goto q
r:
	if q != 0 {
		u = d
		K = q
		L = j
		goto c
	}
	if d&3 != 0 {
		u = d
		K = q
		L = j
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Z = bS & 8
	if Z != 0 {
		u = d
		K = Z
		L = j
		goto c
	}
	aa = Z
	goto s
t:
	z = 0
	bU = m.G1
	if bU == 2 {
		goto J
	}
	f = d
	k = 18012304
	r = z
	aF = z
K:
	b3 = m.G1
	if b3 == 2 {
		goto L
	}
	ab = z
M:
	ca = m.G1
	if ca != 0 {
		goto N
	}
	l = base.B2i32(f == 0)
O:
	cb = m.G1
	if cb == 0 {
		goto P
	}
	aI = z
	B = r
	C = l
Q:
	cd = m.G1
	if cd == 0 {
		goto R
	}
S:
	ce = m.G1
	aK = 0
	if base.B2i32(ce == aK)|base.B2i32(ab == aK) != 0 {
		goto T
	}
U:
	cg = m.G1
	if cg == 0 {
		goto V
	}
W:
	ch = m.G1
	if ch == 0 {
		goto X
	}
	D = B
	E = C
d:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
	ad = k
Z:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(ab == 1) != 0 {
		goto aa
	}
ab:
	cn = m.G1
	if cn == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = m.G1
	if cx == 1 {
		U = d
		V = aa
		W = j
		X = 0
		goto a
	}
	n = aS
	goto u
J:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	f = bZ
	k = b0
	r = b2
	aF = b1
	goto K
f:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aR
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aP
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aS = 0
	goto e
L:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ab = b9
	goto M
N:
	l = aF
	goto O
P:
	if l != 0 {
		D = r
		E = l
		goto d
	}
	if f&3 != 0 {
		D = r
		E = l
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if cc&31 != 12 {
		D = r
		E = l
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aH = aG & -2
	aI = aH
	B = aG
	C = aH
	goto Q
R:
	ac = aI
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == ac {
		goto W
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aJ != 0 {
		ac = aJ
		goto ad
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn2371(m, C, k)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aO = k
		aP = B
		aQ = C
		aR = 0
		goto f
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aL = f + 20
	if B&1 != 0 {
		goto ae
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = ci
af:
	aS = aM
	goto e
ae:
	aM = aL
	goto af
Y:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = ck
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2372(m, f, ad)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cm = m.G1
	if cm == aN {
		aO = ad
		aP = D
		aQ = E
		aR = aN
		goto f
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aT = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if g != 3249 {
		cz = *(*int32)(unsafe.Add(a, uint32(aT+48)))
		c = cz
		s = base.B2i32(e != 2)
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aT+52))) = e
	m.StepsLeft = b
	return e
x:
	if c == 0 {
		bt = c
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 0 {
		goto g
	}
	if 174 < uint32(g) {
		goto ag
	}
	G = g
ah:
	aU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aV = 2
	af = aU + ae<<(uint(aV)%32)
	aW = 1
	aX = ae - aW
	ag = G & aX
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<(uint(aV)%32))))
	if G != int32(uint32(ah)>>(uint(aW)%32)) {
		goto ai
	}
	al = ag
	a1 = ah
aj:
	a2 = af + al<<2
	if a1&1 == 0 {
		goto ak
	}
al:
	a4 = c + 4
	cC = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cC - a5
	*(*int32)(unsafe.Add(a, uint32(aU+al<<2))) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cD & a5
g:
	m.StepsLeft = b
	return e
ag:
	G = int32(uint32(g) >> 4)
	goto ah
ai:
	ai = 1
	aY = ag
	aZ = ah
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ&1 == 0 {
		goto g
	}
	a0 = 1
	aj = (ai + aY) & aX
	ak = *(*int32)(unsafe.Add(a, uint32(af+aj<<2)))
	if G != int32(uint32(ak)>>(uint(a0)%32)) {
		ai = ai + a0
		aY = aj
		aZ = ak
		goto am
	}
	al = aj
	a1 = ak
	goto aj
ak:
	a3 = c + 8
	cB = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cB - 1
	goto al
y:
	a6 = cE
	goto z
A:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(p == 1) != 0 {
		goto an
	}
	au = c
ao:
	df = m.G1
	if df == 0 {
		goto ap
	}
aq:
	J = au
	goto B
an:
	H = 0
	cG = m.G1
	if cG == 2 {
		goto ar
	}
	h = H
	an = H
	ao = H
as:
	cO = m.G1
	if cO == 2 {
		goto at
	}
	ap = H
au:
	cV = m.G1
	a7 = 0
	if base.B2i32(cV == a7)|base.B2i32(ap == a7) != 0 {
		goto av
	}
	i = ao
aw:
	cY = m.G1
	if cY == 0 {
		goto ax
	}
	aq = an
ay:
	cZ = m.G1
	if cZ == 0 {
		goto az
	}
	I = h
	bg = aq
aA:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ap == 1) != 0 {
		goto aB
	}
	bh = I
aC:
	c3 = m.G1
	if c3 == 0 {
		goto aD
	}
h:
	c4 = m.G1
	if c4 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bn = 1
	de = m.G1
	if de == bn {
		U = c
		V = n
		W = s
		X = bn
		goto a
	}
	au = bm
	goto ao
ar:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(am)))
	cM = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(am)+8))
	h = cL
	an = cM
	ao = cN
	goto as
j:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bl
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bi
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bk
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	bm = 0
	goto i
at:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ap = cU
	goto au
av:
	m.StepsLeft = b - 1
	cW = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		bi = h
		bj = an
		bk = ao
		bl = 0
		goto j
	}
	i = cW
	goto aw
ax:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(i))) = by
	aq = base.B2i32(h <= 0)
	goto ay
az:
	if aq != 0 {
		goto h
	}
	ar = 2
	a8 = 3
	a9 = int32(uint32(h) >> (uint(a8) % 32))
	ba = a9 | int32(uint32(int32(uint32(h)>>(uint(ar)%32))|h|a9)>>(uint(ar)%32))
	bb = 4
	bc = ba | int32(uint32(ba)>>(uint(bb)%32))
	bd = bc | int32(uint32(bc)>>8)
	be = int32(uint32(bd) >> 16)
	bf = (bd|be)<<(uint(ar)%32) + bb
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	I = bf << (uint(a8) % 32)
	bg = be
	goto aA
aB:
	as = 1
	m.StepsLeft = b - 1
	c1 = Fn2827(m, as, I)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == as {
		bi = I
		bj = bg
		bk = i
		bl = as
		goto j
	}
	bh = c1
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bh
	goto h
aE:
	bm = i
	goto i
ap:
	dg = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*int32)(unsafe.Add(a, uint32(dg+48))) = au
	goto aq
C:
	di = m.G1
	if di == 2 {
		goto aF
	}
	aw = J
	t = g
	ax = e
aG:
	dq = m.G1
	if dq == 2 {
		goto aH
	}
	bo = 0
aI:
	dx = m.G1
	if dx == 0 {
		goto aJ
	}
	ay = t
aK:
	dy = m.G1
	bq = 0
	if base.B2i32(dy == bq)|base.B2i32(bo == bq) != 0 {
		goto aL
	}
aM:
	dA = m.G1
	if dA == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dK = m.G1
	if dK == 1 {
		U = J
		V = n
		W = s
		X = 2
		goto a
	}
	bs = br
	goto D
aF:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(av)))
	do = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aw = dn
	t = do
	ax = dp
	goto aG
aO:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ax
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	br = 0
	goto k
aH:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bo = dw
	goto aI
aJ:
	if 174 < uint32(t) {
		goto aP
	}
	bp = t
aQ:
	ay = bp
	goto aK
aP:
	bp = int32(uint32(t) >> 4)
	goto aQ
aL:
	m.StepsLeft = b - 1
	Fn6329(m, aw, ay, ax)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aO
	}
	goto aM
aN:
	br = 1
	goto k
F:
	m.StepsLeft = b
	return e
G:
	bu = 0
	dN = m.G1
	if dN == 2 {
		goto aR
	}
	aB = u
	v = bu
	N = 16802190
aS:
	dV = m.G1
	if dV == 2 {
		goto aT
	}
	w = bu
aU:
	d2 = m.G1
	if d2 == 0 {
		goto aV
	}
aW:
	d4 = m.G1
	bw = 0
	if base.B2i32(d4 == bw)|base.B2i32(w == bw) != 0 {
		goto aX
	}
	O = v
aY:
	d7 = m.G1
	if d7 == 0 {
		goto aZ
	}
	P = N
a0:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(w == 1) != 0 {
		goto a1
	}
	x = O
a2:
	ec = m.G1
	if ec == 0 {
		goto a3
	}
	Q = P
a4:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(w == 2) != 0 {
		goto a5
	}
a6:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(w == 3) != 0 {
		goto a7
	}
a8:
	ej = m.G1
	if ej == 0 {
		goto a9
	}
ba:
	et = m.G1
	if et == 1 {
		U = u
		V = K
		W = L
		X = 3
		goto a
	}
	goto H
aR:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aA)))
	dT = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = dS
	v = dU
	N = dT
	goto aS
b:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = T
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = R
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	goto ba
aT:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	w = d1
	goto aU
aV:
	d3 = m.G0
	bv = d3 - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = v
	goto aW
aX:
	m.StepsLeft = b - 1
	d5 = Fn5802(m, N, v)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		R = v
		S = N
		T = 0
		goto b
	}
	O = d5
	goto aY
aZ:
	d8 = *(*int32)(unsafe.Add(a, _consts[76]))
	P = d8
	goto a0
a1:
	m.StepsLeft = b - 1
	ea = Fn2349(m, P, O)
	a = m.M
	b = m.StepsLeft
	bx = 1
	eb = m.G1
	if eb == bx {
		R = O
		S = P
		T = bx
		goto b
	}
	x = ea
	goto a2
a3:
	ed = *(*int32)(unsafe.Add(a, _consts[51]))
	Q = ed
	goto a4
a5:
	m.StepsLeft = b - 1
	ef = Fn6853(m, x, Q, aB)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		R = x
		S = Q
		T = 2
		goto b
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn2474(m, x)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		R = x
		S = Q
		T = 3
		goto b
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6567(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, V, W, X, Y, Z, f, aa, ab, ac, ad, ae, c, g, h, E int32
	var F, af, ag, ah, ai, aj, ak, al, r, am, an, G, d, i, ao, ap int32
	var H, I, v, j, k, aq, s, w, x, ar, J, as, at, K, au, L int32
	var av, t, aw, l, n, o, ax, N, ay, az, O, P, Q, aA, aB, R int32
	var p, u, aC, S, y, aD, T, U, z, aE, aF, aG, A, B, C, D int32
	var aH, aI, aJ, aK, aL, aM, q, aN, aO, aP int32
	e = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	c = l0
	g = e
	h = e
	E = e
	F = e
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	r = e
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	d = E
	i = F
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	v = g
	j = h
	k = d
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	x = v
n:
	ar = m.G1
	J = 0
	if base.B2i32(ar == J)|base.B2i32(r == J) != 0 {
		goto o
	}
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	K = x
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	l = K
	n = j
	o = k
b:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
u:
	az = m.G1
	if az == 0 {
		goto v
	}
	O = l
	P = n
	Q = o
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	z = O
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(r == 2) != 0 {
		goto z
	}
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	c = aa
	g = ab
	h = ae
	E = ac
	F = ad
	goto f
c:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = D
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = B
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 20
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
	r = al
	goto h
i:
	an = m.G0
	G = an - 16
	m.G0 = G
	d = base.B2i32(c == 0)
	i = G
	goto j
k:
	if d != 0 {
		l = g
		n = h
		o = d
		goto b
	}
	if c&3 != 0 {
		l = g
		n = h
		o = d
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&31 != 12 {
		l = g
		n = h
		o = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	v = I
	j = H
	k = I
	goto l
m:
	s = v
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18008752 {
		K = s
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if w != 0 {
		s = w
		goto C
	}
	x = w
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, k, 18008752)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		A = x
		B = j
		C = k
		D = 0
		goto c
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	L = c + 20
	if j&1 == 0 {
		goto D
	}
	t = L
E:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(t+28))))
	if aw&14336 == 6144 {
		O = t
		P = j
		Q = k
		goto w
	}
	m.G0 = i + 16
	m.StepsLeft = b
	return t
D:
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	t = av
	goto E
t:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16859712)
	a = m.M
	b = m.StepsLeft
	N = 1
	ay = m.G1
	if ay == N {
		A = l
		B = n
		C = o
		D = N
		goto c
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aB = *(*int32)(unsafe.Add(a, _consts[28]))
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	p = c + 4
a:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if u == 0 {
		goto F
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aC&8220 != 0 {
		goto G
	}
	T = u
H:
	U = T
I:
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	z = aB
	goto y
d:
	switch c {
	case 0:
		p = 18652948
		goto a
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if c&1 != 0 {
		goto L
	}
	R = 18654428
M:
	p = R
	goto a
K:
	p = 18652944
	goto a
J:
	p = 18652940
	goto a
L:
	R = 18652876
	goto M
F:
	U = 0
	goto I
G:
	S = u
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(S+20)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aD&8220 != 0 {
		S = y
		goto N
	}
	T = y
	goto H
z:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16958983, i)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		A = z
		B = P
		C = Q
		D = 2
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6619(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, az, aA, aB, aC, aD, B, aE, aF, aG, aH, c, N, O, P, aI int32
	var aJ, aK, aL, aM, aN, aO, f, aP, ad, j, aQ, aR, aS, aT, aU, k int32
	var aV, aW, aX, aY, aZ, d, l, n, ae, af, a0, a1, a2, a3, a4, a5 int32
	var a6, C, a7, a8, ag, g, o, a9, ba, ah, ai, Q, p, q, bb, D int32
	var R, S, bc, aj, bd, be, ak, bf, al, bg, E, bh, r, s, t, bi int32
	var am, bj, bk, an, ao, ap, bl, bm, bn, T, bo, bp, bq, U, V, W int32
	var X, br, bs, bt, bu, bv, bw, u, bx, by, bz, aq, bA, Y, bB, ar int32
	var as, h, F, i, bC, e, bD, bE, bF, at, bG, Z, bH, G, bI, bJ int32
	var bK, aa, bL, H, bM, bN, bO, au, I, J, bP, bQ, av, aw, ab, ac int32
	var bR, bS, K, bT, bU, bV, ax, bW, ay, v, w, x, y, z, bX, bY int32
	var bZ, b0, b1, b2, L, b3, b4, b5 int32
	A = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	c = l0
	N = A
	O = A
	P = A
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	f = A
i:
	aP = m.G1
	ad = 0
	if base.B2i32(aP == ad)|base.B2i32(f == ad) != 0 {
		goto j
	}
	Y = N
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	h = Y
	F = O
	i = P
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	e = F
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	Z = c
s:
	bH = m.G1
	if bH == 0 {
		I = Z
		J = e
		goto b
	}
	G = Z
t:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	aa = G
v:
	bL = m.G1
	if bL == 0 {
		I = aa
		J = e
		goto b
	}
	H = aa
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
	au = H
y:
	I = au
	J = e
b:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	ab = I
	ac = h
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	K = ab
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	bV = m.G1
	if bV == 0 {
		goto F
	}
	ax = K
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	aF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = aE
	N = aH
	O = aF
	P = aG
	goto g
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = z
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = y
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	m.StepsLeft = b
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	f = aO
	goto i
j:
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto I
	}
	d = c
	l = j
	n = j
	ae = j
	af = j
J:
	a0 = m.G1
	if a0 == 2 {
		goto K
	}
	C = j
L:
	a7 = m.G1
	if a7 == 0 {
		goto M
	}
	g = ae
	o = af
N:
	a9 = m.G1
	if a9 == 0 {
		goto O
	}
	Q = l
	p = n
	q = g
P:
	bb = m.G1
	if bb == 0 {
		goto Q
	}
	S = Q
R:
	bc = m.G1
	aj = 0
	if base.B2i32(bc == aj)|base.B2i32(C == aj) != 0 {
		goto S
	}
T:
	be = m.G1
	if be == 0 {
		goto U
	}
	ak = S
V:
	bf = m.G1
	if bf == 0 {
		goto W
	}
	r = ak
	s = p
	t = q
c:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(C == 1) != 0 {
		goto X
	}
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	an = r
	ao = s
	ap = t
aa:
	bl = m.G1
	if bl == 0 {
		goto ab
	}
	T = an
ac:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(C == 2) != 0 {
		goto ad
	}
ae:
	bq = m.G1
	if bq == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bA = m.G1
	if bA == 1 {
		v = c
		w = N
		x = O
		y = P
		z = 0
		goto a
	}
	Y = aq
	goto k
I:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = aV
	l = aW
	n = aZ
	ae = aX
	af = aY
	goto J
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = X
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = V
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	aq = 0
	goto e
K:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	C = a6
	goto L
M:
	a8 = m.G0
	ag = a8 - 16
	m.G0 = ag
	g = base.B2i32(d == 0)
	o = ag
	goto N
O:
	if g != 0 {
		r = l
		s = n
		t = g
		goto c
	}
	if d&3 != 0 {
		r = l
		s = n
		t = g
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba&31 != 12 {
		r = l
		s = n
		t = g
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ai = ah & -2
	Q = ai
	p = ah
	q = ai
	goto P
Q:
	D = Q
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 18008752 {
		ak = D
		goto V
	}
	R = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if R != 0 {
		D = R
		goto ag
	}
	S = R
	goto R
S:
	m.StepsLeft = b - 1
	Fn2371(m, q, 18008752)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		U = S
		V = p
		W = q
		X = 0
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	al = d + 20
	if p&1 == 0 {
		goto ah
	}
	E = al
ai:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(E+28))))
	if bh&14336 == 6144 {
		an = E
		ao = p
		ap = q
		goto aa
	}
	m.G0 = o + 16
	aq = E
	goto e
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(al)))
	E = bg
	goto ai
X:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16859712)
	a = m.M
	b = m.StepsLeft
	am = 1
	bj = m.G1
	if bj == am {
		U = r
		V = s
		W = t
		X = am
		goto d
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bm = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	bn = Fn4410(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	T = bm
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16958983, o)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		U = T
		V = ao
		W = ap
		X = 2
		goto d
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ar = Y + 28
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	h = ar
	F = as
	i = as & 16384
	goto m
n:
	if i != 0 {
		I = c
		J = F
		goto b
	}
	e = int32(uint32(F)>>11)&7 - 1
	goto o
p:
	switch e {
	case 0:
	case 1:
		G = c
		goto t
	default:
		H = c
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bF = Fn6568(m, c)
	a = m.M
	b = m.StepsLeft
	at = 1
	bG = m.G1
	if bG == at {
		v = c
		w = h
		x = e
		y = i
		z = at
		goto a
	}
	Z = bF
	goto s
u:
	m.StepsLeft = b - 1
	bJ = Fn6585(m, G)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		v = G
		w = h
		x = e
		y = i
		z = 2
		goto a
	}
	aa = bJ
	goto v
x:
	m.StepsLeft = b - 1
	bN = Fn6586(m, H)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		v = H
		w = h
		x = e
		y = i
		z = 3
		goto a
	}
	au = bN
	goto y
z:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	av = 3
	aw = int32(uint32(bQ)>>9) & av
	ab = aw
	ac = base.B2i32(aw != av)
	goto A
B:
	if ac != 0 {
		ax = ab
		goto G
	}
	bS = *(*int32)(unsafe.Add(a, _consts[14]))
	K = bS
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16792415, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		v = K
		w = ac
		x = J
		y = i
		z = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if ax != 0 {
		goto aj
	}
	ay = 0
ak:
	m.StepsLeft = b
	return ay
aj:
	ay = 6
	goto ak
}
func Fn6645(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, V, W, X, Y, Z, f, aa, ab, ac, ad, ae, c, g, h, E int32
	var F, af, ag, ah, ai, aj, ak, al, r, am, an, G, d, i, ao, ap int32
	var H, I, v, j, k, aq, s, w, x, ar, J, as, at, K, au, L int32
	var av, t, aw, l, n, o, ax, N, ay, az, O, P, Q, aA, aB, R int32
	var p, u, aC, S, y, aD, T, U, z, aE, aF, aG, A, B, C, D int32
	var aH, aI, aJ, aK, aL, aM, q, aN, aO, aP int32
	e = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	c = l0
	g = e
	h = e
	E = e
	F = e
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	r = e
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	d = E
	i = F
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	v = g
	j = h
	k = d
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	x = v
n:
	ar = m.G1
	J = 0
	if base.B2i32(ar == J)|base.B2i32(r == J) != 0 {
		goto o
	}
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	K = x
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	l = K
	n = j
	o = k
b:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
u:
	az = m.G1
	if az == 0 {
		goto v
	}
	O = l
	P = n
	Q = o
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	z = O
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(r == 2) != 0 {
		goto z
	}
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	c = aa
	g = ab
	h = ae
	E = ac
	F = ad
	goto f
c:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = D
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = B
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 20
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
	r = al
	goto h
i:
	an = m.G0
	G = an - 16
	m.G0 = G
	d = base.B2i32(c == 0)
	i = G
	goto j
k:
	if d != 0 {
		l = g
		n = h
		o = d
		goto b
	}
	if c&3 != 0 {
		l = g
		n = h
		o = d
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&31 != 12 {
		l = g
		n = h
		o = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	v = I
	j = H
	k = I
	goto l
m:
	s = v
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18008752 {
		K = s
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if w != 0 {
		s = w
		goto C
	}
	x = w
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, k, 18008752)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		A = x
		B = j
		C = k
		D = 0
		goto c
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	L = c + 20
	if j&1 == 0 {
		goto D
	}
	t = L
E:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(t+28))))
	if aw&14336 != 6144 {
		O = t
		P = j
		Q = k
		goto w
	}
	m.G0 = i + 16
	m.StepsLeft = b
	return t
D:
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	t = av
	goto E
t:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16859712)
	a = m.M
	b = m.StepsLeft
	N = 1
	ay = m.G1
	if ay == N {
		A = l
		B = n
		C = o
		D = N
		goto c
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aB = *(*int32)(unsafe.Add(a, _consts[28]))
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	p = c + 4
a:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if u == 0 {
		goto F
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aC&8220 != 0 {
		goto G
	}
	T = u
H:
	U = T
I:
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	z = aB
	goto y
d:
	switch c {
	case 0:
		p = 18652948
		goto a
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if c&1 != 0 {
		goto L
	}
	R = 18654428
M:
	p = R
	goto a
K:
	p = 18652944
	goto a
J:
	p = 18652940
	goto a
L:
	R = 18652876
	goto M
F:
	U = 0
	goto I
G:
	S = u
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(S+20)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aD&8220 != 0 {
		S = y
		goto N
	}
	T = y
	goto H
z:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16959002, i)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		A = z
		B = P
		C = Q
		D = 2
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6651(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, R, S, T, U, V, l, W, X, Y, Z, b, d, B, n, aa int32
	var ab, ac, ad, ae, af, ag, o, ah, ai, C, s, f, aj, g, t, u int32
	var h, p, D, E, F, e, ak, al, am, G, an, ao, v, ap, i, aq int32
	var ar, w, as, at, H, q, j, au, I, J, av, K, aw, ax, ay, az int32
	var aA, aB, aC, L, aD, aE, aF, aG, aH, aI, aJ, N, aK, aL, x, aM int32
	var O, P, aN, aO, aP, aQ, aR, aS, aT, Q, aU, aV, aW, aX, aY, aZ int32
	var a0, y, z, A, a1, a2, a3, a4, a5, a6, r, a7, a8, a9 int32
	k = 0
	R = m.G1
	if R == 2 {
		goto f
	}
	b = l0
	d = l1
	B = k
	n = k
g:
	aa = m.G1
	if aa == 2 {
		goto h
	}
	o = k
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	s = k
	f = B
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	F = s
	e = n
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
o:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(o == G) != 0 {
		goto p
	}
	v = e
q:
	ap = m.G1
	if ap == 0 {
		q = b
		j = v
		goto a
	}
	i = v
b:
	aq = m.G1
	if aq == 0 {
		goto r
	}
s:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	H = i
u:
	q = b
	j = H
a:
	au = m.G1
	if au == 0 {
		goto v
	}
	I = q
	J = j
w:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = W
	d = X
	B = Z
	n = Y
	goto g
c:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = A
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	m.StepsLeft = c
	return 0
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	o = ag
	goto i
j:
	ai = m.G0
	C = ai - 16
	m.G0 = C
	s = base.B2i32(d&1 == 0)
	f = C
	goto k
l:
	if s != 0 {
		E = n
		goto d
	}
	g = d >> 1
	if g == 0 {
		I = b
		J = n
		goto w
	}
	t = 1
	if b&t == 0 {
		E = t
		goto d
	}
	u = b >> 1
	if base.B2i32(u == -1073741824)&base.B2i32(g == -1) != 0 {
		q = u
		j = t
		goto a
	}
	h = base.I32_rem_s(u, g)
	if 0 < g {
		goto A
	}
	if h <= 0 {
		p = h
		goto e
	}
B:
	p = h + g
e:
	D = 1
	q = p
	j = p<<(uint(D)%32) | D
	goto a
d:
	F = base.B2i32(b == 0)
	e = E
	goto m
A:
	if h < 0 {
		goto B
	}
	p = h
	goto e
n:
	if F != 0 {
		i = e
		goto b
	}
	if b&3 != 0 {
		i = e
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al&31 != 10 {
		i = e
		goto b
	}
	goto o
p:
	m.StepsLeft = c - 1
	an = Fn1672(m, b, d)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		y = b
		z = e
		A = 0
		goto c
	}
	v = an
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	goto s
t:
	w = 1
	m.StepsLeft = c - 1
	as = Fn6978(m, b, 37, w, f)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == w {
		y = b
		z = i
		A = w
		goto c
	}
	H = as
	goto u
v:
	m.G0 = f + 16
	m.StepsLeft = c
	return j
x:
	K = 0
	aw = m.G1
	if aw == 2 {
		goto C
	}
	L = K
D:
	aD = m.G1
	if aD == 2 {
		goto E
	}
	N = K
F:
	aK = m.G1
	if aK == 0 {
		goto G
	}
	x = L
H:
	aM = m.G1
	O = 0
	if base.B2i32(aM == O)|base.B2i32(N == O) != 0 {
		goto I
	}
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
L:
	aZ = m.G1
	if aZ == 1 {
		y = I
		z = J
		A = 2
		goto c
	}
	goto y
C:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	L = aC
	goto D
M:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = P
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + Q
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = x
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + Q
	goto L
E:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto F
G:
	aL = *(*int32)(unsafe.Add(a, _consts[77]))
	x = aL
	goto H
I:
	P = 0
	m.StepsLeft = c - 1
	Fn2345(m, x, 16921984, P)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, bn, bo, bp, bq, br, f, bs, bt, bu, bv, bw, e, c, g, aL int32
	var aM, bx, by, bz, bA, bB, bC, bD, h, bE, bF, aN, d, s, bG, aO int32
	var t, bH, aP, bI, bJ, bK, bL, bM, u, bN, bO, bP, bQ, i, ae, v int32
	var w, bR, bS, bT, bU, bV, bW, bX, x, bY, bZ, aQ, b0, aR, b1, b2 int32
	var y, b3, b4, aS, b5, af, b6, b7, b8, ag, ah, ai, b9, ca, cb, cc int32
	var cd, ce, z, cf, cg, ch, ci, cj, aT, ck, cl, A, cm, aj, j, cn int32
	var ak, aU, co, cp, al, aV, cq, cr, am, aW, cs, ct, aX, B, cu, an int32
	var aY, k, l, cv, C, cw, cx, cy, cz, cA, D, cB, cC, cD, cE, E int32
	var aZ, a0, a1, cF, cG, cH, cI, cJ, cK, cL, ao, cM, cN, ap, F, G int32
	var aq, cO, a2, cP, cQ, H, cR, cS, a3, a4, cT, cU, a5, cV, a6, a7 int32
	var cW, a8, a9, cX, cY, cZ, c0, c1, c2, I, c3, c4, c5, ba, bb, c6 int32
	var ar, c7, J, c8, c9, da, db, dc, dd, K, de, df, dg, dh, n, as int32
	var L, N, di, dj, dk, dl, dm, dn, do, O, dp, dq, bc, dr, bd, ds int32
	var dt, P, du, dv, be, dw, at, dx, dy, dz, au, av, aw, dA, dB, dC int32
	var dD, dE, dF, Q, dG, dH, dI, dJ, dK, ax, o, ay, dL, R, dM, az int32
	var p, dN, aA, bf, dO, dP, aB, bg, dQ, dR, aC, bh, dS, dT, bi, S int32
	var dU, aD, aE, aF, bj, dV, dW, dX, dY, dZ, d0, T, d1, d2, d3, d4 int32
	var q, aG, U, V, d5, d6, d7, d8, d9, ea, eb, W, ec, ed, bk, ee int32
	var bl, ef, eg, X, eh, ei, bm, ej, aH, ek, el, em, aI, aJ, aK, en int32
	var eo, ep, eq, er, es, Y, et, eu, ev, ew, ex, Z, aa, ab, ac, ey int32
	var ez, eA, eB, eC, eD, r, eE, eF, eG int32
	ad = 0
	bn = m.G1
	if bn == 2 {
		goto k
	}
	e = l0
	c = l1
	g = l2
	aL = ad
	aM = ad
l:
	bx = m.G1
	if bx == 2 {
		goto m
	}
	h = ad
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	d = aL
	s = aM
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	t = s
r:
	bH = m.G1
	aP = 0
	if base.B2i32(bH == aP)|base.B2i32(h == aP) != 0 {
		goto s
	}
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	aT = t
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	k = c
	l = aT
x:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	ar = e
z:
	c7 = m.G1
	if c7 == 0 {
		goto A
	}
	J = ar
B:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	dK = m.G1
	if dK == 0 {
		goto E
	}
	ax = J
	o = k
	ay = l
F:
	dL = m.G1
	if dL == 0 {
		goto G
	}
	aF = ax
	bj = o
H:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	ex = m.G1
	if ex == 0 {
		goto K
	}
	m.StepsLeft = b
	return
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = bs
	c = bw
	g = bt
	aL = bu
	aM = bv
	goto l
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ac
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ab
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 20
	m.StepsLeft = b
	return
m:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	h = bD
	goto n
o:
	bF = m.G0
	aN = bF - 48
	m.G0 = aN
	d = aN
	s = base.B2i32(c&14 == 2) & base.B2i32(174 < uint32(c))
	goto p
q:
	if s != 0 {
		aT = s
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, _consts[78]))
	if base.B2i32(c&14 == 12)&base.B2i32(174 < uint32(c)) != 0 {
		ax = e
		o = c
		ay = aO
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	t = aO
	goto r
s:
	bI = m.G1
	if bI == 2 {
		goto L
	}
	i = t
	ae = g
	v = 16811603
	w = d
M:
	bR = m.G1
	if bR == 2 {
		goto N
	}
	x = 0
O:
	bY = m.G1
	if bY == 0 {
		goto P
	}
Q:
	b0 = m.G1
	aR = 0
	if base.B2i32(b0 == aR)|base.B2i32(x == aR) != 0 {
		goto R
	}
	y = v
S:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
	af = i
U:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(x == 2) != 0 {
		goto V
	}
W:
	b8 = m.G1
	if b8 == 0 {
		goto X
	}
Y:
	ci = m.G1
	if ci == 1 {
		Z = e
		aa = c
		ab = t
		ac = 0
		goto a
	}
	goto t
L:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = bN
	ae = bO
	v = bP
	w = bQ
	goto M
b:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ai
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ag
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	goto Y
N:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	x = bX
	goto O
P:
	bZ = m.G0
	aQ = bZ - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = w
	goto Q
R:
	m.StepsLeft = b - 1
	b1 = Fn5802(m, v, w)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ag = i
		ah = v
		ai = 0
		goto b
	}
	y = b1
	goto S
T:
	m.StepsLeft = b - 1
	b4 = Fn2349(m, i, y)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b5 = m.G1
	if b5 == aS {
		ag = i
		ah = y
		ai = aS
		goto b
	}
	af = b4
	goto U
V:
	m.StepsLeft = b - 1
	Fn5016(m, af, ae)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ag = af
		ah = y
		ai = 2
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
	cl = *(*int32)(unsafe.Add(a, _consts[78]))
	A = 0
	cm = m.G0
	aj = cm - 16
	if 174 < uint32(c) {
		goto Z
	}
	j = c
aa:
	if j == 0 {
		an = A
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(cn) <= uint32(j) {
		an = A
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ak
	aU = ak + 20
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if co&1 == 0 {
		goto ab
	}
	al = aU
ac:
	aV = int32(uint32(j) >> 9)
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(cq) <= uint32(aV) {
		B = A
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = *(*int32)(unsafe.Add(a, uint32(cr+aV<<2)))
	if am == 0 {
		B = A
		goto f
	}
	aW = am + 20
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(am+16))))
	if cs&1 != 0 {
		goto ad
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = ct
ae:
	B = aX + j&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aj + 12
	if B == 0 {
		goto af
	}
	cu = *(*int32)(unsafe.Add(a, uint32(B+4)))
	an = cu
e:
	aY = an
ag:
	k = aY
	l = cl
	goto x
Z:
	j = int32(uint32(c) >> 4)
	goto aa
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(aU)))
	al = cp
	goto ac
ad:
	aX = aW
	goto ae
af:
	aY = 0
	goto ag
y:
	C = 0
	cw = m.G1
	if cw == 2 {
		goto ah
	}
	E = e
	aZ = C
	a0 = C
	a1 = C
ai:
	cF = m.G1
	if cF == 2 {
		goto aj
	}
	ao = C
ak:
	cM = m.G1
	if cM == 0 {
		goto al
	}
	F = aZ
	G = a0
	aq = a1
am:
	cO = m.G1
	a2 = 0
	if base.B2i32(cO == a2)|base.B2i32(ao == a2) != 0 {
		goto an
	}
	H = E
ao:
	cR = m.G1
	cS = m.G1
	if cS != 0 {
		goto ap
	}
	a3 = base.B2i32(H == 2)
aq:
	if a3 != 0 {
		goto ar
	}
	a4 = 1
as:
	if a4 != 0 {
		goto at
	}
	a7 = F
au:
	cW = m.G1
	if cW == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = 1
	c6 = m.G1
	if c6 == bb {
		Z = e
		aa = k
		ab = l
		ac = bb
		goto a
	}
	ar = ba
	goto z
ah:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(D)))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = cB
	aZ = cE
	a0 = cC
	a1 = cD
	goto ai
h:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a9
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = F
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	ba = 0
	goto g
aj:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ao = cL
	goto ak
al:
	cN = m.G0
	ap = cN - 16
	m.G0 = ap
	F = 2
	G = ap + 15
	aq = ap
	goto am
an:
	m.StepsLeft = b - 1
	cP = Fn6783(m, E, G, 3956)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		a8 = E
		a9 = 0
		goto h
	}
	H = cP
	goto ao
ap:
	a3 = G
	goto aq
ar:
	a4 = cR
	goto as
at:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ao == 1) != 0 {
		goto aw
	}
	a6 = F
ax:
	a7 = a6
	goto au
aw:
	m.StepsLeft = b - 1
	cU = Fn5914(m, H)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cV = m.G1
	if cV == a5 {
		a8 = H
		a9 = a5
		goto h
	}
	a6 = cU
	goto ax
av:
	m.G0 = aq + 16
	ba = a7
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	J = d + 32
	goto B
C:
	c9 = m.G1
	if c9 == 2 {
		goto ay
	}
	n = l
	as = g
	L = 16942648
	N = J
az:
	di = m.G1
	if di == 2 {
		goto aA
	}
	O = 0
aB:
	dp = m.G1
	if dp == 0 {
		goto aC
	}
aD:
	dr = m.G1
	bd = 0
	if base.B2i32(dr == bd)|base.B2i32(O == bd) != 0 {
		goto aE
	}
	P = L
aF:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(O == 1) != 0 {
		goto aG
	}
	at = n
aH:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(O == 2) != 0 {
		goto aI
	}
aJ:
	dz = m.G1
	if dz == 0 {
		goto aK
	}
aL:
	dJ = m.G1
	if dJ == 1 {
		Z = J
		aa = k
		ab = l
		ac = 2
		goto a
	}
	goto D
ay:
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
	n = de
	as = df
	L = dg
	N = dh
	goto az
c:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aw
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = au
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = N
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	goto aL
aA:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	O = do
	goto aB
aC:
	dq = m.G0
	bc = dq - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = N
	goto aD
aE:
	m.StepsLeft = b - 1
	ds = Fn5802(m, L, N)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		au = n
		av = L
		aw = 0
		goto c
	}
	P = ds
	goto aF
aG:
	m.StepsLeft = b - 1
	dv = Fn2349(m, n, P)
	a = m.M
	b = m.StepsLeft
	be = 1
	dw = m.G1
	if dw == be {
		au = n
		av = P
		aw = be
		goto c
	}
	at = dv
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5016(m, at, as)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		au = at
		av = P
		aw = 2
		goto c
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	R = 0
	dM = m.G0
	az = dM - 16
	if 174 < uint32(o) {
		goto aM
	}
	p = o
aN:
	if p == 0 {
		aD = R
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(dN) <= uint32(p) {
		aD = R
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	bf = aA + 20
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aA+16))))
	if dO&1 == 0 {
		goto aO
	}
	aB = bf
aP:
	bg = int32(uint32(p) >> 9)
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(dQ) <= uint32(bg) {
		S = R
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(dR+bg<<2)))
	if aC == 0 {
		S = R
		goto j
	}
	bh = aC + 20
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aC+16))))
	if dS&1 != 0 {
		goto aQ
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = dT
aR:
	S = bi + p&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = az + 12
	if S == 0 {
		goto aS
	}
	dU = *(*int32)(unsafe.Add(a, uint32(S+4)))
	aD = dU
i:
	aE = aD
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE
	aF = d + 16
	bj = aE
	goto H
aM:
	p = int32(uint32(o) >> 4)
	goto aN
aO:
	dP = *(*int32)(unsafe.Add(a, uint32(bf)))
	aB = dP
	goto aP
aQ:
	bi = bh
	goto aR
aS:
	aE = 0
	goto aT
I:
	dW = m.G1
	if dW == 2 {
		goto aU
	}
	q = ay
	aG = g
	U = 16811457
	V = aF
aV:
	d5 = m.G1
	if d5 == 2 {
		goto aW
	}
	W = 0
aX:
	ec = m.G1
	if ec == 0 {
		goto aY
	}
aZ:
	ee = m.G1
	bl = 0
	if base.B2i32(ee == bl)|base.B2i32(W == bl) != 0 {
		goto a0
	}
	X = U
a1:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(W == 1) != 0 {
		goto a2
	}
	aH = q
a3:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(W == 2) != 0 {
		goto a4
	}
a5:
	em = m.G1
	if em == 0 {
		goto a6
	}
a7:
	ew = m.G1
	if ew == 1 {
		Z = aF
		aa = bj
		ab = ay
		ac = 3
		goto a
	}
	goto J
aU:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(T)))
	d2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	q = d1
	aG = d2
	U = d3
	V = d4
	goto aV
d:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aK
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aI
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = V
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	goto a7
aW:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	W = eb
	goto aX
aY:
	ed = m.G0
	bk = ed - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = V
	goto aZ
a0:
	m.StepsLeft = b - 1
	ef = Fn5802(m, U, V)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		aI = q
		aJ = U
		aK = 0
		goto d
	}
	X = ef
	goto a1
a2:
	m.StepsLeft = b - 1
	ei = Fn2349(m, q, X)
	a = m.M
	b = m.StepsLeft
	bm = 1
	ej = m.G1
	if ej == bm {
		aI = q
		aJ = X
		aK = bm
		goto d
	}
	aH = ei
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5016(m, aH, aG)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		aI = aH
		aJ = X
		aK = 2
		goto d
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, G, H, I, J, K, d, L, N, O, P, Q, R, S, T, f int32
	var c, g, j, k, p, w, q, U, V, W, X, Y, Z, aa, l, ab int32
	var x, h, ac, n, ad, y, z, A, ae, af, i, ag, ah, B, C, ai int32
	var aj, D, ak, r, al, s, am, E, an, ao, F, ap, t, u, v, aq int32
	var ar, as, at, au, av, e, aw, ax, ay int32
	o = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	f = l0
	c = l1
	g = l2
	j = l3
	k = l4
	p = l5
	w = o
	q = o
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	l = o
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	n = w
i:
	ad = m.G1
	y = 0
	if base.B2i32(ad == y)|base.B2i32(l == y) != 0 {
		goto j
	}
	i = n
k:
	ag = m.G1
	ah = m.G1
	if ah != 0 {
		goto l
	}
	B = base.B2i32(i == 0)
m:
	if B != 0 {
		goto n
	}
	C = 1
o:
	if C != 0 {
		goto p
	}
	s = f
q:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(l == 2) != 0 {
		goto r
	}
	F = s
s:
	ap = m.G1
	if ap == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 32
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = L
	c = T
	g = N
	j = O
	k = P
	p = Q
	w = R
	q = S
	goto e
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = v
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 32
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
	l = aa
	goto g
h:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	h = c + 4
a:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	n = ac
	goto i
c:
	switch c {
	case 0:
		h = 18652948
		goto a
	default:
	case 2:
		goto u
	case 6:
		goto v
	}
	if c&1 != 0 {
		goto w
	}
	x = 18654428
x:
	h = x
	goto a
v:
	h = 18652944
	goto a
u:
	h = 18652940
	goto a
w:
	x = 18652876
	goto x
j:
	z = 0
	A = 1
	m.StepsLeft = b - 1
	ae = Fn6989(m, n, g, z, A)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == A {
		t = f
		u = n
		v = z
		goto b
	}
	i = ae
	goto k
l:
	B = q
	goto m
n:
	C = ag
	goto o
p:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	r = f
z:
	al = m.G1
	if al == 0 {
		goto A
	}
	s = r
	goto q
y:
	m.StepsLeft = b - 1
	aj = Fn6996(m, f, c, g, j, k, i, p)
	a = m.M
	b = m.StepsLeft
	D = 1
	ak = m.G1
	if ak == D {
		t = f
		u = i
		v = D
		goto b
	}
	r = aj
	goto z
A:
	m.StepsLeft = b
	return r
r:
	E = 1
	m.StepsLeft = b - 1
	an = Fn7002(m, c, g, j, k, E)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == E {
		t = s
		u = i
		v = 2
		goto b
	}
	F = an
	goto s
t:
	m.StepsLeft = b
	return F
}
func Fn7012(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, by, bz, bA, bB, bC, j, bD, bE, bF, bG, bH, T, k, d, aE int32
	var aF, bI, bJ, bK, bL, bM, bN, bO, f, bP, bQ, l, y, bR, U, n int32
	var bS, V, aG, bT, bU, W, aH, bV, bW, X, aI, bX, bY, aJ, z, bZ int32
	var Y, Z, A, g, aa, b0, aK, B, b1, b2, b3, b4, b5, o, b6, b7 int32
	var b8, b9, ca, ab, C, aL, ac, aM, cb, cc, cd, ce, cf, cg, ch, ad int32
	var ci, aN, ae, af, ag, cj, aO, ck, cl, h, cm, aP, cn, co, aQ, ah int32
	var cp, aR, cq, cr, aS, aT, aU, cs, ct, cu, cv, cw, cx, p, cy, cz int32
	var cA, aV, cB, e, cC, ai, cD, cE, cF, cG, cH, D, cI, cJ, cK, cL int32
	var i, E, aW, aX, cM, cN, cO, cP, cQ, cR, cS, aj, cT, aY, ak, F int32
	var cU, aZ, a0, cV, cW, q, cX, a1, cY, cZ, al, am, c0, a2, c1, a3 int32
	var c2, a4, G, c3, a5, a6, a7, c4, c5, c6, c7, c8, c9, H, da, db int32
	var dc, a8, a9, dd, c, de, I, df, ba, dg, dh, bb, an, bc, di, J int32
	var bd, dj, dk, be, ao, bf, dl, K, ap, aq, dm, bg, dn, do, dp, dq int32
	var dr, L, ds, dt, du, dv, ar, as, r, bh, dw, dx, dy, dz, dA, dB int32
	var dC, bi, dD, dE, at, au, dF, bj, dG, dH, bk, dI, dJ, dK, dL, dM int32
	var dN, dO, N, dP, dQ, dR, bl, dS, bm, bn, av, dT, dU, O, dV, bo int32
	var dW, dX, dY, dZ, d0, aw, d1, d2, d3, ax, ay, bp, d4, d5, d6, d7 int32
	var d8, d9, ea, az, eb, ec, s, ed, P, Q, ee, bq, ef, eg, br, eh int32
	var R, ei, aA, ej, ek, bs, el, bt, bu, em, en, eo, ep, eq, er, aB int32
	var es, et, eu, bv, ev, aC, ew, ex, ey, ez, eA, eB, eC, eD, aD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, bw, eM, eN, eO, eP, eQ, eR, eS, bx int32
	var eT, eU, eV, eW, eX, eY, eZ, t, u, v, w, e0, e1, e2, e3, e4 int32
	var e5, x, e6, e7, e8 int32
	S = 0
	by = m.G1
	if by == 2 {
		goto n
	}
	T = l0
	k = l1
	d = l2
	aE = S
	aF = S
o:
	bI = m.G1
	if bI == 2 {
		goto p
	}
	f = S
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	A = T
	g = aE
	aa = aF
s:
	b0 = m.G1
	aK = 0
	if base.B2i32(b0 == aK)|base.B2i32(f == aK) != 0 {
		goto t
	}
	e = A
u:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	c = d
w:
	de = m.G1
	if de != 0 {
		goto x
	}
	I = base.B2i32(c == 2)
y:
	df = m.G1
	if df == 0 {
		goto z
	}
	ap = I
	aq = c
A:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	bm = ap
C:
	bn = bm
	av = aq
D:
	dT = m.G1
	if dT == 0 {
		goto E
	}
	O = bn
F:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	aC = e
H:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	eZ = m.G1
	if eZ == 0 {
		goto K
	}
	m.StepsLeft = b
	return
n:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = bD
	k = bH
	d = bE
	aE = bF
	aF = bG
	goto o
a:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = w
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aa
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 20
	m.StepsLeft = b
	return
p:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	f = bO
	goto q
r:
	bQ = m.G0
	l = bQ - 32
	m.G0 = l
	y = 0
	bR = m.G0
	U = bR - 16
	if 174 < uint32(d) {
		goto L
	}
	n = d
M:
	if n == 0 {
		Y = y
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(bS) <= uint32(n) {
		Y = y
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = V
	aG = V + 20
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if bT&1 == 0 {
		goto N
	}
	W = aG
O:
	aH = int32(uint32(n) >> 9)
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bV) <= uint32(aH) {
		z = y
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = *(*int32)(unsafe.Add(a, uint32(bW+aH<<2)))
	if X == 0 {
		z = y
		goto d
	}
	aI = X + 20
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	if bX&1 != 0 {
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bY
Q:
	z = aJ + n&511<<3 + 8
d:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = U + 12
	if z == 0 {
		goto R
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z+4)))
	Y = bZ
c:
	Z = Y
S:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Z
	A = l + 16
	g = l
	aa = Z
	goto s
L:
	n = int32(uint32(d) >> 4)
	goto M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(aG)))
	W = bU
	goto O
P:
	aJ = aI
	goto Q
R:
	Z = 0
	goto S
t:
	B = 0
	b1 = m.G1
	if b1 == 2 {
		goto T
	}
	ab = 16807380
	C = A
	aL = B
	ac = B
	aM = B
U:
	cb = m.G1
	if cb == 2 {
		goto V
	}
	ad = B
W:
	ci = m.G1
	if ci == 0 {
		goto X
	}
	af = aL
	ag = aM
Y:
	cj = m.G1
	aO = 0
	if base.B2i32(cj == aO)|base.B2i32(ad == aO) != 0 {
		goto Z
	}
	h = af
aa:
	cm = m.G1
	if cm == 0 {
		goto ab
	}
	ah = ac
ac:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ad == 1) != 0 {
		goto ad
	}
ae:
	cr = m.G1
	if cr == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cB = m.G1
	if cB == 1 {
		t = A
		u = k
		v = d
		w = 0
		goto a
	}
	e = aV
	goto u
T:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = b6
	C = ca
	aL = b7
	ac = b8
	aM = b9
	goto U
f:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aU
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ag
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	aV = 0
	goto e
V:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ad = ch
	goto W
X:
	aN = m.G0
	ae = aN - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = C
	af = aN
	ag = ae
	goto Y
Z:
	m.StepsLeft = b - 1
	ck = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aS = af
		aT = ac
		aU = 0
		goto f
	}
	h = ck
	goto aa
ab:
	aP = h + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cn&32 != 0 {
		goto ag
	}
	aQ = aP
ah:
	ah = aQ
	goto ac
ag:
	co = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = co
	goto ah
ad:
	m.StepsLeft = b - 1
	Fn5799(m, h, ah, ab, C)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cq = m.G1
	if cq == aR {
		aS = h
		aT = ah
		aU = aR
		goto f
	}
	goto ae
af:
	m.G0 = ag + 16
	aV = h
	goto e
v:
	ai = 0
	cD = m.G1
	if cD == 2 {
		goto ai
	}
	i = k
	E = d
	aW = ai
	aX = ai
aj:
	cM = m.G1
	if cM == 2 {
		goto ak
	}
	aj = ai
al:
	cT = m.G1
	if cT == 0 {
		goto am
	}
	ak = aW
	F = aX
an:
	cU = m.G1
	aZ = 0
	if base.B2i32(cU == aZ)|base.B2i32(aj == aZ) != 0 {
		goto ao
	}
	q = ak
ap:
	cX = m.G1
	if cX == 0 {
		goto aq
	}
	al = i
	am = q
ar:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(aj == 1) != 0 {
		goto as
	}
	a4 = am
at:
	G = a4
b:
	c3 = m.G1
	if c3 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = 1
	dd = m.G1
	if dd == a9 {
		t = e
		u = k
		v = d
		w = a9
		goto a
	}
	c = a8
	goto w
ai:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = cI
	E = cL
	aW = cJ
	aX = cK
	goto aj
h:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a7
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	a8 = 0
	goto g
ak:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aj = cS
	goto al
am:
	aY = *(*int32)(unsafe.Add(a, _consts[81]))
	ak = aY
	F = base.B2i32(aY != i)
	goto an
ao:
	a0 = 0
	m.StepsLeft = b - 1
	cV = Fn6896(m, i, E, F, a0)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		a5 = i
		a6 = ak
		a7 = a0
		goto h
	}
	q = cV
	goto ap
aq:
	if F != 0 {
		G = q
		goto b
	}
	if q != 2 {
		G = q
		goto b
	}
	a1 = 2
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if cY&31 != 3 {
		G = a1
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[81]))
	al = cZ
	am = a1
	goto ar
as:
	a2 = 0
	m.StepsLeft = b - 1
	c1 = Fn6896(m, al, E, a2, a2)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	c2 = m.G1
	if c2 == a3 {
		a5 = al
		a6 = am
		a7 = a3
		goto h
	}
	a4 = c1
	goto at
au:
	a8 = G
	goto g
x:
	I = k
	goto y
z:
	if I != 0 {
		bn = I
		av = c
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&8192 != 0 {
		goto av
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bb = dg
	an = dh
aw:
	bc = 2
	if an == 0 {
		J = bc
		goto i
	}
	if an <= 0 {
		J = bc
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(bb+0)))
	J = di
i:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&8192 != 0 {
		goto ax
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	be = dj
	ao = dk
ay:
	bf = 2
	if ao == 0 {
		K = bf
		goto j
	}
	if ao <= 1 {
		K = bf
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(be+4)))
	K = dl
j:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	ap = J
	aq = K
	goto A
av:
	bb = c + 12
	an = int32(uint32(ba)>>15) & 127
	goto aw
ax:
	be = c + 12
	ao = int32(uint32(bd)>>15) & 127
	goto ay
B:
	bg = 0
	dn = m.G1
	if dn == 2 {
		goto az
	}
	ar = e
	as = 16857238
	r = g
	bh = bg
aA:
	dw = m.G1
	if dw == 2 {
		goto aB
	}
	bi = bg
aC:
	dD = m.G1
	if dD == 0 {
		goto aD
	}
	au = bh
aE:
	dF = m.G1
	bj = 0
	if base.B2i32(dF == bj)|base.B2i32(bi == bj) != 0 {
		goto aF
	}
	bk = r
aG:
	dI = m.G1
	if dI == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dS = m.G1
	if dS == 1 {
		t = e
		u = ap
		v = aq
		w = 2
		goto a
	}
	bm = bl
	goto C
az:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(L)))
	dt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	du = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ar = ds
	as = dt
	r = du
	bh = dv
	goto aA
aI:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = au
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	bl = 0
	goto k
aB:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bi = dC
	goto aC
aD:
	dE = m.G0
	at = dE - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = r
	au = at
	goto aE
aF:
	m.StepsLeft = b - 1
	dG = Fn5794(m, ar, as, r)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto aI
	}
	bk = dG
	goto aG
aH:
	m.G0 = au + 16
	bl = bk
	goto k
E:
	dU = *(*int32)(unsafe.Add(a, _consts[28]))
	O = dU
	goto F
G:
	bo = 0
	dW = m.G1
	if dW == 2 {
		goto aJ
	}
	ax = O
	ay = e
	bp = bo
aK:
	d4 = m.G1
	if d4 == 2 {
		goto aL
	}
	az = bo
aM:
	eb = m.G1
	if eb == 0 {
		goto aN
	}
	P = ay
	Q = bp
aO:
	ee = m.G1
	bq = 0
	if base.B2i32(ee == bq)|base.B2i32(az == bq) != 0 {
		goto aP
	}
	br = P
aQ:
	eh = m.G1
	if eh != 0 {
		goto aR
	}
	R = Q + 8
aS:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(az == 1) != 0 {
		goto aT
	}
	bs = R
aU:
	el = m.G1
	if el == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ev = m.G1
	if ev == 1 {
		t = e
		u = O
		v = av
		w = 3
		goto a
	}
	aC = bv
	goto H
aJ:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = d1
	ay = d3
	bp = d2
	goto aK
m:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bu
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = Q
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 12
	bv = 0
	goto l
aL:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	az = ea
	goto aM
aN:
	ec = m.G0
	s = ec - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ay
	ed = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ed
	P = s + 8
	Q = s
	goto aO
aP:
	m.StepsLeft = b - 1
	ef = Fn5960(m, P)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		bt = P
		bu = 0
		goto m
	}
	br = ef
	goto aQ
aR:
	R = br
	goto aS
aT:
	aA = 1
	m.StepsLeft = b - 1
	ej = Fn4440(m, aA, R, ax)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == aA {
		bt = R
		bu = aA
		goto m
	}
	bs = ej
	goto aU
aV:
	m.G0 = Q + 16
	bv = bs
	goto l
I:
	ex = m.G1
	if ex == 2 {
		goto aW
	}
	aD = aC
aX:
	eE = m.G1
	eF = m.G1
	if eF == 2 {
		goto aY
	}
	bw = 0
aZ:
	if base.B2i32(eE == 0)|base.B2i32(bw == 0) != 0 {
		goto a0
	}
a1:
	eN = m.G1
	if eN == 0 {
		goto a2
	}
a3:
	eY = m.G1
	if eY == 1 {
		t = aC
		u = O
		v = av
		w = 4
		goto a
	}
	goto J
aW:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	aD = eD
	goto aX
a4:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + bx
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = aD
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + bx
	goto a3
aY:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bw = eL
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2486(m, aD, 6, 10)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto a4
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7150(m *base.Module) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[15]))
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
	bE = Fn4028(m, k, z)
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
	bI = Fn4027(m, k, 0)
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
	S = 16938433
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
	co = Fn5912(m, 120)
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
	Fn5799(m, g, Y, S, D)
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
	cH = Fn5880(m, E)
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
func Fn7233(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aK, aL, aM, aN, aO, i, aP, aQ, aR, aS, aT, o, Y, Z, p int32
	var aa, aU, aV, aW, aX, aY, aZ, a0, j, a1, a2, K, ab, ac, a3, a4 int32
	var ad, ae, a5, q, r, s, a6, af, a7, a8, a9, ba, bb, t, bc, bd int32
	var be, bf, u, L, N, O, bg, bh, bi, bj, bk, bl, bm, bn, ag, bo int32
	var bp, ah, bq, br, bs, bt, bu, bv, bw, v, bx, by, bz, ai, bA, d int32
	var bB, w, bC, bD, bE, bF, bG, x, bH, bI, bJ, bK, c, f, k, aj int32
	var bL, bM, bN, bO, bP, bQ, bR, P, bS, g, bT, bU, ak, al, am, y int32
	var z, bV, Q, an, bW, ao, bX, bY, bZ, ap, b0, aq, A, B, b1, b2 int32
	var R, b3, ar, b4, b5, as, at, au, av, b6, b7, b8, b9, ca, cb, C int32
	var cc, cd, ce, aw, ax, cf, e, cg, ay, az, aA, aB, ch, S, aC, D int32
	var ci, cj, ck, aD, cl, cm, cn, co, cp, T, cq, cr, cs, U, E, aE int32
	var ct, cu, cv, cw, cx, cy, cz, V, cA, cB, aF, cC, cD, F, W, cE int32
	var aG, cF, cG, l, cH, aH, cI, cJ, aI, aJ, cK, cL, cM, cN, cO, cP int32
	var X, cQ, cR, cS, cT, cU, G, H, I, J, cV, cW, cX, cY, cZ, c0 int32
	var n, c1, c2, c3 int32
	h = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	o = l0
	Y = h
	Z = h
	p = h
	aa = h
j:
	aU = m.G1
	if aU == 2 {
		goto k
	}
	j = h
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	q = Y
	r = Z
	s = aa
n:
	a6 = m.G1
	af = 0
	if base.B2i32(a6 == af)|base.B2i32(j == af) != 0 {
		goto o
	}
	d = o
p:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	e = q
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	D = p
t:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = aP
	Y = aT
	Z = aQ
	p = aR
	aa = aS
	goto j
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = J
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	m.StepsLeft = b
	return 0
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	j = a0
	goto l
m:
	a2 = m.G0
	K = a2 - 16
	m.G0 = K
	ab = *(*int32)(unsafe.Add(a, _consts[48]))
	if ab != 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ac
	a3 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	ad = a4
A:
	ae = ad + 328
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = ae
	r = K
	s = a5
	goto n
z:
	ad = ab
	goto A
o:
	a7 = m.G1
	if a7 == 2 {
		goto B
	}
	u = s
	L = o
	N = 18012304
	O = 264
C:
	bg = m.G1
	bh = m.G1
	if bh == 2 {
		goto D
	}
	ag = 0
E:
	if base.B2i32(bg == 0)|base.B2i32(ag == 0) != 0 {
		goto F
	}
	ah = u
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bA = m.G1
	if bA == 1 {
		G = o
		H = q
		I = p
		J = 0
		goto a
	}
	d = ai
	goto p
B:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bc
	L = bd
	N = bf
	O = be
	goto C
I:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = N
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	ai = 0
	goto c
D:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ag = bn
	goto E
F:
	m.StepsLeft = b - 1
	bo = Fn2826(m, u, L, O, N)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto I
	}
	ah = bo
	goto G
H:
	ai = ah
	goto c
q:
	w = 0
	bC = m.G1
	if bC == 2 {
		goto J
	}
	c = d
	f = 18012304
	k = w
	aj = w
K:
	bL = m.G1
	if bL == 2 {
		goto L
	}
	P = w
M:
	bS = m.G1
	if bS != 0 {
		goto N
	}
	g = base.B2i32(c == 0)
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	am = w
	y = k
	z = g
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
S:
	bW = m.G1
	ao = 0
	if base.B2i32(bW == ao)|base.B2i32(P == ao) != 0 {
		goto T
	}
U:
	bY = m.G1
	if bY == 0 {
		goto V
	}
W:
	bZ = m.G1
	if bZ == 0 {
		goto X
	}
	A = y
	B = z
b:
	b1 = m.G1
	if b1 == 0 {
		goto Y
	}
	R = f
Z:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(P == 1) != 0 {
		goto aa
	}
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = 1
	cf = m.G1
	if cf == ax {
		G = d
		H = q
		I = p
		J = ax
		goto a
	}
	e = aw
	goto r
J:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = bH
	f = bI
	k = bK
	aj = bJ
	goto K
e:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = av
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = at
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aw = 0
	goto d
L:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	P = bR
	goto M
N:
	g = aj
	goto O
P:
	if g != 0 {
		A = k
		B = g
		goto b
	}
	if c&3 != 0 {
		A = k
		B = g
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&31 != 12 {
		A = k
		B = g
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+16)))
	al = ak & -2
	am = al
	y = ak
	z = al
	goto Q
R:
	Q = am
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == Q {
		goto W
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if an != 0 {
		Q = an
		goto ad
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn2371(m, z, f)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		as = f
		at = y
		au = z
		av = 0
		goto e
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ap = c + 20
	if y&1 != 0 {
		goto ae
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = b0
af:
	aw = aq
	goto d
ae:
	aq = ap
	goto af
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	R = b2
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2372(m, c, R)
	a = m.M
	b = m.StepsLeft
	ar = 1
	b4 = m.G1
	if b4 == ar {
		as = R
		at = A
		au = B
		av = ar
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ay = *(*int32)(unsafe.Add(a, _consts[48]))
	if ay != 0 {
		S = ay
		goto f
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if aB == az {
		S = az
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	S = ch
f:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = S
	aC = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aC
	D = aC
	goto t
u:
	m.StepsLeft = b - 1
	Fn7232(m, e, d, D)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		G = d
		H = e
		I = D
		J = 2
		goto a
	}
	goto v
w:
	aD = 0
	cl = m.G1
	if cl == 2 {
		goto ag
	}
	U = e
	E = s
	aE = aD
ah:
	ct = m.G1
	if ct == 2 {
		goto ai
	}
	V = aD
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
	F = U
	W = aE
al:
	cE = m.G1
	aG = 0
	if base.B2i32(cE == aG)|base.B2i32(V == aG) != 0 {
		goto am
	}
	l = E
an:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(V == 1) != 0 {
		goto ao
	}
ap:
	cJ = m.G1
	if cJ == 0 {
		goto aq
	}
g:
	cT = m.G1
	if cT == 1 {
		G = d
		H = e
		I = D
		J = 3
		goto a
	}
	goto x
ag:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 12
	cp = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	cr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = cq
	E = cs
	aE = cr
	goto ah
h:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aJ
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(X))) = F
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	goto g
ai:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	V = cz
	goto aj
ak:
	cB = *(*int32)(unsafe.Add(a, _consts[82]))
	aF = 24
	cC = *(*int32)(unsafe.Add(a, uint32(U+aF)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+aF)))
	F = cD
	W = cB
	goto al
am:
	m.StepsLeft = b - 1
	cF = Fn2824(m, E, W)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aI = E
		aJ = 0
		goto h
	}
	l = cF
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2829(m, l)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cI = m.G1
	if cI == aH {
		aI = l
		aJ = aH
		goto h
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = l
	*(*int32)(unsafe.Add(a, uint32(l+20))) = F
	goto g
y:
	m.G0 = r + 16
	m.StepsLeft = b
	return d
}
func Fn7296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, V, W, r, X, d, s, Y, Z, k, e, t int32
	var f, c, u, aa, v, w, l, g, x, h, i, ab, n, ac, y, ad int32
	var z, ae, j, A, B, C, o, p, D, af, E, F, ag, ah, G, H int32
	var ai, aj, ak, al, am, an, ao, I, ap, aq, ar, as, at, au, av, J int32
	var aw, ax, K, L, q, ay, N, O, az, aA, aB, aC, aD, aE, aF, P int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	Q = m.G1
	if Q == 2 {
		goto b
	}
	r = 0
c:
	X = m.G1
	if X == 0 {
		goto d
	}
e:
	ah = m.G1
	G = 0
	if base.B2i32(ah == G)|base.B2i32(r == G) != 0 {
		goto f
	}
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	m.StepsLeft = b
	return
i:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	m.StepsLeft = b
	return
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	r = W
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&8192 != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+20)))
	Z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	k = Y
	e = Z
k:
	t = l1 + 4
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	c = e - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = f + c
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if uint32(u) <= uint32(aa+e<<2+28) {
		goto e
	}
	if c <= 0 {
		goto a
	}
	v = 3
	w = c & v
	if uint32(v) <= uint32(e-2) {
		goto l
	}
	A = 0
	B = f
m:
	C = 2
	o = B<<(uint(C)%32) + l2
	p = k + A<<(uint(C)%32)
	D = w
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	E = 4
	F = D - 1
	if F != 0 {
		o = o + E
		p = p + E
		D = F
		goto n
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag & -2
	m.StepsLeft = b
	return
j:
	k = d + 12
	e = int32(uint32(s)>>15) & 127
	goto k
l:
	l = 0
	g = l
	x = l
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = g + (l2 + f<<2)
	i = g + k
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	n = 4
	ac = *(*int32)(unsafe.Add(a, uint32(i+n)))
	*(*int32)(unsafe.Add(a, uint32(h+n))) = ac
	y = 8
	ad = *(*int32)(unsafe.Add(a, uint32(i+y)))
	*(*int32)(unsafe.Add(a, uint32(h+y))) = ad
	z = 12
	ae = *(*int32)(unsafe.Add(a, uint32(i+z)))
	*(*int32)(unsafe.Add(a, uint32(h+z))) = ae
	j = x - n
	if l-c&2147483644 != j {
		g = g + 16
		x = j
		goto o
	}
	if w == 0 {
		goto a
	}
	A = 0 - j
	B = f - j
	goto m
f:
	H = 0
	ai = m.G1
	if ai == 2 {
		goto p
	}
	I = H
q:
	ap = m.G1
	if ap == 2 {
		goto r
	}
	J = H
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	q = I
u:
	ay = m.G1
	N = 0
	if base.B2i32(ay == N)|base.B2i32(J == N) != 0 {
		goto v
	}
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
y:
	aL = m.G1
	if aL == 1 {
		goto i
	}
	goto g
p:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	I = ao
	goto q
z:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + P
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = q
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + P
	goto y
r:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	J = av
	goto s
t:
	ax = m.G0
	K = ax - 16
	m.G0 = K
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = L
	q = L
	goto u
v:
	O = 1
	m.StepsLeft = b - 1
	Fn6950(m, q, O)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == O {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, I, J, K, L, N, b, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, g, h, d, i, v, w, x, y, z, A, B int32
	var C, D, E, ac, ad, ae, af, ag, ah, ai, F, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, j, k, l, n, o, p, q, r, s int32
	var t, u, av, G, aw, ax, H, ay, az, aA, aB, aC, aD, aE, c, aF int32
	var aG, aH int32
	e = 0
	I = m.G1
	if I == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	v = e
	w = e
	x = e
	y = e
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
b:
	ac = m.G1
	if ac == 2 {
		goto c
	}
	F = e
d:
	aj = m.G1
	if aj == 0 {
		goto e
	}
	j = d
	k = v
	l = w
	n = x
	o = y
	p = z
	q = A
	r = B
	s = C
	t = D
	u = E
f:
	av = m.G1
	G = 0
	if base.B2i32(av == G)|base.B2i32(F == G) != 0 {
		goto g
	}
	H = g
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 56
	N = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g = O
	h = P
	d = Q
	i = R
	v = ab
	w = S
	x = T
	y = U
	z = V
	A = W
	B = X
	C = Y
	D = Z
	E = aa
	goto b
j:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aE)))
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 56
	m.StepsLeft = f
	return 0
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	F = ai
	goto d
e:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	an = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aq = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+28)))
	as = *(*int32)(unsafe.Add(a, uint32(d+32)))
	at = *(*int32)(unsafe.Add(a, uint32(d+36)))
	au = *(*int32)(unsafe.Add(a, uint32(d+40)))
	j = au
	k = at
	l = ak
	n = al
	o = am
	p = an
	q = ao
	r = ap
	s = aq
	t = ar
	u = as
	goto f
g:
	m.StepsLeft = f - 1
	aw = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, s, t, u, k, j)
	a = m.M
	f = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto j
	}
	H = aw
	goto h
i:
	m.StepsLeft = f
	return H
}
func Fn7455(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bb, bc, bd, be, bf, E, bg, bh, bi, c, ai, F, bj, bk, bl int32
	var bm, bn, bo, bp, r, bq, br, G, bs, aj, bt, bu, ak, al, am, bv int32
	var bw, an, s, bx, by, ao, H, f, I, t, bz, ap, bA, g, aq, bB int32
	var ar, bC, as, at, d, bD, au, bE, av, bF, bG, bH, bI, bJ, bK, bL int32
	var J, bM, bN, bO, bP, bQ, bR, bS, aw, bT, bU, K, ax, u, bV, ay int32
	var bW, bX, az, bY, bZ, b0, b1, b2, b3, aA, b4, b5, b6, b7, b8, L int32
	var b9, N, ca, v, cb, w, cc, cd, ce, cf, cg, O, ch, ci, cj, j int32
	var aB, aC, ck, cl, cm, cn, co, cp, cq, P, cr, cs, ct, x, Q, cu int32
	var y, cv, cw, cx, h, i, k, aD, cy, cz, cA, aE, l, aF, cB, z int32
	var cC, aG, cD, cE, R, cF, aH, S, cG, cH, aI, cI, aJ, n, cJ, cK int32
	var aK, T, cL, cM, aL, A, cN, aM, aN, aO, cO, cP, cQ, cR, cS, cT int32
	var U, cU, cV, cW, aP, aQ, cX, V, cY, aR, aS, cZ, aT, B, W, c0 int32
	var aU, aV, aW, o, aX, c1, aY, aZ, a0, X, c2, Y, c3, c4, c5, c6 int32
	var c7, Z, c8, c9, da, p, a1, a2, db, dc, dd, de, df, dg, dh, a3 int32
	var di, a4, dj, C, D, dk, a5, aa, dl, dm, e, dn, ab, a6, do, a7 int32
	var a8, dp, dq, dr, ds, dt, du, ac, dv, dw, dx, a9, dy, ba, dz, ad int32
	var ae, af, ag, dA, dB, dC, dD, dE, dF, ah, dG, dH, dI int32
	q = 0
	bb = m.G1
	if bb == 2 {
		goto j
	}
	c = l0
	ai = q
	F = q
k:
	bj = m.G1
	if bj == 2 {
		goto l
	}
	r = q
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	G = ai
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	f = G
	I = q
	t = F
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	at = I
	d = t
s:
	bD = m.G1
	if at != 0 {
		goto t
	}
	au = 1
u:
	if au != 0 {
		goto v
	}
	v = f
w:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(r == 1) != 0 {
		goto x
	}
	V = v
y:
	cY = m.G1
	if cY == 0 {
		B = V
		W = d
		goto d
	}
	aR = V
	aS = d
z:
	cZ = m.G1
	if cZ == 0 {
		goto A
	}
	aT = aR
B:
	B = aT
	W = aS
d:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	aV = c
D:
	aW = aV
	o = B
	aX = W
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
	X = aW
G:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(r == 2) != 0 {
		goto H
	}
	ba = X
I:
	dz = m.G1
	if dz == 0 {
		goto J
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
	E = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	bh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c = bg
	ai = bh
	F = bi
	goto k
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = ag
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = af
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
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
	r = bp
	goto m
n:
	br = *(*int32)(unsafe.Add(a, uint32(c+40)))
	G = base.B2i32(br == 10)
	goto o
p:
	if G == 0 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(c+ak)))
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	bw = *(*int32)(unsafe.Add(a, uint32(al+ak)))
	an = bv + bw<<2
	if uint32(am) < uint32(an) {
		goto L
	}
M:
	H = 0
N:
	f = H
	I = bu
	t = base.B2i32(H == 0)
	goto q
K:
	aj = c + 36
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	aW = aj
	o = bt
	aX = F
	goto E
L:
	s = am
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s+16)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if by&128 == 0 {
		goto P
	}
	ao = s + 28
	if uint32(ao) < uint32(an) {
		s = ao
		goto O
	}
	goto M
P:
	H = s
	goto N
r:
	if t != 0 {
		aR = f
		aS = t
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	g = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if g == 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	if aq&31 == 5 {
		as = g
		goto Q
	}
e:
	if aq&8192 != 0 {
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ar = bB
S:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bC
Q:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = as
	at = base.B2i32(I&266 == 0)
	d = ap
	goto s
R:
	ar = g + 12
	goto S
t:
	au = bD
	goto u
v:
	bE = m.G1
	av = 0
	if base.B2i32(bE == av)|base.B2i32(r == av) != 0 {
		goto T
	}
	N = f
U:
	ca = m.G1
	if ca == 0 {
		goto V
	}
	v = N
	goto w
T:
	bF = m.G1
	if bF == 2 {
		goto W
	}
	J = d
X:
	bM = m.G1
	if bM == 2 {
		goto Y
	}
	aw = 0
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	u = J
ab:
	bV = m.G1
	ay = 0
	if base.B2i32(bV == ay)|base.B2i32(aw == ay) != 0 {
		goto ac
	}
	az = u
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b9 = m.G1
	if b9 == 1 {
		ad = c
		ae = f
		af = d
		ag = 0
		goto a
	}
	N = L
	goto U
W:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	J = bL
	goto X
af:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + aA
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = u
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + aA
	L = 0
	goto b
Y:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aw = bS
	goto Z
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = *(*int32)(unsafe.Add(a, uint32(bU+36)))
	if !(0 <= K+1073741824) {
		u = K
		goto ab
	}
	ax = 1
	L = K<<(uint(ax)%32) | ax
	goto b
ac:
	m.StepsLeft = b - 1
	bW = Fn1621(m, u)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto af
	}
	az = bW
	goto ad
ae:
	L = az
	goto b
V:
	B = N >> 1
	W = d
	goto d
x:
	w = 0
	cc = m.G1
	if cc == 2 {
		goto ag
	}
	j = v
	aB = w
	aC = w
ah:
	ck = m.G1
	if ck == 2 {
		goto ai
	}
	P = w
aj:
	cr = m.G1
	if cr == 0 {
		goto ak
	}
	x = aB
	Q = aC
al:
	cu = m.G1
	if cu == 0 {
		goto am
	}
	h = j
	i = x
	k = Q
	aD = w
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	l = i
	aF = aD
ap:
	cB = m.G1
	if cB == 0 {
		goto aq
	}
	z = h
ar:
	cC = m.G1
	aG = 0
	if base.B2i32(cC == aG)|base.B2i32(P == aG) != 0 {
		goto as
	}
	R = l
at:
	cF = m.G1
	if cF == 0 {
		n = R
		goto f
	}
	aH = z
	S = R
au:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(P == 1) != 0 {
		goto av
	}
	aJ = S
aw:
	n = aJ
f:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
	aK = n
ay:
	T = aK
az:
	cL = m.G1
	if cL == 0 {
		goto aA
	}
	aL = T
aB:
	A = aL
c:
	cN = m.G1
	if cN == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = 1
	cX = m.G1
	if cX == aQ {
		ad = c
		ae = v
		af = d
		ag = aQ
		goto a
	}
	V = aP
	goto y
ag:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	j = ch
	aB = ci
	aC = cj
	goto ah
h:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aO
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aM
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = k
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	aP = 0
	goto g
ai:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	P = cq
	goto aj
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	x = 0
	Q = ct & 128
	goto al
am:
	if Q != 0 {
		A = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cv = base.B2i32(y == 0)
	if y == 0 {
		A = x
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(y+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	h = cx
	i = cw
	k = y
	aD = cv
	goto an
ao:
	if h != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(i)))
		l = aE
		aF = base.B2i32(aE == h)
		goto ap
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(i+84))))
	if cz&31 == 0 {
		T = i
		goto az
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i+36)))
	n = cA
	goto f
aq:
	if aF != 0 {
		aH = h
		S = l
		goto au
	}
	z = (h - l) >> 2
	goto ar
as:
	m.StepsLeft = b - 1
	cD = Fn4028(m, k, z)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		aM = z
		aN = l
		aO = 0
		goto h
	}
	R = cD
	goto at
av:
	m.StepsLeft = b - 1
	cH = Fn4027(m, k, 0)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cI = m.G1
	if cI == aI {
		aM = aH
		aN = S
		aO = aI
		goto h
	}
	aJ = cH
	goto aw
ax:
	if n != 0 {
		A = n
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aK = cK
	goto ay
aA:
	cM = *(*int32)(unsafe.Add(a, uint32(T+36)))
	aL = cM
	goto aB
aC:
	aP = A
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 2
	aT = 0
	goto B
C:
	aU = c + 36
	*(*int32)(unsafe.Add(a, uint32(aU))) = B
	aV = aU
	goto D
F:
	aY = 0
	aZ = base.B2i32(o+1073741824 < aY)
	if aZ != aY {
		X = aZ
		goto G
	}
	a0 = 1
	m.StepsLeft = b
	return o<<(uint(a0)%32) | a0
H:
	Y = 0
	c3 = m.G1
	if c3 == 2 {
		goto aD
	}
	p = o
	a1 = Y
	a2 = Y
aE:
	db = m.G1
	if db == 2 {
		goto aF
	}
	a3 = Y
aG:
	di = m.G1
	if di == 0 {
		goto aH
	}
	C = a1
	D = a2
aI:
	dk = m.G1
	a5 = 0
	if base.B2i32(dk == a5)|base.B2i32(a3 == a5) != 0 {
		goto aJ
	}
	e = C
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dy = m.G1
	if dy == 1 {
		ad = X
		ae = o
		af = aX
		ag = 2
		goto a
	}
	ba = a9
	goto I
aD:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	da = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	p = c8
	a1 = c9
	a2 = da
	goto aE
aM:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = p
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = D
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	a9 = 0
	goto i
aF:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a3 = dh
	goto aG
aH:
	a4 = p >> 31
	dj = *(*int32)(unsafe.Add(a, _consts[6]))
	C = dj
	D = a4 ^ p - a4
	goto aI
aJ:
	aa = 1
	m.StepsLeft = b - 1
	dl = Fn1604(m, C, aa, aa)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == aa {
		goto aM
	}
	e = dl
	goto aK
aL:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab&16384 != 0 {
		goto aN
	}
	do = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(do))) = D
	a7 = ab
	a8 = 1
aO:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a8
	if p < 0 {
		goto aP
	}
aQ:
	a9 = e
	goto i
aN:
	a6 = ab&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	a7 = a6
	a8 = D
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 & -8193
	goto aQ
J:
	m.StepsLeft = b
	return ba
}
func Fn7498(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, f, S, T, U, V, W, c, s, g, A int32
	var B, X, Y, Z, aa, ab, ac, ad, l, ae, af, C, d, h, ag, ah int32
	var D, E, F, i, n, ai, t, G, aj, H, ak, al, am, I, an, J int32
	var ao, o, p, ap, aq, K, ar, u, as, at, v, L, j, q, r, au int32
	var av, aw, w, x, y, z, ax, ay, az, aA, aB, aC, k, aD, aE, aF int32
	e = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	A = e
	B = e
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
	d = A
	h = B
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	F = e
	i = g
	n = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	H = 0
	if base.B2i32(aj == H)|base.B2i32(l == H) != 0 {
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
	A = U
	B = V
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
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
	C = af - 16
	m.G0 = C
	d = base.B2i32(c == 0)
	h = C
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
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	F = E
	i = D
	n = E
	goto j
k:
	t = F
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18014580 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if G != 0 {
		t = G
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, n, 18014580)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		w = c
		x = i
		y = n
		z = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if i&1 != 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	J = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	o = h + 12
	p = ao
	goto r
z:
	J = I
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn5818(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	K = 1
	ar = m.G1
	if ar == K {
		w = o
		x = i
		y = p
		z = K
		goto b
	}
	u = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if u != 0 {
		goto B
	}
	v = 10
C:
	if v == 10 {
		goto D
	}
	L = v
E:
	m.StepsLeft = b
	return L
B:
	v = at
	goto C
D:
	L = 2
	goto E
v:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16823213)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		w = j
		x = q
		y = r
		z = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, f, S, T, U, V, W, c, s, g, A int32
	var B, X, Y, Z, aa, ab, ac, ad, l, ae, af, C, d, h, ag, ah int32
	var D, E, F, i, n, ai, t, G, aj, H, ak, al, am, I, an, J int32
	var ao, o, p, ap, aq, K, ar, u, as, at, v, L, j, q, r, au int32
	var av, aw, w, x, y, z, ax, ay, az, aA, aB, aC, k, aD, aE, aF int32
	e = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	A = e
	B = e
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
	d = A
	h = B
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	F = e
	i = g
	n = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	H = 0
	if base.B2i32(aj == H)|base.B2i32(l == H) != 0 {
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
	A = U
	B = V
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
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
	C = af - 16
	m.G0 = C
	d = base.B2i32(c == 0)
	h = C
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
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	F = E
	i = D
	n = E
	goto j
k:
	t = F
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18014652 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if G != 0 {
		t = G
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, n, 18014652)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		w = c
		x = i
		y = n
		z = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if i&1 != 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	J = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	o = h + 12
	p = ao
	goto r
z:
	J = I
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn5818(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	K = 1
	ar = m.G1
	if ar == K {
		w = o
		x = i
		y = p
		z = K
		goto b
	}
	u = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if u != 0 {
		goto B
	}
	v = 10
C:
	if v == 10 {
		goto D
	}
	L = v
E:
	m.StepsLeft = b
	return L
B:
	v = at
	goto C
D:
	L = 2
	goto E
v:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16823129)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		w = j
		x = q
		y = r
		z = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7540(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ao, ap, aq, ar, as, c, at, au, av, aw, ax, ay, az, aA, d int32
	var h, T, p, q, x, j, k, aB, aC, aD, aE, aF, aG, aH, y, aI int32
	var n, aJ, r, U, V, i, s, e, l, aK, aL, W, z, t, A, X int32
	var Y, aM, o, u, v, aN, Z, aO, aP, B, aQ, w, C, D, E, aR int32
	var F, G, H, I, J, K, aS, L, N, O, P, Q, R, aT, aa, aU int32
	var aV, aW, aX, aY, aZ, a0, ab, a1, a2, a3, a4, a5, a6, a7, ac, a8 int32
	var a9, S, ba, ad, ae, bb, bc, bd, be, bf, bg, bh, bi, af, bj, bk int32
	var bl, bm, bn, ag, bo, bp, ah, ai, aj, ak, al, am, an, bq, br, bs int32
	var bt, bu, bv, f, bw, bx, by int32
	_ = bb
	g = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	d = l0
	h = l1
	T = g
	p = g
	q = g
	x = g
	j = g
	k = g
e:
	aB = m.G1
	if aB == 2 {
		goto f
	}
	y = g
g:
	aI = m.G1
	if aI != 0 {
		goto h
	}
	n = base.B2i32(h == 0)
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	i = n
	s = p
	e = q
	l = x
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	o = s
	u = j
	v = k
m:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(y == Z) != 0 {
		goto n
	}
	B = i
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
q:
	w = B
	C = o
	D = u
	E = v
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
t:
	F = w
	G = C
	H = e
	I = l
	J = D
	K = E
a:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	L = F
	N = G
	O = H
	P = I
	Q = J
	R = K
b:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(y == 1) != 0 {
		goto v
	}
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	m.StepsLeft = b
	return
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 32
	as = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = at
	h = aA
	T = au
	p = av
	q = aw
	x = ax
	j = ay
	k = az
	goto e
c:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = an
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = am
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 32
	m.StepsLeft = b
	return
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	y = aH
	goto g
h:
	n = T
	goto i
j:
	if n != 0 {
		F = n
		G = p
		H = q
		I = x
		J = j
		K = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(r^-1) < uint32(h) {
		L = n
		N = p
		O = q
		P = r
		Q = j
		R = k
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	V = h + r
	i = U
	s = base.B2i32(uint32(U) < uint32(V))
	e = V
	l = r
	goto k
l:
	if s == 0 {
		goto y
	}
	W = 1
	if uint32(i) <= uint32(W) {
		goto z
	}
	z = i
A:
	if 2 <= uint32(e) {
		goto B
	}
	X = z
C:
	Y = d + 8
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = X
	u = aM
	v = Y
	goto m
y:
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	w = aL
	C = s
	D = j
	E = k
	goto r
z:
	z = W
	goto A
B:
	t = z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t < 0 {
		L = i
		N = t
		O = e
		P = l
		Q = j
		R = k
		goto b
	}
	A = t << 1
	if uint32(A) < uint32(e) {
		t = A
		goto D
	}
	X = A
	goto C
n:
	m.StepsLeft = b - 1
	aO = Fn2962(m, u, o, i)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		ah = i
		ai = o
		aj = e
		ak = l
		al = u
		am = v
		an = 0
		goto c
	}
	B = aO
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = o
	*(*int32)(unsafe.Add(a, uint32(v))) = B
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if h == 0 {
		F = w
		G = C
		H = e
		I = l
		J = D
		K = E
		goto a
	}
	base.MemoryFill(m, w+l, int32(0), h)
	goto t
u:
	m.StepsLeft = b
	return
v:
	aa = 0
	aU = m.G1
	if aU == 2 {
		goto E
	}
	ab = aa
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	ac = aa
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	S = ab
J:
	ba = m.G1
	ad = 0
	if base.B2i32(ba == ad)|base.B2i32(ac == ad) != 0 {
		goto K
	}
L:
	bd = m.G1
	if bd == 0 {
		goto M
	}
N:
	ag = 1
	bo = m.G1
	if bo == ag {
		ah = L
		ai = N
		aj = O
		ak = P
		al = Q
		am = R
		an = ag
		goto c
	}
	goto w
E:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ab = a0
	goto F
O:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + af
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = S
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + af
	goto N
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ac = a7
	goto H
I:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = a9
	goto J
K:
	ae = 1
	m.StepsLeft = b - 1
	bb = Fn8174(m, 16965872, 33, ae, S)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == ae {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, h, j, k, l, n, o, p, q, t, r, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, i, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar, as int64
	g = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	t = g
	r = g
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = g
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = g
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = G
	j = Q
	k = I
	l = J
	n = K
	o = L
	p = N
	q = O
	t = P
	r = H
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	i = (-12 - y) & 3
	if uint32(x) < uint32(i) {
		goto a
	}
	if !(uint32(x-i) < 48) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = i + s + 48
		b = i + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn7533(m, h, 48, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(r)
	af = 25
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	m.StepsLeft = f
	return b
}
func Fn7624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, h, j, k, l, n, o, p, t, q, r, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, i, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar, as int64
	g = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	t = g
	q = g
	r = g
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = g
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = g
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = G
	j = Q
	k = I
	l = K
	n = L
	o = N
	p = O
	t = P
	q = J
	r = H
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	i = (-12 - y) & 3
	if uint32(x) < uint32(i) {
		goto a
	}
	if !(uint32(x-i) < 48) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = i + s + 48
		b = i + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn7533(m, h, 48, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(r)
	af = 67
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	m.StepsLeft = f
	return b
}
func Fn7632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, g, j, k, l, n, o, p, q, r, t, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, h, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar int64
	i = 0
	B = m.G1
	if B == 2 {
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
	r = l8
	t = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = i
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	j = Q
	k = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
	t = P
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if !(uint32(x-h) < 44) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + s + 44
		b = h + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn7533(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 99
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn7647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, g, j, k, l, n, o, p, q, r, t, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, h, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar, as int64
	i = 0
	B = m.G1
	if B == 2 {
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
	r = l8
	t = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = i
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	j = Q
	k = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
	t = P
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if !(uint32(x-h) < 48) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + s + 48
		b = h + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn7533(m, g, 48, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 148
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	m.StepsLeft = f
	return b
}
func Fn7648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, g, j, k, l, n, o, p, q, r, t, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, h, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar, as int64
	i = 0
	B = m.G1
	if B == 2 {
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
	r = l8
	t = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = i
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	j = Q
	k = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
	t = P
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if !(uint32(x-h) < 48) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + s + 48
		b = h + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn7533(m, g, 48, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 150
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	m.StepsLeft = f
	return b
}
func Fn7975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, R, S, T, U, V, d, W, X, Y, Z, aa, ab, f, n, g int32
	var x, y, z, ac, ad, ae, af, ag, ah, ai, o, aj, ak, A, al, h int32
	var q, i, am, B, an, C, ao, ap, r, aq, j, ar, as, s, at, au int32
	var t, av, D, aw, ax, ay, az, aA, aB, aC, c, aD, aE, aF, aG, aH int32
	var aI, aJ, E, aK, F, aL, aM, aN, G, aO, aP, H, I, aQ, aR, aS int32
	var aT, aU, aV, J, aW, aX, aY, aZ, a0, K, a1, k, a2, L, a3, a4 int32
	var N, O, P, p, a5, Q, u, v, w, a6, a7, a8, a9, ba, bb, e int32
	var bc, bd, be int32
	l = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	f = l0
	n = l1
	g = l2
	x = l
	y = l
	z = l
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	o = l
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	h = x
	q = y
	i = z
i:
	am = m.G1
	if h != 0 {
		goto j
	}
	B = 1
k:
	if B != 0 {
		goto l
	}
	j = h
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
o:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	t = g
q:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(o == 2) != 0 {
		goto r
	}
	k = j
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	f = W
	n = ab
	g = X
	x = Y
	y = Z
	z = aa
	goto e
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = w
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 24
	m.StepsLeft = b
	return 0
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	o = ai
	goto g
h:
	ak = m.G0
	A = ak - 16
	m.G0 = A
	al = *(*int32)(unsafe.Add(a, _consts[83]))
	h = al
	q = 0
	i = A
	goto i
j:
	B = am
	goto k
l:
	an = m.G1
	C = 0
	if base.B2i32(an == C)|base.B2i32(o == C) != 0 {
		goto u
	}
	r = h
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
x:
	j = r
	goto m
u:
	m.StepsLeft = b - 1
	ao = Fn6292(m, 16798029, 4)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		u = g
		v = h
		w = 0
		goto a
	}
	r = ao
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[83])) = r
	goto x
n:
	*(*int32)(unsafe.Add(a, uint32(i))) = n<<1 - 11
	goto o
p:
	s = 1
	m.StepsLeft = b - 1
	at = Fn6978(m, g, j, s, i)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == s {
		u = g
		v = j
		w = s
		goto a
	}
	t = at
	goto q
r:
	D = 0
	aw = m.G1
	if aw == 2 {
		goto y
	}
	c = t
z:
	aD = m.G1
	if aD == 2 {
		goto A
	}
	E = D
B:
	aK = m.G1
	if aK != 0 {
		goto C
	}
	F = base.B2i32(c == 0)
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
F:
	aN = m.G1
	G = 0
	if base.B2i32(aN == G)|base.B2i32(E == G) != 0 {
		goto G
	}
	H = c
H:
	I = H
I:
	aQ = m.G1
	if aQ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a1 = m.G1
	if a1 == 1 {
		u = t
		v = j
		w = 2
		goto a
	}
	k = K
	goto s
y:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	c = aC
	goto z
K:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + J
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = c
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + J
	K = 0
	goto b
A:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	E = aJ
	goto B
C:
	F = D
	goto D
E:
	if F != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&31 == 5 {
		I = c
		goto I
	}
c:
	goto F
G:
	m.StepsLeft = b - 1
	aO = Fn4449(m, c, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto K
	}
	H = aO
	goto H
J:
	K = I
	goto b
t:
	if k != 2 {
		goto L
	}
	Q = q
M:
	m.G0 = i + 16
	m.StepsLeft = b
	return Q
L:
	L = k + 16
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if a3&32 != 0 {
		goto N
	}
	N = L
O:
	O = n - 1
	P = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if uint32(P) < uint32(O) {
		goto P
	}
	p = O
Q:
	if p != 0 {
		goto R
	}
S:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(a5)
	Q = f
	goto M
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	N = a4
	goto O
P:
	p = P
	goto Q
R:
	base.MemoryCopy(m, f, N, p)
	goto S
}
func Fn8096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ai, aj, ak, al, am, q, an, ao, ap, r, s, t, aq, u, ar int32
	var as, at, au, av, aw, ax, ay, F, az, aA, G, e, aB, H, aC, v int32
	var h, i, I, J, c, aD, l, aE, n, aF, K, o, aG, w, f, L int32
	var N, O, P, x, Q, R, S, y, T, U, aH, j, d, V, z, A int32
	var W, aI, aJ, X, B, Y, Z, p, aK, aa, ab, aL, ac, ad, aM, g int32
	var k, ae, af, C, ag, ah, aN, aO, aP, aQ, aR, aS, D, aT, aU, aV int32
	E = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	r = l0
	s = l1
	t = l2
f:
	aq = m.G1
	if aq != 0 {
		goto g
	}
	u = r - 1
h:
	ar = m.G1
	as = m.G1
	if as == 2 {
		goto i
	}
	F = E
j:
	if base.B2i32(ar == 0)|base.B2i32(F == 0) != 0 {
		goto k
	}
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = an
	s = ao
	t = ap
	goto f
n:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = u
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	m.StepsLeft = b
	return 0
g:
	u = r
	goto h
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	F = ay
	goto j
k:
	m.StepsLeft = b - 1
	Fn8094(m)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto n
	}
	goto l
m:
	G = u
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = G + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aB == 47 {
		G = e
		goto o
	}
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	if H != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[53])) = 44
	m.StepsLeft = b
	return -1
r:
	af = e + k - 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = af + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ag == 47 {
		af = C
		goto s
	}
	if ag != 0 {
		goto t
	}
	ah = 16928794
u:
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	m.StepsLeft = b
	return g
p:
	aC = *(*int32)(unsafe.Add(a, _consts[85]))
	v = H
	h = -1
	i = E
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 3
	J = aC + v<<(uint(I)%32)
	c = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if c&I == 0 {
		f = c
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aD == 0 {
		goto w
	}
	l = c + 1
	if l&3 == 0 {
		f = l
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aE == 0 {
		j = l
		goto b
	}
	n = c + 2
	if n&3 == 0 {
		f = n
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aF == 0 {
		j = n
		goto b
	}
	K = 3
	o = c + K
	if o&K == 0 {
		f = o
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aG == 0 {
		j = o
		goto b
	}
	w = c + 4
	if w&3 != 0 {
		j = w
		goto b
	}
	f = w
a:
	L = f - 5
	N = f - 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	x = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = x
		goto x
	}
	S = P
	y = x
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aH != 0 {
		S = U
		y = y + T
		goto y
	}
	j = U
b:
	d = j - c
z:
	if base.B2i32(h != -1)&base.B2i32(uint32(d) <= uint32(i)) != 0 {
		g = h
		k = i
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(d == 0)&base.B2i32(V != 47) != 0 {
		goto d
	}
	if d != 0 {
		goto A
	}
B:
	Z = 0
C:
	if Z != 0 {
		g = h
		k = i
		goto c
	}
	if d != 0 {
		goto D
	}
	ac = V
E:
	ad = ac & 255
	if ad == 47 {
		goto d
	}
	if ad != 0 {
		g = h
		k = i
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	aM = *(*int32)(unsafe.Add(a, uint32(J-4)))
	g = aM
	k = d
c:
	ae = v - 1
	if ae != 0 {
		v = ae
		h = g
		i = k
		goto v
	}
	if g != -1 {
		goto r
	}
	goto q
w:
	d = 0
	goto z
A:
	z = e
	A = c
	W = d
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	X = aI - aJ
	if X != 0 {
		Z = X
		goto C
	}
	B = 1
	Y = W - B
	if Y != 0 {
		z = z + B
		A = A + B
		W = Y
		goto F
	}
	goto B
D:
	p = d
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p+(c-1)))))
	if aK != 47 {
		ab = p
		goto H
	}
	aa = p - 1
	if aa != 0 {
		p = aa
		goto G
	}
	ab = 0
H:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e+ab))))
	ac = aL
	goto E
t:
	ah = C
	goto u
}
func Fn8104(m *base.Module, l0 int64, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, u, d, v, W, e, j, w, X, f, k, x, Y, g, y, b int32
	var z, l, A, B, C, n, D, h, E, Z, o, F, G, H, I, J int32
	var i, aa, K, L, ab, N, p int32
	var O, P, Q, q, R, r, S, T, s, U, V int64
	t = -1
	if uint64(l0-67908586878892801) < 18310926899920143615 {
		p = t
	} else {
		O = l0 - 951868800
		P = 86400
		Q = base.I64_div_s(O, P)
		q = O - Q*P
		R = 63
		r = q>>(uint(R)%64) + Q
		S = 146097
		T = base.I64_div_s(r, S)
		s = r - T*S
		u = base.I32_wrap_i64(s)
		if s < 0 {
			d = u + 146097
		} else {
			d = u
		}
		v = 36524
		W = base.I32_div_u_s(d, v)
		if uint32(d-146096) < uint32(v) {
			e = 3
		} else {
			e = W
		}
		j = e*-36524 + d
		w = 1461
		X = base.I32_div_s(j, w)
		if uint32(j-36525) < uint32(w) {
			f = 24
		} else {
			f = X
		}
		k = f*-1461 + j
		x = 365
		Y = base.I32_div_s(k, x)
		if uint32(k-1460) < uint32(x) {
			g = 3
		} else {
			g = Y
		}
		y = 31
		U = base.I64_rem_s(r+3, int64(7))
		b = g*-365 + k
		z = 0
		if y <= b {
			l = z
			A = b
			B = y
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				C = l + 1
				n = A - B
				D = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[86]))))
				if D <= n {
					l = C
					A = n
					B = D
					continue
				}
				break
				break
			}
			h = C
			E = n
		} else {
			h = z
			E = b
		}
		Z = base.B2i32(9 < uint32(h))
		V = (s>>(uint(R)%64)+T)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(Z)
		if uint64(V-2147483548) < 18446744069414584320 {
			p = t
		} else {
			o = 0
			F = 306
			if b < F {
				G = b + base.B2i32(g == o)&(base.B2i32(e == o)|base.B2i32(f != o)) + 59
			} else {
				G = b - F
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = G
			H = base.I32_wrap_i64(U)
			if U < 0 {
				I = H + 7
			} else {
				I = H
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = I
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = E + 1
			J = base.I32_wrap_i64(q)
			if q < 0 {
				i = J + 86400
			} else {
				i = J
			}
			aa = base.I32_div_u_s(i, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(V) + 100
			K = 60
			L = base.I32_div_u_s(i, K)
			ab = base.I32_rem_u_s(L, K)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
			if 9 < uint32(h) {
				N = -10
			} else {
				N = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = N + h
			*(*int32)(unsafe.Add(a, uint32(l1))) = i - L*60
			p = 0
		}
	}
	m.StepsLeft = c
	return p
}
func Fn8125(m *base.Module, l0 float64) float64 {
	o := m.M
	var h int64
	var d, e, i int32
	var c, a, f, b, j, k, p, q, l, n, g float64
	h = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1141899264 <= uint32(d) {
		goto c
	}
	if uint32(d) <= 1071382527 {
		goto d
	}
	c = base.F64_abs(l0)
	if uint32(d) <= 1072889855 {
		goto e
	}
	if uint32(d) <= 1073971199 {
		goto f
	}
	a = base.F64_div(float64(-1), c)
	e = 3
a:
	f = base.F64_mul(a, a)
	b = base.F64_mul(f, f)
	j = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	k = base.F64_mul(f, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(d) <= 1071382527 {
		goto g
	}
	i = e << 3
	p = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[87])))
	q = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[88])))
	l = base.F64_sub(p, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(j, k)), q), a))
	if h < 0 {
		goto h
	}
	n = l
i:
	g = n
b:
	return g
c:
	if base.F64_ne(l0, l0) != 0 {
		g = l0
		goto b
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
d:
	if 1044381696 <= uint32(d) {
		a = l0
		e = -1
		goto a
	}
	g = l0
	goto b
e:
	if !(uint32(d) <= 1072037887) {
		a = base.F64_div(base.F64_add(c, float64(-1)), base.F64_add(c, float64(1)))
		e = 1
		goto a
	}
	a = base.F64_div(base.F64_add(base.F64_add(c, c), float64(-1)), base.F64_add(c, float64(2)))
	e = 0
	goto a
f:
	a = base.F64_div(base.F64_add(c, float64(-1.5)), base.F64_add(base.F64_mul(c, float64(1.5)), float64(1)))
	e = 2
	goto a
g:
	return base.F64_sub(a, base.F64_mul(a, base.F64_add(j, k)))
h:
	n = base.F64_neg(l)
	goto i
}
func Fn8139(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	var c, h, b, v, w, x, y, i, z, A, B, j, k, l, C, D int64
	var n, o, d, p, E, q, F int64
	var G, r, H, I, J, K, s, e, L, M, N, t, f, O, P, u int32
	var Q, R, g int32
	var S, T float64
	c = base.I64_reinterpret_f64(l1)
	h = c << 1
	if h == 0 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	b = base.I64_reinterpret_f64(l0)
	G = 2047
	r = base.I32_wrap_i64(int64(uint64(b)>>52)) & G
	if r != G {
		goto d
	}
a:
	S = base.F64_mul(l0, l1)
	m.StepsLeft = a
	return base.F64_div(S, S)
d:
	v = b << 1
	if uint64(v) <= uint64(h) {
		goto e
	}
	H = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if r == 0 {
		goto f
	}
	e = r
	i = b&4503599627370495 | 4503599627370496
g:
	if H == 0 {
		goto h
	}
	f = H
	j = c&4503599627370495 | 4503599627370496
i:
	if f < e {
		goto j
	}
	n = i
	u = e
k:
	o = n - j
	if o < 0 {
		d = n
		goto b
	}
	if o != 0 {
		d = o
		goto b
	}
	m.StepsLeft = a
	return base.F64_mul(l0, float64(0))
e:
	if h == v {
		goto l
	}
	T = l0
m:
	m.StepsLeft = a
	return T
l:
	T = base.F64_mul(l0, float64(0))
	goto m
f:
	I = 0
	w = b << 12
	if 0 <= w {
		goto n
	}
	s = I
o:
	e = s
	i = b << (uint(base.I64_extend_i32_u(1-s)) % 64)
	goto g
n:
	x = w
	J = I
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = J - 1
	y = x << 1
	if 0 <= y {
		x = y
		J = K
		goto p
	}
	s = K
	goto o
h:
	L = 0
	z = c << 12
	if 0 <= z {
		goto q
	}
	t = L
r:
	f = t
	j = c << (uint(base.I64_extend_i32_u(1-t)) % 64)
	goto i
q:
	A = z
	M = L
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = M - 1
	B = A << 1
	if 0 <= B {
		A = B
		M = N
		goto s
	}
	t = N
	goto r
j:
	k = i
	O = e
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = k - j
	if l < 0 {
		C = k
		goto c
	}
	if l != 0 {
		C = l
		goto c
	}
	m.StepsLeft = a
	return base.F64_mul(l0, float64(0))
u:
	n = D
	u = f
	goto k
c:
	D = C << 1
	P = O - 1
	if f < P {
		k = D
		O = P
		goto t
	}
	goto u
b:
	if uint64(d) <= 4503599627370495 {
		goto v
	}
	q = d
	g = u
w:
	if 0 < g {
		goto x
	}
	F = int64(uint64(q) >> (uint(base.I64_extend_i32_u(1-g)) % 64))
y:
	m.StepsLeft = a
	return base.F64_reinterpret_i64(F | b&int64(-9223372036854775807-1))
v:
	p = d
	Q = u
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = Q - 1
	E = p << 1
	if uint64(p) < 2251799813685248 {
		p = E
		Q = R
		goto z
	}
	q = E
	g = R
	goto w
x:
	F = q - 4503599627370496 | base.I64_extend_i32_u(g)<<52
	goto y
}
