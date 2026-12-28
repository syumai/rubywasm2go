package p131

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p121"
	"math"
	"unsafe"
)

func Fn88(m *base.Module, l0 int32) int32 {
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
	be = Fn6087(m, e, 5, 16860535, 3377)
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
	bw = Fn3561(m, t)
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
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	F = base.B2i32(bz == j)
	goto v
w:
	if F != 0 {
		aB = j
		goto K
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bU = Fn6050(m, n)
	a = m.M
	b = m.StepsLeft
	G = bU
	goto ar
as:
	m.StepsLeft = b - 1
	bW = Fn7550(m, G, n)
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
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	v = ca
	goto aj
ak:
	m.StepsLeft = b - 1
	cc = Fn3590(m, u, v)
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
	cg = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	ch = *(*int32)(unsafe.Add(a, _consts[3]))
	x = ch
	goto D
E:
	aq = 1
	m.StepsLeft = b - 1
	cj = Fn8618(m, w, x, aq, c)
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
	cF = Fn6087(m, f, 5, 16860535, 3377)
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
func Fn259(m *base.Module, l0 int32) int32 {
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
	o = n
	p = n
	e = float64(0)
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
	A = f
	B = h
	C = J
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
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a0 = *(*float64)(unsafe.Add(a, uint32(i)+16))
	c = af
	K = ag
	L = ah
	o = ai
	p = aj
	e = a0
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
		A = o
		B = p
		C = e
		goto b
	}
	if c&3 != 0 {
		r = c
		z = k
		A = o
		B = p
		C = e
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&31 != 12 {
		r = c
		z = k
		A = o
		B = p
		C = e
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
	if y == 17199780 {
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
	Fn4012(m, f, 17199780)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		s = c
		t = F
		u = f
		v = h
		x = e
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
	aC = Fn356(m, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	aD = m.G1
	if aD == V {
		s = d
		t = G
		u = f
		v = h
		x = e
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
	a1 = Fn360(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		s = d
		t = q
		u = f
		v = h
		x = e
		w = 2
		goto a
	}
	H = a1
	goto L
A:
	m.StepsLeft = b - 1
	a2 = Fn360(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		s = d
		t = q
		u = f
		v = h
		x = I
		w = 3
		goto a
	}
	Z = a2
	goto B
D:
	m.StepsLeft = b - 1
	Fn363(m, q, J, g+12, g+8, g+4)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + 16
	Y = 1
	m.StepsLeft = b
	return aN<<(uint(Y)%32) | Y
E:
	m.StepsLeft = b - 1
	Fn4013(m, r, 16871255)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = r
		t = z
		u = A
		v = B
		x = C
		w = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ah, ai, aj, ak, al, j, am, an, ao, ap, aq, z, c, K, A int32
	var B, ar, as, at, au, av, aw, ax, h, ay, az, u, v, d, aA, L int32
	var C, aB, aC, aD, aE, aF, N, aG, aH, w, O, aI, aJ, aK, aL, aM int32
	var aN, aO, P, aP, Q, f, R, aQ, aR, aS, S, aT, aU, D, aV, T int32
	var aW, aX, aY, aZ, a0, a1, a2, U, a3, a4, a5, V, a6, W, a7, a8 int32
	var a9, E, g, i, ba, bb, k, bc, X, bd, be, Y, bf, F, bg, G int32
	var bh, bi, x, bj, bk, bl, e, bm, Z, aa, H, bn, bo, bp, bq, br int32
	var bs, bt, bu, y, bv, bw, bx, by, bz, bA, bB, bC, ab, ac, bD, bE int32
	var ad, bF, bG, bH, bI, bJ, bK, ae, bL, bM, bN, bO, bP, af, bQ, ag int32
	var l, I, bR, bS, J, bT, bU, bV, bW, bX, n, o, p, q, r, bY int32
	var bZ, b0, b1, b2, b3, s, b4, b5, b6 int32
	t = 0
	ah = m.G1
	if ah == 2 {
		goto g
	}
	z = l0
	c = l1
	K = t
	A = t
	B = t
h:
	ar = m.G1
	if ar == 2 {
		goto i
	}
	h = t
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	v = z
	d = K
l:
	aA = m.G1
	L = 0
	if base.B2i32(aA == L)|base.B2i32(h == L) != 0 {
		goto m
	}
	W = v
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	E = W
	g = A
	i = B
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	k = E
r:
	bc = m.G1
	if k != 0 {
		goto s
	}
	X = 1
t:
	if X != 0 {
		goto u
	}
	G = k
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	x = G
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	e = c
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
	H = x
B:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	ag = H
D:
	l = ag
	I = e
b:
	bR = m.G1
	if bR == 0 {
		goto E
	}
	J = l
F:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	bV = m.G1
	if bV == 0 {
		goto I
	}
c:
	bW = m.G1
	if bW == 0 {
		goto J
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
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = am
	c = aq
	K = an
	A = ao
	B = ap
	goto h
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = r
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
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
	h = ax
	goto j
k:
	az = m.G0
	u = az - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = z
	v = u + 12
	d = u
	goto l
m:
	C = 0
	aB = m.G1
	if aB == 2 {
		goto K
	}
	w = v
	O = C
L:
	aI = m.G1
	if aI == 2 {
		goto M
	}
	P = C
N:
	aP = m.G1
	if aP == 0 {
		goto O
	}
	f = O
	R = C
P:
	aQ = m.G1
	if aQ == 0 {
		goto Q
	}
R:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(P == S) != 0 {
		goto S
	}
	D = f
T:
	aV = m.G1
	if aV == 0 {
		goto U
	}
V:
	T = D
W:
	aW = m.G1
	if aW == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a6 = m.G1
	if a6 == 1 {
		n = v
		o = c
		p = A
		q = B
		r = 0
		goto a
	}
	W = V
	goto n
K:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	w = aG
	O = aH
	goto L
Y:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = f
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	V = 0
	goto d
M:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	P = aO
	goto N
O:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	f = Q
	R = base.B2i32(Q == 0)
	goto P
Q:
	if R != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR&31 == 5 {
		T = f
		goto W
	}
e:
	goto R
S:
	m.StepsLeft = b - 1
	aT = Fn6087(m, f, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto Y
	}
	D = aT
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	goto V
X:
	V = T
	goto d
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	E = 128
	g = a9
	i = base.B2i32(c == 2)
	goto p
q:
	if i != 0 {
		l = E
		I = c
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	k = bb
	goto r
s:
	X = bc
	goto t
u:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 1) != 0 {
		goto Z
	}
	F = k
aa:
	bg = m.G1
	if bg == 0 {
		goto ab
	}
ac:
	G = F
	goto v
Z:
	m.StepsLeft = b - 1
	be = Fn7932(m, 16794572, 5)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bf = m.G1
	if bf == Y {
		n = k
		o = c
		p = g
		q = i
		r = Y
		goto a
	}
	F = be
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[5])) = F
	goto ac
w:
	m.StepsLeft = b - 1
	bi = Fn7938(m, G)
	a = m.M
	b = m.StepsLeft
	x = bi
	goto x
y:
	m.StepsLeft = b - 1
	bk = Fn4753(m, c, x)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		n = x
		o = c
		p = g
		q = i
		r = 2
		goto a
	}
	e = bk
	goto z
A:
	if e == 2 {
		goto c
	}
	Z = 0
	aa = base.B2i32(e&1 == Z)
	if aa != Z {
		H = aa
		goto B
	}
	l = e >> 1
	I = e
	goto b
C:
	bo = m.G1
	if bo == 2 {
		goto ad
	}
	y = e
ae:
	bv = m.G1
	bw = m.G1
	if bw == 2 {
		goto af
	}
	ab = 0
ag:
	if base.B2i32(bv == 0)|base.B2i32(ab == 0) != 0 {
		goto ah
	}
	ad = y
ai:
	bF = m.G1
	if bF == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bQ = m.G1
	if bQ == 1 {
		n = H
		o = e
		p = g
		q = i
		r = 3
		goto a
	}
	ag = af
	goto D
ad:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	y = bu
	goto ae
ak:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ac
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + ae
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = y
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + ae
	af = 0
	goto f
af:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ab = bC
	goto ag
ah:
	ac = 0
	m.StepsLeft = b - 1
	bD = Fn5919(m, y, ac)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto ak
	}
	ad = bD
	goto ai
aj:
	af = ad
	goto f
E:
	if uint32(g) <= uint32(l) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	bS = *(*int32)(unsafe.Add(a, _consts[4]))
	J = bS
	goto F
G:
	m.StepsLeft = b - 1
	Fn3986(m, J, 16784090, d)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = J
		o = I
		p = g
		q = i
		r = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return bX
}
func Fn356(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, as, at, au, av, aw, f, ax, ay, az, aA, aB, b, A, B, C int32
	var r, aC, aD, aE, aF, aG, aH, aI, s, aJ, aK, D, E, n, o, g int32
	var aL, aM, aN, F, h, k, c, aO, G, aP, aQ, H, I, aR, d, J int32
	var aS, K, L, N, O, aT, aU, t, u, aV, P, Q, R, S, aW, aX int32
	var v, T, U, V, W, X, Y, aY, w, Z, aa, aZ, ab, a0, a1, ac int32
	var a2, a3, x, ad, ae, l, af, ag, y, ah, ai, a4, aj, ak, al, z int32
	var a5, am, an, ao, ap, a6, a7, a8, a9, ba, bb, i, bc, bd, be int32
	var bf, p, bg, q, aq, ar float64
	j = 0
	as = m.G1
	if as == 2 {
		goto c
	}
	b = l0
	A = j
	B = j
	C = j
	r = j
	p = float64(0)
d:
	aC = m.G1
	if aC == 2 {
		goto e
	}
	s = j
f:
	aJ = m.G1
	if aJ == 0 {
		goto g
	}
	n = A
	o = B
	g = C
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	h = n
	k = o
	c = r
j:
	aO = m.G1
	G = 0
	if base.B2i32(aO == G)|base.B2i32(s == G) != 0 {
		goto k
	}
	q = p
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	w = h
	Z = k
	aa = c
	aq = q
n:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(s == 1) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	al = w
r:
	z = al
a:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 28
	aw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = *(*float64)(unsafe.Add(a, uint32(f)+20))
	b = ax
	A = ay
	B = az
	C = aA
	r = aB
	p = bf
	goto d
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ap
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ao
	*(*float64)(unsafe.Add(a, uint32(i)+20)) = ar
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 28
	m.StepsLeft = e
	return 0
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	s = aI
	goto f
g:
	aK = m.G0
	D = aK - 16
	m.G0 = D
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	n = E
	o = E & 128
	g = D
	goto h
i:
	if o != 0 {
		w = n
		Z = o
		aa = r
		aq = p
		goto n
	}
	if n&1 == 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
		F = *(*int32)(unsafe.Add(a, uint32(b)+20))
		h = int32(uint32(F)>>17) & 31
		k = aN
		c = int32(uint32(F)>>22) & 15
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = aM
	goto a
k:
	m.StepsLeft = e - 1
	bg = Fn360(m, b)
	a = m.M
	e = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		am = h
		an = k
		ao = c
		ar = p
		ap = 0
		goto b
	}
	q = bg
	goto l
m:
	H = g + 12
	I = g + 8
	aR = base.B2i32(c < 3)
	d = k - aR
	if base.F64_eq(q, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto t
	}
	if c < 3 {
		goto u
	}
	u = c
v:
	aV = base.I32_div_s(u*979-2919, int32(32))
	P = d * 1461
	Q = 2
	if d < 0 {
		goto w
	}
	R = int32(uint32(P) >> (uint(Q) % 32))
x:
	if d < 0 {
		goto y
	}
	aX = base.I32_div_u_s(d, int32(100))
	v = aX
z:
	T = h + aV + R - v + v>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(T), q) != 0 {
		goto A
	}
	W = T
	X = 1
B:
	*(*int32)(unsafe.Add(a, uint32(I))) = X
	*(*int32)(unsafe.Add(a, uint32(H))) = W
C:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY | 1
	z = Y
	goto a
t:
	if c < 3 {
		goto D
	}
	J = c
E:
	aS = base.I32_div_s(J*979-2919, int32(32))
	K = d * 1461
	L = 2
	if d < 0 {
		goto F
	}
	N = int32(uint32(K) >> (uint(L) % 32))
G:
	if d < 0 {
		goto H
	}
	aU = base.I32_div_u_s(d, int32(100))
	t = aU
I:
	*(*int32)(unsafe.Add(a, uint32(H))) = h + aS + N - t + t>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	goto C
D:
	J = c + 12
	goto E
F:
	N = K >> (uint(L) % 32)
	goto G
H:
	O = -1
	aT = base.I32_div_u_s(d^O, int32(100))
	t = aT ^ O
	goto I
u:
	u = c + 12
	goto v
w:
	R = P >> (uint(Q) % 32)
	goto x
y:
	S = -1
	aW = base.I32_div_u_s(d^S, int32(100))
	v = aW ^ S
	goto z
A:
	U = 0
	if c < 3 {
		goto J
	}
	V = U
K:
	W = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(k+V+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(u+1), float64(30.6001)))), base.F64_convert_i32_s(h)), float64(-1524)))
	X = U
	goto B
J:
	V = -1
	goto K
o:
	m.StepsLeft = e - 1
	Fn365(m, b)
	a = m.M
	e = m.StepsLeft
	ab = 1
	a0 = m.G1
	if a0 == ab {
		am = w
		an = Z
		ao = aa
		ar = aq
		ap = ab
		goto b
	}
	goto p
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac&2 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac | 2
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = 63
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = x&ad - ae + int32(uint32(x)>>12)&31*3600 + int32(uint32(x)>>6)&ad*60
	af = 86400
	if 86399 < uint32(l) {
		goto M
	}
	ag = l
N:
	if l < 0 {
		goto O
	}
	y = ag
P:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	ah = y
	ai = ae
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = ah + ai
	if aj < 0 {
		goto R
	}
	ak = base.B2i32(86399 < uint32(aj))
S:
	al = a4 + ak
	goto r
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ah = a3
	ai = a2
	goto Q
M:
	ag = l - af
	goto N
O:
	y = l + af
	goto P
R:
	ak = -1
	goto S
s:
	m.G0 = g + 16
	m.StepsLeft = e
	return z
}
func Fn364(m *base.Module, l0 int32) int32 {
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
	P = l
	Q = l
	w = l
	s = float64(0)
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
	G = j
	H = d
	B = N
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
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bl = *(*float64)(unsafe.Add(a, uint32(f)+8))
	b = av
	O = aw
	P = ax
	Q = ay
	w = az
	s = bl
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
		G = n
		H = w
		B = s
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
	bm = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		o = z
		p = n
		q = w
		v = s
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
	bn = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	W = 1
	aS = m.G1
	if aS == W {
		o = i
		p = j
		q = d
		v = L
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
	bo = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		o = A
		p = j
		q = d
		v = t
		r = 2
		goto a
	}
	N = bo
	goto w
y:
	m.StepsLeft = c - 1
	Fn365(m, b)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		o = F
		p = G
		q = H
		v = B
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
	bp = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		o = I
		p = G
		q = H
		v = B
		r = 4
		goto a
	}
	ap = bp
	goto D
E:
	bq = *(*float64)(unsafe.Add(a, _consts[6]))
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
func Fn371(m *base.Module, l0 int32, l1 int32) int32 {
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
	if s == 17199780 {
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
	Fn4012(m, i, 17199780)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 17200072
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
	aP = Fn399(m, t, I, u)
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
	bb = *(*int32)(unsafe.Add(a, _consts[7]))
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	P = bc
	Q = bb
	goto N
O:
	m.StepsLeft = b - 1
	be = Fn7520(m, P, x, O, Q)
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
	bt = *(*int32)(unsafe.Add(a, _consts[9]))
	if bt != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn9842(m, e)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = S + 16
	goto T
U:
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	if ak == 0 {
		goto V
	}
	q = ak
W:
	if q == 0 {
		z = q
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[11]))
	if bv != 0 {
		z = q
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn4531(m, bw, e)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	bx = Fn4441(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, bx, e)
	a = m.M
	b = m.StepsLeft
	goto d
V:
	T = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn4013(m, r, 16871255)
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
func Fn384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, at, c, P, d, g, t, u, v, l, Q, C, n, au, e, av int32
	var aw, ax, R, S, ay, o, T, az, aA, D, U, V, W, E, aB, X int32
	var aC, aD, aE, aF, F, aG, aH, aI, aJ, h, aK, Y, Z, aa, ab, aL int32
	var aM, G, w, ac, aN, aO, ad, aP, aQ, H, i, x, y, z, p, ae int32
	var I, q, aR, f, aS, aT, aU, af, ag, aV, r, ah, aW, aX, J, ai int32
	var aj, ak, K, aY, al, aZ, a0, a1, a2, L, a3, a4, a5, a6, j, a7 int32
	var A, a8, a9, N, am, an, ao, B, ap, aq, ba, bb, ar, as, O, bc int32
	var bd, be, bf, k int32
	s = 0
	at = m.G0
	c = at - 32
	m.G0 = c
	if l1 < s {
		goto d
	}
	if uint32(l1-54) < 4294967243 {
		k = s
		goto a
	}
	H = l1
e:
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	A = l0 - 1
	if A < 0 {
		goto g
	}
	a9 = base.I32_div_u_s(A, int32(100))
	N = a9
h:
	am = A * 1461
	an = 2
	if A < 0 {
		goto i
	}
	ao = int32(uint32(am) >> (uint(an) % 32))
j:
	B = ao - N + N>>2 + 1721426
k:
	ap = B + 3
	aq = l2 + int32(uint32(l2)>>28)&8
	if B <= -4 {
		goto l
	}
	bb = base.I32_rem_u_s(ap, int32(7))
	ar = bb
m:
	as = ap + (aq + H*7) - ar - 8
	*(*int32)(unsafe.Add(a, uint32(l6))) = as
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = base.B2i32(base.F64_gt(l3, base.F64_convert_i32_s(as)) == O)
	bc = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = b - 1
	Fn363(m, bc, l3, c+12, l4, l5)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l0 != bd {
		k = O
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if H != be {
		k = O
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = base.B2i32(aq == bf)
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
d:
	if uint32(l1) < 4294967243 {
		k = s
		goto a
	}
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto n
	}
	Y = l0 * 1461
	Z = 2
	if l0 < 0 {
		goto o
	}
	aa = int32(uint32(Y) >> (uint(Z) % 32))
p:
	if l0 < 0 {
		goto q
	}
	aM = base.I32_div_u_s(l0, int32(100))
	G = aM
r:
	w = aa - G + G>>2 + 1721426
s:
	ac = w + 3
	if w <= -4 {
		goto t
	}
	aO = base.I32_rem_u_s(ac, int32(7))
	ad = aO
u:
	m.StepsLeft = b - 1
	Fn363(m, ac+l1*7-ad, l3, c+12, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP != l0 {
		k = s
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = aQ
	goto e
n:
	P = 1
	d = l0 + P
	g = P
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	u = c + 28
	v = c + 24
	l = c + 20
	Q = 16
	C = c + Q
	n = 0
	au = m.G0
	e = au - Q
	m.G0 = e
	if g < 0 {
		goto w
	}
	F = g
x:
	m.StepsLeft = b - 1
	Fn367(m, d, t, F, l3, l, C)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn361(m, aG, l3, e+4, u, v)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aH != d {
		h = n
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI != t {
		h = n
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	h = base.B2i32(aJ == F)
b:
	m.G0 = e + 16
	if h == 0 {
		goto y
	}
z:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = aK
	goto s
A:
	h = n
	goto b
w:
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto B
	}
	av = base.I32_rem_s(d, int32(100))
	if d&3 == 0 {
		goto C
	}
D:
	if d < 0 {
		goto E
	}
	ax = base.I32_rem_u_s(d, int32(400))
	R = ax
F:
	S = base.B2i32(R == 0)
G:
	ay = *(*int32)(unsafe.Add(a, uint32(S*52)+uint32(_consts[13])))
	o = d - 1
	if o < 0 {
		goto H
	}
	aA = base.I32_div_u_s(o, int32(100))
	D = aA
I:
	U = o * 1461
	V = 2
	if o < 0 {
		goto J
	}
	W = int32(uint32(U) >> (uint(V) % 32))
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = ay + (306 + W) - D + D>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
L:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn361(m, g+aC+1, l3, e+4, u, v)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD != d {
		h = n
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE != t {
		h = n
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	F = aF
	goto x
B:
	E = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aB = Fn382(m, d, t, E^31, l3, e+12, e+8, l, C)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto L
	}
	X = E + 1
	if X != 30 {
		E = X
		goto M
	}
	goto A
C:
	if av != 0 {
		S = 1
		goto G
	}
	goto D
E:
	aw = base.I32_rem_u_s(d^-1, int32(400))
	R = 399 - aw
	goto F
H:
	T = -1
	az = base.I32_div_u_s(o^T, int32(100))
	D = az ^ T
	goto I
J:
	W = U >> (uint(V) % 32)
	goto K
y:
	if g != 30 {
		g = g + 1
		goto v
	}
	goto z
o:
	aa = Y >> (uint(Z) % 32)
	goto p
q:
	ab = -1
	aL = base.I32_div_u_s(l0^ab, int32(100))
	G = aL ^ ab
	goto r
t:
	aN = base.I32_rem_u_s(-4-w, int32(7))
	ad = 6 - aN
	goto u
f:
	i = 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	y = c + 28
	z = c + 24
	p = c + 20
	ae = 16
	I = c + ae
	q = 0
	aR = m.G0
	f = aR - ae
	m.G0 = f
	if i < 0 {
		goto O
	}
	L = i
P:
	m.StepsLeft = b - 1
	Fn367(m, l0, x, L, l3, p, I)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn361(m, a3, l3, f+4, y, z)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a4 != l0 {
		j = q
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a5 != x {
		j = q
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	j = base.B2i32(a6 == L)
c:
	m.G0 = f + 16
	if j == 0 {
		goto Q
	}
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = a7
	goto k
S:
	j = q
	goto c
O:
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto T
	}
	aS = base.I32_rem_s(l0, int32(100))
	if l0&3 == 0 {
		goto U
	}
V:
	if l0 < 0 {
		goto W
	}
	aU = base.I32_rem_u_s(l0, int32(400))
	af = aU
X:
	ag = base.B2i32(af == 0)
Y:
	aV = *(*int32)(unsafe.Add(a, uint32(ag*52)+uint32(_consts[13])))
	r = l0 - 1
	if r < 0 {
		goto Z
	}
	aX = base.I32_div_u_s(r, int32(100))
	J = aX
aa:
	ai = r * 1461
	aj = 2
	if r < 0 {
		goto ab
	}
	ak = int32(uint32(ai) >> (uint(aj) % 32))
ac:
	*(*int32)(unsafe.Add(a, uint32(p))) = aV + (306 + ak) - J + J>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn361(m, i+aZ+1, l3, f+4, y, z)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a0 != l0 {
		j = q
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a1 != x {
		j = q
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	L = a2
	goto P
T:
	K = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aY = Fn382(m, l0, x, K^31, l3, f+12, f+8, p, I)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto ad
	}
	al = K + 1
	if al != 30 {
		K = al
		goto ae
	}
	goto S
U:
	if aS != 0 {
		ag = 1
		goto Y
	}
	goto V
W:
	aT = base.I32_rem_u_s(l0^-1, int32(400))
	af = 399 - aT
	goto X
Z:
	ah = -1
	aW = base.I32_div_u_s(r^ah, int32(100))
	J = aW ^ ah
	goto aa
ab:
	ak = ai >> (uint(aj) % 32)
	goto ac
Q:
	if i != 30 {
		i = i + 1
		goto N
	}
	goto R
g:
	a8 = base.I32_div_u_s(0-l0, int32(100))
	N = a8 ^ -1
	goto h
i:
	ao = am >> (uint(an) % 32)
	goto j
l:
	ba = base.I32_rem_u_s(-4-B, int32(7))
	ar = 6 - ba
	goto m
}
func Fn495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ak, al, am, an, ao, h, ap, aq, ar, as, at, au, c, d, L int32
	var o, N, p, av, aw, ax, ay, az, aA, aB, i, aC, aD, O, j, e int32
	var aE, aF, P, Q, R, x, f, aG, y, S, T, I, aH, U, aI, aJ int32
	var V, aK, W, aL, X, aM, Y, Z, aa, k, l, aN, J, aO, aP, z int32
	var aQ, aR, aS, A, aT, ab, aU, aV, aW, aX, aY, ac, aZ, a0, B, ad int32
	var a1, a2, a3, a4, a5, a6, a7, ae, a8, a9, C, D, ba, af, bb, bc int32
	var ag, bd, be, bf, bg, bh, bi, bj, ah, bk, bl, bm, ai, bn, K, bo int32
	var q, E, F, G, H, bp, bq, br, r, s, t, u, v, w, bs, bt int32
	var bu, bv, bw, bx, n, by, bz, bA int32
	var aj int64
	g = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	c = l0
	d = l1
	L = g
	o = g
	N = g
	p = g
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	i = g
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	j = L
	e = N
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	R = g
	x = j
	f = o
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	I = p
m:
	aH = m.G1
	U = 0
	if base.B2i32(aH == U)|base.B2i32(i == U) != 0 {
		goto n
	}
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	V = I
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	k = x
	l = V
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	aP = m.G1
	if aP == 0 {
		goto v
	}
	z = d
w:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	A = z
y:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	K = c
A:
	bo = m.G1
	if bo == 0 {
		goto B
	}
	q = K
	E = A
	F = k
	G = f
	H = l
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
D:
	br = m.G1
	if br == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = *(*int32)(unsafe.Add(a, uint32(h)+16))
	au = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = ap
	d = aq
	L = ar
	o = au
	N = as
	p = at
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = w
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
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
	i = aB
	goto g
h:
	aD = m.G0
	O = aD - 32
	m.G0 = O
	j = base.B2i32(c == 0)
	e = O
	goto i
j:
	if j != 0 {
		q = c
		E = d
		F = j
		G = o
		H = p
		goto b
	}
	if c&3 != 0 {
		q = c
		E = d
		F = j
		G = o
		H = p
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 12 {
		q = c
		E = d
		F = j
		G = o
		H = p
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = P & -2
	R = Q
	x = Q
	f = P
	goto k
l:
	y = R
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = base.B2i32(y == 17211488)
	if y == 17211488 {
		V = S
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if T != 0 {
		y = T
		goto F
	}
	I = S
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, x, 17211488)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		r = c
		s = d
		t = x
		u = f
		v = I
		w = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	W = c + 20
	if f&1 != 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aL
H:
	aM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = aM * 9
	Z = 32
	if uint32(Z) < uint32(Y) {
		goto I
	}
	aa = Z
J:
	k = aa
	l = e + 24
	goto s
G:
	X = W
	goto H
I:
	aa = Y
	goto J
t:
	J = 1
	m.StepsLeft = b - 1
	Fn514(m, l, d, k, J)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == J {
		r = c
		s = d
		t = k
		u = f
		v = l
		w = J
		goto a
	}
	goto u
v:
	aj = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
	z = e + 8
	goto w
x:
	m.StepsLeft = b - 1
	aR = Fn511(m, z)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		r = c
		s = z
		t = k
		u = f
		v = l
		w = 2
		goto a
	}
	A = aR
	goto y
z:
	ab = 0
	aU = m.G1
	if aU == 2 {
		goto K
	}
	B = c
	ad = ab
L:
	a1 = m.G1
	if a1 == 2 {
		goto M
	}
	ae = ab
N:
	a8 = m.G1
	if a8 == 0 {
		goto O
	}
	D = ad
P:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(ae == af) != 0 {
		goto Q
	}
	ag = B
R:
	bd = m.G1
	if bd == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		r = c
		s = A
		t = k
		u = f
		v = l
		w = 3
		goto a
	}
	K = ai
	goto A
K:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	B = aZ
	ad = a0
	goto L
T:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = D
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	ai = 0
	goto c
M:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ae = a7
	goto N
O:
	a9 = m.G0
	C = a9 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	D = C
	goto P
Q:
	m.StepsLeft = b - 1
	bb = Fn3058(m, 2, D)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto T
	}
	ag = bb
	goto R
S:
	m.G0 = D + 16
	ai = ag
	goto c
B:
	m.G0 = e + 32
	m.StepsLeft = b
	return K
C:
	m.StepsLeft = b - 1
	Fn4013(m, q, 16851929)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		r = q
		s = E
		t = F
		u = G
		v = H
		w = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn695(m *base.Module, l0 int32, l1 int32) {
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
	a1 = Fn9807(m, e, an, j, u)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[14]))
	y = a4
	Q = f
	R = ao
	goto s
J:
	base.MemoryCopy(m, e, k+e, f)
	goto K
t:
	m.StepsLeft = c - 1
	Fn3986(m, y, 16829708, 0)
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
	ba = Fn7558(m, z, A, v)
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
	aa = 16784304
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4148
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
	bC = Fn7436(m, ac, aa, F)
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
func Fn699(m *base.Module, l0 int32, l1 int32) {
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
	a1 = Fn9807(m, e, an, j, u)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[14]))
	y = a4
	Q = f
	R = ao
	goto s
J:
	base.MemoryCopy(m, e, k+e, f)
	goto K
t:
	m.StepsLeft = c - 1
	Fn3986(m, y, 16829708, 0)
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
	ba = Fn7558(m, z, A, v)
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
	aa = 16906797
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4148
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
	bC = Fn7436(m, ac, aa, F)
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
func Fn701(m *base.Module, l0 int32, l1 int32) {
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
	a1 = Fn9807(m, e, an, j, u)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[14]))
	y = a4
	Q = f
	R = ao
	goto s
J:
	base.MemoryCopy(m, e, k+e, f)
	goto K
t:
	m.StepsLeft = c - 1
	Fn3986(m, y, 16829708, 0)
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
	ba = Fn7558(m, z, A, v)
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
	aa = 16784424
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4148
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
	bC = Fn7436(m, ac, aa, F)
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
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, aj, ak, al, am, an, d, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, g, i, j, C, k, f, D, h, E, S, ay, az, aA, aB, aC int32
	var aD, aE, F, aF, s, aG, aH, T, U, G, aI, V, t, aJ, aK, aL int32
	var aM, aN, l, aO, aP, aQ, aR, aS, n, u, o, W, H, aT, aU, aV int32
	var aW, aX, aY, aZ, v, a0, a1, I, p, a2, X, a3, a4, w, a5, a6 int32
	var a7, q, x, a8, Y, a9, ba, Z, bb, J, bc, K, bd, be, aa, bf int32
	var bg, bh, bi, bj, L, N, O, P, bk, bl, bm, bn, bo, bp, r, bq int32
	var br, bs, bt, y, bu, bv, ab, bw, Q, R, z, bx, by, ac, bz, b int32
	var bA, ad, bB, bC, A, bD, bE, ae, af, ag, ah, bF, bG, bH, bI, bJ int32
	var bK, e, bL, bM, bN int32
	var ai, bO, bP, bQ, bR int64
	_ = bf
	B = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	g = l0
	i = l1
	j = l2
	C = l3
	k = l4
	f = l5
	D = l6
	h = l7
	E = B
	S = B
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	F = B
h:
	aF = m.G1
	if aF != 0 {
		goto i
	}
	s = base.B2i32(k == 0)
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	G = s
l:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(F == V) != 0 {
		goto m
	}
n:
	y = G
a:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	Q = i
	R = E
	z = y
p:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(F == 1) != 0 {
		goto q
	}
	b = Q
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 40
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	av = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+36))
	g = ao
	i = ap
	j = aq
	C = ar
	k = as
	f = at
	D = au
	h = av
	E = ax
	S = aw
	goto f
c:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ah
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = af
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 40
	m.StepsLeft = c
	return 0
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	F = aE
	goto h
i:
	s = S
	goto j
k:
	if s != 0 {
		y = s
		goto a
	}
	aH = base.B2i32(f == 0)
	if f == 0 {
		y = aH
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	U = base.B2i32(T&32512 != 20224)
	if T&32512 != 20224 {
		y = U
		goto a
	}
	G = U
	goto l
m:
	t = 0
	aJ = m.G1
	if aJ == 2 {
		goto t
	}
	n = g
	u = 16845296
	o = t
	W = t
	H = t
u:
	aT = m.G1
	if aT == 2 {
		goto v
	}
	v = t
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	p = W
y:
	a2 = m.G1
	X = 0
	if base.B2i32(a2 == X)|base.B2i32(v == X) != 0 {
		goto z
	}
	w = u
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	q = o
	x = H
C:
	a8 = m.G1
	if q != 0 {
		goto D
	}
	Y = 1
E:
	if Y != 0 {
		goto F
	}
	K = q
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
I:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(v == 2) != 0 {
		goto J
	}
K:
	bh = m.G1
	if bh == 0 {
		goto L
	}
d:
	bt = m.G1
	if bt == 1 {
		ae = i
		af = E
		ag = G
		ah = 0
		goto c
	}
	goto n
t:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aO
	u = aS
	o = aP
	W = aQ
	H = aR
	goto u
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = P
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = O
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 20
	goto d
v:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	v = aZ
	goto w
x:
	a1 = m.G0
	I = a1 - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	p = I
	goto y
z:
	m.StepsLeft = c - 1
	a3 = Fn7441(m, u, o)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		L = u
		N = o
		O = H
		P = 0
		goto b
	}
	w = a3
	goto A
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+256))
	a7 = *(*int32)(unsafe.Add(a, _consts[15]))
	q = a7
	x = a6
	goto C
D:
	Y = a8
	goto E
F:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(v == 1) != 0 {
		goto M
	}
	J = q
N:
	bc = m.G1
	if bc == 0 {
		goto O
	}
P:
	K = J
	goto G
M:
	m.StepsLeft = c - 1
	ba = Fn7932(m, 16823963, 13)
	a = m.M
	c = m.StepsLeft
	Z = 1
	bb = m.G1
	if bb == Z {
		L = w
		N = q
		O = x
		P = Z
		goto b
	}
	J = ba
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[15])) = J
	goto P
H:
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	goto I
J:
	aa = 1
	m.StepsLeft = c - 1
	bf = Fn8618(m, x, K, aa, p)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == aa {
		L = w
		N = K
		O = x
		P = 2
		goto b
	}
	goto K
L:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(n)+240)))
	bj = bi | 4096
	*(*uint16)(unsafe.Add(a, uint32(n)+240)) = uint16(bj)
	m.G0 = p + 16
	goto d
o:
	bv = base.B2i32(i == 150)
	if i == 150 {
		goto Q
	}
	ab = 36
R:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+204))
	Q = bv
	R = bw
	z = ab
	goto p
Q:
	ab = 40
	goto R
q:
	m.StepsLeft = c - 1
	by = Fn5861(m, R, z, 36)
	a = m.M
	c = m.StepsLeft
	ac = 1
	bz = m.G1
	if bz == ac {
		ae = Q
		af = R
		ag = z
		ah = ac
		goto c
	}
	b = by
	goto r
s:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ai
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z << 8 & 32512
	bO = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	ad = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = ad + 1
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB&32767 | bC<<15
	if f == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b
	bQ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bR
	A = f
T:
	if j != 0 {
		goto U
	}
V:
	m.StepsLeft = c
	return A
S:
	A = b
	goto T
U:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bD&32767 | bE&-32768
	goto V
}
func Fn854(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, J, K, L, N, O, r, P, Q, R, S, f, w, A, s, T int32
	var U, V, W, X, Y, Z, d, aa, ab, ac, l, ad, B, ae, af, c int32
	var ag, ah, ai, C, aj, n, ak, D, al, o, am, an, ao, e, ap, aq int32
	var ar, as, x, at, y, E, t, p, u, au, F, av, aw, ax, g, ay int32
	var az, aA, aB, z, aC, G, H, I, aD, aE, h, i, j, k, aF, aG int32
	var aH, aI, aJ, aK, v, aL, aM, aN int32
	q = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	f = l0
	w = q
	A = q
	s = q
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	d = q
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	l = A
g:
	ad = m.G1
	B = 0
	if base.B2i32(ad == B)|base.B2i32(d == B) != 0 {
		goto h
	}
	c = w
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
k:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(d == 1) != 0 {
		goto l
	}
	n = s
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	o = l
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 2) != 0 {
		goto p
	}
	e = c
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
s:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
	x = n
u:
	at = m.G1
	if at == 0 {
		goto v
	}
	t = e
	p = o
	u = x
w:
	au = m.G1
	if t != 0 {
		goto x
	}
	F = 1
y:
	if F != 0 {
		goto z
	}
	I = p
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+8))
	R = *(*int32)(unsafe.Add(a, uint32(r)+12))
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = P
	w = S
	A = Q
	s = R
	goto c
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = k
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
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
	d = Z
	goto e
f:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+128))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ac
	goto g
h:
	m.StepsLeft = b - 1
	ae = Fn4585(m, 16)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		h = w
		i = l
		j = s
		k = 0
		goto a
	}
	c = ae
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 34359738368
	goto k
l:
	m.StepsLeft = b - 1
	ai = Fn4530(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	C = 1
	aj = m.G1
	if aj == C {
		h = c
		i = l
		j = s
		k = C
		goto a
	}
	n = ai
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	D = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	al = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o = al
	goto o
p:
	m.StepsLeft = b - 1
	an = Fn4585(m, 16)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		h = c
		i = o
		j = n
		k = 2
		goto a
	}
	e = an
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 34359738368
	goto s
t:
	m.StepsLeft = b - 1
	ar = Fn4530(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		h = e
		i = o
		j = n
		k = 3
		goto a
	}
	x = ar
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	E = *(*int32)(unsafe.Add(a, uint32(y)+8))
	t = base.B2i32(E == 0)
	p = y
	u = E
	goto w
x:
	F = au
	goto y
z:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
	g = t
D:
	ay = m.G1
	if ay == 0 {
		goto E
	}
F:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
	z = p
H:
	aC = m.G1
	if aC == 0 {
		goto I
	}
	H = z
J:
	I = H
	goto A
C:
	m.StepsLeft = b - 1
	aw = Fn4585(m, 16)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		h = t
		i = p
		j = u
		k = 4
		goto a
	}
	g = aw
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 34359738368
	goto F
G:
	m.StepsLeft = b - 1
	aA = Fn4530(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		h = g
		i = p
		j = u
		k = 5
		goto a
	}
	z = aA
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	G = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	H = G
	goto J
B:
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b
	return aE
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aP, aQ, aR, aS, aT, Y, aU, aV, v, G, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, Z, a4, a5, a6, a7, a8, l, a9, ba, bb, bc, bd, w int32
	var aa, ab, ac, H, be, bf, bg, bh, bi, bj, bk, I, bl, x, ad, ae int32
	var bm, af, bn, bo, bp, ag, y, h, J, n, ah, ai, bq, f, c, aj int32
	var br, ak, o, al, am, p, bs, an, q, ao, ap, r, bt, K, s, aq int32
	var ar, t, bu, as, at, d, e, g, bv, z, L, bw, au, av, aw, ax int32
	var N, O, A, i, j, B, ay, bx, az, aA, P, Q, C, R, S, by int32
	var aB, bz, bA, bB, bC, bD, T, bE, bF, bG, D, U, E, bH, bI, bJ int32
	var bK, bL, bM, bN, V, bO, aC, bP, bQ, F, bR, aD, bS, bT, aE, aF int32
	var bU, bV, bW, bX, bY, bZ, W, b0, b1, b2, aG, b3, X, b4, b5, aH int32
	var b6, aI, aJ, b7, aK, aL, b8, b9, ca, cb, cc, cd, u, ce, cf, cg int32
	var aM, ch, aN, ci, cj, ck, cl, cm, cn, co, aO, cp, cq, cr int32
	k = 0
	aP = m.G1
	if aP == 2 {
		goto j
	}
	v = l0
	G = l1
k:
	aW = m.G1
	aX = m.G1
	if aX == 2 {
		goto l
	}
	Z = 0
m:
	if base.B2i32(aW == 0)|base.B2i32(Z == 0) != 0 {
		goto n
	}
	aN = v
o:
	ci = m.G1
	if ci == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	v = aU
	G = aV
	goto k
q:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = v
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = G
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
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
	Z = a3
	goto m
n:
	a4 = m.G1
	if a4 == 2 {
		goto r
	}
	w = G
	aa = k
	ab = k
	ac = k
	H = v
s:
	be = m.G1
	if be == 2 {
		goto t
	}
	I = k
u:
	bl = m.G1
	if bl == 0 {
		goto v
	}
	y = 0
	h = w
	J = aa
	n = ab
	ah = ac
	ai = k
w:
	bq = m.G1
	if bq == 0 {
		goto x
	}
	C = h
	R = n
	S = ah
y:
	by = m.G1
	aB = 0
	if base.B2i32(by == aB)|base.B2i32(I == aB) != 0 {
		goto z
	}
	X = C
A:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(I == 1) != 0 {
		goto B
	}
	aI = S
C:
	aJ = aI
D:
	b7 = m.G1
	if b7 == 0 {
		aM = aJ
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ch = m.G1
	if ch == 1 {
		goto q
	}
	aN = aM
	goto o
r:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	w = ba
	aa = bd
	ab = bb
	ac = bc
	H = a9
	goto s
d:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aL
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = J
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aM = 0
	goto c
t:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	I = bk
	goto u
v:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = x + 16
	ae = x + 12
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = w + 4
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if bo&32 != 0 {
		goto E
	}
	ag = ad
F:
	y = ag
	h = bn
	J = x
	n = bm
	ah = ae
	ai = af
	goto w
E:
	bp = *(*int32)(unsafe.Add(a, uint32(ad)))
	ag = bp
	goto F
x:
	if h != 0 {
		goto G
	}
	f = n
	c = y
H:
	aj = 0
	if c&3 == aj {
		goto e
	}
	if f == 0 {
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if br == 10 {
		goto I
	}
	ak = 1
	o = f - ak
	al = 0
	am = base.B2i32(o != al)
	p = c + ak
	if p&3 == al {
		d = p
		e = o
		g = am
		goto a
	}
	if o == 0 {
		d = p
		e = o
		g = am
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bs == 10 {
		i = p
		j = o
		goto b
	}
	an = 2
	q = f - an
	ao = 0
	ap = base.B2i32(q != ao)
	r = c + an
	if r&3 == ao {
		d = r
		e = q
		g = ap
		goto a
	}
	if q == 0 {
		d = r
		e = q
		g = ap
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bt == 10 {
		i = r
		j = q
		goto b
	}
	K = 3
	s = f - K
	aq = 0
	ar = base.B2i32(s != aq)
	t = c + K
	if t&K == aq {
		d = t
		e = s
		g = ar
		goto a
	}
	if s == 0 {
		d = t
		e = s
		g = ar
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bu == 10 {
		i = t
		j = s
		goto b
	}
	as = 4
	at = f - as
	d = c + as
	e = at
	g = base.B2i32(at != 0)
a:
	if g == 0 {
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bv == 10 {
		O = d
		A = e
		goto g
	}
	if uint32(e) < 4 {
		O = d
		A = e
		goto g
	}
	z = d
	L = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	au = bw ^ 168430090
	av = -2139062144
	if (16843008-au|au)&av != av {
		i = z
		j = L
		goto b
	}
	aw = 4
	ax = z + aw
	N = L - aw
	if 3 < uint32(N) {
		z = ax
		L = N
		goto J
	}
	O = ax
	A = N
g:
	if A == 0 {
		goto f
	}
	i = O
	j = A
b:
	B = i
	ay = j
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 10 == bx {
		goto L
	}
	az = 1
	aA = ay - az
	if aA != 0 {
		B = B + az
		ay = aA
		goto K
	}
f:
	P = 0
M:
	if P != 0 {
		goto N
	}
	Q = f
O:
	*(*int32)(unsafe.Add(a, uint32(ai))) = h + Q
	C = c - y
	R = Q
	S = c
	goto y
G:
	if n <= h {
		aJ = 0
		goto D
	}
	f = n - h
	c = y + h
	goto H
e:
	d = c
	e = f
	g = base.B2i32(f != aj)
	goto a
I:
	i = c
	j = f
	goto b
L:
	P = B
	goto M
N:
	Q = P - c + 1
	goto O
z:
	bz = m.G1
	if bz == 2 {
		goto P
	}
	D = J
	U = C
	E = R
Q:
	bH = m.G1
	if bH == 2 {
		goto R
	}
	V = 0
S:
	bO = m.G1
	aC = 0
	if base.B2i32(bO == aC)|base.B2i32(V == aC) != 0 {
		goto T
	}
	F = E
U:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(V == 1) != 0 {
		goto V
	}
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b3 = m.G1
	if b3 == 1 {
		aK = C
		aL = 0
		goto d
	}
	X = aG
	goto A
P:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	bF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(T)+8))
	D = bE
	U = bF
	E = bG
	goto Q
i:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aF
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(W))) = D
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aE
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	aG = 0
	goto h
R:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	V = bN
	goto S
T:
	m.StepsLeft = b - 1
	bP = Fn7615(m, D, U, E)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		aE = E
		aF = 0
		goto i
	}
	F = bP
	goto U
V:
	m.StepsLeft = b - 1
	Fn7601(m, F, D)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bS = m.G1
	if bS == aD {
		aE = F
		aF = aD
		goto i
	}
	goto W
X:
	aG = F
	goto h
B:
	m.StepsLeft = b - 1
	b5 = Fn6195(m, H, X)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b6 = m.G1
	if b6 == aH {
		aK = X
		aL = aH
		goto d
	}
	aI = b5
	goto C
p:
	m.StepsLeft = b
	return aN
}
func Fn1114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aW, aX, aY, aZ, a0, u, a1, a2, a3, a4, v, e, ak, R, a5 int32
	var f, a6, a7, a8, a9, ba, bb, bc, g, bd, al, w, be, bf, bg, bh int32
	var bi, x, bj, bk, bl, bm, d, h, j, am, bn, bo, bp, bq, br, bs int32
	var bt, S, bu, i, bv, bw, an, ao, ap, y, z, bx, T, aq, by, ar int32
	var bz, bA, bB, as, bC, at, A, B, bD, bE, U, bF, au, bG, bH, av int32
	var aw, ax, ay, bI, bJ, bK, bL, bM, bN, C, bO, bP, bQ, az, bR, c int32
	var bS, bT, k, bU, aA, bV, bW, aB, bX, l, bY, D, bZ, V, b0, aC int32
	var b1, b2, b3, aD, b4, b5, n, E, W, X, Y, aE, b6, b7, aF, o int32
	var F, G, b8, Z, b9, ca, cb, cc, cd, H, ce, cf, cg, ch, I, aa int32
	var aG, aH, ci, cj, ck, cl, cm, cn, co, aI, cp, cq, cr, ab, ac, cs int32
	var aJ, ct, cu, aK, cv, cw, cx, cy, cz, cA, cB, J, cC, cD, cE, aL int32
	var cF, K, cG, cH, L, cI, cJ, cK, cL, cM, cN, aM, cO, cP, ad, N int32
	var cQ, cR, cS, cT, cU, cV, cW, ae, cX, aN, cY, cZ, af, c0, c1, aO int32
	var c2, aP, aQ, c3, c4, c5, c6, c7, c8, aR, c9, da, db, dc, ag, ah int32
	var O, ai, dd, aS, aT, aU, aV, de, df, aj, dg, dh, di, p, q, r int32
	var s, t, dj, dk, dl, dm, dn, do, P, dp, dq, dr int32
	_ = c1
	Q = 0
	aW = m.G1
	if aW == 2 {
		goto i
	}
	v = l0
	e = l1
	ak = Q
	R = Q
j:
	a5 = m.G1
	if a5 != 0 {
		goto k
	}
	f = 2
l:
	a6 = m.G1
	if a6 == 2 {
		goto m
	}
	g = Q
n:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(g == al) != 0 {
		goto o
	}
	c = v
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	k = R
r:
	bU = m.G1
	if k != 0 {
		goto s
	}
	aA = 1
t:
	if aA != 0 {
		goto u
	}
	aS = c
	aT = e
	aU = f
	aV = k
v:
	de = m.G1
	if de == 0 {
		goto w
	}
	aj = aS
x:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 4) != 0 {
		goto y
	}
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = a1
	e = a4
	ak = a2
	R = a3
	goto j
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = t
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(P))) = p
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = s
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	m.StepsLeft = b
	return 0
k:
	f = ak
	goto l
m:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	g = bc
	goto n
o:
	w = 0
	be = m.G1
	if be == 2 {
		goto B
	}
	d = v
	h = 17316044
	j = w
	am = w
C:
	bn = m.G1
	if bn == 2 {
		goto D
	}
	S = w
E:
	bu = m.G1
	if bu != 0 {
		goto F
	}
	i = base.B2i32(d == 0)
G:
	bv = m.G1
	if bv == 0 {
		goto H
	}
	ap = w
	y = j
	z = i
I:
	bx = m.G1
	if bx == 0 {
		goto J
	}
K:
	by = m.G1
	ar = 0
	if base.B2i32(by == ar)|base.B2i32(S == ar) != 0 {
		goto L
	}
M:
	bA = m.G1
	if bA == 0 {
		goto N
	}
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	A = y
	B = z
b:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	U = h
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(S == 1) != 0 {
		goto S
	}
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bR = m.G1
	if bR == 1 {
		p = v
		q = e
		r = f
		s = R
		t = 0
		goto a
	}
	c = az
	goto p
B:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d = bj
	h = bk
	j = bm
	am = bl
	goto C
d:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ay
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aw
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	az = 0
	goto c
D:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	S = bt
	goto E
F:
	i = am
	goto G
H:
	if i != 0 {
		A = j
		B = i
		goto b
	}
	if d&3 != 0 {
		A = j
		B = i
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw&31 != 12 {
		A = j
		B = i
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ao = an & -2
	ap = ao
	y = an
	z = ao
	goto I
J:
	T = ap
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == T {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if aq != 0 {
		T = aq
		goto V
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn4012(m, z, h)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		av = h
		aw = y
		ax = z
		ay = 0
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	as = d + 20
	if y&1 != 0 {
		goto W
	}
	bC = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bC
X:
	az = at
	goto c
W:
	at = as
	goto X
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	U = bE
	goto R
S:
	m.StepsLeft = b - 1
	Fn4013(m, d, U)
	a = m.M
	b = m.StepsLeft
	au = 1
	bG = m.G1
	if bG == au {
		av = U
		aw = A
		ax = B
		ay = au
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = base.B2i32(bT == 2)
	goto r
s:
	aA = bU
	goto t
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 1) != 0 {
		goto Y
	}
	l = e
Z:
	bY = m.G1
	if bY != 0 {
		goto aa
	}
	D = base.B2i32(l < 0)
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	o = l
	F = f
	G = D
ad:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 2) != 0 {
		goto ae
	}
	K = F
af:
	cG = m.G1
	if cG == 0 {
		goto ag
	}
	L = c
ah:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto ai
	}
aj:
	ag = L
	ah = o
	O = K
	ai = G
e:
	dd = m.G1
	if dd == 0 {
		goto ak
	}
	aS = ag
	aT = ah
	aU = O
	aV = ai
	goto v
Y:
	m.StepsLeft = b - 1
	bW = Fn1128(m, c, e)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bX = m.G1
	if bX == aB {
		p = c
		q = e
		r = f
		s = k
		t = aB
		goto a
	}
	l = bW
	goto Z
aa:
	D = k
	goto ab
ac:
	if D != 0 {
		ag = c
		ah = l
		O = f
		ai = D
		goto e
	}
	V = l << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(V+b0)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if b1 == 1 {
		goto al
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+V)))
	n = aD + aC
	E = aD + b5
am:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if X < n {
		ag = c
		ah = n
		O = 2
		ai = E
		goto e
	}
	if E < X {
		goto an
	}
	Y = X
ao:
	aE = W + 16
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if b6&32 != 0 {
		goto ap
	}
	aF = aE
aq:
	o = Y - n
	F = aF + n
	G = Y
	goto ad
al:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+V)))
	n = aC
	E = b3
	goto am
an:
	Y = E
	goto ao
ap:
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = b7
	goto aq
ae:
	Z = 0
	b9 = m.G1
	if b9 == 2 {
		goto ar
	}
	I = F
	aa = o
	aG = Z
	aH = Z
as:
	ci = m.G1
	if ci == 2 {
		goto at
	}
	aI = Z
au:
	cp = m.G1
	if cp == 0 {
		goto av
	}
	ab = aG
	ac = aH
aw:
	cs = m.G1
	aJ = 0
	if base.B2i32(cs == aJ)|base.B2i32(aI == aJ) != 0 {
		goto ax
	}
	aK = I
ay:
	cv = m.G1
	if cv == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cF = m.G1
	if cF == 1 {
		p = c
		q = o
		r = F
		s = G
		t = 2
		goto a
	}
	K = aL
	goto af
ar:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	cf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = ce
	aa = cf
	aG = ch
	aH = cg
	goto as
aA:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ab
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	aL = 0
	goto f
at:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aI = co
	goto au
av:
	cq = *(*int32)(unsafe.Add(a, _consts[16]))
	cr = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = cr
	ac = cq
	goto aw
ax:
	m.StepsLeft = b - 1
	ct = Fn7520(m, ab, I, aa, ac)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aA
	}
	aK = ct
	goto ay
az:
	aL = aK
	goto f
ag:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = cH
	goto ah
ai:
	cJ = m.G1
	if cJ == 2 {
		goto aB
	}
	ad = K
	N = L
aC:
	cQ = m.G1
	if cQ == 2 {
		goto aD
	}
	ae = 0
aE:
	cX = m.G1
	aN = 0
	if base.B2i32(cX == aN)|base.B2i32(ae == aN) != 0 {
		goto aF
	}
	af = N
aG:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ae == 1) != 0 {
		goto aH
	}
g:
	dc = m.G1
	if dc == 1 {
		p = L
		q = o
		r = K
		s = G
		t = 3
		goto a
	}
	goto aj
aB:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(aM)))
	cP = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ad = cO
	N = cP
	goto aC
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aQ
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ad
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	goto g
aD:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	ae = cW
	goto aE
aF:
	m.StepsLeft = b - 1
	cY = Fn3561(m, N)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aP = N
		aQ = 0
		goto h
	}
	af = cY
	goto aG
aH:
	m.StepsLeft = b - 1
	c1 = Fn3590(m, ad, af)
	a = m.M
	b = m.StepsLeft
	aO = 1
	c2 = m.G1
	if c2 == aO {
		aP = af
		aQ = aO
		goto h
	}
	goto g
ak:
	m.StepsLeft = b
	return O
w:
	df = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = df
	goto x
y:
	m.StepsLeft = b - 1
	Fn3986(m, aj, 16797766, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		p = aj
		q = aT
		r = aU
		s = aV
		t = 4
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6, a7, i, d, K int32
	var t, am, an, a8, a9, ba, bb, bc, bd, be, e, bf, bg, ao, c, w int32
	var bh, bi, f, bj, ap, bk, bl, j, bm, x, bn, bo, aq, bp, g, bq int32
	var br, bs, ar, L, as, bt, bu, y, bv, at, bw, N, bx, by, bz, bA int32
	var bB, k, bC, bD, bE, bF, bG, bH, O, P, Q, z, au, av, bI, bJ int32
	var bK, bL, bM, bN, bO, aw, bP, bQ, R, ax, S, T, bR, ay, bS, bT int32
	var az, bU, bV, bW, bX, bY, bZ, b0, l, b1, b2, b3, aA, b4, aB, U int32
	var b5, A, V, W, X, b6, aC, b7, b8, aD, B, Y, Z, b9, ca, C int32
	var cb, D, cc, cd, ce, cf, cg, E, ch, ci, cj, ck, F, aa, aE, ab int32
	var cl, cm, cn, co, cp, cq, cr, ac, cs, ct, aF, G, cu, aG, cv, cw int32
	var H, cx, ad, cy, ae, cz, cA, af, ag, ah, cB, cC, aH, cD, cE, cF int32
	var aI, aJ, aK, aL, cG, cH, cI, cJ, cK, cL, I, cM, cN, cO, aM, cP int32
	var aN, cQ, cR, ai, cS, aj, cT, cU, cV, cW, cX, aO, cY, cZ, u, aP int32
	var c0, c1, c2, c3, c4, c5, c6, ak, c7, c8, aQ, v, aR, c9, da, aS int32
	var db, dc, dd, de, al, df, aT, dg, dh, aU, aV, di, dj, dk, dl, dm int32
	var dn, aW, do, dp, dq, dr, ds, n, o, p, q, r, dt, du, dv, dw int32
	var dx, dy, s, dz, dA, dB int32
	_ = cC
	J = 0
	aX = m.G1
	if aX == 2 {
		goto g
	}
	i = l0
	d = l1
	K = l2
	t = l3
	am = J
	an = J
h:
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	e = J
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	c = am
	w = an
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	f = w
n:
	bj = m.G1
	ap = 0
	if base.B2i32(bj == ap)|base.B2i32(e == ap) != 0 {
		goto o
	}
	j = t
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	x = i
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	g = x
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
	y = d
v:
	bv = m.G1
	if y != 0 {
		goto w
	}
	at = 1
x:
	if at != 0 {
		goto y
	}
	U = g
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	A = U
	V = y
	W = j
	X = f
B:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
	aD = A
	B = V
	Y = W
	Z = X
F:
	b9 = m.G1
	if b9 == 0 {
		goto G
	}
	C = aD
H:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	aN = C
J:
	cQ = m.G1
	if cQ == 0 {
		goto K
	}
	ai = aN
L:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	ds = m.G1
	if ds == 0 {
		goto O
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
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = a2
	d = a7
	K = a3
	t = a4
	am = a5
	an = a6
	goto h
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = r
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = q
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 24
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
	e = be
	goto j
k:
	bg = m.G0
	ao = bg - 16
	m.G0 = ao
	c = ao
	w = base.B2i32(i <= 0)
	goto l
m:
	if w != 0 {
		A = i
		V = d
		W = t
		X = w
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	f = bi
	goto n
o:
	m.StepsLeft = b - 1
	bk = Fn5062(m, f, t)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		n = i
		o = d
		p = t
		q = f
		r = 0
		goto a
	}
	j = bk
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	x = c + 12
	goto r
s:
	m.StepsLeft = b - 1
	bo = Fn4141(m, 934, c, x)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bp = m.G1
	if bp == aq {
		n = x
		o = d
		p = j
		q = f
		r = aq
		goto a
	}
	g = bo
	goto t
u:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br != 0 {
		aD = g
		B = d
		Y = j
		Z = f
		goto F
	}
	bs = m.G0
	ar = 16
	L = bs - ar
	m.G0 = L
	as = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = as
	bt = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bu = Fn8581(m, bt)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + ar
	y = base.B2i32(base.B2i32(bu != 0) == 0)
	goto v
w:
	at = bv
	goto x
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
	aB = g
Q:
	U = aB
	goto z
P:
	N = 0
	bx = m.G1
	if bx == 2 {
		goto R
	}
	O = 373
	P = g
	Q = 919
	z = g
	au = N
	av = N
S:
	bI = m.G1
	if bI == 2 {
		goto T
	}
	aw = N
U:
	bP = m.G1
	if bP == 0 {
		goto V
	}
	S = au
	T = av
W:
	bR = m.G1
	ay = 0
	if base.B2i32(bR == ay)|base.B2i32(aw == ay) != 0 {
		goto X
	}
	az = z
Y:
	bU = m.G1
	if bU == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		n = g
		o = y
		p = j
		q = f
		r = 2
		goto a
	}
	aB = aA
	goto Q
R:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	O = bC
	P = bD
	Q = bE
	z = bF
	au = bH
	av = bG
	goto S
aa:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = S
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 24
	aA = 0
	goto c
T:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aw = bO
	goto U
V:
	bQ = m.G0
	R = bQ - 16
	m.G0 = R
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ax
	S = ax
	T = R
	goto W
X:
	m.StepsLeft = b - 1
	bS = Fn4142(m, S, O, P, Q, z)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto aa
	}
	az = bS
	goto Y
Z:
	m.G0 = T + 16
	aA = az
	goto c
A:
	m.G0 = c + 16
	m.StepsLeft = b
	return U
C:
	aC = 1
	m.StepsLeft = b - 1
	Fn8594(m, A, aC, -1)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == aC {
		n = A
		o = V
		p = W
		q = X
		r = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ca
	goto H
I:
	D = 0
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	F = C
	aa = D
	aE = D
	ab = D
ac:
	cl = m.G1
	if cl == 2 {
		goto ad
	}
	ac = D
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
	G = aE
ag:
	cu = m.G1
	aG = 0
	if base.B2i32(cu == aG)|base.B2i32(ac == aG) != 0 {
		goto ah
	}
	H = F
ai:
	cx = m.G1
	if cx != 0 {
		goto aj
	}
	ad = base.B2i32(H == 0)
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
	af = H
	ag = ad
	ah = ab
am:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ac == 1) != 0 {
		goto an
	}
ao:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
b:
	cF = m.G1
	if cF == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cP = m.G1
	if cP == 1 {
		n = C
		o = B
		p = Y
		q = Z
		r = 4
		goto a
	}
	aN = aM
	goto J
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	ci = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = ch
	aa = ck
	aE = ci
	ab = cj
	goto ac
e:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aL
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aK
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	aM = 0
	goto d
ad:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	ac = cr
	goto ae
af:
	ct = m.G0
	aF = ct - 16
	m.G0 = aF
	G = aF
	goto ag
ah:
	m.StepsLeft = b - 1
	cv = Fn5050(m, F)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aI = F
		aJ = aa
		aK = ab
		aL = 0
		goto e
	}
	H = cv
	goto ai
aj:
	ad = aa
	goto ak
al:
	if ad != 0 {
		goto b
	}
	ae = H + 16
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cz == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6526(m)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ae
	ag = cA
	ah = G + 12
	goto am
an:
	m.StepsLeft = b - 1
	cC = Fn6529(m, ag, ah)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cD = m.G1
	if cD == aH {
		aI = af
		aJ = ag
		aK = ah
		aL = aH
		goto e
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	goto b
aq:
	m.G0 = G + 16
	aM = 2
	goto d
K:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = cR
	goto L
M:
	aj = 0
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	u = ai
	aP = aj
as:
	c0 = m.G1
	if c0 == 2 {
		goto at
	}
	ak = aj
au:
	c7 = m.G1
	if c7 == 0 {
		goto av
	}
	v = aP
	aR = aj
aw:
	c9 = m.G1
	if c9 == 0 {
		goto ax
	}
ay:
	da = m.G1
	aS = 0
	if base.B2i32(da == aS)|base.B2i32(ak == aS) != 0 {
		goto az
	}
aA:
	dc = m.G1
	if dc == 0 {
		goto aB
	}
aC:
	dd = m.G1
	if dd == 0 {
		goto aD
	}
	al = v
aE:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(ak == 1) != 0 {
		goto aF
	}
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
aI:
	dr = m.G1
	if dr == 1 {
		n = ai
		o = B
		p = Y
		q = Z
		r = 5
		goto a
	}
	goto N
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aO)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	u = cY
	aP = cZ
	goto as
f:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aV
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = u
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 8
	goto aI
at:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ak = c6
	goto au
av:
	c8 = m.G0
	aQ = c8 - 16
	m.G0 = aQ
	v = aQ
	aR = base.B2i32(4294967287 < uint32(u-9))
	goto aw
ax:
	if aR != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4006(m, 16905017, v)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		aU = v
		aV = 0
		goto f
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	de = Fn4120(m)
	a = m.M
	b = m.StepsLeft
	al = de
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4135(m, al, u)
	a = m.M
	b = m.StepsLeft
	aT = 1
	dg = m.G1
	if dg == aT {
		aU = al
		aV = aT
		goto f
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1431(m *base.Module, l0 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[17]))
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
	be = Fn8478(m, y, L, 2)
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
	ae = 17923492
V:
	z = base.B2i32(c == 0)
	d = ae
	goto n
U:
	ae = 17923428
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
	Fn4012(m, n, d)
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
	bT = *(*int32)(unsafe.Add(a, _consts[18]))
	H = bT
	goto ai
aj:
	U = 1
	m.StepsLeft = b - 1
	bV = Fn3245(m, H, U, U)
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
	Fn4013(m, j, J)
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
	cg = *(*int32)(unsafe.Add(a, _consts[4]))
	W = cg
	goto I
J:
	m.StepsLeft = b - 1
	Fn3986(m, W, 16797859, 0)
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
func Fn1629(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aJ, aK, aL, aM, aN, w, aO, aP, aQ, aR, c, o, ah, p, aS int32
	var aT, aU, aV, aW, aX, aY, e, aZ, l, a0, a1, ai, aj, R, f, q int32
	var a2, x, S, T, a3, ak, a4, a5, al, a6, am, a7, n, a8, a9, U int32
	var y, z, ba, A, bb, bc, bd, be, bf, B, bg, bh, bi, bj, d, an int32
	var ao, C, bk, bl, bm, bn, bo, bp, bq, D, br, bs, E, r, bt, ap int32
	var V, bu, aq, bv, bw, W, bx, by, ar, bz, F, bA, as, bB, bC, bD int32
	var bE, bF, bG, bH, bI, X, Y, Z, bJ, bK, bL, bM, bN, bO, G, bP int32
	var bQ, bR, at, bS, bT, s, t, u, bU, bV, bW, H, I, J, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, K, b5, b6, b7, b8, b9, ca, cb, aa, cc int32
	var au, cd, ce, L, cf, cg, av, ch, aw, ci, ax, ay, cj, ck, cl, cm int32
	var cn, az, co, cp, cq, cr, cs, aA, ct, N, cu, cv, cw, ab, ac, ad int32
	var ae, cx, cy, cz, cA, cB, cC, cD, cE, O, cF, cG, cH, cI, cJ, cK int32
	var cL, af, cM, aB, cN, cO, P, cP, cQ, aC, cR, aD, cS, aE, aF, cT int32
	var cU, cV, cW, cX, aG, cY, cZ, c0, c1, c2, aH, c3, ag, c4, c5, c6 int32
	var g, h, i, j, k, c7, c8, c9, da, db, dc, Q, dd, de, df int32
	var dg, aI int64
	_ = bG
	v = 0
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	c = l0
	o = v
	ah = v
	p = v
k:
	aS = m.G1
	if aS == 2 {
		goto l
	}
	e = v
m:
	aZ = m.G1
	if aZ != 0 {
		goto n
	}
	l = base.B2i32(c == 0)
o:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	R = o
	f = l
	q = p
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	T = R
s:
	a3 = m.G1
	ak = 0
	if base.B2i32(a3 == ak)|base.B2i32(e == ak) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	al = T
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	y = al
	z = q
y:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
	s = y
	t = f
	u = z
b:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	H = s
	I = t
	J = u
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	N = c
H:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	cw = m.G1
	if cw == 0 {
		goto K
	}
	ab = N
	ac = H
	ad = I
	ae = J
L:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	ag = ab
N:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
P:
	c6 = m.G1
	if c6 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = aO
	o = aR
	ah = aP
	p = aQ
	goto k
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = k
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = j
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	m.StepsLeft = b
	return 0
l:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	e = aY
	goto m
n:
	l = ah
	goto o
p:
	if l != 0 {
		s = o
		t = l
		u = p
		goto b
	}
	if c&3 != 0 {
		s = o
		t = l
		u = p
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&31 != 12 {
		s = o
		t = l
		u = p
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = ai & -2
	R = aj
	f = aj
	q = ai
	goto q
r:
	x = R
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17923944 {
		al = x
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if S != 0 {
		x = S
		goto R
	}
	T = S
	goto s
t:
	m.StepsLeft = b - 1
	Fn4012(m, f, 17923944)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		g = c
		h = T
		i = f
		j = q
		k = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	am = c + 20
	if q&1 == 0 {
		goto S
	}
	n = am
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+52)))
	if a9&2 != 0 {
		H = n
		I = f
		J = q
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if U == 0 {
		ab = c
		ac = n
		ad = f
		ae = U
		goto L
	}
	y = n
	z = U
	goto y
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	n = a7
	goto T
z:
	A = 0
	bb = m.G1
	if bb == 2 {
		goto U
	}
	d = z
	an = A
	ao = A
	C = A
V:
	bk = m.G1
	if bk == 2 {
		goto W
	}
	D = A
X:
	br = m.G1
	if br == 0 {
		goto Y
	}
	E = an
	r = ao
Z:
	bt = m.G1
	if E != 0 {
		goto aa
	}
	ap = 1
ab:
	V = 0
	bu = m.G1
	if base.B2i32(bu == V)|base.B2i32(D == V) != 0 {
		goto ac
	}
	aq = V
ad:
	if aq != 0 {
		goto ae
	}
af:
	bw = m.G1
	if bw != 0 {
		goto ag
	}
	W = 0
ah:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(D == 1) != 0 {
		goto ai
	}
	F = C
aj:
	bA = m.G1
	if bA == 0 {
		goto ak
	}
al:
	bD = m.G1
	if bD|F == 0 {
		goto am
	}
an:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(D == 2) != 0 {
		goto ao
	}
e:
	bI = m.G1
	if bI == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 1
	bS = m.G1
	if bS == at {
		g = c
		h = y
		i = f
		j = z
		k = at
		goto a
	}
	goto A
U:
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
	an = bj
	ao = bh
	C = bi
	goto V
d:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = Z
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Y
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	goto c
W:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	D = bq
	goto X
Y:
	if d == 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = *(*int64)(unsafe.Add(a, uint32(d)+136))
	E = base.B2i32(dg <= 0)
	r = bs
	goto Z
aa:
	ap = bt
	goto ab
ac:
	aq = ap
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1715(m, r, d)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		X = E
		Y = C
		Z = 0
		goto d
	}
	goto af
ag:
	W = E
	goto ah
ai:
	m.StepsLeft = b - 1
	by = Fn1716(m, d)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bz = m.G1
	if bz == ar {
		X = W
		Y = C
		Z = ar
		goto d
	}
	F = by
	goto aj
ak:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = as
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+151)) = uint8(bB)
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aI
	bC = 65282
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(bC)
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = as
	goto al
am:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if bE == 0 {
		goto e
	}
	goto an
ao:
	m.StepsLeft = b - 1
	bG = Fn1717(m, r, F)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		X = W
		Y = F
		Z = 2
		goto d
	}
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	m.StepsLeft = b
	return c
C:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16793025)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = c
		h = s
		i = t
		j = u
		k = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bY = m.G1
	if bY == 2 {
		goto ap
	}
	K = 16839077
aq:
	b5 = m.G1
	if b5 == 2 {
		goto ar
	}
	aa = 0
as:
	cc = m.G1
	au = 0
	if base.B2i32(cc == au)|base.B2i32(aa == au) != 0 {
		goto at
	}
	L = K
au:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(aa == 1) != 0 {
		goto av
	}
	aw = L
aw:
	ci = m.G1
	if ci == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ct = m.G1
	if ct == 1 {
		g = c
		h = H
		i = I
		j = J
		k = 3
		goto a
	}
	N = aA
	goto H
ap:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	K = b4
	goto aq
g:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ay
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + az
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ax
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + az
	aA = 0
	goto f
ar:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aa = cb
	goto as
at:
	m.StepsLeft = b - 1
	cd = Fn7540(m, K)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		ax = K
		ay = 0
		goto g
	}
	L = cd
	goto au
av:
	m.StepsLeft = b - 1
	cg = Fn8428(m, L)
	a = m.M
	b = m.StepsLeft
	av = 1
	ch = m.G1
	if ch == av {
		ax = L
		ay = av
		goto g
	}
	aw = cg
	goto aw
ax:
	aA = aw
	goto f
I:
	m.StepsLeft = b - 1
	Fn3986(m, N, 16873466, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		g = N
		h = H
		i = I
		j = J
		k = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cy = m.G1
	if cy == 2 {
		goto ay
	}
	O = 16839077
az:
	cF = m.G1
	if cF == 2 {
		goto aA
	}
	af = 0
aB:
	cM = m.G1
	aB = 0
	if base.B2i32(cM == aB)|base.B2i32(af == aB) != 0 {
		goto aC
	}
	P = O
aD:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(af == 1) != 0 {
		goto aE
	}
	aD = P
aF:
	cS = m.G1
	if cS == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c3 = m.G1
	if c3 == 1 {
		g = ab
		h = ac
		i = ad
		j = ae
		k = 5
		goto a
	}
	ag = aH
	goto N
ay:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	O = cE
	goto az
i:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aF
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + aG
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aE
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + aG
	aH = 0
	goto h
aA:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	af = cL
	goto aB
aC:
	m.StepsLeft = b - 1
	cN = Fn7540(m, O)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		aE = O
		aF = 0
		goto i
	}
	P = cN
	goto aD
aE:
	m.StepsLeft = b - 1
	cQ = Fn8428(m, P)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cR = m.G1
	if cR == aC {
		aE = P
		aF = aC
		goto i
	}
	aD = cQ
	goto aF
aG:
	aH = aD
	goto h
O:
	m.StepsLeft = b - 1
	Fn3986(m, ag, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		g = ag
		h = ac
		i = ad
		j = ae
		k = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1714(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, S, T, U, V, W, l, X, Y, Z, aa, d, z, A, B, ab int32
	var ac, ad, ae, af, ag, ah, e, ai, aj, ak, al, n, c, o, am, an int32
	var ao, ap, C, p, D, E, w, aq, F, ar, as, at, g, au, G, av int32
	var aw, H, ax, h, ay, q, az, aA, r, aB, I, aC, aD, J, K, L int32
	var aE, N, s, t, aF, O, aG, aH, aI, aJ, aK, P, x, aL, aM, y int32
	var aN, u, Q, R, aO, aP, aQ, aR, aS, aT, i, j, k, aU, aV, aW int32
	var aX, aY, aZ, v, a0, a1, a2 int32
	f = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	d = l0
	z = f
	A = f
	B = f
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	e = f
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	n = z
	c = A
	o = B
h:
	am = m.G1
	an = m.G1
	if an != 0 {
		goto i
	}
	if n != 0 {
		P = d
		x = n
		goto j
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	ap = ao + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(ap)
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	p = C
	D = base.B2i32(C == 0)
k:
	if D != 0 {
		goto l
	}
	E = 1
m:
	w = 0
	aq = m.G1
	if base.B2i32(aq == w)|base.B2i32(e == w) != 0 {
		goto n
	}
	F = w
o:
	if F != 0 {
		goto p
	}
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	g = p
s:
	au = m.G1
	if g != 0 {
		goto t
	}
	G = 1
u:
	if G != 0 {
		goto v
	}
	q = g
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	r = d
y:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	J = r
A:
	K = J
	L = q
B:
	aE = m.G1
	if aE == 0 {
		goto C
	}
	s = K
	t = L
D:
	aF = m.G1
	if t != 0 {
		goto E
	}
	O = 1
F:
	if O != 0 {
		goto G
	}
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
	P = s
	x = t
j:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto J
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if y == 0 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	u = y
	Q = base.B2i32(aN&144 == 0)
K:
	if Q != 0 {
		goto L
	}
	R = 1
M:
	if R != 0 {
		goto N
	}
O:
	aR = m.G1
	if aR == 0 {
		goto P
	}
b:
	aT = m.G1
	if aT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = X
	z = Y
	A = Z
	B = aa
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = k
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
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
	e = ah
	goto f
g:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+124))
	n = base.B2i32(al == 0)
	c = ak
	o = aj
	goto h
i:
	p = n
	D = f
	goto k
l:
	E = am
	goto m
n:
	F = E
	goto o
p:
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		i = d
		j = p
		k = 0
		goto a
	}
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(c)+312))
	g = at
	goto s
t:
	G = au
	goto u
v:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 1) != 0 {
		goto R
	}
	h = g
S:
	ay = m.G1
	if ay == 0 {
		goto T
	}
U:
	q = h
	goto w
R:
	m.StepsLeft = b - 1
	aw = Fn1732(m, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	ax = m.G1
	if ax == H {
		i = d
		j = g
		k = H
		goto a
	}
	h = aw
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = h
	if h == 0 {
		K = d
		L = h
		goto B
	}
	goto U
x:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+124))
	r = aA
	goto y
z:
	I = 1
	m.StepsLeft = b - 1
	aC = Fn1722(m, q, r, -1, I, -1)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == I {
		i = r
		j = q
		k = 2
		goto a
	}
	J = aC
	goto A
C:
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	s = N
	t = base.B2i32(N == 0)
	goto D
E:
	O = aF
	goto F
G:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
W:
	goto H
V:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		i = s
		j = t
		k = 3
		goto a
	}
	goto W
I:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	aK = aJ - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(aK)
	goto b
J:
	u = P
	Q = x
	goto K
L:
	R = aL
	goto M
N:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	aQ = m.G1
	if aQ == 0 {
		goto b
	}
	goto O
X:
	m.StepsLeft = b - 1
	Fn1723(m, u)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		i = u
		j = x
		k = 4
		goto a
	}
	goto Y
P:
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(aS)
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	m.StepsLeft = b
	return o
}
func Fn1734(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, e, A, B, C int32
	var D, ai, aj, ak, al, am, an, ao, j, ap, E, u, F, aq, G, H int32
	var I, J, k, ar, K, as, b, d, l, n, at, au, av, L, aw, N int32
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
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(k)))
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
	Fn1656(m, b, d)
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
	aB = *(*int32)(unsafe.Add(a, _consts[21]))
	p = base.B2i32(aB == 0)
	goto x
y:
	if p != 0 {
		W = p
		w = h
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, _consts[22]))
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
	aI = 18697960
	S = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = S - v
	aJ = 18697996
	aK = *(*int32)(unsafe.Add(a, _consts[24]))
	T = aK - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = T
	U = T
	V = S
	goto D
F:
	aM = *(*int32)(unsafe.Add(a, _consts[25]))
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
func Fn1774(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, O, P, Q, R, S, x, T, U, V, c, D, k, W, X, Y int32
	var Z, aa, ab, ac, d, ad, ae, h, af, E, l, n, ag, F, y, ah int32
	var G, ai, aj, ak, H, al, I, am, q, J, o, r, an, ao, ap, aq int32
	var ar, K, p, as, z, A, at, L, au, av, B, aw, ax, ay, s, t int32
	var az, aA, aB, aC, aD, aE, aF, u, v, aG, N, aH, aI, aJ, i, j int32
	var aK, aL, e, f, g, aM, aN, aO, aP, aQ, aR, C, aS, aT, aU int32
	_ = aH
	w = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	c = l0
	D = w
	k = w
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	d = w
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	h = D
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	l = h
	n = k
k:
	ag = m.G1
	if n != 0 {
		goto l
	}
	F = 1
m:
	y = 0
	ah = m.G1
	if base.B2i32(ah == y)|base.B2i32(d == y) != 0 {
		goto n
	}
	G = y
o:
	if G != 0 {
		goto p
	}
q:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	I = l
s:
	am = m.G1
	if am == 0 {
		goto t
	}
	o = I
	r = n
u:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
w:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
y:
	ar = m.G1
	if ar == 0 {
		goto z
	}
	K = o
	p = r
A:
	as = m.G1
	if as == 0 {
		goto B
	}
	A = K
C:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
	B = A
E:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 5) != 0 {
		goto F
	}
G:
	ay = m.G1
	if ay == 0 {
		goto H
	}
	s = B
	t = p
I:
	az = m.G1
	if az == 0 {
		goto J
	}
	u = s
	v = t
K:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(d == 6) != 0 {
		goto L
	}
M:
	aJ = m.G1
	if aJ == 0 {
		goto N
	}
O:
	i = u
	j = v
b:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(d == 7) != 0 {
		goto P
	}
c:
	m.StepsLeft = b
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	V = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = T
	D = V
	k = U
	goto e
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = g
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = f
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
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
	d = ac
	goto g
h:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	h = ae
	goto i
j:
	switch h {
	case 0:
		i = h
		j = k
		goto b
	case 1:
		K = h
		p = k
		goto A
	default:
	case 6:
		s = h
		t = k
		goto I
	}
	E = *(*int32)(unsafe.Add(a, _consts[19]))
	l = E
	n = base.B2i32(E == 0)
	goto k
l:
	F = ag
	goto m
n:
	G = F
	goto o
p:
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		e = l
		f = n
		g = 0
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	ak = Fn1770(m, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	al = m.G1
	if al == H {
		e = l
		f = n
		g = H
		goto a
	}
	I = ak
	goto s
t:
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	J = base.B2i32(q == 0)
	if q == 0 {
		i = q
		j = J
		goto b
	}
	o = q
	r = J
	goto u
v:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		e = o
		f = r
		g = 2
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn1963(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		e = o
		f = r
		g = 3
		goto a
	}
	goto y
z:
	m.StepsLeft = b
	return
B:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z != 0 {
		i = z
		j = p
		goto b
	}
	A = z
	goto C
D:
	L = 0
	m.StepsLeft = b - 1
	au = Fn1763(m, c, L, L)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		e = A
		f = p
		g = 4
		goto a
	}
	B = au
	goto E
F:
	m.StepsLeft = b - 1
	Fn1963(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		e = B
		f = p
		g = 5
		goto a
	}
	goto G
H:
	m.StepsLeft = b
	return
J:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aA != 4 {
		i = s
		j = t
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		i = s
		j = t
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	aF = 1024
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(aF)
	u = aD
	v = aE
	goto K
L:
	N = 1
	m.StepsLeft = b - 1
	aH = Fn1961(m, c, N)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == N {
		e = u
		f = v
		g = 6
		goto a
	}
	goto M
N:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	goto O
P:
	m.StepsLeft = b - 1
	Fn1963(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		e = i
		f = j
		g = 7
		goto a
	}
	goto c
	goto c
}
func Fn1870(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aa, ab, ac, ad, ae, l, af, ag, ah, e, f, G, ai, aj, ak int32
	var al, am, an, ao, h, ap, aq, H, i, I, J, ar, K, as, at, n int32
	var au, L, N, av, aw, j, ax, O, ay, az, P, aA, o, aB, Q, R int32
	var aC, S, T, A, B, aD, aE, aF, p, aG, U, C, aH, q, c, aI int32
	var aJ, aK, aL, V, aM, W, D, E, r, aN, aO, aP, X, Y, k, aQ int32
	var Z, g, aR, s, t, u, v, aS, aT, aU, aV, aW, aX, w, aY, aZ int32
	var a0 int32
	var a1, d, x, F, y int64
	z = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	e = l0
	d = l1
	f = l2
	G = z
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	h = z
g:
	ap = m.G1
	aq = m.G1
	if aq != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	i = H
	I = base.B2i32(H == 0)
i:
	if I != 0 {
		goto j
	}
	J = 1
k:
	if J != 0 {
		goto l
	}
	N = i
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	j = N
o:
	ax = m.G1
	if j != 0 {
		goto p
	}
	O = 1
q:
	if O != 0 {
		goto r
	}
	R = j
s:
	aC = m.G1
	if aC == 0 {
		goto t
	}
	x = d
	B = R
u:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	p = B
w:
	aG = m.G1
	if p != 0 {
		goto x
	}
	U = 1
y:
	if U == 0 {
		g = p
		goto a
	}
	F = x
	C = p
c:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	D = e
	E = f
	r = C
A:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
E:
	g = r
a:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = af
	d = a1
	f = ag
	G = ah
	goto e
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = v
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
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
	h = ao
	goto g
h:
	i = G
	I = z
	goto i
j:
	J = ap
	goto k
l:
	ar = m.G1
	K = 0
	if base.B2i32(ar == K)|base.B2i32(h == K) != 0 {
		goto G
	}
	n = i
H:
	au = m.G1
	if n != 0 {
		goto I
	}
	L = 1
J:
	if L == 0 {
		F = d
		C = n
		goto c
	}
	N = n
	goto m
G:
	m.StepsLeft = b - 1
	as = m.T0[i].(func(*base.Module, int32) int32)(m, 700)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		s = e
		y = d
		t = f
		u = i
		v = 0
		goto b
	}
	n = as
	goto H
I:
	L = au
	goto J
n:
	aw = *(*int32)(unsafe.Add(a, _consts[27]))
	j = aw
	goto o
p:
	O = ax
	goto q
r:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
	o = j
L:
	aB = m.G1
	if o != 0 {
		goto M
	}
	Q = 1
N:
	if Q == 0 {
		F = d
		C = o
		goto c
	}
	R = o
	goto s
K:
	m.StepsLeft = b - 1
	az = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	P = 1
	aA = m.G1
	if aA == P {
		s = e
		y = d
		t = f
		u = j
		v = P
		goto b
	}
	o = az
	goto L
M:
	Q = aB
	goto N
t:
	S = base.I32_wrap_i64(d)
	T = 0
	if T < S {
		goto O
	}
	A = T
P:
	x = base.I64_extend_i32_u(A)
	B = A
	goto u
O:
	A = S
	goto P
v:
	m.StepsLeft = b - 1
	aE = Fn1665(m, e, x)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		s = e
		y = x
		t = f
		u = B
		v = 2
		goto b
	}
	p = aE
	goto w
x:
	U = aG
	goto y
z:
	q = 0
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if aI != 0 {
		g = q
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if aJ != 0 {
		g = q
		goto a
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < aL {
		goto Q
	}
R:
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(V)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = aM + 1
	W = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if W == V {
		g = q
		goto a
	}
	D = W
	E = c
	r = q
	goto A
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto R
B:
	m.StepsLeft = b - 1
	Fn1718(m, D, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		s = D
		y = F
		t = E
		u = r
		v = 3
		goto b
	}
	goto C
D:
	X = *(*int32)(unsafe.Add(a, uint32(E)+288))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 7
	Y = *(*int32)(unsafe.Add(a, uint32(X)+164))
	if Y == 0 {
		g = r
		goto a
	}
	k = Y
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 7
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = aQ + 1
	Z = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if Z != 0 {
		k = Z
		goto S
	}
	goto E
F:
	m.StepsLeft = b
	return g
}
func Fn1923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, ao, g, z int32
	var A, B, C, D, E, ap, aq, ar, as, at, au, av, t, j, f, F int32
	var G, H, I, aw, ax, k, l, u, n, ay, J, K, az, aA, aB, aC int32
	var o, aD, aE, L, aF, c, aG, v, w, aH, aI, aJ, N, O, P, aK int32
	var aL, Q, R, p, q, aM, r, x, aN, S, T, aO, U, V, aP, aQ int32
	var W, X, aR, aS, aT, aU, aV, aW, e, aX, aY, aZ int32
	var a0, a1, Y, Z, s, aa, y, a2, i, ab, ac int64
	h = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	g = l0
	z = l1
	A = l2
	Y = l3
	B = h
	C = h
	D = h
	E = h
	Z = 0
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	t = h
f:
	j = z
	f = A
	s = Y
	F = B
	G = C
	H = D
	I = E
	aa = Z
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = m.G1
	if aw == 0 {
		goto h
	}
	k = H
	l = I
i:
	u = F
	n = G
	y = aa
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	J = 0
	if base.B2i32(ay == J)|base.B2i32(t == J) != 0 {
		goto k
	}
	i = y
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	o = u
n:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(t == 1) != 0 {
		goto o
	}
	c = o
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	w = n
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	O = c
	P = w
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	Q = O
	R = P
v:
	p = Q
	q = R
w:
	aM = m.G1
	if aM == 0 {
		goto x
	}
	r = p
	x = q
a:
	aN = m.G1
	if aN == 0 {
		goto y
	}
	S = r
	T = x
z:
	aO = m.G1
	if aO != 0 {
		goto A
	}
	if T != 51 {
		goto B
	}
	U = g + 20
C:
	V = U
D:
	aP = m.G1
	if aP == 0 {
		goto E
	}
B:
	aQ = m.G1
	if aQ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 44
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	an = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ai
	z = ao
	A = aj
	Y = a0
	B = ak
	C = al
	D = am
	E = an
	Z = a1
	goto d
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = X
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = l
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 44
	m.StepsLeft = b
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	t = av
	goto f
h:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = ax
	l = f & 131071
	goto i
k:
	K = 0
	m.StepsLeft = b - 1
	a2 = Fn9694(m, k, s, K)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		W = u
		ac = y
		X = K
		goto b
	}
	i = a2
	goto l
m:
	aB = base.B2i32(i < 0)
	if i < 0 {
		O = aB
		P = n
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, _consts[28]))
	o = aC
	goto n
o:
	m.StepsLeft = b - 1
	aE = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, k, j, l)
	a = m.M
	b = m.StepsLeft
	L = 1
	aF = m.G1
	if aF == L {
		W = o
		ac = i
		X = L
		goto b
	}
	c = aE
	goto p
q:
	v = *(*int32)(unsafe.Add(a, _consts[29]))
	if base.B2i32(v == 27)&base.B2i32(c < 0) != 0 {
		u = c
		n = v
		y = i
		goto j
	}
	w = v
	goto r
s:
	aI = base.B2i32(c < 0)
	if c < 0 {
		p = c
		q = w
		goto w
	}
	aJ = base.B2i32(f <= c)
	if f <= c {
		r = c
		x = aJ
		goto a
	}
	N = base.B2i32(c == 0)
	if c == 0 {
		r = c
		x = N
		goto a
	}
	ab = base.I64_extend_i32_u(c)
	j = j + c
	f = f - c
	s = ab + s
	F = c
	G = N
	H = aI
	I = l
	aa = ab
	goto g
u:
	aL = *(*int32)(unsafe.Add(a, _consts[29]))
	Q = -1
	R = aL
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	if p < f {
		S = p
		T = q
		goto z
	}
	m.StepsLeft = b
	return 0
y:
	if r < f {
		V = g + 20
		goto D
	}
	m.StepsLeft = b
	return 0
A:
	U = S
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	m.StepsLeft = b
	return 13
F:
	m.StepsLeft = b
	return 778
}
func Fn2072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, aR, aS, aT, aU, aV, p, aW, aX, aY, aZ, f, O, P, Q, a0 int32
	var a1, a2, a3, a4, a5, a6, R, a7, a8, l, S, T, a9, U, w, V int32
	var ba, x, bb, W, X, Y, Z, aa, ab, j, ac, y, z, bc, ad, A int32
	var b, q, r, n, d, ae, B, af, bd, C, be, ag, ah, ai, aj, ak int32
	var al, k, am, D, E, bf, g, an, bg, bh, ao, c, ap, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, aq, bs, ar, bt, bu, bv, bw, as, at int32
	var au, bx, F, by, bz, av, aw, bA, G, s, H, ax, I, J, t, ay int32
	var bB, bC, bD, az, aA, bE, u, aB, aC, bF, aD, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, v, bR, bS, bT int32
	var aE, K, aF, aG, aH, aI, aJ, bU, h, aK, L, aL, aM, aN, aO, aP int64
	var bV, i, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, N, aQ int64
	o = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	f = l2
	O = o
	P = o
	Q = o
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	R = o
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	ax = l1
	I = O
	J = P
	t = Q
	ay = o
m:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto n
	}
	if ax != 0 {
		goto d
	}
	if uint32(ay) <= uint32(l0) {
		goto d
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	if uint32(t&65535) < uint32(bD) {
		goto o
	}
	az = 0
p:
	aA = I + az
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aA+17))))
	u = aA
	aB = base.B2i32(bE&144 == 0)
q:
	if aB != 0 {
		goto r
	}
	aC = 1
s:
	if aC != 0 {
		goto t
	}
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
d:
	bK = m.G1
	if bK == 0 {
		goto w
	}
x:
	m.StepsLeft = e
	return
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aW
	O = aZ
	P = aX
	Q = aY
	goto i
y:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	m.StepsLeft = e
	return
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	R = a6
	goto k
l:
	a8 = m.G0
	l = a8 - 16
	m.G0 = l
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if S <= U {
		goto z
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	V = w & 255
	if 0 <= w {
		goto A
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= x {
		goto B
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	aE = base.I64_extend_i32_u(W) & 255
	if 0 <= W {
		h = aE
		j = l1
		goto b
	}
	K = 255
	X = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	aF = base.I64_extend_i32_u(w)&K<<14 ^ base.I64_extend_i32_u(x)&K<<7 ^ aE<<21 ^ base.I64_extend_i32_u(X)&K ^ 270548992
	if 0 <= X {
		h = aF
		j = l1 + 3
		goto b
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	aG = base.I64_extend_i32_u(Y)&255 ^ aF<<7 ^ 16384
	if 0 <= Y {
		h = aG
		j = l1 + 4
		goto b
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
	aH = base.I64_extend_i32_u(Z)&255 ^ aG<<7 ^ 16384
	if 0 <= Z {
		h = aH
		j = l1 + 5
		goto b
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
	aI = base.I64_extend_i32_u(aa)&255 ^ aH<<7 ^ 16384
	if 0 <= aa {
		h = aI
		j = l1 + 6
		goto b
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
	aJ = base.I64_extend_i32_u(ab)&255 ^ aI<<7 ^ 16384
	if 0 <= ab {
		h = aJ
		j = l1 + 7
		goto b
	}
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	h = bU | aJ<<8 ^ 32768
	j = l1 + 8
b:
	if 4294967296 <= uint64(h) {
		goto C
	}
	ac = base.I32_wrap_i64(h)
D:
	y = ac
	z = j - l1 + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = y
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ad = z & 255
	A = bc
E:
	b = a9
	q = 0
	r = ad
	n = A
F:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(A) <= uint32(r) {
		s = q
		H = n
		goto f
	}
	if uint32(l0) < uint32(n) {
		s = q
		H = n
		goto f
	}
	d = l1 + r
	ae = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= ae {
		goto G
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	af = B & 255
	if 0 <= B {
		goto H
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= C {
		goto I
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aK = base.I64_extend_i32_u(ag) & 255
	if 0 <= ag {
		i = aK
		k = d
		goto c
	}
	L = 255
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	aL = base.I64_extend_i32_u(B)&L<<14 ^ base.I64_extend_i32_u(C)&L<<7 ^ aK<<21 ^ base.I64_extend_i32_u(ah)&L ^ 270548992
	if 0 <= ah {
		i = aL
		k = d + 3
		goto c
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	aM = base.I64_extend_i32_u(ai)&255 ^ aL<<7 ^ 16384
	if 0 <= ai {
		i = aM
		k = d + 4
		goto c
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	aN = base.I64_extend_i32_u(aj)&255 ^ aM<<7 ^ 16384
	if 0 <= aj {
		i = aN
		k = d + 5
		goto c
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	aO = base.I64_extend_i32_u(ak)&255 ^ aN<<7 ^ 16384
	if 0 <= ak {
		i = aO
		k = d + 6
		goto c
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	aP = base.I64_extend_i32_u(al)&255 ^ aO<<7 ^ 16384
	if 0 <= al {
		i = aP
		k = d + 7
		goto c
	}
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = bV | aP<<8 ^ 32768
	k = d + 8
c:
	if 4294967296 <= uint64(i) {
		goto J
	}
	am = base.I32_wrap_i64(i)
K:
	D = am
	E = k - d + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = D
	bf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g = bf
	an = E & 255
L:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bh
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ao
	c = l1 + n
	switch g {
	case 0, 11:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8, 9:
		goto U
	case 10:
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	F = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(g-12) >> (uint(F) % 32))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(g&F<<(uint(F)%32))+uint32(_consts[30]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(by)
a:
	if 128 <= uint32(g) {
		goto W
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))))
	av = bz
X:
	aw = n + av
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	G = q + 1
	if uint32(G&65535) < uint32(bA) {
		b = b + 40
		q = G
		r = r + an
		n = aw
		goto F
	}
	s = G
	H = aw
f:
	ax = base.B2i32(s&65535 == 0)
	I = b
	J = l
	t = s
	ay = H
	goto m
z:
	ad = 1
	A = U
	goto E
A:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = ba&127<<7 | V
	z = 2
	goto e
B:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = x&255 | (V<<7&16256 | bb&127<<14)
	z = 3
	goto e
C:
	ac = -1
	goto D
G:
	g = ae
	an = 1
	goto L
H:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	D = bd&127<<7 | af
	E = 2
	goto g
I:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	D = C&255 | (af<<7&16256 | be&127<<14)
	E = 3
	goto g
J:
	am = -1
	goto K
U:
	bx = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bx)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(g - 8)
	goto a
T:
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	N = b9 + (ca<<48 | cb<<56 | cc<<40 | cd<<32 | ce<<24 | cf<<16 | cg<<8)
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	as = 8
	if N&4503599627370495 != 0 {
		goto Y
	}
	at = as
Z:
	aQ = 9218868437227405312
	if N&aQ != aQ {
		goto aa
	}
	au = at
ab:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(au)
	goto a
S:
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	bw = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(b))) = b1 + (b7<<48 | b8<<56 | b6<<40 | b5<<32 | b4<<24 | b3<<16 | b2<<8)
	goto a
R:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bv = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bv)
	*(*int64)(unsafe.Add(a, uint32(b))) = bX | (bZ<<16 | b0<<24 | bY<<8) | base.I64_extend_i32_u(bt|bu<<8)<<32
	goto a
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bs)
	ar = 16711935
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(base.I32_rotr(aq, int32(24))&ar | base.I32_rotr(aq&ar, int32(8)))
	goto a
P:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	br = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(br)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(bo | (bp<<8 | bq<<16))
	goto a
O:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	bn = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bn)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(bl | bm<<8)
	goto a
N:
	bW = int64(*(*int8)(unsafe.Add(a, uint32(c))))
	bk = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	goto a
M:
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bj)
	goto a
V:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bi = 1025
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	goto a
Y:
	at = 1
	goto Z
aa:
	au = as
	goto ab
W:
	av = int32(uint32(g-12) >> 1)
	goto X
n:
	u = I
	aB = l0
	goto q
o:
	az = -40
	goto p
r:
	aC = bB
	goto s
t:
	bF = m.G1
	aD = 0
	if base.B2i32(bF == aD)|base.B2i32(R == aD) != 0 {
		goto ac
	}
ad:
	bH = m.G1
	if bH == 0 {
		goto d
	}
	goto u
ac:
	m.StepsLeft = e - 1
	Fn1723(m, u)
	a = m.M
	e = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto y
	}
	goto ad
v:
	bJ = 1
	*(*uint16)(unsafe.Add(a, uint32(u+16))) = uint16(bJ)
	goto d
w:
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(t)
	m.G0 = J + 16
	goto x
}
func Fn2116(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Q, R, S, T, U, h, V, W, X, Y, d, c, A, v, Z int32
	var aa, ab, ac, ad, ae, af, e, ag, ah, i, ai, B, C, f, j, aj int32
	var D, ak, al, E, w, am, F, G, H, k, an, l, ao, ap, aq, ar int32
	var as, at, I, J, x, au, K, av, aw, g, ax, ay, n, az, aA, o int32
	var aB, aC, aD, y, aE, aF, aG, aH, aI, L, N, O, P, aJ, aK, z int32
	var aL, aM, p, q, r, s, aN, aO, aP, aQ, aR, aS, t, aT, aU, aV int32
	_, _ = aF, aH
	u = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	d = l0
	c = l1
	A = u
	v = u
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	e = u
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	i = A
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	B = i
	C = v
k:
	f = B
	j = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(e == D) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	F = f
	G = j
p:
	H = F
	k = G
q:
	an = m.G1
	if an != 0 {
		goto r
	}
	l = base.B2i32(d == 0)
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	x = l
u:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	g = x
c:
	ax = m.G1
	if ax == 0 {
		goto y
	}
	n = d
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	o = n
B:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	y = g
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
	N = o
F:
	O = N
	P = y
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
	z = O
I:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
b:
	m.StepsLeft = b
	return
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = V
	c = Y
	A = W
	v = X
	goto e
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = s
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	m.StepsLeft = b
	return
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	e = af
	goto g
h:
	if c == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	i = base.B2i32(ah <= 0)
	goto i
j:
	if i != 0 {
		H = i
		k = v
		goto q
	}
	B = c + 12
	C = 0
	goto k
m:
	m.StepsLeft = b - 1
	Fn2115(m, d, f)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		p = d
		q = f
		r = j
		s = 0
		goto a
	}
	goto n
o:
	E = f + 24
	w = j + 1
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if w < am {
		f = E
		j = w
		goto l
	}
	F = E
	G = w
	goto p
r:
	l = H
	goto s
t:
	if l != 0 {
		g = l
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ap) <= uint32(c) {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(aq) <= uint32(c) {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(as)) {
		at = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = at
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
K:
	I = *(*int32)(unsafe.Add(a, uint32(d)+552))
	J = base.B2i32(I == 0)
	if I == 0 {
		g = J
		goto c
	}
	x = J
	goto u
L:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
v:
	m.StepsLeft = b - 1
	Fn1656(m, d, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	av = m.G1
	if av == K {
		p = d
		q = x
		r = k
		s = K
		goto a
	}
	goto w
x:
	m.StepsLeft = b
	return
y:
	ay = *(*int32)(unsafe.Add(a, _consts[21]))
	n = base.B2i32(ay == 0)
	goto z
A:
	if n != 0 {
		O = n
		P = g
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, _consts[22]))
	o = aA
	goto B
C:
	m.StepsLeft = b - 1
	aC = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		p = o
		q = g
		r = k
		s = 2
		goto a
	}
	y = aC
	goto D
E:
	aF = 18697960
	aG = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = aG - y
	aH = 18697996
	aI = *(*int32)(unsafe.Add(a, _consts[24]))
	L = aI - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = L
	N = L
	goto F
H:
	aK = *(*int32)(unsafe.Add(a, _consts[25]))
	z = aK
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		p = z
		q = P
		r = k
		s = 3
		goto a
	}
	goto b
	goto b
}
func Fn2126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aH, aI, aJ, aK, aL, e, aM, aN, aO, aP, aQ, aR, aS, aT, o int32
	var i, t, j, u, O, P, Q, aU, aV, aW, aX, aY, aZ, a0, v, a1 int32
	var a2, k, a3, a4, R, c, w, S, a5, x, a6, T, U, V, W, X int32
	var Y, Z, y, aa, d, z, ab, a7, A, a8, ac, ad, ae, af, ag, ah int32
	var ai, B, a9, p, ba, bb, C, aj, ak, D, E, al, bc, bd, am, F int32
	var an, G, ao, q, H, r, be, bf, bg, bh, bi, l, ap, aq, bj, ar int32
	var bk, bl, bm, I, bn, bo, J, bp, s, bq, br, bs, as, at, K, bt int32
	var au, bu, bv, bw, bx, by, bz, f, bA, bB, bC int32
	var av, L, aw, ax, ay, az, aA, bD, g, aB, N, aC, aD, aE, aF, aG int64
	var bE, h int64
	n = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	o = l1
	i = l2
	t = l3
	j = l4
	u = l5
	O = n
	P = n
	Q = n
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	v = n
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	q = O
	H = P
	r = Q
l:
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto m
	}
	if q != 0 {
		s = q
		goto n
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if uint32(bg) < 2 {
		K = 0
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	l = bh
	ap = bi
o:
	if ap != 0 {
		goto p
	}
	aq = 1
q:
	if aq != 0 {
		goto r
	}
s:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	J = l
u:
	bp = m.G1
	if bp == 0 {
		K = J
		goto c
	}
	s = J
n:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	at = s
w:
	K = at
c:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 32
	aL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = aM
	i = aT
	t = aN
	j = aO
	u = aP
	O = aQ
	P = aR
	Q = aS
	goto h
d:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = au
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 32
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
	v = a0
	goto j
k:
	a2 = m.G0
	k = a2 - 16
	m.G0 = k
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R & 255
	if R < 0 {
		goto y
	}
z:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 0 <= aa {
		goto A
	}
	d = j + 1
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	ab = z & 255
	if 0 <= z {
		goto B
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= A {
		goto C
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aB = base.I64_extend_i32_u(ac) & 255
	if 0 <= ac {
		h = aB
		goto a
	}
	N = 255
	ad = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	aC = base.I64_extend_i32_u(z)&N<<14 ^ base.I64_extend_i32_u(A)&N<<7 ^ aB<<21 ^ base.I64_extend_i32_u(ad)&N ^ 270548992
	if 0 <= ad {
		h = aC
		goto a
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	aD = base.I64_extend_i32_u(ae)&255 ^ aC<<7 ^ 16384
	if 0 <= ae {
		h = aD
		goto a
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	aE = base.I64_extend_i32_u(af)&255 ^ aD<<7 ^ 16384
	if 0 <= af {
		h = aE
		goto a
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	aF = base.I64_extend_i32_u(ag)&255 ^ aE<<7 ^ 16384
	if 0 <= ag {
		h = aF
		goto a
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	aG = base.I64_extend_i32_u(ah)&255 ^ aF<<7 ^ 16384
	if 0 <= ah {
		h = aG
		goto a
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	h = bE | aG<<8 ^ 32768
a:
	if 4294967296 <= uint64(h) {
		goto D
	}
	ai = base.I32_wrap_i64(h)
E:
	B = ai
e:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = B
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	p = a9
F:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	C = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if C < p {
		goto G
	}
	aj = p
H:
	ak = base.I32_div_s(aj-13, int32(2))
	if ak != 0 {
		goto I
	}
J:
	G = 0
K:
	if G != 0 {
		goto L
	}
	ao = C - p
M:
	q = ao
	H = k
	r = bb
	goto l
y:
	c = i + 1
	w = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	S = w & 255
	if 0 <= w {
		goto N
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= x {
		goto O
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	av = base.I64_extend_i32_u(T) & 255
	if 0 <= T {
		g = av
		goto b
	}
	L = 255
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	aw = base.I64_extend_i32_u(w)&L<<14 ^ base.I64_extend_i32_u(x)&L<<7 ^ av<<21 ^ base.I64_extend_i32_u(U)&L ^ 270548992
	if 0 <= U {
		g = aw
		goto b
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	ax = base.I64_extend_i32_u(V)&255 ^ aw<<7 ^ 16384
	if 0 <= V {
		g = ax
		goto b
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	ay = base.I64_extend_i32_u(W)&255 ^ ax<<7 ^ 16384
	if 0 <= W {
		g = ay
		goto b
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	az = base.I64_extend_i32_u(X)&255 ^ ay<<7 ^ 16384
	if 0 <= X {
		g = az
		goto b
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aA = base.I64_extend_i32_u(Y)&255 ^ az<<7 ^ 16384
	if 0 <= Y {
		g = aA
		goto b
	}
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	g = bD | aA<<8 ^ 32768
b:
	if 4294967296 <= uint64(g) {
		goto P
	}
	Z = base.I32_wrap_i64(g)
Q:
	y = Z
f:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = y
	goto z
N:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = a5&127<<7 | S
	goto f
O:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = x&255 | (S<<7&16256 | a6&127<<14)
	goto f
P:
	Z = -1
	goto Q
A:
	p = aa & 255
	goto F
B:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = a7&127<<7 | ab
	goto e
C:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = A&255 | (ab<<7&16256 | a8&127<<14)
	goto e
D:
	ai = -1
	goto E
G:
	aj = C
	goto H
I:
	D = i + a3
	E = j + a4
	al = ak
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	am = bc - bd
	if am != 0 {
		G = am
		goto K
	}
	F = 1
	an = al - F
	if an != 0 {
		D = D + F
		E = E + F
		al = an
		goto R
	}
	goto J
L:
	ao = G
	goto M
m:
	l = q
	ap = l0
	goto o
p:
	aq = be
	goto q
r:
	bj = m.G1
	ar = 0
	if base.B2i32(bj == ar)|base.B2i32(v == ar) != 0 {
		goto S
	}
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
V:
	goto s
S:
	m.StepsLeft = b - 1
	Fn2072(m, u, j, l)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		au = 0
		goto d
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto V
t:
	I = 1
	m.StepsLeft = b - 1
	bn = Fn2058(m, t, i, l, I)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == I {
		au = I
		goto d
	}
	J = bn
	goto u
v:
	br = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if bs != 0 {
		goto W
	}
	as = s
X:
	at = as
	goto w
W:
	as = 0 - s
	goto X
x:
	m.G0 = H + 16
	m.StepsLeft = b
	return K
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aj, ak, al, am, an, c, ao, ap, aq, ar, as, at, au, av, k int32
	var l, n, I, J, h, y, K, aw, ax, ay, az, aA, aB, aC, z, aD int32
	var L, N, aE, t, u, o, v, aF, O, aG, w, f, aH, P, aI, aJ int32
	var g, aK, aL, Q, p, d, q, aM, A, B, aN, i, x, r, R, S int32
	var aO, T, U, V, aP, C, D, E, aQ, aR, F, W, X, Y, Z, aS int32
	var aT, aa, aU, ab, ac, ad, ae, af, ag, ah, aV, aW, aX, aY, aZ, a0 int32
	var e, a1, a2, a3 int32
	var a4, G, s, H, ai int64
	_ = aT
	j = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	k = l0
	l = l1
	n = l2
	I = j
	J = j
	h = 1
	y = j
	K = j
	G = 0
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	z = j
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	t = l
	u = I
	o = J
	v = K
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
	w = u
	f = y
	s = G
l:
	aH = m.G1
	P = 0
	if base.B2i32(aH == P)|base.B2i32(z == P) != 0 {
		goto m
	}
	g = w
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	Q = o
p:
	p = g
	d = Q
	q = f
	H = s
c:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	F = t
	W = p
	X = h
	Y = q
	Z = v
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(z == 1) != 0 {
		goto s
	}
a:
	m.StepsLeft = b
	return
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 40
	an = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = ao
	l = av
	n = ap
	I = ar
	J = as
	h = aq
	y = at
	K = au
	G = a4
	goto f
d:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ah
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ai
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 40
	m.StepsLeft = b
	return
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	z = aC
	goto h
i:
	if l == 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	t = aE<<4 + l
	u = base.B2i32(N == L)
	o = L
	v = N
	goto j
k:
	if u != 0 {
		p = u
		d = o
		q = y
		H = G
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	w = aG
	f = O
	s = base.I64_extend_i32_u(O) + 1
	goto l
m:
	m.StepsLeft = b - 1
	aI = Fn1677(m, w, s)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		ab = t
		ac = w
		ad = o
		ae = h
		af = f
		ag = v
		ai = s
		ah = 0
		goto d
	}
	g = aI
	goto n
o:
	if g == 0 {
		p = g
		d = o
		q = f
		H = s
		goto c
	}
	if f != 0 {
		goto t
	}
u:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(g+f))) = uint8(aL)
	Q = g
	goto p
t:
	base.MemoryCopy(m, g, v, f)
	goto u
q:
	A = t - 4
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	if h == 0 {
		goto a
	}
	if d == 0 {
		C = p
		D = h
		E = q
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aN = int32(*(*int8)(unsafe.Add(a, uint32(B)+uint32(_consts[32]))))
	if 0 <= aN {
		C = p
		D = h
		E = q
		goto b
	}
	if B == 91 {
		goto v
	}
	i = B
w:
	x = 1
	r = d
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x+d))))
	if i == R {
		goto y
	}
	T = x
	U = R
z:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(U)
	V = 1
	x = T + V
	r = r + V
	goto x
b:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+242)))
	if uint32(aQ) < 2 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	F = aR
	W = C
	X = D
	Y = E
	Z = A
	goto r
v:
	i = 93
	goto w
A:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aP)
	C = i
	D = r
	E = i
	goto b
y:
	S = x + 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+S))))
	if aO != i {
		goto A
	}
	T = S
	U = i
	goto z
s:
	m.StepsLeft = b - 1
	aT = Fn2243(m, k, F, n)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aU = m.G1
	if aU == aa {
		ab = F
		ac = W
		ad = d
		ae = X
		af = Y
		ag = Z
		ai = H
		ah = aa
		goto d
	}
	goto a
	goto a
}
func Fn2303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aa = Fn2282(m, b, 153, j, n, n, k, -7)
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
func Fn2385(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, n, h, z, o, i, p, j, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, q, r, R, S, s, T, t int32
	var u, v, f, w, k, l, U, d, e, x, g int32
	c = l0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = n & 255
	switch h - 139 {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto d
	case 29:
		goto j
	case 31:
		goto k
	case 33:
		goto l
	case 38:
		goto m
	case 39:
		goto n
	default:
	}
	if h == 36 {
		goto o
	}
d:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if R&1056 != 0 {
		goto p
	}
	if h == 176 {
		goto q
	}
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b
	return base.I32_extend8_s(T)
c:
	m.StepsLeft = b
	return base.I32_extend8_s(g)
o:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u == 0 {
		goto s
	}
	v = 0
	f = 67
	w = u
	k = t + 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 66
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[33]))))
	d = U | v<<8
	if d <= 1668050785 {
		goto u
	}
	if d == 1668050786 {
		e = l
		goto a
	}
	if d == 1952807028 {
		e = l
		goto a
	}
e:
	if base.B2i32(d != 1919246700)&base.B2i32(d != 1718382433)&base.B2i32(d != 1685026146) != 0 {
		goto f
	}
	if f&255 != 67 {
		goto f
	}
	e = 69
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x != 0 {
		v = d
		f = e
		w = x
		k = k + 1
		goto t
	}
	g = e
	goto c
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if O != 88 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	m.StepsLeft = b - 1
	q = Fn2385(m, Q)
	a = m.M
	b = m.StepsLeft
	if q == 69 {
		goto v
	}
	r = q
w:
	g = r
	goto c
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L+8)))
	c = N
	goto b
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	J = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<4+8)))
	c = K
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	c = F
	goto b
g:
	p = 68
	j = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if j < 0 {
		g = p
		goto c
	}
	A = int32(*(*int16)(unsafe.Add(a, uint32(i)+34)))
	if A <= j {
		g = p
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+j*12)+5)))
	m.StepsLeft = b
	return base.I32_extend8_s(C)
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if o == 0 {
		goto d
	}
	i = o
	goto g
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	i = z
	goto g
v:
	r = 67
	goto w
p:
	S = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = S
	goto b
q:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if s != 176 {
		n = s
		goto h
	}
	goto r
s:
	m.StepsLeft = b
	return 67
x:
	switch f&255 - 67 {
	case 0, 2:
		e = 65
		goto a
	default:
		goto e
	}
u:
	if d == 1651273570 {
		goto x
	}
	if d != 1667785074 {
		goto e
	}
	e = l
	goto a
f:
	if d&16777215 != 6909556 {
		e = f
		goto a
	}
	m.StepsLeft = b
	return 68
}
func Fn2399(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, H, I, J, K, L, j, N, O, P, Q, c, d, t, u, R int32
	var S, T, U, V, W, X, f, Y, Z, aa, k, l, ab, v, w, ac int32
	var ad, x, ae, af, y, e, z, A, ag, B, ah, ai, aj, ak, al, am int32
	var an, ao, ap, C, D, aq, ar, as, at, au, n, av, aw, o, ax, ay int32
	var az, r, aA, aB, aC, aD, aE, E, F, G, aF, aG, s, aH, aI, g int32
	var h, i, aJ, aK, aL, aM, aN, aO, p, aP, aQ, aR int32
	_, _ = aB, aD
	q = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	c = l0
	d = l1
	t = q
	u = q
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	f = q
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	k = t
	l = u
i:
	ab = m.G1
	v = 0
	if base.B2i32(ab == v)|base.B2i32(f == v) != 0 {
		goto j
	}
	x = k
k:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = y
	z = base.B2i32(y == 0)
m:
	if z != 0 {
		goto n
	}
	A = 1
o:
	if A != 0 {
		goto p
	}
q:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ak) <= uint32(d) {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(al) <= uint32(d) {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if uint32(d) < uint32(an) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
	m.StepsLeft = b
	return
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = N
	d = Q
	t = O
	u = P
	goto e
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = i
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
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
	f = X
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	k = aa + 40
	l = d + 104
	goto i
j:
	w = 0
	m.StepsLeft = b - 1
	ac = Fn1891(m, k, l, w)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		g = c
		h = k
		i = w
		goto a
	}
	x = ac
	goto k
l:
	e = x
	z = l
	goto m
n:
	A = ae
	goto o
p:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	goto q
t:
	m.StepsLeft = b - 1
	Fn1857(m, c, e)
	a = m.M
	b = m.StepsLeft
	B = 1
	ah = m.G1
	if ah == B {
		g = c
		h = e
		i = B
		goto a
	}
	goto u
r:
	C = e
v:
	if C != 0 {
		goto w
	}
	D = 1
x:
	if D != 0 {
		goto y
	}
z:
	at = m.G1
	if at == 0 {
		goto A
	}
	n = c
B:
	av = m.G1
	if av == 0 {
		goto C
	}
	o = n
D:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	r = o
F:
	aA = m.G1
	if aA == 0 {
		goto G
	}
	F = r
H:
	G = F
I:
	aF = m.G1
	if aF == 0 {
		goto J
	}
	s = G
K:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
c:
	m.StepsLeft = b
	return
b:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+552))
	C = base.B2i32(ap == 0)
	goto v
s:
	am = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	m.StepsLeft = b
	return
w:
	D = ai
	goto x
y:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
N:
	as = m.G1
	if as == 0 {
		goto O
	}
	goto z
M:
	m.StepsLeft = b - 1
	Fn1656(m, c, d)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		g = c
		h = e
		i = 2
		goto a
	}
	goto N
O:
	m.StepsLeft = b
	return
A:
	au = *(*int32)(unsafe.Add(a, _consts[21]))
	n = base.B2i32(au == 0)
	goto B
C:
	if n != 0 {
		G = n
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, _consts[22]))
	o = aw
	goto D
E:
	m.StepsLeft = b - 1
	ay = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		g = o
		h = e
		i = 3
		goto a
	}
	r = ay
	goto F
G:
	aB = 18697960
	aC = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = aC - r
	aD = 18697996
	aE = *(*int32)(unsafe.Add(a, _consts[24]))
	E = aE - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = E
	F = E
	goto H
J:
	aG = *(*int32)(unsafe.Add(a, _consts[25]))
	s = aG
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = s
		h = e
		i = 4
		goto a
	}
	goto c
	goto c
}
func Fn2412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, J, K, L, N, O, f, P, Q, R, S, T, U, V, c, n int32
	var j, v, w, x, y, W, X, Y, Z, aa, ab, ac, q, ad, z, ae int32
	var r, h, af, s, ag, ah, ai, o, aj, ak, al, am, A, k, an, B int32
	var l, ao, ap, t, d, u, aq, C, ar, as, e, at, au, D, av, aw int32
	var ax, ay, az, aA, aB, E, F, G, p, aC, H, I, aD, aE, aF, aG int32
	var aH, aI, g, aJ, aK, aL int32
	_ = au
	i = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	c = l0
	n = l1
	j = l2
	v = i
	w = i
	x = i
	y = i
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	q = i
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	r = v
	h = x
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	t = r
	d = w
	u = y
k:
	aq = m.G1
	C = 0
	if base.B2i32(aq == C)|base.B2i32(q == C) != 0 {
		goto l
	}
	e = t
m:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
o:
	aw = m.G1
	if aw == 0 {
		goto p
	}
	G = h
q:
	p = G
a:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 28
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	T = *(*int32)(unsafe.Add(a, uint32(f)+20))
	U = *(*int32)(unsafe.Add(a, uint32(f)+24))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = P
	n = V
	j = Q
	v = R
	w = S
	x = T
	y = U
	goto e
c:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = I
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 28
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
	q = ac
	goto g
h:
	z = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	r = base.B2i32(ae&8 == z)
	h = z
	goto i
j:
	if r != 0 {
		p = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if ag&4 != 0 {
		p = h
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+n<<4)+12))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if o == 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if aj&128 != 0 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o)+43)))
	if ak == 1 {
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(o)+34)))
	if al == 2 {
		goto s
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 523
	am = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am + 1
	m.StepsLeft = b
	return 0
s:
	A = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if A != 0 {
		goto t
	}
	k = c
u:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if an&2 == 0 {
		goto v
	}
w:
	B = k + 196
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	if l == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ao != j {
		B = l
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b
	return ap
t:
	k = A
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 0
	goto w
y:
	t = l
	d = k
	u = s
	goto k
l:
	m.StepsLeft = b - 1
	ar = Fn1677(m, u, 16)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		H = t
		I = 0
		goto c
	}
	e = ar
	goto m
n:
	m.StepsLeft = b - 1
	au = Fn2326(m, d, 1195, e)
	a = m.M
	b = m.StepsLeft
	D = 1
	av = m.G1
	if av == D {
		H = e
		I = D
		goto c
	}
	goto o
p:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+83)))
	if ay != 0 {
		p = h
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+196))
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	aB = aA | 512
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = e
	E = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = E + 4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	F = E + 2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	G = F
	goto q
r:
	m.StepsLeft = b
	return p
}
func Fn2469(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, U, V, W, X, i, Y, Z, aa, ab, ac, d, e, z, A int32
	var B, ad, ae, af, ag, ah, ai, aj, n, ak, al, C, j, D, am, E int32
	var F, an, G, ao, ap, H, aq, c, o, k, I, ar, as, at, au, av int32
	var J, K, aw, p, q, ax, L, ay, az, t, f, aA, aB, r, aC, aD int32
	var aE, aF, N, O, u, s, aG, P, aH, aI, Q, v, aJ, aK, R, aL int32
	var S, g, aM, w, x, y, aN, aO, aP, aQ, aR, aS, l, aT, aU, aV int32
	h = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	d = l0
	e = l1
	z = h
	A = h
	B = h
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	n = h
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	c = z
	o = A
	k = B
	I = h
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	p = e
	q = o
k:
	ax = m.G1
	L = 0
	if base.B2i32(ax == L)|base.B2i32(n == L) != 0 {
		goto l
	}
m:
	az = m.G1
	if az == 0 {
		g = q
		goto a
	}
	t = p
	f = q
c:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	r = t
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	u = r
	s = f
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	aI = m.G1
	if aI == 0 {
		g = s
		goto a
	}
	Q = u
	v = s
t:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
v:
	R = v
w:
	aL = m.G1
	if aL != 0 {
		goto x
	}
	S = 1
y:
	g = S
a:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d = Y
	e = Z
	z = ac
	A = aa
	B = ab
	goto e
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = y
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 20
	m.StepsLeft = b
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	n = aj
	goto g
h:
	al = m.G0
	C = al - 32
	m.G0 = C
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D == 176 {
		goto A
	}
	E = D
B:
	F = E & 255
	if F != 177 {
		goto C
	}
	G = j
D:
	ao = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	H = ap
E:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	c = C
	o = j
	k = H
	I = base.B2i32(aq&16 == 0)
	goto i
A:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	E = am
	goto B
C:
	if F != 139 {
		H = 1
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+20))
	G = an
	goto D
j:
	if I != 0 {
		t = e
		f = o
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+83)))
	if at != 0 {
		t = e
		f = o
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)+20))
	J = *(*int32)(unsafe.Add(a, uint32(av)))
	if J == k {
		goto F
	}
	K = 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aw != 0 {
		g = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	p = c + 16
	q = K
	goto k
F:
	g = 0
	goto a
l:
	m.StepsLeft = b - 1
	Fn1718(m, d, 16905599, p)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		w = p
		x = q
		y = 0
		goto b
	}
	goto m
n:
	if k != 1 {
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		r = base.B2i32(aB&16 == 0)
		goto o
	}
	g = 0
	goto a
p:
	if r != 0 {
		Q = r
		v = f
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aD != 0 {
		R = f
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	u = N
	s = O
	goto q
r:
	m.StepsLeft = b - 1
	Fn1718(m, d, 16905599, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aH = m.G1
	if aH == P {
		w = u
		x = s
		y = P
		goto b
	}
	goto s
u:
	m.StepsLeft = b - 1
	Fn1718(m, d, 16898240, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		w = Q
		x = v
		y = 2
		goto b
	}
	goto v
x:
	S = R
	goto y
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
}
func Fn2492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, r, s, A, B int32
	var C, ah, ai, aj, ak, al, am, an, t, ao, D, E, o, g, i, ap int32
	var j, aq, ar, k, l, d, as, F, at, G, au, av, u, aw, c, ax int32
	var ay, az, aA, aB, aC, H, aD, I, v, aE, aF, J, p, q, aG, aH int32
	var w, x, aI, K, L, y, aJ, N, aK, O, P, aL, aM, aN, aO, aP int32
	var aQ, f, aR, aS, aT int32
	var Q, aU, aV, R, S, T, U, h, z, aW, V, W, aX int64
	n = 0
	Q = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	r = l0
	s = l1
	A = n
	B = n
	C = n
	R = Q
	S = Q
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	t = n
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	o = s
	g = B
	i = C
j:
	ap = m.G1
	if ap == 0 {
		goto k
	}
	k = r
	l = o
	d = A
	h = R
	z = S
l:
	as = m.G1
	if k != 0 {
		goto m
	}
	F = 1
n:
	if F != 0 {
		goto o
	}
	c = k
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
r:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
	I = c
t:
	v = I
u:
	aE = m.G1
	if aE == 0 {
		goto v
	}
	J = g
w:
	p = v
	q = J
b:
	aG = m.G1
	if aG == 0 {
		goto x
	}
	L = l
y:
	y = L
c:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
	N = y
A:
	aK = m.G1
	if aK == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 36
	ab = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aV = *(*int64)(unsafe.Add(a, uint32(e)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = ac
	s = ag
	A = ad
	B = ae
	C = af
	R = aU
	S = aV
	goto f
d:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = P
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = z
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 36
	m.StepsLeft = b
	return 0
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	t = an
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(s)+24))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	o = base.B2i32(E == 0)
	g = E
	i = D
	goto j
k:
	if o != 0 {
		y = o
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)+24))
	T = *(*int64)(unsafe.Add(a, uint32(j)+8))
	U = T + base.I64_extend_i32_s(g)
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = U
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = ar
	l = j
	d = aq
	h = U << 2
	z = T
	goto l
m:
	F = as
	goto n
o:
	at = m.G1
	G = 0
	if base.B2i32(at == G)|base.B2i32(t == G) != 0 {
		goto C
	}
	u = k
D:
	aw = m.G1
	if aw == 0 {
		v = u
		goto u
	}
	c = u
	goto p
C:
	m.StepsLeft = b - 1
	au = Fn1677(m, d, h)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		O = k
		P = 0
		goto d
	}
	u = au
	goto D
q:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ay) <= uint32(c) {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(az) <= uint32(c) {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if uint32(c) < uint32(aA) {
		goto a
	}
	aW = int64(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	if uint64(h) <= uint64(aW) {
		p = c
		q = g
		goto b
	}
a:
	goto r
E:
	if 129 <= uint64(h) {
		goto a
	}
	p = c
	q = g
	goto b
s:
	m.StepsLeft = b - 1
	aC = Fn1678(m, d, c, h)
	a = m.M
	b = m.StepsLeft
	H = 1
	aD = m.G1
	if aD == H {
		O = c
		P = H
		goto d
	}
	I = aC
	goto t
v:
	if v == 0 {
		N = l
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	J = aF
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = p
	aH = base.B2i32(q <= 0)
	if q <= 0 {
		y = aH
		goto c
	}
	w = base.I32_wrap_i64(z)<<2 + p
	x = i + 24
	V = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	K = x + 48
	W = V + 1
	aX = int64(*(*int32)(unsafe.Add(a, uint32(i))))
	if W < aX {
		w = w + 4
		x = K
		V = W
		goto F
	}
	L = K
	goto y
z:
	m.StepsLeft = b
	return 0
B:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	m.StepsLeft = b
	return 2
}
func Fn2500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, U, V, W, X, Y, i, Z, aa, ab, ac, ad, c, d, v, w int32
	var x, ae, af, ag, ah, ai, aj, ak, q, al, am, y, z, an, A, e int32
	var j, o, ao, ap, aq, ar, as, at, B, au, av, C, aw, k, ax, l int32
	var ay, az, f, D, E, p, r, aA, F, G, H, s, I, J, aB, aC int32
	var aD, K, t, L, u, aE, N, aF, aG, O, g, aH, P, Q, R, S int32
	var T, aI, aJ, aK, aL, aM, aN, n, aO, aP, aQ int32
	h = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	c = l0
	d = l1
	v = h
	w = h
	x = h
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	q = h
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	A = h
	e = v
	j = w
	o = x
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
k:
	at = m.G1
	B = 0
	if base.B2i32(at == B)|base.B2i32(q == B) != 0 {
		goto l
	}
	C = c
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	k = C
b:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	t = d
	L = e
	u = o
p:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
r:
	aG = m.G1
	if aG != 0 {
		goto s
	}
	O = 2
t:
	g = O
a:
	aH = m.G1
	if aH == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = Z
	d = aa
	v = ab
	w = ad
	x = ac
	goto e
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = T
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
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
	q = ak
	goto g
h:
	am = m.G0
	y = am - 16
	m.G0 = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = z
	e = an
	j = y
	o = z & 1
	goto i
j:
	if o == 0 {
		goto v
	}
w:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 <= ar {
		k = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	goto k
v:
	if A&2 == 0 {
		k = c
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+20)))
	if aq&64 == 0 {
		k = c
		goto b
	}
	goto w
l:
	m.StepsLeft = b - 1
	au = Fn1837(m, c, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		P = c
		Q = d
		R = e
		S = o
		T = 0
		goto c
	}
	C = au
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = -1
	g = 1
	goto a
o:
	l = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ay != 168 {
		g = l
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f = e
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 < E {
		goto y
	}
z:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G != 0 {
		f = G
		goto x
	}
	g = l
	goto a
A:
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H < 0 {
		g = l
		goto a
	}
	s = p - 48
	I = r + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I - 1
	if J <= 0 {
		g = l
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if H != aB {
		s = s - 48
		I = J
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aD != 0 {
		goto C
	}
	K = 16871797
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	t = aC
	L = f
	u = l
	goto p
y:
	p = D + 24
	r = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if az == aA {
		goto A
	}
	F = r + 1
	if E != F {
		p = p + 48
		r = F
		goto E
	}
	goto z
C:
	K = 16790485
	goto D
q:
	m.StepsLeft = b - 1
	Fn1718(m, t, 16794928, j)
	a = m.M
	b = m.StepsLeft
	N = 1
	aF = m.G1
	if aF == N {
		P = k
		Q = t
		R = L
		S = u
		T = N
		goto c
	}
	goto r
s:
	O = u
	goto t
u:
	m.G0 = j + 16
	m.StepsLeft = b
	return g
}
func Fn2756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, Q, R, S, T, U, d, V, W, X, Y, Z, aa, ab, k, l int32
	var h, r, B, C, s, ac, ad, ae, af, ag, ah, ai, n, aj, ak, D int32
	var j, o, al, E, am, an, b, ao, p, ap, aq, e, ar, as, F, G int32
	var f, q, at, H, au, av, I, t, aw, J, K, ax, L, ay, az, aA int32
	var N, O, aB, u, v, w, x, y, z, aC, aD, aE, aF, aG, aH, g int32
	var aI, aJ, aK int32
	var aL, P, A int64
	i = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	k = l0
	l = l1
	h = l2
	r = i
	B = i
	C = i
	s = i
	P = 0
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	n = i
e:
	aj = m.G1
	if aj == 0 {
		goto f
	}
	j = B
	o = C
	A = P
g:
	al = m.G1
	E = 0
	if base.B2i32(al == E)|base.B2i32(n == E) != 0 {
		goto h
	}
	b = r
i:
	ao = m.G1
	if ao != 0 {
		goto j
	}
	p = base.B2i32(b == 0)
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	f = j
	q = o
m:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	L = h
q:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(n == 2) != 0 {
		goto r
	}
s:
	aA = m.G1
	if aA != 0 {
		goto t
	}
	N = 0
u:
	O = N
v:
	aB = m.G1
	if aB == 0 {
		goto w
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
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aL = *(*int64)(unsafe.Add(a, uint32(d)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = V
	l = ab
	h = W
	r = X
	B = Y
	C = Z
	s = aa
	P = aL
	goto c
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = z
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = A
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 36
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
	n = ai
	goto e
f:
	ak = *(*int32)(unsafe.Add(a, _consts[34]))
	D = ak*52 + 68
	j = D
	o = 0
	A = base.I64_extend_i32_u(D)
	goto g
h:
	m.StepsLeft = c - 1
	am = Fn1662(m, A)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		u = h
		v = r
		w = j
		x = o
		y = s
		z = 0
		goto a
	}
	b = am
	goto i
j:
	p = s
	goto k
l:
	if p != 0 {
		O = o
		goto v
	}
	if j != 0 {
		goto x
	}
y:
	aq = *(*int32)(unsafe.Add(a, _consts[34]))
	if aq != 0 {
		goto z
	}
	e = 18698240
A:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if ar == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	G = base.B2i32(h != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + l + 32
	f = e
	q = G
	goto m
x:
	base.MemoryFill(m, b, int32(0), j)
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 10
	e = b + 68
	goto A
B:
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(as)
	F = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = F
	goto C
n:
	m.StepsLeft = c - 1
	Fn2757(m, b)
	a = m.M
	c = m.StepsLeft
	H = 1
	au = m.G1
	if au == H {
		u = h
		v = b
		w = f
		x = q
		y = p
		z = H
		goto a
	}
	goto o
p:
	if h != 0 {
		goto D
	}
	J = h
	K = b + 40
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	ax = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ax != 0 {
		goto F
	}
	L = J
	goto q
D:
	I = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t + I
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw - t
	J = t
	K = f + 16
	goto E
F:
	m.StepsLeft = c
	return b
r:
	m.StepsLeft = c - 1
	Fn2758(m, b)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		u = L
		v = b
		w = f
		x = q
		y = p
		z = 2
		goto a
	}
	goto s
t:
	N = q
	goto u
w:
	m.StepsLeft = c
	return O
}
func Fn2764(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, G, H, I, l, J, K, L, c, u, v, N, O, P int32
	var Q, R, S, T, g, U, V, W, n, e, X, Y, d, Z, aa, ab int32
	var ac, ad, ae, w, af, ag, x, ah, ai, f, h, aj, y, ak, al, o int32
	var am, an, ao, ap, i, aq, ar, j, as, at, z, au, p, av, aw, ax int32
	var ay, az, A, B, C, aA, aB, q, aC, aD, aE, D, aF, r, s, aG int32
	var aH, aI, aJ, aK, aL, t, aM, aN, aO int32
	_, _, _, _, _, _ = ab, ad, af, an, aw, ay
	k = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	c = l0
	u = k
	v = k
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	g = k
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	n = u
	e = v
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	f = c
	h = n
k:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(g == y) != 0 {
		goto l
	}
	o = h
m:
	am = m.G1
	if am == 0 {
		goto n
	}
	i = o
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	j = i
q:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	p = j
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	B = p
u:
	C = B
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	q = C
x:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
a:
	aE = m.G1
	if aE == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = J
	u = L
	v = K
	goto e
b:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = s
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 12
	m.StepsLeft = b
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	g = T
	goto g
h:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	n = base.B2i32(W == 0)
	e = V
	goto i
j:
	if n == 0 {
		goto B
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(d) < uint32(Z) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(aa) <= uint32(d) {
		goto c
	}
	ab = 18698328
	ac = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	*(*int32)(unsafe.Add(a, _consts[37])) = d
	ad = 18697964
	ae = *(*int32)(unsafe.Add(a, _consts[38]))
	w = 1
	*(*int32)(unsafe.Add(a, _consts[38])) = ae - w
	af = 18698332
	ag = *(*int32)(unsafe.Add(a, _consts[39]))
	x = ag + w
	*(*int32)(unsafe.Add(a, _consts[39])) = x
	ah = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[41])) = base.B2i32(x < ah)
	goto a
B:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = c
	goto a
c:
	ai = *(*int32)(unsafe.Add(a, _consts[22]))
	f = d
	h = ai
	goto k
l:
	m.StepsLeft = b - 1
	ak = m.T0[h].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		r = h
		s = 0
		goto b
	}
	o = ak
	goto m
n:
	an = 18697968
	ao = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = ao - o
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	i = base.B2i32(ap == 0)
	goto o
p:
	if i != 0 {
		C = i
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, _consts[22]))
	j = ar
	goto q
r:
	m.StepsLeft = b - 1
	at = m.T0[j].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	z = 1
	au = m.G1
	if au == z {
		r = j
		s = z
		goto b
	}
	p = at
	goto s
t:
	aw = 18697960
	ax = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ax - p
	ay = 18697996
	az = *(*int32)(unsafe.Add(a, _consts[24]))
	A = az - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = A
	B = A
	goto u
w:
	aB = *(*int32)(unsafe.Add(a, _consts[25]))
	q = aB
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		r = q
		s = 2
		goto b
	}
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aF - 1
	goto A
}
func Fn2805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = u
	J = I
	K = I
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
	x = W
	J = aP
	K = aQ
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
	ai = Fn2810(m, d, c)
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
func Fn3058(m *base.Module, l0 int32, l1 int32) int32 {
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
	aw = *(*int32)(unsafe.Add(a, _consts[43]))
	e = F
	j = aw
	t = 0
	goto i
j:
	m.StepsLeft = b - 1
	ay = Fn3056(m, j, h)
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
	Fn4460(m, c, l)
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
func Fn3132(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, X, Y, Z, aa, ab, j, ac, ad, ae, af, b, I, k, d, ag int32
	var ah, ai, aj, ak, al, am, f, an, g, ao, z, A, h, l, ap, J int32
	var B, aq, K, ar, as, L, at, au, C, av, aw, N, e, O, D, n int32
	var P, E, Q, ax, F, G, ay, az, R, S, T, U, o, p, q, aA int32
	var V, aB, aC, aD, W, H, aE, r, s, t, aF, aG, aH, u, v, w int32
	var x, aI, aJ, aK, aL, aM, aN, y, aO, aP, aQ int32
	i = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	b = l0
	I = i
	k = i
	d = i
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	f = i
f:
	an = m.G1
	if an != 0 {
		goto g
	}
	g = base.B2i32(b == 0)
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	h = g
	l = k
j:
	ap = m.G1
	if h != 0 {
		goto k
	}
	J = 1
l:
	B = 0
	aq = m.G1
	if base.B2i32(aq == B)|base.B2i32(f == B) != 0 {
		goto m
	}
	K = B
n:
	if K != 0 {
		goto o
	}
p:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	o = h
	p = l
	q = d
t:
	aA = m.G1
	if q != 0 {
		goto u
	}
	V = 1
v:
	if V != 0 {
		goto w
	}
	H = o
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	r = H
	s = p
	t = q
b:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	aH = m.G1
	if aH == 0 {
		goto B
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
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b = ac
	I = ad
	k = af
	d = ae
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = x
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	m.StepsLeft = c
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	f = am
	goto f
g:
	g = I
	goto h
i:
	if g != 0 {
		r = g
		s = k
		t = d
		goto b
	}
	if b&3 != 0 {
		r = g
		s = k
		t = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = z & 2048
	if A != 0 {
		r = z
		s = A
		t = d
		goto b
	}
	h = base.B2i32(z&16415 != 16389)
	l = A
	goto j
k:
	J = ap
	goto l
m:
	K = J
	goto n
o:
	m.StepsLeft = c - 1
	Fn7557(m, b)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		u = h
		v = l
		w = d
		x = 0
		goto a
	}
	goto p
q:
	m.StepsLeft = c - 1
	Fn3051(m, b)
	a = m.M
	c = m.StepsLeft
	L = 1
	at = m.G1
	if at == L {
		u = h
		v = l
		w = d
		x = L
		goto a
	}
	goto r
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C&8192 != 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+20)))
	N = av
	e = aw
D:
	O = N<<2 + e
	if uint32(e) < uint32(O) {
		goto E
	}
	F = C
	G = e
F:
	if F&8192 != 0 {
		goto G
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+12)))
	az = *(*int32)(unsafe.Add(a, uint32(b+20)))
	R = ay
	S = G - az
H:
	T = 2
	U = S >> (uint(T) % 32)
	o = T
	p = U
	q = base.B2i32(U == R)
	goto t
C:
	N = int32(uint32(C)>>15) & 127
	e = b + 12
	goto D
E:
	D = e
	n = e
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if P != 2 {
		goto J
	}
	E = n
K:
	Q = D + 4
	if uint32(Q) < uint32(O) {
		D = Q
		n = E
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	F = ax
	G = E
	goto F
J:
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	E = n + 4
	goto K
G:
	R = int32(uint32(F)>>15) & 127
	S = G - b - 12
	goto H
u:
	V = aA
	goto v
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
M:
	aD = m.G1
	if aD != 0 {
		goto N
	}
	W = b
O:
	H = W
	goto x
L:
	m.StepsLeft = c - 1
	Fn3115(m, b, p)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		u = o
		v = p
		w = q
		x = 2
		goto a
	}
	goto M
N:
	W = o
	goto O
y:
	m.StepsLeft = c
	return H
z:
	m.StepsLeft = c - 1
	Fn4096(m, b)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		u = r
		v = s
		w = t
		x = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ah, ai, aj, ak, al, am, an, t, ao, u, v, w, d, i, j int32
	var x, y, z, e, c, A, B, C, k, D, E, F, G, f, l, H int32
	var I, ap, J, n, aq, ar, as, at, au, K, av, aw, L, N, ax, ay int32
	var az, aA, aB, aC, aD, O, aE, aF, o, P, p, q, aG, Q, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, R, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, r, S, T, U, a0, V, a1, W, X, a2, Y, a3, Z, g int64
	var aa, a4, ab, ac, a5, ad, h, ae, a6, af, ag int64
	s = 0
	ah = m.G1
	if ah == 2 {
		goto g
	}
	t = s
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
j:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(t == J) != 0 {
		goto k
	}
b:
	m.StepsLeft = b
	return
l:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	m.StepsLeft = b
	return
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	t = an
	goto h
i:
	if l3 != 1 {
		goto c
	}
	if l5 != 1 {
		goto c
	}
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(l4))))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY * aZ
	if l1 == 2 {
		goto b
	}
	u = l1<<2 - 8
	if u == 0 {
		goto b
	}
	base.MemoryFill(m, l0+8, int32(0), u)
	m.StepsLeft = b
	return
c:
	if l1 == 0 {
		goto d
	}
	v = l1 << 2
	if v == 0 {
		goto d
	}
	base.MemoryFill(m, l0, int32(0), v)
d:
	if l3 != 0 {
		goto m
	}
n:
	goto j
m:
	w = 1
	d = s
	i = l5<<2 + l0
	j = l0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = d << 2
	y = *(*int32)(unsafe.Add(a, uint32(x+l2)))
	if y == 0 {
		goto a
	}
	r = base.I64_extend_i32_u(y)
	z = 0
	S = 0
	switch l5 {
	case 0:
		goto a
	case 1:
		aa = S
		D = z
		goto p
	default:
	}
	T = S
	e = l4
	c = j
	A = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 0
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	V = a0*r + T
	if V != U {
		goto r
	}
	X = U
s:
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(e+4))))
	Y = X + r*a2
	if Y == 0 {
		goto t
	}
	B = c + 4
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	Z = a3 + Y
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(Z)
	g = int64(uint64(Z) >> 32)
u:
	C = 8
	k = A + 2
	if l5&-2 != k {
		T = g
		e = e + C
		c = c + C
		A = k
		goto q
	}
	if l5&w == 0 {
		h = g
		goto e
	}
	aa = g
	D = k
p:
	E = D << 2
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(E+l4))))
	ab = r*a4 + aa
	ac = 0
	if ab == ac {
		h = ac
		goto e
	}
	F = l0 + x + E
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	ad = ab + a5
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(ad)
	h = int64(uint64(ad) >> 32)
e:
	G = l1 - d
	if uint32(G) <= uint32(l5) {
		goto a
	}
	if h == 0 {
		goto a
	}
	ae = h
	f = i
	l = l5 + w
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	af = a6 + ae
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(af)
	if uint32(G) <= uint32(l) {
		goto a
	}
	ag = int64(uint64(af) >> 32)
	if ag != 0 {
		ae = ag
		f = f + 4
		l = l + 1
		goto v
	}
a:
	H = 4
	I = d + 1
	if I != l3 {
		d = I
		i = i + H
		j = j + H
		goto o
	}
	goto n
r:
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	W = a1 + V
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(W)
	X = int64(uint64(W) >> 32)
	goto s
t:
	g = 0
	goto u
k:
	n = 0
	aq = m.G1
	if aq == 2 {
		goto w
	}
	L = n
	N = n
x:
	ax = m.G1
	if ax == 2 {
		goto y
	}
	O = n
z:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	p = L
	q = N
B:
	aG = m.G1
	Q = 0
	if base.B2i32(aG == Q)|base.B2i32(O == Q) != 0 {
		goto C
	}
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
f:
	aS = m.G1
	if aS == 1 {
		goto l
	}
	goto b
w:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 8
	au = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = aw
	N = av
	goto x
F:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = p
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	goto f
y:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	O = aD
	goto z
A:
	aF = m.G0
	o = aF - 16
	m.G0 = o
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	p = P
	q = o
	goto B
C:
	m.StepsLeft = b - 1
	Fn8080(m, p)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto F
	}
	goto D
E:
	m.G0 = q + 16
	goto f
}
func Fn3396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, Q, R, S, T, r, U, V, W, d, b, l, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, x, af, y, s, ag, z, A, ah, B, ai, aj int32
	var g, ak, al, n, am, an, t, ao, ap, aq, ar, as, C, at, au, D int32
	var E, av, aw, ax, ay, az, aA, aB, F, aC, aD, G, aE, o, p, aF int32
	var aG, H, q, aH, I, aI, aJ, J, u, aK, aL, aM, aN, aO, aP, aQ int32
	var K, aR, aS, aT, L, N, aU, e, aV, aW, aX, aY, aZ, a0, O, h int32
	var a1, v, a2, a3, i, a4, a5, a6, j, k, a7, a8, a9, ba, bb, bc int32
	var w, bd, be, bf int32
	P = m.G1
	if P == 2 {
		goto h
	}
	d = l0
	b = l1
	l = l2
i:
	X = m.G1
	if X == 2 {
		goto j
	}
	f = 0
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
m:
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(f == B) != 0 {
		goto n
	}
a:
	aj = m.G1
	if aj != 0 {
		goto o
	}
	g = base.B2i32(l == 0)
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	n = g
r:
	am = m.G1
	if am|n == 0 {
		h = d + 16
		goto d
	}
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	e = n
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
v:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	O = e
x:
	h = O
d:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
z:
	v = h
A:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	i = v
c:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	a6 = m.G1
	if a6 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	V = *(*int32)(unsafe.Add(a, uint32(r)+4))
	W = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = U
	b = V
	l = W
	goto i
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = k
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = c
	return 0
j:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	f = ad
	goto k
l:
	switch b {
	case 0, 10:
		goto a
	default:
	}
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&31 != 2 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if af&31 != 2 {
		goto a
	}
	y = 8194
	if x&y != y {
		goto m
	}
	s = b + 56
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if ag != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if z != 0 {
		goto G
	}
	A = 6
H:
	*(*int32)(unsafe.Add(a, uint32(s))) = A
	goto a
G:
	A = z
	goto H
n:
	m.StepsLeft = c - 1
	Fn3391(m, b, d)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		j = l
		k = 0
		goto b
	}
	goto a
o:
	g = l
	goto p
q:
	if g != 0 {
		al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
		n = base.B2i32(al&64 == 0)
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b
	if b == 0 {
		i = g
		goto c
	}
	if b&3 == 0 {
		v = g
		goto A
	}
	i = g
	goto c
s:
	t = 0
	ao = m.G1
	if ao == 2 {
		goto I
	}
	D = t
	E = t
J:
	av = m.G1
	if av == 2 {
		goto K
	}
	F = t
L:
	aC = m.G1
	if aC == 0 {
		goto M
	}
	o = D
	p = E
N:
	aF = m.G1
	if aF == 0 {
		goto O
	}
	q = o
P:
	aH = m.G1
	I = 0
	if base.B2i32(aH == I)|base.B2i32(F == I) != 0 {
		goto Q
	}
	J = q
R:
	u = J
e:
	aK = m.G1
	if aK == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = 1
	aU = m.G1
	if aU == N {
		j = n
		k = N
		goto b
	}
	e = L
	goto t
I:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	au = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = at
	E = au
	goto J
T:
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
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = p
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	L = 0
	goto f
K:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	F = aB
	goto L
M:
	aD = m.G0
	G = aD - 16
	m.G0 = G
	aE = *(*int32)(unsafe.Add(a, _consts[44]))
	o = aE
	p = G
	goto N
O:
	if o == 0 {
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, _consts[45]))
	if aG == 0 {
		u = o
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = H
	q = H
	goto P
U:
	u = 18707840
	goto e
Q:
	m.StepsLeft = c - 1
	aI = Fn8858(m, q)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto T
	}
	J = aI
	goto R
S:
	m.G0 = p + 16
	L = u
	goto f
u:
	if e == 0 {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e+72))))
	if aW != 0 {
		goto g
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e+73))))
	if aX == 0 {
		h = d + 16
		goto d
	}
g:
	goto v
w:
	m.StepsLeft = c - 1
	aZ = Fn3385(m, d, e)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = e
		k = 2
		goto b
	}
	O = aZ
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = b
	if b == 0 {
		i = h
		goto c
	}
	if b&3 != 0 {
		i = h
		goto c
	}
	goto z
B:
	m.StepsLeft = c - 1
	Fn4460(m, d, b)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		j = v
		k = 3
		goto b
	}
	goto C
D:
	m.StepsLeft = c - 1
	Fn3397(m, d)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		j = i
		k = 4
		goto b
	}
	goto E
F:
	m.StepsLeft = c
	return b
}
func Fn3438(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, au, av, aw, ax, ay, e, az, aA, aB, aC, aD, aE, aF, c, d int32
	var N, l, A, B, C, aG, aH, aI, aJ, aK, aL, aM, D, aN, aO, aP int32
	var n, aQ, aR, o, aS, i, O, aT, j, aU, E, P, F, Q, aV, p int32
	var aW, G, aX, aY, q, r, aZ, a0, a1, a2, a3, s, a4, a5, R, a6 int32
	var f, a7, t, H, a8, S, a9, ba, T, u, v, bb, U, bc, V, W int32
	var X, Y, Z, aa, bd, k, ab, be, bf, ac, ad, ae, af, I, ag, w int32
	var J, x, ah, ai, bg, aj, K, y, bh, ak, bi, al, bj, bk, bl, am int32
	var z, bm, L, bn, an, ao, ap, aq, ar, as, at, bo, bp, bq, br, bs int32
	var bt, g, bu, bv, bw int32
	var bx int64
	h = 0
	au = m.G1
	if au == 2 {
		goto h
	}
	c = l0
	d = l1
	N = h
	l = h
	A = h
	B = h
	C = h
i:
	aG = m.G1
	if aG == 2 {
		goto j
	}
	D = h
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	n = N
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	o = n
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	t = o
	H = l
q:
	a8 = m.G1
	S = 0
	if base.B2i32(a8 == S)|base.B2i32(D == S) != 0 {
		goto r
	}
	T = t
s:
	u = T
	v = H
c:
	bb = m.G1
	if bb == 0 {
		goto t
	}
	X = u
	Y = v
u:
	Z = X
	aa = Y
v:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	ae = c
	af = Z
	I = aa
	ag = A
x:
	w = ae
	J = af
	x = ag
	ah = B
	ai = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto z
	}
	K = ah
	y = ai
A:
	bh = m.G1
	ak = 0
	if y&base.B2i32(bh == ak) == ak {
		goto B
	}
	z = x
C:
	bm = m.G1
	if bm == 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return
h:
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
	c = az
	d = aF
	N = aA
	l = aB
	A = aC
	B = aD
	C = aE
	goto i
d:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = at
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = as
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 28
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
	D = aM
	goto k
l:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO&31 == 28 {
		goto a
	}
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.B2i32(aP&8223 == 8194)
	goto m
n:
	if n != 0 {
		Z = n
		aa = l
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.B2i32(aR == 0)
	goto o
p:
	if o != 0 {
		u = o
		v = l
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+8)))
	O = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aT = base.B2i32(i <= O)
	if i <= O {
		u = aT
		v = i
		goto c
	}
	j = 0
	aU = m.G0
	E = aU - 16
	m.G0 = E
	if c == j {
		f = j
		goto b
	}
	if c&3 != 0 {
		f = j
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	if P == 0 {
		goto E
	}
	p = P
F:
	if p != 0 {
		goto G
	}
H:
	G = p
f:
	m.StepsLeft = b - 1
	aX = Fn4441(m, G)
	a = m.M
	b = m.StepsLeft
	q = aX
I:
	r = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if aZ == r {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+36)))
	if a1 == q {
		goto g
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if a2&128 == 0 {
		f = r
		goto b
	}
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(q+1340)))
	if a3 == 0 {
		f = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+28))))
	if a4&1 == 0 {
		f = r
		goto b
	}
	bx = *(*int64)(unsafe.Add(a, uint32(s+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	R = base.I32_wrap_i64(int64(uint64(bx*base.I64_extend_i32_u(c-a5)) >> 48))
	a6 = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(R)>>3)&8188+316)))
	f = int32(uint32(a6^-1)>>(uint(R)%32)) & 1
b:
	m.G0 = E + 16
	if f != 0 {
		u = f
		v = i
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = a7
	H = i
	goto q
J:
	aY = *(*int32)(unsafe.Add(a, uint32(p+328)))
	q = aY
	goto I
E:
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	if F == 0 {
		G = j
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if Q == 0 {
		G = j
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	p = aV
	goto F
G:
	aW = *(*int32)(unsafe.Add(a, _consts[11]))
	if aW == 0 {
		goto J
	}
	goto H
r:
	m.StepsLeft = b - 1
	a9 = Fn3070(m, t, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		an = c
		ao = t
		ap = H
		aq = A
		ar = B
		as = C
		at = 0
		goto d
	}
	T = a9
	goto s
t:
	U = d + 4
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bc + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if W != 0 {
		goto a
	}
	X = W
	Y = V
	goto u
w:
	k = *(*int32)(unsafe.Add(a, uint32(c+56)))
	switch k {
	case 0, 6:
		goto a
	default:
	}
	ab = k + 12
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if be&4 != 0 {
		goto K
	}
	ac = ab
L:
	ad = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ad == 0 {
		goto a
	}
	ae = ac
	af = 0
	I = k
	ag = ad
	goto x
K:
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bf
	goto L
z:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	K = aj
	y = base.B2i32(aj == 0)
	goto A
B:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(D == 1) != 0 {
		goto M
	}
N:
	bk = m.G1
	if bk != 0 {
		goto O
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I+4)))
	am = bl
P:
	z = am
	goto C
M:
	m.StepsLeft = b - 1
	Fn3438(m, K, d)
	a = m.M
	b = m.StepsLeft
	al = 1
	bj = m.G1
	if bj == al {
		an = w
		ao = J
		ap = I
		aq = x
		ar = K
		as = y
		at = al
		goto d
	}
	goto N
O:
	am = x
	goto P
D:
	L = J + 1
	bn = base.B2i32(uint32(L) < uint32(z))
	if uint32(L) < uint32(z) {
		w = w + 4
		J = L
		x = z
		ah = bn
		ai = y
		goto y
	}
	goto a
	goto a
}
func Fn3566(m *base.Module, l0 int32) int32 {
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
	aV = Fn6087(m, e, 5, 16860535, 3377)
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
	ba = Fn3561(m, c)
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
	bd = *(*int32)(unsafe.Add(a, _consts[47]))
	if bd <= ac {
		u = 0
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[48])))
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
	bB = Fn7607(m, w, I)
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
	bQ = Fn3562(m, g)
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
	bU = *(*int32)(unsafe.Add(a, _consts[4]))
	x = bU
	goto B
C:
	m.StepsLeft = b - 1
	Fn3986(m, x, 16970072, 0)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	O = bZ
	goto G
H:
	m.StepsLeft = b - 1
	Fn3986(m, O, 16965507, 0)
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
func Fn3653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bf, bg, bh, bi, bj, t, bk, bl, bm, bn, bo, c, e, z, ay int32
	var az, bp, bq, br, bs, bt, bu, bv, f, bw, aA, A, B, bx, by, aB int32
	var bz, aC, T, aD, bA, bB, C, U, bC, bD, V, aE, bE, aF, bF, bG int32
	var D, aG, aH, bH, aI, W, E, bI, aJ, X, bJ, bK, bL, bM, bN, k int32
	var bO, bP, bQ, bR, bS, bT, F, Y, Z, aa, ab, aK, bU, bV, bW, bX int32
	var bY, bZ, b0, aL, b1, b2, ac, b3, aM, b4, b5, aN, b6, b7, b8, b9 int32
	var ca, cb, cc, l, cd, ce, cf, aO, cg, ad, ch, ae, G, d, ci, H int32
	var cj, ck, cl, cm, cn, I, co, cp, cq, cr, af, ag, ah, ai, cs, ct int32
	var cu, cv, cw, cx, cy, cz, aP, aQ, cA, cB, u, cC, cD, cE, cF, cG int32
	var cH, cI, J, cJ, cK, cL, aR, aS, cM, g, cN, n, cO, cP, cQ, aj int32
	var aT, cR, v, cS, aU, ak, cT, cU, cV, cW, cX, h, cY, cZ, c0, c1 int32
	var c2, c3, c4, al, am, an, K, aV, L, N, c5, c6, c7, c8, c9, da int32
	var db, ao, dc, dd, i, aW, ap, w, de, aX, aY, df, dg, x, dh, di int32
	var aZ, aq, ar, dj, dk, a0, dl, dm, a1, a2, a3, a4, dn, do, dp, dq int32
	var dr, ds, j, dt, du, dv, dw, dx, dy, dz, O, dA, a5, dB, as, dC int32
	var dD, dE, dF, dG, P, dH, dI, dJ, dK, Q, at, au, av, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, a6, a7, dT, dU, a8, dV, dW, dX, dY, dZ, d0 int32
	var d1, R, d2, d3, d4, a9, d5, ba, aw, d6, ax, bb, bc, bd, d7, be int32
	var d8, d9, o, p, q, r, s, ea, eb, ec, ed, ee, ef, y, eg, eh int32
	var ei int32
	_ = dk
	S = 0
	bf = m.G1
	if bf == 2 {
		goto g
	}
	c = l0
	e = l1
	z = l2
	ay = S
	az = S
h:
	bp = m.G1
	if bp == 2 {
		goto i
	}
	f = S
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	A = ay
	B = az
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	C = A
	U = B
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	W = C
	E = U
p:
	bI = m.G1
	aJ = 0
	if base.B2i32(bI == aJ)|base.B2i32(f == aJ) != 0 {
		goto q
	}
	ad = c
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	ae = ad
	G = W
	d = E
t:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	g = ae
v:
	cN = m.G1
	if cN != 0 {
		goto w
	}
	n = 2
x:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	aj = G
z:
	if aj != 0 {
		goto A
	}
	aT = 1976
B:
	cR = m.G1
	if cR != 0 {
		goto C
	}
	v = aT
D:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
	O = g
H:
	dA = m.G1
	if O != 0 {
		goto I
	}
	a5 = 1
J:
	if a5 != 0 {
		goto K
	}
	aw = n
L:
	d6 = m.G1
	if d6 == 0 {
		goto M
	}
	ax = O
	bb = aw
	bc = v
	bd = d
N:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	d9 = m.G1
	if d9 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bk
	e = bo
	z = bl
	ay = bn
	az = bm
	goto h
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = s
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = q
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 20
	m.StepsLeft = b
	return 0
i:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	f = bv
	goto j
k:
	aA = 2
	A = base.B2i32(uint32(aA) <= uint32(c))
	B = aA
	goto l
m:
	if A != 0 {
		ax = c
		bb = e
		bc = A
		bd = B
		goto N
	}
	if c != 0 {
		goto R
	}
	aB = B
S:
	bz = m.G0
	aC = 16
	T = bz - aC
	m.G0 = T
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aD
	bA = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	bB = Fn8581(m, bA)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + aC
	C = base.B2i32(bB != 0)
	U = aB
	goto n
R:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = by
	goto S
o:
	if C != 0 {
		ae = c
		G = C
		d = U
		goto t
	}
	bD = m.G0
	V = bD - 16
	m.G0 = V
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aE
	bE = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	aF = Fn8598(m, bE)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto T
	}
	D = 0
U:
	m.G0 = V + 16
	aG = 0
	aH = base.B2i32(D&1 == aG)
	if aH == aG {
		goto V
	}
	m.StepsLeft = b - 1
	bH = Fn7938(m, D)
	a = m.M
	b = m.StepsLeft
	aI = bH
W:
	W = aH
	E = aI
	goto p
T:
	bF = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+32)))
	D = bG
	goto U
V:
	aI = D<<8 | 14
	goto W
q:
	X = 0
	bJ = m.G1
	if bJ == 2 {
		goto X
	}
	F = z
	Y = E
	Z = c
	aa = e
	ab = X
	aK = X
Y:
	bU = m.G1
	if bU == 2 {
		goto Z
	}
	aL = X
aa:
	b1 = m.G1
	if b1 == 0 {
		goto ab
	}
	ac = aK
ac:
	b3 = m.G1
	aM = 0
	if base.B2i32(b3 == aM)|base.B2i32(aL == aM) != 0 {
		goto ad
	}
	aN = F
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cg = m.G1
	if cg == 1 {
		o = c
		p = e
		q = W
		r = E
		s = 0
		goto a
	}
	ad = aO
	goto r
X:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	F = bO
	Y = bP
	Z = bQ
	aa = bR
	ab = bS
	aK = bT
	goto Y
ag:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ac
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	aO = 0
	goto b
Z:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aL = b0
	goto aa
ab:
	m.StepsLeft = b - 1
	b2 = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	ac = b2
	goto ac
ad:
	m.StepsLeft = b - 1
	b4 = Fn3836(m, F, Y, Z, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ag
	}
	aN = b4
	goto ae
af:
	aO = aN
	goto b
s:
	m.StepsLeft = b
	return ad
u:
	H = 0
	cj = m.G1
	if cj == 2 {
		goto ah
	}
	af = 10
	ag = H
	ah = H
	ai = H
ai:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto aj
	}
	aP = H
ak:
	if base.B2i32(cs == 0)|base.B2i32(aP == 0) != 0 {
		goto al
	}
	u = ai
am:
	cC = m.G1
	if cC == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = 1
	cM = m.G1
	if cM == aS {
		o = ae
		p = e
		q = G
		r = d
		s = aS
		goto a
	}
	g = aR
	goto v
ah:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	cp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(I)+12))
	af = co
	ag = cp
	ah = cq
	ai = cr
	goto ai
ao:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aQ
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	aR = 0
	goto c
aj:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aP = cz
	goto ak
al:
	aQ = 0
	m.StepsLeft = b - 1
	cA = Fn4456(m, aQ, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ao
	}
	u = cA
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = ah
	*(*int32)(unsafe.Add(a, uint32(u+8))) = ag
	*(*int32)(unsafe.Add(a, uint32(u+4))) = af
	aR = u
	goto c
w:
	n = e
	goto x
y:
	m.StepsLeft = b - 1
	cP = Fn6420(m)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		o = g
		p = n
		q = G
		r = d
		s = 2
		goto a
	}
	aj = cP
	goto z
A:
	aT = 1975
	goto B
C:
	v = aj
	goto D
E:
	aU = 2
	ak = 0
	cT = m.G1
	if cT == aU {
		goto ap
	}
	al = z
	am = v
	an = g
	K = aU
	aV = ak
	L = ak
	N = 3169
aq:
	c5 = m.G1
	if c5 == 2 {
		goto ar
	}
	ao = ak
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
	ap = al
	w = aV
au:
	de = m.G1
	aX = 0
	if base.B2i32(de == aX)|base.B2i32(ao == aX) != 0 {
		goto av
	}
	x = L
aw:
	dh = m.G1
	if dh == 0 {
		goto ax
	}
	aq = ap
	ar = N
ay:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(ao == 1) != 0 {
		goto az
	}
aA:
	dm = m.G1
	if dm == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dw = m.G1
	if dw == 1 {
		o = g
		p = n
		q = v
		r = d
		s = 3
		goto a
	}
	goto F
ap:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 28
	cX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	al = cY
	am = c1
	an = c2
	K = c3
	aV = c4
	L = c0
	N = cZ
	goto aq
e:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = a4
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = w
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 28
	goto d
ar:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	ao = db
	goto as
at:
	dd = m.G0
	i = dd - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	aW = K & 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aW
	ap = aW
	w = i
	goto au
av:
	aY = 0
	m.StepsLeft = b - 1
	df = Fn6406(m, am, an, aY, -1)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		a1 = ap
		a2 = L
		a3 = N
		a4 = aY
		goto e
	}
	x = df
	goto aw
ax:
	if K&2 != 0 {
		goto aC
	}
aD:
	aZ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = aZ
	aq = w + 8
	ar = aZ
	goto ay
aC:
	di = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = di | 262144
	goto aD
az:
	m.StepsLeft = b - 1
	dk = Fn8777(m, 4736, aq, x, ar)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	dl = m.G1
	if dl == a0 {
		a1 = aq
		a2 = x
		a3 = ar
		a4 = a0
		goto e
	}
	goto aA
aB:
	m.G0 = w + 32
	goto d
G:
	dy = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if dy == 0 {
		O = base.B2i32(d == 2)
		goto H
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.StepsLeft = b
	return dz
I:
	a5 = dA
	goto J
K:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 4) != 0 {
		goto aE
	}
	ba = n
aF:
	aw = ba
	goto L
aE:
	as = 0
	dC = m.G1
	if dC == 2 {
		goto aG
	}
	Q = d
	at = 3569
	au = as
	av = as
aH:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto aI
	}
	a6 = as
aJ:
	if base.B2i32(dL == 0)|base.B2i32(a6 == 0) != 0 {
		goto aK
	}
	a8 = Q
aL:
	dV = m.G1
	if dV == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d5 = m.G1
	if d5 == 1 {
		o = O
		p = n
		q = v
		r = d
		s = 4
		goto a
	}
	ba = a9
	goto aF
aG:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(P)))
	dI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = dH
	at = dI
	au = dJ
	av = dK
	goto aH
aN:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	a9 = 0
	goto f
aI:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	a6 = dS
	goto aJ
aK:
	a7 = 1
	m.StepsLeft = b - 1
	dT = Fn8642(m, Q, at, au, av, a7)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == a7 {
		goto aN
	}
	a8 = dT
	goto aL
aM:
	a9 = a8
	goto f
M:
	m.StepsLeft = b
	return aw
O:
	be = 1
	m.StepsLeft = b - 1
	Fn8594(m, ax, 0, be)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == be {
		o = ax
		p = bb
		q = bc
		r = bd
		s = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, bf, bg, bh, bi, bj, j, bk, bl, bm, bn, bo, bp, aq, k, q int32
	var x, ar, as, bq, br, bs, bt, bu, bv, bw, l, bx, by, bz, d, y int32
	var z, bA, bB, bC, at, J, bD, bE, bF, bG, bH, A, bI, bJ, bK, bL int32
	var i, B, au, K, bM, bN, bO, bP, bQ, bR, bS, L, bT, bU, C, bV int32
	var av, bW, bX, e, bY, N, bZ, b0, aw, b1, b2, ax, b3, ay, az, aA int32
	var b4, b5, b6, b7, b8, b9, D, ca, cb, cc, O, cd, aB, n, ce, aC int32
	var cf, aD, r, cg, aE, ch, P, ci, cj, ck, cl, cm, Q, cn, co, cp int32
	var c, aF, aG, cq, cr, cs, ct, cu, cv, cw, E, cx, aH, R, f, cy int32
	var aI, aJ, cz, S, T, aK, aL, U, V, cA, aM, cB, cC, aN, aO, cD int32
	var aP, aQ, F, cE, cF, W, cG, X, cH, cI, aR, aS, Y, aT, cJ, G int32
	var Z, aa, cK, cL, cM, ab, ac, ad, ae, cN, cO, cP, cQ, cR, cS, af int32
	var cT, cU, cV, ag, aU, cW, aV, ah, cX, cY, cZ, aW, c0, aX, c1, aY int32
	var H, s, c2, c3, c4, aZ, a0, c5, ai, c6, c7, c8, c9, da, aj, db int32
	var dc, dd, h, a1, a2, de, df, dg, dh, di, dj, dk, ak, dl, a3, dm int32
	var a4, dn, I, o, do, a5, dp, dq, g, dr, ds, dt, a6, al, du, a7 int32
	var dv, dw, a8, a9, ba, bb, dx, dy, dz, dA, dB, dC, am, dD, dE, dF int32
	var an, dG, bc, ao, dH, dI, dJ, bd, be, dK, t, u, v, w, dL, dM int32
	var dN, dO, dP, dQ, p, dR, dS, dT int32
	ap = 0
	bf = m.G1
	if bf == 2 {
		goto k
	}
	aq = l0
	k = l1
	q = l2
	x = l3
	ar = l4
	as = ap
l:
	bq = m.G1
	if bq == 2 {
		goto m
	}
	l = ap
n:
	bx = m.G1
	if bx == 0 {
		goto o
	}
	d = aq
	y = ar
	z = as
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
r:
	bC = m.G1
	at = 0
	if base.B2i32(bC == at)|base.B2i32(l == at) != 0 {
		goto s
	}
	aB = y
t:
	n = aB
g:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	r = q
v:
	cg = m.G1
	if r != 0 {
		goto w
	}
	aE = 1
x:
	if aE != 0 {
		goto y
	}
	ah = r
z:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	aW = ah
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	H = aW
	s = n
D:
	c2 = m.G1
	c3 = m.G1
	if c3 != 0 {
		goto E
	}
	if H != 0 {
		be = s
		goto F
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aZ = base.B2i32(c4 == 0)
G:
	if aZ != 0 {
		goto H
	}
	a0 = 1
I:
	if a0 != 0 {
		goto J
	}
	ao = d
K:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(l == 4) != 0 {
		goto L
	}
	bd = s
M:
	be = bd
F:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = bk
	k = bp
	q = bl
	x = bm
	ar = bn
	as = bo
	goto l
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = w
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = z
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 24
	m.StepsLeft = b
	return 0
m:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	l = bw
	goto n
o:
	by = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bz = *(*int32)(unsafe.Add(a, uint32(k+4)))
	d = bz
	y = 2
	z = by
	goto p
q:
	switch q {
	case 0:
		n = y
		goto g
	case 1:
		goto O
	default:
	}
	goto r
O:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	n = bB
	goto g
s:
	J = 0
	bD = m.G1
	if bD == 2 {
		goto P
	}
	i = q
	B = x
	au = J
	K = J
Q:
	bM = m.G1
	if bM == 2 {
		goto R
	}
	L = J
S:
	bT = m.G1
	if bT == 0 {
		goto T
	}
	C = au
U:
	bV = m.G1
	av = 0
	if base.B2i32(bV == av)|base.B2i32(L == av) != 0 {
		goto V
	}
	e = C
W:
	bY = m.G1
	if bY != 0 {
		goto X
	}
	N = base.B2i32(i <= 0)
Y:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
aa:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
ac:
	b2 = m.G1
	if b2 == 0 {
		goto ad
	}
b:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		t = d
		u = q
		v = y
		w = 0
		goto a
	}
	aB = O
	goto t
P:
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
	i = bI
	B = bL
	au = bJ
	K = bK
	goto Q
h:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aA
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = az
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	O = 0
	goto c
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	L = bS
	goto S
T:
	bU = *(*int32)(unsafe.Add(a, _consts[43]))
	C = bU
	goto U
V:
	m.StepsLeft = b - 1
	bW = Fn3056(m, C, i)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		ay = C
		az = K
		aA = 0
		goto h
	}
	e = bW
	goto W
X:
	N = K
	goto Y
Z:
	if N != 0 {
		goto b
	}
	if B == 0 {
		goto b
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3060(m, e, 0, i, B, e)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b1 = m.G1
	if b1 == aw {
		ay = e
		az = N
		aA = aw
		goto h
	}
	goto ac
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if ax&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax&-4161537 | i<<15
	O = e
	goto c
ae:
	O = e
	goto c
u:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC&8192 != 0 {
		goto af
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aD = cf
ag:
	r = base.B2i32(aD != z)
	goto v
af:
	aD = int32(uint32(aC)>>15) & 127
	goto ag
w:
	aE = cg
	goto x
y:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 1) != 0 {
		goto ah
	}
	aV = r
ai:
	ah = aV
	goto z
ah:
	P = 0
	ci = m.G1
	if ci == 2 {
		goto aj
	}
	c = d
	aF = P
	aG = P
ak:
	cq = m.G1
	if cq == 2 {
		goto al
	}
	E = P
am:
	cx = m.G1
	if cx == 0 {
		goto an
	}
	R = aF
	f = aG
ao:
	cy = m.G1
	if cy == 0 {
		goto ap
	}
	U = R
	V = f
aq:
	cA = m.G1
	aM = 0
	if base.B2i32(cA == aM)|base.B2i32(E == aM) != 0 {
		goto ar
	}
as:
	cC = m.G1
	if cC == 0 {
		goto at
	}
	aN = U
	aO = V
au:
	cD = m.G1
	if cD != 0 {
		goto av
	}
	aP = c + 12
aw:
	aQ = aN
	F = aP
ax:
	cE = m.G1
	if cE == 0 {
		goto ay
	}
	W = aQ
az:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(E == 1) != 0 {
		goto aA
	}
	aR = c
aB:
	aS = aR
	Y = W
	aT = F
aC:
	cJ = m.G1
	if cJ == 0 {
		goto aD
	}
	G = aS
	Z = Y
	aa = aT
i:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(E == 2) != 0 {
		goto aE
	}
aF:
	cM = m.G1
	if cM == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cW = m.G1
	if cW == aU {
		t = d
		u = r
		v = n
		w = aU
		goto a
	}
	aV = ag
	goto ai
aj:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(Q)))
	co = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c = cn
	aF = co
	aG = cp
	goto ak
e:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ae
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ad
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	ag = 0
	goto d
al:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	E = cw
	goto am
an:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aH & 8192
	f = aH
	goto ao
ap:
	if R == 0 {
		goto aH
	}
	S = f & 4161536
	if S != 0 {
		aN = S
		aO = f
		goto au
	}
	T = S
aI:
	if c == 0 {
		G = c
		Z = T
		aa = f
		goto i
	}
	if f&2048|c&3 != 0 {
		G = c
		Z = T
		aa = f
		goto i
	}
	aK = 2
	aL = base.B2i32(f&16415 != 16389)
	if f&16415 != 16389 {
		aS = c
		Y = aK
		aT = aL
		goto aC
	}
	U = aK
	V = aL
	goto aq
aH:
	aI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aJ = base.B2i32(aI == 0)
	if aI == 0 {
		T = aJ
		goto aI
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aQ = aJ
	F = cz
	goto ax
ar:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ab = c
		ac = U
		ad = V
		ae = 0
		goto e
	}
	goto as
at:
	ag = 2
	goto d
av:
	aP = aO
	goto aw
ay:
	cF = *(*int32)(unsafe.Add(a, uint32(F)))
	W = cF
	goto az
aA:
	X = 1
	m.StepsLeft = b - 1
	cH = Fn3075(m, c, X)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == X {
		ab = c
		ac = W
		ad = F
		ae = X
		goto e
	}
	aR = cH
	goto aB
aD:
	ag = Y
	goto d
aE:
	m.StepsLeft = b - 1
	Fn4096(m, G)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ab = G
		ac = Z
		ad = aa
		ae = 2
		goto e
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	cY = Fn3070(m, d, n)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		t = d
		u = ah
		v = n
		w = 2
		goto a
	}
	aW = cY
	goto B
C:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&8192 != 0 {
		goto aJ
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aY = c1
aK:
	H = base.B2i32(aY != z)
	s = 2
	goto D
aJ:
	aY = int32(uint32(aX)>>15) & 127
	goto aK
E:
	aZ = k
	goto G
H:
	a0 = c2
	goto I
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(l == 3) != 0 {
		goto aL
	}
	bc = d
aM:
	ao = bc
	goto K
aL:
	ai = 0
	c6 = m.G1
	if c6 == 2 {
		goto aN
	}
	h = d
	a1 = ai
	a2 = ai
aO:
	de = m.G1
	if de == 2 {
		goto aP
	}
	ak = ai
aQ:
	dl = m.G1
	if dl == 0 {
		goto aR
	}
	I = a1
	o = a2
aS:
	do = m.G1
	a5 = 0
	if base.B2i32(do == a5)|base.B2i32(ak == a5) != 0 {
		goto aT
	}
	g = I
aU:
	dr = m.G1
	if dr == 0 {
		goto aV
	}
	al = h
aW:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ak == 1) != 0 {
		goto aX
	}
aY:
	dw = m.G1
	if dw == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dG = m.G1
	if dG == 1 {
		t = d
		u = H
		v = s
		w = 3
		goto a
	}
	bc = an
	goto aM
aN:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	dc = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h = db
	a1 = dd
	a2 = dc
	goto aO
j:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bb
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a9
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = o
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	an = 0
	goto f
aP:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	ak = dk
	goto aQ
aR:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a3&8192 != 0 {
		goto a0
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a4 = dm
a1:
	dn = *(*int32)(unsafe.Add(a, _consts[43]))
	I = dn
	o = a4
	goto aS
a0:
	a4 = int32(uint32(a3)>>15) & 127
	goto a1
aT:
	m.StepsLeft = b - 1
	dp = Fn3056(m, I, o)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		a9 = h
		ba = I
		bb = 0
		goto j
	}
	g = dp
	goto aU
aV:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ds&32 != 0 {
		goto a2
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h+20)))
	a6 = dt
a3:
	al = a6
	goto aW
a2:
	a6 = h + 12
	goto a3
aX:
	m.StepsLeft = b - 1
	Fn3060(m, g, 0, o, al, g)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dv = m.G1
	if dv == a7 {
		a9 = al
		ba = g
		bb = a7
		goto j
	}
	goto aY
aZ:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a8&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = o
		an = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a8&-4161537 | o<<15
	an = g
	goto f
L:
	m.StepsLeft = b - 1
	dI = Fn8770(m, ao)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		t = ao
		u = H
		v = s
		w = 4
		goto a
	}
	bd = dI
	goto M
N:
	m.StepsLeft = b
	return be
}
func Fn4013(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a6, a7, a8, a9, ba, p, bb, bc, bd, be, q, J, ax, ay, bf int32
	var bg, bh, bi, bj, bk, bl, K, bm, bn, az, bo, k, L, bp, aA, bq int32
	var br, bs, bt, bu, bv, bw, f, bx, by, bz, bA, bB, bC, bD, r, bE int32
	var bF, aB, aC, bG, bH, bI, bJ, bK, N, bL, bM, bN, s, g, aD, bO int32
	var bP, bQ, bR, bS, bT, bU, t, bV, bW, O, c, bX, aE, P, bY, aF int32
	var bZ, b0, u, b1, b2, b3, v, b4, b5, aG, b6, Q, b7, w, R, b8 int32
	var b9, ca, aH, cb, S, T, U, cc, cd, ce, cf, cg, ch, V, ci, cj int32
	var ck, aI, cl, W, cm, X, cn, aJ, co, cp, cq, cr, cs, Y, ct, cu int32
	var cv, x, h, aK, cw, cx, cy, cz, cA, cB, cC, y, cD, cE, Z, d int32
	var cF, aL, aa, cG, aM, cH, cI, z, cJ, cK, cL, A, cM, cN, aN, cO int32
	var ab, cP, B, ac, cQ, cR, cS, aO, cT, ad, ae, af, cU, cV, cW, cX int32
	var cY, cZ, ag, c0, c1, c2, aP, aQ, c3, ah, c4, ai, c5, aR, c6, c7 int32
	var c8, c9, da, aj, db, dc, dd, C, i, aS, de, df, dg, dh, di, dj int32
	var dk, D, dl, dm, ak, e, dn, aT, al, do, aU, dp, dq, E, dr, ds int32
	var dt, F, du, dv, aV, dw, am, dx, G, an, dy, dz, dA, aW, dB, ao int32
	var ap, aq, dC, dD, dE, dF, dG, dH, ar, dI, dJ, dK, aX, dL, as, dM int32
	var j, dN, aY, l, H, dO, aZ, at, dP, a0, a1, au, av, dQ, dR, dS int32
	var dT, dU, a2, dV, dW, dX, dY, dZ, n, d0, aw, d1, d2, a3, d3, d4 int32
	var a4, a5, d5, d6, d7, d8, d9, ea, I, eb, ec, ed int32
	o = 0
	a6 = m.G1
	if a6 == 2 {
		goto o
	}
	q = l0
	J = l1
	ax = o
	ay = o
p:
	bf = m.G1
	if bf == 2 {
		goto q
	}
	K = o
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	k = ax
	L = ay
t:
	bp = m.G1
	aA = 0
	if base.B2i32(bp == aA)|base.B2i32(K == aA) != 0 {
		goto u
	}
	aw = q
v:
	d1 = m.G1
	if d1 == 0 {
		goto w
	}
x:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(K == 1) != 0 {
		goto y
	}
z:
	d4 = m.G1
	if d4 == 0 {
		goto A
	}
	m.StepsLeft = b
	return
o:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	be = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = bb
	J = be
	ax = bc
	ay = bd
	goto p
g:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = a5
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = L
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	m.StepsLeft = b
	return
q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	K = bl
	goto r
s:
	bn = m.G0
	az = bn - 16
	m.G0 = az
	bo = *(*int32)(unsafe.Add(a, _consts[49]))
	k = az
	L = bo
	goto t
u:
	bq = m.G1
	if bq == 2 {
		goto B
	}
	f = q
C:
	bx = m.G1
	if bx == 2 {
		goto D
	}
	r = o
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
G:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(r == aB) != 0 {
		goto H
	}
	W = f
I:
	cm = m.G1
	if cm == 0 {
		n = W
		goto a
	}
	X = W
J:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(r == 1) != 0 {
		goto K
	}
	ah = X
L:
	c4 = m.G1
	if c4 == 0 {
		n = ah
		goto a
	}
	ai = ah
M:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(r == 2) != 0 {
		goto N
	}
	as = ai
O:
	dM = m.G1
	if dM == 0 {
		n = as
		goto a
	}
	j = as
P:
	dN = m.G1
	if dN == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d0 = m.G1
	if d0 == 1 {
		a4 = q
		a5 = 0
		goto g
	}
	aw = n
	goto v
B:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	f = bw
	goto C
c:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = av
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + a2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = au
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + a2
	n = 0
	goto a
D:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	r = bD
	goto E
F:
	switch f {
	case 0:
	default:
		j = f
		goto P
	case 2:
		X = f
		goto J
	case 6:
		ai = f
		goto M
	}
	goto G
H:
	aC = 0
	bG = m.G1
	if bG == 2 {
		goto R
	}
	s = 16872611
	g = 5
	aD = aC
S:
	bO = m.G1
	if bO == 2 {
		goto T
	}
	t = aC
U:
	bV = m.G1
	if bV == 0 {
		goto V
	}
	c = aD
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
	P = s
Y:
	bY = m.G1
	aF = 0
	if base.B2i32(bY == aF)|base.B2i32(t == aF) != 0 {
		goto Z
	}
aa:
	b0 = m.G1
	if b0 == 0 {
		goto ab
	}
	u = P
h:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	v = u
ad:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(t == 1) != 0 {
		goto ae
	}
	Q = v
af:
	b7 = m.G1
	if b7 == 0 {
		goto ag
	}
	w = Q
	R = g
ah:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(t == 2) != 0 {
		goto ai
	}
	aH = w
aj:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cl = m.G1
	if cl == 1 {
		au = f
		av = 0
		goto c
	}
	W = aI
	goto I
R:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	bM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	s = bL
	g = bN
	aD = bM
	goto S
d:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = U
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(V))) = S
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = c
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	aI = 0
	goto i
T:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	t = bU
	goto U
V:
	bW = m.G0
	O = bW - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 1610612736
	c = O
	goto W
X:
	if s != 0 {
		u = s
		goto h
	}
	aE = 17012653
	if g == 0 {
		u = aE
		goto h
	}
	P = aE
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4010(m, 16908551, 755, 16820208, 16950909)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		S = P
		T = g
		U = 0
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b2 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b2
	b3 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(b3)
	v = c + 4
	goto ad
ae:
	m.StepsLeft = b - 1
	b5 = Fn7522(m, v)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b6 = m.G1
	if b6 == aG {
		S = v
		T = g
		U = aG
		goto d
	}
	Q = b5
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	w = c + 4
	R = c + 30
	goto ah
ai:
	m.StepsLeft = b - 1
	b9 = Fn7506(m, 18725168, w, R)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		S = w
		T = R
		U = 2
		goto d
	}
	aH = b9
	goto aj
ak:
	m.G0 = c + 32
	aI = aH
	goto i
K:
	aJ = 0
	co = m.G1
	if co == 2 {
		goto al
	}
	x = 16850025
	h = 3
	aK = aJ
am:
	cw = m.G1
	if cw == 2 {
		goto an
	}
	y = aJ
ao:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
	d = aK
aq:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	aa = x
as:
	cG = m.G1
	aM = 0
	if base.B2i32(cG == aM)|base.B2i32(y == aM) != 0 {
		goto at
	}
au:
	cI = m.G1
	if cI == 0 {
		goto av
	}
	z = aa
j:
	cJ = m.G1
	if cJ == 0 {
		goto aw
	}
	A = z
ax:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(y == 1) != 0 {
		goto ay
	}
	ab = A
az:
	cP = m.G1
	if cP == 0 {
		goto aA
	}
	B = ab
	ac = h
aB:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(y == 2) != 0 {
		goto aC
	}
	aO = B
aD:
	cT = m.G1
	if cT == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = 1
	c3 = m.G1
	if c3 == aQ {
		au = X
		av = aQ
		goto c
	}
	ah = aP
	goto L
al:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	cu = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	x = ct
	h = cv
	aK = cu
	goto am
e:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = af
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = d
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	aP = 0
	goto k
an:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	y = cC
	goto ao
ap:
	cE = m.G0
	Z = cE - 32
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 1610612736
	d = Z
	goto aq
ar:
	if x != 0 {
		z = x
		goto j
	}
	aL = 17012653
	if h == 0 {
		z = aL
		goto j
	}
	aa = aL
	goto as
at:
	m.StepsLeft = b - 1
	Fn4010(m, 16908551, 755, 16820208, 16950909)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		ad = aa
		ae = h
		af = 0
		goto e
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	cK = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cK
	cL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(cL)
	A = d + 4
	goto ax
ay:
	m.StepsLeft = b - 1
	cN = Fn7522(m, A)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cO = m.G1
	if cO == aN {
		ad = A
		ae = h
		af = aN
		goto e
	}
	ab = cN
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	B = d + 4
	ac = d + 30
	goto aB
aC:
	m.StepsLeft = b - 1
	cR = Fn7506(m, 18725168, B, ac)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		ad = B
		ae = ac
		af = 2
		goto e
	}
	aO = cR
	goto aD
aE:
	m.G0 = d + 32
	aP = aO
	goto k
N:
	aR = 0
	c6 = m.G1
	if c6 == 2 {
		goto aF
	}
	C = 16866442
	i = 4
	aS = aR
aG:
	de = m.G1
	if de == 2 {
		goto aH
	}
	D = aR
aI:
	dl = m.G1
	if dl == 0 {
		goto aJ
	}
	e = aS
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	al = C
aM:
	do = m.G1
	aU = 0
	if base.B2i32(do == aU)|base.B2i32(D == aU) != 0 {
		goto aN
	}
aO:
	dq = m.G1
	if dq == 0 {
		goto aP
	}
	E = al
l:
	dr = m.G1
	if dr == 0 {
		goto aQ
	}
	F = E
aR:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(D == 1) != 0 {
		goto aS
	}
	am = F
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
	G = am
	an = i
aV:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(D == 2) != 0 {
		goto aW
	}
	aW = G
aX:
	dB = m.G1
	if dB == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dL = m.G1
	if dL == 1 {
		au = ai
		av = 2
		goto c
	}
	as = aX
	goto O
aF:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	dc = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	C = db
	i = dd
	aS = dc
	goto aG
f:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aq
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = e
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	aX = 0
	goto m
aH:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	D = dk
	goto aI
aJ:
	dm = m.G0
	ak = dm - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 1610612736
	e = ak
	goto aK
aL:
	if C != 0 {
		E = C
		goto l
	}
	aT = 17012653
	if i == 0 {
		E = aT
		goto l
	}
	al = aT
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4010(m, 16908551, 755, 16820208, 16950909)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		ao = al
		ap = i
		aq = 0
		goto f
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	ds = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ds
	dt = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+30)) = uint16(dt)
	F = e + 4
	goto aR
aS:
	m.StepsLeft = b - 1
	dv = Fn7522(m, F)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dw = m.G1
	if dw == aV {
		ao = F
		ap = i
		aq = aV
		goto f
	}
	am = dv
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = am
	G = e + 4
	an = e + 30
	goto aV
aW:
	m.StepsLeft = b - 1
	dz = Fn7506(m, 18725168, G, an)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		ao = G
		ap = an
		aq = 2
		goto f
	}
	aW = dz
	goto aX
aY:
	m.G0 = e + 32
	aX = aW
	goto m
Q:
	if j == 0 {
		goto n
	}
	if j&3 != 0 {
		goto n
	}
	l = j + 4
b:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H == 0 {
		goto aZ
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if dO&8220 != 0 {
		goto a0
	}
	a0 = H
a1:
	a1 = a0
a2:
	n = a1
	goto a
n:
	switch j {
	case 0:
		l = 18723716
		goto b
	default:
	case 2:
		goto a3
	case 6:
		goto a4
	}
	if j&1 != 0 {
		goto a5
	}
	aY = 18725212
a6:
	l = aY
	goto b
a4:
	l = 18723712
	goto b
a3:
	l = 18723708
	goto b
a5:
	aY = 18723644
	goto a6
aZ:
	a1 = 0
	goto a2
a0:
	aZ = H
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(aZ+20)))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if dP&8220 != 0 {
		aZ = at
		goto a7
	}
	a0 = at
	goto a1
w:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	goto x
y:
	m.StepsLeft = b - 1
	Fn3986(m, L, 16962025, k)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	d3 = m.G1
	if d3 == a3 {
		a4 = aw
		a5 = a3
		goto g
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aT, aU, aV, aW, aX, e, aY, aZ, a0, a1, a2, a3, a4, a5, d int32
	var h, q, i, am, an, ao, ap, a6, a7, a8, a9, ba, bb, bc, r, bd int32
	var be, aq, bf, ar, as, at, au, av, aw, c, k, l, s, bg, ax, n int32
	var t, bh, ay, O, bi, az, aA, o, bj, aB, P, bk, aC, u, bl, bm int32
	var bn, bo, bp, v, bq, br, bs, bt, g, aD, aE, aF, bu, bv, bw, bx int32
	var by, bz, bA, aG, bB, bC, Q, aH, p, bD, bE, R, w, S, T, bF int32
	var aI, bG, bH, x, bI, aJ, bJ, bK, U, bL, bM, bN, bO, bP, bQ, y int32
	var bR, bS, bT, aK, bU, z, bV, bW, A, bX, bY, bZ, b0, b1, b2, B int32
	var b3, b4, b5, b6, C, V, W, D, b7, b8, b9, ca, cb, cc, cd, E int32
	var ce, cf, aL, cg, aM, ch, ci, F, cj, ck, aN, cl, X, cm, cn, co int32
	var Y, Z, cp, cq, cr, cs, ct, cu, G, cv, cw, cx, aO, cy, cz, aP int32
	var aa, cA, cB, ab, ac, cC, cD, cE, cF, cG, cH, H, cI, cJ, cK, cL int32
	var I, ad, ae, J, cM, cN, cO, cP, cQ, cR, cS, K, cT, cU, aQ, cV int32
	var aR, cW, cX, L, cY, cZ, aS, c0, af, c1, c2, c3, ag, ah, c4, c5 int32
	var c6, c7, c8, c9, N, da, db, dc, dd, de, ai, aj, ak, al, df, dg int32
	var dh, di, dj, dk, f, dl, dm, dn int32
	j = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	d = l0
	h = l1
	q = l2
	i = l3
	am = j
	an = j
	ao = j
	ap = j
k:
	a6 = m.G1
	if a6 == 2 {
		goto l
	}
	r = j
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	c = am
	k = an
	l = ao
	s = ap
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	o = d
q:
	bj = m.G1
	if k != 0 {
		goto r
	}
	aB = 1
s:
	P = 0
	bk = m.G1
	if base.B2i32(bk == P)|base.B2i32(r == P) != 0 {
		goto t
	}
	aC = P
u:
	if aC != 0 {
		goto v
	}
	z = k
w:
	bV = m.G1
	if bV == 0 {
		goto x
	}
	A = o
y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(r == 1) != 0 {
		goto z
	}
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	aP = A
	aa = z
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	ab = aP
	ac = h
E:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
G:
	de = m.G1
	if de == 0 {
		goto H
	}
	m.StepsLeft = b
	return
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 32
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aY
	h = a5
	q = aZ
	i = a0
	am = a1
	an = a2
	ao = a3
	ap = a4
	goto k
c:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = al
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 32
	m.StepsLeft = b
	return
l:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	r = bc
	goto m
n:
	be = m.G0
	aq = be + -64
	m.G0 = aq
	bf = *(*int32)(unsafe.Add(a, _consts[50]))
	if d != 0 {
		goto I
	}
	ar = 16872611
J:
	if d == 6 {
		goto K
	}
	as = ar
L:
	if d == 2 {
		goto M
	}
	at = as
N:
	if i != 0 {
		goto O
	}
	au = 16872611
P:
	if i == 6 {
		goto Q
	}
	av = au
R:
	if i == 2 {
		goto S
	}
	aw = av
T:
	c = aq
	k = aw
	l = at
	s = bf
	goto o
I:
	ar = 0
	goto J
K:
	as = 16866442
	goto L
M:
	at = 16850025
	goto N
O:
	au = 0
	goto P
Q:
	av = 16866442
	goto R
S:
	aw = 16850025
	goto T
p:
	if l != 0 {
		aP = d
		aa = k
		goto C
	}
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	n = d + 4
a:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if t == 0 {
		goto U
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bh&8220 != 0 {
		goto V
	}
	az = t
W:
	aA = az
X:
	o = aA
	goto q
f:
	switch d {
	case 0:
		n = 18723716
		goto a
	default:
	case 2:
		goto Y
	case 6:
		goto Z
	}
	if d&1 != 0 {
		goto aa
	}
	ax = 18725212
ab:
	n = ax
	goto a
Z:
	n = 18723712
	goto a
Y:
	n = 18723708
	goto a
aa:
	ax = 18723644
	goto ab
U:
	aA = 0
	goto X
V:
	ay = t
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(ay+20)))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if bi&8220 != 0 {
		ay = O
		goto ac
	}
	az = O
	goto W
r:
	aB = bj
	goto s
t:
	aC = aB
	goto u
v:
	u = 0
	bl = m.G1
	if bl == 2 {
		goto ad
	}
	g = i
	aD = u
	aE = u
	aF = u
ae:
	bu = m.G1
	if bu == 2 {
		goto af
	}
	aG = u
ag:
	bB = m.G1
	if bB == 0 {
		goto ah
	}
	R = g
	w = aD
	S = aE
	T = aF
ai:
	bF = m.G1
	aI = 0
	if base.B2i32(bF == aI)|base.B2i32(aG == aI) != 0 {
		goto aj
	}
	x = w
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bU = m.G1
	if bU == 1 {
		ai = o
		aj = h
		ak = k
		al = 0
		goto c
	}
	z = aK
	goto w
ad:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	br = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	g = bq
	aD = br
	aE = bt
	aF = bs
	goto ae
am:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	aK = 0
	goto g
af:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	aG = bA
	goto ag
ah:
	bC = m.G0
	Q = bC - 16
	m.G0 = Q
	if g == 0 {
		goto h
	}
	if g&3 != 0 {
		goto h
	}
	p = g + 4
b:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	bE = Fn6049(m, bD)
	a = m.M
	b = m.StepsLeft
	R = 0
	w = bE
	S = Q + 15
	T = Q
	goto ai
h:
	switch g {
	case 0:
		p = 18723716
		goto b
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	if g&1 != 0 {
		goto ap
	}
	aH = 18725212
aq:
	p = aH
	goto b
ao:
	p = 18723712
	goto b
an:
	p = 18723708
	goto b
ap:
	aH = 18723644
	goto aq
aj:
	m.StepsLeft = b - 1
	bG = Fn8423(m, w, S, 4637)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto am
	}
	x = bG
	goto ak
al:
	if x == 2 {
		U = R
		goto i
	}
	aJ = x + 16
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if bJ&32 == 0 {
		U = aJ
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	U = bK
i:
	m.G0 = T + 16
	aK = U
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	bW = *(*int32)(unsafe.Add(a, _consts[49]))
	A = bW
	goto y
z:
	bY = m.G1
	if bY == 2 {
		goto ar
	}
	C = s
	V = A
	W = 16961942
	D = c
as:
	b7 = m.G1
	if b7 == 2 {
		goto at
	}
	E = 0
au:
	ce = m.G1
	if ce == 0 {
		goto av
	}
aw:
	cg = m.G1
	aM = 0
	if base.B2i32(cg == aM)|base.B2i32(E == aM) != 0 {
		goto ax
	}
	F = C
ay:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(E == 1) != 0 {
		goto az
	}
	X = F
aA:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(E == 2) != 0 {
		goto aB
	}
aC:
	co = m.G1
	if co == 0 {
		goto aD
	}
aE:
	aO = 1
	cy = m.G1
	if cy == aO {
		ai = A
		aj = h
		ak = z
		al = aO
		goto c
	}
	goto A
ar:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = b3
	V = b4
	W = b5
	D = b6
	goto as
d:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = Z
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = D
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	goto aE
at:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	E = cd
	goto au
av:
	cf = m.G0
	aL = cf - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = D
	goto aw
ax:
	m.StepsLeft = b - 1
	ch = Fn7432(m, C, W, D)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		Y = C
		Z = 0
		goto d
	}
	F = ch
	goto ay
az:
	m.StepsLeft = b - 1
	ck = Fn3990(m, V, F)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cl = m.G1
	if cl == aN {
		Y = F
		Z = aN
		goto d
	}
	X = ck
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4115(m, X)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		Y = X
		Z = 2
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	cB = *(*int32)(unsafe.Add(a, _consts[49]))
	ab = cB
	ac = c + 32
	goto E
F:
	cD = m.G1
	if cD == 2 {
		goto aF
	}
	I = s
	ad = ab
	ae = 16961900
	J = ac
aG:
	cM = m.G1
	if cM == 2 {
		goto aH
	}
	K = 0
aI:
	cT = m.G1
	if cT == 0 {
		goto aJ
	}
aK:
	cV = m.G1
	aR = 0
	if base.B2i32(cV == aR)|base.B2i32(K == aR) != 0 {
		goto aL
	}
	L = I
aM:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(K == 1) != 0 {
		goto aN
	}
	af = L
aO:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(K == 2) != 0 {
		goto aP
	}
aQ:
	c3 = m.G1
	if c3 == 0 {
		goto aR
	}
aS:
	dd = m.G1
	if dd == 1 {
		ai = ab
		aj = ac
		ak = aa
		al = 2
		goto c
	}
	goto G
aF:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(H)))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cI
	ad = cJ
	ae = cK
	J = cL
	goto aG
e:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ah
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = J
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	goto aS
aH:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	K = cS
	goto aI
aJ:
	cU = m.G0
	aQ = cU - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = J
	goto aK
aL:
	m.StepsLeft = b - 1
	cW = Fn7432(m, I, ae, J)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		ag = I
		ah = 0
		goto e
	}
	L = cW
	goto aM
aN:
	m.StepsLeft = b - 1
	cZ = Fn3990(m, ad, L)
	a = m.M
	b = m.StepsLeft
	aS = 1
	c0 = m.G1
	if c0 == aS {
		ag = L
		ah = aS
		goto e
	}
	af = cZ
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4115(m, af)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ag = af
		ah = 2
		goto e
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6, a7, a8, a9, c, d int32
	var x, ae, af, J, K, ba, bb, bc, bd, be, bf, bg, j, bh, bi, ag int32
	var y, f, bj, L, ah, bk, ai, N, aj, bl, bm, z, o, O, bn, ak int32
	var P, bo, bp, bq, br, bs, al, bt, bu, k, am, bv, bw, bx, by, bz int32
	var bA, bB, Q, bC, an, A, ao, bD, B, bE, ap, bF, bG, R, bH, p int32
	var aq, bI, bJ, S, bK, bL, ar, bM, as, bN, at, au, av, bO, bP, bQ int32
	var bR, bS, bT, aw, bU, bV, bW, T, bX, U, bY, ax, ay, az, bZ, C int32
	var aA, aB, aC, aD, aE, g, V, h, b0, b1, D, l, b2, W, b3, b4 int32
	var X, b5, b6, b7, b8, b9, ca, aF, cb, cc, E, Y, cd, ce, cf, cg int32
	var ch, ci, cj, ck, aG, aH, cl, cm, aI, cn, co, cp, cq, cr, cs, ct int32
	var aJ, cu, cv, cw, aK, cx, aL, cy, aM, q, F, cz, cA, G, cB, cC int32
	var cD, cE, cF, cG, Z, cH, cI, cJ, H, aa, I, cK, cL, cM, cN, cO int32
	var cP, cQ, ab, cR, aN, cS, cT, cU, aO, cV, cW, aP, cX, cY, cZ, c0 int32
	var c1, c2, ac, c3, c4, c5, aQ, c6, aR, aS, aT, c7, ad, aU, aV, aW int32
	var aX, c8, c9, da, r, s, t, u, v, w, db, dc, dd, de, df, dg int32
	var i, dh, di, dj int32
	_ = cU
	n = 0
	aY = m.G1
	if aY == 2 {
		goto h
	}
	c = l0
	d = l1
	x = l2
	ae = n
	af = n
	J = n
	K = n
i:
	ba = m.G1
	if ba == 2 {
		goto j
	}
	j = n
k:
	bh = m.G1
	if bh == 0 {
		goto l
	}
	y = ae
	f = af
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	z = y
	o = J
	O = K
o:
	bn = m.G1
	ak = 0
	if base.B2i32(bn == ak)|base.B2i32(j == ak) != 0 {
		goto p
	}
	U = O
q:
	bY = m.G1
	if bY == 0 {
		g = z
		V = o
		h = U
		goto c
	}
	ax = z
	ay = o
	az = U
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	aC = ax
	aD = ay
	aE = az
t:
	g = aC
	V = aD
	h = aE
c:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	D = c
	l = V
v:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	X = D
x:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	aL = X
z:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	q = aL
	F = d
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
	G = F
D:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	aR = q
F:
	aS = aR
	aT = G
G:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	ad = aS
	aU = aT
	aV = g
	aW = l
	aX = h
I:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	da = m.G1
	if da == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a3
	d = a9
	x = a4
	ae = a5
	af = a6
	J = a7
	K = a8
	goto i
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = w
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = v
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 28
	m.StepsLeft = b
	return 0
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	j = bg
	goto k
l:
	bi = m.G0
	ag = bi - 16
	m.G0 = ag
	y = base.B2i32(c <= 0)
	f = ag
	goto m
n:
	if y != 0 {
		ax = y
		ay = J
		az = K
		goto r
	}
	L = 2
	ah = *(*int32)(unsafe.Add(a, uint32(c<<(uint(L)%32)+d-4)))
	bk = m.G0
	ai = 16
	N = bk - ai
	m.G0 = N
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	bl = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	bm = Fn8580(m, bl)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ai
	if bm != 0 {
		z = c - 1
		o = ah
		O = L
		goto o
	}
	g = c
	V = ah
	h = L
	goto c
p:
	P = 0
	bo = m.G1
	if bo == 2 {
		goto M
	}
	k = o
	am = P
N:
	bv = m.G1
	if bv == 2 {
		goto O
	}
	Q = P
P:
	bC = m.G1
	if bC == 0 {
		goto Q
	}
	A = am
	ao = P
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	B = A
T:
	bE = m.G1
	ap = 0
	if base.B2i32(bE == ap)|base.B2i32(Q == ap) != 0 {
		goto U
	}
	R = k
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	p = R
	aq = B
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
	S = aq
Z:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(Q == 1) != 0 {
		goto aa
	}
	as = p
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		r = c
		s = d
		t = z
		u = o
		v = O
		w = 0
		goto a
	}
	U = T
	goto q
M:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	bu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	k = bt
	am = bu
	goto N
d:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = av
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	T = 0
	goto b
O:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	Q = bB
	goto P
Q:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	A = an
	ao = an & 32768
	goto R
S:
	if ao != 0 {
		p = k
		aq = A
		goto X
	}
	B = int32(uint32(A)>>16) & 15
	goto T
U:
	m.StepsLeft = b - 1
	bF = Fn4738(m, k, B)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		at = k
		au = B
		av = 0
		goto d
	}
	R = bF
	goto V
W:
	T = R
	goto b
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(p+28)))
	S = bJ
	goto Z
aa:
	m.StepsLeft = b - 1
	bL = Fn4738(m, p, S)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bM = m.G1
	if bM == ar {
		at = p
		au = S
		av = ar
		goto d
	}
	as = bL
	goto ab
ac:
	T = as
	goto b
s:
	C = 0
	aA = 2
	aB = base.B2i32(c < C)
	if c < C {
		ad = c
		aU = d
		aV = C
		aW = aB
		aX = aA
		goto I
	}
	aC = C
	aD = aB
	aE = aA
	goto t
u:
	b1 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b1
	D = f + 12
	l = f + 8
	goto v
w:
	W = 1
	m.StepsLeft = b - 1
	b3 = Fn3470(m, h, D, W, l)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == W {
		r = D
		s = d
		t = g
		u = l
		v = h
		w = W
		goto a
	}
	X = b3
	goto x
y:
	b6 = m.G1
	if b6 == 2 {
		goto ad
	}
	E = g
	Y = d
ae:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto af
	}
	aG = 0
ag:
	if base.B2i32(cd == 0)|base.B2i32(aG == 0) != 0 {
		goto ah
	}
	aI = E
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = m.G1
	if cx == 1 {
		r = X
		s = d
		t = g
		u = l
		v = h
		w = 2
		goto a
	}
	aL = aK
	goto z
ad:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)))
	cc = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	E = cb
	Y = cc
	goto ae
ak:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aH
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = E
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = Y
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	aK = 0
	goto e
af:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aG = ck
	goto ag
ah:
	aH = 0
	m.StepsLeft = b - 1
	cl = Fn8690(m, E, Y, aH)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto ak
	}
	aI = cl
	goto ai
aj:
	aK = aI
	goto e
A:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = aM
	F = base.B2i32(aM == 10)
	goto B
C:
	if F != 0 {
		aS = q
		aT = F
		goto G
	}
	cA = *(*int32)(unsafe.Add(a, _consts[52]))
	G = cA
	goto D
E:
	cC = m.G1
	if cC == 2 {
		goto al
	}
	H = x
	aa = G
	I = q
am:
	cK = m.G1
	if cK == 2 {
		goto an
	}
	ab = 0
ao:
	cR = m.G1
	aN = 0
	if base.B2i32(cR == aN)|base.B2i32(ab == aN) != 0 {
		goto ap
	}
aq:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ab == 1) != 0 {
		goto ar
	}
as:
	cW = m.G1
	if cW == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c6 = m.G1
	if c6 == 1 {
		r = q
		s = G
		t = g
		u = l
		v = h
		w = 3
		goto a
	}
	aR = aQ
	goto F
al:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	H = cH
	aa = cI
	I = cJ
	goto am
g:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aP
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = H
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = I
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	aQ = 0
	goto f
an:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ab = cQ
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn8491(m, H)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aP = 0
		goto g
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	cU = Fn8494(m, H, aa, I)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cV = m.G1
	if cV == aO {
		aP = aO
		goto g
	}
	goto as
at:
	aQ = I
	goto f
H:
	m.G0 = f + 16
	m.StepsLeft = b
	return x
J:
	m.StepsLeft = b - 1
	Fn8594(m, ad, 0, -1)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		r = ad
		s = aU
		t = aV
		u = aW
		v = aX
		w = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, c, d, Y, Z, aV int32
	var aW, aX, aY, aZ, a0, a1, e, a2, a3, g, q, a4, aa, a5, a6, r int32
	var a7, a8, s, a9, J, ba, bb, bc, bd, be, t, bf, bg, bh, bi, K int32
	var u, ab, ac, bj, bk, bl, bm, bn, bo, bp, ad, bq, br, L, ae, N int32
	var O, bs, af, ag, bt, bu, ah, bv, bw, bx, by, bz, bA, bB, v, bC int32
	var bD, bE, ai, aj, bF, w, bG, ak, bH, al, am, bI, an, ao, ap, P int32
	var bJ, bK, x, bL, bM, bN, bO, bP, bQ, aq, bR, bS, y, Q, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, ar, b1, b2, as, b3, b4, b5, b6, b7, b8 int32
	var b9, at, ca, cb, cc, au, cd, z, ce, n, cf, cg, A, ch, R, ci int32
	var cj, ck, cl, cm, B, cn, co, cp, cq, C, S, T, U, cr, cs, ct int32
	var cu, cv, cw, cx, cy, av, aw, cz, cA, ax, cB, cC, cD, cE, cF, cG int32
	var cH, D, cI, cJ, cK, ay, cL, az, f, cM, cN, E, cO, cP, cQ, cR int32
	var cS, cT, aA, cU, cV, F, V, cW, cX, cY, cZ, c0, c1, c2, c3, aB int32
	var W, aC, c4, c5, aD, c6, c7, c8, c9, da, db, dc, aE, dd, de, df int32
	var aF, dg, o, aG, dh, G, di, dj, dk, dl, aH, dm, aI, aJ, aK, dn int32
	var aL, X, do, h, i, j, k, l, dp, dq, dr, ds, dt, du, H, dv int32
	var dw, dx int32
	I = 0
	aM = m.G1
	if aM == 2 {
		goto g
	}
	c = l0
	d = l1
	Y = I
	Z = I
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	e = I
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	g = Y
	q = Z
l:
	a4 = m.G1
	aa = 0
	if base.B2i32(a4 == aa)|base.B2i32(e == aa) != 0 {
		goto m
	}
	r = q
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	s = r
p:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	w = s
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	ak = w
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	an = g
	ao = ak
v:
	ap = an
	P = ao
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	x = ap
y:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	z = x
A:
	ce = m.G1
	if ce != 0 {
		goto B
	}
	n = base.B2i32(z != 2)
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	A = z
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	az = A
G:
	f = az
H:
	cM = m.G1
	if cM == 0 {
		goto I
	}
	E = d
J:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	o = E
L:
	aG = 0
	dh = m.G1
	if dh != 0 {
		goto M
	}
	G = base.B2i32(f&1 == aG)
N:
	di = m.G1
	if G|di != 0 {
		goto O
	}
	aJ = base.B2i32(o != f)
P:
	if aJ != 0 {
		goto Q
	}
	aK = 6
R:
	dn = m.G1
	if dn != 0 {
		goto S
	}
	aL = aK
T:
	X = aL
b:
	do = m.G1
	if do == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	c = aR
	d = aU
	Y = aS
	Z = aT
	goto h
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = l
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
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
	e = a1
	goto j
k:
	a3 = *(*int32)(unsafe.Add(a, _consts[53]))
	g = 0
	q = a3
	goto l
m:
	m.StepsLeft = b - 1
	a5 = Fn6068(m, d, q)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		h = c
		i = d
		j = g
		k = q
		l = 0
		goto a
	}
	r = a5
	goto n
o:
	if r != 0 {
		ak = r
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[54]))
	s = a8
	goto p
q:
	J = 0
	ba = m.G1
	if ba == 2 {
		goto V
	}
	K = d
	u = s
	ab = J
	ac = J
W:
	bj = m.G1
	if bj == 2 {
		goto X
	}
	ad = J
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	N = ab
	O = ac
aa:
	bs = m.G1
	af = 0
	if base.B2i32(bs == af)|base.B2i32(ad == af) != 0 {
		goto ab
	}
	ah = u
ac:
	bv = m.G1
	if bv == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 1
	bF = m.G1
	if bF == aj {
		h = c
		i = d
		j = g
		k = s
		l = aj
		goto a
	}
	w = ai
	goto r
V:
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
	K = bf
	u = bg
	ab = bi
	ac = bh
	goto W
ae:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ag
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = N
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	ai = 0
	goto c
X:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ad = bp
	goto Y
Z:
	br = m.G0
	L = br - 16
	m.G0 = L
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ae
	N = ae
	O = L
	goto aa
ab:
	ag = 0
	m.StepsLeft = b - 1
	bt = Fn8628(m, N, K, u, ag)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto ae
	}
	ah = bt
	goto ac
ad:
	m.G0 = O + 16
	ai = ah
	goto c
s:
	if w != 0 {
		ap = g
		P = w
		goto w
	}
	X = g
	goto b
u:
	al = 6
	am = *(*int32)(unsafe.Add(a, _consts[53]))
	bI = base.B2i32(am == c)
	if am == c {
		X = al
		goto b
	}
	an = al
	ao = bI
	goto v
x:
	bK = *(*int32)(unsafe.Add(a, _consts[54]))
	x = bK
	goto y
z:
	bM = m.G1
	if bM == 2 {
		goto af
	}
	y = d
	Q = x
ag:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto ah
	}
	ar = 0
ai:
	if base.B2i32(bT == 0)|base.B2i32(ar == 0) != 0 {
		goto aj
	}
	as = y
ak:
	b3 = m.G1
	if b3 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		h = c
		i = d
		j = x
		k = P
		l = 2
		goto a
	}
	z = au
	goto A
af:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	bS = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	y = bR
	Q = bS
	goto ag
am:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(at))) = y
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Q
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	au = 0
	goto d
ah:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ar = b0
	goto ai
aj:
	m.StepsLeft = b - 1
	b1 = Fn8478(m, y, Q, 2)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto am
	}
	as = b1
	goto ak
al:
	au = as
	goto d
B:
	n = P
	goto C
D:
	if n != 0 {
		f = z
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, _consts[54]))
	A = cg
	goto E
F:
	R = 0
	ci = m.G1
	if ci == 2 {
		goto an
	}
	C = d
	S = A
	T = R
	U = R
ao:
	cr = m.G1
	cs = m.G1
	if cs == 2 {
		goto ap
	}
	av = R
aq:
	if base.B2i32(cr == 0)|base.B2i32(av == 0) != 0 {
		goto ar
	}
	ax = C
as:
	cB = m.G1
	if cB == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cL = m.G1
	if cL == 1 {
		h = c
		i = d
		j = A
		k = n
		l = 3
		goto a
	}
	az = ay
	goto G
an:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	co = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = cn
	S = co
	T = cp
	U = cq
	goto ao
au:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = U
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	ay = 0
	goto e
ap:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	av = cy
	goto aq
ar:
	aw = 1
	m.StepsLeft = b - 1
	cz = Fn8642(m, C, S, T, U, aw)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aw {
		goto au
	}
	ax = cz
	goto as
at:
	ay = ax
	goto e
I:
	cN = *(*int32)(unsafe.Add(a, _consts[55]))
	E = cN
	goto J
K:
	cP = m.G1
	if cP == 2 {
		goto av
	}
	F = c
	V = E
aw:
	cW = m.G1
	cX = m.G1
	if cX == 2 {
		goto ax
	}
	aB = 0
ay:
	if base.B2i32(cW == 0)|base.B2i32(aB == 0) != 0 {
		goto az
	}
	aD = F
aA:
	c6 = m.G1
	if c6 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dg = m.G1
	if dg == 1 {
		h = c
		i = E
		j = f
		k = n
		l = 4
		goto a
	}
	o = aF
	goto L
av:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(aA)))
	cV = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	F = cU
	V = cV
	goto aw
aC:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = W
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = F
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = V
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	aF = 0
	goto f
ax:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aB = c3
	goto ay
az:
	W = 0
	aC = 1
	m.StepsLeft = b - 1
	c4 = Fn8531(m, F, V, W, aC, W)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == aC {
		goto aC
	}
	aD = c4
	goto aA
aB:
	aF = aD
	goto f
M:
	G = c
	goto N
O:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 5) != 0 {
		goto aD
	}
	aH = G
aE:
	dm = m.G1
	if dm != 0 {
		goto aF
	}
	aI = base.B2i32(aH == 0)
aG:
	aJ = aI
	goto P
aD:
	m.StepsLeft = b - 1
	dk = Fn3116(m, f, o)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		h = G
		i = o
		j = f
		k = n
		l = 5
		goto a
	}
	aH = dk
	goto aE
aF:
	aI = o
	goto aG
Q:
	aK = aG
	goto R
S:
	aL = f
	goto T
U:
	m.StepsLeft = b
	return X
}
func Fn4149(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, au, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, b, X, Y int32
	var Z, k, e, aF, aG, aH, aI, aJ, aK, aL, p, aM, aN, aa, E, l int32
	var aO, F, aP, q, r, aQ, G, ab, H, aR, ac, I, aS, aT, aU, aV int32
	var aW, ad, aX, aY, ae, af, aZ, a0, a1, a2, a3, a4, a5, ag, a6, a7 int32
	var ah, a8, s, t, a9, ba, ai, u, bb, aj, bc, bd, ak, J, be, bf int32
	var bg, bh, bi, bj, bk, al, bl, bm, bn, am, bo, d, bp, bq, an, br int32
	var ao, h, v, bs, K, bt, w, n, o, bu, bv, ap, bw, x, bx, by int32
	var aq, i, y, z, A, ar, bz, as, L, N, O, P, B, bA, bB, bC int32
	var C, Q, bD, bE, bF, at, D, bG, R, S, T, U, V, W, bH, bI int32
	var bJ, bK, bL, bM, j, bN, bO, bP int32
	f = 0
	au = m.G1
	if au == 2 {
		goto h
	}
	b = l0
	X = f
	Y = f
	Z = f
	k = f
	e = f
i:
	aF = m.G1
	if aF == 2 {
		goto j
	}
	p = f
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	E = X
	l = Z
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	q = E
	r = Y
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	H = q
q:
	aR = m.G1
	ac = 0
	if base.B2i32(aR == ac)|base.B2i32(p == ac) != 0 {
		goto r
	}
	d = r
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	h = H
	v = k
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	w = d
	n = v
	o = e
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
	x = w
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	aq = h
A:
	i = aq
	y = x
	z = n
	A = o
a:
	if i != 0 {
		goto B
	}
	ar = b + 16
C:
	bz = m.G1
	if bz != 0 {
		goto D
	}
	as = ar
E:
	L = i
	N = y
	O = z
	P = A
	B = as
d:
	bA = m.G1
	if bA == 0 {
		goto F
	}
	C = B
	Q = L
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(p == 2) != 0 {
		goto H
	}
	at = C
I:
	D = at
b:
	bG = m.G1
	if bG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = az
	X = aA
	Y = aE
	Z = aB
	k = aC
	e = aD
	goto i
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = W
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = V
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	m.StepsLeft = c
	return 0
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	p = aL
	goto k
l:
	aN = m.G0
	aa = aN - 16
	m.G0 = aa
	E = base.B2i32(b == 0)
	l = aa
	goto m
n:
	if E != 0 {
		D = b
		goto b
	}
	if b&3 != 0 {
		D = b
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = base.B2i32(F&31 != 3)
	if F&31 != 3 {
		D = b
		goto b
	}
	q = base.B2i32(F&65536 == 0)
	r = aP
	goto o
p:
	if q == 0 {
		goto K
	}
	ab = q
L:
	L = ab
	N = r
	O = k
	P = e
	B = b + 16
	goto d
M:
	H = G
	goto q
K:
	G = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if G != 0 {
		goto M
	}
	ab = G
	goto L
r:
	I = 0
	aS = m.G1
	if aS == 2 {
		goto N
	}
	ae = I
	af = I
O:
	aZ = m.G1
	if aZ == 2 {
		goto P
	}
	ag = I
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	s = ae
	t = af
S:
	a9 = m.G1
	if a9 == 0 {
		goto T
	}
	u = s
U:
	bb = m.G1
	aj = 0
	if base.B2i32(bb == aj)|base.B2i32(ag == aj) != 0 {
		goto V
	}
	ak = u
W:
	J = ak
e:
	be = m.G1
	if be == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = m.G1
	if bo == 1 {
		R = b
		S = H
		T = r
		U = k
		V = e
		W = 0
		goto c
	}
	d = am
	goto s
N:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = aX
	af = aY
	goto O
Y:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	am = 0
	goto f
P:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ag = a5
	goto Q
R:
	a7 = m.G0
	ah = a7 - 16
	m.G0 = ah
	a8 = *(*int32)(unsafe.Add(a, _consts[44]))
	s = a8
	t = ah
	goto S
T:
	if s == 0 {
		goto Z
	}
	ba = *(*int32)(unsafe.Add(a, _consts[45]))
	if ba == 0 {
		J = s
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ai
	u = ai
	goto U
Z:
	J = 18707840
	goto e
V:
	m.StepsLeft = c - 1
	bc = Fn8858(m, u)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto Y
	}
	ak = bc
	goto W
X:
	m.G0 = t + 16
	am = J
	goto f
t:
	if d == 0 {
		goto g
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bq != 0 {
		goto g
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if an == 0 {
		L = an
		N = d
		O = k
		P = e
		B = b + 16
		goto d
	}
g:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ao = 0
	h = ao
	v = base.B2i32(br&1 == ao)
	goto u
v:
	if v != 0 {
		i = h
		y = d
		z = v
		A = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if K == 0 {
		i = h
		y = d
		z = K
		A = e
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	w = bt
	n = K
	o = l + 12
	goto w
x:
	m.StepsLeft = c - 1
	bv = Fn7457(m, n, w, o)
	a = m.M
	c = m.StepsLeft
	ap = 1
	bw = m.G1
	if bw == ap {
		R = b
		S = h
		T = w
		U = n
		V = o
		W = ap
		goto c
	}
	x = bv
	goto y
z:
	if x == 0 {
		i = h
		y = x
		z = n
		A = o
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = by
	goto A
B:
	ar = i
	goto C
D:
	as = b
	goto E
F:
	bB = *(*int32)(unsafe.Add(a, _consts[56]))
	bC = *(*int32)(unsafe.Add(a, uint32(B+44)))
	C = bC
	Q = bB
	goto G
H:
	m.StepsLeft = c - 1
	bE = Fn3421(m, C, Q)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		R = C
		S = Q
		T = N
		U = O
		V = P
		W = 2
		goto c
	}
	at = bE
	goto I
J:
	m.G0 = l + 16
	m.StepsLeft = c
	return D
}
func Fn4218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, bD, bE, bF, bG, bH, ae, bI, bJ, bK, o, c, aO, bL, bM, bN int32
	var bO, bP, bQ, bR, e, bS, bT, aP, f, aQ, bU, aR, af, bV, z, bW int32
	var aS, ag, bX, bY, bZ, b0, b1, aT, b2, b3, A, aU, b4, b5, b6, b7 int32
	var b8, b9, ca, aV, cb, aW, j, aX, cc, cd, ce, aY, cf, cg, ah, ch int32
	var aZ, ci, cj, ck, cl, cm, cn, co, a0, cp, cq, cr, a1, cs, a2, ct int32
	var cu, B, cv, ai, cw, cx, cy, cz, cA, aj, cB, cC, cD, C, a3, ak int32
	var cE, cF, cG, cH, cI, cJ, cK, D, cL, cM, a4, p, cN, a5, cO, cP int32
	var q, cQ, E, cR, F, cS, cT, cU, G, cV, a6, cW, cX, H, cY, cZ int32
	var c0, al, c1, c2, c3, am, an, ao, c4, c5, c6, c7, c8, c9, ap, da int32
	var db, dc, a7, dd, de, I, df, J, dg, dh, di, dj, dk, aq, dl, dm int32
	var dn, r, a8, a9, do, dp, dq, dr, ds, dt, du, s, dv, dw, ba, bb int32
	var k, bc, t, dx, dy, dz, bd, dA, dB, ar, dC, K, dD, u, dE, dF int32
	var be, dG, L, dH, bf, dI, N, dJ, dK, dL, as, dM, at, dN, dO, dP int32
	var O, P, Q, dQ, dR, dS, dT, dU, dV, au, dW, dX, dY, bg, dZ, av int32
	var d0, bh, d1, d2, v, d3, R, d4, d5, d6, d7, d8, aw, d9, ea, eb int32
	var S, ax, bi, ec, ed, ee, ef, eg, eh, ei, bj, ej, ek, ay, el, bk int32
	var bl, em, en, bm, eo, ep, eq, er, es, et, eu, az, ev, ew, ex, bn int32
	var ey, T, ez, eA, eB, aA, eC, U, aB, eD, bo, eE, eF, w, x, eG int32
	var V, eH, eI, eJ, eK, eL, aC, eM, eN, eO, W, aD, bp, eP, eQ, eR int32
	var eS, eT, eU, eV, bq, eW, eX, aE, eY, br, bs, eZ, e0, bt, e1, e2 int32
	var e3, e4, e5, e6, e7, aF, e8, e9, fa, bu, fb, X, fc, aG, fd, fe int32
	var ff, fg, fh, aH, fi, fj, fk, d, aI, aJ, fl, fm, fn, fo, fp, fq int32
	var fr, y, fs, bv, ft, fu, l, fv, Y, fw, fx, n, fy, fz, bw, fA int32
	var fB, bx, fC, fD, by, fE, Z, fF, fG, fH, fI, bz, fJ, fK, aK, fL int32
	var fM, fN, aa, ab, ac, ad, fO, fP, fQ, fR, fS, fT, aL, fU, fV, fW int32
	var bA, fX, bB, bC, fY, g, h, i, fZ, f0, f1, f2, f3, f4, aM, f5 int32
	var f6, f7 int32
	_, _ = fz, fG
	aN = 0
	bD = m.G1
	if bD == 2 {
		goto p
	}
	o = l0
	c = l1
	aO = l2
q:
	bL = m.G1
	if bL == 2 {
		goto r
	}
	e = aN
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	f = aO
	aQ = aN
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	z = o
w:
	bW = m.G1
	aS = 0
	if base.B2i32(bW == aS)|base.B2i32(e == aS) != 0 {
		goto x
	}
	a2 = z
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	B = a2
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	de = m.G1
	if de != 0 {
		goto D
	}
	I = f + 12
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	av = I
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	v = av
I:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	T = c
K:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	aA = v
M:
	eC = m.G1
	if eC == 0 {
		bC = aA
		goto N
	}
	U = aA
	aB = T
O:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	eF = m.G1
	if eF == 0 {
		goto R
	}
	w = U
	x = aB
d:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	X = w
T:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	bB = X
V:
	bC = bB
N:
	fY = m.G1
	if fY == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	o = bI
	c = bJ
	aO = bK
	goto q
a:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = i
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = g
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = f
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 12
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
	e = bR
	goto s
t:
	bT = m.G0
	aP = bT - 16
	m.G0 = aP
	f = aP
	aQ = base.B2i32(2 <= uint32(o))
	goto u
v:
	if aQ != 0 {
		U = o
		aB = c
		goto O
	}
	aR = base.B2i32(o == 1)
	if aR == 0 {
		goto X
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = af
	bV = base.B2i32(af == 2)
	if af == 2 {
		w = bV
		x = c
		goto d
	}
	z = f + 12
	goto w
X:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	w = aR
	x = c
	goto d
x:
	ag = 0
	bX = m.G1
	if bX == 2 {
		goto Y
	}
	A = z
	aU = ag
Z:
	b4 = m.G1
	if b4 == 2 {
		goto aa
	}
	aV = ag
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	j = aU
	aX = ag
ad:
	cc = m.G1
	if cc == 0 {
		goto ae
	}
af:
	ce = m.G1
	aY = 0
	if base.B2i32(ce == aY)|base.B2i32(aV == aY) != 0 {
		goto ag
	}
	ah = j
ah:
	ch = m.G1
	if ch == 0 {
		goto ai
	}
aj:
	aZ = ah
ak:
	ci = m.G1
	if ci == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		g = z
		h = c
		i = 0
		goto a
	}
	a2 = a1
	goto y
Y:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	A = b2
	aU = b3
	goto Z
am:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = A
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = j
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	a1 = 0
	goto f
aa:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aV = ca
	goto ab
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	j = aW
	aX = base.B2i32(aW == 0)
	goto ad
ae:
	if aX != 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if cd&31 == 5 {
		aZ = j
		goto ak
	}
g:
	goto af
ag:
	m.StepsLeft = b - 1
	cf = Fn6087(m, j, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto am
	}
	ah = cf
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	goto aj
al:
	a1 = aZ
	goto f
z:
	cu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = cu
	goto A
B:
	ai = 0
	cw = m.G1
	if cw == 2 {
		goto an
	}
	C = B
	a3 = ai
	ak = ai
ao:
	cE = m.G1
	if cE == 2 {
		goto ap
	}
	D = ai
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
	p = a3
as:
	cN = m.G1
	a5 = 0
	if base.B2i32(cN == a5)|base.B2i32(D == a5) != 0 {
		goto at
	}
	q = C
au:
	cQ = m.G1
	if cQ != 0 {
		goto av
	}
	E = base.B2i32(q == -1)
aw:
	cR = m.G1
	if cR == 0 {
		goto ax
	}
	G = q
ay:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(D == 1) != 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	H = G
h:
	cY = m.G1
	if cY == 0 {
		goto aC
	}
	al = H
aD:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(D == 2) != 0 {
		goto aE
	}
aF:
	c3 = m.G1
	if c3 == 0 {
		goto aG
	}
i:
	a7 = 1
	dd = m.G1
	if dd == a7 {
		g = B
		h = c
		i = a7
		goto a
	}
	goto C
an:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	cC = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	C = cB
	a3 = cD
	ak = cC
	goto ao
e:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ao
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = an
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto i
ap:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	D = cK
	goto aq
ar:
	cM = m.G0
	a4 = cM - 16
	m.G0 = a4
	p = a4
	goto as
at:
	m.StepsLeft = b - 1
	cO = Fn3561(m, C)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		am = C
		an = ak
		ao = 0
		goto e
	}
	q = cO
	goto au
av:
	E = ak
	goto aw
ax:
	if E != 0 {
		cU = *(*int32)(unsafe.Add(a, _consts[49]))
		G = cU
		goto ay
	}
	if 3 <= uint32(q) {
		goto aH
	}
aI:
	m.G0 = p + 16
	goto i
aH:
	m.StepsLeft = b - 1
	F = Fn3568(m, q)
	a = m.M
	b = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if cS != 1 {
		H = F
		goto h
	}
	m.StepsLeft = b - 1
	cT = Fn3558(m, F)
	a = m.M
	b = m.StepsLeft
	if cT != 0 {
		H = F
		goto h
	}
	goto aI
az:
	m.StepsLeft = b - 1
	Fn3986(m, G, 16798089, 0)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cW = m.G1
	if cW == a6 {
		am = G
		an = E
		ao = a6
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	cZ = *(*int32)(unsafe.Add(a, uint32(H+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cZ
	c0 = *(*int32)(unsafe.Add(a, _consts[57]))
	al = c0
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3986(m, al, 16816804, p)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		am = al
		an = E
		ao = 2
		goto e
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	I = B
	goto E
F:
	J = 0
	dg = m.G1
	if dg == 2 {
		goto aJ
	}
	r = I
	a8 = J
	a9 = J
aK:
	do = m.G1
	if do == 2 {
		goto aL
	}
	s = J
aM:
	dv = m.G1
	if dv == 0 {
		goto aN
	}
	k = a8
	bc = J
	t = a9
aO:
	dx = m.G1
	if dx == 0 {
		goto aP
	}
aQ:
	dz = m.G1
	bd = 0
	if base.B2i32(dz == bd)|base.B2i32(s == bd) != 0 {
		goto aR
	}
	ar = k
aS:
	dC = m.G1
	if dC == 0 {
		goto aT
	}
aU:
	K = ar
aV:
	dD = m.G1
	if dD != 0 {
		goto aW
	}
	u = t + 12
aX:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(s == 1) != 0 {
		goto aY
	}
	L = K
aZ:
	dH = m.G1
	if dH == 0 {
		goto a0
	}
	N = L
a1:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(s == 2) != 0 {
		goto a2
	}
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	as = N
a5:
	dM = m.G1
	if dM == 0 {
		goto a6
	}
	at = as
a7:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(s == 3) != 0 {
		goto a8
	}
a9:
	dP = m.G1
	if dP == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dZ = m.G1
	if dZ == 1 {
		g = I
		h = c
		i = 2
		goto a
	}
	av = bg
	goto G
aJ:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	dm = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	r = dl
	a8 = dm
	a9 = dn
	goto aK
b:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = Q
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(au))) = O
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = t
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bg = 0
	goto j
aL:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	s = du
	goto aM
aN:
	dw = m.G0
	ba = dw - 16
	m.G0 = ba
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	k = bb
	bc = base.B2i32(bb == 0)
	t = ba
	goto aO
aP:
	if bc != 0 {
		goto k
	}
	if k&3 != 0 {
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if dy&31 == 5 {
		K = k
		goto aV
	}
k:
	goto aQ
aR:
	m.StepsLeft = b - 1
	dA = Fn6087(m, k, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		O = r
		P = k
		Q = 0
		goto b
	}
	ar = dA
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	goto aU
aW:
	u = r
	goto aX
aY:
	m.StepsLeft = b - 1
	dF = Fn7607(m, K, u)
	a = m.M
	b = m.StepsLeft
	be = 1
	dG = m.G1
	if dG == be {
		O = u
		P = K
		Q = be
		goto b
	}
	L = dF
	goto aZ
a0:
	if L != 0 {
		as = L
		goto a5
	}
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	dI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if dI != 0 {
		at = bf
		goto a7
	}
	N = bf
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn3986(m, N, 16867793, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		O = u
		P = N
		Q = 2
		goto b
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	m.G0 = t + 16
	bg = as
	goto j
a8:
	m.StepsLeft = b - 1
	Fn3986(m, at, 16831799, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		O = u
		P = at
		Q = 3
		goto b
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	d1 = base.B2i32(bh == 0)
	if bh == 0 {
		w = d1
		x = c
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = d2
	goto I
J:
	R = 0
	d4 = m.G1
	if d4 == 2 {
		goto bb
	}
	S = R
	ax = R
	bi = R
bc:
	ec = m.G1
	if ec == 2 {
		goto bd
	}
	bj = R
be:
	ej = m.G1
	if ej == 0 {
		goto bf
	}
	ay = bi
bg:
	el = m.G1
	bk = 0
	if base.B2i32(el == bk)|base.B2i32(bj == bk) != 0 {
		goto bh
	}
	bm = S
bi:
	eo = m.G1
	if eo == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ey = m.G1
	if ey == 1 {
		g = v
		h = c
		i = 3
		goto a
	}
	T = bn
	goto K
bb:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ea = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	S = d9
	ax = ea
	bi = eb
	goto bc
bk:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bl
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(az))) = S
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bn = 0
	goto l
bd:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bj = ei
	goto be
bf:
	ek = *(*int32)(unsafe.Add(a, _consts[8]))
	ay = ek
	goto bg
bh:
	bl = 0
	m.StepsLeft = b - 1
	em = Fn7545(m, ay, S, ax, bl)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto bk
	}
	bm = em
	goto bi
bj:
	bn = bm
	goto l
L:
	m.StepsLeft = b - 1
	eA = Fn4293(m, v, T)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		g = v
		h = T
		i = 4
		goto a
	}
	aA = eA
	goto M
P:
	bo = 1
	m.StepsLeft = b - 1
	Fn8594(m, U, 0, bo)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == bo {
		g = U
		h = aB
		i = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	V = 0
	eH = m.G1
	if eH == 2 {
		goto bl
	}
	W = V
	aD = V
	bp = V
bm:
	eP = m.G1
	if eP == 2 {
		goto bn
	}
	bq = V
bo:
	eW = m.G1
	if eW == 0 {
		goto bp
	}
	aE = bp
bq:
	eY = m.G1
	br = 0
	if base.B2i32(eY == br)|base.B2i32(bq == br) != 0 {
		goto br
	}
	bt = W
bs:
	e1 = m.G1
	if e1 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fb = m.G1
	if fb == 1 {
		g = w
		h = x
		i = 6
		goto a
	}
	X = bu
	goto T
bl:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 12
	eL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(aC)))
	eN = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	W = eM
	aD = eN
	bp = eO
	goto bm
bu:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bs
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = W
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 12
	bu = 0
	goto m
bn:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bq = eV
	goto bo
bp:
	eX = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = eX
	goto bq
br:
	bs = 0
	m.StepsLeft = b - 1
	eZ = Fn7545(m, aE, W, aD, bs)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bu
	}
	bt = eZ
	goto bs
bt:
	bu = bt
	goto m
U:
	aG = 0
	fd = m.G1
	if fd == 2 {
		goto bv
	}
	d = X
	aI = aG
	aJ = aG
bw:
	fl = m.G1
	if fl == 2 {
		goto bx
	}
	y = aG
by:
	fs = m.G1
	bv = 0
	if base.B2i32(fs == bv)|base.B2i32(y == bv) != 0 {
		goto bz
	}
	l = aJ
bA:
	fv = m.G1
	if fv != 0 {
		goto bB
	}
	Y = base.B2i32(l == 0)
bC:
	fw = m.G1
	if fw == 0 {
		goto bD
	}
	n = Y
bE:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(y == 1) != 0 {
		goto bF
	}
bG:
	fB = m.G1
	if fB == 0 {
		goto bH
	}
	Z = n
bI:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(y == 2) != 0 {
		goto bJ
	}
bK:
	fI = m.G1
	if fI == 0 {
		goto bL
	}
	bz = Z
bM:
	fJ = m.G1
	if fJ == 0 {
		goto bN
	}
	aK = d
bO:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(y == 3) != 0 {
		goto bP
	}
bQ:
	fN = m.G1
	if fN == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fX = m.G1
	if fX == 1 {
		g = X
		h = x
		i = 7
		goto a
	}
	bB = bA
	goto V
bv:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(aH)))
	fj = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	d = fi
	aI = fj
	aJ = fk
	goto bw
c:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = ad
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aa
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ac
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	bA = 0
	goto n
bx:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	y = fr
	goto by
bz:
	m.StepsLeft = b - 1
	ft = Fn9743(m, 16928969)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		aa = d
		ab = aI
		ac = aJ
		ad = 0
		goto c
	}
	l = ft
	goto bA
bB:
	Y = aI
	goto bC
bD:
	if Y != 0 {
		bz = Y
		goto bM
	}
	m.StepsLeft = b - 1
	fx = Fn9833(m, l)
	a = m.M
	b = m.StepsLeft
	n = fx
	goto bE
bF:
	m.StepsLeft = b - 1
	fz = Fn7521(m, d, n)
	a = m.M
	b = m.StepsLeft
	bw = 1
	fA = m.G1
	if fA == bw {
		aa = d
		ab = n
		ac = l
		ad = bw
		goto c
	}
	goto bG
bH:
	bx = d + 16
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fC&32 != 0 {
		goto bS
	}
	by = bx
bT:
	if n == 0 {
		goto o
	}
	if n == 0 {
		goto o
	}
	base.MemoryCopy(m, by, l, n)
o:
	fE = *(*int32)(unsafe.Add(a, _consts[58]))
	Z = fE
	goto bI
bS:
	fD = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = fD
	goto bT
bJ:
	m.StepsLeft = b - 1
	fG = Fn3590(m, d, Z)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		aa = d
		ab = Z
		ac = l
		ad = 2
		goto c
	}
	goto bK
bL:
	bA = d
	goto n
bN:
	fK = *(*int32)(unsafe.Add(a, _consts[4]))
	aK = fK
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn3986(m, aK, 16975690, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aa = aK
		ab = bz
		ac = l
		ad = 3
		goto c
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = f + 16
	m.StepsLeft = b
	return bC
}
func Fn4276(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, a5, a6, a7, a8, a9, F, ba, bb, bc, bd, c, ap, aq, q, be int32
	var bf, bg, bh, bi, bj, bk, h, bl, bm, ar, as, G, Y, bn, at, Z int32
	var bo, au, bp, bq, d, br, H, bs, I, aa, av, aw, bt, bu, ab, J int32
	var ax, i, ac, bv, bw, ay, bx, r, by, az, aA, bz, bA, ad, aB, aC int32
	var bB, bC, ae, K, L, bD, bE, bF, bG, bH, bI, af, bJ, bK, bL, N int32
	var ag, ah, bM, bN, bO, bP, bQ, bR, bS, bT, aD, aE, bU, bV, aF, bW int32
	var bX, bY, bZ, b0, b1, b2, ai, b3, b4, b5, aG, b6, aH, f, j, k int32
	var l, b7, O, b8, b9, ca, cb, cc, P, cd, ce, cf, cg, e, aI, aJ int32
	var Q, ch, ci, cj, ck, cl, cm, cn, n, co, cp, aK, cq, s, o, cr int32
	var aL, cs, aM, ct, cu, p, cv, aN, cw, aj, aO, ak, R, cx, cy, aP int32
	var cz, S, cA, T, al, cB, cC, cD, t, u, cE, cF, cG, U, cH, cI int32
	var cJ, cK, aQ, aR, aS, cL, cM, am, cN, cO, cP, v, w, x, y, cQ int32
	var cR, cS, cT, cU, cV, V, cW, cX, cY, aT, cZ, W, c0, aU, c1, c2 int32
	var c3, c4, c5, aV, c6, c7, g, aW, c8, c9, da, db, dc, dd, de, aX int32
	var df, dg, an, dh, di, ao, dj, aY, aZ, dk, dl, a0, a1, dm, dn, do int32
	var dp, dq, dr, ds, a2, dt, du, dv, a3, dw, a4, dx, z, A, B, C int32
	var D, dy, dz, dA, dB, dC, dD, X, dE, dF, dG int32
	E = 0
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	c = l0
	ap = E
	aq = E
	q = E
l:
	be = m.G1
	if be == 2 {
		goto m
	}
	h = E
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	G = ap
	Y = aq
p:
	bn = m.G1
	if G != 0 {
		goto q
	}
	at = 1
r:
	Z = 0
	bo = m.G1
	if base.B2i32(bo == Z)|base.B2i32(h == Z) != 0 {
		goto s
	}
	au = Z
t:
	if au != 0 {
		goto u
	}
	d = Y
v:
	br = m.G1
	if br != 0 {
		goto w
	}
	H = base.B2i32(d&-3 == 0)
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	i = H
	ac = q
z:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	r = ac
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	K = i
	L = d
D:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	aH = c
F:
	f = aH
	j = K
	k = L
	l = r
c:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	W = f
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
	a4 = W
J:
	dx = m.G1
	if dx == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = ba
	ap = bb
	aq = bd
	q = bc
	goto l
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = D
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(X))) = z
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = C
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	m.StepsLeft = b
	return 0
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	h = bk
	goto n
o:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = 127
	as = int32(uint32(bm)>>22) & ar
	G = base.B2i32(as != ar)
	Y = as
	goto p
q:
	at = bn
	goto r
s:
	au = at
	goto t
u:
	m.StepsLeft = b - 1
	bp = Fn3561(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		z = c
		A = G
		B = Y
		C = q
		D = 0
		goto a
	}
	d = bp
	goto v
w:
	H = G
	goto x
y:
	if H != 0 {
		f = c
		j = H
		k = d
		l = q
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[58]))
	if I == d {
		f = c
		j = I
		k = d
		l = q
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[59]))
	if aa != 0 {
		J = aa
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[60]))
	if av < 0 {
		J = aa
		goto d
	}
	aw = av & 16777215
	bt = *(*int32)(unsafe.Add(a, _consts[47]))
	if aw < bt {
		goto L
	}
	ab = 0
M:
	*(*int32)(unsafe.Add(a, _consts[59])) = ab
	J = ab
d:
	ax = base.B2i32(J == 0)
	if J == 0 {
		f = c
		j = I
		k = d
		l = ax
		goto c
	}
	i = I
	ac = ax
	goto z
L:
	bu = *(*int32)(unsafe.Add(a, uint32(aw<<4)+uint32(_consts[48])))
	ab = bu
	goto M
A:
	m.StepsLeft = b - 1
	bw = Fn7535(m, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bx = m.G1
	if bx == ay {
		z = c
		A = i
		B = d
		C = ac
		D = ay
		goto a
	}
	r = bw
	goto B
C:
	if r != 0 {
		f = c
		j = i
		k = d
		l = r
		goto c
	}
	az = 0
	if d < az {
		ad = az
		goto e
	}
	aA = d & 16777215
	bz = *(*int32)(unsafe.Add(a, _consts[47]))
	if bz <= aA {
		ad = 0
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aA<<4)+uint32(_consts[48])))
	ad = bA
e:
	aB = 0
	if i < aB {
		ae = aB
		goto f
	}
	aC = i & 16777215
	bB = *(*int32)(unsafe.Add(a, _consts[47]))
	if bB <= aC {
		ae = 0
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aC<<4)+uint32(_consts[48])))
	ae = bC
f:
	K = ae
	L = ad
	goto D
E:
	bE = m.G1
	if bE == 2 {
		goto N
	}
	N = c
	ag = L
	ah = K
O:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto P
	}
	aD = 0
Q:
	if base.B2i32(bM == 0)|base.B2i32(aD == 0) != 0 {
		goto R
	}
	aF = N
S:
	bW = m.G1
	if bW == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b6 = m.G1
	if b6 == 1 {
		z = c
		A = K
		B = L
		C = r
		D = 2
		goto a
	}
	aH = aG
	goto F
N:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	bK = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(af)+8))
	N = bJ
	ag = bK
	ah = bL
	goto O
U:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aE
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = N
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	aG = 0
	goto g
P:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aD = bT
	goto Q
R:
	aE = 0
	m.StepsLeft = b - 1
	bU = Fn7549(m, N, ag, ah, aE, 2)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto U
	}
	aF = bU
	goto S
T:
	aG = aF
	goto g
G:
	O = 0
	b8 = m.G1
	if b8 == 2 {
		goto V
	}
	e = f
	aI = O
	aJ = O
	Q = O
W:
	ch = m.G1
	if ch == 2 {
		goto X
	}
	n = O
Y:
	co = m.G1
	if co == 0 {
		goto Z
	}
	s = aI
	o = aJ
aa:
	cr = m.G1
	if s != 0 {
		goto ab
	}
	aL = 1
ac:
	if aL != 0 {
		goto ad
	}
	ak = s
	R = Q
ae:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(n == 1) != 0 {
		goto af
	}
	S = ak
ag:
	cA = m.G1
	if cA == 0 {
		goto ah
	}
	T = S
	al = R
h:
	cB = m.G1
	if cB == 0 {
		goto ai
	}
	t = T
	u = al
aj:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(n == 2) != 0 {
		goto ak
	}
	U = e
al:
	cH = m.G1
	if cH == 0 {
		goto am
	}
an:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(n == 3) != 0 {
		goto ao
	}
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	aQ = U
	aR = t
	aS = u
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	am = aQ
at:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(n == 4) != 0 {
		goto au
	}
av:
	cP = m.G1
	if cP == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cZ = m.G1
	if cZ == 1 {
		z = f
		A = j
		B = k
		C = l
		D = 3
		goto a
	}
	W = aT
	goto H
V:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	ce = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	e = cd
	aI = cg
	aJ = ce
	Q = cf
	goto W
b:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = y
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = x
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	aT = 0
	goto i
X:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	n = cn
	goto Y
Z:
	cp = m.G0
	aK = cp - 16
	m.G0 = aK
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	s = base.B2i32(uint32(cq&532676608) < 12582912)
	o = aK
	goto aa
ab:
	aL = cr
	goto ac
ad:
	cs = m.G1
	aM = 0
	if base.B2i32(cs == aM)|base.B2i32(n == aM) != 0 {
		goto ax
	}
	p = s
ay:
	cv = m.G1
	if cv == 0 {
		goto az
	}
	aO = Q
aA:
	ak = p
	R = aO
	goto ae
ax:
	m.StepsLeft = b - 1
	ct = Fn4278(m, e)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		v = e
		w = s
		x = Q
		y = 0
		goto b
	}
	p = ct
	goto ay
az:
	aN = *(*int32)(unsafe.Add(a, uint32(p+12)))
	cw = base.B2i32(aN != 1)
	if aN != 1 {
		T = p
		al = cw
		goto h
	}
	m.StepsLeft = b - 1
	aj = Fn3558(m, p)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		T = p
		al = aj
		goto h
	}
	aO = aj
	goto aA
af:
	m.StepsLeft = b - 1
	cy = Fn7608(m, e)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cz = m.G1
	if cz == aP {
		v = e
		w = ak
		x = R
		y = aP
		goto b
	}
	S = cy
	goto ag
ah:
	if S == 0 {
		aQ = e
		aR = S
		aS = R
		goto ar
	}
	m.G0 = o + 16
	aT = e
	goto i
ai:
	cC = *(*int32)(unsafe.Add(a, _consts[57]))
	cD = *(*int32)(unsafe.Add(a, uint32(T+4)))
	t = cD
	u = cC
	goto aj
ak:
	m.StepsLeft = b - 1
	cF = Fn7653(m, e)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		v = e
		w = t
		x = u
		y = 2
		goto b
	}
	U = cF
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3986(m, u, 16996134, o)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		v = U
		w = t
		x = u
		y = 3
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cM = *(*int32)(unsafe.Add(a, _consts[4]))
	am = cM
	goto at
au:
	m.StepsLeft = b - 1
	Fn3986(m, am, 16867819, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		v = am
		w = aR
		x = aS
		y = 4
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aU = 0
	c1 = m.G1
	if c1 == 2 {
		goto aB
	}
	g = W
	aW = aU
aC:
	c8 = m.G1
	if c8 == 2 {
		goto aD
	}
	aX = aU
aE:
	df = m.G1
	if df == 0 {
		goto aF
	}
	an = aW
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
	ao = an
aI:
	dj = m.G1
	aY = 0
	if base.B2i32(dj == aY)|base.B2i32(aX == aY) != 0 {
		goto aJ
	}
	a0 = g
aK:
	a1 = a0
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dw = m.G1
	if dw == 1 {
		z = W
		A = j
		B = k
		C = l
		D = 4
		goto a
	}
	a4 = a3
	goto J
aB:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	g = c6
	aW = c7
	goto aC
aN:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = g
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ao
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	a3 = 0
	goto j
aD:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aX = de
	goto aE
aF:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	an = base.B2i32(dg&18432 == 2048)
	goto aG
aH:
	if an != 0 {
		a1 = g
		goto aL
	}
	m.StepsLeft = b - 1
	di = Fn6050(m, g)
	a = m.M
	b = m.StepsLeft
	ao = di
	goto aI
aJ:
	aZ = 1
	m.StepsLeft = b - 1
	dk = Fn7525(m, ao, g, aZ)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == aZ {
		goto aN
	}
	a0 = dk
	goto aK
aM:
	a3 = a1
	goto j
K:
	m.StepsLeft = b
	return a4
}
func Fn4661(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var w, aE, aF, aG, aH, aI, e, aJ, aK, aL, b, N, O, aM, aN, aO int32
	var aP, aQ, aR, aS, x, aT, aU, P, aV, n, f, aW, y, aX, Q, R int32
	var z, aY, S, aZ, a0, a1, a2, a3, T, a4, c, a5, a6, a7, a8, a9 int32
	var ba, bb, U, bc, V, bd, be, W, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, X, bq, br, bs, o, bt, p, bu, bv, bw, Y, Z, q int32
	var bx, A, aa, ab, by, bz, B, bA, C, ac, D, ad, bB, ae, bC, bD int32
	var bE, af, ag, ah, bF, bG, bH, bI, bJ, bK, g, bL, bM, bN int32
	var E, bO, bP, bQ, F, G, h, ai, aj, i, j, bR, H, bS, I, ak int64
	var al, am, r, s, k, bT, an, ao, ap, aq, l, t, u, ar, as, at int64
	var au, av, aw, J, bU, bV, K, v, bW, L, ax, ay, az, aA, aB, aC int64
	var aD int64
	w = 0
	E = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	b = l0
	N = w
	O = w
	F = E
	G = E
	h = E
f:
	aM = m.G1
	if aM == 2 {
		goto g
	}
	x = w
h:
	aT = m.G1
	if aT == 0 {
		goto i
	}
	n = N
	f = O
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	y = n
	i = F
	j = G
l:
	aX = m.G1
	if aX|y == 0 {
		goto m
	}
	z = y
n:
	aY = m.G1
	S = 0
	if base.B2i32(aY == S)|base.B2i32(x == S) != 0 {
		goto o
	}
	p = z
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	Z = p
	ao = i
	ap = j
	aq = h
r:
	q = Z
	l = ao
	t = ap
	u = aq
b:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	aa = q
	at = l
	au = t
t:
	ab = aa
	av = at
	aw = au
	J = u
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	B = ab
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	D = b
	ad = B
	K = av
	v = aw
y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(x == 1) != 0 {
		goto z
	}
	L = J
A:
	bD = m.G1
	if bD == 0 {
		goto B
	}
c:
	bE = m.G1
	if bE == 0 {
		goto C
	}
D:
	m.StepsLeft = d
	return
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 36
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aJ
	N = aL
	O = aK
	F = bO
	G = bP
	h = bQ
	goto f
d:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ah
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ag
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = aD
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 36
	m.StepsLeft = d
	return
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	x = aS
	goto h
i:
	aU = m.G0
	P = aU - 32
	m.G0 = P
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	n = base.B2i32(aV&64 == 0)
	f = P
	goto j
k:
	if n != 0 {
		ab = n
		av = F
		aw = G
		J = h
		goto u
	}
	ai = 0
	aj = *(*int64)(unsafe.Add(a, uint32(b+728)))
	y = base.B2i32(ai < aj)
	i = ai
	j = aj
	goto l
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b+736)))
	R = base.B2i32(Q <= 0)
	if Q <= 0 {
		q = R
		l = i
		t = j
		u = h
		goto b
	}
	z = R
	goto n
o:
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	c = f
	H = 0
F:
	a5 = m.G1
	if a5 == 2 {
		goto G
	}
	U = 0
H:
	bc = m.G1
	if bc != 0 {
		goto I
	}
	V = 0
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
L:
	be = m.G1
	W = 0
	if base.B2i32(be == W)|base.B2i32(U == W) != 0 {
		goto M
	}
	I = H
N:
	bg = m.G1
	if bg == 0 {
		goto O
	}
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bt = m.G1
	if bt == 1 {
		af = b
		ag = z
		aB = i
		aC = j
		aD = h
		ah = 0
		goto d
	}
	p = o
	goto p
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	bR = *(*int64)(unsafe.Add(a, uint32(T)+4))
	c = a4
	H = bR
	goto F
T:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(X))) = c
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = H
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	o = 0
	goto a
G:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	U = bb
	goto H
I:
	V = 1
	goto J
K:
	switch V {
	case 0:
	case 1:
		goto P
	default:
		goto R
	}
	goto L
M:
	m.StepsLeft = d - 1
	bS = Fn9667(m)
	a = m.M
	d = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto T
	}
	I = bS
	goto N
O:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak
	al = 1000000000
	am = base.I64_div_u_s(I, al)
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	bh = base.I32_div_u_s(base.I32_wrap_i64(I-am*al), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(bh)
	o = 0
	goto a
Q:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	o = 0
	goto a
S:
	*(*int32)(unsafe.Add(a, _consts[29])) = 28
	o = -1
	goto a
q:
	if p != 0 {
		q = p
		l = i
		t = j
		u = h
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	k = *(*int64)(unsafe.Add(a, uint32(b+728)))
	bv = base.B2i32(s < k)
	if s < k {
		q = bv
		l = i
		t = s
		u = k
		goto b
	}
	bT = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(b+736)))
	Y = base.I32_wrap_i64(bT)*1000 - bw
	an = base.I64_extend_i32_s(Y)
	Z = Y
	ao = (s-k)*1000000000 + an
	ap = an
	aq = k
	goto r
s:
	A = b + 720
	ar = *(*int64)(unsafe.Add(a, uint32(A)))
	as = ar + l
	*(*int64)(unsafe.Add(a, uint32(A))) = as
	aa = A
	at = as
	au = ar
	goto t
v:
	bz = *(*int32)(unsafe.Add(a, uint32(b+560)))
	B = base.B2i32(bz == 0)
	goto w
x:
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+572)))
	if C == 0 {
		goto c
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b+696)))
	ac = C - -64
	bV = *(*int64)(unsafe.Add(a, uint32(ac)))
	D = ac
	ad = C
	K = bU
	v = bV
	goto y
z:
	m.StepsLeft = d - 1
	bW = Fn8046(m)
	a = m.M
	d = m.StepsLeft
	ae = 1
	bC = m.G1
	if bC == ae {
		af = D
		ag = ad
		aB = K
		aC = v
		aD = J
		ah = ae
		goto d
	}
	L = bW
	goto A
B:
	ax = L - K
	if uint64(L) < uint64(ax) {
		goto U
	}
	ay = ax
V:
	az = v + ay
	if uint64(az) < uint64(v) {
		goto W
	}
	aA = az
X:
	*(*int64)(unsafe.Add(a, uint32(D))) = aA
	goto c
U:
	ay = 0
	goto V
W:
	aA = -1
	goto X
C:
	m.G0 = f + 32
	goto D
}
func Fn4671(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aV, aW, aX, aY, aZ, e, a0, a1, a2, a3, a4, a5, a6, a7, c int32
	var aq, R, ar, p, q, r, s, a8, a9, ba, bb, bc, bd, be, t, bf int32
	var bg, as, S, at, bh, i, j, bi, T, bj, au, av, aw, ax, ay, k int32
	var u, v, l, az, aA, bk, bl, aB, w, g, bm, aC, bn, aD, aE, bo int32
	var bp, bq, br, bs, x, bt, bu, bv, bw, U, V, y, aF, bx, by, bz int32
	var bA, bB, bC, bD, aG, bE, bF, n, W, X, bG, aH, Y, bH, bI, aI int32
	var bJ, bK, bL, bM, bN, bO, bP, z, bQ, bR, bS, aJ, bT, aK, bU, bV int32
	var bW, aL, aM, h, A, bX, aN, B, aO, Z, aa, ab, bY, aP, C, D int32
	var E, F, G, bZ, ac, H, b0, aQ, b1, b2, b3, b4, b5, I, b6, b7 int32
	var b8, b9, ad, ae, af, aR, ca, cb, cc, cd, ce, cf, cg, aS, ch, ci int32
	var o, ag, ah, cj, aT, ai, ck, cl, cm, cn, co, cp, cq, cr, cs, J int32
	var ct, cu, cv, aU, cw, K, L, N, O, P, Q, cx, cy, cz, aj, ak int32
	var al, am, an, ao, ap, cA, cB, cC, cD, cE, cF, f, cG, cH, cI int32
	_ = ck
	d = 0
	aV = m.G1
	if aV == 2 {
		goto e
	}
	c = l0
	aq = d
	R = d
	ar = d
	p = d
	q = d
	r = d
	s = d
f:
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	t = d
h:
	bf = m.G1
	if bf == 0 {
		goto i
	}
	i = aq
	j = ar
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	av = i
	aw = R
	ax = p
	ay = q
l:
	k = av
	u = aw
	v = ax
	l = ay
	az = r
	aA = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = m.G1
	if bk == 0 {
		goto n
	}
	w = az
	g = aA
o:
	bm = m.G1
	aC = 0
	if g&base.B2i32(bm == aC) == aC {
		goto p
	}
	h = u
	A = l
q:
	bX = m.G1
	if bX == 0 {
		goto r
	}
	Z = k
	aa = v
	ab = w
s:
	bY = m.G1
	if bY == 0 {
		K = Z
		L = h
		N = aa
		O = A
		P = ab
		Q = g
		goto a
	}
	aP = Z
	C = h
	D = aa
	E = A
	F = ab
	G = g
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	H = aP
v:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
x:
	K = H
	L = C
	N = D
	O = E
	P = F
	Q = G
a:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(t == 2) != 0 {
		goto y
	}
z:
	cz = m.G1
	if cz == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 32
	aZ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = a0
	aq = a1
	R = a7
	ar = a2
	p = a4
	q = a3
	r = a5
	s = a6
	goto f
b:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ap
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ao
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 32
	m.StepsLeft = b
	return
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	t = be
	goto h
i:
	bg = m.G0
	as = 16
	S = bg - as
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(c+780))) = 10
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(c+776))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = c
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c+as))))
	i = base.B2i32(bh&128 == at)
	j = S
	goto j
k:
	if i != 0 {
		aP = i
		C = R
		D = p
		E = q
		F = r
		G = s
		goto t
	}
	T = *(*int32)(unsafe.Add(a, _consts[61]))
	if T == 0 {
		K = i
		L = T
		N = p
		O = q
		P = r
		Q = s
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[62]))
	au = 0
	av = au
	aw = T
	ax = au
	ay = bj
	goto l
n:
	bl = *(*int32)(unsafe.Add(a, uint32(k+l)))
	aB = *(*int32)(unsafe.Add(a, uint32(bl+556)))
	w = aB
	g = base.B2i32(aB == 0)
	goto o
p:
	bn = m.G1
	aD = 0
	if base.B2i32(bn == aD)|base.B2i32(t == aD) != 0 {
		goto C
	}
	aK = u
D:
	bU = m.G1
	if bU != 0 {
		goto E
	}
	bV = *(*int32)(unsafe.Add(a, _consts[62]))
	bW = *(*int32)(unsafe.Add(a, _consts[61]))
	aL = bV
	aM = bW
F:
	h = aM
	A = aL
	goto q
C:
	aE = 0
	bo = m.G1
	if bo == 2 {
		goto G
	}
	U = w
	V = 2577
	y = c
	aF = aE
H:
	bx = m.G1
	if bx == 2 {
		goto I
	}
	aG = aE
J:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	W = V
	X = aF
L:
	bG = m.G1
	aH = 0
	if base.B2i32(bG == aH)|base.B2i32(aG == aH) != 0 {
		goto M
	}
	aI = y
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bT = m.G1
	if bT == 1 {
		aj = k
		ak = u
		al = v
		am = l
		an = w
		ao = g
		ap = 0
		goto b
	}
	aK = aJ
	goto D
G:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	U = bt
	V = bu
	y = bv
	aF = bw
	goto H
P:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Y
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(z))) = U
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	aJ = 0
	goto c
I:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aG = bD
	goto J
K:
	bF = m.G0
	n = bF - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = V
	W = n + 8
	X = n
	goto L
M:
	Y = 0
	m.StepsLeft = b - 1
	bH = Fn7472(m, U, 4151, Y, W, Y)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto P
	}
	aI = bH
	goto N
O:
	m.G0 = X + 16
	aJ = aI
	goto c
E:
	aL = l
	aM = aK
	goto F
r:
	aN = k + 4
	B = v + 1
	aO = base.B2i32(uint32(B) < uint32(h))
	if uint32(B) < uint32(h) {
		k = aN
		u = h
		v = B
		l = A
		az = aO
		aA = g
		goto m
	}
	Z = aN
	aa = B
	ab = aO
	goto s
u:
	ac = *(*int32)(unsafe.Add(a, uint32(c+556)))
	if ac == 0 {
		K = ac
		L = C
		N = D
		O = E
		P = F
		Q = G
		goto a
	}
	H = ac
	goto v
w:
	aQ = 0
	b1 = m.G1
	if b1 == 2 {
		goto Q
	}
	ad = H
	ae = 2577
	af = c
	aR = aQ
R:
	ca = m.G1
	if ca == 2 {
		goto S
	}
	aS = aQ
T:
	ch = m.G1
	if ch == 0 {
		goto U
	}
	ag = ae
	ah = aR
V:
	cj = m.G1
	aT = 0
	if base.B2i32(cj == aT)|base.B2i32(aS == aT) != 0 {
		goto W
	}
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cw = m.G1
	if cw == aU {
		aj = H
		ak = C
		al = D
		am = E
		an = F
		ao = G
		ap = aU
		goto b
	}
	goto x
Q:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ad = b6
	ae = b7
	af = b8
	aR = b9
	goto R
Z:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ai
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ah
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	goto d
S:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aS = cg
	goto T
U:
	ci = m.G0
	o = ci - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ae
	ag = o + 8
	ah = o
	goto V
W:
	ai = 0
	m.StepsLeft = b - 1
	ck = Fn7472(m, ad, 4151, ai, ag, ai)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto Z
	}
	goto X
Y:
	m.G0 = ah + 16
	goto d
y:
	m.StepsLeft = b - 1
	Fn4593(m, c, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aj = K
		ak = L
		al = N
		am = O
		an = P
		ao = Q
		ap = 2
		goto b
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	goto B
}
func Fn4704(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4505(m, q, e)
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
	Fn4505(m, B, o)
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
func Fn4747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, S, T, U, V, W, k, X, Y, Z, aa, ab, c, d, e, A int32
	var B, ac, ad, ae, af, ag, ah, ai, f, aj, ak, C, D, r, E, g int32
	var al, s, am, an, l, ao, F, ap, aq, v, ar, as, G, at, n, au int32
	var av, aw, H, ax, t, ay, az, aA, I, w, aB, u, aC, aD, aE, aF int32
	var x, aG, aH, aI, aJ, h, i, j, aK, aL, aM, aN, aO, aP, o, aQ int32
	var aR, aS int32
	var y, J, p, K, L, z, N, O, P, Q, R, aT, aU int64
	q = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	c = l0
	d = l1
	e = l2
	A = q
	B = q
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	f = q
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	r = A
	E = q
	g = B
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	s = r
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	l = s
n:
	ao = m.G1
	F = 0
	if base.B2i32(ao == F)|base.B2i32(f == F) != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		w = l
		goto d
	}
	v = l
q:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	n = v
s:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	aw = m.G1
	if aw == 0 {
		w = n
		goto d
	}
	H = n
v:
	ax = m.G1
	if ax != 0 {
		goto w
	}
	t = e + 16
x:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
	I = t
z:
	w = I
d:
	aB = m.G1
	if aB != 0 {
		goto A
	}
	u = base.B2i32(c == 0)
B:
	aC = m.G1
	if aC == 0 {
		goto C
	}
D:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
b:
	aF = m.G1
	if aF != 0 {
		goto F
	}
	x = base.B2i32(d == 0)
G:
	aG = m.G1
	if aG == 0 {
		goto H
	}
I:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
c:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = X
	d = Y
	e = Z
	A = aa
	B = ab
	goto f
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = j
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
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
	f = ai
	goto h
i:
	ak = m.G0
	C = ak - 16
	m.G0 = C
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	r = D
	E = D & 32768
	g = C
	goto j
k:
	if E != 0 {
		H = r
		goto v
	}
	s = base.B2i32(r&16777216 == 0)
	goto l
m:
	if s != 0 {
		v = s
		goto q
	}
	an = *(*int32)(unsafe.Add(a, _consts[63]))
	y = base.I64_extend_i32_u(an+c) + 2198850233
	J = 0
	p = 32
	K = 772520036
	L = int64(uint64(y) >> (uint(p) % 64))
	z = 4294967295
	N = 3924458997
	O = y & z
	P = N * O
	Q = int64(uint64(P)>>(uint(p)%64)) + N*L
	R = O*K + Q&z
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y*J + J + K*L + int64(uint64(Q)>>(uint(p)%64)) + int64(uint64(R)>>(uint(p)%64))
	*(*int64)(unsafe.Add(a, uint32(g))) = P&z | R<<(uint(p)%64)
	aT = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(g)))
	l = base.I32_wrap_i64(aT ^ aU)
	goto n
o:
	m.StepsLeft = b - 1
	Fn4749(m, e, c, d, l)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		h = c
		i = l
		j = 0
		goto a
	}
	goto p
r:
	m.StepsLeft = b - 1
	as = Fn4718(m, c, 2605)
	a = m.M
	b = m.StepsLeft
	G = 1
	at = m.G1
	if at == G {
		h = c
		i = v
		j = G
		goto a
	}
	n = as
	goto s
t:
	m.StepsLeft = b - 1
	Fn4749(m, e, c, d, n)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		h = c
		i = n
		j = 2
		goto a
	}
	goto u
w:
	t = H
	goto x
y:
	m.StepsLeft = b - 1
	az = Fn7460(m, t, c, d)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		h = c
		i = t
		j = 3
		goto a
	}
	I = az
	goto z
A:
	u = w
	goto B
C:
	if u != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn4460(m, e, c)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		h = c
		i = u
		j = 4
		goto a
	}
	goto b
F:
	x = c
	goto G
H:
	if x != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4460(m, e, d)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		h = x
		i = u
		j = 5
		goto a
	}
	goto c
K:
	m.G0 = g + 16
	m.StepsLeft = b
	return 0
}
func Fn4771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	d = ai
	t = aj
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
	Fn7557(m, d)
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
	Fn7557(m, d)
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
	Fn4096(m, d)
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
func Fn4778(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ap, aq, ar, as, at, i, au, av, aw, ax, ay, c, N, O, A int32
	var P, az, aA, aB, aC, aD, aE, aF, o, aG, aH, Q, R, S, T, aI int32
	var U, V, B, f, g, aJ, W, X, aK, aL, aM, aN, aO, Y, aP, aQ int32
	var p, Z, aR, aS, aT, aU, aV, aW, aX, aa, aY, aZ, C, a0, ab, a1 int32
	var a2, ac, a3, a4, a5, a6, a7, a8, a9, ad, ba, bb, bc, ae, bd, e int32
	var be, q, bf, bg, bh, d, af, r, ag, s, t, u, bi, bj, j, ah int32
	var k, v, ai, D, aj, bk, w, E, x, bl, ak, bm, l, y, al, am int32
	var an, z, F, G, bn, ao, bo, bp, bq, br, H, I, J, K, L, bs int32
	var bt, bu, bv, bw, bx, n, by, bz, bA int32
	h = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	N = h
	O = h
	A = h
	P = h
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	o = h
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	B = N
	f = O
	g = P
k:
	aJ = m.G1
	W = 0
	if base.B2i32(aJ == W)|base.B2i32(o == W) != 0 {
		goto l
	}
	e = A
m:
	be = m.G1
	if be != 0 {
		goto n
	}
	q = base.B2i32(f == 0)
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	z = c
	F = q
	G = f
q:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
d:
	br = m.G1
	if br == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = au
	N = ay
	O = av
	A = aw
	P = ax
	goto g
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = L
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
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
	o = aF
	goto i
j:
	aH = m.G0
	Q = aH - 16
	m.G0 = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&32768 == 0 {
		goto v
	}
	T = c + 28
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	U = T
	V = aI
w:
	B = U
	f = V
	g = Q
	goto k
v:
	S = int32(uint32(R) >> 16)
	U = S
	V = S & 15
	goto w
l:
	X = 0
	aK = m.G1
	if aK == 2 {
		goto x
	}
	p = f
	Z = X
y:
	aR = m.G1
	if aR == 2 {
		goto z
	}
	aa = X
A:
	aY = m.G1
	if aY == 0 {
		goto B
	}
	C = Z
C:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(aa == ab) != 0 {
		goto D
	}
	ac = p
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = m.G1
	if bd == 1 {
		H = c
		I = B
		J = f
		K = A
		L = 0
		goto a
	}
	e = ae
	goto m
x:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p = aP
	Z = aQ
	goto y
G:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = p
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = C
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	ae = 0
	goto e
z:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aa = aX
	goto A
B:
	aZ = *(*int32)(unsafe.Add(a, _consts[43]))
	C = aZ
	goto C
D:
	m.StepsLeft = b - 1
	a1 = Fn3056(m, C, p)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto G
	}
	ac = a1
	goto E
F:
	ae = ac
	goto e
n:
	q = B
	goto o
p:
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bg&32 != 0 {
		goto H
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = bh
I:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&32768 == 0 {
		goto J
	}
	ai = f << 2
	if ai == 0 {
		y = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if uint32(aj) <= uint32(D) {
		y = d
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+36)))
	w = bk + D*12
	E = D + 1
	x = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if bl != -1 {
		goto L
	}
	l = x
M:
	if uint32(aj) <= uint32(E) {
		y = l
		goto b
	}
	if l != ai+d {
		w = w + 12
		E = E + 1
		x = l
		goto K
	}
	y = l
b:
	al = q
	am = f
	an = (y - d) >> 2
N:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	z = an
	F = al
	G = am
	goto q
H:
	d = e + 12
	goto I
J:
	r = f << 2
	if r == 0 {
		k = d
		v = r
		goto c
	}
	ag = int32(uint32(af)>>20) & 15
	if ag == 0 {
		k = d
		v = r
		goto c
	}
	s = 1
	t = d
	u = c + 20
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s+(c+16)-1))))
	if bi != 0 {
		goto P
	}
	j = t
Q:
	if uint32(ag) <= uint32(s) {
		k = j
		v = u
		goto c
	}
	ah = u + 8
	if j != d+r {
		s = s + 1
		t = j
		u = ah
		goto O
	}
	k = j
	v = ah
c:
	al = k
	am = v
	an = (k - d) >> 2
	goto N
P:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	j = t + 4
	goto Q
L:
	ak = 4
	bm = *(*int32)(unsafe.Add(a, uint32(w+ak)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	l = x + ak
	goto M
r:
	m.StepsLeft = b - 1
	Fn4537(m, e)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bo = m.G1
	if bo == ao {
		H = z
		I = F
		J = G
		K = e
		L = ao
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn3088(m, e, z)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		H = z
		I = F
		J = G
		K = e
		L = 2
		goto a
	}
	goto d
u:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
}
func Fn4871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, U, V, W, X, Y, d, Z, aa, ab, ac, ad, ae, af, ag, p int32
	var g, i, B, E, F, j, k, ah, ai, aj, ak, al, am, an, l, ao int32
	var G, H, C, h, ap, I, J, aq, ar, c, as, n, at, K, au, av int32
	var L, aw, q, ax, ay, az, N, O, r, P, D, o, Q, s, aA, R int32
	var aB, aC, S, aD, t, aE, aF, aG, T, aH, aI, u, v, w, x, y int32
	var z, A, aJ, aK, aL, aM, aN, aO, e, aP, aQ, aR int32
	f = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	p = l0
	g = l1
	i = f
	B = f
	E = f
	F = f
	j = f
	k = f
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	l = f
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	C = E
	h = F
i:
	ap = m.G1
	I = 0
	if base.B2i32(ap == I)|base.B2i32(l == I) != 0 {
		goto j
	}
	c = B
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	n = C
m:
	at = m.G1
	if n != 0 {
		goto n
	}
	K = 1
o:
	if K == 0 {
		goto b
	}
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	q = g
q:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(l == 2) != 0 {
		goto r
	}
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	O = q
	r = n
	P = j
	D = k
u:
	o = O
	Q = i
	s = P
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	if aA == 0 {
		goto w
	}
	t = Q
x:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(l == 3) != 0 {
		goto y
	}
	T = t
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
b:
	aI = m.G1
	if aI == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 32
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	af = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = Z
	g = ag
	i = aa
	B = ad
	E = ab
	F = ac
	j = ae
	k = af
	goto e
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = A
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 32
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
	l = an
	goto g
h:
	G = m.G0
	H = G - 16
	m.G0 = H
	C = G
	h = H
	goto i
j:
	J = 1
	m.StepsLeft = b - 1
	aq = Fn4798(m, J)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == J {
		u = g
		v = i
		w = B
		x = C
		y = j
		z = k
		A = 0
		goto a
	}
	c = aq
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	n = base.B2i32(p == g)
	goto m
n:
	K = at
	goto o
p:
	m.StepsLeft = b - 1
	av = Fn6087(m, g, 8, 16857462, 3409)
	a = m.M
	b = m.StepsLeft
	L = 1
	aw = m.G1
	if aw == L {
		u = g
		v = i
		w = c
		x = n
		y = j
		z = k
		A = L
		goto a
	}
	q = av
	goto q
r:
	m.StepsLeft = b - 1
	Fn4727(m, q, 2764, c)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		u = q
		v = i
		w = c
		x = n
		y = j
		z = k
		A = 2
		goto a
	}
	goto s
t:
	N = 0
	O = N
	r = c + 12
	P = N
	D = c + 20
	goto u
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&8192 == 0 {
		goto C
	}
	if uint32(o) < uint32(int32(uint32(R)>>15)&127) {
		S = r
		goto c
	}
D:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	goto b
c:
	aD = *(*int32)(unsafe.Add(a, uint32(S+s)))
	t = aD
	goto x
C:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if aB <= o {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	S = aC
	goto c
y:
	m.StepsLeft = b - 1
	aF = Fn4924(m, t)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		u = o
		v = t
		w = c
		x = r
		y = s
		z = D
		A = 3
		goto a
	}
	T = aF
	goto z
A:
	o = o + 1
	Q = T
	s = s + 4
	goto v
B:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
}
func Fn4958(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a7, a8, a9, ba, bb, k, bc, bd, be, bf, bg, bh, e, Z, aa int32
	var ab, f, g, bi, bj, bk, bl, bm, bn, bo, l, bp, az, F, bq, br int32
	var bs, bt, bu, G, bv, bw, bx, by, c, aA, n, aB, bz, bA, bB, bC int32
	var bD, bE, bF, ac, bG, o, h, bH, bI, aC, aD, ad, r, s, bJ, H int32
	var ae, af, bK, aE, bL, bM, aF, bN, aG, ag, bO, aH, aI, ah, I, ai int32
	var aj, bP, t, J, K, L, bQ, aJ, bR, bS, aK, aL, aM, aN, aO, bT int32
	var bU, bV, bW, bX, bY, N, bZ, b0, b1, aP, b2, u, b3, aQ, O, p int32
	var b4, b5, i, b6, ak, b7, b8, b9, ca, cb, v, cc, cd, ce, cf, cg int32
	var al, am, P, aR, aS, ch, ci, cj, ck, cl, cm, cn, aT, co, cp, an int32
	var aU, cq, cr, cs, ao, ap, ct, aV, cu, cv, aW, cw, cx, cy, cz, cA int32
	var cB, cC, w, cD, cE, cF, aX, aY, cG, d, cH, cI, aZ, a0, aq, Q int32
	var R, cJ, S, ar, as, cK, cL, cM, a1, cN, a2, cO, at, au, T, av int32
	var aw, cP, cQ, a3, ax, a4, cR, U, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var ay, c0, c1, c2, c3, c4, c5, c6, c7, a5, c8, c9, da, db, dc, dd int32
	var de, a6, df, dg, dh, di, dj, dk, dl, V, W, x, X, Y, dm, dn int32
	var do, y, z, A, B, C, D, E, dp, dq, dr, ds, dt, du, q, dv int32
	var dw, dx int32
	j = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	e = l0
	Z = j
	aa = j
	ab = j
	f = j
	g = j
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	l = j
k:
	bp = m.G1
	az = 0
	if base.B2i32(bp == az)|base.B2i32(l == az) != 0 {
		goto l
	}
	u = aa
m:
	b3 = m.G1
	if b3 == 0 {
		goto n
	}
	O = Z
	p = ab
o:
	b4 = m.G1
	if b4 == 0 {
		goto p
	}
	i = O
q:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	d = u
s:
	cH = m.G1
	if cH == 0 {
		goto t
	}
	aq = i
	Q = f
	R = g
u:
	cJ = m.G1
	if cJ == 0 {
		goto v
	}
	as = aq
w:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	cM = m.G1
	if cM == 0 {
		goto z
	}
	a1 = as
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	au = a1
	T = d
	av = Q
	aw = R
C:
	cP = m.G1
	if cP == 0 {
		goto D
	}
	U = e
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
G:
	dl = m.G1
	if dl == 0 {
		goto H
	}
	V = U
	W = au
	x = T
	X = av
	Y = aw
b:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(l == 4) != 0 {
		goto I
	}
J:
	do = m.G1
	if do == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 24
	bb = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = bc
	Z = bd
	aa = bh
	ab = be
	f = bf
	g = bg
	goto i
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = E
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = D
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 24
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
	l = bo
	goto k
l:
	F = 0
	bq = m.G1
	if bq == 2 {
		goto L
	}
	c = e
	aA = F
	n = F
	aB = F
M:
	bz = m.G1
	if bz == 2 {
		goto N
	}
	ac = F
O:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	o = aA
	h = aB
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	ad = o
	r = n
	s = h
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	af = ad
U:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(ac == aE) != 0 {
		goto V
	}
W:
	bM = m.G1
	if bM == 0 {
		goto X
	}
	aF = af
Y:
	bN = m.G1
	if bN == 0 {
		goto Z
	}
	aH = c
	aI = aF
aa:
	ah = aH
	I = aI
	ai = r
	aj = s
d:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	t = ah
	J = I
	K = ai
	L = aj
c:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(ac == 1) != 0 {
		goto ac
	}
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = m.G1
	if b2 == 1 {
		y = e
		z = Z
		A = aa
		B = ab
		C = f
		D = g
		E = 0
		goto a
	}
	u = aP
	goto m
L:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	bw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	by = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c = bv
	aA = bw
	n = by
	aB = bx
	goto M
f:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aO
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aM
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	aP = 0
	goto e
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ac = bF
	goto O
P:
	o = 0
	h = base.B2i32(c == 2)
	goto Q
R:
	if h != 0 {
		ah = c
		I = o
		ai = n
		aj = h
		goto d
	}
	if c == 0 {
		t = c
		J = o
		K = n
		L = h
		goto c
	}
	if c&3 != 0 {
		t = c
		J = o
		K = n
		L = h
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI&31 != 12 {
		t = c
		J = o
		K = n
		L = h
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aD = aC & -2
	ad = aD
	r = aC
	s = aD
	goto S
T:
	H = ad
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 18079692 {
		aF = H
		goto Y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ae != 0 {
		H = ae
		goto af
	}
	af = ae
	goto U
V:
	m.StepsLeft = b - 1
	Fn4012(m, s, 18079692)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aK = c
		aL = af
		aM = r
		aN = s
		aO = 0
		goto f
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aG = c + 20
	ag = r & 1
	if ag != 0 {
		ah = ag
		I = aG
		ai = r
		aj = s
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = ag
	aI = bO
	goto aa
ab:
	aP = I
	goto e
ac:
	m.StepsLeft = b - 1
	Fn4013(m, t, 16915576)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bR = m.G1
	if bR == aJ {
		aK = t
		aL = J
		aM = K
		aN = L
		aO = aJ
		goto f
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(u+8)))
	O = base.B2i32(aQ == 0)
	p = aQ
	goto o
p:
	if O != 0 {
		au = O
		T = u
		av = f
		aw = g
		goto C
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[64]))
	i = b5
	goto q
r:
	ak = 0
	b7 = m.G1
	if b7 == 2 {
		goto ag
	}
	al = i
	am = 8
	P = 17967484
	aR = ak
	aS = ak
ah:
	ch = m.G1
	if ch == 2 {
		goto ai
	}
	aT = ak
aj:
	co = m.G1
	if co == 0 {
		goto ak
	}
	ao = aR
	ap = aS
al:
	ct = m.G1
	aV = 0
	if base.B2i32(ct == aV)|base.B2i32(aT == aV) != 0 {
		goto am
	}
	aW = P
an:
	cw = m.G1
	if cw == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = 1
	cG = m.G1
	if cG == aY {
		y = e
		z = i
		A = u
		B = p
		C = f
		D = g
		E = aY
		goto a
	}
	d = aX
	goto s
ag:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 20
	cb = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+16))
	al = cc
	am = cd
	P = ce
	aR = cg
	aS = cf
	goto ah
ap:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ao
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
	aX = 0
	goto g
ai:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aT = cn
	goto aj
ak:
	cp = m.G0
	an = cp - 16
	m.G0 = an
	aU = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aU
	cq = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+328)))
	ao = cs
	ap = an
	goto al
am:
	m.StepsLeft = b - 1
	cu = Fn4467(m, ao, al, am, P)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto ap
	}
	aW = cu
	goto an
ao:
	m.G0 = ap + 16
	aX = aW
	goto g
t:
	if d == 0 {
		V = e
		W = i
		x = d
		X = f
		Y = g
		goto b
	}
	if d&3 != 0 {
		V = e
		W = i
		x = d
		X = f
		Y = g
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if cI&31 != 12 {
		V = e
		W = i
		x = d
		X = f
		Y = g
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a0 = aZ & -2
	aq = a0
	Q = aZ
	R = a0
	goto u
v:
	S = aq
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 17967484 {
		a1 = S
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if ar != 0 {
		S = ar
		goto aq
	}
	as = ar
	goto w
x:
	m.StepsLeft = b - 1
	Fn4012(m, R, 17967484)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		y = e
		z = as
		A = d
		B = p
		C = Q
		D = R
		E = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a2 = d + 20
	if Q&1 == 0 {
		goto ar
	}
	at = a2
as:
	*(*int32)(unsafe.Add(a, uint32(at))) = e
	*(*int32)(unsafe.Add(a, uint32(at+4))) = p
	m.StepsLeft = b
	return d
ar:
	cO = *(*int32)(unsafe.Add(a, uint32(a2)))
	at = cO
	goto as
D:
	m.StepsLeft = b - 1
	Fn5866(m, T)
	a = m.M
	b = m.StepsLeft
	cQ = m.G0
	a3 = 16
	ax = cQ - a3
	m.G0 = ax
	a4 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a4
	m.G0 = ax + a3
	cR = *(*int32)(unsafe.Add(a, uint32(a4+76)))
	U = cR
	goto E
F:
	cT = m.G1
	if cT == 2 {
		goto at
	}
	ay = U
au:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto av
	}
	a5 = 0
aw:
	if base.B2i32(c0 == 0)|base.B2i32(a5 == 0) != 0 {
		goto ax
	}
ay:
	c9 = m.G1
	if c9 == 0 {
		goto az
	}
aA:
	dk = m.G1
	if dk == 1 {
		y = U
		z = au
		A = T
		B = p
		C = av
		D = aw
		E = 3
		goto a
	}
	goto G
at:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	ay = cZ
	goto au
aB:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + a6
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ay
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + a6
	goto aA
av:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a5 = c7
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4127(m, ay, 6, 10)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn4013(m, x, 16884946)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		y = V
		z = W
		A = x
		B = p
		C = X
		D = Y
		E = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a7, a8, a9, ba, bb, r, bc, bd, be, bf, bg, ap, c, aq, s int32
	var t, bh, bi, bj, bk, bl, bm, bn, g, bo, bp, ar, i, j, bq, br int32
	var as, at, S, u, e, bs, A, T, U, bt, au, bu, bv, av, bw, aw int32
	var bx, ax, ay, v, B, by, az, V, bz, aA, aB, f, w, bA, C, bB int32
	var bC, bD, bE, bF, D, bG, bH, bI, bJ, E, aC, aD, aE, bK, bL, bM int32
	var bN, bO, bP, bQ, W, bR, bS, X, F, G, Y, bT, aF, bU, bV, H int32
	var bW, bX, aG, aH, bY, bZ, aI, b0, aJ, aK, b1, aL, aM, b2, b3, b4 int32
	var b5, b6, b7, I, b8, b9, ca, aN, aO, cb, k, cc, aP, aQ, cd, ce int32
	var cf, cg, ch, Z, ci, cj, ck, J, aa, aR, cl, cm, cn, co, cp, cq int32
	var cr, aS, cs, ct, ab, cu, aT, aU, cv, cw, aV, cx, cy, cz, cA, cB int32
	var cC, cD, ac, cE, cF, cG, aW, cH, h, cI, ad, cJ, cK, cL, cM, cN int32
	var ae, cO, cP, cQ, af, d, aX, cR, cS, cT, cU, cV, cW, cX, ag, cY int32
	var cZ, ah, aY, K, c0, c1, c2, aZ, c3, c4, ai, c5, aj, c6, c7, a0 int32
	var c8, c9, a1, a2, da, db, dc, dd, de, df, ak, dg, dh, di, dj, dk int32
	var dl, a3, dm, dn, do, dp, dq, L, dr, ds, dt, du, al, am, N, a4 int32
	var dv, dw, dx, dy, dz, dA, dB, a5, dC, dD, an, ao, dE, a6, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, O, dO, dP, dQ, dR, dS, P, x, Q int32
	var R, dT, dU, dV, l, n, o, p, q, dW, dX, dY, dZ, d0, d1, y int32
	var d2, d3, d4 int32
	var d5, d6 int64
	_, _ = c7, dF
	z = 0
	a7 = m.G1
	if a7 == 2 {
		goto l
	}
	ap = l0
	c = l1
	aq = z
	s = z
	t = z
m:
	bh = m.G1
	if bh == 2 {
		goto n
	}
	g = z
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	i = ap
	j = aq
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	S = i
	u = s
	e = t
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	U = S
u:
	bt = m.G1
	au = 0
	if base.B2i32(bt == au)|base.B2i32(g == au) != 0 {
		goto v
	}
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	av = U
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	f = av
	w = c
A:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	k = u
C:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	h = w
E:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	dk = m.G1
	if dk == 0 {
		goto H
	}
I:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	dS = m.G1
	if dS == 0 {
		goto L
	}
	P = f
	x = h
	Q = k
	R = e
c:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	dV = m.G1
	if dV == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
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
	ap = bc
	c = bg
	aq = bd
	s = be
	t = bf
	goto m
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = q
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 20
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
	g = bn
	goto o
p:
	bp = m.G0
	ar = bp - 16
	m.G0 = ar
	i = base.B2i32(c == 0)
	j = ar
	goto q
r:
	if i != 0 {
		P = i
		x = c
		Q = s
		R = t
		goto c
	}
	if c&3 != 0 {
		P = i
		x = c
		Q = s
		R = t
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br&31 != 12 {
		P = i
		x = c
		Q = s
		R = t
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	S = at
	u = as
	e = at
	goto s
t:
	A = S
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17967952 {
		av = A
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if T != 0 {
		A = T
		goto P
	}
	U = T
	goto u
v:
	m.StepsLeft = b - 1
	Fn4012(m, e, 17967952)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		l = U
		n = c
		o = u
		p = e
		q = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aw = c + 20
	if u&1 == 0 {
		goto Q
	}
	ax = aw
R:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	v = c + 4
b:
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if B == 0 {
		goto S
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if by&8220 != 0 {
		goto T
	}
	aA = B
U:
	aB = aA
V:
	f = ax
	w = aB
	goto A
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bx
	goto R
d:
	switch c {
	case 0:
		v = 18723716
		goto b
	default:
	case 2:
		goto W
	case 6:
		goto X
	}
	if c&1 != 0 {
		goto Y
	}
	ay = 18725212
Z:
	v = ay
	goto b
X:
	v = 18723712
	goto b
W:
	v = 18723708
	goto b
Y:
	ay = 18723644
	goto Z
S:
	aB = 0
	goto V
T:
	az = B
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(az+20)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if bz&8220 != 0 {
		az = V
		goto aa
	}
	aA = V
	goto U
B:
	C = 0
	bB = m.G1
	if bB == 2 {
		goto ab
	}
	E = w
	aC = C
	aD = C
	aE = C
ac:
	bK = m.G1
	if bK == 2 {
		goto ad
	}
	W = C
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	F = aC
	G = aD
	Y = aE
ag:
	bT = m.G1
	aF = 0
	if base.B2i32(bT == aF)|base.B2i32(W == aF) != 0 {
		goto ah
	}
	H = E
ai:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto aj
	}
	aG = base.B2i32(H == 2)
ak:
	if aG != 0 {
		goto al
	}
	aH = 1
am:
	if aH != 0 {
		goto an
	}
	aK = F
ao:
	b1 = m.G1
	if b1 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = 1
	cb = m.G1
	if cb == aO {
		l = f
		n = w
		o = u
		p = e
		q = aO
		goto a
	}
	k = aN
	goto C
ab:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bG
	aC = bJ
	aD = bH
	aE = bI
	goto ac
f:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aM
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aL
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = F
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	aN = 0
	goto e
ad:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	W = bQ
	goto ae
af:
	bS = m.G0
	X = bS - 16
	m.G0 = X
	F = 2
	G = X + 15
	Y = X
	goto ag
ah:
	m.StepsLeft = b - 1
	bU = Fn8423(m, E, G, 4637)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aL = E
		aM = 0
		goto f
	}
	H = bU
	goto ai
aj:
	aG = G
	goto ak
al:
	aH = bW
	goto am
an:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(W == 1) != 0 {
		goto aq
	}
	aJ = F
ar:
	aK = aJ
	goto ao
aq:
	m.StepsLeft = b - 1
	bZ = Fn7553(m, H)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b0 = m.G1
	if b0 == aI {
		aL = H
		aM = aI
		goto f
	}
	aJ = bZ
	goto ar
ap:
	m.G0 = Y + 16
	aN = aK
	goto e
D:
	aP = 2
	aQ = 0
	cd = m.G1
	if cd == aP {
		goto as
	}
	J = 16941658
	aa = aP
	aR = aQ
at:
	cl = m.G1
	if cl == 2 {
		goto au
	}
	aS = aQ
av:
	cs = m.G1
	if cs == 0 {
		goto aw
	}
	ab = aR
ax:
	cu = m.G1
	aT = 0
	if base.B2i32(cu == aT)|base.B2i32(aS == aT) != 0 {
		goto ay
	}
	aV = J
az:
	cx = m.G1
	if cx == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G1
	if cH == 1 {
		l = f
		n = w
		o = k
		p = e
		q = 2
		goto a
	}
	h = aW
	goto E
as:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	J = ci
	aa = cj
	aR = ck
	goto at
aB:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aU
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = J
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	aW = 0
	goto g
au:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aS = cr
	goto av
aw:
	ct = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = ct
	goto ax
ay:
	aU = 0
	m.StepsLeft = b - 1
	cv = Fn7545(m, ab, J, aa, aU)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aB
	}
	aV = cv
	goto az
aA:
	aW = aV
	goto g
F:
	ad = 0
	cJ = m.G1
	if cJ == 2 {
		goto aC
	}
	af = h
	d = k
	aX = ad
aD:
	cR = m.G1
	if cR == 2 {
		goto aE
	}
	ag = ad
aF:
	cY = m.G1
	if cY == 0 {
		goto aG
	}
	aY = ad
	K = aX
aH:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
aJ:
	c2 = m.G1
	aZ = 0
	if base.B2i32(c2 == aZ)|base.B2i32(ag == aZ) != 0 {
		goto aK
	}
	ai = d
aL:
	c5 = m.G1
	if c5 == 0 {
		goto aM
	}
aN:
	aj = ai
aO:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(ag == 1) != 0 {
		goto aP
	}
aQ:
	c9 = m.G1
	if c9 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dj = m.G1
	if dj == 1 {
		l = f
		n = h
		o = k
		p = e
		q = 3
		goto a
	}
	goto G
aC:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = cO
	d = cP
	aX = cQ
	goto aD
i:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = a2
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = af
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = K
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	goto h
aE:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ag = cX
	goto aF
aG:
	cZ = m.G0
	ah = cZ - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = d
	aY = base.B2i32(d == 0)
	K = ah
	goto aH
aI:
	if aY != 0 {
		goto j
	}
	if d&3 != 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c1&31 == 5 {
		aj = d
		goto aO
	}
j:
	goto aJ
aK:
	m.StepsLeft = b - 1
	c3 = Fn6087(m, d, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		a1 = d
		a2 = 0
		goto i
	}
	ai = c3
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ai
	goto aN
aP:
	m.StepsLeft = b - 1
	c7 = Fn7626(m, af, aj)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c8 = m.G1
	if c8 == a0 {
		a1 = aj
		a2 = a0
		goto i
	}
	goto aQ
aR:
	m.G0 = K + 16
	goto h
H:
	d5 = *(*int64)(unsafe.Add(a, uint32(f)))
	d6 = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(j))) = d5
	goto I
J:
	a3 = 0
	dm = m.G1
	if dm == 2 {
		goto aS
	}
	al = h
	am = 16940171
	N = j
	a4 = a3
aT:
	dv = m.G1
	if dv == 2 {
		goto aU
	}
	a5 = a3
aV:
	dC = m.G1
	if dC == 0 {
		goto aW
	}
	ao = a4
aX:
	dE = m.G1
	a6 = 0
	if base.B2i32(dE == a6)|base.B2i32(a5 == a6) != 0 {
		goto aY
	}
aZ:
	dH = m.G1
	if dH == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dR = m.G1
	if dR == 1 {
		l = f
		n = h
		o = k
		p = e
		q = 4
		goto a
	}
	goto K
aS:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(L)))
	ds = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(L)+8))
	du = *(*int32)(unsafe.Add(a, uint32(L)+12))
	al = dr
	am = ds
	N = dt
	a4 = du
	goto aT
a1:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(O))) = al
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ao
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	goto k
aU:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	a5 = dB
	goto aV
aW:
	dD = m.G0
	an = dD - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = N
	ao = an
	goto aX
aY:
	m.StepsLeft = b - 1
	dF = Fn7433(m, al, am, N)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto a1
	}
	goto aZ
a0:
	m.G0 = ao + 16
	goto k
L:
	m.G0 = j + 16
	m.StepsLeft = b
	return h
M:
	m.StepsLeft = b - 1
	Fn4013(m, x, 16842223)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		l = P
		n = x
		o = Q
		p = R
		q = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5047(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aO, aP, aQ, aR, aS, p, aT, aU, aV, aW, c, V, y, z, aX int32
	var aY, aZ, a0, a1, a2, a3, q, a4, a5, r, a6, W, A, a7, X, Y int32
	var a8, a9, Z, aa, ab, ac, ad, ae, af, s, t, u, ba, ag, bb, f int32
	var bc, bd, be, bf, bg, g, bh, bi, bj, bk, bl, bm, d, ah, B, ai int32
	var aj, ak, bn, bo, bp, bq, br, bs, bt, al, bu, bv, bw, bx, am, an int32
	var by, C, ao, D, bz, ap, aq, v, l, E, ar, bA, bB, bC, F, bD int32
	var as, bE, bF, bG, bH, G, at, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, h, bS, bT, bU, au, bV, bW, bX, av, aw, ax, ay, az, H, I int32
	var J, bY, aA, bZ, i, b0, b1, b2, b3, b4, j, b5, b6, b7, b8, b9 int32
	var ca, e, aB, K, aC, aD, aE, cb, cc, cd, ce, cf, cg, ch, aF, ci int32
	var cj, ck, cl, aG, aH, cm, L, aI, N, cn, aJ, aK, w, n, O, aL int32
	var co, cp, cq, P, cr, aM, cs, ct, cu, cv, Q, aN, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, k, cG, cH, cI, cJ, cK, cL, R, S, T int32
	var U, cM, cN, cO, cP, cQ, cR, x, cS, cT, cU int32
	o = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	c = l0
	V = o
	y = o
	z = o
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	q = o
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	r = V
k:
	a6 = m.G1
	if r != 0 {
		goto l
	}
	W = 1
m:
	A = 0
	a7 = m.G1
	if base.B2i32(a7 == A)|base.B2i32(q == A) != 0 {
		goto n
	}
	X = A
o:
	if X != 0 {
		goto p
	}
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	s = r
	t = y
	u = z
s:
	ba = m.G1
	ag = 0
	if t&base.B2i32(ba == ag) == ag {
		goto t
	}
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	H = s
	I = t
	J = u
w:
	bY = m.G1
	aA = 0
	if I&base.B2i32(bY == aA) == aA {
		goto x
	}
y:
	cL = m.G1
	if cL == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = aT
	V = aU
	y = aW
	z = aV
	goto g
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = U
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = S
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	m.StepsLeft = b
	return
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	q = a3
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	r = base.B2i32(a5 < 0)
	goto k
l:
	W = a6
	goto m
n:
	X = W
	goto o
p:
	Y = 1
	m.StepsLeft = b - 1
	Fn5048(m, c, Y)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == Y {
		R = r
		S = y
		T = z
		U = 0
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c+124))) = 2
	Z = c + 48
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+52))) = 0
	ab = c + 32
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		goto D
	}
E:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c+44))) = ad
	*(*int64)(unsafe.Add(a, uint32(c+36))) = 0
	ae = c + 84
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = ae
	t = base.B2i32(af == ad)
	u = af
	goto s
B:
	m.StepsLeft = b - 1
	Fn4608(m, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn4608(m, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	goto E
t:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(q == 1) != 0 {
		goto F
	}
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
I:
	goto u
F:
	f = 0
	bc = m.G1
	if bc == 2 {
		goto J
	}
	d = u
	ah = f
	B = f
	ai = f
	aj = f
	ak = f
K:
	bn = m.G1
	if bn == 2 {
		goto L
	}
	al = f
M:
	bu = m.G1
	if bu == 0 {
		goto N
	}
	C = ah
	ao = B
	D = ak
O:
	bz = m.G1
	if bz == 0 {
		goto P
	}
	ap = C
	aq = ao
	v = aj
Q:
	l = ap
	E = aq
	ar = ai
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto S
	}
	F = ar
T:
	bD = m.G1
	as = 0
	if base.B2i32(bD == as)|base.B2i32(al == as) != 0 {
		goto U
	}
V:
	bF = m.G1
	if bF == 0 {
		goto W
	}
b:
	bJ = m.G1
	if bJ == 0 {
		goto X
	}
c:
	au = 1
	bV = m.G1
	if bV == au {
		R = s
		S = t
		T = u
		U = au
		goto a
	}
	goto G
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bh
	ah = bm
	B = bi
	ai = bj
	aj = bk
	ak = bl
	goto K
Y:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	goto c
L:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	al = bt
	goto M
N:
	bv = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if bv != 0 {
		goto Z
	}
	am = B
aa:
	an = d + 60
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	C = base.B2i32(by <= 0)
	ao = am
	D = an
	goto O
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn4608(m, bw)
	a = m.M
	b = m.StepsLeft
	am = bx
	goto aa
P:
	if C != 0 {
		goto b
	}
	ap = 16
	aq = 0
	v = d + 48
	goto Q
S:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+l-16)))
	F = bC
	goto T
U:
	m.StepsLeft = b - 1
	Fn8334(m, F)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto Y
	}
	goto V
W:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+l-12)))
	m.StepsLeft = b - 1
	Fn4608(m, bH)
	a = m.M
	b = m.StepsLeft
	G = E + 1
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	bI = base.B2i32(G < at)
	if G < at {
		l = l + 24
		E = G
		ar = bI
		goto R
	}
	goto b
X:
	bK = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn4608(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn4608(m, bL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	goto I
v:
	av = c + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != 0 {
		goto ab
	}
ac:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = ax
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	ay = c + 104
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	H = ay
	I = base.B2i32(az == ax)
	J = az
	goto w
ab:
	m.StepsLeft = b - 1
	Fn4608(m, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto ac
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(q == 2) != 0 {
		goto ad
	}
ae:
	cK = m.G1
	if cK == 0 {
		goto af
	}
ag:
	goto y
ad:
	i = 0
	b0 = m.G1
	if b0 == 2 {
		goto ah
	}
	e = J
	aB = i
	K = i
	aC = i
	aD = i
	aE = i
ai:
	cb = m.G1
	if cb == 2 {
		goto aj
	}
	aF = i
ak:
	ci = m.G1
	if ci == 0 {
		goto al
	}
	L = aB
	aI = K
	N = aE
am:
	cn = m.G1
	if cn == 0 {
		goto an
	}
	aJ = L
	aK = aI
	w = aD
ao:
	n = aJ
	O = aK
	aL = aC
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto aq
	}
	P = aL
ar:
	cr = m.G1
	aM = 0
	if base.B2i32(cr == aM)|base.B2i32(aF == aM) != 0 {
		goto as
	}
at:
	ct = m.G1
	if ct == 0 {
		goto au
	}
d:
	cx = m.G1
	if cx == 0 {
		goto av
	}
e:
	cJ = m.G1
	if cJ == 1 {
		R = H
		S = I
		T = J
		U = 2
		goto a
	}
	goto ae
ah:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = b5
	aB = ca
	K = b6
	aC = b7
	aD = b8
	aE = b9
	goto ai
aw:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = N
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	goto e
aj:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aF = ch
	goto ak
al:
	cj = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if cj != 0 {
		goto ax
	}
	aG = K
ay:
	aH = e + 60
	cm = *(*int32)(unsafe.Add(a, uint32(aH)))
	L = base.B2i32(cm <= 0)
	aI = aG
	N = aH
	goto am
ax:
	ck = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn4608(m, ck)
	a = m.M
	b = m.StepsLeft
	aG = cl
	goto ay
an:
	if L != 0 {
		goto d
	}
	aJ = 16
	aK = 0
	w = e + 48
	goto ao
aq:
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+n-16)))
	P = cq
	goto ar
as:
	m.StepsLeft = b - 1
	Fn8334(m, P)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto aw
	}
	goto at
au:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+n-12)))
	m.StepsLeft = b - 1
	Fn4608(m, cv)
	a = m.M
	b = m.StepsLeft
	Q = O + 1
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	cw = base.B2i32(Q < aN)
	if Q < aN {
		n = n + 24
		O = Q
		aL = cw
		goto ap
	}
	goto d
av:
	cy = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn4608(m, cy)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(e+48)))
	m.StepsLeft = b - 1
	Fn4608(m, cz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	goto ag
z:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 0
	goto A
}
func Fn5191(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aZ, a0, a1, a2, a3, o, a4, a5, a6, a7, a8, c, ak, A, B int32
	var C, a9, ba, bb, bc, bd, be, bf, f, bg, bh, al, L, am, bi, bj int32
	var p, bk, an, bl, ao, bm, bn, D, bo, bp, ap, d, aq, N, O, bq int32
	var br, q, bs, ar, bt, bu, as, bv, P, bw, E, bx, by, bz, bA, at int32
	var Q, au, bB, bC, g, h, bD, F, bE, bF, bG, bH, bI, i, bJ, bK int32
	var bL, bM, bN, bO, R, G, r, S, T, av, bP, bQ, bR, bS, bT, bU int32
	var bV, U, bW, bX, e, aw, H, V, s, bY, ax, W, bZ, ay, az, b0 int32
	var b1, X, b2, aA, Y, Z, b3, b4, aB, b5, aC, b6, aD, aE, aF, aG int32
	var b7, b8, b9, ca, cb, cc, j, cd, ce, cf, aH, cg, aa, ch, aI, ci int32
	var aJ, cj, aK, ab, ck, cl, cm, I, cn, aL, co, aM, aN, aO, aP, cp int32
	var cq, ac, aQ, cr, aR, cs, ct, J, cu, aS, ad, cv, t, cw, cx, cy int32
	var cz, cA, k, cB, cC, cD, cE, cF, cG, K, ae, af, ag, ah, aT, cH int32
	var cI, cJ, cK, cL, cM, cN, aU, cO, cP, ai, cQ, aV, cR, cS, aW, cT int32
	var cU, cV, cW, cX, cY, cZ, l, c0, c1, c2, aX, c3, aY, aj, c4, u int32
	var v, w, x, y, c5, c6, c7, c8, c9, da, z, db, dc, dd int32
	n = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	c = l0
	ak = n
	A = n
	B = n
	C = n
g:
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	f = n
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	p = ak
k:
	bk = m.G1
	if p != 0 {
		goto l
	}
	an = 1
m:
	if an != 0 {
		goto n
	}
	aM = p
	aN = A
	aO = B
	aP = C
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	ad = aM
q:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto r
	}
	aY = c
s:
	aj = aY
b:
	c4 = m.G1
	if c4 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a4
	ak = a8
	A = a5
	B = a6
	C = a7
	goto g
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = y
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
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
	f = bf
	goto i
j:
	bh = m.G0
	al = 16
	L = bh - al
	m.G0 = L
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = am
	bi = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	bj = Fn8581(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + al
	p = base.B2i32(base.B2i32(bj != 0) == 0)
	goto k
l:
	an = bk
	goto m
n:
	bl = m.G1
	ao = 0
	if base.B2i32(bl == ao)|base.B2i32(f == ao) != 0 {
		goto u
	}
	D = p
v:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	ap = D
	d = A
x:
	aq = ap
	N = B
	O = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = m.G1
	if bq == 0 {
		goto z
	}
	q = aq
A:
	bs = m.G1
	if q != 0 {
		goto B
	}
	ar = 1
C:
	if ar != 0 {
		goto D
	}
	E = q
E:
	bx = m.G1
	if bx == 0 {
		goto F
	}
	g = N
	h = O
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	aa = E
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	ab = aa
K:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	I = ab
M:
	cn = m.G1
	if I != 0 {
		goto N
	}
	aL = 1
O:
	if aL == 0 {
		aq = I
		N = g
		O = h
		goto y
	}
	co = m.G1
	if co == 0 {
		aj = c
		goto b
	}
	aM = I
	aN = d
	aO = g
	aP = h
	goto o
u:
	m.StepsLeft = b - 1
	bm = Fn5086(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		u = p
		v = A
		w = B
		x = C
		y = 0
		goto a
	}
	D = bm
	goto v
w:
	bp = base.B2i32(D == 0)
	if D == 0 {
		aj = c
		goto b
	}
	ap = bp
	d = c + 20
	goto x
z:
	br = *(*int32)(unsafe.Add(a, _consts[65]))
	q = br
	goto A
B:
	ar = bs
	goto C
D:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	P = q
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
S:
	E = P
	goto E
P:
	m.StepsLeft = b - 1
	bu = Fn7932(m, 16867735, 9)
	a = m.M
	b = m.StepsLeft
	as = 1
	bv = m.G1
	if bv == as {
		u = q
		v = d
		w = N
		x = O
		y = as
		goto a
	}
	P = bu
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[65])) = P
	goto S
F:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+4)))
	bA = m.G0
	at = 16
	Q = bA - at
	m.G0 = Q
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = au
	bB = *(*int32)(unsafe.Add(a, uint32(au+8)))
	m.StepsLeft = b - 1
	bC = Fn8580(m, bB)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + at
	g = bC
	h = bz
	goto G
H:
	F = 0
	bE = m.G1
	if bE == 2 {
		goto T
	}
	R = h
	G = E
	r = 3005
	S = c
	T = g
	av = F
U:
	bP = m.G1
	if bP == 2 {
		goto V
	}
	U = F
W:
	bW = m.G1
	if bW == 0 {
		goto X
	}
	H = R
	V = T
	s = av
Y:
	bY = m.G1
	if H != 0 {
		goto Z
	}
	ax = 1
aa:
	W = 0
	bZ = m.G1
	if base.B2i32(bZ == W)|base.B2i32(U == W) != 0 {
		goto ab
	}
	ay = W
ac:
	if ay != 0 {
		goto ad
	}
	X = V
ae:
	b2 = m.G1
	if b2 == 0 {
		goto af
	}
	Y = H
	Z = G
ag:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(U == 1) != 0 {
		goto ah
	}
	aC = r
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cg = m.G1
	if cg == 1 {
		u = E
		v = d
		w = g
		x = h
		y = 2
		goto a
	}
	aa = aH
	goto I
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	R = bJ
	G = bK
	r = bL
	S = bM
	T = bN
	av = bO
	goto U
d:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aG
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	aH = 0
	goto c
V:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	U = bV
	goto W
X:
	bX = m.G0
	e = bX - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	aw = 0
	H = base.B2i32(r == aw)
	V = aw
	s = e
	goto Y
Z:
	ax = bY
	goto aa
ab:
	ay = ax
	goto ac
ad:
	az = 0
	m.StepsLeft = b - 1
	b0 = Fn6406(m, r, S, az, -1)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aD = H
		aE = G
		aF = V
		aG = az
		goto d
	}
	X = b0
	goto ae
af:
	aA = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aA
	Y = s + 8
	Z = aA
	goto ag
ah:
	m.StepsLeft = b - 1
	b4 = Fn8777(m, 4736, Y, X, Z)
	a = m.M
	b = m.StepsLeft
	aB = 1
	b5 = m.G1
	if b5 == aB {
		aD = Y
		aE = Z
		aF = X
		aG = aB
		goto d
	}
	aC = b4
	goto ai
aj:
	m.G0 = s + 32
	aH = aC
	goto c
J:
	aI = base.B2i32(aa == 10)
	if aI == 0 {
		goto ak
	}
	aK = aI
al:
	ab = aK
	goto K
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = ci + 41
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cj)
	aK = aJ
	goto al
L:
	m.StepsLeft = b - 1
	cl = Fn5086(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		u = ab
		v = d
		w = g
		x = h
		y = 3
		goto a
	}
	I = cl
	goto M
N:
	aL = cn
	goto O
p:
	cq = m.G0
	ac = cq - 16
	m.G0 = ac
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aQ
	cr = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn8598(m, cr)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto am
	}
	J = 0
an:
	m.G0 = ac + 16
	if J&1 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	cu = Fn7938(m, J)
	a = m.M
	b = m.StepsLeft
	aS = cu
ap:
	ad = aS
	goto q
am:
	cs = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+32)))
	J = ct
	goto an
ao:
	aS = J<<8 | 14
	goto ap
r:
	t = 0
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	K = c
	ae = ad
	af = t
	ag = t
	ah = t
	aT = t
ar:
	cH = m.G1
	if cH == 2 {
		goto as
	}
	aU = t
at:
	cO = m.G1
	if cO == 0 {
		goto au
	}
	ai = aT
av:
	cQ = m.G1
	aV = 0
	if base.B2i32(cQ == aV)|base.B2i32(aU == aV) != 0 {
		goto aw
	}
	aW = K
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c3 = m.G1
	if c3 == 1 {
		u = ad
		v = aN
		w = aO
		x = aP
		y = 4
		goto a
	}
	aY = aX
	goto s
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	K = cB
	ae = cC
	af = cD
	ag = cE
	ah = cF
	aT = cG
	goto ar
az:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ai
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 24
	aX = 0
	goto e
as:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aU = cN
	goto at
au:
	m.StepsLeft = b - 1
	cP = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	ai = cP
	goto av
aw:
	m.StepsLeft = b - 1
	cR = Fn3836(m, K, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto az
	}
	aW = cR
	goto ax
ay:
	aX = aW
	goto e
t:
	m.StepsLeft = b
	return aj
}
func Fn5192(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aZ, a0, a1, a2, a3, o, a4, a5, a6, a7, a8, c, ak, A, B int32
	var C, a9, ba, bb, bc, bd, be, bf, f, bg, bh, al, L, am, bi, bj int32
	var p, bk, an, bl, ao, bm, bn, D, bo, bp, ap, d, aq, N, O, bq int32
	var br, q, bs, ar, bt, bu, as, bv, P, bw, E, bx, by, bz, bA, at int32
	var Q, au, bB, bC, g, h, bD, F, bE, bF, bG, bH, bI, i, bJ, bK int32
	var bL, bM, bN, bO, R, G, r, S, T, av, bP, bQ, bR, bS, bT, bU int32
	var bV, U, bW, bX, e, aw, H, V, s, bY, ax, W, bZ, ay, az, b0 int32
	var b1, X, b2, aA, Y, Z, b3, b4, aB, b5, aC, b6, aD, aE, aF, aG int32
	var b7, b8, b9, ca, cb, cc, j, cd, ce, cf, aH, cg, aa, ch, aI, ci int32
	var aJ, cj, aK, ab, ck, cl, cm, I, cn, aL, co, aM, aN, aO, aP, cp int32
	var cq, ac, aQ, cr, aR, cs, ct, J, cu, aS, ad, cv, t, cw, cx, cy int32
	var cz, cA, k, cB, cC, cD, cE, cF, cG, K, ae, af, ag, ah, aT, cH int32
	var cI, cJ, cK, cL, cM, cN, aU, cO, cP, ai, cQ, aV, cR, cS, aW, cT int32
	var cU, cV, cW, cX, cY, cZ, l, c0, c1, c2, aX, c3, aY, aj, c4, u int32
	var v, w, x, y, c5, c6, c7, c8, c9, da, z, db, dc, dd int32
	n = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	c = l0
	ak = n
	A = n
	B = n
	C = n
g:
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	f = n
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	p = ak
k:
	bk = m.G1
	if p != 0 {
		goto l
	}
	an = 1
m:
	if an != 0 {
		goto n
	}
	aM = p
	aN = A
	aO = B
	aP = C
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	ad = aM
q:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto r
	}
	aY = c
s:
	aj = aY
b:
	c4 = m.G1
	if c4 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a4
	ak = a8
	A = a5
	B = a6
	C = a7
	goto g
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = y
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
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
	f = bf
	goto i
j:
	bh = m.G0
	al = 16
	L = bh - al
	m.G0 = L
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = am
	bi = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	bj = Fn8581(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + al
	p = base.B2i32(base.B2i32(bj != 0) == 0)
	goto k
l:
	an = bk
	goto m
n:
	bl = m.G1
	ao = 0
	if base.B2i32(bl == ao)|base.B2i32(f == ao) != 0 {
		goto u
	}
	D = p
v:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	ap = D
	d = A
x:
	aq = ap
	N = B
	O = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = m.G1
	if bq == 0 {
		goto z
	}
	q = aq
A:
	bs = m.G1
	if q != 0 {
		goto B
	}
	ar = 1
C:
	if ar != 0 {
		goto D
	}
	E = q
E:
	bx = m.G1
	if bx == 0 {
		goto F
	}
	g = N
	h = O
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	aa = E
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	ab = aa
K:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	I = ab
M:
	cn = m.G1
	if I != 0 {
		goto N
	}
	aL = 1
O:
	if aL == 0 {
		aq = I
		N = g
		O = h
		goto y
	}
	co = m.G1
	if co == 0 {
		aj = c
		goto b
	}
	aM = I
	aN = d
	aO = g
	aP = h
	goto o
u:
	m.StepsLeft = b - 1
	bm = Fn5086(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		u = p
		v = A
		w = B
		x = C
		y = 0
		goto a
	}
	D = bm
	goto v
w:
	bp = base.B2i32(D == 0)
	if D == 0 {
		aj = c
		goto b
	}
	ap = bp
	d = c + 20
	goto x
z:
	br = *(*int32)(unsafe.Add(a, _consts[66]))
	q = br
	goto A
B:
	ar = bs
	goto C
D:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	P = q
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
S:
	E = P
	goto E
P:
	m.StepsLeft = b - 1
	bu = Fn7932(m, 16831766, 9)
	a = m.M
	b = m.StepsLeft
	as = 1
	bv = m.G1
	if bv == as {
		u = q
		v = d
		w = N
		x = O
		y = as
		goto a
	}
	P = bu
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[66])) = P
	goto S
F:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+4)))
	bA = m.G0
	at = 16
	Q = bA - at
	m.G0 = Q
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = au
	bB = *(*int32)(unsafe.Add(a, uint32(au+8)))
	m.StepsLeft = b - 1
	bC = Fn8580(m, bB)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + at
	g = bC
	h = bz
	goto G
H:
	F = 0
	bE = m.G1
	if bE == 2 {
		goto T
	}
	R = h
	G = E
	r = 3005
	S = c
	T = g
	av = F
U:
	bP = m.G1
	if bP == 2 {
		goto V
	}
	U = F
W:
	bW = m.G1
	if bW == 0 {
		goto X
	}
	H = R
	V = T
	s = av
Y:
	bY = m.G1
	if H != 0 {
		goto Z
	}
	ax = 1
aa:
	W = 0
	bZ = m.G1
	if base.B2i32(bZ == W)|base.B2i32(U == W) != 0 {
		goto ab
	}
	ay = W
ac:
	if ay != 0 {
		goto ad
	}
	X = V
ae:
	b2 = m.G1
	if b2 == 0 {
		goto af
	}
	Y = H
	Z = G
ag:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(U == 1) != 0 {
		goto ah
	}
	aC = r
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cg = m.G1
	if cg == 1 {
		u = E
		v = d
		w = g
		x = h
		y = 2
		goto a
	}
	aa = aH
	goto I
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	R = bJ
	G = bK
	r = bL
	S = bM
	T = bN
	av = bO
	goto U
d:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aG
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	aH = 0
	goto c
V:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	U = bV
	goto W
X:
	bX = m.G0
	e = bX - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	aw = 0
	H = base.B2i32(r == aw)
	V = aw
	s = e
	goto Y
Z:
	ax = bY
	goto aa
ab:
	ay = ax
	goto ac
ad:
	az = 0
	m.StepsLeft = b - 1
	b0 = Fn6406(m, r, S, az, -1)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aD = H
		aE = G
		aF = V
		aG = az
		goto d
	}
	X = b0
	goto ae
af:
	aA = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aA
	Y = s + 8
	Z = aA
	goto ag
ah:
	m.StepsLeft = b - 1
	b4 = Fn8777(m, 4736, Y, X, Z)
	a = m.M
	b = m.StepsLeft
	aB = 1
	b5 = m.G1
	if b5 == aB {
		aD = Y
		aE = Z
		aF = X
		aG = aB
		goto d
	}
	aC = b4
	goto ai
aj:
	m.G0 = s + 32
	aH = aC
	goto c
J:
	aI = base.B2i32(aa == 10)
	if aI == 0 {
		goto ak
	}
	aK = aI
al:
	ab = aK
	goto K
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = ci + 41
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cj)
	aK = aJ
	goto al
L:
	m.StepsLeft = b - 1
	cl = Fn5086(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		u = ab
		v = d
		w = g
		x = h
		y = 3
		goto a
	}
	I = cl
	goto M
N:
	aL = cn
	goto O
p:
	cq = m.G0
	ac = cq - 16
	m.G0 = ac
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aQ
	cr = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn8598(m, cr)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto am
	}
	J = 0
an:
	m.G0 = ac + 16
	if J&1 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	cu = Fn7938(m, J)
	a = m.M
	b = m.StepsLeft
	aS = cu
ap:
	ad = aS
	goto q
am:
	cs = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+32)))
	J = ct
	goto an
ao:
	aS = J<<8 | 14
	goto ap
r:
	t = 0
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	K = c
	ae = ad
	af = t
	ag = t
	ah = t
	aT = t
ar:
	cH = m.G1
	if cH == 2 {
		goto as
	}
	aU = t
at:
	cO = m.G1
	if cO == 0 {
		goto au
	}
	ai = aT
av:
	cQ = m.G1
	aV = 0
	if base.B2i32(cQ == aV)|base.B2i32(aU == aV) != 0 {
		goto aw
	}
	aW = K
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c3 = m.G1
	if c3 == 1 {
		u = ad
		v = aN
		w = aO
		x = aP
		y = 4
		goto a
	}
	aY = aX
	goto s
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	K = cB
	ae = cC
	af = cD
	ag = cE
	ah = cF
	aT = cG
	goto ar
az:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ai
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 24
	aX = 0
	goto e
as:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aU = cN
	goto at
au:
	m.StepsLeft = b - 1
	cP = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	ai = cP
	goto av
aw:
	m.StepsLeft = b - 1
	cR = Fn3836(m, K, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto az
	}
	aW = cR
	goto ax
ay:
	aX = aW
	goto e
t:
	m.StepsLeft = b
	return aj
}
func Fn5193(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aZ, a0, a1, a2, a3, o, a4, a5, a6, a7, a8, c, ak, A, B int32
	var C, a9, ba, bb, bc, bd, be, bf, f, bg, bh, al, L, am, bi, bj int32
	var p, bk, an, bl, ao, bm, bn, D, bo, bp, ap, d, aq, N, O, bq int32
	var br, q, bs, ar, bt, bu, as, bv, P, bw, E, bx, by, bz, bA, at int32
	var Q, au, bB, bC, g, h, bD, F, bE, bF, bG, bH, bI, i, bJ, bK int32
	var bL, bM, bN, bO, R, G, r, S, T, av, bP, bQ, bR, bS, bT, bU int32
	var bV, U, bW, bX, e, aw, H, V, s, bY, ax, W, bZ, ay, az, b0 int32
	var b1, X, b2, aA, Y, Z, b3, b4, aB, b5, aC, b6, aD, aE, aF, aG int32
	var b7, b8, b9, ca, cb, cc, j, cd, ce, cf, aH, cg, aa, ch, aI, ci int32
	var aJ, cj, aK, ab, ck, cl, cm, I, cn, aL, co, aM, aN, aO, aP, cp int32
	var cq, ac, aQ, cr, aR, cs, ct, J, cu, aS, ad, cv, t, cw, cx, cy int32
	var cz, cA, k, cB, cC, cD, cE, cF, cG, K, ae, af, ag, ah, aT, cH int32
	var cI, cJ, cK, cL, cM, cN, aU, cO, cP, ai, cQ, aV, cR, cS, aW, cT int32
	var cU, cV, cW, cX, cY, cZ, l, c0, c1, c2, aX, c3, aY, aj, c4, u int32
	var v, w, x, y, c5, c6, c7, c8, c9, da, z, db, dc, dd int32
	n = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	c = l0
	ak = n
	A = n
	B = n
	C = n
g:
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	f = n
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	p = ak
k:
	bk = m.G1
	if p != 0 {
		goto l
	}
	an = 1
m:
	if an != 0 {
		goto n
	}
	aM = p
	aN = A
	aO = B
	aP = C
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	ad = aM
q:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto r
	}
	aY = c
s:
	aj = aY
b:
	c4 = m.G1
	if c4 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a4
	ak = a8
	A = a5
	B = a6
	C = a7
	goto g
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = y
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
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
	f = bf
	goto i
j:
	bh = m.G0
	al = 16
	L = bh - al
	m.G0 = L
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = am
	bi = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	bj = Fn8581(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + al
	p = base.B2i32(base.B2i32(bj != 0) == 0)
	goto k
l:
	an = bk
	goto m
n:
	bl = m.G1
	ao = 0
	if base.B2i32(bl == ao)|base.B2i32(f == ao) != 0 {
		goto u
	}
	D = p
v:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	ap = D
	d = A
x:
	aq = ap
	N = B
	O = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = m.G1
	if bq == 0 {
		goto z
	}
	q = aq
A:
	bs = m.G1
	if q != 0 {
		goto B
	}
	ar = 1
C:
	if ar != 0 {
		goto D
	}
	E = q
E:
	bx = m.G1
	if bx == 0 {
		goto F
	}
	g = N
	h = O
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	aa = E
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	ab = aa
K:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	I = ab
M:
	cn = m.G1
	if I != 0 {
		goto N
	}
	aL = 1
O:
	if aL == 0 {
		aq = I
		N = g
		O = h
		goto y
	}
	co = m.G1
	if co == 0 {
		aj = c
		goto b
	}
	aM = I
	aN = d
	aO = g
	aP = h
	goto o
u:
	m.StepsLeft = b - 1
	bm = Fn5086(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		u = p
		v = A
		w = B
		x = C
		y = 0
		goto a
	}
	D = bm
	goto v
w:
	bp = base.B2i32(D == 0)
	if D == 0 {
		aj = c
		goto b
	}
	ap = bp
	d = c + 20
	goto x
z:
	br = *(*int32)(unsafe.Add(a, _consts[67]))
	q = br
	goto A
B:
	ar = bs
	goto C
D:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	P = q
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
S:
	E = P
	goto E
P:
	m.StepsLeft = b - 1
	bu = Fn7932(m, 16789047, 14)
	a = m.M
	b = m.StepsLeft
	as = 1
	bv = m.G1
	if bv == as {
		u = q
		v = d
		w = N
		x = O
		y = as
		goto a
	}
	P = bu
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[67])) = P
	goto S
F:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+4)))
	bA = m.G0
	at = 16
	Q = bA - at
	m.G0 = Q
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = au
	bB = *(*int32)(unsafe.Add(a, uint32(au+8)))
	m.StepsLeft = b - 1
	bC = Fn8580(m, bB)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + at
	g = bC
	h = bz
	goto G
H:
	F = 0
	bE = m.G1
	if bE == 2 {
		goto T
	}
	R = h
	G = E
	r = 3005
	S = c
	T = g
	av = F
U:
	bP = m.G1
	if bP == 2 {
		goto V
	}
	U = F
W:
	bW = m.G1
	if bW == 0 {
		goto X
	}
	H = R
	V = T
	s = av
Y:
	bY = m.G1
	if H != 0 {
		goto Z
	}
	ax = 1
aa:
	W = 0
	bZ = m.G1
	if base.B2i32(bZ == W)|base.B2i32(U == W) != 0 {
		goto ab
	}
	ay = W
ac:
	if ay != 0 {
		goto ad
	}
	X = V
ae:
	b2 = m.G1
	if b2 == 0 {
		goto af
	}
	Y = H
	Z = G
ag:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(U == 1) != 0 {
		goto ah
	}
	aC = r
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cg = m.G1
	if cg == 1 {
		u = E
		v = d
		w = g
		x = h
		y = 2
		goto a
	}
	aa = aH
	goto I
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	R = bJ
	G = bK
	r = bL
	S = bM
	T = bN
	av = bO
	goto U
d:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aG
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	aH = 0
	goto c
V:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	U = bV
	goto W
X:
	bX = m.G0
	e = bX - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	aw = 0
	H = base.B2i32(r == aw)
	V = aw
	s = e
	goto Y
Z:
	ax = bY
	goto aa
ab:
	ay = ax
	goto ac
ad:
	az = 0
	m.StepsLeft = b - 1
	b0 = Fn6406(m, r, S, az, -1)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aD = H
		aE = G
		aF = V
		aG = az
		goto d
	}
	X = b0
	goto ae
af:
	aA = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aA
	Y = s + 8
	Z = aA
	goto ag
ah:
	m.StepsLeft = b - 1
	b4 = Fn8777(m, 4736, Y, X, Z)
	a = m.M
	b = m.StepsLeft
	aB = 1
	b5 = m.G1
	if b5 == aB {
		aD = Y
		aE = Z
		aF = X
		aG = aB
		goto d
	}
	aC = b4
	goto ai
aj:
	m.G0 = s + 32
	aH = aC
	goto c
J:
	aI = base.B2i32(aa == 10)
	if aI == 0 {
		goto ak
	}
	aK = aI
al:
	ab = aK
	goto K
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = ci + 41
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cj)
	aK = aJ
	goto al
L:
	m.StepsLeft = b - 1
	cl = Fn5086(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		u = ab
		v = d
		w = g
		x = h
		y = 3
		goto a
	}
	I = cl
	goto M
N:
	aL = cn
	goto O
p:
	cq = m.G0
	ac = cq - 16
	m.G0 = ac
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aQ
	cr = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn8598(m, cr)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto am
	}
	J = 0
an:
	m.G0 = ac + 16
	if J&1 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	cu = Fn7938(m, J)
	a = m.M
	b = m.StepsLeft
	aS = cu
ap:
	ad = aS
	goto q
am:
	cs = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+32)))
	J = ct
	goto an
ao:
	aS = J<<8 | 14
	goto ap
r:
	t = 0
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	K = c
	ae = ad
	af = t
	ag = t
	ah = t
	aT = t
ar:
	cH = m.G1
	if cH == 2 {
		goto as
	}
	aU = t
at:
	cO = m.G1
	if cO == 0 {
		goto au
	}
	ai = aT
av:
	cQ = m.G1
	aV = 0
	if base.B2i32(cQ == aV)|base.B2i32(aU == aV) != 0 {
		goto aw
	}
	aW = K
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c3 = m.G1
	if c3 == 1 {
		u = ad
		v = aN
		w = aO
		x = aP
		y = 4
		goto a
	}
	aY = aX
	goto s
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	K = cB
	ae = cC
	af = cD
	ag = cE
	ah = cF
	aT = cG
	goto ar
az:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ai
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 24
	aX = 0
	goto e
as:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aU = cN
	goto at
au:
	m.StepsLeft = b - 1
	cP = Fn4137(m)
	a = m.M
	b = m.StepsLeft
	ai = cP
	goto av
aw:
	m.StepsLeft = b - 1
	cR = Fn3836(m, K, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto az
	}
	aW = cR
	goto ax
ay:
	aX = aW
	goto e
t:
	m.StepsLeft = b
	return aj
}
func Fn5206(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aX, aY, aZ, a0, a1, k, a2, a3, a4, a5, a6, l, n, N, am int32
	var r, a7, a8, a9, ba, bb, bc, bd, o, be, bf, O, E, bg, an, bh int32
	var bi, P, bj, F, bk, bl, ao, g, G, bm, bn, bo, Q, ap, bp, aq int32
	var bq, br, ar, bs, as, R, at, bt, bu, s, t, u, bv, H, bw, bx int32
	var by, bz, bA, d, bB, bC, bD, bE, bF, bG, bH, bI, S, T, U, V int32
	var W, au, av, aw, bJ, bK, bL, bM, bN, bO, bP, ax, bQ, bR, X, Y int32
	var bS, bT, ay, I, Z, aa, ab, bU, az, bV, bW, aA, bX, bY, bZ, b0 int32
	var b1, b2, b3, e, b4, b5, b6, aB, aC, b7, ac, b8, J, p, v, w int32
	var b9, ca, cb, aD, aE, ad, cc, aF, cd, ce, cf, cg, ch, ae, ci, aG int32
	var cj, ck, cl, cm, cn, co, cp, aH, cq, aI, cr, K, cs, aJ, aK, ct int32
	var cu, c, cv, aL, aM, aN, cw, aO, cx, cy, cz, cA, cB, cC, cD, af int32
	var cE, cF, cG, ag, cH, aP, L, ah, ai, aj, cI, aQ, aR, aS, aT, cJ int32
	var cK, ak, cL, cM, cN, x, y, z, A, B, cO, cP, cQ, cR, cS, cT int32
	var q, cU, cV, cW int32
	var cX, h, cY, i, cZ, c0, j, aU, aV, f, al, aW, C int64
	D = 0
	aX = m.G1
	if aX == 2 {
		goto f
	}
	l = l0
	n = l1
	N = D
	am = D
	r = D
	h = 0
g:
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	o = D
i:
	be = m.G1
	if be == 0 {
		goto j
	}
	E = am
k:
	bg = m.G1
	an = 0
	if base.B2i32(bg == an)|base.B2i32(o == an) != 0 {
		goto l
	}
	P = N
m:
	bj = m.G1
	if bj != 0 {
		goto n
	}
	F = base.B2i32(P == 0)
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	g = l
	G = F
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	s = n
	t = G
	u = r
s:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	ac = g
u:
	b8 = m.G1
	if b8 == 0 {
		L = ac
		ah = s
		ai = t
		aj = u
		al = h
		goto c
	}
	J = ac
	p = s
	v = t
	w = u
v:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
	i = h
x:
	cb = m.G1
	if cb == 0 {
		goto y
	}
	ad = J
z:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(o == 3) != 0 {
		goto A
	}
	aP = ad
B:
	L = aP
	ah = p
	ai = v
	aj = w
	al = i
c:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	aQ = L
	aR = ah
	aS = ai
	aT = aj
	aW = al
D:
	cJ = m.G1
	if cJ == 0 {
		goto E
	}
	ak = aQ
F:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(o == 4) != 0 {
		goto G
	}
H:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 28
	a1 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cX = *(*int64)(unsafe.Add(a, uint32(k)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = a2
	n = a6
	N = a3
	am = a4
	r = a5
	h = cX
	goto g
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = B
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = A
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 28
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
	o = bd
	goto i
j:
	bf = m.G0
	O = bf - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = n
	E = O
	goto k
l:
	m.StepsLeft = b - 1
	bh = Fn5086(m, l)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		x = l
		y = n
		z = N
		A = r
		C = h
		B = 0
		goto a
	}
	P = bh
	goto m
n:
	F = P
	goto o
p:
	if F != 0 {
		aQ = l
		aR = n
		aS = F
		aT = r
		aW = h
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+20)))
	ao = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	g = ao
	G = base.B2i32(ao == 0)
	goto q
r:
	if G != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if bn&31 == 11 {
		J = g
		p = n
		v = G
		w = r
		goto v
	}
d:
	bo = m.G0
	Q = bo - 16
	m.G0 = Q
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ap
	bp = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	m.StepsLeft = b - 1
	aq = Fn8598(m, bp)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto J
	}
	ar = 0
K:
	m.G0 = Q + 16
	bs = m.G0
	as = 16
	R = bs - as
	m.G0 = R
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = at
	bt = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	bu = Fn8580(m, bt)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + as
	s = ar
	t = E + 12
	u = base.B2i32(bu != 0)
	goto s
J:
	bq = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+32)))
	ar = br
	goto K
t:
	H = 0
	bw = m.G1
	if bw == 2 {
		goto L
	}
	S = g
	T = s
	U = 1
	V = t
	W = u
	au = H
	av = H
	aw = H
M:
	bJ = m.G1
	if bJ == 2 {
		goto N
	}
	ax = H
O:
	bQ = m.G1
	if bQ == 0 {
		goto P
	}
	I = W
	Z = au
	aa = av
	ab = aw
Q:
	bU = m.G1
	az = 0
	if base.B2i32(bU == az)|base.B2i32(ax == az) != 0 {
		goto R
	}
	aA = I
S:
	bX = m.G1
	if bX == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = 1
	b7 = m.G1
	if b7 == aC {
		x = g
		y = s
		z = t
		A = u
		C = h
		B = aC
		goto a
	}
	ac = aB
	goto u
L:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 32
	bA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	S = bB
	T = bC
	U = bD
	V = bE
	W = bF
	au = bI
	av = bG
	aw = bH
	goto M
U:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Z
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 32
	aB = 0
	goto e
N:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ax = bP
	goto O
P:
	bR = m.G0
	X = bR - 16
	m.G0 = X
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	bS = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	if W != 0 {
		goto V
	}
	ay = 0
W:
	I = ay
	Z = bT
	aa = X
	ab = Y
	goto Q
V:
	ay = 3
	goto W
R:
	m.StepsLeft = b - 1
	bV = Fn8761(m, ab, S, T, U, V, I, Z)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto U
	}
	aA = bV
	goto S
T:
	m.G0 = aa + 16
	aB = aA
	goto e
w:
	m.StepsLeft = b - 1
	cY = Fn5260(m, J, p, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		x = J
		y = p
		z = v
		A = w
		C = h
		B = 2
		goto a
	}
	i = cY
	goto x
y:
	aD = base.B2i32(2147483647 < uint64(i+1073741824))
	if aD != 0 {
		ad = aD
		goto z
	}
	aE = 1
	L = base.I32_wrap_i64(i)<<(uint(aE)%32) | aE
	ah = p
	ai = v
	aj = w
	al = i
	goto c
A:
	aF = 0
	cd = m.G1
	if cd == 2 {
		goto X
	}
	j = i
	aG = aF
	aU = 0
Y:
	cj = m.G1
	if cj == 2 {
		goto Z
	}
	aH = aF
aa:
	cq = m.G1
	if cq == 0 {
		goto ab
	}
	K = aG
	f = aU
ac:
	cs = m.G1
	aJ = 0
	if base.B2i32(cs == aJ)|base.B2i32(aH == aJ) != 0 {
		goto ad
	}
	c = K
ae:
	cv = m.G1
	if cv == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cH = m.G1
	if cH == 1 {
		x = ad
		y = p
		z = v
		A = w
		C = i
		B = 3
		goto a
	}
	aP = ag
	goto B
X:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ch)))
	cZ = *(*int64)(unsafe.Add(a, uint32(ae)))
	c0 = *(*int64)(unsafe.Add(a, uint32(ae)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	j = cZ
	aG = ci
	aU = c0
	goto Y
ag:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(af))) = j
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = f
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	ag = 0
	goto b
Z:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aH = cp
	goto aa
ab:
	if !(uint64(j+1073741824) <= 2147483647) {
		aV = j >> 63
		cr = *(*int32)(unsafe.Add(a, _consts[18]))
		K = cr
		f = aV ^ j - aV
		goto ac
	}
	aI = 1
	ag = base.I32_wrap_i64(j)<<(uint(aI)%32) | aI
	goto b
ad:
	aK = 1
	m.StepsLeft = b - 1
	ct = Fn3245(m, K, 2, aK)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aK {
		goto ag
	}
	c = ct
	goto ae
af:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&16384 != 0 {
		goto ah
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = f
	if 4294967296 <= uint64(f) {
		goto ai
	}
	aO = base.B2i32(base.I32_wrap_i64(f) != 0)
aj:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aO
ak:
	if j < 0 {
		goto al
	}
am:
	ag = c
	goto b
ah:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto an
	}
	aM = 0
ao:
	if 4294967296 <= uint64(f) {
		goto ap
	}
	aN = aM
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = aL&-16744449 | aN
	goto ak
an:
	aM = 32768
	goto ao
ap:
	aN = 65536
	goto aq
ai:
	aO = 2
	goto aj
al:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cx & -8193
	goto am
C:
	m.G0 = E + 16
	m.StepsLeft = b
	return L
E:
	cK = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = cK
	goto F
G:
	m.StepsLeft = b - 1
	Fn3986(m, ak, 16839324, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		x = ak
		y = aR
		z = aS
		A = aT
		C = aW
		B = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5247(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, K, L, N, O, P, l, Q, R, c, n, S, T, U, V, W int32
	var X, Y, o, Z, aa, p, k, g, q, ab, r, s, t, u, v, w int32
	var ac, ad, i, ae, x, af, ag, j, y, z, ah, f, ai, A, B, C int32
	var d, aj, D, E, F, G, H, I, b, ak, al, am, an, ao, ap, aq int32
	var J, ar, as, at int32
	h = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	c = l0
	n = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	o = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	k = h
	g = n
	q = h
g:
	ab = m.G1
	if ab|q == 0 {
		goto h
	}
	ac = m.G1
	if ac == 0 {
		goto i
	}
	i = c
j:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(o == x) != 0 {
		goto k
	}
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	j = i
n:
	if j&4096 != 0 {
		goto o
	}
	y = 16831924
p:
	if j&4 != 0 {
		goto q
	}
	z = y
r:
	ah = m.G1
	if ah == 0 {
		b = z
		goto a
	}
	f = j
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	d = f
u:
	aj = m.G1
	if aj != 0 {
		goto v
	}
	if d&128 != 0 {
		goto w
	}
	if d&4096 != 0 {
		goto x
	}
	G = 16957510
y:
	if d&4 != 0 {
		goto z
	}
	H = G
A:
	I = H
B:
	b = I
a:
	ak = m.G1
	if ak == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 8
	P = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = Q
	n = R
	goto c
D:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 8
	m.StepsLeft = e
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	o = Y
	goto e
f:
	aa = m.G0
	p = aa - 16
	m.G0 = p
	k = c & 3
	g = p
	q = base.B2i32(c&64 == 0)
	goto g
h:
	r = c & 4096
	if r != 0 {
		goto E
	}
	s = 16957525
F:
	t = c & 4
	if t != 0 {
		goto G
	}
	u = s
H:
	if k == 3 {
		b = u
		goto a
	}
	if r != 0 {
		goto I
	}
	v = 16910486
J:
	if t != 0 {
		goto K
	}
	w = v
L:
	b = w
	goto a
E:
	s = 16957506
	goto F
G:
	u = 16957521
	goto H
I:
	v = 16799546
	goto J
K:
	w = 16909495
	goto L
i:
	switch k - 1 {
	case 0:
		j = c
		goto n
	case 1:
		f = c
		goto s
	case 2:
		d = c
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	i = ad
	goto j
k:
	m.StepsLeft = e - 1
	Fn3986(m, i, 16783130, g)
	a = m.M
	e = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto D
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	y = 16788177
	goto p
q:
	z = 16909374
	goto r
t:
	A = f & 4
	if f&1024 != 0 {
		goto M
	}
	if A != 0 {
		b = 16909067
		goto a
	}
	if f&4096 != 0 {
		goto N
	}
	C = 16783898
O:
	b = C
	goto a
M:
	if A != 0 {
		b = 16782835
		goto a
	}
	if f&4096 != 0 {
		goto P
	}
	B = 16781700
Q:
	b = B
	goto a
P:
	B = 16781703
	goto Q
N:
	C = 16785679
	goto O
v:
	I = d
	goto B
w:
	D = d & 4
	if d&1024 != 0 {
		goto R
	}
	if D != 0 {
		b = 16957513
		goto a
	}
	if d&4096 != 0 {
		goto S
	}
	F = 16957495
T:
	b = F
	goto a
R:
	if D != 0 {
		b = 16783098
		goto a
	}
	if d&4096 != 0 {
		goto U
	}
	E = 16783089
V:
	b = E
	goto a
U:
	E = 16783093
	goto V
S:
	F = 16957498
	goto T
x:
	G = 16957502
	goto y
z:
	H = 16957517
	goto A
C:
	m.G0 = g + 16
	m.StepsLeft = e
	return b
}
func Fn5256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aR, aS, aT, aU, aV, d, aW, aX, aY, aZ, a0, a1, a2, a3, c int32
	var E, ai, F, aj, G, H, I, a4, a5, a6, a7, a8, a9, ba, h, bb int32
	var ak, bc, l, n, bd, al, be, am, i, bf, bg, bh, bi, bj, o, bk int32
	var bl, bm, bn, bo, an, ao, ap, X, J, bp, bq, br, bs, bt, bu, bv int32
	var K, bw, bx, aq, by, bz, p, L, N, bA, ar, bB, as, bC, bD, Y int32
	var bE, O, bF, at, P, bG, bH, au, bI, q, bJ, av, aw, Z, aa, bK int32
	var bL, bM, ax, bN, ay, bO, ab, ac, ad, ae, bP, bQ, bR, bS, bT, bU int32
	var r, bV, bW, bX, az, bY, g, bZ, aA, b0, aB, b1, b2, Q, R, s int32
	var j, k, b3, b4, aC, b5, S, b6, T, b7, t, U, af, ag, b8, b9 int32
	var ca, aD, cb, cc, cd, ce, V, W, u, cf, cg, ch, v, ci, aE, aF int32
	var aG, aH, aI, aJ, cj, aK, aL, aM, aN, aO, aP, aQ, ck, cl, ah, cm int32
	var cn, co, w, x, y, z, A, B, C, D, cp, cq, cr, cs, ct, cu int32
	var e, cv, cw, cx int32
	f = 0
	aR = m.G1
	if aR == 2 {
		goto d
	}
	c = l0
	E = l1
	ai = f
	F = f
	aj = f
	G = f
	H = f
	I = f
e:
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	h = f
g:
	bb = m.G1
	if bb == 0 {
		goto h
	}
	l = ai
	n = aj
i:
	bd = m.G1
	if n != 0 {
		goto j
	}
	al = 1
k:
	if al != 0 {
		goto l
	}
	aK = c
	aL = l
	aM = F
	aN = n
	aO = G
	aP = H
	aQ = I
m:
	ck = m.G1
	if ck == 0 {
		goto n
	}
	ah = aK
o:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 4) != 0 {
		goto p
	}
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 32
	aV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aW
	E = a3
	ai = aX
	F = aY
	aj = aZ
	G = a0
	H = a1
	I = a2
	goto e
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = D
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 32
	m.StepsLeft = b
	return 0
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	h = ba
	goto g
h:
	ak = c + 8
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	l = ak
	n = base.B2i32(bc == 0)
	goto i
j:
	al = bd
	goto k
l:
	be = m.G1
	am = 0
	if base.B2i32(be == am)|base.B2i32(h == am) != 0 {
		goto s
	}
	g = n
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	Q = l
	R = F
	s = G
	j = H
	k = I
v:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	S = Q
x:
	b6 = m.G1
	if b6 != 0 {
		goto y
	}
	T = base.B2i32(S == 2)
z:
	b7 = m.G1
	if b7 == 0 {
		goto A
	}
	t = c
B:
	U = S
	af = T
	ag = s
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	aD = U
E:
	cb = m.G1
	if cb == 0 {
		goto F
	}
	V = aD
	W = af
	u = ag
G:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	v = V
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	aF = W
K:
	aG = t
	aH = v
	aI = aF
	aJ = u
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	aK = aG
	aL = aH
	aM = aI
	aN = g
	aO = aJ
	aP = j
	aQ = k
	goto m
s:
	i = 0
	bf = m.G1
	if bf == 2 {
		goto N
	}
	an = i
	ao = i
	ap = i
	X = i
	J = i
O:
	bp = m.G1
	if bp == 2 {
		goto P
	}
	K = i
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	p = an
	L = ao
	N = ap
S:
	bA = m.G1
	if L != 0 {
		goto T
	}
	ar = 1
U:
	if ar != 0 {
		goto V
	}
	O = p
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	P = L
Y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(K == 1) != 0 {
		goto Z
	}
	q = O
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	Z = P
	aa = J
ac:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(K == 2) != 0 {
		goto ad
	}
	ax = X
ae:
	bN = m.G1
	if bN == 0 {
		goto af
	}
ag:
	ay = q
ah:
	bO = m.G1
	if bO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bY = m.G1
	if bY == 1 {
		w = c
		x = l
		y = F
		z = n
		A = G
		B = H
		C = I
		D = 0
		goto a
	}
	g = az
	goto t
N:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	an = bk
	ao = bl
	ap = bm
	X = bo
	J = bn
	goto O
b:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ae
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = X
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	az = 0
	goto c
P:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	K = bv
	goto Q
R:
	bx = m.G0
	aq = bx - 16
	m.G0 = aq
	by = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	bz = Fn4572(m, 24)
	a = m.M
	b = m.StepsLeft
	p = by
	L = base.B2i32(bz == 0)
	N = aq
	goto S
T:
	ar = bA
	goto U
V:
	bB = m.G1
	as = 0
	if base.B2i32(bB == as)|base.B2i32(K == as) != 0 {
		goto aj
	}
	Y = p
ak:
	bE = m.G1
	if bE == 0 {
		ay = Y
		goto ah
	}
	O = Y
	goto W
aj:
	m.StepsLeft = b - 1
	bC = Fn4456(m, p, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ab = p
		ac = L
		ad = J
		ae = 0
		goto b
	}
	Y = bC
	goto ak
X:
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = at
	P = at
	goto Y
Z:
	m.StepsLeft = b - 1
	bH = Fn4455(m, P, O, 7, 24)
	a = m.M
	b = m.StepsLeft
	au = 1
	bI = m.G1
	if bI == au {
		ab = O
		ac = P
		ad = J
		ae = au
		goto b
	}
	q = bH
	goto aa
ab:
	av = q + 20
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = q + 12
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	Z = av
	aa = aw
	goto ac
ad:
	m.StepsLeft = b - 1
	bL = Fn4530(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		ab = q
		ac = Z
		ad = aa
		ae = 2
		goto b
	}
	ax = bL
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax
	goto ag
ai:
	m.G0 = N + 16
	az = ay
	goto c
u:
	aA = c + 4
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = c + 12
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = b2
	R = b0
	s = b1 & 1
	j = aA
	k = aB
	goto v
w:
	m.StepsLeft = b - 1
	b4 = Fn5034(m, R, Q, s, E)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b5 = m.G1
	if b5 == aC {
		w = c
		x = Q
		y = R
		z = g
		A = s
		B = j
		C = k
		D = aC
		goto a
	}
	S = b4
	goto x
y:
	T = R
	goto z
A:
	if T != 0 {
		aG = c
		aH = S
		aI = T
		aJ = s
		goto L
	}
	t = c + 8
	goto B
D:
	m.StepsLeft = b - 1
	b9 = Fn3070(m, g, U)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		w = t
		x = U
		y = af
		z = g
		A = ag
		B = j
		C = k
		D = 2
		goto a
	}
	aD = b9
	goto E
F:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	V = ce
	W = cc
	u = cd & 1
	goto G
H:
	m.StepsLeft = b - 1
	cg = Fn5034(m, V, W, u, E)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		w = t
		x = V
		y = W
		z = g
		A = u
		B = j
		C = k
		D = 3
		goto a
	}
	v = cg
	goto I
J:
	aE = base.B2i32(v != 2)
	if v != 2 {
		U = v
		af = aE
		ag = u
		goto C
	}
	aF = aE
	goto K
M:
	m.StepsLeft = b
	return g
n:
	cl = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = cl
	goto o
p:
	m.StepsLeft = b - 1
	Fn3986(m, ah, 16808875, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		w = ah
		x = aL
		y = aM
		z = aN
		A = aO
		B = aP
		C = aQ
		D = 4
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5260(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ab, ac, ad, ae, af, r, ag, ah, ai, c, j, w, aj, ak, al int32
	var am, an, ao, ap, e, aq, ar, K, L, as, N, at, O, au, k, av int32
	var aw, s, l, P, Q, ax, R, ay, az, o, aA, t, aB, aC, aD, n int32
	var p, aE, aF, aG, S, x, aH, aI, u, aJ, aK, aL, y, z, aM, A int32
	var aN, aO, aP, aQ, aR, T, aS, aT, U, V, aU, aV, aW, aX, aY, aZ int32
	var a0, W, a1, a2, B, X, C, D, a3, Y, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, Z, bc, bd, be, bf, bg, bh, E, bi, bj, bk, f, g, h int32
	var bl, bm, bn, bo, bp, bq, v, br, bs, bt int32
	var bu, F, bv, aa, d, bw, G, q, H, I, i int64
	J = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	c = l0
	j = l1
	w = l2
	F = 0
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	e = J
g:
	aq = m.G1
	ar = m.G1
	if ar != 0 {
		goto h
	}
	K = base.B2i32(j&1 == 0)
i:
	if aq|K == 0 {
		goto j
	}
	as = m.G1
	N = 0
	if base.B2i32(as == N)|base.B2i32(e == N) != 0 {
		goto k
	}
	aa = F
l:
	O = j
	d = aa
m:
	au = m.G1
	if au != 0 {
		goto n
	}
	k = base.B2i32(c == 0)
o:
	av = m.G1
	aw = m.G1
	if aw != 0 {
		goto p
	}
	if k != 0 {
		n = c
		p = k
		q = d
		goto b
	}
	if c&3 != 0 {
		n = c
		p = k
		q = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&2048 != 0 {
		n = c
		p = s
		q = d
		goto b
	}
	l = s
	P = base.B2i32(s&16415 != 16389)
q:
	if P != 0 {
		goto r
	}
	Q = 1
s:
	if Q != 0 {
		goto t
	}
u:
	az = m.G1
	if az == 0 {
		goto v
	}
	t = c
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	G = d
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
	n = t
	p = l
	q = G
b:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	S = n
	x = p
	H = q
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
	u = S
F:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	y = u
	z = x
	I = H
J:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
L:
	bg = m.G1
	if bg == 0 {
		goto M
	}
	E = y
N:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
P:
	bk = m.G1
	if bk == 0 {
		goto Q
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
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(r)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = ag
	j = ai
	w = ah
	F = bu
	goto e
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = h
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = i
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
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
	K = J
	goto i
j:
	L = j >> 1
	O = L
	d = base.I64_extend_i32_s(L)
	goto m
k:
	m.StepsLeft = b - 1
	bv = Fn5921(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		f = c
		g = j
		i = F
		h = 0
		goto a
	}
	aa = bv
	goto l
n:
	k = O
	goto o
p:
	l = k
	P = k
	goto q
r:
	Q = av
	goto s
t:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto R
	}
S:
	goto u
R:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	ay = m.G1
	if ay == R {
		f = c
		g = l
		i = d
		h = R
		goto a
	}
	goto S
v:
	o = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if o == 0 {
		S = o
		x = l
		H = d
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if aA < 0 {
		y = o
		z = l
		I = d
		goto J
	}
	t = o
	goto w
x:
	m.StepsLeft = b - 1
	bw = Fn5261(m, t, d, w)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		f = t
		g = l
		i = d
		h = 2
		goto a
	}
	G = bw
	goto y
z:
	m.StepsLeft = b
	return G
A:
	m.StepsLeft = b - 1
	Fn4096(m, n)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		f = n
		g = p
		i = q
		h = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aI = *(*int32)(unsafe.Add(a, _consts[14]))
	u = aI
	goto F
G:
	m.StepsLeft = b - 1
	Fn3986(m, u, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		f = u
		g = x
		i = H
		h = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	A = 0
	aN = m.G1
	if aN == 2 {
		goto T
	}
	U = A
	V = A
U:
	aU = m.G1
	if aU == 2 {
		goto V
	}
	W = A
W:
	a1 = m.G1
	if a1 == 0 {
		goto X
	}
	C = U
	D = V
Y:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(W == Y) != 0 {
		goto Z
	}
aa:
	a5 = m.G1
	if a5 == 0 {
		goto ab
	}
c:
	bf = m.G1
	if bf == 1 {
		f = y
		g = z
		i = I
		h = 5
		goto a
	}
	goto L
T:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = aT
	V = aS
	goto U
ac:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = C
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 8
	goto c
V:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	W = a0
	goto W
X:
	a2 = m.G0
	B = a2 - 16
	m.G0 = B
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = X
	C = X
	D = B
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8080(m, C)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto ac
	}
	goto aa
ab:
	m.G0 = D + 16
	goto c
M:
	bh = *(*int32)(unsafe.Add(a, _consts[14]))
	E = bh
	goto N
O:
	m.StepsLeft = b - 1
	Fn3986(m, E, 17968032, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		f = E
		g = z
		i = I
		h = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, ag, ah, v, e int32
	var g, K, L, w, x, ai, aj, ak, al, am, an, ao, i, ap, aq, y int32
	var z, d, ar, N, as, at, c, au, av, A, aw, ax, O, ay, E, F int32
	var az, P, aA, k, aB, B, C, l, aC, aD, aE, n, aF, aG, D, aH int32
	var aI, aJ, G, aK, aL, Q, H, R, S, aM, aN, aO, aP, aQ, aR, T int32
	var aS, aT, I, J, aU, aV, aW, aX, aY, aZ, a0, a1, U, a2, a3, a4 int32
	var a5, a6, a7, a8, V, a9, ba, bb, bc, bd, o, p, q, r, s, t int32
	var u, be, bf, bg, bh, bi, bj, h, bk, bl, bm int32
	j = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	v = l0
	e = l1
	g = l2
	K = j
	L = j
	w = j
	x = j
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	i = j
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	z = K
	d = L
i:
	ar = m.G1
	N = 0
	if base.B2i32(ar == N)|base.B2i32(i == N) != 0 {
		goto j
	}
	c = v
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	A = z
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	F = A
o:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	k = F
b:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	B = k
	C = w
	l = x
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	n = B
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	D = C
w:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
	G = e
y:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+276))
	H = Q
	R = base.B2i32(Q == 0)
A:
	if R != 0 {
		goto B
	}
	S = 1
C:
	if S != 0 {
		goto D
	}
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 28
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = ab
	e = ah
	g = ac
	K = ad
	L = ae
	w = af
	x = ag
	goto e
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = u
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 28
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
	i = ao
	goto g
h:
	aq = m.G0
	y = aq - 288
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+280)) = 0
	z = y + 280
	d = y
	goto i
j:
	m.StepsLeft = b - 1
	as = Fn5284(m, v, e, z)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		o = v
		p = e
		q = g
		r = z
		s = w
		t = x
		u = 0
		goto a
	}
	c = as
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = c
	av = *(*int32)(unsafe.Add(a, uint32(d)+280))
	A = base.B2i32(av == 0)
	goto m
n:
	if A != 0 {
		k = A
		goto b
	}
	ax = base.B2i32(c == 0)
	if c == 0 {
		k = ax
		goto b
	}
	O = c & 3
	if O != 0 {
		k = O
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = ay & 8
	if E != 0 {
		k = E
		goto b
	}
	F = E
	goto o
p:
	m.StepsLeft = b - 1
	Fn8424(m, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aA = m.G1
	if aA == P {
		o = c
		p = e
		q = g
		r = F
		s = w
		t = x
		u = P
		goto a
	}
	goto q
r:
	B = d + 16
	C = d + 272
	l = d + 276
	goto s
t:
	m.StepsLeft = b - 1
	aD = Fn7572(m, c, B, 256, C, l)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		o = c
		p = e
		q = g
		r = B
		s = C
		t = l
		u = 2
		goto a
	}
	n = aD
	goto u
v:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+272))
	D = aG
	goto w
x:
	m.StepsLeft = b - 1
	aI = Fn5019(m, n, D, e, g)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		o = c
		p = e
		q = g
		r = n
		s = D
		t = l
		u = 3
		goto a
	}
	G = aI
	goto y
z:
	H = g
	R = n
	goto A
B:
	S = aK
	goto C
D:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	goto E
G:
	aN = m.G1
	if aN == 2 {
		goto I
	}
	I = c
	J = H
J:
	aU = m.G1
	aV = m.G1
	if aV == 2 {
		goto K
	}
	U = 0
L:
	if base.B2i32(aU == 0)|base.B2i32(U == 0) != 0 {
		goto M
	}
c:
	bc = m.G1
	if bc == 1 {
		o = c
		p = G
		q = H
		r = n
		s = D
		t = l
		u = 4
		goto a
	}
	goto H
I:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	I = aS
	J = aT
	goto J
N:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(V))) = I
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = J
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	goto c
K:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	U = a1
	goto L
M:
	m.StepsLeft = b - 1
	Fn7571(m, I, J)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto N
	}
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 284
	m.G0 = d + 288
	m.StepsLeft = b
	return G
}
func Fn5407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ai, aj, ak, al, am, d, an, ao, ap, aq, ar, as, at, au, av int32
	var h, o, p, i, A, q, G, H, I, aw, ax, ay, az, aA, aB, aC int32
	var B, aD, r, J, aE, aF, K, C, s, D, aG, L, aH, aI, c, aJ int32
	var N, O, P, Q, R, E, S, T, U, t, V, W, u, aK, X, Y int32
	var v, w, f, aL, aM, aN, g, aO, F, x, j, aP, Z, aQ, aR, y int32
	var z, aS, k, l, aT, aa, ab, ac, ad, ae, af, ag, ah, aU, aV, aW int32
	var aX, aY, aZ, e, a0, a1, a2 int32
	n = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	h = l0
	o = l1
	p = l2
	i = l3
	A = l4
	q = l5
	G = n
	H = n
	I = n
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	B = n
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	C = G
	s = H
	D = I
i:
	aG = m.G1
	L = 0
	if base.B2i32(aG == L)|base.B2i32(B == L) != 0 {
		goto j
	}
	c = C
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	R = o
	E = p
	S = i
	T = s
m:
	U = R
	t = S
	V = q
	W = T
	u = D
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = m.G1
	if aK == 0 {
		goto o
	}
	v = U
	w = V
	f = W
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	x = v
	j = f
r:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(B == 1) != 0 {
		goto s
	}
t:
	aR = m.G1
	if aR == 0 {
		k = x
		l = j
		goto a
	}
	y = x
	z = j
b:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	k = y
	l = z
a:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 36
	am = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	at = *(*int32)(unsafe.Add(a, uint32(d)+28))
	au = *(*int32)(unsafe.Add(a, uint32(d)+32))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = an
	o = av
	p = ao
	i = ap
	A = aq
	q = ar
	G = at
	H = as
	I = au
	goto e
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ah
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ag
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 36
	m.StepsLeft = b
	return 0
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	B = aC
	goto g
h:
	r = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	aE = base.B2i32(J&16 == r)
	if J&16 == r {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	K = aF
x:
	C = aE
	s = K + 52
	D = r
	goto i
w:
	K = r
	goto x
j:
	m.StepsLeft = b - 1
	aH = Fn5411(m, s, 40)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		aa = o
		ab = p
		ac = i
		ad = q
		ae = C
		af = s
		ag = D
		ah = 0
		goto c
	}
	c = aH
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(c+36))) = uint16(N)
	O = c + 32
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	*(*int32)(unsafe.Add(a, uint32(c+28))) = o
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	P = c + 24
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	*(*int32)(unsafe.Add(a, uint32(c+16))) = A
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[68]))))
	R = Q
	E = P
	S = Q + 17973232
	T = O
	goto m
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = X - 67
	v = base.B2i32(19 < uint32(Y))
	w = X
	f = Y
	goto p
q:
	if v != 0 {
		y = v
		z = f
		goto b
	}
	aM = base.B2i32(int32(1)<<(uint(f)%32)&589857 == 0)
	if int32(1)<<(uint(f)%32)&589857 == 0 {
		y = aM
		z = f
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	g = *(*int32)(unsafe.Add(a, uint32(u+aN)))
	aO = base.B2i32(g == 0)
	if g == 0 {
		k = aO
		l = g
		goto a
	}
	F = g & 3
	if F != 0 {
		k = F
		l = g
		goto a
	}
	x = F
	j = g
	goto r
s:
	m.StepsLeft = b - 1
	Fn4460(m, h, j)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aQ = m.G1
	if aQ == Z {
		aa = x
		ab = E
		ac = t
		ad = w
		ae = c
		af = j
		ag = u
		ah = Z
		goto c
	}
	goto t
u:
	if w != 0 {
		k = y
		l = z
		goto a
	}
	m.StepsLeft = b
	return c
v:
	U = k
	t = t + 1
	V = w
	W = l
	u = u + 4
	goto n
}
func Fn5615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
				U = Fn5615(m, g, l1, l2, l3, d)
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
				ak = Fn5615(m, k, l1, l2, l3, f)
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
func Fn5732(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aQ, aR, aS, aT, aU, p, aV, aW, aX, aY, aZ, h, q, S, T int32
	var U, a0, a1, a2, a3, a4, a5, a6, g, a7, a8, B, V, a9, v, e int32
	var C, ba, bb, D, E, W, X, Y, bc, Z, aa, i, w, bd, ab, F int32
	var be, ac, ad, bf, bg, bh, bi, bj, ae, bk, bl, x, af, bm, bn, bo int32
	var bp, bq, br, bs, ag, bt, bu, G, bv, ah, bw, bx, ai, by, bz, bA int32
	var bB, bC, bD, bE, aj, bF, bG, bH, ak, bI, r, bJ, bK, al, bL, H int32
	var bM, c, d, I, bN, bO, am, an, ao, ap, bP, J, bQ, y, bR, aq int32
	var bS, bT, f, bU, s, bV, bW, ar, as, bX, at, bY, bZ, b0, b1, b2 int32
	var au, b3, b4, z, av, b5, b6, b7, b8, b9, ca, cb, aw, cc, cd, K int32
	var ce, ax, cf, cg, ay, ch, ci, cj, ck, cl, cm, cn, az, co, cp, cq int32
	var aA, cr, aB, A, cs, ct, cu, cv, cw, cx, cy, cz, L, cA, cB, cC int32
	var cD, cE, cF, cG, cH, aC, cI, cJ, cK, cL, cM, cN, cO, aD, cP, cQ int32
	var cR, cS, cT, cU, cV, aE, aF, cW, aG, aH, aI, N, aJ, cX, aK, aL int32
	var O, P, cY, cZ, c0, c1, c2, c3, c4, c5, Q, c6, c7, c8, c9, da int32
	var db, dc, aM, dd, aN, de, R, df, aO, dg, dh, di, dj, dk, dl, dm int32
	var aP, dn, do, dp, dq, dr, ds, dt, j, k, l, n, o, du, dv, dw int32
	var dx, dy, dz, t, dA, dB, dC int32
	u = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	h = l0
	q = l1
	S = u
	T = u
	U = u
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	g = u
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	v = S
	e = T
	C = U
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	i = q
	w = v
m:
	bd = m.G1
	if i != 0 {
		goto n
	}
	ab = 1
o:
	F = 0
	be = m.G1
	if base.B2i32(be == F)|base.B2i32(g == F) != 0 {
		goto p
	}
	ac = F
q:
	if ac != 0 {
		goto r
	}
	r = h
s:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	H = w
u:
	bM = m.G1
	if bM == 0 {
		aH = r
		aI = i
		N = H
		aJ = e
		goto v
	}
	c = r
	d = i
	I = H
b:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	y = I
x:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	f = y
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	s = e
B:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto C
	}
	if s != 0 {
		aE = c
		goto D
	}
	ar = base.B2i32(d == 0)
E:
	if ar != 0 {
		goto F
	}
	as = 1
G:
	if as != 0 {
		goto H
	}
	A = c
I:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	cV = m.G1
	if cV == 0 {
		goto L
	}
	aE = A
D:
	if f != 0 {
		goto M
	}
	aF = 0
N:
	cW = m.G1
	if cW != 0 {
		goto O
	}
	aG = aF
P:
	aH = aE
	aI = d
	N = aG
	aJ = s
v:
	cX = m.G1
	if cX == 0 {
		goto Q
	}
	aK = aH
	aL = aI
	O = N
	P = aJ
R:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	dt = m.G1
	if dt == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = aV
	q = aZ
	S = aW
	T = aX
	U = aY
	goto g
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = o
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = C
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 20
	m.StepsLeft = b
	return 0
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g = a6
	goto i
j:
	a8 = m.G0
	B = a8 - 16
	m.G0 = B
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	a9 = *(*int32)(unsafe.Add(a, _consts[10]))
	v = a9
	e = V
	C = B
	goto k
l:
	if v != 0 {
		c = h
		d = q
		I = v
		goto b
	}
	bb = m.G0
	D = 16
	E = bb - D
	m.G0 = E
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(X+D)))
	Z = *(*int32)(unsafe.Add(a, uint32(bc+32)))
	m.G0 = E + D
	aa = base.B2i32(Z == Y)
	if Z == Y {
		c = h
		d = q
		I = aa
		goto b
	}
	i = base.B2i32(q == 0)
	w = aa
	goto m
n:
	ab = bd
	goto o
p:
	ac = ab
	goto q
r:
	ad = 0
	bf = m.G1
	if bf == 2 {
		goto V
	}
	x = h
	af = ad
W:
	bm = m.G1
	if bm == 2 {
		goto X
	}
	ag = ad
Y:
	bt = m.G1
	if bt == 0 {
		goto Z
	}
	G = af
aa:
	bv = m.G1
	ah = 0
	if base.B2i32(bv == ah)|base.B2i32(ag == ah) != 0 {
		goto ab
	}
	ai = x
ac:
	by = m.G1
	if by == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bI = m.G1
	if bI == 1 {
		j = h
		k = i
		l = w
		n = e
		o = 0
		goto a
	}
	r = ak
	goto s
V:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 8
	bj = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	bl = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	x = bk
	af = bl
	goto W
ae:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = x
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = G
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	ak = 0
	goto c
X:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ag = bs
	goto Y
Z:
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	G = bu
	goto aa
ab:
	m.StepsLeft = b - 1
	bw = Fn7550(m, G, x)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ae
	}
	ai = bw
	goto ac
ad:
	ak = ai
	goto c
t:
	m.StepsLeft = b - 1
	bK = Fn6683(m, r, 0)
	a = m.M
	b = m.StepsLeft
	al = 1
	bL = m.G1
	if bL == al {
		j = r
		k = i
		l = w
		n = e
		o = al
		goto a
	}
	H = bK
	goto u
w:
	bO = m.G0
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	if am != 0 {
		J = am
		goto d
	}
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(bO-16)+12)) = an
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if ap == ao {
		J = ao
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	J = bP
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(J+312)))
	y = base.B2i32(bQ&-3 != 0)
	goto x
y:
	aq = 1
	m.StepsLeft = b - 1
	bS = Fn5733(m, e, c, aq, y)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == aq {
		j = c
		k = d
		l = y
		n = e
		o = 2
		goto a
	}
	f = bS
	goto z
A:
	if 2 <= f {
		aK = c
		aL = d
		O = f
		P = e
		goto R
	}
	s = base.B2i32(0 <= f)
	goto B
C:
	ar = d
	goto E
F:
	as = bV
	goto G
H:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 3) != 0 {
		goto af
	}
	aB = c
ag:
	A = aB
	goto I
af:
	at = 0
	bY = m.G1
	if bY == 2 {
		goto ah
	}
	z = c
	av = at
ai:
	b5 = m.G1
	if b5 == 2 {
		goto aj
	}
	aw = at
ak:
	cc = m.G1
	if cc == 0 {
		goto al
	}
	K = av
am:
	ce = m.G1
	ax = 0
	if base.B2i32(ce == ax)|base.B2i32(aw == ax) != 0 {
		goto an
	}
	ay = z
ao:
	ch = m.G1
	if ch == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cr = m.G1
	if cr == 1 {
		j = c
		k = d
		l = f
		n = s
		o = 3
		goto a
	}
	aB = aA
	goto ag
ah:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	b4 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	z = b3
	av = b4
	goto ai
aq:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(az))) = z
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = K
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	aA = 0
	goto e
aj:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aw = cb
	goto ak
al:
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	K = cd
	goto am
an:
	m.StepsLeft = b - 1
	cf = Fn7550(m, K, z)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aq
	}
	ay = cf
	goto ao
ap:
	aA = ay
	goto e
J:
	ct = m.G1
	if ct == 2 {
		goto ar
	}
	L = A
as:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto at
	}
	aC = 0
au:
	if base.B2i32(cA == 0)|base.B2i32(aC == 0) != 0 {
		goto av
	}
aw:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
ay:
	cU = m.G1
	if cU == 1 {
		j = A
		k = d
		l = f
		n = s
		o = 4
		goto a
	}
	goto K
ar:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	L = cz
	goto as
az:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aD
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = L
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aD
	goto ay
at:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aC = cH
	goto au
av:
	m.StepsLeft = b - 1
	Fn4094(m, L, 16879221)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aF = 6
	goto N
O:
	aG = f
	goto P
Q:
	m.G0 = C + 16
	m.StepsLeft = b
	return N
S:
	cZ = m.G1
	if cZ == 2 {
		goto aA
	}
	Q = P
aB:
	c6 = m.G1
	if c6 == 2 {
		goto aC
	}
	aM = 0
aD:
	dd = m.G1
	if dd == 0 {
		goto aE
	}
	R = Q
aF:
	df = m.G1
	aO = 0
	if base.B2i32(df == aO)|base.B2i32(aM == aO) != 0 {
		goto aG
	}
aH:
	dh = m.G1
	if dh == 0 {
		goto aI
	}
aJ:
	ds = m.G1
	if ds == 1 {
		j = aK
		k = aL
		l = O
		n = P
		o = 5
		goto a
	}
	goto T
aA:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	Q = c5
	goto aB
aK:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + aP
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = R
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + aP
	goto aJ
aC:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aM = dc
	goto aD
aE:
	aN = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(aN+16))) = O
	de = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	R = de
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn9654(m, R)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aH, aI, aJ, aK, aL, j, aM, aN, aO, aP, aQ, aR, e, k, c int32
	var af, ag, K, aS, aT, aU, aV, aW, aX, aY, l, aZ, C, n, a0, L int32
	var ah, a1, ai, N, aj, a2, a3, q, O, a4, ak, P, a5, a6, a7, a8 int32
	var a9, al, ba, bb, o, am, bc, bd, be, bf, bg, bh, bi, Q, bj, an int32
	var D, ao, bk, E, bl, ap, bm, bn, R, bo, r, aq, bp, bq, S, br int32
	var bs, ar, bt, as, bu, at, au, av, bv, bw, bx, by, bz, bA, aw, bB int32
	var bC, bD, T, bE, F, bF, ax, U, V, bG, ay, G, W, X, bH, bI int32
	var az, aA, aB, s, f, g, h, d, bJ, bK, H, bL, bM, bN, aC, bO int32
	var aD, i, bP, bQ, bR, t, bS, aE, bT, bU, bV, aF, Y, I, Z, bW int32
	var J, aa, ab, ac, ad, ae, bX, aG, bY, bZ, u, v, w, x, y, z int32
	var A, b0, b1, b2, b3, b4, b5, p, b6, b7, b8 int32
	B = 0
	aH = m.G1
	if aH == 2 {
		goto h
	}
	e = l0
	k = l1
	c = l2
	af = B
	ag = B
	K = B
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	l = B
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	C = af
	n = ag
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	q = C
	O = K
o:
	a4 = m.G1
	ak = 0
	if base.B2i32(a4 == ak)|base.B2i32(l == ak) != 0 {
		goto p
	}
	F = O
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	U = q
	V = F
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	G = e
	W = U
	X = V
c:
	bH = m.G1
	if bH != 0 {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	az = base.B2i32(G == 1)
	aA = 0
	aB = bI
v:
	s = G
	f = az
	g = aA
	h = X
	d = aB
d:
	bJ = m.G1
	if bJ|f == 0 {
		J = s
		aa = d
		ab = c
		ac = f
		ad = g
		ae = h
		goto e
	}
	bK = m.G1
	if bK == 0 {
		goto w
	}
	H = s
x:
	bL = m.G1
	if bL|H != 0 {
		goto y
	}
	i = d >> 1
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	t = g
B:
	bS = m.G1
	aE = 0
	if base.B2i32(bS == aE)&base.B2i32(aE <= i) != 0 {
		Y = i
		I = c
		Z = t
		goto f
	}
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	aF = c
D:
	Y = i
	I = aF
	Z = t
f:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	J = Y
	aa = d
	ab = I
	ac = f
	ad = Z
	ae = h
e:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
G:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = aM
	k = aR
	c = aN
	af = aO
	ag = aP
	K = aQ
	goto i
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = A
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = z
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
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
	l = aY
	goto k
l:
	C = base.B2i32(e <= 0)
	n = 1
	goto m
n:
	if C != 0 {
		U = C
		V = K
		goto s
	}
	L = 2
	ah = *(*int32)(unsafe.Add(a, uint32(e<<(uint(L)%32)+k-4)))
	a1 = m.G0
	ai = 16
	N = a1 - ai
	m.G0 = N
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	a2 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	a3 = Fn8580(m, a2)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ai
	if a3 == 0 {
		G = e
		W = ah
		X = L
		goto c
	}
	q = ah
	O = L
	goto o
p:
	P = 0
	a5 = m.G1
	if a5 == 2 {
		goto I
	}
	o = q
	am = P
J:
	bc = m.G1
	if bc == 2 {
		goto K
	}
	Q = P
L:
	bj = m.G1
	if bj == 0 {
		goto M
	}
	D = am
	ao = P
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	E = D
P:
	bl = m.G1
	ap = 0
	if base.B2i32(bl == ap)|base.B2i32(Q == ap) != 0 {
		goto Q
	}
	R = o
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	r = R
	aq = E
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
	S = aq
V:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(Q == 1) != 0 {
		goto W
	}
	as = r
X:
	bu = m.G1
	if bu == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bE = m.G1
	if bE == 1 {
		u = e
		v = k
		w = c
		x = q
		y = n
		z = O
		A = 0
		goto a
	}
	F = T
	goto q
I:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	bb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	o = ba
	am = bb
	goto J
g:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = av
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	T = 0
	goto b
K:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	Q = bi
	goto L
M:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	D = an
	ao = an & 32768
	goto N
O:
	if ao != 0 {
		r = o
		aq = D
		goto T
	}
	E = int32(uint32(D)>>16) & 15
	goto P
Q:
	m.StepsLeft = b - 1
	bm = Fn4738(m, o, E)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		at = o
		au = E
		av = 0
		goto g
	}
	R = bm
	goto R
S:
	T = R
	goto b
U:
	bq = *(*int32)(unsafe.Add(a, uint32(r+28)))
	S = bq
	goto V
W:
	m.StepsLeft = b - 1
	bs = Fn4738(m, r, S)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bt = m.G1
	if bt == ar {
		at = r
		au = S
		av = ar
		goto g
	}
	as = bs
	goto X
Y:
	T = as
	goto b
r:
	ax = e - 1
	if ax != 0 {
		G = ax
		W = q
		X = F
		goto c
	}
	s = 0
	f = 1
	g = n
	h = F
	d = 2
	goto d
t:
	if e < 0 {
		J = e
		aa = k
		ab = c
		ac = U
		ad = n
		ae = V
		goto e
	}
	ay = 2
	s = 0
	f = 1
	g = n
	h = ay
	d = ay
	goto d
u:
	az = W
	aA = n
	aB = k
	goto v
w:
	if g != 0 {
		Y = s
		I = c
		Z = g
		goto f
	}
	H = base.B2i32(d&1 == 0)
	goto x
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 1) != 0 {
		goto Z
	}
	aD = H
aa:
	i = aD
	goto z
Z:
	m.StepsLeft = b - 1
	bN = Fn5894(m, d)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bO = m.G1
	if bO == aC {
		u = H
		v = d
		w = c
		x = f
		y = g
		z = h
		A = aC
		goto a
	}
	aD = bN
	goto aa
A:
	m.StepsLeft = b - 1
	bQ = Fn5870(m, h)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		u = i
		v = d
		w = c
		x = f
		y = g
		z = h
		A = 2
		goto a
	}
	t = bQ
	goto B
C:
	m.StepsLeft = b - 1
	bU = Fn6019(m, c, i, t)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		u = i
		v = d
		w = c
		x = f
		y = t
		z = h
		A = 3
		goto a
	}
	aF = bU
	goto D
E:
	m.StepsLeft = b
	return I
F:
	aG = 1
	m.StepsLeft = b - 1
	Fn8594(m, J, 0, aG)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == aG {
		u = J
		v = aa
		w = ab
		x = ac
		y = ad
		z = ae
		A = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, av, aw, ax, ay, az, d, aA, aB, aC, aD, aE, aF, aG, aH, c int32
	var e, y, Y, Z, I, J, K, aI, aJ, aK, aL, aM, aN, aO, k, aP int32
	var aQ, aa, z, g, aR, ab, aS, ac, L, aT, aU, aV, aW, aX, ad, N int32
	var ae, aY, aZ, A, B, l, n, a0, a1, O, a2, a3, a4, a5, a6, af int32
	var a7, a8, o, ag, a9, ba, bb, bc, bd, be, bf, P, bg, ah, C, ai int32
	var bh, D, bi, aj, bj, bk, Q, bl, p, ak, bm, bn, R, bo, bp, al int32
	var bq, am, br, an, ao, ap, bs, bt, bu, bv, bw, bx, aq, by, bz, bA int32
	var S, ar, bB, E, bC, as, h, i, bD, bE, F, q, bF, G, bG, at int32
	var bH, bI, T, bJ, bK, au, bL, bM, bN, U, V, H, W, bO, X, bP int32
	var bQ, r, s, t, u, v, w, x, bR, bS, bT, bU, bV, bW, f, bX int32
	var bY, bZ int32
	_, _ = bH, bL
	j = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	e = l1
	y = l2
	Y = j
	Z = j
	I = j
	J = j
	K = j
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	k = j
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	z = Y
	g = Z
k:
	aR = m.G1
	if z != 0 {
		goto l
	}
	ab = 1
m:
	if ab != 0 {
		goto n
	}
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	A = z
	B = I
	l = J
	n = K
q:
	a0 = m.G1
	if n&base.B2i32(a0 == 0) != 0 {
		h = A
		i = B
		goto c
	}
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	E = B
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	h = A
	i = E
c:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	F = c
	q = e
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	G = F
x:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	T = G
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
C:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	bN = m.G1
	if bN == 0 {
		goto F
	}
	U = T
	V = q
	H = h
	W = i
d:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
H:
	bQ = m.G1
	if bQ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 32
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aA
	e = aH
	y = aB
	Y = aC
	Z = aD
	I = aE
	J = aF
	K = aG
	goto g
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = x
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 32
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
	k = aO
	goto i
j:
	aQ = m.G0
	aa = aQ - 16
	m.G0 = aa
	z = base.B2i32(0 < c)
	g = aa
	goto k
l:
	ab = aR
	goto m
n:
	aS = m.G1
	ac = 0
	if base.B2i32(aS == ac)|base.B2i32(k == ac) != 0 {
		goto J
	}
K:
	aU = m.G1
	if aU == 0 {
		goto L
	}
	goto o
J:
	L = 1
	m.StepsLeft = b - 1
	Fn8594(m, c, L, L)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == L {
		r = c
		s = e
		t = z
		u = I
		v = J
		w = K
		x = 0
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aW = *(*int32)(unsafe.Add(a, uint32(c<<2+e-4)))
	aX = m.G0
	ad = 16
	N = aX - ad
	m.G0 = N
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	aY = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	aZ = Fn8580(m, aY)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ad
	A = c
	B = 2
	l = aW
	n = base.B2i32(aZ == 0)
	goto q
r:
	O = 0
	a2 = m.G1
	if a2 == 2 {
		goto M
	}
	o = l
	ag = O
N:
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	P = O
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	C = ag
	ai = O
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
	D = C
T:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(P == aj) != 0 {
		goto U
	}
	Q = o
V:
	bl = m.G1
	if bl == 0 {
		goto W
	}
	p = Q
	ak = D
X:
	bm = m.G1
	if bm == 0 {
		goto Y
	}
	R = ak
Z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(P == 1) != 0 {
		goto aa
	}
	am = p
ab:
	br = m.G1
	if br == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = 1
	bB = m.G1
	if bB == ar {
		r = c
		s = e
		t = A
		u = B
		v = l
		w = n
		x = ar
		goto a
	}
	E = S
	goto s
M:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	o = a7
	ag = a8
	goto N
e:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ap
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
	S = 0
	goto b
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	P = bf
	goto P
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	C = ah
	ai = ah & 32768
	goto R
S:
	if ai != 0 {
		p = o
		ak = C
		goto X
	}
	D = int32(uint32(C)>>16) & 15
	goto T
U:
	m.StepsLeft = b - 1
	bj = Fn4738(m, o, D)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		an = o
		ao = D
		ap = 0
		goto e
	}
	Q = bj
	goto V
W:
	S = Q
	goto b
Y:
	bn = *(*int32)(unsafe.Add(a, uint32(p+28)))
	R = bn
	goto Z
aa:
	m.StepsLeft = b - 1
	bp = Fn4738(m, p, R)
	a = m.M
	b = m.StepsLeft
	al = 1
	bq = m.G1
	if bq == al {
		an = p
		ao = R
		ap = al
		goto e
	}
	am = bp
	goto ab
ac:
	S = am
	goto b
t:
	as = c - 1
	if as != 0 {
		h = as
		i = E
		goto c
	}
	U = c
	V = e
	H = 0
	W = E
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	if h != 1 {
		U = c
		V = e
		H = h
		W = i
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	F = base.B2i32(c == 1)
	q = bE
	goto v
w:
	if F != 0 {
		T = F
		goto A
	}
	G = g + 12
	goto x
y:
	at = 1
	m.StepsLeft = b - 1
	bH = Fn6053(m, at, G)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == at {
		r = G
		s = q
		t = h
		u = i
		v = l
		w = n
		x = 2
		goto a
	}
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	goto C
D:
	au = 1
	m.StepsLeft = b - 1
	bL = Fn8618(m, y, 3297, au, g)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == au {
		r = T
		s = q
		t = h
		u = i
		v = l
		w = n
		x = 3
		goto a
	}
	goto E
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return y
G:
	X = 1
	m.StepsLeft = b - 1
	Fn8594(m, H, X, X)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == X {
		r = U
		s = V
		t = H
		u = W
		v = l
		w = n
		x = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6209(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ab, ac, ad, ae, af, q, ag, ah, ai, aj, c, y, D, E, ak int32
	var al, am, an, ao, ap, aq, e, ar, as, F, z, at, au, f, h, g int32
	var G, H, av, I, aw, ax, ay, J, r, az, K, aA, aB, L, s, d int32
	var aC, N, aD, A, O, t, u, aE, aF, aG, P, aH, Q, R, aI, v int32
	var B, S, T, C, i, j, aJ, aK, U, aL, V, w, W, X, aM, aN int32
	var aO, Y, Z, aa, aP, aQ, aR, k, l, n, o, aS, aT, aU, aV, aW int32
	var aX, x, aY, aZ, a0 int32
	p = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	c = l0
	y = p
	D = p
	E = p
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	e = p
f:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto g
	}
	F = c + 128
	z = *(*int32)(unsafe.Add(a, uint32(F)))
	at = *(*int32)(unsafe.Add(a, uint32(z+12)))
	au = *(*int32)(unsafe.Add(a, uint32(z+8)))
	f = F
	h = z
	g = at
	G = base.B2i32(au == 0)
h:
	if G != 0 {
		goto i
	}
	H = 1
j:
	if H != 0 {
		goto k
	}
	r = h
l:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	s = f
	d = r
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	t = s
	u = g
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	Q = t
	R = u
v:
	aI = m.G1
	if aI == 0 {
		goto w
	}
	S = Q
	T = R
x:
	C = S
	i = d
	j = T
b:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto y
	}
	U = c + 88
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	V = int32(uint32(aL) >> 1)
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	w = V
	W = base.B2i32(i&256 == 0)
z:
	if W != 0 {
		goto A
	}
	X = 1
B:
	if X != 0 {
		goto C
	}
D:
	aO = m.G1
	if aO == 0 {
		goto E
	}
	Y = w
	Z = i
	aa = j
F:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	aR = m.G1
	if aR == 0 {
		goto I
	}
	m.StepsLeft = b
	return
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = ag
	y = ah
	D = ai
	E = aj
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = o
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	m.StepsLeft = b
	return
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
	goto f
g:
	f = y
	h = D
	g = E
	G = y
	goto h
i:
	H = ar
	goto j
k:
	av = m.G1
	I = 0
	if base.B2i32(av == I)|base.B2i32(e == I) != 0 {
		goto J
	}
K:
	ax = m.G1
	if ax != 0 {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	J = ay
M:
	r = J
	goto l
J:
	m.StepsLeft = b - 1
	Fn6325(m, c, h)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		k = f
		l = h
		n = g
		o = 0
		goto a
	}
	goto K
L:
	J = h
	goto M
m:
	m.StepsLeft = b - 1
	Fn6326(m, c, r)
	a = m.M
	b = m.StepsLeft
	K = 1
	aA = m.G1
	if aA == K {
		k = f
		l = r
		n = g
		o = K
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+240))))
	s = L & 16384
	d = L
	goto p
q:
	if s != 0 {
		Q = s
		R = g
		goto v
	}
	N = c + 92
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	A = int32(uint32(aD) >> 1)
	*(*int32)(unsafe.Add(a, uint32(N))) = A
	O = base.B2i32(d&256 == 0)
	if d&256 == 0 {
		C = A
		i = d
		j = O
		goto b
	}
	t = A
	u = O
	goto r
s:
	m.StepsLeft = b - 1
	Fn6198(m, c, t, 16962900, 697)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		k = t
		l = d
		n = u
		o = 2
		goto a
	}
	goto t
u:
	P = c + 240
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	C = P
	i = aH
	j = u
	goto b
w:
	v = c + 96
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if B != 0 {
		Y = v
		Z = d
		aa = B
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 2
	S = v
	T = B
	goto x
y:
	w = C
	W = j
	goto z
A:
	X = aJ
	goto B
C:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	goto D
N:
	m.StepsLeft = b - 1
	Fn6198(m, c, w, 16962918, 15478)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		k = w
		l = i
		n = j
		o = 3
		goto a
	}
	goto O
E:
	m.StepsLeft = b
	return
G:
	m.StepsLeft = b - 1
	Fn4006(m, 16846485, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		k = Y
		l = Z
		n = aa
		o = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, G, H, I, J, K, c, L, N, O, P, Q, R, S, T, d int32
	var h, k, l, s, t, u, v, U, V, W, X, Y, Z, aa, w, ab int32
	var ac, x, ad, ae, af, ag, ah, ai, n, p, i, o, q, aj, y, ak int32
	var al, b, am, z, A, B, C, an, r, ao, D, E, ap, aq, ar, as int32
	var at, au, av, e, aw, ax, ay int32
	var F, az, aA, j int64
	g = 0
	G = m.G1
	if G == 2 {
		goto a
	}
	d = l0
	h = l1
	k = l2
	l = l3
	s = g
	t = g
	u = g
	v = g
b:
	U = m.G1
	if U == 2 {
		goto c
	}
	w = g
d:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto e
	}
	x = base.B2i32(0 < k)
f:
	if ab|x|l != 0 {
		goto g
	}
	E = h
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 32
	K = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = L
	h = N
	k = O
	l = P
	s = T
	t = Q
	u = R
	v = S
	goto b
j:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 32
	m.StepsLeft = f
	return 0
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = aa
	goto d
e:
	x = g
	goto f
g:
	ad = m.G1
	if ad == 0 {
		goto k
	}
	n = h
	p = s
	i = t
	o = u
	q = v
l:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(w == y) != 0 {
		goto m
	}
	b = n
n:
	am = m.G1
	if am == 0 {
		goto o
	}
p:
	r = b
q:
	ao = m.G1
	if ao == 0 {
		goto r
	}
s:
	E = r
	goto h
k:
	if h != 0 {
		r = h
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+48)))
	af = *(*int32)(unsafe.Add(a, uint32(d+40)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+36)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+144)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+204)))
	n = ai
	p = af
	i = ah
	o = ag
	q = ae
	goto l
m:
	m.StepsLeft = f - 1
	ak = Fn5861(m, n, 71, 68)
	a = m.M
	f = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto j
	}
	b = ak
	goto n
o:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = F
	*(*int64)(unsafe.Add(a, uint32(b+12))) = F
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18176
	z = b + 12
	az = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(z))) = az
	A = b + 4
	aA = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(A))) = aA
	B = d + 208
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = an&32767 | i<<15
	*(*int32)(unsafe.Add(a, uint32(b+20))) = C
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = j
	*(*int64)(unsafe.Add(a, uint32(b+32))) = j
	*(*int64)(unsafe.Add(a, uint32(b+40))) = j
	*(*int64)(unsafe.Add(a, uint32(b+48))) = j
	*(*int64)(unsafe.Add(a, uint32(b+56))) = j
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = p - o
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q - o
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	goto p
r:
	if l != 0 {
		goto t
	}
	D = k
u:
	*(*int32)(unsafe.Add(a, uint32(r+32))) = D
	goto s
t:
	D = 1
	goto u
i:
	m.StepsLeft = f
	return E
}
func Fn6414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aD, aE, aF, aG, aH, d, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var c, C, D, o, E, U, V, W, X, aR, aS, aT, aU, aV, aW, aX int32
	var p, aY, aZ, Y, q, Z, aa, ab, a0, a1, F, a2, ac, G, H, j int32
	var k, a3, a4, a5, r, a6, ad, I, a7, ae, a8, a9, ba, s, bb, bc int32
	var bd, be, bf, bg, af, bh, bi, t, J, bj, bk, bl, bm, bn, bo, bp int32
	var bq, ag, br, bs, ah, bt, bu, bv, bw, bx, by, bz, ai, bA, bB, bC int32
	var aj, ak, bD, l, bE, bF, bG, al, am, bH, an, ao, ap, K, aq, bI int32
	var u, bJ, L, bK, bL, bM, bN, bO, f, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, n, i, v, w, x, y, N, ar, bX, bY, bZ, b0, b1, b2, b3 int32
	var O, b4, b5, z, as, b6, b7, b8, at, b9, A, au, av, ca, aw, ax int32
	var cb, cc, P, cd, B, ce, cf, ay, cg, az, ch, aA, aB, ci, cj, ck int32
	var cl, cm, cn, g, co, cp, cq, Q, cr, aC, cs, R, S, T, ct, cu int32
	var cv, cw, cx, cy, e, cz, cA, cB int32
	h = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	c = l0
	C = l1
	D = l2
	o = l3
	E = l4
	U = h
	V = h
	W = h
	X = h
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	p = h
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	ac = h
	G = U
	H = V
	j = W
	k = X
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	r = H
m:
	a6 = m.G1
	if r != 0 {
		goto n
	}
	ad = 1
o:
	I = 0
	a7 = m.G1
	if base.B2i32(a7 == I)|base.B2i32(p == I) != 0 {
		goto p
	}
	ae = I
q:
	if ae != 0 {
		goto r
	}
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	s = r
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
	l = c
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	an = l
	ao = s
y:
	ap = an
	K = ao
z:
	if o != 2 {
		goto A
	}
	aq = 0
B:
	bI = m.G1
	if bI != 0 {
		goto C
	}
	u = aq
D:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(p == 2) != 0 {
		goto E
	}
	aC = u
F:
	cs = m.G1
	if cs == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 36
	aH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c = aI
	C = aJ
	D = aK
	o = aL
	E = aM
	U = aQ
	V = aN
	W = aO
	X = aP
	goto g
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = T
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 36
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
	p = aX
	goto i
j:
	aZ = m.G0
	Y = 16
	q = aZ - Y
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Z
	aa = c + 20
	ab = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+Y))))
	if a0&1 == ab {
		goto H
	}
	F = aa
I:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	ac = base.B2i32(a2&8 == 0)
	G = Z
	H = ab
	j = q
	k = F
	goto k
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	F = a1
	goto I
l:
	if ac != 0 {
		ap = c
		K = H
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+2)))
	r = a5 & 64
	goto m
n:
	ad = a6
	goto o
p:
	ae = ad
	goto q
r:
	m.StepsLeft = b - 1
	Fn6400(m, c, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		R = c
		S = r
		T = 0
		goto a
	}
	goto s
t:
	ba = *(*int32)(unsafe.Add(a, _consts[71]))
	s = ba
	goto u
v:
	bc = m.G1
	if bc == 2 {
		goto J
	}
	t = c
	J = s
K:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto L
	}
	ag = 0
M:
	if base.B2i32(bj == 0)|base.B2i32(ag == 0) != 0 {
		goto N
	}
	ah = t
O:
	bt = m.G1
	if bt == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = 1
	bD = m.G1
	if bD == ak {
		R = c
		S = s
		T = ak
		goto a
	}
	l = aj
	goto w
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+4))
	t = bh
	J = bi
	goto K
Q:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = t
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = J
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	aj = 0
	goto c
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ag = bq
	goto M
N:
	m.StepsLeft = b - 1
	br = Fn8478(m, t, J, 2)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto Q
	}
	ah = br
	goto O
P:
	aj = ah
	goto c
x:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bF&32 != 0 {
		goto R
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l+20)))
	al = bG
S:
	am = al + 4
	bH = *(*int32)(unsafe.Add(a, uint32(am)))
	an = am
	ao = bH
	goto y
R:
	al = l + 12
	goto S
A:
	aq = o
	goto B
C:
	u = ap
	goto D
E:
	L = 0
	bK = m.G1
	if bK == 2 {
		goto T
	}
	n = G
	i = k
	v = C
	w = D
	x = E
	y = u
	N = K
	ar = L
U:
	bX = m.G1
	if bX == 2 {
		goto V
	}
	O = L
W:
	b4 = m.G1
	b5 = m.G1
	if b5 != 0 {
		goto X
	}
	z = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if as != 3 {
		goto Z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+20)))
	z = b8
	goto Y
b:
	cr = m.G1
	if cr == 1 {
		R = u
		S = K
		T = 2
		goto a
	}
	aC = Q
	goto F
T:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+28))
	n = bP
	i = bQ
	v = bR
	w = bS
	x = bT
	y = bU
	N = bV
	ar = bW
	goto U
d:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 32
	Q = 0
	goto b
V:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	O = b3
	goto W
X:
	A = ar
	au = L
aa:
	if au != 0 {
		goto ab
	}
	av = 1
ac:
	if av != 0 {
		goto ad
	}
	B = n
ae:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(O == 1) != 0 {
		goto af
	}
	az = B
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	A = at
	au = base.B2i32(b9&1 == 0)
	goto aa
ai:
	at = 10
	goto e
Z:
	if as == 2 {
		goto ai
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	at = b6
	goto e
ab:
	av = b4
	goto ac
ad:
	ca = m.G1
	aw = 0
	if base.B2i32(ca == aw)|base.B2i32(O == aw) != 0 {
		goto aj
	}
	P = n
ak:
	cd = m.G1
	if cd == 0 {
		goto al
	}
	B = P
	goto ae
aj:
	ax = 0
	m.StepsLeft = b - 1
	cb = Fn8834(m, n, i, A, v, w, x, y, ax)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aA = n
		aB = ax
		goto d
	}
	P = cb
	goto ak
al:
	Q = P
	goto b
af:
	m.StepsLeft = b - 1
	cf = Fn8835(m, B, i, A, v, w, x, y, N)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cg = m.G1
	if cg == ay {
		aA = B
		aB = ay
		goto d
	}
	az = cf
	goto ag
ah:
	Q = az
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 8
	m.G0 = j + 16
	m.StepsLeft = b
	return aC
}
func Fn6454(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aJ, aK, aL, aM, aN, l, aO, aP, aQ, aR, aS, c, n, o, ad int32
	var ae, aT, aU, aV, aW, aX, aY, aZ, h, a0, a1, af, i, j, a2, a3 int32
	var ag, ah, H, p, f, a4, z, I, J, a5, ai, a6, a7, K, a8, aj int32
	var a9, ak, e, ba, al, bb, bc, bd, be, bf, L, bg, bh, bi, A, N int32
	var am, bj, bk, bl, bm, bn, bo, bp, an, bq, br, O, bs, ao, ap, bt int32
	var bu, aq, bv, bw, bx, by, bz, bA, bB, P, bC, bD, bE, ar, as, bF int32
	var g, bG, at, bH, au, q, bI, Q, bJ, bK, bL, bM, bN, R, bO, bP int32
	var bQ, S, d, av, bR, bS, bT, bU, bV, bW, bX, T, bY, bZ, U, aw int32
	var B, b0, b1, b2, ax, b3, b4, V, b5, W, b6, b7, ay, b8, b9, az int32
	var aA, ca, cb, cc, cd, ce, cf, X, cg, ch, ci, cj, ck, aB, Y, cl int32
	var aC, cm, cn, co, cp, cq, C, cr, cs, ct, cu, Z, aa, r, aD, cv int32
	var cw, cx, cy, cz, cA, cB, aE, cC, cD, ab, ac, cE, aF, cF, cG, aG int32
	var cH, cI, cJ, cK, cL, cM, cN, D, cO, cP, cQ, aH, cR, aI, cS, s int32
	var E, F, G, cT, cU, cV, t, u, v, w, x, cW, cX, cY, cZ, c0 int32
	var c1, y, c2, c3, c4 int32
	var c5, c6 int64
	_ = b7
	k = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	c = l0
	n = k
	o = k
	ad = k
	ae = k
i:
	aT = m.G1
	if aT == 2 {
		goto j
	}
	h = k
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	i = ad
	j = ae
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	H = n
	p = o
	f = j
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	J = H
q:
	a5 = m.G1
	ai = 0
	if base.B2i32(a5 == ai)|base.B2i32(h == ai) != 0 {
		goto r
	}
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	K = J
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
	e = c
w:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	g = K
y:
	bG = m.G1
	if bG == 0 {
		goto z
	}
	q = p
A:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	Y = e
E:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
	aI = Y
G:
	cS = m.G1
	if cS == 0 {
		goto H
	}
	s = aI
	E = g
	F = q
	G = f
b:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
J:
	cV = m.G1
	if cV == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aO
	n = aS
	o = aP
	ad = aQ
	ae = aR
	goto i
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = x
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	m.StepsLeft = b
	return 0
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	h = aZ
	goto k
l:
	a1 = m.G0
	af = a1 - 16
	m.G0 = af
	i = af
	j = base.B2i32(c == 0)
	goto m
n:
	if j != 0 {
		s = c
		E = n
		F = o
		G = j
		goto b
	}
	if c&3 != 0 {
		s = c
		E = n
		F = o
		G = j
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&31 != 12 {
		s = c
		E = n
		F = o
		G = j
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = ag & -2
	H = ah
	p = ag
	f = ah
	goto o
p:
	z = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 18073136 {
		K = z
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if I != 0 {
		z = I
		goto L
	}
	J = I
	goto q
r:
	m.StepsLeft = b - 1
	Fn4012(m, f, 18073136)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		t = c
		u = J
		v = p
		w = f
		x = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aj = c + 20
	if p&1 != 0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a9
N:
	e = ak
	goto w
M:
	ak = aj
	goto N
x:
	al = 0
	bb = m.G1
	if bb == 2 {
		goto O
	}
	A = 16986813
	N = 20
	am = al
P:
	bj = m.G1
	if bj == 2 {
		goto Q
	}
	an = al
R:
	bq = m.G1
	if bq == 0 {
		goto S
	}
	O = am
T:
	bs = m.G1
	ao = 0
	if base.B2i32(bs == ao)|base.B2i32(an == ao) != 0 {
		goto U
	}
	aq = A
V:
	bv = m.G1
	if bv == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = 1
	bF = m.G1
	if bF == as {
		t = e
		u = K
		v = p
		w = f
		x = as
		goto a
	}
	g = ar
	goto y
O:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	bh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+8))
	A = bg
	N = bh
	am = bi
	goto P
X:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ap
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(P))) = A
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	ar = 0
	goto c
Q:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	an = bp
	goto R
S:
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	O = br
	goto T
U:
	ap = 0
	m.StepsLeft = b - 1
	bt = Fn7545(m, O, A, N, ap)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto X
	}
	aq = bt
	goto V
W:
	ar = aq
	goto c
z:
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if at == 2 {
		goto Y
	}
	au = at
Z:
	q = au
	goto A
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	au = bH
	goto Z
B:
	Q = 0
	bJ = m.G1
	if bJ == 2 {
		goto aa
	}
	S = g
	d = q
	av = Q
ab:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	T = Q
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	aw = Q
	B = av
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
ah:
	b2 = m.G1
	ax = 0
	if base.B2i32(b2 == ax)|base.B2i32(T == ax) != 0 {
		goto ai
	}
	V = d
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
al:
	W = V
am:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(T == 1) != 0 {
		goto an
	}
ao:
	b9 = m.G1
	if b9 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cj = m.G1
	if cj == 1 {
		t = e
		u = g
		v = q
		w = f
		x = 2
		goto a
	}
	goto C
aa:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	bP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = bO
	d = bP
	av = bQ
	goto ab
e:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aA
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = B
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	goto d
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	T = bX
	goto ad
ae:
	bZ = m.G0
	U = bZ - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = d
	aw = base.B2i32(d == 0)
	B = U
	goto af
ag:
	if aw != 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1&31 == 5 {
		W = d
		goto am
	}
f:
	goto ah
ai:
	m.StepsLeft = b - 1
	b3 = Fn6087(m, d, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		az = d
		aA = 0
		goto e
	}
	V = b3
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	goto al
an:
	m.StepsLeft = b - 1
	b7 = Fn7626(m, S, W)
	a = m.M
	b = m.StepsLeft
	ay = 1
	b8 = m.G1
	if b8 == ay {
		az = W
		aA = ay
		goto e
	}
	goto ao
ap:
	m.G0 = B + 16
	goto d
D:
	c5 = *(*int64)(unsafe.Add(a, uint32(e+8)))
	aB = e + 16
	c6 = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c6
	*(*int64)(unsafe.Add(a, uint32(i))) = c5
	Y = aB
	goto E
F:
	aC = 0
	cm = m.G1
	if cm == 2 {
		goto aq
	}
	Z = g
	aa = 16940512
	r = i
	aD = aC
ar:
	cv = m.G1
	if cv == 2 {
		goto as
	}
	aE = aC
at:
	cC = m.G1
	if cC == 0 {
		goto au
	}
	ac = aD
av:
	cE = m.G1
	aF = 0
	if base.B2i32(cE == aF)|base.B2i32(aE == aF) != 0 {
		goto aw
	}
	aG = r
ax:
	cH = m.G1
	if cH == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cR = m.G1
	if cR == 1 {
		t = Y
		u = g
		v = q
		w = f
		x = 3
		goto a
	}
	aI = aH
	goto G
aq:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	cs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Z = cr
	aa = cs
	r = ct
	aD = cu
	goto ar
az:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ac
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	aH = 0
	goto g
as:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aE = cB
	goto at
au:
	cD = m.G0
	ab = cD - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = r
	ac = ab
	goto av
aw:
	m.StepsLeft = b - 1
	cF = Fn7433(m, Z, aa, r)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto az
	}
	aG = cF
	goto ax
ay:
	m.G0 = ac + 16
	aH = aG
	goto g
H:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
I:
	m.StepsLeft = b - 1
	Fn4013(m, s, 16883201)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		t = s
		u = E
		v = F
		w = G
		x = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bv, bw, bx, by, bz, j, bA, bB, bC, bD, bE, bF, v, ay, e int32
	var L, az, aA, bG, bH, bI, bJ, bK, bL, bM, k, bN, bO, w, bP, aB int32
	var aC, aD, g, d, N, O, bQ, aE, P, bR, bS, bT, bU, bV, Q, bW int32
	var bX, bY, c, aF, aG, bZ, b0, b1, b2, b3, b4, b5, x, b6, b7, aH int32
	var y, n, b8, z, b9, R, ca, aI, cb, S, T, cc, aJ, cd, ce, A int32
	var cf, B, cg, ch, aK, ci, aL, C, U, cj, V, aM, ck, cl, W, cm int32
	var cn, co, X, Y, Z, cp, cq, cr, cs, ct, cu, aa, cv, cw, cx, aN int32
	var cy, D, cz, cA, aO, cB, f, cC, cD, aP, cE, aQ, ab, cF, cG, cH int32
	var cI, cJ, ac, cK, cL, cM, h, ad, ae, cN, cO, cP, cQ, cR, cS, cT int32
	var af, cU, aR, cV, cW, i, cX, ag, cY, ah, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, E, a0, cZ, ai, c0, c1, a1, c2, c3, a2, a3, a4, a5, c4 int32
	var c5, c6, c7, c8, c9, aj, da, db, dc, a6, dd, o, de, F, df, a7 int32
	var ak, al, G, a8, a9, ba, bb, bc, am, bd, be, an, bf, bg, ao, bh int32
	var bi, dg, H, dh, di, ap, aq, dj, bj, dk, p, I, dl, bk, dm, ar int32
	var dn, do, dp, dq, dr, bl, ds, dt, bm, as, du, dv, dw, dx, dy, dz int32
	var dA, bn, dB, dC, at, dD, bo, dE, dF, J, dG, bp, dH, dI, au, av int32
	var dJ, dK, dL, dM, dN, dO, bq, dP, dQ, dR, br, dS, aw, dT, K, dU int32
	var ax, dV, dW, dX, bs, bt, dY, q, r, s, t, dZ, d0, d1, d2, d3 int32
	var d4, l, d5, d6, d7 int32
	var bu int64
	u = 0
	bv = m.G1
	if bv == 2 {
		goto l
	}
	v = l0
	ay = l1
	e = l2
	L = u
	az = u
	aA = u
m:
	bG = m.G1
	if bG == 2 {
		goto n
	}
	k = u
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	g = v
	d = ay
	N = az
	O = aA
q:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(k == aE) != 0 {
		goto r
	}
	D = L
s:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	f = D
u:
	cC = m.G1
	if cC == 0 {
		goto v
	}
w:
	cD = m.G1
	if g != 0 {
		goto x
	}
	aP = 1
y:
	if aP != 0 {
		goto z
	}
	F = g
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	ap = F
	aq = e
d:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	p = ap
	I = aq
D:
	dl = m.G1
	if p != 0 {
		goto E
	}
	bk = 1
F:
	if bk != 0 {
		goto G
	}
	K = p
H:
	dU = m.G1
	if dU != 0 {
		goto I
	}
	ax = d + 16
J:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
	bs = K
L:
	bt = bs
M:
	dY = m.G1
	if dY == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = bA
	ay = bF
	e = bB
	L = bC
	az = bD
	aA = bE
	goto m
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = t
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = O
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 24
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
	k = bM
	goto o
p:
	bO = m.G0
	w = bO - 32
	m.G0 = w
	bP = *(*int32)(unsafe.Add(a, uint32(v+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = v
	aC = aB + 292
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aD
	g = aD
	d = w
	N = aB
	O = aC
	goto q
r:
	P = 0
	bR = m.G1
	if bR == 2 {
		goto O
	}
	c = e
	aF = P
	aG = P
P:
	bZ = m.G1
	if bZ == 2 {
		goto Q
	}
	x = P
R:
	b6 = m.G1
	if b6 == 0 {
		goto S
	}
	y = aF
	n = aG
T:
	b8 = m.G1
	if b8 == 0 {
		goto U
	}
	z = y
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	T = z
X:
	cc = m.G1
	aJ = 0
	if base.B2i32(cc == aJ)|base.B2i32(x == aJ) != 0 {
		goto Y
	}
	A = T
Z:
	cf = m.G1
	if base.B2i32(cf == 0)&base.B2i32(A == 2) != 0 {
		V = c
		aM = A
		goto aa
	}
	B = A
ab:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(x == 1) != 0 {
		goto ac
	}
	aL = c
ad:
	C = aL
	U = B
e:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
	V = C
	aM = U
aa:
	ck = m.G1
	if ck == 0 {
		goto af
	}
	W = V
ag:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(x == 2) != 0 {
		goto ah
	}
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cy = m.G1
	if cy == 1 {
		q = g
		r = e
		s = L
		t = 0
		goto a
	}
	D = aN
	goto s
O:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	bX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = bW
	aF = bY
	aG = bX
	goto P
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = Z
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = n
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aN = 0
	goto f
Q:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	x = b5
	goto R
S:
	b7 = m.G0
	aH = b7 - 16
	m.G0 = aH
	y = base.B2i32(c&255 == 14)
	n = aH
	goto T
U:
	if y != 0 {
		C = c
		U = y
		goto e
	}
	z = base.B2i32(c == 0)
	goto V
W:
	if z != 0 {
		S = z
		goto c
	}
	R = c & 3
	if R != 0 {
		S = R
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca&31 == 20 {
		C = c
		U = R
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = base.B2i32(aI&31 != 5)
	if aI&31 != 5 {
		S = cb
		goto c
	}
	B = c
	goto ab
c:
	T = S
	goto X
Y:
	m.StepsLeft = b - 1
	cd = Fn6089(m, c, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		X = c
		Y = T
		Z = 0
		goto b
	}
	A = cd
	goto Z
ac:
	m.StepsLeft = b - 1
	ch = Fn7937(m, B)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ci = m.G1
	if ci == aK {
		X = c
		Y = B
		Z = aK
		goto b
	}
	aL = ch
	goto ad
ae:
	m.G0 = n + 16
	aN = C
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	cl = *(*int32)(unsafe.Add(a, _consts[49]))
	W = cl
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3986(m, W, 16860478, n)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		X = W
		Y = aM
		Z = 2
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	cA = Fn7925(m, D)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cB = m.G1
	if cB == aO {
		q = g
		r = e
		s = D
		t = aO
		goto a
	}
	f = cA
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	goto w
x:
	aP = cD
	goto y
z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 2) != 0 {
		goto ak
	}
	o = g
al:
	de = m.G1
	if de == 0 {
		goto am
	}
	F = o
	goto A
ak:
	aQ = 2
	ab = 0
	cF = m.G1
	if cF == aQ {
		goto an
	}
	h = aQ
	ad = ab
	ae = ab
ao:
	cN = m.G1
	if cN == 2 {
		goto ap
	}
	af = ab
aq:
	cU = m.G1
	aR = 0
	if base.B2i32(cU == aR)|base.B2i32(af == aR) != 0 {
		goto ar
	}
	i = ae
as:
	cX = m.G1
	if cX == 0 {
		goto at
	}
	ag = ad
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
	E = h
	a0 = ag
aw:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(af == 1) != 0 {
		goto ax
	}
	a1 = E
ay:
	c2 = m.G1
	if c2 == 0 {
		goto az
	}
g:
	c3 = m.G1
	if c3 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		q = g
		r = e
		s = f
		t = 2
		goto a
	}
	o = a6
	goto al
an:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(ac)))
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	h = cK
	ad = cL
	ae = cM
	goto ao
i:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a5
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a4
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	a6 = 0
	goto h
ap:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	af = cT
	goto aq
ar:
	m.StepsLeft = b - 1
	cV = Fn4585(m, 16)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		a2 = h
		a3 = ad
		a4 = ae
		a5 = 0
		goto i
	}
	i = cV
	goto as
at:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(i))) = bu
	ag = base.B2i32(h <= 0)
	goto au
av:
	if ag != 0 {
		goto g
	}
	ah = 2
	aS = 3
	aT = int32(uint32(h) >> (uint(aS) % 32))
	aU = aT | int32(uint32(int32(uint32(h)>>(uint(ah)%32))|h|aT)>>(uint(ah)%32))
	aV = 4
	aW = aU | int32(uint32(aU)>>(uint(aV)%32))
	aX = aW | int32(uint32(aW)>>8)
	aY = int32(uint32(aX) >> 16)
	aZ = (aX|aY)<<(uint(ah)%32) + aV
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	E = aZ << (uint(aS) % 32)
	a0 = aY
	goto aw
ax:
	ai = 1
	m.StepsLeft = b - 1
	c0 = Fn4468(m, ai, E)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == ai {
		a2 = E
		a3 = a0
		a4 = i
		a5 = ai
		goto i
	}
	a1 = c0
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a1
	goto g
aA:
	a6 = i
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	ap = o
	aq = e
	goto d
B:
	a7 = d + 12
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if al <= ak {
		H = ak
		goto j
	}
	if 174 < uint32(f) {
		goto aB
	}
	G = f
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	a9 = 2
	ba = a8 + al<<(uint(a9)%32)
	bb = 1
	bc = al - bb
	am = G & bc
	bd = *(*int32)(unsafe.Add(a, uint32(ba+am<<(uint(a9)%32))))
	if G != int32(uint32(bd)>>(uint(bb)%32)) {
		goto aD
	}
	bi = am
aE:
	dg = *(*int32)(unsafe.Add(a, uint32(a8+bi<<2)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dg
	H = 1
j:
	dh = base.B2i32(H == 0)
	if H == 0 {
		ap = dh
		aq = a7
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = di
	goto M
aB:
	G = int32(uint32(f) >> 4)
	goto aC
aD:
	be = am
	an = 1
	bf = bd
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf&1 == 0 {
		H = ak
		goto j
	}
	bg = 1
	ao = (be + an) & bc
	bh = *(*int32)(unsafe.Add(a, uint32(ba+ao<<2)))
	if G != int32(uint32(bh)>>(uint(bg)%32)) {
		be = ao
		an = an + bg
		bf = bh
		goto aF
	}
	bi = ao
	goto aE
C:
	bj = N + 296
	dk = *(*int32)(unsafe.Add(a, uint32(bj)))
	p = dk
	I = bj
	goto D
E:
	bk = dl
	goto F
G:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(k == 3) != 0 {
		goto aG
	}
	aw = p
aH:
	dT = m.G1
	if dT == 0 {
		goto aI
	}
aJ:
	K = aw
	goto H
aG:
	ar = 0
	dn = m.G1
	if dn == 2 {
		goto aK
	}
	bm = ar
	as = ar
aL:
	du = m.G1
	if du == 2 {
		goto aM
	}
	bn = ar
aN:
	dB = m.G1
	if dB == 0 {
		goto aO
	}
	at = bm
aP:
	dD = m.G1
	bo = 0
	if base.B2i32(dD == bo)|base.B2i32(bn == bo) != 0 {
		goto aQ
	}
	J = as
aR:
	dG = m.G1
	if dG == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dS = m.G1
	if dS == 1 {
		q = p
		r = I
		s = f
		t = 3
		goto a
	}
	aw = br
	goto aH
aK:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	dt = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = ds
	as = dt
	goto aL
aT:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = at
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = as
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	br = 0
	goto k
aM:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bn = dA
	goto aN
aO:
	dC = *(*int32)(unsafe.Add(a, _consts[72]))
	at = dC
	goto aP
aQ:
	m.StepsLeft = b - 1
	dE = Fn4466(m, at, 24, 18083216)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aT
	}
	J = dE
	goto aR
aS:
	bp = J + 20
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if dH&1 == 0 {
		goto aU
	}
	au = bp
aV:
	av = au + 16
	*(*int32)(unsafe.Add(a, uint32(au+20))) = av
	*(*int32)(unsafe.Add(a, uint32(av))) = av
	br = J
	goto k
aU:
	dI = *(*int32)(unsafe.Add(a, uint32(bp)))
	au = dI
	goto aV
aI:
	*(*int32)(unsafe.Add(a, uint32(I))) = aw
	goto aJ
I:
	ax = I
	goto J
K:
	m.StepsLeft = b - 1
	dW = Fn8026(m, K, 3739, ax)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		q = K
		r = ax
		s = f
		t = 4
		goto a
	}
	bs = dW
	goto L
N:
	m.G0 = d + 32
	m.StepsLeft = b
	return bt
}
func Fn6735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if r == 18074576 {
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
	ap = *(*int32)(unsafe.Add(a, _consts[49]))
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
		g = 18723716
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
	F = 18725212
B:
	g = F
	goto a
z:
	g = 18723712
	goto a
y:
	g = 18723708
	goto a
A:
	F = 18723644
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
	Fn3986(m, u, 16959093, f)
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
	O = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn4608(m, Q)
	a = m.M
	b = m.StepsLeft
e:
	if l != z {
		h = l
		goto H
	}
d:
	T = *(*int32)(unsafe.Add(a, _consts[12]))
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
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, U, V, W, X, Y, g, Z, aa, ab, ac, ad, ae, c, u, q int32
	var H, I, J, af, ag, ah, ai, aj, ak, al, d, am, an, K, L, ao int32
	var v, w, e, ap, N, aq, ar, E, as, at, x, f, au, F, av, y int32
	var h, aw, ax, O, ay, G, az, r, aA, aB, aC, i, z, A, aD, aE int32
	var aF, B, aG, P, aH, Q, s, aI, aJ, aK, C, aL, aM, aN, D, aO int32
	var R, S, T, aP, j, k, l, n, o, aQ, aR, aS, aT, aU, aV, p int32
	var aW, aX, aY int32
	t = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	u = l1
	q = l2
	H = t
	I = t
	J = t
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	d = t
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	v = H
	w = I
	e = J
h:
	ap = m.G1
	N = 0
	if base.B2i32(ap == N)|base.B2i32(d == N) != 0 {
		goto i
	}
	E = w
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	x = v
	f = E
l:
	au = m.G1
	if au == 0 {
		goto m
	}
	y = u
	h = x
n:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	G = c
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	r = G
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
t:
	aC = m.G1
	if aC == 0 {
		D = r
		goto b
	}
	i = r
	z = y
	A = h
u:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 3) != 0 {
		goto v
	}
	B = z
w:
	aG = m.G1
	if aG == 0 {
		goto x
	}
	s = A
y:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 4) != 0 {
		goto z
	}
	C = i
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
C:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 5) != 0 {
		goto D
	}
E:
	D = C
b:
	aO = m.G1
	if aO != 0 {
		goto F
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(R)
	S = R
G:
	T = S
H:
	aP = m.G1
	if aP == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 24
	Y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = Z
	u = ae
	q = aa
	H = ab
	I = ac
	J = ad
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = o
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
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
	an = m.G0
	K = an - 32
	m.G0 = K
	L = q + 4
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	v = L
	w = ao
	e = K
	goto h
i:
	m.StepsLeft = b - 1
	aq = Fn6656(m, c, w)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		j = c
		k = u
		l = v
		n = w
		o = 0
		goto a
	}
	E = aq
	goto j
k:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	x = at
	f = base.B2i32(E == 0)
	goto l
m:
	if f != 0 {
		i = c
		z = u
		A = x
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(x+16)))
	av = base.B2i32(F == 0)
	if F == 0 {
		D = c
		goto b
	}
	y = av
	h = F
	goto n
o:
	m.StepsLeft = b - 1
	ax = Fn6646(m, c, h)
	a = m.M
	b = m.StepsLeft
	O = 1
	ay = m.G1
	if ay == O {
		j = c
		k = y
		l = h
		n = f
		o = O
		goto a
	}
	G = ax
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	r = e + 16
	goto r
s:
	m.StepsLeft = b - 1
	Fn6650(m, h, 16993764, r)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		j = r
		k = y
		l = h
		n = f
		o = 2
		goto a
	}
	goto t
v:
	m.StepsLeft = b - 1
	aE = Fn6656(m, z, A)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		j = i
		k = z
		l = A
		n = f
		o = 3
		goto a
	}
	B = aE
	goto w
x:
	P = 0
	if B == P {
		T = P
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	if Q == 0 {
		D = i
		goto b
	}
	s = Q
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn6646(m, i, s)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		j = i
		k = B
		l = s
		n = f
		o = 4
		goto a
	}
	C = aJ
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	goto C
D:
	m.StepsLeft = b - 1
	Fn6650(m, s, 16993733, e)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		j = C
		k = B
		l = s
		n = f
		o = 5
		goto a
	}
	goto E
F:
	S = D
	goto G
I:
	m.G0 = e + 32
	m.StepsLeft = b
	return T
}
func Fn6821(m *base.Module, l0 int32) int32 {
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
	aK = *(*int32)(unsafe.Add(a, _consts[63]))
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
	a4 = Fn4718(m, o, 2605)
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
	bl = Fn5894(m, f)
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
	bH = Fn4718(m, s, 2605)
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
	bY = Fn5894(m, k)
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
func Fn6871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, bv, bw, bx, by, bz, P, bA, bB, bC, s, c, aA, bD, bE, bF int32
	var bG, bH, bI, bJ, d, bK, aB, z, bL, A, bM, aC, aD, Q, bN, aE int32
	var R, bO, bP, bQ, bR, bS, S, bT, bU, bV, t, aF, aG, bW, bX, bY int32
	var bZ, b0, b1, b2, aH, b3, aI, b4, B, C, b5, aJ, T, b6, b7, e int32
	var b8, U, aK, b9, aL, aM, ca, cb, cc, cd, ce, cf, V, cg, ch, ci int32
	var aN, cj, W, ck, f, cl, D, cm, aO, aP, X, cn, Y, co, cp, cq int32
	var cr, cs, Z, ct, cu, cv, u, aQ, aR, cw, cx, cy, cz, cA, cB, cC int32
	var aS, cD, aT, cE, E, F, cF, aU, aa, cG, cH, g, cI, ab, aV, cJ int32
	var aW, aX, cK, cL, cM, cN, cO, cP, ac, cQ, cR, cS, aY, aZ, cT, ad int32
	var cU, n, h, cV, i, cW, a0, cX, ae, cY, cZ, c0, c1, c2, af, c3 int32
	var c4, c5, v, a1, a2, c6, c7, c8, c9, da, db, dc, a3, dd, a4, de int32
	var G, H, df, a5, ag, dg, dh, j, di, ah, a6, dj, a7, a8, dk, dl int32
	var dm, dn, do, dp, ai, dq, dr, ds, a9, dt, w, du, aj, dv, dw, dx int32
	var dy, dz, ak, dA, dB, dC, x, ba, bb, dD, dE, dF, dG, dH, dI, dJ int32
	var bc, dK, bd, dL, I, J, dM, be, al, dN, dO, k, dP, am, bf, dQ int32
	var bg, bh, dR, dS, dT, dU, dV, dW, an, dX, dY, dZ, bi, d0, K, d1 int32
	var d2, d3, ao, d4, ap, aq, d5, ar, bj, as, d6, at, d7, d8, d9, ea int32
	var eb, au, ec, ed, ee, y, bk, bl, ef, eg, eh, ei, ej, ek, el, bm int32
	var em, bn, en, L, N, eo, bo, av, ep, eq, l, er, aw, bp, es, bq int32
	var br, et, eu, ev, ew, ex, ey, ax, ez, eA, eB, bs, eC, bt, ay, eD int32
	var o, p, q, r, eE, eF, eG, eH, eI, eJ, az, eK, eL, eM int32
	var bu int64
	O = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	s = l0
	c = l1
	aA = O
i:
	bD = m.G1
	if bD == 2 {
		goto j
	}
	d = O
k:
	bK = m.G1
	if bK == 0 {
		goto l
	}
	aB = O
	z = aA
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	A = z
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	Q = s
q:
	bN = m.G1
	aE = 0
	if base.B2i32(bN == aE)|base.B2i32(d == aE) != 0 {
		goto r
	}
	W = Q
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	f = W
u:
	cl = m.G1
	if cl != 0 {
		goto v
	}
	D = base.B2i32(c != 1)
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	X = c
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	ad = f
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
	n = ad
	h = X
C:
	cV = m.G1
	if cV == 0 {
		goto D
	}
	i = D
E:
	cW = m.G1
	if i != 0 {
		goto F
	}
	a0 = 1
G:
	if a0 != 0 {
		goto H
	}
	ap = n
	aq = h
I:
	d5 = m.G1
	if d5 == 0 {
		goto J
	}
	as = ap
K:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	bt = i
M:
	ay = bt
b:
	eD = m.G1
	if eD == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	s = bA
	c = bB
	aA = bC
	goto i
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = r
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(az))) = o
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = q
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 12
	m.StepsLeft = b
	return 0
j:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	d = bJ
	goto k
l:
	aB = base.B2i32(s == 0)
	z = 1
	goto m
n:
	if aB != 0 {
		ay = z
		goto b
	}
	if c == 0 {
		ay = z
		goto b
	}
	A = base.B2i32(s != 1)
	goto o
p:
	if A != 0 {
		f = s
		goto u
	}
	aC = base.B2i32(c == 1073741824)
	if aC != 0 {
		Q = aC
		goto q
	}
	aD = 1
	m.StepsLeft = b
	return c<<(uint(aD)%32) | aD
r:
	R = 0
	bO = m.G1
	if bO == 2 {
		goto O
	}
	t = c
	aF = R
	aG = R
P:
	bW = m.G1
	if bW == 2 {
		goto Q
	}
	aH = R
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	B = aF
	C = aG
T:
	b5 = m.G1
	aJ = 0
	if base.B2i32(b5 == aJ)|base.B2i32(aH == aJ) != 0 {
		goto U
	}
	e = B
V:
	b8 = m.G1
	if b8 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cj = m.G1
	if cj == 1 {
		o = Q
		p = c
		q = A
		r = 0
		goto a
	}
	W = aN
	goto s
O:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	t = bT
	aF = bU
	aG = bV
	goto P
X:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = C
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	aN = 0
	goto c
Q:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aH = b2
	goto R
S:
	aI = t >> 31
	b4 = *(*int32)(unsafe.Add(a, _consts[18]))
	B = b4
	C = aI ^ t - aI
	goto T
U:
	T = 1
	m.StepsLeft = b - 1
	b6 = Fn3245(m, B, T, T)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == T {
		goto X
	}
	e = b6
	goto V
W:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if U&16384 != 0 {
		goto Y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = C
	aL = U
	aM = 1
Z:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aM
	if t < 0 {
		goto aa
	}
ab:
	aN = e
	goto c
Y:
	aK = U&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	aL = aK
	aM = C
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(e))) = aL & -8193
	goto ab
t:
	m.StepsLeft = b
	return W
v:
	D = A
	goto w
x:
	if D != 0 {
		n = f
		h = c
		goto C
	}
	aO = base.B2i32(f == 1073741824)
	if aO != 0 {
		X = aO
		goto y
	}
	aP = 1
	m.StepsLeft = b
	return f<<(uint(aP)%32) | aP
z:
	Y = 0
	co = m.G1
	if co == 2 {
		goto ac
	}
	u = f
	aQ = Y
	aR = Y
ad:
	cw = m.G1
	if cw == 2 {
		goto ae
	}
	aS = Y
af:
	cD = m.G1
	if cD == 0 {
		goto ag
	}
	E = aQ
	F = aR
ah:
	cF = m.G1
	aU = 0
	if base.B2i32(cF == aU)|base.B2i32(aS == aU) != 0 {
		goto ai
	}
	g = E
aj:
	cI = m.G1
	if cI == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = 1
	cT = m.G1
	if cT == aZ {
		o = f
		p = X
		q = D
		r = aZ
		goto a
	}
	ad = aY
	goto A
ac:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	u = ct
	aQ = cu
	aR = cv
	goto ad
al:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = u
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = F
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	aY = 0
	goto d
ae:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aS = cC
	goto af
ag:
	aT = u >> 31
	cE = *(*int32)(unsafe.Add(a, _consts[18]))
	E = cE
	F = aT ^ u - aT
	goto ah
ai:
	aa = 1
	m.StepsLeft = b - 1
	cG = Fn3245(m, E, aa, aa)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == aa {
		goto al
	}
	g = cG
	goto aj
ak:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab&16384 != 0 {
		goto am
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = F
	aW = ab
	aX = 1
an:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aX
	if u < 0 {
		goto ao
	}
ap:
	aY = g
	goto d
am:
	aV = ab&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	aW = aV
	aX = F
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(g))) = aW & -8193
	goto ap
B:
	m.StepsLeft = b
	return ad
D:
	bu = base.I64_extend_i32_s(n) * base.I64_extend_i32_s(h)
	i = base.B2i32(base.I32_wrap_i64(int64(uint64(bu)>>32)) == base.I32_wrap_i64(bu)>>31)
	goto E
F:
	a0 = cW
	goto G
H:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(d == 2) != 0 {
		goto aq
	}
	w = n
ar:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 3) != 0 {
		goto as
	}
	K = h
at:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 4) != 0 {
		goto au
	}
	ao = w
av:
	d4 = m.G1
	if d4 == 0 {
		goto aw
	}
	ap = ao
	aq = K
	goto I
aq:
	ae = 0
	cY = m.G1
	if cY == 2 {
		goto ax
	}
	v = n
	a1 = ae
	a2 = ae
ay:
	c6 = m.G1
	if c6 == 2 {
		goto az
	}
	a3 = ae
aA:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
	G = a1
	H = a2
aC:
	df = m.G1
	a5 = 0
	if base.B2i32(df == a5)|base.B2i32(a3 == a5) != 0 {
		goto aD
	}
	j = G
aE:
	di = m.G1
	if di == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dt = m.G1
	if dt == 1 {
		o = n
		p = h
		q = i
		r = 2
		goto a
	}
	w = a9
	goto ar
ax:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	v = c3
	a1 = c4
	a2 = c5
	goto ay
aG:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = v
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = H
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	a9 = 0
	goto e
az:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a3 = dc
	goto aA
aB:
	a4 = v >> 31
	de = *(*int32)(unsafe.Add(a, _consts[18]))
	G = de
	H = a4 ^ v - a4
	goto aC
aD:
	ag = 1
	m.StepsLeft = b - 1
	dg = Fn3245(m, G, ag, ag)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == ag {
		goto aG
	}
	j = dg
	goto aE
aF:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if ah&16384 != 0 {
		goto aH
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = H
	a7 = ah
	a8 = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = a8
	if v < 0 {
		goto aJ
	}
aK:
	a9 = j
	goto e
aH:
	a6 = ah&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	a7 = a6
	a8 = H
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(j))) = a7 & -8193
	goto aK
as:
	aj = 0
	dv = m.G1
	if dv == 2 {
		goto aL
	}
	x = h
	ba = aj
	bb = aj
aM:
	dD = m.G1
	if dD == 2 {
		goto aN
	}
	bc = aj
aO:
	dK = m.G1
	if dK == 0 {
		goto aP
	}
	I = ba
	J = bb
aQ:
	dM = m.G1
	be = 0
	if base.B2i32(dM == be)|base.B2i32(bc == be) != 0 {
		goto aR
	}
	k = I
aS:
	dP = m.G1
	if dP == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d0 = m.G1
	if d0 == 1 {
		o = w
		p = h
		q = i
		r = 3
		goto a
	}
	K = bi
	goto at
aL:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(ak)))
	dB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	x = dA
	ba = dB
	bb = dC
	goto aM
aU:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(an))) = x
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = J
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	bi = 0
	goto f
aN:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bc = dJ
	goto aO
aP:
	bd = x >> 31
	dL = *(*int32)(unsafe.Add(a, _consts[18]))
	I = dL
	J = bd ^ x - bd
	goto aQ
aR:
	al = 1
	m.StepsLeft = b - 1
	dN = Fn3245(m, I, al, al)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == al {
		goto aU
	}
	k = dN
	goto aS
aT:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if am&16384 != 0 {
		goto aV
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = J
	bg = am
	bh = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bh
	if x < 0 {
		goto aX
	}
aY:
	bi = k
	goto f
aV:
	bf = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	bg = bf
	bh = J
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(k))) = bg & -8193
	goto aY
au:
	m.StepsLeft = b - 1
	d2 = Fn3308(m, w, K)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		o = w
		p = K
		q = i
		r = 4
		goto a
	}
	ao = d2
	goto av
aw:
	m.StepsLeft = b
	return ao
J:
	ar = ap * aq
	if !(0 <= ar+1073741824) {
		as = ar
		goto K
	}
	bj = 1
	m.StepsLeft = b
	return ar<<(uint(bj)%32) | bj
L:
	at = 0
	d7 = m.G1
	if d7 == 2 {
		goto aZ
	}
	y = as
	bk = at
	bl = at
a0:
	ef = m.G1
	if ef == 2 {
		goto a1
	}
	bm = at
a2:
	em = m.G1
	if em == 0 {
		goto a3
	}
	L = bk
	N = bl
a4:
	eo = m.G1
	bo = 0
	if base.B2i32(eo == bo)|base.B2i32(bm == bo) != 0 {
		goto a5
	}
	l = L
a6:
	er = m.G1
	if er == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eC = m.G1
	if eC == 1 {
		o = as
		p = aq
		q = i
		r = 5
		goto a
	}
	bt = bs
	goto M
aZ:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 12
	eb = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(au)))
	ed = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+8))
	y = ec
	bk = ed
	bl = ee
	goto a0
a8:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = y
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = N
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	bs = 0
	goto g
a1:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bm = el
	goto a2
a3:
	bn = y >> 31
	en = *(*int32)(unsafe.Add(a, _consts[18]))
	L = en
	N = bn ^ y - bn
	goto a4
a5:
	av = 1
	m.StepsLeft = b - 1
	ep = Fn3245(m, L, av, av)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == av {
		goto a8
	}
	l = ep
	goto a6
a7:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if aw&16384 != 0 {
		goto a9
	}
	es = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(es))) = N
	bq = aw
	br = 1
ba:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = br
	if y < 0 {
		goto bb
	}
bc:
	bs = l
	goto g
a9:
	bp = aw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	bq = bp
	br = N
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(l))) = bq & -8193
	goto bc
N:
	m.StepsLeft = b
	return ay
}
func Fn7239(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aS, aT, aU, aV, aW, d, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var g, ab, h, ac, ad, t, i, j, k, a6, a7, a8, a9, ba, bb, bc int32
	var q, bd, ae, af, L, r, be, N, ag, ah, bf, u, O, f, bg, ai int32
	var aj, bh, bi, bj, bk, bl, ak, bm, bn, v, al, bo, bp, bq, br, bs int32
	var bt, bu, am, bv, bw, P, bx, an, by, bz, ao, bA, bB, bC, bD, bE int32
	var bF, bG, ap, bH, bI, bJ, aq, bK, l, bL, ar, bM, as, at, au, n int32
	var av, s, aw, ax, bN, ay, bO, Q, bP, bQ, bR, w, o, p, bS, az int32
	var bT, bU, bV, bW, bX, x, bY, bZ, b0, b1, y, R, S, aA, b2, b3 int32
	var b4, b5, b6, b7, b8, aB, b9, ca, T, cb, aC, cc, cd, aD, ce, cf int32
	var cg, ch, ci, cj, ck, z, cl, cm, cn, aE, aF, co, A, cp, cq, cr int32
	var cs, aG, B, aH, aI, aJ, aK, aL, U, V, C, W, X, Y, Z, ct int32
	var aa, aM, aN, aO, aP, aQ, aR, cu, cv, cw, cx, D, E, F, G, H int32
	var I, J, K, cy, cz, cA, cB, cC, cD, e, cE, cF, cG int32
	_ = cq
	c = 0
	aS = m.G1
	if aS == 2 {
		goto e
	}
	g = l0
	ab = c
	h = c
	ac = c
	ad = c
	t = c
	i = c
	j = c
	k = c
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	q = c
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	L = ab
	r = ad
j:
	be = m.G1
	if be == 0 {
		goto k
	}
	u = L
	O = ac
	f = t
l:
	bg = m.G1
	ai = 0
	if base.B2i32(bg == ai)|base.B2i32(q == ai) != 0 {
		goto m
	}
	l = O
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	at = u
	au = i
p:
	n = at
	av = h
	s = au
	aw = j
	ax = k
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN == 0 {
		goto r
	}
	w = av
	o = aw
	p = ax
s:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	A = w
u:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	aJ = n
	aK = A
	aL = s
y:
	U = aJ
	V = aK
	C = l
	W = f
	X = aL
	Y = o
	Z = p
b:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	aa = U
	aM = V
	aN = C
	aO = W
	aP = X
	aQ = Y
	aR = Z
A:
	cu = m.G1
	if cu == 0 {
		goto B
	}
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
E:
	cx = m.G1
	if cx == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 36
	aW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = aX
	ab = aY
	h = a5
	ac = aZ
	ad = a0
	t = a1
	i = a2
	j = a3
	k = a4
	goto f
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = K
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 36
	m.StepsLeft = b
	return 0
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	q = bc
	goto h
i:
	ae = m.G0
	af = ae - 16
	m.G0 = af
	L = ae
	r = af
	goto j
k:
	if g == 0 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = base.B2i32(N != 2)
	if N != 2 {
		aa = N
		aM = h
		aN = ag
		aO = t
		aP = i
		aQ = j
		aR = k
		goto A
	}
	ah = g + 8
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = bf
	O = ag
	f = ah
	goto l
G:
	U = L
	V = h
	C = 2
	W = t
	X = i
	Y = j
	Z = k
	goto b
m:
	aj = 0
	bh = m.G1
	if bh == 2 {
		goto H
	}
	v = u
	al = aj
I:
	bo = m.G1
	if bo == 2 {
		goto J
	}
	am = aj
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	P = al
M:
	bx = m.G1
	an = 0
	if base.B2i32(bx == an)|base.B2i32(am == an) != 0 {
		goto N
	}
	ao = v
O:
	bA = m.G1
	if bA == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = m.G1
	if bK == 1 {
		D = u
		E = h
		F = O
		G = f
		H = i
		I = j
		J = k
		K = 0
		goto a
	}
	l = aq
	goto n
H:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	v = bm
	al = bn
	goto I
Q:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = v
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = P
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	aq = 0
	goto c
J:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	am = bu
	goto K
L:
	bw = *(*int32)(unsafe.Add(a, _consts[43]))
	P = bw
	goto M
N:
	m.StepsLeft = b - 1
	by = Fn3056(m, P, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto Q
	}
	ao = by
	goto O
P:
	aq = ao
	goto c
o:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	bM = base.B2i32(ar <= 0)
	if ar <= 0 {
		U = bM
		V = h
		C = l
		W = f
		X = i
		Y = j
		Z = k
		goto b
	}
	as = 0
	at = as
	au = as
	goto p
r:
	ay = 4
	bO = *(*int32)(unsafe.Add(a, uint32(g+ay)))
	Q = *(*int32)(unsafe.Add(a, uint32(n+bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bR = *(*int32)(unsafe.Add(a, uint32(Q+ay)))
	w = bR
	o = bP
	p = bQ
	goto s
t:
	az = 0
	bT = m.G1
	if bT == 2 {
		goto R
	}
	y = o
	R = p
	S = w
	aA = az
S:
	b2 = m.G1
	if b2 == 2 {
		goto T
	}
	aB = az
U:
	b9 = m.G1
	if b9 == 0 {
		goto V
	}
	T = aA
W:
	cb = m.G1
	aC = 0
	if base.B2i32(cb == aC)|base.B2i32(aB == aC) != 0 {
		goto X
	}
	aD = y
Y:
	ce = m.G1
	if ce == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	co = m.G1
	if co == aF {
		D = n
		E = w
		F = l
		G = f
		H = s
		I = o
		J = p
		K = aF
		goto a
	}
	A = aE
	goto u
R:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bY
	R = bZ
	S = b0
	aA = b1
	goto S
aa:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = T
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	aE = 0
	goto d
T:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aB = b8
	goto U
V:
	ca = *(*int32)(unsafe.Add(a, _consts[8]))
	T = ca
	goto W
X:
	m.StepsLeft = b - 1
	cc = Fn7520(m, T, y, R, S)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aa
	}
	aD = cc
	goto Y
Z:
	aE = aD
	goto d
v:
	m.StepsLeft = b - 1
	cq = Fn3070(m, l, A)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		D = n
		E = A
		F = l
		G = f
		H = s
		I = o
		J = p
		K = 2
		goto a
	}
	goto w
x:
	aG = n + 4
	B = s + 1
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = base.B2i32(B < aH)
	if B < aH {
		n = aG
		av = aI
		s = B
		aw = o
		ax = p
		goto q
	}
	aJ = aG
	aK = aI
	aL = B
	goto y
z:
	m.G0 = r + 16
	m.StepsLeft = b
	return C
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	goto C
D:
	m.StepsLeft = b - 1
	Fn4006(m, 16808946, r)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		D = aa
		E = aM
		F = aN
		G = aO
		H = aP
		I = aQ
		J = aR
		K = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7306(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, av, aw, ax, ay, az, n, aA, aB, aC, aD, aE, f, c, o, W int32
	var p, aF, aG, aH, aI, aJ, aK, aL, k, aM, l, aN, aO, X, Y, K int32
	var B, h, aP, C, L, N, aQ, Z, aR, aS, aa, aT, ab, aU, O, aV int32
	var q, D, aW, ac, r, E, aX, ad, P, aY, ae, i, aZ, a0, Q, a1 int32
	var af, a2, a3, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf int32
	var R, bg, ag, F, bh, bi, ah, ai, S, s, aj, bj, ak, T, al, bk int32
	var am, bl, bm, bn, an, bo, bp, U, bq, j, br, bs, ao, bt, ap, bu int32
	var aq, ar, bv, bw, bx, by, bz, as, bA, bB, bC, bD, bE, V, at, bF int32
	var au, e, g, bG, bH, bI, t, bJ, bK, bL, bM, G, H, I, J, bN int32
	var bO, bP, u, v, w, x, y, bQ, bR, bS, bT, bU, bV, z, bW, bX int32
	var bY int32
	A = 0
	av = m.G1
	if av == 2 {
		goto m
	}
	f = l0
	c = l1
	o = A
	W = A
	p = A
n:
	aF = m.G1
	if aF == 2 {
		goto o
	}
	k = A
p:
	aM = m.G1
	if aM != 0 {
		goto q
	}
	l = base.B2i32(f == 0)
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	K = o
	B = l
	h = p
t:
	aP = m.G1
	if aP == 0 {
		goto u
	}
	N = K
v:
	aQ = m.G1
	Z = 0
	if base.B2i32(aQ == Z)|base.B2i32(k == Z) != 0 {
		goto w
	}
x:
	aS = m.G1
	if aS == 0 {
		goto y
	}
	aa = N
z:
	aT = m.G1
	if aT == 0 {
		goto A
	}
	q = aa
	D = B
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
	Q = D
D:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto E
	}
	au = c
F:
	e = au
	g = Q
a:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	t = q
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
J:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
c:
	bM = m.G1
	if bM == 0 {
		goto L
	}
	G = e
	H = t
	I = g
	J = h
g:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = aA
	c = aE
	o = aB
	W = aC
	p = aD
	goto n
b:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = y
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	m.StepsLeft = b
	return 0
o:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	k = aL
	goto p
q:
	l = W
	goto r
s:
	if l != 0 {
		G = c
		H = o
		I = l
		J = p
		goto g
	}
	if f&3 != 0 {
		G = c
		H = o
		I = l
		J = p
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO&31 != 12 {
		G = c
		H = o
		I = l
		J = p
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+16)))
	Y = X & -2
	K = Y
	B = Y
	h = X
	goto t
u:
	C = K
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 18079884 {
		aa = C
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if L != 0 {
		C = L
		goto P
	}
	N = L
	goto v
w:
	m.StepsLeft = b - 1
	Fn4012(m, B, 18079884)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		u = c
		v = N
		w = B
		x = h
		y = 0
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ab = f + 20
	if h&1 == 0 {
		goto Q
	}
	O = ab
R:
	aV = *(*int32)(unsafe.Add(a, uint32(O+8)))
	q = O
	D = base.B2i32(aV == 18079948)
	goto B
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(ab)))
	O = aU
	goto R
C:
	if D != 0 {
		e = c
		g = D
		goto a
	}
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	r = c + 4
d:
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E == 0 {
		goto S
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if aX&8220 != 0 {
		goto T
	}
	ae = E
U:
	i = ae
V:
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	if i != aZ {
		e = c
		g = i
		goto a
	}
	if c == 0 {
		e = c
		g = i
		goto a
	}
	if c&3 != 0 {
		e = c
		g = i
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a0&8 != 0 {
		e = c
		g = i
		goto a
	}
	Q = i
	goto D
k:
	switch c {
	case 0:
		r = 18723716
		goto d
	default:
	case 2:
		goto W
	case 6:
		goto X
	}
	if c&1 != 0 {
		goto Y
	}
	ac = 18725212
Z:
	r = ac
	goto d
X:
	r = 18723712
	goto d
W:
	r = 18723708
	goto d
Y:
	ac = 18723644
	goto Z
S:
	i = 0
	goto V
T:
	ad = E
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aY&8220 != 0 {
		ad = P
		goto aa
	}
	ae = P
	goto U
E:
	af = 0
	a2 = m.G1
	if a2 == 2 {
		goto ab
	}
	d = c
ac:
	a9 = m.G1
	if a9 == 2 {
		goto ad
	}
	R = af
ae:
	bg = m.G1
	if bg == 0 {
		goto af
	}
	F = af
ag:
	bh = m.G1
	if bh == 0 {
		goto ah
	}
ai:
	bn = m.G1
	an = 0
	if base.B2i32(bn == an)|base.B2i32(R == an) != 0 {
		goto aj
	}
	U = d
ak:
	bq = m.G1
	if bq == 0 {
		goto al
	}
	j = U
e:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(R == 1) != 0 {
		goto am
	}
	ap = j
an:
	bu = m.G1
	if bu == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	at = 1
	bF = m.G1
	if bF == at {
		u = c
		v = q
		w = Q
		x = h
		y = at
		goto b
	}
	au = V
	goto F
ab:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	d = a8
	goto ac
l:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ar
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + as
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aq
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + as
	V = 0
	goto h
ad:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	R = bf
	goto ae
af:
	ag = 0
	F = base.B2i32(d == ag) | base.B2i32(d&3 != ag)
	goto ag
ah:
	if F == 0 {
		goto ap
	}
	ah = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(ah)%32)&43 != 0 {
		goto aq
	}
	ai = 0
ar:
	if ai != 0 {
		goto f
	}
	S = d&1 | 20
as:
	if uint32(S) < 4 {
		goto i
	}
	if S == 26 {
		goto at
	}
	if F != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T&31 != 26 {
		goto f
	}
	if T&127002 == 53274 {
		goto f
	}
	if T&131072 != 0 {
		goto au
	}
	al = 1610612736
av:
	am = al
aw:
	if am&67633151 != 0 {
		j = d
		goto e
	}
i:
	bl = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	if bl != bm {
		j = d
		goto e
	}
	goto ai
ax:
	if s&131072 != 0 {
		j = d
		goto e
	}
	goto i
f:
	bk = *(*int32)(unsafe.Add(a, uint32(d+8)))
	am = bk
	goto aw
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bi & 31
	goto as
aq:
	ai = base.B2i32(uint32(ah) <= 5)
	goto ar
at:
	if F != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&127007 == 53274 {
		goto ax
	}
	if s&31 != 26 {
		goto j
	}
	if s&127002 == 53274 {
		goto j
	}
	if s&131072 != 0 {
		goto ay
	}
	aj = 1610612736
az:
	ak = aj
aA:
	if ak&67633151 == 0 {
		goto i
	}
	j = d
	goto e
j:
	bj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ak = bj
	goto aA
ay:
	aj = 1879048193
	goto az
au:
	al = 1879048193
	goto av
aj:
	m.StepsLeft = b - 1
	bo = Fn7519(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		aq = d
		ar = 0
		goto l
	}
	U = bo
	goto ak
al:
	V = U
	goto h
am:
	m.StepsLeft = b - 1
	bs = Fn7565(m, j)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bt = m.G1
	if bt == ao {
		aq = j
		ar = ao
		goto l
	}
	ap = bs
	goto an
ao:
	V = ap
	goto h
G:
	m.StepsLeft = b - 1
	bH = Fn7493(m, q, e)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		u = e
		v = q
		w = g
		x = h
		y = 2
		goto b
	}
	t = bH
	goto H
I:
	if t != 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn4460(m, f, e)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		u = e
		v = t
		w = g
		x = h
		y = 3
		goto b
	}
	goto c
L:
	m.StepsLeft = b
	return t
M:
	m.StepsLeft = b - 1
	Fn4013(m, f, 16796388)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		u = G
		v = H
		w = I
		x = J
		y = 4
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai, D, c, J, K, d int32
	var aj, ak, al, am, an, ao, ap, e, aq, L, E, h, i, j, ar, x int32
	var y, k, as, N, at, O, au, av, aw, P, z, ax, Q, R, F, l int32
	var n, ay, A, G, H, az, S, aA, aB, T, aC, U, aD, V, B, C int32
	var aE, aF, aG, aH, aI, o, f, p, q, aJ, aK, aL, W, I, X, Y int32
	var aM, aN, aO, r, s, t, u, v, aP, aQ, aR, aS, aT, aU, w, aV int32
	var aW, aX int32
	_ = aF
	Z = m.G1
	if Z == 2 {
		goto c
	}
	D = l0
	c = l1
	J = l2
	K = l3
	d = l4
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	e = 0
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	h = D
	i = J
	j = K
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	y = h
	k = i
j:
	as = m.G1
	if k != 0 {
		goto k
	}
	N = 1
l:
	if N != 0 {
		goto m
	}
	z = y
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	F = z
	l = k
	n = d
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	H = F
r:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	T = H
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	B = T
	C = c
x:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
	o = B
	f = C
	p = l
	q = n
b:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	W = o
	I = f
	X = p
	Y = q
E:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	aO = m.G1
	if aO == 0 {
		goto H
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
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = ae
	c = af
	J = ag
	K = ah
	d = ai
	goto d
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = v
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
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
	e = ap
	goto f
g:
	L = m.G0
	E = L - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	h = base.B2i32(c == 0)
	i = L
	j = E
	goto h
i:
	if h != 0 {
		o = h
		f = c
		p = i
		q = d
		goto b
	}
	if c&3 != 0 {
		o = h
		f = c
		p = i
		q = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&2048 != 0 {
		o = x
		f = c
		p = i
		q = d
		goto b
	}
	y = x
	k = base.B2i32(x&16415 != 16389)
	goto j
k:
	N = as
	goto l
m:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(e == O) != 0 {
		goto I
	}
J:
	av = m.G1
	if av != 0 {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aw
L:
	z = P
	goto n
I:
	m.StepsLeft = b - 1
	Fn7557(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		r = y
		s = c
		t = k
		u = d
		v = 0
		goto a
	}
	goto J
K:
	P = y
	goto L
o:
	if z&31 != 12 {
		W = z
		I = c
		X = k
		Y = d
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = Q & -2
	F = R
	l = R
	n = Q
	goto p
q:
	A = F
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 18079884 {
		T = A
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if G != 0 {
		A = G
		goto M
	}
	H = G
	goto r
s:
	m.StepsLeft = b - 1
	Fn4012(m, l, 18079884)
	a = m.M
	b = m.StepsLeft
	S = 1
	aA = m.G1
	if aA == S {
		r = H
		s = c
		t = l
		u = n
		v = S
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	U = c + 20
	if n&1 == 0 {
		goto N
	}
	V = U
O:
	B = j + 12
	C = V
	goto x
N:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aD
	goto O
y:
	m.StepsLeft = b - 1
	aF = Fn7495(m, C, B)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		r = B
		s = C
		t = l
		u = n
		v = 2
		goto a
	}
	goto z
A:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.G0 = j + 16
	m.StepsLeft = b
	return aI
B:
	m.StepsLeft = b - 1
	Fn4096(m, f)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		r = o
		s = f
		t = p
		u = q
		v = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn4013(m, I, 16796388)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		r = W
		s = I
		t = X
		u = Y
		v = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7522(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, bF, c, W, X int32
	var z, Y, Z, bG, bH, bI, bJ, bK, bL, bM, n, bN, A, bO, bP, B int32
	var C, D, aa, d, E, ab, bQ, F, g, ac, j, bR, bS, ad, ae, o int32
	var G, bT, af, H, bU, ag, bV, bW, k, bX, ah, p, I, bY, ai, aj int32
	var q, r, bZ, ak, b0, b1, al, b2, am, s, b3, an, ao, b4, b5, J int32
	var b6, b7, ap, b8, t, K, L, b9, ca, cb, N, cc, cd, aq, ce, ar int32
	var as, at, au, av, aw, u, cf, O, P, Q, R, S, cg, ch, ci, cj int32
	var ck, cl, l, cm, cn, co int32
	var ax, ay, az, aA, aB, aC, T, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, U, aT, aU, aV, e, cp, aW, cq, aX int64
	var cr, aY, cs, aZ, ct, a0, cu, a1, cv, V, a2, v, a3, a4, w, a5 int64
	var f, a6, a7, x, a8, a9, ba, bb, y, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	h = 0
	bv = m.G1
	if bv == 2 {
		goto j
	}
	c = l0
	W = h
	X = h
	z = h
	Y = h
	Z = h
k:
	bG = m.G1
	if bG == 2 {
		goto l
	}
	n = h
m:
	bN = m.G1
	if bN == 0 {
		goto n
	}
	F = W
	g = X
	ac = Y
	j = Z
o:
	bR = m.G1
	if bR == 0 {
		goto p
	}
	o = F
	G = ac
q:
	bT = m.G1
	if o != 0 {
		goto r
	}
	af = 1
s:
	H = 0
	bU = m.G1
	if base.B2i32(bU == H)|base.B2i32(n == H) != 0 {
		goto t
	}
	ag = H
u:
	if ag != 0 {
		goto v
	}
	k = G
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	p = o
	I = z
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	q = p
	r = I
A:
	bZ = m.G1
	if r != 0 {
		goto B
	}
	ak = 1
C:
	if ak != 0 {
		goto D
	}
	s = q
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	t = s
	K = r
	L = j
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	N = t
I:
	cc = m.G1
	if cc == 0 {
		goto J
	}
K:
	aq = N
L:
	ce = m.G1
	if ce == 0 {
		goto M
	}
	aw = g
N:
	u = aw
a:
	cf = m.G1
	if cf == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bA
	W = bF
	X = bB
	z = bC
	Y = bE
	Z = bD
	goto k
b:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = S
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Q
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
	m.StepsLeft = b
	return 0
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	n = bM
	goto m
n:
	A = c + 16
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bO&32 != 0 {
		goto P
	}
	B = A
Q:
	C = c + 12
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ax = *(*int64)(unsafe.Add(a, _consts[73]))
	ay = ax ^ 7816392313619706465
	az = ax ^ 8317987319222330741
	aa = D & -8
	d = B + aa
	aA = *(*int64)(unsafe.Add(a, _consts[74]))
	aB = aA ^ 8387220255154660723
	aC = aA ^ 7237128888997146477
	if aa != 0 {
		goto R
	}
	U = aC
	aT = ay
	aU = az
	aV = aB
S:
	e = base.I64_extend_i32_u(D) << 56
	switch D&7 - 1 {
	case 0:
		a1 = e
		goto c
	case 1:
		a0 = e
		goto d
	case 2:
		aZ = e
		goto e
	case 3:
		aY = e
		goto f
	case 4:
		aX = e
		goto g
	case 5:
		aW = e
		goto h
	case 6:
		goto T
	default:
		V = e
	}
U:
	a2 = V ^ aV
	v = 16
	a3 = aT + a2
	a4 = base.I64_rotl(a2, v) ^ a3
	w = 21
	a5 = U + aU
	f = 32
	a6 = a4 + base.I64_rotl(a5, f)
	a7 = base.I64_rotl(a4, w) ^ a6
	x = 13
	a8 = a5 ^ base.I64_rotl(U, x)
	a9 = a3 + a8
	ba = base.I64_rotl(a9, f) ^ 255 + a7
	bb = base.I64_rotl(a7, v) ^ ba
	y = 17
	bc = a9 ^ base.I64_rotl(a8, y)
	bd = bc + (V ^ a6)
	be = base.I64_rotl(bd, f) + bb
	bf = base.I64_rotl(bb, w) ^ be
	bg = bd ^ base.I64_rotl(bc, x)
	bh = bg + ba
	bi = base.I64_rotl(bh, f) + bf
	bj = base.I64_rotl(bf, v) ^ bi
	bk = base.I64_rotl(bg, y) ^ bh
	bl = bk + be
	bm = base.I64_rotl(bl, f) + bj
	bn = base.I64_rotl(bj, w) ^ bm
	bo = base.I64_rotl(bk, x) ^ bl
	bp = bo + bi
	bq = base.I64_rotl(bp, f) + bn
	br = base.I64_rotl(bo, y) ^ bp
	bs = base.I64_rotl(br, x) ^ (br + bm)
	bt = bs + bq
	bu = base.I64_rotl(base.I64_rotl(bn, v)^bq, w) ^ base.I64_rotl(bs, y) ^ base.I64_rotl(bt, f) ^ bt
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	F = base.B2i32(bQ == 0)
	g = base.I32_wrap_i64(int64(uint64(bu)>>(uint(f)%64))^bu) & 2147483647
	ac = C
	j = A
	goto o
P:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	B = bP
	goto Q
R:
	E = B
	T = aC
	aD = ay
	aE = az
	aF = aB
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int64)(unsafe.Add(a, uint32(E)))
	aH = aG ^ aF
	aI = aH + aD
	aJ = T + aE
	aK = aJ ^ base.I64_rotl(T, int64(13))
	aL = aI + aK
	aM = aL ^ base.I64_rotl(aK, int64(17))
	aN = base.I64_rotl(aH, int64(16)) ^ aI
	aO = 32
	aP = aN + base.I64_rotl(aJ, aO)
	aQ = base.I64_rotl(aN, int64(21)) ^ aP
	aR = base.I64_rotl(aL, aO)
	aS = aG ^ aP
	ab = E + 8
	if ab != d {
		E = ab
		T = aM
		aD = aR
		aE = aS
		aF = aQ
		goto V
	}
	U = aM
	aT = aR
	aU = aS
	aV = aQ
	goto S
c:
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	V = a1 | cv
	goto U
d:
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	a1 = cu<<8 | a0
	goto c
e:
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	a0 = ct<<16 | aZ
	goto d
f:
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	aZ = cs<<24 | aY
	goto e
g:
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aY = cr<<32 | aX
	goto f
h:
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aX = cq<<40 | aW
	goto g
T:
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aW = cp<<48 | e
	goto h
p:
	if F != 0 {
		u = g
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = 127
	ae = int32(uint32(bS)>>22) & ad
	o = base.B2i32(ae != ad)
	G = ae
	goto q
r:
	af = bT
	goto s
t:
	ag = af
	goto u
v:
	m.StepsLeft = b - 1
	bV = Fn3561(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		O = o
		P = z
		Q = G
		R = j
		S = 0
		goto b
	}
	k = bV
	goto w
x:
	if k == 0 {
		u = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ah & 3145728
	I = ah
	goto y
z:
	if p != 0 {
		aq = p
		goto L
	}
	ai = 127
	aj = int32(uint32(I)>>22) & ai
	q = aj
	r = base.B2i32(aj != ai)
	goto A
B:
	ak = bZ
	goto C
D:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 1) != 0 {
		goto W
	}
	am = q
X:
	s = am
	goto E
W:
	m.StepsLeft = b - 1
	b1 = Fn3561(m, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	b2 = m.G1
	if b2 == al {
		O = q
		P = r
		Q = k
		R = j
		S = al
		goto b
	}
	am = b1
	goto X
F:
	an = 0
	if s < an {
		J = an
		goto i
	}
	ao = s & 16777215
	b4 = *(*int32)(unsafe.Add(a, _consts[47]))
	if b4 <= ao {
		J = 0
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[48])))
	J = b5
i:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b6&32 != 0 {
		goto Y
	}
	ap = j
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	t = J
	K = b8
	L = ap
	goto G
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = b7
	goto Z
H:
	m.StepsLeft = b - 1
	ca = Fn7533(m, L, K, t)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		O = t
		P = K
		Q = k
		R = L
		S = 2
		goto b
	}
	N = ca
	goto I
J:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cd&-3145729 | N
	goto K
M:
	if aq == 1048576 {
		u = g
		goto a
	}
	ar = k*1520566272 | int32(uint32(k*-862048943)>>15) ^ g
	as = int32(uint32(ar*461845907)>>21) | ar*967612416
	at = 16
	au = (int32(uint32(as)>>(uint(at)%32)) ^ as) * -2048144789
	av = (int32(uint32(au)>>13) ^ au) * -1028477387
	aw = int32(uint32(av)>>(uint(at)%32)) ^ av | -2147483648
	goto N
O:
	m.StepsLeft = b
	return u
}
func Fn7578(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ao, ap, aq, ar, as, g, at, au, av, aw, ax, ay, c, L, N int32
	var l, n, o, az, aA, aB, aC, aD, aE, aF, p, aG, O, r, d, aH int32
	var s, aI, P, Q, R, A, B, aJ, S, aK, h, i, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, q, aT, aU, aV, aW, aX, aY, aZ, T, a0, a1, a2 int32
	var C, a3, U, V, a4, a5, a6, a7, a8, a9, ba, W, bb, bc, bd, be int32
	var bf, X, bg, bh, Y, bi, bj, bk, bl, bm, bn, bo, e, bp, bq, br int32
	var bs, bt, bu, bv, D, bw, E, bx, by, Z, aa, ab, F, bz, ac, bA int32
	var bB, bC, ad, bD, bE, ae, bF, bG, bH, bI, bJ, af, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, ag, ah, j, bS, G, bT, bU, bV, ai, H, aj, I int32
	var bW, ak, al, J, t, bX, am, bY, bZ, b0, an, K, b1, b2, b3, u int32
	var v, w, x, y, z, b4, b5, b6, b7, b8, b9, k, ca, cb, cc int32
	f = 0
	ao = m.G1
	if ao == 2 {
		goto j
	}
	c = l0
	L = f
	N = f
	l = f
	n = f
	o = f
k:
	az = m.G1
	if az == 2 {
		goto l
	}
	p = f
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	r = L
	d = N
o:
	aH = m.G1
	if aH == 0 {
		goto p
	}
	s = r
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	A = s
	B = d
s:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(p == S) != 0 {
		goto t
	}
u:
	h = A
	i = B
c:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
w:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(p == 2) != 0 {
		goto x
	}
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	ag = i
A:
	ah = h
	j = ag
B:
	bS = m.G1
	if bS != 0 {
		goto C
	}
	G = base.B2i32(j&8192 == 0)
D:
	bT = m.G1
	if bT == 0 {
		goto E
	}
	ai = G
	H = l
	aj = n
	I = o
F:
	bW = m.G1
	if bW == 0 {
		goto G
	}
	J = ai
	t = j
H:
	bX = m.G1
	if J != 0 {
		goto I
	}
	am = 1
J:
	if am != 0 {
		goto K
	}
	K = t
L:
	b1 = m.G1
	if b1 == 0 {
		goto M
	}
f:
	b3 = m.G1
	if b3 == 0 {
		goto N
	}
d:
	m.StepsLeft = b
	return
j:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = at
	L = au
	N = ay
	l = ax
	n = av
	o = aw
	goto k
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = z
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 24
	m.StepsLeft = b
	return
l:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	p = aF
	goto m
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	r = base.B2i32(O&542720 == 0)
	d = O
	goto o
p:
	if r != 0 {
		ah = r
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
	P = c & 3
	if P != 0 {
		h = P
		i = d
		goto c
	}
	Q = base.B2i32(d&16415 != 16389)
	if d&16415 != 16389 {
		h = Q
		i = d
		goto c
	}
	R = d & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	A = Q
	B = R
	goto s
t:
	m.StepsLeft = b - 1
	Fn4098(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		u = A
		v = B
		w = l
		x = n
		y = o
		z = 0
		goto a
	}
	goto u
v:
	aM = m.G1
	if aM == 2 {
		goto O
	}
	q = c
P:
	aT = m.G1
	if aT == 2 {
		goto Q
	}
	T = 0
R:
	a0 = m.G1
	if a0 == 0 {
		goto S
	}
	C = q
T:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(T == U) != 0 {
		goto U
	}
V:
	a5 = m.G1
	if a5 == 0 {
		goto W
	}
b:
	X = 1
	bg = m.G1
	if bg == X {
		u = h
		v = i
		w = l
		x = n
		y = o
		z = X
		goto a
	}
	goto w
O:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	q = aS
	goto P
X:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + W
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + W
	goto b
Q:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	T = aZ
	goto R
S:
	if q == 0 {
		goto b
	}
	if q&3 != 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if a1&8 == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[75]))
	C = a2
	goto T
U:
	V = 0
	m.StepsLeft = b - 1
	Fn3986(m, C, 16901031, V)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto X
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Y = 0
	bi = m.G1
	if bi == 2 {
		goto Y
	}
	e = c
Z:
	bp = m.G1
	if bp == 2 {
		goto aa
	}
	D = Y
ab:
	bw = m.G1
	if bw != 0 {
		goto ac
	}
	E = base.B2i32(e == 0)
ad:
	bx = m.G1
	by = m.G1
	if by != 0 {
		goto ae
	}
	if E != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z&2048 != 0 {
		goto e
	}
	aa = base.B2i32(Z&16415 != 16389)
af:
	if aa != 0 {
		goto ag
	}
	ab = 1
ah:
	F = 0
	bz = m.G1
	if base.B2i32(bz == F)|base.B2i32(D == F) != 0 {
		goto ai
	}
	ac = F
aj:
	if ac != 0 {
		goto ak
	}
al:
	bB = m.G1
	if bB == 0 {
		goto g
	}
e:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(D == 1) != 0 {
		goto am
	}
an:
	bE = m.G1
	if bE == 0 {
		goto ao
	}
g:
	bP = m.G1
	if bP == 1 {
		u = h
		v = i
		w = l
		x = n
		y = o
		z = 2
		goto a
	}
	goto y
Y:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	e = bo
	goto Z
h:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ae
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + af
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = e
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + af
	goto g
aa:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	D = bv
	goto ab
ac:
	E = Y
	goto ad
ae:
	aa = E
	goto af
ag:
	ab = bx
	goto ah
ai:
	ac = ab
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn7557(m, e)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ae = 0
		goto h
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn4096(m, e)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bD = m.G1
	if bD == ad {
		ae = ad
		goto h
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = bR
	goto A
C:
	G = ah
	goto D
E:
	if G != 0 {
		goto d
	}
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	if j&1073745920 != 0 {
		goto d
	}
i:
	bU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ai = 1
	H = base.B2i32(uint32(j&532676608) < 12582912)
	aj = bU
	I = bV
	goto F
G:
	if H != 0 {
		goto f
	}
	ak = 127
	al = int32(uint32(j)>>22) & ak
	J = base.B2i32(al != ak)
	t = al
	goto H
I:
	am = bX
	goto J
K:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(p == 3) != 0 {
		goto ap
	}
	an = t
aq:
	K = an
	goto L
ap:
	m.StepsLeft = b - 1
	bZ = Fn3561(m, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		u = J
		v = t
		w = H
		x = aj
		y = I
		z = 3
		goto a
	}
	an = bZ
	goto aq
M:
	if K < 0 {
		goto ar
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[47]))
	if !(b2 <= K&16777215) {
	}
ar:
	goto f
N:
	m.StepsLeft = b - 1
	Fn4608(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	goto d
}
func Fn7659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aj, ak, al, am, an, i, ao, ap, aq, ar, as, w, d, e, F int32
	var G, at, au, av, aw, ax, ay, az, g, aA, N, O, aB, aC, aD, aE int32
	var aF, P, aG, aH, x, Q, aI, H, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var R, aR, aS, I, aT, S, aU, aV, J, aW, aX, aY, aZ, a0, a1, T int32
	var a2, a3, a4, U, a5, c, a6, V, y, j, a7, W, z, a8, a9, X int32
	var ba, k, bb, bc, A, bd, be, bf, B, bg, C, bh, K, f, D, bi int32
	var bj, bk, h, bl, bm, bn, Y, bo, Z, l, aa, bp, n, bq, L, br int32
	var ab, ac, bs, ad, ae, af, ag, o, p, bt, ah, ai, bu, q, r, s int32
	var t, u, bv, bw, bx, by, bz, bA, v, bB, bC, bD int32
	E = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	w = l0
	d = l1
	e = l2
	F = E
	G = E
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	g = E
h:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(g == N) != 0 {
		goto i
	}
	c = w
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	y = F
	j = G
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	z = y
n:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	k = z
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	A = j
r:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	B = A
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	f = d
	D = k
v:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
	h = D
x:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 4) != 0 {
		goto y
	}
	Y = c
z:
	bo = m.G1
	if bo == 0 {
		goto A
	}
	l = f
	aa = h
B:
	bp = m.G1
	if bp == 0 {
		goto C
	}
	af = l
	ag = aa
D:
	o = af
	p = ag
b:
	bt = m.G1
	if bt != 0 {
		goto E
	}
	ah = o - e
F:
	ai = ah
G:
	bu = m.G1
	if bu == 0 {
		goto H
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
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = ao
	d = as
	e = ap
	F = aq
	G = ar
	goto f
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = u
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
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
	g = az
	goto h
i:
	O = 0
	aB = m.G1
	if aB == 2 {
		goto I
	}
	x = w
	Q = O
J:
	aI = m.G1
	if aI != 0 {
		goto K
	}
	H = 0
L:
	aJ = m.G1
	aK = m.G1
	if aK == 2 {
		goto M
	}
	R = O
N:
	if base.B2i32(aJ == 0)|base.B2i32(R == 0) != 0 {
		goto O
	}
	I = x
P:
	aT = m.G1
	if aT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		q = w
		r = d
		s = F
		t = G
		u = 0
		goto a
	}
	c = U
	goto j
R:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(T))) = x
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = H
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	U = 0
	goto c
I:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	aH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	x = aG
	Q = aH
	goto J
K:
	H = Q
	goto L
M:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	R = aQ
	goto N
O:
	m.StepsLeft = b - 1
	aR = Fn3561(m, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto R
	}
	I = aR
	goto P
Q:
	if I < 0 {
		J = H
		goto d
	}
	S = I & 16777215
	aU = *(*int32)(unsafe.Add(a, _consts[47]))
	if aU <= S {
		J = 0
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[48])))
	J = aV
d:
	U = J
	goto c
k:
	V = *(*int32)(unsafe.Add(a, uint32(c+12)))
	y = base.B2i32(V < 2)
	j = V
	goto l
m:
	if y != 0 {
		l = d
		aa = y
		goto B
	}
	W = d - e
	if W < j {
		ai = W
		goto G
	}
	z = d - j
	goto n
o:
	m.StepsLeft = b - 1
	a9 = Fn7102(m, c, e, z, d)
	a = m.M
	b = m.StepsLeft
	X = 1
	ba = m.G1
	if ba == X {
		q = c
		r = d
		s = z
		t = j
		u = X
		goto a
	}
	k = a9
	goto p
q:
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = bc
	goto r
s:
	m.StepsLeft = b - 1
	be = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, k, d, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		q = c
		r = d
		s = k
		t = A
		u = 2
		goto a
	}
	B = be
	goto t
u:
	if B != 0 {
		goto S
	}
	C = d
T:
	bh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	K = C - bh
	if uint32(K) < uint32(e) {
		o = C
		p = K
		goto b
	}
	f = C
	D = K
	goto v
S:
	C = k
	goto T
w:
	m.StepsLeft = b - 1
	bj = Fn7102(m, c, e, D, f)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		q = c
		r = f
		s = D
		t = B
		u = 3
		goto a
	}
	h = bj
	goto x
y:
	m.StepsLeft = b - 1
	bm = Fn3603(m, h, f, 0, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		q = c
		r = f
		s = h
		t = B
		u = 4
		goto a
	}
	Y = bm
	goto z
A:
	if Y == 13 {
		goto U
	}
	Z = f
V:
	o = Z
	p = h
	goto b
U:
	Z = h
	goto V
C:
	n = l - 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	L = bq - 10
	switch L {
	case 0:
		goto W
	default:
		o = l
		p = L
		goto b
	case 3:
		ae = L
	}
X:
	af = n
	ag = ae
	goto D
W:
	br = base.B2i32(uint32(n) <= uint32(e))
	if uint32(n) <= uint32(e) {
		ae = br
		goto X
	}
	ab = l - 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bs = base.B2i32(ac == 13)
	if ac == 13 {
		goto Y
	}
	ad = n
Z:
	o = ad
	p = bs
	goto b
Y:
	ad = ab
	goto Z
E:
	ah = p
	goto F
H:
	m.StepsLeft = b
	return ai
}
func Fn7871(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aJ, aK, aL, aM, aN, f, aO, aP, aQ, aR, aS, aT, d, J, Z int32
	var q, aa, k, aU, aV, aW, aX, aY, aZ, a0, l, a1, ab, ac, K, n int32
	var a2, ad, a3, a4, a5, a6, a7, a8, a9, ae, ba, bb, L, bc, N, bd int32
	var O, be, af, P, ag, bf, bg, Q, r, R, bh, bi, ah, ai, bj, bk int32
	var bl, bm, bn, bo, bp, S, bq, c, br, s, bs, t, bt, aj, u, v int32
	var w, bu, T, bv, bw, o, bx, ak, al, am, U, an, ao, ap, aq, ar int32
	var g, as, at, au, p, V, x, y, by, av, z, bz, aw, bA, bB, h int32
	var bC, ax, ay, W, X, bD, bE, bF, A, bG, az, Y, aA, aB, aC, aD int32
	var aE, i, aF, aG, aH, aI, bH, B, C, D, E, F, G, bI, bJ, bK int32
	var bL, bM, bN, j, bO, bP, bQ int32
	var H, I int64
	e = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	d = l0
	J = e
	Z = e
	q = e
	aa = e
	k = e
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	l = e
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	K = Z
	n = aa
l:
	a2 = m.G1
	ad = 0
	if base.B2i32(a2 == ad)|base.B2i32(l == ad) != 0 {
		goto m
	}
	c = K
n:
	br = m.G1
	if br != 0 {
		goto o
	}
	s = base.B2i32(126 < uint32(c-1))
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	u = s
	v = q
	w = k
r:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	o = d
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	p = o
	V = u
	x = v
	y = w
d:
	by = m.G1
	if by == 0 {
		goto v
	}
	z = V
w:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	h = p
y:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	W = z
	X = x
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
	A = X
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
E:
	aI = h
F:
	bH = m.G1
	if bH == 0 {
		goto G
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
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = aO
	J = aP
	Z = aT
	q = aQ
	aa = aR
	k = aS
	goto h
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = G
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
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
	l = a0
	goto j
k:
	ab = m.G0
	ac = ab - 16
	m.G0 = ac
	K = ab
	n = ac
	goto l
m:
	a3 = m.G1
	if a3 == 2 {
		goto H
	}
	ae = 0
I:
	ba = m.G1
	if ba == 0 {
		goto J
	}
K:
	bi = m.G1
	ah = 0
	if base.B2i32(bi == ah)|base.B2i32(ae == ah) != 0 {
		goto L
	}
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bq = m.G1
	if bq == 1 {
		B = d
		C = J
		D = K
		E = q
		F = k
		G = 0
		goto b
	}
	c = S
	goto n
O:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ai
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	S = 0
	goto c
H:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ae = a9
	goto I
J:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if bb&32 == 0 {
		goto P
	}
	O = d
Q:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if be&1 != 0 {
		goto R
	}
	af = 96
S:
	P = *(*int32)(unsafe.Add(a, uint32(af+O)))
	if P == 2 {
		goto a
	}
	ag = P + 20
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if bf&1 == 0 {
		goto T
	}
	Q = ag
U:
	if Q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	if r == 0 {
		goto a
	}
	if r&3 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R&31 != 7 {
		goto a
	}
	if R&8192 != 0 {
		goto V
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r+12)))
	S = bh
	goto c
a:
	goto K
P:
	L = d
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if bc&8223 != 8194 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn6049(m, L)
	a = m.M
	b = m.StepsLeft
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(N+94))))
	if bd&32 == 0 {
		L = N
		goto W
	}
	O = N
	goto Q
R:
	af = 104
	goto S
T:
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	Q = bg
	goto U
V:
	S = int32(uint32(R)>>15) & 127
	goto c
L:
	ai = 0
	m.StepsLeft = b - 1
	Fn4006(m, 16805221, ai)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	s = J
	goto p
q:
	if s != 0 {
		p = d
		V = s
		x = q
		y = k
		goto d
	}
	t = c<<2 + 16
	bt = base.B2i32(base.B2i32(uint32(t) < 513) == 0)
	if base.B2i32(uint32(t) < 513) == 0 {
		p = d
		V = t
		x = bt
		y = k
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aj
	u = t
	v = aj
	w = c<<13 | 9
	goto r
s:
	T = 1
	m.StepsLeft = b - 1
	bv = Fn4452(m, v, d, w, 1073741824, T, u)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == T {
		B = d
		C = u
		D = c
		E = v
		F = w
		G = T
		goto b
	}
	o = bv
	goto t
u:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(o+12))) = ak
	al = o + 16
	if c == ak {
		goto e
	}
	am = c & 7
	if am == 0 {
		goto X
	}
	U = al
	an = am
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 2
	ao = U + 4
	ap = an - 1
	if ap != 0 {
		U = ao
		an = ap
		goto Y
	}
	aq = ao
	ar = c & -8
Z:
	if uint32(c) < 8 {
		goto e
	}
	g = aq
	as = ar
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 8589934594
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	*(*int64)(unsafe.Add(a, uint32(g+24))) = H
	*(*int64)(unsafe.Add(a, uint32(g+16))) = H
	at = 8
	*(*int64)(unsafe.Add(a, uint32(g+at))) = H
	au = as - at
	if au != 0 {
		g = g + 32
		as = au
		goto aa
	}
e:
	aI = o
	goto F
X:
	aq = al
	ar = c
	goto Z
v:
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = av
	z = av
	goto w
x:
	aw = 1
	m.StepsLeft = b - 1
	bA = Fn4452(m, z, p, 9, 1073741824, aw, 24)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == aw {
		B = p
		C = z
		D = c
		E = x
		F = y
		G = 2
		goto b
	}
	h = bA
	goto y
z:
	ax = h + 20
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = h + 12
	*(*int64)(unsafe.Add(a, uint32(ay))) = 0
	W = ax
	X = ay
	goto A
B:
	m.StepsLeft = b - 1
	bE = Fn4530(m, c, 4)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		B = h
		C = W
		D = c
		E = X
		F = y
		G = 3
		goto b
	}
	A = bE
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	if c == 0 {
		goto f
	}
	az = c & 7
	if az == 0 {
		goto ab
	}
	Y = A
	aA = az
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 2
	aB = Y + 4
	aC = aA - 1
	if aC != 0 {
		Y = aB
		aA = aC
		goto ac
	}
	aD = aB
	aE = c & -8
ad:
	if uint32(c) < 8 {
		goto f
	}
	i = aD
	aF = aE
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 8589934594
	*(*int64)(unsafe.Add(a, uint32(i))) = I
	*(*int64)(unsafe.Add(a, uint32(i+24))) = I
	*(*int64)(unsafe.Add(a, uint32(i+16))) = I
	aG = 8
	*(*int64)(unsafe.Add(a, uint32(i+aG))) = I
	aH = aF - aG
	if aH != 0 {
		i = i + 32
		aF = aH
		goto ae
	}
f:
	*(*int32)(unsafe.Add(a, uint32(h+16))) = c
	goto E
ab:
	aD = A
	aE = c
	goto ad
G:
	m.G0 = n + 16
	m.StepsLeft = b
	return aI
}
func Fn7919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, R, S, T, U, V, j, W, X, Y, Z, aa, n, o, w, p int32
	var E, ab, ac, ad, ae, af, ag, ah, e, ai, aj, F, f, ak, G, H int32
	var al, am, an, ao, ap, q, aq, ar, as, at, r, x, y, I, au, av int32
	var aw, ax, ay, az, aA, J, aB, aC, z, aD, K, aE, aF, L, aG, aH int32
	var aI, aJ, aK, aL, aM, s, aN, aO, aP, N, aQ, c, aR, t, aS, O int32
	var aT, A, B, aU, P, aV, k, aW, aX, aY, C, aZ, Q, u, a0, a1 int32
	var a2, d, a3, v, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, g int32
	var h, i, bf, bg, bh, bi, bj, bk, l, bl, bm, bn int32
	D = 0
	R = m.G1
	if R == 2 {
		goto f
	}
	n = l0
	o = l1
	w = l2
	p = l3
	E = D
g:
	ab = m.G1
	if ab == 2 {
		goto h
	}
	e = D
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	f = E
k:
	ak = m.G1
	G = 0
	if base.B2i32(ak == G)|base.B2i32(e == G) != 0 {
		goto l
	}
	c = p
m:
	aR = m.G1
	if aR != 0 {
		goto n
	}
	t = base.B2i32(c == 0)
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	B = t
q:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	k = B
b:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	C = k
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	u = C
w:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	d = c
y:
	a3 = m.G1
	if a3 != 0 {
		goto z
	}
	v = base.B2i32(d&1 == 0)
A:
	a4 = m.G1
	if a4 == 0 {
		goto B
	}
C:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	a8 = m.G1
	if a8 == 0 {
		goto F
	}
G:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
I:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
K:
	bd = m.G1
	if bd == 0 {
		goto L
	}
c:
	be = m.G1
	if be == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n = W
	o = aa
	w = X
	p = Y
	E = Z
	goto g
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = i
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	m.StepsLeft = b
	return 0
h:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	e = ah
	goto i
j:
	aj = m.G0
	F = aj - 16
	m.G0 = F
	f = F
	goto k
l:
	H = 0
	al = m.G1
	if al == 2 {
		goto N
	}
	r = o
	x = w
	y = p
	I = H
O:
	au = m.G1
	if au == 2 {
		goto P
	}
	J = H
Q:
	aB = m.G1
	if aB == 0 {
		goto R
	}
	z = I
S:
	aD = m.G1
	K = 0
	if base.B2i32(aD == K)|base.B2i32(J == K) != 0 {
		goto T
	}
	L = r
U:
	aG = m.G1
	if aG == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = m.G1
	if aQ == 1 {
		g = o
		h = p
		i = 0
		goto a
	}
	c = N
	goto m
N:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	at = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = aq
	x = ar
	y = as
	I = at
	goto O
W:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = z
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	N = 0
	goto d
P:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	J = aA
	goto Q
R:
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	z = aC
	goto S
T:
	m.StepsLeft = b - 1
	aE = Fn7520(m, z, r, x, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto W
	}
	L = aE
	goto U
V:
	N = L
	goto d
n:
	t = o
	goto o
p:
	if t != 0 {
		k = t
		goto b
	}
	O = c & 3
	if O != 0 {
		k = O
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	A = aT & 8
	if A != 0 {
		k = A
		goto b
	}
	B = A
	goto q
r:
	m.StepsLeft = b - 1
	Fn8424(m, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aV = m.G1
	if aV == P {
		g = B
		h = c
		i = P
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	aX = Fn7519(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		g = k
		h = c
		i = 2
		goto a
	}
	C = aX
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n<<(uint(Q)%32) | 14
	u = f + Q | 1
	goto w
x:
	m.StepsLeft = b - 1
	a1 = Fn7506(m, 18690392, u, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		g = u
		h = c
		i = 3
		goto a
	}
	d = a1
	goto y
z:
	v = u
	goto A
B:
	if v != 0 {
		goto G
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d&-2))))
	if a5 == 14 {
		goto c
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn4006(m, 16846897, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		g = v
		h = d
		i = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if d == 0 {
		goto e
	}
	if d&2 != 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba&31 == 20 {
		goto c
	}
e:
	goto I
J:
	m.StepsLeft = b - 1
	Fn4006(m, 16846897, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = v
		h = d
		i = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = f + 16
	m.StepsLeft = b
	return n
}
func Fn8063(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ab, ac, ad, ae, af, h, ag, ah, ai, aj, ak, al, d, K, L int32
	var i, N, j, am, an, ao, ap, aq, ar, as, p, at, au, O, P, Q int32
	var q, f, e, av, c, aw, R, S, r, y, l, n, ax, s, z, A int32
	var ay, T, az, aA, U, aB, V, aC, B, aD, C, t, aE, D, aF, aG int32
	var aH, E, W, X, u, Y, Z, aa, aI, aJ, o, v, w, x, aK, aL int32
	var aM, F, G, H, I, J, aN, aO, aP, aQ, aR, aS, k, aT, aU, aV int32
	var aW, aX, aY int64
	_ = aF
	g = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	d = l0
	K = g
	L = g
	i = g
	N = g
	j = g
d:
	am = m.G1
	if am == 2 {
		goto e
	}
	p = g
f:
	at = m.G1
	if at == 0 {
		goto g
	}
	q = K
	f = L
	e = N
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	r = q
	y = f
	l = i
	n = j
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	A = y
l:
	ay = m.G1
	T = 0
	if base.B2i32(ay == T)|base.B2i32(p == T) != 0 {
		goto m
	}
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	U = A
p:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	C = r
	t = U
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	aH = m.G1
	if aH == 0 {
		goto u
	}
	X = C
v:
	u = X
	Y = t
	Z = l
	aa = n
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	o = u
	v = Y
	w = Z
	x = aa
a:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
	m.StepsLeft = b
	return
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	al = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d = ag
	K = ah
	L = ai
	i = al
	N = aj
	j = ak
	goto d
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = J
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = H
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	m.StepsLeft = b
	return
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
	O = au - 16
	m.G0 = O
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Q = 8
	aW = *(*int64)(unsafe.Add(a, uint32(P+Q)))
	aX = *(*int64)(unsafe.Add(a, uint32(d+Q)))
	q = P
	f = base.B2i32(aW == aX)
	e = O
	goto h
i:
	if f != 0 {
		u = q
		Y = f
		Z = i
		aa = j
		goto w
	}
	c = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	if c == 0 {
		o = c
		v = f
		w = i
		x = j
		goto a
	}
	if c&3 != 0 {
		o = c
		v = f
		w = i
		x = j
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw&31 != 12 {
		o = c
		v = f
		w = i
		x = j
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = R & -2
	r = c
	y = S
	l = S
	n = R
	goto j
k:
	s = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18083216 {
		U = s
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if z != 0 {
		s = z
		goto B
	}
	A = z
	goto l
m:
	m.StepsLeft = b - 1
	Fn4012(m, l, 18083216)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		F = r
		G = A
		H = l
		I = n
		J = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	V = r + 20
	if n&1 == 0 {
		goto C
	}
	B = V
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	aD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aD
	C = B
	t = e + 4
	goto r
C:
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	B = aC
	goto D
s:
	D = 1
	m.StepsLeft = b - 1
	aF = Fn8012(m, t, D)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == D {
		F = C
		G = t
		H = l
		I = n
		J = D
		goto b
	}
	goto t
u:
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	W = 8
	aY = *(*int64)(unsafe.Add(a, uint32(d+W)))
	*(*int64)(unsafe.Add(a, uint32(E+W))) = aY
	X = E
	goto v
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	m.G0 = e + 16
	m.StepsLeft = b
	return
y:
	m.StepsLeft = b - 1
	Fn4013(m, o, 16782526)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		F = o
		G = v
		H = w
		I = x
		J = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8105(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR, aS, d, Z, aa, ab int32
	var ac, aT, aU, aV, aW, aX, aY, aZ, p, a0, a1, ad, a2, D, E, q int32
	var a3, ae, j, a4, af, ag, F, a5, r, G, H, a6, ah, I, a7, a8 int32
	var a9, ba, bb, k, bc, bd, be, bf, bg, J, K, s, ai, aj, bh, bi int32
	var bj, bk, bl, bm, bn, ak, bo, bp, L, al, bq, br, bs, N, O, bt int32
	var am, bu, bv, an, bw, bx, by, bz, bA, bB, bC, l, bD, bE, bF, ao int32
	var bG, c, bH, ap, bI, bJ, P, t, aq, Q, u, bK, v, bL, bM, bN int32
	var bO, bP, w, bQ, bR, bS, bT, e, f, n, ar, bU, bV, bW, bX, bY int32
	var bZ, b0, R, b1, g, b2, b3, as, at, au, x, y, b4, S, av, b5 int32
	var aw, b6, b7, b8, ax, b9, ay, z, A, ca, cb, T, cc, az, cd, ce int32
	var aA, aB, aC, aD, cf, cg, ch, ci, cj, ck, B, cl, cm, cn, aE, aF int32
	var co, aG, cp, cq, cr, U, cs, ct, cu, aH, C, cv, V, W, X, Y int32
	var cw, cx, cy, cz, cA, cB, o, cC, cD, cE int32
	var aI, cF int64
	h = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	d = l0
	Z = h
	aa = h
	ab = h
	ac = h
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	p = h
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	D = Z
	E = aa
	q = ac
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	r = D
	G = E
	H = ab
n:
	a6 = m.G1
	ah = 0
	if base.B2i32(a6 == ah)|base.B2i32(p == ah) != 0 {
		goto o
	}
	c = G
p:
	bH = m.G1
	if bH == 0 {
		goto q
	}
	Q = r
	u = H
r:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	aG = Q
t:
	cp = m.G1
	if cp == 0 {
		goto u
	}
	U = aG
v:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
	aH = c
x:
	C = aH
a:
	cv = m.G1
	if cv == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = aO
	Z = aP
	aa = aS
	ab = aQ
	ac = aR
	goto h
b:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = Y
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = q
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	m.StepsLeft = b
	return 0
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	p = aZ
	goto j
k:
	a1 = m.G0
	ad = a1 - 16
	m.G0 = ad
	a2 = *(*int32)(unsafe.Add(a, uint32(d+140)))
	D = a2
	E = 0
	q = ad
	goto l
m:
	if D != 0 {
		C = E
		goto a
	}
	ae = 0
	j = d + 132
	a4 = *(*int32)(unsafe.Add(a, _consts[9]))
	aI = *(*int64)(unsafe.Add(a, uint32(a4+192)))
	af = d + 152
	cF = *(*int64)(unsafe.Add(a, uint32(af)))
	if aI != cF {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag == j {
		C = ae
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d+140))) = F
	a5 = *(*int32)(unsafe.Add(a, _consts[72]))
	r = a5
	G = F
	H = ag
	goto n
z:
	*(*int64)(unsafe.Add(a, uint32(af))) = aI
	*(*int32)(unsafe.Add(a, uint32(d+136))) = j
	*(*int32)(unsafe.Add(a, uint32(j))) = j
	C = ae
	goto a
o:
	I = 0
	a7 = m.G1
	if a7 == 2 {
		goto A
	}
	J = r
	K = 24
	s = 18083216
	ai = I
	aj = I
B:
	bh = m.G1
	if bh == 2 {
		goto C
	}
	ak = I
D:
	bo = m.G1
	if bo == 0 {
		goto E
	}
	N = ai
	O = aj
F:
	bt = m.G1
	am = 0
	if base.B2i32(bt == am)|base.B2i32(ak == am) != 0 {
		goto G
	}
	an = s
H:
	bw = m.G1
	if bw == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bG = m.G1
	if bG == 1 {
		V = r
		W = G
		X = H
		Y = 0
		goto b
	}
	c = ao
	goto p
A:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	J = bc
	K = bd
	s = be
	ai = bg
	aj = bf
	goto B
J:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 20
	ao = 0
	goto d
C:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ak = bn
	goto D
E:
	bp = m.G0
	L = bp - 16
	m.G0 = L
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = al
	bq = *(*int32)(unsafe.Add(a, uint32(al+28)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+328)))
	N = bs
	O = L
	goto F
G:
	m.StepsLeft = b - 1
	bu = Fn4467(m, N, J, K, s)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto J
	}
	an = bu
	goto H
I:
	m.G0 = O + 16
	ao = an
	goto d
q:
	ap = c + 20
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bI&1 == 0 {
		goto K
	}
	P = ap
L:
	t = P + 16
	*(*int32)(unsafe.Add(a, uint32(P+20))) = t
	aq = d + 144
	*(*int32)(unsafe.Add(a, uint32(aq))) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = t
	Q = t
	u = aq
	goto r
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	P = bJ
	goto L
s:
	v = 0
	bL = m.G1
	if bL == 2 {
		goto M
	}
	e = c
	f = 18083216
	n = v
	ar = v
N:
	bU = m.G1
	if bU == 2 {
		goto O
	}
	R = v
P:
	b1 = m.G1
	if b1 != 0 {
		goto Q
	}
	g = base.B2i32(e == 0)
R:
	b2 = m.G1
	if b2 == 0 {
		goto S
	}
	au = v
	x = n
	y = g
T:
	b4 = m.G1
	if b4 == 0 {
		goto U
	}
V:
	b5 = m.G1
	aw = 0
	if base.B2i32(b5 == aw)|base.B2i32(R == aw) != 0 {
		goto W
	}
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
Z:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
	z = x
	A = y
c:
	ca = m.G1
	if ca == 0 {
		goto ab
	}
	T = f
ac:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(R == 1) != 0 {
		goto ad
	}
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = 1
	co = m.G1
	if co == aF {
		V = Q
		W = c
		X = u
		Y = aF
		goto b
	}
	aG = aE
	goto t
M:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e = bQ
	f = bR
	n = bT
	ar = bS
	goto N
f:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aD
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aB
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	aE = 0
	goto e
O:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	R = b0
	goto P
Q:
	g = ar
	goto R
S:
	if g != 0 {
		z = n
		A = g
		goto c
	}
	if e&3 != 0 {
		z = n
		A = g
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3&31 != 12 {
		z = n
		A = g
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+16)))
	at = as & -2
	au = at
	x = as
	y = at
	goto T
U:
	S = au
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == S {
		goto Z
	}
	av = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if av != 0 {
		S = av
		goto ag
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4012(m, y, f)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		aA = f
		aB = x
		aC = y
		aD = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ax = e + 20
	if x&1 != 0 {
		goto ah
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = b9
ai:
	aE = ay
	goto e
ah:
	ay = ax
	goto ai
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	T = cb
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4013(m, e, T)
	a = m.M
	b = m.StepsLeft
	az = 1
	cd = m.G1
	if cd == az {
		aA = T
		aB = z
		aC = A
		aD = az
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cq | 8192
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	U = cr
	goto v
w:
	m.StepsLeft = b - 1
	ct = Fn8026(m, U, 4415, d)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		V = U
		W = c
		X = u
		Y = 2
		goto b
	}
	aH = ct
	goto x
y:
	m.G0 = q + 16
	m.StepsLeft = b
	return C
}
func Fn8132(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aF, aG, aH, aI, aJ, aK, aL, w, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, X, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, x, Y, y int32
	var z, Z, a4, a5, a6, a7, a8, a9, ba, A, bb, bc, B, aa, ab, C int32
	var f, ac, bd, D, E, F, G, n, H, I, be, ad, d, bf, bg, bh int32
	var bi, bj, g, bk, bl, bm, bn, bo, ae, af, ag, J, o, bp, bq, br int32
	var bs, bt, bu, bv, p, bw, bx, ah, by, bz, h, q, r, bA, ai, bB int32
	var aj, bC, bD, K, bE, s, bF, ak, t, bG, bH, al, bI, i, bJ, am int32
	var an, L, N, bK, bL, bM, ao, bN, ap, bO, O, P, Q, R, bP, bQ int32
	var bR, bS, bT, bU, j, bV, bW, bX, aq, bY, u, bZ, S, ar, as, T int32
	var v, b0, at, k, au, b1, b2, av, U, b3, b4, V, b5, b6, aw, b7 int32
	var b8, W, b9, ca, ax, ay, az, aA, aB, cb, cc, cd, ce, cf, cg, l int32
	var ch, ci, cj, aC, ck, aD, cl, cm, cn, co, cp, cq, aE, cr, cs, ct int32
	var cu, cv int32
	_ = b6
	c = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	w = l0
h:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto i
	}
	X = 0
j:
	if base.B2i32(aM == 0)|base.B2i32(X == 0) != 0 {
		goto k
	}
	aD = w
l:
	cl = m.G1
	if cl == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	w = aL
	goto h
n:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aE
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = w
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aE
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
	X = aT
	goto j
k:
	aU = m.G1
	if aU == 2 {
		goto o
	}
	x = c
	Y = c
	y = c
	z = c
	Z = c
p:
	a4 = m.G1
	if a4 == 2 {
		goto q
	}
	A = c
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	G = x
	n = Y
	H = z
	I = Z
t:
	be = m.G1
	ad = 0
	if base.B2i32(be == ad)|base.B2i32(A == ad) != 0 {
		goto u
	}
	u = G
v:
	bZ = m.G1
	if bZ == 0 {
		goto w
	}
	as = n
	T = y
	v = H
x:
	b0 = m.G1
	if T != 0 {
		goto y
	}
	at = 1
z:
	if at != 0 {
		goto A
	}
B:
	ca = m.G1
	if ca == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ck = m.G1
	if ck == 1 {
		goto n
	}
	aD = aC
	goto l
o:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = a3
	Y = aZ
	y = a0
	z = a1
	Z = a2
	goto p
c:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aB
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ax
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	aC = 0
	goto b
q:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	A = ba
	goto r
s:
	bc = m.G0
	B = bc - 16
	m.G0 = B
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	if aa != 0 {
		D = x
		E = aa
		F = z
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ab
	C = 0
	f = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	ac = base.B2i32(f == C)
	if f == C {
		D = ac
		E = C
		F = f
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f+12)))
	D = ac
	E = bd
	F = f
d:
	G = D
	n = E
	H = F
	I = B
	goto t
u:
	d = 0
	bf = m.G1
	if bf == 2 {
		goto D
	}
	ae = d
	af = d
	ag = d
	J = d
	o = d
E:
	bp = m.G1
	if bp == 2 {
		goto F
	}
	p = d
G:
	bw = m.G1
	if bw == 0 {
		goto H
	}
	h = ae
	q = af
	r = ag
I:
	bA = m.G1
	if q != 0 {
		goto J
	}
	ai = 1
K:
	if ai != 0 {
		goto L
	}
	s = h
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	t = q
O:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(p == 1) != 0 {
		goto P
	}
	i = s
Q:
	bJ = m.G1
	if bJ == 0 {
		goto R
	}
	L = t
	N = o
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 2) != 0 {
		goto T
	}
	ao = J
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
W:
	ap = i
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = m.G1
	if bY == 1 {
		ax = G
		ay = n
		az = y
		aA = H
		aB = 0
		goto c
	}
	u = aq
	goto v
D:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = bk
	af = bl
	ag = bm
	J = bo
	o = bn
	goto E
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = R
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	aq = 0
	goto e
F:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	p = bv
	goto G
H:
	bx = m.G0
	ah = bx - 16
	m.G0 = ah
	by = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	bz = Fn4572(m, 24)
	a = m.M
	b = m.StepsLeft
	h = by
	q = base.B2i32(bz == 0)
	r = ah
	goto I
J:
	ai = bA
	goto K
L:
	bB = m.G1
	aj = 0
	if base.B2i32(bB == aj)|base.B2i32(p == aj) != 0 {
		goto Z
	}
	K = h
aa:
	bE = m.G1
	if bE == 0 {
		ap = K
		goto X
	}
	s = K
	goto M
Z:
	m.StepsLeft = b - 1
	bC = Fn4456(m, h, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		O = h
		P = q
		Q = o
		R = 0
		goto a
	}
	K = bC
	goto aa
N:
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ak
	t = ak
	goto O
P:
	m.StepsLeft = b - 1
	bH = Fn4455(m, t, s, 7, 24)
	a = m.M
	b = m.StepsLeft
	al = 1
	bI = m.G1
	if bI == al {
		O = s
		P = t
		Q = o
		R = al
		goto a
	}
	i = bH
	goto Q
R:
	am = i + 20
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = i + 12
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	L = am
	N = an
	goto S
T:
	m.StepsLeft = b - 1
	bL = Fn4530(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		O = i
		P = L
		Q = N
		R = 2
		goto a
	}
	ao = bL
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = ao
	goto W
Y:
	m.G0 = r + 16
	aq = ap
	goto e
w:
	S = n + 160
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	as = ar
	T = base.B2i32(ar == S)
	v = S
	goto x
y:
	at = b0
	goto z
A:
	k = as
	au = T
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	U = au
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	V = U
af:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(A == 1) != 0 {
		goto ag
	}
f:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
ai:
	goto B
ac:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+160))))
	av = 3
	U = base.B2i32(b2&av == av)
	goto ad
ae:
	if U != 0 {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	V = b4
	goto af
ag:
	m.StepsLeft = b - 1
	b6 = Fn3070(m, u, V)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b7 = m.G1
	if b7 == aw {
		ax = u
		ay = k
		az = V
		aA = v
		aB = aw
		goto c
	}
	goto f
ah:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	b9 = base.B2i32(v != W)
	if v != W {
		k = W
		au = b9
		goto ab
	}
	goto ai
C:
	m.G0 = I + 16
	aC = u
	goto b
m:
	m.StepsLeft = b
	return aD
}
func Fn8214(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aT, aU, aV, aW, aX, p, aY, aZ, a0, a1, f, c, ai, aj, a2 int32
	var a3, a4, a5, a6, a7, a8, z, a9, ba, ak, A, l, bb, bc, bd, be int32
	var j, g, B, bf, al, bg, C, bh, am, D, bi, bj, bk, bl, bm, E int32
	var bn, bo, bp, u, n, an, bq, br, bs, bt, bu, bv, bw, ao, bx, by int32
	var ap, o, bz, aq, bA, bB, h, bC, ar, as, bD, bE, F, at, v, G int32
	var q, H, au, av, bF, I, bG, aw, J, bH, bI, bJ, bK, bL, bM, K int32
	var bN, bO, bP, ax, bQ, L, bR, w, bS, r, bT, bU, bV, bW, bX, d int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, s, N, O, P, Q, R, ay int32
	var S, T, b7, b8, b9, ca, cb, cc, cd, U, ce, cf, V, i, cg, az int32
	var ch, ci, W, cj, aA, aB, k, aC, X, Y, Z, ck, cl, aa, ab, ac int32
	var x, ad, ae, cm, cn, aD, co, aE, cp, aF, aG, aH, aI, cq, cr, cs int32
	var ct, cu, cv, e, cw, cx, cy, aJ, aK, cz, af, cA, cB, cC, aL, aM int32
	var cD, cE, cF, cG, cH, cI, t, cJ, cK, cL int32
	var cM, ag, ah, aN, aO, aP, aQ, aR, aS int64
	y = 0
	aT = m.G1
	if aT == 2 {
		goto l
	}
	f = l0
	c = l1
	ai = y
	aj = y
	ag = 0
m:
	a2 = m.G1
	if a2 == 2 {
		goto n
	}
	z = y
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	A = ai
	l = aj
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	g = c
	B = A
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	C = B
u:
	bh = m.G1
	am = 0
	if base.B2i32(bh == am)|base.B2i32(z == am) != 0 {
		goto v
	}
	L = C
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	w = L
	ah = ag
y:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(z == 1) != 0 {
		goto z
	}
	af = w
A:
	cA = m.G1
	if cA == 0 {
		goto B
	}
b:
	cB = m.G1
	if cB == 0 {
		goto C
	}
a:
	cC = m.G1
	if cC == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
l:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cM = *(*int64)(unsafe.Add(a, uint32(p)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aY
	c = a1
	ai = aZ
	aj = a0
	ag = cM
	goto m
e:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aM
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	m.StepsLeft = b
	return
n:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	z = a8
	goto o
p:
	ba = m.G0
	ak = ba - 16
	m.G0 = ak
	A = base.B2i32(c == 0)
	l = ak
	goto q
r:
	if A != 0 {
		j = c
		goto c
	}
	if c&3 != 0 {
		j = c
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc&31 != 15 {
		j = c
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bd != 3 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = be
c:
	if j&1 != 0 {
		goto G
	}
	g = j
	B = base.B2i32(j == 0)
	goto s
F:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(c)
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(j)
	goto a
t:
	if B != 0 {
		goto b
	}
	if g&2 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = base.B2i32(al&31 != 10)
	if al&31 != 10 {
		goto b
	}
	C = bg
	goto u
v:
	D = 0
	bi = m.G1
	if bi == 2 {
		goto H
	}
	u = g
	n = D
	an = D
I:
	bq = m.G1
	if bq == 2 {
		goto J
	}
	ao = D
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	o = an
M:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)|base.B2i32(ao == aq) != 0 {
		goto N
	}
	h = u
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bQ = m.G1
	if bQ == 1 {
		aL = C
		aS = ag
		aM = 0
		goto e
	}
	L = ax
	goto w
H:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	u = bn
	n = bp
	an = bo
	goto I
Q:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = o
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	ax = 0
	goto f
J:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ao = bw
	goto K
L:
	by = m.G0
	ap = by - 16
	m.G0 = ap
	o = ap
	goto M
N:
	m.StepsLeft = b - 1
	bA = Fn6091(m, u)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto Q
	}
	h = bA
	goto O
P:
	if h&1 != 0 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if as&16384 == 0 {
		goto S
	}
	F = h + 12
	at = int32(uint32(as)>>15) & 511
T:
	v = F
	G = at<<2 + F
U:
	q = G
	H = v - G
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(v) {
		goto W
	}
	au = 4
	av = q - au
	bF = *(*int32)(unsafe.Add(a, uint32(av)))
	if bF == 0 {
		q = av
		H = H + au
		goto V
	}
W:
	if q == v {
		goto X
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q-4)))
	aw = base.I32_clz(bG)
	if n != 0 {
		goto Y
	}
Z:
	J = 0 - (H + int32(uint32(aw)>>3))
g:
	m.G0 = o + 16
	ax = J
	goto f
R:
	ar = h >> 31
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h>>1 ^ ar - ar
	v = o + 12
	G = o + 16
	goto U
S:
	bD = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	F = bD
	at = bE
	goto T
X:
	I = 0
	if n == I {
		J = I
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	J = I
	goto g
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = aw & 7
	goto Z
x:
	if 8 < uint32(L) {
		goto b
	}
	w = l + 8
	ah = 1
	goto y
z:
	r = 0
	bT = m.G1
	if bT == 2 {
		goto aa
	}
	s = g
	N = w
	O = 1
	P = 8
	Q = r
	R = 64
	ay = r
	S = r
	T = r
ab:
	b7 = m.G1
	if b7 == 2 {
		goto ac
	}
	U = r
ad:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
	i = ay
af:
	cg = m.G1
	az = 0
	if base.B2i32(cg == az)|base.B2i32(U == az) != 0 {
		goto ag
	}
	W = s
ah:
	cj = m.G1
	if cj == 0 {
		goto ai
	}
	x = W
	ad = S
	ae = T
aj:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(U == 1) != 0 {
		goto ak
	}
	aE = x
al:
	cp = m.G1
	if cp == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = 1
	cz = m.G1
	if cz == aK {
		aL = w
		aS = ah
		aM = aK
		goto e
	}
	af = aJ
	goto A
aa:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 36
	bX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = bY
	N = b6
	O = bZ
	P = b0
	Q = b1
	R = b2
	ay = b3
	S = b4
	T = b5
	goto ab
i:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aI
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aH
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 36
	aJ = 0
	goto h
ac:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	U = cd
	goto ad
ae:
	cf = m.G0
	V = cf - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = s
	i = V
	goto af
ag:
	m.StepsLeft = b - 1
	ch = Fn6091(m, s)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aF = s
		aG = S
		aH = T
		aI = 0
		goto i
	}
	W = ch
	goto ah
ai:
	aA = i + 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = W
	aB = 1
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if k&aB != 0 {
		goto an
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y&8192 != 0 {
		goto ao
	}
	Z = -1
ap:
	if Y&16384 == 0 {
		goto aq
	}
	aa = int32(uint32(Y)>>15) & 511
	ab = Z
	ac = k + 12
j:
	x = ac
	ad = aa
	ae = ab
	goto aj
an:
	aC = 1
	X = k >> 31
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k>>(uint(aC)%32) ^ X - X
	aa = aB
	ab = X | aC
	ac = i + 8
	goto j
ao:
	Z = 1
	goto ap
aq:
	ck = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cl = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aa = ck
	ab = Z
	ac = cl
	goto j
ak:
	m.StepsLeft = b - 1
	cn = Fn3265(m, ae, x, ad, N, O, P, Q, R)
	a = m.M
	b = m.StepsLeft
	aD = 1
	co = m.G1
	if co == aD {
		aF = x
		aG = ad
		aH = ae
		aI = aD
		goto i
	}
	aE = cn
	goto al
am:
	m.G0 = i + 16
	aJ = aE
	goto h
B:
	switch af + 1 {
	case 0:
		goto ar
	case 1:
		aR = ah
		goto k
	default:
	}
	if af != 1 {
		goto d
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if 4611686018427387903 < uint64(aP) {
		goto d
	}
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = aP<<(uint(aQ)%64) | aQ
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(f))) = aR
	goto a
d:
	aR = base.I64_extend_i32_u(g)
	goto k
ar:
	aN = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if 4611686018427387904 < uint64(aN) {
		goto d
	}
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = aO - aN<<(uint(aO)%64)
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(g)
	goto a
D:
	m.G0 = l + 16
	goto E
}
func Fn8229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, w, f, g, O int32
	var P, an, ao, ap, aq, ar, as, at, h, au, av, D, i, j, aw, Q int32
	var ax, ay, n, az, R, aA, aB, aC, E, aD, aE, aF, aG, aH, o, aI int32
	var aJ, aK, aL, aM, F, G, x, S, T, aN, aO, aP, aQ, aR, aS, aT int32
	var U, aU, aV, H, V, aW, aX, aY, I, J, aZ, W, a0, a1, X, a2 int32
	var a3, a4, a5, a6, a7, a8, p, a9, ba, bb, Y, bc, c, bd, y, K int32
	var be, bf, z, Z, bg, bh, bi, bj, L, aa, bk, bl, ab, A, d, N int32
	var bm, bn, bo, bp, bq, br, ac, bs, q, r, s, t, u, bt, bu, bv int32
	var bw, bx, by, k, bz, bA, bB int32
	var bC, B, bD, l, v int64
	C = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	w = l0
	f = l1
	g = l2
	O = C
	P = C
	B = 0
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	h = C
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	i = O
	j = P
i:
	aw = m.G1
	Q = 0
	if base.B2i32(aw == Q)|base.B2i32(h == Q) != 0 {
		goto j
	}
k:
	ay = m.G1
	if ay != 0 {
		goto l
	}
	n = i + 8
m:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	l = B
q:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	c = g
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	A = n
	d = f
	N = j
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
w:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(h == 4) != 0 {
		goto y
	}
	ac = d
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 28
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bC = *(*int64)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = ai
	f = am
	g = aj
	O = ak
	P = al
	B = bC
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = u
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = v
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 28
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
	h = at
	goto g
h:
	av = m.G0
	D = av - 32
	m.G0 = D
	i = D
	j = D + 8
	goto i
j:
	m.StepsLeft = b - 1
	Fn8280(m, w, f, j)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		q = w
		r = f
		s = g
		t = j
		v = B
		u = 0
		goto a
	}
	goto k
l:
	n = w
	goto m
n:
	m.StepsLeft = b - 1
	Fn8281(m, i, n)
	a = m.M
	b = m.StepsLeft
	R = 1
	aA = m.G1
	if aA == R {
		q = n
		r = f
		s = g
		t = j
		v = B
		u = R
		goto a
	}
	goto o
p:
	bD = *(*int64)(unsafe.Add(a, uint32(i)))
	l = bD
	goto q
r:
	E = 0
	aD = m.G1
	if aD == 2 {
		goto B
	}
	F = g
	G = 32
	x = 18084480
	S = E
	T = E
C:
	aN = m.G1
	if aN == 2 {
		goto D
	}
	U = E
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	I = S
	J = T
G:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(U == W) != 0 {
		goto H
	}
	X = x
I:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		q = n
		r = f
		s = g
		t = j
		v = l
		u = 2
		goto a
	}
	c = Y
	goto s
B:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	F = aI
	G = aJ
	x = aK
	S = aM
	T = aL
	goto C
K:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = I
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	Y = 0
	goto c
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	U = aT
	goto E
F:
	aV = m.G0
	H = aV - 16
	m.G0 = H
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = V
	aW = *(*int32)(unsafe.Add(a, uint32(V+28)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+328)))
	I = aY
	J = H
	goto G
H:
	m.StepsLeft = b - 1
	a0 = Fn4467(m, I, F, G, x)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto K
	}
	X = a0
	goto I
J:
	m.G0 = J + 16
	Y = X
	goto c
t:
	y = c + 20
	K = c + 16
	be = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if be&1 == 0 {
		goto L
	}
	z = y
M:
	*(*int64)(unsafe.Add(a, uint32(z))) = 1
	*(*int32)(unsafe.Add(a, uint32(z+20))) = 2
	Z = z + 28
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	bh = bg&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bi&1 == 0 {
		goto N
	}
	L = y
O:
	*(*int64)(unsafe.Add(a, uint32(L))) = l
	aa = L + 28
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	bl = bk & 51199
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bl)
	ab = base.I32_wrap_i64(l)
	A = ab & 1
	d = ab
	N = K
	goto u
L:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bf
	goto M
N:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	L = bj
	goto O
v:
	if A != 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if d&2 != 0 {
		goto b
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4460(m, c, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = A
		r = d
		s = c
		t = N
		v = l
		u = 3
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	bq = Fn8208(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		q = A
		r = d
		s = c
		t = N
		v = l
		u = 4
		goto a
	}
	ac = bq
	goto z
A:
	m.G0 = i + 32
	m.StepsLeft = b
	return ac
}
func Fn8230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, w, f, g, O int32
	var P, an, ao, ap, aq, ar, as, at, h, au, av, D, i, j, aw, Q int32
	var ax, ay, n, az, R, aA, aB, aC, E, aD, aE, aF, aG, aH, o, aI int32
	var aJ, aK, aL, aM, F, G, x, S, T, aN, aO, aP, aQ, aR, aS, aT int32
	var U, aU, aV, H, V, aW, aX, aY, I, J, aZ, W, a0, a1, X, a2 int32
	var a3, a4, a5, a6, a7, a8, p, a9, ba, bb, Y, bc, c, bd, y, K int32
	var be, bf, z, Z, bg, bh, bi, bj, L, aa, bk, bl, ab, A, d, N int32
	var bm, bn, bo, bp, bq, br, ac, bs, q, r, s, t, u, bt, bu, bv int32
	var bw, bx, by, k, bz, bA, bB int32
	var bC, B, bD, l, v int64
	C = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	w = l0
	f = l1
	g = l2
	O = C
	P = C
	B = 0
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	h = C
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	i = O
	j = P
i:
	aw = m.G1
	Q = 0
	if base.B2i32(aw == Q)|base.B2i32(h == Q) != 0 {
		goto j
	}
k:
	ay = m.G1
	if ay != 0 {
		goto l
	}
	n = i + 8
m:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	l = B
q:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	c = g
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	A = n
	d = f
	N = j
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
w:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(h == 4) != 0 {
		goto y
	}
	ac = d
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 28
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bC = *(*int64)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = ai
	f = am
	g = aj
	O = ak
	P = al
	B = bC
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = u
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = v
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 28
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
	h = at
	goto g
h:
	av = m.G0
	D = av - 32
	m.G0 = D
	i = D
	j = D + 8
	goto i
j:
	m.StepsLeft = b - 1
	Fn8280(m, w, f, j)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		q = w
		r = f
		s = g
		t = j
		v = B
		u = 0
		goto a
	}
	goto k
l:
	n = w
	goto m
n:
	m.StepsLeft = b - 1
	Fn8282(m, i, n)
	a = m.M
	b = m.StepsLeft
	R = 1
	aA = m.G1
	if aA == R {
		q = n
		r = f
		s = g
		t = j
		v = B
		u = R
		goto a
	}
	goto o
p:
	bD = *(*int64)(unsafe.Add(a, uint32(i)))
	l = bD
	goto q
r:
	E = 0
	aD = m.G1
	if aD == 2 {
		goto B
	}
	F = g
	G = 32
	x = 18084480
	S = E
	T = E
C:
	aN = m.G1
	if aN == 2 {
		goto D
	}
	U = E
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	I = S
	J = T
G:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(U == W) != 0 {
		goto H
	}
	X = x
I:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		q = n
		r = f
		s = g
		t = j
		v = l
		u = 2
		goto a
	}
	c = Y
	goto s
B:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	F = aI
	G = aJ
	x = aK
	S = aM
	T = aL
	goto C
K:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = I
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	Y = 0
	goto c
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	U = aT
	goto E
F:
	aV = m.G0
	H = aV - 16
	m.G0 = H
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = V
	aW = *(*int32)(unsafe.Add(a, uint32(V+28)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+328)))
	I = aY
	J = H
	goto G
H:
	m.StepsLeft = b - 1
	a0 = Fn4467(m, I, F, G, x)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto K
	}
	X = a0
	goto I
J:
	m.G0 = J + 16
	Y = X
	goto c
t:
	y = c + 20
	K = c + 16
	be = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if be&1 == 0 {
		goto L
	}
	z = y
M:
	*(*int64)(unsafe.Add(a, uint32(z))) = 1
	*(*int32)(unsafe.Add(a, uint32(z+20))) = 2
	Z = z + 28
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	bh = bg&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bi&1 == 0 {
		goto N
	}
	L = y
O:
	*(*int64)(unsafe.Add(a, uint32(L))) = l
	aa = L + 28
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	bl = bk & 51199
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bl)
	ab = base.I32_wrap_i64(l)
	A = ab & 1
	d = ab
	N = K
	goto u
L:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bf
	goto M
N:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	L = bj
	goto O
v:
	if A != 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if d&2 != 0 {
		goto b
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4460(m, c, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = A
		r = d
		s = c
		t = N
		v = l
		u = 3
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	bq = Fn8226(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		q = A
		r = d
		s = c
		t = N
		v = l
		u = 4
		goto a
	}
	ac = bq
	goto z
A:
	m.G0 = i + 32
	m.StepsLeft = b
	return ac
}
func Fn8393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aL, aM, aN, aO, aP, e, aQ, aR, aS, aT, aU, aV, aW, aX, c int32
	var q, H, ad, ae, af, ag, ah, aY, aZ, a0, a1, a2, a3, a4, k, a5 int32
	var a6, I, ai, J, K, r, l, a7, L, aj, a8, ak, N, al, a9, ba int32
	var i, am, an, O, P, Q, s, bb, ao, R, bc, bd, be, bf, bg, ap int32
	var bh, bi, j, aq, bj, bk, bl, bm, bn, bo, bp, S, bq, ar, t, as int32
	var br, u, bs, at, bt, bu, T, bv, n, au, bw, bx, U, by, bz, av int32
	var bA, aw, bB, ax, ay, az, bC, bD, bE, bF, bG, bH, aA, bI, bJ, bK int32
	var V, bL, aB, d, f, v, w, bM, bN, aC, x, W, X, Y, Z, bO int32
	var aD, bP, bQ, aE, o, aF, p, aG, bR, aH, aa, y, z, bS, A, bT int32
	var bU, bV, aI, bW, bX, aJ, ab, ac, bY, bZ, b0, aK, b1, B, C, D int32
	var E, F, G, b2, b3, b4, b5, b6, b7, g, b8, b9, ca int32
	h = 0
	aL = m.G1
	if aL == 2 {
		goto e
	}
	c = l0
	q = l1
	H = l2
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	k = h
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	J = ad
	K = ae
	r = af
	l = ag
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	O = J
	P = K
	Q = r
	s = ah
l:
	bb = m.G1
	ao = 0
	if base.B2i32(bb == ao)|base.B2i32(k == ao) != 0 {
		goto m
	}
	aB = Q
n:
	d = O
	f = P
	v = aB
	w = s
c:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	aC = c
p:
	x = aC
	W = d
	X = f
	Y = v
	Z = w
q:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	aE = x
	o = W
	aF = X
	p = Y
	aG = Z
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	aa = aE
	y = aF
	z = aG
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	A = aa
y:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	aI = A
A:
	bW = m.G1
	if bW == 0 {
		goto B
	}
	aJ = y
C:
	ab = aI
	ac = aJ
D:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	aK = o
F:
	b1 = m.G1
	if b1 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 32
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aQ
	q = aX
	H = aR
	ad = aS
	ae = aT
	af = aV
	ag = aU
	ah = aW
	goto f
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = G
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = F
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 32
	m.StepsLeft = b
	return 0
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	k = a4
	goto h
i:
	a6 = m.G0
	I = a6 - 16
	m.G0 = I
	ai = 2
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ai
	J = base.B2i32(c <= 0)
	K = 1
	r = ai
	l = I
	goto j
k:
	if J == 0 {
		goto H
	}
	i = 0
	am = base.B2i32(i <= c)
	if i <= c {
		d = i
		f = i
		v = r
		w = am
		goto c
	}
	x = c
	W = i
	X = i
	Y = r
	Z = am
	goto q
I:
	an = c - 1
	O = an
	P = base.B2i32(an != 0)
	Q = L
	s = aj
	goto l
H:
	L = 2
	aj = *(*int32)(unsafe.Add(a, uint32(c<<(uint(L)%32)+q-4)))
	a8 = m.G0
	ak = 16
	N = a8 - ak
	m.G0 = N
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = al
	a9 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	ba = Fn8580(m, a9)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ak
	if ba != 0 {
		goto I
	}
	d = c
	f = K
	v = L
	w = aj
	goto c
m:
	R = 0
	bc = m.G1
	if bc == 2 {
		goto J
	}
	j = s
	aq = R
K:
	bj = m.G1
	if bj == 2 {
		goto L
	}
	S = R
M:
	bq = m.G1
	if bq == 0 {
		goto N
	}
	t = aq
	as = R
O:
	br = m.G1
	if br == 0 {
		goto P
	}
	u = t
Q:
	bs = m.G1
	at = 0
	if base.B2i32(bs == at)|base.B2i32(S == at) != 0 {
		goto R
	}
	T = j
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	n = T
	au = u
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	U = au
W:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(S == 1) != 0 {
		goto X
	}
	aw = n
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bL = m.G1
	if bL == 1 {
		B = c
		C = O
		D = P
		E = Q
		F = s
		G = 0
		goto a
	}
	aB = V
	goto n
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)))
	bi = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	j = bh
	aq = bi
	goto K
d:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = az
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	V = 0
	goto b
L:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	S = bp
	goto M
N:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	t = ar
	as = ar & 32768
	goto O
P:
	if as != 0 {
		n = j
		au = t
		goto U
	}
	u = int32(uint32(t)>>16) & 15
	goto Q
R:
	m.StepsLeft = b - 1
	bt = Fn4738(m, j, u)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		ax = j
		ay = u
		az = 0
		goto d
	}
	T = bt
	goto S
T:
	V = T
	goto b
V:
	bx = *(*int32)(unsafe.Add(a, uint32(n+28)))
	U = bx
	goto W
X:
	m.StepsLeft = b - 1
	bz = Fn4738(m, n, U)
	a = m.M
	b = m.StepsLeft
	av = 1
	bA = m.G1
	if bA == av {
		ax = n
		ay = U
		az = av
		goto d
	}
	aw = bz
	goto Y
Z:
	V = aw
	goto b
o:
	bN = base.B2i32(d == f+base.B2i32(uint32(f) < uint32(d)))
	if d == f+base.B2i32(uint32(f) < uint32(d)) {
		aE = bN
		o = d
		aF = f
		p = v
		aG = w
		goto u
	}
	aC = d
	goto p
r:
	m.StepsLeft = b - 1
	Fn8594(m, x, 0, 2)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bP = m.G1
	if bP == aD {
		B = x
		C = W
		D = X
		E = Y
		F = Z
		G = aD
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aH = 2
	aa = 0
	y = aH
	z = base.B2i32(p == aH)
	goto w
x:
	if z != 0 {
		ab = aa
		ac = y
		goto D
	}
	A = l + 12
	goto y
z:
	m.StepsLeft = b - 1
	bU = Fn8351(m, p, A, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		B = A
		C = o
		D = y
		E = p
		F = z
		G = 2
		goto a
	}
	aI = bU
	goto A
B:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = bX
	goto C
E:
	m.StepsLeft = b - 1
	bZ = Fn8355(m, o, q, H, ab, ac)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		B = ab
		C = o
		D = ac
		E = p
		F = z
		G = 3
		goto a
	}
	aK = bZ
	goto F
G:
	m.G0 = l + 16
	m.StepsLeft = b
	return aK
}
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, Q, R, S, T, U, d, V, W, X, Y, Z, aa, ab, ac, j int32
	var k, l, n, o, A, B, C, ad, ae, af, ag, ah, ai, aj, q, ak int32
	var al, r, b, p, f, am, D, an, ao, g, ap, s, aq, t, ar, as int32
	var u, at, v, E, w, x, y, z, F, au, av, G, aw, H, ax, h int32
	var ay, I, J, K, L, N, O, az, aA, aB, aC, aD, aE, e, aF, aG int32
	var aH int32
	var P int64
	i = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	j = l0
	k = l1
	l = l2
	n = l3
	o = l4
	A = i
	B = i
	C = i
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	q = i
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	b = A
	p = B
	f = C
h:
	am = m.G1
	D = 0
	if base.B2i32(am == D)|base.B2i32(q == D) != 0 {
		goto i
	}
	g = k
j:
	ap = m.G1
	if ap != 0 {
		goto k
	}
	s = base.B2i32(g == 0)
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	w = g
	x = l
	y = n
	z = o
	F = s
n:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
	H = f
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
r:
	h = H
a:
	ay = m.G1
	if ay == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 32
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = V
	k = ac
	l = W
	n = X
	o = Y
	A = Z
	B = aa
	C = ab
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
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 32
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
	q = aj
	goto f
g:
	al = m.G0
	r = al - 96
	m.G0 = r
	b = r
	p = r + 12
	f = 10
	goto h
i:
	m.StepsLeft = c - 1
	an = Fn8611(m, k, 158, p)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		I = k
		J = l
		K = n
		L = o
		N = p
		O = 0
		goto b
	}
	g = an
	goto j
k:
	s = p
	goto l
m:
	if s != 0 {
		h = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if t == 0 {
		h = f
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ar&15 == 7 {
		h = f
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if as&16 != 0 {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	u = j + 80
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 4688
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 42962300954
	v = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	E = 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 158
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 303130
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 60
	w = b + 68
	x = b + 4
	y = at
	z = u
	F = t
	goto n
o:
	m.StepsLeft = c - 1
	av = Fn8693(m, j, w, x)
	a = m.M
	c = m.StepsLeft
	G = 1
	aw = m.G1
	if aw == G {
		I = w
		J = x
		K = y
		L = z
		N = F
		O = G
		goto b
	}
	H = av
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	goto r
s:
	m.G0 = b + 96
	m.StepsLeft = c
	return h
}
func Fn8933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aD, aE, aF, aG, aH, f, aI, aJ, aK, aL, aM, aN, g, h, j int32
	var d, T, U, aO, aP, aQ, aR, aS, aT, aU, n, aV, aW, V, c, W int32
	var aX, X, aY, Y, aZ, z, a0, Z, a1, a2, a3, a4, a5, A, a6, a7 int32
	var a8, B, C, D, a9, ba, bb, bc, bd, be, bf, aa, bg, o, bh, ab int32
	var bi, bj, ac, bk, bl, bm, bn, bo, bp, bq, E, br, bs, bt, ad, bu int32
	var e, bv, ae, bw, p, F, bx, q, by, k, bz, bA, bB, bC, bD, r int32
	var bE, bF, bG, bH, s, af, ag, ah, bI, bJ, bK, bL, bM, bN, bO, ai int32
	var bP, bQ, G, aj, ak, al, am, an, bR, t, bS, ao, u, ap, v, bT int32
	var aq, bU, ar, as, at, au, av, bV, H, I, bW, aw, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, w, b5, b6, b7, ax, b8, ay, b9, J, az, ca, x int32
	var cb, cc, cd, aA, ce, K, L, cf, cg, y, ch, ci, N, cj, aB, ck int32
	var cl, aC, O, cm, P, Q, R, S, cn, co, cp, cq, cr, cs, i, ct int32
	var cu, cv int32
	l = 0
	aD = m.G1
	if aD == 2 {
		goto i
	}
	g = l0
	h = l1
	j = l2
	d = l3
	T = l
	U = l
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	n = l
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	c = T
	W = l
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	z = U
p:
	a0 = m.G1
	Z = 0
	if base.B2i32(a0 == Z)|base.B2i32(n == Z) != 0 {
		goto q
	}
	e = d
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	p = g
	F = h
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	q = p
v:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
x:
	ay = q
y:
	b9 = m.G1
	if b9 != 0 {
		goto z
	}
	J = z + 628
A:
	az = ay
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca != 0 {
		goto C
	}
	x = c + 12
D:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
	aA = x
F:
	ce = m.G1
	if ce == 0 {
		goto G
	}
	L = aA
H:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	aC = L
J:
	O = aC
c:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aI
	h = aN
	j = aJ
	d = aK
	T = aL
	U = aM
	goto j
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = S
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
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
	n = aU
	goto l
m:
	aW = m.G0
	V = aW - 16
	m.G0 = V
	c = V
	W = base.B2i32(32767 < uint32(g))
	goto n
o:
	if W != 0 {
		goto b
	}
	if 8191 < uint32(h) {
		goto b
	}
	if 7 < uint32(j) {
		goto b
	}
	if d == 0 {
		X = 1
		O = g<<17 | h<<4 | j<<(uint(X)%32) | X
		goto c
	}
b:
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if d != 0 {
		goto L
	}
M:
	z = aY
	goto p
L:
	Y = d + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aZ + 1
	goto M
q:
	a1 = m.G1
	if a1 == 2 {
		goto N
	}
	B = 10
	C = d
	D = 20
O:
	a9 = m.G1
	if a9 == 2 {
		goto P
	}
	aa = 0
Q:
	bg = m.G1
	if bg == 0 {
		goto R
	}
	o = B
S:
	bh = m.G1
	ab = 0
	if base.B2i32(bh == ab)|base.B2i32(aa == ab) != 0 {
		goto T
	}
	ac = o
U:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		P = g
		Q = h
		R = d
		S = 0
		goto a
	}
	e = ad
	goto r
N:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = a6
	C = a7
	D = a8
	goto O
W:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	ad = 0
	goto d
P:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aa = bf
	goto Q
R:
	o = B<<12 | 256 | 26
	goto S
T:
	m.StepsLeft = b - 1
	bi = Fn4456(m, C, o, D)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto W
	}
	ac = bi
	goto U
V:
	ad = ac
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = j
	*(*int32)(unsafe.Add(a, uint32(e+12))) = h
	ae = e + 8
	*(*int32)(unsafe.Add(a, uint32(ae))) = g
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	p = bw
	F = ae
	goto t
u:
	if p != 0 {
		ay = p
		goto y
	}
	q = c + 8
	goto v
w:
	k = 0
	bz = m.G1
	if bz == 2 {
		goto X
	}
	s = q
	af = k
	ag = k
	ah = k
Y:
	bI = m.G1
	if bI == 2 {
		goto Z
	}
	ai = k
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	ao = k
	u = af
	ap = ag
	v = ah
ac:
	bT = m.G1
	if bT == 0 {
		goto ad
	}
	I = ap
ae:
	bW = m.G1
	aw = 0
	if base.B2i32(bW == aw)|base.B2i32(ai == aw) != 0 {
		goto af
	}
e:
	bY = m.G1
	if bY == 0 {
		goto ag
	}
f:
	ax = 1
	b8 = m.G1
	if b8 == ax {
		P = q
		Q = F
		R = e
		S = ax
		goto a
	}
	goto x
X:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = bE
	af = bH
	ag = bF
	ah = bG
	goto Y
ah:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	goto f
Z:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ai = bO
	goto aa
ab:
	bQ = m.G0
	G = bQ - 16
	m.G0 = G
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	if ak != 0 {
		t = ak
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = al
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if an == am {
		t = am
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(an+12)))
	t = bR
g:
	bS = *(*int32)(unsafe.Add(a, uint32(aj+44)))
	ao = base.B2i32(t != bS)
	u = G
	ap = t
	v = aj
	goto ac
ad:
	if ao == 0 {
		goto ai
	}
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	if as != 0 {
		H = as
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = at
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if av == au {
		H = au
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(av+12)))
	H = bV
h:
	I = H
	goto ae
ai:
	aq = v + 48
	bU = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bU + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	goto e
af:
	m.StepsLeft = b - 1
	Fn9079(m, I, v, s)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ah
	}
	goto e
ag:
	m.G0 = u + 16
	goto f
z:
	J = F
	goto A
C:
	x = az
	goto D
E:
	m.StepsLeft = b - 1
	cc = Fn7470(m, J, e, 4697, x)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		P = x
		Q = J
		R = e
		S = 2
		goto a
	}
	aA = cc
	goto F
G:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K == 0 {
		az = K
		goto B
	}
	L = K
	goto H
I:
	cg = *(*int32)(unsafe.Add(a, _consts[10]))
	if cg != 0 {
		O = L
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	ch = *(*int32)(unsafe.Add(a, uint32(y+184)))
	ci = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if ch == ci {
	}
	N = y + 48
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	aB = cj - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aB
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aB
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if ck == 0 {
		goto aj
	}
ak:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = cl
	goto J
aj:
	*(*int32)(unsafe.Add(a, uint32(y+44))) = 0
	goto ak
K:
	m.G0 = c + 16
	m.StepsLeft = b
	return O
}
func Fn9010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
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
	P = *(*int32)(unsafe.Add(a, _consts[12]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[76]))
	j = aR
	z = T
	goto j
k:
	V = 0
	m.StepsLeft = f - 1
	Fn3986(m, j, 16820585, V)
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
func Fn9030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9136(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, r, aD, aE, aF, aG, aH, E, F, G, H int32
	var d, aI, aJ, aK, aL, aM, aN, aO, f, aP, ad, y, aQ, aR, aS, aT int32
	var aU, s, aV, aW, aX, aY, aZ, I, J, z, ae, af, a0, a1, a2, a3 int32
	var a4, a5, a6, ag, a7, a8, K, ah, a9, ba, bb, L, N, bc, ai, bd int32
	var be, aj, bf, bg, bh, bi, bj, bk, bl, t, bm, bn, bo, ak, bp, c int32
	var bq, O, br, al, bs, am, u, P, e, bt, Q, bu, bv, bw, bx, by int32
	var R, bz, bA, bB, S, T, U, bC, bD, bE, bF, bG, bH, bI, V, bJ int32
	var an, bK, bL, W, bM, bN, ao, bO, i, bP, ap, aq, bQ, bR, bS, bT int32
	var bU, bV, X, bW, bX, bY, ar, as, bZ, g, b0, b1, b2, b3, j, b4 int32
	var b5, at, au, Y, v, w, b6, A, Z, aa, b7, b8, b9, ab, ca, cb int32
	var av, cc, cd, ce, cf, cg, ch, ci, cj, ck, ac, cl, cm, cn, co, cp int32
	var cq, cr, cs, aw, ct, cu, cv, cw, cx, cy, cz, ax, cA, cB, cC, cD int32
	var cE, cF, cG, B, C, D, cH, cI, cJ, k, l, n, o, p, q, cK int32
	var cL, cM, cN, cO, cP, x, cQ, cR, cS int32
	h = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	E = h
	F = h
	G = h
	H = h
	d = h
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	f = h
j:
	aP = m.G1
	ad = 0
	if base.B2i32(aP == ad)|base.B2i32(f == ad) != 0 {
		goto k
	}
	c = F
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	u = E
	P = G
	e = H
n:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	g = P
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
r:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
t:
	b3 = m.G1
	if b3 != 0 {
		goto u
	}
	j = base.B2i32(c == 0)
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	Y = j
	v = g
	w = d
x:
	b6 = m.G1
	if b6 == 0 {
		goto y
	}
	aa = Y
z:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	ab = aa
D:
	ca = m.G1
	if ca == 0 {
		goto E
	}
F:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	B = ab
	C = v
	D = w
b:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
K:
	cJ = m.G1
	if cJ == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	E = aD
	F = aH
	G = aE
	H = aF
	d = aG
	goto h
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = q
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = p
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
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
	f = aO
	goto j
k:
	y = 0
	aQ = m.G1
	if aQ == 2 {
		goto M
	}
	I = y
	J = 8
	z = 18090308
	ae = y
	af = y
N:
	a0 = m.G1
	if a0 == 2 {
		goto O
	}
	ag = y
P:
	a7 = m.G1
	if a7 == 0 {
		goto Q
	}
	L = ae
	N = af
R:
	bc = m.G1
	ai = 0
	if base.B2i32(bc == ai)|base.B2i32(ag == ai) != 0 {
		goto S
	}
	aj = z
T:
	bf = m.G1
	if bf == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		k = E
		l = F
		n = G
		o = H
		p = d
		q = 0
		goto a
	}
	c = ak
	goto l
M:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	I = aV
	J = aW
	z = aX
	ae = aZ
	af = aY
	goto N
V:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = L
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	ak = 0
	goto c
O:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ag = a6
	goto P
Q:
	a8 = m.G0
	K = a8 - 16
	m.G0 = K
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ah
	a9 = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+328)))
	L = bb
	N = K
	goto R
S:
	m.StepsLeft = b - 1
	bd = Fn4467(m, L, I, J, z)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto V
	}
	aj = bd
	goto T
U:
	m.G0 = N + 16
	ak = aj
	goto c
m:
	O = c + 20
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	al = br & 1
	if al != 0 {
		goto W
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	am = bs
X:
	u = am
	P = al
	e = O
	goto n
W:
	am = O
	goto X
o:
	Q = 0
	bu = m.G1
	if bu == 2 {
		goto Y
	}
	S = 18090372
	T = Q
	U = Q
Z:
	bC = m.G1
	if bC == 2 {
		goto aa
	}
	V = Q
ab:
	bJ = m.G1
	an = 0
	if base.B2i32(bJ == an)|base.B2i32(V == an) != 0 {
		goto ac
	}
	W = U
ad:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(V == 1) != 0 {
		goto ae
	}
	i = T
af:
	bP = m.G1
	if bP == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = 1
	bZ = m.G1
	if bZ == as {
		k = u
		l = c
		n = P
		o = e
		p = d
		q = as
		goto a
	}
	g = ar
	goto p
Y:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	bA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = bz
	T = bB
	U = bA
	goto Z
e:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aq
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ap
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 12
	ar = 0
	goto d
aa:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	V = bI
	goto ab
ac:
	m.StepsLeft = b - 1
	bK = Fn4585(m, 48)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		ap = U
		aq = 0
		goto e
	}
	W = bK
	goto ad
ae:
	m.StepsLeft = b - 1
	bN = Fn4585(m, 24)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bO = m.G1
	if bO == ao {
		ap = W
		aq = ao
		goto e
	}
	i = bN
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = W
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(i))) = 770
	ar = i
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	goto r
s:
	m.StepsLeft = b - 1
	Fn4470(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		k = u
		l = c
		n = g
		o = e
		p = d
		q = 2
		goto a
	}
	goto t
u:
	j = u
	goto v
w:
	if j != 0 {
		B = j
		C = g
		D = d
		goto b
	}
	if c&3 != 0 {
		B = j
		C = g
		D = d
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5&31 != 12 {
		B = j
		C = g
		D = d
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = at & -2
	Y = au
	v = au
	w = at
	goto x
y:
	A = Y
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 18090308 {
		ab = A
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if Z != 0 {
		A = Z
		goto ah
	}
	aa = Z
	goto z
A:
	m.StepsLeft = b - 1
	Fn4012(m, v, 18090308)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = aa
		l = c
		n = v
		o = e
		p = w
		q = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if w&1 != 0 {
		goto ai
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	av = cb
aj:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(av+4))) = uint8(cc)
	goto F
ai:
	av = e
	goto aj
G:
	ce = m.G1
	if ce == 2 {
		goto ak
	}
	ac = c
al:
	cl = m.G1
	cm = m.G1
	if cm == 2 {
		goto am
	}
	aw = 0
an:
	if base.B2i32(cl == 0)|base.B2i32(aw == 0) != 0 {
		goto ao
	}
ap:
	cu = m.G1
	if cu == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cF = m.G1
	if cF == 1 {
		k = ab
		l = c
		n = v
		o = e
		p = w
		q = 4
		goto a
	}
	goto H
ak:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ac = ck
	goto al
aq:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + ax
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ac
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + ax
	goto f
am:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aw = cs
	goto an
ao:
	m.StepsLeft = b - 1
	Fn6623(m, ac)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto aq
	}
	goto ap
I:
	m.StepsLeft = b
	return c
J:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16834180)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		k = B
		l = c
		n = C
		o = e
		p = D
		q = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var e, F, G, H, I, J, c, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, h, j, k, l, n, o, p, q, r, x, s int32
	var t, u, v, Z, aa, ab, ac, ad, ae, af, y, ag, z, f, A, ah int32
	var ai, w, B, C, i, aj, D, ak, al, E, b, am, an, ao, ap, aq int32
	var ar, as, at, d, au, av, aw int32
	var ax, ay, az, aA, aB, aC int64
	e = 0
	F = m.G1
	if F == 2 {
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
	r = l8
	x = e
	s = e
	t = e
	u = e
	v = e
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	y = e
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	f = x
	A = e
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
i:
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(y == D) != 0 {
		goto j
	}
	E = f
k:
	b = E
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 56
	J = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+36))
	U = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	W = *(*int32)(unsafe.Add(a, uint32(c)+48))
	X = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = K
	j = Y
	k = L
	l = N
	n = P
	o = R
	p = S
	q = U
	r = V
	x = X
	s = W
	t = T
	u = Q
	v = O
	goto c
n:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 56
	m.StepsLeft = g
	return 0
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	y = af
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	f = z
	A = base.B2i32(z == 0)
	goto g
h:
	if A != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	B = ai - w
	C = f + w
	i = (-12 - C) & 3
	if uint32(B) < uint32(i) {
		goto a
	}
	if !(uint32(B-i) < 72) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = i + w + 72
		b = i + (C + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = g - 1
	ak = Fn9175(m, h, 72, 4)
	a = m.M
	g = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto n
	}
	E = ak
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	an = 19
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(an)
	ax = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	m.StepsLeft = g
	return b
}
func Fn9354(m *base.Module, l0 int32, l1 int32) int32 {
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
	aG = Fn9175(m, p, h, 4)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[77]))
	B = a2
	goto J
K:
	Z = 1
	m.StepsLeft = c - 1
	a4 = Fn9807(m, 17001842, 33, Z, B)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == Z {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, c int32
	var h, e, N, O, E, F, G, an, ao, ap, aq, ar, as, at, j, au int32
	var P, av, p, i, aw, Q, R, ax, ay, q, k, l, n, az, S, aA int32
	var aB, aC, r, aD, aE, T, aF, U, aG, V, W, X, H, aH, Y, aI int32
	var o, I, aJ, Z, J, aK, aL, s, t, K, u, v, aM, aN, aO, aP int32
	var L, aQ, aR, aS, aT, w, x, y, z, A, B, C, D, aU, aV, aW int32
	var aX, aY, aZ, f, a0, a1, a2 int32
	_ = aR
	g = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	c = l0
	h = l1
	e = l2
	N = g
	O = g
	E = g
	F = g
	G = g
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	j = g
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	p = N
	i = O
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	q = p
	k = E
	l = F
	n = G
j:
	az = m.G1
	S = 0
	if base.B2i32(az == S)|base.B2i32(j == S) != 0 {
		goto k
	}
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
	r = q
n:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	U = r
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
r:
	V = U
	W = k
	X = l
	H = n
s:
	aH = m.G1
	if aH == 0 {
		goto t
	}
	o = h
	I = i
u:
	aJ = m.G1
	if aJ == 0 {
		goto v
	}
	s = e
	t = V
	K = I
	u = W
	v = X
w:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	L = s
A:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aT = m.G1
	if aT == 0 {
		goto D
	}
b:
	m.StepsLeft = b
	return
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = af
	h = am
	e = ag
	N = ah
	O = ai
	E = aj
	F = ak
	G = al
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = D
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 32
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
	j = at
	goto f
g:
	P = h + 48
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	p = base.B2i32(av == 0)
	i = P
	goto h
i:
	if p != 0 {
		V = p
		W = E
		X = F
		H = G
		goto s
	}
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+172)))
	ay = *(*int32)(unsafe.Add(a, uint32(e+8)))
	q = ay - R
	k = c + Q
	l = c + 276
	n = R - ax
	goto j
k:
	m.StepsLeft = b - 1
	Fn9220(m, k, l, n, q, 203)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		w = h
		x = e
		y = q
		z = i
		A = k
		B = l
		C = n
		D = 0
		goto a
	}
	goto l
m:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aC
	goto n
o:
	m.StepsLeft = b - 1
	aE = Fn9252(m, r, 5000, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	aF = m.G1
	if aF == T {
		w = h
		x = e
		y = r
		z = i
		A = k
		B = l
		C = n
		D = T
		goto a
	}
	U = aE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto r
t:
	Y = h + 68
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = Y
	I = base.B2i32(aI == 0)
	goto u
v:
	if I != 0 {
		goto b
	}
	Z = 4
	J = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	aK = *(*int32)(unsafe.Add(a, uint32(c+172)))
	aL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	s = aL - J
	t = c + Z
	K = J
	u = c + 276
	v = J - aK
	goto w
x:
	m.StepsLeft = b - 1
	Fn9220(m, t, u, v, s, 204)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		w = o
		x = s
		y = t
		z = K
		A = u
		B = v
		C = H
		D = 2
		goto a
	}
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	L = aP
	goto A
B:
	m.StepsLeft = b - 1
	aR = Fn9252(m, L, 5000, c)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		w = o
		x = L
		y = t
		z = K
		A = u
		B = v
		C = H
		D = 3
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto b
}
func Fn9479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, e int32
	var q, O, P, r, ac, Q, s, aR, aS, aT, aU, aV, aW, aX, j, aY int32
	var aZ, t, k, a0, ad, ae, a1, a2, a3, a4, a5, af, a6, a7, u, l int32
	var a8, a9, ba, bb, bc, bd, be, ag, bf, bg, ah, bh, bi, ai, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, aj, bt, bu, bv, ak, bw, h, bx int32
	var al, v, w, by, am, an, c, i, x, n, bz, bA, ao, o, ap, R int32
	var bB, S, bC, bD, aq, T, p, bE, bF, y, bG, bH, bI, bJ, bK, bL int32
	var z, bM, bN, bO, bP, A, U, V, W, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, ar, as, bY, bZ, at, b0, b1, b2, b3, b4, b5, b6, B, b7, b8 int32
	var b9, au, ca, X, cb, Y, av, aw, ax, ay, cc, C, cd, az, ce, cf int32
	var cg, ch, ci, D, cj, ck, cl, cm, E, Z, aa, ab, cn, co, cp, cq int32
	var cr, cs, ct, cu, aA, cv, cw, aB, cx, cy, cz, cA, cB, cC, cD, F int32
	var cE, cF, cG, aC, cH, aD, cI, G, H, I, J, K, L, N, cJ, cK int32
	var cL, cM, cN, cO, f, cP, cQ, cR int32
	g = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	e = l0
	q = l1
	O = l2
	P = g
	r = g
	ac = g
	Q = g
	s = g
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	j = g
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	t = O
	k = ac
k:
	a0 = m.G1
	ad = 0
	if base.B2i32(a0 == ad)|base.B2i32(j == ad) != 0 {
		goto l
	}
	h = Q
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	v = t
	w = P
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	c = v
	i = w
	x = r
	n = s
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	R = x
s:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	aq = i
u:
	T = R
	p = aq
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	y = e
x:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	X = y
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	Y = X
	av = c
	aw = p
	ax = T
	ay = n
B:
	cc = m.G1
	if cc != 0 {
		goto C
	}
	C = Y + 4
D:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	aD = C
F:
	cI = m.G1
	if cI == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aJ
	q = aQ
	O = aK
	P = aL
	r = aM
	ac = aN
	Q = aO
	s = aP
	goto g
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = N
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = L
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 32
	m.StepsLeft = b
	return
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
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	t = aZ
	k = e + 364
	goto k
l:
	ae = 0
	a1 = m.G1
	if a1 == 2 {
		goto I
	}
	u = k
	l = t
J:
	a8 = m.G1
	if a8 == 2 {
		goto K
	}
	ag = ae
L:
	bf = m.G1
	bg = m.G1
	if bg != 0 {
		goto M
	}
	ah = base.B2i32(l == 0)
N:
	if bf|ah == 0 {
		goto O
	}
P:
	bi = m.G1
	ai = 0
	if base.B2i32(bi == ai)|base.B2i32(ag == ai) != 0 {
		goto Q
	}
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		G = e
		H = t
		I = P
		J = r
		K = Q
		L = s
		N = 0
		goto a
	}
	h = ak
	goto m
I:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	u = a6
	l = a7
	goto J
V:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = u
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = l
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	ak = 0
	goto b
K:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ag = be
	goto L
M:
	ah = ae
	goto N
O:
	bh = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if uint32(l) <= uint32(bh) {
		goto T
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn9746(m, 16864056, 16908493, 310, 16793404)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto V
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bm = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ak = bm + l<<3 - 8
	goto b
n:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	v = al
	w = base.B2i32(al == 0)
	goto o
p:
	if w != 0 {
		Y = e
		av = v
		aw = w
		ax = r
		ay = s
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	c = v - 1
	i = an
	x = base.B2i32(an == 0)
	n = am
	goto q
r:
	if x != 0 {
		ap = x
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ao = i + 8
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(bA-o) < uint32(c) {
		ap = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c + o
	T = o
	p = i + o + 12
	goto v
c:
	R = ap
	goto s
t:
	S = 1
	m.StepsLeft = b - 1
	bC = Fn9175(m, n, c, S)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == S {
		G = e
		H = c
		I = i
		J = R
		K = h
		L = n
		N = S
		goto a
	}
	aq = bC
	goto u
w:
	if c != 0 {
		goto W
	}
X:
	y = e + 4
	goto x
W:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, p, bF, c)
	goto X
y:
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	A = y
	U = k
	V = p
	W = c
Z:
	bQ = m.G1
	bR = m.G1
	if bR == 2 {
		goto aa
	}
	ar = 0
ab:
	if base.B2i32(bQ == 0)|base.B2i32(ar == 0) != 0 {
		goto ac
	}
	at = A
ad:
	b0 = m.G1
	if b0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		G = y
		H = c
		I = p
		J = T
		K = h
		L = n
		N = 2
		goto a
	}
	X = au
	goto z
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	bN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bM
	U = bN
	V = bO
	W = bP
	goto Z
af:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = W
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	au = 0
	goto d
aa:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ar = bX
	goto ab
ac:
	as = 1
	m.StepsLeft = b - 1
	bY = Fn9214(m, A, U, V, W, as)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == as {
		goto af
	}
	at = bY
	goto ad
ae:
	au = at
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	m.StepsLeft = b
	return
C:
	C = Y
	goto D
E:
	az = 0
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	E = C
	Z = k
	aa = 18105432
	ab = az
ah:
	cn = m.G1
	co = m.G1
	if co == 2 {
		goto ai
	}
	aA = az
aj:
	if base.B2i32(cn == 0)|base.B2i32(aA == 0) != 0 {
		goto ak
	}
	aB = E
al:
	cx = m.G1
	if cx == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cH = m.G1
	if cH == 1 {
		G = C
		H = av
		I = aw
		J = ax
		K = h
		L = ay
		N = 3
		goto a
	}
	aD = aC
	goto F
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	ck = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = cj
	Z = ck
	aa = cl
	ab = cm
	goto ah
an:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ab
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	aC = 0
	goto e
ai:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aA = cu
	goto aj
ak:
	m.StepsLeft = b - 1
	cv = Fn9214(m, E, Z, aa, ab, 2)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto an
	}
	aB = cv
	goto al
am:
	aC = aB
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	goto H
}
func Fn9532(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, d, ak, al, am, an, ao, ap, aq, b, t int32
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
	b = l1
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
	m.StepsLeft = c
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
	b = ak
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
	*(*int32)(unsafe.Add(a, uint32(g))) = b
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
	u = ax
	goto h
i:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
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
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(b+8)))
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
	m.StepsLeft = c - 1
	aF = Fn9175(m, o, j, 4)
	a = m.M
	c = m.StepsLeft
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
	aI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = aI << 3
	if P == 0 {
		goto d
	}
	base.MemoryCopy(m, r, i, P)
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b+8))) = p
	aJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Q = aJ
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = s + 1
	br = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(x+s<<3))) = br
	m.StepsLeft = c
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
	a1 = *(*int32)(unsafe.Add(a, _consts[77]))
	C = a1
	goto G
H:
	X = 1
	m.StepsLeft = c - 1
	a3 = Fn9807(m, 17001842, 33, X, C)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == X {
		goto L
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var j, k, v, B, C, D, E, F, G, ao, ap, aq, ar, as, at, au int32
	var w, av, H, I, aw, x, y, J, n, ax, K, o, L, N, d, g int32
	var ay, az, aA, z, p, aB, aC, aD, q, r, aE, O, aF, aG, l, aH int32
	var aI, s, aJ, aK, P, aL, h, aM, aN, aO, A, Q, aP, aQ, R, S int32
	var T, t, aR, aS, aT, u, U, V, aU, W, i, aV, X, Y, Z, aW int32
	var aX, aY, aZ, a0, a1, e, a2, a3, a4 int32
	f = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	j = l0
	k = l1
	v = l2
	B = f
	C = f
	D = f
	E = f
	F = f
	G = f
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	w = f
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	x = B
	y = D
	J = E
	n = F
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	K = y
	o = G
j:
	L = x
	N = C
	d = K
	g = J
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto l
	}
	z = L
	p = N
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	q = z
	r = p
o:
	aE = m.G1
	O = 0
	if base.B2i32(aE == O)|base.B2i32(w == O) != 0 {
		goto p
	}
	l = q
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	s = r
s:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	h = s
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
w:
	T = l
	t = h
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	W = d
z:
	i = W
a:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 36
	ae = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = af
	k = an
	v = ag
	B = ah
	C = ai
	D = aj
	E = ak
	F = al
	G = am
	goto d
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = Z
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 36
	m.StepsLeft = b
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	w = au
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = j + 16
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	x = base.B2i32(uint32(aw) <= uint32(H))
	y = 0
	J = H
	n = I
	goto h
i:
	if x != 0 {
		i = y
		goto a
	}
	K = 0
	o = j + 40
	goto j
l:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = base.B2i32(base.B2i32(uint32((az-48)&255) < 10) == 0)
	p = aA
	goto m
n:
	if z == 0 {
		goto B
	}
	if 0 <= base.I32_extend8_s(p) {
		i = d
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	q = aD
	r = aC - g
	goto o
B:
	T = 1
	t = p
	goto x
p:
	m.StepsLeft = b - 1
	aF = Fn9230(m, q, g, r)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		X = q
		Y = r
		Z = 0
		goto b
	}
	l = aF
	goto q
r:
	if l == 0 {
		i = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	s = aI
	goto s
t:
	m.StepsLeft = b - 1
	aK = Fn9229(m, s, g, l)
	a = m.M
	b = m.StepsLeft
	P = 1
	aL = m.G1
	if aL == P {
		X = l
		Y = s
		Z = P
		goto b
	}
	h = aK
	goto u
v:
	if h < 0 {
		i = d
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+472)))
	if uint32(h) <= 130047 {
		goto C
	}
	S = 0
D:
	if S == 0 {
		i = d
		goto a
	}
	goto w
C:
	A = 3
	Q = 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(Q)%32)))+uint32(_consts[78]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(A)%32))&31|aP<<5)+uint32(_consts[79]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h&7|aQ<<(uint(A)%32))+uint32(_consts[80]))))
	S = base.B2i32(uint32(int32(uint32(R&240)>>4)) <= uint32(aO)) & int32(uint32(R&Q)>>(uint(A)%32))
	goto D
y:
	aS = base.I32_div_u_s(-2147483601-t, int32(10))
	if uint32(aS) < uint32(d) {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	u = T + aT
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	U = d*10 + t - 48
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = base.B2i32(uint32(u) < uint32(V))
	if uint32(u) < uint32(V) {
		L = aU
		N = t
		d = U
		g = u
		goto k
	}
	W = U
	goto z
E:
	m.StepsLeft = b
	return 0
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	m.StepsLeft = b
	return base.B2i32(uint32(i) < 100001)
}
func Fn9566(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ac, ad, ae, af, ag, q, ah, ai, aj, ak, k, d, G, H, al int32
	var am, an, ao, ap, aq, ar, e, as, I, o, l, at, J, au, K, av int32
	var aw, L, y, r, ax, N, c, O, z, ay, az, s, aA, P, aB, aC int32
	var Q, A, n, t, aD, aE, aF, aG, f, aH, aI, aJ, aK, u, aL, aM int32
	var aN, aO, v, aP, aQ, aR, R, aS, aT, p, aU, aV, aW, B, S, T int32
	var U, V, aX, C, D, E, aY, W, aZ, a0, a1, a2, a3, a4, a5, X int32
	var a6, a7, a8, a9, ba, bb, bc, Y, bd, be, F, bf, Z, aa, bg, bh int32
	var bi, bj, bk, bl, bm, bn, ab, bo, bp, bq, br, bs, bt, bu, g, h int32
	var i, j, bv, bw, bx, by, bz, bA, w, bB, bC, bD int32
	_ = bg
	x = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	k = l0
	d = l1
	G = x
	H = x
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	e = x
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	o = G
	l = H
h:
	at = m.G1
	if l != 0 {
		goto i
	}
	J = 1
j:
	if J == 0 {
		C = k
		D = o
		E = l
		goto b
	}
	au = m.G1
	K = 0
	if base.B2i32(au == K)|base.B2i32(e == K) != 0 {
		goto k
	}
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	y = k
	r = o
n:
	ax = m.G1
	if r != 0 {
		goto o
	}
	N = 1
p:
	if N != 0 {
		goto q
	}
	T = y
	U = r
	V = l
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	C = T
	D = U
	E = V
b:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 7) != 0 {
		goto t
	}
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	m.StepsLeft = b
	return
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	k = ah
	d = ai
	G = aj
	H = ak
	goto d
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = j
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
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
	e = ar
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	o = I
	l = base.B2i32(I == -1)
	goto h
i:
	J = at
	goto j
k:
	m.StepsLeft = b - 1
	Fn9192(m, d, o)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		g = k
		h = o
		i = l
		j = 0
		goto a
	}
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(k+4)))
	y = L
	r = base.B2i32(L == 0)
	goto n
o:
	N = ax
	goto p
q:
	c = y
	O = r
	z = l
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto x
	}
	s = O
y:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	n = s
	t = z
C:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
E:
	aF = m.G1
	if aF == 0 {
		goto F
	}
	f = t
G:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	aJ = m.G1
	if aJ == 0 {
		goto J
	}
	u = n
K:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
	v = u
O:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	aR = m.G1
	if aR == 0 {
		goto R
	}
	p = v
S:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	aW = m.G1
	if aW == 0 {
		goto V
	}
	S = c
W:
	T = S
	U = p
	V = f
	goto r
x:
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	s = az
	goto y
z:
	m.StepsLeft = b - 1
	Fn9192(m, d, s)
	a = m.M
	b = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		g = c
		h = s
		i = z
		j = P
		goto a
	}
	goto A
B:
	Q = c + 16
	A = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if A == -1 {
		C = c
		D = A
		E = Q
		goto b
	}
	n = A
	t = Q
	goto C
D:
	m.StepsLeft = b - 1
	Fn9192(m, d, n)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		g = c
		h = n
		i = t
		j = 2
		goto a
	}
	goto E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	f = aG
	goto G
H:
	m.StepsLeft = b - 1
	Fn9185(m, d, f, n)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = c
		h = n
		i = f
		j = 3
		goto a
	}
	goto I
J:
	aK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	u = aK
	goto K
L:
	m.StepsLeft = b - 1
	Fn9192(m, d, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		g = c
		h = u
		i = f
		j = 4
		goto a
	}
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = aO
	goto O
P:
	m.StepsLeft = b - 1
	Fn9192(m, d, v)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = c
		h = v
		i = f
		j = 5
		goto a
	}
	goto Q
R:
	R = 12
	aS = *(*int32)(unsafe.Add(a, uint32(c+R)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS*R)+uint32(_consts[81]))))
	p = aT
	goto S
T:
	m.StepsLeft = b - 1
	Fn9191(m, d, p)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = c
		h = p
		i = f
		j = 6
		goto a
	}
	goto U
V:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != 0 {
		c = B
		O = p
		z = f
		goto w
	}
	S = B
	goto W
s:
	m.StepsLeft = b
	return
t:
	W = 0
	aZ = m.G1
	if aZ == 2 {
		goto X
	}
	X = W
Y:
	a6 = m.G1
	if a6 == 2 {
		goto Z
	}
	Y = W
aa:
	bd = m.G1
	if bd == 0 {
		goto ab
	}
	F = X
ac:
	bf = m.G1
	Z = 0
	if base.B2i32(bf == Z)|base.B2i32(Y == Z) != 0 {
		goto ad
	}
ae:
	bi = m.G1
	if bi == 0 {
		goto af
	}
ag:
	bt = m.G1
	if bt == 1 {
		g = C
		h = D
		i = E
		j = 7
		goto a
	}
	goto u
X:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	X = a5
	goto Y
ah:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ab
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = F
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + ab
	goto ag
Z:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	Y = bc
	goto aa
ab:
	be = *(*int32)(unsafe.Add(a, _consts[77]))
	F = be
	goto ac
ad:
	aa = 1
	m.StepsLeft = b - 1
	bg = Fn9807(m, 17001842, 33, aa, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == aa {
		goto ah
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aD, aE, aF, aG, aH, o, aI, aJ, aK, aL, aM, p, q, T, B int32
	var C, aN, aO, aP, aQ, aR, aS, aT, g, aU, aV, U, f, aW, V, W int32
	var aX, aY, aZ, a0, a1, a2, a3, D, a4, a5, a6, a7, a8, a9, ba, bb int32
	var X, Y, bc, bd, w, be, bf, bg, bh, bi, bj, Z, bk, bl, bm, bn int32
	var bo, aa, bp, c, bq, x, br, bs, ab, bt, r, bu, ac, bv, ad, ae int32
	var bw, af, bx, n, s, E, by, ag, bz, bA, bB, bC, bD, bE, bF, F int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, ah, ai, bO, bP, aj, bQ, bR, bS int32
	var bT, bU, bV, ak, bW, bX, bY, bZ, b0, al, b1, d, b2, am, b3, b4 int32
	var b5, b6, b7, t, b8, b9, ca, cb, cc, G, H, I, J, K, cd, ce int32
	var cf, cg, ch, ci, cj, L, ck, an, cl, cm, y, cn, ao, co, cp, ap int32
	var aq, cq, cr, cs, ct, cu, cv, u, cw, cx, cy, ar, cz, e, cA, cB int32
	var cC, as, cD, z, cE, cF, cG, at, N, au, av, O, aw, ax, ay, cH int32
	var P, az, cI, cJ, aA, cK, cL, cM, Q, cN, cO, R, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, S, cX, cY, cZ, c0, c1, c2, c3, c4, aB, c5, c6 int32
	var c7, c8, c9, da, db, aC, dc, dd, de, df, dg, dh, di, dj, h, i int32
	var j, k, l, dk, dl, dm, dn, do, dp, v, dq, dr, ds int32
	A = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	p = l0
	q = l1
	T = l2
	B = A
	C = A
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	g = A
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	f = T
k:
	aW = m.G1
	V = 0
	if base.B2i32(aW == V)|base.B2i32(g == V) != 0 {
		goto l
	}
	c = C
m:
	bq = m.G1
	if bq != 0 {
		goto n
	}
	x = f + 12
o:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	r = q
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	n = p
	s = r
	E = x
s:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	d = E
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 3) != 0 {
		goto v
	}
	e = s
w:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 4) != 0 {
		goto x
	}
	as = n
y:
	cD = m.G1
	if cD != 0 {
		goto z
	}
	z = f + 4
A:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 5) != 0 {
		goto B
	}
C:
	cG = m.G1
	if cG == 0 {
		goto D
	}
	Q = z
E:
	cN = m.G1
	if cN == 0 {
		goto F
	}
	R = Q
G:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 6) != 0 {
		goto H
	}
I:
	di = m.G1
	if di == 0 {
		goto J
	}
K:
	dj = m.G1
	if dj == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = aI
	q = aM
	T = aJ
	B = aK
	C = aL
	goto g
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = l
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 20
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
	g = aT
	goto i
j:
	aV = m.G0
	U = aV - 16
	m.G0 = U
	f = U
	goto k
l:
	W = 0
	aX = m.G1
	if aX == 2 {
		goto M
	}
	D = W
N:
	a4 = m.G1
	a5 = m.G1
	if a5 == 2 {
		goto O
	}
	X = W
P:
	if base.B2i32(a4 == 0)|base.B2i32(X == 0) != 0 {
		goto Q
	}
	w = D
R:
	be = m.G1
	if be == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bp = m.G1
	if bp == 1 {
		h = p
		i = q
		j = B
		k = C
		l = 0
		goto a
	}
	c = aa
	goto m
M:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	D = a3
	goto N
T:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + Z
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = D
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + Z
	aa = 0
	goto b
O:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	X = bb
	goto P
Q:
	Y = 1
	m.StepsLeft = b - 1
	bc = Fn4468(m, Y, 52)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == Y {
		goto T
	}
	w = bc
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 1
	aa = w
	goto b
n:
	x = B
	goto o
p:
	m.StepsLeft = b - 1
	bs = Fn9611(m, p, q, c, x)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bt = m.G1
	if bt == ab {
		h = p
		i = q
		j = x
		k = c
		l = ab
		goto a
	}
	r = bs
	goto q
r:
	ac = r + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ad = 0
	ae = base.B2i32(bv&32 == ad)
	if ae == ad {
		goto U
	}
	af = ac
V:
	bx = *(*int32)(unsafe.Add(a, uint32(r+12)))
	n = af
	s = bx
	E = ae
	goto s
U:
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = bw
	goto V
t:
	ag = 0
	bz = m.G1
	if bz == 2 {
		goto W
	}
	F = ag
X:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	ah = ag
Z:
	if base.B2i32(bG == 0)|base.B2i32(ah == 0) != 0 {
		goto aa
	}
	aj = F
ab:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b1 = m.G1
	if b1 == 1 {
		h = n
		i = s
		j = E
		k = c
		l = 2
		goto a
	}
	d = al
	goto u
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	F = bF
	goto X
ad:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ak
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = F
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + ak
	al = 0
	goto c
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ah = bN
	goto Z
aa:
	ai = 1
	m.StepsLeft = b - 1
	bO = Fn4468(m, ai, 12)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == ai {
		goto ad
	}
	aj = bO
	goto ab
ac:
	al = aj
	goto c
v:
	am = 0
	b3 = m.G1
	if b3 == 2 {
		goto ae
	}
	G = d
	H = n
	I = s
	J = c
	K = am
af:
	cd = m.G1
	if cd == 2 {
		goto ag
	}
	L = am
ah:
	ck = m.G1
	an = 0
	if base.B2i32(ck == an)|base.B2i32(L == an) != 0 {
		goto ai
	}
	y = K
aj:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(L == 1) != 0 {
		goto ak
	}
al:
	cp = m.G1
	if cp == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cz = m.G1
	if cz == 1 {
		h = n
		i = s
		j = d
		k = c
		l = 3
		goto a
	}
	e = ar
	goto w
ae:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	G = b8
	H = b9
	I = ca
	J = cb
	K = cc
	goto af
e:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aq
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ap
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	ar = 0
	goto d
ag:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	L = cj
	goto ah
ai:
	m.StepsLeft = b - 1
	cl = Fn4585(m, 576)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		ap = K
		aq = 0
		goto e
	}
	y = cl
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn9356(m, G, y, H, I, J)
	a = m.M
	b = m.StepsLeft
	ao = 1
	co = m.G1
	if co == ao {
		ap = y
		aq = ao
		goto e
	}
	goto al
am:
	ar = y
	goto d
x:
	m.StepsLeft = b - 1
	cB = Fn9363(m, e)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		h = n
		i = e
		j = d
		k = c
		l = 4
		goto a
	}
	as = cB
	goto y
z:
	z = as
	goto A
B:
	m.StepsLeft = b - 1
	Fn9615(m, z, e, c, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = z
		i = e
		j = d
		k = c
		l = 5
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn9197(m, e+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9177(m, e+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9177(m, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, e)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != 0 {
		goto an
	}
ao:
	av = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if av != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, d)
	a = m.M
	b = m.StepsLeft
	ax = 0
	ay = c + 32
	cH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cH != 0 {
		goto ar
	}
as:
	cL = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn4608(m, cL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	cM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = base.B2i32(cM == 0)
	goto E
an:
	N = at
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4608(m, N)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		N = au
		goto at
	}
	goto ao
ap:
	O = av
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn4608(m, O)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		O = aw
		goto au
	}
	goto aq
ar:
	P = ax
	az = ax
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c+36)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+P+4)))
	m.StepsLeft = b - 1
	Fn4608(m, cJ)
	a = m.M
	b = m.StepsLeft
	aA = az + 1
	cK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(aA) < uint32(cK) {
		P = P + 12
		az = aA
		goto av
	}
	goto as
F:
	if Q != 0 {
		goto K
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = cO
	goto G
H:
	cQ = m.G1
	if cQ == 2 {
		goto aw
	}
	S = R
ax:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto ay
	}
	aB = 0
az:
	if base.B2i32(cX == 0)|base.B2i32(aB == 0) != 0 {
		goto aA
	}
aB:
	c6 = m.G1
	if c6 == 0 {
		goto aC
	}
aD:
	dh = m.G1
	if dh == 1 {
		h = R
		i = e
		j = d
		k = c
		l = 6
		goto a
	}
	goto I
aw:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	S = cW
	goto ax
aE:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + aC
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = S
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + aC
	goto aD
ay:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aB = c4
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4127(m, S, 6, 10)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
}
func Fn9780(m *base.Module, l0 float64) float64 {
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
	K = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	r = base.F64_add(K, base.F64_convert_i64_s(i>>52))
	s = *(*float64)(unsafe.Add(a, _consts[82]))
	L = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	N = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	O = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	c = base.F64_mul(L, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(h-i&-4503599627370496), N), O))
	t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	u = base.F64_mul(s, t)
	v = base.F64_add(r, u)
	f = base.F64_mul(c, c)
	P = *(*float64)(unsafe.Add(a, _consts[98]))
	Q = *(*float64)(unsafe.Add(a, _consts[99]))
	R = *(*float64)(unsafe.Add(a, _consts[100]))
	S = *(*float64)(unsafe.Add(a, _consts[101]))
	T = *(*float64)(unsafe.Add(a, _consts[102]))
	U = *(*float64)(unsafe.Add(a, _consts[103]))
	V = *(*float64)(unsafe.Add(a, _consts[93]))
	w = base.F64_add(v, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(base.F64_mul(f, f), base.F64_add(base.F64_mul(c, P), Q)), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(c, R), S)), base.F64_add(base.F64_mul(c, T), U)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(c, t), s), base.F64_mul(V, c)), base.F64_add(u, base.F64_sub(r, v)))))
d:
	return w
a:
	j = *(*float64)(unsafe.Add(a, _consts[82]))
	b = base.F64_add(l0, float64(-1))
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(b) & -4294967296)
	l = base.F64_mul(j, k)
	e = base.F64_mul(b, b)
	z = *(*float64)(unsafe.Add(a, _consts[83]))
	A = *(*float64)(unsafe.Add(a, _consts[84]))
	n = base.F64_mul(e, base.F64_add(base.F64_mul(b, z), A))
	o = base.F64_add(l, n)
	p = base.F64_mul(e, e)
	B = *(*float64)(unsafe.Add(a, _consts[85]))
	C = *(*float64)(unsafe.Add(a, _consts[86]))
	D = *(*float64)(unsafe.Add(a, _consts[87]))
	E = *(*float64)(unsafe.Add(a, _consts[88]))
	F = *(*float64)(unsafe.Add(a, _consts[89]))
	G = *(*float64)(unsafe.Add(a, _consts[90]))
	H = *(*float64)(unsafe.Add(a, _consts[91]))
	I = *(*float64)(unsafe.Add(a, _consts[92]))
	J = *(*float64)(unsafe.Add(a, _consts[93]))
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
