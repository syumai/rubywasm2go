package p146

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p136"
	"math"
	"unsafe"
)

func Fn107(m *base.Module, l0 int32) int32 {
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
	if o == 25589392 {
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
	Fn5123(m, h, 25589392)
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
	Fn5124(m, c, 25217445)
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
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	p = ao
	goto x
y:
	m.StepsLeft = b - 1
	Fn5083(m, p, 25168854, 0)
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
func Fn131(m *base.Module, l0 int32, l1 int32) int32 {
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
	bs = Fn4255(m, u, -1, v, aj, g, 7)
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
	Fn5150(m, u, 25365224)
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
	m.StepsLeft = b - 1
	b0 = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	N = b0
	goto ab
ac:
	O = 0
	m.StepsLeft = b - 1
	b2 = Fn9524(m, O, O, y, N)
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
	cD = Fn4255(m, B, -1, C, aD, j, 7)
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
	Fn5150(m, B, 25365224)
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
func Fn417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, a0, a1, a2, a3, a4, y, a5, a6, a7, e, z, O, a8, a9, ba int32
	var bb, bc, bd, be, o, bf, av, bg, bh, aw, P, p, h, bi, ax, bj int32
	var ay, az, bk, bl, bm, bn, bo, Q, bp, bq, c, aA, br, bs, bt, bu int32
	var bv, bw, bx, i, by, R, bz, bA, aB, aC, S, bB, aD, bC, bD, aE int32
	var bE, bF, j, bG, bH, aF, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, aG int32
	var bR, bS, aH, bT, q, r, bU, bV, bW, bX, bY, bZ, T, b0, b1, b2 int32
	var b3, b4, aI, aJ, aK, aL, U, V, b5, s, b6, b7, b8, b9, ca, t int32
	var cb, cc, cd, ce, cf, u, k, aM, aN, W, cg, ch, ci, cj, ck, cl int32
	var cm, A, cn, co, aO, cp, cq, X, f, cr, B, cs, aP, ct, cu, C int32
	var cv, cw, D, cx, cy, aQ, cz, Y, cA, cB, cC, Z, aa, ab, cD, aR int32
	var cE, cF, cG, ac, ad, ae, af, ag, cH, cI, cJ, cK, cL, cM, v, cN int32
	var cO, cP, aS, cQ, cR, w, cS, cT, cU, ah, cV, E, ai, cW, aT, cX int32
	var cY, cZ, c0, c1, aj, c2, c3, c4, F, ak, al, c5, c6, c7, c8, c9 int32
	var da, db, am, dc, aU, dd, de, an, df, aV, dg, dh, aW, aX, di, dj int32
	var dk, dl, dm, dn, ao, do, dp, dq, dr, ds, G, H, I, dt, du, dv int32
	var dw, dx, dy, J, dz, dA, dB int32
	var dC, K, L, dD, g, dE, dF, ap, aq, dG, ar, as, aY, dH, x, l float64
	var d, aZ, n, at, N float64
	_ = cE
	au = 0
	a0 = m.G1
	if a0 == 2 {
		goto k
	}
	e = l0
	z = l1
	O = l2
	K = float64(0)
l:
	a8 = m.G1
	if a8 == 2 {
		goto m
	}
	o = au
n:
	bf = m.G1
	if bf != 0 {
		goto o
	}
	av = base.B2i32(e < 0)
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	p = e
	h = z
	L = K
r:
	bi = m.G1
	if p != 0 {
		goto s
	}
	ax = 1
t:
	if ax == 0 {
		w = p
		n = L
		goto d
	}
	bj = m.G1
	ay = 0
	if base.B2i32(bj == ay)|base.B2i32(o == ay) != 0 {
		goto u
	}
	d = L
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	V = p
x:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
z:
	cR = m.G1
	if cR != 0 {
		goto A
	}
	aZ = float64(2.299161e+06)
B:
	w = V
	n = aZ
d:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
	ah = w
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	E = ah
	ai = h
	at = n
f:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	ds = m.G1
	if ds == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dC = *(*float64)(unsafe.Add(a, uint32(y)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = a5
	z = a7
	O = a6
	K = dC
	goto l
c:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = I
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(J)+12)) = N
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	m.StepsLeft = b
	return 0
m:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	o = be
	goto n
o:
	av = au
	goto p
q:
	if av != 0 {
		E = e
		ai = z
		at = K
		goto f
	}
	if e == 0 {
		goto I
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	aw = base.B2i32(e == 1)
	P = bh
J:
	if aw == 0 {
		E = e
		ai = P
		at = K
		goto f
	}
	p = base.B2i32(e <= 0)
	h = P
	L = float64(2.299161e+06)
	goto r
I:
	aw = 1
	P = 2
	goto J
s:
	ax = bi
	goto t
u:
	az = 0
	bk = m.G1
	if bk == 2 {
		goto K
	}
	c = h
	aA = az
	g = float64(0)
L:
	br = m.G1
	if br == 2 {
		goto M
	}
	i = az
N:
	by = m.G1
	if by != 0 {
		goto O
	}
	R = base.B2i32(c == 0)
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
	S = R
R:
	bB = m.G1
	aD = 0
	if base.B2i32(bB == aD)|base.B2i32(i == aD) != 0 {
		goto S
	}
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	aE = S
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	j = aE
X:
	bG = m.G1
	if bG == 0 {
		goto Y
	}
Z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 1) != 0 {
		goto aa
	}
	ap = g
ab:
	bJ = m.G1
	if bJ == 0 {
		goto ac
	}
	aq = ap
ad:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 2) != 0 {
		goto ae
	}
	ar = aq
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	as = ar
ah:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(i == 3) != 0 {
		goto ai
	}
aj:
	bP = m.G1
	if bP == 0 {
		goto ak
	}
	aY = as
al:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(i == 4) != 0 {
		goto am
	}
	aH = c
an:
	bT = m.G1
	if bT == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b3 = m.G1
	if b3 == 1 {
		G = p
		H = h
		N = L
		I = 0
		goto c
	}
	d = l
	goto v
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(Q)))
	dD = *(*float64)(unsafe.Add(a, uint32(Q)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = bp
	aA = bq
	g = dD
	goto L
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = r
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = q
	*(*float64)(unsafe.Add(a, uint32(T)+8)) = x
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	l = float64(0)
	goto a
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	i = bx
	goto N
O:
	R = aA
	goto P
Q:
	if R == 0 {
		goto ap
	}
aq:
	aB = 0
	aC = base.B2i32(c&1 == aB)
	if aC == aB {
		goto ar
	}
	S = aC
	goto R
ap:
	bA = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aE = bA
		goto V
	}
	goto aq
ar:
	l = base.F64_convert_i32_s(c >> 1)
	goto a
S:
	m.StepsLeft = b - 1
	Fn5145(m, c, 25187828)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		q = S
		x = g
		r = 0
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	j = bF&31 - 4
	goto X
Y:
	switch j {
	case 0:
		goto as
	case 1:
		as = g
		goto ah
	default:
		aY = g
		goto al
	case 6:
	case 11:
		aq = g
		goto ad
	}
	goto Z
as:
	dE = *(*float64)(unsafe.Add(a, uint32(c+12)))
	l = dE
	goto a
aa:
	m.StepsLeft = b - 1
	dF = Fn4280(m, c)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bI = m.G1
	if bI == aF {
		q = j
		x = g
		r = aF
		goto b
	}
	ap = dF
	goto ab
ac:
	l = ap
	goto a
ae:
	m.StepsLeft = b - 1
	dG = Fn7692(m, c)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		q = j
		x = aq
		r = 2
		goto b
	}
	ar = dG
	goto af
ag:
	l = ar
	goto a
ai:
	m.StepsLeft = b - 1
	Fn5145(m, c, 25187828)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		q = j
		x = as
		r = 3
		goto b
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aG = 4
	m.StepsLeft = b - 1
	bR = Fn7669(m, c, aG, 25187828, 3505)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		q = j
		x = aY
		r = aG
		goto b
	}
	aH = bR
	goto an
ao:
	dH = *(*float64)(unsafe.Add(a, uint32(aH+12)))
	l = dH
	goto a
w:
	aI = base.F64_ne(d, d)
	if aI != 0 {
		U = aI
		goto g
	}
	aJ = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if aJ != 0 {
		w = aJ
		n = d
		goto d
	}
	aK = base.F64_lt(d, float64(2.298874e+06))
	if aK != 0 {
		U = aK
		goto g
	}
	aL = base.B2i32(base.F64_gt(d, float64(2.426355e+06)) == 0)
	if base.F64_gt(d, float64(2.426355e+06)) == 0 {
		w = aL
		n = d
		goto d
	}
	U = aL
g:
	V = U
	goto x
y:
	s = 0
	b6 = m.G1
	if b6 == 2 {
		goto at
	}
	u = 25289449
	k = s
	aM = s
	aN = s
	W = s
au:
	cg = m.G1
	if cg == 2 {
		goto av
	}
	A = s
aw:
	cn = m.G1
	if cn == 0 {
		goto ax
	}
	X = aM
	f = aN
ay:
	cr = m.G1
	if cr == 0 {
		goto az
	}
	B = X
aA:
	cs = m.G1
	aP = 0
	if base.B2i32(cs == aP)|base.B2i32(A == aP) != 0 {
		goto aB
	}
	C = B
aC:
	cv = m.G1
	if cv == 0 {
		goto aD
	}
	D = W
aE:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(A == 1) != 0 {
		goto aF
	}
	Y = k
aG:
	cA = m.G1
	if cA == 0 {
		goto aH
	}
	Z = u
	aa = Y
	ab = C
aI:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(A == 2) != 0 {
		goto aJ
	}
h:
	cG = m.G1
	if cG == 0 {
		goto aK
	}
i:
	aS = 1
	cQ = m.G1
	if cQ == aS {
		G = V
		H = h
		N = d
		I = aS
		goto c
	}
	goto z
at:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = cb
	k = cf
	aM = cc
	aN = cd
	W = ce
	goto au
e:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ag
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = af
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	goto i
av:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	A = cm
	goto aw
ax:
	co = m.G0
	aO = co - 16
	m.G0 = aO
	m.StepsLeft = b - 1
	cp = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	X = base.B2i32(cq&-3 == 0)
	f = aO
	goto ay
az:
	if X != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	B = f + 8
	goto aA
aB:
	m.StepsLeft = b - 1
	ct = Fn11149(m, B)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		ac = u
		ad = k
		ae = B
		af = W
		ag = 0
		goto e
	}
	C = ct
	goto aC
aD:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = cw
	goto aE
aF:
	m.StepsLeft = b - 1
	cy = Fn5091(m, 0, C, D, u, k)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cz = m.G1
	if cz == aQ {
		ac = u
		ad = k
		ae = C
		af = D
		ag = aQ
		goto e
	}
	Y = cy
	goto aG
aH:
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	cC = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = cB
	aa = cC
	ab = f + 12
	goto aI
aJ:
	aR = 1
	m.StepsLeft = b - 1
	cE = Fn11004(m, Z, aa, aR, ab)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == aR {
		ac = Z
		ad = aa
		ae = ab
		af = D
		ag = 2
		goto e
	}
	goto h
aK:
	m.G0 = f + 16
	goto i
A:
	aZ = d
	goto B
C:
	m.StepsLeft = b - 1
	cT = Fn514(m, O, n)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		G = w
		H = h
		N = n
		I = 2
		goto c
	}
	ah = cT
	goto D
E:
	m.StepsLeft = b
	return ah
F:
	aT = 0
	cX = m.G1
	if cX == 2 {
		goto aL
	}
	F = E
	ak = aT
	al = 1
aM:
	c5 = m.G1
	if c5 == 2 {
		goto aN
	}
	am = aT
aO:
	dc = m.G1
	aU = 0
	if base.B2i32(dc == aU)|base.B2i32(am == aU) != 0 {
		goto aP
	}
	an = F
aQ:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(am == 1) != 0 {
		goto aR
	}
aS:
	dh = m.G1
	if dh == 0 {
		goto aT
	}
aU:
	dr = m.G1
	if dr == 1 {
		G = E
		H = ai
		N = at
		I = 3
		goto c
	}
	goto G
aL:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	F = c2
	ak = c3
	al = c4
	goto aM
j:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aX
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aW
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = al
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	goto aU
aN:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	am = db
	goto aO
aP:
	m.StepsLeft = b - 1
	dd = Fn10851(m, F, ak, al)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		aW = F
		aX = 0
		goto j
	}
	an = dd
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5257(m, an)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dg = m.G1
	if dg == aV {
		aW = an
		aX = aV
		goto j
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn472(m *base.Module, l0 int32) int32 {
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
	if o == 25603396 {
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
	Fn5123(m, d, 25603396)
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
	Fn513(m, g)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[3]))
	I = a2
	goto P
Q:
	m.StepsLeft = b - 1
	a4 = Fn8668(m, I, r, H)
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
	Fn5124(m, k, 25261644)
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
func Fn502(m *base.Module, l0 int32) {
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
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*float64)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = am
	t = ao
	u = an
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
	aY = Fn510(m, b)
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
	if base.F64_gt(k, l) == 0 {
		goto D
	}
	Z = l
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
	Y = base.F64_floor(base.F64_div(base.F64_add(l, float64(-1.86721625e+06)), float64(36524.25)))
	Z = base.F64_sub(base.F64_add(Y, base.F64_convert_i32_s(e+1)), base.F64_floor(base.F64_mul(Y, float64(0.25))))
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
func Fn517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var k, b, p, q, r, s, t, u, v, ak, al, am, an, ao, ap, aq int32
	var w, ar, G, x, as, at, au, av, aw, i, ax, ay, az, aA, aB, y int32
	var z, l, H, I, aC, aD, aE, aF, aG, aH, aI, J, aJ, aK, A, K int32
	var aL, aM, aN, B, C, aO, L, aP, aQ, N, aR, aS, aT, aU, aV, aW int32
	var aX, j, aY, aZ, a0, O, a1, h, a2, P, a3, a4, D, a5, a6, a7 int32
	var f, g, n, E, a8, a9, Q, ba, bb, R, S, T, U, V, bc, bd int32
	var be, bf, bg, bh, e, bi, bj, bk int32
	var bl, F float64
	o = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	k = l0
	b = l1
	p = l2
	F = l3
	q = l4
	r = l5
	s = l6
	t = l7
	u = o
	v = o
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	w = o
h:
	ar = m.G1
	G = 0
	if base.B2i32(ar == G)|base.B2i32(w == G) != 0 {
		goto i
	}
	h = u
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	g = k
	n = b
	E = v
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
n:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(w == 1) != 0 {
		goto o
	}
b:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 44
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*float64)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	af = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = ab
	b = aj
	p = ac
	F = bl
	q = ad
	r = ae
	s = af
	t = ag
	u = ah
	v = ai
	goto f
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = V
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = U
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 44
	m.StepsLeft = c
	return 0
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	w = aq
	goto h
i:
	x = 0
	as = m.G1
	if as == 2 {
		goto q
	}
	y = k
	z = 36
	l = 25603396
	H = x
	I = x
r:
	aC = m.G1
	if aC == 2 {
		goto s
	}
	J = x
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	B = H
	C = I
v:
	aO = m.G1
	L = 0
	if base.B2i32(aO == L)|base.B2i32(J == L) != 0 {
		goto w
	}
	N = l
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a1 = m.G1
	if a1 == 1 {
		R = k
		S = b
		T = u
		U = v
		V = 0
		goto c
	}
	h = O
	goto j
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	y = ax
	z = ay
	l = az
	H = aB
	I = aA
	goto r
z:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
	O = 0
	goto d
s:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	J = aI
	goto t
u:
	aK = m.G0
	A = aK - 16
	m.G0 = A
	m.StepsLeft = c - 1
	K = Fn11144(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = K
	aL = *(*int32)(unsafe.Add(a, uint32(K+28)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+328)))
	B = aN
	C = A
	goto v
w:
	m.StepsLeft = c - 1
	aP = Fn5660(m, B, y, z, l)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto z
	}
	N = aP
	goto x
y:
	m.G0 = C + 16
	O = N
	goto d
k:
	P = h + 20
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if a3&1 == 0 {
		goto A
	}
	D = P
B:
	if b == 0 {
		f = b
		goto a
	}
	if b&3 != 0 {
		f = b
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a5&31 != 15 {
		f = b
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if a6 != 3 {
		f = b
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = a7
a:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	g = D
	n = f
	E = base.B2i32(f == 0)
	goto l
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)))
	D = a4
	goto B
m:
	if E != 0 {
		goto b
	}
	if n&3 != 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = c - 1
	Fn5653(m, h, n)
	a = m.M
	c = m.StepsLeft
	Q = 1
	ba = m.G1
	if ba == Q {
		R = g
		S = n
		T = h
		U = E
		V = Q
		goto c
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*float32)(unsafe.Add(a, uint32(g)+12)) = base.F32_demote_f64(F)
	*(*int32)(unsafe.Add(a, uint32(g))) = t & -129
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s<<17 | r<<22
	m.StepsLeft = c
	return h
}
func Fn705(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ac, ad, ae, af, ag, g, ah, ai, aj, ak, al, o, e, J, K int32
	var L, am, an, ao, ap, aq, ar, as, h, at, au, i, p, c, y, av int32
	var N, O, aw, ax, z, ay, q, az, aA, aB, P, aC, A, aD, j, aE int32
	var aF, k, aG, Q, aH, aI, aJ, B, aK, C, aL, R, aM, aN, aO, aP int32
	var aQ, r, aR, aS, aT, aU, D, E, F, S, aV, aW, aX, aY, aZ, a0 int32
	var a1, G, a2, a3, f, s, t, d, a4, T, U, a5, a6, a7, a8, H int32
	var a9, I, ba, bb, V, bc, W, X, bd, be, bf, bg, bh, bi, u, bj int32
	var bk, bl, Y, bm, Z, aa, bn, v, w, x, bo, bp, bq, br, bs, bt int32
	var l, bu, bv, bw int32
	var bx, ab int64
	n = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	o = l0
	e = l1
	J = n
	K = n
	L = n
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	h = n
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	p = J
	c = K
	y = L
i:
	av = m.G1
	N = 0
	if base.B2i32(av == N)|base.B2i32(h == N) != 0 {
		goto j
	}
	z = p
k:
	ay = m.G1
	if ay != 0 {
		goto l
	}
	q = base.B2i32(z == 0)
m:
	az = m.G1
	if az == 0 {
		goto n
	}
o:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	A = e
q:
	aD = m.G1
	if aD == 0 {
		aa = A
		goto r
	}
	j = A
s:
	aE = m.G1
	if aE == 0 {
		goto t
	}
	k = q
u:
	aG = m.G1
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
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	Z = j
A:
	aa = Z
r:
	bn = m.G1
	if bn == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = ah
	e = al
	J = ai
	K = aj
	L = ak
	goto e
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = x
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = y
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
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
	h = as
	goto g
h:
	au = m.G0
	i = au - 32
	m.G0 = i
	bx = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bx
	p = i + 24
	c = i
	y = i + 16
	goto i
j:
	O = 1
	m.StepsLeft = b - 1
	aw = Fn750(m, o, e, p, y, O)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == O {
		v = e
		w = p
		x = 0
		goto a
	}
	z = aw
	goto k
l:
	q = z
	goto m
n:
	if q != 0 {
		j = e
		goto s
	}
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	goto o
p:
	m.StepsLeft = b - 1
	aB = Fn741(m, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aC = m.G1
	if aC == P {
		v = e
		w = q
		x = P
		goto a
	}
	A = aB
	goto q
t:
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	k = aF
	goto u
v:
	Q = aG
	goto w
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	B = k
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
F:
	C = B
	goto y
C:
	m.StepsLeft = b - 1
	aI = Fn9997(m, 25219219, 9)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		v = j
		w = k
		x = 2
		goto a
	}
	B = aI
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[5])) = B
	goto F
z:
	R = 0
	aM = m.G1
	if aM == 2 {
		goto G
	}
	D = o
	E = j
	F = C
	S = R
H:
	aV = m.G1
	if aV == 2 {
		goto I
	}
	G = R
J:
	a2 = m.G1
	if a2 == 0 {
		goto K
	}
	s = D
	t = E
	d = S
L:
	a4 = m.G1
	T = 0
	if base.B2i32(a4 == T)|base.B2i32(G == T) != 0 {
		goto M
	}
N:
	a6 = m.G1
	if a6 == 0 {
		goto O
	}
	H = s
P:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(G == 1) != 0 {
		goto Q
	}
	V = t
R:
	bc = m.G1
	if bc == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bm = m.G1
	if bm == 1 {
		v = j
		w = C
		x = 3
		goto a
	}
	Z = Y
	goto A
G:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = aR
	E = aS
	F = aT
	S = aU
	goto H
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = X
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	Y = 0
	goto b
I:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	G = a1
	goto J
K:
	a3 = m.G0
	f = a3 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	s = f + 12
	t = f + 8
	d = f
	goto L
M:
	U = 1
	m.StepsLeft = b - 1
	Fn7433(m, s, t, U)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == U {
		W = s
		X = 0
		goto c
	}
	goto N
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = a8
	goto P
Q:
	I = 1
	m.StepsLeft = b - 1
	ba = Fn10885(m, H, F, I, d)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == I {
		W = H
		X = I
		goto c
	}
	V = ba
	goto R
S:
	m.G0 = d + 16
	Y = V
	goto b
B:
	m.G0 = c + 32
	m.StepsLeft = b
	return aa
}
func Fn775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, s, t, e, u, v, w, x, f, i, k, d, l, c, y, n int32
	var o, p, R, q, z, g, h, A, B, C, j, D, E, F, r, G int32
	var H, S, I int32
	var J, K, T, U, L, N, O, V, P int64
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	t = Q - s
	if t != 0 {
		i = t
		goto a
	}
	e = s<<2 + 16
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	v = *(*int32)(unsafe.Add(b, uint32(l1+e)))
	if u != v {
		goto c
	}
	x = 4
	if 24 < e+x {
		e = e - x
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn12742(m, 24)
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
	k = 0
	if i < k {
		goto e
	}
	d = l0
f:
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	c = Fn12742(m, int32(int64(int32(4)<<(uint(l)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto g
	}
	I = k
h:
	m.StepsLeft = a
	return I
c:
	if uint32(u) < uint32(v) {
		goto i
	}
	w = 1
j:
	i = w
	goto a
i:
	w = -1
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
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = int32(1) << (uint(l) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = int32(uint32(i) >> 31)
	if i < y {
		goto k
	}
	n = l1
l:
	o = 20
	p = n + o
	R = *(*int32)(unsafe.Add(b, uint32(n)+16))
	q = c + o
	z = *(*int32)(unsafe.Add(b, uint32(d)+16))
	g = k
	K = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int64(*(*uint32)(unsafe.Add(b, uint32(g+d+20))))
	U = int64(*(*uint32)(unsafe.Add(b, uint32(g+p))))
	L = T - (K + U)
	*(*uint32)(unsafe.Add(b, uint32(q+g))) = uint32(L)
	N = int64(uint64(L)>>32) & 1
	h = g + 4
	if uint32(p+h) < uint32(p+R<<2) {
		g = h
		K = N
		goto m
	}
	A = d + o + z<<2
	B = h + d
	if uint32(A) <= uint32(B+20) {
		goto n
	}
	C = q + h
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
	r = F - 4
	G = z + 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 1
	S = *(*int32)(unsafe.Add(b, uint32(r)))
	if S == 0 {
		r = r - 4
		G = H
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = H
	I = c
	goto h
k:
	n = l0
	goto l
n:
	F = q + h
	goto p
}
func Fn1007(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cy, cz, cA, cB, cC, cD, cE, c, cF, cG, cH, cI, cJ, cK, cL, d int32
	var cM, bW, bx, cN, cO, cP, cQ, cR, V, cS, cT, cU, cV, cW, q, f int32
	var a3, a4, by, cX, cY, cZ, c0, c1, c2, c3, A, c4, bX, c5, c6, B int32
	var c7, bY, c8, c9, da, db, a5, dc, dd, de, bz, df, bZ, dg, W, X int32
	var Y, Z, dh, di, dj, dk, dl, dm, aa, dn, do, dp, dq, dr, bA, ds int32
	var dt, du, dv, dw, ab, dx, dy, dz, dA, dB, r, g, a6, a7, bB, dC int32
	var dD, dE, dF, dG, dH, dI, C, dJ, b0, dK, dL, D, dM, b1, dN, dO int32
	var dP, dQ, a8, dR, dS, dT, bC, dU, b2, dV, ac, ad, ae, af, dW, dX int32
	var dY, dZ, d0, d1, ag, d2, d3, d4, b3, d5, d6, bD, d7, d8, d9, ea int32
	var eb, ah, ec, ed, ee, ef, eg, s, h, a9, ba, bE, eh, ei, ej, ek int32
	var el, em, en, E, eo, b4, ep, eq, F, er, b5, es, et, eu, ev, bb int32
	var ew, ex, ey, bF, ez, b6, eA, ai, aj, ak, al, eB, eC, eD, eE, eF int32
	var eG, am, eH, eI, eJ, eK, eL, bG, eM, eN, eO, eP, eQ, an, eR, eS int32
	var eT, eU, eV, t, i, bc, bd, bH, eW, eX, eY, eZ, e0, e1, e2, G int32
	var e3, b7, e4, e5, H, e6, b8, e7, e8, e9, fa, be, fb, fc, fd, bI int32
	var fe, b9, ff, ao, ap, aq, ar, fg, fh, fi, fj, fk, fl, as, fm, fn int32
	var fo, fp, fq, bJ, fr, fs, ft, fu, fv, at, fw, fx, fy, fz, fA, u int32
	var j, bf, bg, bK, fB, fC, fD, fE, fF, fG, fH, I, fI, ca, fJ, fK int32
	var J, fL, cb, fM, fN, fO, fP, bh, fQ, fR, fS, bL, fT, cc, fU, au int32
	var av, aw, ax, fV, fW, fX, fY, fZ, f0, ay, f1, f2, f3, f4, f5, cd int32
	var f6, f7, f8, f9, ga, az, gb, gc, gd, ge, gf, v, k, bi, bj, bM int32
	var gg, gh, gi, gj, gk, gl, gm, K, gn, ce, gp, gq, L, gr, cf, gs int32
	var gt, gu, gv, bk, gw, gx, gy, bN, gz, cg, gA, aA, aB, aC, aD, gB int32
	var gC, gD, gE, gF, gG, aE, gH, gI, gJ, gK, gL, ch, gM, gN, gO, gP int32
	var gQ, aF, gR, gS, gT, gU, gV, w, l, bl, bm, bO, gW, gX, gY, gZ int32
	var g0, g1, g2, N, g3, ci, g4, g5, O, g6, cj, g7, g8, g9, ha, bn int32
	var hb, hc, hd, bP, he, ck, hf, aG, aH, aI, aJ, hg, hh, hi, hj, hk int32
	var hl, aK, hm, hn, ho, hp, hq, cl, hr, hs, ht, hu, hv, aL, hw, hx int32
	var hy, hz, hA, x, n, bo, bp, bQ, hB, hC, hD, hE, hF, hG, hH, P int32
	var hI, cm, hJ, hK, Q, hL, cn, hM, hN, hO, hP, bq, hQ, hR, hS, bR int32
	var hT, co, hU, aM, aN, aO, aP, hV, hW, hX, hY, hZ, h0, aQ, h1, h2 int32
	var h3, h4, h5, cp, h6, h7, h8, h9, ia, aR, ib, ic, id, ie, ig, y int32
	var o, br, bs, bS, ih, ii, ij, ik, il, im, in, R, io, cq, ip, iq int32
	var S, ir, cr, is, it, iu, iv, bt, iw, ix, iy, bT, iz, cs, iA, aS int32
	var aT, aU, aV, iB, iC, iD, iE, iF, iG, aW, iH, iI, iJ, iK, iL, ct int32
	var iM, iN, iO, iP, iQ, aX, iR, iS, iT, iU, iV, z, p, bu, bv, bU int32
	var iW, iX, iY, iZ, i0, i1, i2, T, i3, cu, i4, i5, U, i6, cv, i7 int32
	var i8, i9, ja, bw, jb, jc, jd, bV, je, cw, jf, aY, aZ, a0, a1, jg int32
	var jh, ji, jj, jk, jl, a2, jm, jn, jo, jp, e, jq, jr, js, jt, ju int32
	var cx, jv, jw, jx, jy, jz int32
	cy = m.G1
	if cy == 2 {
		goto v
	}
	c = l0
w:
	cF = m.G1
	if cF == 2 {
		goto x
	}
	d = 0
y:
	cM = m.G1
	bW = 0
	if base.B2i32(cM == bW)|base.B2i32(d == bW) != 0 {
		goto z
	}
A:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
C:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
E:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
G:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 6) != 0 {
		goto L
	}
M:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(d == 7) != 0 {
		goto N
	}
O:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(d == 8) != 0 {
		goto P
	}
Q:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 9) != 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
v:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	c = cE
	goto w
a:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = e
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	cx = 4
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + cx
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = c
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + cx
	m.StepsLeft = b
	return
x:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	d = cL
	goto y
z:
	bx = 0
	cN = m.G1
	if cN == 2 {
		goto T
	}
	q = c
	f = 25195278
	a3 = 722
	a4 = bx
	by = bx
U:
	cX = m.G1
	if cX == 2 {
		goto V
	}
	A = bx
W:
	c4 = m.G1
	bX = 0
	if base.B2i32(c4 == bX)|base.B2i32(A == bX) != 0 {
		goto X
	}
	B = by
Y:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(A == 1) != 0 {
		goto Z
	}
aa:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
	a5 = q
ac:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(A == 3) != 0 {
		goto ad
	}
	bz = f
ae:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(A == 4) != 0 {
		goto af
	}
m:
	dq = m.G1
	if dq == 1 {
		e = 0
		goto a
	}
	goto A
T:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(V)))
	cT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	q = cS
	f = cW
	a3 = cT
	a4 = cU
	by = cV
	goto U
b:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = Z
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = Y
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	goto m
V:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	A = c3
	goto W
X:
	m.StepsLeft = b - 1
	c5 = Fn9998(m, f)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		W = q
		X = f
		Y = by
		Z = 0
		goto b
	}
	B = c5
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10965(m, q, B, a3, a4, 2)
	a = m.M
	b = m.StepsLeft
	bY = 1
	c8 = m.G1
	if c8 == bY {
		W = q
		X = f
		Y = B
		Z = bY
		goto b
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	da = Fn4449(m, q, 0, 10)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		W = q
		X = f
		Y = B
		Z = 2
		goto b
	}
	a5 = da
	goto ac
ad:
	m.StepsLeft = b - 1
	dd = Fn9998(m, f)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		W = a5
		X = f
		Y = B
		Z = 3
		goto b
	}
	bz = dd
	goto ae
af:
	bZ = 1
	m.StepsLeft = b - 1
	Fn10965(m, a5, bz, a3, a4, bZ)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == bZ {
		W = a5
		X = bz
		Y = B
		Z = 4
		goto b
	}
	goto m
B:
	bA = 0
	ds = m.G1
	if ds == 2 {
		goto ag
	}
	r = c
	g = 25176740
	a6 = 723
	a7 = bA
	bB = bA
ah:
	dC = m.G1
	if dC == 2 {
		goto ai
	}
	C = bA
aj:
	dJ = m.G1
	b0 = 0
	if base.B2i32(dJ == b0)|base.B2i32(C == b0) != 0 {
		goto ak
	}
	D = bB
al:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(C == 1) != 0 {
		goto am
	}
an:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(C == 2) != 0 {
		goto ao
	}
	a8 = r
ap:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(C == 3) != 0 {
		goto aq
	}
	bC = g
ar:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(C == 4) != 0 {
		goto as
	}
n:
	b3 = 1
	d5 = m.G1
	if d5 == b3 {
		e = b3
		goto a
	}
	goto C
ag:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 20
	dw = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	dy = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	r = dx
	g = dB
	a6 = dy
	a7 = dz
	bB = dA
	goto ah
c:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = af
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = ae
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 20
	goto n
ai:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	C = dI
	goto aj
ak:
	m.StepsLeft = b - 1
	dK = Fn9998(m, g)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		ac = r
		ad = g
		ae = bB
		af = 0
		goto c
	}
	D = dK
	goto al
am:
	m.StepsLeft = b - 1
	Fn10965(m, r, D, a6, a7, 2)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	dN = m.G1
	if dN == b1 {
		ac = r
		ad = g
		ae = D
		af = b1
		goto c
	}
	goto an
ao:
	m.StepsLeft = b - 1
	dP = Fn4449(m, r, 0, 10)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		ac = r
		ad = g
		ae = D
		af = 2
		goto c
	}
	a8 = dP
	goto ap
aq:
	m.StepsLeft = b - 1
	dS = Fn9998(m, g)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		ac = a8
		ad = g
		ae = D
		af = 3
		goto c
	}
	bC = dS
	goto ar
as:
	b2 = 1
	m.StepsLeft = b - 1
	Fn10965(m, a8, bC, a6, a7, b2)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == b2 {
		ac = a8
		ad = bC
		ae = D
		af = 4
		goto c
	}
	goto n
D:
	bD = 0
	d7 = m.G1
	if d7 == 2 {
		goto at
	}
	s = c
	h = 25222158
	a9 = 724
	ba = bD
	bE = bD
au:
	eh = m.G1
	if eh == 2 {
		goto av
	}
	E = bD
aw:
	eo = m.G1
	b4 = 0
	if base.B2i32(eo == b4)|base.B2i32(E == b4) != 0 {
		goto ax
	}
	F = bE
ay:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(E == 1) != 0 {
		goto az
	}
aA:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(E == 2) != 0 {
		goto aB
	}
	bb = s
aC:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(E == 3) != 0 {
		goto aD
	}
	bF = h
aE:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(E == 4) != 0 {
		goto aF
	}
o:
	eK = m.G1
	if eK == 1 {
		e = 2
		goto a
	}
	goto E
at:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 20
	eb = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(ah)))
	ed = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	s = ec
	h = eg
	a9 = ed
	ba = ee
	bE = ef
	goto au
d:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = al
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = ak
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 20
	goto o
av:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	E = en
	goto aw
ax:
	m.StepsLeft = b - 1
	ep = Fn9998(m, h)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		ai = s
		aj = h
		ak = bE
		al = 0
		goto d
	}
	F = ep
	goto ay
az:
	m.StepsLeft = b - 1
	Fn10965(m, s, F, a9, ba, 2)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	es = m.G1
	if es == b5 {
		ai = s
		aj = h
		ak = F
		al = b5
		goto d
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	eu = Fn4449(m, s, 0, 10)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		ai = s
		aj = h
		ak = F
		al = 2
		goto d
	}
	bb = eu
	goto aC
aD:
	m.StepsLeft = b - 1
	ex = Fn9998(m, h)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		ai = bb
		aj = h
		ak = F
		al = 3
		goto d
	}
	bF = ex
	goto aE
aF:
	b6 = 1
	m.StepsLeft = b - 1
	Fn10965(m, bb, bF, a9, ba, b6)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == b6 {
		ai = bb
		aj = bF
		ak = F
		al = 4
		goto d
	}
	goto o
F:
	bG = 0
	eM = m.G1
	if eM == 2 {
		goto aG
	}
	t = c
	i = 25221215
	bc = 725
	bd = bG
	bH = bG
aH:
	eW = m.G1
	if eW == 2 {
		goto aI
	}
	G = bG
aJ:
	e3 = m.G1
	b7 = 0
	if base.B2i32(e3 == b7)|base.B2i32(G == b7) != 0 {
		goto aK
	}
	H = bH
aL:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(G == 1) != 0 {
		goto aM
	}
aN:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(G == 2) != 0 {
		goto aO
	}
	be = t
aP:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(G == 3) != 0 {
		goto aQ
	}
	bI = i
aR:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(G == 4) != 0 {
		goto aS
	}
p:
	fp = m.G1
	if fp == 1 {
		e = 3
		goto a
	}
	goto G
aG:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 20
	eQ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(an)))
	eS = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(an)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(an)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(an)+4))
	t = eR
	i = eV
	bc = eS
	bd = eT
	bH = eU
	goto aH
e:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = ar
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = aq
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	goto p
aI:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	G = e2
	goto aJ
aK:
	m.StepsLeft = b - 1
	e4 = Fn9998(m, i)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		ao = t
		ap = i
		aq = bH
		ar = 0
		goto e
	}
	H = e4
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10965(m, t, H, bc, bd, 2)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	e7 = m.G1
	if e7 == b8 {
		ao = t
		ap = i
		aq = H
		ar = b8
		goto e
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	e9 = Fn4449(m, t, 0, 10)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		ao = t
		ap = i
		aq = H
		ar = 2
		goto e
	}
	be = e9
	goto aP
aQ:
	m.StepsLeft = b - 1
	fc = Fn9998(m, i)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		ao = be
		ap = i
		aq = H
		ar = 3
		goto e
	}
	bI = fc
	goto aR
aS:
	b9 = 1
	m.StepsLeft = b - 1
	Fn10965(m, be, bI, bc, bd, b9)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == b9 {
		ao = be
		ap = bI
		aq = H
		ar = 4
		goto e
	}
	goto p
H:
	bJ = 0
	fr = m.G1
	if fr == 2 {
		goto aT
	}
	u = c
	j = 25176783
	bf = 726
	bg = bJ
	bK = bJ
aU:
	fB = m.G1
	if fB == 2 {
		goto aV
	}
	I = bJ
aW:
	fI = m.G1
	ca = 0
	if base.B2i32(fI == ca)|base.B2i32(I == ca) != 0 {
		goto aX
	}
	J = bK
aY:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(I == 1) != 0 {
		goto aZ
	}
a0:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(I == 2) != 0 {
		goto a1
	}
	bh = u
a2:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(I == 3) != 0 {
		goto a3
	}
	bL = j
a4:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(I == 4) != 0 {
		goto a5
	}
q:
	f4 = m.G1
	if f4 == 1 {
		e = 4
		goto a
	}
	goto I
aT:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 20
	fv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(at)))
	fx = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(at)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(at)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	u = fw
	j = fA
	bf = fx
	bg = fy
	bK = fz
	goto aU
f:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = ax
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = au
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = aw
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	goto q
aV:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	I = fH
	goto aW
aX:
	m.StepsLeft = b - 1
	fJ = Fn9998(m, j)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		au = u
		av = j
		aw = bK
		ax = 0
		goto f
	}
	J = fJ
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn10965(m, u, J, bf, bg, 2)
	a = m.M
	b = m.StepsLeft
	cb = 1
	fM = m.G1
	if fM == cb {
		au = u
		av = j
		aw = J
		ax = cb
		goto f
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	fO = Fn4449(m, u, 0, 10)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		au = u
		av = j
		aw = J
		ax = 2
		goto f
	}
	bh = fO
	goto a2
a3:
	m.StepsLeft = b - 1
	fR = Fn9998(m, j)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		au = bh
		av = j
		aw = J
		ax = 3
		goto f
	}
	bL = fR
	goto a4
a5:
	cc = 1
	m.StepsLeft = b - 1
	Fn10965(m, bh, bL, bf, bg, cc)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == cc {
		au = bh
		av = bL
		aw = J
		ax = 4
		goto f
	}
	goto q
J:
	cd = 0
	f6 = m.G1
	if f6 == 2 {
		goto a6
	}
	v = c
	k = 25269513
	bi = 727
	bj = 1
	bM = cd
a7:
	gg = m.G1
	if gg == 2 {
		goto a8
	}
	K = cd
a9:
	gn = m.G1
	ce = 0
	if base.B2i32(gn == ce)|base.B2i32(K == ce) != 0 {
		goto ba
	}
	L = bM
bb:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(K == 1) != 0 {
		goto bc
	}
bd:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(K == 2) != 0 {
		goto be
	}
	bk = v
bf:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(K == 3) != 0 {
		goto bg
	}
	bN = k
bh:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(K == 4) != 0 {
		goto bi
	}
r:
	gK = m.G1
	if gK == 1 {
		e = 5
		goto a
	}
	goto K
a6:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 20
	ga = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(az)))
	gc = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(az)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(az)+4))
	v = gb
	k = gf
	bi = gc
	bj = gd
	bM = ge
	goto a7
g:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = aD
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = aC
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 20
	goto r
a8:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	K = gm
	goto a9
ba:
	m.StepsLeft = b - 1
	gp = Fn9998(m, k)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		aA = v
		aB = k
		aC = bM
		aD = 0
		goto g
	}
	L = gp
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn10965(m, v, L, bi, bj, 2)
	a = m.M
	b = m.StepsLeft
	cf = 1
	gs = m.G1
	if gs == cf {
		aA = v
		aB = k
		aC = L
		aD = cf
		goto g
	}
	goto bd
be:
	m.StepsLeft = b - 1
	gu = Fn4449(m, v, 0, 10)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		aA = v
		aB = k
		aC = L
		aD = 2
		goto g
	}
	bk = gu
	goto bf
bg:
	m.StepsLeft = b - 1
	gx = Fn9998(m, k)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		aA = bk
		aB = k
		aC = L
		aD = 3
		goto g
	}
	bN = gx
	goto bh
bi:
	cg = 1
	m.StepsLeft = b - 1
	Fn10965(m, bk, bN, bi, bj, cg)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == cg {
		aA = bk
		aB = bN
		aC = L
		aD = 4
		goto g
	}
	goto r
L:
	ch = 0
	gM = m.G1
	if gM == 2 {
		goto bj
	}
	w = c
	l = 25266545
	bl = 728
	bm = 1
	bO = ch
bk:
	gW = m.G1
	if gW == 2 {
		goto bl
	}
	N = ch
bm:
	g3 = m.G1
	ci = 0
	if base.B2i32(g3 == ci)|base.B2i32(N == ci) != 0 {
		goto bn
	}
	O = bO
bo:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(N == 1) != 0 {
		goto bp
	}
bq:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(N == 2) != 0 {
		goto br
	}
	bn = w
bs:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(N == 3) != 0 {
		goto bt
	}
	bP = l
bu:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(N == 4) != 0 {
		goto bv
	}
s:
	hp = m.G1
	if hp == 1 {
		e = 6
		goto a
	}
	goto M
bj:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 20
	gQ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aF)))
	gS = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	w = gR
	l = gV
	bl = gS
	bm = gT
	bO = gU
	goto bk
h:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = aJ
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aG
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = aI
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 20
	goto s
bl:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	N = g2
	goto bm
bn:
	m.StepsLeft = b - 1
	g4 = Fn9998(m, l)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		aG = w
		aH = l
		aI = bO
		aJ = 0
		goto h
	}
	O = g4
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn10965(m, w, O, bl, bm, 2)
	a = m.M
	b = m.StepsLeft
	cj = 1
	g7 = m.G1
	if g7 == cj {
		aG = w
		aH = l
		aI = O
		aJ = cj
		goto h
	}
	goto bq
br:
	m.StepsLeft = b - 1
	g9 = Fn4449(m, w, 0, 10)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		aG = w
		aH = l
		aI = O
		aJ = 2
		goto h
	}
	bn = g9
	goto bs
bt:
	m.StepsLeft = b - 1
	hc = Fn9998(m, l)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		aG = bn
		aH = l
		aI = O
		aJ = 3
		goto h
	}
	bP = hc
	goto bu
bv:
	ck = 1
	m.StepsLeft = b - 1
	Fn10965(m, bn, bP, bl, bm, ck)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == ck {
		aG = bn
		aH = bP
		aI = O
		aJ = 4
		goto h
	}
	goto s
N:
	cl = 0
	hr = m.G1
	if hr == 2 {
		goto bw
	}
	x = c
	n = 25246612
	bo = 729
	bp = 1
	bQ = cl
bx:
	hB = m.G1
	if hB == 2 {
		goto by
	}
	P = cl
bz:
	hI = m.G1
	cm = 0
	if base.B2i32(hI == cm)|base.B2i32(P == cm) != 0 {
		goto bA
	}
	Q = bQ
bB:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(P == 1) != 0 {
		goto bC
	}
bD:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(P == 2) != 0 {
		goto bE
	}
	bq = x
bF:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(P == 3) != 0 {
		goto bG
	}
	bR = n
bH:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(P == 4) != 0 {
		goto bI
	}
t:
	h4 = m.G1
	if h4 == 1 {
		e = 7
		goto a
	}
	goto O
bw:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 20
	hv = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(aL)))
	hx = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	x = hw
	n = hA
	bo = hx
	bp = hy
	bQ = hz
	goto bx
i:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = aP
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aM
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = aO
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 20
	goto t
by:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	P = hH
	goto bz
bA:
	m.StepsLeft = b - 1
	hJ = Fn9998(m, n)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		aM = x
		aN = n
		aO = bQ
		aP = 0
		goto i
	}
	Q = hJ
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn10965(m, x, Q, bo, bp, 2)
	a = m.M
	b = m.StepsLeft
	cn = 1
	hM = m.G1
	if hM == cn {
		aM = x
		aN = n
		aO = Q
		aP = cn
		goto i
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	hO = Fn4449(m, x, 0, 10)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		aM = x
		aN = n
		aO = Q
		aP = 2
		goto i
	}
	bq = hO
	goto bF
bG:
	m.StepsLeft = b - 1
	hR = Fn9998(m, n)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		aM = bq
		aN = n
		aO = Q
		aP = 3
		goto i
	}
	bR = hR
	goto bH
bI:
	co = 1
	m.StepsLeft = b - 1
	Fn10965(m, bq, bR, bo, bp, co)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == co {
		aM = bq
		aN = bR
		aO = Q
		aP = 4
		goto i
	}
	goto t
P:
	cp = 0
	h6 = m.G1
	if h6 == 2 {
		goto bJ
	}
	y = c
	o = 25285898
	br = 730
	bs = 1
	bS = cp
bK:
	ih = m.G1
	if ih == 2 {
		goto bL
	}
	R = cp
bM:
	io = m.G1
	cq = 0
	if base.B2i32(io == cq)|base.B2i32(R == cq) != 0 {
		goto bN
	}
	S = bS
bO:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(R == 1) != 0 {
		goto bP
	}
bQ:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(R == 2) != 0 {
		goto bR
	}
	bt = y
bS:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(R == 3) != 0 {
		goto bT
	}
	bT = o
bU:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(R == 4) != 0 {
		goto bV
	}
u:
	iK = m.G1
	if iK == 1 {
		e = 8
		goto a
	}
	goto Q
bJ:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 20
	ia = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(aR)))
	ic = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	id = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	ig = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	y = ib
	o = ig
	br = ic
	bs = id
	bS = ie
	goto bK
j:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = aV
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = aU
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 20
	goto u
bL:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	R = in
	goto bM
bN:
	m.StepsLeft = b - 1
	ip = Fn9998(m, o)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		aS = y
		aT = o
		aU = bS
		aV = 0
		goto j
	}
	S = ip
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn10965(m, y, S, br, bs, 2)
	a = m.M
	b = m.StepsLeft
	cr = 1
	is = m.G1
	if is == cr {
		aS = y
		aT = o
		aU = S
		aV = cr
		goto j
	}
	goto bQ
bR:
	m.StepsLeft = b - 1
	iu = Fn4449(m, y, 0, 10)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		aS = y
		aT = o
		aU = S
		aV = 2
		goto j
	}
	bt = iu
	goto bS
bT:
	m.StepsLeft = b - 1
	ix = Fn9998(m, o)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		aS = bt
		aT = o
		aU = S
		aV = 3
		goto j
	}
	bT = ix
	goto bU
bV:
	cs = 1
	m.StepsLeft = b - 1
	Fn10965(m, bt, bT, br, bs, cs)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == cs {
		aS = bt
		aT = bT
		aU = S
		aV = 4
		goto j
	}
	goto u
R:
	ct = 0
	iM = m.G1
	if iM == 2 {
		goto bW
	}
	z = c
	p = 25231983
	bu = 731
	bv = 1
	bU = ct
bX:
	iW = m.G1
	if iW == 2 {
		goto bY
	}
	T = ct
bZ:
	i3 = m.G1
	cu = 0
	if base.B2i32(i3 == cu)|base.B2i32(T == cu) != 0 {
		goto b0
	}
	U = bU
b1:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(T == 1) != 0 {
		goto b2
	}
b3:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(T == 2) != 0 {
		goto b4
	}
	bw = z
b5:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(T == 3) != 0 {
		goto b6
	}
	bV = p
b7:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(T == 4) != 0 {
		goto b8
	}
l:
	jp = m.G1
	if jp == 1 {
		e = 9
		goto a
	}
	goto S
bW:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 20
	iQ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(aX)))
	iS = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	iU = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	iV = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	z = iR
	p = iV
	bu = iS
	bv = iT
	bU = iU
	goto bX
k:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = a1
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = a0
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 20
	goto l
bY:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	T = i2
	goto bZ
b0:
	m.StepsLeft = b - 1
	i4 = Fn9998(m, p)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		aY = z
		aZ = p
		a0 = bU
		a1 = 0
		goto k
	}
	U = i4
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn10965(m, z, U, bu, bv, 2)
	a = m.M
	b = m.StepsLeft
	cv = 1
	i7 = m.G1
	if i7 == cv {
		aY = z
		aZ = p
		a0 = U
		a1 = cv
		goto k
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	i9 = Fn4449(m, z, 0, 10)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		aY = z
		aZ = p
		a0 = U
		a1 = 2
		goto k
	}
	bw = i9
	goto b5
b6:
	m.StepsLeft = b - 1
	jc = Fn9998(m, p)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		aY = bw
		aZ = p
		a0 = U
		a1 = 3
		goto k
	}
	bV = jc
	goto b7
b8:
	cw = 1
	m.StepsLeft = b - 1
	Fn10965(m, bw, bV, bu, bv, cw)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == cw {
		aY = bw
		aZ = bV
		a0 = U
		a1 = 4
		goto k
	}
	goto l
	goto l
}
func Fn1205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, f, g int32
	var h, o, p, q, L, am, an, ao, ap, aq, ar, as, z, at, r, au int32
	var N, O, A, av, P, s, aw, ax, ay, az, aA, i, aB, aC, aD, aE int32
	var aF, t, u, j, Q, B, aG, aH, aI, aJ, aK, aL, aM, v, aN, aO int32
	var C, k, aP, R, aQ, aR, w, aS, aT, aU, l, x, aV, S, aW, aX int32
	var T, aY, D, aZ, E, a0, a1, U, a2, a3, a4, F, G, H, I, a5 int32
	var a6, a7, a8, a9, ba, n, bb, bc, bd, be, J, bf, bg, y, bh, bi int32
	var V, bj, b, bk, W, bl, bm, X, Y, bn, bo, bp, bq, br, bs, e int32
	var bt, bu, bv int32
	var Z, bw, bx, by, bz, bA, bB, bC, bD int64
	_ = a2
	K = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	f = l0
	g = l1
	h = l2
	o = l3
	p = l4
	q = l5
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
	r = base.B2i32(g == 0)
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	A = r
l:
	av = m.G1
	P = 0
	if base.B2i32(av == P)|base.B2i32(z == P) != 0 {
		goto m
	}
n:
	J = A
b:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	y = J
p:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(z == 1) != 0 {
		goto q
	}
	b = y
r:
	bk = m.G1
	if bk == 0 {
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
	o = ai
	p = aj
	q = ak
	L = al
	goto f
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = Y
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 28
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
	r = L
	goto j
k:
	if r != 0 {
		J = r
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
	s = 0
	aw = m.G1
	if aw == 2 {
		goto t
	}
	t = f
	u = 25235677
	j = s
	Q = s
	B = s
u:
	aG = m.G1
	if aG == 2 {
		goto v
	}
	v = s
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
	k = Q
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
	l = j
	x = B
C:
	aV = m.G1
	if l != 0 {
		goto D
	}
	S = 1
E:
	if S != 0 {
		goto F
	}
	E = l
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
	be = m.G1
	if be == 1 {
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
	t = aB
	u = aF
	j = aC
	Q = aD
	B = aE
	goto u
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = I
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = H
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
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
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	k = C
	goto y
z:
	m.StepsLeft = c - 1
	aQ = Fn9416(m, u, j)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		F = u
		G = j
		H = B
		I = 0
		goto a
	}
	w = aQ
	goto A
B:
	m.StepsLeft = c - 1
	aT = Fn1368(m, t)
	a = m.M
	c = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	l = aU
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
	D = l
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
	aX = Fn9997(m, 25213286, 13)
	a = m.M
	c = m.StepsLeft
	T = 1
	aY = m.G1
	if aY == T {
		F = w
		G = l
		H = x
		I = T
		goto a
	}
	D = aX
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[6])) = D
	goto P
H:
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	goto I
J:
	U = 1
	m.StepsLeft = c - 1
	a2 = Fn10885(m, x, E, U, k)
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
	m.StepsLeft = c - 1
	Fn1319(m, t)
	a = m.M
	c = m.StepsLeft
	m.G0 = k + 16
	goto d
o:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+204))
	y = bg
	goto p
q:
	m.StepsLeft = c - 1
	bi = Fn7413(m, y, 47, 76, 4)
	a = m.M
	c = m.StepsLeft
	V = 1
	bj = m.G1
	if bj == V {
		X = y
		Y = V
		goto c
	}
	b = bi
	goto r
s:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = Z
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 12032
	bw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	W = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = W + 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl&32767 | bm<<15
	by = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bD
	m.StepsLeft = c
	return b
}
func Fn1218(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	n = 25232005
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
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	A = aR
	goto B
C:
	m.StepsLeft = c - 1
	aT = Fn9524(m, A, n, y, z)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	C = a8
	D = a7
	goto p
q:
	E = 1
	m.StepsLeft = c - 1
	ba = Fn10885(m, D, C, E, g)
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
func Fn1256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, A, B, C, D, E, d, F, G, H, I, J, K, L, N, f int32
	var o, h, g, i, j, k, p, O, P, Q, R, S, T, U, q, V int32
	var t, r, W, X, l, Y, Z, n, aa, ab, u, ac, b, ad, v, ae int32
	var af, w, x, y, ag, ah, ai, aj, ak, al, e, am, an, ao int32
	var z, ap, aq, ar, as, at, au, av, aw int64
	s = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	f = l0
	o = l1
	h = l2
	g = l3
	i = l4
	j = l5
	k = l6
	p = s
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	q = s
e:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(q == t) != 0 {
		goto f
	}
	l = p
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	n = h
i:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(q == 1) != 0 {
		goto j
	}
	b = n
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 32
	E = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = *(*int32)(unsafe.Add(a, uint32(d)+28))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = F
	o = N
	h = G
	g = H
	i = I
	j = J
	k = K
	p = L
	goto c
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 32
	m.StepsLeft = c
	return 0
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	q = U
	goto e
f:
	r = 0
	m.StepsLeft = c - 1
	W = Fn1161(m, f, r, h, r, g)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		w = h
		x = p
		y = r
		goto a
	}
	l = W
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+204))
	n = Z
	goto i
j:
	m.StepsLeft = c - 1
	ab = Fn7413(m, n, 87, 80, 4)
	a = m.M
	c = m.StepsLeft
	u = 1
	ac = m.G1
	if ac == u {
		w = n
		x = l
		y = u
		goto a
	}
	b = ab
	goto k
l:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = z
	*(*int64)(unsafe.Add(a, uint32(b+12))) = z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 22272
	ap = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = b
	v = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = v + 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae&32767 | af<<15
	ar = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	m.StepsLeft = c
	return b
}
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, h, I, c int32
	var ac, ad, ae, aK, aL, aM, aN, aO, aP, aQ, i, aR, aS, af, aT, ag int32
	var f, d, j, aU, J, aV, k, aW, ah, aX, aY, K, aZ, L, ai, N int32
	var a0, O, P, l, a1, Q, a2, a3, a4, a5, a6, aj, a7, a8, ak, al int32
	var a9, ba, bb, bc, bd, be, bf, am, bg, bh, an, bi, w, n, bj, bk int32
	var ao, bl, bm, bn, bo, bp, bq, br, bs, bt, ap, bu, bv, bw, aq, ar int32
	var bx, as, x, o, y, by, bz, R, bA, bB, bC, bD, bE, p, bF, bG int32
	var bH, bI, bJ, z, A, q, at, S, bK, bL, bM, bN, bO, bP, bQ, B int32
	var bR, bS, T, r, bT, au, bU, bV, C, bW, bX, bY, s, D, bZ, av int32
	var b0, b1, aw, b2, U, b3, V, b4, b5, ax, b6, b7, b8, W, X, Y int32
	var Z, b9, ca, cb, cc, cd, ce, t, cf, cg, ch, ci, u, aa, ab, cj int32
	var ck, cl, ay, cm, E, F, G, H, cn, co, cp, cq, cr, cs, g, ct int32
	var cu, cv int32
	_ = b6
	v = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	h = l0
	I = l1
	c = l2
	ac = v
	ad = v
	ae = v
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	i = v
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	f = ac
	d = ad
	j = ae
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	k = d
n:
	aW = m.G1
	ah = 0
	if base.B2i32(aW == ah)|base.B2i32(i == ah) != 0 {
		goto o
	}
	K = c
p:
	aZ = m.G1
	if aZ == 0 {
		u = K
		aa = f
		ab = k
		goto c
	}
	L = K
	ai = f
	N = k
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	O = L
	P = ai
	l = N
s:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	as = P
u:
	x = O
	o = as
	y = l
d:
	by = m.G1
	if by == 0 {
		goto v
	}
w:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	u = x
	aa = o
	ab = y
c:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	ay = u
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = aE
	I = aJ
	c = aF
	ac = aG
	ad = aH
	ae = aI
	goto h
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = H
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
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
	i = aQ
	goto j
k:
	aS = m.G0
	af = aS - 16
	m.G0 = af
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = int32(uint32(aT)>>8) & 127
	f = ag - 63
	d = ag
	j = af
	goto l
m:
	switch f {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	J = 25313373
	switch d - 113 {
	case 0:
		x = c
		o = J
		y = d
		goto d
	case 1:
		L = c
		ai = J
		N = d
		goto q
	default:
		O = c
		P = J
		l = d
		goto s
	}
C:
	k = c + 4
	goto n
D:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aV&-32513 | 26112
	u = c
	aa = f
	ab = d
	goto c
o:
	m.StepsLeft = b - 1
	aX = Fn1330(m, h, c, k)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		E = c
		F = f
		G = k
		H = 0
		goto a
	}
	K = aX
	goto p
r:
	x = L
	o = 25308801
	y = N
	goto d
t:
	Q = 0
	a2 = m.G1
	if a2 == 2 {
		goto E
	}
	ak = Q
	al = Q
F:
	a9 = m.G1
	if a9 == 2 {
		goto G
	}
	am = Q
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	w = ak
	n = al
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
L:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(am == ao) != 0 {
		goto M
	}
N:
	bm = m.G1
	if bm == 0 {
		goto O
	}
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = 1
	bx = m.G1
	if bx == ar {
		E = O
		F = P
		G = l
		H = ar
		goto a
	}
	as = aq
	goto u
E:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = a8
	al = a7
	goto F
R:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = n
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = w
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	aq = 0
	goto e
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	am = bf
	goto H
I:
	bh = m.G0
	an = bh - 16
	m.G0 = an
	m.StepsLeft = b - 1
	bi = Fn7411(m, l)
	a = m.M
	b = m.StepsLeft
	w = bi
	n = an
	goto J
K:
	if w != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	goto L
M:
	m.StepsLeft = b - 1
	Fn5113(m, 25297502, n)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto R
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.G0 = n + 16
	aq = w
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	goto w
x:
	R = 0
	bA = m.G1
	if bA == 2 {
		goto S
	}
	z = h
	A = 25205775
	q = j
	at = R
	S = R
T:
	bK = m.G1
	if bK == 2 {
		goto U
	}
	B = R
V:
	bR = m.G1
	if bR == 0 {
		goto W
	}
	r = at
X:
	bT = m.G1
	au = 0
	if base.B2i32(bT == au)|base.B2i32(B == au) != 0 {
		goto Y
	}
	C = A
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	s = q
	D = S
ab:
	bZ = m.G1
	if s != 0 {
		goto ac
	}
	av = 1
ad:
	if av != 0 {
		goto ae
	}
	V = s
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
ah:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(B == 2) != 0 {
		goto ai
	}
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
f:
	ci = m.G1
	if ci == 1 {
		E = x
		F = o
		G = y
		H = 2
		goto a
	}
	goto y
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 20
	bE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	z = bF
	A = bJ
	q = bG
	at = bH
	S = bI
	goto T
b:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = Z
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(t))) = z
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = Y
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	goto f
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	B = bQ
	goto V
W:
	bS = m.G0
	T = bS - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = q
	r = T
	goto X
Y:
	m.StepsLeft = b - 1
	bU = Fn9416(m, A, q)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		W = A
		X = q
		Y = S
		Z = 0
		goto b
	}
	C = bU
	goto Z
aa:
	m.StepsLeft = b - 1
	bX = Fn1368(m, z)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	s = bY
	D = bX
	goto ab
ac:
	av = bZ
	goto ad
ae:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(B == 1) != 0 {
		goto al
	}
	U = s
am:
	b3 = m.G1
	if b3 == 0 {
		goto an
	}
ao:
	V = U
	goto af
al:
	m.StepsLeft = b - 1
	b1 = Fn9997(m, 25213286, 13)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b2 = m.G1
	if b2 == aw {
		W = C
		X = s
		Y = D
		Z = aw
		goto b
	}
	U = b1
	goto am
an:
	*(*int32)(unsafe.Add(a, _consts[6])) = U
	goto ao
ag:
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	goto ah
ai:
	ax = 1
	m.StepsLeft = b - 1
	b6 = Fn10885(m, D, V, ax, r)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == ax {
		W = C
		X = V
		Y = D
		Z = 2
		goto b
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1319(m, z)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + 16
	goto f
z:
	m.StepsLeft = b - 1
	ck = Fn1214(m, h, I, u)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		E = u
		F = aa
		G = ab
		H = 3
		goto a
	}
	ay = ck
	goto A
B:
	m.G0 = j + 16
	m.StepsLeft = b
	return ay
}
func Fn1452(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, b, f, l, n, g, h, o, i, j, p, q, r, e, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, c int64
	k = m.G0
	b = k + -64
	m.G0 = b
	f = l0 + 28
	l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	n = 128
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(n)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	h = 63 - g
	if h != 0 {
		base.MemoryFill(m, f+g+1, int32(0), h)
	} else {
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 56 <= uint32(o) {
		m.StepsLeft = d - 1
		Fn1450(m, l0, b)
		a = m.M
		d = m.StepsLeft
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = 3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i << (uint(j) % 32)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p<<(uint(j)%32) | int32(uint32(i)>>29)
	m.StepsLeft = d - 1
	Fn1450(m, l0, b)
	a = m.M
	d = m.StepsLeft
	if l1 != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(q)
		r = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = 8
		s = int32(uint32(r) >> (uint(e) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(s)
		t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(t)
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(u)
		v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(v)
		w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		x = int32(uint32(w) >> (uint(e) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(x)
		y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(y)
		z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(z)
		A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(A)
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		C = int32(uint32(B) >> (uint(e) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(C)
		D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(D)
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(E)
		F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(F)
		G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		H = int32(uint32(G) >> (uint(e) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(H)
		I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(I)
		J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(J)
		K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(K)
		L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		N = int32(uint32(L) >> (uint(e) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(N)
		O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(O)
		P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(P)
	} else {
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return 1
}
func Fn1532(m *base.Module, l0 int32) int32 {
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
	bj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e = bi
	aw = bl
	I = bk
	i = bj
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
	m.StepsLeft = b - 1
	ay = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ay
	bv = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bw = Fn10832(m, bv)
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
	Fn9568(m, c)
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
	bT = Fn5128(m, c, 25746300)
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
	Fn5227(m, c)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[9]))
	J = b3
	goto am
an:
	m.StepsLeft = b - 1
	Fn5083(m, J, 25238491, 0)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = b8
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5083(m, ab, 25252434, 0)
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
	cu = Fn11084(m, L)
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
	Fn9568(m, d)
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
	cR = Fn5128(m, d, 25746300)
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
	Fn5227(m, d)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[9]))
	N = c1
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5083(m, N, 25238491, 0)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = c6
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5083(m, ak, 25252434, 0)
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
	m.StepsLeft = b - 1
	a4 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a4
	do = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	m.StepsLeft = b - 1
	a5 = Fn10856(m, do)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto a2
	}
	a6 = 0
a3:
	m.G0 = ap + 16
	m.StepsLeft = b - 1
	dr = Fn10005(m, a6)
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
	dM = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	av = dM
	goto a9
ba:
	m.StepsLeft = b - 1
	dO = Fn4917(m, P, ar, as, at, au, av)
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
func Fn1611(m *base.Module, l0 int32) int32 {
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
	g = 25746364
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
	Fn5123(m, v, g)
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
	Fn5124(m, d, P)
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
	cg = *(*int32)(unsafe.Add(a, _consts[10]))
	E = cg
	F = aG ^ l - aG
	goto ak
al:
	aa = 1
	m.StepsLeft = b - 1
	ci = Fn4221(m, E, aa, aa)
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
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = cy
	goto z
A:
	m.StepsLeft = b - 1
	Fn5083(m, ad, 25186715, 0)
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
func Fn1615(m *base.Module, l0 int32) int32 {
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
	g = 25746364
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
	Fn5123(m, t, g)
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
	Fn5124(m, d, S)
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
	cb = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	cc = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	V = cb
	W = cc
	goto ap
aq:
	m.StepsLeft = b - 1
	ce = Fn9524(m, V, B, U, W)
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
	cJ = Fn4608(m, F)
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
	cM = Fn4640(m, X, Z)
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
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = c0
	goto F
G:
	m.StepsLeft = b - 1
	Fn5083(m, ac, 25186715, 0)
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
func Fn1791(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var f, i, ao, j, c, k, l, n, g, o, p, q, r, s, t, d int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, ap, N, O, P, Q, h, R, S, T, U, V, W, e, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = ao + f<<(uint(i)%32)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = f & 3
	if k != 0 {
		l = k
		n = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			g = n - 2
			o = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
			p = o - c
			if uint32(p) <= uint32(o) {
				q = p
			} else {
				q = 0
			}
			*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(q)
			r = l - 1
			if r != 0 {
				l = r
				n = g
				continue
			}
			break
			break
		}
		s = g
		t = f & -4
	} else {
		s = j
		t = f
	}
	if 3 <= uint32(f-i) {
		d = s - 8
		u = t
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			v = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
			w = v - c
			if uint32(w) <= uint32(v) {
				x = w
			} else {
				x = 0
			}
			*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(x)
			y = d + 6
			z = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
			A = z - c
			if uint32(A) <= uint32(z) {
				B = A
			} else {
				B = 0
			}
			*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(B)
			C = d + 4
			D = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
			E = D - c
			if uint32(E) <= uint32(D) {
				F = E
			} else {
				F = 0
			}
			*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(F)
			G = d + 2
			H = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
			I = H - c
			if uint32(I) <= uint32(H) {
				J = I
			} else {
				J = 0
			}
			*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(J)
			K = u - 4
			if K != 0 {
				d = d - 8
				u = K
				continue
			}
			break
			break
		}
	} else {
	}
	L = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	N = ap + c<<(uint(L)%32)
	O = c & 3
	if O == 0 {
		V = N
		W = c
	} else {
		P = O
		Q = N
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = Q - 2
			R = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
			S = R - c
			if uint32(S) <= uint32(R) {
				T = S
			} else {
				T = 0
			}
			*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(T)
			U = P - 1
			if U != 0 {
				P = U
				Q = h
				continue
			}
			break
			break
		}
		V = h
		W = c & -4
	}
	if 3 <= uint32(c-L) {
		e = V - 8
		X = W
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			Y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
			Z = Y - c
			if uint32(Z) <= uint32(Y) {
				aa = Z
			} else {
				aa = 0
			}
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aa)
			ab = e + 6
			ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
			ad = ac - c
			if uint32(ad) <= uint32(ac) {
				ae = ad
			} else {
				ae = 0
			}
			*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(ae)
			af = e + 4
			ag = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
			ah = ag - c
			if uint32(ah) <= uint32(ag) {
				ai = ah
			} else {
				ai = 0
			}
			*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(ai)
			aj = e + 2
			ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
			al = ak - c
			if uint32(al) <= uint32(ak) {
				am = al
			} else {
				am = 0
			}
			*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(am)
			an = X - 4
			if an != 0 {
				e = e - 8
				X = an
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
func Fn1851(m *base.Module, l0 int32, l1 int32) int32 {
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
	if q == 27709880 {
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
	Fn5123(m, f, 27709880)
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
	Fn1925(m, s, y, 0)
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
	Fn5124(m, c, 25238374)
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
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	C = aw
	goto A
B:
	m.StepsLeft = b - 1
	Fn5083(m, C, 25169620, 0)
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
func Fn1876(m *base.Module, l0 int32, l1 int32) int32 {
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
	if at == 27709968 {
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
	Fn5123(m, t, 27709968)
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
	Fn5124(m, h, 25269485)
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
	cz = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = cz
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5083(m, ab, 25238431, 0)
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
	cE = *(*int32)(unsafe.Add(a, _consts[13]))
	aw = cE
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5083(m, aw, 25191789, 0)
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
	db = Fn7669(m, ag, 5, 25250815, 3377)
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
	dF = Fn7626(m, F)
	a = m.M
	b = m.StepsLeft
	ay = dF
	goto aN
aO:
	m.StepsLeft = b - 1
	dH = Fn9561(m, ay, F)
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
	ec = Fn9527(m, c, ao)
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
	eg = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = eg
	goto E
F:
	m.StepsLeft = b - 1
	Fn5083(m, aK, 25236046, 0)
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
func Fn1877(m *base.Module, l0 int32, l1 int32) int32 {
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
	if at == 27709968 {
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
	Fn5123(m, t, 27709968)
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
	Fn5124(m, h, 25269485)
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
	cz = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = cz
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5083(m, ab, 25238431, 0)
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
	cE = *(*int32)(unsafe.Add(a, _consts[13]))
	aw = cE
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5083(m, aw, 25191789, 0)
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
	db = Fn7669(m, ag, 5, 25250815, 3377)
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
	dF = Fn7626(m, F)
	a = m.M
	b = m.StepsLeft
	ay = dF
	goto aN
aO:
	m.StepsLeft = b - 1
	dH = Fn9561(m, ay, F)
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
	ec = Fn9527(m, c, ao)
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
	eg = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = eg
	goto E
F:
	m.StepsLeft = b - 1
	Fn5083(m, aK, 25236046, 0)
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
func Fn1933(m *base.Module, l0 int32) int32 {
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
	if t == 27709968 {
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
	Fn5123(m, f, 27709968)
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
	Fn5124(m, c, 25269485)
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
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	n = ao
	goto w
x:
	m.StepsLeft = b - 1
	Fn5083(m, n, 25238431, 0)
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
	at = *(*int32)(unsafe.Add(a, _consts[13]))
	w = at
	goto C
D:
	m.StepsLeft = b - 1
	Fn5083(m, w, 25191789, 0)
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
func Fn1955(m *base.Module, l0 int32) int32 {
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
	Fn1943(m, f)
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
	bO = Fn1919(m, f)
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
	c7 = *(*int32)(unsafe.Add(a, uint32((c6^U)&255<<2)+uint32(_consts[14])))
	ai = c7 ^ int32(uint32(U)>>8)
	if q == 1 {
		r = ai
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	br = 2
	c9 = *(*int32)(unsafe.Add(a, uint32((c8^ai)&255<<(uint(br)%32))+uint32(_consts[14])))
	aj = c9 ^ int32(uint32(ai)>>8)
	if q == br {
		r = aj
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	db = *(*int32)(unsafe.Add(a, uint32((da^aj)&255<<2)+uint32(_consts[14])))
	ak = db ^ int32(uint32(aj)>>8)
	if q == 3 {
		r = ak
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	dd = *(*int32)(unsafe.Add(a, uint32((dc^ak)&255<<2)+uint32(_consts[14])))
	al = dd ^ int32(uint32(ak)>>8)
	if q == 4 {
		r = al
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	df = *(*int32)(unsafe.Add(a, uint32((de^al)&255<<2)+uint32(_consts[14])))
	am = df ^ int32(uint32(al)>>8)
	if q == 5 {
		r = am
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	dh = *(*int32)(unsafe.Add(a, uint32((dg^am)&255<<2)+uint32(_consts[14])))
	an = dh ^ int32(uint32(am)>>8)
	if q == 6 {
		r = an
		goto a
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	dj = *(*int32)(unsafe.Add(a, uint32((di^an)&255<<2)+uint32(_consts[14])))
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
	bV = *(*int32)(unsafe.Add(a, uint32((bU^N)&255<<2)+uint32(_consts[14])))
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
	bX = *(*int32)(unsafe.Add(a, uint32((bW^Z)&255<<(uint(aa)%32))+uint32(_consts[14])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32((bY^ab)&255<<2)+uint32(_consts[14])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32((b0^ac)&255<<2)+uint32(_consts[14])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(z)%32))&g)+uint32(_consts[15])))
	A = 14
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(A)%32))&g)+uint32(_consts[16])))
	B = 6
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(B)%32))&g)+uint32(_consts[17])))
	C = 255
	D = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(O&C<<(uint(D)%32))+uint32(_consts[18])))
	aK = b3 ^ (b4 ^ (b5 ^ b6))
	b7 = *(*int32)(unsafe.Add(a, uint32(u+16)))
	P = b7 ^ aI
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(z)%32))&g)+uint32(_consts[15])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(A)%32))&g)+uint32(_consts[16])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(B)%32))&g)+uint32(_consts[17])))
	cb = *(*int32)(unsafe.Add(a, uint32(P&C<<(uint(D)%32))+uint32(_consts[18])))
	aL = b8 ^ (b9 ^ (ca ^ cb))
	cc = *(*int32)(unsafe.Add(a, uint32(u+12)))
	Q = cc ^ aH
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(z)%32))&g)+uint32(_consts[15])))
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(A)%32))&g)+uint32(_consts[16])))
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(B)%32))&g)+uint32(_consts[17])))
	cg = *(*int32)(unsafe.Add(a, uint32(Q&C<<(uint(D)%32))+uint32(_consts[18])))
	aM = cd ^ (ce ^ (cf ^ cg))
	ch = *(*int32)(unsafe.Add(a, uint32(u+8)))
	R = ch ^ aF
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(z)%32))&g)+uint32(_consts[15])))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(A)%32))&g)+uint32(_consts[16])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(B)%32))&g)+uint32(_consts[17])))
	cl = *(*int32)(unsafe.Add(a, uint32(R&C<<(uint(D)%32))+uint32(_consts[18])))
	aN = ci ^ (cj ^ (ck ^ cl))
	cm = *(*int32)(unsafe.Add(a, uint32(u+4)))
	S = cm ^ aG
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(z)%32))&g)+uint32(_consts[15])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(A)%32))&g)+uint32(_consts[16])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(B)%32))&g)+uint32(_consts[17])))
	cq = *(*int32)(unsafe.Add(a, uint32(S&C<<(uint(D)%32))+uint32(_consts[18])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(aW&d<<(uint(e)%32))+uint32(_consts[14])))
	aX = int32(uint32(aW)>>(uint(c)%32)) ^ cw
	cx = *(*int32)(unsafe.Add(a, uint32(aX&d<<(uint(e)%32))+uint32(_consts[14])))
	aY = int32(uint32(aX)>>(uint(c)%32)) ^ cx
	cy = *(*int32)(unsafe.Add(a, uint32(aY&d<<(uint(e)%32))+uint32(_consts[14])))
	aZ = int32(uint32(aY)>>(uint(c)%32)) ^ cy
	cz = *(*int32)(unsafe.Add(a, uint32(aZ&d<<(uint(e)%32))+uint32(_consts[14])))
	a0 = cu ^ (cz ^ aT) ^ int32(uint32(aZ)>>(uint(c)%32))
	cA = *(*int32)(unsafe.Add(a, uint32(a0&d<<(uint(e)%32))+uint32(_consts[14])))
	a1 = int32(uint32(a0)>>(uint(c)%32)) ^ cA
	cB = *(*int32)(unsafe.Add(a, uint32(a1&d<<(uint(e)%32))+uint32(_consts[14])))
	a2 = int32(uint32(a1)>>(uint(c)%32)) ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(a2&d<<(uint(e)%32))+uint32(_consts[14])))
	a3 = int32(uint32(a2)>>(uint(c)%32)) ^ cC
	cD = *(*int32)(unsafe.Add(a, uint32(a3&d<<(uint(e)%32))+uint32(_consts[14])))
	a4 = ct ^ (cD ^ aS) ^ int32(uint32(a3)>>(uint(c)%32))
	cE = *(*int32)(unsafe.Add(a, uint32(a4&d<<(uint(e)%32))+uint32(_consts[14])))
	a5 = int32(uint32(a4)>>(uint(c)%32)) ^ cE
	cF = *(*int32)(unsafe.Add(a, uint32(a5&d<<(uint(e)%32))+uint32(_consts[14])))
	a6 = int32(uint32(a5)>>(uint(c)%32)) ^ cF
	cG = *(*int32)(unsafe.Add(a, uint32(a6&d<<(uint(e)%32))+uint32(_consts[14])))
	a7 = int32(uint32(a6)>>(uint(c)%32)) ^ cG
	cH = *(*int32)(unsafe.Add(a, uint32(a7&d<<(uint(e)%32))+uint32(_consts[14])))
	a8 = cs ^ (cH ^ aU) ^ int32(uint32(a7)>>(uint(c)%32))
	cI = *(*int32)(unsafe.Add(a, uint32(a8&d<<(uint(e)%32))+uint32(_consts[14])))
	a9 = int32(uint32(a8)>>(uint(c)%32)) ^ cI
	cJ = *(*int32)(unsafe.Add(a, uint32(a9&d<<(uint(e)%32))+uint32(_consts[14])))
	ba = int32(uint32(a9)>>(uint(c)%32)) ^ cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ba&d<<(uint(e)%32))+uint32(_consts[14])))
	bb = int32(uint32(ba)>>(uint(c)%32)) ^ cK
	cL = *(*int32)(unsafe.Add(a, uint32(bb&d<<(uint(e)%32))+uint32(_consts[14])))
	bc = cr ^ (cL ^ aV) ^ int32(uint32(bb)>>(uint(c)%32))
	cM = *(*int32)(unsafe.Add(a, uint32(bc&d<<(uint(e)%32))+uint32(_consts[14])))
	bd = int32(uint32(bc)>>(uint(c)%32)) ^ cM
	cN = *(*int32)(unsafe.Add(a, uint32(bd&d<<(uint(e)%32))+uint32(_consts[14])))
	be = int32(uint32(bd)>>(uint(c)%32)) ^ cN
	cO = *(*int32)(unsafe.Add(a, uint32(be&d<<(uint(e)%32))+uint32(_consts[14])))
	bf = int32(uint32(be)>>(uint(c)%32)) ^ cO
	cP = *(*int32)(unsafe.Add(a, uint32(bf&d<<(uint(e)%32))+uint32(_consts[14])))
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
	cR = *(*int32)(unsafe.Add(a, uint32((cQ^ag)&o<<(uint(l)%32))+uint32(_consts[14])))
	j = 8
	bh = cR ^ int32(uint32(ag)>>(uint(j)%32))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	cT = *(*int32)(unsafe.Add(a, uint32((cS^bh)&o<<(uint(l)%32))+uint32(_consts[14])))
	bi = int32(uint32(bh)>>(uint(j)%32)) ^ cT
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	cV = *(*int32)(unsafe.Add(a, uint32((cU^bi)&o<<(uint(l)%32))+uint32(_consts[14])))
	bj = int32(uint32(bi)>>(uint(j)%32)) ^ cV
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	cX = *(*int32)(unsafe.Add(a, uint32((cW^bj)&o<<(uint(l)%32))+uint32(_consts[14])))
	bk = int32(uint32(bj)>>(uint(j)%32)) ^ cX
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	cZ = *(*int32)(unsafe.Add(a, uint32((cY^bk)&o<<(uint(l)%32))+uint32(_consts[14])))
	bl = int32(uint32(bk)>>(uint(j)%32)) ^ cZ
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	c1 = *(*int32)(unsafe.Add(a, uint32((c0^bl)&o<<(uint(l)%32))+uint32(_consts[14])))
	bm = int32(uint32(bl)>>(uint(j)%32)) ^ c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	c3 = *(*int32)(unsafe.Add(a, uint32((c2^bm)&o<<(uint(l)%32))+uint32(_consts[14])))
	bn = int32(uint32(bm)>>(uint(j)%32)) ^ c3
	bo = 7
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bo))))
	c5 = *(*int32)(unsafe.Add(a, uint32((c4^bn)&o<<(uint(l)%32))+uint32(_consts[14])))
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
	Fn1944(m, f, bu)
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
	dr = *(*int32)(unsafe.Add(a, _consts[12]))
	V = dr
	goto x
y:
	m.StepsLeft = b - 1
	Fn5083(m, V, 25270047, 0)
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
	dw = *(*int32)(unsafe.Add(a, _consts[19]))
	ao = dw
	goto D
E:
	m.StepsLeft = b - 1
	Fn5083(m, ao, 25282579, 0)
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
func Fn3007(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, H, I, J, K, L, h, N, O, P, Q, f, g, t, u, R int32
	var S, T, U, V, W, X, l, Y, Z, v, aa, n, e, ab, w, x int32
	var ac, c, o, y, p, i, q, ad, j, ae, af, z, ag, A, ah, B int32
	var r, ai, C, aj, s, ak, al, am, D, an, E, ao, ap, F, G, aq int32
	var ar, as, at, au, av, k, aw, ax, ay int32
	d = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	f = l0
	g = l1
	t = d
	u = d
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	l = d
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	n = d
	e = u
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	w = n
	x = d
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	r = t
l:
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(l == C) != 0 {
		goto m
	}
n:
	s = r
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
q:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
a:
	ap = m.G1
	if ap == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
c:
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
	f = N
	g = Q
	t = O
	u = P
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = G
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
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
	l = X
	goto f
g:
	Z = m.G0
	v = Z - 16
	m.G0 = v
	aa = *(*int32)(unsafe.Add(a, uint32(g)+44))
	n = base.B2i32(aa == 0)
	e = v
	goto h
i:
	if n != 0 {
		goto a
	}
	w = g
	x = 1
	goto j
k:
	o = w
	p = d
	q = x
	c = o
	y = p
	i = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = y
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad | 256
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if j == 0 {
		s = i
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if ae != 0 {
		z = 25304740
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if af == 0 {
		o = j
		p = c
		q = i + 1
		c = o
		y = p
		i = q
		goto u
	}
	z = 25307749
v:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = (ag + 120) & 255
	if uint32(A) <= 2 {
		goto w
	}
	B = 25314983
x:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	r = i + 1
	goto l
w:
	ah = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[20])))
	B = ah
	goto x
m:
	m.StepsLeft = b - 1
	Fn2347(m, f, 25264430, e)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		F = r
		G = 0
		goto b
	}
	goto n
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if al&6 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(am)+144))
	if D <= 0 {
		goto a
	}
	if s <= D {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn2347(m, f, 25308125, 0)
	a = m.M
	b = m.StepsLeft
	E = 1
	ao = m.G1
	if ao == E {
		F = s
		G = E
		goto b
	}
	goto a
s:
	m.G0 = e + 16
	goto t
}
func Fn3155(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, an, ao, r int32
	var g, z, A, s, B, C, t, ap, aq, ar, as, at, au, av, u, aw int32
	var ax, D, E, F, c, l, v, i, ay, G, H, j, I, k, n, az int32
	var aA, o, aB, w, p, aC, J, aD, aE, K, aF, aG, L, x, h, aH int32
	var N, q, O, P, Q, R, S, T, U, V, aI, aJ, W, aK, aL, X int32
	var Y, Z, aa, ab, aM, aN, aO, aP, aQ, aR, e, aS, aT, aU int32
	var y int64
	_ = aJ
	f = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	r = l0
	g = l1
	z = f
	A = f
	s = f
	B = f
	C = f
	t = f
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	u = f
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	c = z
	l = A
	v = B
	i = C
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	G = l
	H = t
j:
	j = G
	I = s
	k = v
	n = H
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = m.G1
	if az == 0 {
		goto l
	}
	o = I
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	p = o
o:
	aC = m.G1
	J = 0
	if base.B2i32(aC == J)|base.B2i32(u == J) != 0 {
		goto p
	}
	K = k
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	L = K
s:
	x = p
	h = L
a:
	aH = m.G1
	if aH == 0 {
		goto t
	}
	P = j
	Q = x
	R = n
u:
	S = P
	T = Q
	U = h
	V = R
v:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 32
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = ah
	g = ao
	z = ai
	A = aj
	s = ak
	B = al
	C = am
	t = an
	goto d
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ab
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aa
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 32
	m.StepsLeft = b
	return
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	u = av
	goto f
g:
	ax = m.G0
	D = ax - 32
	m.G0 = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+40))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	c = D
	l = base.B2i32(F <= 0)
	v = F
	i = E
	goto h
i:
	if l != 0 {
		S = l
		T = s
		U = v
		V = t
		goto v
	}
	G = i + 8
	H = 0
	goto j
l:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+60))
	o = base.B2i32(aA == 0)
	goto m
n:
	if o != 0 {
		x = o
		h = k
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1489
	if w == 0 {
		x = w
		h = k
		goto a
	}
	p = w
	goto o
p:
	m.StepsLeft = b - 1
	aD = Fn2502(m, c, p)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		X = j
		Y = p
		Z = k
		aa = n
		ab = 0
		goto b
	}
	K = aD
	goto q
r:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	L = aG
	goto s
t:
	N = j + 16
	q = n + 1
	O = base.B2i32(q < h)
	if q < h {
		j = N
		I = O
		k = h
		n = q
		goto k
	}
	P = N
	Q = O
	R = q
	goto u
w:
	m.StepsLeft = b - 1
	aJ = Fn3135(m, r, 1490, i)
	a = m.M
	b = m.StepsLeft
	W = 1
	aK = m.G1
	if aK == W {
		X = S
		Y = T
		Z = U
		aa = V
		ab = W
		goto b
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	m.G0 = c + 32
	goto z
}
func Fn3380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, F, G, H, I, J, i, K, L, N, O, f, h, n, o, P int32
	var Q, R, S, T, U, V, p, W, X, q, r, s, d, c, t, u int32
	var v, Y, w, x, y, z, Z, aa, ab, ac, j, A, ad, B, ae, af int32
	var C, ag, l, ah, D, ai, aj, ak, al, E, g, am, an, ao, ap, aq int32
	var ar, as, k, at, au, av int32
	_ = ai
	e = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	f = l0
	h = l1
	n = e
	o = e
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	p = e
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	d = n
	c = o
	t = e
	u = e
	v = e
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	l = h
j:
	ah = m.G1
	D = 0
	if base.B2i32(ah == D)|base.B2i32(p == D) != 0 {
		goto k
	}
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	E = d
n:
	g = E
a:
	am = m.G1
	if am == 0 {
		goto o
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
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = K
	h = L
	n = O
	o = N
	goto d
p:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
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
	p = V
	goto f
g:
	X = m.G0
	q = X - 32
	m.G0 = q
	r = l2*48 + h
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+20))))
	d = 0
	c = q
	t = r
	u = s & 64
	v = s
	goto h
i:
	if u != 0 {
		g = d
		goto a
	}
	w = 8
	x = t + w
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = y & 1
	if v&w != 0 {
		goto q
	}
	if z != 0 {
		g = d
		goto a
	}
r:
	if y&3 == 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if ab&64 == 0 {
		goto b
	}
	if l2 <= 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+36))
	j = h + 20
	A = l2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ac != ad {
		goto t
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae&64 != 0 {
		g = d
		goto a
	}
b:
	af = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	if l3 != 0 {
		goto u
	}
	C = 1458
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1459
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	ag = 3
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ag)
	l = c + 4
	goto j
q:
	if z == 0 {
		g = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if Z == aa {
		goto r
	}
	g = d
	goto a
t:
	B = A - 1
	if B != 0 {
		j = j + 48
		A = B
		goto s
	}
	goto b
u:
	C = 1536
	goto v
k:
	m.StepsLeft = b - 1
	ai = Fn2502(m, l, f)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto p
	}
	goto l
m:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	E = al
	goto n
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
}
func Fn3408(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = Fn2551(m, l, p, w, 67, d)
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
	ax = Fn2496(m, au, r+8, av, aw)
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
	Fn2415(m, h)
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
func Fn3445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aW, aX, aY, aZ, a0, c, a1, a2, a3, a4, a5, a6, a7, p, q int32
	var g, aa, F, G, H, a8, a9, ba, bb, bc, bd, be, I, bf, bg, r int32
	var bh, ab, j, ac, bi, bj, s, bk, ad, k, bl, bm, bn, bo, bp, d int32
	var bq, br, bs, bt, bu, bv, bw, t, u, h, ae, J, K, L, bx, by int32
	var bz, bA, bB, bC, bD, N, bE, bF, v, bG, af, l, ag, bH, bI, w int32
	var bJ, ah, bK, bL, O, ai, aj, ak, al, P, am, bM, bN, Q, bO, bP int32
	var an, ao, n, ap, aq, R, bQ, ar, bR, x, y, bS, bT, z, bU, bV int32
	var as, bW, A, bX, bY, at, au, S, bZ, T, av, b0, aw, ax, ay, az int32
	var aA, aB, b1, b2, b3, b4, b5, b6, e, b7, b8, b9, ca, cb, U, aC int32
	var aD, aE, aF, V, aG, cc, cd, W, ce, cf, aH, aI, o, aJ, aK, X int32
	var cg, aL, ch, B, C, ci, cj, D, ck, cl, aM, cm, E, cn, co, aN int32
	var aO, Y, cp, Z, aP, cq, aQ, aR, aS, aT, aU, aV, cr, cs, ct, cu int32
	var cv, cw, f, cx, cy, cz int32
	i = 0
	aW = m.G1
	if aW == 2 {
		goto g
	}
	p = l0
	q = l1
	g = l2
	aa = i
	F = i
	G = i
	H = i
h:
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	I = i
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	r = aa
l:
	bh = m.G1
	if r != 0 {
		goto m
	}
	ab = 1
n:
	if ab != 0 {
		goto o
	}
	V = p
	aG = r
p:
	cc = m.G1
	if cc == 0 {
		goto q
	}
	W = aG
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	aH = W
	aI = H
t:
	o = aH
	aJ = F
	aK = G
	X = aI
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto v
	}
	B = aJ
	C = aK
w:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	D = B
y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(I == 1) != 0 {
		goto z
	}
	E = D
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	aO = E
C:
	Y = aO
c:
	cp = m.G1
	if cp == 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = a1
	q = a7
	g = a2
	aa = a3
	F = a4
	G = a5
	H = a6
	goto h
d:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aV
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aU
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 28
	m.StepsLeft = b
	return
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	I = be
	goto j
k:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(bg != 44)
	goto l
m:
	ab = bh
	goto n
o:
	j = p
	ac = r
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi == 0 {
		goto F
	}
	s = ac
G:
	bk = m.G1
	ad = 0
	if base.B2i32(bk == ad)|base.B2i32(I == ad) != 0 {
		goto H
	}
I:
	cb = m.G1
	if cb == 0 {
		goto J
	}
	aE = j
	aF = s
K:
	V = aE
	aG = aF
	goto p
F:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = bj
	goto G
H:
	k = 0
	bl = m.G1
	if bl == 2 {
		goto L
	}
	t = s
	u = q
	h = g
	ae = k
	J = k
	K = k
	L = k
M:
	bx = m.G1
	if bx == 2 {
		goto N
	}
	N = k
O:
	bE = m.G1
	if bE == 0 {
		goto P
	}
	v = ae
Q:
	bG = m.G1
	if v != 0 {
		goto R
	}
	af = 1
S:
	if af != 0 {
		goto T
	}
	P = t
	am = v
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	Q = am
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	an = Q
	ao = L
Y:
	n = an
	ap = J
	aq = K
	R = ao
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
	x = ap
	y = aq
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	z = x
ad:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(N == 1) != 0 {
		goto ae
	}
	A = z
af:
	bX = m.G1
	if bX == 0 {
		goto ag
	}
	au = A
ah:
	S = au
e:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
b:
	ca = m.G1
	if ca == 1 {
		aQ = j
		aR = s
		aS = F
		aT = G
		aU = H
		aV = 0
		goto d
	}
	goto I
L:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 28
	bp = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = bq
	u = bw
	h = br
	ae = bs
	J = bt
	K = bu
	L = bv
	goto M
f:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aB
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aA
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 28
	goto b
N:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	N = bD
	goto O
P:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = base.B2i32(bF != 44)
	goto Q
R:
	af = bG
	goto S
T:
	l = t
	ag = v
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto ak
	}
	w = ag
al:
	bJ = m.G1
	ah = 0
	if base.B2i32(bJ == ah)|base.B2i32(N == ah) != 0 {
		goto am
	}
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	ak = l
	al = w
ap:
	P = ak
	am = al
	goto U
ak:
	bI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	w = bI
	goto al
am:
	m.StepsLeft = b - 1
	Fn3445(m, w, u, h)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aw = l
		ax = w
		ay = J
		az = K
		aA = L
		aB = 0
		goto f
	}
	goto an
ao:
	O = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aj = base.B2i32(ai == 44)
	if ai == 44 {
		l = O
		ag = aj
		goto aj
	}
	ak = O
	al = aj
	goto ap
V:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = base.B2i32(bN <= 0)
	goto W
X:
	if Q != 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+24))
	an = bP
	ao = 0
	goto Y
aa:
	ar = n + 10
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	x = bR & 4
	y = ar
	goto ab
ac:
	if x != 0 {
		S = x
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	z = bT
	goto ad
ae:
	m.StepsLeft = b - 1
	bV = Fn3319(m, 0, z, P, u)
	a = m.M
	b = m.StepsLeft
	as = 1
	bW = m.G1
	if bW == as {
		aw = P
		ax = n
		ay = z
		az = y
		aA = R
		aB = as
		goto f
	}
	A = bV
	goto af
ag:
	if A != 0 {
		S = A
		goto e
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	at = bY | 4
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(at)
	au = at
	goto ah
ai:
	T = R + 1
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b0 = base.B2i32(T < av)
	if T < av {
		n = n + 48
		ap = S
		aq = b0
		R = T
		goto Z
	}
	goto b
J:
	U = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aD = base.B2i32(aC == 44)
	if aC == 44 {
		j = U
		ac = aD
		goto E
	}
	aE = U
	aF = aD
	goto K
q:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = base.B2i32(cd <= 0)
	goto r
s:
	if W != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aH = cf
	aI = 0
	goto t
v:
	aL = o + 10
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	B = ch & 4
	C = aL
	goto w
x:
	if B != 0 {
		Y = B
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	D = cj
	goto y
z:
	m.StepsLeft = b - 1
	cl = Fn3319(m, 0, D, V, q)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cm = m.G1
	if cm == aM {
		aQ = V
		aR = o
		aS = D
		aT = C
		aU = X
		aV = aM
		goto d
	}
	E = cl
	goto A
B:
	if E != 0 {
		Y = E
		goto c
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aN = co | 4
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aN)
	aO = aN
	goto C
D:
	Z = X + 1
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cq = base.B2i32(Z < aP)
	if Z < aP {
		o = o + 48
		aJ = Y
		aK = cq
		X = Z
		goto u
	}
	goto a
	goto a
}
func Fn3476(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, I, J, K, L, N, h, O, P, Q, R, f, e, v, w, S int32
	var T, U, V, W, X, Y, o, Z, x, aa, d, y, i, ab, ac, z int32
	var ad, A, ae, af, p, ag, b, ah, ai, aj, ak, al, am, B, an, C int32
	var l, ao, n, ap, D, q, aq, r, ar, E, F, as, at, au, av, aw int32
	var ax, j, ay, az, aA int32
	var aB, G, s, t, H, g, aC, u int64
	k = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	f = l0
	e = l1
	v = k
	w = k
	G = 0
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	o = k
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	d = v
	y = k
	i = w
	t = G
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	g = t
k:
	ac = m.G1
	if d != 0 {
		goto l
	}
	z = 1
m:
	if z != 0 {
		goto n
	}
	b = f
o:
	ah = m.G1
	if ah == 0 {
		goto p
	}
q:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	C = b
s:
	l = C
t:
	ao = m.G1
	if ao == 0 {
		goto u
	}
	n = l
a:
	ap = m.G1
	if ap != 0 {
		goto v
	}
	D = d
w:
	q = D
x:
	aq = m.G1
	if aq == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 24
	N = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(h)+12))
	R = *(*int32)(unsafe.Add(a, uint32(h)+20))
	f = O
	e = P
	v = Q
	w = R
	G = aB
	goto e
c:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 24
	m.StepsLeft = c
	return 0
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
	x = *(*int32)(unsafe.Add(a, uint32(e)+40))
	s = base.I64_extend_i32_s(x)
	aa = *(*int32)(unsafe.Add(a, uint32(e)+36))
	d = aa
	y = base.B2i32(s&(s-1) != 0)
	i = x
	t = s
	goto i
j:
	if y != 0 {
		n = f
		goto a
	}
	if i != 0 {
		goto z
	}
	H = 24
A:
	g = H
	goto k
z:
	H = t * 48
	goto A
l:
	z = ac
	goto m
n:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(o == A) != 0 {
		goto B
	}
	p = f
C:
	ag = m.G1
	if ag == 0 {
		l = p
		goto t
	}
	b = p
	goto o
B:
	m.StepsLeft = c - 1
	ae = Fn2303(m, f, g)
	a = m.M
	c = m.StepsLeft
	af = m.G1
	if af == 1 {
		E = f
		F = 0
		goto c
	}
	p = ae
	goto C
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(ai) <= uint32(d) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aj) <= uint32(d) {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if uint32(d) < uint32(ak) {
		goto b
	}
	aC = int64(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	if uint64(g) <= uint64(aC) {
		n = b
		goto a
	}
b:
	goto q
D:
	if uint64(g) < 129 {
		n = b
		goto a
	}
	goto b
r:
	m.StepsLeft = c - 1
	am = Fn2304(m, b, d, g)
	a = m.M
	c = m.StepsLeft
	B = 1
	an = m.G1
	if an == B {
		E = b
		F = B
		goto c
	}
	C = am
	goto s
u:
	if l != 0 {
		q = l
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = d
	m.StepsLeft = c
	return -1
v:
	D = n
	goto w
y:
	r = i*24 + q
	u = 0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(r))) = u
	ar = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	m.StepsLeft = c
	return i
}
func Fn3534(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, j, Q, R, S, t, k, u, T, U, V int32
	var W, X, Y, Z, n, aa, ab, v, c, o, ac, ad, w, f, ae, af int32
	var ag, ah, x, y, g, z, e, h, ai, A, B, aj, ak, al, C, D int32
	var am, an, E, i, ao, p, ap, F, aq, ar, G, H, as, at, au, av int32
	var aw, ax, l, ay, az, aA int32
	var aB, I, aC, J, aD, d, q int64
	var r float64
	_ = ah
	s = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	t = l0
	k = l2
	u = s
	I = 0
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	n = s
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	g = t
	z = l1
	e = k
	h = u
	q = I
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
k:
	al = m.G1
	C = 0
	if base.B2i32(al == C)|base.B2i32(n == C) != 0 {
		goto l
	}
	E = g
m:
	i = E
b:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	p = i
o:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int64)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+16))
	t = Q
	k = R
	u = S
	I = aB
	goto e
c:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = h
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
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
	n = Z
	goto g
h:
	ab = m.G0
	v = ab - 16
	m.G0 = v
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if o&36 != 0 {
		goto t
	}
	if o&8 != 0 {
		goto u
	}
	J = 0
	if o&18 == 0 {
		d = J
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac == 0 {
		d = J
		goto a
	}
	ad = m.G0
	w = 16
	f = ad - w
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	m.StepsLeft = b - 1
	ah = Fn2496(m, ae, f+8, af, ag)
	a = m.M
	b = m.StepsLeft
	aD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + w
	d = aD
a:
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = 0
	g = y
	z = base.B2i32(x == y)
	e = x
	h = v
	q = d
	goto i
t:
	aC = *(*int64)(unsafe.Add(a, uint32(c)))
	d = aC
	goto a
u:
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(r, float64(-9.223372036854775e+18)) != 0 {
		goto v
	}
	if base.F64_gt(r, float64(9.223372036854775e+18)) != 0 {
		goto w
	}
	d = base.I64_trunc_sat_f64_s(r)
	goto a
v:
	d = int64(-9223372036854775807 - 1)
	goto a
w:
	d = 9223372036854775807
	goto a
j:
	if z != 0 {
		i = g
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	B = 514
	if A&B != B {
		goto x
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aj == 1 {
		ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
		i = ak
		goto b
	}
x:
	if A&1 != 0 {
		i = g
		goto b
	}
	goto k
l:
	D = 1
	m.StepsLeft = b - 1
	am = Fn2296(m, e, D)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == D {
		G = g
		H = 0
		goto c
	}
	E = am
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	p = base.I32_wrap_i64(q)
	goto o
p:
	m.StepsLeft = b - 1
	Fn2269(m, p, 25208853, h)
	a = m.M
	b = m.StepsLeft
	F = 1
	aq = m.G1
	if aq == F {
		G = p
		H = F
		goto c
	}
	goto q
r:
	m.G0 = h + 16
	goto s
}
func Fn3701(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, I, J, K, L, N, d, O, P, Q, R, e, f, r, z, S int32
	var T, U, V, W, X, Y, i, Z, aa, j, ab, A, ac, ad, k, ae int32
	var af, ag, l, g, ah, B, ai, aj, C, ak, s, al, D, E, am, F int32
	var G, t, n, an, ao, ap, c, aq, o, ar, as, u, v, w, at, au int32
	var av, aw, ax, ay, h, az, aA, aB int32
	var aC, p, x, aD, H, y int64
	q = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	e = l0
	f = l1
	r = q
	z = q
	p = 0
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	i = q
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	j = z
h:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(i == A) != 0 {
		goto i
	}
	k = r
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	l = k
	g = j
l:
	ah = m.G1
	if g != 0 {
		goto m
	}
	B = 1
n:
	if B != 0 {
		goto o
	}
	E = g
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	t = l
	n = E
	x = p
r:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	c = t
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
b:
	as = m.G1
	if as == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 24
	N = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = O
	f = R
	r = P
	z = Q
	p = aC
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = w
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = y
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 24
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
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = aa
	goto h
i:
	m.StepsLeft = b - 1
	ac = Fn3702(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		u = r
		v = j
		y = p
		w = 0
		goto a
	}
	k = ac
	goto j
k:
	if k == 0 {
		af = *(*int32)(unsafe.Add(a, uint32(j)+16))
		ag = *(*int32)(unsafe.Add(a, _consts[21]))
		l = af
		g = ag
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b
	return k
m:
	B = ah
	goto n
o:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	s = g
x:
	al = m.G1
	if s != 0 {
		goto y
	}
	D = 1
z:
	if D == 0 {
		goto b
	}
	E = s
	goto p
w:
	m.StepsLeft = b - 1
	aj = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	C = 1
	ak = m.G1
	if ak == C {
		u = l
		v = g
		y = p
		w = C
		goto a
	}
	s = aj
	goto x
y:
	D = al
	goto z
q:
	F = l << 2
	G = F + 120
	t = F
	n = G
	x = base.I64_extend_i32_u(G)
	goto r
s:
	m.StepsLeft = b - 1
	ao = Fn2287(m, x)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		u = t
		v = n
		y = x
		w = 2
		goto a
	}
	c = ao
	goto t
u:
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 120
	ar = *(*int32)(unsafe.Add(a, uint32(o)+52))
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	aD = *(*int64)(unsafe.Add(a, uint32(o)+32))
	H = aD + 1
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	m.StepsLeft = b
	return 0
A:
	base.MemoryFill(m, c, int32(0), n)
	goto B
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b
	return 7
}
func Fn4031(m *base.Module, l0 int32, l1 int32) int32 {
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
	ac = Fn4032(m, b, y)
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
	Fn5653(m, n, e)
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
func Fn4074(m *base.Module, l0 int32) int32 {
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
	ah = *(*int32)(unsafe.Add(a, _consts[22]))
	i = ah
	e = D
	goto g
A:
	D = int32(uint32(C)>>15) & 127
	goto B
h:
	m.StepsLeft = b - 1
	aj = Fn4011(m, i, e)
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
	Fn4015(m, c, 0, e, j, c)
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
	at = Fn4071(m, c)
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
	ay = Fn4071(m, c)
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
func Fn4340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	an = Fn4226(m, g, h, i, j, k, l)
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
	Fn4227(m, x, y, z, A, B, C, t, u)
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
func Fn4402(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, c, B, p int32
	var C, q, r, ao, ap, aq, ar, as, at, au, s, av, aw, D, ax, t int32
	var i, ay, E, u, az, F, v, aA, aB, aC, aD, aE, G, aF, aG, H int32
	var I, aH, aI, aJ, aK, aL, aM, aN, J, aO, aP, K, aQ, k, l, aR int32
	var aS, L, n, aT, N, aU, aV, O, w, aW, aX, aY, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, Q, a6, f, a7, a8, a9, ba, R, g, x, bb, S int32
	var bc, o, y, z, bd, be, T, bf, U, bg, bh, V, j, W, bi, X int32
	var A, bj, Y, Z, aa, ab, ac, bk, bl, bm, bn, bo, bp, h, bq, br int32
	var bs int32
	d = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	c = l0
	B = d
	p = d
	C = d
	q = d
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
	W = c + 16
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
	c = ai
	B = an
	p = aj
	C = ak
	q = al
	r = am
	goto h
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ac
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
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
	s = au
	goto j
k:
	aw = m.G0
	D = aw - 16
	m.G0 = D
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	t = base.B2i32(ax&1 == 0)
	i = D
	goto l
m:
	if t == 0 {
		goto D
	}
E:
	A = c + 16
	goto b
F:
	u = E
	goto n
D:
	E = *(*int32)(unsafe.Add(a, uint32(c+96)))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[23]))
	k = aQ
	l = K
	goto L
M:
	if k == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, _consts[24]))
	if aS == 0 {
		w = k
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	n = L
	goto N
S:
	w = 28494832
	goto d
O:
	m.StepsLeft = b - 1
	aU = Fn11198(m, n)
	a = m.M
	b = m.StepsLeft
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
		A = c + 16
		goto b
	}
f:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	R = 0
	g = R
	x = base.B2i32(ba&1 == R)
	goto r
s:
	if x != 0 {
		j = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+96)))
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
	m.StepsLeft = b - 1
	be = Fn9434(m, y, o, z)
	a = m.M
	b = m.StepsLeft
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
	X = c
	goto B
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return A
}
func Fn4549(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ao, ap, aq, ar, as, i, at, au, av, aw, ax, d, f, P, Q int32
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
	d = l0
	f = l1
	P = n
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
	d = at
	f = ax
	P = au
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
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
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
	aH = *(*int32)(unsafe.Add(a, _consts[25]))
	S = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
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
		y = d
		z = o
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
	a7 = Fn5646(m, t, q, r, Y, s, I)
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
	Fn5647(m, e)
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
	Fn5653(m, c, d)
	a = m.M
	b = m.StepsLeft
	an = 1
	bt = m.G1
	if bt == an {
		y = d
		z = c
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
	Fn5653(m, c, f)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		y = L
		z = c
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
	Fn10611(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		y = O
		z = c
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
func Fn4755(m *base.Module, l0 int32) int32 {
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
	aL = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aL
	b0 = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	b1 = Fn10832(m, b0)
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
	cj = *(*int32)(unsafe.Add(a, _consts[28]))
	C = cj
	goto aa
ab:
	m.StepsLeft = b - 1
	cl = Fn5649(m, C, 8, 40)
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
	t = 2348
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
	cX = Fn8097(m, t, ad, aX, -1)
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
	aY = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aY
	aj = u + 8
	ak = aY
	goto as
at:
	m.StepsLeft = b - 1
	c1 = Fn11092(m, 5056, aj, ai, ak)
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
	df = Fn6049(m, d)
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
	Fn9568(m, c)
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
	Fn5991(m, c, 2931, 0)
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
		Fn9429(m, bd)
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
	Fn9472(m, L)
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
	Fn5227(m, c)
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
	ej = *(*int32)(unsafe.Add(a, _consts[29]))
	U = ej
	goto bc
bd:
	m.StepsLeft = b - 1
	el = Fn5659(m, U, 24, 27866556)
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
	er = Fn9473(m, at, 27866628, 0)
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
	A = 2349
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
	e2 = Fn8097(m, A, aw, bu, -1)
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
	bv = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = bv
	aC = B + 8
	aD = bv
	goto bz
bA:
	m.StepsLeft = b - 1
	e6 = Fn11092(m, 5056, aC, aB, aD)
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
	fz = Fn9238(m, Y)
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
	f3 = Fn9251(m, aG)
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
func Fn4796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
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
	aE = Fn5629(m, A)
	a = m.M
	b = m.StepsLeft
	S = aE
J:
	m.StepsLeft = b - 1
	Fn5754(m, S, d)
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
	m.StepsLeft = b - 1
	z = Fn11144(m)
	a = m.M
	b = m.StepsLeft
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
	aD = *(*int32)(unsafe.Add(a, _consts[31]))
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
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	s = a2
	goto U
V:
	m.StepsLeft = b - 1
	a4 = Fn4011(m, s, e)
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
	Fn4015(m, c, 0, e, r, c)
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
	bp = Fn11086(m, 2, g)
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
	bu = Fn4236(m, w, f, G)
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
func Fn4798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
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
	aE = Fn5629(m, A)
	a = m.M
	b = m.StepsLeft
	S = aE
J:
	m.StepsLeft = b - 1
	Fn5754(m, S, d)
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
	m.StepsLeft = b - 1
	z = Fn11144(m)
	a = m.M
	b = m.StepsLeft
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
	aD = *(*int32)(unsafe.Add(a, _consts[31]))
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
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	s = a2
	goto U
V:
	m.StepsLeft = b - 1
	a4 = Fn4011(m, s, e)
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
	Fn4015(m, c, 0, e, r, c)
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
	bp = Fn11086(m, 2, g)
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
	bu = Fn4236(m, w, f, G)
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
func Fn4822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, bH, bI, bJ, bK, G, bL, bM, bN, bO, aJ, g, i, c, bP, bQ int32
	var bR, bS, bT, bU, bV, h, bW, x, bX, bY, aK, ab, bZ, b0, b1, b2 int32
	var b3, H, b4, b5, b6, b7, j, I, aL, ac, b8, b9, ca, cb, cc, cd int32
	var ce, ad, cf, cg, J, ch, aM, ci, cj, d, ck, ae, cl, cm, aN, cn int32
	var co, aO, cp, aP, aQ, aR, cq, cr, cs, ct, cu, cv, K, cw, cx, cy int32
	var af, cz, k, cA, cB, cC, aS, cD, ag, cE, s, cF, cG, cH, cI, cJ int32
	var L, cK, cL, cM, cN, ah, aT, aU, aV, cO, cP, cQ, cR, cS, cT, cU int32
	var ai, cV, cW, aW, N, aj, cX, aX, aY, aZ, t, u, a0, ak, O, a1 int32
	var cY, a2, cZ, al, a3, P, y, am, an, z, A, ao, ap, c0, a4, a5 int32
	var c1, c2, Q, a6, c3, aq, c4, R, S, c5, c6, a7, c7, a8, a9, ba int32
	var c8, c9, da, db, dc, dd, T, de, df, dg, bb, dh, bc, di, bd, be int32
	var dj, dk, bf, l, v, dl, ar, dm, dn, do, dp, dq, U, dr, ds, dt int32
	var du, n, V, bg, as, dv, dw, dx, dy, dz, dA, dB, at, dC, dD, W int32
	var dE, bh, dF, dG, e, dH, au, dI, dJ, bi, dK, dL, bj, dM, bk, bl int32
	var bm, dN, dO, dP, dQ, dR, dS, X, dT, dU, dV, av, dW, B, dX, dY int32
	var dZ, Y, d0, bn, d1, bo, bp, d2, d3, d4, d5, d6, f, d7, d8, d9 int32
	var ea, eb, C, ec, ed, ee, ef, eg, aw, ax, bq, br, bs, eh, ei, ej int32
	var ek, el, em, en, ay, eo, ep, bt, az, aA, eq, bu, bv, bw, bx, w int32
	var aB, aC, aD, by, er, bz, es, aE, bA, Z, aF, aG, D, aH, et, bB int32
	var bC, eu, ev, aI, ew, E, ex, bD, ey, ez, bE, bF, eA, eB, eC, eD int32
	var eE, eF, F, eG, eH, eI, eJ, eK, o, p, q, r, eL, eM, eN, eO int32
	var eP, eQ, aa, eR, eS, eT int32
	_, _ = d3, ex
	bG = m.G1
	if bG == 2 {
		goto o
	}
	aJ = l0
	g = l1
	i = l2
	c = l3
p:
	bP = m.G1
	if bP == 2 {
		goto q
	}
	h = 0
r:
	bW = m.G1
	if bW != 0 {
		goto s
	}
	x = 2
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
v:
	bY = m.G1
	aK = 0
	if base.B2i32(bY == aK)|base.B2i32(h == aK) != 0 {
		goto w
	}
	k = x
x:
	cA = m.G1
	if base.B2i32(cA == 0)&base.B2i32(i < 2) != 0 {
		l = k
		v = g
		goto h
	}
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	ag = g
z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	bc = k
B:
	di = m.G1
	if di == 0 {
		goto C
	}
	bd = bc
	be = ag
D:
	dj = m.G1
	if dj == 0 {
		goto E
	}
	bf = bd
F:
	l = bf
	v = be
h:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	B = c
H:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
	Y = v
J:
	d0 = m.G1
	bn = 1
	d1 = m.G1
	if d1 != 0 {
		goto K
	}
	bo = base.B2i32(i != bn)
L:
	if bo != 0 {
		goto M
	}
	bp = bn
N:
	if bp != 0 {
		goto O
	}
P:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(h == 6) != 0 {
		goto Q
	}
R:
	eK = m.G1
	if eK == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aJ = bL
	g = bM
	i = bN
	c = bO
	goto p
a:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = r
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = o
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = q
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 16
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
	h = bV
	goto r
s:
	x = aJ
	goto t
u:
	switch i {
	case 0:
		l = x
		v = g
		goto h
	case 1:
		bd = x
		be = g
		goto D
	default:
	}
	goto v
w:
	ab = 0
	bZ = m.G1
	if bZ == 2 {
		goto T
	}
	j = i
	I = c
	aL = ab
	ac = ab
U:
	b8 = m.G1
	if b8 == 2 {
		goto V
	}
	ad = ab
W:
	cf = m.G1
	if cf == 0 {
		goto X
	}
	J = aL
Y:
	ch = m.G1
	aM = 0
	if base.B2i32(ch == aM)|base.B2i32(ad == aM) != 0 {
		goto Z
	}
	d = J
aa:
	ck = m.G1
	if ck != 0 {
		goto ab
	}
	ae = base.B2i32(j <= 0)
ac:
	cl = m.G1
	if cl == 0 {
		goto ad
	}
ae:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(ad == 1) != 0 {
		goto af
	}
ag:
	co = m.G1
	if co == 0 {
		goto ah
	}
d:
	cp = m.G1
	if cp == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cz = m.G1
	if cz == 1 {
		o = x
		p = g
		q = c
		r = 0
		goto a
	}
	k = af
	goto x
T:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = b4
	I = b7
	aL = b5
	ac = b6
	goto U
i:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aR
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(K))) = j
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aQ
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	af = 0
	goto e
V:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ad = ce
	goto W
X:
	cg = *(*int32)(unsafe.Add(a, _consts[22]))
	J = cg
	goto Y
Z:
	m.StepsLeft = b - 1
	ci = Fn4011(m, J, j)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aP = J
		aQ = ac
		aR = 0
		goto i
	}
	d = ci
	goto aa
ab:
	ae = ac
	goto ac
ad:
	if ae != 0 {
		goto d
	}
	if I == 0 {
		goto d
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4015(m, d, 0, j, I, d)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cn = m.G1
	if cn == aN {
		aP = d
		aQ = ae
		aR = aN
		goto i
	}
	goto ag
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO&-4161537 | j<<15
	af = d
	goto e
ai:
	af = d
	goto e
y:
	m.StepsLeft = b - 1
	cC = Fn4031(m, g, k)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cD = m.G1
	if cD == aS {
		o = k
		p = g
		q = c
		r = aS
		goto a
	}
	ag = cC
	goto z
A:
	s = 0
	cF = m.G1
	if cF == 2 {
		goto aj
	}
	ah = k
	aT = s
	aU = s
	aV = s
ak:
	cO = m.G1
	if cO == 2 {
		goto al
	}
	ai = s
am:
	cV = m.G1
	if cV == 0 {
		goto an
	}
	t = ah
	u = aT
	a0 = s
	ak = aU
	O = aV
	a1 = s
ao:
	cY = m.G1
	if cY == 0 {
		goto ap
	}
	ao = t
	ap = u
aq:
	c0 = m.G1
	a4 = 0
	if base.B2i32(c0 == a4)|base.B2i32(ai == a4) != 0 {
		goto ar
	}
as:
	c2 = m.G1
	if c2 == 0 {
		goto at
	}
	Q = ao
	a6 = ap
au:
	c3 = m.G1
	if c3 != 0 {
		goto av
	}
	aq = O + 12
aw:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(ai == 1) != 0 {
		goto ax
	}
	a7 = Q
ay:
	c7 = m.G1
	if c7 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dh = m.G1
	if dh == 1 {
		o = k
		p = ag
		q = c
		r = 2
		goto a
	}
	bc = bb
	goto B
aj:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 16
	cJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	cL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ah = cK
	aT = cL
	aU = cN
	aV = cM
	goto ak
k:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ba
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = a8
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ak
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	bb = 0
	goto j
al:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ai = cU
	goto am
an:
	cW = m.G0
	aW = 16
	N = cW - aW
	m.G0 = N
	aj = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ah
	cX = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(cX+aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = aY & 2147418113
	t = aX
	u = aZ
	a0 = base.B2i32(aZ == 858980353)
	ak = aj
	O = N
	a1 = aY
	goto ao
ap:
	if a0 != 0 {
		z = t
		A = u
		goto b
	}
	if u == 1145307137 {
		z = t
		A = u
		goto b
	}
	if a1&2 == 0 {
		goto aA
	}
	P = t
	y = u
aB:
	if y == 858980353 {
		z = P
		A = y
		goto b
	}
	am = base.B2i32(y == 1145307137)
	if y == 1145307137 {
		z = P
		A = am
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(P-4)))
	if an != 0 {
		Q = an
		a6 = am
		goto au
	}
	z = an
	A = am
b:
	ao = z
	ap = A
	goto aq
aA:
	a2 = t
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a2-4)))
	al = cZ & -4
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a3&2 == 0 {
		a2 = al
		goto aC
	}
	P = al
	y = a3 & 2147418113
	goto aB
ar:
	a5 = 0
	m.StepsLeft = b - 1
	Fn10872(m, 25235486, 2, a5)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		a8 = ao
		a9 = ap
		ba = a5
		goto k
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aq = a6
	goto aw
ax:
	R = 1
	S = 0
	m.StepsLeft = b - 1
	c5 = Fn11083(m, ak, Q, R, aq, S, S, S, S, R)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == R {
		a8 = Q
		a9 = aq
		ba = R
		goto k
	}
	a7 = c5
	goto ay
az:
	m.G0 = O + 16
	bb = a7
	goto j
C:
	m.StepsLeft = b
	return 2
E:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = dk
	goto F
G:
	ar = 0
	dm = m.G1
	if dm == 2 {
		goto aD
	}
	n = i
	V = c
	bg = ar
	as = ar
aE:
	dv = m.G1
	if dv == 2 {
		goto aF
	}
	at = ar
aG:
	dC = m.G1
	if dC == 0 {
		goto aH
	}
	W = bg
aI:
	dE = m.G1
	bh = 0
	if base.B2i32(dE == bh)|base.B2i32(at == bh) != 0 {
		goto aJ
	}
	e = W
aK:
	dH = m.G1
	if dH != 0 {
		goto aL
	}
	au = base.B2i32(n <= 0)
aM:
	dI = m.G1
	if dI == 0 {
		goto aN
	}
aO:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(at == 1) != 0 {
		goto aP
	}
aQ:
	dL = m.G1
	if dL == 0 {
		goto aR
	}
f:
	dM = m.G1
	if dM == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dW = m.G1
	if dW == 1 {
		o = l
		p = v
		q = c
		r = 3
		goto a
	}
	B = av
	goto H
aD:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(U)))
	ds = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(U)+12))
	du = *(*int32)(unsafe.Add(a, uint32(U)+4))
	n = dr
	V = du
	bg = ds
	as = dt
	goto aE
l:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bm
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(X))) = n
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bl
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 16
	av = 0
	goto g
aF:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	at = dB
	goto aG
aH:
	dD = *(*int32)(unsafe.Add(a, _consts[22]))
	W = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	dF = Fn4011(m, W, n)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		bk = W
		bl = as
		bm = 0
		goto l
	}
	e = dF
	goto aK
aL:
	au = as
	goto aM
aN:
	if au != 0 {
		goto f
	}
	if V == 0 {
		goto f
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4015(m, e, 0, n, V, e)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dK = m.G1
	if dK == bi {
		bk = e
		bl = au
		bm = bi
		goto l
	}
	goto aQ
aR:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if bj&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bj&-4161537 | n<<15
	av = e
	goto g
aS:
	av = e
	goto g
I:
	m.StepsLeft = b - 1
	dY = Fn4031(m, v, B)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		o = l
		p = v
		q = B
		r = 4
		goto a
	}
	Y = dY
	goto J
K:
	bo = Y
	goto L
M:
	bp = d0
	goto N
O:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 5) != 0 {
		goto aT
	}
aU:
	d5 = m.G1
	if d5 == 0 {
		goto aV
	}
	goto P
aT:
	m.StepsLeft = b - 1
	d3 = Fn11084(m, l)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		o = l
		p = Y
		q = B
		r = 5
		goto a
	}
	goto aU
aV:
	m.StepsLeft = b
	return 2
Q:
	f = 0
	d7 = m.G1
	if d7 == 2 {
		goto aW
	}
	aw = f
	ax = f
	bq = f
	br = f
	bs = f
aX:
	eh = m.G1
	if eh == 2 {
		goto aY
	}
	ay = f
aZ:
	eo = m.G1
	if eo == 0 {
		goto a0
	}
	bx = f
	w = bq
	aB = br
	aC = f
	aD = bs
	by = f
a1:
	er = m.G1
	if er == 0 {
		goto a2
	}
	aH = w
a3:
	et = m.G1
	bB = 0
	if base.B2i32(et == bB)|base.B2i32(ay == bB) != 0 {
		goto a4
	}
a5:
	ev = m.G1
	if ev == 0 {
		goto a6
	}
	aI = aH
a7:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(ay == 1) != 0 {
		goto a8
	}
a9:
	ez = m.G1
	if ez == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eJ = m.G1
	if eJ == 1 {
		o = l
		p = Y
		q = B
		r = 6
		goto a
	}
	goto R
aW:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 20
	eb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	ed = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aw = ec
	ax = ed
	bq = ee
	br = eg
	bs = ef
	goto aX
n:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bF
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aw
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aB
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 20
	goto m
aY:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	ay = en
	goto aZ
a0:
	ep = m.G0
	bt = 16
	az = ep - bt
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	eq = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(eq+bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = bv & 2147418113
	bx = base.B2i32(bw == 858980353)
	w = bu
	aB = aA
	aC = bw
	aD = az
	by = bv
	goto a1
a2:
	if bx != 0 {
		D = w
		goto c
	}
	if aC == 1145307137 {
		D = w
		goto c
	}
	if by&2 == 0 {
		goto bb
	}
	Z = w
	aF = aC
bc:
	if aF == 858980353 {
		D = Z
		goto c
	}
	if aF == 1145307137 {
		D = Z
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	if aG != 0 {
		aI = aG
		goto a7
	}
	D = aG
c:
	aH = D
	goto a3
bb:
	bz = w
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(bz-4)))
	aE = es & -4
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bA&2 == 0 {
		bz = aE
		goto bd
	}
	Z = aE
	aF = bA & 2147418113
	goto bc
a4:
	bC = 0
	m.StepsLeft = b - 1
	Fn10872(m, 25235486, 2, bC)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		bE = aH
		bF = bC
		goto n
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	E = 0
	m.StepsLeft = b - 1
	ex = Fn11083(m, aB, aI, aw, ax, E, E, E, E, E)
	a = m.M
	b = m.StepsLeft
	bD = 1
	ey = m.G1
	if ey == bD {
		bE = aI
		bF = bD
		goto n
	}
	goto a9
ba:
	m.G0 = aD + 16
	goto m
S:
	m.StepsLeft = b
	return 2
}
func Fn4834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, _consts[22]))
	r = aZ
	goto R
S:
	m.StepsLeft = b - 1
	a1 = Fn4011(m, r, h)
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
	Fn4015(m, d, 0, h, q, d)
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
	bG = Fn7672(m, g, 5, 25250815, 3377)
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
	bY = Fn8824(m, x, l, 0)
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
	b5 = Fn4031(m, O, K)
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
func Fn4970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aX, aY, aZ, a0, a1, w, a2, a3, a4, a5, h, F, c, aj, a6 int32
	var a7, a8, a9, ba, bb, bc, e, bd, be, ak, o, bf, al, bg, am, G int32
	var bh, bi, bj, bk, bl, bm, bn, an, bo, bp, bq, br, bs, bt, bu, ao int32
	var bv, bw, H, ap, bx, by, I, aq, bz, ar, bA, as, at, bB, bC, bD int32
	var bE, bF, bG, bH, bI, au, bJ, bK, bL, bM, bN, bO, bP, av, bQ, bR int32
	var bS, bT, bU, bV, bW, aw, bX, bY, bZ, b0, b1, b2, b3, ax, b4, b5 int32
	var x, b6, ay, az, b7, b8, aA, b9, ca, cb, cc, cd, ce, aB, cf, cg int32
	var ch, ci, cj, aC, aD, ck, J, cl, i, cm, f, cn, co, K, aE, aF int32
	var cp, aG, L, aH, cq, cr, N, cs, p, ct, cu, cv, cw, cx, q, cy int32
	var cz, cA, cB, cC, r, j, aI, aJ, O, cD, cE, cF, cG, cH, cI, cJ int32
	var y, cK, cL, aK, cM, cN, P, d, cO, z, cP, aL, cQ, cR, A, cS int32
	var cT, B, cU, cV, aM, cW, Q, cX, cY, cZ, R, S, T, c0, aN, c1 int32
	var c2, c3, U, V, W, X, Y, c4, c5, c6, c7, c8, c9, s, da, db int32
	var dc, dd, t, de, df, dg, Z, dh, u, di, aO, dj, dk, dl, dm, dn int32
	var aa, do, dp, dq, C, ab, ac, dr, ds, dt, du, dv, dw, dx, ad, dy int32
	var aP, dz, dA, ae, dB, aQ, dC, dD, aR, aS, dE, dF, dG, dH, dI, dJ int32
	var af, dK, dL, dM, dN, dO, g, dP, dQ, aT, v, D, dR, aU, ag, dS int32
	var aV, aW, ah, dT, dU, dV, k, l, n, dW, dX, dY, dZ, d0, d1, E int32
	var d2, d3, d4 int32
	_ = c1
	ai = 0
	aX = m.G1
	if aX == 2 {
		goto m
	}
	h = l0
	F = l1
	c = l2
	aj = ai
n:
	a6 = m.G1
	if a6 == 2 {
		goto o
	}
	e = ai
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	o = aj
r:
	bf = m.G1
	if h != 0 {
		goto s
	}
	al = 1
t:
	if al != 0 {
		goto u
	}
	i = h
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	N = i
x:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	t = N
e:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	Z = t
B:
	dh = m.G1
	if dh == 0 {
		goto C
	}
	u = Z
f:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	dO = m.G1
	if dO == 0 {
		goto F
	}
	g = u
G:
	dP = m.G1
	if dP == 0 {
		goto H
	}
	ah = c
I:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
K:
	dV = m.G1
	if dV == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = a2
	F = a5
	c = a3
	aj = a4
	goto n
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = n
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	m.StepsLeft = b
	return 0
o:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	e = bc
	goto p
q:
	be = m.G0
	ak = be - 16
	m.G0 = ak
	o = ak
	goto r
s:
	al = bf
	goto t
u:
	bg = m.G1
	am = 0
	if base.B2i32(bg == am)|base.B2i32(e == am) != 0 {
		goto M
	}
N:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 1) != 0 {
		goto O
	}
	J = h
P:
	cl = m.G1
	if cl == 0 {
		t = J
		goto e
	}
	i = J
	goto v
M:
	G = 0
	bh = m.G1
	if bh == 2 {
		goto Q
	}
	an = G
R:
	bo = m.G1
	if bo == 2 {
		goto S
	}
	ao = G
T:
	bv = m.G1
	if bv == 0 {
		goto U
	}
	I = an
	aq = G
V:
	bz = m.G1
	if aq != 0 {
		goto W
	}
	ar = 1
X:
	if ar != 0 {
		goto Y
	}
Z:
	bD = m.G1
	if bD == 0 {
		goto aa
	}
g:
	bO = m.G1
	if bO == 1 {
		k = h
		l = c
		n = 0
		goto a
	}
	goto N
Q:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	an = bn
	goto R
ab:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = at
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + au
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = I
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + au
	goto g
S:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ao = bu
	goto T
U:
	bw = m.G0
	H = bw - 16
	m.G0 = H
	m.StepsLeft = b - 1
	ap = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ap
	bx = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	m.StepsLeft = b - 1
	by = Fn10832(m, bx)
	a = m.M
	b = m.StepsLeft
	I = H
	aq = by
	goto V
W:
	ar = bz
	goto X
Y:
	bA = m.G1
	as = 0
	if base.B2i32(bA == as)|base.B2i32(ao == as) != 0 {
		goto ac
	}
ad:
	bC = m.G1
	if bC == 0 {
		goto ae
	}
	goto Z
ac:
	at = 0
	m.StepsLeft = b - 1
	Fn10872(m, 25235486, 2, at)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ab
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.G0 = I + 16
	goto g
O:
	av = 0
	bQ = m.G1
	if bQ == 2 {
		goto af
	}
	aw = av
ag:
	bX = m.G1
	if bX == 2 {
		goto ah
	}
	ax = av
ai:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	x = aw
ak:
	b6 = m.G1
	ay = 0
	if base.B2i32(b6 == ay)|base.B2i32(ax == ay) != 0 {
		goto al
	}
	aA = x
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = 1
	ck = m.G1
	if ck == aD {
		k = h
		l = c
		n = aD
		goto a
	}
	J = aC
	goto P
af:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aw = bW
	goto ag
ao:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = az
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + aB
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = x
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aB
	aC = 0
	goto h
ah:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ax = b3
	goto ai
aj:
	b5 = *(*int32)(unsafe.Add(a, _consts[32]))
	x = b5
	goto ak
al:
	az = 0
	m.StepsLeft = b - 1
	b7 = Fn8100(m, x, az)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ao
	}
	aA = b7
	goto am
an:
	aC = aA
	goto h
w:
	if i <= 0 {
		u = i
		goto f
	}
	if i != 1 {
		u = i
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if f == 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if cn&31 != 12 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(f+16)))
	K = co & -2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27859872 {
		aF = 6
		goto aq
	}
	aE = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if aE != 0 {
		K = aE
		goto ap
	}
c:
	aF = 0
aq:
	if aF == 0 {
		g = f
		goto G
	}
	cp = m.G0
	aG = 16
	L = cp - aG
	m.G0 = L
	m.StepsLeft = b - 1
	aH = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aH
	cq = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	m.StepsLeft = b - 1
	cr = Fn10832(m, cq)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + aG
	if base.B2i32(cr != 0) == 0 {
		t = f
		goto e
	}
	N = f
	goto x
y:
	p = 0
	ct = m.G1
	if ct == 2 {
		goto ar
	}
	r = 25289110
	j = p
	aI = p
	aJ = p
	O = p
as:
	cD = m.G1
	if cD == 2 {
		goto at
	}
	y = p
au:
	cK = m.G1
	if cK == 0 {
		goto av
	}
	P = aI
	d = aJ
aw:
	cO = m.G1
	if cO == 0 {
		goto ax
	}
	z = P
ay:
	cP = m.G1
	aL = 0
	if base.B2i32(cP == aL)|base.B2i32(y == aL) != 0 {
		goto az
	}
	A = z
aA:
	cS = m.G1
	if cS == 0 {
		goto aB
	}
	B = O
aC:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(y == 1) != 0 {
		goto aD
	}
	Q = j
aE:
	cX = m.G1
	if cX == 0 {
		goto aF
	}
	R = r
	S = Q
	T = A
aG:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(y == 2) != 0 {
		goto aH
	}
i:
	c3 = m.G1
	if c3 == 0 {
		goto aI
	}
j:
	dd = m.G1
	if dd == 1 {
		k = N
		l = c
		n = 2
		goto a
	}
	goto z
ar:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 20
	cx = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = cy
	j = cC
	aI = cz
	aJ = cA
	O = cB
	goto as
d:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = Y
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = X
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 20
	goto j
at:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	y = cJ
	goto au
av:
	cL = m.G0
	aK = cL - 16
	m.G0 = aK
	m.StepsLeft = b - 1
	cM = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	P = base.B2i32(cN == 2)
	d = aK
	goto aw
ax:
	if P != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	z = d + 8
	goto ay
az:
	m.StepsLeft = b - 1
	cQ = Fn11149(m, z)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		U = r
		V = j
		W = z
		X = O
		Y = 0
		goto d
	}
	A = cQ
	goto aA
aB:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = cT
	goto aC
aD:
	m.StepsLeft = b - 1
	cV = Fn5091(m, 0, A, B, r, j)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cW = m.G1
	if cW == aM {
		U = r
		V = j
		W = A
		X = B
		Y = aM
		goto d
	}
	Q = cV
	goto aE
aF:
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	R = cY
	S = cZ
	T = d + 12
	goto aG
aH:
	aN = 1
	m.StepsLeft = b - 1
	c1 = Fn11004(m, R, S, aN, T)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == aN {
		U = R
		V = S
		W = T
		X = B
		Y = 2
		goto d
	}
	goto i
aI:
	m.G0 = d + 16
	goto j
A:
	m.StepsLeft = b - 1
	df = Fn5004(m, c, t)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		k = t
		l = c
		n = 3
		goto a
	}
	Z = df
	goto B
C:
	m.G0 = o + 16
	m.StepsLeft = b
	return Z
D:
	aO = 1
	dj = m.G1
	if dj == 2 {
		goto aJ
	}
	C = u
	ab = aO
	ac = aO
aK:
	dr = m.G1
	if dr == 2 {
		goto aL
	}
	ad = 0
aM:
	dy = m.G1
	aP = 0
	if base.B2i32(dy == aP)|base.B2i32(ad == aP) != 0 {
		goto aN
	}
	ae = C
aO:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(ad == 1) != 0 {
		goto aP
	}
aQ:
	dD = m.G1
	if dD == 0 {
		goto aR
	}
aS:
	dN = m.G1
	if dN == 1 {
		k = u
		l = c
		n = 4
		goto a
	}
	goto E
aJ:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(aa)))
	dp = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	C = do
	ab = dp
	ac = dq
	goto aK
k:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aS
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aR
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	goto aS
aL:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	ad = dx
	goto aM
aN:
	m.StepsLeft = b - 1
	dz = Fn10851(m, C, ab, ac)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		aR = C
		aS = 0
		goto k
	}
	ae = dz
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5257(m, ae)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	dC = m.G1
	if dC == aQ {
		aR = ae
		aS = aQ
		goto k
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dQ = *(*int32)(unsafe.Add(a, _consts[33]))
	if g == 0 {
		goto l
	}
	if g&3 != 0 {
		goto l
	}
	v = g + 4
b:
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if D == 0 {
		goto aT
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if dR&8220 != 0 {
		goto aU
	}
	aV = D
aV:
	aW = aV
aW:
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	ah = dQ
	goto I
l:
	switch g {
	case 0:
		v = 28510708
		goto b
	default:
	case 2:
		goto aX
	case 6:
		goto aY
	}
	if g&1 != 0 {
		goto aZ
	}
	aT = 28512220
a0:
	v = aT
	goto b
aY:
	v = 28510704
	goto b
aX:
	v = 28510700
	goto b
aZ:
	aT = 28510636
	goto a0
aT:
	aW = 0
	goto aW
aU:
	aU = D
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aU+20)))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if dS&8220 != 0 {
		aU = ag
		goto a1
	}
	aV = ag
	goto aV
J:
	m.StepsLeft = b - 1
	Fn5083(m, ah, 25361132, o)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		k = g
		l = ah
		n = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5085(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aa, ab, ac, ad, ae, q, af, ag, ah, ai, c, K, L, e, aj int32
	var ak, al, am, an, ao, ap, i, aq, ar, A, d, f, as, N, O, P int32
	var r, s, at, Q, au, av, g, aw, ax, j, k, ay, az, R, aA, t int32
	var aB, aC, aD, h, l, n, aE, S, aF, aG, aH, aI, aJ, B, aK, aL int32
	var aM, o, C, T, aN, aO, aP, aQ, aR, aS, aT, D, aU, aV, u, U int32
	var aW, V, W, aX, aY, aZ, a0, E, a1, X, a2, a3, Y, Z, a4, a5 int32
	var a6, a7, a8, a9, F, ba, bb, bc, bd, be, G, H, I, bf, bg, bh int32
	var J, bi, bj, bk, v, w, x, y, bl, bm, bn, bo, bp, bq, z, br int32
	var bs, bt int32
	p = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	c = l0
	K = p
	L = p
	e = p
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	i = p
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	d = K
	f = L
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	r = c
	s = f
l:
	at = m.G1
	Q = 0
	if base.B2i32(at == Q)|base.B2i32(i == Q) != 0 {
		goto m
	}
	g = r
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	j = s
	k = e
p:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	t = g
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	h = t
	l = j
	n = k
b:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	G = h
	H = l
	I = n
c:
	bf = m.G1
	if bf == 0 {
		goto w
	}
	J = G
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = af
	K = ai
	L = ag
	e = ah
	goto f
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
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
	ar = m.G0
	A = ar - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	d = A
	f = base.B2i32(c&255 == 14)
	goto j
k:
	if f == 0 {
		goto B
	}
	P = f
C:
	r = d + 12
	s = P
	goto l
B:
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
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = base.B2i32(N&31 != 20)
	if N&31 != 20 {
		h = c
		l = O
		n = e
		goto b
	}
	P = O
	goto C
m:
	m.StepsLeft = b - 1
	au = Fn10020(m, r)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		v = r
		w = s
		x = e
		y = 0
		goto a
	}
	g = au
	goto n
o:
	if g == 0 {
		G = g
		H = s
		I = e
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[34]))
	j = ax
	k = d + 8
	goto p
q:
	m.StepsLeft = b - 1
	az = Fn9434(m, j, g, k)
	a = m.M
	b = m.StepsLeft
	R = 1
	aA = m.G1
	if aA == R {
		v = g
		w = j
		x = k
		y = R
		goto a
	}
	t = az
	goto r
s:
	aC = base.B2i32(t == 0)
	if t == 0 {
		G = aC
		H = j
		I = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return aD
t:
	S = 0
	aF = m.G1
	if aF == 2 {
		goto D
	}
	o = h
	C = 20
	T = S
E:
	aN = m.G1
	if aN == 2 {
		goto F
	}
	D = S
G:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto H
	}
	u = base.B2i32(o != 10)
I:
	if u != 0 {
		goto J
	}
	U = 1
K:
	if U != 0 {
		goto L
	}
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
	E = u
O:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(D == 1) != 0 {
		goto P
	}
Q:
	a3 = m.G1
	if a3 == 0 {
		goto R
	}
S:
	bd = m.G1
	if bd == 1 {
		v = h
		w = l
		x = n
		y = 2
		goto a
	}
	goto u
D:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	aL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	o = aK
	C = aL
	T = aM
	goto E
d:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Y
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	goto S
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	D = aT
	goto G
H:
	u = T
	goto I
J:
	U = aU
	goto K
L:
	aW = m.G1
	V = 0
	if base.B2i32(aW == V)|base.B2i32(D == V) != 0 {
		goto T
	}
U:
	aY = m.G1
	if aY == 0 {
		goto V
	}
	goto M
T:
	W = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25281064, W)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		Y = u
		Z = W
		goto d
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	a0 = Fn5127(m, o)
	a = m.M
	b = m.StepsLeft
	E = a0
	goto O
P:
	m.StepsLeft = b - 1
	Fn5126(m, o, E, C)
	a = m.M
	b = m.StepsLeft
	X = 1
	a2 = m.G1
	if a2 == X {
		Y = E
		Z = X
		goto d
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	J = bh
	goto x
y:
	m.StepsLeft = b - 1
	Fn5083(m, J, 25387163, d)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		v = J
		w = H
		x = I
		y = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5132(m *base.Module) {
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
	af = Fn11144(m)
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
	j = 25183880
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
	bn = Fn12728(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bo = Fn4660(m)
	a = m.M
	b = m.StepsLeft
	F = bn
	G = bo
	goto O
P:
	al = 0
	m.StepsLeft = b - 1
	bq = Fn9996(m, j, F, G, al)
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
	bF = Fn5299(m, 2535, q, k)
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
	l = 25237036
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
	bY = Fn12728(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bZ = Fn4660(m)
	a = m.M
	b = m.StepsLeft
	L = bY
	N = bZ
	goto Y
Z:
	at = 0
	m.StepsLeft = b - 1
	b1 = Fn9996(m, l, L, N, at)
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
	cg = Fn5299(m, 2535, r, n)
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
	o = 25176049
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
	cz = Fn12728(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cA = Fn4660(m)
	a = m.M
	b = m.StepsLeft
	S = cz
	T = cA
	goto ai
aj:
	aA = 0
	m.StepsLeft = b - 1
	cC = Fn9996(m, o, S, T, aA)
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
	cR = Fn5299(m, 2535, s, t)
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
	dc = *(*int32)(unsafe.Add(a, _consts[35]))
	v = dc
	goto au
av:
	m.StepsLeft = b - 1
	de = Fn7645(m, d, v)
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
	dh = *(*int32)(unsafe.Add(a, _consts[33]))
	w = dh
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5083(m, w, 25377771, 0)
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
	aI = Fn11144(m)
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
func Fn5143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn10709(m, l)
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
	ba = Fn10713(m, l, D, n)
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
	bp = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn10709(m, q)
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
	bJ = Fn10713(m, q, H, r)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[37]))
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
	ci = Fn7149(m, u)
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
	Fn10709(m, v)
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
	cP = Fn10713(m, v, O, P)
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
func Fn5353(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bH, bI, bJ, bK, bL, v, bM, bN, bO, bP, aF, aG, w, aH, bQ int32
	var bR, bS, bT, bU, bV, bW, f, bX, aI, aJ, x, P, aK, bY, bZ, aL int32
	var Q, y, c, R, b0, aM, b1, aN, z, b2, b3, b4, b5, b6, S, b7 int32
	var b8, b9, T, aO, U, ca, A, cb, cc, cd, ce, cf, cg, ch, B, ci int32
	var aP, cj, ck, C, cl, cm, D, cn, aQ, n, E, aR, co, cp, V, g int32
	var W, cq, cr, aS, cs, F, ct, aT, aU, aV, X, aW, aX, cu, Y, aY int32
	var Z, cv, cw, cx, cy, aa, ab, ac, ad, cz, cA, cB, cC, cD, cE, ae int32
	var cF, cG, cH, aZ, cI, o, cJ, af, cK, cL, cM, cN, cO, h, cP, cQ int32
	var cR, cS, cT, cU, ag, ah, ai, G, a0, a1, cV, cW, cX, cY, cZ, c0 int32
	var c1, a2, c2, c3, aj, a3, ak, al, c4, a4, c5, c6, a5, c7, c8, c9 int32
	var da, db, dc, dd, i, de, df, dg, a6, a7, dh, am, di, a8, dj, dk int32
	var H, dl, I, dm, a9, J, dn, an, j, ba, bb, bc, bd, ao, be, bf int32
	var bg, ap, bh, bi, do, p, q, k, dp, bj, dq, dr, bk, aq, ar, bl int32
	var ds, dt, bm, as, bn, bo, at, r, du, au, dv, dw, dx, dy, dz, K int32
	var dA, dB, dC, dD, L, av, bp, bq, dE, dF, dG, dH, dI, dJ, dK, br int32
	var dL, dM, dN, aw, ax, dO, bs, dP, dQ, bt, dR, dS, dT, dU, dV, dW int32
	var dX, N, dY, dZ, d0, bu, d1, e, d2, ay, d3, d4, d5, d6, d7, bv int32
	var d8, d9, d, bw, ea, eb, ec, ed, ee, ef, eg, az, eh, bx, by, bz int32
	var aA, ei, ej, ek, aB, el, bA, em, en, aC, eo, ep, bB, eq, er, bC int32
	var bD, es, et, eu, ev, ew, ex, bE, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, aD, eK, eL, eM, eN, eO, eP, eQ, eR, bF, eS, eT int32
	var eU, eV, eW, eX, eY, bG, eZ, e0, e1, e2, e3, e4, e5, aE, e6, s int32
	var t, u, e7, e8, e9, fa, fb, fc, O, fd, fe, ff int32
	_ = ep
	l = 0
	bH = m.G1
	if bH == 2 {
		goto p
	}
	aF = l
	aG = l
	w = l
	aH = l
q:
	bQ = m.G1
	if bQ == 2 {
		goto r
	}
	f = l
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	y = aF
	c = aG
	R = aH
u:
	b0 = m.G1
	if c != 0 {
		goto v
	}
	aM = 1
w:
	if aM != 0 {
		goto x
	}
	a8 = y
y:
	dj = m.G1
	if dj == 0 {
		goto z
	}
	at = a8
	r = w
A:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	e = at
C:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	e5 = m.G1
	if e5 == 0 {
		goto H
	}
I:
	aE = e
g:
	e6 = m.G1
	if e6 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	bN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aF = bM
	aG = bP
	w = bN
	aH = bO
	goto q
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = u
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = R
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 16
	m.StepsLeft = b
	return 0
r:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	f = bW
	goto s
t:
	aI = m.G0
	aJ = 4096
	x = aI - aJ
	m.G0 = x
	P = *(*int32)(unsafe.Add(a, _consts[38]))
	if x == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	bY = Fn12728(m, P)
	a = m.M
	b = m.StepsLeft
	if uint32(aJ) < uint32(bY+1) {
		goto L
	}
	m.StepsLeft = b - 1
	bZ = Fn12723(m, x, P)
	a = m.M
	b = m.StepsLeft
	aL = bZ
M:
	Q = aL
h:
	y = aI
	c = Q
	R = x
	goto u
K:
	m.StepsLeft = b - 1
	aK = Fn12725(m, P)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		aL = aK
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 48
	Q = 0
	goto h
L:
	*(*int32)(unsafe.Add(a, _consts[39])) = 68
	Q = 0
	goto h
v:
	aM = b0
	goto w
x:
	b1 = m.G1
	aN = 0
	if base.B2i32(b1 == aN)|base.B2i32(f == aN) != 0 {
		goto N
	}
	o = y
O:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	am = o
Q:
	di = m.G1
	if di == 0 {
		aE = am
		goto g
	}
	a8 = am
	goto y
N:
	z = 0
	b2 = m.G1
	if b2 == 2 {
		goto R
	}
	T = z
	aO = z
	U = z
S:
	ca = m.G1
	if ca != 0 {
		goto T
	}
	A = 200
U:
	cb = m.G1
	if cb == 2 {
		goto V
	}
	B = z
W:
	ci = m.G1
	aP = 0
	if base.B2i32(ci == aP)|base.B2i32(B == aP) != 0 {
		goto X
	}
	C = T
Y:
	cl = m.G1
	if cl == 0 {
		goto Z
	}
	D = U
aa:
	cn = m.G1
	if D != 0 {
		goto ab
	}
	aQ = 1
ac:
	if aQ != 0 {
		goto ad
	}
	X = C
	aW = A
	aX = D
ae:
	cu = m.G1
	if cu == 0 {
		goto af
	}
	Y = X
	aY = aW
	Z = aX
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
ai:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(B == 2) != 0 {
		goto aj
	}
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cI = m.G1
	if cI == 1 {
		s = y
		t = w
		u = 0
		goto a
	}
	o = aZ
	goto O
R:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = b9
	aO = b7
	U = b8
	goto S
e:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ad
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ac
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	aZ = 0
	goto i
T:
	A = aO
	goto U
V:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	B = ch
	goto W
X:
	m.StepsLeft = b - 1
	cj = Fn5822(m, 200)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aa = T
		ab = A
		ac = U
		ad = 0
		goto e
	}
	C = cj
	goto Y
Z:
	m.StepsLeft = b - 1
	cm = Fn12557(m, C, 200)
	a = m.M
	b = m.StepsLeft
	D = cm
	goto aa
ab:
	aQ = cn
	goto ac
ad:
	n = C
	E = A
	aR = D
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto an
	}
	g = E
	W = aR
ao:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(B == 1) != 0 {
		goto ap
	}
	F = n
aq:
	ct = m.G1
	if ct == 0 {
		goto ar
	}
	aV = W
as:
	X = F
	aW = g
	aX = aV
	goto ae
an:
	m.StepsLeft = b - 1
	cp = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(cp)))
	if V != 68 {
		Y = n
		aY = E
		Z = V
		goto ag
	}
	m.StepsLeft = b - 1
	Fn5750(m, n)
	a = m.M
	b = m.StepsLeft
	g = E << 1
	W = V
	goto ao
ap:
	m.StepsLeft = b - 1
	cr = Fn5822(m, g)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cs = m.G1
	if cs == aS {
		aa = n
		ab = g
		ac = W
		ad = aS
		goto e
	}
	F = cr
	goto aq
ar:
	m.StepsLeft = b - 1
	aT = Fn12557(m, F, g)
	a = m.M
	b = m.StepsLeft
	aU = base.B2i32(aT == 0)
	if aT == 0 {
		n = F
		E = g
		aR = aU
		goto am
	}
	aV = aU
	goto as
af:
	aZ = X
	goto i
ah:
	m.StepsLeft = b - 1
	Fn5750(m, Y)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5212(m, Z, 25281621)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aa = Y
		ab = aY
		ac = Z
		ad = 2
		goto e
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	af = 0
	cK = m.G1
	if cK == 2 {
		goto at
	}
	ag = 2628
	ah = o
	ai = 2629
	G = o
	a0 = af
	a1 = af
au:
	cV = m.G1
	if cV == 2 {
		goto av
	}
	a2 = af
aw:
	c2 = m.G1
	if c2 == 0 {
		goto ax
	}
	ak = a0
	al = a1
ay:
	c4 = m.G1
	a4 = 0
	if base.B2i32(c4 == a4)|base.B2i32(a2 == a4) != 0 {
		goto az
	}
	a5 = G
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a7 = 1
	dh = m.G1
	if dh == a7 {
		s = o
		t = w
		u = a7
		goto a
	}
	am = a6
	goto Q
at:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 24
	cO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ag = cP
	ah = cQ
	ai = cR
	G = cS
	a0 = cU
	a1 = cT
	goto au
aC:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ak
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	a6 = 0
	goto j
av:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a2 = c1
	goto aw
ax:
	c3 = m.G0
	aj = c3 - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	a3 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a3
	ak = a3
	al = aj
	goto ay
az:
	m.StepsLeft = b - 1
	c5 = Fn5300(m, ak, ag, ah, ai, G)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aC
	}
	a5 = c5
	goto aA
aB:
	m.G0 = al + 16
	a6 = a5
	goto j
z:
	if c&3 == 0 {
		j = c
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dk == 0 {
		goto aD
	}
	H = c + 1
	if H&3 == 0 {
		j = H
		goto b
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dl == 0 {
		p = H
		goto c
	}
	I = c + 2
	if I&3 == 0 {
		j = I
		goto b
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dm == 0 {
		p = I
		goto c
	}
	a9 = 3
	J = c + a9
	if J&a9 == 0 {
		j = J
		goto b
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dn == 0 {
		p = J
		goto c
	}
	an = c + 4
	if an&3 != 0 {
		p = an
		goto c
	}
	j = an
b:
	ba = j - 5
	bb = j - 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 4
	bd = ba + bc
	ao = bb + bc
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	bf = -2139062144
	if (16843008-be|be)&bf == bf {
		ba = bd
		bb = ao
		goto aE
	}
	bg = bd
	ap = ao
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 1
	bi = bg + bh
	do = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if do != 0 {
		bg = bi
		ap = ap + bh
		goto aF
	}
	p = bi
c:
	q = p - c
aG:
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	if k == 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if q != dp {
		goto k
	}
	bj = k + 16
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if dq&32 != 0 {
		goto aH
	}
	bk = bj
aI:
	if q != 0 {
		goto aJ
	}
aK:
	bo = 0
aL:
	if bo == 0 {
		aE = k
		goto g
	}
k:
	at = k
	r = q
	goto A
aD:
	q = 0
	goto aG
aH:
	dr = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dr
	goto aI
aJ:
	aq = bk
	ar = c
	bl = q
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bm = ds - dt
	if bm != 0 {
		bo = bm
		goto aL
	}
	as = 1
	bn = bl - as
	if bn != 0 {
		aq = aq + as
		ar = ar + as
		bl = bn
		goto aM
	}
	goto aK
B:
	au = 0
	dv = m.G1
	if dv == 2 {
		goto aN
	}
	L = c
	av = r
	bp = au
	bq = au
aO:
	dE = m.G1
	if dE == 2 {
		goto aP
	}
	br = au
aQ:
	dL = m.G1
	if dL == 0 {
		goto aR
	}
	aw = bp
	ax = bq
aS:
	dO = m.G1
	bs = 0
	if base.B2i32(dO == bs)|base.B2i32(br == bs) != 0 {
		goto aT
	}
	bt = L
aU:
	dR = m.G1
	if dR == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d1 = m.G1
	if d1 == 1 {
		s = at
		t = r
		u = 2
		goto a
	}
	e = bu
	goto C
aN:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	dB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = dA
	av = dB
	bp = dD
	bq = dC
	goto aO
aW:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aw
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bu = 0
	goto l
aP:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	br = dK
	goto aQ
aR:
	dM = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	dN = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	aw = dM
	ax = dN
	goto aS
aT:
	m.StepsLeft = b - 1
	dP = Fn9524(m, aw, L, av, ax)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aW
	}
	bt = dP
	goto aU
aV:
	bu = bt
	goto l
D:
	ay = 0
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	d = e
	bw = ay
aY:
	ea = m.G1
	if ea == 2 {
		goto aZ
	}
	az = ay
a0:
	eh = m.G1
	if eh == 0 {
		goto a1
	}
	bz = ay
	aA = bw
a2:
	ei = m.G1
	if ei == 0 {
		goto a3
	}
	aB = aA
a4:
	el = m.G1
	bA = 0
	if base.B2i32(el == bA)|base.B2i32(az == bA) != 0 {
		goto a5
	}
	aC = d
a6:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(az == 1) != 0 {
		goto a7
	}
d:
	er = m.G1
	if er == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eB = m.G1
	if eB == 1 {
		s = e
		t = r
		u = 3
		goto a
	}
	goto E
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	d = d8
	bw = d9
	goto aY
n:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bD
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bC
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = aB
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	goto m
aZ:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	az = eg
	goto a0
a1:
	bx = d & 3
	if d == 0 {
		goto f
	}
	if bx != 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by&16415 != 16389 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by & -16411
f:
	bz = base.B2i32(d == 0)
	aA = bx
	goto a2
a3:
	if bz != 0 {
		goto d
	}
	if aA != 0 {
		goto d
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ej&8 != 0 {
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aB = ek
	goto a4
a5:
	m.StepsLeft = b - 1
	em = Fn9527(m, d, aB)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bC = d
		bD = 0
		goto n
	}
	aC = em
	goto a6
a7:
	m.StepsLeft = b - 1
	ep = Fn7649(m, aC)
	a = m.M
	b = m.StepsLeft
	bB = 1
	eq = m.G1
	if eq == bB {
		bC = aC
		bD = bB
		goto n
	}
	goto d
F:
	eD = m.G1
	if eD == 2 {
		goto a8
	}
	aD = e
a9:
	eK = m.G1
	eL = m.G1
	if eL == 2 {
		goto ba
	}
	bF = 0
bb:
	if base.B2i32(eK == 0)|base.B2i32(bF == 0) != 0 {
		goto bc
	}
bd:
	eT = m.G1
	if eT == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e4 = m.G1
	if e4 == 1 {
		s = e
		t = r
		u = 4
		goto a
	}
	goto G
a8:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aD = eJ
	goto a9
be:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bG = 4
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + bG
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aD
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + bG
	goto o
ba:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bF = eR
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn8365(m, aD)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto be
	}
	goto bd
H:
	*(*int32)(unsafe.Add(a, _consts[40])) = e
	goto I
J:
	m.G0 = R + 4096
	m.StepsLeft = b
	return aE
}
func Fn5383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, bf, bg, bh, bi, bj, bk, j, bl, bm, bn, bo, bp, bq, br, d int32
	var bs, at, bt, u, bu, bv, v, bw, au, N, bx, by, bz, bA, bB, O int32
	var bC, bD, bE, c, av, aw, bF, bG, bH, bI, bJ, bK, bL, k, bM, bN int32
	var ax, w, i, bO, bP, bQ, l, bR, ay, bS, az, bT, bU, P, bV, n int32
	var bW, aA, bX, aB, bY, Q, bZ, x, b0, b1, b2, aC, b3, b4, aD, y int32
	var aE, b5, b6, b7, aF, b8, z, A, B, b9, ca, cb, cc, cd, ce, R int32
	var cf, cg, ch, aG, ci, S, cj, T, ck, o, cl, cm, cn, co, cp, cq int32
	var cr, e, cs, ct, cu, cv, cw, cx, cy, cz, aH, cA, cB, aI, U, cC int32
	var V, aJ, W, X, cD, aK, cE, aL, p, cF, cG, cH, cI, cJ, aM, cK int32
	var cL, cM, cN, cO, Y, aN, cP, q, cQ, aO, cR, r, cS, cT, cU, cV int32
	var cW, cX, cY, f, cZ, c0, c1, c2, c3, c4, c5, c6, aP, c7, c8, aQ int32
	var Z, c9, aa, aR, ab, ac, da, aS, db, aT, s, dc, dd, de, df, dg int32
	var aU, dh, di, dj, dk, dl, ad, dm, C, dn, D, do, E, dp, dq, dr int32
	var ds, dt, F, du, dv, dw, dx, G, ae, af, ag, dy, dz, dA, dB, dC int32
	var dD, dE, ah, dF, dG, H, dH, aV, aW, dI, dJ, t, dK, dL, dM, dN int32
	var ai, aj, ak, dO, dP, aX, dQ, aY, dR, aZ, a0, a1, a2, a3, dS, dT int32
	var dU, dV, dW, dX, I, dY, dZ, d0, a4, d1, a5, J, d2, a6, d3, d4 int32
	var al, d5, K, d6, a7, d7, d8, d9, ea, eb, am, ec, ed, ee, L, an int32
	var ao, ef, eg, eh, ei, ej, ek, el, ap, em, a8, en, eo, aq, ep, a9 int32
	var eq, er, ba, bb, es, et, eu, ev, ew, ex, ar, ey, ez, eA, eB, eC int32
	var bc, eD, eE, as, eF, eG, eH, g, h, eI, eJ, eK, eL, eM, bd, eN int32
	var eO, eP, eQ, eR int32
	be = m.G1
	if be == 2 {
		goto l
	}
	j = l0
m:
	bl = m.G1
	if bl == 2 {
		goto n
	}
	d = 0
o:
	bs = m.G1
	if bs != 0 {
		goto p
	}
	at = base.B2i32(2 <= uint32(j))
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	u = j
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	v = u
u:
	bw = m.G1
	au = 0
	if base.B2i32(bw == au)|base.B2i32(d == au) != 0 {
		goto v
	}
	S = v
w:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	T = S
y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	q = T
A:
	cQ = m.G1
	if q != 0 {
		goto B
	}
	aO = 1
C:
	if aO != 0 {
		goto D
	}
	D = q
E:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	a5 = D
G:
	J = a5
H:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
	al = J
J:
	d5 = m.G1
	if d5 == 0 {
		goto K
	}
	K = al
L:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
N:
	eC = m.G1
	if eC == 0 {
		goto O
	}
	bc = K
P:
	eD = m.G1
	if eD == 0 {
		goto Q
	}
	as = bc
R:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
T:
	eH = m.G1
	if eH == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto m
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = h
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + bd
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = g
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + bd
	m.StepsLeft = b
	return 0
n:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	d = br
	goto o
p:
	at = l2
	goto q
r:
	if at != 0 {
		K = j
		goto L
	}
	u = base.B2i32(j != 1)
	goto s
t:
	if u != 0 {
		T = u
		goto y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = bv
	goto u
v:
	N = 0
	bx = m.G1
	if bx == 2 {
		goto V
	}
	c = v
	av = N
	aw = N
W:
	bF = m.G1
	if bF == 2 {
		goto X
	}
	k = N
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	w = av
	i = aw
aa:
	bO = m.G1
	if bO == 0 {
		goto ab
	}
	l = w
ac:
	bR = m.G1
	if l != 0 {
		goto ad
	}
	ay = 1
ae:
	if ay != 0 {
		goto af
	}
	n = l
ag:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto ah
	}
	Q = c
ai:
	bZ = m.G1
	if bZ == 0 {
		goto aj
	}
	x = Q
ak:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(k == 2) != 0 {
		goto al
	}
	aC = x
am:
	b3 = m.G1
	if b3 == 0 {
		goto an
	}
	aD = aC
ao:
	y = aD
	aE = n
ap:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(k == 3) != 0 {
		goto aq
	}
	aF = y
ar:
	b8 = m.G1
	if b8 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ci = m.G1
	if ci == 1 {
		g = v
		h = 0
		goto a
	}
	S = aG
	goto w
V:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 12
	bB = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	bD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c = bC
	av = bE
	aw = bD
	goto W
b:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = B
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(R))) = z
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = i
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	aG = 0
	goto g
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	k = bL
	goto Y
Z:
	bN = m.G0
	ax = bN - 16
	m.G0 = ax
	w = base.B2i32(c == 0)
	i = ax
	goto aa
ab:
	if w != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP&31 == 5 {
		y = c
		aE = w
		goto ap
	}
h:
	bQ = *(*int32)(unsafe.Add(a, _consts[41]))
	l = bQ
	goto ac
ad:
	ay = bR
	goto ae
af:
	bS = m.G1
	az = 0
	if base.B2i32(bS == az)|base.B2i32(k == az) != 0 {
		goto at
	}
	P = l
au:
	bV = m.G1
	if bV == 0 {
		goto av
	}
aw:
	n = P
	goto ag
at:
	m.StepsLeft = b - 1
	bT = Fn9997(m, 25246681, 7)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		z = c
		A = l
		B = 0
		goto b
	}
	P = bT
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[41])) = P
	goto aw
ah:
	aA = 0
	m.StepsLeft = b - 1
	bX = Fn11066(m, c, n, aA, aA, c)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bY = m.G1
	if bY == aB {
		z = c
		A = n
		B = aB
		goto b
	}
	Q = bX
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	x = i + 12
	goto ak
al:
	m.StepsLeft = b - 1
	b1 = Fn9619(m, x)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		z = x
		A = n
		B = 2
		goto b
	}
	aC = b1
	goto am
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = b4
	goto ao
aq:
	m.StepsLeft = b - 1
	b6 = Fn5444(m, y)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		z = y
		A = aE
		B = 3
		goto b
	}
	aF = b6
	goto ar
as:
	m.G0 = i + 16
	aG = aF
	goto g
x:
	J = S
	goto H
z:
	o = 0
	cl = m.G1
	if cl == 2 {
		goto ax
	}
	e = 25320823
ay:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto az
	}
	aH = o
aA:
	if base.B2i32(cs == 0)|base.B2i32(aH == 0) != 0 {
		goto aB
	}
aC:
	cB = m.G1
	if cB == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	cP = m.G1
	if cP == aN {
		g = T
		h = aN
		goto a
	}
	q = Y
	goto A
ax:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	e = cr
	goto ay
aE:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + aM
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = e
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aM
	Y = 0
	goto e
az:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aH = cz
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn12554(m)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aE
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	aI = Fn12720(m, e, 61)
	a = m.M
	b = m.StepsLeft
	if e == aI {
		goto aF
	}
	U = aI - e
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(U+e))))
	if cC != 0 {
		p = o
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[42]))
	if V == 0 {
		p = o
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if aJ == 0 {
		p = o
		goto c
	}
	W = aJ
	X = V + 4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cD = Fn12730(m, e, W, U)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		goto aH
	}
aI:
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	if aL != 0 {
		W = aL
		X = X + 4
		goto aG
	}
	p = o
c:
	Y = p
	goto e
aF:
	Y = 0
	goto e
aJ:
	p = aK + 1
	goto c
aH:
	aK = W + U
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cE == 61 {
		goto aJ
	}
	goto aI
B:
	aO = cQ
	goto C
D:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 2) != 0 {
		goto aK
	}
	C = q
aL:
	dn = m.G1
	if dn|C == 0 {
		bc = C
		goto P
	}
	D = C
	goto E
aK:
	r = 0
	cS = m.G1
	if cS == 2 {
		goto aM
	}
	f = 25311738
aN:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto aO
	}
	aP = r
aP:
	if base.B2i32(cZ == 0)|base.B2i32(aP == 0) != 0 {
		goto aQ
	}
aR:
	c8 = m.G1
	if c8 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dm = m.G1
	if dm == 1 {
		g = q
		h = 2
		goto a
	}
	C = ad
	goto aL
aM:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	f = cY
	goto aN
aT:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + aU
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = f
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + aU
	ad = 0
	goto f
aO:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aP = c6
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn12554(m)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aT
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	aQ = Fn12720(m, f, 61)
	a = m.M
	b = m.StepsLeft
	if f == aQ {
		goto aU
	}
	Z = aQ - f
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+f))))
	if c9 != 0 {
		s = r
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[42]))
	if aa == 0 {
		s = r
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aR == 0 {
		s = r
		goto d
	}
	ab = aR
	ac = aa + 4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	da = Fn12730(m, f, ab, Z)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto aW
	}
aX:
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aT != 0 {
		ab = aT
		ac = ac + 4
		goto aV
	}
	s = r
d:
	ad = s
	goto f
aU:
	ad = 0
	goto f
aY:
	s = aS + 1
	goto d
aW:
	aS = ab + Z
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if db == 61 {
		goto aY
	}
	goto aX
F:
	E = 0
	dp = m.G1
	if dp == 2 {
		goto aZ
	}
	G = D
	ae = E
	af = E
	ag = E
a0:
	dy = m.G1
	if dy == 2 {
		goto a1
	}
	ah = E
a2:
	dF = m.G1
	if dF == 0 {
		goto a3
	}
	H = G
a4:
	dH = m.G1
	aV = 0
	if base.B2i32(dH == aV)|base.B2i32(ah == aV) != 0 {
		goto a5
	}
a6:
	dJ = m.G1
	if dJ == 0 {
		goto a7
	}
	t = H
a8:
	dK = m.G1
	if dK == 0 {
		goto a9
	}
	ai = ae
	aj = af
	ak = ag
ba:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ah == 1) != 0 {
		goto bb
	}
	aY = t
bc:
	dR = m.G1
	if dR == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d1 = m.G1
	if d1 == 1 {
		g = D
		h = 3
		goto a
	}
	a5 = a4
	goto G
aZ:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = du
	ae = dx
	af = dv
	ag = dw
	goto a0
j:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = a3
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	a4 = 0
	goto i
a1:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ah = dE
	goto a2
a3:
	if G != 0 {
		t = G
		goto a8
	}
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	H = dG
	goto a4
a5:
	aW = 0
	m.StepsLeft = b - 1
	Fn5083(m, H, 25235409, aW)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		aZ = H
		a0 = ae
		a1 = af
		a2 = ag
		a3 = aW
		goto j
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	dL = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	dM = Fn12728(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dN = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	ai = dM
	aj = dN
	ak = dL
	goto ba
bb:
	m.StepsLeft = b - 1
	dP = Fn9524(m, ak, t, ai, aj)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dQ = m.G1
	if dQ == aX {
		aZ = t
		a0 = ai
		a1 = aj
		a2 = ak
		a3 = aX
		goto j
	}
	aY = dP
	goto bc
bd:
	a4 = aY
	goto i
I:
	a6 = 1
	m.StepsLeft = b - 1
	d3 = Fn5398(m, J, a6)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == a6 {
		g = J
		h = 4
		goto a
	}
	al = d3
	goto J
K:
	m.StepsLeft = b
	return al
M:
	a7 = 0
	d7 = m.G1
	if d7 == 2 {
		goto be
	}
	L = K
	an = a7
	ao = 1
bf:
	ef = m.G1
	if ef == 2 {
		goto bg
	}
	ap = a7
bh:
	em = m.G1
	a8 = 0
	if base.B2i32(em == a8)|base.B2i32(ap == a8) != 0 {
		goto bi
	}
	aq = L
bj:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(ap == 1) != 0 {
		goto bk
	}
bl:
	er = m.G1
	if er == 0 {
		goto bm
	}
bn:
	eB = m.G1
	if eB == 1 {
		g = K
		h = 5
		goto a
	}
	goto N
be:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 12
	eb = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(am)))
	ed = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(am)+8))
	L = ec
	an = ed
	ao = ee
	goto bf
k:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bb
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ao
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 12
	goto bn
bg:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	ap = el
	goto bh
bi:
	m.StepsLeft = b - 1
	en = Fn10851(m, L, an, ao)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		ba = L
		bb = 0
		goto k
	}
	aq = en
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5257(m, aq)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	eq = m.G1
	if eq == a9 {
		ba = aq
		bb = a9
		goto k
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	as = eE
	goto R
S:
	m.StepsLeft = b - 1
	Fn5083(m, as, 25184913, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = as
		h = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5549(m *base.Module, l0 int32, l1 int32) int32 {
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
	bh = Fn7480(m, q, ac)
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
	Fn9568(m, c)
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
	Fn5227(m, c)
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
		co = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn5083(m, t, 25238491, aw)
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
	Fn10197(m)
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
	cv = *(*int32)(unsafe.Add(a, _consts[9]))
	F = cv
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5083(m, F, 27754704, 0)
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
	J = 2819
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
	c3 = Fn10212(m, v, J, K, aB)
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
	di = *(*int32)(unsafe.Add(a, _consts[39]))
	dj = *(*int32)(unsafe.Add(a, uint32(d+24)))
	P = di
	Q = dj
	goto E
F:
	dl = m.G1
	if dl == 2 {
		goto aN
	}
	w = 25281865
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
	dB = Fn5219(m, w, S, T)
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
	Fn5257(m, V)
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
func Fn5693(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ac, ad, ae, af, ag, j, ah, ai, aj, ak, E, F, G, H, al int32
	var am, an, ao, ap, aq, ar, q, as, at, d, r, I, s, J, au, k int32
	var av, l, aw, ax, K, ay, az, aA, aB, L, aC, N, aD, n, O, aE int32
	var c, o, t, h, aF, P, aG, aH, aI, Q, aJ, R, u, v, aK, w int32
	var aL, aM, aN, aO, aP, e, aQ, aR, aS, aT, aU, aV, x, y, z, A int32
	var S, T, aW, aX, aY, aZ, a0, a1, a2, U, a3, a4, B, V, C, D int32
	var a5, W, a6, a7, a8, a9, ba, bb, bc, bd, be, f, bf, bg, bh, X int32
	var bi, bj, Y, Z, aa, bk, bl, bm, bn, bo, bp, p, bq, br, bs int32
	var ab, i int64
	_ = a6
	g = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	E = g
	F = g
	G = g
	H = g
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	q = g
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	c = E
	o = F
	t = G
	h = H
i:
	aF = m.G1
	P = 0
	if base.B2i32(aF == P)|base.B2i32(q == P) != 0 {
		goto j
	}
k:
	aH = m.G1
	if aH == 0 {
		goto l
	}
	u = o
	v = h
m:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
d:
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
	E = ah
	F = ai
	G = ak
	H = aj
	goto e
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aa
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = t
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	m.StepsLeft = b
	return
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto g
h:
	at = m.G0
	d = at + -64
	m.G0 = d
	r = 0
	I = *(*int32)(unsafe.Add(a, _consts[30]))
	if I == r {
		goto r
	}
	k = I
s:
	if k != 0 {
		goto t
	}
u:
	l = k
b:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if aw == 1 {
		goto v
	}
w:
	if l == 0 {
		goto x
	}
	L = l + 328
y:
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aC
z:
	n = N
A:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2836
	O = n + 16
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	c = d
	o = n
	t = aE
	h = O
	goto i
B:
	aD = *(*int32)(unsafe.Add(a, uint32(k+328)))
	n = aD
	goto A
r:
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	if s == 0 {
		l = r
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if J == 0 {
		l = r
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(J+12)))
	k = au
	goto s
t:
	av = *(*int32)(unsafe.Add(a, _consts[31]))
	if av == 0 {
		goto B
	}
	goto u
v:
	ax = *(*int32)(unsafe.Add(a, _consts[44]))
	K = ax + 616
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if ay != 0 {
		L = K
		goto y
	}
	goto w
x:
	az = *(*int32)(unsafe.Add(a, _consts[44]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+32)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+328)))
	N = aB
	goto z
j:
	m.StepsLeft = b - 1
	Fn5695(m, o)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		Y = o
		Z = h
		aa = 0
		goto a
	}
	goto k
l:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	Q = 32
	aJ = aI | Q
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aJ)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(t&Q == 0))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	R = c + 4
	u = R
	v = R
	goto m
n:
	w = 0
	aL = m.G1
	if aL == 2 {
		goto C
	}
	x = 2837
	y = u
	z = 2838
	A = v
	S = w
	T = w
D:
	aW = m.G1
	if aW == 2 {
		goto E
	}
	U = w
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	C = S
	D = T
H:
	a5 = m.G1
	W = 0
	if base.B2i32(a5 == W)|base.B2i32(U == W) != 0 {
		goto I
	}
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = 1
	bi = m.G1
	if bi == X {
		Y = u
		Z = v
		aa = X
		goto a
	}
	goto o
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = aQ
	y = aR
	z = aS
	A = aT
	S = aV
	T = aU
	goto D
L:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 24
	goto c
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	U = a2
	goto F
G:
	a4 = m.G0
	B = a4 - 16
	m.G0 = B
	m.StepsLeft = b - 1
	V = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	C = V
	D = B
	goto H
I:
	m.StepsLeft = b - 1
	a6 = Fn5300(m, C, x, y, z, A)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto L
	}
	goto J
K:
	m.G0 = D + 16
	goto c
p:
	m.G0 = c - -64
	goto q
}
func Fn5706(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, c, B, p int32
	var C, q, r, ao, ap, aq, ar, as, at, au, s, av, aw, D, ax, t int32
	var i, ay, E, u, az, F, v, aA, aB, aC, aD, aE, G, aF, aG, H int32
	var I, aH, aI, aJ, aK, aL, aM, aN, J, aO, aP, K, aQ, k, l, aR int32
	var aS, L, n, aT, N, aU, aV, O, w, aW, aX, aY, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, Q, a6, f, a7, a8, a9, ba, R, g, x, bb, S int32
	var bc, o, y, z, bd, be, T, bf, U, bg, bh, V, j, W, bi, X int32
	var A, bj, Y, Z, aa, ab, ac, bk, bl, bm, bn, bo, bp, h, bq, br int32
	var bs int32
	d = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	c = l0
	B = d
	p = d
	C = d
	q = d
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
	W = c + 16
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
	c = ai
	B = an
	p = aj
	C = ak
	q = al
	r = am
	goto h
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ac
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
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
	s = au
	goto j
k:
	aw = m.G0
	D = aw - 16
	m.G0 = D
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	t = base.B2i32(ax&1 == 0)
	i = D
	goto l
m:
	if t == 0 {
		goto D
	}
E:
	A = c + 16
	goto b
F:
	u = E
	goto n
D:
	E = *(*int32)(unsafe.Add(a, uint32(c+96)))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[23]))
	k = aQ
	l = K
	goto L
M:
	if k == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, _consts[24]))
	if aS == 0 {
		w = k
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	n = L
	goto N
S:
	w = 28494832
	goto d
O:
	m.StepsLeft = b - 1
	aU = Fn11198(m, n)
	a = m.M
	b = m.StepsLeft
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
		A = c + 16
		goto b
	}
f:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	R = 0
	g = R
	x = base.B2i32(ba&1 == R)
	goto r
s:
	if x != 0 {
		j = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+96)))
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
	m.StepsLeft = b - 1
	be = Fn9434(m, y, o, z)
	a = m.M
	b = m.StepsLeft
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
	X = c
	goto B
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return A
}
func Fn5725(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, T, U, V, W, X, d, Y, Z, aa, ab, ac, h, i, v, w int32
	var x, ad, ae, af, ag, ah, ai, aj, y, ak, al, z, o, c, am, p int32
	var A, q, B, C, an, e, D, ao, j, r, ap, aq, E, ar, as, at int32
	var au, F, av, G, aw, s, H, I, ax, t, J, K, L, N, O, k int32
	var u, P, Q, ay, az, l, n, aA, R, aB, aC, S, aD, aE, aF, aG int32
	var aH, aI, aJ, f, aK, aL, aM int32
	g = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	h = l0
	i = l1
	v = g
	w = g
	x = g
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	y = g
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	o = w
	c = x
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	L = i
	N = v
	O = o
j:
	k = h
	u = L
	P = N
	Q = O
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto l
	}
	l = P
	n = Q
m:
	aA = m.G1
	R = 0
	if base.B2i32(aA == R)|base.B2i32(y == R) != 0 {
		goto n
	}
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
a:
	aD = m.G1
	if aD == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = Y
	i = Z
	v = aa
	w = ac
	x = ab
	goto d
s:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 20
	m.StepsLeft = b
	return
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	y = aj
	goto f
g:
	al = m.G0
	z = al - 16
	m.G0 = z
	o = base.B2i32(uint32(i) <= uint32(h))
	c = z
	goto h
i:
	if o != 0 {
		goto a
	}
	p = 0
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	if A == p {
		goto t
	}
	e = A
u:
	D = e + 156
	if e != 0 {
		goto v
	}
w:
	j = e
	r = D
b:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if ap == 1 {
		goto x
	}
y:
	if j == 0 {
		goto z
	}
	F = j + 328
A:
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	G = av
B:
	s = r
	H = G
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I != 0 {
		goto D
	}
	t = 0
E:
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(J)
	K = t & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(K)
	L = (i - h) >> 2
	N = t
	O = K
	goto j
F:
	aw = *(*int32)(unsafe.Add(a, uint32(e+328)))
	s = D
	H = aw
	goto C
t:
	q = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	B = 156
	if q == 0 {
		j = p
		r = B
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if C == 0 {
		j = p
		r = B
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(C+12)))
	e = an
	goto u
v:
	ao = *(*int32)(unsafe.Add(a, _consts[31]))
	if ao == 0 {
		goto F
	}
	goto w
x:
	aq = *(*int32)(unsafe.Add(a, _consts[44]))
	E = aq + 616
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	if ar != 0 {
		F = E
		goto A
	}
	goto y
z:
	as = *(*int32)(unsafe.Add(a, _consts[44]))
	at = *(*int32)(unsafe.Add(a, uint32(as+32)))
	au = *(*int32)(unsafe.Add(a, uint32(at+328)))
	G = au
	goto B
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	t = ax
	goto E
l:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	l = c + 4
	n = az
	goto m
n:
	m.StepsLeft = b - 1
	Fn5720(m, l, n)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto s
	}
	goto o
p:
	S = u - 1
	if S != 0 {
		k = k + 4
		u = S
		P = l
		Q = n
		goto k
	}
	goto a
q:
	m.G0 = c + 16
	goto r
}
func Fn5813(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, P, Q, R, S, T, q, U, V, r, s, W, X, Y, Z, aa int32
	var ab, ac, t, ad, ae, j, u, k, v, af, d, ag, e, ah, ai, w int32
	var aj, ak, al, am, x, an, y, ao, z, l, A, B, ap, n, C, f int32
	var aq, o, ar, D, as, E, p, F, at, g, au, h, av, aw, G, ax int32
	var ay, az, aA, H, aB, I, aC, J, i, aD, K, aE, aF, L, N, aG int32
	var aH, aI, aJ, aK, aL, aM, O, aN, aO, aP int32
	c = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	r = c
	s = c
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	t = c
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	n = r
	C = c
	f = s
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	i = n
j:
	aD = m.G1
	K = 0
	if base.B2i32(aD == K)|base.B2i32(t == K) != 0 {
		goto k
	}
l:
	aF = m.G1
	if aF != 0 {
		goto m
	}
	L = 0
n:
	N = L
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 8
	T = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	V = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = U
	s = V
	goto d
q:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = f
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 8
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
	t = ac
	goto f
g:
	ae = m.G0
	j = ae - 16
	m.G0 = j
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	if u == 0 {
		goto r
	}
	d = u
s:
	if d != 0 {
		goto t
	}
u:
	e = d
a:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if ah == 1 {
		goto v
	}
w:
	if e == 0 {
		goto x
	}
	x = e + 328
y:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	y = an
z:
	z = y
A:
	l = 16
	A = z + l
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	ap = B | l
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ap)
	n = 6
	C = B & l
	f = j
	goto h
B:
	ao = *(*int32)(unsafe.Add(a, uint32(d+328)))
	z = ao
	goto A
r:
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	if k == 0 {
		e = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if v == 0 {
		e = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(v+12)))
	d = af
	goto s
t:
	ag = *(*int32)(unsafe.Add(a, _consts[31]))
	if ag == 0 {
		goto B
	}
	goto u
v:
	ai = *(*int32)(unsafe.Add(a, _consts[44]))
	w = ai + 616
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj != 0 {
		x = w
		goto y
	}
	goto w
x:
	ak = *(*int32)(unsafe.Add(a, _consts[44]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	am = *(*int32)(unsafe.Add(a, uint32(al+328)))
	y = am
	goto z
i:
	if C != 0 {
		N = n
		goto o
	}
	o = 0
	ar = *(*int32)(unsafe.Add(a, _consts[44]))
	D = ar + 608
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = as + 1
	E = *(*int32)(unsafe.Add(a, _consts[30]))
	if E == o {
		goto C
	}
	g = E
D:
	if g != 0 {
		goto E
	}
F:
	h = g
b:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if av == 1 {
		goto G
	}
H:
	if h == 0 {
		goto I
	}
	H = h + 328
J:
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aB
K:
	J = I
L:
	i = J
	goto j
M:
	aC = *(*int32)(unsafe.Add(a, uint32(g+328)))
	J = aC
	goto L
C:
	p = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	if p == 0 {
		h = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(p+28)))
	if F == 0 {
		h = o
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(F+12)))
	g = at
	goto D
E:
	au = *(*int32)(unsafe.Add(a, _consts[31]))
	if au == 0 {
		goto M
	}
	goto F
G:
	aw = *(*int32)(unsafe.Add(a, _consts[44]))
	G = aw + 616
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	if ax != 0 {
		H = G
		goto J
	}
	goto H
I:
	ay = *(*int32)(unsafe.Add(a, _consts[44]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+32)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+328)))
	I = aA
	goto K
k:
	m.StepsLeft = b - 1
	Fn5695(m, i)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto q
	}
	goto l
m:
	L = i
	goto n
p:
	m.G0 = f + 16
	m.StepsLeft = b
	return N
}
func Fn5896(m *base.Module, l0 int32) int32 {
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
	ad = float64(0)
	I = G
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
	E = ad
	w = I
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
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bz = *(*float64)(unsafe.Add(a, uint32(o)+4))
	H = al
	ad = bz
	I = am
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
	K = *(*int32)(unsafe.Add(a, _consts[30]))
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
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	E = D
	w = p
	goto l
B:
	aF = *(*int32)(unsafe.Add(a, uint32(g+328)))
	d = aF
	goto z
q:
	r = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ax = *(*int32)(unsafe.Add(a, _consts[31]))
	if ax == 0 {
		goto B
	}
	goto t
u:
	az = *(*int32)(unsafe.Add(a, _consts[44]))
	N = az + 616
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if aA != 0 {
		O = N
		goto x
	}
	goto v
w:
	aB = *(*int32)(unsafe.Add(a, _consts[44]))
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
	m.StepsLeft = b - 1
	V = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	a5 = *(*int32)(unsafe.Add(a, _consts[45]))
	k = V
	l = a5
	z = y
	goto H
I:
	m.StepsLeft = b - 1
	a7 = Fn5648(m, k, l, 4, 20)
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
	Fn10611(m, c)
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
func Fn6018(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ap, aq, ar, as, at, f, au, av, aw, ax, ay, c, g, P, Q int32
	var R, az, aA, aB, aC, aD, aE, aF, l, aG, aH, S, T, aI, n, d int32
	var e, aJ, U, V, aK, W, X, aL, aM, aN, aO, aP, z, aQ, aR, aS int32
	var h, A, Y, aT, aU, aV, aW, aX, aY, aZ, Z, a0, i, a1, aa, ab int32
	var a2, a3, o, a4, ac, a5, a6, p, a7, a8, a9, ba, bb, bc, B, bd int32
	var be, bf, C, bg, q, bh, ad, ae, af, bi, ag, bj, ah, r, D, s int32
	var bk, E, bl, bm, bn, bo, bp, t, bq, br, bs, bt, u, F, G, H int32
	var bu, bv, bw, bx, by, bz, bA, bB, ai, aj, bC, bD, ak, bE, bF, bG int32
	var bH, bI, bJ, bK, v, bL, bM, bN, al, am, bO, I, bP, w, x, J int32
	var bQ, bR, an, bS, bT, ao, y, bU, K, L, N, O, bV, bW, bX, bY int32
	var bZ, b0, j, b1, b2, b3 int32
	k = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	c = l0
	g = l1
	P = k
	Q = k
	R = k
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	l = k
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	n = P
	d = Q
	e = R
l:
	aJ = m.G1
	if aJ|e == 0 {
		goto m
	}
	aK = m.G1
	W = 0
	if base.B2i32(aK == W)|base.B2i32(l == W) != 0 {
		goto n
	}
	q = n
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	ae = q
q:
	af = ae
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	r = c
	D = af
	s = e
t:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	I = D
v:
	bP = m.G1
	if bP == 0 {
		y = I
		goto a
	}
	w = r
	x = I
	J = s
e:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
x:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	ao = x
z:
	y = ao
a:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = au
	g = ay
	P = av
	Q = aw
	R = ax
	goto h
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = O
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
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
	l = aF
	goto j
k:
	aH = m.G0
	S = aH - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aI = *(*int32)(unsafe.Add(a, _consts[28]))
	n = T
	d = S
	e = base.B2i32(T != aI)
	goto l
m:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	V = base.B2i32(U&16 == 0)
	if U&16 == 0 {
		af = V
		goto r
	}
	w = c
	x = V
	J = e
	goto e
n:
	X = 0
	aL = m.G1
	if aL == 2 {
		goto B
	}
	h = n
	A = 4065
	Y = X
C:
	aT = m.G1
	if aT == 2 {
		goto D
	}
	Z = X
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	i = Y
G:
	a1 = m.G1
	aa = 0
	if base.B2i32(a1 == aa)|base.B2i32(Z == aa) != 0 {
		goto H
	}
	o = h
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		K = c
		L = n
		N = e
		O = 0
		goto b
	}
	q = C
	goto o
B:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	aR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	h = aQ
	A = aR
	Y = aS
	goto C
K:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ab
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	C = 0
	goto c
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	Z = aZ
	goto E
F:
	if h != 0 {
		i = 0
		goto G
	}
	C = 1
	goto c
H:
	ab = 0
	m.StepsLeft = b - 1
	a2 = Fn10876(m, h, A, ab)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto K
	}
	o = a2
	goto I
J:
	if o == 0 {
		p = i
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ac == 0 {
		p = i
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a5&15 == 7 {
		p = i
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(uint32(a6)>>20) & 1
d:
	C = p
	goto c
p:
	ad = base.B2i32(q == 0)
	if q == 0 {
		w = c
		x = ad
		J = e
		goto e
	}
	ae = ad
	goto q
s:
	ag = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bj&64 == 0 {
		goto L
	}
	ah = 2
	if g == 10 {
		y = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	r = d + 8
	D = ah
	s = ag
	goto t
L:
	y = ag
	goto a
u:
	E = 2
	bl = m.G1
	if bl == E {
		goto M
	}
	u = s
	F = E
	G = r
	H = E
N:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto O
	}
	ai = 0
P:
	if base.B2i32(bu == 0)|base.B2i32(ai == 0) != 0 {
		goto Q
	}
	ak = u
R:
	bE = m.G1
	if bE == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = 1
	bO = m.G1
	if bO == am {
		K = r
		L = D
		N = s
		O = am
		goto b
	}
	I = al
	goto v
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
	u = bq
	F = br
	G = bs
	H = bt
	goto N
T:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aj
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	al = 0
	goto f
O:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ai = bB
	goto P
Q:
	aj = 0
	m.StepsLeft = b - 1
	bC = Fn8105(m, u, F, G, H, aj)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto T
	}
	ak = bC
	goto R
S:
	al = ak
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	goto x
y:
	an = 1
	m.StepsLeft = b - 1
	bS = Fn10885(m, w, 4065, an, d)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == an {
		K = w
		L = x
		N = J
		O = 2
		goto b
	}
	ao = bS
	goto z
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return y
}
func Fn6067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, _consts[28]))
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
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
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
	aa = Fn11144(m)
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
	bn = Fn5646(m, o, h, v, ad, w, I)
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
	Fn5647(m, d)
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
	bJ = Fn6004(m, e, c)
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
	Fn6065(m, p, D, B)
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
func Fn6098(m *base.Module, l0 int32) int32 {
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
	m.StepsLeft = b - 1
	al = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = al
	bc = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	bd = Fn10832(m, bc)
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
	m.StepsLeft = b - 1
	am = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = am
	bg = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	an = Fn10856(m, bg)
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
	bj = Fn10005(m, q)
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
	X = 2929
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
	bE = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	Y = bE
	goto U
V:
	m.StepsLeft = b - 1
	bG = Fn4917(m, t, U, V, W, X, Y)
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
	Fn9568(m, c)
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
	cm = *(*int32)(unsafe.Add(a, _consts[47]))
	w = cm
	goto am
an:
	m.StepsLeft = b - 1
	co = Fn10696(m, d, w)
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
	cr = *(*int32)(unsafe.Add(a, _consts[48]))
	y = cr
	ae = aK
	af = x
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5083(m, y, 25195198, 0)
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
	cx = *(*int32)(unsafe.Add(a, _consts[47]))
	B = cx
	C = ag<<(uint(aS)%32) | aS
	goto az
aA:
	m.StepsLeft = b - 1
	Fn10717(m, A, B, C)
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
	cB = Fn5301(m, 3084, D, 2925, D)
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
	Fn5227(m, c)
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
func Fn6103(m *base.Module, l0 int32) int32 {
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
	m.StepsLeft = b - 1
	N = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = N
	ay = *(*int32)(unsafe.Add(a, uint32(N+8)))
	m.StepsLeft = b - 1
	az = Fn10832(m, ay)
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
	m.StepsLeft = b - 1
	O = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = O
	aC = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = b - 1
	P = Fn10856(m, aC)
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
	aF = Fn10005(m, l)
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
	G = 2929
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
	a0 = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	H = a0
	goto S
T:
	m.StepsLeft = b - 1
	a2 = Fn4917(m, p, D, E, F, G, H)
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
	Fn9568(m, c)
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
	Fn5991(m, c, 3063, c)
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
	Fn5227(m, c)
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
func Fn6186(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, N, O, P, Q, R, e, S, T, U, V, W, X, Y, c, w int32
	var x, y, z, A, B, Z, aa, ab, ac, ad, ae, af, i, ag, C, ah int32
	var n, o, ai, D, E, F, p, j, G, q, r, aj, ak, al, k, am int32
	var H, an, ao, g, ap, aq, h, ar, I, as, J, at, au, av, aw, l int32
	var ax, ay, K, az, s, L, aA, aB, aC, t, u, v, aD, aE, aF, aG int32
	var aH, aI, f, aJ, aK, aL int32
	d = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	w = d
	x = d
	y = d
	z = d
	A = d
	B = d
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	i = d
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	n = w
	o = A
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	E = n
	F = z
	p = B
j:
	j = E
	G = x
	q = y
	r = F
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	if aj == 0 {
		goto l
	}
	k = G
m:
	am = m.G1
	H = 0
	if base.B2i32(am == H)|base.B2i32(i == H) != 0 {
		goto n
	}
	g = k
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	h = q
q:
	ar = m.G1
	if h != 0 {
		goto r
	}
	I = 1
s:
	if I != 0 {
		goto t
	}
u:
	av = m.G1
	if av == 0 {
		goto v
	}
	l = h
w:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	K = l
z:
	az = m.G1
	if az == 0 {
		goto A
	}
b:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 28
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = S
	w = Y
	x = X
	y = T
	z = U
	A = V
	B = W
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = v
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 28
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
	i = af
	goto f
g:
	C = c + 12
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	n = base.B2i32(ah <= 0)
	o = C
	goto h
i:
	if n != 0 {
		goto b
	}
	D = 0
	E = D
	F = D
	p = c + 16
	goto j
l:
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	al = *(*int32)(unsafe.Add(a, uint32(j+ak)))
	k = al
	goto m
n:
	m.StepsLeft = b - 1
	an = Fn7669(m, k, 8, 25247742, 3409)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		t = k
		u = q
		v = 0
		goto a
	}
	g = an
	goto o
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	h = base.B2i32(aq != 1)
	goto q
r:
	I = ar
	goto s
t:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
D:
	au = m.G1
	if au == 0 {
		K = h
		goto z
	}
	goto u
C:
	m.StepsLeft = b - 1
	Fn5991(m, g, 3085, c)
	a = m.M
	b = m.StepsLeft
	J = 1
	at = m.G1
	if at == J {
		t = g
		u = h
		v = J
		goto a
	}
	goto D
v:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	l = aw
	goto w
x:
	m.StepsLeft = b - 1
	Fn5991(m, g, 2938, l)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		t = g
		u = l
		v = 2
		goto a
	}
	goto y
A:
	s = r + 1
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = base.B2i32(s < L)
	if s < L {
		j = j + 4
		G = aA
		q = K
		r = s
		goto k
	}
	goto b
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return aC
}
func Fn6226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	o = ai
	goto i
j:
	F = 0
	m.StepsLeft = b - 1
	Fn5083(m, o, 25357308, F)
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
	G = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	p = G
	goto o
p:
	H = 0
	m.StepsLeft = b - 1
	ao = Fn5645(m, p, H, 32794, 1610612736, H, 16)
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
	as = *(*int32)(unsafe.Add(a, _consts[30]))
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
	m.StepsLeft = b - 1
	at = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = at
	goto x
t:
	m.StepsLeft = b - 1
	aw = Fn5822(m, g)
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
func Fn6296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bN, bO, bP, bQ, bR, e, bS, bT, bU, bV, bW, bX, z, A, B int32
	var aY, as, aZ, bY, bZ, b0, b1, b2, b3, b4, i, b5, b6, C, D, j int32
	var b7, a0, at, b8, b9, ca, cb, cc, k, cd, ce, cf, cg, ch, l, au int32
	var a1, a2, E, ci, cj, ck, cl, cm, cn, co, F, cp, cq, a3, n, G int32
	var cr, o, cs, a4, a5, ct, cu, av, cv, H, a6, cw, cx, I, J, cy int32
	var cz, a7, cA, a8, K, a9, ba, cB, bb, aw, ax, cC, cD, L, cE, cF int32
	var cG, bc, bd, cH, ay, az, aA, aB, cI, cJ, cK, cL, cM, cN, p, cO int32
	var cP, cQ, be, cR, N, cS, O, cT, bf, bg, q, cU, aC, cV, aD, cW int32
	var P, cX, cY, cZ, c0, c1, aE, c2, c3, c4, Q, aF, bh, c5, c6, c7 int32
	var c8, c9, da, db, bi, dc, dd, R, S, de, bj, aG, df, dg, bk, dh int32
	var bl, di, dj, dk, dl, dm, dn, aH, do, dp, dq, bm, bn, dr, aI, ds int32
	var T, dt, aJ, du, dv, dw, dx, dy, r, dz, dA, dB, dC, dD, s, aK int32
	var bo, bp, U, dE, dF, dG, dH, dI, dJ, dK, V, dL, dM, bq, t, W int32
	var dN, u, dO, br, bs, dP, dQ, aL, dR, X, bt, dS, dT, Y, Z, dU int32
	var dV, bu, dW, bv, aa, bw, bx, dX, by, aM, aN, dY, dZ, ab, d0, d1 int32
	var d2, bz, bA, d3, aO, aP, aQ, aR, d4, d5, d6, d7, d8, d9, v, ea int32
	var eb, ec, bB, ed, ac, ee, f, bC, ef, eg, ad, eh, ei, ej, ek, el int32
	var ae, em, en, eo, ep, d, aS, bD, aT, eq, er, es, et, eu, ev, ew int32
	var w, ex, ey, bE, c, ez, bF, bG, bH, eA, eB, g, eC, af, eD, bI int32
	var ag, x, eE, ah, eF, eG, bJ, eH, ai, eI, bK, bL, eJ, aU, aV, eK int32
	var eL, eM, eN, eO, eP, eQ, bM, aW, eR, eS, eT, eU, aX, eV, eW, eX int32
	var aj, ak, al, am, eY, eZ, e0, e1, e2, e3, an, e4, e5, e6, e7, ao int32
	var e8, ap, aq, ar, e9, fa, fb, fc, fd, fe, h, ff, fg, fh int32
	y = 0
	bN = m.G1
	if bN == 2 {
		goto j
	}
	z = l0
	A = l1
	B = l2
	aY = y
	as = y
	aZ = y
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
	D = aY
	j = aZ
o:
	b7 = m.G1
	a0 = 0
	if base.B2i32(b7 == a0)|base.B2i32(i == a0) != 0 {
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
	bf = O
u:
	bg = N
	q = bf
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if cU == 0 {
		goto w
	}
	aD = bg
x:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	aI = aD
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
	ac = aI
D:
	ee = m.G1
	if base.B2i32(ee == 0)&base.B2i32(ac == -1) != 0 {
		bg = ac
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
	e8 = m.G1
	if e8 == 0 {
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
	aY = bU
	as = bV
	aZ = bW
	goto k
a:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = ar
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 24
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
	a1 = D
	a2 = at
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
	n = a1
	G = a2
N:
	cr = m.G1
	if cr == 0 {
		goto O
	}
	o = G
P:
	cs = m.G1
	a4 = 0
	if base.B2i32(cs == a4)|base.B2i32(F == a4) != 0 {
		goto Q
	}
	av = l
R:
	cv = m.G1
	if cv == 0 {
		K = av
		a9 = o
		ba = E
		goto S
	}
	H = av
	a6 = o
T:
	cw = m.G1
	if cw == 0 {
		goto U
	}
	I = a6
	J = E
V:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(F == 1) != 0 {
		goto W
	}
	a8 = H
X:
	K = a8
	a9 = I
	ba = J
S:
	cB = m.G1
	if cB == 0 {
		goto Y
	}
	aw = a9
	ax = ba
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
	bc = L
ad:
	bd = bc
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
	N = be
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
	a1 = ce
	a2 = cf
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
	be = 0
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
	a3 = cq - 16
	m.G0 = a3
	n = a3
	G = 0
	goto N
O:
	if G != 0 {
		H = l
		a6 = G
		goto T
	}
	o = n + 12
	goto P
Q:
	a5 = 1
	m.StepsLeft = b - 1
	ct = Fn12553(m, l, o, 28749844, 28749848, a5)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == a5 {
		ay = l
		az = o
		aA = E
		aB = 0
		goto d
	}
	av = ct
	goto R
U:
	cx = *(*int32)(unsafe.Add(a, _consts[49]))
	I = n + 12
	J = cx
	goto V
W:
	m.StepsLeft = b - 1
	cz = Fn12580(m, H, I, 28749844, J)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cA = m.G1
	if cA == a7 {
		ay = H
		az = I
		aA = J
		aB = a7
		goto d
	}
	a8 = cz
	goto X
Y:
	bb = -1
	aw = bb
	ax = base.B2i32(K != bb)
	goto Z
aa:
	if ax != 0 {
		cD = *(*int32)(unsafe.Add(a, _consts[50]))
		L = cD
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 44
	bd = aw
	goto ae
ac:
	m.StepsLeft = b - 1
	cF = Fn12534(m, K, L, au)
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
	bc = cF
	goto ad
af:
	m.G0 = n + 16
	be = bd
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
	bf = 0
	goto u
w:
	aC = -1
	cV = *(*int32)(unsafe.Add(a, _consts[39]))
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
	Q = P
	aF = P
	bh = P
ah:
	c5 = m.G1
	if c5 == 2 {
		goto ai
	}
	bi = P
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	S = bh
al:
	de = m.G1
	bj = 0
	if base.B2i32(de == bj)|base.B2i32(bi == bj) != 0 {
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
	aI = bm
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
	Q = c2
	aF = c4
	bh = c3
	goto ah
ap:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aG
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = Q
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aF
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
	bi = db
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
	aG = 0
	m.StepsLeft = b - 1
	df = Fn12481(m, 28450180, aG, S, aG)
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
	aJ = 0
	du = m.G1
	if du == 2 {
		goto as
	}
	s = z
	aK = A
	bo = j
	bp = aJ
	U = aJ
at:
	dE = m.G1
	if dE == 2 {
		goto au
	}
	V = aJ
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
	aL = s
aB:
	dR = m.G1
	if dR == 0 {
		aa = aL
		bw = u
		bx = U
		goto aC
	}
	X = aL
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
	aM = bw
	aN = bx
aJ:
	dY = m.G1
	if dY == 0 {
		goto aK
	}
	ab = aM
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
		ap = aI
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
	aK = dD
	bo = dA
	bp = dB
	U = dC
	goto at
e:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aR
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aQ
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
	dP = Fn12553(m, s, u, 28749844, 28749848, bs)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bs {
		aO = s
		aP = u
		aQ = U
		aR = 0
		goto e
	}
	aL = dP
	goto aB
aE:
	dT = *(*int32)(unsafe.Add(a, _consts[49]))
	Y = t + 12
	Z = dT
	goto aF
aG:
	m.StepsLeft = b - 1
	dV = Fn12580(m, X, Y, 28749844, Z)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dW = m.G1
	if dW == bu {
		aO = X
		aP = Y
		aQ = Z
		aR = bu
		goto e
	}
	bv = dV
	goto aH
aI:
	by = -1
	aM = by
	aN = base.B2i32(aa != by)
	goto aJ
aK:
	if aN != 0 {
		dZ = *(*int32)(unsafe.Add(a, _consts[50]))
		ab = dZ
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 44
	bA = aM
	goto aO
aM:
	m.StepsLeft = b - 1
	d1 = Fn12534(m, aa, ab, aK)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		aO = aa
		aP = ab
		aQ = aN
		aR = 2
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
	aS = ad
	bD = ad
	aT = ad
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
	g = aS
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
		aW = x
		goto a8
	}
	bL = ai
a9:
	eJ = m.G1
	if eJ == 0 {
		goto ba
	}
	aU = bL
	aV = x
bb:
	eK = m.G1
	if eK == 0 {
		goto bc
	}
bd:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(w == 2) != 0 {
		goto be
	}
bf:
	eQ = m.G1
	if eQ == 0 {
		goto bg
	}
	bM = aU
	aW = aV
a8:
	eR = m.G1
	if eR == 0 {
		goto bh
	}
	aX = d
bi:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(w == 3) != 0 {
		goto bj
	}
bk:
	eX = m.G1
	if eX == 0 {
		goto bl
	}
i:
	e7 = m.G1
	if e7 == 1 {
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
	en = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	d = em
	aS = eo
	bD = ep
	aT = en
	goto aR
b:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = am
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 16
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
	eA = Fn12467(m, d, bG, bH)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bG {
		aj = d
		ak = aS
		al = aT
		am = bH
		goto b
	}
	g = eA
	goto aX
aY:
	af = aT
	goto aZ
a0:
	if af != 0 {
		aU = g
		aV = af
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
	eG = Fn12467(m, d, 2, ah)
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
	m.StepsLeft = b - 1
	eL = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.StepsLeft = b - 1
	eN = Fn12589(m, eM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5113(m, 25207905, c)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		aj = d
		ak = aU
		al = aV
		am = 2
		goto b
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	eS = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.StepsLeft = b - 1
	eU = Fn12589(m, eT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	aX = c + 16
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5113(m, 25207845, aX)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		aj = aX
		ak = bM
		al = aW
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
func Fn6312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ah, ai, aj, ak, al, i, am, an, ao, ap, c, d, j, p, aq int32
	var ar, as, at, au, av, aw, e, ax, H, q, I, ay, az, J, aA, K int32
	var L, r, s, aB, N, t, aC, aD, aE, aF, aG, O, aH, aI, P, Q int32
	var aJ, aK, aL, aM, aN, aO, aP, R, aQ, aR, u, S, v, w, aS, T int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, U, a1, a2, a3, a4, a5, x, k int32
	var a6, a7, V, a8, W, a9, ba, X, Y, y, bb, Z, z, bc, bd, l int32
	var be, bf, bg, A, B, bh, C, bi, bj, bk, bl, bm, aa, bn, bo, ab int32
	var ac, bp, bq, br, bs, bt, bu, bv, ad, bw, bx, D, ae, E, F, by int32
	var af, bz, bA, bB, bC, bD, bE, bF, bG, ag, bH, bI, bJ, bK, bL, bM int32
	var G, bN, bO, bP, f, g, h, bQ, bR, bS, bT, bU, bV, n, bW, bX int32
	var bY int32
	o = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	c = l0
	d = l1
	j = l2
	p = l3
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	e = o
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	q = o
	I = o
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	J = q
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	r = c
	s = d
m:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(e == N) != 0 {
		goto n
	}
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	x = r
	k = s
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	W = k
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	X = x
u:
	Y = X
	y = W
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	Z = Y
	z = y
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	l = Z
z:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	A = l
	B = z
D:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	G = A
H:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	bP = m.G1
	if bP == 0 {
		goto K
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
	c = am
	d = an
	j = ao
	p = ap
	goto e
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = h
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = p
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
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
	e = aw
	goto g
h:
	H = *(*int32)(unsafe.Add(a, uint32(d+12)))
	q = H
	I = base.B2i32(H == 0)
	goto i
j:
	if I != 0 {
		Z = c
		z = d
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if az < 0 {
		A = c
		B = d
		goto D
	}
	J = base.B2i32(c == 6)
	goto k
l:
	if J != 0 {
		x = c
		k = d
		goto q
	}
	K = 2
	L = base.B2i32(c != 27)
	if c != 27 {
		Y = L
		y = K
		goto v
	}
	r = L
	s = K
	goto m
n:
	t = 0
	aC = m.G1
	if aC == 2 {
		goto L
	}
	P = t
	Q = t
M:
	aJ = m.G1
	if aJ == 2 {
		goto N
	}
	R = t
O:
	aQ = m.G1
	if aQ == 0 {
		goto P
	}
	v = P
	w = Q
Q:
	aS = m.G1
	T = 0
	if base.B2i32(aS == T)|base.B2i32(R == T) != 0 {
		goto R
	}
S:
	aU = m.G1
	if aU == 0 {
		goto T
	}
b:
	a4 = m.G1
	if a4 == 1 {
		f = r
		g = s
		h = 0
		goto a
	}
	goto o
L:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = aI
	Q = aH
	goto M
U:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = v
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	goto b
N:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aP
	goto O
P:
	aR = m.G0
	u = aR - 16
	m.G0 = u
	m.StepsLeft = b - 1
	S = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = S
	v = S
	w = u
	goto Q
R:
	m.StepsLeft = b - 1
	Fn10196(m, v)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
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
	a7 = Fn6315(m, k, j, p)
	a = m.M
	b = m.StepsLeft
	V = 1
	a8 = m.G1
	if a8 == V {
		f = x
		g = k
		h = V
		goto a
	}
	W = a7
	goto s
t:
	ba = 28749812
	*(*int32)(unsafe.Add(a, _consts[39])) = 6
	X = ba
	goto u
w:
	m.StepsLeft = b
	return y
y:
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	l = bd
	goto z
A:
	m.StepsLeft = b - 1
	Fn5083(m, l, 25238491, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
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
	bi = m.G1
	if bi == 2 {
		goto V
	}
	ab = C
	ac = C
W:
	bp = m.G1
	if bp == 2 {
		goto X
	}
	ad = C
Y:
	bw = m.G1
	if bw == 0 {
		goto Z
	}
	E = ab
	F = ac
aa:
	by = m.G1
	af = 0
	if base.B2i32(by == af)|base.B2i32(ad == af) != 0 {
		goto ab
	}
ac:
	bA = m.G1
	if bA == 0 {
		goto ad
	}
c:
	bK = m.G1
	if bK == 1 {
		f = A
		g = B
		h = 3
		goto a
	}
	goto F
V:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	bo = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = bo
	ac = bn
	goto W
ae:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = F
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = E
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	goto c
X:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ad = bv
	goto Y
Z:
	bx = m.G0
	D = bx - 16
	m.G0 = D
	m.StepsLeft = b - 1
	ae = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ae
	E = ae
	F = D
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn10196(m, E)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto ae
	}
	goto ac
ad:
	m.G0 = F + 16
	goto c
G:
	bM = *(*int32)(unsafe.Add(a, _consts[9]))
	G = bM
	goto H
I:
	m.StepsLeft = b - 1
	Fn5083(m, G, 27754704, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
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
func Fn6367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aO = *(*int32)(unsafe.Add(a, _consts[51]))
	o = aO
	goto O
P:
	if o != 0 {
		q = o
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	if !(0 <= w) {
		y = w
		p = 0
		goto Q
	}
	S = w & 16777215
	aQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if S < aQ {
		goto X
	}
	x = 0
Y:
	*(*int32)(unsafe.Add(a, _consts[51])) = x
	A = x
	goto c
X:
	aR = *(*int32)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[54])))
	x = aR
	goto Y
R:
	m.StepsLeft = b - 1
	aT = Fn4662(m)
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
	aW = *(*int32)(unsafe.Add(a, _consts[53]))
	if aW <= U {
		q = 0
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(U<<4)+uint32(_consts[54])))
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
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bc
	B = Y
	goto w
x:
	m.StepsLeft = b - 1
	Fn5083(m, r, 25275710, 0)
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
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bj
	goto F
G:
	m.StepsLeft = b - 1
	Fn5083(m, E, 25275919, 0)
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
func Fn6380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, ah, c, k, x int32
	var y, z, A, ai, aj, ak, al, am, an, ao, n, ap, aq, ar, B, C int32
	var D, as, E, at, F, G, H, o, i, g, d, I, J, p, au, K int32
	var av, aw, l, ax, L, N, ay, az, q, j, aA, O, r, aB, P, aC int32
	var s, t, u, aD, aE, Q, aF, v, aG, R, w, aH, S, T, U, V int32
	var W, aI, aJ, aK, aL, aM, aN, h, aO, aP, aQ int32
	e = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	c = l0
	k = l1
	x = e
	y = e
	z = e
	A = e
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	n = e
g:
	ap = m.G1
	aq = m.G1
	if aq != 0 {
		goto h
	}
	ar = m.G0
	B = 16
	C = ar - B
	m.G0 = C
	D = c + B
	as = *(*int32)(unsafe.Add(a, uint32(c+12)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&8192 != 0 {
		goto i
	}
	F = D
j:
	G = 127
	H = int32(uint32(E)>>22) & G
	o = H
	i = C
	g = F
	d = as
	I = base.B2i32(H != G)
k:
	if I != 0 {
		goto l
	}
	J = 1
m:
	p = 0
	au = m.G1
	if base.B2i32(au == p)|base.B2i32(n == p) != 0 {
		goto n
	}
	K = p
o:
	if K != 0 {
		goto p
	}
	l = o
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	j = c
s:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	s = l
	t = g
	u = d
u:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	v = j
w:
	aG = m.G1
	if aG != 0 {
		goto x
	}
	R = base.B2i32(v == k)
y:
	w = R
a:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = ac
	k = ad
	x = ae
	y = ah
	z = af
	A = ag
	goto e
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = W
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 24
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
	o = x
	i = y
	g = z
	d = A
	I = e
	goto k
i:
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	F = at
	goto j
l:
	J = ap
	goto m
n:
	K = J
	goto o
p:
	m.StepsLeft = b - 1
	av = Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		S = c
		T = o
		U = g
		V = d
		W = 0
		goto b
	}
	l = av
	goto q
r:
	L = 0
	if l < L {
		q = L
		goto c
	}
	N = l & 16777215
	ay = *(*int32)(unsafe.Add(a, _consts[53]))
	if ay <= N {
		q = 0
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(N<<4)+uint32(_consts[54])))
	q = az
c:
	j = q
	goto s
t:
	O = 0
	if d == O {
		w = O
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	if r != 1 {
		P = d - 1
		aC = base.I32_rem_s(P, r)
		s = g + (P - aC)
		t = g + d
		u = i + 12
		goto u
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(g+d-1))))
	w = base.B2i32(k == aB)
	goto a
v:
	m.StepsLeft = b - 1
	aE = Fn4653(m, s, t, u, j)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aF = m.G1
	if aF == Q {
		S = j
		T = s
		U = t
		V = u
		W = Q
		goto b
	}
	v = aE
	goto w
x:
	R = v
	goto y
z:
	m.G0 = i + 16
	m.StepsLeft = b
	return w
}
func Fn6389(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, as, at, au, av, aw, f, ax, ay, az, aA, aB, c, v, V, w int32
	var x, aC, aD, aE, aF, aG, aH, aI, j, aJ, aK, y, d, aL, W, k int32
	var aM, aN, aO, aP, aQ, z, aR, aS, aT, X, Y, Z, aU, aV, aW, aX int32
	var aY, aZ, a0, aa, a1, a2, ab, a3, l, A, g, a4, ac, ad, a5, a6 int32
	var a7, ae, af, a8, a9, ag, B, ah, n, C, ba, ai, bb, bc, aj, bd int32
	var o, be, bf, bg, bh, bi, bj, bk, bl, D, bm, bn, bo, ak, bp, p int32
	var bq, al, E, q, br, bs, am, bt, an, bu, bv, bw, ao, bx, r, s int32
	var h, by, F, bz, bA, G, bB, H, I, ap, bC, bD, J, K, bE, bF int32
	var bG, bH, bI, bJ, t, bK, bL, bM, bN, L, N, O, P, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, aq, ar, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var u, b5, b6, b7, b8, b9, Q, R, S, T, U, ca, cb, cc, cd, ce int32
	var cf, i, cg, ch, ci int32
	_ = bW
	e = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	c = l0
	v = e
	V = e
	w = e
	x = e
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	j = e
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	d = V
k:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(j == W) != 0 {
		goto l
	}
	p = v
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	E = w
	q = x
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	r = c
	s = p
	h = E
q:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	G = r
s:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	H = G
	I = s
	ap = h
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
	J = H
	K = ap
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
a:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ax
	v = aA
	V = aB
	w = ay
	x = az
	goto g
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = U
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 20
	m.StepsLeft = b
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	j = aI
	goto i
j:
	aK = m.G0
	y = aK - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	d = y
	goto k
l:
	k = 0
	aM = m.G1
	if aM == 2 {
		goto A
	}
	X = k
	Y = k
	Z = k
B:
	aU = m.G1
	if aU == 2 {
		goto C
	}
	aa = k
D:
	a1 = m.G1
	if a1 == 0 {
		goto E
	}
	l = X
	A = Y
	g = Z
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	n = l
	C = A
H:
	ba = m.G1
	ai = 0
	if base.B2i32(ba == ai)|base.B2i32(aa == ai) != 0 {
		goto I
	}
	aj = C
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
L:
	o = n
c:
	be = m.G1
	if be == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = m.G1
	if bp == 1 {
		Q = c
		R = v
		S = w
		T = x
		U = 0
		goto b
	}
	p = ak
	goto m
A:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	aS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	X = aR
	Y = aT
	Z = aS
	goto B
N:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	ak = 0
	goto d
C:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	aa = a0
	goto D
E:
	a2 = m.G0
	ab = a2 - 16
	m.G0 = ab
	a3 = *(*int32)(unsafe.Add(a, _consts[30]))
	l = 28507252
	A = a3
	g = ab
	goto F
G:
	if A != 0 {
		o = l
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+32)))
	if a5 == a7 {
		o = l
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
	if ae != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	af = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = af
	a8 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	ag = a9
P:
	B = ag + 308
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if ah != 0 {
		o = B
		goto c
	}
	n = B
	C = ah
	goto H
O:
	ag = ae
	goto P
I:
	m.StepsLeft = b - 1
	bb = Fn6398(m)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto N
	}
	aj = bb
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	goto L
M:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	m.G0 = g + 16
	ak = bf
	goto d
n:
	al = *(*int32)(unsafe.Add(a, _consts[55]))
	E = al
	q = base.B2i32(p == al)
	goto o
p:
	if q == 0 {
		goto Q
	}
R:
	an = c + 16
	bu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bv&32 != 0 {
		goto S
	}
	ao = an
T:
	bx = *(*int32)(unsafe.Add(a, _consts[57]))
	r = bx
	s = ao
	h = bu
	goto q
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(E+12)))
	am = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	bt = base.B2i32(0 <= am)
	if 0 <= am {
		H = c
		I = p
		ap = bt
		goto u
	}
	goto R
S:
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bw
	goto T
r:
	F = 1
	m.StepsLeft = b - 1
	bz = Fn12686(m, s, F, h, r)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == F {
		Q = r
		R = s
		S = h
		T = q
		U = F
		goto b
	}
	G = bz
	goto s
t:
	if uint32(h) <= uint32(G) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	bD = *(*int32)(unsafe.Add(a, _consts[56]))
	J = bD
	K = d + 12
	goto w
x:
	bF = m.G1
	if bF == 2 {
		goto U
	}
	L = I
	N = J
	O = 1
	P = K
V:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto W
	}
	aq = 0
X:
	if base.B2i32(bO == 0)|base.B2i32(aq == 0) != 0 {
		goto Y
	}
Z:
	bY = m.G1
	if bY == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = m.G1
	if b8 == 1 {
		Q = J
		R = I
		S = K
		T = q
		U = 2
		goto b
	}
	goto a
U:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = bK
	N = bL
	O = bM
	P = bN
	goto V
aa:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = P
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	goto e
W:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aq = bV
	goto X
Y:
	ar = 1
	m.StepsLeft = b - 1
	bW = Fn10918(m, L, N, O, P, ar)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == ar {
		goto aa
	}
	goto Z
y:
	m.G0 = d + 16
	goto z
}
func Fn6427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aB, aC, aD, aE, aF, d, aG, aH, aI, aJ, aK, aL, c, i, r int32
	var s, t, L, aM, aN, aO, aP, aQ, aR, aS, j, aT, ad, aU, aV, k int32
	var aW, u, aX, ae, aY, aZ, af, N, ag, a0, a1, l, v, n, a2, a3 int32
	var O, a4, a5, a6, a7, a8, ah, a9, ba, e, ai, bb, bc, bd, be, bf int32
	var bg, bh, P, bi, aj, w, ak, bj, x, bk, al, bl, bm, Q, bn, o int32
	var am, bo, bp, R, bq, br, an, bs, ao, bt, ap, aq, ar, bu, bv, bw int32
	var bx, by, bz, as, bA, bB, bC, S, at, bD, y, bE, au, f, g, bF int32
	var T, bG, U, av, bH, z, V, A, bI, bJ, bK, W, bL, p, B, C int32
	var D, bM, aw, bN, bO, bP, bQ, bR, X, bS, bT, bU, E, Y, Z, bV int32
	var bW, bX, bY, bZ, b0, b1, aa, b2, ax, b3, b4, ab, b5, ay, b6, b7 int32
	var az, aA, b8, b9, ca, cb, cc, cd, ac, ce, cf, cg, ch, ci, F, G int32
	var H, I, J, K, cj, ck, cl, cm, cn, co, h, cp, cq, cr int32
	q = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	c = l0
	i = l1
	r = l2
	s = q
	t = q
	L = q
h:
	aM = m.G1
	if aM == 2 {
		goto i
	}
	j = q
j:
	aT = m.G1
	ad = 0
	if base.B2i32(aT == ad)|base.B2i32(j == ad) != 0 {
		goto k
	}
	k = L
l:
	aW = m.G1
	if aW != 0 {
		goto m
	}
	u = base.B2i32(c <= 0)
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	l = u
	v = s
	n = t
p:
	a2 = m.G1
	if a2|v == 0 {
		goto q
	}
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	y = v
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	f = c
	g = y
d:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	z = f
	V = l
	A = n
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	W = z
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	p = W
	B = V
	C = g
	D = A
b:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aG
	i = aL
	r = aH
	s = aI
	t = aJ
	L = aK
	goto h
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = K
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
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
	j = aS
	goto j
k:
	m.StepsLeft = b - 1
	aU = Fn7638(m, r)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		F = c
		G = r
		H = s
		I = t
		J = L
		K = 0
		goto a
	}
	k = aU
	goto l
m:
	u = r
	goto n
o:
	if u != 0 {
		p = c
		B = u
		C = s
		D = t
		goto b
	}
	ae = 2
	aY = *(*int32)(unsafe.Add(a, uint32(c<<(uint(ae)%32)+i-4)))
	aZ = m.G0
	af = 16
	N = aZ - af
	m.G0 = N
	m.StepsLeft = b - 1
	ag = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ag
	a0 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	a1 = Fn10831(m, a0)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + af
	l = aY
	v = a1
	n = ae
	goto p
q:
	f = c
	g = 2
	goto d
r:
	O = 0
	a4 = m.G1
	if a4 == 2 {
		goto C
	}
	e = l
	ai = O
D:
	bb = m.G1
	if bb == 2 {
		goto E
	}
	P = O
F:
	bi = m.G1
	if bi == 0 {
		goto G
	}
	w = ai
	ak = O
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
	x = w
J:
	bk = m.G1
	al = 0
	if base.B2i32(bk == al)|base.B2i32(P == al) != 0 {
		goto K
	}
	Q = e
L:
	bn = m.G1
	if bn == 0 {
		goto M
	}
	o = Q
	am = x
N:
	bo = m.G1
	if bo == 0 {
		goto O
	}
	R = am
P:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(P == 1) != 0 {
		goto Q
	}
	ao = o
R:
	bt = m.G1
	if bt == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 1
	bD = m.G1
	if bD == at {
		F = c
		G = l
		H = v
		I = n
		J = k
		K = at
		goto a
	}
	y = S
	goto s
C:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ba = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e = a9
	ai = ba
	goto D
e:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ar
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	S = 0
	goto c
E:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	P = bh
	goto F
G:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	w = aj
	ak = aj & 32768
	goto H
I:
	if ak != 0 {
		o = e
		am = w
		goto N
	}
	x = int32(uint32(w)>>16) & 15
	goto J
K:
	m.StepsLeft = b - 1
	bl = Fn6003(m, e, x)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		ap = e
		aq = x
		ar = 0
		goto e
	}
	Q = bl
	goto L
M:
	S = Q
	goto c
O:
	bp = *(*int32)(unsafe.Add(a, uint32(o+28)))
	R = bp
	goto P
Q:
	m.StepsLeft = b - 1
	br = Fn6003(m, o, R)
	a = m.M
	b = m.StepsLeft
	an = 1
	bs = m.G1
	if bs == an {
		ap = o
		aq = R
		ar = an
		goto e
	}
	ao = br
	goto R
S:
	S = ao
	goto c
t:
	au = c - 1
	if au != 0 {
		f = au
		g = y
		goto d
	}
	p = 0
	B = l
	C = y
	D = n
	goto b
u:
	T = 1
	if 2 <= uint32(f) {
		goto T
	}
	U = n
	av = T
U:
	if av != f {
		p = f
		B = T
		C = g
		D = U
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	z = bH
	V = T
	A = U
	goto v
T:
	bG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	U = bG
	av = 2
	goto U
w:
	m.StepsLeft = b - 1
	bJ = Fn6554(m, k, z, A, g)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		F = z
		G = V
		H = g
		I = A
		J = k
		K = 2
		goto a
	}
	W = bJ
	goto x
y:
	m.StepsLeft = b
	return W
z:
	aw = 2
	bN = m.G1
	if bN == aw {
		goto V
	}
	E = p
	Y = 1
	Z = aw
W:
	bV = m.G1
	if bV == 2 {
		goto X
	}
	aa = 0
Y:
	b2 = m.G1
	ax = 0
	if base.B2i32(b2 == ax)|base.B2i32(aa == ax) != 0 {
		goto Z
	}
	ab = E
aa:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(aa == 1) != 0 {
		goto ab
	}
ac:
	b7 = m.G1
	if b7 == 0 {
		goto ad
	}
ae:
	ch = m.G1
	if ch == 1 {
		F = p
		G = B
		H = C
		I = D
		J = k
		K = 3
		goto a
	}
	goto A
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	bT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(X)+8))
	E = bS
	Y = bT
	Z = bU
	goto W
f:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aA
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = az
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Z
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	goto ae
X:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aa = b1
	goto Y
Z:
	m.StepsLeft = b - 1
	b3 = Fn10851(m, E, Y, Z)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		az = E
		aA = 0
		goto f
	}
	ab = b3
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5257(m, ab)
	a = m.M
	b = m.StepsLeft
	ay = 1
	b6 = m.G1
	if b6 == ay {
		az = ab
		aA = ay
		goto f
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6640(m *base.Module, l0 int32) int32 {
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
	if q == 27754928 {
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
	Fn5123(m, p, 27754928)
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
	aG = *(*int32)(unsafe.Add(a, _consts[58]))
	s = aG
	goto p
q:
	m.StepsLeft = b - 1
	Fn5083(m, s, 25377218, 0)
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
	Fn5124(m, h, 25219068)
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
func Fn6683(m *base.Module, l0 int32) int32 {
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
	if p == 27754928 {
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
	Fn5123(m, o, 27754928)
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
	at = Fn6644(m, q, r, s)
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
	Fn5124(m, k, 25219068)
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
func Fn6777(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, R, S, T, U, g, V, W, X, Y, Z, c, F, G, h int32
	var i, aa, ab, ac, ad, ae, af, ag, n, ah, ai, H, e, d, aj, ak int32
	var I, J, w, o, j, al, p, x, y, am, K, an, ao, L, ap, N int32
	var aq, O, q, r, s, ar, as, P, at, z, au, av, k, t, u, v int32
	var aw, ax, ay, A, B, C, D, E, az, aA, aB, aC, aD, aE, l, aF int32
	var aG, aH int32
	f = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	c = l0
	F = f
	G = f
	h = f
	i = f
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	n = f
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	e = F
	d = G
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	w = e
	o = h
	j = i
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	y = w
l:
	am = m.G1
	K = 0
	if base.B2i32(am == K)|base.B2i32(n == K) != 0 {
		goto m
	}
n:
	ao = m.G1
	if ao == 0 {
		goto o
	}
	L = y
p:
	ap = m.G1
	if ap == 0 {
		goto q
	}
	q = c
	r = L
	s = o
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	z = q
t:
	au = m.G1
	if au == 0 {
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
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = V
	F = Z
	G = W
	h = X
	i = Y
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
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
	m.StepsLeft = b
	return 0
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	n = ag
	goto f
g:
	ai = m.G0
	H = ai - 16
	m.G0 = H
	e = base.B2i32(c == 0)
	d = H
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&31 != 12 {
		k = c
		t = e
		u = h
		v = i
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
	if p == 27754928 {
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
	Fn5123(m, o, 27754928)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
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
	if j&1 == 0 {
		goto z
	}
	O = N
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = O
	r = d + 12
	s = d + 8
	goto r
z:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aq
	goto A
s:
	m.StepsLeft = b - 1
	as = Fn6644(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	P = 1
	at = m.G1
	if at == P {
		A = q
		B = r
		C = s
		D = j
		E = P
		goto b
	}
	z = as
	goto t
u:
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(av != 0) & z
v:
	m.StepsLeft = b - 1
	Fn5124(m, k, 25219068)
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
func Fn6789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aI = Fn5082(m, x, y, k, -1, V, s, j)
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
	Fn5653(m, i, e)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[35]))
	q = a8
	goto M
N:
	m.StepsLeft = b - 1
	ba = Fn7645(m, f, q)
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
	bd = *(*int32)(unsafe.Add(a, _consts[33]))
	r = bd
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5083(m, r, 25377771, 0)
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
	m.StepsLeft = b - 1
	ac = Fn11144(m)
	a = m.M
	b = m.StepsLeft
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
func Fn6943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = 25340739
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
	bd = Fn7156(m, l)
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
	bf = Fn5082(m, N, O, r, -1, aj, H, n)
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
	Fn5653(m, l, e)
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
	Fn5315(m, e)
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
func Fn6974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, c, f, d, g int32
	var j, al, am, an, ao, ap, aq, ar, k, as, H, at, au, I, l, J int32
	var n, av, aw, K, L, N, ax, ay, o, p, s, az, O, t, aA, aB int32
	var h, aC, P, u, Q, R, S, T, U, V, W, X, Y, aD, q, r int32
	var v, w, aE, x, aF, aG, y, z, Z, A, aH, aa, aI, B, C, D int32
	var E, F, aJ, aK, aL, aM, aN, aO, i, aP, aQ, aR int32
	G = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	c = l0
	f = l1
	d = l2
	g = l3
	j = G
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	k = G
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	o = d
	p = g
	s = j
h:
	az = m.G1
	O = 0
	if base.B2i32(az == O)|base.B2i32(k == O) != 0 {
		goto i
	}
	h = p
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	S = c
	T = o
	U = s
l:
	V = S
	W = T
	X = h
	Y = U
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	q = V
	r = W
	v = X
	w = Y
o:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	y = q
	z = r
	Z = v
	A = w
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
b:
	m.StepsLeft = b
	return
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ag
	f = ak
	d = ah
	g = ai
	j = aj
	goto d
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = F
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 20
	m.StepsLeft = b
	return
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	k = ar
	goto f
g:
	if g != 0 {
		V = c
		W = d
		X = g
		Y = j
		goto m
	}
	H = 4
	at = *(*int32)(unsafe.Add(a, uint32(c+H)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+84))))
	if au&31 == H {
		q = c
		r = d
		v = g
		w = j
		goto o
	}
	I = c
	l = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	n = *(*int32)(unsafe.Add(a, uint32(I+J)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n+84))))
	if av&31 == J {
		y = c
		z = d
		Z = n
		A = l
		goto s
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n+86))))
	if aw&32 != 0 {
		goto v
	}
	N = l
w:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+20)))
	o = ay
	p = ax >> 15
	s = N
	goto h
v:
	K = l + 1
	L = *(*int32)(unsafe.Add(a, uint32(n+104)))
	if L != 0 {
		I = L
		l = K
		goto u
	}
	N = K
	goto w
i:
	t = 0
	m.StepsLeft = b - 1
	aA = Fn6780(m, c, p, o, 14, t, t)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		B = c
		C = o
		D = p
		E = s
		F = t
		goto a
	}
	h = aA
	goto j
k:
	P = h + 8
	u = f + 12
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	R = Q + 4
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	S = R
	T = P
	U = u
	goto l
n:
	m.StepsLeft = b
	return
p:
	x = 1
	m.StepsLeft = b - 1
	Fn6792(m, q, f, r, x, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == x {
		B = q
		C = r
		D = v
		E = w
		F = x
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return
t:
	aa = 1
	m.StepsLeft = b - 1
	Fn6792(m, y, f, z, aa, A)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == aa {
		B = y
		C = z
		D = Z
		E = A
		F = 2
		goto a
	}
	goto b
	goto b
}
func Fn7032(m *base.Module, l0 int32, l1 int32) {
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
	aA = Fn9569(m, p, 27755383, 4)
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
	aH = Fn9569(m, s, 27755383, r)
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
	aN = Fn9569(m, z, A, 8)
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
func Fn7252(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aC, aD, aE, aF, aG, w, aH, aI, aJ, aK, k, e, W, J, aL int32
	var aM, aN, aO, aP, aQ, aR, f, aS, aT, K, d, aU, X, L, aV, aW int32
	var aX, aY, aZ, N, a0, a1, a2, c, Y, Z, a3, a4, a5, a6, a7, a8 int32
	var a9, l, ba, bb, aa, x, g, bc, bd, be, n, bf, ab, bg, ac, bh int32
	var bi, O, bj, o, bk, ad, bl, ae, bm, P, bn, y, bo, bp, bq, af int32
	var br, bs, ag, z, ah, bt, bu, bv, ai, bw, A, B, C, bx, by, bz int32
	var bA, bB, bC, Q, bD, bE, bF, aj, bG, p, bH, ak, bI, D, bJ, bK int32
	var R, S, al, am, an, bL, ao, ap, aq, ar, E, q, F, bM, bN, as int32
	var bO, T, bP, r, h, i, bQ, bR, bS, j, bT, at, G, bU, bV, au int32
	var av, aw, bW, ax, ay, az, bX, bY, U, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, V, b7, b8, b9, ca, cb, cc, cd, ce, aA, cf, cg, ch, ci, cj int32
	var ck, cl, aB, cm, cn, co, cp, cq, cr, cs, s, t, u, v, ct, cu int32
	var cv, cw, cx, cy, H, cz, cA, cB int32
	I = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	k = l0
	e = l1
	W = I
	J = I
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	f = I
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	d = W
k:
	aU = m.G1
	X = 0
	if base.B2i32(aU == X)|base.B2i32(f == X) != 0 {
		goto l
	}
	p = k
m:
	bH = m.G1
	if bH == 0 {
		goto n
	}
	D = J
o:
	bJ = m.G1
	if bJ == 0 {
		goto p
	}
	E = p
	q = e
	F = D
q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	T = E
s:
	bP = m.G1
	if bP == 0 {
		au = T
		av = q
		aw = F
		goto t
	}
	r = T
	h = q
	i = F
c:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	j = r
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	G = h
x:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
z:
	au = j
	av = G
	aw = i
t:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	ax = au
	ay = av
	az = aw
B:
	bX = m.G1
	if bX == 0 {
		goto C
	}
	U = ax
D:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	cs = m.G1
	if cs == 0 {
		goto G
	}
	m.StepsLeft = b
	return
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = aH
	e = aK
	W = aI
	J = aJ
	goto g
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = v
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = u
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	m.StepsLeft = b
	return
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
	aT = m.G0
	K = aT - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	d = K
	goto k
l:
	L = 0
	aV = m.G1
	if aV == 2 {
		goto H
	}
	c = k
	Y = L
	Z = L
I:
	a3 = m.G1
	if a3 == 2 {
		goto J
	}
	l = L
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	x = Y
	g = Z
M:
	bc = m.G1
	if bc == 0 {
		goto N
	}
	n = x
O:
	bf = m.G1
	if n != 0 {
		goto P
	}
	ab = 1
Q:
	if ab != 0 {
		goto R
	}
	o = n
S:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 1) != 0 {
		goto T
	}
	P = c
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
	y = P
W:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 2) != 0 {
		goto X
	}
	af = y
Y:
	br = m.G1
	if br == 0 {
		goto Z
	}
	ag = af
aa:
	z = ag
	ah = o
ab:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(l == 3) != 0 {
		goto ac
	}
	ai = z
ad:
	bw = m.G1
	if bw == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bG = m.G1
	if bG == 1 {
		s = k
		t = e
		u = J
		v = 0
		goto a
	}
	p = aj
	goto m
H:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	a1 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = a0
	Y = a2
	Z = a1
	goto I
b:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = C
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = A
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = g
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	aj = 0
	goto d
J:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	l = a9
	goto K
L:
	bb = m.G0
	aa = bb - 16
	m.G0 = aa
	x = base.B2i32(c == 0)
	g = aa
	goto M
N:
	if x != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 == 5 {
		z = c
		ah = x
		goto ab
	}
e:
	be = *(*int32)(unsafe.Add(a, _consts[41]))
	n = be
	goto O
P:
	ab = bf
	goto Q
R:
	bg = m.G1
	ac = 0
	if base.B2i32(bg == ac)|base.B2i32(l == ac) != 0 {
		goto af
	}
	O = n
ag:
	bj = m.G1
	if bj == 0 {
		goto ah
	}
ai:
	o = O
	goto S
af:
	m.StepsLeft = b - 1
	bh = Fn9997(m, 25246681, 7)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		A = c
		B = n
		C = 0
		goto b
	}
	O = bh
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[41])) = O
	goto ai
T:
	ad = 0
	m.StepsLeft = b - 1
	bl = Fn11066(m, c, o, ad, ad, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		A = c
		B = o
		C = ae
		goto b
	}
	P = bl
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	y = g + 12
	goto W
X:
	m.StepsLeft = b - 1
	bp = Fn9619(m, y)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		A = y
		B = o
		C = 2
		goto b
	}
	af = bp
	goto Y
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = bs
	goto aa
ac:
	m.StepsLeft = b - 1
	bu = Fn5444(m, z)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		A = z
		B = ah
		C = 3
		goto b
	}
	ai = bu
	goto ad
ae:
	m.G0 = g + 16
	aj = ai
	goto d
n:
	ak = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	bI = *(*int32)(unsafe.Add(a, _consts[30]))
	D = bI
	goto o
p:
	if D != 0 {
		r = p
		h = e
		i = D
		goto c
	}
	bK = m.G0
	R = 16
	S = bK - R
	m.G0 = S
	m.StepsLeft = b - 1
	al = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al+28)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	bL = *(*int32)(unsafe.Add(a, uint32(am+R)))
	ao = *(*int32)(unsafe.Add(a, uint32(bL+32)))
	m.G0 = S + R
	ap = base.B2i32(ao == an)
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ao == an {
		r = aq
		h = e
		i = ap
		goto c
	}
	if e != 0 {
		goto aj
	}
	ar = 0
ak:
	E = aq
	q = ar
	F = ap
	goto q
aj:
	ar = 6
	goto ak
r:
	m.StepsLeft = b - 1
	bN = Fn8462(m, E, q, 0)
	a = m.M
	b = m.StepsLeft
	as = 1
	bO = m.G1
	if bO == as {
		s = E
		t = q
		u = F
		v = as
		goto a
	}
	T = bN
	goto s
u:
	m.StepsLeft = b - 1
	bR = Fn5489(m, r)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		s = r
		t = h
		u = i
		v = 2
		goto a
	}
	j = bR
	goto v
w:
	if j == 0 {
		ax = j
		ay = h
		az = i
		goto B
	}
	if h != 0 {
		goto al
	}
	at = 0
am:
	G = at
	goto x
al:
	at = 6
	goto am
y:
	m.StepsLeft = b - 1
	Fn7253(m, j, G)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		s = j
		t = G
		u = i
		v = 3
		goto a
	}
	goto z
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return
C:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = bY
	goto D
E:
	b0 = m.G1
	if b0 == 2 {
		goto an
	}
	V = U
ao:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	aA = 0
aq:
	if base.B2i32(b7 == 0)|base.B2i32(aA == 0) != 0 {
		goto ar
	}
as:
	cg = m.G1
	if cg == 0 {
		goto at
	}
au:
	cr = m.G1
	if cr == 1 {
		s = U
		t = ay
		u = az
		v = 4
		goto a
	}
	goto F
an:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	V = b6
	goto ao
av:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aB
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = V
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aB
	goto au
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aA = ce
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5224(m, V, 25269649)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto av
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b6 = Fn9987(m, c)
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
	cc = Fn7672(m, g, 5, 25250815, 3377)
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
	cg = Fn9999(m, I)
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
	ck = *(*int32)(unsafe.Add(a, _consts[33]))
	an = ck
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5083(m, an, 25250758, t)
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
	cS = *(*int32)(unsafe.Add(a, _consts[41]))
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
	cV = Fn9997(m, 25246681, 7)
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
	*(*int32)(unsafe.Add(a, _consts[41])) = ar
	goto aK
av:
	a4 = 0
	m.StepsLeft = b - 1
	cZ = Fn11066(m, d, x, a4, a4, d)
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
	c3 = Fn9619(m, O)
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
	c8 = Fn5444(m, P)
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
	T = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bf = Fn7157(m, be)
	a = m.M
	b = m.StepsLeft
	if bf&-3 != 0 {
		e = bf
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn7156(m, be)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, _consts[59]))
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
	C = 25350903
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
	dQ = Fn4663(m)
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
	dV = Fn9407(m, Y, C, Z)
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
	Fn5206(m, bm, aC)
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
	er = Fn5479(m, aa, bo)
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
	eI = Fn5470(m, ac, ab)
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
	Fn10743(m, ae, h, aI)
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
func Fn7646(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, c, B, p int32
	var C, q, r, ao, ap, aq, ar, as, at, au, s, av, aw, D, ax, t int32
	var i, ay, E, u, az, F, v, aA, aB, aC, aD, aE, G, aF, aG, H int32
	var I, aH, aI, aJ, aK, aL, aM, aN, J, aO, aP, K, aQ, k, l, aR int32
	var aS, L, n, aT, N, aU, aV, O, w, aW, aX, aY, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, Q, a6, f, a7, a8, a9, ba, R, g, x, bb, S int32
	var bc, o, y, z, bd, be, T, bf, U, bg, bh, V, j, W, bi, X int32
	var A, bj, Y, Z, aa, ab, ac, bk, bl, bm, bn, bo, bp, h, bq, br int32
	var bs int32
	d = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	c = l0
	B = d
	p = d
	C = d
	q = d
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
	W = c + 16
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
	c = ai
	B = an
	p = aj
	C = ak
	q = al
	r = am
	goto h
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ac
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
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
	s = au
	goto j
k:
	aw = m.G0
	D = aw - 16
	m.G0 = D
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	t = base.B2i32(ax&1 == 0)
	i = D
	goto l
m:
	if t == 0 {
		goto D
	}
E:
	A = c + 16
	goto b
F:
	u = E
	goto n
D:
	E = *(*int32)(unsafe.Add(a, uint32(c+96)))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[23]))
	k = aQ
	l = K
	goto L
M:
	if k == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, _consts[24]))
	if aS == 0 {
		w = k
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	n = L
	goto N
S:
	w = 28494832
	goto d
O:
	m.StepsLeft = b - 1
	aU = Fn11198(m, n)
	a = m.M
	b = m.StepsLeft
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
		A = c + 16
		goto b
	}
f:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	R = 0
	g = R
	x = base.B2i32(ba&1 == R)
	goto r
s:
	if x != 0 {
		j = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+96)))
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
	m.StepsLeft = b - 1
	be = Fn9434(m, y, o, z)
	a = m.M
	b = m.StepsLeft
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
	X = c
	goto B
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return A
}
func Fn7796(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, az, aA, aB, aC, aD, x, aE, aF, aG, P, b, d, aH, aI, aJ int32
	var aK, aL, aM, aN, e, aO, f, aP, Q, R, y, aQ, S, aR, aS, T int32
	var aT, aU, q, aV, g, aW, U, aX, aY, aZ, a0, a1, V, a2, a3, r int32
	var W, a4, z, a5, a6, a7, a8, a9, ba, bb, bc, X, bd, be, A, bf int32
	var Y, bg, bh, B, bi, bj, bk, bl, bm, bn, Z, bo, bp, bq, aa, ab int32
	var br, h, bs, bt, bu, C, bv, ac, ad, ae, af, ag, D, bw, ah, bx int32
	var by, bz, bA, bB, ai, bC, bD, i, aj, bE, bF, bG, bH, bI, bJ, bK int32
	var ak, bL, bM, E, bN, al, bO, bP, am, bQ, bR, bS, bT, bU, bV, bW int32
	var an, bX, bY, bZ, ao, b0, s, b1, ap, b2, b3, aq, F, t, G, b4 int32
	var u, j, v, b5, ar, b6, b7, b8, b9, ca, H, cb, cc, cd, k, I int32
	var as, ce, cf, cg, ch, ci, cj, ck, J, cl, cm, w, at, cn, au, av int32
	var co, cp, cq, cr, K, cs, aw, ct, cu, ax, ay, cv, cw, cx, cy, cz int32
	var cA, L, cB, cC, cD, cE, cF, l, n, o, p, cG, cH, cI, cJ, cK int32
	var cL, N, cM, cN, cO int32
	O = 0
	az = m.G1
	if az == 2 {
		goto h
	}
	P = l0
	b = l1
	d = O
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	e = O
k:
	aO = m.G1
	if aO != 0 {
		goto l
	}
	f = base.B2i32(b == 0)
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	y = f
o:
	aQ = m.G1
	S = 0
	if base.B2i32(aQ == S)|base.B2i32(e == S) != 0 {
		goto p
	}
	T = y
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	q = T
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	g = q
u:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	h = d
w:
	bs = m.G1
	if bs == 0 {
		goto x
	}
	D = g
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	s = D
A:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	aq = b
C:
	F = s
	t = aq
	G = h
c:
	b4 = m.G1
	if b4 == 0 {
		goto D
	}
	u = F
	j = t
	v = G
b:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	cF = m.G1
	if cF == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	P = aE
	b = aG
	d = aF
	goto i
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = p
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = o
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	m.StepsLeft = c
	return 0
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	e = aN
	goto k
l:
	f = P
	goto m
n:
	if f != 0 {
		u = f
		j = b
		v = d
		goto b
	}
	if b&3 != 0 {
		u = f
		j = b
		v = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = base.B2i32(Q&31 != 5)
	if Q&31 != 5 {
		u = R
		j = b
		v = d
		goto b
	}
	y = R
	goto o
p:
	m.StepsLeft = c - 1
	aR = Fn5445(m, b)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		l = y
		n = b
		o = d
		p = 0
		goto a
	}
	T = aR
	goto q
r:
	aU = *(*int32)(unsafe.Add(a, uint32(b+12)))
	q = base.B2i32(aU <= 0)
	goto s
t:
	if q != 0 {
		F = q
		t = b
		G = d
		goto c
	}
	g = b + 16
	goto u
v:
	U = 0
	aX = m.G1
	if aX == 2 {
		goto H
	}
	r = b
	W = U
I:
	a4 = m.G1
	if a4 != 0 {
		goto J
	}
	z = 0
K:
	a5 = m.G1
	a6 = m.G1
	if a6 == 2 {
		goto L
	}
	X = U
M:
	if base.B2i32(a5 == 0)|base.B2i32(X == 0) != 0 {
		goto N
	}
	A = r
O:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = 1
	br = m.G1
	if br == ab {
		l = g
		n = b
		o = d
		p = ab
		goto a
	}
	h = aa
	goto w
Q:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = r
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = z
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	aa = 0
	goto d
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(V)))
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	r = a2
	W = a3
	goto I
J:
	z = W
	goto K
L:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	X = bc
	goto M
N:
	m.StepsLeft = c - 1
	bd = Fn4608(m, r)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto Q
	}
	A = bd
	goto O
P:
	if A < 0 {
		B = z
		goto e
	}
	Y = A & 16777215
	bg = *(*int32)(unsafe.Add(a, _consts[53]))
	if bg <= Y {
		B = 0
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Y<<4)+uint32(_consts[54])))
	B = bh
e:
	aa = B
	goto d
x:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bt&32 != 0 {
		goto R
	}
	C = g
S:
	bv = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ac = bv + C
	ad = base.B2i32(uint32(ac) <= uint32(C))
	if ad == 0 {
		goto T
	}
	ag = ad
U:
	D = ag
	goto y
R:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	C = bu
	goto S
T:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ac-1))))
	af = base.B2i32(ae == 47)
	if ae == 47 {
		F = af
		t = b
		G = h
		goto c
	}
	ag = af
	goto U
z:
	ah = 0
	bx = m.G1
	if bx == 2 {
		goto V
	}
	i = b
	aj = ah
W:
	bE = m.G1
	if bE == 2 {
		goto X
	}
	ak = ah
Y:
	bL = m.G1
	if bL == 0 {
		goto Z
	}
	E = aj
aa:
	bN = m.G1
	al = 0
	if base.B2i32(bN == al)|base.B2i32(ak == al) != 0 {
		goto ab
	}
	am = i
ac:
	bQ = m.G1
	if bQ == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b0 = m.G1
	if b0 == 1 {
		l = D
		n = b
		o = h
		p = 2
		goto a
	}
	s = ao
	goto A
V:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	bD = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	i = bC
	aj = bD
	goto W
ae:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(an))) = i
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = E
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	ao = 0
	goto f
X:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ak = bK
	goto Y
Z:
	m.StepsLeft = c - 1
	bM = Fn7626(m, i)
	a = m.M
	c = m.StepsLeft
	E = bM
	goto aa
ab:
	m.StepsLeft = c - 1
	bO = Fn9561(m, E, i)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ae
	}
	am = bO
	goto ac
ad:
	ao = am
	goto f
B:
	ap = 1
	m.StepsLeft = c - 1
	b2 = Fn9569(m, s, 25343769, ap)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == ap {
		l = s
		n = b
		o = h
		p = 3
		goto a
	}
	aq = b2
	goto C
D:
	m.StepsLeft = c
	return t
E:
	ar = 0
	b6 = m.G1
	if b6 == 2 {
		goto af
	}
	k = j
	I = 5
	as = ar
ag:
	ce = m.G1
	if ce == 2 {
		goto ah
	}
	J = ar
ai:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto aj
	}
	w = base.B2i32(k != 10)
ak:
	if w != 0 {
		goto al
	}
	at = 1
am:
	if at != 0 {
		goto an
	}
ao:
	cq = m.G1
	if cq == 0 {
		goto ap
	}
	K = w
aq:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(J == 1) != 0 {
		goto ar
	}
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
au:
	cE = m.G1
	if cE == 1 {
		l = u
		n = j
		o = v
		p = 4
		goto a
	}
	goto F
af:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	cc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(H)+8))
	k = cb
	I = cc
	as = cd
	goto ag
g:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ay
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ax
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	goto au
ah:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	J = ck
	goto ai
aj:
	w = as
	goto ak
al:
	at = cl
	goto am
an:
	cn = m.G1
	au = 0
	if base.B2i32(cn == au)|base.B2i32(J == au) != 0 {
		goto av
	}
aw:
	cp = m.G1
	if cp == 0 {
		goto ax
	}
	goto ao
av:
	av = 0
	m.StepsLeft = c - 1
	Fn5113(m, 25281064, av)
	a = m.M
	c = m.StepsLeft
	co = m.G1
	if co == 1 {
		ax = w
		ay = av
		goto g
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = c - 1
	cr = Fn5127(m, k)
	a = m.M
	c = m.StepsLeft
	K = cr
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn5126(m, k, K, I)
	a = m.M
	c = m.StepsLeft
	aw = 1
	ct = m.G1
	if ct == aw {
		ax = K
		ay = aw
		goto g
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7820(m *base.Module, l0 int32, l1 int32) {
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
	l = l1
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
	Fn7821(m, c, j, 25275664)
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
	an = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[60])))
	t = an
	k = e + 4
	goto y
z:
	m.StepsLeft = b - 1
	Fn7821(m, c, k, t)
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
func Fn7847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	X = Fn7981(m, f, h)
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
	Fn7821(m, f, l, 25233279)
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
	ag = Fn7413(m, n, 37, 36, 4)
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
func Fn7878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, D, E, F, G, H, g, I, J, K, L, f, l, e, v, N int32
	var O, P, Q, R, S, T, h, U, V, i, W, w, X, Y, b, Z int32
	var x, y, aa, z, ab, A, j, n, ac, o, ad, ae, d, af, ag, B int32
	var ah, ai, p, aj, q, r, s, t, ak, al, am, an, ao, ap, k, aq int32
	var ar, as int32
	var C, at, au, av, aw int64
	u = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	f = l0
	l = l1
	e = l2
	v = u
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	h = u
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	i = v
g:
	W = m.G1
	w = 0
	if base.B2i32(W == w)|base.B2i32(h == w) != 0 {
		goto h
	}
	b = i
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	j = f
	n = e
k:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	d = n
m:
	af = m.G1
	if af == 0 {
		goto n
	}
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
	p = j
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = I
	l = L
	e = J
	v = K
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = t
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
	m.StepsLeft = c
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	h = T
	goto e
f:
	V = *(*int32)(unsafe.Add(a, uint32(f+204)))
	i = V
	goto g
h:
	m.StepsLeft = c - 1
	X = Fn7413(m, i, 84, 44, 4)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		q = f
		r = e
		s = i
		t = 0
		goto a
	}
	b = X
	goto i
j:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = C
	*(*int64)(unsafe.Add(a, uint32(b+12))) = C
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 21504
	at = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = at
	au = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = au
	x = f + 208
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aa << 15
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	A = z | ab&32767
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	j = A
	n = z
	goto k
l:
	o = 1
	m.StepsLeft = c - 1
	ad = Fn5661(m, o, 16)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == o {
		q = j
		r = n
		s = b
		t = o
		goto a
	}
	d = ad
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	goto o
p:
	B = 1
	m.StepsLeft = c - 1
	ah = Fn5661(m, B, 4)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == B {
		q = j
		r = d
		s = b
		t = 2
		goto a
	}
	p = ah
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	av = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = av
	aw = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = aw
	*(*int32)(unsafe.Add(a, uint32(p))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	m.StepsLeft = c
	return b
}
func Fn7914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, B, C, D, E, F, d, G, H, I, J, K, L, N, g, n int32
	var h, f, i, j, o, O, P, Q, R, S, T, U, p, V, s, q int32
	var W, X, k, Y, Z, l, aa, ab, t, ac, b, ad, u, v, w, ae int32
	var af, x, y, z, ag, ah, ai, aj, ak, al, e, am, an, ao int32
	var A, ap, aq, ar, as, at, au int64
	r = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	g = l0
	n = l1
	h = l2
	f = l3
	i = l4
	j = l5
	o = r
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	p = r
e:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(p == s) != 0 {
		goto f
	}
	k = o
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	l = h
i:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(p == 1) != 0 {
		goto j
	}
	b = l
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 28
	F = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = G
	n = N
	h = H
	f = I
	i = J
	j = K
	o = L
	goto c
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = z
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 28
	m.StepsLeft = c
	return 0
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	p = U
	goto e
f:
	q = 0
	m.StepsLeft = c - 1
	W = Fn7817(m, g, q, h, q, f)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		x = h
		y = o
		z = q
		goto a
	}
	k = W
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(g+204)))
	l = Z
	goto i
j:
	m.StepsLeft = c - 1
	ab = Fn7413(m, l, 86, 64, 4)
	a = m.M
	c = m.StepsLeft
	t = 1
	ac = m.G1
	if ac == t {
		x = l
		y = k
		z = t
		goto a
	}
	b = ab
	goto k
l:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = A
	*(*int64)(unsafe.Add(a, uint32(b+12))) = A
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 22016
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = n
	u = 32
	*(*int32)(unsafe.Add(a, uint32(k+u))) = b
	v = g + 208
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae&32767 | af<<15
	ar = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+u))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = as
	at = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = at
	au = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = au
	m.StepsLeft = c
	return b
}
func Fn7994(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aH, aI, aJ, aK, aL, j, aM, aN, aO, aP, aQ, aR, d, V, W int32
	var X, Y, Z, aS, aT, aU, aV, aW, aX, aY, v, aZ, a0, aa, ab, ac int32
	var ad, ae, af, w, l, g, x, y, a1, z, ag, o, a2, A, B, p int32
	var C, D, a3, ah, h, a4, a5, a6, a7, a8, e, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, b, n, E, q, F, ai, aj, ak, G, bi, bj, bk int32
	var bl, bm, bn, bo, H, bp, bq, al, br, bs, bt, am, an, bu, bv, r int32
	var s, I, J, bw, ao, bx, by, ap, bz, aq, bA, bB, ar, bC, bD, bE int32
	var t, K, L, N, bF, bG, as, bH, at, bI, au, av, aw, ax, ay, bJ int32
	var bK, bL, bM, bN, bO, f, bP, bQ, bR, bS, bT, O, P, az, bU, bV int32
	var bW, Q, R, S, T, U, bX, aA, bY, u, bZ, aB, aC, aD, aE, aF int32
	var aG, b0, b1, b2, b3, b4, b5, k, b6, b7, b8 int32
	i = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	d = l0
	V = i
	W = i
	X = i
	Y = i
	Z = i
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	v = i
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	w = V
	l = W
	g = X
	x = Y
	y = Z
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	B = w
	p = l
	C = x
	D = y
l:
	a3 = m.G1
	ah = 0
	if base.B2i32(a3 == ah)|base.B2i32(v == ah) != 0 {
		goto m
	}
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
	Q = d
	R = B
	S = p
	T = C
	U = D
p:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	u = R
a:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d = aM
	V = aR
	W = aN
	X = aO
	Y = aP
	Z = aQ
	goto f
b:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aG
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aC
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	m.StepsLeft = c
	return 0
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	v = aY
	goto h
i:
	a0 = m.G0
	aa = 16
	ab = a0 - aa
	m.G0 = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d+128)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+aa)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	af = 0
	w = af
	l = ad
	g = ab
	x = ae
	y = base.B2i32(ad|ae == af)
	goto j
k:
	if y != 0 {
		u = w
		goto a
	}
	if l != 0 {
		goto t
	}
	z = 25217710
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d+148)))
	if l != 0 {
		goto v
	}
	o = x
w:
	if o != 0 {
		goto x
	}
	A = -1
y:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	B = z
	p = o
	C = A
	D = ag
	goto l
t:
	z = 25215267
	goto u
v:
	o = l
	goto w
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	A = a2 >> 15
	goto y
m:
	h = 0
	a4 = m.G1
	if a4 == 2 {
		goto z
	}
	b = d
	n = h
	E = 25264770
	q = g
	F = h
	ai = h
	aj = h
	ak = h
	G = h
A:
	bi = m.G1
	if bi == 2 {
		goto B
	}
	H = h
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
	r = n
	s = ai
	I = aj
	J = ak
E:
	bw = m.G1
	ao = 0
	if base.B2i32(bw == ao)|base.B2i32(H == ao) != 0 {
		goto F
	}
	ap = r
G:
	bz = m.G1
	if bz == 0 {
		goto H
	}
	t = b
	K = ap
	L = F
	N = G
I:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(H == 1) != 0 {
		goto J
	}
	at = t
K:
	bI = m.G1
	if bI == 0 {
		goto L
	}
c:
	bS = m.G1
	if bS == 1 {
		aB = d
		aC = B
		aD = p
		aE = C
		aF = D
		aG = 0
		goto b
	}
	goto n
z:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 36
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a9
	n = bh
	E = ba
	q = bb
	F = bc
	ai = bd
	aj = be
	ak = bf
	G = bg
	goto A
d:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ay
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ax
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 36
	goto c
B:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	H = bo
	goto C
D:
	bq = m.G0
	al = bq - 16
	m.G0 = al
	if n != 0 {
		goto M
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bt = *(*int32)(unsafe.Add(a, uint32(b+36)))
	am = bs - bt
	an = b + 144
N:
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+180)))
	r = bv
	s = al
	I = am
	J = bu
	goto E
M:
	br = *(*int32)(unsafe.Add(a, uint32(n+12)))
	am = br
	an = n + 8
	goto N
F:
	m.StepsLeft = c - 1
	bx = Fn6325(m, r)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		au = b
		av = r
		aw = F
		ax = G
		ay = 0
		goto d
	}
	ap = bx
	goto G
H:
	aq = b + 240
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bB = bA | 4096
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	ar = b + 260
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	bD = *(*int32)(unsafe.Add(a, uint32(b+152)))
	bE = *(*int32)(unsafe.Add(a, uint32(b+156)))
	t = bE
	K = ar
	L = bC
	N = bD
	goto I
J:
	m.StepsLeft = c - 1
	bG = Fn5082(m, L, N, J, I, t, E, q)
	a = m.M
	c = m.StepsLeft
	as = 1
	bH = m.G1
	if bH == as {
		au = t
		av = K
		aw = L
		ax = N
		ay = as
		goto d
	}
	at = bG
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(K))) = at
	m.G0 = s + 16
	goto c
o:
	O = 1
	P = p + 4
	if P == 0 {
		u = O
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+144)))
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if az != bU {
		u = O
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d+260)))
	bW = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Q = bW
	R = O
	S = P
	T = az
	U = bV
	goto p
q:
	m.StepsLeft = c - 1
	Fn7978(m, g, U, S, T, Q)
	a = m.M
	c = m.StepsLeft
	aA = 1
	bY = m.G1
	if bY == aA {
		aB = Q
		aC = R
		aD = S
		aE = T
		aF = U
		aG = aA
		goto b
	}
	goto r
s:
	m.G0 = g + 16
	m.StepsLeft = c
	return u
}
func Fn8246(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aY, aZ, a0, a1, a2, p, a3, a4, a5, a6, h, U, V, q, a7 int32
	var a8, a9, ba, bb, bc, bd, d, be, bf, r, s, e, bg, W, E, bh int32
	var bi, bj, bk, bl, X, bm, bn, t, Y, bo, bp, bq, br, bs, bt, bu int32
	var Z, bv, aa, c, ab, bw, bx, by, ac, bz, bA, F, bB, ad, bC, bD int32
	var bE, bF, bG, bH, bI, ae, bJ, bK, bL, af, bM, ag, bN, bO, ah, bP int32
	var ai, aj, u, f, ak, al, bQ, bR, am, bS, an, v, bT, ao, ap, bU int32
	var bV, G, bW, w, bX, bY, x, bZ, H, b0, b1, b2, b3, b4, aq, b5 int32
	var b6, g, ar, b7, b8, b9, ca, cb, cc, cd, I, ce, as, at, cf, au int32
	var i, av, cg, aw, ch, ci, cj, y, ck, ax, ay, cl, cm, J, cn, az int32
	var co, cp, aA, aB, cq, cr, cs, ct, cu, cv, aC, cw, cx, cy, aD, cz int32
	var aE, cA, aF, z, A, cB, aG, cC, aH, cD, cE, cF, cG, cH, aI, cI int32
	var cJ, j, aJ, cK, cL, cM, cN, cO, cP, cQ, aK, cR, cS, K, cT, aL int32
	var cU, cV, aM, cW, cX, cY, cZ, c0, c1, c2, aN, c3, c4, c5, aO, c6 int32
	var aP, L, c7, aQ, N, c8, O, c9, da, db, dc, dd, P, de, df, dg int32
	var B, aR, aS, dh, di, dj, dk, dl, dm, dn, Q, do, dp, aT, dq, C int32
	var R, dr, aU, ds, dt, S, du, dv, dw, aV, dx, dy, aW, aX, dz, dA int32
	var dB, dC, dD, dE, T, dF, dG, dH, dI, dJ, k, l, n, dK, dL, dM int32
	var dN, dO, dP, D, dQ, dR, dS int32
	o = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	h = l0
	U = o
	V = o
	q = o
k:
	a7 = m.G1
	if a7 == 2 {
		goto l
	}
	d = o
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	s = U
	e = V
o:
	bg = m.G1
	W = 0
	if base.B2i32(bg == W)|base.B2i32(d == W) != 0 {
		goto p
	}
	ag = s
q:
	bN = m.G1
	bO = m.G1
	if bO != 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 127
	aj = int32(uint32(bP)>>22) & ai
	u = aj
	f = ah
	ak = base.B2i32(aj != ai)
s:
	if ak != 0 {
		goto t
	}
	al = 1
u:
	if al != 0 {
		goto v
	}
	v = u
w:
	bT = m.G1
	if bT == 0 {
		goto x
	}
	w = v
y:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	x = w
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	aE = x
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	z = aE
	A = f
E:
	cB = m.G1
	if A != 0 {
		goto F
	}
	aG = 1
G:
	if aG != 0 {
		goto H
	}
	L = z
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	aQ = L
	N = A
K:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	dJ = m.G1
	if dJ == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = a3
	U = a6
	V = a4
	q = a5
	goto k
a:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = n
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 16
	m.StepsLeft = b
	return 0
l:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	d = bd
	goto m
n:
	bf = m.G0
	r = bf - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	s = r + 12
	e = r
	goto o
p:
	E = 0
	bh = m.G1
	if bh == 2 {
		goto O
	}
	t = s
	Y = E
P:
	bo = m.G1
	if bo == 2 {
		goto Q
	}
	Z = E
R:
	bv = m.G1
	if bv == 0 {
		goto S
	}
	c = Y
	ab = E
T:
	bw = m.G1
	if bw == 0 {
		goto U
	}
V:
	by = m.G1
	ac = 0
	if base.B2i32(by == ac)|base.B2i32(Z == ac) != 0 {
		goto W
	}
	F = c
X:
	bB = m.G1
	if bB == 0 {
		goto Y
	}
Z:
	ad = F
aa:
	bC = m.G1
	if bC == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bM = m.G1
	if bM == 1 {
		k = s
		l = q
		n = 0
		goto a
	}
	ag = af
	goto q
O:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	bn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	t = bm
	Y = bn
	goto P
ac:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	af = 0
	goto b
Q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	Z = bu
	goto R
S:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	c = aa
	ab = base.B2i32(aa == 0)
	goto T
U:
	if ab != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&31 == 5 {
		ad = c
		goto aa
	}
c:
	goto V
W:
	m.StepsLeft = b - 1
	bz = Fn7669(m, c, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ac
	}
	F = bz
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	goto Z
ab:
	af = ad
	goto b
r:
	u = ag
	f = q
	ak = q
	goto s
t:
	al = bN
	goto u
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 1) != 0 {
		goto ad
	}
	an = u
ae:
	v = an
	goto w
ad:
	m.StepsLeft = b - 1
	bR = Fn4608(m, f)
	a = m.M
	b = m.StepsLeft
	am = 1
	bS = m.G1
	if bS == am {
		k = u
		l = f
		n = am
		goto a
	}
	an = bR
	goto ae
x:
	ao = 0
	if v < ao {
		G = ao
		goto d
	}
	ap = v & 16777215
	bU = *(*int32)(unsafe.Add(a, _consts[53]))
	if bU <= ap {
		G = 0
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ap<<4)+uint32(_consts[54])))
	G = bV
d:
	bW = *(*int32)(unsafe.Add(a, uint32(G+12)))
	w = base.B2i32(2 <= bW)
	goto y
z:
	if w != 0 {
		aQ = w
		N = f
		goto K
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = bY
	goto A
B:
	H = 0
	b0 = m.G1
	if b0 == 2 {
		goto af
	}
	g = x
	ar = H
ag:
	b7 = m.G1
	if b7 == 2 {
		goto ah
	}
	I = H
ai:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
	i = ar
	av = H
ak:
	cg = m.G1
	if cg == 0 {
		goto al
	}
	y = g
am:
	ck = m.G1
	ax = 0
	if base.B2i32(ck == ax)|base.B2i32(I == ax) != 0 {
		goto an
	}
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	J = y
aq:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(I == 1) != 0 {
		goto ar
	}
e:
	cp = m.G1
	if cp == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cz = m.G1
	if cz == 1 {
		k = x
		l = f
		n = 2
		goto a
	}
	aE = aD
	goto C
af:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	g = b5
	ar = b6
	goto ag
g:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aB
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = i
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aD = 0
	goto f
ah:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	I = cd
	goto ai
aj:
	as = g + 16
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at&8192 != 0 {
		goto at
	}
	au = as
au:
	i = au
	av = base.B2i32(12582911 < uint32(at&532676608))
	goto ak
at:
	cf = *(*int32)(unsafe.Add(a, uint32(as)))
	au = cf
	goto au
al:
	if av != 0 {
		J = g
		goto aq
	}
	if i != 0 {
		goto av
	}
aw:
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	y = cj
	goto am
av:
	aw = 0
	ch = *(*int32)(unsafe.Add(a, uint32(g+12)))
	m.StepsLeft = b - 1
	ci = Fn12710(m, i, aw, ch)
	a = m.M
	b = m.StepsLeft
	if ci == aw {
		goto e
	}
	goto aw
an:
	ay = 0
	m.StepsLeft = b - 1
	Fn5083(m, y, 25258182, ay)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aA = y
		aB = ay
		goto g
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn9628(m, J)
	a = m.M
	b = m.StepsLeft
	az = 1
	co = m.G1
	if co == az {
		aA = J
		aB = az
		goto g
	}
	goto e
as:
	aD = i
	goto f
D:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = aF
	A = base.B2i32(aF != h)
	goto E
F:
	aG = cB
	goto G
H:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 3) != 0 {
		goto ax
	}
	aP = z
ay:
	L = aP
	goto I
ax:
	aH = 0
	cD = m.G1
	if cD == 2 {
		goto az
	}
	j = h
	aJ = aH
aA:
	cK = m.G1
	if cK == 2 {
		goto aB
	}
	aK = aH
aC:
	cR = m.G1
	if cR == 0 {
		goto aD
	}
	K = aJ
aE:
	cT = m.G1
	aL = 0
	if base.B2i32(cT == aL)|base.B2i32(aK == aL) != 0 {
		goto aF
	}
	aM = j
aG:
	cW = m.G1
	if cW == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c6 = m.G1
	if c6 == 1 {
		k = z
		l = A
		n = 3
		goto a
	}
	aP = aO
	goto ay
az:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(aI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	j = cI
	aJ = cJ
	goto aA
aI:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = j
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = K
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 8
	aO = 0
	goto h
aB:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aK = cQ
	goto aC
aD:
	m.StepsLeft = b - 1
	cS = Fn7626(m, j)
	a = m.M
	b = m.StepsLeft
	K = cS
	goto aE
aF:
	m.StepsLeft = b - 1
	cU = Fn9561(m, K, j)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aI
	}
	aM = cU
	goto aG
aH:
	aO = aM
	goto h
J:
	m.G0 = e + 16
	m.StepsLeft = b
	return L
L:
	O = 0
	c9 = m.G1
	if c9 == 2 {
		goto aJ
	}
	B = N
	aR = O
	aS = O
aK:
	dh = m.G1
	if dh == 2 {
		goto aL
	}
	Q = O
aM:
	do = m.G1
	if do == 0 {
		goto aN
	}
	C = aR
	R = aS
aO:
	dr = m.G1
	aU = 0
	if base.B2i32(dr == aU)|base.B2i32(Q == aU) != 0 {
		goto aP
	}
	S = B
aQ:
	du = m.G1
	if du == 0 {
		goto aR
	}
aS:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(Q == 1) != 0 {
		goto aT
	}
aU:
	dy = m.G1
	if dy == 0 {
		goto aV
	}
aW:
	dI = m.G1
	if dI == 1 {
		k = aQ
		l = N
		n = 4
		goto a
	}
	goto M
aJ:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(P)))
	df = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	B = de
	aR = dg
	aS = df
	goto aK
i:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aX
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aW
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	goto aW
aL:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	Q = dn
	goto aM
aN:
	dp = m.G0
	aT = dp - 16
	m.G0 = aT
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aT
	R = dq
	goto aO
aP:
	m.StepsLeft = b - 1
	ds = Fn9521(m, B)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aW = B
		aX = 0
		goto i
	}
	S = ds
	goto aQ
aR:
	dv = *(*int32)(unsafe.Add(a, uint32(S+4)))
	*(*int32)(unsafe.Add(a, uint32(C))) = dv
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5083(m, R, 25206075, C)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dx = m.G1
	if dx == aV {
		aW = S
		aX = aV
		goto i
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8424(m *base.Module, l0 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = T
	E = X
	F = U
	j = V
	k = W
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
	G = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = G
	g = G
	x = w
	goto h
i:
	I = 0
	m.StepsLeft = b - 1
	ai = Fn8378(m, g, i, I)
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
	al = Fn8425(m, c)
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
	Fn8362(m, q)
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
	Fn5847(m, c, 24)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	m.StepsLeft = b - 1
	av = Fn8410(m, l)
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
func Fn8474(m *base.Module, l0 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn12744(m, e)
	a = m.M
	b = m.StepsLeft
	n = F
	o = 1
	goto b
r:
	m.StepsLeft = b - 1
	Fn12744(m, D)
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
	Fn8547(m, i, s, p, q)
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
func Fn8535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5113(m, 25272933, H)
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
	o = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bm = Fn10081(m, g, X)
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
	Y = Fn9199(m, g)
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
	bs = Fn9202(m, w)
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
	ae = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn8565(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn8864(m *base.Module, l0 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, _consts[33]))
	q = aN
	goto m
n:
	P = 0
	m.StepsLeft = b - 1
	Fn5083(m, q, 25300618, P)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[22]))
	D = a7
	goto O
P:
	m.StepsLeft = b - 1
	a9 = Fn4011(m, D, r)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[22]))
	F = bJ
	goto ac
ad:
	m.StepsLeft = b - 1
	bL = Fn4011(m, F, u)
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4299
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	ci = *(*int32)(unsafe.Add(a, uint32(k+60)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ci
	J = d + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	ck = Fn9455(m, I, 4306, J)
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
	cB = *(*int32)(unsafe.Add(a, _consts[33]))
	K = cB
	goto F
G:
	m.StepsLeft = b - 1
	Fn5083(m, K, 25221751, 0)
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
func Fn8922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, l, n, o, A, B, d, p, q, C, D, e, r, s, h int32
	var i, E, t, j, F, u, k, v, w, G, x, H, f, y, I, z int32
	var J, g, K, L int32
	var N, O, P, Q, R, S, T int64
	b = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if c == 0 {
		goto b
	}
	if 2 < c {
		h = c
		i = b
		goto c
	}
	if 2 < b {
		h = c
		i = b
		goto c
	}
	l = 4
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+32))))
	o = base.I32_extend8_s(n)
	if o < 0 {
		d = l
		goto d
	}
	if o == 0 {
		goto h
	}
i:
	B = int32(*(*int16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[63]))))
	d = B
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2+32))))
	q = base.I32_extend8_s(p)
	if q < 0 {
		e = l
		goto e
	}
	if q == 0 {
		goto j
	}
k:
	D = int32(*(*int16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[63]))))
	e = D
e:
	if 1 < b {
		goto l
	}
	r = d
m:
	if 1 < c {
		goto n
	}
	s = e
o:
	h = s
	i = r
c:
	E = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	t = 0
	j = i << (uint(base.B2i32(E <= t)) % 32)
	if j <= t {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	u = 0
	k = h << (uint(base.B2i32(F <= u)) % 32)
	if k <= u {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == -1 {
		f = v
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = w - G
	if 99 < uint32(x) {
		f = k
		goto f
	}
	H = int32(*(*int16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[64]))))
	f = k * H
f:
	y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if y == -1 {
		g = v
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = y - I
	if 99 < uint32(z) {
		goto p
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[64]))))
	g = j * J
g:
	if f < g {
		goto b
	}
	if g < f {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(L) <= uint32(K) {
		goto a
	}
b:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = T
a:
	return
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 1 < A {
		d = 20
		goto d
	}
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 1 < C {
		e = 20
		goto e
	}
	goto k
l:
	r = d + 5
	goto m
n:
	s = e + 5
	goto o
p:
	g = j
	goto g
}
func Fn8951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9235(m *base.Module, l0 int32, l1 int32) int32 {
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
	if p == 27866556 {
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
	Fn5123(m, f, 27866556)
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
	al = Fn9483(m, q, d)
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
	Fn5653(m, c, d)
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
	Fn5124(m, c, 25185337)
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
func Fn9407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bm = Fn5802(m, O)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, _consts[7]))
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
	am = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = am
	z = am
	goto M
N:
	m.StepsLeft = b - 1
	bq = Fn5648(m, z, y, 5, o)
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
	aq = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aq
	A = aq
	goto S
T:
	m.StepsLeft = b - 1
	bv = Fn5648(m, A, y, 8197, 24)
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
	bz = Fn5850(m, B, f, B, B)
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
	b9 = Fn4640(m, t, ax)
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
	cf = Fn4640(m, C, X)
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
	Fn9413(m, d, D, J, K)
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
	cA = *(*int32)(unsafe.Add(a, _consts[65]))
	Z = cA
	goto B
C:
	m.StepsLeft = b - 1
	Fn5083(m, Z, 25206127, j)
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
func Fn9475(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, I, J, K, L, N, i, O, P, Q, b, d, q, R, S, T int32
	var U, V, W, X, j, Y, e, Z, r, s, f, t, aa, u, ab, ac int32
	var v, w, x, k, g, ad, y, ae, af, h, ag, l, z, ah, A, ai int32
	var B, C, aj, ak, n, al, D, am, an, E, F, G, H, ao, ap, aq int32
	var ar, as, at, o, au, av, aw int32
	p = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	b = l0
	d = l1
	q = p
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	j = p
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
	k = d
	g = e
j:
	ad = m.G1
	y = 0
	if base.B2i32(ad == y)|base.B2i32(j == y) != 0 {
		goto k
	}
	h = k
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	B = h
	C = g
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	n = b
p:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(j == 1) != 0 {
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
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = O
	d = Q
	q = P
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
	o = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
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
	j = X
	goto f
g:
	e = q
	goto h
i:
	if e != 0 {
		B = d
		C = e
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 27868112
	r = 32 - base.I32_clz(d)
	s = 2
	if uint32(s) < uint32(r) {
		goto t
	}
	f = s
u:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	t = f << 3
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[66]))))
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(aa)
	u = int32(8) << (uint(f) % 32)
	ab = base.B2i32(uint32(d) < 16)
	if uint32(d) < 16 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67])))
	v = ac << 2
	w = v
	x = int32(int64(u) + int64(v))
w:
	k = w
	g = x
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
	ae = Fn5822(m, g)
	a = m.M
	c = m.StepsLeft
	af = m.G1
	if af == 1 {
		E = b
		F = k
		G = g
		H = 0
		goto b
	}
	h = ae
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(l) < 5 {
		goto a
	}
	z = int32(int64(int32(8)<<(uint(l)%32)) + int64(h))
	if z == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[67])))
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
	ak = *(*int32)(unsafe.Add(a, _consts[48]))
	n = ak
	goto p
q:
	m.StepsLeft = c - 1
	Fn5083(m, n, 25252810, 0)
	a = m.M
	c = m.StepsLeft
	D = 1
	am = m.G1
	if am == D {
		E = n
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
func Fn9568(m *base.Module, l0 int32) {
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
	Fn5229(m, d)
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
	Fn9608(m, d)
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
	Fn9609(m, d)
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
	ba = Fn4608(m, c)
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
	bd = *(*int32)(unsafe.Add(a, _consts[53]))
	if bd <= Z {
		A = 0
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(Z<<4)+uint32(_consts[54])))
	A = be
f:
	aa = A + 12
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aa
	ac = bf
	goto z
B:
	m.StepsLeft = b - 1
	Fn9514(m, c, p, 0, C)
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
func Fn9577(m *base.Module, l0 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ae
	s = ad
	t = ae
	L = J
	goto o
f:
	switch c {
	case 0:
		n = 28510708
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
	aa = 28512220
L:
	n = aa
	goto b
J:
	n = 28510704
	goto b
I:
	n = 28510700
	goto b
K:
	aa = 28510636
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
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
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
	bz = Fn5646(m, x, u, v, ak, w, R)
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
	Fn5647(m, e)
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
	bU = Fn9529(m, d, c)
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
	b0 = Fn4608(m, c)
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
	Fn9568(m, f)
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
	cn = Fn4632(m, C)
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
	Fn4639(m, f, C)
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
	Fn5227(m, f)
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
func Fn10025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, af, ag, ah, ai, aj, k, ak, al, am, an, l, y, f, N, ao int32
	var ap, aq, ar, as, at, au, g, av, aw, h, d, ax, O, ay, az, aA int32
	var aB, aC, n, aD, aE, aF, aG, c, o, i, z, aH, aI, aJ, aK, aL int32
	var aM, aN, P, aO, aP, A, aQ, Q, B, aR, R, aS, aT, C, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, p, a2, a3, a4, S, a5, D, a6, q, a7 int32
	var E, a8, a9, j, ba, r, bb, F, G, bc, T, bd, be, bf, bg, bh int32
	var U, bi, bj, H, s, bk, bl, bm, bn, bo, bp, bq, V, br, bs, W int32
	var bt, X, bu, bv, bw, bx, by, bz, bA, bB, Y, bC, bD, bE, bF, bG int32
	var e, bH, bI, bJ, Z, bK, bL, bM, bN, bO, aa, bP, bQ, I, t, bR int32
	var bS, bT, bU, bV, bW, bX, ab, bY, bZ, ac, b0, ad, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, ae, b9, ca, cb, cc, cd, J, ce, u, v, w, cf int32
	var cg, ch, ci, cj, ck, x, cl, cm, cn int32
	var K int64
	L = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	l = l0
	y = l1
	f = l2
	N = L
g:
	ao = m.G1
	if ao == 2 {
		goto h
	}
	g = L
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	d = N
k:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(g == O) != 0 {
		goto l
	}
	D = l
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	q = D
o:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	j = f
q:
	ba = m.G1
	if ba != 0 {
		goto r
	}
	r = base.B2i32(j&1 == 0)
s:
	bb = m.G1
	if bb == 0 {
		goto t
	}
	G = j
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	e = G
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
A:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	cd = m.G1
	if cd == 0 {
		goto D
	}
	J = e
b:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	l = ak
	y = an
	f = al
	N = am
	goto g
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = w
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(x))) = u
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	m.StepsLeft = b
	return 0
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	g = au
	goto i
j:
	aw = m.G0
	h = aw - 32
	m.G0 = h
	K = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(h))) = K
	d = h
	goto k
l:
	ay = m.G1
	if ay == 2 {
		goto F
	}
	c = d
	o = l
	i = y
	z = f
G:
	aH = m.G1
	if aH == 2 {
		goto H
	}
	P = 0
I:
	aO = m.G1
	if aO == 0 {
		goto J
	}
	A = z
K:
	aQ = m.G1
	if aQ == 0 {
		goto L
	}
	B = o
M:
	aR = m.G1
	R = 0
	if base.B2i32(aR == R)|base.B2i32(P == R) != 0 {
		goto N
	}
O:
	aT = m.G1
	if aT == 0 {
		goto P
	}
	C = B
c:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a5 = m.G1
	if a5 == 1 {
		u = l
		v = f
		w = 0
		goto a
	}
	D = S
	goto m
F:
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
	c = aD
	o = aE
	i = aF
	z = aG
	goto G
R:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	S = 0
	goto d
H:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = aN
	goto I
J:
	m.StepsLeft = b - 1
	aP = Fn4604(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c))) = -1073733627
	A = aP
	goto K
L:
	if o != 0 {
		C = o
		goto c
	}
	Q = 25404709
	if i == 0 {
		C = Q
		goto c
	}
	B = Q
	goto M
N:
	m.StepsLeft = b - 1
	Fn5119(m, 25299445, 755, 25209531, 25342892)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto R
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = A<<22 | -1073733627
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
	*(*int32)(unsafe.Add(a, uint32(c+16))) = C
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aV
	S = c
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	q = d + 24 | 1
	goto o
p:
	E = 1
	m.StepsLeft = b - 1
	a8 = Fn9502(m, 28477080, q, E)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == E {
		u = q
		v = f
		w = E
		goto a
	}
	j = a8
	goto q
r:
	r = q
	goto s
t:
	if r != 0 {
		e = j
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(j&-2)))
	if F&255 == 14 {
		J = F
		goto b
	}
	G = F
	goto u
v:
	T = 0
	bd = m.G1
	if bd == 2 {
		goto S
	}
	H = 25237102
	s = T
T:
	bk = m.G1
	if bk == 2 {
		goto U
	}
	V = T
V:
	br = m.G1
	if br == 0 {
		goto W
	}
X:
	bt = m.G1
	X = 0
	if base.B2i32(bt == X)|base.B2i32(V == X) != 0 {
		goto Y
	}
Z:
	bv = m.G1
	if bv == 0 {
		goto aa
	}
ab:
	bF = m.G1
	if bF == 1 {
		u = r
		v = G
		w = 2
		goto a
	}
	goto w
S:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(U)))
	bj = *(*int32)(unsafe.Add(a, uint32(U)+4))
	H = bi
	s = bj
	goto T
ac:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = H
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = s
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	goto ab
U:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	V = bq
	goto V
W:
	bs = m.G0
	W = bs - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = s
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5111(m, H, s)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto ac
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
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
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if bI&31 == 20 {
		J = e
		goto b
	}
e:
	goto A
B:
	Z = 0
	bK = m.G1
	if bK == 2 {
		goto ad
	}
	I = 25237102
	t = Z
ae:
	bR = m.G1
	if bR == 2 {
		goto af
	}
	ab = Z
ag:
	bY = m.G1
	if bY == 0 {
		goto ah
	}
ai:
	b0 = m.G1
	ad = 0
	if base.B2i32(b0 == ad)|base.B2i32(ab == ad) != 0 {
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
		u = r
		v = e
		w = 3
		goto a
	}
	goto C
ad:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	I = bP
	t = bQ
	goto ae
an:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = I
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = t
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	goto am
af:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ab = bX
	goto ag
ah:
	bZ = m.G0
	ac = bZ - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = t
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5111(m, I, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto an
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = d + 32
	m.StepsLeft = b
	return J
}
func Fn10171(m *base.Module, l0 int32, l1 int32) int32 {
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
	if v == 27870784 {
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
	Fn5123(m, j, 27870784)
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
	Fn10168(m, p)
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
	Fn5124(m, l, 25209837)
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
func Fn10172(m *base.Module, l0 int32, l1 int32) int32 {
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
	if v == 27870784 {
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
	Fn5123(m, j, 27870784)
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
	Fn10173(m, p)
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
	Fn5124(m, l, 25209837)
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
func Fn10223(m *base.Module, l0 int32, l1 int32) {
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
	aF = Fn5286(m, 2, j)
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
	U = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ba = *(*int32)(unsafe.Add(a, _consts[68]))
	G = ba
	H = F
	goto L
X:
	ab = 2
	goto Y
M:
	m.StepsLeft = b - 1
	bc = Fn10712(m, o, G, H)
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
	br = Fn4031(m, s, e)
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
func Fn10252(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ax, ay, az, aA, aB, k, aC, aD, aE, aF, aG, o, S, T, e int32
	var f, aH, aI, aJ, aK, aL, aM, aN, p, aO, U, V, g, q, aP, W int32
	var r, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, d, h, l, X, aZ int32
	var a0, a1, a2, a3, a4, a5, C, a6, i, a7, a8, Y, Z, aa, t, u int32
	var a9, D, ab, ba, ac, bb, bc, bd, ad, be, ae, v, w, bf, bg, E int32
	var bh, af, bi, bj, ag, ah, ai, aj, bk, bl, bm, bn, bo, bp, x, bq int32
	var br, bs, ak, bt, c, bu, al, bv, am, an, F, y, z, bw, A, G int32
	var H, bx, ao, by, bz, ap, bA, aq, bB, ar, as, at, au, av, aw, I int32
	var bC, B, J, K, L, bD, bE, bF, N, O, P, Q, R, bG, bH, bI int32
	var bJ, bK, bL, n, bM, bN, bO int32
	var bP, bQ int64
	j = 0
	ax = m.G1
	if ax == 2 {
		goto f
	}
	o = l0
	S = j
	T = j
	e = j
	f = j
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	p = j
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	g = S
	q = T
k:
	aP = m.G1
	W = 0
	if base.B2i32(aP == W)|base.B2i32(p == W) != 0 {
		goto l
	}
	c = o
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	F = g
	y = e
	z = f
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	H = F
q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	ap = H
u:
	bA = m.G1
	if bA != 0 {
		goto v
	}
	aq = c + 20
	if y&1 != 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bB
x:
	bP = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as
	bQ = *(*int64)(unsafe.Add(a, uint32(as+32)))
	at = base.B2i32(bQ == bP)
y:
	au = ap
	av = y
	aw = z
	I = at
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	B = I
	J = au
	K = av
	L = aw
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(p == 2) != 0 {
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
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	o = aC
	S = aG
	T = aD
	e = aE
	f = aF
	goto g
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = R
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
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
	p = aN
	goto i
j:
	U = m.G0
	V = U - 16
	m.G0 = V
	g = U
	q = V
	goto k
l:
	r = 0
	aQ = m.G1
	if aQ == 2 {
		goto E
	}
	d = o
	h = 27870528
	l = r
	X = r
F:
	aZ = m.G1
	if aZ == 2 {
		goto G
	}
	C = r
H:
	a6 = m.G1
	if a6 != 0 {
		goto I
	}
	i = base.B2i32(d == 0)
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	aa = r
	t = l
	u = i
L:
	a9 = m.G1
	if a9 == 0 {
		goto M
	}
N:
	ba = m.G1
	ac = 0
	if base.B2i32(ba == ac)|base.B2i32(C == ac) != 0 {
		goto O
	}
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
R:
	bd = m.G1
	if bd == 0 {
		goto S
	}
	v = t
	w = u
b:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	E = h
U:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(C == 1) != 0 {
		goto V
	}
W:
	bj = m.G1
	if bj == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bt = m.G1
	if bt == 1 {
		N = o
		O = g
		P = e
		Q = f
		R = 0
		goto a
	}
	c = ak
	goto m
E:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 16
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d = aV
	h = aW
	l = aY
	X = aX
	goto F
e:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aj
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ah
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	ak = 0
	goto d
G:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	C = a5
	goto H
I:
	i = X
	goto J
K:
	if i != 0 {
		v = l
		w = i
		goto b
	}
	if d&3 != 0 {
		v = l
		w = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8&31 != 12 {
		v = l
		w = i
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Z = Y & -2
	aa = Z
	t = Y
	u = Z
	goto L
M:
	D = aa
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == D {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if ab != 0 {
		D = ab
		goto Y
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn5123(m, u, h)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		ag = h
		ah = t
		ai = u
		aj = 0
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ad = d + 20
	if t&1 != 0 {
		goto Z
	}
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = be
aa:
	ak = ae
	goto d
Z:
	ae = ad
	goto aa
T:
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	E = bg
	goto U
V:
	m.StepsLeft = b - 1
	Fn5124(m, d, E)
	a = m.M
	b = m.StepsLeft
	af = 1
	bi = m.G1
	if bi == af {
		ag = E
		ah = v
		ai = w
		aj = af
		goto e
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	al = 0
	if c == al {
		au = g
		av = e
		aw = f
		I = al
		goto z
	}
	if c&3 != 0 {
		B = c
		J = g
		K = e
		L = f
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&31 != 12 {
		B = c
		J = g
		K = e
		L = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = am & -2
	F = an
	y = am
	z = an
	goto o
p:
	A = F
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 27869888 {
		ap = A
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if G != 0 {
		A = G
		goto ab
	}
	H = G
	goto q
r:
	m.StepsLeft = b - 1
	Fn5123(m, z, 27869888)
	a = m.M
	b = m.StepsLeft
	ao = 1
	by = m.G1
	if by == ao {
		N = c
		O = H
		P = y
		Q = z
		R = ao
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	at = c
	goto y
w:
	ar = aq
	goto x
A:
	m.G0 = q + 16
	m.StepsLeft = b
	return I
B:
	m.StepsLeft = b - 1
	Fn5124(m, B, 25171224)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		N = B
		O = J
		P = K
		Q = L
		R = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10427(m *base.Module, l0 int32) int32 {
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
	if D == 27871152 {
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
	Fn5123(m, q, 27871152)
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
	Fn5124(m, d, 25267468)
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
	bm = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	bn = Fn7626(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	T = bm
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5083(m, T, 25386964, o)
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
	bF = Fn10373(m, c)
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
	bJ = Fn10391(m, G)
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
	bN = Fn10392(m, H)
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
	bS = *(*int32)(unsafe.Add(a, _consts[48]))
	K = bS
	goto C
D:
	m.StepsLeft = b - 1
	Fn5083(m, K, 25183991, 0)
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
func Fn10459(m *base.Module, l0 int32, l1 int32) int32 {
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
	an = Fn4308(m, b, d)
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
	as = Fn10885(m, b, 37, w, f)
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
	aL = *(*int32)(unsafe.Add(a, _consts[69]))
	x = aL
	goto H
I:
	P = 0
	m.StepsLeft = c - 1
	Fn5083(m, x, 25342413, P)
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
func Fn10734(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aO = *(*int32)(unsafe.Add(a, _consts[70]))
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
	v = 25210401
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
	b1 = Fn9416(m, v, w)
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
	b4 = Fn5087(m, i, y)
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
	Fn8414(m, af, ae)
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
	cl = *(*int32)(unsafe.Add(a, _consts[70]))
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
	cn = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(cn) <= uint32(j) {
		an = A
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[72]))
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
	if cs&1 == 0 {
		goto ad
	}
	aX = aW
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
	ct = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = ct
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
	cC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = cB
	aZ = cD
	a0 = cE
	a1 = cC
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
	cP = Fn10610(m, E, G, 4957)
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
	cU = Fn9564(m, H)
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
	L = 25367234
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
	ds = Fn9416(m, L, N)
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
	dv = Fn5087(m, n, P)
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
	Fn8414(m, at, as)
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
	dN = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(dN) <= uint32(p) {
		aD = R
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, _consts[72]))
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
	if dS&1 == 0 {
		goto aQ
	}
	bi = bh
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
	dT = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = dT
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
	U = 25210255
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
	ef = Fn9416(m, U, V)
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
	ei = Fn5087(m, q, X)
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
	Fn8414(m, aH, aG)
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
func Fn10851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aI, aJ, aK, aL, aM, s, aN, aO, aP, aQ, E, f, g, ac, aR int32
	var aS, aT, aU, aV, aW, aX, d, aY, aZ, h, t, i, a0, ad, u, a1 int32
	var a2, a3, a4, a5, j, a6, a7, a8, a9, ba, F, v, ae, G, af, bb int32
	var bc, bd, be, bf, bg, bh, H, bi, ag, I, J, K, bj, ah, bk, bl int32
	var e, bm, ai, bn, bo, aj, L, bp, ak, bq, br, al, am, an, bs, bt int32
	var bu, bv, bw, bx, k, by, bz, bA, ao, bB, c, bC, w, bD, l, bE int32
	var ap, bF, N, bG, bH, O, bI, P, bJ, bK, aq, bL, bM, bN, bO, bP int32
	var x, bQ, bR, bS, bT, Q, R, n, ar, bU, bV, bW, bX, bY, bZ, b0 int32
	var as, b1, b2, S, T, b3, at, b4, b5, au, b6, b7, b8, b9, ca, cb int32
	var cc, y, cd, ce, cf, av, cg, aw, z, ch, ax, ci, cj, ay, ck, cl int32
	var U, cm, az, cn, co, cp, cq, cr, V, cs, ct, cu, W, X, aA, cv int32
	var cw, cx, cy, cz, cA, cB, Y, cC, cD, o, cE, A, B, cF, aB, cG int32
	var cH, aC, cI, C, cJ, Z, cK, cL, aD, cM, aE, aF, cN, cO, cP, cQ int32
	var cR, cS, aa, cT, cU, cV, aG, cW, aH, cX, p, q, r, cY, cZ, c0 int32
	var c1, c2, c3, D, c4, c5, c6 int32
	ab = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	E = l0
	f = l1
	g = l2
	ac = ab
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	d = ab
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	t = E
	i = ac
m:
	a0 = m.G1
	ad = 0
	if base.B2i32(a0 == ad)|base.B2i32(d == ad) != 0 {
		goto n
	}
	c = t
o:
	bC = m.G1
	if bC != 0 {
		goto p
	}
	w = base.B2i32(f == g)
q:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	l = w
s:
	bE = m.G1
	if l != 0 {
		goto t
	}
	ap = 1
u:
	if ap != 0 {
		goto v
	}
	P = l
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	aw = P
A:
	z = aw
b:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
	ay = z
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	U = ay
E:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
	aH = c
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	E = aN
	f = aQ
	g = aO
	ac = aP
	goto i
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = r
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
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
	d = aX
	goto k
l:
	aZ = m.G0
	h = aZ - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	t = h + 16
	i = h
	goto m
n:
	u = 0
	a1 = m.G1
	if a1 == 2 {
		goto I
	}
	F = 25296470
	v = t
	ae = u
	G = u
	af = u
J:
	bb = m.G1
	if bb == 2 {
		goto K
	}
	H = u
L:
	bi = m.G1
	if bi == 0 {
		goto M
	}
	J = ae
	K = af
N:
	bj = m.G1
	ah = 0
	if base.B2i32(bj == ah)|base.B2i32(H == ah) != 0 {
		goto O
	}
	e = J
P:
	bm = m.G1
	if bm == 0 {
		goto Q
	}
	L = G
R:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(H == 1) != 0 {
		goto S
	}
T:
	br = m.G1
	if br == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		p = t
		q = f
		r = 0
		goto a
	}
	c = ao
	goto o
I:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = a6
	v = ba
	ae = a7
	G = a8
	af = a9
	goto J
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = an
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	ao = 0
	goto c
K:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	H = bh
	goto L
M:
	ag = m.G0
	I = ag - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	J = ag
	K = I
	goto N
O:
	m.StepsLeft = b - 1
	bk = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		al = J
		am = G
		an = 0
		goto d
	}
	e = bk
	goto P
Q:
	ai = e + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bn&32 != 0 {
		goto V
	}
	aj = ai
W:
	L = aj
	goto R
V:
	bo = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bo
	goto W
S:
	m.StepsLeft = b - 1
	Fn9413(m, e, L, F, v)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bq = m.G1
	if bq == ak {
		al = e
		am = L
		an = ak
		goto d
	}
	goto T
U:
	m.G0 = K + 16
	ao = e
	goto c
p:
	w = f
	goto q
r:
	if w != 0 {
		z = w
		goto b
	}
	l = base.B2i32(g != -1)
	goto s
t:
	ap = bE
	goto u
v:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 1) != 0 {
		goto X
	}
	O = l
Y:
	bI = m.G1
	if bI == 0 {
		z = O
		goto b
	}
	P = O
	goto w
X:
	N = 1
	m.StepsLeft = b - 1
	bG = Fn9569(m, c, 25349519, N)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == N {
		p = c
		q = l
		r = N
		goto a
	}
	O = bG
	goto Y
x:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	goto y
z:
	aq = 0
	bL = m.G1
	if bL == 2 {
		goto Z
	}
	Q = c
	R = 25295266
	n = i
	ar = aq
aa:
	bU = m.G1
	if bU == 2 {
		goto ab
	}
	as = aq
ac:
	b1 = m.G1
	if b1 == 0 {
		goto ad
	}
	T = ar
ae:
	b3 = m.G1
	at = 0
	if base.B2i32(b3 == at)|base.B2i32(as == at) != 0 {
		goto af
	}
	au = n
ag:
	b6 = m.G1
	if b6 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cg = m.G1
	if cg == 1 {
		p = c
		q = P
		r = 2
		goto a
	}
	aw = av
	goto A
Z:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = bQ
	R = bR
	n = bS
	ar = bT
	goto aa
ai:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	av = 0
	goto e
ab:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	as = b0
	goto ac
ad:
	b2 = m.G0
	S = b2 - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = n
	T = S
	goto ae
af:
	m.StepsLeft = b - 1
	b4 = Fn9408(m, Q, R, n)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ai
	}
	au = b4
	goto ag
ah:
	m.G0 = T + 16
	av = au
	goto e
B:
	ax = 1
	m.StepsLeft = b - 1
	ci = Fn9569(m, c, 25367613, ax)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == ax {
		p = c
		q = z
		r = 3
		goto a
	}
	ay = ci
	goto C
D:
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	U = cl
	goto E
F:
	az = 0
	cn = m.G1
	if cn == 2 {
		goto aj
	}
	W = U
	X = c
	aA = az
ak:
	cv = m.G1
	if cv == 2 {
		goto al
	}
	Y = az
am:
	cC = m.G1
	if cC == 0 {
		goto an
	}
	A = X
	B = aA
ao:
	cF = m.G1
	aB = 0
	if base.B2i32(cF == aB)|base.B2i32(Y == aB) != 0 {
		goto ap
	}
	aC = A
aq:
	cI = m.G1
	if cI != 0 {
		goto ar
	}
	C = B + 8
as:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(Y == 1) != 0 {
		goto at
	}
	aD = C
au:
	cM = m.G1
	if cM == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cW = m.G1
	if cW == 1 {
		p = c
		q = U
		r = 4
		goto a
	}
	aH = aG
	goto G
aj:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	ct = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = cs
	X = cu
	aA = ct
	goto ak
g:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aF
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = B
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	aG = 0
	goto f
al:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	Y = cB
	goto am
an:
	cD = m.G0
	o = cD - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = X
	m.StepsLeft = b - 1
	cE = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cE
	A = o + 8
	B = o
	goto ao
ap:
	m.StepsLeft = b - 1
	cG = Fn9619(m, A)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aE = A
		aF = 0
		goto g
	}
	aC = cG
	goto aq
ar:
	C = aC
	goto as
at:
	Z = 1
	m.StepsLeft = b - 1
	cK = Fn7660(m, Z, C, W)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == Z {
		aE = C
		aF = Z
		goto g
	}
	aD = cK
	goto au
av:
	m.G0 = B + 16
	aG = aD
	goto f
H:
	m.G0 = i + 32
	m.StepsLeft = b
	return aH
}
func Fn10904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
		h = 28510708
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
	x = 28512220
x:
	h = x
	goto a
v:
	h = 28510704
	goto a
u:
	h = 28510700
	goto a
w:
	x = 28510636
	goto x
j:
	z = 0
	A = 1
	m.StepsLeft = b - 1
	ae = Fn10899(m, n, g, z, A)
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
	aj = Fn10909(m, f, c, g, j, k, i, p)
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
	an = Fn10918(m, c, g, j, k, E)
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
func Fn10934(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bq, br, bs, bt, bu, j, bv, bw, bx, by, bz, R, k, c, aA int32
	var aB, bA, bB, bC, bD, bE, bF, bG, e, bH, bI, l, y, bJ, S, n int32
	var bK, T, aC, bL, bM, U, aD, bN, bO, V, aE, bP, bQ, aF, z, bR int32
	var W, X, A, f, Y, bS, aG, B, bT, bU, bV, bW, bX, o, bY, bZ int32
	var b0, b1, b2, Z, C, aH, aa, aI, b3, b4, b5, b6, b7, b8, b9, ab int32
	var ca, aJ, ac, ad, ae, cb, aK, cc, cd, g, ce, aL, cf, cg, aM, af int32
	var ch, aN, ci, cj, aO, aP, aQ, ck, cl, cm, cn, co, cp, p, cq, cr int32
	var cs, aR, ct, d, cu, ag, cv, cw, cx, cy, cz, D, cA, cB, cC, cD int32
	var h, E, aS, aT, cE, cF, cG, cH, cI, cJ, cK, ah, cL, aU, ai, F int32
	var cM, aV, aW, cN, cO, q, cP, aX, cQ, cR, aj, ak, cS, aY, cT, aZ int32
	var cU, a0, G, cV, a1, a2, a3, cW, cX, cY, cZ, c0, c1, H, c2, c3 int32
	var c4, a4, a5, c5, i, c6, I, c7, a6, a7, al, am, c8, a8, c9, da int32
	var db, dc, dd, J, de, df, dg, dh, an, ao, r, a9, di, dj, dk, dl int32
	var dm, dn, do, ba, dp, dq, ap, aq, dr, bb, ds, dt, bc, du, dv, dw int32
	var dx, dy, dz, dA, K, dB, dC, dD, bd, dE, be, bf, ar, dF, dG, L int32
	var dH, bg, dI, dJ, dK, dL, dM, as, dN, dO, dP, at, au, bh, dQ, dR int32
	var dS, dT, dU, dV, dW, av, dX, dY, s, dZ, N, O, d0, bi, d1, d2 int32
	var bj, d3, P, d4, aw, d5, d6, bk, d7, bl, bm, d8, d9, ea, eb, ec int32
	var ed, ax, ee, ef, eg, bn, eh, ay, ei, ej, ek, el, em, en, eo, ep int32
	var az, eq, er, es, et, eu, ev, ew, ex, bo, ey, ez, eA, eB, eC, eD int32
	var eE, bp, eF, eG, eH, eI, eJ, eK, eL, t, u, v, w, eM, eN, eO int32
	var eP, eQ, eR, x, eS, eT, eU int32
	Q = 0
	bq = m.G1
	if bq == 2 {
		goto l
	}
	R = l0
	k = l1
	c = l2
	aA = Q
	aB = Q
m:
	bA = m.G1
	if bA == 2 {
		goto n
	}
	e = Q
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	A = R
	f = aA
	Y = aB
q:
	bS = m.G1
	aG = 0
	if base.B2i32(bS == aG)|base.B2i32(e == aG) != 0 {
		goto r
	}
	d = A
s:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	i = c
u:
	c6 = m.G1
	if c6 != 0 {
		goto v
	}
	I = base.B2i32(i == 2)
w:
	c7 = m.G1
	if c7 == 0 {
		goto x
	}
	al = I
	am = i
y:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	be = al
A:
	bf = be
	ar = am
B:
	dF = m.G1
	if dF == 0 {
		goto C
	}
	L = bf
D:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	ay = d
F:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	eL = m.G1
	if eL == 0 {
		goto I
	}
	m.StepsLeft = b
	return
l:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 20
	bu = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = bv
	k = bz
	c = bw
	aA = bx
	aB = by
	goto m
a:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = w
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Y
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 20
	m.StepsLeft = b
	return
n:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	e = bG
	goto o
p:
	bI = m.G0
	l = bI - 32
	m.G0 = l
	y = 0
	bJ = m.G0
	S = bJ - 16
	if 174 < uint32(c) {
		goto J
	}
	n = c
K:
	if n == 0 {
		W = y
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(bK) <= uint32(n) {
		W = y
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	aC = T + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(T+16))))
	if bL&1 == 0 {
		goto L
	}
	U = aC
M:
	aD = int32(uint32(n) >> 9)
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(bN) <= uint32(aD) {
		z = y
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = *(*int32)(unsafe.Add(a, uint32(bO+aD<<2)))
	if V == 0 {
		z = y
		goto d
	}
	aE = V + 20
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if bP&1 == 0 {
		goto N
	}
	aF = aE
O:
	z = aF + n&511<<3 + 8
d:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = S + 12
	if z == 0 {
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z+4)))
	W = bR
c:
	X = W
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = X
	A = l + 16
	f = l
	Y = X
	goto q
J:
	n = int32(uint32(c) >> 4)
	goto K
L:
	bM = *(*int32)(unsafe.Add(a, uint32(aC)))
	U = bM
	goto M
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bQ
	goto O
P:
	X = 0
	goto Q
r:
	B = 0
	bT = m.G1
	if bT == 2 {
		goto R
	}
	Z = 25204140
	C = A
	aH = B
	aa = B
	aI = B
S:
	b3 = m.G1
	if b3 == 2 {
		goto T
	}
	ab = B
U:
	ca = m.G1
	if ca == 0 {
		goto V
	}
	ad = aH
	ae = aI
W:
	cb = m.G1
	aK = 0
	if base.B2i32(cb == aK)|base.B2i32(ab == aK) != 0 {
		goto X
	}
	g = ad
Y:
	ce = m.G1
	if ce == 0 {
		goto Z
	}
	af = aa
aa:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ab == 1) != 0 {
		goto ab
	}
ac:
	cj = m.G1
	if cj == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ct = m.G1
	if ct == 1 {
		t = A
		u = k
		v = c
		w = 0
		goto a
	}
	d = aR
	goto s
R:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Z = bY
	C = b2
	aH = bZ
	aa = b0
	aI = b1
	goto S
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aQ
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ae
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	aR = 0
	goto e
T:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ab = b9
	goto U
V:
	aJ = m.G0
	ac = aJ - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = C
	ad = aJ
	ae = ac
	goto W
X:
	m.StepsLeft = b - 1
	cc = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aO = ad
		aP = aa
		aQ = 0
		goto f
	}
	g = cc
	goto Y
Z:
	aL = g + 16
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cf&32 != 0 {
		goto ae
	}
	aM = aL
af:
	af = aM
	goto aa
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cg
	goto af
ab:
	m.StepsLeft = b - 1
	Fn9413(m, g, af, Z, C)
	a = m.M
	b = m.StepsLeft
	aN = 1
	ci = m.G1
	if ci == aN {
		aO = g
		aP = af
		aQ = aN
		goto f
	}
	goto ac
ad:
	m.G0 = ae + 16
	aR = g
	goto e
t:
	ag = 0
	cv = m.G1
	if cv == 2 {
		goto ag
	}
	h = k
	E = c
	aS = ag
	aT = ag
ah:
	cE = m.G1
	if cE == 2 {
		goto ai
	}
	ah = ag
aj:
	cL = m.G1
	if cL == 0 {
		goto ak
	}
	ai = aS
	F = aT
al:
	cM = m.G1
	aV = 0
	if base.B2i32(cM == aV)|base.B2i32(ah == aV) != 0 {
		goto am
	}
	q = ai
an:
	cP = m.G1
	if cP == 0 {
		goto ao
	}
	aj = h
	ak = q
ap:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(ah == 1) != 0 {
		goto aq
	}
	a0 = ak
ar:
	G = a0
b:
	cV = m.G1
	if cV == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = 1
	c5 = m.G1
	if c5 == a5 {
		t = d
		u = k
		v = c
		w = a5
		goto a
	}
	i = a4
	goto u
ag:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = cA
	E = cD
	aS = cB
	aT = cC
	goto ah
h:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = a3
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	a4 = 0
	goto g
ai:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ah = cK
	goto aj
ak:
	aU = *(*int32)(unsafe.Add(a, _consts[73]))
	ai = aU
	F = base.B2i32(aU != h)
	goto al
am:
	aW = 0
	m.StepsLeft = b - 1
	cN = Fn10768(m, h, E, F, aW)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		a1 = h
		a2 = ai
		a3 = aW
		goto h
	}
	q = cN
	goto an
ao:
	if F != 0 {
		G = q
		goto b
	}
	if q != 2 {
		G = q
		goto b
	}
	aX = 2
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cQ&31 != 3 {
		G = aX
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, _consts[73]))
	aj = cR
	ak = aX
	goto ap
aq:
	aY = 0
	m.StepsLeft = b - 1
	cT = Fn10768(m, aj, E, aY, aY)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cU = m.G1
	if cU == aZ {
		a1 = aj
		a2 = ak
		a3 = aZ
		goto h
	}
	a0 = cT
	goto ar
as:
	a4 = G
	goto g
v:
	I = k
	goto w
x:
	if I != 0 {
		bf = I
		ar = i
		goto B
	}
	m.StepsLeft = b - 1
	a6 = Fn4041(m, i, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn4041(m, i, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	al = a6
	am = a7
	goto y
z:
	a8 = 0
	c9 = m.G1
	if c9 == 2 {
		goto at
	}
	an = d
	ao = 25264721
	r = f
	a9 = a8
au:
	di = m.G1
	if di == 2 {
		goto av
	}
	ba = a8
aw:
	dp = m.G1
	if dp == 0 {
		goto ax
	}
	aq = a9
ay:
	dr = m.G1
	bb = 0
	if base.B2i32(dr == bb)|base.B2i32(ba == bb) != 0 {
		goto az
	}
	bc = r
aA:
	du = m.G1
	if du == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dE = m.G1
	if dE == 1 {
		t = d
		u = al
		v = am
		w = 2
		goto a
	}
	be = bd
	goto A
at:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(J)))
	df = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	an = de
	ao = df
	r = dg
	a9 = dh
	goto au
aC:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aq
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	bd = 0
	goto i
av:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ba = do
	goto aw
ax:
	dq = m.G0
	ap = dq - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = r
	aq = ap
	goto ay
az:
	m.StepsLeft = b - 1
	ds = Fn9408(m, an, ao, r)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aC
	}
	bc = ds
	goto aA
aB:
	m.G0 = aq + 16
	bd = bc
	goto i
C:
	dG = *(*int32)(unsafe.Add(a, _consts[33]))
	L = dG
	goto D
E:
	bg = 0
	dI = m.G1
	if dI == 2 {
		goto aD
	}
	at = L
	au = d
	bh = bg
aE:
	dQ = m.G1
	if dQ == 2 {
		goto aF
	}
	av = bg
aG:
	dX = m.G1
	if dX == 0 {
		goto aH
	}
	N = au
	O = bh
aI:
	d0 = m.G1
	bi = 0
	if base.B2i32(d0 == bi)|base.B2i32(av == bi) != 0 {
		goto aJ
	}
	bj = N
aK:
	d3 = m.G1
	if d3 != 0 {
		goto aL
	}
	P = O + 8
aM:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(av == 1) != 0 {
		goto aN
	}
	bk = P
aO:
	d7 = m.G1
	if d7 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eh = m.G1
	if eh == 1 {
		t = d
		u = L
		v = ar
		w = 3
		goto a
	}
	ay = bn
	goto F
aD:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	dO = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = dN
	au = dP
	bh = dO
	goto aE
k:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bm
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = at
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = O
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	bn = 0
	goto j
aF:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	av = dW
	goto aG
aH:
	dY = m.G0
	s = dY - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = au
	m.StepsLeft = b - 1
	dZ = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dZ
	N = s + 8
	O = s
	goto aI
aJ:
	m.StepsLeft = b - 1
	d1 = Fn9619(m, N)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		bl = N
		bm = 0
		goto k
	}
	bj = d1
	goto aK
aL:
	P = bj
	goto aM
aN:
	aw = 1
	m.StepsLeft = b - 1
	d5 = Fn7660(m, aw, P, at)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == aw {
		bl = P
		bm = aw
		goto k
	}
	bk = d5
	goto aO
aP:
	m.G0 = O + 16
	bn = bk
	goto j
G:
	ej = m.G1
	if ej == 2 {
		goto aQ
	}
	az = ay
aR:
	eq = m.G1
	er = m.G1
	if er == 2 {
		goto aS
	}
	bo = 0
aT:
	if base.B2i32(eq == 0)|base.B2i32(bo == 0) != 0 {
		goto aU
	}
aV:
	ez = m.G1
	if ez == 0 {
		goto aW
	}
aX:
	eK = m.G1
	if eK == 1 {
		t = ay
		u = L
		v = ar
		w = 4
		goto a
	}
	goto H
aQ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	az = ep
	goto aR
aY:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + bp
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = az
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + bp
	goto aX
aS:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bo = ex
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5281(m, az, 6, 10)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		goto aY
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, l, n, o int32
	var F, G, H, an, ao, ap, aq, ar, as, at, p, au, av, I, q, r int32
	var aw, J, K, L, N, s, e, t, u, O, ax, P, ay, v, Q, h int32
	var w, x, g, y, az, R, S, T, aA, aB, aC, aD, aE, z, aF, aG int32
	var aH, i, A, B, aI, aJ, aK, aL, aM, aN, aO, C, aP, U, aQ, aR int32
	var D, aS, V, aT, aU, W, X, aV, aW, aX, aY, aZ, a0, E, a1, a2 int32
	var a3, a4, a5, j, a6, k, a7, Y, a8, Z, a9, aa, ab, ba, bb, bc int32
	var bd, be, bf, f, bg, bh, bi int32
	c = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	l = l0
	n = l1
	o = l2
	F = c
	G = c
	H = c
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	p = c
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	N = c
	s = F
	e = G
	t = c
	u = H
	O = c
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	y = e
k:
	az = m.G1
	R = 0
	if base.B2i32(az == R)|base.B2i32(p == R) != 0 {
		goto l
	}
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	j = y
o:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	Z = j
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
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
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = ah
	n = ai
	o = aj
	F = am
	G = ak
	H = al
	goto e
b:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ab
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 24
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
	p = at
	goto g
h:
	av = m.G0
	I = 16
	q = av - I
	m.G0 = q
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	aw = *(*int32)(unsafe.Add(a, uint32(r+8)))
	J = *(*int32)(unsafe.Add(a, uint32(aw+I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = K & 2147418113
	N = base.B2i32(L == 858980353)
	s = r
	e = J
	t = L
	u = q
	O = K
	goto i
j:
	if N != 0 {
		g = e
		goto a
	}
	if t == 1145307137 {
		g = e
		goto a
	}
	if O&2 == 0 {
		goto s
	}
	h = e
	w = t
t:
	if w == 858980353 {
		g = h
		goto a
	}
	if w == 1145307137 {
		g = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h-4)))
	if x != 0 {
		j = x
		goto o
	}
	g = x
a:
	y = g
	goto k
s:
	P = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P-4)))
	v = ay & -4
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if Q&2 == 0 {
		P = v
		goto u
	}
	h = v
	w = Q & 2147418113
	goto t
l:
	S = 2
	T = 0
	aA = m.G1
	if aA == S {
		goto v
	}
	i = 25235486
	A = S
	B = T
w:
	aI = m.G1
	if aI == 2 {
		goto x
	}
	C = T
y:
	aP = m.G1
	U = 0
	if base.B2i32(aP == U)|base.B2i32(C == U) != 0 {
		goto z
	}
	D = i
A:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(C == 1) != 0 {
		goto B
	}
C:
	aU = m.G1
	if aU == 0 {
		goto D
	}
E:
	a4 = m.G1
	if a4 == 1 {
		aa = y
		ab = 0
		goto b
	}
	goto m
v:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	i = aF
	A = aG
	B = aH
	goto w
c:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = X
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	goto E
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	C = aO
	goto y
z:
	m.StepsLeft = b - 1
	aQ = Fn11183(m, i, A, B)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		W = i
		X = 0
		goto c
	}
	D = aQ
	goto A
B:
	m.StepsLeft = b - 1
	Fn5257(m, D)
	a = m.M
	b = m.StepsLeft
	V = 1
	aT = m.G1
	if aT == V {
		W = D
		X = V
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
	a7 = Fn11083(m, s, j, l, n, o, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a8 = m.G1
	if a8 == Y {
		aa = j
		ab = Y
		goto b
	}
	Z = a7
	goto q
r:
	m.G0 = u + 16
	m.StepsLeft = b
	return Z
}
func Fn11096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, G, H, I, J, K, d, L, N, O, P, Q, R, S, T, U int32
	var l, g, n, o, f, p, q, r, z, V, W, X, Y, Z, aa, ab int32
	var h, ac, ad, A, c, ae, af, i, ag, B, C, ah, ai, j, aj, ak int32
	var al, D, am, k, an, E, s, t, ao, ap, aq, F, ar, u, v, w int32
	var x, as, at, au, av, aw, ax, e, ay, az, aA int32
	y = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	l = l0
	g = l1
	n = l2
	o = l3
	f = l4
	p = l5
	q = l6
	r = l7
	z = y
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	h = y
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	c = z
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	i = l
i:
	ag = m.G1
	B = 0
	if base.B2i32(ag == B)|base.B2i32(h == B) != 0 {
		goto j
	}
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	j = i
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
o:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	k = f
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	s = j
	t = g
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	F = k
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 36
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = L
	g = U
	n = N
	o = O
	f = P
	p = Q
	q = R
	r = S
	z = T
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = x
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 36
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
	h = ab
	goto e
f:
	ad = m.G0
	A = ad - 32
	m.G0 = A
	c = A
	goto g
h:
	if f != 0 {
		j = l
		goto m
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	i = af
	goto i
j:
	C = 0
	m.StepsLeft = b - 1
	Fn5083(m, i, 25230392, C)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		u = i
		v = g
		w = f
		x = C
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	goto o
p:
	m.StepsLeft = b - 1
	al = Fn8097(m, f, r, p, q)
	a = m.M
	b = m.StepsLeft
	D = 1
	am = m.G1
	if am == D {
		u = j
		v = g
		w = f
		x = D
		goto a
	}
	k = al
	goto q
r:
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	s = c + 8
	t = E
	goto s
t:
	m.StepsLeft = b - 1
	ap = Fn11092(m, 5056, s, k, t)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		u = s
		v = t
		w = k
		x = 2
		goto a
	}
	F = ap
	goto u
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return F
}
func Fn11393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, h, F, b, k, l, n, o, p, q, r, ap, aq, ar, as, at int32
	var au, av, s, aw, ax, i, ay, az, t, u, G, H, I, aA, J, K int32
	var aB, j, v, aC, L, N, aD, aE, g, w, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, x, y, z, A, B, C, D, E, aO, aP, O, aQ, P int32
	var aR, Q, R, S, T, U, V, W, X, Y, Z, aS, aT, aU, aV, aW int32
	var aX, e, aY, aZ, a0 int32
	f = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	h = l0
	F = l1
	b = l2
	k = l3
	l = f
	n = f
	o = f
	p = f
	q = f
	r = f
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	s = f
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	i = F
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	j = h
	v = i
j:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(s == L) != 0 {
		goto k
	}
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	g = j
	w = v
a:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	x = w
	y = b
	z = l
	A = n
	B = o
	C = p
	D = q
	E = r
o:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	P = g
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 40
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+36))
	h = af
	F = ag
	b = ah
	k = ai
	l = ao
	n = aj
	o = ak
	p = al
	q = am
	r = an
	goto d
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = Z
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 40
	m.StepsLeft = c
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	s = av
	goto f
g:
	ax = *(*int32)(unsafe.Add(a, _consts[30]))
	i = ax
	goto h
i:
	if i != 0 {
		g = h
		w = i
		goto a
	}
	az = m.G0
	t = 16
	u = az - t
	m.G0 = u
	m.StepsLeft = c - 1
	G = Fn11144(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G+28)))
	I = *(*int32)(unsafe.Add(a, uint32(H+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(H+t)))
	J = *(*int32)(unsafe.Add(a, uint32(aA+32)))
	m.G0 = u + t
	K = base.B2i32(J == I)
	if J == I {
		g = h
		w = K
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[74]))
	j = aB
	v = K
	goto j
k:
	N = 0
	m.StepsLeft = c - 1
	Fn5083(m, j, 25209908, N)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		Q = j
		R = v
		S = b
		T = l
		U = n
		V = o
		W = p
		X = q
		Y = r
		Z = N
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aN = *(*int32)(unsafe.Add(a, uint32(b+28)))
	x = aG
	y = aN
	z = aM
	A = aH
	B = aI
	C = aJ
	D = aK
	E = aL
	goto o
p:
	m.StepsLeft = c - 1
	aP = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, x, A, B, C, D, E, z, y)
	a = m.M
	c = m.StepsLeft
	O = 1
	aQ = m.G1
	if aQ == O {
		Q = g
		R = x
		S = y
		T = z
		U = A
		V = B
		W = C
		X = D
		Y = E
		Z = O
		goto b
	}
	P = aP
	goto q
r:
	m.StepsLeft = c
	return P
}
func Fn11413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, H, I, J, K, L, b, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, g, u, c, h, v, w, x, y, z, A, B, C int32
	var D, aa, ab, ac, ad, ae, af, ag, E, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, i, j, k, l, n, o, p, q, r, s, t int32
	var at, F, au, av, G, aw, ax, ay, az, aA, aB, aC, d, aD, aE, aF int32
	e = 0
	H = m.G1
	if H == 2 {
		goto a
	}
	g = l0
	u = l1
	c = l2
	h = l3
	v = e
	w = e
	x = e
	y = e
	z = e
	A = e
	B = e
	C = e
	D = e
b:
	aa = m.G1
	if aa == 2 {
		goto c
	}
	E = e
d:
	ah = m.G1
	if ah == 0 {
		goto e
	}
	i = u
	j = c
	k = v
	l = w
	n = x
	o = y
	p = z
	q = A
	r = B
	s = C
	t = D
f:
	at = m.G1
	F = 0
	if base.B2i32(at == F)|base.B2i32(E == F) != 0 {
		goto g
	}
	G = g
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 52
	L = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = N
	u = O
	c = P
	h = Q
	v = Z
	w = R
	x = S
	y = T
	z = U
	A = V
	B = W
	C = X
	D = Y
	goto b
j:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = k
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 52
	m.StepsLeft = f
	return 0
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	E = ag
	goto d
e:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	al = *(*int32)(unsafe.Add(a, uint32(c+12)))
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+36)))
	as = *(*int32)(unsafe.Add(a, uint32(c+40)))
	i = ai
	j = as
	k = ar
	l = aj
	n = ak
	o = al
	p = am
	q = an
	r = ao
	s = ap
	t = aq
	goto f
g:
	m.StepsLeft = f - 1
	au = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, t, k, j)
	a = m.M
	f = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto j
	}
	G = au
	goto h
i:
	m.StepsLeft = f
	return G
}
func Fn11517(m *base.Module, l0 int32) int32 {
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
	bW = Fn4242(m, u)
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
	cD = Fn7171(m, k, z)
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
	cH = Fn7169(m, k, 0)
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
	dj = *(*int32)(unsafe.Add(a, _consts[10]))
	C = dj
	D = a4 ^ p - a4
	goto aI
aJ:
	aa = 1
	m.StepsLeft = b - 1
	dl = Fn4221(m, C, aa, aa)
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
func Fn11573(m *base.Module, l0 int32, l1 int32) int32 {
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
	if t == 27876980 {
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
	Fn5123(m, n, 27876980)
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
	aq = Fn9434(m, p, s, o)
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
	Fn5124(m, j, 25223592)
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
func Fn11585(m *base.Module, l0 int32, l1 int32) int32 {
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
	if t == 27877052 {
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
	Fn5123(m, n, 27877052)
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
	aq = Fn9434(m, p, s, o)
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
	Fn5124(m, j, 25223501)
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
func Fn11743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 48, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 14
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	m.StepsLeft = f
	return b
}
func Fn11753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 48, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 24
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	m.StepsLeft = f
	return b
}
func Fn11754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 48, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 25
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	m.StepsLeft = f
	return b
}
func Fn11757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 28
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 34
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 61
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 48, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 67
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	m.StepsLeft = f
	return b
}
func Fn11800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 76
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 78
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 94
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 96
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn11821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 44, 4)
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
func Fn11864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 48, 4)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 143
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	m.StepsLeft = f
	return b
}
func Fn11869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 48, 4)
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
func Fn11871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ac = Fn11616(m, g, 48, 4)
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
func Fn12053(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, al, am, an, ao, ap, k, aq, ar, as, at, au, d, g, K, L int32
	var w, av, aw, ax, ay, az, aA, aB, o, aC, aD, N, aE, c, p, aF int32
	var O, aG, P, Q, aH, aI, aJ, aK, aL, aM, aN, R, aO, aP, aQ, aR int32
	var aS, aT, aU, S, aV, aW, h, x, aX, T, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, U, a6, a7, a8, a9, ba, bb, bc, bd, V, be, W, X, y int32
	var Y, bf, bg, q, r, s, bh, bi, Z, bj, t, bk, bl, aa, z, bm int32
	var bn, bo, bp, bq, i, br, bs, bt, bu, bv, bw, u, A, B, C, D int32
	var ab, bx, by, bz, bA, bB, bC, bD, ac, bE, ad, e, ae, bF, bG, E int32
	var af, ag, v, bH, ah, bI, bJ, ai, f, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, j, bS, bT, bU, aj, bV, ak, bW, F, G, H, I, J, bX, bY int32
	var bZ, b0, b1, b2, l, b3, b4, b5 int32
	var b6, b7 int64
	_ = aY
	n = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	d = l0
	g = l1
	K = n
	L = n
	w = n
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	o = n
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	c = K
	p = L
i:
	aF = m.G1
	if p != 0 {
		goto j
	}
	O = 1
k:
	if O != 0 {
		goto l
	}
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	q = g
	r = p
	s = w
o:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	t = d
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
s:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
	ak = t
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = aq
	g = au
	K = ar
	L = as
	w = at
	goto e
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = J
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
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
	o = aB
	goto g
h:
	aD = m.G0
	N = aD - 32
	m.G0 = N
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	c = N
	p = base.B2i32(aE == 60)
	goto i
j:
	O = aF
	goto k
l:
	aG = m.G1
	P = 0
	if base.B2i32(aG == P)|base.B2i32(o == P) != 0 {
		goto w
	}
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	goto m
w:
	Q = 0
	aH = m.G1
	if aH == 2 {
		goto z
	}
	R = Q
A:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	S = Q
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	x = R
E:
	aX = m.G1
	T = 0
	if base.B2i32(aX == T)|base.B2i32(S == T) != 0 {
		goto F
	}
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
I:
	bb = m.G1
	if bb == 1 {
		F = d
		G = g
		H = p
		I = w
		J = 0
		goto a
	}
	goto x
z:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	R = aN
	goto A
J:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + U
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = x
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + U
	goto I
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	S = aU
	goto C
D:
	aW = m.G0
	h = aW - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 4229
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25259164
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25299373
	*(*int32)(unsafe.Add(a, uint32(h))) = 25304177
	x = h
	goto E
F:
	m.StepsLeft = b - 1
	aY = Fn12680(m, 28479440, 25402732, x)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto J
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = d + 28
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	W = 1
	X = be + W
	*(*int32)(unsafe.Add(a, uint32(V))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 59
	y = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Y = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y - y
	bf = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y - bf
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y - W
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	q = bg
	r = c + 12
	s = X
	goto o
p:
	m.StepsLeft = b - 1
	bi = Fn12052(m, d, r)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bj = m.G1
	if bj == Z {
		F = d
		G = q
		H = r
		I = s
		J = Z
		goto a
	}
	t = bi
	goto q
r:
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = b6
	goto s
t:
	aa = 2
	z = 0
	bm = m.G1
	if bm == aa {
		goto K
	}
	u = q
	A = s
	B = aa
	C = c
	D = t
	ab = z
L:
	bx = m.G1
	if bx == 2 {
		goto M
	}
	ac = z
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	e = ab
	ae = z
P:
	bF = m.G1
	if bF == 0 {
		goto Q
	}
R:
	bH = m.G1
	ah = 0
	if base.B2i32(bH == ah)|base.B2i32(ac == ah) != 0 {
		goto S
	}
	ai = e
T:
	f = ai
U:
	bK = m.G1
	if bK == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bV = m.G1
	if bV == 1 {
		F = t
		G = q
		H = r
		I = s
		J = 2
		goto a
	}
	ak = aj
	goto u
K:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = br
	A = bw
	B = bs
	C = bt
	D = bu
	ab = bv
	goto L
W:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = e
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	aj = 0
	goto b
M:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ac = bD
	goto N
O:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	e = ad
	ae = base.B2i32(ad == 0)
	goto P
Q:
	if ae != 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	E = *(*int32)(unsafe.Add(a, uint32(e+8)))
	af = bG - E
	ag = e + E
	v = (-12 - ag) & 3
	if uint32(af) < uint32(v) {
		goto c
	}
	if !(uint32(af-v) < 20) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = v + E + 20
		f = v + (ag + 12)
		goto U
	}
c:
	goto R
S:
	m.StepsLeft = b - 1
	bI = Fn11616(m, u, 20, 4)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto W
	}
	ai = bI
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(B)
	bL = 69
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bL)
	b7 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b7
	aj = f
	goto b
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return ak
}
func Fn12156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ai, aj, ak, al, am, e, an, ao, ap, aq, ar, as, at, au, d int32
	var h, k, I, w, J, K, x, av, aw, ax, ay, az, aA, aB, y, aC int32
	var aD, i, L, c, l, n, aE, N, aF, aG, aH, aI, z, o, O, p int32
	var j, P, A, Q, aJ, R, S, q, T, r, aK, aL, aM, s, B, t int32
	var u, aN, v, C, U, D, E, F, G, V, W, H, aO, X, aP, aQ int32
	var aR, aS, Y, Z, aa, ab, ac, ad, ae, af, aT, aU, aV, aW, aX, aY int32
	var f, aZ, a0, a1 int32
	var a2, ag, ah, a3 int64
	_ = aN
	g = 0
	ai = m.G1
	if ai == 2 {
		goto b
	}
	d = l0
	h = l1
	k = l2
	I = g
	w = g
	J = g
	K = g
	x = g
c:
	av = m.G1
	if av == 2 {
		goto d
	}
	y = g
e:
	aC = m.G1
	if aC == 0 {
		goto f
	}
	c = I
	l = J
	n = K
g:
	aE = m.G1
	N = 0
	if base.B2i32(aE == N)|base.B2i32(y == N) != 0 {
		goto h
	}
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	D = d
	E = h
	F = k
	G = w
	V = l
	W = n
	H = x
k:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(y == 1) != 0 {
		goto l
	}
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
b:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 32
	am = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+20))
	at = *(*int32)(unsafe.Add(a, uint32(e)+24))
	au = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d = an
	h = ao
	k = ap
	I = aq
	w = au
	J = ar
	K = as
	x = at
	goto c
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = af
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ab
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 32
	m.StepsLeft = b
	return
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	y = aB
	goto e
f:
	aD = m.G0
	i = aD - 32
	m.G0 = i
	L = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	c = i
	l = i + 16
	n = L
	goto g
h:
	m.StepsLeft = b - 1
	Fn12287(m, l, d, h)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		Y = d
		Z = h
		aa = k
		ab = w
		ac = l
		ad = n
		ae = x
		af = 0
		goto a
	}
	goto i
j:
	aH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(h+8)))
	z = *(*int32)(unsafe.Add(a, uint32(c+24)))
	o = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if o != 0 {
		goto p
	}
	q = n
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	if q != 0 {
		goto r
	}
	T = o
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	r = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(d+452)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+380)))
	aM = *(*int32)(unsafe.Add(a, uint32(d+388)))
	s = 0
	B = aL - 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(B-s)>>1) + s
	u = *(*int32)(unsafe.Add(a, uint32(aM+t<<2)))
	if u == r {
		U = t
		goto u
	}
	aN = base.B2i32(uint32(u) < uint32(r))
	if uint32(u) < uint32(r) {
		goto v
	}
	v = s
w:
	if uint32(u) < uint32(r) {
		goto x
	}
	C = t - 1
y:
	if uint32(v) <= uint32(C) {
		s = v
		B = C
		goto t
	}
	U = v - 1
u:
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = a3
	D = d + 264
	E = aK + U
	F = d + 4
	G = aI
	V = o
	W = q
	H = aH
	goto k
p:
	O = 0
	p = z
	j = o
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < 8 {
		goto A
	}
	P = 8
	a2 = *(*int64)(unsafe.Add(a, uint32(p)))
	ag = a2 ^ base.I64_extend_i32_u(O)*72340172838076673
	ah = -9187201950435737472
	if (72340172838076672-ag|ag)&ah == ah {
		p = p + P
		j = j - P
		goto z
	}
B:
	A = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = A + p
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aJ == O {
		S = Q
		goto D
	}
	R = A + 1
	if j != R {
		A = R
		goto C
	}
E:
	S = 0
D:
	q = S
	goto q
A:
	if j == 0 {
		goto E
	}
	goto B
r:
	T = q - z
	goto s
v:
	v = t + 1
	goto w
x:
	C = B
	goto y
l:
	m.StepsLeft = b - 1
	Fn11690(m, F, D, G, H, 313, c, E)
	a = m.M
	b = m.StepsLeft
	X = 1
	aP = m.G1
	if aP == X {
		Y = D
		Z = E
		aa = F
		ab = G
		ac = V
		ad = W
		ae = H
		af = X
		goto a
	}
	goto m
n:
	aR = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aS = *(*int32)(unsafe.Add(a, uint32(c+20)))
	m.StepsLeft = b - 1
	Fn5847(m, aR, aS)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	goto o
}
func Fn12193(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.StepsLeft
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	a := m.M
	var e, ak, al, am, an, ao, b, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, l, h, J, K, L, N, O, P, Q, R, az, aA, aB, aC, aD int32
	var aE, aF, S, aG, aH, T, i, U, V, aI, W, aJ, X, aK, aL, aM int32
	var Y, Z, r, n, s, t, u, v, w, x, y, z, aN, aa, A, aO int32
	var aP, aQ, aR, aS, f, aT, aU, aV, aW, aX, aY, aZ, a0, a1, o, B int32
	var C, D, E, F, G, H, ab, a2, a3, a4, a5, a6, a7, a8, ac, a9 int32
	var ad, j, ae, ba, bb, I, af, ag, p, bc, ah, bd, be, ai, c, bf int32
	var bg, bh, bi, bj, bk, bl, bm, g, bn, bo, bp, aj, bq, q, br, bs int32
	var bt, bu, bv, bw, bx, by, d, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI int64
	e = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	l = l0
	h = l1
	J = e
	K = e
	L = e
	N = e
	O = e
	P = e
	Q = e
	R = e
d:
	az = m.G1
	if az == 2 {
		goto e
	}
	S = e
f:
	aG = m.G1
	if aG == 0 {
		goto g
	}
	r = l
	n = h
	s = J
	t = K
	u = L
	v = N
	w = O
	x = P
	y = Q
	z = R
h:
	aN = m.G1
	aa = 0
	if base.B2i32(aN == aa)|base.B2i32(S == aa) != 0 {
		goto i
	}
	q = n
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 40
	ao = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = ap
	h = aq
	J = ay
	K = ar
	L = as
	N = at
	O = au
	P = av
	Q = aw
	R = ax
	goto d
l:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 40
	m.StepsLeft = k
	return 0
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	S = aF
	goto f
g:
	aH = m.G0
	T = 32
	i = aH - T
	m.G0 = i
	U = 28
	V = l + U
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aI + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	aJ = *(*int32)(unsafe.Add(a, uint32(h+U)))
	X = 16
	aK = *(*int32)(unsafe.Add(a, uint32(h+X)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = 8
	Z = h + Y
	bC = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(h+20)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(h+T)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bE
	r = aM
	n = i + 24
	s = i + Y
	t = i
	u = Z
	v = W
	w = aJ
	x = aK
	y = aL
	z = i + X
	goto h
i:
	A = 0
	aO = m.G1
	if aO == 2 {
		goto m
	}
	o = r
	B = v
	C = y
	D = n
	E = x
	F = z
	G = w
	H = s
	ab = A
n:
	a2 = m.G1
	if a2 == 2 {
		goto o
	}
	ac = A
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	j = ab
	ae = A
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
t:
	bc = m.G1
	ah = 0
	if base.B2i32(bc == ah)|base.B2i32(ac == ah) != 0 {
		goto u
	}
	ai = j
v:
	c = ai
w:
	bf = m.G1
	if bf == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bq = m.G1
	if bq == 1 {
		goto l
	}
	q = aj
	goto j
m:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = aT
	B = a1
	C = aU
	D = aV
	E = aW
	F = aX
	G = aY
	H = aZ
	ab = a0
	goto n
y:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = j
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 36
	aj = 0
	goto a
o:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ac = a8
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	j = ad
	ae = base.B2i32(ad == 0)
	goto r
s:
	if ae != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	I = *(*int32)(unsafe.Add(a, uint32(j+8)))
	af = bb - I
	ag = j + I
	p = (-12 - ag) & 3
	if uint32(af) < uint32(p) {
		goto b
	}
	if !(uint32(af-p) < 40) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = p + I + 40
		c = p + (ag + 12)
		goto w
	}
b:
	goto t
u:
	m.StepsLeft = k - 1
	bd = Fn11616(m, o, 40, 4)
	a = m.M
	k = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto y
	}
	ai = bd
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(C)
	bg = 22
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bg)
	bF = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bH
	aj = c
	goto a
k:
	bs = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if bs == 0 {
		goto z
	}
A:
	m.G0 = t + 32
	m.StepsLeft = k
	return q
z:
	bI = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(q+20))) = bI
	goto A
}
func Fn12227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, _consts[75]))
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
	ao = Fn9997(m, 25191108, 4)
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
	*(*int32)(unsafe.Add(a, _consts[75])) = r
	goto x
n:
	*(*int32)(unsafe.Add(a, uint32(i))) = n<<1 - 11
	goto o
p:
	s = 1
	m.StepsLeft = b - 1
	at = Fn10885(m, g, j, s, i)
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
	aO = Fn7672(m, c, 5, 25250815, 3377)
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
func Fn12617(m *base.Module, l0 float64) float64 {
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
	p = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[76])))
	q = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[77])))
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
func Fn12690(m *base.Module, l0 int32) {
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
	am = *(*int32)(unsafe.Add(a, _consts[39]))
	an = *(*int32)(unsafe.Add(a, _consts[78]))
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
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[79]))))
	bq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	br = Fn12609(m, bp+28450256, bq)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, _consts[80]))
	bt = *(*int32)(unsafe.Add(a, _consts[81]))
	o = base.B2i32(c == 0)
	d = br
	G = bs
	H = bt
	goto o
F:
	ao = 28749892
	*(*int32)(unsafe.Add(a, _consts[78])) = ao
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
	bC = Fn12686(m, c, j, aD, 28479440)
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
	e = 28479440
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
	bY = Fn12681(m, e, Q)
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
	f = 28479440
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
	cv = Fn12681(m, f, X)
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
	cP = Fn12686(m, d, E, a1, 28479440)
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
	g = 28479440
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
	db = Fn12681(m, g, ag)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto av
	}
	goto au
D:
	*(*int32)(unsafe.Add(a, _consts[81])) = H
	*(*int32)(unsafe.Add(a, _consts[80])) = G
	goto E
}
