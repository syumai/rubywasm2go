package p126

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p116"
	"unsafe"
)

func Fn60(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, o, aN, aO, aP, aQ, aR, Y, Z, aa, e int32
	var c, aS, aT, aU, aV, aW, aX, aY, d, aZ, a0, ab, a1, a2, p, q int32
	var l, a3, ac, a4, ad, a5, a6, H, a7, x, a8, a9, ba, bb, bc, bd int32
	var ae, be, bf, y, I, bg, bh, bi, bj, bk, bl, bm, bn, af, J, ag int32
	var bo, bp, ah, bq, br, bs, bt, bu, bv, bw, ai, bx, by, bz, aj, ak int32
	var bA, r, bB, bC, s, bD, al, bE, bF, bG, K, bH, z, bI, am, bJ int32
	var bK, n, bL, bM, t, bN, an, bO, ao, bP, bQ, L, bR, u, bS, A int32
	var bT, bU, bV, bW, bX, B, bY, bZ, b0, b1, N, ap, aq, O, b2, b3 int32
	var b4, b5, b6, b7, b8, P, b9, ar, ca, Q, C, cb, cc, D, cd, as int32
	var at, ce, cf, v, cg, ch, ci, R, S, cj, ck, au, cl, av, cm, aw int32
	var ax, ay, az, cn, co, cp, cq, cr, cs, E, ct, cu, cv, aA, cw, F int32
	var cx, aB, cy, cz, cA, cB, cC, T, cD, cE, cF, G, U, aC, cG, cH int32
	var cI, cJ, cK, cL, cM, aD, cN, cO, V, cP, aE, aF, cQ, cR, aG, cS int32
	var cT, cU, cV, cW, cX, cY, W, cZ, c0, c1, aH, c2, X, c3, c4, c5 int32
	var c6, c7, f, g, h, i, j, c8, c9, da, db, dc, dd, w, de, df int32
	var dg int32
	_ = c5
	k = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	Y = k
	Z = k
	aa = k
	e = k
	c = k
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	d = k
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	p = Y
	q = Z
	l = aa
k:
	a3 = m.G1
	if p != 0 {
		goto l
	}
	ac = 1
m:
	if ac != 0 {
		goto n
	}
	x = p
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	r = q
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	s = x
s:
	bD = m.G1
	if s != 0 {
		goto t
	}
	al = 1
u:
	if al != 0 {
		goto v
	}
	z = s
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	n = r
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	t = z
A:
	bN = m.G1
	if t != 0 {
		goto B
	}
	an = 1
C:
	if an != 0 {
		goto D
	}
	u = t
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 5) != 0 {
		goto F
	}
	F = e
G:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 6) != 0 {
		goto H
	}
	X = c
I:
	c3 = m.G1
	if c3 == 0 {
		goto J
	}
K:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 7) != 0 {
		goto L
	}
M:
	c7 = m.G1
	if c7 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Y = aN
	Z = aR
	aa = aO
	e = aP
	c = aQ
	goto g
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = j
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = b
	return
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
	ab = a0 - 16
	m.G0 = ab
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	p = a2
	q = a1
	l = ab
	goto k
l:
	ac = a3
	goto m
n:
	a4 = m.G1
	ad = 0
	if base.B2i32(a4 == ad)|base.B2i32(d == ad) != 0 {
		goto P
	}
	H = p
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
S:
	x = H
	goto o
P:
	m.StepsLeft = b - 1
	a5 = Fn7939(m, 16928050, 16)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = p
		g = q
		h = e
		i = c
		j = 0
		goto a
	}
	H = a5
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	goto S
p:
	a9 = m.G1
	if a9 == 2 {
		goto T
	}
	y = q
	I = x
U:
	bg = m.G1
	bh = m.G1
	if bh == 2 {
		goto V
	}
	af = 0
W:
	if base.B2i32(bg == 0)|base.B2i32(af == 0) != 0 {
		goto X
	}
	ah = y
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = 1
	bA = m.G1
	if bA == ak {
		f = x
		g = q
		h = e
		i = c
		j = ak
		goto a
	}
	r = aj
	goto q
T:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = be
	I = bf
	goto U
aa:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = J
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = I
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	aj = 0
	goto b
V:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	af = bn
	goto W
X:
	J = 0
	ag = 1
	m.StepsLeft = b - 1
	bo = Fn8538(m, y, I, J, ag, J)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == ag {
		goto aa
	}
	ah = bo
	goto Y
Z:
	aj = ah
	goto b
r:
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	s = bC
	goto s
t:
	al = bD
	goto u
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto ab
	}
	K = s
ac:
	bH = m.G1
	if bH == 0 {
		goto ad
	}
ae:
	z = K
	goto w
ab:
	m.StepsLeft = b - 1
	bF = Fn7939(m, 16832877, 3)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = s
		g = r
		h = e
		i = c
		j = 2
		goto a
	}
	K = bF
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[2])) = K
	goto ae
x:
	am = 0
	m.StepsLeft = b - 1
	bJ = Fn8625(m, r, z, am, am)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		f = z
		g = r
		h = e
		i = c
		j = 3
		goto a
	}
	n = bJ
	goto y
z:
	bM = *(*int32)(unsafe.Add(a, _consts[3]))
	t = bM
	goto A
B:
	an = bN
	goto C
D:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 4) != 0 {
		goto af
	}
	L = t
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
ai:
	u = L
	goto E
af:
	ao = 4
	m.StepsLeft = b - 1
	bP = Fn7939(m, 16850902, ao)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = t
		g = n
		h = e
		i = c
		j = ao
		goto a
	}
	L = bP
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[3])) = L
	goto ai
F:
	A = 0
	bT = m.G1
	if bT == 2 {
		goto aj
	}
	N = 17013952
	ap = A
	aq = A
	O = A
ak:
	b2 = m.G1
	if b2 == 2 {
		goto al
	}
	P = A
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	Q = ap
	C = aq
ao:
	cb = m.G1
	if cb == 0 {
		goto ap
	}
	D = N
aq:
	cd = m.G1
	as = 0
	if base.B2i32(cd == as)|base.B2i32(P == as) != 0 {
		goto ar
	}
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
	v = D
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
	R = C
	S = O
aw:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(P == 1) != 0 {
		goto ax
	}
	av = v
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		f = u
		g = n
		h = e
		i = c
		j = 5
		goto a
	}
	F = aA
	goto G
aj:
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
	N = bY
	ap = b1
	aq = bZ
	O = b0
	goto ak
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = az
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Q
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aA = 0
	goto c
al:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	P = b8
	goto am
an:
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	ca = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	Q = ar
	C = base.B2i32(ca == 1)
	goto ao
ap:
	if C != 0 {
		v = N
		goto au
	}
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	D = cc
	goto aq
ar:
	at = 0
	m.StepsLeft = b - 1
	Fn3993(m, D, 16845613, at)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aw = D
		ax = C
		ay = O
		az = at
		goto d
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ci = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	R = ch
	S = ci
	goto aw
ax:
	m.StepsLeft = b - 1
	ck = Fn7527(m, R, v, S, Q)
	a = m.M
	b = m.StepsLeft
	au = 1
	cl = m.G1
	if cl == au {
		aw = v
		ax = R
		ay = S
		az = au
		goto d
	}
	av = ck
	goto ay
az:
	aA = av
	goto c
H:
	aB = 0
	cy = m.G1
	if cy == 2 {
		goto aA
	}
	G = 16909538
	U = 7
	aC = aB
aB:
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	aD = aB
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	V = aC
aF:
	cP = m.G1
	aE = 0
	if base.B2i32(cP == aE)|base.B2i32(aD == aE) != 0 {
		goto aG
	}
	aG = G
aH:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c2 = m.G1
	if c2 == 1 {
		f = u
		g = n
		h = F
		i = c
		j = 6
		goto a
	}
	X = aH
	goto I
aA:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(T)))
	cE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	G = cD
	U = cE
	aC = cF
	goto aB
aJ:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aF
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = G
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	aH = 0
	goto e
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aD = cM
	goto aD
aE:
	cO = *(*int32)(unsafe.Add(a, _consts[6]))
	V = cO
	goto aF
aG:
	aF = 0
	m.StepsLeft = b - 1
	cQ = Fn7552(m, V, G, U, aF)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aJ
	}
	aG = cQ
	goto aH
aI:
	aH = aG
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	goto K
L:
	m.StepsLeft = b - 1
	c5 = Fn8625(m, n, u, 2, l)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = u
		g = n
		h = F
		i = X
		j = 7
		goto a
	}
	goto M
N:
	m.G0 = l + 16
	goto O
}
func Fn61(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, o, aN, aO, aP, aQ, aR, Y, Z, aa, e int32
	var c, aS, aT, aU, aV, aW, aX, aY, d, aZ, a0, ab, a1, a2, p, q int32
	var l, a3, ac, a4, ad, a5, a6, H, a7, x, a8, a9, ba, bb, bc, bd int32
	var ae, be, bf, y, I, bg, bh, bi, bj, bk, bl, bm, bn, af, J, ag int32
	var bo, bp, ah, bq, br, bs, bt, bu, bv, bw, ai, bx, by, bz, aj, ak int32
	var bA, r, bB, bC, s, bD, al, bE, bF, bG, K, bH, z, bI, am, bJ int32
	var bK, n, bL, bM, t, bN, an, bO, ao, bP, bQ, L, bR, u, bS, A int32
	var bT, bU, bV, bW, bX, B, bY, bZ, b0, b1, N, ap, aq, O, b2, b3 int32
	var b4, b5, b6, b7, b8, P, b9, ar, ca, Q, C, cb, cc, D, cd, as int32
	var at, ce, cf, v, cg, ch, ci, R, S, cj, ck, au, cl, av, cm, aw int32
	var ax, ay, az, cn, co, cp, cq, cr, cs, E, ct, cu, cv, aA, cw, F int32
	var cx, aB, cy, cz, cA, cB, cC, T, cD, cE, cF, G, U, aC, cG, cH int32
	var cI, cJ, cK, cL, cM, aD, cN, cO, V, cP, aE, aF, cQ, cR, aG, cS int32
	var cT, cU, cV, cW, cX, cY, W, cZ, c0, c1, aH, c2, X, c3, c4, c5 int32
	var c6, c7, f, g, h, i, j, c8, c9, da, db, dc, dd, w, de, df int32
	var dg int32
	_ = c5
	k = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	Y = k
	Z = k
	aa = k
	e = k
	c = k
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	d = k
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	p = Y
	q = Z
	l = aa
k:
	a3 = m.G1
	if p != 0 {
		goto l
	}
	ac = 1
m:
	if ac != 0 {
		goto n
	}
	x = p
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	r = q
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	s = x
s:
	bD = m.G1
	if s != 0 {
		goto t
	}
	al = 1
u:
	if al != 0 {
		goto v
	}
	z = s
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	n = r
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	t = z
A:
	bN = m.G1
	if t != 0 {
		goto B
	}
	an = 1
C:
	if an != 0 {
		goto D
	}
	u = t
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 5) != 0 {
		goto F
	}
	F = e
G:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 6) != 0 {
		goto H
	}
	X = c
I:
	c3 = m.G1
	if c3 == 0 {
		goto J
	}
K:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 7) != 0 {
		goto L
	}
M:
	c7 = m.G1
	if c7 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Y = aN
	Z = aR
	aa = aO
	e = aP
	c = aQ
	goto g
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = j
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = b
	return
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
	ab = a0 - 16
	m.G0 = ab
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*int32)(unsafe.Add(a, _consts[7]))
	p = a2
	q = a1
	l = ab
	goto k
l:
	ac = a3
	goto m
n:
	a4 = m.G1
	ad = 0
	if base.B2i32(a4 == ad)|base.B2i32(d == ad) != 0 {
		goto P
	}
	H = p
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
S:
	x = H
	goto o
P:
	m.StepsLeft = b - 1
	a5 = Fn7939(m, 16928050, 16)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = p
		g = q
		h = e
		i = c
		j = 0
		goto a
	}
	H = a5
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[7])) = H
	goto S
p:
	a9 = m.G1
	if a9 == 2 {
		goto T
	}
	y = q
	I = x
U:
	bg = m.G1
	bh = m.G1
	if bh == 2 {
		goto V
	}
	af = 0
W:
	if base.B2i32(bg == 0)|base.B2i32(af == 0) != 0 {
		goto X
	}
	ah = y
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = 1
	bA = m.G1
	if bA == ak {
		f = x
		g = q
		h = e
		i = c
		j = ak
		goto a
	}
	r = aj
	goto q
T:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = be
	I = bf
	goto U
aa:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = J
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = I
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	aj = 0
	goto b
V:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	af = bn
	goto W
X:
	J = 0
	ag = 1
	m.StepsLeft = b - 1
	bo = Fn8538(m, y, I, J, ag, J)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == ag {
		goto aa
	}
	ah = bo
	goto Y
Z:
	aj = ah
	goto b
r:
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	s = bC
	goto s
t:
	al = bD
	goto u
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto ab
	}
	K = s
ac:
	bH = m.G1
	if bH == 0 {
		goto ad
	}
ae:
	z = K
	goto w
ab:
	m.StepsLeft = b - 1
	bF = Fn7939(m, 16832877, 3)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = s
		g = r
		h = e
		i = c
		j = 2
		goto a
	}
	K = bF
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[8])) = K
	goto ae
x:
	am = 0
	m.StepsLeft = b - 1
	bJ = Fn8625(m, r, z, am, am)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		f = z
		g = r
		h = e
		i = c
		j = 3
		goto a
	}
	n = bJ
	goto y
z:
	bM = *(*int32)(unsafe.Add(a, _consts[9]))
	t = bM
	goto A
B:
	an = bN
	goto C
D:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 4) != 0 {
		goto af
	}
	L = t
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
ai:
	u = L
	goto E
af:
	ao = 4
	m.StepsLeft = b - 1
	bP = Fn7939(m, 16850902, ao)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = t
		g = n
		h = e
		i = c
		j = ao
		goto a
	}
	L = bP
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[9])) = L
	goto ai
F:
	A = 0
	bT = m.G1
	if bT == 2 {
		goto aj
	}
	N = 17032080
	ap = A
	aq = A
	O = A
ak:
	b2 = m.G1
	if b2 == 2 {
		goto al
	}
	P = A
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	Q = ap
	C = aq
ao:
	cb = m.G1
	if cb == 0 {
		goto ap
	}
	D = N
aq:
	cd = m.G1
	as = 0
	if base.B2i32(cd == as)|base.B2i32(P == as) != 0 {
		goto ar
	}
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
	v = D
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
	R = C
	S = O
aw:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(P == 1) != 0 {
		goto ax
	}
	av = v
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		f = u
		g = n
		h = e
		i = c
		j = 5
		goto a
	}
	F = aA
	goto G
aj:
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
	N = bY
	ap = b1
	aq = bZ
	O = b0
	goto ak
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = az
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Q
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aA = 0
	goto c
al:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	P = b8
	goto am
an:
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	ca = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	Q = ar
	C = base.B2i32(ca == 1)
	goto ao
ap:
	if C != 0 {
		v = N
		goto au
	}
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	D = cc
	goto aq
ar:
	at = 0
	m.StepsLeft = b - 1
	Fn3993(m, D, 16845613, at)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aw = D
		ax = C
		ay = O
		az = at
		goto d
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ci = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	R = ch
	S = ci
	goto aw
ax:
	m.StepsLeft = b - 1
	ck = Fn7527(m, R, v, S, Q)
	a = m.M
	b = m.StepsLeft
	au = 1
	cl = m.G1
	if cl == au {
		aw = v
		ax = R
		ay = S
		az = au
		goto d
	}
	av = ck
	goto ay
az:
	aA = av
	goto c
H:
	aB = 0
	cy = m.G1
	if cy == 2 {
		goto aA
	}
	G = 16909561
	U = 15
	aC = aB
aB:
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	aD = aB
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	V = aC
aF:
	cP = m.G1
	aE = 0
	if base.B2i32(cP == aE)|base.B2i32(aD == aE) != 0 {
		goto aG
	}
	aG = G
aH:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c2 = m.G1
	if c2 == 1 {
		f = u
		g = n
		h = F
		i = c
		j = 6
		goto a
	}
	X = aH
	goto I
aA:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(T)))
	cE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	G = cD
	U = cE
	aC = cF
	goto aB
aJ:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aF
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = G
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	aH = 0
	goto e
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aD = cM
	goto aD
aE:
	cO = *(*int32)(unsafe.Add(a, _consts[6]))
	V = cO
	goto aF
aG:
	aF = 0
	m.StepsLeft = b - 1
	cQ = Fn7552(m, V, G, U, aF)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aJ
	}
	aG = cQ
	goto aH
aI:
	aH = aG
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	goto K
L:
	m.StepsLeft = b - 1
	c5 = Fn8625(m, n, u, 2, l)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = u
		g = n
		h = F
		i = X
		j = 7
		goto a
	}
	goto M
N:
	m.G0 = l + 16
	goto O
}
func Fn62(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, o, aN, aO, aP, aQ, aR, Y, Z, aa, e int32
	var c, aS, aT, aU, aV, aW, aX, aY, d, aZ, a0, ab, a1, a2, p, q int32
	var l, a3, ac, a4, ad, a5, a6, H, a7, x, a8, a9, ba, bb, bc, bd int32
	var ae, be, bf, y, I, bg, bh, bi, bj, bk, bl, bm, bn, af, J, ag int32
	var bo, bp, ah, bq, br, bs, bt, bu, bv, bw, ai, bx, by, bz, aj, ak int32
	var bA, r, bB, bC, s, bD, al, bE, bF, bG, K, bH, z, bI, am, bJ int32
	var bK, n, bL, bM, t, bN, an, bO, ao, bP, bQ, L, bR, u, bS, A int32
	var bT, bU, bV, bW, bX, B, bY, bZ, b0, b1, N, ap, aq, O, b2, b3 int32
	var b4, b5, b6, b7, b8, P, b9, ar, ca, Q, C, cb, cc, D, cd, as int32
	var at, ce, cf, v, cg, ch, ci, R, S, cj, ck, au, cl, av, cm, aw int32
	var ax, ay, az, cn, co, cp, cq, cr, cs, E, ct, cu, cv, aA, cw, F int32
	var cx, aB, cy, cz, cA, cB, cC, T, cD, cE, cF, G, U, aC, cG, cH int32
	var cI, cJ, cK, cL, cM, aD, cN, cO, V, cP, aE, aF, cQ, cR, aG, cS int32
	var cT, cU, cV, cW, cX, cY, W, cZ, c0, c1, aH, c2, X, c3, c4, c5 int32
	var c6, c7, f, g, h, i, j, c8, c9, da, db, dc, dd, w, de, df int32
	var dg int32
	_ = c5
	k = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	Y = k
	Z = k
	aa = k
	e = k
	c = k
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	d = k
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	p = Y
	q = Z
	l = aa
k:
	a3 = m.G1
	if p != 0 {
		goto l
	}
	ac = 1
m:
	if ac != 0 {
		goto n
	}
	x = p
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	r = q
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	s = x
s:
	bD = m.G1
	if s != 0 {
		goto t
	}
	al = 1
u:
	if al != 0 {
		goto v
	}
	z = s
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	n = r
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	t = z
A:
	bN = m.G1
	if t != 0 {
		goto B
	}
	an = 1
C:
	if an != 0 {
		goto D
	}
	u = t
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 5) != 0 {
		goto F
	}
	F = e
G:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 6) != 0 {
		goto H
	}
	X = c
I:
	c3 = m.G1
	if c3 == 0 {
		goto J
	}
K:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 7) != 0 {
		goto L
	}
M:
	c7 = m.G1
	if c7 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Y = aN
	Z = aR
	aa = aO
	e = aP
	c = aQ
	goto g
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = j
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = b
	return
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
	ab = a0 - 16
	m.G0 = ab
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	p = a2
	q = a1
	l = ab
	goto k
l:
	ac = a3
	goto m
n:
	a4 = m.G1
	ad = 0
	if base.B2i32(a4 == ad)|base.B2i32(d == ad) != 0 {
		goto P
	}
	H = p
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
S:
	x = H
	goto o
P:
	m.StepsLeft = b - 1
	a5 = Fn7939(m, 16928050, 16)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = p
		g = q
		h = e
		i = c
		j = 0
		goto a
	}
	H = a5
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[10])) = H
	goto S
p:
	a9 = m.G1
	if a9 == 2 {
		goto T
	}
	y = q
	I = x
U:
	bg = m.G1
	bh = m.G1
	if bh == 2 {
		goto V
	}
	af = 0
W:
	if base.B2i32(bg == 0)|base.B2i32(af == 0) != 0 {
		goto X
	}
	ah = y
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = 1
	bA = m.G1
	if bA == ak {
		f = x
		g = q
		h = e
		i = c
		j = ak
		goto a
	}
	r = aj
	goto q
T:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = be
	I = bf
	goto U
aa:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = J
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = I
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	aj = 0
	goto b
V:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	af = bn
	goto W
X:
	J = 0
	ag = 1
	m.StepsLeft = b - 1
	bo = Fn8538(m, y, I, J, ag, J)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == ag {
		goto aa
	}
	ah = bo
	goto Y
Z:
	aj = ah
	goto b
r:
	bC = *(*int32)(unsafe.Add(a, _consts[11]))
	s = bC
	goto s
t:
	al = bD
	goto u
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto ab
	}
	K = s
ac:
	bH = m.G1
	if bH == 0 {
		goto ad
	}
ae:
	z = K
	goto w
ab:
	m.StepsLeft = b - 1
	bF = Fn7939(m, 16832877, 3)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = s
		g = r
		h = e
		i = c
		j = 2
		goto a
	}
	K = bF
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[11])) = K
	goto ae
x:
	am = 0
	m.StepsLeft = b - 1
	bJ = Fn8625(m, r, z, am, am)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		f = z
		g = r
		h = e
		i = c
		j = 3
		goto a
	}
	n = bJ
	goto y
z:
	bM = *(*int32)(unsafe.Add(a, _consts[12]))
	t = bM
	goto A
B:
	an = bN
	goto C
D:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 4) != 0 {
		goto af
	}
	L = t
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
ai:
	u = L
	goto E
af:
	ao = 4
	m.StepsLeft = b - 1
	bP = Fn7939(m, 16850902, ao)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = t
		g = n
		h = e
		i = c
		j = ao
		goto a
	}
	L = bP
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[12])) = L
	goto ai
F:
	A = 0
	bT = m.G1
	if bT == 2 {
		goto aj
	}
	N = 17032160
	ap = A
	aq = A
	O = A
ak:
	b2 = m.G1
	if b2 == 2 {
		goto al
	}
	P = A
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	Q = ap
	C = aq
ao:
	cb = m.G1
	if cb == 0 {
		goto ap
	}
	D = N
aq:
	cd = m.G1
	as = 0
	if base.B2i32(cd == as)|base.B2i32(P == as) != 0 {
		goto ar
	}
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
	v = D
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
	R = C
	S = O
aw:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(P == 1) != 0 {
		goto ax
	}
	av = v
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		f = u
		g = n
		h = e
		i = c
		j = 5
		goto a
	}
	F = aA
	goto G
aj:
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
	N = bY
	ap = b1
	aq = bZ
	O = b0
	goto ak
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = az
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Q
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aA = 0
	goto c
al:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	P = b8
	goto am
an:
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	ca = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	Q = ar
	C = base.B2i32(ca == 1)
	goto ao
ap:
	if C != 0 {
		v = N
		goto au
	}
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	D = cc
	goto aq
ar:
	at = 0
	m.StepsLeft = b - 1
	Fn3993(m, D, 16845613, at)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aw = D
		ax = C
		ay = O
		az = at
		goto d
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ci = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	R = ch
	S = ci
	goto aw
ax:
	m.StepsLeft = b - 1
	ck = Fn7527(m, R, v, S, Q)
	a = m.M
	b = m.StepsLeft
	au = 1
	cl = m.G1
	if cl == au {
		aw = v
		ax = R
		ay = S
		az = au
		goto d
	}
	av = ck
	goto ay
az:
	aA = av
	goto c
H:
	aB = 0
	cy = m.G1
	if cy == 2 {
		goto aA
	}
	G = 16909546
	U = 14
	aC = aB
aB:
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	aD = aB
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	V = aC
aF:
	cP = m.G1
	aE = 0
	if base.B2i32(cP == aE)|base.B2i32(aD == aE) != 0 {
		goto aG
	}
	aG = G
aH:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c2 = m.G1
	if c2 == 1 {
		f = u
		g = n
		h = F
		i = c
		j = 6
		goto a
	}
	X = aH
	goto I
aA:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(T)))
	cE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	G = cD
	U = cE
	aC = cF
	goto aB
aJ:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aF
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = G
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	aH = 0
	goto e
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aD = cM
	goto aD
aE:
	cO = *(*int32)(unsafe.Add(a, _consts[6]))
	V = cO
	goto aF
aG:
	aF = 0
	m.StepsLeft = b - 1
	cQ = Fn7552(m, V, G, U, aF)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aJ
	}
	aG = cQ
	goto aH
aI:
	aH = aG
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	goto K
L:
	m.StepsLeft = b - 1
	c5 = Fn8625(m, n, u, 2, l)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = u
		g = n
		h = F
		i = X
		j = 7
		goto a
	}
	goto M
N:
	m.G0 = l + 16
	goto O
}
func Fn63(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, o, aN, aO, aP, aQ, aR, Y, Z, aa, e int32
	var c, aS, aT, aU, aV, aW, aX, aY, d, aZ, a0, ab, a1, a2, p, q int32
	var l, a3, ac, a4, ad, a5, a6, H, a7, x, a8, a9, ba, bb, bc, bd int32
	var ae, be, bf, y, I, bg, bh, bi, bj, bk, bl, bm, bn, af, J, ag int32
	var bo, bp, ah, bq, br, bs, bt, bu, bv, bw, ai, bx, by, bz, aj, ak int32
	var bA, r, bB, bC, s, bD, al, bE, bF, bG, K, bH, z, bI, am, bJ int32
	var bK, n, bL, bM, t, bN, an, bO, ao, bP, bQ, L, bR, u, bS, A int32
	var bT, bU, bV, bW, bX, B, bY, bZ, b0, b1, N, ap, aq, O, b2, b3 int32
	var b4, b5, b6, b7, b8, P, b9, ar, ca, Q, C, cb, cc, D, cd, as int32
	var at, ce, cf, v, cg, ch, ci, R, S, cj, ck, au, cl, av, cm, aw int32
	var ax, ay, az, cn, co, cp, cq, cr, cs, E, ct, cu, cv, aA, cw, F int32
	var cx, aB, cy, cz, cA, cB, cC, T, cD, cE, cF, G, U, aC, cG, cH int32
	var cI, cJ, cK, cL, cM, aD, cN, cO, V, cP, aE, aF, cQ, cR, aG, cS int32
	var cT, cU, cV, cW, cX, cY, W, cZ, c0, c1, aH, c2, X, c3, c4, c5 int32
	var c6, c7, f, g, h, i, j, c8, c9, da, db, dc, dd, w, de, df int32
	var dg int32
	_ = c5
	k = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	Y = k
	Z = k
	aa = k
	e = k
	c = k
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	d = k
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	p = Y
	q = Z
	l = aa
k:
	a3 = m.G1
	if p != 0 {
		goto l
	}
	ac = 1
m:
	if ac != 0 {
		goto n
	}
	x = p
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	r = q
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	s = x
s:
	bD = m.G1
	if s != 0 {
		goto t
	}
	al = 1
u:
	if al != 0 {
		goto v
	}
	z = s
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	n = r
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	t = z
A:
	bN = m.G1
	if t != 0 {
		goto B
	}
	an = 1
C:
	if an != 0 {
		goto D
	}
	u = t
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 5) != 0 {
		goto F
	}
	F = e
G:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 6) != 0 {
		goto H
	}
	X = c
I:
	c3 = m.G1
	if c3 == 0 {
		goto J
	}
K:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 7) != 0 {
		goto L
	}
M:
	c7 = m.G1
	if c7 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Y = aN
	Z = aR
	aa = aO
	e = aP
	c = aQ
	goto g
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = j
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = b
	return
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
	ab = a0 - 16
	m.G0 = ab
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*int32)(unsafe.Add(a, _consts[13]))
	p = a2
	q = a1
	l = ab
	goto k
l:
	ac = a3
	goto m
n:
	a4 = m.G1
	ad = 0
	if base.B2i32(a4 == ad)|base.B2i32(d == ad) != 0 {
		goto P
	}
	H = p
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
S:
	x = H
	goto o
P:
	m.StepsLeft = b - 1
	a5 = Fn7939(m, 16928050, 16)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = p
		g = q
		h = e
		i = c
		j = 0
		goto a
	}
	H = a5
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[13])) = H
	goto S
p:
	a9 = m.G1
	if a9 == 2 {
		goto T
	}
	y = q
	I = x
U:
	bg = m.G1
	bh = m.G1
	if bh == 2 {
		goto V
	}
	af = 0
W:
	if base.B2i32(bg == 0)|base.B2i32(af == 0) != 0 {
		goto X
	}
	ah = y
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = 1
	bA = m.G1
	if bA == ak {
		f = x
		g = q
		h = e
		i = c
		j = ak
		goto a
	}
	r = aj
	goto q
T:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = be
	I = bf
	goto U
aa:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = J
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = I
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	aj = 0
	goto b
V:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	af = bn
	goto W
X:
	J = 0
	ag = 1
	m.StepsLeft = b - 1
	bo = Fn8538(m, y, I, J, ag, J)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == ag {
		goto aa
	}
	ah = bo
	goto Y
Z:
	aj = ah
	goto b
r:
	bC = *(*int32)(unsafe.Add(a, _consts[14]))
	s = bC
	goto s
t:
	al = bD
	goto u
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto ab
	}
	K = s
ac:
	bH = m.G1
	if bH == 0 {
		goto ad
	}
ae:
	z = K
	goto w
ab:
	m.StepsLeft = b - 1
	bF = Fn7939(m, 16832877, 3)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = s
		g = r
		h = e
		i = c
		j = 2
		goto a
	}
	K = bF
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[14])) = K
	goto ae
x:
	am = 0
	m.StepsLeft = b - 1
	bJ = Fn8625(m, r, z, am, am)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		f = z
		g = r
		h = e
		i = c
		j = 3
		goto a
	}
	n = bJ
	goto y
z:
	bM = *(*int32)(unsafe.Add(a, _consts[15]))
	t = bM
	goto A
B:
	an = bN
	goto C
D:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 4) != 0 {
		goto af
	}
	L = t
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
ai:
	u = L
	goto E
af:
	ao = 4
	m.StepsLeft = b - 1
	bP = Fn7939(m, 16850902, ao)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = t
		g = n
		h = e
		i = c
		j = ao
		goto a
	}
	L = bP
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[15])) = L
	goto ai
F:
	A = 0
	bT = m.G1
	if bT == 2 {
		goto aj
	}
	N = 17060736
	ap = A
	aq = A
	O = A
ak:
	b2 = m.G1
	if b2 == 2 {
		goto al
	}
	P = A
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	Q = ap
	C = aq
ao:
	cb = m.G1
	if cb == 0 {
		goto ap
	}
	D = N
aq:
	cd = m.G1
	as = 0
	if base.B2i32(cd == as)|base.B2i32(P == as) != 0 {
		goto ar
	}
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
	v = D
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
	R = C
	S = O
aw:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(P == 1) != 0 {
		goto ax
	}
	av = v
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		f = u
		g = n
		h = e
		i = c
		j = 5
		goto a
	}
	F = aA
	goto G
aj:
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
	N = bY
	ap = b1
	aq = bZ
	O = b0
	goto ak
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = az
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Q
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aA = 0
	goto c
al:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	P = b8
	goto am
an:
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	ca = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	Q = ar
	C = base.B2i32(ca == 1)
	goto ao
ap:
	if C != 0 {
		v = N
		goto au
	}
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	D = cc
	goto aq
ar:
	at = 0
	m.StepsLeft = b - 1
	Fn3993(m, D, 16845613, at)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aw = D
		ax = C
		ay = O
		az = at
		goto d
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ci = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	R = ch
	S = ci
	goto aw
ax:
	m.StepsLeft = b - 1
	ck = Fn7527(m, R, v, S, Q)
	a = m.M
	b = m.StepsLeft
	au = 1
	cl = m.G1
	if cl == au {
		aw = v
		ax = R
		ay = S
		az = au
		goto d
	}
	av = ck
	goto ay
az:
	aA = av
	goto c
H:
	aB = 0
	cy = m.G1
	if cy == 2 {
		goto aA
	}
	G = 16909435
	U = 11
	aC = aB
aB:
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	aD = aB
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	V = aC
aF:
	cP = m.G1
	aE = 0
	if base.B2i32(cP == aE)|base.B2i32(aD == aE) != 0 {
		goto aG
	}
	aG = G
aH:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c2 = m.G1
	if c2 == 1 {
		f = u
		g = n
		h = F
		i = c
		j = 6
		goto a
	}
	X = aH
	goto I
aA:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(T)))
	cE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	G = cD
	U = cE
	aC = cF
	goto aB
aJ:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aF
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = G
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	aH = 0
	goto e
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aD = cM
	goto aD
aE:
	cO = *(*int32)(unsafe.Add(a, _consts[6]))
	V = cO
	goto aF
aG:
	aF = 0
	m.StepsLeft = b - 1
	cQ = Fn7552(m, V, G, U, aF)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aJ
	}
	aG = cQ
	goto aH
aI:
	aH = aG
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	goto K
L:
	m.StepsLeft = b - 1
	c5 = Fn8625(m, n, u, 2, l)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = u
		g = n
		h = F
		i = X
		j = 7
		goto a
	}
	goto M
N:
	m.G0 = l + 16
	goto O
}
func Fn64(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, o, aN, aO, aP, aQ, aR, Y, Z, aa, e int32
	var c, aS, aT, aU, aV, aW, aX, aY, d, aZ, a0, ab, a1, a2, p, q int32
	var l, a3, ac, a4, ad, a5, a6, H, a7, x, a8, a9, ba, bb, bc, bd int32
	var ae, be, bf, y, I, bg, bh, bi, bj, bk, bl, bm, bn, af, J, ag int32
	var bo, bp, ah, bq, br, bs, bt, bu, bv, bw, ai, bx, by, bz, aj, ak int32
	var bA, r, bB, bC, s, bD, al, bE, bF, bG, K, bH, z, bI, am, bJ int32
	var bK, n, bL, bM, t, bN, an, bO, ao, bP, bQ, L, bR, u, bS, A int32
	var bT, bU, bV, bW, bX, B, bY, bZ, b0, b1, N, ap, aq, O, b2, b3 int32
	var b4, b5, b6, b7, b8, P, b9, ar, ca, Q, C, cb, cc, D, cd, as int32
	var at, ce, cf, v, cg, ch, ci, R, S, cj, ck, au, cl, av, cm, aw int32
	var ax, ay, az, cn, co, cp, cq, cr, cs, E, ct, cu, cv, aA, cw, F int32
	var cx, aB, cy, cz, cA, cB, cC, T, cD, cE, cF, G, U, aC, cG, cH int32
	var cI, cJ, cK, cL, cM, aD, cN, cO, V, cP, aE, aF, cQ, cR, aG, cS int32
	var cT, cU, cV, cW, cX, cY, W, cZ, c0, c1, aH, c2, X, c3, c4, c5 int32
	var c6, c7, f, g, h, i, j, c8, c9, da, db, dc, dd, w, de, df int32
	var dg int32
	_ = c5
	k = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	Y = k
	Z = k
	aa = k
	e = k
	c = k
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	d = k
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	p = Y
	q = Z
	l = aa
k:
	a3 = m.G1
	if p != 0 {
		goto l
	}
	ac = 1
m:
	if ac != 0 {
		goto n
	}
	x = p
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	r = q
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	s = x
s:
	bD = m.G1
	if s != 0 {
		goto t
	}
	al = 1
u:
	if al != 0 {
		goto v
	}
	z = s
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	n = r
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	t = z
A:
	bN = m.G1
	if t != 0 {
		goto B
	}
	an = 1
C:
	if an != 0 {
		goto D
	}
	u = t
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 5) != 0 {
		goto F
	}
	F = e
G:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 6) != 0 {
		goto H
	}
	X = c
I:
	c3 = m.G1
	if c3 == 0 {
		goto J
	}
K:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 7) != 0 {
		goto L
	}
M:
	c7 = m.G1
	if c7 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Y = aN
	Z = aR
	aa = aO
	e = aP
	c = aQ
	goto g
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = j
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = b
	return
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
	ab = a0 - 16
	m.G0 = ab
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*int32)(unsafe.Add(a, _consts[16]))
	p = a2
	q = a1
	l = ab
	goto k
l:
	ac = a3
	goto m
n:
	a4 = m.G1
	ad = 0
	if base.B2i32(a4 == ad)|base.B2i32(d == ad) != 0 {
		goto P
	}
	H = p
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
S:
	x = H
	goto o
P:
	m.StepsLeft = b - 1
	a5 = Fn7939(m, 16928050, 16)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = p
		g = q
		h = e
		i = c
		j = 0
		goto a
	}
	H = a5
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[16])) = H
	goto S
p:
	a9 = m.G1
	if a9 == 2 {
		goto T
	}
	y = q
	I = x
U:
	bg = m.G1
	bh = m.G1
	if bh == 2 {
		goto V
	}
	af = 0
W:
	if base.B2i32(bg == 0)|base.B2i32(af == 0) != 0 {
		goto X
	}
	ah = y
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = 1
	bA = m.G1
	if bA == ak {
		f = x
		g = q
		h = e
		i = c
		j = ak
		goto a
	}
	r = aj
	goto q
T:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = be
	I = bf
	goto U
aa:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = J
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = I
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	aj = 0
	goto b
V:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	af = bn
	goto W
X:
	J = 0
	ag = 1
	m.StepsLeft = b - 1
	bo = Fn8538(m, y, I, J, ag, J)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == ag {
		goto aa
	}
	ah = bo
	goto Y
Z:
	aj = ah
	goto b
r:
	bC = *(*int32)(unsafe.Add(a, _consts[17]))
	s = bC
	goto s
t:
	al = bD
	goto u
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto ab
	}
	K = s
ac:
	bH = m.G1
	if bH == 0 {
		goto ad
	}
ae:
	z = K
	goto w
ab:
	m.StepsLeft = b - 1
	bF = Fn7939(m, 16832877, 3)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = s
		g = r
		h = e
		i = c
		j = 2
		goto a
	}
	K = bF
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[17])) = K
	goto ae
x:
	am = 0
	m.StepsLeft = b - 1
	bJ = Fn8625(m, r, z, am, am)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		f = z
		g = r
		h = e
		i = c
		j = 3
		goto a
	}
	n = bJ
	goto y
z:
	bM = *(*int32)(unsafe.Add(a, _consts[18]))
	t = bM
	goto A
B:
	an = bN
	goto C
D:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 4) != 0 {
		goto af
	}
	L = t
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
ai:
	u = L
	goto E
af:
	ao = 4
	m.StepsLeft = b - 1
	bP = Fn7939(m, 16850902, ao)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = t
		g = n
		h = e
		i = c
		j = ao
		goto a
	}
	L = bP
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[18])) = L
	goto ai
F:
	A = 0
	bT = m.G1
	if bT == 2 {
		goto aj
	}
	N = 17066544
	ap = A
	aq = A
	O = A
ak:
	b2 = m.G1
	if b2 == 2 {
		goto al
	}
	P = A
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	Q = ap
	C = aq
ao:
	cb = m.G1
	if cb == 0 {
		goto ap
	}
	D = N
aq:
	cd = m.G1
	as = 0
	if base.B2i32(cd == as)|base.B2i32(P == as) != 0 {
		goto ar
	}
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
	v = D
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
	R = C
	S = O
aw:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(P == 1) != 0 {
		goto ax
	}
	av = v
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		f = u
		g = n
		h = e
		i = c
		j = 5
		goto a
	}
	F = aA
	goto G
aj:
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
	N = bY
	ap = b1
	aq = bZ
	O = b0
	goto ak
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = az
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Q
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aA = 0
	goto c
al:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	P = b8
	goto am
an:
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	ca = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	Q = ar
	C = base.B2i32(ca == 1)
	goto ao
ap:
	if C != 0 {
		v = N
		goto au
	}
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	D = cc
	goto aq
ar:
	at = 0
	m.StepsLeft = b - 1
	Fn3993(m, D, 16845613, at)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aw = D
		ax = C
		ay = O
		az = at
		goto d
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ci = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	R = ch
	S = ci
	goto aw
ax:
	m.StepsLeft = b - 1
	ck = Fn7527(m, R, v, S, Q)
	a = m.M
	b = m.StepsLeft
	au = 1
	cl = m.G1
	if cl == au {
		aw = v
		ax = R
		ay = S
		az = au
		goto d
	}
	av = ck
	goto ay
az:
	aA = av
	goto c
H:
	aB = 0
	cy = m.G1
	if cy == 2 {
		goto aA
	}
	G = 16909621
	U = 27
	aC = aB
aB:
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	aD = aB
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	V = aC
aF:
	cP = m.G1
	aE = 0
	if base.B2i32(cP == aE)|base.B2i32(aD == aE) != 0 {
		goto aG
	}
	aG = G
aH:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c2 = m.G1
	if c2 == 1 {
		f = u
		g = n
		h = F
		i = c
		j = 6
		goto a
	}
	X = aH
	goto I
aA:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(T)))
	cE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	G = cD
	U = cE
	aC = cF
	goto aB
aJ:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aF
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = G
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	aH = 0
	goto e
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aD = cM
	goto aD
aE:
	cO = *(*int32)(unsafe.Add(a, _consts[6]))
	V = cO
	goto aF
aG:
	aF = 0
	m.StepsLeft = b - 1
	cQ = Fn7552(m, V, G, U, aF)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aJ
	}
	aG = cQ
	goto aH
aI:
	aH = aG
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	goto K
L:
	m.StepsLeft = b - 1
	c5 = Fn8625(m, n, u, 2, l)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = u
		g = n
		h = F
		i = X
		j = 7
		goto a
	}
	goto M
N:
	m.G0 = l + 16
	goto O
}
func Fn65(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, o, aN, aO, aP, aQ, aR, Y, Z, aa, e int32
	var c, aS, aT, aU, aV, aW, aX, aY, d, aZ, a0, ab, a1, a2, p, q int32
	var l, a3, ac, a4, ad, a5, a6, H, a7, x, a8, a9, ba, bb, bc, bd int32
	var ae, be, bf, y, I, bg, bh, bi, bj, bk, bl, bm, bn, af, J, ag int32
	var bo, bp, ah, bq, br, bs, bt, bu, bv, bw, ai, bx, by, bz, aj, ak int32
	var bA, r, bB, bC, s, bD, al, bE, bF, bG, K, bH, z, bI, am, bJ int32
	var bK, n, bL, bM, t, bN, an, bO, ao, bP, bQ, L, bR, u, bS, A int32
	var bT, bU, bV, bW, bX, B, bY, bZ, b0, b1, N, ap, aq, O, b2, b3 int32
	var b4, b5, b6, b7, b8, P, b9, ar, ca, Q, C, cb, cc, D, cd, as int32
	var at, ce, cf, v, cg, ch, ci, R, S, cj, ck, au, cl, av, cm, aw int32
	var ax, ay, az, cn, co, cp, cq, cr, cs, E, ct, cu, cv, aA, cw, F int32
	var cx, aB, cy, cz, cA, cB, cC, T, cD, cE, cF, G, U, aC, cG, cH int32
	var cI, cJ, cK, cL, cM, aD, cN, cO, V, cP, aE, aF, cQ, cR, aG, cS int32
	var cT, cU, cV, cW, cX, cY, W, cZ, c0, c1, aH, c2, X, c3, c4, c5 int32
	var c6, c7, f, g, h, i, j, c8, c9, da, db, dc, dd, w, de, df int32
	var dg int32
	_ = c5
	k = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	Y = k
	Z = k
	aa = k
	e = k
	c = k
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	d = k
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	p = Y
	q = Z
	l = aa
k:
	a3 = m.G1
	if p != 0 {
		goto l
	}
	ac = 1
m:
	if ac != 0 {
		goto n
	}
	x = p
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	r = q
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	s = x
s:
	bD = m.G1
	if s != 0 {
		goto t
	}
	al = 1
u:
	if al != 0 {
		goto v
	}
	z = s
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	n = r
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	t = z
A:
	bN = m.G1
	if t != 0 {
		goto B
	}
	an = 1
C:
	if an != 0 {
		goto D
	}
	u = t
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 5) != 0 {
		goto F
	}
	F = e
G:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 6) != 0 {
		goto H
	}
	X = c
I:
	c3 = m.G1
	if c3 == 0 {
		goto J
	}
K:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 7) != 0 {
		goto L
	}
M:
	c7 = m.G1
	if c7 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Y = aN
	Z = aR
	aa = aO
	e = aP
	c = aQ
	goto g
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = j
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = b
	return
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
	ab = a0 - 16
	m.G0 = ab
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*int32)(unsafe.Add(a, _consts[19]))
	p = a2
	q = a1
	l = ab
	goto k
l:
	ac = a3
	goto m
n:
	a4 = m.G1
	ad = 0
	if base.B2i32(a4 == ad)|base.B2i32(d == ad) != 0 {
		goto P
	}
	H = p
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
S:
	x = H
	goto o
P:
	m.StepsLeft = b - 1
	a5 = Fn7939(m, 16928050, 16)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = p
		g = q
		h = e
		i = c
		j = 0
		goto a
	}
	H = a5
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[19])) = H
	goto S
p:
	a9 = m.G1
	if a9 == 2 {
		goto T
	}
	y = q
	I = x
U:
	bg = m.G1
	bh = m.G1
	if bh == 2 {
		goto V
	}
	af = 0
W:
	if base.B2i32(bg == 0)|base.B2i32(af == 0) != 0 {
		goto X
	}
	ah = y
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = 1
	bA = m.G1
	if bA == ak {
		f = x
		g = q
		h = e
		i = c
		j = ak
		goto a
	}
	r = aj
	goto q
T:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = be
	I = bf
	goto U
aa:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = J
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = I
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	aj = 0
	goto b
V:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	af = bn
	goto W
X:
	J = 0
	ag = 1
	m.StepsLeft = b - 1
	bo = Fn8538(m, y, I, J, ag, J)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == ag {
		goto aa
	}
	ah = bo
	goto Y
Z:
	aj = ah
	goto b
r:
	bC = *(*int32)(unsafe.Add(a, _consts[20]))
	s = bC
	goto s
t:
	al = bD
	goto u
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto ab
	}
	K = s
ac:
	bH = m.G1
	if bH == 0 {
		goto ad
	}
ae:
	z = K
	goto w
ab:
	m.StepsLeft = b - 1
	bF = Fn7939(m, 16832877, 3)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = s
		g = r
		h = e
		i = c
		j = 2
		goto a
	}
	K = bF
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[20])) = K
	goto ae
x:
	am = 0
	m.StepsLeft = b - 1
	bJ = Fn8625(m, r, z, am, am)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		f = z
		g = r
		h = e
		i = c
		j = 3
		goto a
	}
	n = bJ
	goto y
z:
	bM = *(*int32)(unsafe.Add(a, _consts[21]))
	t = bM
	goto A
B:
	an = bN
	goto C
D:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 4) != 0 {
		goto af
	}
	L = t
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
ai:
	u = L
	goto E
af:
	ao = 4
	m.StepsLeft = b - 1
	bP = Fn7939(m, 16850902, ao)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = t
		g = n
		h = e
		i = c
		j = ao
		goto a
	}
	L = bP
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[21])) = L
	goto ai
F:
	A = 0
	bT = m.G1
	if bT == 2 {
		goto aj
	}
	N = 17068592
	ap = A
	aq = A
	O = A
ak:
	b2 = m.G1
	if b2 == 2 {
		goto al
	}
	P = A
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	Q = ap
	C = aq
ao:
	cb = m.G1
	if cb == 0 {
		goto ap
	}
	D = N
aq:
	cd = m.G1
	as = 0
	if base.B2i32(cd == as)|base.B2i32(P == as) != 0 {
		goto ar
	}
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
	v = D
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
	R = C
	S = O
aw:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(P == 1) != 0 {
		goto ax
	}
	av = v
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		f = u
		g = n
		h = e
		i = c
		j = 5
		goto a
	}
	F = aA
	goto G
aj:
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
	N = bY
	ap = b1
	aq = bZ
	O = b0
	goto ak
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = az
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Q
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aA = 0
	goto c
al:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	P = b8
	goto am
an:
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	ca = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	Q = ar
	C = base.B2i32(ca == 1)
	goto ao
ap:
	if C != 0 {
		v = N
		goto au
	}
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	D = cc
	goto aq
ar:
	at = 0
	m.StepsLeft = b - 1
	Fn3993(m, D, 16845613, at)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aw = D
		ax = C
		ay = O
		az = at
		goto d
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ci = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	R = ch
	S = ci
	goto aw
ax:
	m.StepsLeft = b - 1
	ck = Fn7527(m, R, v, S, Q)
	a = m.M
	b = m.StepsLeft
	au = 1
	cl = m.G1
	if cl == au {
		aw = v
		ax = R
		ay = S
		az = au
		goto d
	}
	av = ck
	goto ay
az:
	aA = av
	goto c
H:
	aB = 0
	cy = m.G1
	if cy == 2 {
		goto aA
	}
	G = 16909489
	U = 10
	aC = aB
aB:
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	aD = aB
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	V = aC
aF:
	cP = m.G1
	aE = 0
	if base.B2i32(cP == aE)|base.B2i32(aD == aE) != 0 {
		goto aG
	}
	aG = G
aH:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c2 = m.G1
	if c2 == 1 {
		f = u
		g = n
		h = F
		i = c
		j = 6
		goto a
	}
	X = aH
	goto I
aA:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(T)))
	cE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	G = cD
	U = cE
	aC = cF
	goto aB
aJ:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aF
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = G
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	aH = 0
	goto e
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aD = cM
	goto aD
aE:
	cO = *(*int32)(unsafe.Add(a, _consts[6]))
	V = cO
	goto aF
aG:
	aF = 0
	m.StepsLeft = b - 1
	cQ = Fn7552(m, V, G, U, aF)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aJ
	}
	aG = cQ
	goto aH
aI:
	aH = aG
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	goto K
L:
	m.StepsLeft = b - 1
	c5 = Fn8625(m, n, u, 2, l)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = u
		g = n
		h = F
		i = X
		j = 7
		goto a
	}
	goto M
N:
	m.G0 = l + 16
	goto O
}
func Fn353(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ah, ai, aj, ak, al, g, am, an, ao, ap, aq, c, B, L, N int32
	var O, ar, as, at, au, av, aw, ax, e, ay, az, P, Q, C, f, d int32
	var aA, t, aB, R, aC, S, T, U, V, D, h, aD, E, i, aE, W int32
	var aF, X, aG, aH, F, aI, j, aJ, u, aK, G, aL, aM, v, aN, aO int32
	var Y, aP, aQ, H, aR, I, k, aS, aT, l, aU, Z, aV, aW, aX, J int32
	var aY, K, aZ, aa, a0, a1, ab, w, x, a2, n, o, p, a3, a4, a5 int32
	var a6, a7, a8, q, a9, ba, bb int32
	var r, y, z, ac, A, ad, ae, af float64
	var ag int64
	s = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	c = l0
	B = l1
	L = s
	N = s
	O = s
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	e = s
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	C = L
	f = N
	d = O
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	t = C
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	E = t
	i = f
o:
	aE = m.G1
	if i != 0 {
		goto p
	}
	W = 1
q:
	if W != 0 {
		goto r
	}
	j = i
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
	u = E
u:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	v = u
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
y:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	H = j
A:
	aR = m.G1
	if aR == 0 {
		goto B
	}
	I = v
	k = H
d:
	aS = m.G1
	if aS == 0 {
		goto C
	}
	l = I
D:
	aU = m.G1
	if l != 0 {
		goto E
	}
	Z = 1
F:
	if Z != 0 {
		goto G
	}
	K = l
H:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	ab = c
J:
	w = ab
	x = k
c:
	a2 = m.G1
	if a2 == 0 {
		goto K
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
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = am
	B = aq
	L = an
	N = ao
	O = ap
	goto g
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = p
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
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
	e = ax
	goto i
j:
	az = m.G0
	P = az - 32
	m.G0 = P
	Q = 1
	C = c & Q
	f = Q
	d = P
	goto k
l:
	if C != 0 {
		w = c
		x = f
		goto c
	}
	t = base.B2i32(c == 0)
	goto m
n:
	if t != 0 {
		h = t
		goto b
	}
	R = c & 2
	if R != 0 {
		h = R
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	S = aC&31 - 4
	switch S {
	case 0:
		goto L
	default:
		h = S
	case 6:
		w = c
		x = f
		goto c
	case 11:
		goto M
	}
b:
	aD = *(*int32)(unsafe.Add(a, _consts[22]))
	E = h
	i = aD
	goto o
L:
	r = *(*float64)(unsafe.Add(a, uint32(c+12)))
	ag = base.I64_reinterpret_f64(r)
	V = base.I32_wrap_i64(int64(uint64(ag)>>52)) & 2047
	if uint32(V) <= 1074 {
		goto N
	}
	ae = r
O:
	af = ae
P:
	D = base.F64_eq(r, af)
	if D != 0 {
		I = D
		k = f
		goto d
	}
	h = D
	goto b
M:
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = base.B2i32(T != 3)
	if T != 3 {
		h = U
		goto b
	}
	I = U
	k = f
	goto d
N:
	if uint32(V) <= 1021 {
		goto Q
	}
	y = base.F64_abs(r)
	z = base.F64_sub(base.F64_add(base.F64_add(y, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), y)
	if base.F64_gt(z, float64(0.5)) != 0 {
		goto R
	}
	ac = base.F64_add(y, z)
	if base.F64_le(z, float64(-0.5)) == 0 {
		A = ac
		goto e
	}
	A = base.F64_add(ac, float64(1))
e:
	if ag < 0 {
		goto S
	}
	ad = A
T:
	ae = ad
	goto O
Q:
	af = base.F64_mul(r, float64(0))
	goto P
R:
	A = base.F64_add(base.F64_add(y, z), float64(-1))
	goto e
S:
	ad = base.F64_neg(A)
	goto T
p:
	W = aE
	goto q
r:
	aF = m.G1
	X = 0
	if base.B2i32(aF == X)|base.B2i32(e == X) != 0 {
		goto U
	}
	F = i
V:
	aI = m.G1
	if aI == 0 {
		goto W
	}
X:
	j = F
	goto s
U:
	m.StepsLeft = b - 1
	aG = Fn7939(m, 16783926, 3)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		n = E
		o = i
		p = 0
		goto a
	}
	F = aG
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[22])) = F
	goto X
t:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
	u = d + 16
	goto u
v:
	G = 1
	m.StepsLeft = b - 1
	aL = Fn8625(m, c, j, G, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == G {
		n = u
		o = j
		p = G
		goto a
	}
	v = aL
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto y
z:
	Y = 1
	m.StepsLeft = b - 1
	aP = Fn8625(m, c, 37, Y, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == Y {
		n = v
		o = j
		p = 2
		goto a
	}
	H = aP
	goto A
B:
	w = v
	x = H
	goto c
C:
	aT = *(*int32)(unsafe.Add(a, _consts[23]))
	l = aT
	goto D
E:
	Z = aU
	goto F
G:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 3) != 0 {
		goto Y
	}
	J = l
Z:
	aY = m.G1
	if aY == 0 {
		goto aa
	}
ab:
	K = J
	goto H
Y:
	m.StepsLeft = b - 1
	aW = Fn7939(m, 16855864, 4)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		n = l
		o = k
		p = 3
		goto a
	}
	J = aW
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[23])) = J
	goto ab
I:
	aa = 0
	m.StepsLeft = b - 1
	a0 = Fn8625(m, c, K, aa, aa)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		n = K
		o = k
		p = 4
		goto a
	}
	ab = a0
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	m.G0 = d + 32
	m.StepsLeft = b
	return w
}
func Fn412(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ag, ah, ai, aj, ak, h, al, am, an, ao, ap, c, I, y, J int32
	var i, aq, ar, as, at, au, av, aw, j, ax, K, L, z, d, ay, N int32
	var az, aA, n, aB, o, aC, A, aD, aE, e, aF, B, aG, C, O, p int32
	var P, Q, D, q, E, aH, R, aI, aJ, S, T, U, f, aK, V, r int32
	var s, aL, aM, F, W, aN, X, k, Y, Z, G, t, aa, ab, ac, ad int32
	var aO, ae, aP, aQ, af, H, aR, u, v, w, x, aS, aT, aU, aV, aW int32
	var aX, l, aY, aZ, a0 int32
	g = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	I = g
	y = g
	J = g
	i = g
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	j = g
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	z = I
	d = J
i:
	ay = m.G1
	N = 0
	if base.B2i32(ay == N)|base.B2i32(j == N) != 0 {
		goto j
	}
	n = y
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	o = z
m:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	e = n
o:
	aF = m.G1
	if aF != 0 {
		goto p
	}
	B = base.B2i32(e&1 == 0)
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	q = B
	E = i
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	S = e
u:
	T = q
	U = E
	f = S
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	r = T
	s = U
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
	ac = r
	ad = s
z:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	af = f
B:
	H = af
c:
	aR = m.G1
	if aR == 0 {
		goto C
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
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = al
	I = am
	y = ap
	J = an
	i = ao
	goto e
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = x
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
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
	j = aw
	goto g
h:
	K = m.G0
	L = K - 48
	m.G0 = L
	z = K
	d = L
	goto i
j:
	m.StepsLeft = b - 1
	az = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		u = z
		v = y
		w = i
		x = 0
		goto a
	}
	n = az
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 4881177
	o = d + 32
	goto m
n:
	A = 1
	m.StepsLeft = b - 1
	aD = Fn8625(m, n, 45, A, o)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == A {
		u = o
		v = n
		w = i
		x = A
		goto a
	}
	e = aD
	goto o
p:
	B = o
	goto q
r:
	if B != 0 {
		D = i
		goto b
	}
	C = e >> 1
	O = 0
	p = base.B2i32(O <= C)
	if p == O {
		goto D
	}
	if 12426 < uint32(C) {
		D = p
		goto b
	}
E:
	P = 1
	Q = int32(uint32(e)>>(uint(P)%32)) * 172800
	T = Q
	U = p
	f = Q | P
	goto v
b:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 172801
	q = d + 16
	E = D
	goto s
D:
	if 4294954869 < uint32(C) {
		goto E
	}
	D = p
	goto b
t:
	R = 1
	m.StepsLeft = b - 1
	aI = Fn8625(m, e, 42, R, q)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == R {
		u = q
		v = e
		w = E
		x = 2
		goto a
	}
	S = aI
	goto u
w:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	r = V
	s = base.B2i32(V&128 == 0)
	goto x
y:
	if s != 0 {
		H = f
		goto c
	}
	if r&2 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r | 2
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = 63
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = F&W - aN + int32(uint32(F)>>12)&31*3600
	k = X + int32(uint32(F)>>6)&W*60
	Y = 86400
	if 86399 < uint32(k) {
		goto G
	}
	Z = k
H:
	if k < 0 {
		goto I
	}
	G = Z
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	t = G
	aa = X
K:
	if t == 0 {
		H = f
		goto c
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t<<(uint(ab)%32) | ab
	ac = t
	ad = aa
	goto z
F:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = aM
	aa = s
	goto K
G:
	Z = k - Y
	goto H
I:
	G = k + Y
	goto J
A:
	ae = 1
	m.StepsLeft = b - 1
	aP = Fn8625(m, f, 43, ae, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == ae {
		u = ac
		v = f
		w = ad
		x = 3
		goto a
	}
	af = aP
	goto B
C:
	m.G0 = d + 48
	m.StepsLeft = b
	return H
}
func Fn463(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, b7, b8, b9, ca, cb, t, cc, cd, ce, cf, cg, ch, a3, a4, a5 int32
	var a6, u, v, ci, cj, ck, cl, cm, cn, co, e, cp, cq, aF, a7, cr int32
	var aG, a8, cs, ct, cu, D, ab, ac, E, cv, a9, ba, cw, cx, cy, cz int32
	var cA, aH, cB, cC, cD, ad, ae, bb, cE, cF, cG, cH, cI, cJ, cK, bc int32
	var cL, cM, bd, F, cN, be, cO, cP, aI, cQ, cR, cS, cT, bf, cU, cV int32
	var bg, aJ, cW, cX, cY, cZ, c0, c1, aK, c2, c3, c4, bh, c5, af, c6 int32
	var ag, c7, c8, bi, aL, bj, c9, da, db, ah, G, dc, aM, dd, de, df int32
	var dg, dh, H, di, dj, dk, dl, dm, c, I, f, bk, w, dn, do, dp int32
	var dq, dr, ds, dt, J, du, K, dv, dw, aN, aO, dx, bl, dy, dz, x int32
	var dA, bm, dB, g, L, dC, dD, dE, bn, dF, dG, bo, dH, aP, dI, dJ int32
	var ai, dK, dL, dM, bp, bq, dN, N, aj, ak, dO, dP, dQ, al, am, an int32
	var ao, dR, dS, dT, dU, dV, dW, O, dX, dY, dZ, ap, br, d0, aQ, d1 int32
	var k, aq, d2, bs, bt, aR, d3, d4, d5, d6, d7, d8, d9, ea, ar, eb int32
	var ec, ed, ee, ef, eg, eh, ei, bu, bv, ej, ek, bw, el, em, en, eo int32
	var ep, eq, bx, er, es, et, eu, ev, by, ew, bz, h, aS, as, ex, at int32
	var ey, ez, eA, P, eB, eC, bA, aT, bB, eD, eE, eF, y, Q, R, eG int32
	var eH, bC, eI, eJ, eK, eL, eM, bD, eN, eO, au, bE, eP, eQ, eR, eS int32
	var eT, eU, eV, bF, eW, eX, av, eY, bG, aU, eZ, e0, z, e1, bH, e2 int32
	var bI, e3, e4, e5, e6, e7, e8, bJ, e9, fa, fb, bK, fc, bL, bM, aw int32
	var fd, aV, fe, ff, fg, fh, fi, S, fj, fk, fl, fm, fn, d, T, i int32
	var bN, A, fo, fp, fq, fr, fs, ft, fu, U, fv, V, fw, fx, aW, aX int32
	var fy, bO, fz, fA, B, fB, bP, fC, j, W, fD, fE, fF, bQ, fG, fH int32
	var bR, fI, aY, fJ, fK, ax, fL, fM, fN, bS, bT, fO, X, ay, az, fP int32
	var fQ, fR, aA, aB, aC, aD, fS, fT, fU, fV, fW, fX, Y, fY, fZ, f0 int32
	var aE, f1, bU, f2, f3, bV, aZ, bW, bX, f4, a0, f5, f6, f7, f8, f9 int32
	var bY, ga, gb, Z, bZ, gc, gd, ge, gf, gg, gh, gi, a1, gj, gk, b0 int32
	var aa, b1, gl, gm, b2, gn, gp, gq, gr, a2, gs, b3, gt, gu, b4, b5 int32
	var gv, gw, gx, gy, gz, gA, b6, gB, gC, gD, gE, gF, gG, l, n, o int32
	var p, q, r, gH, gI, gJ, gK, gL, gM, C, gN, gO, gP int32
	_, _ = dD, fE
	s = 0
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	a3 = l0
	a4 = s
	a5 = s
	a6 = s
	u = s
	v = s
o:
	ci = m.G1
	if ci == 2 {
		goto p
	}
	e = s
q:
	cp = m.G1
	if cp == 0 {
		goto r
	}
	D = a3
	ab = a4
	ac = a5
	E = a6
s:
	cv = m.G1
	a9 = 0
	if base.B2i32(cv == a9)|base.B2i32(e == a9) != 0 {
		goto t
	}
	af = ab
u:
	c6 = m.G1
	if c6 != 0 {
		goto v
	}
	ag = base.B2i32(af != 2)
w:
	c7 = m.G1
	if c7 == 0 {
		goto x
	}
	ah = af
	G = ag
y:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	aQ = ah
A:
	d1 = m.G1
	if d1 == 0 {
		h = D
		aS = aQ
		as = G
		goto h
	}
	k = aQ
	aq = G
B:
	d2 = m.G1
	if d2 == 0 {
		goto C
	}
	aR = D
D:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	bz = aR
F:
	h = bz
	aS = k
	as = aq
h:
	ex = m.G1
	if ex != 0 {
		goto G
	}
	at = E + 12
H:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	P = as
J:
	eB = m.G1
	if eB == 0 {
		goto K
	}
	y = at
	Q = u
	R = v
L:
	eG = m.G1
	if eG|R != 0 {
		goto M
	}
	bM = 1
	aw = h<<(uint(bM)%32) | bM
N:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
	bU = aw
P:
	f2 = m.G1
	f3 = m.G1
	if f3 != 0 {
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aZ = bV
	bW = base.B2i32(bV == 0)
R:
	if bW != 0 {
		goto S
	}
	bX = 1
T:
	if bX != 0 {
		goto U
	}
V:
	gG = m.G1
	if gG == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a3 = cc
	a4 = ch
	a5 = cd
	a6 = ce
	u = cf
	v = cg
	goto o
a:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = r
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = q
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 24
	m.StepsLeft = b
	return 0
p:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	e = co
	goto q
r:
	cq = m.G0
	aF = 16
	a7 = cq - aF
	m.G0 = a7
	cr = m.G0
	aG = cr - aF
	m.G0 = aG
	a8 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = a8
	cs = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	m.G0 = aG + aF
	cu = *(*int32)(unsafe.Add(a, _consts[25]))
	D = 0
	ab = ct
	ac = cu
	E = a7
	goto s
t:
	ba = 0
	cw = m.G1
	if cw == 2 {
		goto X
	}
	ad = ab
	ae = ac
	bb = ba
Y:
	cE = m.G1
	if cE == 2 {
		goto Z
	}
	bc = ba
aa:
	cL = m.G1
	if cL == 0 {
		goto ab
	}
	F = bb
ac:
	cN = m.G1
	be = 0
	if base.B2i32(cN == be)|base.B2i32(bc == be) != 0 {
		goto ad
	}
	aI = ad
ae:
	cQ = m.G1
	if cQ == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c5 = m.G1
	if c5 == 1 {
		l = D
		n = ab
		o = ac
		p = u
		q = v
		r = 0
		goto a
	}
	af = bh
	goto u
X:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aH)))
	cC = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ad = cB
	ae = cC
	bb = cD
	goto Y
ag:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ad
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = F
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	bh = 0
	goto i
Z:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bc = cK
	goto aa
ab:
	cM = m.G0
	bd = cM - 16
	m.G0 = bd
	F = bd
	goto ac
ad:
	m.StepsLeft = b - 1
	cO = Fn4021(m, ad, 18089328)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto ag
	}
	aI = cO
	goto ae
af:
	if ae == 3249 {
		goto ah
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aI+24)))
	bf = *(*int32)(unsafe.Add(a, uint32(cT+48)))
	if bf == 0 {
		aJ = 2
		goto j
	}
	m.StepsLeft = b - 1
	cU = Fn7974(m, bf, ae, F+12)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cU != 0 {
		goto ai
	}
	bg = 2
aj:
	aJ = bg
j:
	m.G0 = F + 16
	bh = aJ
	goto i
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(aI+24)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+52)))
	aJ = cS
	goto j
ai:
	bg = cV
	goto aj
v:
	ag = ac
	goto w
x:
	if ag != 0 {
		k = af
		aq = ag
		goto B
	}
	c8 = m.G0
	bi = 16
	aL = c8 - bi
	m.G0 = aL
	bj = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bj
	c9 = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+8)))
	m.G0 = aL + bi
	db = *(*int32)(unsafe.Add(a, _consts[25]))
	ah = da
	G = db
	goto y
z:
	aM = 0
	dd = m.G1
	if dd == 2 {
		goto ak
	}
	c = ah
	I = G
	f = 1
	bk = aM
	w = aM
al:
	dn = m.G1
	if dn == 2 {
		goto am
	}
	J = aM
an:
	du = m.G1
	if du != 0 {
		goto ao
	}
	K = base.B2i32(c == 0)
ap:
	dv = m.G1
	if dv == 0 {
		goto aq
	}
	aO = K
ar:
	dx = m.G1
	bl = 0
	if base.B2i32(dx == bl)|base.B2i32(J == bl) != 0 {
		goto as
	}
	x = aO
at:
	dA = m.G1
	if dA == 0 {
		goto au
	}
	g = c
	L = w
av:
	dC = m.G1
	if dC|L == 0 {
		goto aw
	}
	dE = m.G1
	if g != 0 {
		goto ax
	}
	bn = 1
ay:
	if bn != 0 {
		goto az
	}
	ai = g
aA:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(J == 2) != 0 {
		goto aB
	}
	bp = ai
aC:
	bq = bp
aD:
	dN = m.G1
	if dN == 0 {
		goto aE
	}
	N = bq
	aj = x
	ak = L
f:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(J == 3) != 0 {
		goto aF
	}
aG:
	dQ = m.G1
	if dQ == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	br = 1
	d0 = m.G1
	if d0 == br {
		l = D
		n = ah
		o = G
		p = u
		q = v
		r = br
		goto a
	}
	aQ = ap
	goto A
ak:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 20
	dh = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(H)))
	dj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c = di
	I = dm
	f = dj
	bk = dk
	w = dl
	goto al
c:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = ao
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(O))) = al
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = an
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	ap = 0
	goto b
am:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	J = dt
	goto an
ao:
	K = bk
	goto ap
aq:
	if K != 0 {
		N = c
		aj = K
		ak = w
		goto f
	}
	if c&3 != 0 {
		N = c
		aj = K
		ak = w
		goto f
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aN = dw & 8
	if aN != 0 {
		N = c
		aj = aN
		ak = w
		goto f
	}
	aO = aN
	goto ar
as:
	m.StepsLeft = b - 1
	dy = Fn4021(m, c, 18089328)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		al = c
		am = aO
		an = w
		ao = 0
		goto c
	}
	x = dy
	goto at
au:
	bm = *(*int32)(unsafe.Add(a, uint32(x+24)))
	if I != 3249 {
		dB = *(*int32)(unsafe.Add(a, uint32(bm+48)))
		g = dB
		L = base.B2i32(f != 2)
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bm+52))) = f
	ap = f
	goto b
aw:
	if g == 0 {
		bq = g
		goto aD
	}
	m.StepsLeft = b - 1
	dD = Fn7977(m, g, I)
	a = m.M
	b = m.StepsLeft
	ap = f
	goto b
ax:
	bn = dE
	goto ay
az:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(J == 1) != 0 {
		goto aI
	}
	aP = g
aJ:
	dI = m.G1
	if dI == 0 {
		goto aK
	}
aL:
	ai = aP
	goto aA
aI:
	m.StepsLeft = b - 1
	dG = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dH = m.G1
	if dH == bo {
		al = g
		am = x
		an = L
		ao = bo
		goto c
	}
	aP = dG
	goto aJ
aK:
	dJ = *(*int32)(unsafe.Add(a, uint32(x+24)))
	*(*int32)(unsafe.Add(a, uint32(dJ+48))) = aP
	goto aL
aB:
	m.StepsLeft = b - 1
	dL = Fn7975(m, ai, I, f)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		al = ai
		am = x
		an = L
		ao = 2
		goto c
	}
	bp = dL
	goto aC
aE:
	ap = f
	goto b
aF:
	m.StepsLeft = b - 1
	Fn4102(m, N)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		al = N
		am = aj
		an = ak
		ao = 3
		goto c
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bs = 0
	bt = base.B2i32(k&1 == bs)
	if bt != bs {
		aR = bt
		goto D
	}
	h = k >> 1
	aS = k
	as = aq
	goto h
E:
	d4 = m.G1
	if d4 == 2 {
		goto aM
	}
	ar = k
aN:
	eb = m.G1
	ec = m.G1
	if ec == 2 {
		goto aO
	}
	bu = 0
aP:
	if base.B2i32(eb == 0)|base.B2i32(bu == 0) != 0 {
		goto aQ
	}
	bw = ar
aR:
	el = m.G1
	if el == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ew = m.G1
	if ew == 1 {
		l = aR
		n = k
		o = aq
		p = u
		q = v
		r = 2
		goto a
	}
	bz = by
	goto F
aM:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ar = ea
	goto aN
aT:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bv
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + bx
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = ar
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + bx
	by = 0
	goto k
aO:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bu = ei
	goto aP
aQ:
	bv = 0
	m.StepsLeft = b - 1
	ej = Fn5926(m, ar, bv)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aT
	}
	bw = ej
	goto aR
aS:
	by = bw
	goto k
G:
	at = aS
	goto H
I:
	m.StepsLeft = b - 1
	ez = Fn4148(m, 380, 2, at)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		l = h
		n = at
		o = as
		p = u
		q = v
		r = 3
		goto a
	}
	P = ez
	goto J
K:
	eC = m.G0
	bA = 16
	aT = eC - bA
	m.G0 = aT
	bB = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bB
	eD = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+8)))
	m.G0 = aT + bA
	eF = *(*int32)(unsafe.Add(a, _consts[25]))
	y = eE
	Q = eF
	R = base.B2i32(1073741823 < uint32(h))
	goto L
M:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 4) != 0 {
		goto aU
	}
	bL = h
aV:
	aw = bL
	goto N
aU:
	bC = 0
	eI = m.G1
	if eI == 2 {
		goto aW
	}
	au = h
	bE = bC
aX:
	eP = m.G1
	if eP == 2 {
		goto aY
	}
	bF = bC
aZ:
	eW = m.G1
	if eW == 0 {
		goto a0
	}
	av = bE
a1:
	eY = m.G1
	bG = 0
	if base.B2i32(eY == bG)|base.B2i32(bF == bG) != 0 {
		goto a2
	}
	z = av
a3:
	e1 = m.G1
	if e1 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fc = m.G1
	if fc == 1 {
		l = h
		n = y
		o = P
		p = Q
		q = R
		r = 4
		goto a
	}
	bL = bK
	goto aV
aW:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(bD)))
	eO = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	au = eN
	bE = eO
	goto aX
a5:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = au
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = av
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 8
	bK = 0
	goto l
aY:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bF = eV
	goto aZ
a0:
	eX = *(*int32)(unsafe.Add(a, _consts[26]))
	av = eX
	goto a1
a2:
	aU = 1
	m.StepsLeft = b - 1
	eZ = Fn3252(m, av, aU, aU)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == aU {
		goto a5
	}
	z = eZ
	goto a3
a4:
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if bH&16384 != 0 {
		goto a6
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = au
	bI = 1
a7:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = bI
	bK = z
	goto l
a6:
	*(*int32)(unsafe.Add(a, uint32(z))) = bH&-16744449 | 32768
	bI = au
	goto a7
O:
	aV = 0
	fe = m.G1
	if fe == 2 {
		goto a8
	}
	d = y
	T = Q
	i = aw
	bN = aV
	A = aV
a9:
	fo = m.G1
	if fo == 2 {
		goto ba
	}
	U = aV
bb:
	fv = m.G1
	if fv != 0 {
		goto bc
	}
	V = base.B2i32(d == 0)
bd:
	fw = m.G1
	if fw == 0 {
		goto be
	}
	aX = V
bf:
	fy = m.G1
	bO = 0
	if base.B2i32(fy == bO)|base.B2i32(U == bO) != 0 {
		goto bg
	}
	B = aX
bh:
	fB = m.G1
	if fB == 0 {
		goto bi
	}
	j = d
	W = A
bj:
	fD = m.G1
	if fD|W == 0 {
		goto bk
	}
	fF = m.G1
	if j != 0 {
		goto bl
	}
	bQ = 1
bm:
	if bQ != 0 {
		goto bn
	}
	ax = j
bo:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(U == 2) != 0 {
		goto bp
	}
	bS = ax
bq:
	bT = bS
br:
	fO = m.G1
	if fO == 0 {
		goto bs
	}
	X = bT
	ay = B
	az = W
g:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(U == 3) != 0 {
		goto bt
	}
bu:
	fR = m.G1
	if fR == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f1 = m.G1
	if f1 == 1 {
		l = aw
		n = y
		o = P
		p = Q
		q = R
		r = 5
		goto a
	}
	bU = aE
	goto P
a8:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 20
	fi = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(S)))
	fk = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(S)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d = fj
	T = fn
	i = fk
	bN = fl
	A = fm
	goto a9
e:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = aD
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = aC
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 20
	aE = 0
	goto d
ba:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	U = fu
	goto bb
bc:
	V = bN
	goto bd
be:
	if V != 0 {
		X = d
		ay = V
		az = A
		goto g
	}
	if d&3 != 0 {
		X = d
		ay = V
		az = A
		goto g
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aW = fx & 8
	if aW != 0 {
		X = d
		ay = aW
		az = A
		goto g
	}
	aX = aW
	goto bf
bg:
	m.StepsLeft = b - 1
	fz = Fn4021(m, d, 18089328)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		aA = d
		aB = aX
		aC = A
		aD = 0
		goto e
	}
	B = fz
	goto bh
bi:
	bP = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if T != 3249 {
		fC = *(*int32)(unsafe.Add(a, uint32(bP+48)))
		j = fC
		W = base.B2i32(i != 2)
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bP+52))) = i
	aE = i
	goto d
bk:
	if j == 0 {
		bT = j
		goto br
	}
	m.StepsLeft = b - 1
	fE = Fn7977(m, j, T)
	a = m.M
	b = m.StepsLeft
	aE = i
	goto d
bl:
	bQ = fF
	goto bm
bn:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(U == 1) != 0 {
		goto bw
	}
	aY = j
bx:
	fJ = m.G1
	if fJ == 0 {
		goto by
	}
bz:
	ax = aY
	goto bo
bw:
	m.StepsLeft = b - 1
	fH = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	bR = 1
	fI = m.G1
	if fI == bR {
		aA = j
		aB = B
		aC = W
		aD = bR
		goto e
	}
	aY = fH
	goto bx
by:
	fK = *(*int32)(unsafe.Add(a, uint32(B+24)))
	*(*int32)(unsafe.Add(a, uint32(fK+48))) = aY
	goto bz
bp:
	m.StepsLeft = b - 1
	fM = Fn7975(m, ax, T, i)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		aA = ax
		aB = B
		aC = W
		aD = 2
		goto e
	}
	bS = fM
	goto bq
bs:
	aE = i
	goto d
bt:
	m.StepsLeft = b - 1
	Fn4102(m, X)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		aA = X
		aB = ay
		aC = az
		aD = 3
		goto e
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aZ = bU
	bW = y
	goto R
S:
	bX = f2
	goto T
U:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 6) != 0 {
		goto bA
	}
bB:
	gF = m.G1
	if gF == 0 {
		goto bC
	}
	goto V
bA:
	a0 = 0
	f5 = m.G1
	if f5 == 2 {
		goto bD
	}
	Z = aZ
	bZ = a0
bE:
	gc = m.G1
	if gc == 2 {
		goto bF
	}
	a1 = a0
bG:
	gj = m.G1
	if gj == 0 {
		goto bH
	}
	aa = bZ
	b1 = a0
bI:
	gl = m.G1
	if gl == 0 {
		goto bJ
	}
bK:
	gm = m.G1
	b2 = 0
	if base.B2i32(gm == b2)|base.B2i32(a1 == b2) != 0 {
		goto bL
	}
bM:
	gp = m.G1
	if gp == 0 {
		goto bN
	}
bO:
	gq = m.G1
	if gq == 0 {
		goto bP
	}
	a2 = aa
bQ:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(a1 == 1) != 0 {
		goto bR
	}
bS:
	gu = m.G1
	if gu == 0 {
		goto bT
	}
bU:
	gE = m.G1
	if gE == 1 {
		l = aZ
		n = y
		o = P
		p = Q
		q = R
		r = 6
		goto a
	}
	goto bB
bD:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 8
	f9 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(bY)))
	gb = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	Z = ga
	bZ = gb
	goto bE
m:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = b5
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = Z
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 8
	goto bU
bF:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	a1 = gi
	goto bG
bH:
	gk = m.G0
	b0 = gk - 16
	m.G0 = b0
	aa = b0
	b1 = base.B2i32(4294967287 < uint32(Z-9))
	goto bI
bJ:
	if b1 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, aa)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		b4 = aa
		b5 = 0
		goto m
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.StepsLeft = b - 1
	gr = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	a2 = gr
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn4142(m, a2, Z)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	gt = m.G1
	if gt == b3 {
		b4 = a2
		b5 = b3
		goto m
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = E + 16
	m.StepsLeft = b
	return P
}
func Fn525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, cq, cr, cs, ct, cu, T, cv, cw, cx, cy, cz, aC, j, k, V int32
	var bf, cA, cB, cC, cD, cE, cF, cG, n, cH, cI, q, l, cJ, aD, cK int32
	var bg, W, cL, cM, cN, cO, cP, D, cQ, cR, cS, cT, cU, cV, r, X int32
	var aE, Y, bh, bi, cW, cX, cY, cZ, c0, c1, c2, bj, c3, c4, bk, Z int32
	var c, c5, bl, bm, c6, bn, aF, aG, aH, c7, bo, c8, c9, aI, da, db int32
	var dc, aJ, dd, de, df, dg, dh, di, dj, E, dk, dl, dm, bp, dn, bq int32
	var do, br, dp, bs, bt, aK, bu, bv, aL, aa, ab, dq, ac, dr, ds, dt int32
	var du, dv, F, dw, dx, dy, dz, dA, dB, s, ad, aM, ae, bw, bx, dC int32
	var dD, dE, dF, dG, dH, dI, by, dJ, dK, bz, af, d, dL, bA, bB, dM int32
	var bC, aN, aO, aP, dN, bD, dO, dP, aQ, dQ, dR, dS, aR, dT, dU, dV int32
	var dW, dX, dY, dZ, G, d0, d1, d2, bE, bF, d3, bG, d4, aS, ag, ah int32
	var d5, ai, d6, d7, d8, d9, ea, H, eb, ec, ed, ee, ef, eg, t, aj int32
	var aT, ak, bH, bI, eh, ei, ej, ek, el, em, en, bJ, eo, ep, bK, al int32
	var e, eq, bL, bM, er, bN, aU, aV, aW, es, bO, et, eu, aX, ev, ew int32
	var ex, aY, ey, ez, eA, eB, eC, eD, eE, I, eF, eG, eH, bP, eI, bQ int32
	var eJ, bR, o, p, eK, J, eL, eM, am, eN, eO, eP, eQ, eR, K, eS int32
	var eT, eU, eV, eW, eX, u, an, aZ, ao, bS, bT, eY, eZ, e0, e1, e2 int32
	var e3, e4, bU, e5, e6, bV, ap, f, e7, bW, e8, bX, a0, a1, bY, e9 int32
	var bZ, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, L, fm, fn int32
	var fo, fp, fq, fr, aq, fs, ft, fu, fv, fw, N, fx, fy, fz, fA, fB int32
	var fC, v, ar, a2, as, b0, b1, fD, fE, fF, fG, fH, fI, fJ, b2, fK int32
	var fL, b3, at, g, fM, b4, fN, b5, a3, a4, b6, fO, b7, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, O, f1, f2, f3, f4, f5, f6 int32
	var au, f7, f8, f9, ga, gb, P, gc, gd, ge, gf, gg, gh, w, av, a5 int32
	var aw, b8, b9, gi, gj, gk, gl, gm, gn, gp, ca, gq, gr, cb, ax, h int32
	var gs, cc, gt, cd, a6, a7, ce, gu, cf, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, Q, gH, gI, gJ, gK, gL, cg, a8, a9, gM, ay int32
	var gN, gO, gP, gQ, gR, R, gS, gT, gU, gV, gW, gX, x, az, ba, aA int32
	var ch, ci, gY, gZ, g0, g1, g2, g3, g4, cj, g5, g6, ck, aB, i, g7 int32
	var cl, g8, cm, bb, bc, cn, g9, co, ha, hb, hc, hd, he, hf, hg, hh int32
	var hi, hj, hk, hl, S, hm, hn, ho, hp, y, hq, cp, bd, hr, z, A int32
	var B, C, hs, ht, hu, hv, hw, hx, U, hy, hz, hA int32
	_, _, _, _ = fa, fP, gv, ha
	be = 0
	cq = m.G1
	if cq == 2 {
		goto s
	}
	aC = l0
	j = l1
	k = l2
	V = l3
	bf = be
t:
	cA = m.G1
	if cA == 2 {
		goto u
	}
	n = be
v:
	cH = m.G1
	if cH == 0 {
		goto w
	}
	q = aC
	l = bf
x:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
z:
	cK = m.G1
	bg = 0
	if base.B2i32(cK == bg)|base.B2i32(n == bg) != 0 {
		goto A
	}
	bq = q
B:
	do = m.G1
	if do == 0 {
		y = l
		goto b
	}
	br = bq
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	aL = br
	aa = j
	ab = l
E:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
	bG = aL
G:
	d4 = m.G1
	if d4 == 0 {
		y = ab
		goto b
	}
	aS = bG
	ag = aa
	ah = ab
H:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(n == 2) != 0 {
		goto I
	}
	bQ = aS
J:
	eJ = m.G1
	if eJ == 0 {
		y = ah
		goto b
	}
	bR = bQ
	o = ag
	p = ah
K:
	eK = m.G1
	if eK != 0 {
		goto L
	}
	J = V - 1
M:
	eL = m.G1
	if eL == 0 {
		goto N
	}
O:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
Q:
	fq = m.G1
	if fq == 0 {
		y = p
		goto b
	}
R:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(n == 4) != 0 {
		goto S
	}
T:
	f5 = m.G1
	if f5 == 0 {
		y = p
		goto b
	}
U:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(n == 5) != 0 {
		goto V
	}
W:
	gL = m.G1
	if gL == 0 {
		y = p
		goto b
	}
	cg = J
	a8 = o
	a9 = p
X:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(n == 6) != 0 {
		goto Y
	}
Z:
	y = a9
b:
	hq = m.G1
	if hq != 0 {
		goto aa
	}
	cp = 1
ab:
	bd = cp
g:
	hr = m.G1
	if hr == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	cw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(T)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aC = cv
	j = cz
	k = cw
	V = cx
	bf = cy
	goto t
a:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = C
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = B
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 20
	m.StepsLeft = b
	return 0
u:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	n = cG
	goto v
w:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+12)))
	q = cI
	l = 0
	goto x
y:
	switch q {
	case 0:
		goto ad
	case 1:
		bR = q
		o = j
		p = l
		goto K
	case 2:
		bd = l
		goto g
	case 3:
		br = q
		goto C
	default:
	}
	aD = q - 65533
	switch aD {
	case 0:
		aS = aD
		ag = j
		ah = l
		goto H
	default:
		bd = l
		goto g
	case 2:
		cg = aD
		a8 = j
		a9 = l
		goto X
	}
ad:
	goto z
A:
	W = 0
	cL = m.G1
	if cL == 2 {
		goto ae
	}
	r = j
	X = k
	aE = 16923638
	Y = W
	bh = W
	bi = W
af:
	cW = m.G1
	if cW == 2 {
		goto ag
	}
	bj = W
ah:
	c3 = m.G1
	if c3 == 0 {
		goto ai
	}
	Z = bh
	c = bi
aj:
	c5 = m.G1
	if c5 == 0 {
		goto ak
	}
	aG = X
	aH = Z
al:
	c7 = m.G1
	bo = 0
	if base.B2i32(c7 == bo)|base.B2i32(bj == bo) != 0 {
		goto am
	}
	aI = aH
an:
	da = m.G1
	if da == 0 {
		goto ao
	}
ap:
	aJ = aI
h:
	dd = m.G1
	if dd == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dn = m.G1
	if dn == 1 {
		z = q
		A = j
		B = l
		C = 0
		goto a
	}
	bq = bp
	goto B
ae:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(D)+20))
	r = cQ
	X = cR
	aE = cS
	Y = cT
	bh = cV
	bi = cU
	goto af
ar:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aH
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	bp = 0
	goto i
ag:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bj = c2
	goto ah
ai:
	c4 = m.G0
	bk = c4 - 32
	m.G0 = bk
	Z = base.B2i32(r == 0)
	c = bk
	goto aj
ak:
	if Z == 0 {
		goto as
	}
	bm = Z
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	c6 = 520
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4155
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bn
	if r != 0 {
		goto au
	}
	aF = bn
av:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	aG = c + 4
	aH = bm
	goto al
as:
	bl = -1
	if X <= 0 {
		aJ = bl
		goto h
	}
	bm = bl
	goto at
au:
	aF = X - 1
	goto av
am:
	m.StepsLeft = b - 1
	c8 = Fn7443(m, aG, aE, Y)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto ar
	}
	aI = c8
	goto an
ao:
	if r == 0 {
		aJ = aI
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(dc)
	goto ap
aq:
	m.G0 = c + 32
	bp = aJ
	goto i
D:
	bs = 32
	bt = V - 1
	switch bt {
	case 0:
		aK = bs
		goto j
	case 1:
		goto aw
	default:
		bu = j
		bv = bs
	}
ax:
	aL = bt
	aa = bu
	ab = bv
	goto E
j:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aK)
	bu = j + 1
	bv = aK
	goto ax
aw:
	aK = 43
	goto j
F:
	ac = 0
	dr = m.G1
	if dr == 2 {
		goto ay
	}
	s = aa
	ad = k
	aM = 16777966
	ae = ac
	bw = ac
	bx = ac
az:
	dC = m.G1
	if dC == 2 {
		goto aA
	}
	by = ac
aB:
	dJ = m.G1
	if dJ == 0 {
		goto aC
	}
	af = bw
	d = bx
aD:
	dL = m.G1
	if dL == 0 {
		goto aE
	}
	aO = ad
	aP = af
aF:
	dN = m.G1
	bD = 0
	if base.B2i32(dN == bD)|base.B2i32(by == bD) != 0 {
		goto aG
	}
	aQ = aP
aH:
	dQ = m.G1
	if dQ == 0 {
		goto aI
	}
aJ:
	aR = aQ
k:
	dT = m.G1
	if dT == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bF = 1
	d3 = m.G1
	if d3 == bF {
		z = aL
		A = aa
		B = ab
		C = bF
		goto a
	}
	bG = bE
	goto G
ay:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(F)+20))
	s = dw
	ad = dx
	aM = dy
	ae = dz
	bw = dB
	bx = dA
	goto az
aL:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = s
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aP
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 24
	bE = 0
	goto l
aA:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	by = dI
	goto aB
aC:
	dK = m.G0
	bz = dK - 32
	m.G0 = bz
	af = base.B2i32(s == 0)
	d = bz
	goto aD
aE:
	if af == 0 {
		goto aM
	}
	bB = af
aN:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	dM = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(dM)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4155
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bC
	if s != 0 {
		goto aO
	}
	aN = bC
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aN
	aO = d + 4
	aP = bB
	goto aF
aM:
	bA = -1
	if ad <= 0 {
		aR = bA
		goto k
	}
	bB = bA
	goto aN
aO:
	aN = ad - 1
	goto aP
aG:
	m.StepsLeft = b - 1
	dO = Fn7443(m, aO, aM, ae)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aL
	}
	aQ = dO
	goto aH
aI:
	if s == 0 {
		aR = aQ
		goto k
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(dS)
	goto aJ
aK:
	m.G0 = d + 32
	bE = aR
	goto l
I:
	ai = 0
	d6 = m.G1
	if d6 == 2 {
		goto aQ
	}
	t = ag
	aj = k
	aT = 16777955
	ak = ai
	bH = ai
	bI = ai
aR:
	eh = m.G1
	if eh == 2 {
		goto aS
	}
	bJ = ai
aT:
	eo = m.G1
	if eo == 0 {
		goto aU
	}
	al = bH
	e = bI
aV:
	eq = m.G1
	if eq == 0 {
		goto aW
	}
	aV = aj
	aW = al
aX:
	es = m.G1
	bO = 0
	if base.B2i32(es == bO)|base.B2i32(bJ == bO) != 0 {
		goto aY
	}
	aX = aW
aZ:
	ev = m.G1
	if ev == 0 {
		goto a0
	}
a1:
	aY = aX
m:
	ey = m.G1
	if ey == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eI = m.G1
	if eI == 1 {
		z = aS
		A = ag
		B = ah
		C = 2
		goto a
	}
	bQ = bP
	goto J
aQ:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 24
	ea = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(H)))
	ec = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(H)+20))
	t = eb
	aj = ec
	aT = ed
	ak = ee
	bH = eg
	bI = ef
	goto aR
a3:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aW
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 24
	bP = 0
	goto n
aS:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bJ = en
	goto aT
aU:
	ep = m.G0
	bK = ep - 32
	m.G0 = bK
	al = base.B2i32(t == 0)
	e = bK
	goto aV
aW:
	if al == 0 {
		goto a4
	}
	bM = al
a5:
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	er = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(er)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 4155
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bN
	if t != 0 {
		goto a6
	}
	aU = bN
a7:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
	aV = e + 4
	aW = bM
	goto aX
a4:
	bL = -1
	if aj <= 0 {
		aY = bL
		goto m
	}
	bM = bL
	goto a5
a6:
	aU = aj - 1
	goto a7
aY:
	m.StepsLeft = b - 1
	et = Fn7443(m, aV, aT, ak)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto a3
	}
	aX = et
	goto aZ
a0:
	if t == 0 {
		aY = aX
		goto m
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(ex)
	goto a1
a2:
	m.G0 = e + 32
	bP = aY
	goto n
L:
	J = bR
	goto M
N:
	switch J {
	case 0:
	case 1:
		goto R
	default:
		goto U
	}
	goto O
P:
	am = 0
	eN = m.G1
	if eN == 2 {
		goto a8
	}
	u = o
	an = k
	aZ = 16951662
	ao = am
	bS = am
	bT = am
a9:
	eY = m.G1
	if eY == 2 {
		goto ba
	}
	bU = am
bb:
	e5 = m.G1
	if e5 == 0 {
		goto bc
	}
	ap = bS
	f = bT
bd:
	e7 = m.G1
	if e7 == 0 {
		goto be
	}
	a1 = an
	bY = ap
bf:
	e9 = m.G1
	bZ = 0
	if base.B2i32(e9 == bZ)|base.B2i32(bU == bZ) != 0 {
		goto bg
	}
bh:
	fc = m.G1
	if fc == 0 {
		goto bi
	}
c:
	ff = m.G1
	if ff == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fp = m.G1
	if fp == 1 {
		z = J
		A = o
		B = p
		C = 3
		goto a
	}
	goto Q
a8:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 24
	eR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(K)))
	eT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	u = eS
	an = eT
	aZ = eU
	ao = eV
	bS = eX
	bT = eW
	goto a9
bk:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bY
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 24
	goto o
ba:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bU = e4
	goto bb
bc:
	e6 = m.G0
	bV = e6 - 32
	m.G0 = bV
	ap = base.B2i32(u == 0)
	f = bV
	goto bd
be:
	if ap == 0 {
		goto bl
	}
	bW = ap
bm:
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	e8 = 520
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(e8)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 4155
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bX
	if u != 0 {
		goto bn
	}
	a0 = bX
bo:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a0
	a1 = f + 4
	bY = bW
	goto bf
bl:
	if an <= 0 {
		goto c
	}
	bW = -1
	goto bm
bn:
	a0 = an - 1
	goto bo
bg:
	m.StepsLeft = b - 1
	fa = Fn7443(m, a1, aZ, ao)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto bk
	}
	goto bh
bi:
	if u == 0 {
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(fe)
	goto c
bj:
	m.G0 = f + 32
	goto o
S:
	aq = 0
	fs = m.G1
	if fs == 2 {
		goto bp
	}
	v = o
	ar = k
	a2 = 16951657
	as = aq
	b0 = aq
	b1 = aq
bq:
	fD = m.G1
	if fD == 2 {
		goto br
	}
	b2 = aq
bs:
	fK = m.G1
	if fK == 0 {
		goto bt
	}
	at = b0
	g = b1
bu:
	fM = m.G1
	if fM == 0 {
		goto bv
	}
	a4 = ar
	b6 = at
bw:
	fO = m.G1
	b7 = 0
	if base.B2i32(fO == b7)|base.B2i32(b2 == b7) != 0 {
		goto bx
	}
by:
	fR = m.G1
	if fR == 0 {
		goto bz
	}
d:
	fU = m.G1
	if fU == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	f4 = m.G1
	if f4 == 1 {
		z = J
		A = o
		B = p
		C = 4
		goto a
	}
	goto T
bp:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 24
	fw = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(N)))
	fy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(N)+20))
	v = fx
	ar = fy
	a2 = fz
	as = fA
	b0 = fC
	b1 = fB
	goto bq
bB:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = b6
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 24
	goto p
br:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	b2 = fJ
	goto bs
bt:
	fL = m.G0
	b3 = fL - 32
	m.G0 = b3
	at = base.B2i32(v == 0)
	g = b3
	goto bu
bv:
	if at == 0 {
		goto bC
	}
	b4 = at
bD:
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	fN = 520
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(fN)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 4155
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b5
	if v != 0 {
		goto bE
	}
	a3 = b5
bF:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a3
	a4 = g + 4
	b6 = b4
	goto bw
bC:
	if ar <= 0 {
		goto d
	}
	b4 = -1
	goto bD
bE:
	a3 = ar - 1
	goto bF
bx:
	m.StepsLeft = b - 1
	fP = Fn7443(m, a4, a2, as)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bB
	}
	goto by
bz:
	if v == 0 {
		goto d
	}
	fS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(fT)
	goto d
bA:
	m.G0 = g + 32
	goto p
V:
	au = 0
	f7 = m.G1
	if f7 == 2 {
		goto bG
	}
	w = o
	av = k
	a5 = 16951663
	aw = au
	b8 = au
	b9 = au
bH:
	gi = m.G1
	if gi == 2 {
		goto bI
	}
	ca = au
bJ:
	gq = m.G1
	if gq == 0 {
		goto bK
	}
	ax = b8
	h = b9
bL:
	gs = m.G1
	if gs == 0 {
		goto bM
	}
	a7 = av
	ce = ax
bN:
	gu = m.G1
	cf = 0
	if base.B2i32(gu == cf)|base.B2i32(ca == cf) != 0 {
		goto bO
	}
bP:
	gx = m.G1
	if gx == 0 {
		goto bQ
	}
e:
	gA = m.G1
	if gA == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gK = m.G1
	if gK == 1 {
		z = J
		A = o
		B = p
		C = 5
		goto a
	}
	goto W
bG:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 24
	gb = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(P)))
	gd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(P)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(P)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(P)+20))
	w = gc
	av = gd
	a5 = ge
	aw = gf
	b8 = gh
	b9 = gg
	goto bH
bS:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = 0
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = ce
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 24
	goto q
bI:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	ca = gp
	goto bJ
bK:
	gr = m.G0
	cb = gr - 32
	m.G0 = cb
	ax = base.B2i32(w == 0)
	h = cb
	goto bL
bM:
	if ax == 0 {
		goto bT
	}
	cc = ax
bU:
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	gt = 520
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(gt)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 4155
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = cd
	if w != 0 {
		goto bV
	}
	a6 = cd
bW:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = h + 4
	ce = cc
	goto bN
bT:
	if av <= 0 {
		goto e
	}
	cc = -1
	goto bU
bV:
	a6 = av - 1
	goto bW
bO:
	m.StepsLeft = b - 1
	gv = Fn7443(m, a7, a5, aw)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bS
	}
	goto bP
bQ:
	if w == 0 {
		goto e
	}
	gy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(gy))) = uint8(gz)
	goto e
bR:
	m.G0 = h + 32
	goto q
Y:
	ay = 0
	gN = m.G1
	if gN == 2 {
		goto bX
	}
	x = a8
	az = k
	ba = 16951652
	aA = ay
	ch = ay
	ci = ay
bY:
	gY = m.G1
	if gY == 2 {
		goto bZ
	}
	cj = ay
b0:
	g5 = m.G1
	if g5 == 0 {
		goto b1
	}
	aB = ch
	i = ci
b2:
	g7 = m.G1
	if g7 == 0 {
		goto b3
	}
	bc = az
	cn = aB
b4:
	g9 = m.G1
	co = 0
	if base.B2i32(g9 == co)|base.B2i32(cj == co) != 0 {
		goto b5
	}
b6:
	hc = m.G1
	if hc == 0 {
		goto b7
	}
f:
	hf = m.G1
	if hf == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hp = m.G1
	if hp == 1 {
		z = cg
		A = a8
		B = a9
		C = 6
		goto a
	}
	goto Z
bX:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 24
	gR = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(R)))
	gT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(R)+20))
	x = gS
	az = gT
	ba = gU
	aA = gV
	ch = gX
	ci = gW
	goto bY
b9:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = 0
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(S))) = x
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = cn
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 24
	goto r
bZ:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	cj = g4
	goto b0
b1:
	g6 = m.G0
	ck = g6 - 32
	m.G0 = ck
	aB = base.B2i32(x == 0)
	i = ck
	goto b2
b3:
	if aB == 0 {
		goto ca
	}
	cl = aB
cb:
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	g8 = 520
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(g8)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 4155
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cm
	if x != 0 {
		goto cc
	}
	bb = cm
cd:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bb
	bc = i + 4
	cn = cl
	goto b4
ca:
	if az <= 0 {
		goto f
	}
	cl = -1
	goto cb
cc:
	bb = az - 1
	goto cd
b5:
	m.StepsLeft = b - 1
	ha = Fn7443(m, bc, ba, aA)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto b9
	}
	goto b6
b7:
	if x == 0 {
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(hd))) = uint8(he)
	goto f
b8:
	m.G0 = i + 32
	goto r
aa:
	cp = y
	goto ab
ac:
	m.StepsLeft = b
	return bd
}
func Fn542(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, an, ao, ap, aq, ar, d, as, at, au, av, aw, c, h, G, H int32
	var I, ax, ay, az, aA, aB, aC, aD, r, aE, aF, s, t, u, i, aG int32
	var e, J, j, aH, K, v, L, N, O, k, P, w, x, y, aI, Q int32
	var R, aJ, aK, z, aL, S, l, T, U, aM, aN, V, n, W, X, aO int32
	var Y, aP, A, Z, B, aQ, o, C, aR, aa, ab, p, D, aS, ac, E int32
	var F, q, aT, aU, ad, aV, ae, aW, aX, af, ag, aY, ah, ai, aZ, aj int32
	var ak, al, am, a0, a1, a2, a3, a4, a5, f, a6, a7, a8 int32
	g = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	h = l1
	G = g
	H = g
	I = g
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	r = g
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	t = h
	u = G
	i = I
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	w = t
	x = u
	y = H
k:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(r == Q) != 0 {
		goto l
	}
	z = w
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	l = z
	T = x
	U = y
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	V = T
q:
	n = l
	W = V
	X = U
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	A = n
	Z = W
	B = X
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	E = A
	F = Z
	q = B
v:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	ae = E
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	ag = q
z:
	aY = m.G1
	if aY == 0 {
		goto A
	}
b:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
a:
	m.StepsLeft = b
	return
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = as
	h = aw
	G = at
	H = au
	I = av
	goto e
c:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = am
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	m.StepsLeft = b
	return
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	r = aD
	goto g
h:
	if h == 0 {
		goto C
	}
	s = h
D:
	t = s<<2 + c + 12
	u = s + 1
	i = c + 16
	goto i
C:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = aF
	goto D
j:
	e = t
	J = u
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = J - 1
	aH = base.B2i32(j == 0)
	if j == 0 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	v = K + 1
	L = base.B2i32(uint32(v) < 1000000000)
	if uint32(v) < 1000000000 {
		goto G
	}
	N = K - 999999999
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	O = base.B2i32(L == 0)
	if L == 0 {
		e = e - 4
		J = j
		goto E
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	P = base.B2i32(uint32(k) <= 3)
	if uint32(k) <= 3 {
		l = k
		T = P
		U = O
		goto o
	}
	n = k
	W = P
	X = O
	goto r
F:
	w = e
	x = j
	y = aH
	goto k
G:
	N = v
	goto H
l:
	R = 1
	m.StepsLeft = b - 1
	aJ = Fn531(m, c, R)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == R {
		aj = w
		ak = x
		al = y
		am = 0
		goto c
	}
	z = aJ
	goto m
n:
	if z == 0 {
		goto a
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	m.StepsLeft = b
	return
p:
	aN = base.B2i32(l != 2)
	if l != 2 {
		goto b
	}
	V = aN
	goto q
s:
	Y = n - 65533
	switch Y {
	case 0, 2:
		goto b
	default:
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = aP
	Z = Y
	B = base.I32_extend16_s(n)
	goto t
u:
	o = A
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		ag = B
		goto z
	}
	C = o - 1
	aR = *(*int32)(unsafe.Add(a, uint32(i+C<<2)))
	if aR == 0 {
		o = C
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	aa = 1
	ab = c + 12
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = aa - 1
	D = ab + 4
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if aS == 0 {
		aa = p
		ab = D
		goto J
	}
	if p == 0 {
		goto a
	}
	ac = C + p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	E = ac
	F = p
	q = D
	goto v
w:
	m.StepsLeft = b - 1
	aU = Fn531(m, c, F)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aV = m.G1
	if aV == ad {
		aj = E
		ak = F
		al = q
		am = ad
		goto c
	}
	ae = aU
	goto x
y:
	if ae == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = aX << 2
	if af == 0 {
		goto a
	}
	base.MemoryCopy(m, i, q, af)
	m.StepsLeft = b
	return
A:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	if ag <= ah {
		goto K
	}
	ai = 1
L:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ai)
	m.StepsLeft = b
	return
K:
	ai = -1
	goto L
B:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto a
}
func Fn582(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, u, aB, aC, aD, aE, aF, c, Y, o, p int32
	var O, aG, aH, aI, aJ, aK, aL, aM, e, aN, Z, v, C, aO, aa, P int32
	var aP, ab, ac, D, aQ, ad, aR, aS, d, aT, q, aU, aV, ae, af, E int32
	var Q, w, aW, F, R, S, aX, ag, aY, aZ, T, a0, ah, a1, a2, ai int32
	var g, G, a3, H, a4, a5, a6, a7, a8, I, a9, ba, bb, bc, J, U int32
	var aj, ak, bd, be, bf, bg, bh, bi, bj, al, bk, bl, bm, V, W, bn int32
	var am, bo, bp, an, bq, br, bs, bt, bu, bv, bw, K, bx, by, bz, ao int32
	var bA, f, bB, ap, bC, bD, bE, aq, L, r, bF, bG, bH, ar, bI, bJ int32
	var x, bK, bL, bM, N, bN, bO, s, y, z, A, bP, bQ, bR, as, at int32
	var au, av, bS, bT, X, bU, bV, bW, h, i, j, k, l, n, bX, bY int32
	var bZ, b0, b1, b2, B, b3, b4, b5 int32
	t = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	c = l0
	Y = t
	o = t
	p = t
	O = t
g:
	aG = m.G1
	if aG == 2 {
		goto h
	}
	e = t
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	D = Y
k:
	aQ = m.G1
	ad = 0
	if base.B2i32(aQ == ad)|base.B2i32(e == ad) != 0 {
		goto l
	}
	d = O
m:
	aT = m.G1
	if aT != 0 {
		goto n
	}
	q = base.B2i32(c == 0)
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	E = q
	Q = o
	w = p
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	S = Q
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	T = S
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	g = c
	G = E
y:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	f = w
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	L = G
	r = T
C:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	ar = L
E:
	bI = m.G1
	if bI == 0 {
		goto F
	}
	x = ar
G:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	N = g
I:
	bN = m.G1
	if bN == 0 {
		goto J
	}
	s = N
	y = x
	z = r
	A = f
c:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
L:
	bR = m.G1
	if bR == 0 {
		goto M
	}
	as = s
	at = y
	au = z
	av = A
N:
	bS = m.G1
	if bS == 0 {
		goto O
	}
	X = as
P:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bW = m.G1
	if bW == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = aB
	Y = aF
	o = aC
	p = aD
	O = aE
	goto g
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = n
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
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
	e = aM
	goto i
j:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	v = c + 4
b:
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if C == 0 {
		goto T
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aO&8220 != 0 {
		goto U
	}
	ab = C
V:
	ac = ab
W:
	D = ac
	goto k
d:
	switch c {
	case 0:
		v = 18725124
		goto b
	default:
	case 2:
		goto X
	case 6:
		goto Y
	}
	if c&1 != 0 {
		goto Z
	}
	Z = 18726620
aa:
	v = Z
	goto b
Y:
	v = 18725120
	goto b
X:
	v = 18725116
	goto b
Z:
	Z = 18725052
	goto aa
T:
	ac = 0
	goto W
U:
	aa = C
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aP&8220 != 0 {
		aa = P
		goto ab
	}
	ab = P
	goto V
l:
	m.StepsLeft = b - 1
	aR = Fn586(m, D)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		h = c
		i = D
		j = o
		k = p
		l = O
		n = 0
		goto a
	}
	d = aR
	goto m
n:
	q = D
	goto o
p:
	if q != 0 {
		s = c
		y = q
		z = o
		A = p
		goto c
	}
	if c&3 != 0 {
		s = c
		y = q
		z = o
		A = p
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 12 {
		s = c
		y = q
		z = o
		A = p
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = ae & -2
	E = af
	Q = af
	w = ae
	goto q
r:
	F = Q
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17213280 {
		T = F
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if R != 0 {
		F = R
		goto ac
	}
	S = R
	goto s
t:
	m.StepsLeft = b - 1
	Fn4019(m, E, 17213280)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aY = m.G1
	if aY == ag {
		h = c
		i = E
		j = S
		k = w
		l = d
		n = ag
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ah = c + 20
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&1 != 0 {
		goto ad
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a2
ae:
	g = ai
	G = a1
	goto y
ad:
	ai = ah
	goto ae
z:
	H = 0
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	J = H
	U = G
	aj = H
	ak = H
ag:
	bd = m.G1
	if bd == 2 {
		goto ah
	}
	al = H
ai:
	bk = m.G1
	if bk == 0 {
		goto aj
	}
	V = aj
	W = ak
ak:
	bn = m.G1
	am = 0
	if base.B2i32(bn == am)|base.B2i32(al == am) != 0 {
		goto al
	}
	an = J
am:
	bq = m.G1
	if bq == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bA = m.G1
	if bA == 1 {
		h = g
		i = G
		j = T
		k = w
		l = d
		n = 2
		goto a
	}
	f = ao
	goto A
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 16
	a8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = a9
	U = ba
	aj = bc
	ak = bb
	goto ag
ao:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = V
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	ao = 0
	goto e
ah:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	al = bj
	goto ai
aj:
	bl = *(*int32)(unsafe.Add(a, _consts[27]))
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	V = bm
	W = bl
	goto ak
al:
	m.StepsLeft = b - 1
	bo = Fn7527(m, V, J, U, W)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto ao
	}
	an = bo
	goto am
an:
	ao = an
	goto e
B:
	ap = f + 16
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bD&32 != 0 {
		goto ap
	}
	aq = ap
aq:
	L = bC
	r = aq
	goto C
ap:
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bE
	goto aq
D:
	m.StepsLeft = b - 1
	bG = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, r)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = g
		i = L
		j = r
		k = f
		l = d
		n = 3
		goto a
	}
	ar = bG
	goto E
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = bJ
	goto G
H:
	m.StepsLeft = b - 1
	bL = m.T0[x].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		h = g
		i = x
		j = r
		k = f
		l = d
		n = 4
		goto a
	}
	N = bL
	goto I
J:
	bO = base.B2i32(N != 1)
	if N != 1 {
		as = bO
		at = x
		au = r
		av = f
		goto N
	}
	m.StepsLeft = b
	return f
K:
	m.StepsLeft = b - 1
	Fn4020(m, s, 16787299)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = s
		i = y
		j = z
		k = A
		l = d
		n = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bT = *(*int32)(unsafe.Add(a, _consts[28]))
	X = bT
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16956860, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		h = X
		i = at
		j = au
		k = av
		l = d
		n = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aX, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7, d, f, W int32
	var as, at, D, a8, a9, ba, bb, bc, bd, be, k, bf, au, av, X, l int32
	var bg, aw, bh, ax, E, bi, bj, bk, bl, bm, n, bn, bo, bp, bq, br int32
	var o, F, p, ay, Y, bs, bt, bu, bv, bw, bx, by, G, bz, bA, Z int32
	var q, bB, az, bC, bD, H, bE, bF, bG, r, I, bH, aA, bI, bJ, aB int32
	var bK, aa, bL, ab, bM, bN, aC, bO, bP, bQ, bR, bS, ac, ad, ae, af int32
	var bT, bU, bV, bW, bX, bY, s, bZ, b0, b1, b2, b3, b4, b5, aD, e int32
	var J, b6, K, t, b7, b8, ag, b9, ca, cb, cc, cd, aE, ce, cf, aF int32
	var aG, cg, ch, ci, cj, ck, cl, cm, aH, cn, co, aI, cp, aJ, L, u int32
	var cq, cr, aK, cs, ct, cu, cv, cw, cx, cy, cz, cA, aL, cB, cC, cD int32
	var aM, aN, cE, aO, v, cF, cG, ah, cH, cI, cJ, cK, cL, w, cM, cN int32
	var cO, cP, cQ, x, N, y, aP, ai, cR, cS, cT, cU, cV, cW, cX, O int32
	var cY, cZ, aj, z, c0, aQ, c1, c2, P, c3, c4, c5, A, Q, c6, aR int32
	var c7, c8, aS, c9, ak, da, al, db, dc, aT, dd, de, df, dg, dh, am int32
	var an, ao, ap, di, dj, dk, dl, dm, dn, B, do, dp, dq, dr, ds, aU int32
	var aV, dt, du, aq, dv, ar, h, dw, dx, dy, dz, R, dA, dB, dC, c int32
	var dD, C, dE, dF, dG, dH, S, T, U, V, dI, dJ, dK, dL, dM, dN int32
	var i, dO, dP, dQ int32
	var aW int64
	_, _ = bO, dd
	j = 0
	aX = m.G1
	if aX == 2 {
		goto j
	}
	d = l0
	f = l1
	W = j
	as = j
	at = j
	D = j
k:
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	k = j
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	X = as
	l = at
o:
	bg = m.G1
	if f != 0 {
		goto p
	}
	aw = 1
q:
	if aw != 0 {
		goto r
	}
s:
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	e = W
	J = X
u:
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	K = J
	t = D
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
y:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	aO = K
A:
	v = aO
e:
	cF = m.G1
	if cF == 0 {
		goto B
	}
C:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	ds = m.G1
	if ds == 0 {
		goto a
	}
	aU = v
	aV = t
F:
	dt = m.G1
	if dt == 0 {
		goto G
	}
	ar = e
	h = aU
H:
	dw = m.G1
	if dw == 0 {
		goto I
	}
	R = ar
J:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
	c = R
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
N:
	C = c
f:
	dE = m.G1
	if dE == 0 {
		goto O
	}
a:
	dH = m.G1
	if dH == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = a2
	f = a7
	W = a3
	as = a4
	at = a5
	D = a6
	goto k
b:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = V
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = U
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 24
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
	k = be
	goto m
n:
	au = m.G0
	av = au - 16
	m.G0 = av
	X = au
	l = av
	goto o
p:
	aw = bg
	goto q
r:
	bh = m.G1
	ax = 0
	if base.B2i32(bh == ax)|base.B2i32(k == ax) != 0 {
		goto Q
	}
R:
	b3 = m.G1
	if b3 == 0 {
		goto a
	}
	goto s
Q:
	E = 0
	bi = m.G1
	if bi == 2 {
		goto S
	}
	o = d
	F = 16885371
	p = E
	ay = E
	Y = E
T:
	bs = m.G1
	if bs == 2 {
		goto U
	}
	G = E
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	q = ay
X:
	bB = m.G1
	az = 0
	if base.B2i32(bB == az)|base.B2i32(G == az) != 0 {
		goto Y
	}
	H = F
Z:
	bE = m.G1
	if bE == 0 {
		goto aa
	}
	r = p
	I = Y
ab:
	bH = m.G1
	if r != 0 {
		goto ac
	}
	aA = 1
ad:
	if aA != 0 {
		goto ae
	}
	ab = r
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
ah:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(G == 2) != 0 {
		goto ai
	}
aj:
	bQ = m.G1
	if bQ == 0 {
		goto ak
	}
g:
	b2 = m.G1
	if b2 == 1 {
		S = W
		T = X
		U = D
		V = 0
		goto b
	}
	goto R
S:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	br = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = bn
	F = br
	p = bo
	ay = bp
	Y = bq
	goto T
c:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = af
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ae
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	goto g
U:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	G = by
	goto V
W:
	bA = m.G0
	Z = bA - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = p
	q = Z
	goto X
Y:
	m.StepsLeft = b - 1
	bC = Fn7448(m, F, p)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ac = F
		ad = p
		ae = Y
		af = 0
		goto c
	}
	H = bC
	goto Z
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(o)+256))
	bG = *(*int32)(unsafe.Add(a, _consts[29]))
	r = bG
	I = bF
	goto ab
ac:
	aA = bH
	goto ad
ae:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(G == 1) != 0 {
		goto al
	}
	aa = r
am:
	bL = m.G1
	if bL == 0 {
		goto an
	}
ao:
	ab = aa
	goto af
al:
	m.StepsLeft = b - 1
	bJ = Fn7939(m, 16824143, 13)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bK = m.G1
	if bK == aB {
		ac = H
		ad = r
		ae = I
		af = aB
		goto c
	}
	aa = bJ
	goto am
an:
	*(*int32)(unsafe.Add(a, _consts[29])) = aa
	goto ao
ag:
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	goto ah
ai:
	aC = 1
	m.StepsLeft = b - 1
	bO = Fn8625(m, I, ab, aC, q)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aC {
		ac = H
		ad = ab
		ae = I
		af = 2
		goto c
	}
	goto aj
ak:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(o)+240)))
	bS = bR | 4096
	*(*uint16)(unsafe.Add(a, uint32(o)+240)) = uint16(bS)
	m.G0 = q + 16
	goto g
t:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = int32(uint32(b5)>>8) & 127
	e = aD
	J = base.B2i32(uint32(aD-14) < 3)
	goto u
v:
	if J != 0 {
		aU = J
		aV = D
		goto F
	}
	K = 16922759
	t = e - 113
	goto w
x:
	switch t {
	case 0:
		v = K
		goto e
	case 1:
		goto ap
	default:
	}
	goto y
ap:
	v = 16918203
	goto e
z:
	ag = 0
	b9 = m.G1
	if b9 == 2 {
		goto aq
	}
	aF = ag
	aG = ag
ar:
	cg = m.G1
	if cg == 2 {
		goto as
	}
	aH = ag
at:
	cn = m.G1
	if cn == 0 {
		goto au
	}
	L = aF
	u = aG
av:
	cq = m.G1
	if cq == 0 {
		goto aw
	}
ax:
	cr = m.G1
	aK = 0
	if base.B2i32(cr == aK)|base.B2i32(aH == aK) != 0 {
		goto ay
	}
az:
	ct = m.G1
	if ct == 0 {
		goto aA
	}
aB:
	cu = m.G1
	if cu == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = 1
	cE = m.G1
	if cE == aN {
		S = e
		T = K
		U = t
		V = aN
		goto b
	}
	aO = aM
	goto A
aq:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aE)))
	cf = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = cf
	aG = ce
	goto ar
aD:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = u
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = L
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	aM = 0
	goto h
as:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aH = cm
	goto at
au:
	co = m.G0
	aI = co - 16
	m.G0 = aI
	if uint32(e) <= 111 {
		goto aE
	}
	aJ = 0
aF:
	L = aJ
	u = aI
	goto av
aE:
	cp = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[30])))
	aJ = cp
	goto aF
aw:
	if L != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4013(m, 16907063, u)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto aD
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.G0 = u + 16
	aM = L
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	goto C
D:
	ah = 0
	cH = m.G1
	if cH == 2 {
		goto aG
	}
	x = d
	N = 16818136
	y = l
	aP = ah
	ai = ah
aH:
	cR = m.G1
	if cR == 2 {
		goto aI
	}
	O = ah
aJ:
	cY = m.G1
	if cY == 0 {
		goto aK
	}
	z = aP
aL:
	c0 = m.G1
	aQ = 0
	if base.B2i32(c0 == aQ)|base.B2i32(O == aQ) != 0 {
		goto aM
	}
	P = N
aN:
	c3 = m.G1
	if c3 == 0 {
		goto aO
	}
	A = y
	Q = ai
aP:
	c6 = m.G1
	if A != 0 {
		goto aQ
	}
	aR = 1
aR:
	if aR != 0 {
		goto aS
	}
	al = A
aT:
	db = m.G1
	if db == 0 {
		goto aU
	}
aV:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(O == 2) != 0 {
		goto aW
	}
aX:
	df = m.G1
	if df == 0 {
		goto aY
	}
i:
	dr = m.G1
	if dr == 1 {
		S = e
		T = v
		U = t
		V = 2
		goto b
	}
	goto E
aG:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 20
	cL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = cM
	N = cQ
	y = cN
	aP = cO
	ai = cP
	goto aH
d:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ap
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ao
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	goto i
aI:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	O = cX
	goto aJ
aK:
	cZ = m.G0
	aj = cZ - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = y
	z = aj
	goto aL
aM:
	m.StepsLeft = b - 1
	c1 = Fn7448(m, N, y)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		am = N
		an = y
		ao = ai
		ap = 0
		goto d
	}
	P = c1
	goto aN
aO:
	c4 = *(*int32)(unsafe.Add(a, uint32(x)+256))
	c5 = *(*int32)(unsafe.Add(a, _consts[29]))
	A = c5
	Q = c4
	goto aP
aQ:
	aR = c6
	goto aR
aS:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(O == 1) != 0 {
		goto aZ
	}
	ak = A
a0:
	da = m.G1
	if da == 0 {
		goto a1
	}
a2:
	al = ak
	goto aT
aZ:
	m.StepsLeft = b - 1
	c8 = Fn7939(m, 16824143, 13)
	a = m.M
	b = m.StepsLeft
	aS = 1
	c9 = m.G1
	if c9 == aS {
		am = P
		an = A
		ao = Q
		ap = aS
		goto d
	}
	ak = c8
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[29])) = ak
	goto a2
aU:
	*(*int32)(unsafe.Add(a, uint32(z))) = P
	goto aV
aW:
	aT = 1
	m.StepsLeft = b - 1
	dd = Fn8625(m, Q, al, aT, z)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == aT {
		am = P
		an = al
		ao = Q
		ap = 2
		goto d
	}
	goto aX
aY:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(x)+240)))
	dh = dg | 4096
	*(*uint16)(unsafe.Add(a, uint32(x)+240)) = uint16(dh)
	m.G0 = z + 16
	goto i
G:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	if du&1 != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if aq == 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	ar = dv
	h = aq
	goto H
I:
	if ar == 0 {
		goto a3
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)+172))
	dy = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if dx <= dy {
		goto a4
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+204))
	R = dz
	goto J
a3:
	C = h
	goto f
a4:
	C = h
	goto f
K:
	m.StepsLeft = b - 1
	dB = Fn5868(m, R, 114, 56)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		S = R
		T = h
		U = aV
		V = 3
		goto b
	}
	c = dB
	goto L
M:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aW
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aW
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 29184
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	goto N
O:
	dF = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(dG)+24)) = f
	goto a
P:
	m.G0 = l + 16
	m.StepsLeft = b
	return f
}
func Fn878(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, I, J, K, L, N, i, O, P, Q, R, S, f, e, z, n int32
	var A, T, U, V, W, X, Y, Z, j, aa, ab, B, ac, w, h, ad int32
	var C, D, ae, af, g, ag, o, ah, ai, p, aj, x, ak, q, al, am int32
	var an, b, ao, y, ap, aq, ar, r, E, as, at, au, c, av, F, aw int32
	var ax, s, t, u, v, ay, az, aA, aB, aC, aD, k, aE, aF, aG int32
	var G, aH, aI, H, aJ, aK, aL int64
	l = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	f = l0
	e = l1
	z = l
	n = l
	A = l
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	j = l
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	w = z
	h = A
g:
	ad = m.G1
	C = 0
	if base.B2i32(ad == C)|base.B2i32(j == C) != 0 {
		goto h
	}
	g = w
i:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(j == 1) != 0 {
		goto j
	}
	p = n
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	q = p
m:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(j == 2) != 0 {
		goto n
	}
	b = q
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	r = g
	E = h
q:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 3) != 0 {
		goto r
	}
	c = r
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = *(*int32)(unsafe.Add(a, uint32(i)+16))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = O
	e = S
	z = P
	n = Q
	A = R
	goto c
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
	m.StepsLeft = d
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	j = Z
	goto e
f:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	B = base.B2i32(ab&32512 == 17152)
	if B != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(f)+156))
		w = B
		h = ac
		goto g
	}
	m.StepsLeft = d
	return e
h:
	D = 1
	m.StepsLeft = d - 1
	ae = Fn4475(m, D, 16)
	a = m.M
	d = m.StepsLeft
	af = m.G1
	if af == D {
		s = w
		t = n
		u = h
		v = 0
		goto a
	}
	g = ae
	goto i
j:
	o = 1
	m.StepsLeft = d - 1
	ah = Fn4475(m, o, o)
	a = m.M
	d = m.StepsLeft
	ai = m.G1
	if ai == o {
		s = g
		t = n
		u = h
		v = o
		goto a
	}
	p = ah
	goto k
l:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	ak = *(*int32)(unsafe.Add(a, uint32(f)+204))
	q = ak
	goto m
n:
	m.StepsLeft = d - 1
	am = Fn5868(m, q, 64, 36)
	a = m.M
	d = m.StepsLeft
	an = m.G1
	if an == 1 {
		s = g
		t = q
		u = h
		v = 2
		goto a
	}
	b = am
	goto o
p:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = G
	*(*int64)(unsafe.Add(a, uint32(b+12))) = G
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 16384
	aH = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aI
	y = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = y + 1
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq&32767 | ap<<15
	ar = *(*int32)(unsafe.Add(a, uint32(f)+204))
	r = ar
	E = y
	goto q
r:
	m.StepsLeft = d - 1
	at = Fn5868(m, r, 43, 36)
	a = m.M
	d = m.StepsLeft
	au = m.G1
	if au == 1 {
		s = r
		t = b
		u = E
		v = 3
		goto a
	}
	c = at
	goto s
t:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = H
	*(*int64)(unsafe.Add(a, uint32(c+12))) = H
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aK
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	F = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = F + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw&32767 | ax<<15
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	aL = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aL
	m.StepsLeft = d
	return b
}
func Fn885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ak, a3, q, al, am, O, a4, a5, u, an, ao, ap, P, aq, ar, y int32
	var r, D, a6, a7, o, as, c, f, a8, E, a9, F, ba, at, G, bb int32
	var Q, v, au, av, aw, ax, R, ay, az, aA, S, aB, aC, bc, z, aD int32
	var aE, aF, T, U, aG, aH, bd, V, be, w, A, i, j, g, k, W int32
	var X, Y, H, bf, aI, Z, aJ, bg, aK, aL, bh, aM, bi, aa, bj, aN int32
	var ab, aO, I, bk, aP, aQ, bl, x, d, J, ac, aR, bm, aS, bn, K int32
	var aT, bo, p, B, e, l, h, n, s, L, ad, t, bp, aU, ae, aV int32
	var bq, aW, aX, br, aY, bs, bt, aZ, bu, af, bv, N, a0, a1, bw, ag int32
	var a2, ah, ai, aj, C int32
	ak = 0
	a3 = m.G0
	q = a3 - 32
	m.G0 = q
	al = 16824168
	am = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if am == -2 {
		c = al
		f = ak
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = am
	O = 1
	a4 = *(*int32)(unsafe.Add(b, uint32(l2)))
	a5 = int32(*(*int16)(unsafe.Add(b, uint32(a4))))
	u = int32(*(*int16)(unsafe.Add(b, uint32(a5<<(uint(O)%32))+uint32(_consts[31]))))
	if u == -1250 {
		goto i
	}
	an = (0 - u) & (u >> 31)
	ao = 162
	ap = 16979 - u
	if ao <= ap {
		goto s
	}
	P = ap
t:
	if P <= an {
		goto i
	}
	aq = 0
	if aq < u {
		goto u
	}
	ar = aq
v:
	y = an
	r = ak
	D = ar << 1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 1 {
		o = r
		goto j
	}
	a6 = int32(*(*int16)(unsafe.Add(b, uint32(D)+uint32(_consts[32]))))
	if y != a6 {
		o = r
		goto j
	}
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(D)+uint32(_consts[33]))))
	if a7 == 64666 {
		o = r
		goto j
	}
	if r == 4 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(q|4+r<<2))) = y
	o = r + 1
j:
	as = y + 1
	if as < P {
		y = as
		r = o
		D = D + 2
		goto w
	}
	switch o + 2 {
	case 0:
		C = o
		goto d
	default:
	case 2:
		goto i
	}
	switch o + 3 {
	case 0:
		C = -2
		goto d
	default:
		c = al
		f = o + 1
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	}
a:
	if c&3 == 0 {
		v = c
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a8 == 0 {
		goto C
	}
	E = c + 1
	if E&3 == 0 {
		v = E
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if a9 == 0 {
		z = E
		goto f
	}
	F = c + 2
	if F&3 == 0 {
		v = F
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ba == 0 {
		z = F
		goto f
	}
	at = 3
	G = c + at
	if G&at == 0 {
		v = G
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == 0 {
		z = G
		goto f
	}
	Q = c + 4
	if Q&3 != 0 {
		z = Q
		goto f
	}
	v = Q
e:
	au = v - 5
	av = v - 4
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = 4
	ax = au + aw
	R = av + aw
	ay = *(*int32)(unsafe.Add(b, uint32(R)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = R
		goto D
	}
	aA = ax
	S = R
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = 1
	aC = aA + aB
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bc != 0 {
		aA = aC
		S = S + aB
		goto E
	}
	z = aC
f:
	aD = z - c
F:
	aE = 1
	aF = aD - f<<(uint(aE)%32) + aE
	if f <= 0 {
		goto G
	}
	T = aF
	U = q
	aG = f
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = 0
	bd = *(*int32)(unsafe.Add(b, uint32(U)))
	V = *(*int32)(unsafe.Add(b, uint32(bd<<2)+uint32(_consts[34])))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if be != 34 {
		goto b
	}
	A = aH
	j = aH
	k = V
	w = A
	i = j
	g = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = g + 1
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	switch X - 34 {
	case 0:
		goto I
	case 1, 2, 3, 4, 6, 7, 8, 9:
		aa = W
		goto k
	case 5:
		goto J
	case 10:
		goto b
	default:
	}
	if X == 92 {
		goto K
	}
	if X != 0 {
		aa = W
		goto k
	}
b:
	m.StepsLeft = a - 1
	bj = Fn9840(m, V)
	b = m.M
	a = m.StepsLeft
	aN = bj
L:
	ab = aN + T
	if T <= ab {
		goto M
	}
	C = -2
d:
	m.G0 = q + 32
	m.StepsLeft = a
	return C
i:
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = -2
	c = 16814868
	f = O
	goto a
s:
	P = ao
	goto t
u:
	ar = u
	goto v
x:
	c = 16814868
	f = O
	goto a
B:
	c = 16813327
	f = 5
	goto a
A:
	c = 16813387
	f = 4
	goto a
z:
	c = 16813441
	f = 3
	goto a
y:
	c = 16814161
	f = 2
	goto a
C:
	aD = 0
	goto F
n:
	bk = *(*int32)(unsafe.Add(b, uint32(l0)))
	if bk < I {
		goto N
	}
	bl = *(*int32)(unsafe.Add(b, uint32(l1)))
	x = 0
	d = bl
	J = c
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ac)
	if ac != 37 {
		goto P
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(J)+1)))
	if bm != 115 {
		goto o
	}
	if f <= x {
		goto o
	}
	aS = 2
	bn = *(*int32)(unsafe.Add(b, uint32(q+x<<(uint(aS)%32))))
	K = *(*int32)(unsafe.Add(b, uint32(bn<<(uint(aS)%32))+uint32(_consts[34])))
	aT = 0
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bo != 34 {
		goto c
	}
	B = aT
	l = aT
	n = K
	p = B
	e = l
	h = n
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = h + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	switch L - 34 {
	case 0:
		goto Q
	case 1, 2, 3, 4, 6, 7, 8, 9:
		af = s
		goto l
	case 5:
		goto R
	case 10:
		goto c
	default:
	}
	if L == 92 {
		goto S
	}
	if L != 0 {
		af = s
		goto l
	}
c:
	if d != 0 {
		goto T
	}
	m.StepsLeft = a - 1
	bw = Fn9840(m, K)
	b = m.M
	a = m.StepsLeft
	ag = bw
p:
	ah = x + 1
	ai = ag
	aj = 2
q:
	x = ah
	d = d + ai
	J = aj + J
	goto O
G:
	I = aF
	goto n
I:
	aN = i
	goto L
k:
	j = i + 1
	k = aa
	i = j
	g = k
	goto g
K:
	aM = g + 2
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if bi != 92 {
		goto b
	}
	aa = aM
	goto k
J:
	if w == 0 {
		goto U
	}
	aI = g + 2
	Z = 0
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = Z + 1
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(Z+aI))))
	if bg == 39 {
		Z = aJ
		goto V
	}
	if aJ == w {
		goto W
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if aK == 0 {
		goto b
	}
	if aK == 39 {
		goto b
	}
	aL = g + 3
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if bh != 39 {
		goto b
	}
	j = i + 3
	k = aL
	i = j
	g = k
	goto g
U:
	Y = 0
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = Y + 1
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(Y+g+2))))
	if bf == 39 {
		Y = H
		goto X
	}
	A = H
	j = H + i
	k = H + g
	w = A
	i = j
	g = k
	goto g
W:
	A = 0
	j = w + i
	k = w + g
	w = A
	i = j
	g = k
	goto g
M:
	aO = aG - 1
	if aO != 0 {
		T = ab
		U = U + 4
		aG = aO
		goto H
	}
	I = ab
	goto n
N:
	aP = I << 1
	if aP < I {
		goto Y
	}
	aQ = aP
Z:
	*(*int32)(unsafe.Add(b, uint32(l0))) = aQ
	C = -1
	goto d
Y:
	aQ = 2147483647
	goto Z
P:
	aR = 1
	if ac != 0 {
		ah = x
		ai = aR
		aj = aR
		goto q
	}
	C = 0
	goto d
o:
	a2 = 1
	ah = x
	ai = a2
	aj = a2
	goto q
Q:
	if d != 0 {
		goto aa
	}
ab:
	ag = e
	goto p
l:
	if d != 0 {
		goto ac
	}
ad:
	l = e + 1
	n = af
	e = l
	h = n
	goto h
S:
	aZ = h + 2
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if bu != 92 {
		goto c
	}
	af = aZ
	goto l
R:
	if p == 0 {
		goto ae
	}
	aU = h + 2
	ae = 0
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = ae + 1
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(ae+aU))))
	if bq == 39 {
		ae = aV
		goto af
	}
	if aV == p {
		goto ag
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if aW == 0 {
		goto c
	}
	if aW == 39 {
		goto c
	}
	aX = h + 3
	br = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if br != 39 {
		goto c
	}
	if d != 0 {
		goto ah
	}
ai:
	l = e + 3
	n = aX
	e = l
	h = n
	goto h
ae:
	ad = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = ad + 1
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(ad+h+2))))
	if bp == 39 {
		ad = t
		goto aj
	}
	if d == 0 {
		goto m
	}
	if t == 0 {
		goto m
	}
	if t == 0 {
		goto m
	}
	base.MemoryCopy(m, d+e, s, t)
m:
	B = t
	l = t + e
	n = t + h
	p = B
	e = l
	h = n
	goto h
ag:
	if d == 0 {
		goto r
	}
	if p == 0 {
		goto r
	}
	base.MemoryCopy(m, d+e, s, p)
r:
	B = 0
	l = p + e
	n = p + h
	p = B
	e = l
	h = n
	goto h
ah:
	aY = d + e
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(s)+2)))
	*(*uint8)(unsafe.Add(b, uint32(aY)+2)) = uint8(bs)
	bt = int32(*(*uint16)(unsafe.Add(b, uint32(s))))
	*(*uint16)(unsafe.Add(b, uint32(aY))) = uint16(bt)
	goto ai
ac:
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(L)
	goto ad
aa:
	bv = 0
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(bv)
	goto ab
T:
	N = 0
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(K+N))))
	*(*uint8)(unsafe.Add(b, uint32(d+N))) = uint8(a0)
	a1 = N + 1
	if a0 != 0 {
		N = a1
		goto ak
	}
	ag = a1 - 1
	goto p
}
func Fn930(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, af, ag, ah, ai, aj, f, ak, al, am, an, ao, ap, aq, b, D int32
	var E, F, G, H, I, ar, as, at, au, av, aw, ax, J, ay, K, L int32
	var N, l, g, n, u, d, o, az, aA, p, aB, aC, O, P, Q, v int32
	var w, aD, R, aE, aF, x, aG, aH, S, h, T, aI, e, i, aJ, y int32
	var aK, U, V, aL, aM, W, X, Y, z, aN, A, Z, B, q, r, aO int32
	var aa, C, aP, aQ, aR, aS, ab, aT, ac, ad, s, t, aU, ae, aV, aW int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	k = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	b = l0
	D = l1
	E = k
	F = k
	G = k
	H = k
	I = k
h:
	ar = m.G1
	if ar == 2 {
		goto i
	}
	J = k
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	L = E
	N = G
	l = I
l:
	g = D
	n = L
	u = F
	d = N
	o = H
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	az = m.G1
	if az == 0 {
		goto m
	}
	p = u
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	w = p
p:
	aD = m.G1
	R = 0
	if base.B2i32(aD == R)|base.B2i32(J == R) != 0 {
		goto q
	}
	x = n
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	S = x
t:
	h = S
	T = w
u:
	aI = m.G1
	if aI == 0 {
		goto v
	}
	X = h
	Y = T
	z = o
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
	Z = X
y:
	B = Z
	q = Y
	r = z
c:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	ac = B
	ad = l
A:
	s = ac
	t = ad
a:
	aU = m.G1
	if aU == 0 {
		goto B
	}
C:
	ae = s
D:
	aV = m.G1
	if aV == 0 {
		goto E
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
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ak
	D = aq
	E = al
	F = am
	G = an
	H = ao
	I = ap
	goto h
F:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 28
	m.StepsLeft = c
	return 0
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	J = ax
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = K
	N = 0
	l = K
	goto l
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = base.B2i32(uint32(aA) <= uint32(n))
	goto n
o:
	if p != 0 {
		v = p
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	O = aC & 64
	if O != 0 {
		v = O
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = base.B2i32(uint32(P) < 2)
	if uint32(P) < 2 {
		h = n
		T = Q
		goto u
	}
	v = Q
d:
	w = v
	goto p
q:
	m.StepsLeft = c - 1
	aE = Fn905(m, b)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto F
	}
	x = aE
	goto r
s:
	if x == 0 {
		aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
		S = aH
		goto t
	}
	m.StepsLeft = c
	return d
v:
	e = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	i = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if i == 13 {
		goto G
	}
	if g&2 == 0 {
		goto e
	}
	if i != 105 {
		goto e
	}
	g = 0
	n = e
	u = e
	d = d | 2
	o = i
	goto b
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aJ) <= uint32(e) {
		B = h
		q = e
		r = 13
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aK = base.B2i32(y == 10)
	if y == 10 {
		goto H
	}
	U = e
I:
	if y == 10 {
		goto J
	}
	V = 13
K:
	B = aK
	q = U
	r = V
	goto c
H:
	U = h + 2
	goto I
J:
	V = 10
	goto K
e:
	aL = base.B2i32(g&1 == 0)
	if g&1 == 0 {
		W = aL
		goto f
	}
	aM = base.B2i32(i != 114)
	if i != 114 {
		W = aM
		goto f
	}
	g = g & -2
	n = e
	u = e
	d = d | 1
	o = i
	goto b
f:
	X = W
	Y = e
	z = i
	goto w
x:
	A = 0
	if z < A {
		s = A
		t = l
		goto a
	}
	Z = A
	goto y
z:
	aa = 0
	if r == 95 {
		s = aa
		t = l
		goto a
	}
	if uint32(r&95-65) < 26 {
		s = aa
		t = l
		goto a
	}
	C = q - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	aQ = aP & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(C) <= uint32(aR) {
		goto L
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aS != 10 {
		goto M
	}
	ab = q - 2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aT != 13 {
		ae = d
		goto D
	}
	ac = d
	ad = ab
	goto A
L:
	m.StepsLeft = c
	return d
M:
	m.StepsLeft = c
	return d
B:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	goto C
E:
	m.StepsLeft = c
	return ae
}
func Fn1112(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bg, bh, bi, bj, bk, h, bl, bm, bn, bo, bp, bq, z, ah, A int32
	var ai, B, p, br, bs, bt, bu, bv, bw, bx, q, by, aE, C, bz, bA int32
	var bB, bC, bD, D, bE, bF, bG, bH, e, i, r, aF, bI, bJ, bK, bL int32
	var bM, bN, bO, aj, bP, j, bQ, bR, aG, aH, aI, E, F, bS, ak, aJ int32
	var bT, aK, bU, bV, bW, aL, bX, aM, G, H, bY, bZ, al, b0, aN, b1 int32
	var b2, aO, aP, aQ, aR, b3, b4, b5, b6, b7, b8, I, b9, ca, cb, aS int32
	var cc, c, cd, aT, d, J, ce, cf, aU, aV, cg, k, K, f, ch, aW int32
	var ci, L, aX, am, an, cj, ao, ck, cl, cm, cn, co, ap, cp, cq, cr int32
	var N, aY, aq, cs, ct, cu, cv, cw, cx, cy, O, cz, cA, aZ, s, cB int32
	var a0, cC, cD, t, cE, P, cF, Q, cG, cH, cI, R, cJ, a1, cK, cL int32
	var S, cM, cN, cO, ar, cP, cQ, cR, as, at, au, cS, cT, cU, cV, cW int32
	var cX, av, cY, cZ, c0, a2, c1, c2, a3, c3, a4, a5, l, u, T, U int32
	var c4, a6, c5, a7, c6, a8, a9, V, W, X, n, v, c7, w, c8, x int32
	var c9, y, da, aw, ax, ay, az, Y, aA, db, dc, dd, ba, aB, Z, aC int32
	var de, bb, bc, bd, be, bf, df, dg, aD, dh, di, dj, aa, ab, ac, ad int32
	var ae, af, ag, dk, dl, dm, dn, do, dp, o, dq, dr, ds int32
	g = 0
	bg = m.G1
	if bg == 2 {
		goto k
	}
	z = l0
	ah = g
	A = g
	ai = g
	B = g
	p = g
l:
	br = m.G1
	if br == 2 {
		goto m
	}
	q = g
n:
	by = m.G1
	aE = 0
	if base.B2i32(by == aE)|base.B2i32(q == aE) != 0 {
		goto o
	}
	c = ai
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	d = z
	J = ah
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	k = J
	K = A
	f = B
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	am = K
	an = f
v:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
x:
	c2 = m.G1
	if c2 == 0 {
		goto y
	}
	a4 = d
	a5 = k
z:
	l = a4
	u = a5
	T = am
	U = an
b:
	c4 = m.G1
	if c4 == 0 {
		goto A
	}
	V = l
	W = u
	X = T
	n = U
	v = p
B:
	c7 = m.G1
	if c7 == 0 {
		goto C
	}
	az = V
	Y = W
	aA = X
D:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 2) != 0 {
		goto E
	}
	ba = Y
F:
	aB = az
	Z = ba
	aC = aA
e:
	de = m.G1
	if de == 0 {
		goto G
	}
	bb = aB
	bc = Z
	bd = aC
	be = n
	bf = v
H:
	df = m.G1
	if df == 0 {
		goto I
	}
	aD = bb
J:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(q == 3) != 0 {
		goto K
	}
L:
	dj = m.G1
	if dj == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = bl
	ah = bq
	A = bm
	ai = bn
	B = bo
	p = bp
	goto l
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = ag
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = af
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 24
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
	q = bx
	goto n
o:
	C = 0
	bz = m.G1
	if bz == 2 {
		goto N
	}
	e = z
	i = 17317340
	r = C
	aF = C
O:
	bI = m.G1
	if bI == 2 {
		goto P
	}
	aj = C
Q:
	bP = m.G1
	if bP != 0 {
		goto R
	}
	j = base.B2i32(e == 0)
S:
	bQ = m.G1
	if bQ == 0 {
		goto T
	}
	aI = C
	E = r
	F = j
U:
	bS = m.G1
	if bS == 0 {
		goto V
	}
W:
	bT = m.G1
	aK = 0
	if base.B2i32(bT == aK)|base.B2i32(aj == aK) != 0 {
		goto X
	}
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
aa:
	bW = m.G1
	if bW == 0 {
		goto ab
	}
	G = E
	H = F
c:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	al = i
ad:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(aj == 1) != 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cc = m.G1
	if cc == 1 {
		aa = z
		ab = ah
		ac = A
		ad = ai
		ae = B
		af = p
		ag = 0
		goto a
	}
	c = aS
	goto p
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	bF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e = bE
	i = bF
	r = bH
	aF = bG
	goto O
g:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aR
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aP
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aS = 0
	goto f
P:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aj = bO
	goto Q
R:
	j = aF
	goto S
T:
	if j != 0 {
		G = r
		H = j
		goto c
	}
	if e&3 != 0 {
		G = r
		H = j
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR&31 != 12 {
		G = r
		H = j
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aH = aG & -2
	aI = aH
	E = aG
	F = aH
	goto U
V:
	ak = aI
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ak {
		goto aa
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aJ != 0 {
		ak = aJ
		goto ah
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn4019(m, F, i)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		aO = i
		aP = E
		aQ = F
		aR = 0
		goto g
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aL = e + 20
	if E&1 != 0 {
		goto ai
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bX
aj:
	aS = aM
	goto f
ai:
	aM = aL
	goto aj
ac:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	al = bZ
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4020(m, e, al)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b1 = m.G1
	if b1 == aN {
		aO = al
		aP = G
		aQ = H
		aR = aN
		goto g
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aT
	J = base.B2i32(aT == 2)
	goto r
s:
	if J != 0 {
		bb = d
		bc = J
		bd = A
		be = B
		bf = p
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cf & -2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = int32(uint32(aU)>>22) & 127
	cg = *(*int32)(unsafe.Add(a, _consts[35]))
	k = aU
	K = base.B2i32(aV == cg)
	f = aV
	goto t
u:
	if K != 0 {
		l = d
		u = k
		T = K
		U = f
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[36]))
	ci = base.B2i32(f == aW)
	if f == aW {
		l = d
		u = k
		T = ci
		U = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[37]))
	aX = base.B2i32(f == L)
	if f == L {
		l = d
		u = k
		T = L
		U = aX
		goto b
	}
	am = L
	an = aX
	goto v
w:
	ao = 0
	ck = m.G1
	if ck == 2 {
		goto ak
	}
	N = d
	aY = ao
	aq = ao
al:
	cs = m.G1
	if cs == 2 {
		goto am
	}
	O = ao
an:
	cz = m.G1
	if cz == 0 {
		goto ao
	}
	s = aY
ap:
	cB = m.G1
	a0 = 0
	if base.B2i32(cB == a0)|base.B2i32(O == a0) != 0 {
		goto aq
	}
	t = N
ar:
	cE = m.G1
	if cE != 0 {
		goto as
	}
	P = base.B2i32(t == -1)
at:
	cF = m.G1
	if cF == 0 {
		goto au
	}
	R = t
av:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(O == 1) != 0 {
		goto aw
	}
ax:
	cL = m.G1
	if cL == 0 {
		goto ay
	}
	S = R
h:
	cM = m.G1
	if cM == 0 {
		goto az
	}
	ar = S
aA:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(O == 2) != 0 {
		goto aB
	}
aC:
	cR = m.G1
	if cR == 0 {
		goto aD
	}
i:
	a2 = 1
	c1 = m.G1
	if c1 == a2 {
		aa = d
		ab = k
		ac = am
		ad = c
		ae = an
		af = p
		ag = a2
		goto a
	}
	goto x
ak:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(ap)))
	cq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	N = cp
	aY = cr
	aq = cq
	goto al
d:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = au
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	goto i
am:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	O = cy
	goto an
ao:
	cA = m.G0
	aZ = cA - 16
	m.G0 = aZ
	s = aZ
	goto ap
aq:
	m.StepsLeft = b - 1
	cC = Fn3568(m, N)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		as = N
		at = aq
		au = 0
		goto d
	}
	t = cC
	goto ar
as:
	P = aq
	goto at
au:
	if P != 0 {
		cI = *(*int32)(unsafe.Add(a, _consts[38]))
		R = cI
		goto av
	}
	if 3 <= uint32(t) {
		goto aE
	}
aF:
	m.G0 = s + 16
	goto i
aE:
	m.StepsLeft = b - 1
	Q = Fn3575(m, t)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if cG != 1 {
		S = Q
		goto h
	}
	m.StepsLeft = b - 1
	cH = Fn3565(m, Q)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		S = Q
		goto h
	}
	goto aF
aw:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16798089, 0)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cK = m.G1
	if cK == a1 {
		as = R
		at = P
		au = a1
		goto d
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cN = *(*int32)(unsafe.Add(a, uint32(S+4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cN
	cO = *(*int32)(unsafe.Add(a, _consts[39]))
	ar = cO
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3993(m, ar, 16816984, s)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		as = ar
		at = P
		au = 2
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = a3
	a5 = c3
	goto z
A:
	a6 = l + 16
	if u&8192 != 0 {
		goto aG
	}
	a7 = a6
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = c6 - a8
	V = base.B2i32(a9 <= 0)
	W = 2
	X = a7
	n = a9
	v = a8
	goto B
aG:
	c5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = c5
	goto aH
C:
	if V != 0 {
		aB = V
		Z = W
		aC = X
		goto e
	}
	w = X + v
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = base.B2i32((c8-43)&253 == 0)
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(x+w))))
	if uint32(c9-58) < 4294967286 {
		aB = x
		Z = W
		aC = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if uint32(n) <= uint32(x) {
		ax = x
		ay = 1
		goto j
	}
	y = x
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(*(*int8)(unsafe.Add(a, uint32(y+w))))
	if uint32(da-58) < 4294967286 {
		ax = y
		ay = y
		goto j
	}
	aw = y + 1
	if aw < n {
		y = aw
		goto aI
	}
	ax = aw
	ay = n
j:
	az = ax
	Y = ay
	aA = w
	goto D
E:
	m.StepsLeft = b - 1
	dc = Fn1134(m, c, 10, Y)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aa = az
		ab = Y
		ac = aA
		ad = c
		ae = n
		af = v
		ag = 2
		goto a
	}
	ba = dc
	goto F
G:
	m.StepsLeft = b
	return Z
I:
	dg = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = dg
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, aD, 16797766, 0)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		aa = aD
		ab = bc
		ac = bd
		ad = c
		ae = be
		af = bf
		ag = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ai, aj, ak, al, am, i, an, ao, ap, aq, ar, as, c, d, e int32
	var p, U, V, at, au, av, aw, ax, ay, az, j, aA, aB, W, h, k int32
	var aC, aD, X, Y, Z, q, f, aE, G, aa, aF, ab, aG, aH, aI, ac int32
	var aJ, g, aK, ad, aL, H, B, aM, ae, aN, C, D, I, J, aO, aP int32
	var af, aQ, K, aR, r, s, l, t, u, aS, aT, aU, ag, L, N, O int32
	var P, aV, aW, E, aX, aY, aZ, F, Q, R, S, T, a0, ah, a1, a2 int32
	var v, w, x, y, z, A, a3, a4, a5, a6, a7, a8, n, a9, ba, bb int32
	o = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	c = l0
	d = l1
	e = l2
	p = o
	U = o
	V = o
e:
	at = m.G1
	if at == 2 {
		goto f
	}
	j = o
g:
	aA = m.G1
	if aA == 0 {
		goto h
	}
	h = U
	k = V
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	Z = o
	q = p
	f = k
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
m:
	aF = m.G1
	ab = 0
	if base.B2i32(aF == ab)|base.B2i32(j == ab) != 0 {
		goto n
	}
o:
	aH = m.G1
	if aH == 0 {
		goto p
	}
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	C = c
	D = d
	I = e
	J = q
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	K = I
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
	r = C
	s = D
	l = K
	t = J
	u = f
b:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	aU = m.G1
	if aU == 0 {
		goto y
	}
	ag = r
	L = s
	N = l
	O = t
	P = u
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	E = ag
B:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	F = E
	Q = L
	R = N
	S = O
	T = P
c:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(j == 4) != 0 {
		goto F
	}
G:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	as = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c = an
	d = ao
	e = ap
	p = as
	U = aq
	V = ar
	goto e
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = A
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = y
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
	m.StepsLeft = b
	return 0
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	j = az
	goto g
h:
	aB = m.G0
	W = aB - 16
	m.G0 = W
	h = W
	k = base.B2i32(e == 0)
	goto i
j:
	if k != 0 {
		r = c
		s = d
		l = e
		t = p
		u = k
		goto b
	}
	if e&3 != 0 {
		r = c
		s = d
		l = e
		t = p
		u = k
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD&31 != 12 {
		r = c
		s = d
		l = e
		t = p
		u = k
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = X & -2
	Z = Y
	q = X
	f = Y
	goto k
l:
	G = Z
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 17924504 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if aa != 0 {
		G = aa
		goto I
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17924504)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		v = c
		w = d
		x = e
		y = q
		z = f
		A = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ac = e + 20
	if q&1 == 0 {
		goto J
	}
	g = ac
K:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aK&1 == 0 {
		ag = c
		L = d
		N = g
		O = q
		P = f
		goto z
	}
	ad = 1
	if c <= 0 {
		F = c
		Q = d
		R = g
		S = ad
		T = f
		goto c
	}
	if c != 1 {
		goto L
	}
	H = 2
	B = ad
M:
	if B == 0 {
		F = c
		Q = d
		R = g
		S = B
		T = f
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aM
	if H != 2 {
		goto N
	}
	ae = 0
O:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = h + 4
	D = aN
	I = g
	J = B
	goto s
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = aJ
	goto K
L:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = aL
	B = base.B2i32(c == 2)
	goto M
N:
	ae = H >> 1
	goto O
t:
	m.StepsLeft = b - 1
	aP = Fn8033(m, D, 923, C)
	a = m.M
	b = m.StepsLeft
	af = 1
	aQ = m.G1
	if aQ == af {
		v = C
		w = D
		x = I
		y = J
		z = f
		A = af
		goto a
	}
	K = aP
	goto u
v:
	m.G0 = h + 16
	m.StepsLeft = b
	return K
w:
	m.StepsLeft = b - 1
	Fn4020(m, l, 16848381)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		v = r
		w = s
		x = l
		y = t
		z = u
		A = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aW = *(*int32)(unsafe.Add(a, _consts[40]))
	E = aW
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		v = E
		w = L
		x = N
		y = O
		z = P
		A = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ah = 1
	m.StepsLeft = b - 1
	Fn8601(m, F, ah, 2)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == ah {
		v = F
		w = Q
		x = R
		y = S
		z = T
		A = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a9, ba, bb, bc, bd, v, be, bf, bg, bh, bi, E, f, V, at int32
	var i, bj, bk, bl, bm, bn, bo, bp, g, bq, br, W, d, bs, au, F int32
	var bt, bu, bv, bw, bx, X, by, bz, bA, e, w, av, bB, bC, bD, bE int32
	var bF, bG, bH, x, bI, j, bJ, bK, aw, ax, ay, k, l, bL, Y, az int32
	var bM, aA, bN, bO, bP, aB, bQ, y, aC, z, A, bR, aD, bS, bT, aE int32
	var Z, aa, bU, bV, G, bW, bX, bY, aF, aG, aH, bZ, b0, ab, b1, b2 int32
	var b3, H, I, J, K, b4, b5, b6, b7, b8, b9, ac, ca, cb, cc, aI int32
	var cd, c, ce, B, cf, cg, L, ch, ad, ci, cj, ck, aJ, cl, N, cm int32
	var ae, cn, co, cp, cq, cr, aK, cs, ct, O, aL, cu, cv, cw, cx, cy int32
	var cz, cA, aM, cB, aN, h, aO, cC, cD, cE, aP, cF, cG, af, cH, aQ int32
	var cI, cJ, cK, cL, cM, cN, cO, aR, cP, cQ, cR, aS, cS, aT, cT, cU int32
	var n, cV, cW, aU, P, aV, o, ag, ah, cX, aW, cY, cZ, c0, c1, c2 int32
	var aX, c3, c4, Q, aY, c5, ai, c6, c7, c8, c9, da, db, dc, dd, aZ int32
	var de, df, aj, dg, a0, dh, di, ak, dj, dk, dl, dm, dn, do, a1, dp int32
	var dq, dr, a2, ds, R, dt, du, S, dv, dw, dx, dy, dz, dA, al, dB int32
	var dC, dD, T, am, an, dE, dF, dG, dH, dI, dJ, dK, dL, a3, a4, dM int32
	var dN, a5, dO, dP, dQ, dR, dS, dT, dU, ao, dV, dW, dX, a6, dY, ap int32
	var dZ, p, aq, ar, d0, a7, d1, d2, a8, d3, U, as, d4, d5, d6, d7 int32
	var d8, q, r, s, t, u, d9, ea, eb, ec, ed, ee, C, ef, eg, eh int32
	D = 0
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	E = l0
	f = l1
	V = D
	at = D
	i = D
m:
	bj = m.G1
	if bj == 2 {
		goto n
	}
	g = D
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	d = at
q:
	bs = m.G1
	au = 0
	if base.B2i32(bs == au)|base.B2i32(g == au) != 0 {
		goto r
	}
	c = E
s:
	ce = m.G1
	if ce != 0 {
		goto t
	}
	B = base.B2i32(f&1 == 0)
u:
	cf = m.G1
	if cf == 0 {
		goto v
	}
	L = f
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	aJ = L
A:
	cl = m.G1
	if cl != 0 {
		goto B
	}
	N = d + 8
C:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	aT = N
E:
	cT = m.G1
	if cT == 0 {
		goto F
	}
	n = B
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	o = aT
	ag = n
	ah = i
I:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	R = ag
K:
	dt = m.G1
	if dt == 0 {
		goto L
	}
	S = ah
M:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	ap = o
O:
	dZ = m.G1
	if dZ == 0 {
		goto P
	}
Q:
	p = ap
	aq = R
	ar = S
d:
	d0 = m.G1
	if d0 == 0 {
		goto R
	}
	U = p
	as = aq
S:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
U:
	d6 = m.G1
	if d6 == 0 {
		goto V
	}
e:
	d8 = m.G1
	if d8 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+4))
	E = be
	f = bi
	V = bf
	at = bg
	i = bh
	goto m
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = u
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(C))) = q
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = t
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 20
	m.StepsLeft = b
	return 0
n:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	g = bp
	goto o
p:
	br = m.G0
	W = br - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = f
	d = W
	goto q
r:
	F = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	e = E
	w = F
	av = F
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	x = F
aa:
	bI = m.G1
	if bI != 0 {
		goto ab
	}
	j = base.B2i32(e == 0)
ac:
	bJ = m.G1
	if bJ == 0 {
		goto ad
	}
	ay = F
	k = w
	l = j
ae:
	bL = m.G1
	if bL == 0 {
		goto af
	}
ag:
	bM = m.G1
	aA = 0
	if base.B2i32(bM == aA)|base.B2i32(x == aA) != 0 {
		goto ah
	}
ai:
	bO = m.G1
	if bO == 0 {
		goto aj
	}
ak:
	bP = m.G1
	if bP == 0 {
		goto al
	}
	z = k
	A = l
c:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(x == 1) != 0 {
		goto am
	}
an:
	bT = m.G1
	if bT == 0 {
		goto ao
	}
	aE = e
	Z = z
	aa = A
ap:
	bU = m.G1
	if bU == 0 {
		goto aq
	}
	G = aE
ar:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(x == 2) != 0 {
		goto as
	}
at:
	bY = m.G1
	if bY == 0 {
		goto au
	}
	aF = G
	aG = Z
	aH = aa
av:
	bZ = m.G1
	if bZ == 0 {
		goto aw
	}
	ab = aF
ax:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(x == 3) != 0 {
		goto ay
	}
az:
	b3 = m.G1
	if b3 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cd = m.G1
	if cd == 1 {
		q = E
		r = f
		s = V
		t = i
		u = 0
		goto a
	}
	c = aI
	goto s
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(X)))
	bz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e = by
	w = bA
	av = bz
	goto Y
b:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = K
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = H
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = I
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	aI = 0
	goto f
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	x = bH
	goto aa
ab:
	j = av
	goto ac
ad:
	if j != 0 {
		z = w
		A = j
		goto c
	}
	if e&3 != 0 {
		z = w
		A = j
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if bK&31 != 12 {
		z = w
		A = j
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = aw & -2
	ay = ax
	k = aw
	l = ax
	goto ae
af:
	Y = ay
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 17924592 {
		goto ak
	}
	az = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if az != 0 {
		Y = az
		goto aB
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4019(m, l, 17924592)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		H = e
		I = k
		J = l
		K = 0
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aB = e + 20
	if k&1 == 0 {
		goto aC
	}
	y = aB
aD:
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if aC&1 == 0 {
		aE = y
		Z = k
		aa = l
		goto ap
	}
	if aC&64 != 0 {
		aF = y
		aG = k
		aH = l
		goto av
	}
	aI = y
	goto f
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	y = bQ
	goto aD
am:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16879315)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bS = m.G1
	if bS == aD {
		H = e
		I = z
		J = A
		K = aD
		goto b
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bV = *(*int32)(unsafe.Add(a, _consts[41]))
	G = bV
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16848438, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		H = G
		I = Z
		J = aa
		K = 2
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	b0 = *(*int32)(unsafe.Add(a, _consts[42]))
	ab = b0
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		H = ab
		I = aG
		J = aH
		K = 3
		goto b
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	B = V
	goto u
v:
	if B != 0 {
		aJ = f
		goto A
	}
	cg = int32(uint32(f) >> 1)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(cg)
	L = d + 15
	goto w
x:
	ad = 1
	m.StepsLeft = b - 1
	Fn1382(m, c, L, ad)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == ad {
		q = c
		r = L
		s = B
		t = i
		u = ad
		goto a
	}
	goto y
z:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ck + 1
	goto e
B:
	N = aJ
	goto C
D:
	ae = 0
	cn = m.G1
	if cn == 2 {
		goto aE
	}
	O = N
	aL = ae
aF:
	cu = m.G1
	if cu == 2 {
		goto aG
	}
	aM = ae
aH:
	cB = m.G1
	if cB == 0 {
		goto aI
	}
	h = aL
	aO = ae
aJ:
	cC = m.G1
	if cC == 0 {
		goto aK
	}
aL:
	cE = m.G1
	aP = 0
	if base.B2i32(cE == aP)|base.B2i32(aM == aP) != 0 {
		goto aM
	}
	af = h
aN:
	cH = m.G1
	if cH == 0 {
		goto aO
	}
aP:
	aQ = af
aQ:
	cI = m.G1
	if cI == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cS = m.G1
	if cS == 1 {
		q = c
		r = N
		s = B
		t = i
		u = 2
		goto a
	}
	aT = aS
	goto E
aE:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 8
	cr = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(aK)))
	ct = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	O = cs
	aL = ct
	goto aF
aS:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = O
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = h
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	aS = 0
	goto g
aG:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aM = cA
	goto aH
aI:
	aN = *(*int32)(unsafe.Add(a, uint32(O)))
	h = aN
	aO = base.B2i32(aN == 0)
	goto aJ
aK:
	if aO != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if cD&31 == 5 {
		aQ = h
		goto aQ
	}
h:
	goto aL
aM:
	m.StepsLeft = b - 1
	cF = Fn6094(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aS
	}
	af = cF
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(O))) = af
	goto aP
aR:
	aS = aQ
	goto g
F:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+136))
	n = cU
	goto G
H:
	if n == 0 {
		goto aT
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, _consts[27]))
	aV = base.B2i32(P == n)
	if P == n {
		p = aU
		aq = aV
		ar = P
		goto d
	}
	o = aU
	ag = aV
	ah = P
	goto I
aT:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = cW
	aq = n
	ar = i
	goto d
J:
	aW = 0
	cY = m.G1
	if cY == 2 {
		goto aU
	}
	Q = o
	aY = aW
aV:
	c5 = m.G1
	if c5 != 0 {
		goto aW
	}
	ai = 0
aX:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto aY
	}
	aZ = aW
aZ:
	if base.B2i32(c6 == 0)|base.B2i32(aZ == 0) != 0 {
		goto a0
	}
	aj = Q
a1:
	dg = m.G1
	if dg == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ds = m.G1
	if ds == 1 {
		q = c
		r = o
		s = ag
		t = ah
		u = 3
		goto a
	}
	R = a2
	goto K
a3:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = Q
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ai
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	a2 = 0
	goto i
aU:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	Q = c3
	aY = c4
	goto aV
aW:
	ai = aY
	goto aX
aY:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aZ = dd
	goto aZ
a0:
	m.StepsLeft = b - 1
	de = Fn3568(m, Q)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto a3
	}
	aj = de
	goto a1
a2:
	if aj < 0 {
		ak = ai
		goto j
	}
	a0 = aj & 16777215
	dh = *(*int32)(unsafe.Add(a, _consts[43]))
	if dh <= a0 {
		ak = 0
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(a0<<4)+uint32(_consts[44])))
	ak = di
j:
	a2 = ak
	goto i
L:
	du = *(*int32)(unsafe.Add(a, uint32(c)+136))
	S = du
	goto M
N:
	dw = m.G1
	if dw == 2 {
		goto a4
	}
	T = o
	am = R
	an = S
a5:
	dE = m.G1
	dF = m.G1
	if dF == 2 {
		goto a6
	}
	a3 = 0
a7:
	if base.B2i32(dE == 0)|base.B2i32(a3 == 0) != 0 {
		goto a8
	}
	a5 = T
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dY = m.G1
	if dY == 1 {
		q = c
		r = o
		s = R
		t = S
		u = 4
		goto a
	}
	ap = a6
	goto O
a4:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	dC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(al)+8))
	T = dB
	am = dC
	an = dD
	goto a5
bb:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a4
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = T
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	a6 = 0
	goto k
a6:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	a3 = dL
	goto a7
a8:
	a4 = 0
	m.StepsLeft = b - 1
	dM = Fn7556(m, T, am, an, a4, 2)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto bb
	}
	a5 = dM
	goto a9
ba:
	a6 = a5
	goto k
P:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	goto Q
R:
	a7 = p + 16
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if d1&32 != 0 {
		goto bc
	}
	a8 = a7
bd:
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	U = d3
	as = a8
	goto S
bc:
	d2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = d2
	goto bd
T:
	m.StepsLeft = b - 1
	Fn1382(m, c, as, U)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		q = c
		r = U
		s = as
		t = ar
		u = 5
		goto a
	}
	goto U
V:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = d7 + U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	goto e
W:
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
}
func Fn1386(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, cp, cq, cr, cs, ct, I, cu, cv, cw, cx, cy, T, aR, ai, aS int32
	var aj, cz, cA, cB, cC, cD, cE, cF, t, cG, cH, aT, cI, cJ, f, u int32
	var j, cK, aU, cL, cM, aV, U, h, cN, aW, cO, cP, i, cQ, n, V int32
	var cR, cS, ak, aX, aY, aZ, cT, al, cU, am, a0, a1, cV, cW, an, a2 int32
	var a3, a4, cX, cY, a5, y, v, z, ao, a6, a7, w, a8, a9, ba, bb int32
	var bc, cZ, W, J, g, c0, K, c1, L, c2, N, O, c3, bd, c4, X int32
	var c5, c6, c7, c8, be, c9, Y, da, db, dc, dd, bf, de, Z, df, dg int32
	var dh, di, bg, dj, aa, dk, dl, dm, dn, bh, bi, bj, bk, x, bl, bm int32
	var bn, bo, do, dp, dq, dr, ds, bp, c, d, e, dt, bq, du, br, dv int32
	var bs, dw, bt, dx, bu, dy, bv, dz, bw, dA, bx, dB, by, dC, bz, dD int32
	var bA, dE, bB, dF, bC, dG, bD, dH, bE, dI, bF, dJ, bG, dK, bH, dL int32
	var bI, dM, ap, aq, ab, ar, k, bJ, dN, p, o, dO, l, bK, dP, dQ int32
	var bL, dR, dS, bM, dT, dU, bN, dV, dW, bO, dX, dY, bP, dZ, d0, bQ int32
	var bR, d1, d2, bS, bT, as, ac, q, r, d3, d4, at, d5, bU, d6, au int32
	var d7, d8, av, d9, ea, aw, eb, ec, ax, ed, ee, ay, ef, eg, s, bV int32
	var bW, bX, eh, bY, az, bZ, ei, ej, ek, b0, ad, aA, aB, ae, el, aC int32
	var em, en, eo, ep, eq, A, er, es, et, eu, ev, ew, aD, aE, aF, af int32
	var b1, b2, ex, ey, ez, eA, eB, eC, eD, b3, eE, eF, aG, b4, aH, aI int32
	var eG, b5, eH, eI, b6, eJ, eK, eL, eM, eN, eO, eP, B, eQ, eR, eS int32
	var b7, b8, eT, b9, eU, aJ, ca, cb, ag, eV, eW, P, eX, eY, eZ, e0 int32
	var e1, e2, aK, e3, cc, aL, aM, e4, e5, ah, e6, e7, e8, cd, aN, ce int32
	var e9, aO, fa, fb, fc, fd, fe, cf, ff, fg, Q, cg, fh, fi, fj, fk int32
	var fl, fm, fn, aP, fo, fp, ch, R, ci, fq, fr, cj, fs, ft, fu, fv int32
	var aQ, fw, ck, fx, fy, cl, cm, fz, fA, fB, fC, fD, fE, cn, fF, fG int32
	var fH, fI, fJ, C, D, E, F, G, fK, fL, fM, fN, fO, fP, S, fQ int32
	var fR, fS int32
	var co int64
	H = 0
	cp = m.G1
	if cp == 2 {
		goto i
	}
	T = l0
	aR = H
	ai = H
	aS = H
	aj = H
j:
	cz = m.G1
	if cz == 2 {
		goto k
	}
	t = H
l:
	cG = m.G1
	if cG == 0 {
		goto m
	}
	f = T
	u = aR
	j = aS
n:
	cK = m.G1
	aU = 0
	if base.B2i32(cK == aU)|base.B2i32(t == aU) != 0 {
		goto o
	}
p:
	cM = m.G1
	if cM == 0 {
		goto q
	}
	U = ai
	h = aj
r:
	cN = m.G1
	if cN == 0 {
		goto s
	}
	aB = u
	ae = U
t:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	b9 = aB
v:
	eU = m.G1
	if eU == 0 {
		goto w
	}
	ca = b9
x:
	cb = ca
	ag = ae
y:
	eV = m.G1
	if eV == 0 {
		goto z
	}
	P = cb
A:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(t == 2) != 0 {
		goto B
	}
C:
	eZ = m.G1
	if eZ == 0 {
		goto D
	}
E:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(t == 3) != 0 {
		goto F
	}
	aK = f
G:
	e3 = m.G1
	if e3 == 0 {
		goto H
	}
	cc = aK
	aL = P
	aM = ag
I:
	e4 = m.G1
	if e4 == 0 {
		goto J
	}
	ah = cc
K:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(t == 4) != 0 {
		goto L
	}
M:
	e8 = m.G1
	if e8 == 0 {
		goto N
	}
	cd = ah
	aN = aL
	ce = aM
O:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(t == 5) != 0 {
		goto P
	}
Q:
	fJ = m.G1
	if fJ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	cv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	T = cu
	aR = cy
	ai = cv
	aS = cw
	aj = cx
	goto j
b:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = G
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(S))) = C
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = F
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 20
	m.StepsLeft = b
	return 0
k:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	t = cF
	goto l
m:
	cH = m.G0
	aT = cH - 32
	m.G0 = aT
	cI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	f = cJ
	u = cI
	j = aT
	goto n
o:
	m.StepsLeft = b - 1
	Fn1404(m, f)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		C = f
		D = u
		E = ai
		F = aj
		G = 0
		goto b
	}
	goto p
q:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	U = base.B2i32(aV <= 0)
	h = aV
	goto r
s:
	if U != 0 {
		cb = u
		ag = U
		goto y
	}
	aW = u + 16
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cO&32 != 0 {
		goto S
	}
	i = aW
T:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+112))
	n = 0
	if i == n {
		goto U
	}
	V = cQ ^ -1
	if 23 <= uint32(h) {
		goto V
	}
	ap = V
	aq = i
	ab = h
W:
	if 8 <= uint32(ab) {
		goto X
	}
	ac = ap
	q = aq
	r = ab
Y:
	if r == 0 {
		s = ac
		goto a
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	d4 = *(*int32)(unsafe.Add(a, uint32((d3^ac)&255<<2)+uint32(_consts[45])))
	at = d4 ^ int32(uint32(ac)>>8)
	if r == 1 {
		s = at
		goto a
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	bU = 2
	d6 = *(*int32)(unsafe.Add(a, uint32((d5^at)&255<<(uint(bU)%32))+uint32(_consts[45])))
	au = d6 ^ int32(uint32(at)>>8)
	if r == bU {
		s = au
		goto a
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	d8 = *(*int32)(unsafe.Add(a, uint32((d7^au)&255<<2)+uint32(_consts[45])))
	av = d8 ^ int32(uint32(au)>>8)
	if r == 3 {
		s = av
		goto a
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	ea = *(*int32)(unsafe.Add(a, uint32((d9^av)&255<<2)+uint32(_consts[45])))
	aw = ea ^ int32(uint32(av)>>8)
	if r == 4 {
		s = aw
		goto a
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	ec = *(*int32)(unsafe.Add(a, uint32((eb^aw)&255<<2)+uint32(_consts[45])))
	ax = ec ^ int32(uint32(aw)>>8)
	if r == 5 {
		s = ax
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	ee = *(*int32)(unsafe.Add(a, uint32((ed^ax)&255<<2)+uint32(_consts[45])))
	ay = ee ^ int32(uint32(ax)>>8)
	if r == 6 {
		s = ay
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	eg = *(*int32)(unsafe.Add(a, uint32((ef^ay)&255<<2)+uint32(_consts[45])))
	s = eg ^ int32(uint32(ay)>>8)
a:
	bV = s ^ -1
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = bV
	co = 0
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = co
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if bX&16 == bW {
		goto aa
	}
	b0 = bW
	ad = bX
ab:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = b0
	aA = ad & 64
	if aA != 0 {
		cc = f
		aL = aA
		aM = ad
		goto I
	}
	aB = aA
	ae = ad
	goto t
S:
	cP = *(*int32)(unsafe.Add(a, uint32(aW)))
	i = cP
	goto T
U:
	bV = 0
	goto Z
V:
	if i&3 == 0 {
		y = V
		v = i
		z = h
		goto c
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cS = *(*int32)(unsafe.Add(a, uint32((cR^V)&255<<2)+uint32(_consts[45])))
	ak = cS ^ int32(uint32(V)>>8)
	aX = 1
	aY = i + aX
	aZ = h - aX
	if aZ == 0 {
		goto d
	}
	if aY&3 == 0 {
		goto d
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	al = 2
	cU = *(*int32)(unsafe.Add(a, uint32((cT^ak)&255<<(uint(al)%32))+uint32(_consts[45])))
	am = cU ^ int32(uint32(ak)>>8)
	a0 = i + al
	a1 = h - al
	if a1 == 0 {
		goto e
	}
	if a0&3 == 0 {
		goto e
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cW = *(*int32)(unsafe.Add(a, uint32((cV^am)&255<<2)+uint32(_consts[45])))
	an = cW ^ int32(uint32(am)>>8)
	a2 = 3
	a3 = i + a2
	a4 = h - a2
	if a4 == 0 {
		goto f
	}
	if a3&3 == 0 {
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	cY = *(*int32)(unsafe.Add(a, uint32((cX^an)&255<<2)+uint32(_consts[45])))
	a5 = 4
	y = cY ^ int32(uint32(an)>>8)
	v = i + a5
	z = h - a5
c:
	ao = base.I32_div_u_s(z, int32(20))
	a6 = ao - 1
	if a6 == 0 {
		goto ac
	}
	a7 = y
	w = v
	a8 = n
	a9 = n
	ba = n
	bb = n
	bc = a6
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	W = cZ ^ a7
	J = 22
	g = 1020
	c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(J)%32))&g)+uint32(_consts[46])))
	K = 14
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(K)%32))&g)+uint32(_consts[47])))
	L = 6
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(L)%32))&g)+uint32(_consts[48])))
	N = 255
	O = 2
	c3 = *(*int32)(unsafe.Add(a, uint32(W&N<<(uint(O)%32))+uint32(_consts[49])))
	bd = c0 ^ (c1 ^ (c2 ^ c3))
	c4 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	X = c4 ^ bb
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(J)%32))&g)+uint32(_consts[46])))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(K)%32))&g)+uint32(_consts[47])))
	c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(L)%32))&g)+uint32(_consts[48])))
	c8 = *(*int32)(unsafe.Add(a, uint32(X&N<<(uint(O)%32))+uint32(_consts[49])))
	be = c5 ^ (c6 ^ (c7 ^ c8))
	c9 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	Y = c9 ^ ba
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(J)%32))&g)+uint32(_consts[46])))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(K)%32))&g)+uint32(_consts[47])))
	dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(L)%32))&g)+uint32(_consts[48])))
	dd = *(*int32)(unsafe.Add(a, uint32(Y&N<<(uint(O)%32))+uint32(_consts[49])))
	bf = da ^ (db ^ (dc ^ dd))
	de = *(*int32)(unsafe.Add(a, uint32(w+8)))
	Z = de ^ a8
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(J)%32))&g)+uint32(_consts[46])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(K)%32))&g)+uint32(_consts[47])))
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(L)%32))&g)+uint32(_consts[48])))
	di = *(*int32)(unsafe.Add(a, uint32(Z&N<<(uint(O)%32))+uint32(_consts[49])))
	bg = df ^ (dg ^ (dh ^ di))
	dj = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aa = dj ^ a9
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(J)%32))&g)+uint32(_consts[46])))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(K)%32))&g)+uint32(_consts[47])))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(L)%32))&g)+uint32(_consts[48])))
	dn = *(*int32)(unsafe.Add(a, uint32(aa&N<<(uint(O)%32))+uint32(_consts[49])))
	bh = dk ^ (dl ^ (dm ^ dn))
	bi = bc - 1
	if bi != 0 {
		a7 = bd
		w = w + 20
		a8 = bg
		a9 = bh
		ba = bf
		bb = be
		bc = bi
		goto ad
	}
	bj = 20
	bk = bd
	x = v + ao*bj - bj
	bl = bg
	bm = bh
	bn = bf
	bo = be
ae:
	do = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	bp = ds ^ bk
	c = 8
	d = 255
	e = 2
	dt = *(*int32)(unsafe.Add(a, uint32(bp&d<<(uint(e)%32))+uint32(_consts[45])))
	bq = int32(uint32(bp)>>(uint(c)%32)) ^ dt
	du = *(*int32)(unsafe.Add(a, uint32(bq&d<<(uint(e)%32))+uint32(_consts[45])))
	br = int32(uint32(bq)>>(uint(c)%32)) ^ du
	dv = *(*int32)(unsafe.Add(a, uint32(br&d<<(uint(e)%32))+uint32(_consts[45])))
	bs = int32(uint32(br)>>(uint(c)%32)) ^ dv
	dw = *(*int32)(unsafe.Add(a, uint32(bs&d<<(uint(e)%32))+uint32(_consts[45])))
	bt = dr ^ (dw ^ bm) ^ int32(uint32(bs)>>(uint(c)%32))
	dx = *(*int32)(unsafe.Add(a, uint32(bt&d<<(uint(e)%32))+uint32(_consts[45])))
	bu = int32(uint32(bt)>>(uint(c)%32)) ^ dx
	dy = *(*int32)(unsafe.Add(a, uint32(bu&d<<(uint(e)%32))+uint32(_consts[45])))
	bv = int32(uint32(bu)>>(uint(c)%32)) ^ dy
	dz = *(*int32)(unsafe.Add(a, uint32(bv&d<<(uint(e)%32))+uint32(_consts[45])))
	bw = int32(uint32(bv)>>(uint(c)%32)) ^ dz
	dA = *(*int32)(unsafe.Add(a, uint32(bw&d<<(uint(e)%32))+uint32(_consts[45])))
	bx = dq ^ (dA ^ bl) ^ int32(uint32(bw)>>(uint(c)%32))
	dB = *(*int32)(unsafe.Add(a, uint32(bx&d<<(uint(e)%32))+uint32(_consts[45])))
	by = int32(uint32(bx)>>(uint(c)%32)) ^ dB
	dC = *(*int32)(unsafe.Add(a, uint32(by&d<<(uint(e)%32))+uint32(_consts[45])))
	bz = int32(uint32(by)>>(uint(c)%32)) ^ dC
	dD = *(*int32)(unsafe.Add(a, uint32(bz&d<<(uint(e)%32))+uint32(_consts[45])))
	bA = int32(uint32(bz)>>(uint(c)%32)) ^ dD
	dE = *(*int32)(unsafe.Add(a, uint32(bA&d<<(uint(e)%32))+uint32(_consts[45])))
	bB = dp ^ (dE ^ bn) ^ int32(uint32(bA)>>(uint(c)%32))
	dF = *(*int32)(unsafe.Add(a, uint32(bB&d<<(uint(e)%32))+uint32(_consts[45])))
	bC = int32(uint32(bB)>>(uint(c)%32)) ^ dF
	dG = *(*int32)(unsafe.Add(a, uint32(bC&d<<(uint(e)%32))+uint32(_consts[45])))
	bD = int32(uint32(bC)>>(uint(c)%32)) ^ dG
	dH = *(*int32)(unsafe.Add(a, uint32(bD&d<<(uint(e)%32))+uint32(_consts[45])))
	bE = int32(uint32(bD)>>(uint(c)%32)) ^ dH
	dI = *(*int32)(unsafe.Add(a, uint32(bE&d<<(uint(e)%32))+uint32(_consts[45])))
	bF = do ^ (dI ^ bo) ^ int32(uint32(bE)>>(uint(c)%32))
	dJ = *(*int32)(unsafe.Add(a, uint32(bF&d<<(uint(e)%32))+uint32(_consts[45])))
	bG = int32(uint32(bF)>>(uint(c)%32)) ^ dJ
	dK = *(*int32)(unsafe.Add(a, uint32(bG&d<<(uint(e)%32))+uint32(_consts[45])))
	bH = int32(uint32(bG)>>(uint(c)%32)) ^ dK
	dL = *(*int32)(unsafe.Add(a, uint32(bH&d<<(uint(e)%32))+uint32(_consts[45])))
	bI = int32(uint32(bH)>>(uint(c)%32)) ^ dL
	dM = *(*int32)(unsafe.Add(a, uint32(bI&d<<(uint(e)%32))+uint32(_consts[45])))
	ap = int32(uint32(bI)>>(uint(c)%32)) ^ dM
	aq = x + 20
	ab = z + ao*-20
	goto W
d:
	y = ak
	v = aY
	z = aZ
	goto c
e:
	y = am
	v = a0
	z = a1
	goto c
f:
	y = an
	v = a3
	z = a4
	goto c
ac:
	bk = y
	x = v
	bl = n
	bm = n
	bn = n
	bo = n
	goto ae
X:
	ar = ap
	k = aq
	bJ = ab
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	p = 255
	o = 2
	dO = *(*int32)(unsafe.Add(a, uint32((dN^ar)&p<<(uint(o)%32))+uint32(_consts[45])))
	l = 8
	bK = dO ^ int32(uint32(ar)>>(uint(l)%32))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	dQ = *(*int32)(unsafe.Add(a, uint32((dP^bK)&p<<(uint(o)%32))+uint32(_consts[45])))
	bL = int32(uint32(bK)>>(uint(l)%32)) ^ dQ
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(k+o))))
	dS = *(*int32)(unsafe.Add(a, uint32((dR^bL)&p<<(uint(o)%32))+uint32(_consts[45])))
	bM = int32(uint32(bL)>>(uint(l)%32)) ^ dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	dU = *(*int32)(unsafe.Add(a, uint32((dT^bM)&p<<(uint(o)%32))+uint32(_consts[45])))
	bN = int32(uint32(bM)>>(uint(l)%32)) ^ dU
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	dW = *(*int32)(unsafe.Add(a, uint32((dV^bN)&p<<(uint(o)%32))+uint32(_consts[45])))
	bO = int32(uint32(bN)>>(uint(l)%32)) ^ dW
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	dY = *(*int32)(unsafe.Add(a, uint32((dX^bO)&p<<(uint(o)%32))+uint32(_consts[45])))
	bP = int32(uint32(bO)>>(uint(l)%32)) ^ dY
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	d0 = *(*int32)(unsafe.Add(a, uint32((dZ^bP)&p<<(uint(o)%32))+uint32(_consts[45])))
	bQ = int32(uint32(bP)>>(uint(l)%32)) ^ d0
	bR = 7
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bR))))
	d2 = *(*int32)(unsafe.Add(a, uint32((d1^bQ)&p<<(uint(o)%32))+uint32(_consts[45])))
	bS = int32(uint32(bQ)>>(uint(l)%32)) ^ d2
	bT = k + l
	as = bJ - l
	if uint32(bR) < uint32(as) {
		ar = bS
		k = bT
		bJ = as
		goto af
	}
	ac = bS
	q = bT
	r = as
	goto Y
aa:
	eh = m.G0
	bY = 16
	az = eh - bY
	m.G0 = az
	bZ = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bZ
	ei = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	m.StepsLeft = b - 1
	ej = Fn8588(m, ei)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + bY
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = base.B2i32(base.B2i32(ej != 0) != 0)
	ad = ek
	goto ab
u:
	aC = 0
	em = m.G1
	if em == 2 {
		goto ag
	}
	aD = 917
	aE = j
	aF = 918
	af = j
	b1 = aC
	b2 = aC
ah:
	ex = m.G1
	if ex == 2 {
		goto ai
	}
	b3 = aC
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	aH = b1
	aI = b2
al:
	eG = m.G1
	b5 = 0
	if base.B2i32(eG == b5)|base.B2i32(b3 == b5) != 0 {
		goto am
	}
	b6 = af
an:
	eJ = m.G1
	if eJ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b8 = 1
	eT = m.G1
	if eT == b8 {
		C = f
		D = aB
		E = ae
		F = h
		G = b8
		goto b
	}
	b9 = b7
	goto v
ag:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 24
	eq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	es = *(*int32)(unsafe.Add(a, uint32(A)+4))
	et = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aD = er
	aE = es
	aF = et
	af = eu
	b1 = ew
	b2 = ev
	goto ah
ap:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aH
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 24
	b7 = 0
	goto g
ai:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	b3 = eD
	goto aj
ak:
	eF = m.G0
	aG = eF - 16
	m.G0 = aG
	b4 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = b4
	aH = b4
	aI = aG
	goto al
am:
	m.StepsLeft = b - 1
	eH = Fn4149(m, aH, aD, aE, aF, af)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto ap
	}
	b6 = eH
	goto an
ao:
	m.G0 = aI + 16
	b7 = b6
	goto g
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aJ != 0 {
		cd = f
		aN = aJ
		ce = ae
		goto O
	}
	ca = aJ
	goto x
z:
	eW = *(*int32)(unsafe.Add(a, uint32(f)+128))
	P = eW
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		C = f
		D = P
		E = ag
		F = h
		G = 2
		goto b
	}
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(f)+104)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 2
	goto E
F:
	m.StepsLeft = b - 1
	e1 = Fn1353(m, f)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		C = f
		D = P
		E = ag
		F = h
		G = 3
		goto b
	}
	aK = e1
	goto G
H:
	m.G0 = j + 32
	m.StepsLeft = b
	return aK
J:
	e5 = *(*int32)(unsafe.Add(a, _consts[42]))
	ah = e5
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, ah, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		C = ah
		D = aL
		E = aM
		F = h
		G = 4
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aO = 0
	fa = m.G1
	if fa == 2 {
		goto aq
	}
	Q = aN
	cg = aO
ar:
	fh = m.G1
	if fh == 2 {
		goto as
	}
	aP = aO
at:
	fo = m.G1
	if fo == 0 {
		goto au
	}
	R = cg
	ci = aO
av:
	fq = m.G1
	if fq == 0 {
		goto aw
	}
ax:
	fr = m.G1
	cj = 0
	if base.B2i32(fr == cj)|base.B2i32(aP == cj) != 0 {
		goto ay
	}
az:
	ft = m.G1
	if ft == 0 {
		goto aA
	}
aB:
	fu = m.G1
	if fu == 0 {
		goto aC
	}
	aQ = R
aD:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aP == 1) != 0 {
		goto aE
	}
aF:
	fy = m.G1
	if fy == 0 {
		goto aG
	}
aH:
	fI = m.G1
	if fI == 1 {
		C = cd
		D = aN
		E = ce
		F = h
		G = 5
		goto b
	}
	goto Q
aq:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 8
	fe = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(cf)))
	fg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	Q = ff
	cg = fg
	goto ar
h:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = cm
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = Q
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = cl
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	goto aH
as:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aP = fn
	goto at
au:
	fp = m.G0
	ch = fp - 16
	m.G0 = ch
	R = ch
	ci = base.B2i32(4294967287 < uint32(Q-9))
	goto av
aw:
	if ci != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, R)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		cl = R
		cm = 0
		goto h
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	fv = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	aQ = fv
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4142(m, aQ, Q)
	a = m.M
	b = m.StepsLeft
	ck = 1
	fx = m.G1
	if fx == ck {
		cl = aQ
		cm = ck
		goto h
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aq, ar, as, at, au, p, av, aw, ax, ay, az, c, d, q, V int32
	var r, aA, aB, aC, aD, aE, aF, aG, f, aH, g, aI, aJ, W, X, J int32
	var s, D, aK, E, K, L, aL, Y, aM, aN, Z, aO, aa, aP, F, N int32
	var e, t, u, aQ, ab, aR, aS, ac, aT, G, aU, aV, aW, aX, ad, aY int32
	var aZ, ae, O, af, v, a0, h, w, a1, ag, ah, ai, x, y, z, A int32
	var a2, a3, a4, P, Q, R, S, a5, a6, a7, a8, a9, ba, bb, bc, H int32
	var bd, be, bf, bg, bh, bi, bj, T, bk, aj, bl, bm, I, bn, bo, ak int32
	var bp, al, bq, am, an, br, bs, bt, bu, bv, ao, bw, bx, by, bz, bA int32
	var ap, bB, U, bC, bD, bE, i, j, k, l, n, o, bF, bG, bH, bI int32
	var bJ, bK, B, bL, bM, bN int32
	_ = a1
	C = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	d = l1
	q = C
	V = C
	r = C
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	f = C
h:
	aH = m.G1
	if aH != 0 {
		goto i
	}
	g = base.B2i32(c == 0)
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	J = q
	s = g
	D = r
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	L = J
n:
	aL = m.G1
	Y = 0
	if base.B2i32(aL == Y)|base.B2i32(f == Y) != 0 {
		goto o
	}
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	Z = L
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	e = Z
	t = s
	u = D
t:
	aQ = m.G1
	if aQ|t == 0 {
		goto u
	}
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	G = t
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
y:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	ad = d
A:
	aY = m.G1
	if aY == 0 {
		goto B
	}
	ae = u
C:
	O = ad
	af = G
	v = ae
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	x = O
	y = e
	z = af
	A = v
b:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	P = x
	Q = y
	R = z
	S = A
I:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	U = c
K:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	bE = m.G1
	if bE == 0 {
		goto N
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
	p = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = av
	d = az
	q = aw
	V = ax
	r = ay
	goto f
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = o
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	m.StepsLeft = b
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	f = aG
	goto h
i:
	g = V
	goto j
k:
	if g != 0 {
		x = d
		y = q
		z = g
		A = r
		goto b
	}
	if c&3 != 0 {
		x = d
		y = q
		z = g
		A = r
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&31 != 12 {
		x = d
		y = q
		z = g
		A = r
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	J = X
	s = X
	D = W
	goto l
m:
	E = J
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17925172 {
		Z = E
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if K != 0 {
		E = K
		goto O
	}
	L = K
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, s, 17925172)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		i = c
		j = d
		k = L
		l = s
		n = D
		o = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aa = c + 20
	if D&1 == 0 {
		goto P
	}
	F = aa
Q:
	N = *(*int32)(unsafe.Add(a, uint32(F)))
	if N == 0 {
		P = d
		Q = F
		R = s
		S = N
		goto I
	}
	e = F
	t = base.B2i32(d&1 == 0)
	u = N
	goto t
P:
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	F = aP
	goto Q
u:
	ab = d >> 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ab
	O = ab
	af = t
	v = u
	goto D
v:
	m.StepsLeft = b - 1
	aS = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aT = m.G1
	if aT == ac {
		i = c
		j = d
		k = e
		l = t
		n = u
		o = ac
		goto a
	}
	G = aS
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	goto y
z:
	m.StepsLeft = b - 1
	aW = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		i = c
		j = d
		k = e
		l = G
		n = u
		o = 2
		goto a
	}
	ad = aW
	goto A
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = aZ
	goto C
E:
	if O != 0 {
		goto R
	}
	h = -1
S:
	w = 0
	a1 = base.B2i32(w < h)
	if w < h {
		goto T
	}
	ag = w
U:
	*(*int32)(unsafe.Add(a, uint32(v)+404)) = ag
	if w < h {
		goto V
	}
	ah = 0
W:
	*(*int32)(unsafe.Add(a, uint32(v)+396)) = ah
	if w < h {
		goto X
	}
	ai = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(v)+400)) = ai
	m.StepsLeft = b
	return c
R:
	h = 1000
	goto S
T:
	ag = h
	goto U
V:
	ah = 1106
	goto W
X:
	ai = e
	goto Y
F:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16873807)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		i = c
		j = x
		k = y
		l = z
		n = A
		o = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a6 = m.G1
	if a6 == 2 {
		goto Z
	}
	H = 16839278
aa:
	bd = m.G1
	if bd == 2 {
		goto ab
	}
	T = 0
ac:
	bk = m.G1
	aj = 0
	if base.B2i32(bk == aj)|base.B2i32(T == aj) != 0 {
		goto ad
	}
	I = H
ae:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(T == 1) != 0 {
		goto af
	}
	al = I
ag:
	bq = m.G1
	if bq == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		i = c
		j = P
		k = Q
		l = R
		n = S
		o = 4
		goto a
	}
	U = ap
	goto K
Z:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	H = bc
	goto aa
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = an
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + ao
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = am
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + ao
	ap = 0
	goto c
ab:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = bj
	goto ac
ad:
	m.StepsLeft = b - 1
	bl = Fn7547(m, H)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		am = H
		an = 0
		goto d
	}
	I = bl
	goto ae
af:
	m.StepsLeft = b - 1
	bo = Fn8435(m, I)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bp = m.G1
	if bp == ak {
		am = I
		an = ak
		goto d
	}
	al = bo
	goto ag
ah:
	ap = al
	goto c
L:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16873695, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		i = U
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1761(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, V, W, X, Y, Z, h, aa, ab, ac, ad, ae, b, B, C, D int32
	var E, af, ag, ah, ai, aj, ak, al, e, am, F, G, H, v, an, I int32
	var J, w, d, o, p, ao, ap, aq, q, ar, K, as, at, L, au, av int32
	var N, r, aw, ax, f, ay, O, az, aA, s, aB, aC, aD, aE, aF, aG int32
	var P, Q, x, aH, aI, aJ, y, aK, aL, t, aM, aN, u, aO, aP, aQ int32
	var z, aR, aS, aT, aU, aV, R, S, T, U, aW, aX, A, aY, aZ, i int32
	var j, k, l, a0, a1, a2, a3, a4, a5, n, a6, a7, a8 int32
	_, _ = aS, aU
	g = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	b = l0
	B = g
	C = g
	D = g
	E = g
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	e = g
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	H = B
	v = C
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	w = H
	d = v
	o = D
	p = E
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	q = w
m:
	ar = m.G1
	K = 0
	if base.B2i32(ar == K)|base.B2i32(e == K) != 0 {
		goto n
	}
	L = q
o:
	au = m.G1
	if au == 0 {
		goto p
	}
	N = L
q:
	r = N
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	f = o
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	aA = m.G1
	if aA != 0 {
		goto w
	}
	s = base.B2i32(d == 0)
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	x = s
z:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	y = x
c:
	aK = m.G1
	if aK == 0 {
		goto D
	}
	t = y
E:
	aM = m.G1
	if aM == 0 {
		goto F
	}
	u = t
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	z = d
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	S = u
K:
	T = S
	U = z
L:
	aW = m.G1
	if aW == 0 {
		goto M
	}
	A = T
N:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
b:
	m.StepsLeft = c
	return
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = aa
	B = ae
	C = ab
	D = ac
	E = ad
	goto e
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = p
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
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
	e = al
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = F - 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	H = F
	v = G
	goto i
j:
	if v != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	w = J
	d = J
	o = base.B2i32(I == 0)
	p = I
	goto k
l:
	if o != 0 {
		r = w
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	q = aq
	goto m
n:
	m.StepsLeft = c - 1
	as = m.T0[q].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == 1 {
		i = q
		j = d
		k = o
		l = 0
		goto a
	}
	L = as
	goto o
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	N = av
	goto q
s:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = ax
	goto t
u:
	m.StepsLeft = c - 1
	Fn1786(m, r, f)
	a = m.M
	c = m.StepsLeft
	O = 1
	az = m.G1
	if az == O {
		i = r
		j = d
		k = f
		l = O
		goto a
	}
	goto v
w:
	s = r
	goto x
y:
	if s != 0 {
		y = s
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(aC) <= uint32(b) {
		goto P
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(aD) <= uint32(b) {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(aF)) {
		aG = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = aG
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		m.StepsLeft = c
		return
	}
P:
	P = *(*int32)(unsafe.Add(a, uint32(d)+552))
	Q = base.B2i32(P == 0)
	if P == 0 {
		y = Q
		goto c
	}
	x = Q
	goto z
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	m.StepsLeft = c
	return
A:
	m.StepsLeft = c - 1
	Fn1663(m, d, b)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		i = x
		j = d
		k = f
		l = 2
		goto a
	}
	goto B
C:
	m.StepsLeft = c
	return
D:
	aL = *(*int32)(unsafe.Add(a, _consts[50]))
	t = base.B2i32(aL == 0)
	goto E
F:
	if t != 0 {
		T = t
		U = d
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, _consts[52]))
	u = aN
	goto G
H:
	m.StepsLeft = c - 1
	aP = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		i = u
		j = d
		k = f
		l = 3
		goto a
	}
	z = aP
	goto I
J:
	aS = 18699368
	aT = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aT - z
	aU = 18699404
	aV = *(*int32)(unsafe.Add(a, _consts[54]))
	R = aV - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = R
	S = R
	goto K
M:
	aX = *(*int32)(unsafe.Add(a, _consts[51]))
	A = aX
	goto N
O:
	m.StepsLeft = c - 1
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		i = A
		j = U
		k = f
		l = 4
		goto a
	}
	goto b
	goto b
}
func Fn1848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, aC, aD, aE, aF, aG, h, aH, aI, aJ, aK, aL, e, f, b, d int32
	var R, aM, aN, aO, aP, aQ, aR, aS, F, aT, aU, S, l, aV, T, aW int32
	var U, V, aX, aY, W, G, aZ, n, X, Y, a0, Z, aa, a1, a2, ab int32
	var H, a3, o, a4, a5, a6, a7, u, a8, v, a9, ac, w, ba, I, i int32
	var ad, ae, af, ag, J, ah, ai, aj, K, ak, al, bb, p, am, L, an int32
	var bc, x, g, y, bd, ao, be, bf, q, bg, ap, aq, ar, bh, as, at int32
	var r, z, A, B, bi, bj, N, O, C, s, D, bk, bl, au, bm, av int32
	var aw, ax, ay, az, aA, bn, bo, bp, bq, br, bs, j, bt, bu, bv int32
	var bw, k, t, E, P, aB int64
	Q = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	e = l0
	f = l1
	b = l2
	d = l3
	R = Q
	k = 0
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	F = Q
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	l = R
m:
	aV = m.G1
	if aV|l == 0 {
		goto n
	}
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	x = e
	g = d
	y = l
	t = k
p:
	bd = m.G1
	ao = 0
	if base.B2i32(bd == ao)|base.B2i32(F == ao) != 0 {
		goto q
	}
	q = x
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	as = b
	at = y
t:
	r = q
	z = as
	A = g
	B = at
	E = t
d:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	N = r
	O = f
	C = z
	s = A
	D = B
	P = E
e:
	bk = m.G1
	if base.B2i32(bk == 0)&base.B2i32(s == -12) != 0 {
		goto a
	}
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(F == 1) != 0 {
		goto v
	}
a:
	m.StepsLeft = c
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bw = *(*int64)(unsafe.Add(a, uint32(h)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = aH
	f = aL
	b = aI
	d = aJ
	R = aK
	k = bw
	goto i
f:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = aA
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = aB
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 28
	m.StepsLeft = c
	return
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	F = aS
	goto k
l:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aU != 0 {
		goto w
	}
x:
	l = base.B2i32(0 <= d)
	goto m
w:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(S)
	goto x
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+83)))
	if aW != 0 {
		N = e
		O = f
		C = b
		s = d
		D = T
		P = k
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+104))
	V = f - U
	aX = base.I32_div_u_s(V, int32(20))
	if V < 0 {
		goto y
	}
	W = aX
z:
	G = U + W*20
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if aZ != 0 {
		goto A
	}
	o = G
B:
	if d == -3 {
		goto C
	}
	if b == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b
	if d != -12 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + 1
	m.StepsLeft = c
	return
y:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+108))
	W = aY - 1
	goto z
A:
	n = G
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = X
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+83)))
	if a0 != 0 {
		N = e
		O = n
		C = b
		s = d
		D = Y
		P = k
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+104))
	aa = n - Z
	a1 = base.I32_div_u_s(aa, int32(20))
	if aa < 0 {
		goto E
	}
	ab = a1
F:
	H = Z + ab*20
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if a3 != 0 {
		n = H
		goto D
	}
	o = H
	goto B
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ab = a2 - 1
	goto F
C:
	a4 = 253
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b
	m.StepsLeft = c
	return
o:
	if d == 0 {
		goto G
	}
	if b != 0 {
		L = d
		goto g
	}
	r = 0
	z = b
	A = d
	B = l
	E = k
	goto d
g:
	an = L + 1
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	x = bc
	g = L
	y = an
	t = base.I64_extend_i32_u(an)
	goto p
H:
	if b&3 == 0 {
		i = b
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a7 == 0 {
		goto I
	}
	u = b + 1
	if u&3 == 0 {
		i = u
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a8 == 0 {
		p = u
		goto c
	}
	v = b + 2
	if v&3 == 0 {
		i = v
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a9 == 0 {
		p = v
		goto c
	}
	ac = 3
	w = b + ac
	if w&ac == 0 {
		i = w
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ba == 0 {
		p = w
		goto c
	}
	I = b + 4
	if I&3 != 0 {
		p = I
		goto c
	}
	i = I
b:
	ad = i - 5
	ae = i - 4
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = 4
	ag = ad + af
	J = ae + af
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = J
		goto J
	}
	aj = ag
	K = J
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = 1
	al = aj + ak
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bb != 0 {
		aj = al
		K = K + ak
		goto K
	}
	p = al
c:
	am = p - b
L:
	L = am & 1073741823
	goto g
G:
	if b != 0 {
		goto H
	}
	r = 0
	z = b
	A = d
	B = l
	E = k
	goto d
I:
	am = 0
	goto L
q:
	m.StepsLeft = c - 1
	be = Fn1684(m, x, t)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		av = x
		aw = f
		ax = b
		ay = g
		az = y
		aB = t
		aA = 0
		goto f
	}
	q = be
	goto r
s:
	if q == 0 {
		goto M
	}
	ap = 0
	aq = base.B2i32(g == ap)
	if aq == ap {
		goto N
	}
O:
	ar = q + g
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bh)
	as = ar
	at = aq
	goto t
M:
	r = 0
	z = b
	A = g
	B = y
	E = t
	goto d
N:
	base.MemoryCopy(m, q, b, g)
	goto O
u:
	bj = 249
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	goto a
v:
	m.StepsLeft = c - 1
	Fn1862(m, D, s, C)
	a = m.M
	c = m.StepsLeft
	au = 1
	bm = m.G1
	if bm == au {
		av = N
		aw = O
		ax = C
		ay = s
		az = D
		aB = P
		aA = au
		goto f
	}
	goto a
	goto a
}
func Fn1870(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, W, X, Y, Z, aa, f, ab, ac, ad, ae, b, G, H, I, af int32
	var ag, ah, ai, aj, ak, al, g, am, an, z, ao, A, h, ap, aq, ar int32
	var J, i, n, as, o, at, K, au, av, B, aw, L, N, O, ax, ay int32
	var p, q, az, aA, P, aB, r, aC, Q, C, d, aD, aE, s, aF, aG int32
	var t, aH, aI, aJ, D, aK, aL, aM, aN, aO, R, S, T, aP, aQ, E int32
	var aR, aS, aT, u, U, aU, aV, aW, V, e, aX, v, w, x, aY, aZ int32
	var a0, a1, a2, a3, j, a4, a5, a6 int32
	var a7, F, a8, k, y int64
	_, _ = aL, aN
	l = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	b = l0
	G = l
	H = l
	I = l
	F = 0
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	g = l
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	A = H
	h = I
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	i = G
	n = A
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	o = n
m:
	at = m.G1
	K = 0
	if base.B2i32(at == K)|base.B2i32(g == K) != 0 {
		goto n
	}
	B = i
o:
	aw = m.G1
	if B != 0 {
		goto p
	}
	L = 1
q:
	if L == 0 {
		e = o
		goto a
	}
	N = B
	O = o
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	p = N
	q = O
	k = F
t:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	r = q
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	C = p
	d = r
x:
	aD = m.G1
	if aD == 0 {
		goto y
	}
	s = C
z:
	aF = m.G1
	if aF == 0 {
		goto A
	}
	t = s
B:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	D = t
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	S = D
F:
	T = S
G:
	aP = m.G1
	if aP == 0 {
		goto H
	}
	E = T
I:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
c:
	aT = m.G1
	if aT == 0 {
		goto K
	}
	V = d
L:
	e = V
a:
	aX = m.G1
	if aX == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ab
	G = ae
	H = ac
	I = ad
	F = a7
	goto e
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = x
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = y
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 24
	m.StepsLeft = c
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
	an = m.G0
	z = an - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	A = base.B2i32(ao != 4)
	h = z
	goto i
j:
	if A != 0 {
		ar = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ar)
		J = *(*int32)(unsafe.Add(a, _consts[55]))
		i = J
		n = base.B2i32(J == 0)
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = aq
	goto a
l:
	if n != 0 {
		N = i
		O = n
		goto r
	}
	o = 10
	goto m
n:
	m.StepsLeft = c - 1
	au = m.T0[i].(func(*base.Module, int32) int32)(m, 410)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == 1 {
		v = i
		w = o
		y = F
		x = 0
		goto b
	}
	B = au
	goto o
p:
	L = aw
	goto q
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	p = h + 12
	q = ay
	k = a8
	goto t
u:
	m.StepsLeft = c - 1
	aA = Fn2097(m, b, q, k, 0, p)
	a = m.M
	c = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		v = p
		w = q
		y = k
		x = P
		goto b
	}
	r = aA
	goto v
w:
	if r != 0 {
		e = r
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = base.B2i32(Q == 0)
	d = Q
	goto x
y:
	if C != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[50]))
	s = base.B2i32(aE == 0)
	goto z
A:
	if s != 0 {
		T = s
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, _consts[52]))
	t = aG
	goto B
C:
	m.StepsLeft = c - 1
	aI = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		v = t
		w = d
		y = k
		x = 2
		goto b
	}
	D = aI
	goto D
E:
	aL = 18699368
	aM = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aM - D
	aN = 18699404
	aO = *(*int32)(unsafe.Add(a, _consts[54]))
	R = aO - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = R
	S = R
	goto F
H:
	aQ = *(*int32)(unsafe.Add(a, _consts[51]))
	E = aQ
	goto I
J:
	m.StepsLeft = c - 1
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		v = E
		w = d
		y = k
		x = 3
		goto b
	}
	goto c
K:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if U != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aU == 0 {
		e = u
		goto a
	}
O:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aV != 0 {
		e = u
		goto a
	}
	aW = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aW)
	V = u
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	goto O
M:
	m.G0 = h + 16
	m.StepsLeft = c
	return e
}
func Fn1916(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, al, am, an, ao, ap, h, aq, ar, as, at, au, av, d, i, Y int32
	var Z, F, G, aw, ax, ay, az, aA, aB, aC, s, aD, aE, aa, t, H int32
	var aF, ab, ac, n, I, ad, aG, aH, aI, c, e, u, aJ, f, g, aK int32
	var aL, aM, aN, aO, ae, aP, aQ, aR, aS, v, w, x, aT, af, ag, aU int32
	var o, p, q, aV, ah, y, z, J, K, aW, aX, aY, A, B, C, aZ int32
	var L, a0, a1, j, a2, a3, N, a4, ai, aj, r, D, E, a5, a6, a7 int32
	var O, P, Q, a8, a9, R, S, T, U, V, W, X, ba, bb, bc, bd int32
	var be, bf, k, bg, bh, bi int32
	var ak, bj int64
	l = 0
	al = m.G1
	if al == 2 {
		goto g
	}
	d = l0
	i = l1
	Y = l
	Z = l
	F = l
	G = l
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	s = l
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	t = Y
	H = Z
l:
	aF = m.G1
	if t != 0 {
		goto m
	}
	ab = 1
n:
	if ab != 0 {
		goto o
	}
	y = t
	z = H
	J = F
	K = G
p:
	aW = m.G1
	if aW == 0 {
		goto q
	}
	A = i
	B = y
	C = z
r:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	j = B
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	ai = A
	aj = C
v:
	r = ai
	D = j
	E = aj
a:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	O = d
	P = r
	Q = E
x:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 2) != 0 {
		goto y
	}
b:
	m.StepsLeft = b
	return
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 24
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = *(*int32)(unsafe.Add(a, uint32(h)+16))
	au = *(*int32)(unsafe.Add(a, uint32(h)+20))
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aq
	i = av
	Y = ar
	Z = as
	F = at
	G = au
	goto h
c:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = X
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = W
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 24
	m.StepsLeft = b
	return
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	s = aC
	goto j
k:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aE == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	t = base.B2i32(aa == 0)
	H = aa
	goto l
m:
	ab = aF
	goto n
o:
	ac = t
	n = H
	I = F
	ad = G
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = m.G1
	if aG == 0 {
		goto A
	}
	c = ac
	e = n
	u = ad
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	v = c
	w = I
	x = u
D:
	aT = m.G1
	af = 0
	if base.B2i32(aT == af)|base.B2i32(s == af) != 0 {
		goto E
	}
F:
	o = v
	p = w
	q = x
d:
	aV = m.G1
	if e != 0 {
		goto G
	}
	ah = 1
H:
	if ah == 0 {
		ac = o
		n = e
		I = p
		ad = q
		goto z
	}
	y = o
	z = e
	J = p
	K = q
	goto p
A:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+24))
	c = n
	e = aH
	u = base.B2i32(uint32(aI) <= uint32(i))
	goto B
C:
	if u != 0 {
		o = c
		p = I
		q = u
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aK == c {
		goto I
	}
J:
	if e == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = f
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
f:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	aN = aM&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aN)
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aO = base.B2i32(ak != 0)
	if ak != 0 {
		o = c
		p = f
		q = aO
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	aP = base.B2i32(ae == 0)
	if ae == 0 {
		o = c
		p = f
		q = aP
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, _consts[56]))
	v = aS
	w = aQ
	x = aR
	goto D
I:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	goto J
e:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = e
	goto f
L:
	aL = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+41)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	if f == 0 {
		goto L
	}
	goto e
E:
	ag = 0
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, w, x, ag)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		R = d
		S = i
		T = v
		U = e
		V = w
		W = x
		X = ag
		goto c
	}
	goto F
G:
	ah = aV
	goto H
q:
	if i != 0 {
		r = i
		D = y
		E = z
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if bj != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(d)+52))
		aY = *(*int32)(unsafe.Add(a, _consts[57]))
		A = 0
		B = aX
		C = aY
		goto r
	}
	r = 0
	D = y
	E = z
	goto a
s:
	L = 1
	m.StepsLeft = b - 1
	a0 = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, B, L, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == L {
		R = d
		S = A
		T = B
		U = C
		V = J
		W = K
		X = L
		goto c
	}
	j = a0
	goto t
u:
	a3 = base.B2i32(j == 0)
	if j == 0 {
		r = A
		D = j
		E = a3
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if N != 0 {
		goto M
	}
N:
	ai = 1
	aj = N
	goto v
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryFill(m, a4, int32(0), N)
	goto N
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a7 = *(*int32)(unsafe.Add(a, _consts[58]))
	O = a7
	P = r + 1
	Q = a6
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, Q, P)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		R = O
		S = P
		T = D
		U = Q
		V = J
		W = K
		X = 2
		goto c
	}
	goto b
	goto b
}
func Fn1927(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ae, af, ag, ah, ai, e, aj, ak, al, am, an, ao, ap, aq, k int32
	var F, G, H, I, J, K, L, ar, as, at, au, av, aw, ax, h, ay int32
	var az, N, O, P, c, Q, w, x, aA, y, R, g, S, T, aB, aC int32
	var aD, aE, l, i, j, aF, U, aG, aH, z, aI, n, aJ, V, o, aK int32
	var W, aL, A, B, C, aM, X, aN, Y, p, aO, aP, q, aQ, aR, r int32
	var aS, aT, aU, D, aV, aW, Z, aX, aY, aa, ab, ac, ad, E, aZ, a0 int32
	var s, a1, a2, a3, a4, t, u, v, a5, a6, a7, a8, a9, ba, f, bb int32
	var bc, bd int32
	_, _ = aW, aX
	d = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	k = l0
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	h = d
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	c = G
	Q = H
	w = I
	x = L
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	y = K
j:
	R = F
	g = Q
	S = w
	T = J
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if aB == 0 {
		goto l
	}
	l = R
	i = S
	j = T
m:
	aF = m.G1
	U = 0
	if base.B2i32(aF == U)|base.B2i32(h == U) != 0 {
		goto n
	}
	z = l
o:
	aI = m.G1
	if aI != 0 {
		goto p
	}
	n = base.B2i32(z == 0)
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	B = n
	C = j
s:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	Y = B
	p = C
v:
	aO = m.G1
	if aO == 0 {
		goto w
	}
	q = Y
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	r = q
z:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	D = r
B:
	aV = m.G1
	if aV == 0 {
		goto C
	}
	ab = D
	ac = p
D:
	ad = ab
	E = ac
E:
	aZ = m.G1
	if aZ == 0 {
		goto F
	}
	s = ad
G:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
b:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 32
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = aj
	F = aq
	G = ak
	H = al
	I = am
	J = an
	K = ao
	L = ap
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = v
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 32
	m.StepsLeft = b
	return
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	h = ax
	goto f
g:
	az = m.G0
	N = az - 32
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)+32))
	c = N
	Q = P
	w = base.B2i32(P == 0)
	x = O
	goto h
i:
	if w != 0 {
		goto b
	}
	y = c + 16
	goto j
l:
	aC = *(*int32)(unsafe.Add(a, _consts[59]))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	l = aE
	i = aD
	j = aC
	goto m
n:
	m.StepsLeft = b - 1
	aG = m.T0[j].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		t = l
		u = j
		v = 0
		goto a
	}
	z = aG
	goto o
p:
	n = z
	goto q
r:
	if n != 0 {
		Y = n
		p = j
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+32))
	o = *(*int32)(unsafe.Add(a, _consts[60]))
	aK = *(*int32)(unsafe.Add(a, _consts[61]))
	if aK != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 18890564
M:
	if uint32(o) <= 76 {
		goto N
	}
	W = 0
O:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[62]))))
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 18664880
	if V != 0 {
		goto P
	}
	A = 17013876
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16872498
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 43395
	B = A
	C = o
	goto s
N:
	W = o
	goto O
P:
	A = V
	goto Q
t:
	m.StepsLeft = b - 1
	Fn1658(m, 4106, 16819514, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aN = m.G1
	if aN == X {
		t = B
		u = C
		v = X
		goto a
	}
	goto u
w:
	aP = *(*int32)(unsafe.Add(a, _consts[50]))
	q = base.B2i32(aP == 0)
	goto x
y:
	if q != 0 {
		ad = q
		E = p
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, _consts[52]))
	r = aR
	goto z
A:
	m.StepsLeft = b - 1
	aT = m.T0[r].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		t = r
		u = p
		v = 2
		goto a
	}
	D = aT
	goto B
C:
	aW = 18699368
	Z = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = Z - D
	aX = 18699404
	aY = *(*int32)(unsafe.Add(a, _consts[54]))
	aa = aY - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = aa
	ab = aa
	ac = Z
	goto D
F:
	a0 = *(*int32)(unsafe.Add(a, _consts[51]))
	s = a0
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		t = s
		u = E
		v = 3
		goto a
	}
	goto I
J:
	if i != 0 {
		R = s
		g = i
		S = i
		T = E
		goto k
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = 0
	m.G0 = c + 32
	goto L
}
func Fn1995(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, H, I, J, K, L, g, N, O, P, Q, R, b, h, u, v int32
	var w, S, T, U, V, W, X, Y, n, Z, aa, x, y, ab, e, k int32
	var c, ac, ad, o, z, ae, af, ag, ah, ai, p, l, aj, A, ak, al int32
	var q, B, am, r, an, ao, ap, aq, ar, as, s, t, at, C, au, f int32
	var av, D, E, F, G, aw, ax, ay, az, aA, aB, i, aC, aD, aE int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	b = l0
	h = l1
	u = j
	v = j
	w = j
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	n = j
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	e = u
	k = v
	c = w
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	p = h
	l = k
j:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(n == A) != 0 {
		goto k
	}
l:
	al = m.G1
	if al == 0 {
		f = l
		goto a
	}
	q = p
	B = l
m:
	am = m.G1
	if am == 0 {
		goto n
	}
	s = b
	t = B
o:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
q:
	f = t
a:
	av = m.G1
	if av == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b = N
	h = O
	u = R
	v = P
	w = Q
	goto d
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = G
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = d
	return 0
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto f
g:
	aa = m.G0
	x = aa - 32
	m.G0 = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y)+21)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ab)
	e = y
	k = base.B2i32(uint32(h) < 10)
	c = x
	goto h
i:
	if k != 0 {
		q = h
		B = k
		goto m
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ad)
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(o)
	z = h - 10
	switch z {
	case 0:
		goto s
	default:
	case 3:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1170
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1171
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 76214
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838181
	p = z
	l = 11
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1170
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1171
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(e)+26))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = ah
	f = o
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1153
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1154
	ae = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(e)+30))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = af
	f = o
	goto a
k:
	m.StepsLeft = d - 1
	Fn1658(m, 11, 16913046, c)
	a = m.M
	d = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		D = b
		E = p
		F = l
		G = 0
		goto b
	}
	goto l
n:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	an = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(an)
	switch q - 2 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1170
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1172
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 76238
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16838181
	s = c + 16
	t = 11
	goto o
v:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1173
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1174
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(e)+30))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = ar
	f = r
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1170
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1172
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(e)+26))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = ap
	f = r
	goto a
p:
	m.StepsLeft = d - 1
	Fn1658(m, 11, 16913046, s)
	a = m.M
	d = m.StepsLeft
	C = 1
	au = m.G1
	if au == C {
		D = s
		E = q
		F = t
		G = C
		goto b
	}
	goto q
r:
	m.G0 = c + 32
	m.StepsLeft = d
	return f
}
func Fn2003(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var j, P, Q, R, S, T, h, U, V, W, X, Y, b, k, t, u int32
	var v, Z, aa, ab, ac, ad, ae, af, w, ag, n, x, ah, y, l, z int32
	var A, B, C, D, ai, f, E, aj, ak, F, G, H, al, am, I, J int32
	var an, K, L, ao, c, d, o, e, ap, N, aq, ar, p, q, as, O int32
	var at, au, r, s, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	j = 0
	P = m.G1
	if P == 2 {
		goto b
	}
	b = l0
	k = l1
	t = j
	u = j
	v = j
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	w = j
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	c = k
	d = t
	o = u
	e = v
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	p = b
	q = o
i:
	as = m.G1
	O = 0
	if base.B2i32(as == O)|base.B2i32(w == O) != 0 {
		goto j
	}
a:
	au = m.G1
	if au == 0 {
		goto k
	}
l:
	m.StepsLeft = g
	return
b:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b = U
	k = V
	t = W
	u = X
	v = Y
	goto c
m:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
	m.StepsLeft = g
	return
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	w = af
	goto e
f:
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(n)
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = 16711935
	z = 8
	A = 24
	B = base.I32_rotr(y&l, z) | base.I32_rotr(y, A)&l + n
	C = base.I32_rotr(B&l, z) | base.I32_rotr(B, A)&l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	D = 3007000
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai + n
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = ak + E + 6014000
	G = E + aj + F + D
	H = F + G
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = am + G + H
	J = H + al + I
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	K = J + (an + I)
	L = J + C + K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L + (k + K)
	aE = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = aJ
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	c = b + 52
	d = f
	o = base.B2i32(ao == 2)
	e = ah
	goto g
h:
	if o != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+60))
	p = N
	q = ar
	goto i
j:
	m.StepsLeft = g - 1
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	g = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto m
	}
	goto a
k:
	aK = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aP
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = r
	s = -1
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = s
	goto l
}
func Fn2036(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, K, L, N, O, P, l, Q, R, S, e, b, y, T, U, V int32
	var W, X, Y, Z, g, aa, n, ab, z, ac, ad, ae, A, af, ag, ah int32
	var B, ai, aj, u, ak, d, h, al, am, C, an, o, ao, ap, aq, ar int32
	var as, at, au, p, av, D, aw, ax, ay, az, E, aA, q, r, aB, aC int32
	var s, aD, aE, aF, v, aG, aH, aI, aJ, aK, F, G, H, aL, aM, w int32
	var aN, aO, I, aP, i, j, k, aQ, aR, aS, aT, aU, aV, t, aW, aX int32
	var aY int32
	var aZ, f, J int64
	_, _ = aH, aJ
	x = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	e = l0
	b = l1
	f = l2
	y = x
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	g = x
f:
	aa = m.G1
	if aa != 0 {
		goto g
	}
	n = base.B2i32(b == 0)
h:
	ab = m.G1
	if n|ab == 0 {
		goto i
	}
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(g == B) != 0 {
		goto j
	}
	u = e
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	d = u
	h = n
b:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto m
	}
	o = h
n:
	ao = m.G1
	if ao == 0 {
		goto o
	}
	p = o
p:
	av = m.G1
	if p != 0 {
		goto q
	}
	D = 1
r:
	if D != 0 {
		goto s
	}
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	q = d
	r = p
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	s = q
x:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	v = s
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	G = v
B:
	H = G
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	w = H
E:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	I = r
H:
	aP = m.G1
	if aP == 0 {
		goto I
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
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = Q
	b = S
	f = aZ
	y = R
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = k
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 20
	m.StepsLeft = c
	return 0
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	g = Z
	goto f
g:
	n = y
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(e)+380))
	ac = base.B2i32(uint32(z) <= uint32(b))
	if uint32(z) <= uint32(b) {
		d = e
		h = ac
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(ad) <= uint32(b) {
		goto J
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+376))
	af = base.B2i32(uint32(b) < uint32(A))
	if uint32(b) < uint32(A) {
		d = e
		h = af
		goto b
	}
	J = int64(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	ag = base.B2i32(uint64(J) < uint64(f))
	if uint64(J) < uint64(f) {
		d = e
		h = ag
		goto b
	}
	m.StepsLeft = c
	return b
J:
	ae = base.B2i32(129 <= uint64(f))
	if 129 <= uint64(f) {
		d = e
		h = ae
		goto b
	}
	m.StepsLeft = c
	return b
j:
	m.StepsLeft = c - 1
	ai = Fn1684(m, e, f)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		i = e
		j = n
		k = 0
		goto a
	}
	u = ai
	goto k
l:
	m.StepsLeft = c
	return u
m:
	m.StepsLeft = c - 1
	am = Fn1685(m, d, b, f)
	a = m.M
	c = m.StepsLeft
	C = 1
	an = m.G1
	if an == C {
		i = d
		j = h
		k = C
		goto a
	}
	o = am
	goto n
o:
	if o != 0 {
		I = o
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ap) <= uint32(b) {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(aq) <= uint32(b) {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(as)) {
		at = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = at
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		m.StepsLeft = c
		return 0
	}
K:
	au = *(*int32)(unsafe.Add(a, uint32(d)+552))
	p = base.B2i32(au == 0)
	goto p
L:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	m.StepsLeft = c
	return 0
q:
	D = av
	goto r
s:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
N:
	ay = m.G1
	if ay == 0 {
		goto O
	}
	goto t
M:
	m.StepsLeft = c - 1
	Fn1663(m, d, b)
	a = m.M
	c = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		i = d
		j = p
		k = 2
		goto a
	}
	goto N
O:
	m.StepsLeft = c
	return 0
u:
	E = 0
	aA = *(*int32)(unsafe.Add(a, _consts[50]))
	q = base.B2i32(aA == E)
	r = E
	goto v
w:
	if q != 0 {
		H = q
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, _consts[52]))
	s = aC
	goto x
y:
	m.StepsLeft = c - 1
	aE = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		i = s
		j = r
		k = 3
		goto a
	}
	v = aE
	goto z
A:
	aH = 18699368
	aI = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aI - v
	aJ = 18699404
	aK = *(*int32)(unsafe.Add(a, _consts[54]))
	F = aK - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = F
	G = F
	goto B
D:
	aM = *(*int32)(unsafe.Add(a, _consts[51]))
	w = aM
	goto E
F:
	m.StepsLeft = c - 1
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = w
		j = r
		k = 4
		goto a
	}
	goto G
I:
	m.StepsLeft = c
	return I
}
func Fn2094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, aG, aH, q, i int32
	var d, P, Q, R, S, aI, aJ, aK, aL, aM, aN, aO, w, aP, aQ, T int32
	var aR, x, c, e, aS, j, aT, aU, y, U, aV, z, aW, V, W, X int32
	var Y, Z, aa, ab, A, B, r, C, ac, aX, ad, ae, f, s, t, aY int32
	var aZ, af, a0, a1, a2, a3, u, a4, D, E, F, ag, a5, a6, ah, G int32
	var ai, H, I, J, a7, a8, n, a9, aj, ba, K, bb, bc, L, bd, ak int32
	var be, bf, bg, v, bh, N, bi, bj, o, bk, bl, al, p, bm, am, an int32
	var ao, ap, bn, bo, bp, bq, br, bs, k, bt, bu, bv int32
	var aq, O, ar, as, at, au, av, bw, g int64
	l = 0
	aw = m.G1
	if aw == 2 {
		goto g
	}
	q = l0
	i = l1
	d = l2
	P = l
	Q = l
	R = l
	S = l
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	w = l
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	x = P
	c = Q
	e = S
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	r = x
	C = c
	ac = R
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	f = r
	s = C
	t = ac
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
r:
	aZ = m.G1
	af = 0
	if base.B2i32(aZ == af)|base.B2i32(w == af) != 0 {
		goto s
	}
t:
	a1 = m.G1
	if a1 == 0 {
		goto u
	}
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	I = s
	J = t
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	n = f
z:
	a9 = m.G1
	if n != 0 {
		goto A
	}
	aj = 1
B:
	if aj != 0 {
		goto C
	}
	ak = n
D:
	be = m.G1
	if be == 0 {
		goto E
	}
	v = ak
F:
	bh = m.G1
	if base.B2i32(bh == 0)&base.B2i32(v <= I) != 0 {
		o = v
		goto b
	}
	N = v
d:
	bi = m.G1
	if bi == 0 {
		goto G
	}
	o = N
b:
	bk = m.G1
	if bk == 0 {
		goto H
	}
	al = o
I:
	p = al
c:
	bm = m.G1
	if bm == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 28
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = aB
	i = aH
	d = aC
	P = aD
	Q = aE
	R = aF
	S = aG
	goto h
e:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ap
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = e
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 28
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
	w = aO
	goto j
k:
	aQ = m.G0
	T = aQ - 16
	m.G0 = T
	aR = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	x = aR
	c = i + 1
	e = T
	goto l
m:
	j = x
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = base.B2i32(11 < j)
	if 11 < j {
		goto L
	}
	aU = base.B2i32(0 <= j)
	if 0 <= j {
		o = aU
		goto b
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	U = y & 255
	if 0 <= y {
		goto M
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= z {
		goto N
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	aq = base.I64_extend_i32_u(V) & 255
	if 0 <= V {
		g = aq
		goto a
	}
	O = 255
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	ar = base.I64_extend_i32_u(y)&O<<14 ^ base.I64_extend_i32_u(z)&O<<7 ^ aq<<21 ^ base.I64_extend_i32_u(W)&O ^ 270548992
	if 0 <= W {
		g = ar
		goto a
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	as = base.I64_extend_i32_u(X)&255 ^ ar<<7 ^ 16384
	if 0 <= X {
		g = as
		goto a
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	at = base.I64_extend_i32_u(Y)&255 ^ as<<7 ^ 16384
	if 0 <= Y {
		g = at
		goto a
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	au = base.I64_extend_i32_u(Z)&255 ^ at<<7 ^ 16384
	if 0 <= Z {
		g = au
		goto a
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	av = base.I64_extend_i32_u(aa)&255 ^ au<<7 ^ 16384
	if 0 <= aa {
		g = av
		goto a
	}
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	g = bw | av<<8 ^ 32768
a:
	if 4294967296 <= uint64(g) {
		goto O
	}
	ab = base.I32_wrap_i64(g)
P:
	A = ab
f:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 11 < B {
		j = B
		goto K
	}
	o = B
	goto b
L:
	r = j
	C = base.B2i32(j&1 == 0)
	ac = aT
	goto n
M:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = aV&127<<7 | U
	goto f
N:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = z&255 | (U<<7&16256 | aW&127<<14)
	goto f
O:
	ab = -1
	goto P
o:
	if C != 0 {
		N = r
		goto d
	}
	ad = int32(uint32(r-12) >> 1)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = ad
	s = ae
	t = base.B2i32(ad+ae <= q)
	goto p
q:
	if t != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 94083
	*(*int32)(unsafe.Add(a, uint32(e))) = 16838181
	goto r
s:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		am = f
		an = s
		ao = t
		ap = 0
		goto e
	}
	goto t
u:
	a2 = 11
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(a2)
	p = 0
	goto c
w:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u < f {
		goto Q
	}
	D = f
R:
	if D != 0 {
		goto S
	}
T:
	H = 0
U:
	if 0 < H {
		N = f
		goto d
	}
	if H < 0 {
		o = f
		goto b
	}
	I = u
	J = base.B2i32(f != u)
	goto x
Q:
	D = u
	goto R
S:
	E = i + s
	F = a4
	ag = D
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ah = a5 - a6
	if ah != 0 {
		H = ah
		goto U
	}
	G = 1
	ai = ag - G
	if ai != 0 {
		E = E + G
		F = F + G
		ag = ai
		goto V
	}
	goto T
y:
	if J != 0 {
		v = f
		goto F
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	n = base.B2i32(uint32(a8) < 2)
	goto z
A:
	aj = a9
	goto B
C:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(w == 1) != 0 {
		goto W
	}
	L = n
X:
	bd = m.G1
	if bd == 0 {
		p = L
		goto c
	}
	ak = L
	goto D
W:
	K = 1
	m.StepsLeft = b - 1
	bb = Fn2065(m, q, i, d, K)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == K {
		am = n
		an = I
		ao = J
		ap = K
		goto e
	}
	L = bb
	goto X
E:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(bf)
	bg = int32(*(*int8)(unsafe.Add(a, uint32(d)+22)))
	p = bg
	goto c
G:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(d)+25)))
	p = bj
	goto c
H:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(d)+24)))
	al = bl
	goto I
J:
	m.G0 = e + 16
	m.StepsLeft = b
	return p
}
func Fn2100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, Q, R, S, T, U, c, V, W, X, Y, Z, aa, ab, ac, ad int32
	var b, j, h, i, w, x, y, z, A, ae, af, ag, ah, ai, aj, ak int32
	var q, al, am, B, an, r, f, ao, ap, C, aq, s, ar, as, D, t int32
	var k, l, u, at, au, E, av, aw, ax, ay, az, n, o, aA, aB, F int32
	var aC, v, aD, aE, G, H, p, I, aF, aG, J, aH, aI, aJ, aK, aL int32
	var aM, aN, K, L, aO, aP, aQ, aR, N, O, P, aS, aT, aU, aV, aW int32
	var aX, d, aY, aZ, a0 int32
	g = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	b = l0
	j = l1
	h = l2
	i = l3
	w = g
	x = g
	y = g
	z = g
	A = g
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	q = g
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	r = x
	f = z
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	t = w
	k = r
	l = y
	u = A
j:
	at = m.G1
	if at == 0 {
		goto k
	}
l:
	au = m.G1
	E = 0
	if base.B2i32(au == E)|base.B2i32(q == E) != 0 {
		goto m
	}
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	n = l
	o = u
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	v = h
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
a:
	aR = m.G1
	if aR == 0 {
		goto v
	}
w:
	m.StepsLeft = e
	return
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 36
	U = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b = V
	j = W
	h = X
	i = Y
	w = ad
	x = Z
	y = aa
	z = ab
	A = ac
	goto d
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = P
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 36
	m.StepsLeft = e
	return
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	q = ak
	goto f
g:
	am = m.G0
	B = am - 16
	m.G0 = B
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	r = an
	f = B
	goto h
i:
	if r != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = aq + j<<1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	D = ar<<8 | as
	t = D
	k = s
	l = base.B2i32(uint32(D+h) <= uint32(C))
	u = C
	goto j
k:
	if l != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 81462
	*(*int32)(unsafe.Add(a, uint32(f))) = 16838181
	goto l
m:
	m.StepsLeft = e - 1
	Fn1658(m, 11, 16913046, f)
	a = m.M
	e = m.StepsLeft
	av = m.G1
	if av == 1 {
		N = l
		O = u
		P = 0
		goto b
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = 11
	goto a
q:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	n = az
	o = ay
	goto r
s:
	m.StepsLeft = e - 1
	aB = Fn2126(m, b, t, h)
	a = m.M
	e = m.StepsLeft
	F = 1
	aC = m.G1
	if aC == F {
		N = n
		O = o
		P = F
		goto b
	}
	v = aB
	goto t
u:
	if v != 0 {
		goto x
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	G = aE - 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(G)
	H = G & 65535
	if H == 0 {
		goto y
	}
	K = (H - j) << 1
	if K != 0 {
		goto z
	}
A:
	L = n + o
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(L)+3)) = uint8(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(L)+4)) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ + 2
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	goto a
y:
	p = n + o
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+7)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(p)+1)) = I
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+40))
	J = 8
	aH = int32(uint32(aG) >> (uint(J) % 32))
	*(*uint8)(unsafe.Add(a, uint32(p)+5)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	*(*uint8)(unsafe.Add(a, uint32(p)+6)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL - (aM + aN) - J
	goto a
z:
	base.MemoryCopy(m, k, k+2, K)
	goto A
v:
	m.G0 = f + 16
	goto w
}
func Fn2141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ah, bv, k, ai, A, B, C, aj, ak, p, al, am, an, ao, D, ap int32
	var aq, ar, as, E, bw, q, F, bx, r, at, au, s, by, av, bz, f int32
	var l, bA, bB, aw, i, t, bC, bD, bE, e, ax, u, ay, bF, az, aA int32
	var G, bG, aB, aC, H, bH, aD, I, bI, aE, aF, J, bJ, aG, aH, K int32
	var bK, aI, L, bL, aJ, aK, aL, N, bM, aM, g, h, bN, bO, n, bP int32
	var O, v, aN, P, aO, d, Q, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var bQ, aY, aZ, w, a0, a1, a2, a3, a4, a5, R, a6, a7, S, bR, bS int32
	var bT, T, U, V, W, bU, a8, a9, X, ba, bb, bc int32
	var bd, j, Y, be, x, Z, bf, aa, bg, ab, o, y, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, c, br, ac, ad, bs, ae, bt, z, af, bu int64
	var ag int64
	ah = 0
	bv = m.G0
	k = bv - 16
	m.G0 = k
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ai == ah {
		s = l0
		goto e
	}
	A = l0
	B = ai
	C = ah
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9 < uint32((B-48)&255) {
		q = A
		F = 0
		goto f
	}
	aj = A
	ak = B
	bd = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = bd*10 + base.I64_extend_i32_u(ak)&255 - 48
	p = aj + 1
	al = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if uint32((al-48)&255) < 10 {
		aj = p
		ak = al
		bd = j
		goto l
	}
	if 8 <= uint64(j) {
		goto m
	}
	if uint64(j) < 2 {
		q = p
		F = 0
		goto f
	}
	ar = 40
	aa = j
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = aa << 1
	as = ar - 10
	if uint64(aa) < 4 {
		ar = as
		aa = bg
		goto n
	}
	E = as
	ab = bg
g:
	bw = int32(*(*uint16)(unsafe.Add(b, uint32(base.I32_wrap_i64(ab)&7<<1)+uint32(_consts[63]))))
	q = p
	F = E + bw - 10
f:
	*(*uint16)(unsafe.Add(b, uint32(l2+C<<1))) = uint16(F)
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	r = q + base.B2i32(bx == 32)
	at = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if at == 0 {
		s = r
		goto e
	}
	au = C + 1
	if uint32(au) < uint32(l1) {
		A = r
		B = at
		C = au
		goto k
	}
	s = r
e:
	by = int32(*(*uint16)(unsafe.Add(b, uint32(l3)+55)))
	av = by & -69
	*(*uint16)(unsafe.Add(b, uint32(l3)+55)) = uint16(av)
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if bz != 0 {
		goto o
	}
h:
	m.G0 = k + 16
	m.StepsLeft = a
	return
m:
	am = 40
	if 256 <= uint64(j) {
		goto p
	}
	D = am
	x = j
q:
	if uint64(x) < 16 {
		E = D
		ab = x
		goto g
	}
	ap = D
	Z = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int64(uint64(Z) >> 1)
	aq = ap + 10
	if 31 < uint64(Z) {
		ap = aq
		Z = bf
		goto r
	}
	E = aq
	ab = bf
	goto g
p:
	an = am
	Y = j
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int64(uint64(Y) >> 4)
	ao = an + 40
	if 4095 < uint64(Y) {
		an = ao
		Y = be
		goto s
	}
	D = ao
	x = be
	goto q
o:
	f = s
	l = av
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bA = Fn1871(m, 16958766, f, 17925904, 91)
	b = m.M
	a = m.StepsLeft
	if bA != 0 {
		goto u
	}
	T = l | 4
v:
	*(*uint16)(unsafe.Add(b, uint32(l3)+55)) = uint16(T)
	U = T
i:
	V = f
	W = f - 1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	a8 = 32
	if bU|a8 == a8 {
		goto x
	}
	bb = 1
	V = V + bb
	W = W + bb
	goto w
u:
	m.StepsLeft = a - 1
	bB = Fn1871(m, 16958777, f, 17925904, 91)
	b = m.M
	a = m.StepsLeft
	if bB == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	bT = Fn1871(m, 16958748, f, 17925904, 91)
	b = m.M
	a = m.StepsLeft
	if bT != 0 {
		U = l
		goto i
	}
	T = l | 64
	goto v
y:
	aw = 0
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = aw
	i = f + 3
	o = 0
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t == 45 {
		goto z
	}
	switch t - 43 {
	case 0:
		goto A
	default:
		O = i
		v = t
		bh = o
	case 5:
		goto B
	}
C:
	if uint32((v-58)&255) < 246 {
		goto c
	}
	if v&255 == 48 {
		goto D
	}
	d = O
	Q = v
E:
	if 10 <= uint32((Q-48)&255) {
		c = o
		goto a
	}
	bi = base.I64_extend_i32_u(Q) & 15
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if 9 < uint32((aP-48)&255) {
		c = bi
		goto a
	}
	bj = bi*10 + base.I64_extend_i32_u(aP)&15
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if 9 < uint32((aQ-48)&255) {
		c = bj
		goto a
	}
	bk = bj*10 + base.I64_extend_i32_u(aQ)&15
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if 9 < uint32((aR-48)&255) {
		c = bk
		goto a
	}
	bl = bk*10 + base.I64_extend_i32_u(aR)&15
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if 9 < uint32((aS-48)&255) {
		c = bl
		goto a
	}
	bm = bl*10 + base.I64_extend_i32_u(aS)&15
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(d)+5)))
	if 9 < uint32((aT-48)&255) {
		c = bm
		goto a
	}
	bn = bm*10 + base.I64_extend_i32_u(aT)&15
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(d)+6)))
	if 9 < uint32((aU-48)&255) {
		c = bn
		goto a
	}
	bo = bn*10 + base.I64_extend_i32_u(aU)&15
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(d)+7)))
	if 9 < uint32((aV-48)&255) {
		c = bo
		goto a
	}
	bp = bo*10 + base.I64_extend_i32_u(aV)&15
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if 9 < uint32((aW-48)&255) {
		c = bp
		goto a
	}
	bq = bp*10 + base.I64_extend_i32_u(aW)&15
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(d)+9)))
	if 9 < uint32((aX-48)&255) {
		c = bq
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+10)))
	if uint32((bQ-48)&255) < 10 {
		goto c
	}
	c = bq*10 + base.I64_extend_i32_u(aX)&15
a:
	if 2147483647 < c+bh {
		goto c
	}
	if t == 45 {
		goto F
	}
	br = c
G:
	aY = base.I32_wrap_i64(br)
H:
	*(*int32)(unsafe.Add(b, uint32(k+12))) = aY
c:
	aZ = 2
	w = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if w <= aZ {
		goto I
	}
	a0 = w
J:
	ac = base.I64_extend_i32_u(a0)
	if w <= 7 {
		goto K
	}
	a3 = 40
	if 256 <= uint32(w) {
		goto L
	}
	R = a3
	z = ac
M:
	if uint64(z) < 16 {
		S = R
		ag = z
		goto j
	}
	a6 = R
	af = z
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = int64(uint64(af) >> 1)
	a7 = a6 + 10
	if 31 < uint64(af) {
		a6 = a7
		af = bu
		goto N
	}
	S = a7
	ag = bu
j:
	bR = int32(*(*uint16)(unsafe.Add(b, uint32(base.I32_wrap_i64(ag)&7<<1)+uint32(_consts[63]))))
	bS = S + bR - 10
	*(*uint16)(unsafe.Add(b, uint32(l3)+48)) = uint16(bS)
	U = l
	goto i
d:
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	O = n
	v = bP
	bh = y
	goto C
z:
	n = f + 4
	y = -1
	goto d
A:
	n = f + 4
	y = o
	goto d
B:
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if bC|32 != 120 {
		n = i
		y = o
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(i)+2)))
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(bD)+uint32(_consts[64]))))
	if bE&8 == 0 {
		n = i
		y = o
		goto d
	}
	e = i
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = e + 1
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e+2))))
	if u == 48 {
		e = ax
		goto O
	}
	ay = 0
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[64]))))
	if bF&8 == ay {
		g = ay
		h = aw
		goto b
	}
	az = 1
	aA = (int32(uint32(base.I32_extend8_s(u<<(uint(az)%32)))>>7)&9 + u) & 15
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e+3))))
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(G)+uint32(_consts[64]))))
	if bG&8 == 0 {
		g = aA
		h = az
		goto b
	}
	aB = 4
	aC = (int32(uint32(base.I32_extend8_s(G<<1))>>7)&9+G)&15 | aA<<(uint(aB)%32)
	H = int32(*(*uint8)(unsafe.Add(b, uint32(e+aB))))
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(H)+uint32(_consts[64]))))
	if bH&8 == 0 {
		goto P
	}
	aD = (int32(uint32(base.I32_extend8_s(H<<1))>>7)&9+H)&15 | aC<<4
	I = int32(*(*uint8)(unsafe.Add(b, uint32(e+5))))
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(I)+uint32(_consts[64]))))
	if bI&8 == 0 {
		g = aD
		h = 3
		goto b
	}
	aE = 4
	aF = (int32(uint32(base.I32_extend8_s(I<<1))>>7)&9+I)&15 | aD<<(uint(aE)%32)
	J = int32(*(*uint8)(unsafe.Add(b, uint32(e+6))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(J)+uint32(_consts[64]))))
	if bJ&8 == 0 {
		g = aF
		h = aE
		goto b
	}
	aG = 7
	aH = (int32(uint32(base.I32_extend8_s(J<<1))>>(uint(aG)%32))&9+J)&15 | aF<<4
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e+aG))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(K)+uint32(_consts[64]))))
	if bK&8 == 0 {
		goto Q
	}
	aI = (int32(uint32(base.I32_extend8_s(K<<1))>>7)&9+K)&15 | aH<<4
	bc = 8
	L = int32(*(*uint8)(unsafe.Add(b, uint32(e+bc))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[64]))))
	if bL&bc == 0 {
		g = aI
		h = 6
		goto b
	}
	aJ = 7
	aK = 9
	aL = (int32(uint32(base.I32_extend8_s(L<<1))>>(uint(aJ)%32))&aK+L)&15 | aI<<4
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e+aK))))
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(N)+uint32(_consts[64]))))
	if bM&8 == 0 {
		g = aL
		h = aJ
		goto b
	}
	aM = aL << 4
	if aM < 0 {
		goto c
	}
	g = aM | (int32(uint32(base.I32_extend8_s(N<<1))>>7)&9+N)&15
	h = 8
b:
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(ax+h+1))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(bN)+uint32(_consts[64]))))
	if bO&8 == 0 {
		aY = g
		goto H
	}
	goto c
P:
	g = aC
	h = 2
	goto b
Q:
	g = aH
	h = 5
	goto b
D:
	aN = O
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = aN + 1
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if aO == 48 {
		aN = P
		goto R
	}
	d = P
	Q = aO
	goto E
F:
	br = 0 - c
	goto G
I:
	a0 = aZ
	goto J
K:
	a1 = 40
	ad = ac
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = ad << 1
	a2 = a1 - 10
	if uint64(ad) < 4 {
		a1 = a2
		ad = bs
		goto S
	}
	S = a2
	ag = bs
	goto j
L:
	a4 = a3
	ae = ac
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int64(uint64(ae) >> 4)
	a5 = a4 + 40
	if 4095 < uint64(ae) {
		a4 = a5
		ae = bt
		goto T
	}
	R = a5
	z = bt
	goto M
x:
	a9 = W
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = a9 + 1
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if ba == 32 {
		a9 = X
		goto U
	}
	if ba != 0 {
		f = X
		l = U
		goto t
	}
	goto h
	goto h
}
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, R, S, T, U, V, e, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var c, k, p, q, r, f, d, F, G, af, ag, ah, ai, aj, ak, al int32
	var s, am, H, an, t, l, ao, I, ap, J, aq, ar, x, as, u, at int32
	var au, i, y, K, g, L, av, N, aw, n, v, ax, ay, z, az, O int32
	var aA, aB, o, aC, aD, aE, P, j, Q, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, A, B, C, D, E, aO, aP, aQ, aR, aS, aT, h, aU, aV int32
	var aW int32
	w = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	k = l1
	p = l2
	q = l3
	r = l4
	f = l5
	d = l6
	F = w
	G = w
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	s = w
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	t = F
	l = G
h:
	ao = m.G1
	if l != 0 {
		goto i
	}
	I = 1
j:
	if I != 0 {
		goto k
	}
	u = t
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	K = l
n:
	g = u
	L = K
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	n = k
	v = L
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	z = c
s:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	aB = m.G1
	if aB == 0 {
		goto v
	}
	o = z
w:
	aC = m.G1
	if aC != 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if g < 0 {
		goto y
	}
	P = g
z:
	j = aD + P*20
	Q = base.B2i32(0 <= d)
A:
	aF = m.G1
	if Q|aF == 0 {
		goto B
	}
C:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(s == 2) != 0 {
		goto D
	}
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
G:
	aK = m.G1
	if aK == 0 {
		goto H
	}
a:
	aN = m.G1
	if aN == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 36
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c = W
	k = X
	p = Y
	q = Z
	r = aa
	f = ab
	d = ac
	F = ae
	G = ad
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
	h = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = C
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 36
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
	s = al
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+108))
	an = *(*int32)(unsafe.Add(a, uint32(c)+112))
	t = H
	l = base.B2i32(H < an)
	goto h
i:
	I = ao
	goto j
k:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(s == J) != 0 {
		goto J
	}
	x = t
K:
	as = m.G1
	if as == 0 {
		g = x
		L = l
		goto o
	}
	u = x
	goto l
J:
	m.StepsLeft = b - 1
	aq = Fn1858(m, c, k, p, q, r)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		A = c
		B = k
		C = t
		D = l
		E = 0
		goto b
	}
	x = aq
	goto K
m:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = u + 1
	au = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = au + u*20
	y = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(y)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(y)
	K = i
	goto n
p:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(N)+83)))
	n = base.B2i32(aw == 0)
	v = N
	goto q
r:
	if n != 0 {
		o = c
		goto w
	}
	ay = base.B2i32(d == -12)
	if d == -12 {
		goto a
	}
	z = ay
	goto s
t:
	m.StepsLeft = b - 1
	Fn1862(m, v, d, f)
	a = m.M
	b = m.StepsLeft
	O = 1
	aA = m.G1
	if aA == O {
		A = z
		B = n
		C = g
		D = v
		E = O
		goto b
	}
	goto u
v:
	m.StepsLeft = b
	return g
x:
	j = v
	Q = n
	goto A
y:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+108))
	P = aE - 1
	goto z
B:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aG == 0 {
		goto G
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn1848(m, o, j, f, d)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		A = o
		B = n
		C = g
		D = j
		E = 2
		goto b
	}
	goto E
F:
	m.StepsLeft = b
	return g
H:
	if d == -3 {
		goto L
	}
	if f == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	if d != -12 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aM + 1
	goto a
L:
	aL = 253
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	m.StepsLeft = b
	return g
I:
	m.StepsLeft = b
	return g
}
func Fn2401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah, ai, d, c, n int32
	var o, p, C, aj, ak, al, am, an, ao, ap, q, aq, ar, r, as, D int32
	var at, au, i, av, s, aw, E, ax, t, u, v, ay, w, az, aA, aB int32
	var aC, aD, x, F, G, y, H, aE, I, z, aF, aG, J, K, aH, aI int32
	var k, aJ, aK, aL, aM, L, aN, N, A, l, aO, O, aP, aQ, P, Q int32
	var j, aR, R, g, aS, S, T, U, V, W, aT, aU, aV, aW, aX, aY int32
	var f, aZ, a0, a1 int32
	var a2, X, a3, B int64
	h = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	d = l0
	c = l1
	n = h
	o = h
	p = h
	C = h
	X = 0
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	q = h
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	r = C
	B = X
i:
	as = m.G1
	D = 0
	if base.B2i32(as == D)|base.B2i32(q == D) != 0 {
		goto j
	}
	i = o
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	s = p
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	A = c
	l = n
o:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
s:
	g = l
a:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 32
	ac = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ad
	c = ai
	n = ae
	o = af
	p = ag
	C = ah
	X = a2
	goto e
b:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = W
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 32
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
	q = ap
	goto g
h:
	a3 = int64(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = ar
	B = a3 + 1
	goto i
j:
	m.StepsLeft = b - 1
	at = Fn1669(m, B)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		S = c
		T = n
		U = o
		V = p
		W = 0
		goto b
	}
	i = at
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	s = base.B2i32(i == 0)
	goto m
n:
	if s == 0 {
		goto u
	}
	k = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if aJ != 0 {
		g = k
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if aK != 0 {
		g = k
		goto a
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < aM {
		goto v
	}
w:
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(L)
	aN = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = aN + 1
	N = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if N == L {
		g = k
		goto a
	}
	A = N
	l = k
	goto o
u:
	E = 0
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if ax != 0 {
		goto x
	}
	J = E
	K = i
y:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(J+K))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = aI
	goto a
x:
	t = 8
	u = E
	v = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = int32(*(*int16)(unsafe.Add(a, uint32(v+ay))))
	if 0 <= w {
		goto A
	}
	if w == -1 {
		x = 68
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+t)))
	m.StepsLeft = b - 1
	aD = Fn2392(m, aC)
	a = m.M
	b = m.StepsLeft
	x = aD
c:
	F = base.I32_extend8_s(x)
	G = 65
	if G < F {
		goto B
	}
	y = G
C:
	H = 67
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y < H {
		goto D
	}
	I = H
E:
	*(*uint8)(unsafe.Add(a, uint32(aE+u))) = uint8(I)
	z = u + 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if uint32(z) < uint32(aF) {
		t = t + 16
		u = z
		v = v + 2
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = z
	K = aG
	goto y
A:
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+w*12)+5)))
	x = aA
	goto c
B:
	y = F
	goto C
D:
	I = y
	goto E
v:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto w
p:
	m.StepsLeft = b - 1
	Fn1725(m, A, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	aP = m.G1
	if aP == O {
		S = A
		T = l
		U = i
		V = s
		W = O
		goto b
	}
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 7
	Q = *(*int32)(unsafe.Add(a, uint32(P)+164))
	if Q == 0 {
		g = l
		goto a
	}
	j = Q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 7
	aR = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aR + 1
	R = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if R != 0 {
		j = R
		goto F
	}
	goto s
t:
	m.StepsLeft = b
	return g
}
func Fn2590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, ap, aq, ar, as, at, d, au, av, aw, ax, ay, az, aA, aB, aC int32
	var b, f, g, q, h, r, s, P, i, aD, aE, aF, aG, aH, aI, aJ int32
	var o, aK, aL, l, aM, Q, aN, R, S, t, aO, T, aP, aQ, U, V int32
	var j, aR, W, X, Y, u, Z, aS, k, aT, aU, aa, v, ab, aV, ac int32
	var p, aW, ad, w, x, y, z, A, aX, aY, ae, aZ, af, a0, a1, ag int32
	var ah, B, ai, a2, aj, ak, C, al, a3, a4, a5, a6, am, a7, an, a8 int32
	var D, E, F, a9, ba, bb, bc, ao, bd, G, H, I, J, K, L, N int32
	var O, be, bf, bg, bh, bi, bj, e, bk, bl, bm int32
	_ = ba
	n = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	b = l0
	f = l1
	g = l2
	q = l3
	h = l4
	r = l5
	s = n
	P = n
	i = n
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	o = n
g:
	aK = m.G1
	if aK == 0 {
		goto h
	}
	l = P
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	t = s
k:
	aO = m.G1
	T = 0
	if base.B2i32(aO == T)|base.B2i32(o == T) != 0 {
		goto l
	}
	U = l
m:
	V = t
	j = U
n:
	aR = m.G1
	if aR != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W != 0 {
		goto p
	}
	X = b
q:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+120))
	u = Y
	Z = base.B2i32(Y == 0)
r:
	aS = m.G1
	if Z|aS == 0 {
		goto s
	}
	A = u
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
	af = A
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
x:
	ag = g
	ah = h
	B = af
	ai = i
y:
	a2 = m.G1
	if a2|B == 0 {
		goto a
	}
	aj = ag
	ak = ah
	C = B
	al = ai
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	D = b
	E = f
	F = ak
B:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
a:
	m.StepsLeft = c
	return
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 36
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = au
	f = aC
	g = av
	q = aw
	h = ax
	r = ay
	s = az
	P = aA
	i = aB
	goto e
b:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = O
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = N
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 36
	m.StepsLeft = c
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	o = aJ
	goto g
h:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = aL
	goto i
j:
	if l != 0 {
		V = s
		j = l
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto F
	}
	S = Q
G:
	t = S
	goto k
F:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+27)))
	R = aN | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(R)
	S = R
	goto G
l:
	m.StepsLeft = c - 1
	aP = Fn1845(m, b)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		G = b
		H = f
		I = g
		J = h
		K = t
		L = l
		N = i
		O = 0
		goto b
	}
	U = aP
	goto m
o:
	u = V
	Z = i
	goto r
p:
	X = W
	goto q
s:
	k = u
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if aT != f {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aU != h {
		goto c
	}
	if b == 0 {
		aj = g
		ak = h
		C = k
		al = i
		goto z
	}
	aa = g
	v = b
	ab = i
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)+128))
	if f == aV {
		goto J
	}
	w = aa
	x = ab
K:
	y = *(*int32)(unsafe.Add(a, uint32(v)+164))
	if y != 0 {
		aa = w
		v = y
		ab = x
		goto I
	}
	ag = w
	ah = y
	B = k
	ai = x
	goto y
L:
	A = z
	goto t
c:
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if z != 0 {
		k = z
		goto H
	}
	goto L
J:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac != 0 {
		goto M
	}
	p = b
N:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(p)+27)))
	ad = aW | 2
	*(*uint16)(unsafe.Add(a, uint32(p)+27)) = uint16(ad)
	w = p
	x = ad
	goto K
M:
	p = ac
	goto N
u:
	m.StepsLeft = c - 1
	aY = Fn2589(m, b, f, g, h)
	a = m.M
	c = m.StepsLeft
	ae = 1
	aZ = m.G1
	if aZ == ae {
		G = b
		H = f
		I = g
		J = h
		K = A
		L = j
		N = i
		O = ae
		goto b
	}
	af = aY
	goto v
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(a1)+68)) = -1
	goto x
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 != 0 {
		goto O
	}
	am = 1
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	an = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = a8
	E = an
	F = base.B2i32(am == 0)
	goto B
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+33)))
	am = a6 & 32
	goto P
C:
	m.StepsLeft = c - 1
	ba = Fn2289(m, j, 49, q, r, E, D, -4)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		G = D
		H = E
		I = aj
		J = F
		K = C
		L = j
		N = al
		O = 2
		goto b
	}
	goto D
E:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if ao <= 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+104))
	*(*uint16)(unsafe.Add(a, uint32(bd+ao*20-18))) = uint16(F)
	goto a
}
func Fn2731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aG, aH, aI, aJ, aK, h, aL, aM, aN, aO, aP, aQ, x, y, I int32
	var ac, J, ad, aR, aS, aT, aU, aV, aW, aX, o, aY, aZ, e, a0, a1 int32
	var c, z, a2, p, j, K, ae, a3, A, a4, a5, L, af, a6, q, r int32
	var a7, ag, a8, ah, ai, a9, ba, bb, bc, bd, N, be, bf, bg, k, O int32
	var P, bh, bi, bj, bk, bl, bm, bn, bo, aj, ak, bp, bq, al, br, bs int32
	var bt, bu, bv, bw, bx, by, Q, bz, bA, bB, bC, bD, bE, bF, f, B int32
	var bG, bH, g, bI, am, bJ, bK, an, R, s, t, bL, bM, ao, bN, bO int32
	var bP, bQ, bR, S, bS, bT, bU, l, T, U, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, ap, aq, b3, b4, ar, b5, b6, b7, b8, b9, ca, cb, cc, V int32
	var cd, ce, cf, cg, ch, W, X, Y, Z, ci, cj, ck, as, at, au, av int32
	var cl, aw, cm, cn, aa, co, cp, cq, C, D, E, F, G, cr, cs, ct int32
	var cu, cv, cw, i, cx, cy, cz int32
	var cA, ax, ay, ab, az, d, cB, aA, aB, aC, u, aD, n, cC, aE, v int64
	var aF, H int64
	w = 0
	aG = m.G1
	if aG == 2 {
		goto f
	}
	x = l0
	y = l1
	I = l2
	ac = w
	J = w
	ad = w
	ax = 0
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	o = w
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	c = ac
	z = ad
	ab = ax
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	az = ab
m:
	p = y
	j = I
	K = J
	ae = z
	d = az
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 != 0 {
		goto o
	}
	A = base.B2i32(d == 0)
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	q = K
	r = A
r:
	a7 = m.G1
	ag = 0
	if q&base.B2i32(a7 == ag) == ag {
		goto s
	}
t:
	bE = m.G1
	if bE == 0 {
		goto u
	}
	aC = d
v:
	f = q
	B = r
	u = aC
b:
	bG = m.G1
	if bG == 0 {
		goto w
	}
	g = B
x:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
z:
	bK = m.G1
	if bK == 0 {
		goto A
	}
	s = p
	t = j
	n = u
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
D:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 2) != 0 {
		goto E
	}
F:
	ch = m.G1
	if ch == 0 {
		as = s
		at = t
		au = f
		av = g
		aF = n
		goto G
	}
	W = s
	X = t
	Y = f
	Z = g
	v = n
c:
	ci = m.G1
	if ci == 0 {
		goto H
	}
I:
	as = W
	at = X
	au = Y
	av = Z
	aF = v
G:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
K:
	cn = m.G1
	if cn == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 32
	aK = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cA = *(*int64)(unsafe.Add(a, uint32(h)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	x = aL
	y = aM
	I = aN
	ac = aO
	J = aQ
	ad = aP
	ax = cA
	goto g
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = G
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = E
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 32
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
	o = aX
	goto i
j:
	aZ = m.G0
	e = aZ - 128
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 100
	a0 = 91
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(a0)
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 26
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(a1)
	c = e
	z = base.B2i32(y <= 0)
	ab = ay
	goto k
l:
	if z != 0 {
		W = y
		X = I
		Y = J
		Z = z
		v = ab
		goto c
	}
	az = 1
	goto m
o:
	A = ae
	goto p
q:
	if A != 0 {
		f = K
		B = A
		u = d
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = a5 + base.I32_wrap_i64(d)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(L-1))))
	a6 = base.B2i32(af&223 == 91)
	if af&223 == 91 {
		f = a6
		B = L
		u = d
		goto b
	}
	cB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = base.B2i32(uint64(d) < uint64(cB))
	r = L
	goto r
s:
	a8 = m.G1
	ah = 0
	if base.B2i32(a8 == ah)|base.B2i32(o == ah) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		f = q
		B = r
		u = d
		goto b
	}
	goto t
N:
	ai = 0
	a9 = m.G1
	if a9 == 2 {
		goto P
	}
	k = c
	O = 44
	P = ai
Q:
	bh = m.G1
	bi = m.G1
	if bi == 2 {
		goto R
	}
	aj = ai
S:
	if base.B2i32(bh == 0)|base.B2i32(aj == 0) != 0 {
		goto T
	}
	al = P
U:
	br = m.G1
	if al|br == 0 {
		goto V
	}
d:
	bC = m.G1
	if bC == 1 {
		C = p
		D = j
		E = q
		F = r
		H = d
		G = 0
		goto a
	}
	goto O
P:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	k = be
	O = bf
	P = bg
	goto Q
W:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	goto d
R:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	aj = bo
	goto S
T:
	ak = 1
	m.StepsLeft = b - 1
	bp = Fn2210(m, k, ak)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == ak {
		goto W
	}
	al = bp
	goto U
V:
	aA = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aA + 1
	bs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*uint8)(unsafe.Add(a, uint32(bs+base.I32_wrap_i64(aA)))) = uint8(O)
	goto d
u:
	aB = d + 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	bF = 44
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bF)
	aC = aB
	goto v
w:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	g = bH
	goto x
y:
	m.StepsLeft = b - 1
	Fn2732(m, c, g)
	a = m.M
	b = m.StepsLeft
	am = 1
	bJ = m.G1
	if bJ == am {
		C = p
		D = j
		E = f
		F = g
		H = u
		G = am
		goto a
	}
	goto z
A:
	an = j + 4
	aD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	R = p - 1
	if R != 0 {
		p = R
		j = an
		K = f
		ae = g
		d = aD
		goto n
	}
	s = R
	t = an
	n = aD
	goto B
C:
	cC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(n) < uint64(cC) {
		W = s
		X = t
		Y = f
		Z = g
		v = n
		goto c
	}
	goto D
E:
	ao = 0
	bN = m.G1
	if bN == 2 {
		goto X
	}
	l = c
	T = 93
	U = ao
Y:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto Z
	}
	ap = ao
aa:
	if base.B2i32(bV == 0)|base.B2i32(ap == 0) != 0 {
		goto ab
	}
	ar = U
ac:
	b5 = m.G1
	if ar|b5 == 0 {
		goto ad
	}
e:
	cg = m.G1
	if cg == 1 {
		C = s
		D = t
		E = f
		F = g
		H = n
		G = 2
		goto a
	}
	goto F
X:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+8))
	l = bS
	T = bT
	U = bU
	goto Y
ae:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(V))) = l
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	goto e
Z:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ap = b2
	goto aa
ab:
	aq = 1
	m.StepsLeft = b - 1
	b3 = Fn2210(m, l, aq)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aq {
		goto ae
	}
	ar = b3
	goto ac
ad:
	aE = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aE + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*uint8)(unsafe.Add(a, uint32(b6+base.I32_wrap_i64(aE)))) = uint8(T)
	goto e
H:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = 93
	*(*uint8)(unsafe.Add(a, uint32(cj+base.I32_wrap_i64(v)))) = uint8(ck)
	goto I
J:
	aw = 0
	m.StepsLeft = b - 1
	Fn2216(m, c, aw, aw)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		C = as
		D = at
		E = au
		F = av
		H = aF
		G = 3
		goto a
	}
	goto K
L:
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	co = 74
	*(*uint8)(unsafe.Add(a, uint32(aa)+19)) = uint8(co)
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+16)))
	cq = cp | 2048
	*(*uint16)(unsafe.Add(a, uint32(aa)+16)) = uint16(cq)
	m.G0 = c + 128
	goto M
}
func Fn2741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, as, at, au, av, aw, n, ax, ay, az, aA, aB, o, g, e, U int32
	var V, aC, aD, aE, aF, aG, aH, aI, h, aJ, aK, z, aL, c, A, aM int32
	var W, X, aN, aO, B, aP, i, aQ, Y, C, aR, D, Z, aa, f, j int32
	var k, aS, aT, aU, aV, O, aW, aX, ab, p, aY, E, q, r, aZ, d int32
	var ac, ad, a0, a1, F, a2, G, a3, ae, H, a4, P, l, af, ag, ah int32
	var ai, Q, aj, ak, al, R, am, an, a5, s, ao, ap, I, J, S, a6 int32
	var K, a7, a8, a9, aq, ba, L, bb, ar, bc, bd, be, T, bf, bg, bh int32
	var t, u, v, w, x, bi, bj, bk, bl, bm, bn, y, bo, bp, bq int32
	N = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	o = l0
	g = l1
	e = l2
	U = N
	V = N
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	h = N
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	c = U
	A = V
k:
	aM = m.G1
	W = 0
	if base.B2i32(aM == W)|base.B2i32(h == W) != 0 {
		goto l
	}
	B = A
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	i = B
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	C = o
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	f = C
	j = g
	k = e
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
u:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	ab = f
w:
	p = ab
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
z:
	E = p
	q = j
	r = k
d:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
	d = E
	ac = q
	ad = r
B:
	a0 = m.G1
	if a0 != 0 {
		goto C
	}
	if d&3 == 0 {
		l = d
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 == 0 {
		goto D
	}
	F = d + 1
	if F&3 == 0 {
		l = F
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a2 == 0 {
		s = F
		goto c
	}
	G = d + 2
	if G&3 == 0 {
		l = G
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a3 == 0 {
		s = G
		goto c
	}
	ae = 3
	H = d + ae
	if H&ae == 0 {
		l = H
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a4 == 0 {
		s = H
		goto c
	}
	P = d + 4
	if P&3 != 0 {
		s = P
		goto c
	}
	l = P
b:
	af = l - 5
	ag = l - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 4
	ai = af + ah
	Q = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = Q
		goto E
	}
	al = ai
	R = Q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = al + am
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a5 != 0 {
		al = an
		R = R + am
		goto F
	}
	s = an
c:
	ao = s - d
G:
	ap = ao
H:
	I = ac
	J = ad
	S = ap
I:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
	K = S
K:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	aq = K
M:
	ba = m.G1
	if ba != 0 {
		goto N
	}
	L = c + 32
O:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	T = L
S:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
e:
	bh = m.G1
	if bh == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = ax
	g = aB
	e = ay
	U = az
	V = aA
	goto g
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = x
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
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
	h = aI
	goto i
j:
	aK = m.G0
	z = aK - 160
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	c = z
	A = aL
	goto k
l:
	X = 0
	m.StepsLeft = b - 1
	aN = Fn2729(m, o, A, X)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		t = o
		u = g
		v = e
		w = A
		x = X
		goto a
	}
	B = aN
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	i = base.B2i32(B == 0)
	goto o
p:
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 58
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 32
	C = base.B2i32(g == Y)
	goto q
r:
	if C != 0 {
		E = C
		q = g
		r = e
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D == 0 {
		E = D
		q = g
		r = e
		goto d
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	aa = 514
	f = D
	j = base.B2i32(Z&aa != aa)
	k = Z
	goto s
t:
	if j != 0 {
		goto W
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if aT == 1 {
		aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
		p = aU
		goto x
	}
W:
	if k&1 != 0 {
		E = f
		q = j
		r = k
		goto d
	}
	goto u
v:
	O = 1
	m.StepsLeft = b - 1
	aW = Fn1677(m, f, O)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == O {
		t = f
		u = j
		v = k
		w = i
		x = O
		goto a
	}
	ab = aW
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	if p != 0 {
		d = p
		ac = j
		ad = k
		goto B
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16994217
	I = q
	J = r
	S = 4
	goto I
C:
	ap = d
	goto H
D:
	ao = 0
	goto G
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	K = c + 12
	goto K
L:
	m.StepsLeft = b - 1
	a8 = Fn2742(m, K, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		t = K
		u = I
		v = J
		w = i
		x = 2
		goto a
	}
	aq = a8
	goto M
N:
	L = aq
	goto O
P:
	ar = 0
	m.StepsLeft = b - 1
	Fn2216(m, L, ar, ar)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		t = L
		u = I
		v = J
		w = i
		x = 3
		goto a
	}
	goto Q
R:
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = be
	goto S
T:
	m.StepsLeft = b - 1
	Fn2222(m, T)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		t = T
		u = I
		v = J
		w = i
		x = 4
		goto a
	}
	goto e
U:
	m.G0 = c + 160
	goto V
}
func Fn2837(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aY, aZ, a0, a1, a2, l, a3, a4, a5, a6, a7, a8, a9, j, E int32
	var aa, ab, ac, ad, ae, ba, bb, bc, bd, be, bf, bg, t, bh, bi, F int32
	var G, bj, af, ag, bk, ah, H, ai, aj, I, J, k, n, u, bl, ak int32
	var bm, bn, d, bo, al, bp, f, g, K, am, an, ao, L, ap, r, aq int32
	var v, ar, N, as, at, O, w, au, av, aw, ax, ay, az, bq, aA, e int32
	var br, P, Q, c, bs, h, R, aB, aC, aD, S, aE, s, aF, x, aG int32
	var T, aH, aI, U, y, aJ, aK, aL, aM, aN, aO, bt, aP, i, aQ, bu int32
	var aR, q, bv, z, A, bw, bx, B, by, bz, aS, bA, V, bB, bC, bD int32
	var bE, bF, aT, aU, aV, aW, bG, bH, C, bI, bJ, bK, aX, D, bL, W int32
	var X, Y, Z, bM, bN, bO, bP, bQ, bR, o, bS, bT, bU int32
	_, _ = bC, bE
	p = 0
	aY = m.G1
	if aY == 2 {
		goto f
	}
	j = l0
	E = l1
	aa = p
	ab = p
	ac = p
	ad = p
	ae = p
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	t = p
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	F = aa
	G = ab
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	I = F
	J = G
	k = ac
	n = ad
	u = ae
m:
	bl = m.G1
	ak = 0
	if base.B2i32(bl == ak)|base.B2i32(t == ak) != 0 {
		goto n
	}
	d = J
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	z = I
	A = k
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	B = z
s:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
	V = A
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	aU = B
w:
	aV = aU
	aW = V
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	C = aV
z:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(t == 2) != 0 {
		goto A
	}
B:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	D = C
d:
	bL = m.G1
	if bL == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j = a3
	E = a9
	aa = a4
	ab = a5
	ac = a6
	ad = a7
	ae = a8
	goto g
e:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = Z
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = u
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 28
	m.StepsLeft = b
	return 0
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	t = bg
	goto i
j:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = 0
	G = bi
	goto k
l:
	if G != 0 {
		D = F
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	H = ah << 3
	ai = 0
	aj = base.B2i32(H == ai)
	if aj == ai {
		goto E
	}
F:
	I = H
	J = aj
	k = af
	n = ag
	u = ah
	goto m
E:
	base.MemoryFill(m, af, int32(0), H)
	goto F
n:
	m.StepsLeft = b - 1
	bm = Fn2910(m, n, 1)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		W = I
		X = J
		Y = k
		Z = 0
		goto e
	}
	d = bm
	goto o
p:
	al = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if al == 0 {
		goto G
	}
	if d != 0 {
		q = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 0
	D = al
	goto d
c:
	bv = *(*int32)(unsafe.Add(a, _consts[50]))
	z = base.B2i32(bv == 0)
	A = q
	goto q
G:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bp == 0 {
		q = k
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = j + 16
	K = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= K {
		goto H
	}
	am = 255
	an = K & am
	ao = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	L = ao & am
	if 0 <= ao {
		goto I
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	r = (ap&127 | an<<14) & 2080895
	if 0 <= ap {
		goto J
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	v = (L<<14 | aq&127) & 2080895
	if 0 <= aq {
		goto K
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	N = ar | r<<14
	as = base.I32_extend8_s(ar)
	if 0 <= as {
		goto L
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	O = at&255 | v<<14
	w = v | r<<7
	if 0 <= at {
		goto M
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	av = au&255 | N<<14
	if 0 <= au {
		goto N
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	ay = ax&255 | O<<14
	az = av & 2080895
	if 0 <= ax {
		goto O
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aA = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ay<<8&532709120|(bq|az<<(uint(aA)%32))) | base.I64_extend_i32_u(int32(uint32(as)>>3)&aA|w<<4)<<32
	e = 9
a:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if br <= e {
		q = k
		goto c
	}
	if u <= 0 {
		q = k
		goto c
	}
	P = 1
	Q = e
	c = k
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	h = bs + Q
	R = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= R {
		goto Q
	}
	aB = 255
	aC = R & aB
	aD = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	S = aD & aB
	if 0 <= aD {
		goto R
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	s = (aE&127 | aC<<14) & 2080895
	if 0 <= aE {
		goto S
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	x = (S<<14 | aF&127) & 2080895
	if 0 <= aF {
		goto T
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	T = aG | s<<14
	aH = base.I32_extend8_s(aG)
	if 0 <= aH {
		goto U
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	U = aI&255 | x<<14
	y = x | s<<7
	if 0 <= aI {
		goto V
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	aK = aJ&255 | T<<14
	if 0 <= aJ {
		goto W
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	aN = aM&255 | U<<14
	aO = aK & 2080895
	if 0 <= aM {
		goto X
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	aP = 15
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(aN<<8&532709120|(bt|aO<<(uint(aP)%32))) | base.I64_extend_i32_u(int32(uint32(aH)>>3)&aP|y<<4)<<32
	i = 9
b:
	aQ = i + Q
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bu <= aQ {
		q = c
		goto c
	}
	aR = c + 8
	if P < u {
		P = P + 1
		Q = aQ
		c = aR
		goto P
	}
	q = aR
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(K) & 255
	e = 1
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(an<<7&16256 | L)
	e = 2
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(r | L<<7&16256)
	e = 3
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(v | r<<7)
	e = 4
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(N|v<<7) | base.I64_extend_i32_u(int32(uint32(r)>>18))<<32
	e = 5
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(O|N<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	e = 6
	goto a
N:
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(av&-266354561|O<<(uint(aw)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
	e = aw
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ay&-266354561|az<<7) | base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
	e = 8
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(R) & 255
	i = 1
	goto b
R:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(aC<<7&16256 | S)
	i = 2
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(s | S<<7&16256)
	i = 3
	goto b
T:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(x | s<<7)
	i = 4
	goto b
U:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(T|x<<7) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
	i = 5
	goto b
V:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(U|T<<7&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
	i = 6
	goto b
W:
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(aK&-266354561|U<<(uint(aL)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
	i = aL
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(aN&-266354561|aO<<7) | base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
	i = 8
	goto b
r:
	if z != 0 {
		aV = z
		aW = A
		goto x
	}
	bx = *(*int32)(unsafe.Add(a, _consts[52]))
	B = bx
	goto s
t:
	m.StepsLeft = b - 1
	bz = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bA = m.G1
	if bA == aS {
		W = B
		X = d
		Y = A
		Z = aS
		goto e
	}
	V = bz
	goto u
v:
	bC = 18699368
	bD = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = bD - V
	bE = 18699404
	bF = *(*int32)(unsafe.Add(a, _consts[54]))
	aT = bF - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = aT
	aU = aT
	goto w
y:
	bH = *(*int32)(unsafe.Add(a, _consts[51]))
	C = bH
	goto z
A:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		W = C
		X = d
		Y = aW
		Z = 2
		goto e
	}
	goto B
C:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 0
	if aX != 0 {
		D = aX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b
	return D
}
func Fn2897(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var l, c, P, Q, R, S, T, U, V, aT, aU, aV, aW, aX, aY, aZ int32
	var W, a0, a1, X, C, D, Y, E, Z, aa, ab, a2, ac, ad, ae, af int32
	var ag, ah, n, q, r, s, a3, a4, ai, h, F, a5, a6, a7, a8, t int32
	var a9, aj, ak, ba, bb, j, bc, bd, u, o, be, bf, al, bg, G, v int32
	var w, am, an, ao, x, y, ap, bh, bi, H, bj, aq, bk, I, ar, bl int32
	var as, bm, at, bn, J, bo, K, bp, bq, br, bs, L, au, bt, av, bu int32
	var z, bv, bw, bx, by, bz, bA, bB, e, bC, bD, bE int32
	var aw, bF, bG, ax, ay, bH, az, A, aA, aB, aC, f, bI, i, k, B int64
	var N, aD, aE, O, p, bJ int64
	g = 0
	aw = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	l = l0
	c = l1
	P = g
	Q = g
	R = g
	S = g
	T = g
	U = g
	V = g
	ax = aw
	ay = aw
f:
	aT = m.G1
	if aT == 2 {
		goto g
	}
	W = g
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	X = P
	C = V
	az = ax
j:
	D = X
	Y = Q
	E = R
	Z = S
	aa = T
	ab = U
	A = az
	aA = ay
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	ad = Z
	ae = aa
	af = ab
	aB = aA
m:
	ag = D
	ah = Y
	n = E
	q = ad
	r = ae
	s = af
	aC = A
	f = aB
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	h = ag
	F = ah
	i = aC
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	t = F
r:
	a9 = m.G1
	aj = 0
	if base.B2i32(a9 == aj)|base.B2i32(W == aj) != 0 {
		goto s
	}
	j = n
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	u = t
	o = j
a:
	be = m.G1
	if be == 0 {
		goto v
	}
	an = h
	ao = u
	x = o
	y = r
	ap = s
	B = i
	N = f
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	H = x
	aD = B
	aE = N
y:
	bj = m.G1
	if bj == 0 {
		goto z
	}
	at = H
	O = aD
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
	J = at
	p = O
d:
	bo = m.G1
	if bo == 0 {
		goto C
	}
	z = J
b:
	bv = m.G1
	if bv == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 52
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = aK
	c = aS
	P = aL
	Q = aM
	R = aN
	S = aO
	T = aP
	U = aQ
	V = aR
	ax = bF
	ay = bG
	goto f
E:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = C
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 52
	m.StepsLeft = b
	return 0
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	W = aZ
	goto h
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	X = a1
	C = c + 40
	az = bH
	goto j
l:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	if D <= ac {
		at = E
		O = A
		goto A
	}
	ad = C
	ae = 1
	af = 0
	aB = A
	goto m
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	bI = *(*int64)(unsafe.Add(a, uint32(ai)+24))
	h = ai
	F = a4
	i = bI
	goto p
q:
	if F == 0 {
		goto F
	}
	a7 = base.B2i32(i <= f)
	if i <= f {
		u = a7
		o = n
		goto a
	}
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = a8
	goto r
F:
	a6 = base.B2i32(i < f)
	if i < f {
		goto G
	}
	u = a6
	o = n
	goto a
s:
	ak = 1
	m.StepsLeft = b - 1
	ba = m.T0[t].(func(*base.Module, int32, int32, int32, int64) int32)(m, l, h, ak, f)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == ak {
		goto E
	}
	j = ba
	goto t
u:
	bd = base.B2i32(j == 0)
	if j == 0 {
		u = bd
		o = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	z = j
	goto b
v:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bf != 0 {
		H = o
		aD = i
		aE = f
		goto y
	}
	k = *(*int64)(unsafe.Add(a, uint32(h)+24))
	al = base.B2i32(f == k)
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bg != 0 {
		goto H
	}
I:
	if f == k {
		goto J
	}
	G = 0
K:
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	w = s + 1
	am = base.B2i32(w < v)
	if w < v {
		ag = v
		ah = am
		n = al
		q = q + 4
		r = G
		s = w
		aC = k
		f = k
		goto n
	}
	an = v
	ao = am
	x = al
	y = G
	ap = w
	B = k
	N = k
	goto w
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto I
J:
	G = r
	goto K
x:
	bi = base.B2i32(y == 0)
	if y == 0 {
		D = an
		Y = ao
		E = x
		Z = bi
		aa = y
		ab = ap
		A = B
		aA = N
		goto k
	}
	J = x
	p = B
	goto d
z:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	bk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aq < bk {
		goto L
	}
M:
	J = H
	p = aE
	goto d
L:
	I = c + 40
	ar = aq
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn2913(m, bl)
	a = m.M
	b = m.StepsLeft
	as = ar + 1
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if as < bm {
		I = I + 4
		ar = as
		goto N
	}
	goto M
B:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	m.StepsLeft = b
	return 0
C:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	K = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp == K {
		z = K
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if c == bq {
		z = K
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if bJ != p {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	switch br - 4 {
	case 0, 5:
		goto O
	default:
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bs <= 0 {
		goto c
	}
	L = c + 40
	au = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn2914(m, bt, p)
	a = m.M
	b = m.StepsLeft
	av = au + 1
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if av < bu {
		L = L + 4
		au = av
		goto P
	}
c:
	m.StepsLeft = b
	return 0
O:
	m.StepsLeft = b - 1
	Fn2915(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
D:
	m.StepsLeft = b
	return z
}
func Fn2908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, k, C, b, U, D, V, W, X, e, E, Y, Z, aa, F, ab int32
	var n, ac, r, ad, G, ae, af, H, s, ag, ah, ai, aj, ak, al, a5 int32
	var am, f, a6, l, t, u, c, an, I, ao, ap, aq, g, J, ar, as int32
	var at, K, au, o, av, v, aw, L, ax, ay, N, w, az, aA, aB, aC int32
	var aD, aE, a7, aF, h, a8, x, y, aG, d, aH, O, aI, aJ, aK, i int32
	var P, aL, aM, aN, Q, aO, p, aP, z, aQ, R, aR, aS, S, A, aT int32
	var aU, aV, aW, aX, aY, a9, aZ, j, ba, q, B, a0, a1, T int32
	var a2, a3 int64
	a4 = m.G0
	k = a4 - 16
	m.G0 = k
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l1 <= C {
		goto h
	}
	b = l0 + C
	U = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	D = U & 255
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 0 <= U {
		goto i
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	W = V & 255
	if 0 <= V {
		goto j
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= X {
		goto k
	}
	e = k + 8
	E = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= E {
		goto l
	}
	Y = 255
	Z = E & Y
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	F = aa & Y
	if 0 <= aa {
		goto m
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	n = (ab&127 | Z<<14) & 2080895
	if 0 <= ab {
		goto n
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	r = (F<<14 | ac&127) & 2080895
	if 0 <= ac {
		goto o
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	G = ad | n<<14
	ae = base.I32_extend8_s(ad)
	if 0 <= ae {
		goto p
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	H = af&255 | r<<14
	s = r | n<<7
	if 0 <= af {
		goto q
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	ah = ag&255 | G<<14
	if 0 <= ag {
		goto r
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	ak = aj&255 | H<<14
	al = ah & 2080895
	if 0 <= aj {
		goto s
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	am = 15
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ak<<8&532709120|(a5|al<<(uint(am)%32))) | base.I64_extend_i32_u(int32(uint32(ae)>>3)&am|s<<4)<<32
	f = 9
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = a6 & 2147483647
	t = f
d:
	u = t + C
	if uint32(l) <= 1 {
		goto t
	}
	a1 = u
	a3 = (a2+base.I64_extend_i32_u(l+2147483646))&2147483647 | a2&9223372032559808512
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
v:
	T = 0
g:
	m.G0 = k + 16
	return T
h:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -1
	T = 1
	goto g
i:
	l = D
	t = 1
	goto d
j:
	l = D<<7&16256 | W
	t = 2
	goto d
k:
	l = W<<7&16256 | D<<14&2080768 | X
	t = 3
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(E) & 255
	f = 1
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(Z<<7&16256 | F)
	f = 2
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(n | F<<7&16256)
	f = 3
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(r | n<<7)
	f = 4
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(G|r<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	f = 5
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(H|G<<7&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
	f = 6
	goto a
r:
	ai = 7
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ah&-266354561|H<<(uint(ai)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>11))<<32
	f = ai
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ak&-266354561|al<<7) | base.I64_extend_i32_u(int32(uint32(s)>>4))<<32
	f = 8
	goto a
t:
	if l == 0 {
		goto w
	}
	c = l0 + u
	an = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	I = an & 255
	if 0 <= an {
		goto x
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	ap = ao & 255
	if 0 <= ao {
		goto y
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= aq {
		goto z
	}
	g = k + 8
	J = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= J {
		goto A
	}
	ar = 255
	as = J & ar
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	K = at & ar
	if 0 <= at {
		goto B
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	o = (au&127 | as<<14) & 2080895
	if 0 <= au {
		goto C
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	v = (K<<14 | av&127) & 2080895
	if 0 <= av {
		goto D
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	L = aw | o<<14
	ax = base.I32_extend8_s(aw)
	if 0 <= ax {
		goto E
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	N = ay&255 | v<<14
	w = v | o<<7
	if 0 <= ay {
		goto F
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	aA = az&255 | L<<14
	if 0 <= az {
		goto G
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aD = aC&255 | N<<14
	aE = aA & 2080895
	if 0 <= aC {
		goto H
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aF = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aD<<8&532709120|(a7|aE<<(uint(aF)%32))) | base.I64_extend_i32_u(int32(uint32(ax)>>3)&aF|w<<4)<<32
	h = 9
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	x = h
	y = a8 & 2147483647
e:
	aG = x + u
	d = l0 + aG
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	O = aH & 255
	if 0 <= aH {
		q = O
		B = 1
		goto f
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	aJ = aI & 255
	if 0 <= aI {
		goto I
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= aK {
		goto J
	}
	i = k + 8
	P = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= P {
		goto K
	}
	aL = 255
	aM = P & aL
	aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	Q = aN & aL
	if 0 <= aN {
		goto L
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	p = (aO&127 | aM<<14) & 2080895
	if 0 <= aO {
		goto M
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	z = (Q<<14 | aP&127) & 2080895
	if 0 <= aP {
		goto N
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	R = aQ | p<<14
	aR = base.I32_extend8_s(aQ)
	if 0 <= aR {
		goto O
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	S = aS&255 | z<<14
	A = z | p<<7
	if 0 <= aS {
		goto P
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	aU = aT&255 | R<<14
	if 0 <= aT {
		goto Q
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	aX = aW&255 | S<<14
	aY = aU & 2080895
	if 0 <= aW {
		goto R
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	aZ = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX<<8&532709120|(a9|aY<<(uint(aZ)%32))) | base.I64_extend_i32_u(int32(uint32(aR)>>3)&aZ|A<<4)<<32
	j = 9
c:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	q = ba & 2147483647
	B = j
f:
	a0 = 1
	if uint32(q) <= uint32(a0) {
		goto S
	}
	a1 = B + aG
	a3 = base.I64_extend_i32_u((q+2147483646)&2147483647) | base.I64_extend_i32_u(y)<<32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	goto v
x:
	x = 1
	y = I
	goto e
y:
	x = 2
	y = I<<7&16256 | ap
	goto e
z:
	x = 3
	y = ap<<7&16256 | I<<14&2080768 | aq
	goto e
A:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(J) & 255
	h = 1
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(as<<7&16256 | K)
	h = 2
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(o | K<<7&16256)
	h = 3
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(v | o<<7)
	h = 4
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(L|v<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	h = 5
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(N|L<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	h = 6
	goto b
G:
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aA&-266354561|N<<(uint(aB)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
	h = aB
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aD&-266354561|aE<<7) | base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
	h = 8
	goto b
I:
	q = O<<7&16256 | aJ
	B = 2
	goto f
J:
	q = aJ<<7&16256 | O<<14&2080768 | aK
	B = 3
	goto f
K:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(P) & 255
	j = 1
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aM<<7&16256 | Q)
	j = 2
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(p | Q<<7&16256)
	j = 3
	goto c
N:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(z | p<<7)
	j = 4
	goto c
O:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(R|z<<7) | base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
	j = 5
	goto c
P:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(S|R<<7&266354560) | base.I64_extend_i32_u(int32(uint32(A)>>18))<<32
	j = 6
	goto c
Q:
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aU&-266354561|S<<(uint(aV)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(A)>>11))<<32
	j = aV
	goto c
R:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX&-266354561|aY<<7) | base.I64_extend_i32_u(int32(uint32(A)>>4))<<32
	j = 8
	goto c
S:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -1
	T = a0
	goto g
}
func Fn3034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, bS, bT, bU, bV, bW, t, bX, bY, bZ, b0, b1, aO, k, d, aP int32
	var aQ, b2, b3, b4, b5, b6, b7, b8, e, b9, ca, aR, aS, c, l, am int32
	var cb, cc, an, cd, aT, aU, ce, cf, cg, ch, ci, aV, cj, ck, f, aW int32
	var cl, cm, cn, co, cp, cq, cr, aX, cs, ct, ao, cu, cv, ap, cw, aY int32
	var aZ, cx, cy, a0, a1, cz, cA, cB, cC, cD, cE, cF, a2, cG, cH, cI int32
	var a3, cJ, u, cK, cL, a4, cM, cN, cO, cP, cQ, a5, cR, cS, g, a6 int32
	var cT, cU, cV, cW, cX, cY, cZ, a7, c0, c1, aq, c2, c3, ar, c4, a8 int32
	var a9, c5, c6, ba, bb, c7, c8, c9, da, db, dc, dd, bc, de, df, dg int32
	var bd, be, dh, v, di, bf, w, as, n, dj, I, dk, J, dl, dm, dn int32
	var do, dp, at, dq, dr, ds, x, bg, bh, dt, du, dv, dw, dx, dy, dz int32
	var y, dA, dB, bi, bj, h, bk, z, dC, dD, dE, bl, dF, dG, au, dH int32
	var K, dI, A, dJ, dK, bm, dL, L, dM, bn, dN, N, dO, dP, dQ, av int32
	var dR, aw, dS, dT, dU, O, P, Q, dV, dW, dX, dY, dZ, d0, ax, d1 int32
	var d2, d3, bo, d4, bp, ay, d5, bq, R, i, d6, S, d7, T, d8, d9 int32
	var ea, eb, ec, az, ed, ee, ef, B, br, bs, eg, eh, ei, ej, ek, el int32
	var em, C, en, eo, bt, bu, j, bv, D, ep, eq, er, bw, es, et, aA int32
	var eu, U, ev, E, ew, ex, bx, ey, V, ez, by, eA, W, eB, eC, eD int32
	var aB, eE, aC, eF, eG, eH, X, Y, Z, eI, eJ, eK, eL, eM, eN, aD int32
	var eO, eP, eQ, bz, eR, bA, bB, aa, eS, ab, eT, bC, eU, eV, eW, eX int32
	var eY, ac, eZ, e0, e1, e2, ad, aE, aF, aG, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, bD, bE, fb, fc, bF, fd, fe, ff, fg, fh, fi, fj, ae, fk int32
	var fl, fm, bG, fn, af, fo, fp, fq, ag, fr, fs, ft, fu, fv, ah, fw int32
	var fx, fy, fz, ai, aH, aI, aJ, fA, fB, fC, fD, fE, fF, fG, aK, fH int32
	var fI, aj, fJ, bH, bI, fK, fL, F, fM, fN, fO, fP, aL, aM, aN, fQ int32
	var fR, bJ, fS, bK, fT, bL, bM, bN, bO, bP, fU, fV, fW, fX, fY, fZ int32
	var ak, f0, f1, f2, bQ, f3, bR, f4, f5, G, f6, o, p, q, r, s int32
	var f7, f8, f9, ga, gb, gc, H, gd, ge, gf int32
	al = 0
	bS = m.G1
	if bS == 2 {
		goto n
	}
	aO = l0
	k = l1
	d = l2
	aP = al
	aQ = al
o:
	b2 = m.G1
	if b2 == 2 {
		goto p
	}
	e = al
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	c = aO
	l = aP
	am = aQ
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	an = am
u:
	cd = m.G1
	aT = 0
	if base.B2i32(cd == aT)|base.B2i32(e == aT) != 0 {
		goto v
	}
	u = an
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	v = k
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	w = d
	as = l
	n = u
C:
	dj = m.G1
	if dj == 0 {
		goto D
	}
	I = as
E:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	bp = I
G:
	ay = bp
H:
	d5 = m.G1
	if d5 == 0 {
		goto I
	}
	R = v
	i = ay
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	S = R
L:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	bA = w
N:
	bB = S
	aa = bA
O:
	eS = m.G1
	if eS == 0 {
		goto P
	}
	ab = bB
Q:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
	af = ab
S:
	fo = m.G1
	if fo == 0 {
		goto T
	}
U:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	bR = i
W:
	f4 = m.G1
	if f4 == 0 {
		goto X
	}
Y:
	G = bR
b:
	f6 = m.G1
	if f6 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = bX
	k = b1
	d = bY
	aP = bZ
	aQ = b0
	goto o
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = s
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = r
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 20
	m.StepsLeft = b
	return 0
p:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	e = b8
	goto q
r:
	ca = m.G0
	aR = ca - 32
	m.G0 = aR
	aS = 2
	c = aR
	l = aS
	am = base.B2i32(k == aS)
	goto s
t:
	if am != 0 {
		G = l
		goto b
	}
	cc = base.B2i32(d == 2)
	if d == 2 {
		G = l
		goto b
	}
	an = cc
	goto u
v:
	aU = 0
	ce = m.G1
	if ce == 2 {
		goto aa
	}
	f = k
	aW = aU
ab:
	cl = m.G1
	if cl == 2 {
		goto ac
	}
	aX = aU
ad:
	cs = m.G1
	if cs == 0 {
		goto ae
	}
	ao = aW
af:
	cu = m.G1
	if cu == 0 {
		goto ag
	}
	ap = ao
ah:
	cw = m.G1
	aY = 0
	if base.B2i32(cw == aY)|base.B2i32(aX == aY) != 0 {
		goto ai
	}
	a0 = f
aj:
	a1 = a0
ak:
	cz = m.G1
	if cz == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cJ = m.G1
	if cJ == 1 {
		o = k
		p = d
		q = l
		r = an
		s = 0
		goto a
	}
	u = a3
	goto w
aa:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	ck = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	f = cj
	aW = ck
	goto ab
am:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = f
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ap
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	a3 = 0
	goto e
ac:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aX = cr
	goto ad
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = base.B2i32(ct&18432 == 2048)
	goto af
ag:
	if ao != 0 {
		a1 = f
		goto ak
	}
	m.StepsLeft = b - 1
	cv = Fn6057(m, f)
	a = m.M
	b = m.StepsLeft
	ap = cv
	goto ah
ai:
	aZ = 1
	m.StepsLeft = b - 1
	cx = Fn7532(m, ap, f, aZ)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == aZ {
		goto am
	}
	a0 = cx
	goto aj
al:
	a3 = a1
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	goto y
z:
	a4 = 0
	cM = m.G1
	if cM == 2 {
		goto an
	}
	g = d
	a6 = a4
ao:
	cT = m.G1
	if cT == 2 {
		goto ap
	}
	a7 = a4
aq:
	c0 = m.G1
	if c0 == 0 {
		goto ar
	}
	aq = a6
as:
	c2 = m.G1
	if c2 == 0 {
		goto at
	}
	ar = aq
au:
	c4 = m.G1
	a8 = 0
	if base.B2i32(c4 == a8)|base.B2i32(a7 == a8) != 0 {
		goto av
	}
	ba = g
aw:
	bb = ba
ax:
	c7 = m.G1
	if c7 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	be = 1
	dh = m.G1
	if dh == be {
		o = k
		p = d
		q = l
		r = u
		s = be
		goto a
	}
	v = bd
	goto A
an:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(a5)))
	cS = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	g = cR
	a6 = cS
	goto ao
az:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = g
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ar
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	bd = 0
	goto f
ap:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a7 = cZ
	goto aq
ar:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = base.B2i32(c1&18432 == 2048)
	goto as
at:
	if aq != 0 {
		bb = g
		goto ax
	}
	m.StepsLeft = b - 1
	c3 = Fn6057(m, g)
	a = m.M
	b = m.StepsLeft
	ar = c3
	goto au
av:
	a9 = 1
	m.StepsLeft = b - 1
	c5 = Fn7532(m, ar, g, a9)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == a9 {
		goto az
	}
	ba = c5
	goto aw
ay:
	bd = bb
	goto f
B:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2401053092612145152
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	bf = 0
	w = bf
	as = bf
	n = base.B2i32(u == 2)
	goto C
D:
	if n != 0 {
		ay = as
		goto H
	}
	I = c + 28
	goto E
F:
	J = 0
	dl = m.G1
	if dl == 2 {
		goto aA
	}
	x = I
	bg = J
	bh = J
aB:
	dt = m.G1
	if dt == 2 {
		goto aC
	}
	y = J
aD:
	dA = m.G1
	if dA == 0 {
		goto aE
	}
	h = bg
	bk = J
	z = bh
aF:
	dC = m.G1
	if dC == 0 {
		goto aG
	}
aH:
	dE = m.G1
	bl = 0
	if base.B2i32(dE == bl)|base.B2i32(y == bl) != 0 {
		goto aI
	}
	au = h
aJ:
	dH = m.G1
	if dH == 0 {
		goto aK
	}
aL:
	K = au
aM:
	dI = m.G1
	if dI != 0 {
		goto aN
	}
	A = z + 12
aO:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(y == 1) != 0 {
		goto aP
	}
	L = K
aQ:
	dM = m.G1
	if dM == 0 {
		goto aR
	}
	N = L
aS:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(y == 2) != 0 {
		goto aT
	}
aU:
	dQ = m.G1
	if dQ == 0 {
		goto aV
	}
	av = N
aW:
	dR = m.G1
	if dR == 0 {
		goto aX
	}
	aw = av
aY:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(y == 3) != 0 {
		goto aZ
	}
a0:
	dU = m.G1
	if dU == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d4 = m.G1
	if d4 == 1 {
		o = v
		p = w
		q = I
		r = n
		s = 2
		goto a
	}
	bp = bo
	goto G
aA:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(at)))
	dr = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(at)+8))
	x = dq
	bg = dr
	bh = ds
	goto aB
c:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = Q
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = O
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = z
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 12
	bo = 0
	goto g
aC:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	y = dz
	goto aD
aE:
	dB = m.G0
	bi = dB - 16
	m.G0 = bi
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	h = bj
	bk = base.B2i32(bj == 0)
	z = bi
	goto aF
aG:
	if bk != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	if dD&31 == 5 {
		K = h
		goto aM
	}
h:
	goto aH
aI:
	m.StepsLeft = b - 1
	dF = Fn6094(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		O = x
		P = h
		Q = 0
		goto c
	}
	au = dF
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	goto aL
aN:
	A = x
	goto aO
aP:
	m.StepsLeft = b - 1
	dK = Fn7614(m, K, A)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dL = m.G1
	if dL == bm {
		O = A
		P = K
		Q = bm
		goto c
	}
	L = dK
	goto aQ
aR:
	if L != 0 {
		av = L
		goto aW
	}
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if dN != 0 {
		aw = bn
		goto aY
	}
	N = bn
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn3993(m, N, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		O = A
		P = N
		Q = 2
		goto c
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.G0 = z + 16
	bo = av
	goto g
aZ:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		O = A
		P = aw
		Q = 3
		goto c
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	bq = 2
	R = base.B2i32(v == bq)
	i = bq
	goto J
K:
	if R != 0 {
		bB = R
		aa = w
		goto O
	}
	S = c + 24
	goto L
M:
	T = 0
	d8 = m.G1
	if d8 == 2 {
		goto a2
	}
	B = S
	br = T
	bs = T
a3:
	eg = m.G1
	if eg == 2 {
		goto a4
	}
	C = T
a5:
	en = m.G1
	if en == 0 {
		goto a6
	}
	j = br
	bv = T
	D = bs
a7:
	ep = m.G1
	if ep == 0 {
		goto a8
	}
a9:
	er = m.G1
	bw = 0
	if base.B2i32(er == bw)|base.B2i32(C == bw) != 0 {
		goto ba
	}
	aA = j
bb:
	eu = m.G1
	if eu == 0 {
		goto bc
	}
bd:
	U = aA
be:
	ev = m.G1
	if ev != 0 {
		goto bf
	}
	E = D + 12
bg:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(C == 1) != 0 {
		goto bh
	}
	V = U
bi:
	ez = m.G1
	if ez == 0 {
		goto bj
	}
	W = V
bk:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(C == 2) != 0 {
		goto bl
	}
bm:
	eD = m.G1
	if eD == 0 {
		goto bn
	}
	aB = W
bo:
	eE = m.G1
	if eE == 0 {
		goto bp
	}
	aC = aB
bq:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(C == 3) != 0 {
		goto br
	}
bs:
	eH = m.G1
	if eH == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eR = m.G1
	if eR == 1 {
		o = S
		p = w
		q = i
		r = n
		s = 3
		goto a
	}
	bA = bz
	goto N
a2:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(az)))
	ee = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(az)+8))
	B = ed
	br = ee
	bs = ef
	goto a3
d:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Z
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = X
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = D
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	bz = 0
	goto i
a4:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	C = em
	goto a5
a6:
	eo = m.G0
	bt = eo - 16
	m.G0 = bt
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	j = bu
	bv = base.B2i32(bu == 0)
	D = bt
	goto a7
a8:
	if bv != 0 {
		goto j
	}
	if j&3 != 0 {
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if eq&31 == 5 {
		U = j
		goto be
	}
j:
	goto a9
ba:
	m.StepsLeft = b - 1
	es = Fn6094(m, j, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		X = B
		Y = j
		Z = 0
		goto d
	}
	aA = es
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(B))) = aA
	goto bd
bf:
	E = B
	goto bg
bh:
	m.StepsLeft = b - 1
	ex = Fn7614(m, U, E)
	a = m.M
	b = m.StepsLeft
	bx = 1
	ey = m.G1
	if ey == bx {
		X = E
		Y = U
		Z = bx
		goto d
	}
	V = ex
	goto bi
bj:
	if V != 0 {
		aB = V
		goto bo
	}
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	eA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if eA != 0 {
		aC = by
		goto bq
	}
	W = by
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		X = E
		Y = W
		Z = 2
		goto d
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	m.G0 = D + 16
	bz = aB
	goto i
br:
	m.StepsLeft = b - 1
	Fn3993(m, aC, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		X = E
		Y = aC
		Z = 3
		goto d
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	ab = c + 8
	goto Q
R:
	bC = 0
	eU = m.G1
	if eU == 2 {
		goto bu
	}
	ad = 1626
	aE = ab
	aF = bC
	aG = bC
bv:
	e3 = m.G1
	e4 = m.G1
	if e4 == 2 {
		goto bw
	}
	bD = 0
bx:
	if base.B2i32(e3 == 0)|base.B2i32(bD == 0) != 0 {
		goto by
	}
	bF = ad
bz:
	fd = m.G1
	if fd == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fn = m.G1
	if fn == 1 {
		o = ab
		p = aa
		q = i
		r = n
		s = 4
		goto a
	}
	af = bG
	goto S
bu:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 16
	eY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = eZ
	aE = e0
	aF = e1
	aG = e2
	goto bv
bB:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bE
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aG
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 16
	bG = 0
	goto k
bw:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bD = fa
	goto bx
by:
	bE = 0
	m.StepsLeft = b - 1
	fb = Fn8092(m, ad, aE, aF, aG, bE)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto bB
	}
	bF = fb
	goto bz
bA:
	bG = bF
	goto k
T:
	if af == 0 {
		G = i
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fp == 0 {
		G = i
		goto b
	}
	goto U
V:
	ag = 0
	fr = m.G1
	if fr == 2 {
		goto bC
	}
	ai = af
	aH = ag
	aI = ag
	aJ = ag
bD:
	fA = m.G1
	if fA == 2 {
		goto bE
	}
	aK = ag
bF:
	fH = m.G1
	if fH == 0 {
		goto bG
	}
	aj = ai
bH:
	fJ = m.G1
	bH = 0
	if base.B2i32(fJ == bH)|base.B2i32(aK == bH) != 0 {
		goto bI
	}
bJ:
	fL = m.G1
	if fL == 0 {
		goto bK
	}
	F = aj
bL:
	fM = m.G1
	if fM == 0 {
		goto bM
	}
	aL = aH
	aM = aI
	aN = aJ
bN:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(aK == 1) != 0 {
		goto bO
	}
	bK = F
bP:
	fT = m.G1
	if fT == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f3 = m.G1
	if f3 == 1 {
		o = af
		p = aa
		q = i
		r = n
		s = 5
		goto a
	}
	bR = bQ
	goto W
bC:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 16
	fv = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(ah)))
	fx = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = fw
	aH = fz
	aI = fx
	aJ = fy
	goto bD
m:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = bP
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bL
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bM
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 16
	bQ = 0
	goto l
bE:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	aK = fG
	goto bF
bG:
	if ai != 0 {
		F = ai
		goto bL
	}
	fI = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = fI
	goto bH
bI:
	bI = 0
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16845420, bI)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		bL = aj
		bM = aH
		bN = aI
		bO = aJ
		bP = bI
		goto m
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	fN = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	fO = Fn9840(m, F)
	a = m.M
	b = m.StepsLeft
	fP = *(*int32)(unsafe.Add(a, _consts[27]))
	aL = fO
	aM = fP
	aN = fN
	goto bN
bO:
	m.StepsLeft = b - 1
	fR = Fn7527(m, aN, F, aL, aM)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	fS = m.G1
	if fS == bJ {
		bL = F
		bM = aL
		bN = aM
		bO = aN
		bP = bJ
		goto m
	}
	bK = fR
	goto bP
bQ:
	bQ = bK
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn9849(m, f5)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	m.G0 = c + 32
	m.StepsLeft = b
	return G
}
func Fn3108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ao, ap, aq, ar, as, c, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, d, p, g, k, R, S, T, q, r, s, aD, aE, aF, aG, aH int32
	var aI, aJ, l, aK, U, h, K, aL, aM, aN, L, aO, N, t, aP, V int32
	var aQ, aR, aS, aT, aU, W, aV, aW, O, u, aX, aY, aZ, a0, a1, a2 int32
	var a3, P, a4, X, a5, a6, Q, a7, a8, Y, a9, Z, aa, ba, bb, bc int32
	var bd, be, bf, ab, bg, bh, bi, bj, bk, ac, bl, bm, ad, v, bn, w int32
	var n, bo, bp, ae, bq, af, br, x, bs, ag, ah, ai, y, z, aj, i int32
	var o, bt, bu, bv, ak, A, bw, B, bx, al, by, bz, bA, bB, bC, bD int32
	var bE, C, bF, am, bG, an, f, bH, D, E, F, G, H, I, J, bI int32
	var bJ, bK, bL, bM, bN, e, bO, bP, bQ int32
	_, _, _ = a8, bz, bC
	j = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	d = l0
	p = l1
	g = l2
	k = l3
	R = j
	S = j
	T = j
	q = j
	r = j
	s = j
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	l = j
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	h = S
	K = T
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	N = R
	t = K
l:
	aP = m.G1
	V = 0
	if base.B2i32(aP == V)|base.B2i32(l == V) != 0 {
		goto m
	}
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	w = N
	n = t
p:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	af = w
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	ag = af
	ah = h
	ai = q
	y = r
	z = s
t:
	aj = ag
	i = ah
	o = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = m.G1
	if bt == 0 {
		goto v
	}
	B = aj
w:
	bx = m.G1
	al = 0
	if z&base.B2i32(bx == al) == al {
		goto x
	}
y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	am = i
C:
	bG = m.G1
	if bG != 0 {
		goto D
	}
	an = g
E:
	f = an
a:
	bH = m.G1
	if bH == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 40
	as = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = at
	p = aC
	g = au
	k = av
	R = aw
	S = ax
	T = ay
	q = az
	r = aA
	s = aB
	goto f
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = J
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = I
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 40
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
	l = aJ
	goto h
i:
	U = 0
	h = U
	K = base.B2i32(g <= U)
	goto j
k:
	if K != 0 {
		f = h
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aM&32 != 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+20)))
	L = aN
H:
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	N = L
	t = aO
	goto l
G:
	L = d + 12
	goto H
m:
	aQ = m.G1
	if aQ == 2 {
		goto I
	}
	O = k
	u = t
J:
	aX = m.G1
	if aX == 2 {
		goto K
	}
	P = 0
L:
	a4 = m.G1
	X = 0
	if base.B2i32(a4 == X)|base.B2i32(P == X) != 0 {
		goto M
	}
	Q = u
N:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(P == 1) != 0 {
		goto O
	}
c:
	bj = m.G1
	if bj == 1 {
		D = N
		E = h
		F = t
		G = q
		H = r
		I = s
		J = 0
		goto b
	}
	goto n
I:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 8
	aU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	aW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	O = aV
	u = aW
	goto J
d:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aa
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = O
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
	goto c
K:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	P = a3
	goto L
M:
	m.StepsLeft = b - 1
	a5 = Fn3568(m, u)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		Z = u
		aa = 0
		goto d
	}
	Q = a5
	goto N
O:
	m.StepsLeft = b - 1
	a8 = Fn3597(m, O, Q)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a9 = m.G1
	if a9 == Y {
		Z = Q
		aa = Y
		goto d
	}
	goto c
o:
	ac = d + 12
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bl&32 != 0 {
		goto P
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ad = bm
Q:
	v = *(*int32)(unsafe.Add(a, uint32(ad)))
	if v == 0 {
		f = h
		goto a
	}
	if v&3 != 0 {
		f = h
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if bn&31 != 5 {
		f = h
		goto a
	}
	w = v
	n = ac
	goto p
P:
	ad = ac
	goto Q
q:
	m.StepsLeft = b - 1
	bp = Fn7633(m, k, w)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bq = m.G1
	if bq == ae {
		D = w
		E = h
		F = n
		G = q
		H = r
		I = s
		J = ae
		goto b
	}
	af = bp
	goto r
s:
	x = 1
	bs = base.B2i32(g == x)
	if g == x {
		f = x
		goto a
	}
	ag = bs
	ah = x
	ai = 4
	y = d + 20
	z = base.B2i32(p == 2)
	goto t
v:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bu&32 != 0 {
		goto R
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = bv
S:
	A = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	if A == 0 {
		f = i
		goto a
	}
	if A&3 != 0 {
		f = i
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if bw&31 != 5 {
		f = i
		goto a
	}
	B = A
	goto w
R:
	ak = n
	goto S
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
U:
	goto y
T:
	m.StepsLeft = b - 1
	bz = Fn7633(m, k, p)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		D = B
		E = i
		F = n
		G = o
		H = y
		I = z
		J = 2
		goto b
	}
	goto U
z:
	m.StepsLeft = b - 1
	bC = Fn7633(m, k, B)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		D = B
		E = i
		F = n
		G = o
		H = y
		I = z
		J = 3
		goto b
	}
	goto A
B:
	C = i + 1
	bF = base.B2i32(C != g)
	if C != g {
		aj = bF
		i = C
		o = o + 4
		goto u
	}
	am = C
	goto C
D:
	an = am
	goto E
F:
	m.StepsLeft = b
	return f
}
func Fn3164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ba, bb, bc, bd, be, c, bf, bg, bh, bi, bj, bk, bl, bm, i int32
	var p, j, u, v, aA, aB, w, bn, bo, bp, bq, br, bs, bt, q, bu int32
	var aC, r, x, bv, bw, Y, bx, aD, Z, aE, by, bz, aF, aG, aH, k int32
	var e, s, f, g, aI, aJ, bA, aK, aa, l, bB, bC, bD, aL, ab, y int32
	var aM, z, ac, A, bE, aN, ad, bF, bG, bH, bI, bJ, B, bK, bL, bM int32
	var bN, C, ae, af, ag, bO, bP, bQ, bR, bS, bT, bU, bV, aO, aP, bW int32
	var bX, aQ, bY, bZ, b0, b1, b2, b3, b4, D, b5, b6, b7, aR, b8, ah int32
	var b9, E, F, G, ca, cb, H, I, t, cc, cd, aS, ce, J, cf, aT int32
	var aU, ai, aj, K, ak, cg, L, al, am, an, ao, ap, aq, ch, aV, ci int32
	var cj, N, ar, aW, aX, aY, aZ, a0, ck, cl, as, a1, cm, a2, cn, co int32
	var O, cp, a3, at, cq, au, cr, cs, ct, cu, cv, n, cw, cx, cy, cz int32
	var cA, cB, P, av, aw, ax, ay, a4, cC, cD, cE, cF, cG, cH, cI, a5 int32
	var cJ, cK, az, cL, a6, cM, cN, a7, cO, cP, cQ, cR, cS, cT, cU, o int32
	var cV, cW, cX, a8, cY, a9, cZ, Q, R, S, T, U, V, W, X, c0 int32
	var c1, c2, c3, c4, c5, d, c6, c7, c8 int32
	h = 0
	ba = m.G1
	if ba == 2 {
		goto f
	}
	i = l0
	p = l1
	j = l2
	u = h
	v = h
	aA = h
	aB = h
	w = h
g:
	bn = m.G1
	if bn == 2 {
		goto h
	}
	q = h
i:
	bu = m.G1
	if bu == 0 {
		goto j
	}
	r = aA
	x = aB
k:
	bv = m.G1
	if bv == 0 {
		goto l
	}
	aG = i
	aH = p
	k = r
	e = x
	s = w
m:
	f = aG
	g = aH
	aI = u
	aJ = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto o
	}
	aa = aI
	l = aJ
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	z = f
	ac = aa
	A = l
r:
	bE = m.G1
	aN = 0
	if base.B2i32(bE == aN)|base.B2i32(q == aN) != 0 {
		goto s
	}
	ah = ac
t:
	b9 = m.G1
	if b9 == 0 {
		ai = z
		aj = g
		K = ah
		ak = A
		goto b
	}
	E = z
	F = ah
	G = A
c:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	H = E
	I = g
	t = F
v:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
	J = G
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	aU = J
z:
	ai = H
	aj = I
	K = t
	ak = aU
b:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	L = ai
	al = aj
	am = K
	an = ak
	ao = k
	ap = e
	aq = s
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(q == 2) != 0 {
		goto C
	}
D:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	N = L
	ar = al
	aW = am
	aX = an
	aY = ao
	aZ = ap
	a0 = aq
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	at = aW
H:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(q == 3) != 0 {
		goto I
	}
	a9 = N
J:
	cZ = m.G1
	if cZ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 32
	be = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = bf
	p = bm
	j = bg
	u = bh
	v = bj
	aA = bi
	aB = bk
	w = bl
	goto g
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = X
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = W
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 32
	m.StepsLeft = b
	return 0
h:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	q = bt
	goto i
j:
	aC = 2
	r = base.B2i32(uint32(aC) <= uint32(i))
	x = aC
	goto k
l:
	if r != 0 {
		L = i
		al = p
		am = u
		an = v
		ao = r
		ap = x
		aq = w
		goto B
	}
	if i != 0 {
		goto L
	}
	Y = x
M:
	bx = m.G0
	aD = 16
	Z = bx - aD
	m.G0 = Z
	aE = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aE
	by = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bz = Fn8588(m, by)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aD
	if base.B2i32(bz != 0) == 0 {
		N = i
		ar = p
		aW = u
		aX = v
		aY = r
		aZ = Y
		a0 = w
		goto F
	}
	aF = 0
	aG = aF
	aH = aF
	k = j + 12
	e = Y
	s = j + 20
	goto m
L:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = bw
	goto M
o:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = aK & 8192
	l = aK
	goto p
q:
	if aa == 0 {
		goto N
	}
	aL = base.B2i32(uint32(f) < uint32(int32(uint32(l)>>15)&127))
	if uint32(f) < uint32(int32(uint32(l)>>15)&127) {
		E = f
		F = k
		G = aL
		goto c
	}
	ab = aL
O:
	y = 2
	aM = base.B2i32(e == y)
	if e == y {
		ai = aM
		aj = g
		K = y
		ak = ab
		goto b
	}
	z = aM
	ac = y
	A = ab
	goto r
N:
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if bC <= f {
		ab = l
		goto O
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	E = f
	F = bD
	G = l
	goto c
s:
	ad = 0
	bF = m.G1
	if bF == 2 {
		goto P
	}
	C = e
	ae = 3569
	af = ad
	ag = ad
Q:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto R
	}
	aO = ad
S:
	if base.B2i32(bO == 0)|base.B2i32(aO == 0) != 0 {
		goto T
	}
	aQ = C
U:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		Q = z
		R = g
		S = ac
		T = A
		U = k
		V = e
		W = s
		X = 0
		goto a
	}
	ah = aR
	goto t
P:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bK
	ae = bL
	af = bM
	ag = bN
	goto Q
W:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	aR = 0
	goto d
R:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aO = bV
	goto S
T:
	aP = 1
	m.StepsLeft = b - 1
	bW = Fn8649(m, C, ae, af, ag, aP)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aP {
		goto W
	}
	aQ = bW
	goto U
V:
	aR = aQ
	goto d
u:
	cb = *(*int32)(unsafe.Add(a, uint32(g+F)))
	H = E + 1
	I = g + 4
	t = cb
	goto v
w:
	m.StepsLeft = b - 1
	cd = Fn8777(m, t)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ce = m.G1
	if ce == aS {
		Q = H
		R = I
		S = t
		T = G
		U = k
		V = e
		W = s
		X = aS
		goto a
	}
	J = cd
	goto x
y:
	aT = base.B2i32(J&-3 == 0)
	if J&-3 == 0 {
		f = H
		g = I
		aI = t
		aJ = aT
		goto n
	}
	aU = aT
	goto z
A:
	m.StepsLeft = b
	return K
C:
	aV = 1
	m.StepsLeft = b - 1
	Fn8601(m, L, 0, aV)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == aV {
		Q = L
		R = al
		S = am
		T = an
		U = ao
		V = ap
		W = aq
		X = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cl = m.G0
	as = cl - 16
	m.G0 = as
	a1 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = a1
	cm = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	m.StepsLeft = b - 1
	a2 = Fn8605(m, cm)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto X
	}
	O = 0
Y:
	m.G0 = as + 16
	if O&1 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	cp = Fn7945(m, O)
	a = m.M
	b = m.StepsLeft
	a3 = cp
aa:
	at = a3
	goto H
X:
	cn = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+32)))
	O = co
	goto Y
Z:
	a3 = O<<8 | 14
	goto aa
I:
	au = 0
	cr = m.G1
	if cr == 2 {
		goto ab
	}
	P = j
	av = at
	aw = N
	ax = ar
	ay = au
	a4 = au
ac:
	cC = m.G1
	if cC == 2 {
		goto ad
	}
	a5 = au
ae:
	cJ = m.G1
	if cJ == 0 {
		goto af
	}
	az = a4
ag:
	cL = m.G1
	a6 = 0
	if base.B2i32(cL == a6)|base.B2i32(a5 == a6) != 0 {
		goto ah
	}
	a7 = P
ai:
	cO = m.G1
	if cO == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cY = m.G1
	if cY == 1 {
		Q = N
		R = ar
		S = at
		T = aX
		U = aY
		V = aZ
		W = a0
		X = 3
		goto a
	}
	a9 = a8
	goto J
ab:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(n)+20))
	P = cw
	av = cx
	aw = cy
	ax = cz
	ay = cA
	a4 = cB
	goto ac
ak:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = az
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	a8 = 0
	goto e
ad:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a5 = cI
	goto ae
af:
	m.StepsLeft = b - 1
	cK = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	az = cK
	goto ag
ah:
	m.StepsLeft = b - 1
	cM = Fn3843(m, P, av, aw, ax, ay, az)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ak
	}
	a7 = cM
	goto ai
aj:
	a8 = a7
	goto e
K:
	m.StepsLeft = b
	return a9
}
func Fn3175(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aB, aC, aD, aE, aF, j, aG, aH, aI, aJ, aK, aL, y, ac, S int32
	var d, e, f, aM, aN, aO, aP, aQ, aR, aS, h, aT, aU, ad, T, ae int32
	var aV, aW, C, aX, aY, U, af, aZ, ag, a0, a1, D, ah, ai, aj, a2 int32
	var ak, al, V, E, a3, am, F, a4, a5, a6, a7, a8, k, a9, ba, bb int32
	var bc, bd, be, G, W, X, Y, Z, an, bf, bg, bh, bi, bj, bk, bl int32
	var ao, bm, bn, aa, bo, ap, bp, bq, aq, br, bs, bt, bu, bv, bw, bx int32
	var l, by, bz, bA, ar, bB, ab, bC, c, as, H, bD, n, bE, I, z int32
	var J, bF, at, bG, au, bH, bI, bJ, bK, av, o, aw, ax, A, g, ay int32
	var p, bL, az, bM, bN, aA, bO, K, bP, bQ, bR, B, bS, bT, bU, L int32
	var N, O, P, Q, bV, bW, bX, R, bY, q, r, s, t, u, v, w int32
	var bZ, b0, b1, b2, b3, b4, x, b5, b6, b7 int32
	i = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	y = l0
	ac = i
	S = i
	d = i
	e = i
	f = i
f:
	aM = m.G1
	if aM == 2 {
		goto g
	}
	h = i
h:
	aT = m.G1
	if aT == 0 {
		goto i
	}
	C = ac
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	V = C
	E = S
l:
	a3 = m.G1
	am = 0
	if base.B2i32(a3 == am)|base.B2i32(h == am) != 0 {
		goto m
	}
	ab = y
n:
	bC = m.G1
	if bC == 0 {
		R = ab
		goto b
	}
	c = ab
	as = V
	H = E
o:
	bD = m.G1
	if bD != 0 {
		goto p
	}
	n = base.B2i32(c == 0)
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	z = n
	J = H
s:
	bF = m.G1
	if z != 0 {
		goto t
	}
	at = 1
u:
	if at != 0 {
		goto v
	}
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	o = z
	aw = J
	ax = e
	A = f
A:
	g = aw
	ay = d
	p = ax
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL == 0 {
		goto C
	}
	K = ay
D:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	B = K
F:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	bU = m.G1
	if bU == 0 {
		goto I
	}
	L = o
	N = g
	O = B
	P = p
	Q = A
c:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 5) != 0 {
		goto J
	}
K:
	bX = m.G1
	if bX == 0 {
		goto L
	}
	R = c
b:
	bY = m.G1
	if bY == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = aG
	ac = aH
	S = aI
	d = aL
	e = aJ
	f = aK
	goto f
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = w
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
	m.StepsLeft = b
	return 0
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	h = aS
	goto h
i:
	aU = m.G0
	ad = 16
	T = aU - ad
	m.G0 = T
	ae = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ae
	aV = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	aW = Fn8588(m, aV)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + ad
	C = base.B2i32(aW != 0)
	goto j
k:
	if C != 0 {
		c = y
		as = C
		H = S
		goto o
	}
	aY = m.G0
	U = aY - 16
	m.G0 = U
	af = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = af
	aZ = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	ag = Fn8605(m, aZ)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto N
	}
	D = 0
O:
	m.G0 = U + 16
	ah = 0
	ai = base.B2i32(D&1 == ah)
	if ai == ah {
		goto P
	}
	m.StepsLeft = b - 1
	a2 = Fn7945(m, D)
	a = m.M
	b = m.StepsLeft
	ak = ai
	al = a2
Q:
	V = ak
	E = al
	goto l
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	D = a1
	goto O
P:
	aj = D << 8
	ak = aj
	al = aj | 14
	goto Q
m:
	F = 0
	a4 = m.G1
	if a4 == 2 {
		goto R
	}
	G = y
	W = E
	X = F
	Y = F
	Z = 1637
	an = F
S:
	bf = m.G1
	if bf == 2 {
		goto T
	}
	ao = F
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	aa = an
W:
	bo = m.G1
	ap = 0
	if base.B2i32(bo == ap)|base.B2i32(ao == ap) != 0 {
		goto X
	}
	aq = G
Y:
	br = m.G1
	if br == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = m.G1
	if bB == 1 {
		q = y
		r = V
		s = E
		t = d
		u = e
		v = f
		w = 0
		goto a
	}
	ab = ar
	goto n
R:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(k)+20))
	G = a9
	W = ba
	X = bb
	Y = bc
	Z = bd
	an = be
	goto S
aa:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aa
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	ar = 0
	goto d
T:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ao = bl
	goto U
V:
	m.StepsLeft = b - 1
	bn = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	aa = bn
	goto W
X:
	m.StepsLeft = b - 1
	bp = Fn3843(m, G, W, X, Y, Z, aa)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto aa
	}
	aq = bp
	goto Y
Z:
	ar = aq
	goto d
p:
	n = as
	goto q
r:
	if n != 0 {
		L = n
		N = H
		O = d
		P = e
		Q = f
		goto c
	}
	if c&3 != 0 {
		L = n
		N = H
		O = d
		P = e
		Q = f
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&2048 != 0 {
		L = n
		N = I
		O = d
		P = e
		Q = f
		goto c
	}
	z = base.B2i32(I&16415 != 16389)
	J = I
	goto s
t:
	at = bF
	goto u
v:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 1) != 0 {
		goto ab
	}
ac:
	goto w
ab:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	au = 1
	bH = m.G1
	if bH == au {
		q = c
		r = z
		s = J
		t = d
		u = e
		v = f
		w = au
		goto a
	}
	goto ac
x:
	m.StepsLeft = b - 1
	Fn3058(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		q = c
		r = z
		s = J
		t = d
		u = e
		v = f
		w = 2
		goto a
	}
	goto y
z:
	av = 0
	o = c + 12
	aw = av
	ax = av
	A = c + 20
	goto A
C:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&8192 == 0 {
		goto ad
	}
	if uint32(int32(uint32(az)>>15)&127) <= uint32(g) {
		R = c
		goto b
	}
	aA = o
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(aA+p)))
	K = bO
	goto D
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if bM <= g {
		R = c
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	aA = bN
	goto ae
E:
	m.StepsLeft = b - 1
	bQ = Fn8777(m, K)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		q = c
		r = o
		s = g
		t = K
		u = p
		v = A
		w = 3
		goto a
	}
	B = bQ
	goto F
G:
	m.StepsLeft = b - 1
	Fn3075(m, c, g, B)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = c
		r = o
		s = g
		t = B
		u = p
		v = A
		w = 4
		goto a
	}
	goto H
I:
	g = g + 1
	ay = B
	p = p + 4
	goto B
J:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		q = c
		r = L
		s = N
		t = O
		u = P
		v = Q
		w = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b
	return R
}
func Fn3224(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ao, ap, aq, ar, as, h, at, au, av, aw, ax, ay, l, O, P int32
	var Q, R, S, az, aA, aB, aC, aD, aE, aF, n, aG, aH, T, E, F int32
	var aI, G, aJ, U, d, b, f, i, e, j, V, aK, o, aL, W, H int32
	var aM, X, aN, aO, Y, aP, aQ, p, aR, aS, q, Z, aa, ab, r, s int32
	var ac, I, ad, ae, af, t, u, v, aT, w, x, y, aU, aV, aW, ag int32
	var J, ah, aX, ai, aY, aZ, a0, a1, a2, aj, a3, a4, K, ak, a5, a6 int32
	var a7, a8, a9, ba, bb, al, bc, bd, z, be, L, N, bf, am, bg, bh int32
	var bi, bj, bk, bl, bm, bn, an, bo, bp, bq, br, bs, A, B, C, D int32
	var bt, bu, bv, bw, bx, by, k, bz, bA, bB int32
	g = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	l = l0
	O = g
	P = g
	Q = g
	R = g
	S = g
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	n = g
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	d = l
	b = O
	f = P
	i = Q
	e = R
	j = S
	V = g
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	o = f
k:
	aL = m.G1
	if o != 0 {
		goto l
	}
	W = 1
m:
	H = 0
	aM = m.G1
	if base.B2i32(aM == H)|base.B2i32(n == H) != 0 {
		goto n
	}
	X = H
o:
	if X != 0 {
		goto p
	}
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	ad = d
	ae = o
	af = e
u:
	t = ad
	u = ae
	v = af
b:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	w = t
	x = u
	y = v
c:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	ag = w
	J = x
	ah = y
z:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+20))
	l = at
	O = au
	P = av
	Q = ay
	R = aw
	S = ax
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = D
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = i
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	m.StepsLeft = c
	return 0
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	n = aF
	goto g
h:
	aH = m.G0
	T = aH - 16
	m.G0 = T
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F&8192 != 0 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E+12)))
	G = aI
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	U = *(*int32)(unsafe.Add(a, uint32(l+8)))
	d = U
	b = E
	f = F
	i = aJ
	e = G
	j = T
	V = base.B2i32(G <= U)
	goto i
D:
	G = int32(uint32(F)>>15) & 127
	goto E
j:
	if V != 0 {
		t = d
		u = f
		v = e
		goto b
	}
	if i <= d {
		t = d
		u = f
		v = e
		goto b
	}
	if b == 0 {
		w = d
		x = f
		y = e
		goto c
	}
	if f&2048|b&3 != 0 {
		w = d
		x = f
		y = e
		goto c
	}
	o = base.B2i32(f&16415 != 16389)
	goto k
l:
	W = aL
	goto m
n:
	X = W
	goto o
p:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		A = d
		B = o
		C = e
		D = 0
		goto a
	}
	goto q
r:
	m.StepsLeft = c - 1
	Fn3058(m, b)
	a = m.M
	c = m.StepsLeft
	Y = 1
	aP = m.G1
	if aP == Y {
		A = d
		B = o
		C = e
		D = Y
		goto a
	}
	goto s
t:
	if i < e {
		goto F
	}
	ab = 0
G:
	r = d + ab
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = 0
	I = base.B2i32(s&8192 == ac)
	if I == ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = r
	ad = r
	ae = I
	af = s
	goto u
F:
	p = e - i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aR&32 != 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+20)))
	q = aS
J:
	if 1073741824 <= uint32(p) {
		ag = d
		J = p
		ah = q
		goto z
	}
	Z = p << 2
	if Z != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	ab = p
	goto G
I:
	q = b + 12
	goto J
K:
	aa = 2
	base.MemoryCopy(m, d<<(uint(aa)%32)+q, i<<(uint(aa)%32)+q, Z)
	goto L
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = s&-4161537 | r<<15
	t = r
	u = I
	v = s
	goto b
v:
	m.G0 = j + 16
	m.StepsLeft = c
	return b
w:
	m.StepsLeft = c - 1
	Fn4103(m, b)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		A = w
		B = x
		C = y
		D = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ai = 0
	aY = m.G1
	if aY == 2 {
		goto M
	}
	K = 4
	ak = ai
N:
	a5 = m.G1
	if a5 == 2 {
		goto O
	}
	al = ai
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
	L = K
	N = ak
R:
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(al == am) != 0 {
		goto S
	}
T:
	bh = m.G1
	if bh == 0 {
		goto U
	}
V:
	br = m.G1
	if br == 1 {
		A = ag
		B = J
		C = ah
		D = 3
		goto a
	}
	goto B
M:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	K = a3
	ak = a4
	goto N
W:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(an))) = L
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = N
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	goto V
O:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	al = bb
	goto P
Q:
	bd = m.G0
	z = bd - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = J
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	L = be
	N = z
	goto R
S:
	m.StepsLeft = c - 1
	Fn3993(m, L, 16959708, N)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, af, ag, ah, ai, aj, c, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, g, h, s, t, u, L, N, O, v, w, P, x, aw int32
	var ax, ay, az, aA, aB, aC, n, aD, aE, Q, aF, i, y, o, z, aG int32
	var R, aH, aI, e, aJ, l, S, p, T, j, U, q, aK, aL, aM, V int32
	var aN, A, aO, aP, W, k, r, aQ, aR, X, aS, aT, Y, Z, aa, B int32
	var ab, ac, ad, aU, C, ae, aV, aW, aX, aY, aZ, D, E, F, G, H int32
	var I, J, K, a0, a1, a2, a3, a4, a5, d, a6, a7, a8 int32
	_ = aW
	f = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	g = l0
	h = l1
	s = l2
	t = f
	u = f
	L = f
	N = f
	O = f
	v = f
	w = f
	P = f
	x = f
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	n = f
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	i = L
	y = N
	o = O
	z = P
h:
	aG = m.G1
	R = 0
	if base.B2i32(aG == R)|base.B2i32(n == R) != 0 {
		goto i
	}
	e = u
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	l = o
	S = w
	p = x
l:
	T = t
	j = y
	U = v
	q = S
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = m.G1
	if aK == 0 {
		goto n
	}
	k = T
	r = U
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
q:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
a:
	aT = m.G1
	if aT == 0 {
		goto s
	}
	ab = j
	ac = r
	ad = q
t:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	ae = k
v:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 48
	aj = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	as = *(*int32)(unsafe.Add(a, uint32(c)+36))
	at = *(*int32)(unsafe.Add(a, uint32(c)+40))
	au = *(*int32)(unsafe.Add(a, uint32(c)+44))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = ak
	h = av
	s = al
	t = am
	u = an
	L = ao
	N = aq
	O = ar
	v = ap
	w = as
	P = at
	x = au
	goto d
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = K
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = J
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 48
	m.StepsLeft = b
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	n = aC
	goto f
g:
	aE = m.G0
	Q = aE - 16
	m.G0 = Q
	aF = *(*int32)(unsafe.Add(a, _consts[65]))
	i = Q
	y = 0
	o = aF
	z = g + 12
	goto h
i:
	m.StepsLeft = b - 1
	aH = Fn3063(m, o, h)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		D = t
		E = u
		F = y
		G = o
		H = v
		I = w
		J = x
		K = 0
		goto b
	}
	e = aH
	goto j
k:
	l = e + 12
	S = h
	p = g + 20
	goto l
n:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aL&32 != 0 {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	V = aM
A:
	aN = *(*int32)(unsafe.Add(a, uint32(s+j)))
	A = *(*int32)(unsafe.Add(a, uint32(V+aN<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aO&32 != 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+20)))
	W = aP
C:
	*(*int32)(unsafe.Add(a, uint32(W+j))) = A
	k = A
	r = base.B2i32(A == 0)
	goto o
z:
	V = z
	goto A
B:
	W = l
	goto C
p:
	if r != 0 {
		goto a
	}
	if k&3 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn4467(m, e, k)
	a = m.M
	b = m.StepsLeft
	X = 1
	aS = m.G1
	if aS == X {
		D = k
		E = e
		F = j
		G = l
		H = r
		I = q
		J = p
		K = X
		goto b
	}
	goto a
s:
	Y = i + 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = j + 4
	B = q - 1
	if B != 0 {
		T = k
		j = aa
		U = Z
		q = B
		goto m
	}
	ab = aa
	ac = Z
	ad = B
	goto t
u:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C&8192 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h
E:
	ae = C
	goto v
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = C&-4161537 | h<<15
	goto E
w:
	m.StepsLeft = b - 1
	aW = Fn8777(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		D = ae
		E = e
		F = ab
		G = l
		H = ac
		I = ad
		J = p
		K = 2
		goto b
	}
	goto x
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.G0 = i + 16
	m.StepsLeft = b
	return base.B2i32(aZ == 0)
}
func Fn3252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bn, bo, bp, bq, br, i, bs, bt, bu, bv, bw, bx, j, c, k int32
	var aw, ax, Y, by, bz, bA, bB, bC, bD, bE, s, bF, bG, ay, x, t int32
	var bH, Z, aa, bI, az, ab, aA, y, l, bJ, aB, ac, bK, bL, bM, bN int32
	var bO, n, bP, bQ, bR, bS, bT, bU, ad, z, A, B, aC, aD, bV, bW int32
	var bX, bY, bZ, b0, b1, ae, b2, b3, af, aE, b4, b5, b6, C, D, ag int32
	var b7, aF, aG, b8, b9, d, ca, cb, aH, E, F, ah, cc, aI, aJ, aK int32
	var cd, aL, aM, aN, aO, ce, aP, cf, cg, aQ, aR, aS, aT, ch, ci, cj int32
	var ck, cl, cm, o, cn, co, cp, aU, cq, e, cr, G, aV, H, aW, u int32
	var ai, v, cs, aX, I, ct, aj, cu, cv, cw, cx, cy, p, cz, cA, cB int32
	var cC, cD, cE, ak, J, K, L, aY, aZ, cF, cG, cH, cI, cJ, cK, cL int32
	var al, cM, cN, am, a0, cO, cP, cQ, N, O, an, cR, a1, a2, cS, cT int32
	var f, cU, cV, a3, P, Q, ao, cW, a4, a5, a6, cX, a7, a8, a9, ba int32
	var cY, bb, cZ, c0, bc, bd, be, bf, c1, c2, c3, c4, c5, c6, q, c7 int32
	var c8, c9, bg, bh, da, h, db, bi, dc, bj, bk, ap, R, dd, de, df int32
	var aq, dg, bl, bm, g, ar, as, at, au, dh, av, di, dj, dk, dl, dm int32
	var S, T, U, V, W, X, dn, do, dp, dq, dr, ds, r, dt, du, dv int32
	w = 0
	bn = m.G1
	if bn == 2 {
		goto k
	}
	j = l0
	c = l1
	k = l2
	aw = w
	ax = w
	Y = w
l:
	by = m.G1
	if by == 2 {
		goto m
	}
	s = w
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	x = aw
	t = ax
p:
	bH = m.G1
	if bH == 0 {
		goto q
	}
	y = x
	l = Y
r:
	bJ = m.G1
	aB = 0
	if base.B2i32(bJ == aB)|base.B2i32(s == aB) != 0 {
		goto s
	}
	e = j
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	u = e
	ai = y
	v = l
e:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	I = ai
w:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(s == 1) != 0 {
		goto x
	}
	h = u
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	ap = k
	R = I
A:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(s == 2) != 0 {
		goto B
	}
	aq = ap
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	bm = c
E:
	g = h
	ar = bm
	as = aq
	at = R
	au = v
f:
	dh = m.G1
	if dh != 0 {
		goto F
	}
	av = base.B2i32(g == 0)
G:
	di = m.G1
	if di == 0 {
		goto H
	}
I:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(s == 3) != 0 {
		goto J
	}
a:
	dm = m.G1
	if dm == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 24
	br = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = bs
	c = bx
	k = bt
	aw = bu
	ax = bv
	Y = bw
	goto l
b:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = X
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = W
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 24
	m.StepsLeft = b
	return 0
m:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	s = bE
	goto n
o:
	bG = m.G0
	ay = bG - 16
	m.G0 = ay
	x = base.B2i32(511 < uint32(c))
	t = ay
	goto p
q:
	if x != 0 {
		u = j
		ai = x
		v = Y
		goto e
	}
	Z = c << 2
	aa = 8
	bI = base.B2i32(uint32(aa) < uint32(Z))
	if uint32(aa) < uint32(Z) {
		goto L
	}
	az = aa
M:
	ab = az + 12
	if base.B2i32(uint32(ab) < 513) == 0 {
		u = j
		ai = ab
		v = bI
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aA
	y = ab
	l = aA
	goto r
L:
	az = Z
	goto M
s:
	ac = 0
	bK = m.G1
	if bK == 2 {
		goto N
	}
	ad = l
	z = j
	A = 16394
	B = y
	aC = ac
	aD = ac
O:
	bV = m.G1
	if bV == 2 {
		goto P
	}
	ae = ac
Q:
	b2 = m.G1
	if b2 == 0 {
		goto R
	}
	C = ad
	D = aC
	ag = aD
S:
	b7 = m.G1
	aF = 0
	if base.B2i32(b7 == aF)|base.B2i32(ae == aF) != 0 {
		goto T
	}
	d = C
U:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto V
	}
	aH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if d&3 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E&31 != 26 {
		goto c
	}
	if E&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E & -131078
	aJ = E
	aK = aH
W:
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	aL = aJ
	aM = aK
	aN = base.B2i32(cd&64 == 0)
X:
	if aN != 0 {
		goto Y
	}
	aO = 1
Z:
	if aO != 0 {
		goto aa
	}
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cq = m.G1
	if cq == 1 {
		S = j
		T = c
		U = k
		V = y
		W = l
		X = 0
		goto b
	}
	e = aU
	goto t
N:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 24
	bO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = bP
	z = bU
	A = bQ
	B = bR
	aC = bS
	aD = bT
	goto O
h:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aT
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ag
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	aU = 0
	goto g
P:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ae = b1
	goto Q
R:
	b3 = m.G0
	af = b3 - 16
	m.G0 = af
	aE = 12
	b4 = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+aE)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+328)))
	C = b6
	D = af
	ag = af + aE
	goto S
T:
	aG = 1
	m.StepsLeft = b - 1
	b8 = Fn4460(m, C, z, A, aG, B, ag)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aG {
		aQ = C
		aR = A
		aS = B
		aT = 0
		goto h
	}
	d = b8
	goto U
V:
	aL = A
	aM = B
	aN = z
	goto X
c:
	F = int32(uint32(aH-12) >> 2)
	ah = 127
	cc = base.B2i32(uint32(F) < uint32(ah))
	if uint32(F) < uint32(ah) {
		goto ad
	}
	aI = ah
ae:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aI<<19 | 1610612736
	aJ = cc
	aK = F
	goto W
ad:
	aI = F
	goto ae
Y:
	aO = ca
	goto Z
aa:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(ae == 1) != 0 {
		goto af
	}
ag:
	goto ab
af:
	m.StepsLeft = b - 1
	Fn4461(m, d)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cf = m.G1
	if cf == aP {
		aQ = d
		aR = aL
		aS = aM
		aT = aP
		goto h
	}
	goto ag
ac:
	m.G0 = D + 16
	aU = d
	goto g
u:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto ah
	}
	aV = 0
ai:
	H = G&-8193 | aV
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if G&16384 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	g = e
	ar = c
	as = H
	at = G
	au = l
	goto f
ah:
	aV = 8192
	goto ai
aj:
	aW = H&-16744449 | c<<15
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	g = e
	ar = aW
	as = H
	at = G
	au = l
	goto f
v:
	aX = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aX
	I = aX
	goto w
x:
	aj = 0
	cu = m.G1
	if cu == 2 {
		goto ak
	}
	ak = I
	J = u
	K = 10
	L = 20
	aY = aj
	aZ = aj
al:
	cF = m.G1
	if cF == 2 {
		goto am
	}
	al = aj
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	N = ak
	O = aY
	an = aZ
ap:
	cR = m.G1
	a1 = 0
	if base.B2i32(cR == a1)|base.B2i32(al == a1) != 0 {
		goto aq
	}
	f = N
ar:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto as
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if f&3 != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P&31 != 26 {
		goto d
	}
	if P&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P & -131078
	a5 = P
	a6 = a3
at:
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	a7 = a5
	a8 = a6
	a9 = base.B2i32(cX&64 == 0)
au:
	if a9 != 0 {
		goto av
	}
	ba = 1
aw:
	if ba != 0 {
		goto ax
	}
ay:
	c0 = m.G1
	if c0 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = 1
	da = m.G1
	if da == bh {
		S = u
		T = c
		U = k
		V = I
		W = v
		X = bh
		goto b
	}
	h = bg
	goto y
ak:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 24
	cy = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = cz
	J = cE
	K = cA
	L = cB
	aY = cC
	aZ = cD
	goto al
j:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bf
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = an
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 24
	bg = 0
	goto i
am:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	al = cL
	goto an
ao:
	cN = m.G0
	am = cN - 16
	m.G0 = am
	a0 = 12
	cO = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+a0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+328)))
	N = cQ
	O = am
	an = am + a0
	goto ap
aq:
	a2 = 1
	m.StepsLeft = b - 1
	cS = Fn4460(m, N, J, K, a2, L, an)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == a2 {
		bc = N
		bd = K
		be = L
		bf = 0
		goto j
	}
	f = cS
	goto ar
as:
	a7 = K
	a8 = L
	a9 = J
	goto au
d:
	Q = int32(uint32(a3-12) >> 2)
	ao = 127
	cW = base.B2i32(uint32(Q) < uint32(ao))
	if uint32(Q) < uint32(ao) {
		goto aA
	}
	a4 = ao
aB:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = a4<<19 | 1610612736
	a5 = cW
	a6 = Q
	goto at
aA:
	a4 = Q
	goto aB
av:
	ba = cU
	goto aw
ax:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(al == 1) != 0 {
		goto aC
	}
aD:
	goto ay
aC:
	m.StepsLeft = b - 1
	Fn4461(m, f)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cZ = m.G1
	if cZ == bb {
		bc = f
		bd = a7
		be = a8
		bf = bb
		goto j
	}
	goto aD
az:
	m.G0 = O + 16
	bg = f
	goto i
z:
	bi = h + 12
	*(*int64)(unsafe.Add(a, uint32(bi))) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	if k != 0 {
		goto aE
	}
	bj = 0
aF:
	bk = dc&-8193 | bj
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	ap = bk
	R = bi
	goto A
aE:
	bj = 8192
	goto aF
B:
	m.StepsLeft = b - 1
	de = Fn4537(m, c, 4)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		S = h
		T = c
		U = ap
		V = R
		W = v
		X = 2
		goto b
	}
	aq = de
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	bl = h + 16
	*(*int32)(unsafe.Add(a, uint32(bl))) = aq
	bm = bl
	goto E
F:
	av = ar
	goto G
H:
	if av != 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dj&8 != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn8431(m, g)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		S = g
		T = av
		U = as
		V = at
		W = au
		X = 3
		goto b
	}
	goto a
K:
	m.G0 = t + 16
	m.StepsLeft = b
	return g
}
func Fn3401(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a8, a9, ba, bb, bc, F, bd, be, bf, i, ag, ah, bg, bh, bi int32
	var bj, bk, bl, bm, G, bn, bo, H, bp, bq, I, J, ai, aj, br, bs int32
	var bt, bu, K, ak, al, bv, bw, am, bx, k, L, by, an, bz, bA, bB int32
	var bC, bD, ao, bE, bF, e, ap, bG, bH, bI, bJ, bK, bL, bM, l, bN int32
	var bO, n, bP, aq, bQ, ar, o, bR, bS, bT, bU, bV, p, bW, bX, bY int32
	var bZ, q, as, at, au, b0, b1, b2, b3, b4, b5, b6, N, b7, b8, O int32
	var r, s, P, b9, av, ca, cb, t, cc, cd, aw, ax, ce, cf, ay, cg int32
	var az, aA, ch, aB, aC, ci, cj, ck, cl, cm, cn, u, co, cp, cq, aD int32
	var cr, Q, cs, R, ct, aE, c, v, cu, cv, cw, w, cx, cy, cz, cA int32
	var cB, x, cC, cD, cE, cF, y, aF, aG, aH, cG, cH, cI, cJ, cK, cL int32
	var cM, S, cN, cO, T, z, A, U, cP, aI, cQ, cR, B, cS, cT, aJ int32
	var aK, cU, cV, aL, cW, aM, aN, cX, aO, aP, cY, cZ, c0, c1, c2, c3 int32
	var C, c4, c5, c6, aQ, aR, c7, V, c8, f, c9, W, da, db, dc, dd int32
	var de, X, df, dg, dh, d, aS, aT, di, dj, dk, dl, dm, dn, do, Y int32
	var dp, dq, aU, aV, j, dr, D, g, ds, aW, dt, du, Z, dv, dw, dx int32
	var aX, dy, aY, dz, aZ, a0, dA, dB, dC, dD, dE, dF, aa, dG, dH, dI int32
	var a1, dJ, a2, dK, ab, ac, ad, dL, dM, dN, dO, dP, dQ, a3, dR, dS int32
	var dT, E, dU, ae, dV, dW, a4, dX, dY, a5, a6, dZ, d0, d1, d2, d3 int32
	var d4, af, d5, d6, d7 int32
	var a7, d8 int64
	h = 0
	a8 = m.G1
	if a8 == 2 {
		goto o
	}
	i = l0
	ag = h
	ah = h
p:
	bg = m.G1
	if bg == 2 {
		goto q
	}
	G = h
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	k = ag
	L = ah
t:
	by = m.G1
	an = 0
	if base.B2i32(by == an)|base.B2i32(G == an) != 0 {
		goto u
	}
	ae = i
v:
	dV = m.G1
	if dV == 0 {
		goto w
	}
x:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(G == 1) != 0 {
		goto y
	}
z:
	dY = m.G1
	if dY == 0 {
		goto A
	}
	m.StepsLeft = b
	return
o:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 12
	bc = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	be = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = bd
	ag = bf
	ah = be
	goto p
e:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = a6
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a5
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = L
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	m.StepsLeft = b
	return
q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	G = bm
	goto r
s:
	bo = m.G0
	H = bo - 16
	m.G0 = H
	a7 = *(*int64)(unsafe.Add(a, uint32(i+80)))
	if a7 == 0 {
		goto B
	}
	bu = m.G0
	K = bu - 16
	m.G0 = K
	ak = *(*int32)(unsafe.Add(a, _consts[67]))
	if ak != 0 {
		goto C
	}
	al = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = al
	bv = *(*int32)(unsafe.Add(a, uint32(al+28)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	am = bw
D:
	d8 = *(*int64)(unsafe.Add(a, uint32(am+8)))
	m.G0 = K + 16
	if base.B2i32(a7 == d8) == 0 {
		goto f
	}
g:
	m.G0 = H + 16
	m.StepsLeft = b
	return
f:
	bx = *(*int32)(unsafe.Add(a, _consts[68]))
	k = H
	L = bx
	goto t
B:
	bp = *(*int32)(unsafe.Add(a, _consts[67]))
	if bp != 0 {
		goto g
	}
	bq = m.G0
	I = 16
	J = bq - I
	m.G0 = J
	ai = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	br = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(aj+I)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+32)))
	m.G0 = J + I
	if bt == br {
		goto g
	}
	goto f
C:
	am = ak
	goto D
u:
	bz = m.G1
	if bz == 2 {
		goto E
	}
	e = i
	ap = h
F:
	bG = m.G1
	if bG == 2 {
		goto G
	}
	l = h
H:
	bN = m.G1
	if bN == 0 {
		goto I
	}
	n = ap
J:
	bP = m.G1
	aq = 0
	if n&base.B2i32(bP == aq) == aq {
		goto K
	}
	R = e
L:
	ct = m.G1
	if ct == 0 {
		goto M
	}
	c = R
	v = n
N:
	cu = m.G1
	if cu == 0 {
		goto O
	}
P:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(l == 1) != 0 {
		goto Q
	}
	V = c
R:
	c8 = m.G1
	if c8 == 0 {
		E = V
		goto a
	}
	f = V
c:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(l == 2) != 0 {
		goto S
	}
	a2 = f
T:
	dK = m.G1
	if dK == 0 {
		E = a2
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dU = m.G1
	if dU == 1 {
		a5 = i
		a6 = 0
		goto e
	}
	ae = E
	goto v
E:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(ao)))
	bF = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	e = bE
	ap = bF
	goto F
d:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = ad
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ab
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ac
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	E = 0
	goto a
G:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	l = bM
	goto H
I:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(bO&8223 == 8194)
	goto J
K:
	bQ = m.G1
	ar = 0
	if base.B2i32(bQ == ar)|base.B2i32(l == ar) != 0 {
		goto U
	}
	Q = e
V:
	cs = m.G1
	if cs == 0 {
		E = Q
		goto a
	}
	R = Q
	goto L
U:
	o = 0
	bR = m.G1
	if bR == 2 {
		goto W
	}
	q = e
	as = o
	at = o
	au = o
X:
	b0 = m.G1
	if b0 == 2 {
		goto Y
	}
	N = o
Z:
	b7 = m.G1
	if b7 == 0 {
		goto aa
	}
	r = as
	s = at
	P = au
ab:
	b9 = m.G1
	av = 0
	if base.B2i32(b9 == av)|base.B2i32(N == av) != 0 {
		goto ac
	}
	t = q
ad:
	cc = m.G1
	cd = m.G1
	if cd != 0 {
		goto ae
	}
	aw = base.B2i32(t == 2)
af:
	if aw != 0 {
		goto ag
	}
	ax = 1
ah:
	if ax != 0 {
		goto ai
	}
	aA = r
aj:
	ch = m.G1
	if ch == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cr = m.G1
	if cr == 1 {
		ab = e
		ac = n
		ad = 0
		goto d
	}
	Q = aD
	goto V
W:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	bX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = bW
	as = bZ
	at = bX
	au = bY
	goto X
i:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	aD = 0
	goto h
Y:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	N = b6
	goto Z
aa:
	b8 = m.G0
	O = b8 - 16
	m.G0 = O
	r = 2
	s = O + 15
	P = O
	goto ab
ac:
	m.StepsLeft = b - 1
	ca = Fn8430(m, q, s, 4644)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aB = q
		aC = 0
		goto i
	}
	t = ca
	goto ad
ae:
	aw = s
	goto af
ag:
	ax = cc
	goto ah
ai:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
	az = r
am:
	aA = az
	goto aj
al:
	m.StepsLeft = b - 1
	cf = Fn7560(m, t)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cg = m.G1
	if cg == ay {
		aB = t
		aC = ay
		goto i
	}
	az = cf
	goto am
ak:
	m.G0 = P + 16
	aD = aA
	goto h
M:
	aE = *(*int32)(unsafe.Add(a, uint32(R+68)))
	c = aE
	v = base.B2i32(aE == 0)
	goto N
O:
	if v != 0 {
		f = c
		goto c
	}
	if c&3 != 0 {
		f = c
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if cv&30 != 2 {
		f = c
		goto c
	}
	goto P
Q:
	w = 0
	cx = m.G1
	if cx == 2 {
		goto an
	}
	y = c
	aF = w
	aG = w
	aH = w
ao:
	cG = m.G1
	if cG == 2 {
		goto ap
	}
	S = w
aq:
	cN = m.G1
	if cN == 0 {
		goto ar
	}
	z = aF
	A = aG
	U = aH
as:
	cP = m.G1
	aI = 0
	if base.B2i32(cP == aI)|base.B2i32(S == aI) != 0 {
		goto at
	}
	B = y
au:
	cS = m.G1
	cT = m.G1
	if cT != 0 {
		goto av
	}
	aJ = base.B2i32(B == 2)
aw:
	if aJ != 0 {
		goto ax
	}
	aK = 1
ay:
	if aK != 0 {
		goto az
	}
	aN = z
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aR = 1
	c7 = m.G1
	if c7 == aR {
		ab = c
		ac = v
		ad = aR
		goto d
	}
	V = aQ
	goto R
an:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 16
	cB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	cD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = cC
	aF = cF
	aG = cD
	aH = cE
	goto ao
k:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aP
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = z
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	aQ = 0
	goto j
ap:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	S = cM
	goto aq
ar:
	cO = m.G0
	T = cO - 16
	m.G0 = T
	z = 2
	A = T + 15
	U = T
	goto as
at:
	m.StepsLeft = b - 1
	cQ = Fn8430(m, y, A, 4644)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		aO = y
		aP = 0
		goto k
	}
	B = cQ
	goto au
av:
	aJ = A
	goto aw
ax:
	aK = cS
	goto ay
az:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(S == 1) != 0 {
		goto aC
	}
	aM = z
aD:
	aN = aM
	goto aA
aC:
	m.StepsLeft = b - 1
	cV = Fn7560(m, B)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cW = m.G1
	if cW == aL {
		aO = B
		aP = aL
		goto k
	}
	aM = cV
	goto aD
aB:
	m.G0 = U + 16
	aQ = aN
	goto j
S:
	W = 0
	da = m.G1
	if da == 2 {
		goto aE
	}
	d = f
	aS = W
	aT = W
aF:
	di = m.G1
	if di == 2 {
		goto aG
	}
	Y = W
aH:
	dp = m.G1
	if dp == 0 {
		goto aI
	}
	D = aS
	g = aT
aJ:
	ds = m.G1
	aW = 0
	if base.B2i32(ds == aW)|base.B2i32(Y == aW) != 0 {
		goto aK
	}
	Z = D
aL:
	dv = m.G1
	if dv == 0 {
		goto aM
	}
aN:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(Y == 1) != 0 {
		goto aO
	}
	aY = d
aP:
	dz = m.G1
	if dz == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dJ = m.G1
	if dJ == 1 {
		ab = f
		ac = v
		ad = 2
		goto d
	}
	a2 = a1
	goto T
aE:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(X)))
	dg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d = df
	aS = dh
	aT = dg
	goto aF
m:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = a0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = g
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	a1 = 0
	goto l
aG:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	Y = do
	goto aH
aI:
	dq = m.G0
	aU = dq - 16
	m.G0 = aU
	if d == 0 {
		goto n
	}
	if d&3 != 0 {
		goto n
	}
	j = d + 4
b:
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	D = dr
	g = aU
	goto aJ
n:
	switch d {
	case 0:
		j = 18725124
		goto b
	default:
	case 2:
		goto aR
	case 6:
		goto aS
	}
	if d&1 != 0 {
		goto aT
	}
	aV = 18726620
aU:
	j = aV
	goto b
aS:
	j = 18725120
	goto b
aR:
	j = 18725116
	goto b
aT:
	aV = 18725052
	goto aU
aK:
	m.StepsLeft = b - 1
	dt = Fn8438(m, D)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aZ = D
		a0 = 0
		goto m
	}
	Z = dt
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	goto aN
aO:
	m.StepsLeft = b - 1
	dx = Fn7449(m, 16941092, g)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dy = m.G1
	if dy == aX {
		aZ = Z
		a0 = aX
		goto m
	}
	aY = dx
	goto aP
aQ:
	m.G0 = g + 16
	a1 = aY
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16820908, k)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dX = m.G1
	if dX == a4 {
		a5 = ae
		a6 = a4
		goto e
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3602(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, ag, d, c, G int32
	var w, H, r, ah, ai, aj, ak, al, am, an, e, ao, I, J, D, g int32
	var ap, K, aq, ar, s, as, at, L, au, t, av, aw, ax, x, ay, az int32
	var y, u, aA, aB, aC, z, aD, N, aE, aF, v, aG, aH, O, A, E int32
	var B, aI, aJ, aK, C, aL, P, aM, aN, h, Q, R, aO, aP, S, T int32
	var U, F, aQ, aR, aS, V, aT, i, j, k, l, n, o, aU, aV, aW int32
	var aX, aY, aZ, p, a0, a1, a2 int32
	q = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	d = l0
	c = l1
	G = q
	w = q
	H = q
	r = q
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	e = q
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	D = G
	g = H
i:
	ap = m.G1
	K = 0
	if base.B2i32(ap == K)|base.B2i32(e == K) != 0 {
		goto j
	}
	s = D
k:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
	t = w
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 2) != 0 {
		goto n
	}
	x = s
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	y = x
	u = r
q:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 3) != 0 {
		goto r
	}
	z = d
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	A = z
	E = y
	B = t
u:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(e == 4) != 0 {
		goto v
	}
	C = c
w:
	aL = m.G1
	if aL == 0 {
		goto x
	}
	T = A
	U = C
	F = E
y:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 5) != 0 {
		goto z
	}
A:
	aS = m.G1
	if aS == 0 {
		goto B
	}
	V = F
C:
	aT = m.G1
	if aT == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ab
	c = ag
	G = ac
	w = ad
	H = ae
	r = af
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = o
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = n
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 24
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
	e = an
	goto g
h:
	I = m.G0
	J = I - 16
	m.G0 = J
	D = I
	g = J
	goto i
j:
	m.StepsLeft = b - 1
	aq = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		i = d
		j = c
		k = D
		l = w
		n = r
		o = 0
		goto a
	}
	s = aq
	goto k
l:
	m.StepsLeft = b - 1
	at = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	au = m.G1
	if au == L {
		i = d
		j = c
		k = s
		l = w
		n = r
		o = L
		goto a
	}
	t = at
	goto m
n:
	m.StepsLeft = b - 1
	aw = Fn3601(m, d, c, s, t)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		i = d
		j = c
		k = s
		l = t
		n = r
		o = 2
		goto a
	}
	x = aw
	goto o
p:
	if x != 0 {
		V = x
		goto C
	}
	az = *(*int32)(unsafe.Add(a, _consts[39]))
	y = 0
	u = az
	goto q
r:
	m.StepsLeft = b - 1
	aB = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		i = d
		j = c
		k = y
		l = t
		n = u
		o = 3
		goto a
	}
	z = aB
	goto s
t:
	if z < 0 {
		v = y
		goto b
	}
	N = z & 16777215
	aE = *(*int32)(unsafe.Add(a, _consts[43]))
	if aE <= N {
		v = 0
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N<<4)+uint32(_consts[44])))
	v = aF
b:
	aG = *(*int32)(unsafe.Add(a, _consts[27]))
	if aG != v {
		goto E
	}
	O = 16970554
F:
	A = 0
	E = v
	B = O
	goto u
E:
	aH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	O = aH
	goto F
v:
	m.StepsLeft = b - 1
	aJ = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = A
		j = c
		k = E
		l = B
		n = u
		o = 4
		goto a
	}
	C = aJ
	goto w
x:
	if C < 0 {
		h = A
		goto c
	}
	P = C & 16777215
	aM = *(*int32)(unsafe.Add(a, _consts[43]))
	if aM <= P {
		h = 0
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[44])))
	h = aN
c:
	Q = 16970554
	R = *(*int32)(unsafe.Add(a, _consts[27]))
	aO = base.B2i32(R == h)
	if R == h {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	S = aP
H:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	T = h
	U = Q
	F = aO
	goto y
G:
	S = Q
	goto H
z:
	m.StepsLeft = b - 1
	Fn3993(m, u, 16814728, g)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		i = T
		j = U
		k = F
		l = B
		n = u
		o = 5
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = g + 16
	m.StepsLeft = b
	return V
}
func Fn3775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aO, aP, aQ, aR, aS, t, aT, aU, aV, aW, aj, H, d, j, aX int32
	var aY, aZ, a0, a1, a2, a3, u, a4, v, a5, a6, a7, ak, I, a8, a9 int32
	var ba, bb, bc, w, bd, be, bf, bg, e, x, al, J, bh, bi, bj, bk int32
	var bl, bm, bn, K, bo, bp, y, bq, am, br, bs, c, bt, L, bu, bv int32
	var an, bw, bx, ao, by, ap, aq, ar, bz, bA, bB, bC, bD, bE, z, bF int32
	var bG, bH, N, bI, as, k, bJ, f, bK, bL, bM, bN, bO, l, bP, bQ int32
	var bR, bS, bT, O, P, at, au, av, bU, bV, bW, bX, bY, bZ, b0, Q int32
	var b1, b2, aw, R, S, b3, ax, ay, az, aA, g, T, U, V, aB, b4 int32
	var aC, b5, W, aD, A, X, Y, n, Z, b6, aE, aF, b7, b8, B, b9 int32
	var C, ca, aG, cb, aH, cc, aI, aJ, cd, ce, cf, cg, ch, ci, o, cj int32
	var ck, cl, aK, aL, cm, aa, cn, co, cp, cq, cr, cs, p, ct, cu, cv int32
	var cw, cx, h, i, q, ab, ac, cy, cz, cA, cB, cC, cD, cE, D, cF int32
	var aM, cG, cH, E, cI, F, cJ, cK, aN, cL, cM, cN, cO, cP, ad, ae int32
	var af, cQ, cR, cS, cT, cU, cV, r, cW, cX, cY, cZ, c0, ag, ah, ai int32
	var c1, c2, c3, c4, c5, c6, G, c7, c8, c9 int32
	s = 0
	aO = m.G1
	if aO == 2 {
		goto m
	}
	aj = l0
	H = l1
	d = l2
	j = l3
n:
	aX = m.G1
	if aX == 2 {
		goto o
	}
	u = s
p:
	a4 = m.G1
	if a4 != 0 {
		goto q
	}
	v = 2
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
t:
	a7 = m.G1
	ak = 0
	if base.B2i32(a7 == ak)|base.B2i32(u == ak) != 0 {
		goto u
	}
	as = v
v:
	k = as
h:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
	aa = d
x:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(u == 2) != 0 {
		goto y
	}
z:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aj = aT
	H = aU
	d = aV
	j = aW
	goto n
c:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ai
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ag
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	m.StepsLeft = b
	return 0
o:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	u = a3
	goto p
q:
	v = aj
	goto r
s:
	switch d {
	case 0:
		k = v
		goto h
	case 1:
		goto B
	default:
	}
	goto t
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	k = a6
	goto h
u:
	I = 0
	a8 = m.G1
	if a8 == 2 {
		goto C
	}
	e = d
	x = j
	al = I
	J = I
D:
	bh = m.G1
	if bh == 2 {
		goto E
	}
	K = I
F:
	bo = m.G1
	if bo == 0 {
		goto G
	}
	y = al
H:
	bq = m.G1
	am = 0
	if base.B2i32(bq == am)|base.B2i32(K == am) != 0 {
		goto I
	}
	c = y
J:
	bt = m.G1
	if bt != 0 {
		goto K
	}
	L = base.B2i32(e <= 0)
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
N:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(K == 1) != 0 {
		goto O
	}
P:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
d:
	by = m.G1
	if by == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bI = m.G1
	if bI == 1 {
		ag = v
		ah = d
		ai = 0
		goto c
	}
	as = N
	goto v
C:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	be = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = bd
	x = bg
	al = be
	J = bf
	goto D
i:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ar
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aq
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	N = 0
	goto e
E:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	K = bn
	goto F
G:
	bp = *(*int32)(unsafe.Add(a, _consts[65]))
	y = bp
	goto H
I:
	m.StepsLeft = b - 1
	br = Fn3063(m, y, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		ap = y
		aq = J
		ar = 0
		goto i
	}
	c = br
	goto J
K:
	L = J
	goto L
M:
	if L != 0 {
		goto d
	}
	if x == 0 {
		goto d
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, x, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	bw = m.G1
	if bw == an {
		ap = c
		aq = L
		ar = an
		goto i
	}
	goto P
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao&-4161537 | e<<15
	N = c
	goto e
R:
	N = c
	goto e
w:
	f = 0
	bK = m.G1
	if bK == 2 {
		goto S
	}
	O = d
	P = j
	at = f
	au = f
	av = f
T:
	bU = m.G1
	if bU == 2 {
		goto U
	}
	Q = f
V:
	b1 = m.G1
	if b1 == 0 {
		goto W
	}
	aA = f
	g = at
	T = au
	U = f
	V = av
	aB = f
X:
	b4 = m.G1
	if b4 == 0 {
		goto Y
	}
	Z = g
Z:
	b6 = m.G1
	aE = 0
	if base.B2i32(b6 == aE)|base.B2i32(Q == aE) != 0 {
		goto aa
	}
ab:
	b8 = m.G1
	if b8 == 0 {
		goto ac
	}
	B = Z
ad:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(Q == 1) != 0 {
		goto ae
	}
	aH = B
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aL = 1
	cm = m.G1
	if cm == aL {
		ag = k
		ah = d
		ai = aL
		goto c
	}
	aa = aK
	goto x
S:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	O = bP
	P = bQ
	at = bR
	au = bT
	av = bS
	goto T
k:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aJ
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = T
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	aK = 0
	goto j
U:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	Q = b0
	goto V
W:
	b2 = m.G0
	aw = 16
	R = b2 - aw
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	b3 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(b3+aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = ay & 2147418113
	aA = base.B2i32(az == 858980353)
	g = ax
	T = S
	U = az
	V = R
	aB = ay
	goto X
Y:
	if aA != 0 {
		n = g
		goto a
	}
	if U == 1145307137 {
		n = g
		goto a
	}
	if aB&2 == 0 {
		goto ah
	}
	A = g
	X = U
ai:
	if X == 858980353 {
		n = A
		goto a
	}
	if X == 1145307137 {
		n = A
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A-4)))
	if Y != 0 {
		B = Y
		goto ad
	}
	n = Y
a:
	Z = n
	goto Z
ah:
	aC = g
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aC-4)))
	W = b5 & -4
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if aD&2 == 0 {
		aC = W
		goto aj
	}
	A = W
	X = aD & 2147418113
	goto ai
aa:
	aF = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, aF)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aI = Z
		aJ = aF
		goto k
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	C = 0
	m.StepsLeft = b - 1
	ca = Fn8776(m, T, B, O, P, C, C, C, C)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cb = m.G1
	if cb == aG {
		aI = B
		aJ = aG
		goto k
	}
	aH = ca
	goto af
ag:
	m.G0 = V + 16
	aK = aH
	goto j
y:
	co = m.G1
	if co == 2 {
		goto ak
	}
	h = aa
	i = k
	q = H
	ab = s
	ac = s
al:
	cy = m.G1
	if cy == 2 {
		goto am
	}
	D = s
an:
	cF = m.G1
	aM = 0
	if base.B2i32(cF == aM)|base.B2i32(D == aM) != 0 {
		goto ao
	}
	E = ab
ap:
	cI = m.G1
	if cI == 0 {
		goto aq
	}
	F = ac
ar:
	cJ = m.G1
	if cJ == 0 {
		goto as
	}
at:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(D == 1) != 0 {
		goto au
	}
f:
	cM = m.G1
	if cM == 0 {
		goto av
	}
aw:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(D == 2) != 0 {
		goto ax
	}
b:
	cP = m.G1
	if cP == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	cu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = cx
	i = cu
	q = ct
	ab = cv
	ac = cw
	goto al
l:
	cZ = m.G1
	if cZ == 1 {
		ag = k
		ah = aa
		ai = 2
		goto c
	}
	goto z
g:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = af
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ae
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	goto l
am:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	D = cE
	goto an
ao:
	m.StepsLeft = b - 1
	cG = Fn4749(m, q, h, 2634, i)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		ad = ab
		ae = ac
		af = 0
		goto g
	}
	E = cG
	goto ap
aq:
	if E != 0 {
		goto b
	}
	F = base.B2i32(h == 0)
	goto ar
as:
	if F != 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn4467(m, q, h)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cL = m.G1
	if cL == aN {
		ad = E
		ae = F
		af = aN
		goto g
	}
	goto f
av:
	if i == 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4467(m, q, i)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		ad = E
		ae = F
		af = 2
		goto g
	}
	goto b
A:
	m.StepsLeft = b
	return 2
}
func Fn3851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aq, ar, as, at, au, t, av, aw, ax, ay, az, k, v, f, T int32
	var U, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, V, aJ, W, aK, X int32
	var H, Y, aL, aM, w, x, h, I, aN, Z, aa, aO, aP, c, aQ, aR int32
	var ab, J, ac, aS, aT, l, aU, aV, ad, ae, K, n, d, aW, y, L int32
	var N, aX, af, aY, aZ, ag, a0, ah, a1, i, a2, O, j, a3, ai, a4 int32
	var a5, a6, a7, a8, a9, ba, aj, bb, bc, bd, be, bf, bg, bh, ak, bi int32
	var bj, z, bk, al, am, bl, bm, an, bn, bo, bp, bq, br, bs, ao, bt int32
	var bu, bv, bw, bx, ap, by, e, bz, bA, bB, A, B, C, bC, D, E int32
	var F, bD, bE, bF, P, Q, R, bG, bH, S, bI, bJ, bK, o, p, q int32
	var r, s, bL, bM, bN, bO, bP, bQ, u, bR, bS, bT int32
	G = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	k = l0
	v = l1
	f = l2
	T = G
	U = G
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	g = G
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	w = k
	x = v
	h = T
	I = U
k:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(g == Z) != 0 {
		goto l
	}
	c = w
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	l = x
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	K = l
	n = f
	d = h
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	N = K
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	ag = N
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	O = ag
	j = n
y:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	e = O
A:
	bz = m.G1
	if bz == 0 {
		goto B
	}
C:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	A = e
	B = j
	C = d
b:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	D = A
	E = B
	F = C
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	bF = m.G1
	if bF == 0 {
		goto I
	}
	P = D
	Q = E
	R = F
d:
	bG = m.G1
	if bG == 0 {
		goto J
	}
	S = c
K:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	bK = m.G1
	if bK == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(t)+16))
	az = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = av
	v = az
	f = aw
	T = ax
	U = ay
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = s
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = I
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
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
	g = aG
	goto i
j:
	aI = base.B2i32(0 < k)
	if 0 < k {
		goto O
	}
	V = 18717856
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 0 < k {
		goto Q
	}
	W = 0
R:
	aK = m.G0
	X = 16
	H = aK - X
	m.G0 = H
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Y
	aL = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	m.StepsLeft = b - 1
	aM = Fn8587(m, aL)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + X
	w = k - aI
	x = W + v
	h = aM
	I = aJ
	goto k
O:
	V = v
	goto P
Q:
	W = 4
	goto R
l:
	aa = 0
	m.StepsLeft = b - 1
	aO = Fn3843(m, f, I, w, x, aa, h)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		o = w
		p = x
		q = f
		r = h
		s = aa
		goto a
	}
	c = aO
	goto m
n:
	aR = m.G0
	ab = 16
	J = aR - ab
	m.G0 = J
	ac = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ac
	aS = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	m.StepsLeft = b - 1
	aT = Fn8588(m, aS)
	a = m.M
	b = m.StepsLeft
	m.G0 = J + ab
	l = base.B2i32(base.B2i32(aT != 0) == 0)
	goto o
p:
	if l != 0 {
		A = l
		B = f
		C = h
		goto b
	}
	if c&3 != 0 {
		D = l
		E = f
		F = h
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 12 {
		D = l
		E = f
		F = h
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = ad & -2
	K = ae
	n = ae
	d = ad
	goto q
r:
	y = K
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17966032 {
		ag = y
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto S
	}
	N = L
	goto s
t:
	m.StepsLeft = b - 1
	Fn4019(m, n, 17966032)
	a = m.M
	b = m.StepsLeft
	af = 1
	aY = m.G1
	if aY == af {
		o = c
		p = N
		q = n
		r = d
		s = af
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ah = c + 20
	if d&1 == 0 {
		goto T
	}
	i = ah
U:
	if i == 0 {
		P = i
		Q = n
		R = d
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a2 == 10 {
		P = i
		Q = n
		R = d
		goto d
	}
	O = i
	j = i + 32
	goto y
T:
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = a1
	goto U
z:
	ai = 0
	a4 = m.G1
	if a4 == 2 {
		goto V
	}
	aj = ai
W:
	bb = m.G1
	if bb == 2 {
		goto X
	}
	ak = ai
Y:
	bi = m.G1
	if bi == 0 {
		goto Z
	}
	z = aj
aa:
	bk = m.G1
	al = 0
	if base.B2i32(bk == al)|base.B2i32(ak == al) != 0 {
		goto ab
	}
	an = z
ac:
	bn = m.G1
	if bn == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	by = m.G1
	if by == 1 {
		o = c
		p = O
		q = j
		r = d
		s = 2
		goto a
	}
	e = ap
	goto A
V:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto W
ae:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = am
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + ao
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = z
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + ao
	ap = 0
	goto e
X:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ak = bh
	goto Y
Z:
	bj = *(*int32)(unsafe.Add(a, _consts[69]))
	z = bj
	goto aa
ab:
	am = 0
	m.StepsLeft = b - 1
	bl = Fn6416(m, z, am)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto ae
	}
	an = bl
	goto ac
ad:
	ap = an
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	if e == 0 {
		A = e
		B = j
		C = d
		goto b
	}
	if e&3 != 0 {
		A = e
		B = j
		C = d
		goto b
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn4467(m, c, e)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = c
		p = e
		q = j
		r = d
		s = 3
		goto a
	}
	goto E
F:
	m.StepsLeft = b
	return c
G:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16823649)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = c
		p = D
		q = E
		r = F
		s = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	S = bH
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16823612, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = S
		p = P
		q = Q
		r = R
		s = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a9, ba, bb, bc, bd, f, be, bf, bg, bh, bi, bj, d, e, p int32
	var ap, O, P, bk, bl, bm, bn, bo, bp, bq, g, br, z, bs, bt, bu int32
	var aq, Q, ar, bv, bw, A, B, q, bx, R, by, as, S, bz, bA, bB int32
	var bC, bD, at, bE, bF, h, au, bG, bH, bI, bJ, bK, bL, bM, T, bN int32
	var av, C, aw, bO, D, bP, ax, bQ, bR, U, bS, r, ay, bT, bU, V int32
	var bV, bW, az, bX, aA, bY, aB, aC, aD, bZ, b0, b1, b2, b3, b4, aE int32
	var b5, b6, b7, W, b8, aF, c, E, b9, ca, cb, aG, i, aH, aI, aJ int32
	var cc, s, aK, X, Y, Z, cd, aL, ce, cf, F, aa, aM, aN, cg, aO int32
	var aP, aQ, aR, aS, aT, G, aU, ch, ci, aV, aW, j, H, ab, ac, cj int32
	var aX, ad, k, l, n, ck, cl, aY, ae, aZ, cm, cn, I, co, cp, cq int32
	var a0, cr, cs, J, ct, cu, cv, cw, cx, cy, af, cz, cA, cB, K, ag int32
	var L, cC, cD, cE, cF, cG, cH, cI, ah, cJ, a1, cK, cL, cM, a2, cN int32
	var cO, a3, cP, cQ, cR, cS, cT, cU, ai, cV, cW, cX, a4, cY, a5, cZ int32
	var c0, aj, c1, c2, c3, c4, c5, c6, ak, c7, c8, c9, N, al, am, da int32
	var db, dc, dd, de, df, dg, an, dh, a6, di, dj, dk, a7, dl, dm, a8 int32
	var dn, do, dp, dq, dr, ds, ao, dt, du, dv, dw, dx, t, u, v, w int32
	var x, dy, dz, dA, dB, dC, dD, o, dE, dF, dG int32
	_, _ = cM, dk
	y = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	d = l0
	e = l1
	p = l2
	ap = y
	O = y
	P = y
j:
	bk = m.G1
	if bk == 2 {
		goto k
	}
	g = y
l:
	br = m.G1
	if br != 0 {
		goto m
	}
	z = base.B2i32(d <= 0)
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	A = z
	B = O
	q = P
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	R = d
r:
	by = m.G1
	as = 0
	if base.B2i32(by == as)|base.B2i32(g == as) != 0 {
		goto s
	}
	aF = A
t:
	c = R
	E = aF
u:
	b9 = m.G1
	if b9 == 0 {
		goto v
	}
	i = c
	aH = E
	aI = B
	aJ = q
w:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	X = aH
	Y = aI
	Z = aJ
y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	F = i
	aa = X
	aM = Y
	aN = Z
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
	aQ = aM
	aR = aN
E:
	aS = F
	aT = aa
	G = aQ
	aU = aR
F:
	ch = m.G1
	if ch != 0 {
		goto G
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G<<2+e)))
	aV = G
	aW = ci
H:
	j = aV
	H = aT
	ab = aU
	ac = aW
I:
	cj = m.G1
	if cj != 0 {
		goto J
	}
	if H == 2 {
		ad = j
		k = ac
		l = ab
		n = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j<<2+e))) = H
	aX = j + 1
K:
	ad = j
	k = ac
	l = ab
	n = aX
c:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	I = ad
M:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	a0 = I
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	J = a0
Q:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	a5 = J
S:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	aj = a5
U:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
W:
	dx = m.G1
	if dx == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = be
	e = bj
	p = bf
	ap = bg
	O = bh
	P = bi
	goto j
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = x
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = w
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 24
	m.StepsLeft = b
	return 0
k:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	g = bq
	goto l
m:
	z = ap
	goto n
o:
	if z != 0 {
		i = d
		aH = z
		aI = O
		aJ = P
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d<<2+e-4)))
	bu = m.G0
	aq = 16
	Q = bu - aq
	m.G0 = Q
	ar = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ar
	bv = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	bw = Fn8587(m, bv)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + aq
	A = 2
	B = bt
	q = base.B2i32(bw == 0)
	goto p
q:
	if q != 0 {
		c = d
		E = A
		goto u
	}
	R = d - 1
	goto r
s:
	S = 0
	bz = m.G1
	if bz == 2 {
		goto Y
	}
	h = B
	au = S
Z:
	bG = m.G1
	if bG == 2 {
		goto aa
	}
	T = S
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	C = au
	aw = S
ad:
	bO = m.G1
	if bO == 0 {
		goto ae
	}
	D = C
af:
	bP = m.G1
	ax = 0
	if base.B2i32(bP == ax)|base.B2i32(T == ax) != 0 {
		goto ag
	}
	U = h
ah:
	bS = m.G1
	if bS == 0 {
		goto ai
	}
	r = U
	ay = D
aj:
	bT = m.G1
	if bT == 0 {
		goto ak
	}
	V = ay
al:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(T == 1) != 0 {
		goto am
	}
	aA = r
an:
	bY = m.G1
	if bY == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b8 = m.G1
	if b8 == 1 {
		t = R
		u = A
		v = B
		w = q
		x = 0
		goto a
	}
	aF = W
	goto t
Y:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(at)))
	bF = *(*int32)(unsafe.Add(a, uint32(at)+4))
	h = bE
	au = bF
	goto Z
d:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aD
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	W = 0
	goto b
aa:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	T = bM
	goto ab
ac:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	C = av
	aw = av & 32768
	goto ad
ae:
	if aw != 0 {
		r = h
		ay = C
		goto aj
	}
	D = int32(uint32(C)>>16) & 15
	goto af
ag:
	m.StepsLeft = b - 1
	bQ = Fn4745(m, h, D)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aB = h
		aC = D
		aD = 0
		goto d
	}
	U = bQ
	goto ah
ai:
	W = U
	goto b
ak:
	bU = *(*int32)(unsafe.Add(a, uint32(r+28)))
	V = bU
	goto al
am:
	m.StepsLeft = b - 1
	bW = Fn4745(m, r, V)
	a = m.M
	b = m.StepsLeft
	az = 1
	bX = m.G1
	if bX == az {
		aB = r
		aC = V
		aD = az
		goto d
	}
	aA = bW
	goto an
ao:
	W = aA
	goto b
v:
	ca = base.B2i32(uint32(c) < 4)
	if uint32(c) < 4 {
		F = c
		aa = E
		aM = ca
		aN = q
		goto C
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c<<2+e-4)))
	if cb&-3 != 0 {
		goto ap
	}
	aG = 0
aq:
	aS = c
	aT = E
	G = c - 2
	aU = aG
	goto F
ap:
	aG = 6
	goto aq
x:
	s = 0
	aK = 2
	if s <= i {
		ad = i
		k = aK
		l = s
		n = s
		goto c
	}
	X = s
	Y = aK
	Z = s
	goto y
z:
	m.StepsLeft = b - 1
	Fn8601(m, i, 0, -1)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ce = m.G1
	if ce == aL {
		t = i
		u = X
		v = Y
		w = Z
		x = aL
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aO = 0
	aP = 2
	if F != 3 {
		j = F
		H = aa
		ab = aO
		ac = aP
		goto I
	}
	aQ = aP
	aR = aO
	goto E
G:
	aV = aS
	aW = G
	goto H
J:
	aX = H
	goto K
L:
	cl = m.G0
	aY = 16
	ae = cl - aY
	m.G0 = ae
	aZ = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aZ
	cm = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	cn = Fn8587(m, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + aY
	I = base.B2i32(cn != 0)
	goto M
N:
	m.StepsLeft = b - 1
	cp = Fn8697(m, n, e, I)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		t = I
		u = n
		v = k
		w = l
		x = 2
		goto a
	}
	a0 = cp
	goto O
P:
	cs = *(*int32)(unsafe.Add(a, _consts[70]))
	J = cs
	goto Q
R:
	cu = m.G1
	if cu == 2 {
		goto ar
	}
	K = p
	ag = J
	L = k
as:
	cC = m.G1
	if cC == 2 {
		goto at
	}
	ah = 0
au:
	cJ = m.G1
	a1 = 0
	if base.B2i32(cJ == a1)|base.B2i32(ah == a1) != 0 {
		goto av
	}
aw:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ah == 1) != 0 {
		goto ax
	}
ay:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cY = m.G1
	if cY == 1 {
		t = J
		u = n
		v = k
		w = l
		x = 3
		goto a
	}
	a5 = a4
	goto S
ar:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	cA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(af)+8))
	K = cz
	ag = cA
	L = cB
	goto as
f:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a3
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = K
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = L
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	a4 = 0
	goto e
at:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ah = cI
	goto au
av:
	m.StepsLeft = b - 1
	Fn8498(m, K)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		a3 = 0
		goto f
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	cM = Fn8501(m, K, ag, L)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cN = m.G1
	if cN == a2 {
		a3 = a2
		goto f
	}
	goto ay
az:
	a4 = L
	goto e
T:
	c0 = *(*int32)(unsafe.Add(a, _consts[71]))
	aj = c0
	goto U
V:
	c2 = m.G1
	if c2 == 2 {
		goto aA
	}
	N = p
	al = aj
	am = l
aB:
	da = m.G1
	if da == 2 {
		goto aC
	}
	an = 0
aD:
	dh = m.G1
	a6 = 0
	if base.B2i32(dh == a6)|base.B2i32(an == a6) != 0 {
		goto aE
	}
aF:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(an == 1) != 0 {
		goto aG
	}
aH:
	dm = m.G1
	if dm == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dw = m.G1
	if dw == 1 {
		t = aj
		u = n
		v = k
		w = l
		x = 4
		goto a
	}
	goto W
aA:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	N = c7
	al = c8
	am = c9
	goto aB
h:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = a8
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = N
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = am
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	goto g
aC:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	an = dg
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn8498(m, N)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		a8 = 0
		goto h
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	dk = Fn8501(m, N, al, am)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dl = m.G1
	if dl == a7 {
		a8 = a7
		goto h
	}
	goto aH
X:
	m.StepsLeft = b
	return p
}
func Fn4365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, bj, bk, bl, bm, bn, I, bo, bp, bq, br, u, v, az, aA, bs int32
	var bt, bu, bv, bw, bx, by, h, bz, bA, aB, d, J, bB, aC, bC, aD int32
	var ab, f, ac, g, bD, aE, bE, bF, w, bG, aF, bH, aG, bI, bJ, ad int32
	var bK, x, bL, ae, bM, bN, bO, bP, bQ, y, bR, bS, bT, bU, bV, K int32
	var af, ag, ah, ai, bW, bX, bY, bZ, b0, b1, b2, b3, aH, aI, b4, b5 int32
	var aJ, b6, b7, b8, b9, ca, cb, cc, z, cd, ce, cf, aK, aL, cg, aj int32
	var ch, L, ci, ak, cj, ck, cl, cm, cn, aM, co, cp, N, aN, cq, cr int32
	var cs, ct, cu, cv, cw, aO, cx, aP, i, aQ, cy, cz, cA, aR, cB, cC int32
	var al, cD, aS, cE, cF, cG, cH, cI, cJ, cK, aT, cL, cM, cN, aU, cO int32
	var aV, cP, cQ, aW, O, am, cR, P, cS, cT, cU, cV, cW, Q, cX, cY int32
	var cZ, c0, c, aX, aY, A, c1, c2, c3, c4, c5, c6, c7, p, c8, c9 int32
	var aZ, a0, R, an, da, a1, ao, db, a2, dc, dd, e, de, S, df, T int32
	var a3, a4, B, ap, dg, dh, a5, di, C, dj, dk, dl, U, V, dm, dn int32
	var do, a6, j, q, r, s, dp, dq, dr, W, ds, dt, du, a7, dv, D int32
	var E, F, G, H, dw, dx, dy, dz, dA, dB, X, dC, dD, dE, a8, dF int32
	var aq, dG, ar, dH, t, as, dI, a9, dJ, dK, dL, dM, dN, ba, dO, dP int32
	var Y, bb, dQ, at, dR, dS, dT, dU, dV, dW, dX, dY, bc, dZ, d0, au int32
	var d1, bd, d2, d3, av, d4, d5, d6, d7, d8, d9, be, ea, eb, ec, bf int32
	var ed, Z, ee, ef, eg, aw, eh, ax, bg, bh, ei, bi, ej, ek, k, l int32
	var n, o, el, em, en, eo, ep, eq, aa, er, es, et int32
	ay = 0
	bj = m.G1
	if bj == 2 {
		goto k
	}
	u = l0
	v = l1
	az = l2
	aA = ay
l:
	bs = m.G1
	if bs == 2 {
		goto m
	}
	h = ay
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	d = az
	J = aA
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	f = u
	ac = v
	g = J
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	w = ac
t:
	bG = m.G1
	if w != 0 {
		goto u
	}
	aF = 1
v:
	if aF != 0 {
		goto w
	}
	x = w
x:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	aj = f
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	L = aj
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	aV = L
D:
	cP = m.G1
	if cP == 0 {
		goto E
	}
	aW = aV
F:
	O = aW
	am = x
G:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	aq = O
I:
	dG = m.G1
	if dG == 0 {
		goto J
	}
	t = aq
	as = am
K:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
	Z = as
M:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
	aw = t
O:
	eh = m.G1
	if eh == 0 {
		goto P
	}
	ax = aw
	bg = Z
	bh = g
Q:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
S:
	ek = m.G1
	if ek == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	bp = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	br = *(*int32)(unsafe.Add(a, uint32(I)+4))
	u = bo
	v = br
	az = bp
	aA = bq
	goto l
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = o
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = n
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	m.StepsLeft = b
	return 0
m:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	h = by
	goto n
o:
	bA = m.G0
	aB = bA - 16
	m.G0 = aB
	d = aB
	J = base.B2i32(uint32(u-3) <= 4294967293)
	goto p
q:
	if J != 0 {
		ax = u
		bg = v
		bh = J
		goto Q
	}
	aC = 2
	if uint32(aC) <= uint32(u) {
		goto U
	}
	aD = aC
V:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	f = ab
	ac = base.B2i32(ab == 0)
	g = aD
	goto r
U:
	bC = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aD = bC
	goto V
s:
	if ac != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = base.B2i32(aE&31 == 5)
	if aE&31 == 5 {
		O = f
		am = bE
		goto G
	}
d:
	bF = *(*int32)(unsafe.Add(a, _consts[72]))
	w = bF
	goto t
u:
	aF = bG
	goto v
w:
	bH = m.G1
	aG = 0
	if base.B2i32(bH == aG)|base.B2i32(h == aG) != 0 {
		goto W
	}
	ad = w
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
Z:
	x = ad
	goto x
W:
	m.StepsLeft = b - 1
	bI = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		k = f
		l = w
		n = g
		o = 0
		goto a
	}
	ad = bI
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[72])) = ad
	goto Z
y:
	ae = 0
	bM = m.G1
	if bM == 2 {
		goto aa
	}
	K = f
	af = x
	ag = ae
	ah = ae
	ai = f
ab:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto ac
	}
	aH = ae
ad:
	if base.B2i32(bW == 0)|base.B2i32(aH == 0) != 0 {
		goto ae
	}
	aJ = K
af:
	b6 = m.G1
	if b6 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = 1
	cg = m.G1
	if cg == aL {
		k = f
		l = x
		n = g
		o = aL
		goto a
	}
	aj = aK
	goto z
aa:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+16))
	K = bR
	af = bS
	ag = bT
	ah = bU
	ai = bV
	goto ab
ah:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aI
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ai
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	aK = 0
	goto e
ac:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aH = b3
	goto ad
ae:
	aI = 0
	m.StepsLeft = b - 1
	b4 = Fn8637(m, K, af, ag, ah, ai, aI)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ah
	}
	aJ = b4
	goto af
ag:
	aK = aJ
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	L = d + 12
	goto B
C:
	ak = 0
	cj = m.G1
	if cj == 2 {
		goto ai
	}
	N = L
	aN = ak
aj:
	cq = m.G1
	if cq == 2 {
		goto ak
	}
	aO = ak
al:
	cx = m.G1
	if cx == 0 {
		goto am
	}
	i = aN
	aQ = ak
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
ap:
	cA = m.G1
	aR = 0
	if base.B2i32(cA == aR)|base.B2i32(aO == aR) != 0 {
		goto aq
	}
	al = i
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
at:
	aS = al
au:
	cE = m.G1
	if cE == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		k = L
		l = x
		n = g
		o = 2
		goto a
	}
	aV = aU
	goto D
ai:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aM)))
	cp = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	N = co
	aN = cp
	goto aj
aw:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = N
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = i
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aU = 0
	goto f
ak:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aO = cw
	goto al
am:
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	i = aP
	aQ = base.B2i32(aP == 0)
	goto an
ao:
	if aQ != 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	if cz&31 == 5 {
		aS = i
		goto au
	}
g:
	goto ap
aq:
	m.StepsLeft = b - 1
	cB = Fn6094(m, i, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aw
	}
	al = cB
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	goto at
av:
	aU = aS
	goto f
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cQ
	goto F
H:
	P = 0
	cS = m.G1
	if cS == 2 {
		goto ax
	}
	c = O
	aX = P
	aY = P
	A = P
ay:
	c1 = m.G1
	if c1 == 2 {
		goto az
	}
	p = P
aA:
	c8 = m.G1
	if c8 == 0 {
		goto aB
	}
	R = aX
	an = aY
aC:
	da = m.G1
	if R != 0 {
		goto aD
	}
	a1 = 1
aE:
	ao = 0
	db = m.G1
	if base.B2i32(db == ao)|base.B2i32(p == ao) != 0 {
		goto aF
	}
	a2 = ao
aG:
	if a2 != 0 {
		goto aH
	}
	e = an
aI:
	de = m.G1
	if de != 0 {
		goto aJ
	}
	S = base.B2i32(e&-3 == 0)
aK:
	df = m.G1
	if df == 0 {
		goto aL
	}
	B = S
	ap = A
aM:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 1) != 0 {
		goto aN
	}
	C = ap
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	U = B
	V = e
aQ:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(p == 2) != 0 {
		goto aR
	}
	a6 = c
aS:
	j = a6
	q = U
	r = V
	s = C
c:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(p == 3) != 0 {
		goto aT
	}
	W = j
aU:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(p == 4) != 0 {
		goto aV
	}
	a7 = W
aW:
	dv = m.G1
	if dv == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dF = m.G1
	if dF == 1 {
		k = O
		l = am
		n = g
		o = 3
		goto a
	}
	aq = a8
	goto I
ax:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c = cX
	aX = cY
	aY = c0
	A = cZ
	goto ay
b:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = H
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(X))) = D
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = G
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	a8 = 0
	goto h
az:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	p = c7
	goto aA
aB:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = 127
	a0 = int32(uint32(c9)>>22) & aZ
	R = base.B2i32(a0 != aZ)
	an = a0
	goto aC
aD:
	a1 = da
	goto aE
aF:
	a2 = a1
	goto aG
aH:
	m.StepsLeft = b - 1
	dc = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		D = c
		E = R
		F = an
		G = A
		H = 0
		goto b
	}
	e = dc
	goto aI
aJ:
	S = R
	goto aK
aL:
	if S != 0 {
		j = c
		q = S
		r = e
		s = A
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[73]))
	if T == e {
		j = c
		q = T
		r = e
		s = A
		goto c
	}
	m.StepsLeft = b - 1
	a3 = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	a4 = base.B2i32(a3 == 0)
	if a3 == 0 {
		j = c
		q = T
		r = e
		s = a4
		goto c
	}
	B = T
	ap = a4
	goto aM
aN:
	m.StepsLeft = b - 1
	dh = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	di = m.G1
	if di == a5 {
		D = c
		E = B
		F = e
		G = ap
		H = a5
		goto b
	}
	C = dh
	goto aO
aP:
	if C != 0 {
		j = c
		q = B
		r = e
		s = C
		goto c
	}
	m.StepsLeft = b - 1
	dk = Fn3575(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dl = Fn3575(m, B)
	a = m.M
	b = m.StepsLeft
	U = dl
	V = dk
	goto aQ
aR:
	m.StepsLeft = b - 1
	dn = Fn7566(m, c, V, U)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		D = c
		E = U
		F = V
		G = C
		H = 2
		goto b
	}
	a6 = dn
	goto aS
aT:
	m.StepsLeft = b - 1
	dq = Fn4284(m, j)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		D = j
		E = q
		F = r
		G = s
		H = 3
		goto b
	}
	W = dq
	goto aU
aV:
	m.StepsLeft = b - 1
	dt = Fn7572(m, W)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		D = W
		E = q
		F = r
		G = s
		H = 4
		goto b
	}
	a7 = dt
	goto aW
aX:
	a8 = a7
	goto h
J:
	ar = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = dH
	as = ar
	goto K
L:
	a9 = 0
	dJ = m.G1
	if dJ == 2 {
		goto aY
	}
	Y = t
	bb = a9
aZ:
	dQ = m.G1
	if dQ != 0 {
		goto a0
	}
	at = 0
a1:
	dR = m.G1
	dS = m.G1
	if dS == 2 {
		goto a2
	}
	bc = a9
a3:
	if base.B2i32(dR == 0)|base.B2i32(bc == 0) != 0 {
		goto a4
	}
	au = Y
a5:
	d1 = m.G1
	if d1 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ed = m.G1
	if ed == 1 {
		k = t
		l = as
		n = g
		o = 4
		goto a
	}
	Z = bf
	goto M
a7:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Y
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = at
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	bf = 0
	goto i
aY:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 8
	dN = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(ba)))
	dP = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	Y = dO
	bb = dP
	goto aZ
a0:
	at = bb
	goto a1
a2:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bc = dY
	goto a3
a4:
	m.StepsLeft = b - 1
	dZ = Fn3568(m, Y)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto a7
	}
	au = dZ
	goto a5
a6:
	if au < 0 {
		av = at
		goto j
	}
	bd = au & 16777215
	d2 = *(*int32)(unsafe.Add(a, _consts[43]))
	if d2 <= bd {
		av = 0
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[44])))
	av = d3
j:
	bf = av
	goto i
N:
	m.StepsLeft = b - 1
	ef = Fn4307(m, g, t, Z, 2)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		k = t
		l = Z
		n = g
		o = 5
		goto a
	}
	aw = ef
	goto O
P:
	m.G0 = d + 16
	m.StepsLeft = b
	return aw
R:
	bi = 1
	m.StepsLeft = b - 1
	Fn8601(m, ax, bi, 2)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == bi {
		k = ax
		l = bg
		n = bh
		o = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, bk, bl, bm, bn, bo, I, bp, bq, br, bs, u, v, az, aA, bt int32
	var bu, bv, bw, bx, by, bz, h, bA, bB, aB, d, J, bC, aC, bD, aD int32
	var ab, f, ac, g, bE, aE, bF, bG, w, bH, aF, bI, aG, bJ, bK, ad int32
	var bL, x, bM, ae, bN, bO, bP, bQ, bR, y, bS, bT, bU, bV, bW, K int32
	var af, ag, ah, ai, bX, bY, bZ, b0, b1, b2, b3, b4, aH, aI, b5, b6 int32
	var aJ, b7, b8, b9, ca, cb, cc, cd, z, ce, cf, cg, aK, aL, ch, aj int32
	var ci, L, cj, ak, ck, cl, cm, cn, co, aM, cp, cq, N, aN, cr, cs int32
	var ct, cu, cv, cw, cx, aO, cy, aP, i, aQ, cz, cA, cB, aR, cC, cD int32
	var al, cE, aS, cF, cG, cH, cI, cJ, cK, cL, aT, cM, cN, cO, aU, cP int32
	var aV, cQ, cR, aW, O, am, cS, P, cT, cU, cV, cW, cX, Q, cY, cZ int32
	var c0, c1, c, aX, aY, A, c2, c3, c4, c5, c6, c7, c8, p, c9, da int32
	var aZ, a0, R, an, db, a1, ao, dc, a2, dd, de, e, df, S, dg, T int32
	var a3, a4, B, ap, dh, di, a5, dj, C, dk, dl, dm, U, V, dn, do int32
	var dp, a6, j, q, r, s, dq, dr, ds, W, dt, du, dv, a7, dw, D int32
	var E, F, G, H, dx, dy, dz, dA, dB, dC, X, dD, dE, dF, a8, dG int32
	var aq, dH, ar, dI, t, as, dJ, a9, dK, dL, dM, dN, dO, ba, dP, dQ int32
	var Y, bb, dR, at, dS, dT, dU, dV, dW, dX, dY, dZ, bc, d0, d1, au int32
	var d2, bd, d3, d4, av, d5, d6, d7, d8, d9, ea, be, eb, ec, ed, bf int32
	var ee, Z, ef, bg, eg, eh, aw, ei, ax, bh, bi, ej, bj, ek, el, k int32
	var l, n, o, em, en, eo, ep, eq, er, aa, es, et, eu int32
	ay = 0
	bk = m.G1
	if bk == 2 {
		goto k
	}
	u = l0
	v = l1
	az = l2
	aA = ay
l:
	bt = m.G1
	if bt == 2 {
		goto m
	}
	h = ay
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	d = az
	J = aA
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	f = u
	ac = v
	g = J
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	w = ac
t:
	bH = m.G1
	if w != 0 {
		goto u
	}
	aF = 1
v:
	if aF != 0 {
		goto w
	}
	x = w
x:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	aj = f
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	L = aj
B:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	aV = L
D:
	cQ = m.G1
	if cQ == 0 {
		goto E
	}
	aW = aV
F:
	O = aW
	am = x
G:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	aq = O
I:
	dH = m.G1
	if dH == 0 {
		goto J
	}
	t = aq
	as = am
K:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
	Z = as
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
	aw = t
O:
	ei = m.G1
	if ei == 0 {
		goto P
	}
	ax = aw
	bh = Z
	bi = g
Q:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
S:
	el = m.G1
	if el == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	bq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	br = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	u = bp
	v = bs
	az = bq
	aA = br
	goto l
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = o
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = n
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 16
	m.StepsLeft = b
	return 0
m:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	h = bz
	goto n
o:
	bB = m.G0
	aB = bB - 16
	m.G0 = aB
	d = aB
	J = base.B2i32(uint32(u-3) <= 4294967293)
	goto p
q:
	if J != 0 {
		ax = u
		bh = v
		bi = J
		goto Q
	}
	aC = 2
	if uint32(aC) <= uint32(u) {
		goto U
	}
	aD = aC
V:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	f = ab
	ac = base.B2i32(ab == 0)
	g = aD
	goto r
U:
	bD = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aD = bD
	goto V
s:
	if ac != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = base.B2i32(aE&31 == 5)
	if aE&31 == 5 {
		O = f
		am = bF
		goto G
	}
d:
	bG = *(*int32)(unsafe.Add(a, _consts[72]))
	w = bG
	goto t
u:
	aF = bH
	goto v
w:
	bI = m.G1
	aG = 0
	if base.B2i32(bI == aG)|base.B2i32(h == aG) != 0 {
		goto W
	}
	ad = w
X:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
Z:
	x = ad
	goto x
W:
	m.StepsLeft = b - 1
	bJ = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		k = f
		l = w
		n = g
		o = 0
		goto a
	}
	ad = bJ
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[72])) = ad
	goto Z
y:
	ae = 0
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	K = f
	af = x
	ag = ae
	ah = ae
	ai = f
ab:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto ac
	}
	aH = ae
ad:
	if base.B2i32(bX == 0)|base.B2i32(aH == 0) != 0 {
		goto ae
	}
	aJ = K
af:
	b7 = m.G1
	if b7 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = 1
	ch = m.G1
	if ch == aL {
		k = f
		l = x
		n = g
		o = aL
		goto a
	}
	aj = aK
	goto z
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+16))
	K = bS
	af = bT
	ag = bU
	ah = bV
	ai = bW
	goto ab
ah:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aI
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ai
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aK = 0
	goto e
ac:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aH = b4
	goto ad
ae:
	aI = 0
	m.StepsLeft = b - 1
	b5 = Fn8637(m, K, af, ag, ah, ai, aI)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ah
	}
	aJ = b5
	goto af
ag:
	aK = aJ
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	L = d + 12
	goto B
C:
	ak = 0
	ck = m.G1
	if ck == 2 {
		goto ai
	}
	N = L
	aN = ak
aj:
	cr = m.G1
	if cr == 2 {
		goto ak
	}
	aO = ak
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	i = aN
	aQ = ak
an:
	cz = m.G1
	if cz == 0 {
		goto ao
	}
ap:
	cB = m.G1
	aR = 0
	if base.B2i32(cB == aR)|base.B2i32(aO == aR) != 0 {
		goto aq
	}
	al = i
ar:
	cE = m.G1
	if cE == 0 {
		goto as
	}
at:
	aS = al
au:
	cF = m.G1
	if cF == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cP = m.G1
	if cP == 1 {
		k = L
		l = x
		n = g
		o = 2
		goto a
	}
	aV = aU
	goto D
ai:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aM)))
	cq = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	N = cp
	aN = cq
	goto aj
aw:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = N
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = i
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aU = 0
	goto f
ak:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aO = cx
	goto al
am:
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	i = aP
	aQ = base.B2i32(aP == 0)
	goto an
ao:
	if aQ != 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if cA&31 == 5 {
		aS = i
		goto au
	}
g:
	goto ap
aq:
	m.StepsLeft = b - 1
	cC = Fn6094(m, i, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aw
	}
	al = cC
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	goto at
av:
	aU = aS
	goto f
E:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cR
	goto F
H:
	P = 0
	cT = m.G1
	if cT == 2 {
		goto ax
	}
	c = O
	aX = P
	aY = P
	A = P
ay:
	c2 = m.G1
	if c2 == 2 {
		goto az
	}
	p = P
aA:
	c9 = m.G1
	if c9 == 0 {
		goto aB
	}
	R = aX
	an = aY
aC:
	db = m.G1
	if R != 0 {
		goto aD
	}
	a1 = 1
aE:
	ao = 0
	dc = m.G1
	if base.B2i32(dc == ao)|base.B2i32(p == ao) != 0 {
		goto aF
	}
	a2 = ao
aG:
	if a2 != 0 {
		goto aH
	}
	e = an
aI:
	df = m.G1
	if df != 0 {
		goto aJ
	}
	S = base.B2i32(e&-3 == 0)
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	B = S
	ap = A
aM:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(p == 1) != 0 {
		goto aN
	}
	C = ap
aO:
	dk = m.G1
	if dk == 0 {
		goto aP
	}
	U = B
	V = e
aQ:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(p == 2) != 0 {
		goto aR
	}
	a6 = c
aS:
	j = a6
	q = U
	r = V
	s = C
c:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(p == 3) != 0 {
		goto aT
	}
	W = j
aU:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(p == 4) != 0 {
		goto aV
	}
	a7 = W
aW:
	dw = m.G1
	if dw == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dG = m.G1
	if dG == 1 {
		k = O
		l = am
		n = g
		o = 3
		goto a
	}
	aq = a8
	goto I
ax:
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
	c = cY
	aX = cZ
	aY = c1
	A = c0
	goto ay
b:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = H
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(X))) = D
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = G
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	a8 = 0
	goto h
az:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	p = c8
	goto aA
aB:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = 127
	a0 = int32(uint32(da)>>22) & aZ
	R = base.B2i32(a0 != aZ)
	an = a0
	goto aC
aD:
	a1 = db
	goto aE
aF:
	a2 = a1
	goto aG
aH:
	m.StepsLeft = b - 1
	dd = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		D = c
		E = R
		F = an
		G = A
		H = 0
		goto b
	}
	e = dd
	goto aI
aJ:
	S = R
	goto aK
aL:
	if S != 0 {
		j = c
		q = S
		r = e
		s = A
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[73]))
	if T == e {
		j = c
		q = T
		r = e
		s = A
		goto c
	}
	m.StepsLeft = b - 1
	a3 = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	a4 = base.B2i32(a3 == 0)
	if a3 == 0 {
		j = c
		q = T
		r = e
		s = a4
		goto c
	}
	B = T
	ap = a4
	goto aM
aN:
	m.StepsLeft = b - 1
	di = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dj = m.G1
	if dj == a5 {
		D = c
		E = B
		F = e
		G = ap
		H = a5
		goto b
	}
	C = di
	goto aO
aP:
	if C != 0 {
		j = c
		q = B
		r = e
		s = C
		goto c
	}
	m.StepsLeft = b - 1
	dl = Fn3575(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn3575(m, B)
	a = m.M
	b = m.StepsLeft
	U = dm
	V = dl
	goto aQ
aR:
	m.StepsLeft = b - 1
	do = Fn7566(m, c, V, U)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		D = c
		E = U
		F = V
		G = C
		H = 2
		goto b
	}
	a6 = do
	goto aS
aT:
	m.StepsLeft = b - 1
	dr = Fn4284(m, j)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		D = j
		E = q
		F = r
		G = s
		H = 3
		goto b
	}
	W = dr
	goto aU
aV:
	m.StepsLeft = b - 1
	du = Fn7572(m, W)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		D = W
		E = q
		F = r
		G = s
		H = 4
		goto b
	}
	a7 = du
	goto aW
aX:
	a8 = a7
	goto h
J:
	ar = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = dI
	as = ar
	goto K
L:
	a9 = 0
	dK = m.G1
	if dK == 2 {
		goto aY
	}
	Y = t
	bb = a9
aZ:
	dR = m.G1
	if dR != 0 {
		goto a0
	}
	at = 0
a1:
	dS = m.G1
	dT = m.G1
	if dT == 2 {
		goto a2
	}
	bc = a9
a3:
	if base.B2i32(dS == 0)|base.B2i32(bc == 0) != 0 {
		goto a4
	}
	au = Y
a5:
	d2 = m.G1
	if d2 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ee = m.G1
	if ee == 1 {
		k = t
		l = as
		n = g
		o = 4
		goto a
	}
	Z = bf
	goto M
a7:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Y
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = at
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	bf = 0
	goto i
aY:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(ba)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	Y = dP
	bb = dQ
	goto aZ
a0:
	at = bb
	goto a1
a2:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bc = dZ
	goto a3
a4:
	m.StepsLeft = b - 1
	d0 = Fn3568(m, Y)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto a7
	}
	au = d0
	goto a5
a6:
	if au < 0 {
		av = at
		goto j
	}
	bd = au & 16777215
	d3 = *(*int32)(unsafe.Add(a, _consts[43]))
	if d3 <= bd {
		av = 0
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[44])))
	av = d4
j:
	bf = av
	goto i
N:
	bg = 1
	m.StepsLeft = b - 1
	eg = Fn4308(m, g, t, Z, bg)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == bg {
		k = t
		l = Z
		n = g
		o = 5
		goto a
	}
	aw = eg
	goto O
P:
	m.G0 = d + 16
	m.StepsLeft = b
	return aw
R:
	bj = 1
	m.StepsLeft = b - 1
	Fn8601(m, ax, bj, 2)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == bj {
		k = ax
		l = bh
		n = bi
		o = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4537(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, a6, a7, a8, a9, ba, e, bb, bc, bd, be, bf, f, g, ar, as int32
	var at, bg, bh, bi, bj, bk, bl, bm, i, bn, bo, Q, R, au, S, av int32
	var bp, u, bq, v, br, bs, aw, bt, bu, bv, bw, ax, bx, ay, by, az int32
	var w, c, T, bz, aA, U, bA, V, bB, aB, W, aC, bC, x, bD, X int32
	var bE, bF, aD, bG, y, z, Y, bH, aE, aF, bI, bJ, bK, bL, bM, A int32
	var bN, bO, bP, bQ, Z, B, C, aG, bR, bS, bT, bU, bV, bW, bX, D int32
	var bY, bZ, d, b0, j, E, b1, aH, b2, aI, b3, b4, aJ, b5, aa, b6 int32
	var b7, k, b8, ab, b9, ca, aK, cb, cc, ac, cd, ce, cf, cg, ad, ae int32
	var af, ch, ci, cj, ck, cl, cm, F, cn, co, cp, cq, cr, aL, l, cs int32
	var aM, ag, ah, aN, aO, aP, ct, n, o, p, ai, cu, cv, aQ, cw, q int32
	var cx, aj, ak, al, am, cy, cz, cA, aR, aS, aT, aU, cB, aV, cC, cD int32
	var cE, cF, cG, cH, cI, aW, cJ, cK, cL, cM, cN, cO, cP, r, cQ, cR int32
	var G, cS, cT, s, cU, aX, cV, aY, aZ, cW, cX, an, cY, a0, cZ, c0 int32
	var H, c1, ao, c2, c3, ap, c4, a1, c5, c6, a2, c7, c8, c9, I, J int32
	var da, db, dc, dd, de, a3, df, dg, dh, di, dj, dk, dl, K, L, N int32
	var O, P, dm, dn, do, dp, dq, dr, h, ds, dt, du int32
	var dv, a4, a5, aq int64
	_, _ = ce, c2
	t = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	f = l0
	g = l1
	ar = t
	as = t
	at = t
	a4 = 0
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	i = t
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	w = ar
	c = as
	T = at
	aq = a4
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	z = w
	Y = T
n:
	bH = m.G1
	aE = 0
	if base.B2i32(bH == aE)|base.B2i32(i == aE) != 0 {
		goto o
	}
p:
	cr = m.G1
	if cr == 0 {
		goto q
	}
	aL = z
	l = Y
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	o = f
	p = g
	ai = aL
t:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	q = ai
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	aj = o
	ak = p
	al = q
	am = l
x:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	aR = aj
	aS = ak
	aT = al
	aU = am
B:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	dl = m.G1
	if dl == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dv = *(*int64)(unsafe.Add(a, uint32(e)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bb
	g = bf
	ar = bc
	as = bd
	at = be
	a4 = dv
	goto h
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = P
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = aq
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 28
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
	i = bm
	goto j
k:
	bo = m.G0
	Q = bo - 16
	m.G0 = Q
	R = 0
	au = *(*int32)(unsafe.Add(a, _consts[67]))
	if au == R {
		goto F
	}
	u = au
G:
	if u != 0 {
		goto H
	}
I:
	v = u
e:
	br = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if br == 1 {
		goto J
	}
K:
	if v == 0 {
		goto L
	}
	ax = v + 328
M:
	bx = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bx
N:
	az = ay
O:
	a5 = base.I64_extend_i32_u(f) * base.I64_extend_i32_u(g)
	w = base.B2i32(int64(uint64(a5)>>32) == 0)
	c = Q
	T = az
	aq = a5
	goto l
P:
	by = *(*int32)(unsafe.Add(a, uint32(u+328)))
	az = by
	goto O
F:
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = S
	if S == 0 {
		v = R
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if av == 0 {
		v = R
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(av+12)))
	u = bp
	goto G
H:
	bq = *(*int32)(unsafe.Add(a, _consts[76]))
	if bq == 0 {
		goto P
	}
	goto I
J:
	bs = *(*int32)(unsafe.Add(a, _consts[75]))
	aw = bs + 616
	bt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bt != 0 {
		ax = aw
		goto M
	}
	goto K
L:
	bu = *(*int32)(unsafe.Add(a, _consts[75]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+32)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+328)))
	ay = bw
	goto N
m:
	if w != 0 {
		aL = w
		l = T
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	U = 0
	bA = m.G0
	V = bA - 16
	m.G0 = V
	bB = *(*int32)(unsafe.Add(a, _consts[75]))
	if bB != 0 {
		goto Q
	}
	y = U
R:
	m.G0 = V + 16
	if y != 0 {
		aj = f
		ak = g
		al = aA
		am = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	z = aA
	Y = y
	goto n
Q:
	aB = *(*int32)(unsafe.Add(a, _consts[67]))
	if aB == 0 {
		goto S
	}
	x = aB
T:
	if x != 0 {
		goto U
	}
V:
	X = x
f:
	m.StepsLeft = b - 1
	bE = Fn4448(m, X)
	a = m.M
	b = m.StepsLeft
	aD = bE
W:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aD+16))))
	y = int32(uint32(bG)>>6) & 1
	goto R
X:
	bF = *(*int32)(unsafe.Add(a, uint32(x+328)))
	aD = bF
	goto W
S:
	W = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = W
	if W == 0 {
		X = U
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if aC == 0 {
		X = U
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	x = bC
	goto T
U:
	bD = *(*int32)(unsafe.Add(a, _consts[76]))
	if bD == 0 {
		goto X
	}
	goto V
o:
	aF = 0
	bI = m.G1
	if bI == 2 {
		goto Y
	}
	Z = z
	B = 16784172
	C = c
	aG = aF
Z:
	bR = m.G1
	if bR == 2 {
		goto aa
	}
	D = aF
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	j = Z
	E = aG
ad:
	b1 = m.G1
	if j != 0 {
		goto ae
	}
	aH = 1
af:
	if aH != 0 {
		goto ag
	}
	aa = j
ah:
	b6 = m.G1
	if b6 == 0 {
		goto ai
	}
	k = C
aj:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(D == 1) != 0 {
		goto ak
	}
	aK = aa
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
	ac = aK
an:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(D == 2) != 0 {
		goto ao
	}
ap:
	cg = m.G1
	if cg == 0 {
		goto aq
	}
ar:
	cq = m.G1
	if cq == 1 {
		K = f
		L = g
		N = z
		O = Y
		P = 0
		goto a
	}
	goto p
Y:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Z = bN
	B = bQ
	C = bO
	aG = bP
	goto Z
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = af
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = E
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 16
	goto ar
aa:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	D = bX
	goto ab
ac:
	bZ = m.G0
	d = bZ - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.StepsLeft = b - 1
	b0 = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(b0 == 0)
	E = d
	goto ad
ae:
	aH = b1
	goto af
ag:
	b2 = m.G1
	aI = 0
	if base.B2i32(b2 == aI)|base.B2i32(D == aI) != 0 {
		goto as
	}
	aJ = j
at:
	b5 = m.G1
	if b5 == 0 {
		goto au
	}
	aa = aJ
	goto ah
as:
	m.StepsLeft = b - 1
	b3 = Fn8105(m, 2521, E)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		ad = j
		ae = C
		af = 0
		goto c
	}
	aJ = b3
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	b7 = *(*int32)(unsafe.Add(a, _consts[77]))
	k = b7
	goto aj
ak:
	ab = 1
	m.StepsLeft = b - 1
	b9 = Fn9814(m, 16988211, 8, ab, k)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == ab {
		ad = aa
		ae = k
		af = ab
		goto c
	}
	aK = b9
	goto al
am:
	cc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ac = cc
	goto an
ao:
	m.StepsLeft = b - 1
	ce = Fn9677(m, k, B, ac)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		ad = ac
		ae = k
		af = 2
		goto c
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aM = *(*int32)(unsafe.Add(a, _consts[67]))
	if aM == 0 {
		goto av
	}
	aP = aM
aw:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aP+320))))
	n = ct ^ 1
d:
	o = n & 1
	p = base.I32_wrap_i64(aq)
	ai = n
	goto t
av:
	ag = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	ah = 1
	if ag == 0 {
		n = ah
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	if aN == 0 {
		n = ah
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	if aO == 0 {
		n = ah
		goto d
	}
	aP = aO
	goto aw
u:
	m.StepsLeft = b - 1
	cv = Fn4539(m, l, p, o)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cw = m.G1
	if cw == aQ {
		K = o
		L = p
		N = ai
		O = l
		P = aQ
		goto a
	}
	q = cv
	goto v
w:
	if q == 0 {
		aR = o
		aS = p
		aT = q
		aU = l
		goto B
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return q
y:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		K = aj
		L = ak
		N = al
		O = am
		P = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aV = 0
	cC = m.G1
	if cC == 2 {
		goto ax
	}
	aW = aV
ay:
	cJ = m.G1
	if cJ == 2 {
		goto az
	}
	r = aV
aA:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
	G = aW
aC:
	cS = m.G1
	if cS == 0 {
		goto aD
	}
	s = G
aE:
	cU = m.G1
	if s != 0 {
		goto aF
	}
	aX = 1
aG:
	if aX != 0 {
		goto aH
	}
	a0 = s
aI:
	cZ = m.G1
	if cZ == 0 {
		goto aJ
	}
	H = a0
aK:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(r == 1) != 0 {
		goto aL
	}
aM:
	ap = H
aN:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(r == 2) != 0 {
		goto aO
	}
aP:
	c6 = m.G1
	if c6 == 0 {
		goto aQ
	}
	a2 = ap
aR:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(r == 3) != 0 {
		goto aS
	}
aT:
	c9 = m.G1
	if c9 == 0 {
		goto aU
	}
aV:
	dk = m.G1
	if dk == 1 {
		K = aR
		L = aS
		N = aT
		O = aU
		P = 3
		goto a
	}
	goto D
ax:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aW = cI
	goto ay
b:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = J
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + a3
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = I
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + a3
	goto aV
az:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	r = cP
	goto aA
aB:
	m.StepsLeft = b - 1
	cR = Fn8106(m)
	a = m.M
	b = m.StepsLeft
	G = cR
	goto aC
aD:
	if G != 0 {
		a2 = G
		goto aR
	}
	m.StepsLeft = b - 1
	cT = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	s = base.B2i32(cT == 0)
	goto aE
aF:
	aX = cU
	goto aG
aH:
	cV = m.G1
	aY = 0
	if base.B2i32(cV == aY)|base.B2i32(r == aY) != 0 {
		goto aW
	}
	an = s
aX:
	cY = m.G1
	if cY == 0 {
		ap = an
		goto aN
	}
	a0 = an
	goto aI
aW:
	aZ = 0
	m.StepsLeft = b - 1
	cW = Fn8105(m, 2539, aZ)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		I = s
		J = aZ
		goto b
	}
	an = cW
	goto aX
aJ:
	c0 = *(*int32)(unsafe.Add(a, _consts[77]))
	H = c0
	goto aK
aL:
	ao = 1
	m.StepsLeft = b - 1
	c2 = Fn9814(m, 16998418, 34, ao, H)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == ao {
		I = H
		J = ao
		goto b
	}
	goto aM
aO:
	a1 = 1
	m.StepsLeft = b - 1
	Fn9754(m, a1)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == a1 {
		I = ap
		J = 2
		goto b
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		I = a2
		J = 3
		goto b
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4598(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, j, k, D, E int32
	var F, ar, as, at, au, av, aw, ax, t, ay, az, u, v, G, w, H int32
	var aA, l, aB, n, aC, aD, I, aE, aF, aG, aH, J, aI, K, aJ, x int32
	var aK, o, b, y, aL, L, z, A, N, aM, e, O, aN, P, Q, B int32
	var C, R, aO, f, aP, aQ, g, aR, aS, S, aT, aU, aV, aW, T, aX int32
	var U, V, p, q, r, s, aY, W, aZ, a0, X, Y, Z, aa, a1, ab int32
	var a2, a3, ac, ad, ae, af, ag, a4, a5, a6, a7, a8, a9, h, ba, bb int32
	var bc int32
	i = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	j = l0
	k = l1
	D = i
	E = i
	F = i
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	t = i
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	o = D
	b = E
	y = F
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	p = j
	q = k
	r = o
	s = y
l:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(t == W) != 0 {
		goto m
	}
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	X = p
	Y = q
	Z = r
	aa = s
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(t == 1) != 0 {
		goto q
	}
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	m.StepsLeft = c
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = am
	k = an
	D = aq
	E = ao
	F = ap
	goto f
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ag
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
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
	t = ax
	goto h
i:
	az = m.G0
	u = az - 32
	m.G0 = u
	v = 0
	G = *(*int32)(unsafe.Add(a, _consts[67]))
	if G == v {
		goto t
	}
	l = G
u:
	if l != 0 {
		goto v
	}
w:
	n = l
d:
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if aC == 1 {
		goto x
	}
y:
	if n == 0 {
		goto z
	}
	J = n + 328
A:
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aI
B:
	x = K
C:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	o = aK & 64
	b = u
	y = x
	goto j
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(l+328)))
	x = aJ
	goto C
t:
	w = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = w
	if w == 0 {
		n = v
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if H == 0 {
		n = v
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(H+12)))
	l = aA
	goto u
v:
	aB = *(*int32)(unsafe.Add(a, _consts[76]))
	if aB == 0 {
		goto D
	}
	goto w
x:
	aD = *(*int32)(unsafe.Add(a, _consts[75]))
	I = aD + 616
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if aE != 0 {
		J = I
		goto A
	}
	goto y
z:
	aF = *(*int32)(unsafe.Add(a, _consts[75]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+328)))
	K = aH
	goto B
k:
	if o != 0 {
		X = j
		Y = k
		Z = o
		aa = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	L = *(*int32)(unsafe.Add(a, _consts[67]))
	if L != 0 {
		e = L
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = 0
	if z == A {
		e = A
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if N == 0 {
		e = A
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(N+12)))
	e = aM
b:
	O = e + 156
	aN = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2557
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(O))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	Q = *(*int32)(unsafe.Add(a, _consts[67]))
	if Q == P {
		goto E
	}
	f = Q
F:
	if f == 0 {
		g = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[76]))
	if aP != 0 {
		g = f
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+328)))
	V = aQ
G:
	p = aN
	q = V
	r = b + 16
	s = e
	goto l
a:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if aR == 1 {
		goto H
	}
I:
	if g == 0 {
		goto J
	}
	T = g + 328
K:
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aX
L:
	V = U
	goto G
E:
	B = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	C = 0
	if B == C {
		g = C
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if R == 0 {
		g = C
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(R+12)))
	f = aO
	goto F
H:
	aS = *(*int32)(unsafe.Add(a, _consts[75]))
	S = aS + 616
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if aT != 0 {
		T = S
		goto K
	}
	goto I
J:
	aU = *(*int32)(unsafe.Add(a, _consts[75]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	U = aW
	goto L
m:
	m.StepsLeft = c - 1
	Fn4600(m, q, r)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		ac = p
		ad = q
		ae = r
		af = s
		ag = 0
		goto c
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(s+156))) = p
	m.G0 = b + 32
	m.StepsLeft = c
	return
q:
	m.StepsLeft = c - 1
	Fn4013(m, 16937586, 0)
	a = m.M
	c = m.StepsLeft
	ab = 1
	a2 = m.G1
	if a2 == ab {
		ac = X
		ad = Y
		ae = Z
		af = aa
		ag = ab
		goto c
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, U, V, W, X, Y, Z, aa, j, ab, ac, ad, ae, af, ag, ah int32
	var ai, r, aj, ak, al, am, an, s, ao, ap, t, u, aq, ar, as, at int32
	var au, av, aw, v, ax, ay, k, w, l, x, az, d, aA, e, aB, aC int32
	var y, aD, aE, aF, aG, z, aH, A, aI, B, n, C, D, aJ, o, E int32
	var f, aK, p, aL, F, aM, G, q, H, aN, g, aO, h, aP, aQ, I int32
	var aR, aS, aT, aU, J, aV, K, aW, L, i, aX, N, aY, aZ, O, P int32
	var a0, a1, a2, a3, a4, a5, a6, Q, a7, a8, a9, R, ba, S, bb, bc int32
	var bd, be, bf, bg, T, bh, bi, bj, bk, bl int32
	c = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	j = l0
e:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto f
	}
	r = 0
g:
	if base.B2i32(ab == 0)|base.B2i32(r == 0) != 0 {
		goto h
	}
	S = j
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	j = aa
	goto e
k:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + T
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = j
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + T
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
	r = ai
	goto g
h:
	aj = m.G1
	if aj == 2 {
		goto l
	}
	t = 0
	u = c
m:
	aq = m.G1
	if aq == 2 {
		goto n
	}
	v = c
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	o = t
	E = c
	f = u
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	i = o
s:
	aX = m.G1
	N = 0
	if base.B2i32(aX == N)|base.B2i32(v == N) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ != 0 {
		goto v
	}
	O = 0
w:
	P = O
x:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ba = m.G1
	if ba == 1 {
		goto k
	}
	S = R
	goto i
l:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ao
	u = ap
	goto m
z:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = f
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
	R = 0
	goto a
n:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	v = aw
	goto o
p:
	ay = m.G0
	k = ay - 16
	m.G0 = k
	w = *(*int32)(unsafe.Add(a, _consts[67]))
	if w == 0 {
		goto A
	}
	d = w
B:
	if d != 0 {
		goto C
	}
D:
	e = d
b:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if aB == 1 {
		goto E
	}
F:
	if e == 0 {
		goto G
	}
	z = e + 328
H:
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aH
I:
	B = A
J:
	n = 16
	C = B + n
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aJ = D | n
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aJ)
	o = 6
	E = D & n
	f = k
	goto q
K:
	aI = *(*int32)(unsafe.Add(a, uint32(d+328)))
	B = aI
	goto J
A:
	l = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	if l == 0 {
		e = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if x == 0 {
		e = c
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(x+12)))
	d = az
	goto B
C:
	aA = *(*int32)(unsafe.Add(a, _consts[76]))
	if aA == 0 {
		goto K
	}
	goto D
E:
	aC = *(*int32)(unsafe.Add(a, _consts[75]))
	y = aC + 616
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if aD != 0 {
		z = y
		goto H
	}
	goto F
G:
	aE = *(*int32)(unsafe.Add(a, _consts[75]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+32)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+328)))
	A = aG
	goto I
r:
	if E != 0 {
		P = o
		goto x
	}
	p = 0
	aL = *(*int32)(unsafe.Add(a, _consts[75]))
	F = aL + 608
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aM + 1
	G = *(*int32)(unsafe.Add(a, _consts[67]))
	if G == p {
		goto L
	}
	g = G
M:
	if g != 0 {
		goto N
	}
O:
	h = g
c:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if aP == 1 {
		goto P
	}
Q:
	if h == 0 {
		goto R
	}
	J = h + 328
S:
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aV
T:
	L = K
U:
	i = L
	goto s
V:
	aW = *(*int32)(unsafe.Add(a, uint32(g+328)))
	L = aW
	goto U
L:
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	if q == 0 {
		h = p
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if H == 0 {
		h = p
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H+12)))
	g = aN
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, _consts[76]))
	if aO == 0 {
		goto V
	}
	goto O
P:
	aQ = *(*int32)(unsafe.Add(a, _consts[75]))
	I = aQ + 616
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if aR != 0 {
		J = I
		goto S
	}
	goto Q
R:
	aS = *(*int32)(unsafe.Add(a, _consts[75]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+328)))
	K = aU
	goto T
t:
	m.StepsLeft = b - 1
	Fn4497(m, i)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto z
	}
	goto u
v:
	O = i
	goto w
y:
	m.G0 = f + 16
	R = P
	goto a
j:
	m.StepsLeft = b
	return S
}
func Fn4698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var I, J, K, L, N, n, O, P, Q, b, t, o, R, S, T, U int32
	var V, W, X, u, Y, Z, v, p, e, aa, ab, ac, ad, ae, af, w int32
	var x, c, q, y, z, r, ag, A, ah, ai, f, aj, ak, al, am, an int32
	var ao, B, g, ap, aq, ar, as, at, au, C, h, av, aw, ax, ay, az int32
	var aA, D, i, aB, aC, aD, aE, aF, aG, E, j, aH, aI, aJ, aK, aL int32
	var aM, F, k, aN, aO, aP, aQ, aR, aS, G, l, aT, aU, aV, aW, aX int32
	var aY, H, aZ, a0, a1, a2, a3, a4, s, a5, a6, a7 int32
	I = m.G1
	if I == 2 {
		goto r
	}
	b = l0
	t = l1
	o = l3
s:
	R = m.G1
	if R == 2 {
		goto t
	}
	u = 0
u:
	Y = m.G1
	Z = m.G1
	if Z != 0 {
		goto v
	}
	v = 4
	p = *(*int32)(unsafe.Add(a, uint32(o+v)))
	e = *(*int32)(unsafe.Add(a, uint32(b+v)))
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa&31 != 30 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if ab == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+36)))
	if ad == p {
		goto i
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if ae&128 == 0 {
		w = e
		goto w
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = af
w:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = w
a:
	x = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c = p
	q = x
	y = base.B2i32(x == 0)
x:
	if y != 0 {
		goto y
	}
	z = 1
z:
	r = 0
	ag = m.G1
	if base.B2i32(ag == r)|base.B2i32(u == r) != 0 {
		goto A
	}
	A = r
B:
	if A != 0 {
		goto C
	}
D:
	ai = m.G1
	if ai == 0 {
		goto E
	}
j:
	m.StepsLeft = d
	return
r:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b = O
	t = P
	o = Q
	goto s
F:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	m.StepsLeft = d
	return
t:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto u
v:
	c = t
	q = o
	y = l2
	goto x
y:
	z = Y
	goto z
A:
	A = z
	goto B
C:
	m.StepsLeft = d - 1
	Fn7980(m, q, c)
	a = m.M
	d = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto F
	}
	goto D
E:
	f = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj&31 != 30 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if ak == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	am = *(*int32)(unsafe.Add(a, uint32(al+36)))
	if am == c {
		goto k
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if an&128 == 0 {
		B = f
		goto G
	}
k:
	ao = *(*int32)(unsafe.Add(a, uint32(f+8)))
	B = ao
G:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = B
b:
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap&31 != 30 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aq == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+36)))
	if as == c {
		goto l
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if at&128 == 0 {
		C = g
		goto H
	}
l:
	au = *(*int32)(unsafe.Add(a, uint32(g+8)))
	C = au
H:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = C
c:
	h = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if h == 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if av&31 != 30 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aw == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+36)))
	if ay == c {
		goto m
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if az&128 == 0 {
		D = h
		goto I
	}
m:
	aA = *(*int32)(unsafe.Add(a, uint32(h+8)))
	D = aA
I:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = D
d:
	i = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if i == 0 {
		goto e
	}
	if i&3 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB&31 != 30 {
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aC == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+36)))
	if aE == c {
		goto n
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aF&128 == 0 {
		E = i
		goto J
	}
n:
	aG = *(*int32)(unsafe.Add(a, uint32(i+8)))
	E = aG
J:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = E
e:
	j = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if j == 0 {
		goto f
	}
	if j&3 != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH&31 != 30 {
		goto f
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aI == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+36)))
	if aK == c {
		goto o
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aL&128 == 0 {
		F = j
		goto K
	}
o:
	aM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	F = aM
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if k == 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if aN&31 != 30 {
		goto g
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aO == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+36)))
	if aQ == c {
		goto p
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aR&128 == 0 {
		G = k
		goto L
	}
p:
	aS = *(*int32)(unsafe.Add(a, uint32(k+8)))
	G = aS
L:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = G
g:
	l = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if l == 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if aT&31 != 30 {
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aU == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+36)))
	if aW == c {
		goto q
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aX&128 == 0 {
		H = l
		goto M
	}
q:
	aY = *(*int32)(unsafe.Add(a, uint32(l+8)))
	H = aY
M:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = H
h:
	goto j
	goto j
}
func Fn4827(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bO, bP, bQ, bR, bS, B, bT, bU, bV, bW, p, aH, af, ag, bX int32
	var bY, bZ, b0, b1, b2, b3, g, b4, b5, aI, ah, aJ, b6, b7, C, b8 int32
	var b9, ai, aK, ca, aL, cb, cc, D, aM, aN, cd, aO, E, aj, ce, aP int32
	var F, cf, cg, ch, ci, cj, h, ck, cl, cm, cn, co, cp, G, ak, al int32
	var am, an, aQ, cq, cr, cs, ct, cu, cv, cw, aR, cx, cy, ao, cz, aS int32
	var cA, cB, aT, cC, cD, cE, cF, cG, cH, cI, i, cJ, cK, cL, aU, cM int32
	var ap, cN, d, aV, aW, cO, cP, aX, cQ, j, cR, aY, aZ, a0, a1, H int32
	var I, aq, cS, J, cT, cU, cV, cW, cX, k, cY, cZ, c0, c1, c2, c3 int32
	var l, K, L, a2, a3, a4, c4, c5, c6, c7, c8, c9, da, ar, db, dc int32
	var N, a5, a6, dd, de, df, O, q, as, dg, a7, a8, dh, di, e, dj int32
	var dk, a9, n, at, P, au, dl, ba, bb, bc, bd, dm, be, bf, bg, bh int32
	var bi, dn, bj, do, dp, bk, bl, bm, bn, bo, dq, dr, ds, dt, du, dv int32
	var o, dw, dx, dy, bp, bq, dz, c, dA, br, dB, bs, bt, dC, bu, bv int32
	var av, Q, dD, dE, dF, r, dG, dH, aw, dI, bw, R, ax, dJ, bx, dK int32
	var ay, dL, dM, dN, dO, dP, az, dQ, dR, dS, f, by, bz, dT, dU, dV int32
	var dW, dX, dY, dZ, s, d0, bA, aA, t, d1, d2, S, d3, bB, d4, d5 int32
	var aB, d6, bC, T, bD, d7, U, aC, aD, d8, bE, d9, ea, V, u, bF int32
	var eb, bG, bH, bI, bJ, W, bK, aE, ec, bL, ed, X, Y, ee, ef, Z int32
	var bM, bN, eg, eh, ei, aa, ab, ac, ad, ej, ek, el, em, en, eo, aF int32
	var ep, eq, er, es, et, eu, aG, ev, ew, ex, v, w, x, y, z, ey int32
	var ez, eA, eB, eC, eD, ae, eE, eF, eG int32
	_ = eh
	A = 0
	bO = m.G1
	if bO == 2 {
		goto j
	}
	p = l0
	aH = A
	af = A
	ag = A
k:
	bX = m.G1
	if bX == 2 {
		goto l
	}
	g = A
m:
	b4 = m.G1
	if b4 == 0 {
		goto n
	}
	C = aH
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	E = C
	aj = ag
q:
	ce = m.G1
	aP = 0
	if base.B2i32(ce == aP)|base.B2i32(g == aP) != 0 {
		goto r
	}
	ap = p
s:
	cN = m.G1
	if cN == 0 {
		goto t
	}
	d = ap
	aV = E
	aW = aj
u:
	cO = m.G1
	if cO == 0 {
		goto v
	}
	H = aV
	I = af
	aq = aW
w:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	c = H
y:
	dA = m.G1
	if dA == 0 {
		goto z
	}
	av = I
	Q = aq
A:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	r = av
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	R = d
	ax = Q
E:
	dJ = m.G1
	if R != 0 {
		goto F
	}
	bx = 1
G:
	if bx == 0 {
		goto c
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	et = m.G1
	if et == 0 {
		goto J
	}
	aG = R
K:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
c:
	ex = m.G1
	if ex == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p = bT
	aH = bW
	af = bV
	ag = bU
	goto k
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = z
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = x
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	m.StepsLeft = b
	return 0
l:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	g = b3
	goto m
n:
	b5 = m.G0
	aI = 16
	ah = b5 - aI
	m.G0 = ah
	aJ = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aJ
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	b7 = Fn8588(m, b6)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + aI
	C = base.B2i32(b7 != 0)
	goto o
p:
	if C != 0 {
		d = p
		aV = C
		aW = ag
		goto u
	}
	b9 = m.G0
	ai = b9 - 16
	m.G0 = ai
	aK = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aK
	ca = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	aL = Fn8605(m, ca)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto N
	}
	D = 0
O:
	m.G0 = ai + 16
	aM = 0
	aN = base.B2i32(D&1 == aM)
	if aN == aM {
		goto P
	}
	m.StepsLeft = b - 1
	cd = Fn7945(m, D)
	a = m.M
	b = m.StepsLeft
	aO = cd
Q:
	E = aO
	aj = aN
	goto q
N:
	cb = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+32)))
	D = cc
	goto O
P:
	aO = D<<8 | 14
	goto Q
r:
	F = 0
	cf = m.G1
	if cf == 2 {
		goto R
	}
	G = p
	ak = E
	al = F
	am = F
	an = 2622
	aQ = F
S:
	cq = m.G1
	if cq == 2 {
		goto T
	}
	aR = F
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	ao = aQ
W:
	cz = m.G1
	aS = 0
	if base.B2i32(cz == aS)|base.B2i32(aR == aS) != 0 {
		goto X
	}
	aT = G
Y:
	cC = m.G1
	if cC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cM = m.G1
	if cM == 1 {
		v = p
		w = E
		x = af
		y = aj
		z = 0
		goto a
	}
	ap = aU
	goto s
R:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 24
	cj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	G = ck
	ak = cl
	al = cm
	am = cn
	an = co
	aQ = cp
	goto S
aa:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ao
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	aU = 0
	goto e
T:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aR = cw
	goto U
V:
	m.StepsLeft = b - 1
	cy = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ao = cy
	goto W
X:
	m.StepsLeft = b - 1
	cA = Fn3843(m, G, ak, al, am, an, ao)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aa
	}
	aT = cA
	goto Y
Z:
	aU = aT
	goto e
t:
	m.StepsLeft = b
	return ap
v:
	cP = *(*int32)(unsafe.Add(a, _consts[79]))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&32768 == 0 {
		goto ab
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	j = cQ
ac:
	cR = base.B2i32(4 < uint32(j))
	if 4 < uint32(j) {
		aZ = cR
		goto f
	}
	aY = base.B2i32(uint32(j) <= 2)
	if uint32(j) <= 2 {
		aZ = aY
		goto f
	}
	a0 = aY
	a1 = j<<3 + 20
ad:
	H = a1
	I = cP
	aq = a0
	goto w
f:
	a0 = aZ
	a1 = 40
	goto ad
ab:
	j = int32(uint32(aX)>>16) & 15
	goto ac
x:
	J = 0
	cT = m.G1
	if cT == 2 {
		goto ae
	}
	l = I
	K = 8
	L = H
	a2 = J
	a3 = J
	a4 = J
af:
	c4 = m.G1
	if c4 == 2 {
		goto ag
	}
	ar = J
ah:
	db = m.G1
	if db == 0 {
		goto ai
	}
	O = a2
	q = a3
	as = a4
aj:
	dg = m.G1
	a7 = 0
	if base.B2i32(dg == a7)|base.B2i32(ar == a7) != 0 {
		goto ak
	}
	e = L
al:
	dj = m.G1
	dk = m.G1
	if dk != 0 {
		goto am
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if e&3 != 0 {
		at = l
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n&31 != 26 {
		at = n
		goto d
	}
	if n&127002 == 53274 {
		at = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n & -131078
	bb = n
	bc = a9
	bd = q
an:
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	be = bb
	bf = bc
	bg = bd
	bh = base.B2i32(dm&64 == 0)
ao:
	if bh != 0 {
		goto ap
	}
	bi = 1
aq:
	if bi != 0 {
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
g:
	bq = 1
	dz = m.G1
	if dz == bq {
		v = d
		w = H
		x = I
		y = aq
		z = bq
		goto a
	}
	c = bp
	goto y
ae:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 24
	cX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = cY
	K = c3
	L = cZ
	a2 = c0
	a3 = c1
	a4 = c2
	goto af
h:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bo
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = as
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	bp = 0
	goto g
ag:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	ar = da
	goto ah
ai:
	dc = m.G0
	N = dc - 16
	m.G0 = N
	a5 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a5
	a6 = 12
	dd = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+a6)))
	df = *(*int32)(unsafe.Add(a, uint32(de+328)))
	O = N
	q = df
	as = N + a6
	goto aj
ak:
	a8 = 1
	m.StepsLeft = b - 1
	dh = Fn4460(m, q, l, K, a8, L, as)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == a8 {
		bk = l
		bl = K
		bm = L
		bn = q
		bo = 0
		goto h
	}
	e = dh
	goto al
am:
	be = l
	bf = K
	bg = q
	bh = l
	goto ao
d:
	P = int32(uint32(a9-12) >> 2)
	au = 127
	dl = base.B2i32(uint32(P) < uint32(au))
	if uint32(P) < uint32(au) {
		goto au
	}
	ba = au
av:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ba<<19 | 1610612736
	bb = at
	bc = P
	bd = dl
	goto an
au:
	ba = P
	goto av
ap:
	bi = dj
	goto aq
ar:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(ar == 1) != 0 {
		goto aw
	}
ax:
	goto as
aw:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	bj = 1
	do = m.G1
	if do == bj {
		bk = be
		bl = bf
		bm = e
		bn = bg
		bo = bj
		goto h
	}
	goto ax
at:
	m.G0 = O + 16
	bp = e
	goto g
z:
	br = c + 12
	*(*int64)(unsafe.Add(a, uint32(br))) = 2
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bs = 0
	bt = base.B2i32(dB&128 == bs)
	if bt == bs {
		goto ay
	}
	bv = bt
az:
	av = bv
	Q = br
	goto A
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = dC | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	bv = bu
	goto az
B:
	m.StepsLeft = b - 1
	dE = Fn4746(m, c, d)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		v = d
		w = c
		x = av
		y = Q
		z = 2
		goto a
	}
	r = dE
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dH & -16385
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw&32768 == 0 {
		goto aA
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bw = dI
aB:
	R = base.B2i32(bw == 0)
	ax = aw
	goto E
aA:
	bw = int32(uint32(aw)>>16) & 15
	goto aB
F:
	bx = dJ
	goto G
H:
	ay = 0
	dL = m.G1
	if dL == 2 {
		goto aC
	}
	f = r
	by = ay
	bz = ay
aD:
	dT = m.G1
	if dT == 2 {
		goto aE
	}
	s = ay
aF:
	d0 = m.G1
	if d0 == 0 {
		goto aG
	}
	aA = by
	t = bz
aH:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	S = aA
aJ:
	d3 = m.G1
	bB = 0
	if base.B2i32(d3 == bB)|base.B2i32(s == bB) != 0 {
		goto aK
	}
	aB = S
aL:
	d6 = m.G1
	if d6 == 0 {
		goto aM
	}
	U = f
	aC = aB
	aD = t
aN:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(s == 1) != 0 {
		goto aO
	}
aP:
	ea = m.G1
	if ea == 0 {
		goto aQ
	}
	V = U
	u = aC
	bF = aD
aR:
	eb = m.G1
	if eb == 0 {
		goto aS
	}
	bI = u
	bJ = bF
aT:
	W = V
	bK = bI
	aE = bJ
aU:
	ec = m.G1
	if ec == 0 {
		goto aV
	}
	X = bK
	Y = aE
aW:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(s == 2) != 0 {
		goto aX
	}
aY:
	Z = W
	bM = X
	bN = Y
aZ:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(s == 3) != 0 {
		goto a0
	}
i:
	es = m.G1
	if es == 1 {
		v = R
		w = c
		x = r
		y = ax
		z = 3
		goto a
	}
	goto I
aC:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(az)))
	dR = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	f = dQ
	by = dS
	bz = dR
	goto aD
b:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ad
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aa
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = ac
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	goto i
aE:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	s = dZ
	goto aF
aG:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = bA
	t = base.B2i32(uint32(bA) < 4261412864)
	goto aH
aI:
	if t != 0 {
		V = f
		u = aA
		bF = t
		goto aR
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[80]))
	S = d2
	goto aJ
aK:
	m.StepsLeft = b - 1
	d4 = Fn8487(m, f, S)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aa = f
		ab = S
		ac = t
		ad = 0
		goto b
	}
	aB = d4
	goto aL
aM:
	bC = 1
	T = aB>>(uint(bC)%32) + bC
	bD = base.B2i32(uint32(T) < 1073741824)
	if uint32(T) < 1073741824 {
		W = f
		bK = bD
		aE = T
		goto aU
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[28]))
	U = d7
	aC = bD
	aD = T
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16806117, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d9 = m.G1
	if d9 == bE {
		aa = U
		ab = aC
		ac = aD
		ad = bE
		goto b
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(V))) = u + 33554432
	bG = 127
	bH = base.B2i32(uint32(u) < 4227858432)
	if uint32(u) < 4227858432 {
		Z = V
		bM = bH
		bN = bG
		goto aZ
	}
	bI = bH
	bJ = bG
	goto aT
aV:
	bL = 1
	ed = *(*int32)(unsafe.Add(a, _consts[80]))
	X = ed
	Y = aE<<(uint(bL)%32) | bL
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn8505(m, W, X, Y)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		aa = W
		ab = X
		ac = Y
		ad = 2
		goto b
	}
	goto aY
a0:
	m.StepsLeft = b - 1
	eh = Fn4150(m, 2777, Z, 2618, Z)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		aa = Z
		ab = bM
		ac = bN
		ad = 3
		goto b
	}
	goto i
J:
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if eu&-33521664 != 32768 {
		goto c
	}
	aG = c + 16
	goto K
L:
	m.StepsLeft = b - 1
	Fn7491(m, aG)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		v = aG
		w = c
		x = r
		y = ax
		z = 4
		goto a
	}
	goto c
M:
	m.StepsLeft = b
	return r
}
func Fn5211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aI, aJ, aK, aL, aM, w, aN, aO, aP, aQ, aR, i, c, n, I int32
	var x, aS, aT, aU, aV, aW, aX, aY, j, aZ, ak, a0, a1, J, a2, z int32
	var a3, a4, al, d, K, a5, am, a6, a7, L, an, a8, ao, a9, ba, ap int32
	var bb, aq, N, ar, bc, bd, A, B, be, C, bf, bg, bh, bi, bj, f int32
	var bk, bl, bm, bn, bo, bp, bq, br, O, P, Q, R, S, as, at, au int32
	var bs, bt, bu, bv, bw, bx, by, av, bz, bA, T, U, bB, bC, aw, D int32
	var V, W, X, bD, ax, bE, bF, ay, bG, bH, bI, bJ, bK, bL, bM, g int32
	var bN, bO, bP, az, aA, bQ, Y, bR, k, Z, aa, bS, bT, o, p, bU int32
	var aB, e, bV, bW, bX, aC, aD, aE, ab, E, bY, bZ, b0, aF, l, h int32
	var b1, b2, b3, aG, ac, ad, ae, af, b4, b5, F, b6, b7, b8, G, ag int32
	var ah, ai, aj, b9, aH, ca, cb, q, r, s, t, u, v, cc, cd, ce int32
	var cf, cg, ch, y, ci, cj, ck int32
	var cl int64
	_ = cl
	H = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	i = l0
	c = l1
	n = l2
	I = H
	x = H
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	j = H
i:
	aZ = m.G1
	ak = 0
	if base.B2i32(aZ == ak)|base.B2i32(j == ak) != 0 {
		goto j
	}
	J = I
k:
	a2 = m.G1
	if a2 != 0 {
		goto l
	}
	z = base.B2i32(J == 0)
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	d = n
	K = z
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	A = K
	B = x
q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	Y = i
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	k = Y
	Z = A
	aa = B
u:
	bS = m.G1
	if bS == 0 {
		goto v
	}
	o = Z
	p = aa
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	ab = k
	E = c
y:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	aF = ab
A:
	l = E
	h = aF
b:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	b3 = m.G1
	if b3 == 0 {
		goto D
	}
	aG = h
	ac = l
	ad = d
	ae = o
	af = p
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	F = aG
G:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	b8 = m.G1
	if b8 == 0 {
		goto J
	}
	G = F
	ag = ac
	ah = ad
	ai = ae
	aj = af
c:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 5) != 0 {
		goto K
	}
L:
	cb = m.G1
	if cb == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = aN
	c = aR
	n = aO
	I = aP
	x = aQ
	goto g
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = v
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = u
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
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
	j = aY
	goto i
j:
	m.StepsLeft = b - 1
	a0 = Fn5093(m, n)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		q = i
		r = c
		s = n
		t = I
		u = x
		v = 0
		goto a
	}
	J = a0
	goto k
l:
	z = J
	goto m
n:
	if z != 0 {
		aG = i
		ac = c
		ad = n
		ae = z
		af = x
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n+20)))
	al = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	d = al
	K = base.B2i32(al == 0)
	goto o
p:
	if K != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = base.B2i32(am&31 == 11)
	if am&31 == 11 {
		k = i
		Z = a6
		aa = x
		goto u
	}
d:
	a7 = m.G0
	L = a7 - 16
	m.G0 = L
	an = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	a8 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	m.StepsLeft = b - 1
	ao = Fn8605(m, a8)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto N
	}
	ap = 0
O:
	m.G0 = L + 16
	bb = m.G0
	aq = 16
	N = bb - aq
	m.G0 = N
	ar = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ar
	bc = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	bd = Fn8587(m, bc)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + aq
	A = ap
	B = base.B2i32(bd != 0)
	goto q
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+32)))
	ap = ba
	goto O
r:
	C = 0
	bf = m.G1
	if bf == 2 {
		goto P
	}
	O = d
	P = A
	Q = i
	R = c
	S = B
	as = C
	at = C
	au = C
Q:
	bs = m.G1
	if bs == 2 {
		goto R
	}
	av = C
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	D = S
	V = as
	W = at
	X = au
U:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(av == ax) != 0 {
		goto V
	}
	ay = D
W:
	bG = m.G1
	if bG == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = 1
	bQ = m.G1
	if bQ == aA {
		q = i
		r = c
		s = d
		t = A
		u = B
		v = aA
		goto a
	}
	Y = az
	goto s
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 32
	bj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	br = *(*int32)(unsafe.Add(a, uint32(f)+28))
	O = bk
	P = bl
	Q = bm
	R = bn
	S = bo
	as = br
	at = bp
	au = bq
	goto Q
Y:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = V
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 32
	az = 0
	goto e
R:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	av = by
	goto S
T:
	bA = m.G0
	T = bA - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	bB = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	if S != 0 {
		goto Z
	}
	aw = 0
aa:
	D = aw
	V = bC
	W = T
	X = U
	goto U
Z:
	aw = 3
	goto aa
V:
	m.StepsLeft = b - 1
	bE = Fn8768(m, X, O, P, Q, R, D, V)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto Y
	}
	ay = bE
	goto W
X:
	m.G0 = W + 16
	az = ay
	goto e
t:
	m.StepsLeft = b
	return Y
v:
	if k <= 0 {
		G = k
		ag = c
		ah = d
		ai = Z
		aj = aa
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	o = bT
	p = base.B2i32(k != 1)
	goto w
x:
	aB = 0
	if p == aB {
		l = c
		h = aB
		goto b
	}
	if k != 2 {
		G = k
		ag = c
		ah = d
		ai = o
		aj = p
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bV = *(*int32)(unsafe.Add(a, _consts[81]))
	if e == bV {
		l = e
		h = 0
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, _consts[82]))
	if bW == e {
		l = e
		h = 1
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, _consts[83]))
	if bX == e {
		l = e
		h = 2
		goto b
	}
	aC = 1
	aD = 0
	aE = base.B2i32(e&aC == aD)
	if aE == aD {
		l = e
		h = e >> (uint(aC) % 32)
		goto b
	}
	ab = aE
	E = e
	goto y
z:
	m.StepsLeft = b - 1
	bZ = Fn5901(m, E)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		q = ab
		r = E
		s = d
		t = o
		u = p
		v = 2
		goto a
	}
	aF = bZ
	goto A
B:
	m.StepsLeft = b - 1
	cl = Fn5267(m, d, o, h)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		q = h
		r = l
		s = d
		t = o
		u = p
		v = 3
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return 1
F:
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	F = b5
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16852862, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		q = F
		r = ac
		s = ad
		t = ae
		u = af
		v = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aH = 1
	m.StepsLeft = b - 1
	Fn8601(m, G, aH, 2)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == aH {
		q = G
		r = ag
		s = ah
		t = ai
		u = aj
		v = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, Z, aa, ab, ac, c, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var h, g, d, E, k, K, L, N, O, am, an, ao, ap, aq, ar, as int32
	var l, at, au, p, av, P, aw, ax, q, r, s, n, t, ay, Q, R int32
	var az, aA, o, aB, F, S, aC, aD, f, u, v, aE, G, aF, aG, i int32
	var aH, H, I, aI, T, aJ, aK, U, aL, aM, aN, J, w, aO, V, W int32
	var aP, aQ, x, aR, X, y, z, A, B, C, D, aS, aT, aU, aV, aW int32
	var aX, e, aY, aZ, a0 int32
	j = 0
	Y = m.G1
	if Y == 2 {
		goto b
	}
	h = l0
	g = l1
	d = l2
	E = l3
	k = l4
	K = j
	L = j
	N = j
	O = j
c:
	am = m.G1
	if am == 2 {
		goto d
	}
	l = j
e:
	at = m.G1
	if at == 0 {
		goto f
	}
	q = k
	r = K
	s = L
	n = N
	t = O
g:
	ay = m.G1
	Q = 0
	if base.B2i32(ay == Q)|base.B2i32(l == Q) != 0 {
		goto h
	}
	o = r
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	f = q
	u = o
	v = s
k:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	i = u
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	I = v
o:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	U = g
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	J = U
	w = d
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(l == 3) != 0 {
		goto t
	}
	x = w
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
b:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 36
	ac = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = ad
	g = al
	d = ae
	E = af
	k = ag
	K = ah
	L = ai
	N = aj
	O = ak
	goto c
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = D
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 36
	m.StepsLeft = b
	return
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	l = as
	goto e
f:
	au = m.G0
	p = au - 32
	m.G0 = p
	if k != 0 {
		goto x
	}
y:
	P = d + 20
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 3
	q = aw
	r = ax >> 15
	s = p + 16
	n = p
	t = P
	goto g
x:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = av | 2048
	goto y
h:
	R = 1
	m.StepsLeft = b - 1
	az = Fn5417(m, h, r, q, 16, R, s)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == R {
		y = g
		z = d
		A = q
		B = r
		C = s
		D = 0
		goto a
	}
	o = az
	goto i
j:
	F = g + 12
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = S
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	*(*int32)(unsafe.Add(a, uint32(S+4))) = o
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	f = F
	u = aC
	v = aD >> 15
	goto k
l:
	G = 1
	m.StepsLeft = b - 1
	aF = Fn5417(m, h, v, u, 26, G, n)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == G {
		y = g
		z = d
		A = f
		B = u
		C = v
		D = G
		goto a
	}
	i = aF
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = H
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(H+4))) = i
	I = H
	goto o
p:
	T = 1
	m.StepsLeft = b - 1
	aJ = Fn5512(m, h, g, E, T, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == T {
		y = g
		z = d
		A = f
		B = i
		C = I
		D = 2
		goto a
	}
	U = aJ
	goto q
r:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	J = aM >> 15
	w = aN
	goto s
t:
	V = 0
	W = 1
	m.StepsLeft = b - 1
	aP = Fn5455(m, h, J, w, 170, 5, V, W, V)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == W {
		y = J
		z = w
		A = f
		B = i
		C = I
		D = 3
		goto a
	}
	x = aP
	goto u
v:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = X
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(X+4))) = x
	m.G0 = n + 32
	goto w
}
func Fn5578(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aD, aE, aF, aG, aH, g, aI, aJ, aK, aL, aM, aN, aO, p, c int32
	var ad, ae, af, q, r, aP, aQ, aR, aS, aT, aU, aV, s, aW, aX, x int32
	var aY, aZ, a0, a1, y, j, d, a2, ag, ah, a3, a4, ai, a5, a6, t int32
	var a7, e, aj, ak, al, u, f, J, a8, a9, ba, k, l, n, o, bb int32
	var bc, am, bd, be, z, bf, an, bg, bh, bi, bj, bk, A, bl, bm, bn int32
	var bo, K, L, N, ao, bp, bq, br, bs, bt, bu, bv, ap, bw, bx, v int32
	var O, P, by, aq, Q, bz, bA, bB, bC, bD, bE, bF, bG, bH, B, bI int32
	var bJ, bK, bL, R, S, T, U, V, bM, W, ar, as, at, au, bN, av int32
	var bO, bP, bQ, bR, bS, X, bT, bU, bV, aw, C, ax, bW, bX, bY, bZ int32
	var b0, b1, b2, Y, b3, b4, Z, w, aa, b5, ay, b6, b7, az, b8, b9 int32
	var ab, ca, aA, cb, cc, aB, aC, cd, ce, cf, cg, ch, ci, ac, cj, ck int32
	var cl, cm, cn, D, E, F, G, H, I, co, cp, cq, cr, cs, ct, h int32
	var cu, cv, cw int32
	_, _ = bc, bz
	i = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	p = l0
	c = l1
	ad = i
	ae = i
	af = i
	q = i
	r = i
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	s = i
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	y = ad
	j = ae
	d = af
k:
	a2 = m.G1
	ag = 0
	if base.B2i32(a2 == ag)|base.B2i32(s == ag) != 0 {
		goto l
	}
	ai = y
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	t = ai
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	k = t
	l = j
	n = q
	o = r
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(s == 1) != 0 {
		goto r
	}
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	z = c
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
w:
	R = z
	S = k
	T = l
	U = n
	V = o
c:
	bM = m.G1
	if bM == 0 {
		goto x
	}
	W = R
	ar = S
	as = T
	at = U
	au = V
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(s == 3) != 0 {
		goto z
	}
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	m.StepsLeft = b
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 28
	aH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = aI
	c = aO
	ad = aJ
	ae = aK
	af = aL
	q = aM
	r = aN
	goto g
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = I
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = H
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 28
	m.StepsLeft = b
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
	x = aX - 16
	m.G0 = x
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = int32(uint32(aY)>>11)&62 | 1
	*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	y = a1
	j = x + 10
	d = x
	goto k
l:
	ah = 1
	m.StepsLeft = b - 1
	a3 = Fn7565(m, y, j, ah)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == ah {
		D = c
		E = y
		F = j
		G = q
		H = r
		I = 0
		goto a
	}
	ai = a3
	goto m
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(uint32(a6)>>12)&31 - 15
	goto o
p:
	switch t {
	case 0:
	case 1:
		R = c
		S = t
		T = j
		U = q
		V = r
		goto c
	default:
		W = c
		ar = t
		as = j
		at = q
		au = r
		goto y
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(e) < 128 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(e)
	aj = int32(uint32(e) >> 8)
	if uint32(e) < 16384 {
		u = aj
		f = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(aj)
	ak = int32(uint32(e) >> 16)
	if uint32(e) < 2097152 {
		u = ak
		f = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(ak)
	al = int32(uint32(e) >> 24)
	if uint32(e) < 268435456 {
		u = al
		f = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(al)
	u = 0
	f = 4
b:
	J = 1
	a8 = (u<<(uint(J)%32) | J) << (uint(f) % 32)
	*(*uint8)(unsafe.Add(a, uint32(d-f+15))) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = e
	l = ba
	n = f + J
	o = d + (f ^ -1) + 16
	goto q
C:
	u = e
	f = 0
	goto b
r:
	m.StepsLeft = b - 1
	bc = Fn7565(m, l, o, n)
	a = m.M
	b = m.StepsLeft
	am = 1
	bd = m.G1
	if bd == am {
		D = c
		E = k
		F = l
		G = n
		H = o
		I = am
		goto a
	}
	goto s
t:
	if k <= 0 {
		R = c
		S = k
		T = l
		U = n
		V = o
		goto c
	}
	z = c + 4
	goto u
v:
	an = 0
	bg = m.G1
	if bg == 2 {
		goto D
	}
	K = z
	L = 3129
	N = p
	ao = an
E:
	bp = m.G1
	if bp == 2 {
		goto F
	}
	ap = an
G:
	bw = m.G1
	if bw == 0 {
		goto H
	}
	O = L
	P = ao
I:
	by = m.G1
	aq = 0
	if base.B2i32(by == aq)|base.B2i32(ap == aq) != 0 {
		goto J
	}
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bL = m.G1
	if bL == 1 {
		D = z
		E = k
		F = l
		G = n
		H = o
		I = 2
		goto a
	}
	goto w
D:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	bm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+12))
	K = bl
	L = bm
	N = bn
	ao = bo
	goto E
M:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = Q
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(B))) = K
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = P
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	goto d
F:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ap = bv
	goto G
H:
	bx = m.G0
	v = bx - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = L
	O = v + 8
	P = v
	goto I
J:
	Q = 0
	m.StepsLeft = b - 1
	bz = Fn7479(m, K, 4158, Q, O, Q)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto M
	}
	goto K
L:
	m.G0 = P + 16
	goto d
x:
	m.G0 = d + 16
	m.StepsLeft = b
	return
z:
	av = 0
	bO = m.G1
	if bO == 2 {
		goto N
	}
	aw = d
	C = W
	ax = av
O:
	bW = m.G1
	if bW == 2 {
		goto P
	}
	Y = av
Q:
	b3 = m.G1
	if b3 == 0 {
		goto R
	}
	w = aw
	aa = ax
S:
	b5 = m.G1
	ay = 0
	if base.B2i32(b5 == ay)|base.B2i32(Y == ay) != 0 {
		goto T
	}
	az = C
U:
	b8 = m.G1
	if b8 == 0 {
		goto V
	}
	ab = az
W:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(Y == 1) != 0 {
		goto X
	}
Y:
	cc = m.G1
	if cc == 0 {
		goto Z
	}
aa:
	cm = m.G1
	if cm == 1 {
		D = W
		E = ar
		F = as
		G = at
		H = au
		I = 3
		goto a
	}
	goto A
N:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	bU = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aw = bT
	C = bV
	ax = bU
	goto O
e:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aC
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = w
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aa
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	goto aa
P:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	Y = b2
	goto Q
R:
	b4 = m.G0
	Z = b4 - 272
	m.G0 = Z
	w = Z
	aa = Z + 16
	goto S
T:
	m.StepsLeft = b - 1
	b6 = Fn4603(m, aa, 256, C)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aB = C
		aC = 0
		goto e
	}
	az = b6
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(w))) = w + 16
	b9 = *(*int32)(unsafe.Add(a, _consts[84]))
	ab = b9
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16818516, w)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cb = m.G1
	if cb == aA {
		aB = ab
		aC = aA
		goto e
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5730(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, by, bz, bA, bB, bC, r, bD, bE, bF, bG, bH, c, e, ay, az int32
	var aA, bI, bJ, bK, bL, bM, bN, bO, f, bP, bQ, aB, aC, s, d, t int32
	var bR, bS, V, W, bT, aD, bU, bV, g, bW, X, Y, bX, bY, aE, bZ int32
	var b0, aF, b1, b2, aG, h, b3, b4, aH, b5, Z, b6, b7, u, b8, b9 int32
	var ca, cb, cc, y, cd, ce, cf, cg, z, aI, aJ, aK, ch, ci, cj, ck int32
	var cl, cm, cn, aL, co, cp, aa, aM, aN, aO, aP, aQ, cq, A, cr, aR int32
	var B, aS, C, cs, aT, ct, aU, aV, aW, aX, aY, cu, ab, ac, cv, aZ int32
	var cw, cx, cy, cz, cA, cB, cC, cD, D, cE, cF, cG, a0, cH, cI, E int32
	var cJ, cK, F, cL, cM, ad, cN, a1, cO, a2, G, cP, ae, cQ, cR, cS int32
	var cT, cU, i, cV, cW, cX, cY, cZ, c0, af, ag, ah, ai, a3, a4, c1 int32
	var c2, c3, c4, c5, c6, c7, a5, c8, c9, aj, a6, ak, al, da, a7, db int32
	var dc, dd, de, df, dg, dh, di, dj, j, dk, dl, dm, dn, H, do, dp int32
	var I, dq, J, dr, v, ds, dt, du, dv, dw, K, dx, dy, dz, dA, L int32
	var a8, a9, ba, dB, dC, dD, dE, dF, dG, dH, bb, dI, dJ, am, bc, bd int32
	var be, bf, bg, dK, N, dL, bh, O, bi, P, dM, bj, dN, bk, bl, bm int32
	var bn, bo, dO, an, ao, dP, bp, dQ, dR, dS, dT, dU, dV, dW, dX, Q int32
	var dY, dZ, d0, d1, ap, d2, aq, d3, d4, d5, d6, d7, k, d8, d9, ea int32
	var eb, ec, ed, ar, as, at, R, bq, br, ee, ef, eg, eh, ei, ej, ek int32
	var bs, el, em, au, bt, av, aw, en, bu, eo, ep, bv, eq, er, es, et int32
	var eu, ev, ew, l, ex, ey, ez, bw, eA, bx, eB, S, T, U, eC, eD int32
	var ax, eE, eF, eG, n, o, p, q, eH, eI, eJ, eK, eL, eM, w, eN int32
	var eO, eP int32
	_ = db
	x = 0
	by = m.G1
	if by == 2 {
		goto o
	}
	c = l0
	e = l1
	ay = x
	az = x
	aA = x
p:
	bI = m.G1
	if bI == 2 {
		goto q
	}
	f = x
r:
	bP = m.G1
	if bP == 0 {
		goto s
	}
	s = ay
	d = az
	t = aA
t:
	bR = m.G1
	if bR == 0 {
		goto u
	}
	W = s
v:
	bT = m.G1
	aD = 0
	if base.B2i32(bT == aD)|base.B2i32(f == aD) != 0 {
		goto w
	}
	g = e
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	h = W
z:
	b3 = m.G1
	if b3 != 0 {
		goto A
	}
	if h != 0 {
		H = h
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[67]))
	aH = base.B2i32(b4 == 0)
C:
	b5 = m.G1
	if aH|b5 == 0 {
		goto D
	}
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	cI = m.G1
	if cI == 0 {
		goto G
	}
	a2 = h
H:
	G = a2
d:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	H = G
B:
	do = m.G1
	if do == 0 {
		goto K
	}
	I = c
L:
	dq = m.G1
	if dq == 0 {
		goto M
	}
	J = I
N:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
P:
	ap = J
Q:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	bx = ap
S:
	eB = m.G1
	if eB == 0 {
		goto T
	}
	S = bx
	T = g
	U = H
b:
	eC = m.G1
	if eC == 0 {
		goto U
	}
	ax = S
V:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	eG = m.G1
	if eG == 0 {
		goto Y
	}
	m.StepsLeft = b
	return
o:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bD
	e = bH
	ay = bE
	az = bF
	aA = bG
	goto p
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = q
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 20
	m.StepsLeft = b
	return
q:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	f = bO
	goto r
s:
	bQ = m.G0
	aB = bQ - 16
	m.G0 = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c+32)))
	s = base.B2i32(aC == 0)
	d = aB
	t = aC
	goto t
u:
	if s != 0 {
		S = c
		T = e
		U = s
		goto b
	}
	if t&3 != 0 {
		S = c
		T = e
		U = s
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	V = bS & 8
	if V != 0 {
		S = c
		T = e
		U = V
		goto b
	}
	W = V
	goto v
w:
	m.StepsLeft = b - 1
	bU = Fn7526(m, e)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		n = c
		o = e
		p = W
		q = 0
		goto a
	}
	g = bU
	goto x
y:
	X = *(*int32)(unsafe.Add(a, uint32(c+36)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if bX&12288 != 4096 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bY&12288 != 4096 {
		goto c
	}
	aE = 16
	bZ = *(*int32)(unsafe.Add(a, uint32(X+aE)))
	b0 = *(*int32)(unsafe.Add(a, uint32(Y+aE)))
	if bZ != b0 {
		goto c
	}
	aF = 12
	b1 = *(*int32)(unsafe.Add(a, uint32(X+aF)))
	b2 = *(*int32)(unsafe.Add(a, uint32(Y+aF)))
	if b1 == b2 {
		aG = 6
		goto Z
	}
c:
	aG = 0
Z:
	h = aG
	goto z
A:
	aH = h
	goto C
D:
	Z = c + 56
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6 + 1
	G = Z
	goto d
E:
	u = 0
	b8 = m.G1
	if b8 == 2 {
		goto aa
	}
	z = d
	aI = u
	aJ = u
	aK = u
ab:
	ch = m.G1
	if ch == 2 {
		goto ac
	}
	aL = u
ad:
	co = m.G1
	if co == 0 {
		goto ae
	}
	aR = u
	B = aI
	aS = aJ
	C = aK
af:
	cs = m.G1
	if cs == 0 {
		goto ag
	}
	ac = aS
ah:
	cv = m.G1
	aZ = 0
	if base.B2i32(cv == aZ)|base.B2i32(aL == aZ) != 0 {
		goto ai
	}
e:
	cx = m.G1
	if cx == 0 {
		goto aj
	}
f:
	a0 = 1
	cH = m.G1
	if cH == a0 {
		n = c
		o = g
		p = h
		q = a0
		goto a
	}
	goto F
aa:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	ce = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = cd
	aI = cg
	aJ = ce
	aK = cf
	goto ab
ak:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	goto f
ac:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aL = cn
	goto ad
ae:
	cp = m.G0
	aa = cp - 16
	m.G0 = aa
	aM = *(*int32)(unsafe.Add(a, _consts[75]))
	aN = *(*int32)(unsafe.Add(a, _consts[67]))
	if aN != 0 {
		A = aN
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aO
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	if aQ == aP {
		A = aP
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	A = cq
g:
	cr = *(*int32)(unsafe.Add(a, uint32(aM+44)))
	aR = base.B2i32(A != cr)
	B = aa
	aS = A
	C = aM
	goto af
ag:
	if aR == 0 {
		goto al
	}
	aV = *(*int32)(unsafe.Add(a, _consts[67]))
	if aV != 0 {
		ab = aV
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aW
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	if aY == aX {
		ab = aX
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	ab = cu
h:
	ac = ab
	goto ah
al:
	aT = C + 48
	ct = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = ct + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	goto e
ai:
	m.StepsLeft = b - 1
	Fn9086(m, ac, C, z)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto ak
	}
	goto e
aj:
	m.G0 = B + 16
	goto f
G:
	E = c + 56
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cJ + 1
	cK = *(*int32)(unsafe.Add(a, _consts[67]))
	if cK != 0 {
		G = E
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[75]))
	cL = *(*int32)(unsafe.Add(a, uint32(F+184)))
	cM = *(*int32)(unsafe.Add(a, uint32(F+44)))
	if cL == cM {
	}
	ad = F + 48
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	a1 = cN - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cO == 0 {
		goto am
	}
an:
	a2 = E
	goto H
am:
	*(*int32)(unsafe.Add(a, uint32(F+44))) = 0
	goto an
I:
	ae = 0
	cQ = m.G1
	if cQ == 2 {
		goto ao
	}
	af = 3208
	ag = c
	ah = 3207
	ai = c
	a3 = ae
	a4 = ae
ap:
	c1 = m.G1
	if c1 == 2 {
		goto aq
	}
	a5 = ae
ar:
	c8 = m.G1
	if c8 == 0 {
		goto as
	}
	ak = a3
	al = a4
at:
	da = m.G1
	a7 = 0
	if base.B2i32(da == a7)|base.B2i32(a5 == a7) != 0 {
		goto au
	}
av:
	dd = m.G1
	if dd == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dn = m.G1
	if dn == 1 {
		n = c
		o = g
		p = G
		q = 2
		goto a
	}
	goto J
ao:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 24
	cU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	af = cV
	ag = cW
	ah = cX
	ai = cY
	a3 = c0
	a4 = cZ
	goto ap
ax:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ak
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	goto i
aq:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a5 = c7
	goto ar
as:
	c9 = m.G0
	aj = c9 - 16
	m.G0 = aj
	a6 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a6
	ak = a6
	al = aj
	goto at
au:
	m.StepsLeft = b - 1
	db = Fn4149(m, ak, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto ax
	}
	goto av
aw:
	m.G0 = al + 16
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	dp = *(*int32)(unsafe.Add(a, _consts[67]))
	I = dp
	goto L
M:
	if I != 0 {
		ap = I
		goto Q
	}
	J = d + 12
	goto N
O:
	v = 0
	ds = m.G1
	if ds == 2 {
		goto ay
	}
	L = J
	a8 = v
	a9 = v
	ba = v
az:
	dB = m.G1
	if dB == 2 {
		goto aA
	}
	bb = v
aB:
	dI = m.G1
	if dI == 0 {
		goto aC
	}
	bh = v
	O = a8
	bi = a9
	P = ba
aD:
	dM = m.G1
	if dM == 0 {
		goto aE
	}
	ao = bi
aF:
	dP = m.G1
	bp = 0
	if base.B2i32(dP == bp)|base.B2i32(bb == bp) != 0 {
		goto aG
	}
j:
	dR = m.G1
	if dR == 0 {
		goto aH
	}
k:
	d1 = m.G1
	if d1 == 1 {
		n = J
		o = g
		p = H
		q = 3
		goto a
	}
	goto P
ay:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(K)))
	dy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = dx
	a8 = dA
	a9 = dy
	ba = dz
	goto az
aI:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	goto k
aA:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bb = dH
	goto aB
aC:
	dJ = m.G0
	am = dJ - 16
	m.G0 = am
	bc = *(*int32)(unsafe.Add(a, _consts[75]))
	bd = *(*int32)(unsafe.Add(a, _consts[67]))
	if bd != 0 {
		N = bd
		goto l
	}
	be = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = be
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(be+28)))
	if bg == bf {
		N = bf
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	N = dK
l:
	dL = *(*int32)(unsafe.Add(a, uint32(bc+44)))
	bh = base.B2i32(N != dL)
	O = am
	bi = N
	P = bc
	goto aD
aE:
	if bh == 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, _consts[67]))
	if bl != 0 {
		an = bl
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bm
	bn = 0
	bo = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	if bo == bn {
		an = bn
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	an = dO
m:
	ao = an
	goto aF
aJ:
	bj = P + 48
	dN = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dN + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	goto j
aG:
	m.StepsLeft = b - 1
	Fn9086(m, ao, P, L)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aI
	}
	goto j
aH:
	m.G0 = O + 16
	goto k
R:
	aq = 0
	d3 = m.G1
	if d3 == 2 {
		goto aK
	}
	ar = 3210
	as = d
	at = 3211
	R = d
	bq = aq
	br = aq
aL:
	ee = m.G1
	if ee == 2 {
		goto aM
	}
	bs = aq
aN:
	el = m.G1
	if el == 0 {
		goto aO
	}
	av = bq
	aw = br
aP:
	en = m.G1
	bu = 0
	if base.B2i32(en == bu)|base.B2i32(bs == bu) != 0 {
		goto aQ
	}
	bv = R
aR:
	eq = m.G1
	if eq == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eA = m.G1
	if eA == 1 {
		n = ap
		o = g
		p = H
		q = 4
		goto a
	}
	bx = bw
	goto S
aK:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 24
	d7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ar = d8
	as = d9
	at = ea
	R = eb
	bq = ed
	br = ec
	goto aL
aT:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = av
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 24
	bw = 0
	goto n
aM:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bs = ek
	goto aN
aO:
	em = m.G0
	au = em - 16
	m.G0 = au
	bt = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bt
	av = bt
	aw = au
	goto aP
aQ:
	m.StepsLeft = b - 1
	eo = Fn4149(m, av, ar, as, at, R)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto aT
	}
	bv = eo
	goto aR
aS:
	m.G0 = aw + 16
	bw = bv
	goto n
T:
	m.G0 = d + 16
	m.StepsLeft = b
	return
U:
	eD = *(*int32)(unsafe.Add(a, _consts[28]))
	ax = eD
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, ax, 16874031, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		n = ax
		o = T
		p = U
		q = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5741(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, au, av, aw, ax, ay, o, az, aA, aB, aC, aD, X, p, C, N int32
	var D, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, Y, d, aN, Z, aO int32
	var aP, f, aQ, O, aR, aS, aT, aU, aV, P, aW, aX, aY, c, aa, ab int32
	var aZ, a0, a1, a2, a3, a4, a5, q, a6, a7, ac, E, g, a8, a9, ba int32
	var r, bb, ad, bc, ae, bd, be, Q, bf, s, bg, af, bh, ag, bi, R int32
	var bj, F, bk, bl, bm, ah, bn, bo, ai, G, aj, bp, bq, br, ak, bs int32
	var H, I, J, bt, bu, bv, bw, bx, by, S, bz, bA, bB, al, am, bC int32
	var K, bD, t, L, h, bE, bF, bG, T, bH, u, bI, bJ, v, bK, an int32
	var bL, bM, bN, U, bO, w, bP, bQ, ao, bR, bS, x, bT, ap, bU, bV int32
	var bW, V, bX, y, bY, bZ, aq, z, b0, ar, W, b1, b2, b3, as, at int32
	var b4, i, j, k, l, n, b5, b6, b7, b8, b9, ca, A, cb, cc, cd int32
	B = 0
	au = m.G1
	if au == 2 {
		goto f
	}
	X = l0
	p = l1
	C = B
	N = B
	D = B
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	e = B
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	d = X
k:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(e == Z) != 0 {
		goto l
	}
	f = N
m:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	K = p
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	t = K
	L = C
	h = D
q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	T = L
s:
	bH = m.G1
	if bH != 0 {
		goto t
	}
	u = T - 114
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	v = t
w:
	bK = m.G1
	if v != 0 {
		goto x
	}
	an = 1
y:
	if an != 0 {
		goto z
	}
	w = v
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	ao = w
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
	x = ao
E:
	bT = m.G1
	if x != 0 {
		goto F
	}
	ap = 1
G:
	if ap != 0 {
		goto H
	}
	y = x
I:
	bY = m.G1
	if bY != 0 {
		goto J
	}
	if y&1 != 0 {
		z = y<<8 | 14
		goto c
	}
	m.StepsLeft = b - 1
	bZ = Fn7945(m, y)
	a = m.M
	b = m.StepsLeft
	aq = bZ
K:
	z = aq
c:
	b0 = m.G1
	if b0 == 0 {
		goto L
	}
	W = z
M:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	as = W
O:
	at = as
P:
	b4 = m.G1
	if b4 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = az
	p = aD
	C = aA
	N = aB
	D = aC
	goto g
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = n
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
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
	e = aK
	goto i
j:
	aM = m.G0
	Y = aM - 16
	m.G0 = Y
	d = Y
	goto k
l:
	m.StepsLeft = b - 1
	aO = Fn3355(m)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		i = p
		j = C
		k = N
		l = D
		n = 0
		goto a
	}
	f = aO
	goto m
n:
	O = 0
	aR = m.G1
	if aR == 2 {
		goto R
	}
	c = p
	aa = O
	ab = O
S:
	aZ = m.G1
	if aZ == 2 {
		goto T
	}
	q = O
U:
	a6 = m.G1
	if a6 == 0 {
		goto V
	}
	E = aa
	g = ab
W:
	a8 = m.G1
	if a8 == 0 {
		goto X
	}
	r = E
Y:
	bb = m.G1
	if r != 0 {
		goto Z
	}
	ad = 1
aa:
	if ad != 0 {
		goto ab
	}
	s = r
ac:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(q == 1) != 0 {
		goto ad
	}
	R = c
ae:
	bj = m.G1
	if bj == 0 {
		goto af
	}
	F = R
ag:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(q == 2) != 0 {
		goto ah
	}
	ah = F
ai:
	bn = m.G1
	if bn == 0 {
		goto aj
	}
	ai = ah
ak:
	G = ai
	aj = s
al:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(q == 3) != 0 {
		goto am
	}
	ak = G
an:
	bs = m.G1
	if bs == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	bC = m.G1
	if bC == am {
		i = p
		j = C
		k = f
		l = D
		n = am
		goto a
	}
	K = al
	goto o
R:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	aX = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = aW
	aa = aY
	ab = aX
	goto S
b:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = J
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(S))) = H
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	al = 0
	goto d
T:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	q = a5
	goto U
V:
	a7 = m.G0
	ac = a7 - 16
	m.G0 = ac
	E = base.B2i32(c == 0)
	g = ac
	goto W
X:
	if E != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&31 == 5 {
		G = c
		aj = E
		goto al
	}
e:
	ba = *(*int32)(unsafe.Add(a, _consts[72]))
	r = ba
	goto Y
Z:
	ad = bb
	goto aa
ab:
	bc = m.G1
	ae = 0
	if base.B2i32(bc == ae)|base.B2i32(q == ae) != 0 {
		goto ap
	}
	Q = r
aq:
	bf = m.G1
	if bf == 0 {
		goto ar
	}
as:
	s = Q
	goto ac
ap:
	m.StepsLeft = b - 1
	bd = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		H = c
		I = r
		J = 0
		goto b
	}
	Q = bd
	goto aq
ar:
	*(*int32)(unsafe.Add(a, _consts[72])) = Q
	goto as
ad:
	af = 0
	m.StepsLeft = b - 1
	bh = Fn8763(m, c, s, af, af, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bi = m.G1
	if bi == ag {
		H = c
		I = s
		J = ag
		goto b
	}
	R = bh
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	F = g + 12
	goto ag
ah:
	m.StepsLeft = b - 1
	bl = Fn7606(m, F)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		H = F
		I = s
		J = 2
		goto b
	}
	ah = bl
	goto ai
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = bo
	goto ak
am:
	m.StepsLeft = b - 1
	bq = Fn4283(m, G)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		H = G
		I = aj
		J = 3
		goto b
	}
	ak = bq
	goto an
ao:
	m.G0 = g + 16
	al = ak
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	t = 2
	L = K
	h = d + 12
	goto q
r:
	m.StepsLeft = b - 1
	bF = Fn5743(m, f, L, h, 3220)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		i = t
		j = L
		k = f
		l = h
		n = 2
		goto a
	}
	T = bF
	goto s
t:
	u = T
	goto u
v:
	switch u {
	case 0:
	case 1:
		ao = t
		goto C
	default:
		at = t
		goto P
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[85]))
	v = bJ
	goto w
x:
	an = bK
	goto y
z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 3) != 0 {
		goto at
	}
	U = v
au:
	bO = m.G1
	if bO == 0 {
		goto av
	}
aw:
	w = U
	goto A
at:
	m.StepsLeft = b - 1
	bM = Fn7939(m, 16909718, 2)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		i = v
		j = u
		k = f
		l = h
		n = 3
		goto a
	}
	U = bM
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[85])) = U
	goto aw
B:
	if w&1 != 0 {
		z = w<<8 | 14
		goto c
	}
	m.StepsLeft = b - 1
	bQ = Fn7945(m, w)
	a = m.M
	b = m.StepsLeft
	z = bQ
	goto c
D:
	bS = *(*int32)(unsafe.Add(a, _consts[86]))
	x = bS
	goto E
F:
	ap = bT
	goto G
H:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 4) != 0 {
		goto ax
	}
	V = x
ay:
	bX = m.G1
	if bX == 0 {
		goto az
	}
aA:
	y = V
	goto I
ax:
	m.StepsLeft = b - 1
	bV = Fn7939(m, 16836420, 2)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = x
		j = u
		k = f
		l = h
		n = 4
		goto a
	}
	V = bV
	goto ay
az:
	*(*int32)(unsafe.Add(a, _consts[86])) = V
	goto aA
J:
	aq = y
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar
	W = ar
	goto M
N:
	m.StepsLeft = b - 1
	b2 = Fn3065(m, 2, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = W
		j = u
		k = f
		l = h
		n = 5
		goto a
	}
	as = b2
	goto O
Q:
	m.G0 = d + 16
	m.StepsLeft = b
	return at
}
func Fn5817(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aE, aF, aG, aH, aI, q, aJ, aK, aL, aM, aN, e, O, B, l int32
	var n, aO, aP, aQ, aR, aS, aT, aU, d, aV, ah, aW, aX, r, aY, ai int32
	var aZ, a0, aj, a1, P, a2, c, a3, ak, s, t, a4, al, am, an, u int32
	var C, Q, D, a5, a6, a7, R, a8, S, ao, ap, T, U, V, W, X int32
	var a9, aq, v, E, Y, ba, w, bb, F, bc, bd, be, Z, bf, x, G int32
	var bg, ar, as, at, o, H, aa, I, bh, bi, bj, ab, bk, ac, au, av int32
	var ad, aw, ax, ay, az, y, J, K, L, z, bl, bm, bn, ae, bo, N int32
	var aA, af, aB, aC, bp, ag, bq, br, bs, aD, bt, f, g, h, i, j int32
	var k, bu, bv, bw, bx, by, bz, A, bA, bB, bC int32
	p = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	e = l0
	O = p
	B = p
	l = p
	n = p
d:
	aO = m.G1
	if aO == 2 {
		goto e
	}
	d = p
f:
	aV = m.G1
	ah = 0
	if base.B2i32(aV == ah)|base.B2i32(d == ah) != 0 {
		goto g
	}
	r = O
h:
	aY = m.G1
	if r != 0 {
		goto i
	}
	ai = 1
j:
	if ai != 0 {
		goto k
	}
	c = e
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	s = r
	t = B
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	am = s
	an = n
p:
	u = am
	C = t
	Q = l
	D = an
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
	R = Q
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	U = u
	V = C
	W = R
	X = D
u:
	a9 = m.G1
	if a9 == 0 {
		y = c
		J = U
		K = V
		L = W
		z = X
		goto b
	}
	aq = U
	v = V
	E = W
	Y = X
v:
	ba = m.G1
	if ba != 0 {
		goto w
	}
	w = base.B2i32(-5 < v)
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	F = v
z:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	Z = c
B:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	x = Z
	G = F
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	as = w
	at = Y
F:
	o = as
	H = G
	aa = E
	I = at
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	ab = aa
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	aw = o
	ax = H
	ay = ab
	az = I
K:
	y = x
	J = aw
	K = ax
	L = ay
	z = az
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	ae = y
M:
	bo = m.G1
	if bo == 0 {
		goto N
	}
	N = ae
	aA = J
	af = K
	aB = L
	aC = z
O:
	bp = m.G1
	if bp != 0 {
		goto P
	}
	ag = af - 5
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 6) != 0 {
		goto R
	}
	aD = N
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	e = aJ
	O = aK
	B = aL
	l = aN
	n = aM
	goto d
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = k
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = i
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	m.StepsLeft = b
	return 0
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	d = aU
	goto f
g:
	m.StepsLeft = b - 1
	aW = Fn5773(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		f = e
		g = O
		h = B
		i = l
		j = n
		k = 0
		goto a
	}
	r = aW
	goto h
i:
	ai = aY
	goto j
k:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 1) != 0 {
		goto U
	}
	P = e
V:
	a2 = m.G1
	if a2 == 0 {
		goto W
	}
	c = P
	goto l
U:
	m.StepsLeft = b - 1
	a0 = Fn5816(m, 0, e)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a1 = m.G1
	if a1 == aj {
		f = e
		g = r
		h = B
		i = l
		j = n
		k = aj
		goto a
	}
	P = a0
	goto V
W:
	m.StepsLeft = b
	return P
m:
	ak = base.I32_extend8_s(r)
	s = base.B2i32(ak <= 0)
	t = ak
	goto n
o:
	if s != 0 {
		aq = s
		v = t
		E = l
		Y = n
		goto v
	}
	if 4 < uint32(t) {
		N = c
		aA = s
		af = t
		aB = l
		aC = n
		goto O
	}
	al = 0
	am = al
	an = al
	goto p
r:
	m.StepsLeft = b - 1
	a6 = Fn5773(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		f = c
		g = u
		h = C
		i = Q
		j = D
		k = 2
		goto a
	}
	R = a6
	goto s
t:
	S = R << (uint(u) % 32)
	ao = int32(int64(S) | int64(D))
	ap = u + 8
	T = C - 1
	if T != 0 {
		u = ap
		C = T
		Q = S
		D = ao
		goto q
	}
	U = ap
	V = T
	W = S
	X = ao
	goto u
w:
	w = aq
	goto x
y:
	if w != 0 {
		x = c
		G = v
		goto D
	}
	F = v + 5
	goto z
A:
	m.StepsLeft = b - 1
	bd = Fn5816(m, F, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		f = c
		g = w
		h = F
		i = E
		j = Y
		k = 3
		goto a
	}
	Z = bd
	goto B
C:
	m.StepsLeft = b
	return Z
E:
	ar = -1
	if 0 <= G {
		y = x
		J = w
		K = G
		L = E
		z = ar
		goto b
	}
	as = 0
	at = ar
	goto F
H:
	m.StepsLeft = b - 1
	bi = Fn5773(m, x)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		f = x
		g = o
		h = H
		i = aa
		j = I
		k = 4
		goto a
	}
	ab = bi
	goto I
J:
	ac = ab << (uint(o) % 32)
	au = int32(int64(ac) | int64(int32(int64(int32(255)<<(uint(o)%32))^int64(int32(-1)))&I))
	av = o + 8
	ad = H + 1
	if ad != 0 {
		o = av
		H = ad
		aa = ac
		I = au
		goto G
	}
	aw = av
	ax = ad
	ay = ac
	az = au
	goto K
L:
	m.StepsLeft = b - 1
	bm = Fn5816(m, z, y)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		f = y
		g = J
		h = K
		i = L
		j = z
		k = 5
		goto a
	}
	ae = bm
	goto M
N:
	m.StepsLeft = b
	return ae
P:
	ag = af
	goto Q
R:
	m.StepsLeft = b - 1
	br = Fn5816(m, ag, N)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		f = N
		g = aA
		h = ag
		i = aB
		j = aC
		k = 6
		goto a
	}
	aD = br
	goto S
T:
	m.StepsLeft = b
	return aD
}
func Fn5825(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aC, aD, aE, aF, aG, i, aH, aI, aJ, aK, aL, aM, c, ae, q int32
	var A, j, af, aN, aO, aP, aQ, aR, aS, aT, k, aU, ag, ah, J, r int32
	var aV, ai, aW, aX, s, aY, aj, B, l, aZ, a0, ak, al, am, t, C int32
	var D, K, a1, a2, an, a3, L, a4, N, ao, ap, O, P, Q, R, S int32
	var a5, aq, ar, d, E, a6, as, at, a7, au, av, n, F, G, T, a8 int32
	var a9, ba, U, bb, V, aw, ax, W, X, Y, Z, aa, bc, ay, az, ab int32
	var aA, bd, aB, o, e, f, g, be, H, I, bf, bg, bh, ac, bi, bj int32
	var bk, ad, bl, bm, bn, u, v, w, x, y, z, bo, bp, bq, br, bs int32
	var bt, p, bu, bv, bw int32
	h = 0
	aC = m.G1
	if aC == 2 {
		goto c
	}
	c = l0
	ae = h
	q = h
	A = h
	j = h
	af = h
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	k = h
f:
	aU = m.G1
	if aU == 0 {
		goto g
	}
	J = ae
	r = af
h:
	aV = m.G1
	ai = 0
	if base.B2i32(aV == ai)|base.B2i32(k == ai) != 0 {
		goto i
	}
	s = J
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	B = s
	l = A
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	al = B
	am = q
n:
	t = al
	C = am
	D = l
	K = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	L = K
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	P = t
	Q = C
	R = D
	S = L
s:
	a5 = m.G1
	if a5 == 0 {
		o = P
		e = Q
		f = R
		g = S
		goto a
	}
	aq = P
	ar = Q
	d = R
	E = S
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	au = aq
	av = ar
v:
	n = au
	F = av
	G = d
	T = E
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	U = T
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	X = n
	Y = F
	Z = G
	aa = U
A:
	bc = m.G1
	if bc == 0 {
		o = X
		e = Y
		f = Z
		g = aa
		goto a
	}
	ay = X
	az = Y
	ab = Z
	aA = aa
B:
	bd = m.G1
	if bd != 0 {
		goto C
	}
	aB = ab - 5
D:
	o = ay
	e = aB
	f = ab
	g = aA
a:
	be = m.G1
	if be == 0 {
		goto E
	}
	H = c
	I = o
F:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	ac = H
H:
	bi = m.G1
	if bi == 0 {
		goto I
	}
	ad = ac
J:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	bn = m.G1
	if bn == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 24
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = aH
	ae = aI
	q = aJ
	A = aK
	j = aM
	af = aL
	goto d
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = z
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = r
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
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
	k = aT
	goto f
g:
	ag = m.G0
	ah = ag - 16
	m.G0 = ah
	J = ag
	r = ah
	goto h
i:
	m.StepsLeft = b - 1
	aW = Fn5773(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		u = c
		v = J
		w = q
		x = A
		y = j
		z = 0
		goto b
	}
	s = aW
	goto j
k:
	if s != 0 {
		aj = base.I32_extend8_s(s)
		B = base.B2i32(aj <= 0)
		l = aj
		goto l
	}
	o = s
	e = 0
	f = A
	g = j
	goto a
m:
	if B != 0 {
		aq = B
		ar = q
		d = l
		E = j
		goto t
	}
	a0 = base.B2i32(4 < uint32(l))
	if 4 < uint32(l) {
		ay = a0
		az = q
		ab = l
		aA = j
		goto B
	}
	ak = 0
	al = ak
	am = ak
	goto n
p:
	m.StepsLeft = b - 1
	a2 = Fn5773(m, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	a3 = m.G1
	if a3 == an {
		u = c
		v = t
		w = C
		x = D
		y = K
		z = an
		goto b
	}
	L = a2
	goto q
r:
	N = L << (uint(t) % 32)
	ao = int32(int64(N) | int64(C))
	ap = t + 8
	O = D - 1
	if O != 0 {
		t = ap
		C = ao
		D = O
		K = N
		goto o
	}
	P = ap
	Q = ao
	R = O
	S = N
	goto s
u:
	as = base.B2i32(-5 < d)
	if as == 0 {
		goto N
	}
	at = -1
	a7 = base.B2i32(0 <= d)
	if 0 <= d {
		o = a7
		e = at
		f = d
		g = E
		goto a
	}
	au = 0
	av = at
	goto v
N:
	o = as
	e = d + 5
	f = d
	g = E
	goto a
x:
	m.StepsLeft = b - 1
	a9 = Fn5773(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		u = c
		v = n
		w = F
		x = G
		y = T
		z = 2
		goto b
	}
	U = a9
	goto y
z:
	V = U << (uint(n) % 32)
	aw = int32(int64(V) | int64(int32(int64(int32(255)<<(uint(n)%32))^int64(int32(-1)))&F))
	ax = n + 8
	W = G + 1
	if W != 0 {
		n = ax
		F = aw
		G = W
		T = V
		goto w
	}
	X = ax
	Y = aw
	Z = W
	aa = V
	goto A
C:
	aB = az
	goto D
E:
	H = c + 24
	I = r + 12
	goto F
G:
	m.StepsLeft = b - 1
	bg = Fn7464(m, H, e, I)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		u = H
		v = I
		w = e
		x = f
		y = g
		z = 3
		goto b
	}
	ac = bg
	goto H
I:
	if ac == 0 {
		bk = *(*int32)(unsafe.Add(a, _consts[5]))
		ad = bk
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.G0 = r + 16
	m.StepsLeft = b
	return bj
K:
	m.StepsLeft = b - 1
	Fn3993(m, ad, 16849108, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		u = ad
		v = I
		w = e
		x = f
		y = g
		z = 4
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5938(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, d, e, w, W, aN int32
	var aO, aP, aQ, aR, aS, aT, i, aU, aV, X, Y, f, aW, c, aX, Z int32
	var aY, aa, ab, aZ, a0, a1, a2, a3, x, a4, a5, a6, j, y, ac, a7 int32
	var a8, a9, ba, bb, bc, bd, ad, be, bf, z, bg, ae, bh, bi, af, bj int32
	var bk, bl, bm, bn, bo, bp, A, bq, br, bs, ag, bt, B, bu, k, bv int32
	var l, ah, ai, aj, C, bw, ak, D, bx, E, al, am, by, bz, an, ao int32
	var ap, F, aq, bA, G, n, o, bB, H, bC, bD, bE, bF, bG, p, bH int32
	var bI, bJ, bK, q, I, ar, as, bL, bM, bN, bO, bP, bQ, bR, at, bS int32
	var bT, bU, J, K, bV, au, bW, bX, av, bY, bZ, b0, b1, b2, b3, b4 int32
	var r, b5, b6, b7, aw, ax, b8, ay, az, L, b9, aA, N, aB, ca, cb int32
	var O, cc, cd, ce, P, Q, R, S, cf, cg, ch, ci, cj, ck, s, cl int32
	var cm, cn int32
	var T, U, t, aC, u, aD, V, v int64
	g = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	d = l0
	e = l1
	w = g
	W = g
e:
	aN = m.G1
	if aN == 2 {
		goto f
	}
	i = g
g:
	aU = m.G1
	if aU == 0 {
		goto h
	}
	Y = g
	f = W
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	c = w
k:
	aX = m.G1
	if c != 0 {
		goto l
	}
	Z = 1
m:
	if Z != 0 {
		goto n
	}
	k = e
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	n = d
	o = k
q:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	ay = o
s:
	az = n
	L = ay
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	aA = az
	N = L
	aB = c
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	O = aA
x:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = aJ
	e = aK
	w = aM
	W = aL
	goto e
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = S
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = R
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	m.StepsLeft = b
	return 0
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	i = aT
	goto g
h:
	aV = m.G0
	X = aV + -64
	m.G0 = X
	Y = base.B2i32(uint32(e-37) <= 4294967260)
	f = X
	goto i
j:
	if Y != 0 {
		aA = d
		N = e
		aB = w
		goto v
	}
	c = d >> 1
	goto k
l:
	Z = aX
	goto m
n:
	aY = m.G1
	aa = 0
	if base.B2i32(aY == aa)|base.B2i32(i == aa) != 0 {
		goto B
	}
	B = e
C:
	bu = m.G1
	if bu == 0 {
		az = d
		L = B
		goto t
	}
	k = B
	goto o
B:
	ab = 0
	aZ = m.G1
	if aZ == 2 {
		goto D
	}
	j = 16952676
	y = 1
	ac = ab
E:
	a7 = m.G1
	if a7 == 2 {
		goto F
	}
	ad = ab
G:
	be = m.G1
	if be == 0 {
		goto H
	}
	z = ac
I:
	bg = m.G1
	ae = 0
	if base.B2i32(bg == ae)|base.B2i32(ad == ae) != 0 {
		goto J
	}
	af = j
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = m.G1
	if bt == 1 {
		P = d
		Q = e
		R = c
		S = 0
		goto a
	}
	B = ag
	goto C
D:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	j = a4
	y = a5
	ac = a6
	goto E
M:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	ag = 0
	goto b
F:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ad = bd
	goto G
H:
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	z = bf
	goto I
J:
	m.StepsLeft = b - 1
	bh = Fn7552(m, z, j, y, 2)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto M
	}
	af = bh
	goto K
L:
	ag = af
	goto b
p:
	l = f + 49
	ah = c >> 31
	ai = c ^ ah - ah
	T = base.I64_extend_i32_u(ai)
	if k != 10 {
		goto N
	}
	if uint32(ai) < 100 {
		goto O
	}
	ak = l
	u = T
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = ak - 2
	aD = 100
	V = base.I64_div_u_s(u, aD)
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(u-V*aD)<<1)+uint32(_consts[87]))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(bx)
	if 9999 < uint64(u) {
		ak = D
		u = V
		goto P
	}
	E = D
	v = V
Q:
	if 10 <= uint64(v) {
		goto R
	}
	an = -1
	ao = base.I32_wrap_i64(v) | 48
S:
	ap = E + an
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(ao)
	F = ap
T:
	if c < 0 {
		goto U
	}
	G = F
V:
	n = l - G
	o = G
	goto q
N:
	U = base.I64_extend_i32_u(k)
	aj = l
	t = T
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = aj - 1
	aC = base.I64_div_u_s(t, U)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(t-aC*U))+uint32(_consts[88]))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bw)
	if uint64(U) <= uint64(t) {
		aj = C
		t = aC
		goto W
	}
	F = C
	goto T
O:
	E = l
	v = T
	goto Q
R:
	al = 1
	am = base.I32_wrap_i64(v) << (uint(al) % 32)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[89]))))
	*(*uint8)(unsafe.Add(a, uint32(E-al))) = uint8(by)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[87]))))
	an = -2
	ao = bz
	goto S
U:
	aq = F - 1
	bA = 45
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bA)
	G = aq
	goto V
r:
	H = 0
	bC = m.G1
	if bC == 2 {
		goto X
	}
	q = o
	I = n
	ar = H
	as = H
Y:
	bL = m.G1
	if bL == 2 {
		goto Z
	}
	at = H
aa:
	bS = m.G1
	if bS == 0 {
		goto ab
	}
	J = ar
	K = as
ac:
	bV = m.G1
	au = 0
	if base.B2i32(bV == au)|base.B2i32(at == au) != 0 {
		goto ad
	}
	av = q
ae:
	bY = m.G1
	if bY == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = 1
	b8 = m.G1
	if b8 == ax {
		P = n
		Q = o
		R = c
		S = ax
		goto a
	}
	ay = aw
	goto s
X:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = bH
	I = bI
	ar = bK
	as = bJ
	goto Y
ag:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = J
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	aw = 0
	goto c
Z:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	at = bR
	goto aa
ab:
	bT = *(*int32)(unsafe.Add(a, _consts[90]))
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	J = bU
	K = bT
	goto ac
ad:
	m.StepsLeft = b - 1
	bW = Fn7527(m, J, q, I, K)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ag
	}
	av = bW
	goto ae
af:
	aw = av
	goto c
u:
	m.G0 = f - -64
	m.StepsLeft = b
	return L
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	O = cb
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16905131, f)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		P = O
		Q = N
		R = aB
		S = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6070(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, X, Y, Z, aa, ab, r, ac, ad, ae, d, c, G, af, ag, ah int32
	var ai, aj, ak, al, k, am, e, an, ao, l, n, H, I, ap, J, aq int32
	var ar, as, K, s, at, L, t, N, au, O, u, av, v, o, aw, P int32
	var w, ax, f, Q, g, p, ay, R, x, az, h, S, T, U, V, aA int32
	var i, j, aB, W, aC, aD, y, z, aE, aF, A, aG, aH, aI, B, C int32
	var D, E, aJ, aK, aL, aM, aN, aO, F, aP, aQ, aR int32
	q = 0
	X = m.G1
	if X == 2 {
		goto h
	}
	d = l0
	c = l1
	G = q
i:
	af = m.G1
	if af == 2 {
		goto j
	}
	k = q
k:
	am = m.G1
	if am != 0 {
		goto l
	}
	e = base.B2i32(d == c)
m:
	an = m.G1
	ao = m.G1
	if ao != 0 {
		goto n
	}
	if e != 0 {
		U = c
		V = e
		goto o
	}
	if d == 0 {
		i = c
		j = e
		goto b
	}
	if d&3 != 0 {
		i = c
		j = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l&2048 != 0 {
		i = c
		j = l
		goto b
	}
	n = l
	H = base.B2i32(l&16415 != 16389)
p:
	if H != 0 {
		goto q
	}
	I = 1
r:
	if I != 0 {
		goto s
	}
	s = n
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	S = c
	T = s
v:
	U = S
	V = T
o:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	i = U
	j = V
b:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
	y = i
	z = j
d:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	A = d
B:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = ac
	c = ad
	G = ae
	goto i
c:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = E
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 12
	m.StepsLeft = b
	return 0
j:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	k = al
	goto k
l:
	e = G
	goto m
n:
	n = e
	H = q
	goto p
q:
	I = an
	goto r
s:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(k == J) != 0 {
		goto F
	}
G:
	ar = m.G1
	if ar != 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	K = as
I:
	s = K
	goto t
F:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		B = d
		C = c
		D = n
		E = 0
		goto c
	}
	goto G
H:
	K = n
	goto I
u:
	L = s & 31
	t = 0
	N = base.B2i32(c == t) | base.B2i32(c&3 != t)
	if N == t {
		goto J
	}
	O = 1
	u = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(u) <= 5)&(int32(base.Ui32(int32(43))>>(uint(u)%32))&O) == 0 {
		v = c&O | 20
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[91])))
	v = av
e:
	if v != L {
		y = c
		z = L
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if o == 0 {
		goto K
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if aw&8220 == 0 {
		f = o
		goto f
	}
	P = o
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(P+20)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if ax&8220 != 0 {
		P = w
		goto L
	}
	f = w
f:
	if N == 0 {
		goto M
	}
	switch c {
	case 0:
		g = 18725124
		goto a
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if c&1 != 0 {
		goto P
	}
	Q = 18726620
Q:
	g = Q
a:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto R
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if ay&8220 == 0 {
		h = p
		goto g
	}
	R = p
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(R+20)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if az&8220 != 0 {
		R = x
		goto S
	}
	h = x
g:
	if h != f {
		y = h
		z = f
		goto d
	}
	S = h
	T = f
	goto v
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	v = au & 31
	goto e
K:
	f = 0
	goto f
M:
	g = c + 4
	goto a
O:
	g = 18725120
	goto a
N:
	g = 18725116
	goto a
P:
	Q = 18725052
	goto Q
R:
	h = 0
	goto g
w:
	m.StepsLeft = b
	return d
x:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	W = 1
	aC = m.G1
	if aC == W {
		B = d
		C = i
		D = j
		E = W
		goto c
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aF = *(*int32)(unsafe.Add(a, _consts[38]))
	A = aF
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, A, 16797720, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		B = A
		C = y
		D = z
		E = 2
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var al, a3, q, am, an, S, a4, a5, v, ao, ap, aq, T, ar, as, y int32
	var r, D, a6, a7, o, at, c, f, a8, E, a9, F, ba, au, G, bb int32
	var U, w, av, aw, ax, ay, V, az, aA, aB, W, aC, aD, bc, z, aE int32
	var aF, aG, X, Y, aH, aI, bd, Z, be, x, A, i, j, g, k, aa int32
	var ab, ac, H, bf, aJ, ad, aK, bg, aL, aM, bh, aN, bi, ae, bj, aO int32
	var af, aP, I, bk, aQ, aR, bl, s, d, J, ag, aS, K, bm, aT, bn int32
	var L, aU, bo, p, B, e, l, h, n, t, N, ah, u, bp, aV, ai int32
	var aW, bq, aX, aY, br, aZ, bs, bt, a0, bu, aj, bv, O, a1, a2, bw int32
	var ak, P, Q, R, C int32
	al = 0
	a3 = m.G0
	q = a3 - 32
	m.G0 = q
	am = 16824168
	an = *(*int32)(unsafe.Add(b, uint32(l2+4)))
	if an == -2 {
		c = am
		f = al
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = an
	S = 1
	a4 = *(*int32)(unsafe.Add(b, uint32(l2)))
	a5 = int32(*(*int16)(unsafe.Add(b, uint32(a4))))
	v = int32(*(*int16)(unsafe.Add(b, uint32(a5<<(uint(S)%32))+uint32(_consts[92]))))
	if v == -1250 {
		goto i
	}
	ao = (0 - v) & (v >> 31)
	ap = 162
	aq = 16979 - v
	if ap <= aq {
		goto r
	}
	T = aq
s:
	if T <= ao {
		goto i
	}
	ar = 0
	if ar < v {
		goto t
	}
	as = ar
u:
	y = ao
	r = al
	D = as << 1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 1 {
		o = r
		goto j
	}
	a6 = int32(*(*int16)(unsafe.Add(b, uint32(D)+uint32(_consts[93]))))
	if y != a6 {
		o = r
		goto j
	}
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(D)+uint32(_consts[94]))))
	if a7 == 64666 {
		o = r
		goto j
	}
	if r == 4 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(q|4+r<<2))) = y
	o = r + 1
j:
	at = y + 1
	if at < T {
		y = at
		r = o
		D = D + 2
		goto v
	}
	switch o + 2 {
	case 0:
		C = o
		goto d
	default:
	case 2:
		goto i
	}
	switch o + 3 {
	case 0:
		C = -2
		goto d
	default:
		c = am
		f = o + 1
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	}
a:
	if c&3 == 0 {
		w = c
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a8 == 0 {
		goto B
	}
	E = c + 1
	if E&3 == 0 {
		w = E
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if a9 == 0 {
		z = E
		goto f
	}
	F = c + 2
	if F&3 == 0 {
		w = F
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ba == 0 {
		z = F
		goto f
	}
	au = 3
	G = c + au
	if G&au == 0 {
		w = G
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == 0 {
		z = G
		goto f
	}
	U = c + 4
	if U&3 != 0 {
		z = U
		goto f
	}
	w = U
e:
	av = w - 5
	aw = w - 4
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = 4
	ay = av + ax
	V = aw + ax
	az = *(*int32)(unsafe.Add(b, uint32(V)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = V
		goto C
	}
	aB = ay
	W = V
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = 1
	aD = aB + aC
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bc != 0 {
		aB = aD
		W = W + aC
		goto D
	}
	z = aD
f:
	aE = z - c
E:
	aF = 1
	aG = aE - f<<(uint(aF)%32) + aF
	if f <= 0 {
		goto F
	}
	X = aG
	Y = q
	aH = f
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = 0
	bd = *(*int32)(unsafe.Add(b, uint32(Y)))
	Z = *(*int32)(unsafe.Add(b, uint32(bd<<2)+uint32(_consts[95])))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if be != 34 {
		goto b
	}
	A = aI
	j = aI
	k = Z
	x = A
	i = j
	g = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = g + 1
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	switch ab - 34 {
	case 0:
		goto H
	case 1, 2, 3, 4, 6, 7, 8, 9:
		ae = aa
		goto k
	case 5:
		goto I
	case 10:
		goto b
	default:
	}
	if ab == 92 {
		goto J
	}
	if ab != 0 {
		ae = aa
		goto k
	}
b:
	m.StepsLeft = a - 1
	bj = Fn9840(m, Z)
	b = m.M
	a = m.StepsLeft
	aO = bj
K:
	af = aO + X
	if X <= af {
		goto L
	}
	C = -2
d:
	m.G0 = q + 32
	m.StepsLeft = a
	return C
i:
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = -2
	c = 16814868
	f = S
	goto a
r:
	T = ap
	goto s
t:
	as = v
	goto u
w:
	c = 16814868
	f = S
	goto a
A:
	c = 16813327
	f = 5
	goto a
z:
	c = 16813387
	f = 4
	goto a
y:
	c = 16813441
	f = 3
	goto a
x:
	c = 16814161
	f = 2
	goto a
B:
	aE = 0
	goto E
o:
	bk = *(*int32)(unsafe.Add(b, uint32(l0)))
	if bk < I {
		goto M
	}
	bl = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = 0
	d = bl
	J = c
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ag)
	if ag != 37 {
		goto O
	}
	K = 1
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(J+K))))
	if bm != 115 {
		P = s
		Q = K
		R = K
		goto l
	}
	if f <= s {
		P = s
		Q = K
		R = 1
		goto l
	}
	aT = 2
	bn = *(*int32)(unsafe.Add(b, uint32(q+s<<(uint(aT)%32))))
	L = *(*int32)(unsafe.Add(b, uint32(bn<<(uint(aT)%32))+uint32(_consts[95])))
	aU = 0
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bo != 34 {
		goto c
	}
	B = aU
	l = aU
	n = L
	p = B
	e = l
	h = n
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = h + 1
	N = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	switch N - 34 {
	case 0:
		goto P
	case 1, 2, 3, 4, 6, 7, 8, 9:
		aj = t
		goto m
	case 5:
		goto Q
	case 10:
		goto c
	default:
	}
	if N == 92 {
		goto R
	}
	if N != 0 {
		aj = t
		goto m
	}
c:
	if d != 0 {
		goto S
	}
	m.StepsLeft = a - 1
	bw = Fn9840(m, L)
	b = m.M
	a = m.StepsLeft
	ak = bw
p:
	P = s + 1
	Q = ak
	R = 2
l:
	s = P
	d = d + Q
	J = R + J
	goto N
F:
	I = aG
	goto o
H:
	aO = i
	goto K
k:
	j = i + 1
	k = ae
	i = j
	g = k
	goto g
J:
	aN = g + 2
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if bi != 92 {
		goto b
	}
	ae = aN
	goto k
I:
	if x == 0 {
		goto T
	}
	aJ = g + 2
	ad = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = ad + 1
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(ad+aJ))))
	if bg == 39 {
		ad = aK
		goto U
	}
	if aK == x {
		goto V
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if aL == 0 {
		goto b
	}
	if aL == 39 {
		goto b
	}
	aM = g + 3
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if bh != 39 {
		goto b
	}
	j = i + 3
	k = aM
	i = j
	g = k
	goto g
T:
	ac = 0
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = ac + 1
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(ac+g+2))))
	if bf == 39 {
		ac = H
		goto W
	}
	A = H
	j = H + i
	k = H + g
	x = A
	i = j
	g = k
	goto g
V:
	A = 0
	j = x + i
	k = x + g
	x = A
	i = j
	g = k
	goto g
L:
	aP = aH - 1
	if aP != 0 {
		X = af
		Y = Y + 4
		aH = aP
		goto G
	}
	I = af
	goto o
M:
	aQ = I << 1
	if aQ < I {
		goto X
	}
	aR = aQ
Y:
	*(*int32)(unsafe.Add(b, uint32(l0))) = aR
	C = -1
	goto d
X:
	aR = 2147483647
	goto Y
O:
	aS = 1
	if ag != 0 {
		P = s
		Q = aS
		R = aS
		goto l
	}
	C = 0
	goto d
P:
	if d != 0 {
		goto Z
	}
aa:
	ak = e
	goto p
m:
	if d != 0 {
		goto ab
	}
ac:
	l = e + 1
	n = aj
	e = l
	h = n
	goto h
R:
	a0 = h + 2
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if bu != 92 {
		goto c
	}
	aj = a0
	goto m
Q:
	if p == 0 {
		goto ad
	}
	aV = h + 2
	ai = 0
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = ai + 1
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(ai+aV))))
	if bq == 39 {
		ai = aW
		goto ae
	}
	if aW == p {
		goto af
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	if aX == 0 {
		goto c
	}
	if aX == 39 {
		goto c
	}
	aY = h + 3
	br = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if br != 39 {
		goto c
	}
	if d != 0 {
		goto ag
	}
ah:
	l = e + 3
	n = aY
	e = l
	h = n
	goto h
ad:
	ah = 0
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = ah + 1
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(ah+h+2))))
	if bp == 39 {
		ah = u
		goto ai
	}
	if d == 0 {
		goto n
	}
	if u == 0 {
		goto n
	}
	if u == 0 {
		goto n
	}
	base.MemoryCopy(m, d+e, t, u)
n:
	B = u
	l = u + e
	n = u + h
	p = B
	e = l
	h = n
	goto h
af:
	if d == 0 {
		goto q
	}
	if p == 0 {
		goto q
	}
	base.MemoryCopy(m, d+e, t, p)
q:
	B = 0
	l = p + e
	n = p + h
	p = B
	e = l
	h = n
	goto h
ag:
	aZ = d + e
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(t)+2)))
	*(*uint8)(unsafe.Add(b, uint32(aZ)+2)) = uint8(bs)
	bt = int32(*(*uint16)(unsafe.Add(b, uint32(t))))
	*(*uint16)(unsafe.Add(b, uint32(aZ))) = uint16(bt)
	goto ah
ab:
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(N)
	goto ac
Z:
	bv = 0
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(bv)
	goto aa
S:
	O = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(L+O))))
	*(*uint8)(unsafe.Add(b, uint32(d+O))) = uint8(a1)
	a2 = O + 1
	if a1 != 0 {
		O = a2
		goto aj
	}
	ak = a2 - 1
	goto p
}
func Fn6441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ac, ad, ae, af, ag, q, ah, ai, aj, ak, al, am, c, f, v int32
	var w, A, B, an, ao, ap, aq, ar, as, at, g, au, P, C, av, aw int32
	var ax, ay, az, t, aA, aB, aC, aD, aE, D, E, x, Q, R, aF, aG int32
	var aH, aI, aJ, aK, aL, S, aM, aN, F, T, aO, aP, aQ, G, H, aR int32
	var U, aS, aT, V, aU, aV, aW, aX, aY, aZ, a0, u, a1, a2, a3, W int32
	var a4, d, a5, X, a6, a7, I, e, h, a8, a9, Y, ba, bb, J, bc int32
	var bd, Z, K, be, bf, bg, aa, L, bh, bi, N, bj, ab, bk, bl, i int32
	var bm, bn, bo, y, bp, bq, br, r, bs, O, bt, bu, bv, bw, j, k int32
	var l, n, o, p, bx, by, bz, bA, bB, bC, s, bD, bE, bF int32
	z = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	c = l0
	f = l1
	v = l2
	w = l3
	A = z
	B = z
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	g = z
h:
	au = m.G1
	P = 0
	if base.B2i32(au == P)|base.B2i32(g == P) != 0 {
		goto i
	}
	d = A
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	e = w
	h = B
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
n:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
b:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	J = f
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	K = J
s:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
u:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	L = K
w:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
y:
	N = L
z:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(g == 4) != 0 {
		goto A
	}
	i = N
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	y = e
D:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 5) != 0 {
		goto E
	}
	r = c
F:
	bs = m.G1
	if bs == 0 {
		goto G
	}
	O = i
H:
	bt = m.G1
	if bt == 0 {
		goto I
	}
J:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 6) != 0 {
		goto K
	}
c:
	bw = m.G1
	if bw == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+16))
	al = *(*int32)(unsafe.Add(a, uint32(q)+20))
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = ah
	f = am
	v = ai
	w = aj
	A = ak
	B = al
	goto f
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = p
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = o
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 24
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
	g = at
	goto h
i:
	C = 0
	av = m.G1
	if av == 2 {
		goto M
	}
	D = w
	E = 20
	x = 18074624
	Q = C
	R = C
N:
	aF = m.G1
	if aF == 2 {
		goto O
	}
	S = C
P:
	aM = m.G1
	if aM == 0 {
		goto Q
	}
	G = Q
	H = R
R:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(S == U) != 0 {
		goto S
	}
	V = x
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
		j = c
		k = f
		l = w
		n = A
		o = B
		p = 0
		goto a
	}
	d = W
	goto j
M:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+16))
	D = aA
	E = aB
	x = aC
	Q = aE
	R = aD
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
	u = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = G
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 20
	W = 0
	goto d
O:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	S = aL
	goto P
Q:
	aN = m.G0
	F = aN - 16
	m.G0 = F
	T = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = T
	aO = *(*int32)(unsafe.Add(a, uint32(T+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+328)))
	G = aQ
	H = F
	goto R
S:
	m.StepsLeft = b - 1
	aS = Fn4474(m, G, D, E, x)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto V
	}
	V = aS
	goto T
U:
	m.G0 = H + 16
	W = V
	goto d
k:
	X = d + 20
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if a6&1 == 0 {
		goto W
	}
	I = X
X:
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	e = I
	h = base.B2i32(f == 0)
	goto l
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	I = a7
	goto X
m:
	if h != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4467(m, d, f)
	a = m.M
	b = m.StepsLeft
	Y = 1
	ba = m.G1
	if ba == Y {
		j = c
		k = f
		l = e
		n = d
		o = h
		p = Y
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = c
	J = base.B2i32(c == 0)
	goto q
r:
	if J == 0 {
		goto Y
	}
Z:
	Z = e + 12
	*(*int32)(unsafe.Add(a, uint32(Z))) = c
	N = Z
	goto z
aa:
	K = bd
	goto s
Y:
	bd = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		goto aa
	}
	goto Z
t:
	m.StepsLeft = b - 1
	Fn4467(m, d, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = c
		k = K
		l = e
		n = d
		o = h
		p = 2
		goto a
	}
	goto u
v:
	aa = e + 12
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	L = aa
	goto w
x:
	m.StepsLeft = b - 1
	Fn4467(m, d, c)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = c
		k = L
		l = e
		n = d
		o = h
		p = 3
		goto a
	}
	goto y
A:
	ab = 1
	m.StepsLeft = b - 1
	bk = Fn4475(m, ab, 48)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == ab {
		j = c
		k = N
		l = e
		n = d
		o = h
		p = 4
		goto a
	}
	i = bk
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = v
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bo = bn&240 | 10
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bo)
	y = e + 16
	goto D
E:
	m.StepsLeft = b - 1
	bq = Fn8691(m, v, c, 0, i)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		j = c
		k = i
		l = y
		n = d
		o = h
		p = 5
		goto a
	}
	r = bq
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	O = base.B2i32(r == 0)
	goto H
I:
	if O != 0 {
		goto c
	}
	if r&3 != 0 {
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn4467(m, d, r)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = r
		k = O
		l = y
		n = d
		o = h
		p = 6
		goto a
	}
	goto c
L:
	m.StepsLeft = b
	return d
}
func Fn6608(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, a9, ba, bb, bc, bd, e, be, bf, bg, bh, bi, bj, bk, d, i int32
	var aA, aB, R, S, aC, bl, bm, bn, bo, bp, bq, br, j, bs, bt, aD int32
	var aE, w, b, T, bu, U, bv, V, x, k, l, bw, y, bx, aF, aG int32
	var by, bz, bA, bB, bC, z, bD, bE, bF, bG, W, X, p, aH, bH, bI int32
	var bJ, bK, bL, bM, bN, aI, bO, bP, Y, Z, bQ, aJ, bR, bS, aK, bT int32
	var bU, bV, bW, bX, bY, bZ, A, b0, b1, b2, aL, b3, aa, b4, ab, b5 int32
	var B, b6, aM, b7, b8, b9, ca, cb, C, cc, cd, ce, cf, ac, ad, q int32
	var aN, cg, ch, ci, cj, ck, cl, cm, aO, cn, co, ae, af, cp, aP, cq int32
	var cr, aQ, cs, ct, cu, cv, cw, cx, cy, D, cz, cA, cB, aR, aS, cC int32
	var aT, ag, ah, E, cD, aU, f, F, cE, cF, ai, n, o, cG, G, cH int32
	var aV, cI, cJ, cK, cL, cM, H, cN, cO, cP, cQ, aj, ak, r, aW, cR int32
	var cS, cT, cU, cV, cW, cX, aX, cY, cZ, al, am, c0, aY, c1, c2, aZ int32
	var c3, c4, c5, c6, c7, c8, c9, I, da, db, dc, a0, dd, an, de, ao int32
	var df, J, dg, a1, dh, di, dj, dk, dl, K, dm, dn, do, dp, ap, aq int32
	var L, a2, dq, dr, ds, dt, du, dv, dw, a3, dx, dy, ar, as, dz, a4 int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, N, dJ, dK, dL, dM, at, au int32
	var av, dN, dO, a5, dP, dQ, dR, dS, dT, O, dU, dV, dW, dX, aw, ax int32
	var P, a6, dY, dZ, d0, d1, d2, d3, d4, a7, d5, d6, ay, az, d7, a8 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, Q, eh, ei, ej, ek, el, s int32
	var t, u, v, em, en, eo, ep, eq, er, g, es, et, eu int32
	_, _ = dA, d8
	h = 0
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	d = l0
	i = l1
	aA = h
	aB = h
	R = h
	S = h
	aC = h
k:
	bl = m.G1
	if bl == 2 {
		goto l
	}
	j = h
m:
	bs = m.G1
	if bs == 0 {
		goto n
	}
	w = aA
	b = aB
	T = aC
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	x = w
	k = R
	l = S
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	y = x
s:
	bx = m.G1
	aF = 0
	if base.B2i32(bx == aF)|base.B2i32(j == aF) != 0 {
		goto t
	}
	aa = y
u:
	b4 = m.G1
	if b4 == 0 {
		ag = aa
		ah = k
		E = l
		goto b
	}
	ab = aa
v:
	b5 = m.G1
	if b5 == 0 {
		goto w
	}
	B = ab
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	aT = B
z:
	ag = aT
	ah = k
	E = l
b:
	cD = m.G1
	if cD == 0 {
		goto A
	}
	f = ag
	F = ah
B:
	cE = m.G1
	if cE == 0 {
		goto C
	}
	n = F
	o = E
D:
	cG = m.G1
	if cG == 0 {
		goto E
	}
	G = f
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	an = G
H:
	de = m.G1
	if de == 0 {
		at = an
		au = n
		av = o
		goto c
	}
	ao = an
I:
	df = m.G1
	if df == 0 {
		goto J
	}
	J = ao
K:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(j == 3) != 0 {
		goto L
	}
M:
	at = J
	au = n
	av = o
c:
	dN = m.G1
	if dN == 0 {
		goto N
	}
O:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(j == 4) != 0 {
		goto P
	}
d:
	el = m.G1
	if el == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 28
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = be
	i = bk
	aA = bf
	aB = bg
	R = bh
	S = bi
	aC = bj
	goto k
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = v
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 28
	m.StepsLeft = c
	return 0
l:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	j = br
	goto m
n:
	bt = m.G0
	aD = bt - 80
	m.G0 = aD
	aE = i & 255
	w = base.B2i32(aE != 127)
	b = aD
	T = aE
	goto o
p:
	if w != 0 {
		ag = w
		ah = R
		E = S
		goto b
	}
	U = int32(uint32(i)>>8) & 255
	if uint32(U) <= 31 {
		goto R
	}
	V = 0
S:
	x = U
	k = V
	l = base.B2i32(V == 0)
	goto q
R:
	bv = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[96])))
	V = bv
	goto S
r:
	if l != 0 {
		ab = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	y = b - -64
	goto s
t:
	aG = 0
	by = m.G1
	if by == 2 {
		goto T
	}
	W = d
	X = 16969974
	p = y
	aH = aG
U:
	bH = m.G1
	if bH == 2 {
		goto V
	}
	aI = aG
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	Z = aH
Y:
	bQ = m.G1
	aJ = 0
	if base.B2i32(bQ == aJ)|base.B2i32(aI == aJ) != 0 {
		goto Z
	}
	aK = p
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b3 = m.G1
	if b3 == 1 {
		s = y
		t = k
		u = l
		v = 0
		goto a
	}
	aa = aL
	goto u
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	W = bD
	X = bE
	p = bF
	aH = bG
	goto U
ac:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Z
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	aL = 0
	goto e
V:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aI = bN
	goto W
X:
	bP = m.G0
	Y = bP - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = p
	Z = Y
	goto Y
Z:
	m.StepsLeft = c - 1
	bR = Fn7440(m, W, X, p)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto ac
	}
	aK = bR
	goto aa
ab:
	m.G0 = Z + 16
	aL = aK
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	B = b + 48
	goto x
y:
	aM = 0
	b7 = m.G1
	if b7 == 2 {
		goto ad
	}
	ac = d
	ad = 16905588
	q = B
	aN = aM
ae:
	cg = m.G1
	if cg == 2 {
		goto af
	}
	aO = aM
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	af = aN
ai:
	cp = m.G1
	aP = 0
	if base.B2i32(cp == aP)|base.B2i32(aO == aP) != 0 {
		goto aj
	}
	aQ = q
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = 1
	cC = m.G1
	if cC == aS {
		s = B
		t = k
		u = l
		v = aS
		goto a
	}
	aT = aR
	goto z
ad:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	cd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ac = cc
	ad = cd
	q = ce
	aN = cf
	goto ae
am:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = af
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	aR = 0
	goto f
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aO = cm
	goto ag
ah:
	co = m.G0
	ae = co - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = q
	af = ae
	goto ai
aj:
	m.StepsLeft = c - 1
	cq = Fn7440(m, ac, ad, q)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto am
	}
	aQ = cq
	goto ak
al:
	m.G0 = af + 16
	aR = aQ
	goto f
A:
	aU = i & 127
	f = aU
	F = base.B2i32(125 < uint32(aU-1))
	goto B
C:
	if F != 0 {
		at = f
		au = F
		av = E
		goto c
	}
	if uint32(f) <= 31 {
		goto an
	}
	ai = 0
ao:
	n = ai
	o = base.B2i32(ai == 0)
	goto D
an:
	cF = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[96])))
	ai = cF
	goto ao
E:
	if o != 0 {
		ao = f
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	G = b + 32
	goto F
G:
	aV = 0
	cI = m.G1
	if cI == 2 {
		goto ap
	}
	aj = d
	ak = 16969982
	r = G
	aW = aV
aq:
	cR = m.G1
	if cR == 2 {
		goto ar
	}
	aX = aV
as:
	cY = m.G1
	if cY == 0 {
		goto at
	}
	am = aW
au:
	c0 = m.G1
	aY = 0
	if base.B2i32(c0 == aY)|base.B2i32(aX == aY) != 0 {
		goto av
	}
	aZ = r
aw:
	c3 = m.G1
	if c3 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dd = m.G1
	if dd == 1 {
		s = G
		t = n
		u = o
		v = 2
		goto a
	}
	an = a0
	goto H
ap:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(H)))
	cO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aj = cN
	ak = cO
	r = cP
	aW = cQ
	goto aq
ay:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aj
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = am
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	a0 = 0
	goto g
ar:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aX = cX
	goto as
at:
	cZ = m.G0
	al = cZ - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = r
	am = al
	goto au
av:
	m.StepsLeft = c - 1
	c1 = Fn7440(m, aj, ak, r)
	a = m.M
	c = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto ay
	}
	aZ = c1
	goto aw
ax:
	m.G0 = am + 16
	a0 = aZ
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	J = b + 16
	goto K
L:
	a1 = 0
	dh = m.G1
	if dh == 2 {
		goto az
	}
	ap = d
	aq = 16905596
	L = J
	a2 = a1
aA:
	dq = m.G1
	if dq == 2 {
		goto aB
	}
	a3 = a1
aC:
	dx = m.G1
	if dx == 0 {
		goto aD
	}
	as = a2
aE:
	dz = m.G1
	a4 = 0
	if base.B2i32(dz == a4)|base.B2i32(a3 == a4) != 0 {
		goto aF
	}
aG:
	dC = m.G1
	if dC == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		s = J
		t = n
		u = o
		v = 3
		goto a
	}
	goto M
az:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(K)))
	dn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	do = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ap = dm
	aq = dn
	L = do
	a2 = dp
	goto aA
aI:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ap
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = as
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	goto h
aB:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	a3 = dw
	goto aC
aD:
	dy = m.G0
	ar = dy - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = L
	as = ar
	goto aE
aF:
	m.StepsLeft = c - 1
	dA = Fn7440(m, ap, aq, L)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aI
	}
	goto aG
aH:
	m.G0 = as + 16
	goto h
N:
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(i)>>8) & 255
	goto O
P:
	a5 = 0
	dP = m.G1
	if dP == 2 {
		goto aJ
	}
	aw = d
	ax = 16905304
	P = b
	a6 = a5
aK:
	dY = m.G1
	if dY == 2 {
		goto aL
	}
	a7 = a5
aM:
	d5 = m.G1
	if d5 == 0 {
		goto aN
	}
	az = a6
aO:
	d7 = m.G1
	a8 = 0
	if base.B2i32(d7 == a8)|base.B2i32(a7 == a8) != 0 {
		goto aP
	}
aQ:
	ea = m.G1
	if ea == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ek = m.G1
	if ek == 1 {
		s = at
		t = au
		u = av
		v = 4
		goto a
	}
	goto d
aJ:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(O)))
	dV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aw = dU
	ax = dV
	P = dW
	a6 = dX
	goto aK
aS:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = az
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 16
	goto i
aL:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	a7 = d4
	goto aM
aN:
	d6 = m.G0
	ay = d6 - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = P
	az = ay
	goto aO
aP:
	m.StepsLeft = c - 1
	d8 = Fn7440(m, aw, ax, P)
	a = m.M
	c = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		goto aS
	}
	goto aQ
aR:
	m.G0 = az + 16
	goto i
Q:
	m.G0 = b + 80
	m.StepsLeft = c
	return d
}
func Fn6777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ay, az, aA, aB, aC, h, aD, aE, aF, aG, aH, aI, n, f, d int32
	var Z, aa, G, aJ, aK, aL, aM, aN, aO, aP, i, aQ, aR, ab, v, e int32
	var aS, aT, ac, H, aU, aV, aW, aX, aY, I, aZ, a0, a1, o, ad, ae int32
	var a2, a3, a4, a5, a6, a7, a8, af, a9, ag, ba, w, x, bb, ah, J int32
	var bc, bd, g, be, K, ai, bf, aj, ak, bg, bh, bi, bj, bk, bl, L int32
	var bm, bn, bo, al, bp, am, an, N, bq, br, y, j, bs, bt, bu, bv int32
	var bw, bx, z, by, bz, bA, bB, A, O, P, Q, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, ao, ap, bK, bL, aq, bM, bN, bO, bP, bQ, bR, bS, B int32
	var bT, bU, bV, ar, as, bW, c, bX, C, bY, at, k, bZ, D, au, b0 int32
	var av, R, S, T, U, b1, b2, b3, E, V, b4, b5, F, b6, b7, b8 int32
	var aw, W, ax, b9, ca, X, Y, cb, cc, cd, p, q, r, s, t, ce int32
	var cf, cg, ch, ci, cj, l, ck, cl, cm int32
	u = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	n = l0
	f = l1
	d = l2
	Z = u
	aa = u
	G = u
g:
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	i = u
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	v = Z
	e = aa
k:
	aS = m.G1
	if aS|v != 0 {
		goto l
	}
	an = 1
	N = d<<(uint(an)%32) | an
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	y = N
	j = G
o:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	c = n
q:
	bX = m.G1
	if bX != 0 {
		goto r
	}
	C = base.B2i32(c == 0)
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	T = C
	U = j
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	E = T
	V = U
y:
	b4 = m.G1
	if b4 == 0 {
		goto z
	}
	F = c
A:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	b8 = m.G1
	if b8 == 0 {
		goto D
	}
	aw = F
	W = E
	ax = V
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	X = aw
	Y = f
G:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	cd = m.G1
	if cd == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = aD
	f = aI
	d = aE
	Z = aF
	aa = aG
	G = aH
	goto g
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = t
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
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
	i = aP
	goto i
j:
	aR = m.G0
	ab = aR - 32
	m.G0 = ab
	v = base.B2i32(d+1073741824 < 0)
	e = ab
	goto k
l:
	aT = m.G1
	ac = 0
	if base.B2i32(aT == ac)|base.B2i32(i == ac) != 0 {
		goto K
	}
	am = v
L:
	N = am
	goto m
K:
	H = 0
	aU = m.G1
	if aU == 2 {
		goto M
	}
	o = d
	ad = H
	ae = H
N:
	a2 = m.G1
	if a2 == 2 {
		goto O
	}
	af = H
P:
	a9 = m.G1
	if a9 == 0 {
		goto Q
	}
	w = ad
	x = ae
R:
	bb = m.G1
	ah = 0
	if base.B2i32(bb == ah)|base.B2i32(af == ah) != 0 {
		goto S
	}
	g = w
T:
	be = m.G1
	if be == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = m.G1
	if bp == 1 {
		p = n
		q = f
		r = v
		s = G
		t = 0
		goto a
	}
	am = al
	goto L
M:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	o = aZ
	ad = a0
	ae = a1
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
	L = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = x
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	al = 0
	goto d
O:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	af = a8
	goto P
Q:
	ag = o >> 31
	ba = *(*int32)(unsafe.Add(a, _consts[26]))
	w = ba
	x = ag ^ o - ag
	goto R
S:
	J = 1
	m.StepsLeft = b - 1
	bc = Fn3252(m, w, J, J)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == J {
		goto V
	}
	g = bc
	goto T
U:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K&16384 != 0 {
		goto W
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = x
	aj = K
	ak = 1
X:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = ak
	if o < 0 {
		goto Y
	}
Z:
	al = g
	goto d
W:
	ai = K&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	aj = ai
	ak = x
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(g))) = aj & -8193
	goto Z
n:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = N
	br = *(*int32)(unsafe.Add(a, _consts[97]))
	y = br
	j = e + 28
	goto o
p:
	bt = m.G1
	if bt == 2 {
		goto aa
	}
	A = n
	O = y
	P = 1
	Q = j
ab:
	bC = m.G1
	bD = m.G1
	if bD == 2 {
		goto ac
	}
	ao = 0
ad:
	if base.B2i32(bC == 0)|base.B2i32(ao == 0) != 0 {
		goto ae
	}
	aq = A
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = 1
	bW = m.G1
	if bW == as {
		p = n
		q = f
		r = y
		s = j
		t = as
		goto a
	}
	c = ar
	goto q
aa:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = by
	O = bz
	P = bA
	Q = bB
	goto ab
ah:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ap
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Q
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	ar = 0
	goto e
ac:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ao = bJ
	goto ad
ae:
	ap = 0
	m.StepsLeft = b - 1
	bK = Fn8649(m, A, O, P, Q, ap)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto ah
	}
	aq = bK
	goto af
ag:
	ar = aq
	goto e
r:
	C = y
	goto s
t:
	if C != 0 {
		R = C
		S = j
		goto b
	}
	at = c & 3
	if at != 0 {
		R = at
		S = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = base.B2i32(k&31 != 5)
	if k&31 != 5 {
		R = bZ
		S = k
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if D < d {
		E = D
		V = k
		goto y
	}
	if d < D {
		aw = c
		W = D
		ax = k
		goto E
	}
	if f == 0 {
		goto c
	}
	au = c + 16
	if k&8192 != 0 {
		goto ai
	}
	av = au
aj:
	if d == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, f, av, d)
c:
	m.G0 = e + 32
	m.StepsLeft = b
	return c
b:
	T = R
	U = S
	goto u
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(au)))
	av = b0
	goto aj
v:
	m.StepsLeft = b - 1
	Fn3996(m, c, 5)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		p = c
		q = f
		r = T
		s = U
		t = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	b5 = *(*int32)(unsafe.Add(a, _consts[98]))
	F = b5
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16894268, e)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		p = F
		q = f
		r = E
		s = V
		t = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = W
	ca = *(*int32)(unsafe.Add(a, _consts[98]))
	X = ca
	Y = e + 16
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16894428, Y)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = X
		q = Y
		r = W
		s = ax
		t = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, R, S, T, U, V, g, W, X, Y, Z, aa, ab, b, e, d int32
	var v, C, D, ac, ad, ae, af, ag, ah, ai, h, aj, ak, E, k, l int32
	var al, w, x, am, F, G, an, ao, s, ap, f, aq, ar, as, at, y int32
	var au, av, z, aw, ax, ay, t, az, aA, H, i, aB, aC, A, I, J int32
	var aD, aE, aF, K, L, aG, N, O, P, Q, aH, aI, B, aJ, aK, aL int32
	var n, o, p, q, r, aM, aN, aO, aP, aQ, aR, j, aS, aT, aU int32
	u = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	b = l0
	e = l1
	d = l2
	v = l3
	C = u
	D = u
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	h = u
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	k = C
	l = D
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	x = k
l:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(h == F) != 0 {
		goto m
	}
	s = x
n:
	ap = m.G1
	if base.B2i32(ap == 0)&base.B2i32(s == 2) != 0 {
		N = b
		O = e
		P = d
		Q = s
		goto o
	}
	f = s
c:
	aq = m.G1
	if aq == 0 {
		goto p
	}
q:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	z = e
s:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	t = z
u:
	az = m.G1
	aA = m.G1
	if aA != 0 {
		goto v
	}
	if b == 0 {
		goto d
	}
	if b&3 != 0 {
		goto d
	}
	i = b + 4
b:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = *(*int32)(unsafe.Add(a, _consts[99]))
	A = i
	I = base.B2i32(aB != aC)
w:
	if I != 0 {
		goto x
	}
	J = 1
y:
	if J != 0 {
		goto z
	}
	L = b
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	N = L
	O = t
	P = A
	Q = f
o:
	aH = m.G1
	if aH == 0 {
		goto C
	}
	B = N
D:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 4) != 0 {
		goto E
	}
F:
	aL = m.G1
	if aL == 0 {
		goto G
	}
	m.StepsLeft = c
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = W
	e = ab
	d = X
	v = Y
	C = Z
	D = aa
	goto f
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = r
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 24
	m.StepsLeft = c
	return
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	h = ai
	goto h
i:
	ak = m.G0
	E = ak - 16
	m.G0 = E
	k = base.B2i32(d == 2)
	l = E
	goto j
k:
	if k != 0 {
		f = k
		goto c
	}
	if e == 2 {
		f = k
		goto c
	}
	w = e & d & 1
	if w != 0 {
		f = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	x = w
	goto l
m:
	G = 1
	m.StepsLeft = c - 1
	an = Fn8625(m, e, 135, G, l)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == G {
		n = b
		o = e
		p = d
		q = x
		r = 0
		goto a
	}
	s = an
	goto n
p:
	if v&5 != 0 {
		goto H
	}
I:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = as | 1073741824
	goto q
H:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar | -2147483648
	goto I
r:
	y = 1
	m.StepsLeft = c - 1
	au = Fn7894(m, b, y, e)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == y {
		n = b
		o = e
		p = d
		q = f
		r = y
		goto a
	}
	z = au
	goto s
t:
	m.StepsLeft = c - 1
	ax = Fn7894(m, b, 3, d)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		n = b
		o = z
		p = d
		q = f
		r = 2
		goto a
	}
	t = ax
	goto u
v:
	A = d
	I = t
	goto w
d:
	switch b {
	case 0:
		i = 18725124
		goto b
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if b&1 != 0 {
		goto L
	}
	H = 18726620
M:
	i = H
	goto b
K:
	i = 18725120
	goto b
J:
	i = 18725116
	goto b
L:
	H = 18725052
	goto M
x:
	J = az
	goto y
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
	K = b
O:
	L = K
	goto A
N:
	m.StepsLeft = c - 1
	aE = Fn6077(m, b)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		n = b
		o = t
		p = A
		q = f
		r = 3
		goto a
	}
	K = aE
	goto O
B:
	m.G0 = l + 16
	m.StepsLeft = c
	return
C:
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	B = aI
	goto D
E:
	m.StepsLeft = c - 1
	Fn3993(m, B, 16883852, 0)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		n = B
		o = O
		p = P
		q = Q
		r = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6852(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var G, ay, az, aA, aB, aC, p, aD, aE, aF, aG, b, c, af, ag, aH int32
	var aI, aJ, aK, aL, aM, aN, k, aO, aP, H, I, l, aQ, aR, ah, q int32
	var aS, ai, aT, n, aU, h, aV, aW, aj, aX, aY, J, K, aZ, ak, a0 int32
	var a1, L, a2, g, al, a3, a4, am, an, a5, a6, N, O, a7, P, a8 int32
	var a9, ba, bb, bc, r, bd, be, bf, bg, o, s, Q, R, bh, bi, bj int32
	var bk, bl, bm, bn, t, bo, ao, bp, bq, i, br, u, bs, ap, aq, S int32
	var bt, bu, ar, bv, T, bw, U, bx, by, bz, V, W, X, Y, bA, bB int32
	var bC, bD, bE, bF, v, bG, bH, bI, Z, as, bJ, aa, bK, d, f, bL int32
	var w, bM, bN, bO, bP, bQ, bR, x, bS, bT, bU, bV, y, ab, ac, ad int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, at, au, b4, b5, av, b6, b7, b8 int32
	var b9, ca, cb, cc, z, cd, ce, cf, aw, cg, A, ch, ci, ae, cj, ck int32
	var cl, ax, j, cm, B, C, D, E, cn, co, cp, cq, cr, cs, F, ct int32
	var cu, cv int32
	G = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	b = l0
	c = l1
	af = G
	ag = G
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	k = G
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	I = af
	l = ag
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	q = I
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	n = q
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	K = n
s:
	aZ = m.G1
	ak = 0
	if base.B2i32(aZ == ak)|base.B2i32(k == ak) != 0 {
		goto t
	}
	L = b
u:
	a2 = m.G1
	if a2 == 0 {
		j = L
		goto b
	}
	g = L
	al = K
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	O = al
x:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	aa = g
z:
	bK = m.G1
	if bK == 0 {
		j = aa
		goto b
	}
	d = aa
	f = O
a:
	bL = m.G1
	if bL != 0 {
		goto A
	}
	w = l + 12
B:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	A = w
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	ae = f
F:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	ax = d
H:
	j = ax
b:
	cm = m.G1
	if cm == 0 {
		goto I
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
	p = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = aD
	c = aG
	af = aE
	ag = aF
	goto i
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	m.StepsLeft = e
	return 0
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	k = aN
	goto k
l:
	aP = m.G0
	H = aP - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c
	I = base.B2i32(b&c&1 == 0)
	l = H
	goto m
n:
	if I != 0 {
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if aR&1 != 0 {
		goto f
	}
	if c < b {
		goto J
	}
	if b < c {
		goto K
	}
	ah = 0
L:
	j = ah
	goto b
f:
	q = base.B2i32(b == 0)
	goto o
J:
	j = 1
	goto b
K:
	ah = -1
	goto L
p:
	if q != 0 {
		d = b
		f = q
		goto a
	}
	ai = b & 3
	if ai != 0 {
		d = b
		f = ai
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	n = aT&31 - 4
	goto q
r:
	switch n {
	case 0:
		g = b
		al = n
		goto v
	case 1:
	default:
		d = b
		f = n
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != aV {
		d = b
		f = h
		goto a
	}
	if c == 0 {
		d = b
		f = h
		goto a
	}
	if c&3 != 0 {
		d = b
		f = h
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&31 != 5 {
		d = b
		f = h
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aX = base.B2i32(aj != h)
	if aj != h {
		d = b
		f = aX
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	J = aY & 4
	if J != 0 {
		d = b
		f = J
		goto a
	}
	K = J
	goto s
t:
	m.StepsLeft = e - 1
	a0 = Fn7640(m, b, c)
	a = m.M
	e = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		B = b
		C = c
		D = K
		E = 0
		goto c
	}
	L = a0
	goto u
w:
	a4 = base.B2i32(c == 0)
	if c == 0 {
		d = g
		f = a4
		goto a
	}
	am = c & 3
	if am != 0 {
		d = g
		f = am
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = base.B2i32(an&31 != 4)
	if an&31 != 4 {
		d = g
		f = a5
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	N = a6 & 2
	if N != 0 {
		d = g
		f = N
		goto a
	}
	O = N
	goto x
y:
	P = 0
	a8 = m.G1
	if a8 == 2 {
		goto M
	}
	o = g
	s = c
	Q = P
	R = P
N:
	bh = m.G1
	if bh == 2 {
		goto O
	}
	t = P
P:
	bo = m.G1
	ao = 0
	if base.B2i32(bo == ao)|base.B2i32(t == ao) != 0 {
		goto Q
	}
	i = Q
R:
	br = m.G1
	if br != 0 {
		goto S
	}
	u = base.B2i32(i == 2)
T:
	bs = m.G1
	if bs == 0 {
		goto U
	}
	S = o
V:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(t == 1) != 0 {
		goto W
	}
	T = S
X:
	bw = m.G1
	if bw == 0 {
		goto Y
	}
	U = T
Z:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(t == 2) != 0 {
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
	as = 1
	bJ = m.G1
	if bJ == as {
		B = g
		C = c
		D = O
		E = as
		goto c
	}
	aa = Z
	goto z
M:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	be = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = bd
	s = bg
	Q = be
	R = bf
	goto N
e:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = Y
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = X
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	Z = 0
	goto d
O:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	t = bn
	goto P
Q:
	m.StepsLeft = e - 1
	bp = Fn5900(m, o, s)
	a = m.M
	e = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		V = o
		W = Q
		X = R
		Y = 0
		goto e
	}
	i = bp
	goto R
S:
	u = R
	goto T
U:
	if u != 0 {
		U = o
		goto Z
	}
	ap = 0
	aq = base.B2i32(i&1 == ap)
	if aq != ap {
		S = aq
		goto V
	}
	Z = i >> 1
	goto d
W:
	m.StepsLeft = e - 1
	bu = Fn5901(m, i)
	a = m.M
	e = m.StepsLeft
	ar = 1
	bv = m.G1
	if bv == ar {
		V = S
		W = i
		X = u
		Y = ar
		goto e
	}
	T = bu
	goto X
Y:
	Z = T
	goto d
aa:
	m.StepsLeft = e - 1
	Fn3479(m, U, s, 16850235)
	a = m.M
	e = m.StepsLeft
	by = m.G1
	if by == 1 {
		V = U
		W = i
		X = u
		Y = 2
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	w = c
	goto B
C:
	bN = m.G1
	if bN == 2 {
		goto ad
	}
	y = d
	ab = 135
	ac = 1
	ad = w
ae:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto af
	}
	at = 0
ag:
	if base.B2i32(bW == 0)|base.B2i32(at == 0) != 0 {
		goto ah
	}
	av = y
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cg = m.G1
	if cg == 1 {
		B = d
		C = w
		D = f
		E = 2
		goto c
	}
	A = aw
	goto D
ad:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bS
	ab = bT
	ac = bU
	ad = bV
	goto ae
ak:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ad
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	aw = 0
	goto g
af:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	at = b3
	goto ag
ah:
	au = 1
	m.StepsLeft = e - 1
	b4 = Fn8649(m, y, ab, ac, ad, au)
	a = m.M
	e = m.StepsLeft
	b5 = m.G1
	if b5 == au {
		goto ak
	}
	av = b4
	goto ai
aj:
	aw = av
	goto g
E:
	if A != 2 {
		ci = *(*int32)(unsafe.Add(a, uint32(l)+12))
		ae = ci
		goto F
	}
	j = 2147483647
	goto b
G:
	m.StepsLeft = e - 1
	ck = Fn3263(m, A, d, ae)
	a = m.M
	e = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		B = d
		C = A
		D = ae
		E = 3
		goto c
	}
	ax = ck
	goto H
I:
	m.G0 = l + 16
	m.StepsLeft = e
	return j
}
func Fn6872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bO, bP, bQ, bR, bS, v, bT, bU, bV, bW, bX, g, j, c, aB int32
	var aC, bY, bZ, b0, b1, b2, b3, b4, h, b5, b6, aD, X, B, b7, b8 int32
	var aE, b9, Y, aF, w, ca, aG, aH, cb, cc, cd, ce, cf, aI, cg, ch int32
	var x, aJ, ci, cj, ck, cl, cm, cn, co, Z, cp, C, cq, aK, aL, aM int32
	var aN, aO, aa, D, cr, aP, cs, ct, ab, cu, E, aQ, cv, cw, aR, cx int32
	var aS, cy, aT, aU, aV, cz, cA, cB, cC, cD, cE, aW, cF, cG, cH, F int32
	var cI, G, cJ, aX, cK, cL, cM, cN, cO, aY, cP, cQ, y, aZ, cR, cS int32
	var cT, cU, cV, cW, cX, ac, cY, H, cZ, a0, a1, a2, a3, a4, ad, I int32
	var c0, a5, c1, c2, ae, c3, J, a6, c4, c5, a7, c6, a8, c7, a9, ba int32
	var bb, c8, c9, da, db, dc, dd, bc, de, df, dg, K, bd, dh, af, di int32
	var ag, k, be, dj, ah, ai, bf, dk, aj, bg, bh, dl, bi, bj, bk, ak int32
	var al, bl, dm, bm, z, r, bn, f, e, am, dn, bo, L, do, an, dp int32
	var dq, dr, ds, dt, s, du, dv, dw, dx, dy, dz, ao, N, O, P, bp int32
	var bq, dA, dB, dC, dD, dE, dF, dG, ap, dH, dI, aq, br, dJ, dK, dL int32
	var Q, R, ar, dM, bs, bt, dN, dO, i, dP, dQ, bu, S, T, as, dR int32
	var bv, bw, bx, dS, by, bz, bA, bB, dT, bC, dU, dV, bD, bE, bF, bG int32
	var dW, dX, dY, dZ, d0, d1, t, d2, d3, d4, bH, d5, d, d6, u, d7 int32
	var d8, d9, ea, U, eb, at, au, ec, ed, av, ee, V, ef, eg, eh, ei int32
	var ej, aw, ax, ay, az, ek, bI, el, em, en, eo, ep, eq, er, bJ, es int32
	var et, eu, ev, ew, ex, ey, bK, ez, eA, aA, eB, bL, bM, eC, eD, eE int32
	var eF, eG, eH, eI, bN, eJ, eK, eL, eM, eN, eO, eP, l, n, o, p int32
	var q, eQ, eR, eS, eT, eU, eV, A, eW, eX, eY int32
	W = 0
	bO = m.G1
	if bO == 2 {
		goto r
	}
	g = l0
	j = l1
	c = l2
	aB = W
	aC = W
s:
	bY = m.G1
	if bY == 2 {
		goto t
	}
	h = W
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	X = aB
	B = aC
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	w = X
y:
	ca = m.G1
	aG = 0
	if base.B2i32(ca == aG)|base.B2i32(h == aG) != 0 {
		goto z
	}
	G = j
A:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	af = c
C:
	di = m.G1
	if di == 0 {
		f = G
		e = af
		am = w
		goto i
	}
	ag = G
	k = af
	be = w
D:
	dj = m.G1
	if dj == 0 {
		goto E
	}
	bn = be
F:
	f = ag
	e = k
	am = bn
i:
	dn = m.G1
	if dn == 0 {
		goto G
	}
	L = am
H:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	d = g
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	u = L
L:
	d7 = m.G1
	if d7 == 0 {
		goto M
	}
N:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
f:
	ea = m.G1
	if ea == 0 {
		goto P
	}
	U = f
Q:
	eb = m.G1
	if eb == 0 {
		goto R
	}
	au = U
S:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	av = au
j:
	ee = m.G1
	if ee != 0 {
		goto V
	}
	V = base.B2i32(d == 0)
W:
	ef = m.G1
	if ef == 0 {
		goto X
	}
Y:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
c:
	ej = m.G1
	if ej == 0 {
		goto aa
	}
	aw = d
	ax = V
	ay = e
	az = u
k:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
ac:
	eP = m.G1
	if eP == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = bT
	j = bX
	c = bU
	aB = bV
	aC = bW
	goto s
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = q
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = B
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	m.StepsLeft = b
	return 0
t:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	h = b4
	goto u
v:
	b6 = m.G0
	aD = b6 - 16
	m.G0 = aD
	X = base.B2i32(c&1 == 0)
	B = aD
	goto w
x:
	if X == 0 {
		goto ae
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Y = b9 & 32
	if Y != 0 {
		ag = j
		k = c
		be = Y
		goto D
	}
	aF = Y
af:
	w = aF
	goto y
ae:
	b8 = base.B2i32(c < 0)
	if c < 0 {
		aF = b8
		goto af
	}
	aE = base.B2i32(c != 1)
	if c != 1 {
		f = j
		e = c
		am = aE
		goto i
	}
	aw = g
	ax = j
	ay = c
	az = aE
	goto k
z:
	aH = 0
	cb = m.G1
	if cb == 2 {
		goto ag
	}
	x = j
	aJ = aH
ah:
	ci = m.G1
	if ci == 2 {
		goto ai
	}
	Z = aH
aj:
	cp = m.G1
	if cp != 0 {
		goto ak
	}
	C = base.B2i32(x&1 == 0)
al:
	cq = m.G1
	if cq == 0 {
		goto am
	}
	aa = x
	D = C
an:
	cr = m.G1
	aP = 0
	if base.B2i32(cr == aP)|base.B2i32(Z == aP) != 0 {
		goto ao
	}
	ab = aa
ap:
	cu = m.G1
	if cu == 0 {
		goto aq
	}
	E = ab
	aQ = D
ar:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(Z == 1) != 0 {
		goto as
	}
	aS = E
at:
	cy = m.G1
	if cy == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cI = m.G1
	if cI == 1 {
		l = g
		n = j
		o = c
		p = w
		q = 0
		goto a
	}
	G = F
	goto A
ag:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aI)))
	ch = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	x = cg
	aJ = ch
	goto ah
l:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aV
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	F = 0
	goto d
ai:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	Z = co
	goto aj
ak:
	C = aJ
	goto al
am:
	if C != 0 {
		E = x
		aQ = C
		goto ar
	}
	aK = 0
	aL = x >> 1
	aM = aK - aL
	aN = base.B2i32(aL == -1073741824)
	if aN != aK {
		aa = aN
		D = aM
		goto an
	}
	aO = 1
	F = aM<<(uint(aO)%32) | aO
	goto d
ao:
	m.StepsLeft = b - 1
	cs = Fn3269(m, D)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		aT = aa
		aU = D
		aV = 0
		goto l
	}
	ab = cs
	goto ap
aq:
	F = ab
	goto d
as:
	m.StepsLeft = b - 1
	cw = Fn3308(m, E)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cx = m.G1
	if cx == aR {
		aT = E
		aU = aQ
		aV = aR
		goto l
	}
	aS = cw
	goto at
au:
	F = aS
	goto d
B:
	aX = 0
	cK = m.G1
	if cK == 2 {
		goto av
	}
	y = c
	aZ = aX
aw:
	cR = m.G1
	if cR == 2 {
		goto ax
	}
	ac = aX
ay:
	cY = m.G1
	if cY != 0 {
		goto az
	}
	H = base.B2i32(y&1 == 0)
aA:
	cZ = m.G1
	if cZ == 0 {
		goto aB
	}
	ad = y
	I = H
aC:
	c0 = m.G1
	a5 = 0
	if base.B2i32(c0 == a5)|base.B2i32(ac == a5) != 0 {
		goto aD
	}
	ae = ad
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
	J = ae
	a6 = I
aG:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(ac == 1) != 0 {
		goto aH
	}
	a8 = J
aI:
	c7 = m.G1
	if c7 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = 1
	dh = m.G1
	if dh == bd {
		l = g
		n = G
		o = c
		p = w
		q = bd
		goto a
	}
	af = K
	goto C
av:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(aY)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	y = cP
	aZ = cQ
	goto aw
m:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bb
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = a9
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	K = 0
	goto e
ax:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ac = cX
	goto ay
az:
	H = aZ
	goto aA
aB:
	if H != 0 {
		J = y
		a6 = H
		goto aG
	}
	a0 = 0
	a1 = y >> 1
	a2 = a0 - a1
	a3 = base.B2i32(a1 == -1073741824)
	if a3 != a0 {
		ad = a3
		I = a2
		goto aC
	}
	a4 = 1
	K = a2<<(uint(a4)%32) | a4
	goto e
aD:
	m.StepsLeft = b - 1
	c1 = Fn3269(m, I)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		a9 = ad
		ba = I
		bb = 0
		goto m
	}
	ae = c1
	goto aE
aF:
	K = ae
	goto e
aH:
	m.StepsLeft = b - 1
	c5 = Fn3308(m, J)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	c6 = m.G1
	if c6 == a7 {
		a9 = J
		ba = a6
		bb = a7
		goto m
	}
	a8 = c5
	goto aI
aJ:
	K = a8
	goto e
E:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if ah&16384 == 0 {
		goto aK
	}
	aj = 1
	bg = ah & 16744448
	if bg == 0 {
		z = aj
		goto b
	}
	bh = k + 12
	dl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dl == 0 {
		goto aL
	}
	r = 0
g:
	if r != 0 {
		aw = g
		ax = ag
		ay = k
		az = r
		goto k
	}
	bn = r
	goto F
b:
	r = z
	goto g
n:
	z = 1
	goto b
o:
	al = ak<<2 + bk - 4
	bl = ak
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(al)))
	if dm != 0 {
		goto aN
	}
	bm = bl - 1
	if bm != 0 {
		al = al - 4
		bl = bm
		goto aM
	}
	goto n
aL:
	if bg == 32768 {
		z = aj
		goto b
	}
	bj = int32(uint32(ah)>>15) & 511
	if bj == 0 {
		z = aj
		goto b
	}
	bk = bh
	ak = bj
	goto o
aO:
	bi = 1
	if ai != bi {
		bk = bf
		ak = ai
		goto o
	}
	z = bi
	goto b
aK:
	ai = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ai == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+16)))
	dk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dk == 0 {
		goto aO
	}
	r = 0
	goto g
aN:
	r = 0
	goto g
G:
	bo = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bo
	L = bo
	goto H
I:
	an = 0
	dp = m.G1
	if dp == 2 {
		goto aP
	}
	ao = L
	N = g
	O = 15
	P = 20
	bp = an
	bq = an
aQ:
	dA = m.G1
	if dA == 2 {
		goto aR
	}
	ap = an
aS:
	dH = m.G1
	if dH == 0 {
		goto aT
	}
	Q = ao
	R = bp
	ar = bq
aU:
	dM = m.G1
	bs = 0
	if base.B2i32(dM == bs)|base.B2i32(ap == bs) != 0 {
		goto aV
	}
	i = Q
aW:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto aX
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if i&3 != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S&31 != 26 {
		goto h
	}
	if S&127002 == 53274 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S & -131078
	bw = S
	bx = bu
aY:
	dS = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	by = bw
	bz = bx
	bA = base.B2i32(dS&64 == 0)
aZ:
	if bA != 0 {
		goto a0
	}
	bB = 1
a1:
	if bB != 0 {
		goto a2
	}
a3:
	dV = m.G1
	if dV == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d5 = m.G1
	if d5 == 1 {
		l = g
		n = f
		o = e
		p = L
		q = 2
		goto a
	}
	d = bH
	goto J
aP:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 24
	dt = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	dv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ao = du
	N = dz
	O = dv
	P = dw
	bp = dx
	bq = dy
	goto aQ
q:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bG
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ar
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
	bH = 0
	goto p
aR:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	ap = dG
	goto aS
aT:
	dI = m.G0
	aq = dI - 16
	m.G0 = aq
	br = 12
	dJ = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+br)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+328)))
	Q = dL
	R = aq
	ar = aq + br
	goto aU
aV:
	bt = 1
	m.StepsLeft = b - 1
	dN = Fn4460(m, Q, N, O, bt, P, ar)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == bt {
		bD = Q
		bE = O
		bF = P
		bG = 0
		goto q
	}
	i = dN
	goto aW
aX:
	by = O
	bz = P
	bA = N
	goto aZ
h:
	T = int32(uint32(bu-12) >> 2)
	as = 127
	dR = base.B2i32(uint32(T) < uint32(as))
	if uint32(T) < uint32(as) {
		goto a5
	}
	bv = as
a6:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bv<<19 | 1610612736
	bw = dR
	bx = T
	goto aY
a5:
	bv = T
	goto a6
a0:
	bB = dP
	goto a1
a2:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(ap == 1) != 0 {
		goto a7
	}
a8:
	goto a3
a7:
	m.StepsLeft = b - 1
	Fn4461(m, i)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dU = m.G1
	if dU == bC {
		bD = i
		bE = by
		bF = bz
		bG = bC
		goto q
	}
	goto a8
a4:
	m.G0 = R + 16
	bH = i
	goto p
K:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = f
	u = base.B2i32(f == 0)
	goto L
M:
	if u != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn4467(m, d, f)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		l = d
		n = f
		o = e
		p = u
		q = 3
		goto a
	}
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = e
	U = base.B2i32(e == 0)
	goto Q
R:
	if U != 0 {
		av = U
		goto j
	}
	at = e & 3
	if at != 0 {
		av = at
		goto j
	}
	au = at
	goto S
T:
	m.StepsLeft = b - 1
	Fn4467(m, d, e)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		l = d
		n = au
		o = e
		p = u
		q = 4
		goto a
	}
	goto U
V:
	V = av
	goto W
X:
	if V != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eg&8 != 0 {
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		l = d
		n = V
		o = e
		p = u
		q = 5
		goto a
	}
	goto c
aa:
	m.G0 = B + 16
	m.StepsLeft = b
	return d
ab:
	bI = 0
	el = m.G1
	if el == 2 {
		goto a9
	}
	bJ = bI
ba:
	es = m.G1
	if es == 2 {
		goto bb
	}
	bK = bI
bc:
	ez = m.G1
	if ez == 0 {
		goto bd
	}
	aA = bJ
be:
	eB = m.G1
	bL = 0
	if base.B2i32(eB == bL)|base.B2i32(bK == bL) != 0 {
		goto bf
	}
bg:
	eD = m.G1
	if eD == 0 {
		goto bh
	}
bi:
	eO = m.G1
	if eO == 1 {
		l = aw
		n = ax
		o = ay
		p = az
		q = 6
		goto a
	}
	goto ac
a9:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bJ = er
	goto ba
bj:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bM
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + bN
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = aA
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + bN
	goto bi
bb:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bK = ey
	goto bc
bd:
	eA = *(*int32)(unsafe.Add(a, _consts[101]))
	aA = eA
	goto be
bf:
	bM = 0
	m.StepsLeft = b - 1
	Fn3993(m, aA, 16951680, bM)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bj
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7039(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, eF, eG, eH, eI, eJ, E, eK, eL, eM, eN, c, aM, u, F, eO int32
	var eP, eQ, eR, eS, eT, eU, v, eV, eW, G, eX, eY, H, eZ, aN, s int32
	var e0, e1, e2, e3, e4, w, e5, e6, e7, e8, e9, d, ah, aO, aP, ai int32
	var fa, fb, fc, fd, fe, ff, fg, aj, fh, aQ, I, q, fi, aR, fj, aS int32
	var fk, aT, J, K, ak, fl, aU, aV, al, L, fm, aW, am, fn, aX, fo int32
	var fp, an, fq, fr, aY, fs, aZ, a0, a1, a2, ao, ft, fu, N, a3, a4 int32
	var a5, a6, fv, fw, a7, fx, a8, fy, a9, ba, bb, bc, bd, be, fz, fA int32
	var fB, fC, fD, fE, x, fF, fG, fH, ap, fI, y, fJ, fK, e, fL, fM int32
	var bf, fN, f, fO, fP, r, aq, fQ, bg, ar, bh, as, bi, g, at, bj int32
	var bk, fR, fS, au, t, bl, h, av, bm, fT, fU, fV, aw, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, i, ax, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, ay, az, aA, aB, fW, fX, O, fY, fZ int32
	var f0, z, A, B, C, f1, f2, aC, f3, f4, f5, P, Q, R, S, T int32
	var f6, f7, f8, f9, ga, gb, U, gc, gd, ge int32
	var bL, bM, bN, bO, bP, bQ, aD, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, aE, b7, b8, b9, j, gf, ca, gg, cb int64
	var gh, cc, gi, cd, gj, ce, gk, cf, gl, aF, cg, V, ch, ci, W, cj int64
	var k, ck, cl, X, cm, cn, co, cp, Y, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, aG, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, aH, c5, c6, c7, l, gm, c8, gn, c9, gp, da, gq, db int64
	var gr, dc, gs, dd, gt, aI, de, Z, df, dg, aa, dh, n, di, dj, ab int64
	var dk, dl, dm, dn, ac, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, aJ, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, aK int64
	var d3, d4, d5, o, gu, d6, gv, d7, gw, d8, gx, d9, gy, ea, gz, eb int64
	var gA, aL, ec, ad, ed, ee, ae, ef, p, eg, eh, af, ei, ej, ek, el int64
	var ag, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE int64
	D = 0
	eF = m.G1
	if eF == 2 {
		goto w
	}
	c = l0
	aM = D
	u = D
	F = D
x:
	eO = m.G1
	if eO == 2 {
		goto y
	}
	v = D
z:
	eV = m.G1
	if eV == 0 {
		goto A
	}
	G = aM
B:
	eX = m.G1
	if eX == 0 {
		goto C
	}
	H = G
D:
	eZ = m.G1
	aN = 0
	if base.B2i32(eZ == aN)|base.B2i32(v == aN) != 0 {
		goto E
	}
	y = H
F:
	fJ = m.G1
	if fJ == 0 {
		goto G
	}
	e = F
H:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(v == 1) != 0 {
		goto I
	}
	f = u
J:
	fO = m.G1
	if fO == 0 {
		goto K
	}
	az = y
	aA = f
	aB = e
L:
	fW = m.G1
	if fW == 0 {
		goto M
	}
	O = c
N:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(v == 2) != 0 {
		goto O
	}
P:
	f0 = m.G1
	if f0 == 0 {
		goto Q
	}
	z = O
	A = az
	B = aA
	C = aB
a:
	f1 = m.G1
	if f1 == 0 {
		goto R
	}
	aC = z
S:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(v == 3) != 0 {
		goto T
	}
U:
	f5 = m.G1
	if f5 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 16
	eJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(E)))
	eL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = eK
	aM = eN
	u = eL
	F = eM
	goto x
b:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = T
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(U))) = P
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 16
	m.StepsLeft = b
	return 0
y:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	v = eU
	goto z
A:
	eW = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = base.B2i32(eW == 0)
	goto B
C:
	if G != 0 {
		az = G
		aA = u
		aB = F
		goto L
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	H = eY
	goto D
E:
	s = 0
	e0 = m.G1
	if e0 == 2 {
		goto W
	}
	d = H
	ah = s
	aO = s
	aP = s
	ai = s
X:
	fa = m.G1
	if fa == 2 {
		goto Y
	}
	aj = s
Z:
	fh = m.G1
	if fh == 0 {
		goto aa
	}
	I = aO
	q = aP
ab:
	fi = m.G1
	if fi == 0 {
		goto ac
	}
	aT = s
	J = ah
	K = I
	ak = ai
ad:
	fl = m.G1
	if fl == 0 {
		goto ae
	}
	al = q
	L = ak
af:
	fm = m.G1
	if L != 0 {
		goto ag
	}
	aW = 1
ah:
	am = 0
	fn = m.G1
	if base.B2i32(fn == am)|base.B2i32(aj == am) != 0 {
		goto ai
	}
	aX = am
aj:
	if aX != 0 {
		goto ak
	}
	an = al
al:
	fq = m.G1
	if fq == 0 {
		goto am
	}
	aZ = d
	a0 = L
an:
	a1 = aZ
	a2 = an
	ao = a0
ao:
	ft = m.G1
	if ft == 0 {
		goto ap
	}
	N = a1
	a3 = J
	a4 = K
	a5 = a2
	a6 = ao
aq:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aj == 1) != 0 {
		goto ar
	}
	a8 = N
as:
	fy = m.G1
	if fy == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fI = m.G1
	if fI == 1 {
		P = c
		Q = H
		R = u
		S = F
		T = 0
		goto b
	}
	y = ap
	goto F
W:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 20
	e4 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(w)))
	e6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = e5
	ah = e9
	aO = e6
	aP = e7
	ai = e8
	goto X
d:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = be
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ba
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 20
	ap = 0
	goto c
Y:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	aj = fg
	goto Z
aa:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	I = base.B2i32(aQ&65536 == 0)
	q = aQ
	goto ab
ac:
	if I != 0 {
		N = d
		a3 = ah
		a4 = I
		a5 = q
		a6 = ai
		goto aq
	}
	aR = d + 16
	if q&8192 != 0 {
		goto au
	}
	aS = aR
av:
	fk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aT = base.B2i32(uint32(q&532676608) < 12582912)
	J = fk
	K = aS
	ak = 1
	goto ad
au:
	fj = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = fj
	goto av
ae:
	if aT != 0 {
		a1 = d
		a2 = q
		ao = ak
		goto ao
	}
	aU = 127
	aV = int32(uint32(q)>>22) & aU
	al = aV
	L = base.B2i32(aV != aU)
	goto af
ag:
	aW = fm
	goto ah
ai:
	aX = aW
	goto aj
ak:
	m.StepsLeft = b - 1
	fo = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		a9 = d
		ba = J
		bb = K
		bc = al
		bd = L
		be = 0
		goto d
	}
	an = fo
	goto al
am:
	m.StepsLeft = b - 1
	fr = Fn3575(m, an)
	a = m.M
	b = m.StepsLeft
	aY = fr + 12
	fs = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = aY
	a0 = fs
	goto an
ap:
	fu = *(*int32)(unsafe.Add(a, uint32(ao+(J+K))))
	ap = fu
	goto c
ar:
	m.StepsLeft = b - 1
	fw = Fn7529(m, N)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	fx = m.G1
	if fx == a7 {
		a9 = N
		ba = a3
		bb = a4
		bc = a5
		bd = a6
		be = a7
		goto d
	}
	a8 = fw
	goto as
at:
	ap = a8
	goto c
G:
	fK = *(*int32)(unsafe.Add(a, _consts[102]))
	e = fK + y
	goto H
I:
	m.StepsLeft = b - 1
	fM = Fn7019(m, c)
	a = m.M
	b = m.StepsLeft
	bf = 1
	fN = m.G1
	if fN == bf {
		P = c
		Q = y
		R = u
		S = e
		T = bf
		goto b
	}
	f = fM
	goto J
K:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if fP&2 == 0 {
		z = c
		A = y
		B = f
		C = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if r == 0 {
		z = c
		A = r
		B = f
		C = e
		goto a
	}
	aq = r + 16
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if fQ&32 == 0 {
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bg == 0 {
		z = c
		A = r
		B = f
		C = e
		goto a
	}
	ar = bg
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(f+72)))
	as = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bL = *(*int64)(unsafe.Add(a, _consts[103]))
	bM = bL ^ 7816392313619706465
	bN = bL ^ 8317987319222330741
	bi = as & -8
	g = ar + bi
	bO = *(*int64)(unsafe.Add(a, _consts[104]))
	bP = bO ^ 8387220255154660723
	bQ = bO ^ 7237128888997146477
	if bi != 0 {
		goto ay
	}
	aE = bQ
	b7 = bM
	b8 = bN
	b9 = bP
az:
	j = base.I64_extend_i32_u(as) << 56
	switch as&7 - 1 {
	case 0:
		cf = j
		goto e
	case 1:
		ce = j
		goto f
	case 2:
		cd = j
		goto g
	case 3:
		cc = j
		goto h
	case 4:
		cb = j
		goto i
	case 5:
		ca = j
		goto j
	case 6:
		goto aA
	default:
		aF = j
	}
aB:
	cg = aF ^ b9
	V = 16
	ch = b7 + cg
	ci = base.I64_rotl(cg, V) ^ ch
	W = 21
	cj = aE + b8
	k = 32
	ck = ci + base.I64_rotl(cj, k)
	cl = base.I64_rotl(ci, W) ^ ck
	X = 13
	cm = cj ^ base.I64_rotl(aE, X)
	cn = ch + cm
	co = base.I64_rotl(cn, k) ^ 255 + cl
	cp = base.I64_rotl(cl, V) ^ co
	Y = 17
	cq = cn ^ base.I64_rotl(cm, Y)
	cr = cq + (aF ^ ck)
	cs = base.I64_rotl(cr, k) + cp
	ct = base.I64_rotl(cp, W) ^ cs
	cu = cr ^ base.I64_rotl(cq, X)
	cv = cu + co
	cw = base.I64_rotl(cv, k) + ct
	cx = base.I64_rotl(ct, V) ^ cw
	cy = base.I64_rotl(cu, Y) ^ cv
	cz = cy + cs
	cA = base.I64_rotl(cz, k) + cx
	cB = base.I64_rotl(cx, W) ^ cA
	cC = base.I64_rotl(cy, X) ^ cz
	cD = cC + cw
	cE = base.I64_rotl(cD, k) + cB
	cF = base.I64_rotl(cC, Y) ^ cD
	cG = base.I64_rotl(cF, X) ^ (cF + cA)
	cH = cG + cE
	cI = base.I64_rotl(base.I64_rotl(cB, V)^cE, W) ^ base.I64_rotl(cG, Y) ^ base.I64_rotl(cH, k) ^ cH
	bk = *(*int32)(unsafe.Add(a, uint32(c+28)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fR&32 != 0 {
		goto aC
	}
	au = c + 36
aD:
	t = bk << 2
	cJ = *(*int64)(unsafe.Add(a, _consts[103]))
	cK = cJ ^ 7816392313619706465
	cL = cJ ^ 8317987319222330741
	bl = t & -8
	h = au + bl
	cM = *(*int64)(unsafe.Add(a, _consts[104]))
	cN = cM ^ 8387220255154660723
	cO = cM ^ 7237128888997146477
	if bl != 0 {
		goto aE
	}
	aH = cO
	c5 = cK
	c6 = cL
	c7 = cN
aF:
	l = base.I64_extend_i32_u(t) << 56
	switch t&7 - 1 {
	case 0:
		dd = l
		goto k
	case 1:
		dc = l
		goto l
	case 2:
		db = l
		goto m
	case 3:
		da = l
		goto n
	case 4:
		c9 = l
		goto o
	case 5:
		c8 = l
		goto p
	case 6:
		goto aG
	default:
		aI = l
	}
aH:
	de = aI ^ c7
	Z = 16
	df = c5 + de
	dg = base.I64_rotl(de, Z) ^ df
	aa = 21
	dh = aH + c6
	n = 32
	di = dg + base.I64_rotl(dh, n)
	dj = base.I64_rotl(dg, aa) ^ di
	ab = 13
	dk = dh ^ base.I64_rotl(aH, ab)
	dl = df + dk
	dm = base.I64_rotl(dl, n) ^ 255 + dj
	dn = base.I64_rotl(dj, Z) ^ dm
	ac = 17
	do = dl ^ base.I64_rotl(dk, ac)
	dp = do + (aI ^ di)
	dq = base.I64_rotl(dp, n) + dn
	dr = base.I64_rotl(dn, aa) ^ dq
	ds = dp ^ base.I64_rotl(do, ab)
	dt = ds + dm
	du = base.I64_rotl(dt, n) + dr
	dv = base.I64_rotl(dr, Z) ^ du
	dw = base.I64_rotl(ds, ac) ^ dt
	dx = dw + dq
	dy = base.I64_rotl(dx, n) + dv
	dz = base.I64_rotl(dv, aa) ^ dy
	dA = base.I64_rotl(dw, ab) ^ dx
	dB = dA + du
	dC = base.I64_rotl(dB, n) + dz
	dD = base.I64_rotl(dA, ac) ^ dB
	dE = base.I64_rotl(dD, ab) ^ (dD + dy)
	dF = dE + dC
	dG = base.I64_rotl(base.I64_rotl(dz, Z)^dC, aa) ^ base.I64_rotl(dE, ac) ^ base.I64_rotl(dF, n) ^ dF
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fT&32 != 0 {
		goto aI
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aw = fV<<2 + c + 36
aJ:
	bn = bh + base.I32_wrap_i64(int64(uint64(cI)>>(uint(k)%64))^cI)
	bo = int32(uint32(bn*-862048943)>>15) | bn*1520566272 ^ bh
	bp = int32(uint32(bo*461845907)>>21) | bo*967612416
	bq = 16
	br = (int32(uint32(bp)>>(uint(bq)%32)) ^ bp) * -2048144789
	bs = (int32(uint32(br)>>13) ^ br) * -1028477387
	bt = e + (int32(uint32(bs)>>(uint(bq)%32)) ^ bs)
	bu = int32(uint32(bt*-862048943)>>15) | bt*1520566272 ^ e
	bv = int32(uint32(bu*461845907)>>21) | bu*967612416
	bw = bv + bk
	bx = int32(uint32(bw*-862048943)>>15) | bw*1520566272 ^ bv
	by = int32(uint32(bx*461845907)>>21) | bx*967612416
	bz = by + base.I32_wrap_i64(int64(uint64(dG)>>(uint(n)%64))^dG)
	bA = int32(uint32(bz*-862048943)>>15) | bz*1520566272 ^ by
	bB = int32(uint32(bA*461845907)>>21) | bA*967612416
	dH = *(*int64)(unsafe.Add(a, _consts[103]))
	dI = dH ^ 7816392313619706465
	dJ = dH ^ 8317987319222330741
	bC = t & -8
	i = aw + bC
	dK = *(*int64)(unsafe.Add(a, _consts[104]))
	dL = dK ^ 8387220255154660723
	dM = dK ^ 7237128888997146477
	if bC != 0 {
		goto aK
	}
	aK = dM
	d3 = dI
	d4 = dJ
	d5 = dL
aL:
	o = base.I64_extend_i32_u(t) << 56
	switch t&7 - 1 {
	case 0:
		eb = o
		goto q
	case 1:
		ea = o
		goto r
	case 2:
		d9 = o
		goto s
	case 3:
		d8 = o
		goto t
	case 4:
		d7 = o
		goto u
	case 5:
		d6 = o
		goto v
	case 6:
		goto aM
	default:
		aL = o
	}
aN:
	ec = aL ^ d5
	ad = 16
	ed = d3 + ec
	ee = base.I64_rotl(ec, ad) ^ ed
	ae = 21
	ef = aK + d4
	p = 32
	eg = ee + base.I64_rotl(ef, p)
	eh = base.I64_rotl(ee, ae) ^ eg
	af = 13
	ei = ef ^ base.I64_rotl(aK, af)
	ej = ed + ei
	ek = base.I64_rotl(ej, p) ^ 255 + eh
	el = base.I64_rotl(eh, ad) ^ ek
	ag = 17
	em = ej ^ base.I64_rotl(ei, ag)
	en = em + (aL ^ eg)
	eo = base.I64_rotl(en, p) + el
	ep = base.I64_rotl(el, ae) ^ eo
	eq = en ^ base.I64_rotl(em, af)
	er = eq + ek
	es = base.I64_rotl(er, p) + ep
	et = base.I64_rotl(ep, ad) ^ es
	eu = base.I64_rotl(eq, ag) ^ er
	ev = eu + eo
	ew = base.I64_rotl(ev, p) + et
	ex = base.I64_rotl(et, ae) ^ ew
	ey = base.I64_rotl(eu, af) ^ ev
	ez = ey + es
	eA = base.I64_rotl(ez, p) + ex
	eB = base.I64_rotl(ey, ag) ^ ez
	eC = base.I64_rotl(eB, af) ^ (eB + ew)
	eD = eC + eA
	eE = base.I64_rotl(base.I64_rotl(ex, ad)^eA, ae) ^ base.I64_rotl(eC, ag) ^ base.I64_rotl(eD, p) ^ eD
	bE = bB + base.I32_wrap_i64(int64(uint64(eE)>>(uint(p)%64))^eE)
	bF = int32(uint32(bE*-862048943)>>15) | bE*1520566272 ^ bB
	bG = int32(uint32(bF*461845907)>>21) | bF*967612416
	bH = 16
	bI = (int32(uint32(bG)>>(uint(bH)%32)) ^ bG) * -2048144789
	bJ = (int32(uint32(bI)>>13) ^ bI) * -1028477387
	bK = int32(uint32(bJ)>>(uint(bH)%32)) ^ bJ
	ay = 1
	m.StepsLeft = b
	return (int32(uint32(bK)>>(uint(ay)%32))&1073741824|bK&1073741823)<<(uint(ay)%32) | ay
aw:
	if aq != 0 {
		ar = aq
		goto ax
	}
	z = c
	A = r
	B = f
	C = e
	goto a
ay:
	at = ar
	aD = bQ
	bR = bM
	bS = bN
	bT = bP
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int64)(unsafe.Add(a, uint32(at)))
	bV = bU ^ bT
	bW = bV + bR
	bX = aD + bS
	bY = bX ^ base.I64_rotl(aD, int64(13))
	bZ = bW + bY
	b0 = bZ ^ base.I64_rotl(bY, int64(17))
	b1 = base.I64_rotl(bV, int64(16)) ^ bW
	b2 = 32
	b3 = b1 + base.I64_rotl(bX, b2)
	b4 = base.I64_rotl(b1, int64(21)) ^ b3
	b5 = base.I64_rotl(bZ, b2)
	b6 = bU ^ b3
	bj = at + 8
	if bj != g {
		at = bj
		aD = b0
		bR = b5
		bS = b6
		bT = b4
		goto aO
	}
	aE = b0
	b7 = b5
	b8 = b6
	b9 = b4
	goto az
e:
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	aF = cf | gl
	goto aB
f:
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	cf = gk<<8 | ce
	goto e
g:
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	ce = gj<<16 | cd
	goto f
h:
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	cd = gi<<24 | cc
	goto g
i:
	gh = int64(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	cc = gh<<32 | cb
	goto h
j:
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	cb = gg<<40 | ca
	goto i
aA:
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	ca = gf<<48 | j
	goto j
aC:
	fS = *(*int32)(unsafe.Add(a, uint32(c+44)))
	au = fS
	goto aD
aE:
	av = au
	aG = cO
	cP = cK
	cQ = cL
	cR = cN
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int64)(unsafe.Add(a, uint32(av)))
	cT = cS ^ cR
	cU = cT + cP
	cV = aG + cQ
	cW = cV ^ base.I64_rotl(aG, int64(13))
	cX = cU + cW
	cY = cX ^ base.I64_rotl(cW, int64(17))
	cZ = base.I64_rotl(cT, int64(16)) ^ cU
	c0 = 32
	c1 = cZ + base.I64_rotl(cV, c0)
	c2 = base.I64_rotl(cZ, int64(21)) ^ c1
	c3 = base.I64_rotl(cX, c0)
	c4 = cS ^ c1
	bm = av + 8
	if bm != h {
		av = bm
		aG = cY
		cP = c3
		cQ = c4
		cR = c2
		goto aP
	}
	aH = cY
	c5 = c3
	c6 = c4
	c7 = c2
	goto aF
k:
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	aI = dd | gt
	goto aH
l:
	gs = int64(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	dd = gs<<8 | dc
	goto k
m:
	gr = int64(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	dc = gr<<16 | db
	goto l
n:
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	db = gq<<24 | da
	goto m
o:
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	da = gp<<32 | c9
	goto n
p:
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	c9 = gn<<40 | c8
	goto o
aG:
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	c8 = gm<<48 | l
	goto p
aI:
	fU = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aw = fU
	goto aJ
aK:
	ax = aw
	aJ = dM
	dN = dI
	dO = dJ
	dP = dL
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(ax)))
	dR = dQ ^ dP
	dS = dR + dN
	dT = aJ + dO
	dU = dT ^ base.I64_rotl(aJ, int64(13))
	dV = dS + dU
	dW = dV ^ base.I64_rotl(dU, int64(17))
	dX = base.I64_rotl(dR, int64(16)) ^ dS
	dY = 32
	dZ = dX + base.I64_rotl(dT, dY)
	d0 = base.I64_rotl(dX, int64(21)) ^ dZ
	d1 = base.I64_rotl(dV, dY)
	d2 = dQ ^ dZ
	bD = ax + 8
	if bD != i {
		ax = bD
		aJ = dW
		dN = d1
		dO = d2
		dP = d0
		goto aQ
	}
	aK = dW
	d3 = d1
	d4 = d2
	d5 = d0
	goto aL
q:
	gA = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	aL = eb | gA
	goto aN
r:
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	eb = gz<<8 | ea
	goto q
s:
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	ea = gy<<16 | d9
	goto r
t:
	gx = int64(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	d9 = gx<<24 | d8
	goto s
u:
	gw = int64(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	d8 = gw<<32 | d7
	goto t
v:
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	d7 = gv<<40 | d6
	goto u
aM:
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	d6 = gu<<48 | o
	goto v
M:
	fX = *(*int32)(unsafe.Add(a, _consts[38]))
	O = fX
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		P = O
		Q = az
		R = aA
		S = aB
		T = 2
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	f2 = *(*int32)(unsafe.Add(a, _consts[38]))
	aC = f2
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, aC, 16832559, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		P = aC
		Q = A
		R = B
		S = C
		T = 3
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7234(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, ae, af, ag, ah, ai, H, aj, ak, o, p, al, am, an, ao, ap int32
	var aq, ar, q, as, I, at, au, av, aw, ax, r, ay, az, aA, s, h int32
	var t, aB, aC, aD, aE, aF, aG, aH, i, aI, J, K, aJ, aK, b, aL int32
	var aM, j, aN, aO, L, aP, e, aQ, u, aR, N, O, v, aS, aT, aU int32
	var P, aV, aW, w, x, y, z, aX, aY, aZ, a0, a1, a2, A, a3, a4 int32
	var a5, Q, a6, B, a7, k, a8, a9, ba, bb, bc, f, bd, be, bf, bg int32
	var bh, C, D, l, R, S, bi, bj, bk, bl, bm, bn, bo, T, bp, bq int32
	var E, U, br, bs, bt, F, G, bu, V, bv, bw, W, bx, by, bz, bA int32
	var bB, bC, bD, g, bE, bF, bG, X, Y, bH, n, bI, Z, bJ, bK, aa int32
	var ab, ac, bL, bM, bN, bO, bP, bQ, ad, bR, bS, bT int32
	d = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	o = d
	p = d
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	q = d
h:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(q == I) != 0 {
		goto i
	}
	B = p
j:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(q == 1) != 0 {
		goto k
	}
	n = o
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 8
	ai = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o = aj
	p = ak
	goto f
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ac
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = o
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	m.StepsLeft = c
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto h
i:
	at = m.G1
	if at == 2 {
		goto n
	}
	s = d
	h = d
	t = d
o:
	aB = m.G1
	if aB == 2 {
		goto p
	}
	i = d
q:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(i == J) != 0 {
		goto r
	}
	b = s
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	j = t
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	e = h
w:
	aQ = m.G1
	if aQ == 0 {
		goto x
	}
	v = e
y:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	P = v
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		ab = p
		ac = 0
		goto b
	}
	B = Q
	goto j
n:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ay
	h = aA
	t = az
	goto o
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = z
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
	Q = 0
	goto c
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	i = aH
	goto q
r:
	K = 1
	m.StepsLeft = c - 1
	aJ = Fn4475(m, K, 280)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == K {
		w = s
		x = h
		y = t
		z = 0
		goto a
	}
	b = aJ
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	j = aM
	goto u
v:
	m.StepsLeft = c - 1
	aO = Fn4592(m, 76)
	a = m.M
	c = m.StepsLeft
	L = 1
	aP = m.G1
	if aP == L {
		w = b
		x = h
		y = j
		z = L
		goto a
	}
	e = aO
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	aR = j | 63
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	N = b + 248
	*(*int64)(unsafe.Add(a, uint32(N))) = -3750763034362895579
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	v = N
	goto y
z:
	m.StepsLeft = c - 1
	aT = Fn6647(m)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		w = b
		x = v
		y = j
		z = 2
		goto a
	}
	P = aT
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	Q = b
	goto c
k:
	k = 0
	a8 = m.G1
	if a8 == 2 {
		goto C
	}
	C = k
	D = 16
	l = 18080924
	R = k
	S = k
D:
	bi = m.G1
	if bi == 2 {
		goto E
	}
	T = k
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	F = R
	G = S
H:
	bu = m.G1
	V = 0
	if base.B2i32(bu == V)|base.B2i32(T == V) != 0 {
		goto I
	}
	W = l
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = 1
	bH = m.G1
	if bH == Y {
		ab = B
		ac = Y
		goto b
	}
	n = X
	goto l
C:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = bd
	D = be
	l = bf
	R = bh
	S = bg
	goto D
L:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	X = 0
	goto d
E:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	T = bo
	goto F
G:
	bq = m.G0
	E = bq - 16
	m.G0 = E
	U = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = U
	br = *(*int32)(unsafe.Add(a, uint32(U+28)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+328)))
	F = bt
	G = E
	goto H
I:
	m.StepsLeft = c - 1
	bv = Fn4474(m, F, C, D, l)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto L
	}
	W = bv
	goto J
K:
	m.G0 = G + 16
	X = W
	goto d
m:
	Z = n + 20
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if bJ&1 != 0 {
		goto M
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bK
N:
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	m.StepsLeft = c
	return n
M:
	aa = Z
	goto N
}
func Fn7311(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aw, ax, ay, az, aA, t, aB, aC, aD, aE, aF, c, d, E, V int32
	var e, aG, aH, aI, aJ, aK, aL, aM, f, aN, p, aO, F, G, H, aP int32
	var W, aQ, X, aR, aS, aT, Y, q, aU, u, aV, Z, aa, K, g, h int32
	var aW, I, L, N, aX, ab, aY, aZ, ac, a0, ad, a1, ae, v, r, a2 int32
	var a3, a4, w, a5, af, a6, ag, a7, a8, a9, ba, bb, bc, bd, ah, be int32
	var bf, bg, bh, bi, bj, bk, ai, bl, bm, O, bn, aj, ak, bo, bp, bq int32
	var br, bs, bt, bu, al, bv, bw, bx, by, bz, bA, bB, x, J, P, Q int32
	var R, bC, bD, bE, S, am, bF, an, T, ao, ap, aq, ar, bG, s, y int32
	var z, A, B, bH, bI, bJ, U, as, at, au, av, bK, bL, bM, i, j int32
	var k, l, n, o, bN, bO, bP, bQ, bR, bS, C, bT, bU, bV int32
	D = 0
	aw = m.G1
	if aw == 2 {
		goto c
	}
	c = l0
	d = l1
	E = D
	V = D
	e = D
d:
	aG = m.G1
	if aG == 2 {
		goto e
	}
	f = D
f:
	aN = m.G1
	if aN != 0 {
		goto g
	}
	p = base.B2i32(c == 0)
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	G = E
	H = p
j:
	aP = m.G1
	if H != 0 {
		goto k
	}
	W = 1
l:
	if W != 0 {
		goto m
	}
	q = G
n:
	aU = m.G1
	if aU != 0 {
		goto o
	}
	u = base.B2i32(uint32(q) < 33554432)
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	K = q
	g = u
	h = e
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	N = K
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	aZ = m.G1
	if aZ == 0 {
		goto w
	}
	ac = N
x:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
	v = c
	r = ac
z:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	w = d
B:
	a5 = m.G1
	if w != 0 {
		goto C
	}
	af = 1
D:
	if af == 0 {
		T = v
		ao = w
		ap = r
		aq = g
		ar = h
		goto E
	}
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	bB = m.G1
	if bB == 0 {
		goto H
	}
	x = v
	J = w
	P = r
	Q = g
	R = h
I:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	S = J
K:
	if S != 0 {
		goto L
	}
	am = x
M:
	bF = m.G1
	if bF != 0 {
		goto N
	}
	an = am
O:
	T = an
	ao = S
	ap = P
	aq = Q
	ar = R
E:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	s = T
	y = ao
	z = ap
	A = aq
	B = ar
b:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	U = s
	as = y
	at = z
	au = A
	av = B
T:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aB
	d = aF
	E = aC
	V = aD
	e = aE
	goto d
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = o
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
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
	f = aM
	goto f
g:
	p = V
	goto h
i:
	if p != 0 {
		s = c
		y = d
		z = E
		A = p
		B = e
		goto b
	}
	if c&3 != 0 {
		s = c
		y = d
		z = E
		A = p
		B = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		s = c
		y = d
		z = F
		A = p
		B = e
		goto b
	}
	G = F
	H = base.B2i32(F&16415 != 16389)
	goto j
k:
	W = aP
	goto l
m:
	aQ = m.G1
	X = 0
	if base.B2i32(aQ == X)|base.B2i32(f == X) != 0 {
		goto X
	}
Y:
	aS = m.G1
	if aS != 0 {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = aT
aa:
	q = Y
	goto n
X:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		i = c
		j = d
		k = G
		l = H
		n = e
		o = 0
		goto a
	}
	goto Y
Z:
	Y = G
	goto aa
o:
	u = H
	goto p
q:
	if u != 0 {
		x = c
		J = d
		P = q
		Q = u
		R = e
		goto I
	}
	if q&31 != 12 {
		U = c
		as = d
		at = q
		au = u
		av = e
		goto T
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = Z & -2
	K = aa
	g = aa
	h = Z
	goto r
s:
	I = K
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 18081180 {
		ac = I
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if L != 0 {
		I = L
		goto ab
	}
	N = L
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, g, 18081180)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aY = m.G1
	if aY == ab {
		i = c
		j = d
		k = N
		l = g
		n = h
		o = ab
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ad = c + 20
	if h&1 == 0 {
		goto ac
	}
	ae = ad
ad:
	v = 2
	r = ae
	goto z
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = a1
	goto ad
A:
	m.StepsLeft = b - 1
	a3 = Fn7498(m, r, d)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		i = v
		j = d
		k = r
		l = g
		n = h
		o = 2
		goto a
	}
	w = a3
	goto B
C:
	af = a5
	goto D
F:
	ag = 0
	a7 = m.G1
	if a7 == 2 {
		goto ae
	}
	ah = ag
af:
	be = m.G1
	if be == 2 {
		goto ag
	}
	ai = ag
ah:
	bl = m.G1
	if bl == 0 {
		goto ai
	}
	O = ah
aj:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(ai == aj) != 0 {
		goto ak
	}
al:
	bp = m.G1
	if bp == 0 {
		goto am
	}
an:
	bA = m.G1
	if bA == 1 {
		i = v
		j = w
		k = r
		l = g
		n = h
		o = 3
		goto a
	}
	goto G
ae:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = bd
	goto af
ao:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + al
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = O
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + al
	goto an
ag:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ai = bk
	goto ah
ai:
	bm = *(*int32)(unsafe.Add(a, _consts[28]))
	O = bm
	goto aj
ak:
	ak = 0
	m.StepsLeft = b - 1
	Fn3993(m, O, 16841541, ak)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	bD = Fn7313(m, x, J)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = x
		j = J
		k = P
		l = Q
		n = R
		o = 4
		goto a
	}
	S = bD
	goto K
L:
	am = 2
	goto M
N:
	an = x
	goto O
P:
	m.StepsLeft = b
	return T
Q:
	m.StepsLeft = b - 1
	Fn4103(m, s)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		i = s
		j = y
		k = z
		l = A
		n = B
		o = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn4020(m, U, 16796388)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = U
		j = as
		k = at
		l = au
		n = av
		o = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a8, a9, ba, bb, bc, g, bd, be, bf, bg, bh, bi, bj, h, c int32
	var i, U, v, V, W, bk, bl, bm, bn, bo, bp, bq, o, br, aq, bs int32
	var bt, p, bu, ar, w, q, bv, as, at, x, y, bw, au, bx, by, av int32
	var bz, aw, z, bA, ax, ay, az, bB, bC, X, bD, bE, bF, aA, A, B int32
	var C, bG, bH, bI, Y, bJ, bK, aB, aC, aD, aE, Z, aF, aa, bL, ab int32
	var D, bM, aG, E, r, s, aH, bN, bO, F, aI, bP, aJ, ac, ad, aK int32
	var bQ, bR, aL, ae, aM, aN, aO, af, aP, ag, bS, t, bT, bU, bV, bW int32
	var bX, d, bY, bZ, b0, b1, b2, b3, b4, b5, u, l, G, ah, aQ, aR int32
	var aS, aT, b6, b7, b8, b9, ca, cb, cc, aU, cd, ai, ce, aV, aW, aX int32
	var aY, H, aZ, a0, cf, cg, a1, a2, ch, aj, ci, a3, a4, ak, j, al int32
	var I, J, am, a5, cj, an, ck, e, ao, cl, a6, cm, cn, ap, co, cp int32
	var K, cq, cr, cs, ct, cu, cv, cw, cx, f, cy, cz, cA, L, cB, a7 int32
	var N, cC, O, P, Q, R, S, T, cD, cE, cF, cG, cH, cI, k, cJ int32
	var cK, cL int32
	n = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	h = l0
	c = l1
	i = l2
	U = n
	v = n
	V = n
	W = n
i:
	bk = m.G1
	if bk == 2 {
		goto j
	}
	o = n
k:
	br = m.G1
	aq = 0
	if base.B2i32(br == aq)|base.B2i32(o == aq) != 0 {
		goto l
	}
	p = W
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	w = U
	q = V
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	x = w
	y = v
q:
	bw = m.G1
	if y != 0 {
		goto r
	}
	au = 1
s:
	if au != 0 {
		goto t
	}
	z = x
u:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	A = z
	B = y
	C = q
w:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
	Y = A
y:
	bJ = m.G1
	if bJ == 0 {
		goto z
	}
	aD = B
	aE = C
A:
	Z = Y
	aF = aD
	aa = aE
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	ab = Z
	D = aF
D:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	af = i
	aP = ab
	ag = D
F:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	a7 = ag
H:
	N = a7
c:
	cC = m.G1
	if cC == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 28
	bc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bd
	c = bj
	i = be
	U = bf
	v = bg
	V = bh
	W = bi
	goto i
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = T
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = S
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 28
	m.StepsLeft = b
	return 0
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	o = bq
	goto k
l:
	m.StepsLeft = b - 1
	bs = Fn3602(m, h, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		O = i
		P = U
		Q = v
		R = V
		S = W
		T = 0
		goto a
	}
	p = bs
	goto m
n:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ar & 3145728
	q = ar
	goto o
p:
	if w != 0 {
		Z = w
		aF = v
		aa = q
		goto B
	}
	as = 127
	at = int32(uint32(q)>>22) & as
	x = at
	y = base.B2i32(at != as)
	goto q
r:
	au = bw
	goto s
t:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(o == 1) != 0 {
		goto J
	}
	aw = x
K:
	z = aw
	goto u
J:
	m.StepsLeft = b - 1
	by = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bz = m.G1
	if bz == av {
		O = i
		P = x
		Q = y
		R = q
		S = p
		T = av
		goto a
	}
	aw = by
	goto K
v:
	ax = c + 16
	ay = 0
	if z < ay {
		X = ay
		goto d
	}
	az = z & 16777215
	bB = *(*int32)(unsafe.Add(a, _consts[43]))
	if bB <= az {
		X = 0
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(az<<4)+uint32(_consts[44])))
	X = bC
d:
	bD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bE&32 != 0 {
		goto L
	}
	aA = ax
M:
	A = X
	B = aA
	C = bD
	goto w
L:
	bF = *(*int32)(unsafe.Add(a, uint32(ax)))
	aA = bF
	goto M
x:
	m.StepsLeft = b - 1
	bH = Fn7540(m, B, C, A)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		O = i
		P = A
		Q = B
		R = C
		S = p
		T = 2
		goto a
	}
	Y = bH
	goto y
z:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = bK & -3145729
	aC = aB | Y
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	aD = aB
	aE = aC
	goto A
C:
	ab = base.B2i32(Z == 3145728)
	D = -1
	goto D
E:
	if ab != 0 {
		N = D
		goto c
	}
	aG = 12
	E = *(*int32)(unsafe.Add(a, uint32(h+aG)))
	r = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	if E < r {
		N = D
		goto c
	}
	if E-i < r {
		goto N
	}
	s = i
O:
	if E == 0 {
		N = s
		goto c
	}
	aH = h + 16
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bN&32 != 0 {
		goto P
	}
	F = aH
Q:
	if s == 0 {
		goto R
	}
	af = F + s
	aP = F
	ag = s
	goto F
N:
	s = E - r
	goto O
P:
	bO = *(*int32)(unsafe.Add(a, uint32(aH)))
	F = bO
	goto Q
R:
	aI = c + 16
	if aa&8192 != 0 {
		goto S
	}
	aJ = aI
T:
	if r != 0 {
		goto U
	}
V:
	aN = 0
W:
	if aN != 0 {
		goto X
	}
	aO = 0
Y:
	m.StepsLeft = b
	return aO
S:
	bP = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bP
	goto T
U:
	ac = F
	ad = aJ
	aK = r
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aL = bQ - bR
	if aL != 0 {
		aN = aL
		goto W
	}
	ae = 1
	aM = aK - ae
	if aM != 0 {
		ac = ac + ae
		ad = ad + ae
		aK = aM
		goto Z
	}
	goto V
X:
	aO = -1
	goto Y
G:
	t = 0
	bT = m.G1
	if bT == 2 {
		goto aa
	}
	u = h
	l = c
	G = af
	ah = p
	aQ = t
	aR = t
	aS = t
	aT = t
ab:
	b6 = m.G1
	if b6 == 2 {
		goto ac
	}
	aU = t
ad:
	cd = m.G1
	if cd == 0 {
		goto ae
	}
	a3 = u
	a4 = l
	ak = G
	j = aQ
	al = aR
	I = aS
	J = aT
af:
	am = a3
	a5 = a4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto ah
	}
	e = am
	ao = a5
ai:
	cl = m.G1
	a6 = 0
	if base.B2i32(cl == a6)|base.B2i32(aU == a6) != 0 {
		goto aj
	}
	ap = ao
ak:
	co = m.G1
	if co == 0 {
		goto al
	}
e:
	cr = m.G1
	if cr == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cB = m.G1
	if cB == 1 {
		O = af
		P = aP
		Q = ag
		R = aa
		S = p
		T = 3
		goto a
	}
	a7 = L
	goto H
aa:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 32
	bX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = bY
	l = b5
	G = bZ
	ah = b0
	aQ = b1
	aR = b2
	aS = b3
	aT = b4
	goto ab
an:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 32
	L = 0
	goto b
ac:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aU = cc
	goto ad
ae:
	ai = u + 16
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if ce&32 == 0 {
		goto ao
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	aX = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aX != 0 {
		H = aW
		aZ = aX
		goto f
	}
	aY = aW
ap:
	L = G - aY
	goto b
f:
	a0 = l + 16
	cf = *(*int32)(unsafe.Add(a, uint32(u+12)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	a1 = 0
	a2 = base.B2i32(cg&32 == a1)
	if a2 == a1 {
		goto aq
	}
	aj = a0
ar:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a3 = G - H + 1
	a4 = a2
	ak = ci
	j = H
	al = aj
	I = aZ
	J = H + cf
	goto af
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aV == 0 {
		aY = ai
		goto ap
	}
	H = ai
	aZ = aV
	goto f
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(a0)))
	aj = ch
	goto ar
ah:
	m.StepsLeft = b - 1
	an = Fn9831(m, j, ak, am)
	a = m.M
	b = m.StepsLeft
	ck = base.B2i32(an == 0)
	if an == 0 {
		goto e
	}
	e = an
	ao = ck
	goto ai
aj:
	m.StepsLeft = b - 1
	cm = Fn7109(m, ah, j, e, J)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto an
	}
	ap = cm
	goto ak
al:
	if e != ap {
		goto as
	}
	if uint32(J) < uint32(e+I) {
		goto g
	}
	m.StepsLeft = b - 1
	cp = Fn9657(m, e, al, I)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		goto g
	}
	L = e - j
	goto b
as:
	K = ap - j + 1
at:
	cq = base.B2i32(0 < K)
	if 0 < K {
		am = K
		a5 = cq
		goto ag
	}
	goto e
g:
	K = e - j
	goto at
am:
	L = -1
	goto b
I:
	m.StepsLeft = b
	return N
}
func Fn7859(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bQ, bR, bS, bT, bU, i, bV, bW, bX, bY, bZ, c, ah, ai, I int32
	var J, b0, b1, b2, b3, b4, b5, b6, p, b7, aj, d, q, b8, j, r int32
	var s, b9, ca, ak, cb, k, al, K, l, cc, am, an, L, t, cd, ao int32
	var N, ce, ap, cf, cg, u, ch, aq, ar, ci, cj, O, as, ck, at, au int32
	var av, v, cl, aw, w, P, Q, cm, cn, R, S, ax, e, T, ay, co int32
	var az, aA, x, y, z, cp, aB, cq, cr, aC, cs, aD, n, ct, aE, A int32
	var U, B, V, cu, cv, W, cw, aF, aG, C, D, aH, aI, cx, cy, cz int32
	var aJ, X, cA, aK, aL, aM, Y, cB, aN, aO, aP, aQ, aR, cC, Z, aa int32
	var ab, ac, ad, cD, cE, cF, cG, cH, cI, o, cJ, cK, cL int32
	var aS, aT, aU, aV, aW, aX, ae, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, af, be, bf, bg, f, cM, bh, cN, bi int64
	var cO, bj, cP, bk, cQ, bl, cR, bm, cS, ag, bn, E, bo, bp, F, bq int64
	var g, br, bs, G, bt, bu, bv, bw, H, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	h = 0
	bQ = m.G1
	if bQ == 2 {
		goto j
	}
	c = l0
	ah = h
	ai = h
	I = h
	J = h
k:
	b0 = m.G1
	if b0 == 2 {
		goto l
	}
	p = h
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	d = ah
	q = ai
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	j = q
	r = I
	s = J
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	k = j
	al = h
	K = r
	l = s
s:
	cc = m.G1
	if cc == 0 {
		goto t
	}
	L = d
	t = K
u:
	cd = m.G1
	if t != 0 {
		goto v
	}
	ao = 1
w:
	N = 0
	ce = m.G1
	if base.B2i32(ce == N)|base.B2i32(p == N) != 0 {
		goto x
	}
	ap = N
y:
	if ap != 0 {
		goto z
	}
	u = L
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	at = u
	au = t
C:
	av = at
	v = au
D:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	aw = av
	w = k
	P = v
	Q = l
F:
	cm = m.G1
	if cm == 0 {
		goto G
	}
	x = aw
	y = w
	z = P
H:
	cp = m.G1
	if z != 0 {
		goto I
	}
	aB = 1
J:
	if aB != 0 {
		goto K
	}
	n = x
L:
	ct = m.G1
	if ct == 0 {
		goto M
	}
	A = n
	U = y
	B = z
	V = Q
b:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if W < 0 {
		aR = W
		goto O
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = 127
	aG = int32(uint32(cw)>>22) & aF
	C = W
	D = aG
	aH = base.B2i32(aG != aF)
P:
	if aH != 0 {
		goto Q
	}
	aI = 1
R:
	if aI != 0 {
		goto S
	}
	X = D
T:
	cA = m.G1
	if cA != 0 {
		goto U
	}
	aK = X*1520566272 | int32(uint32(X*-862048943)>>15) ^ C
	aL = int32(uint32(aK*461845907)>>21) | aK*967612416
V:
	aM = C
	Y = aL
W:
	cB = m.G1
	if cB == 0 {
		goto X
	}
	aQ = aM
Y:
	aR = aQ
O:
	cC = m.G1
	if cC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 20
	bU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = bV
	ah = bW
	ai = bX
	I = bY
	J = bZ
	goto k
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = ad
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ac
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	m.StepsLeft = b
	return 0
l:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	p = b6
	goto m
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	d = aj
	q = base.B2i32(0 <= aj)
	goto o
p:
	if q != 0 {
		j = c + 16
		r = d & 8192
		s = base.B2i32(d&65536 == 0)
		goto q
	}
	A = c + 20
	U = q
	B = I
	V = J
	goto b
r:
	if s != 0 {
		aw = d
		w = j
		P = r
		Q = s
		goto F
	}
	if r != 0 {
		goto aa
	}
	ak = j
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	k = ak
	al = base.B2i32(uint32(d&532676608) < 12582912)
	K = 1
	l = cb
	goto s
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = ca
	goto ab
t:
	if al != 0 {
		av = d
		v = K
		goto D
	}
	am = 127
	an = int32(uint32(d)>>22) & am
	L = an
	t = base.B2i32(an != am)
	goto u
v:
	ao = cd
	goto w
x:
	ap = ao
	goto y
z:
	m.StepsLeft = b - 1
	cf = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		Z = L
		aa = k
		ab = t
		ac = l
		ad = 0
		goto a
	}
	u = cf
	goto A
B:
	aq = 0
	if u < aq {
		O = aq
		goto c
	}
	ar = u & 16777215
	ci = *(*int32)(unsafe.Add(a, _consts[43]))
	if ci <= ar {
		O = 0
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ar<<4)+uint32(_consts[44])))
	O = cj
c:
	as = O + 12
	ck = *(*int32)(unsafe.Add(a, uint32(as)))
	at = as
	au = ck
	goto C
E:
	A = v + (k + l)
	U = k
	B = v
	V = l
	goto b
G:
	if P != 0 {
		goto ac
	}
	R = w
ad:
	S = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aS = *(*int64)(unsafe.Add(a, _consts[103]))
	aT = aS ^ 7816392313619706465
	aU = aS ^ 8317987319222330741
	ax = S & -8
	e = R + ax
	aV = *(*int64)(unsafe.Add(a, _consts[104]))
	aW = aV ^ 8387220255154660723
	aX = aV ^ 7237128888997146477
	if ax != 0 {
		goto ae
	}
	af = aX
	be = aT
	bf = aU
	bg = aW
af:
	f = base.I64_extend_i32_u(S) << 56
	switch S&7 - 1 {
	case 0:
		bm = f
		goto d
	case 1:
		bl = f
		goto e
	case 2:
		bk = f
		goto f
	case 3:
		bj = f
		goto g
	case 4:
		bi = f
		goto h
	case 5:
		bh = f
		goto i
	case 6:
		goto ag
	default:
		ag = f
	}
ah:
	bn = ag ^ bg
	E = 16
	bo = be + bn
	bp = base.I64_rotl(bn, E) ^ bo
	F = 21
	bq = af + bf
	g = 32
	br = bp + base.I64_rotl(bq, g)
	bs = base.I64_rotl(bp, F) ^ br
	G = 13
	bt = bq ^ base.I64_rotl(af, G)
	bu = bo + bt
	bv = base.I64_rotl(bu, g) ^ 255 + bs
	bw = base.I64_rotl(bs, E) ^ bv
	H = 17
	bx = bu ^ base.I64_rotl(bt, H)
	by = bx + (ag ^ br)
	bz = base.I64_rotl(by, g) + bw
	bA = base.I64_rotl(bw, F) ^ bz
	bB = by ^ base.I64_rotl(bx, G)
	bC = bB + bv
	bD = base.I64_rotl(bC, g) + bA
	bE = base.I64_rotl(bA, E) ^ bD
	bF = base.I64_rotl(bB, H) ^ bC
	bG = bF + bz
	bH = base.I64_rotl(bG, g) + bE
	bI = base.I64_rotl(bE, F) ^ bH
	bJ = base.I64_rotl(bF, G) ^ bG
	bK = bJ + bD
	bL = base.I64_rotl(bK, g) + bI
	bM = base.I64_rotl(bJ, H) ^ bK
	bN = base.I64_rotl(bM, G) ^ (bM + bH)
	bO = bN + bL
	bP = base.I64_rotl(base.I64_rotl(bI, E)^bL, F) ^ base.I64_rotl(bN, H) ^ base.I64_rotl(bO, g) ^ bO
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(co)>>22) & az
	x = aA
	y = base.I32_wrap_i64(int64(uint64(bP)>>(uint(g)%64))^bP) & 2147483647
	z = base.B2i32(aA != az)
	goto H
ac:
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	R = cn
	goto ad
ae:
	T = R
	ae = aX
	aY = aT
	aZ = aU
	a0 = aW
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(T)))
	a2 = a1 ^ a0
	a3 = a2 + aY
	a4 = ae + aZ
	a5 = a4 ^ base.I64_rotl(ae, int64(13))
	a6 = a3 + a5
	a7 = a6 ^ base.I64_rotl(a5, int64(17))
	a8 = base.I64_rotl(a2, int64(16)) ^ a3
	a9 = 32
	ba = a8 + base.I64_rotl(a4, a9)
	bb = base.I64_rotl(a8, int64(21)) ^ ba
	bc = base.I64_rotl(a6, a9)
	bd = a1 ^ ba
	ay = T + 8
	if ay != e {
		T = ay
		ae = a7
		aY = bc
		aZ = bd
		a0 = bb
		goto ai
	}
	af = a7
	be = bc
	bf = bd
	bg = bb
	goto af
d:
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	ag = bm | cS
	goto ah
e:
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	bm = cR<<8 | bl
	goto d
f:
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	bl = cQ<<16 | bk
	goto e
g:
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	bk = cP<<24 | bj
	goto f
h:
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	bj = cO<<32 | bi
	goto g
i:
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	bi = cN<<40 | bh
	goto h
ag:
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	bh = cM<<48 | f
	goto i
I:
	aB = cp
	goto J
K:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(p == 1) != 0 {
		goto aj
	}
	aD = x
ak:
	n = aD
	goto L
aj:
	m.StepsLeft = b - 1
	cr = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cs = m.G1
	if cs == aC {
		Z = x
		aa = y
		ab = z
		ac = Q
		ad = aC
		goto a
	}
	aD = cr
	goto ak
M:
	aE = n*1520566272 | int32(uint32(n*-862048943)>>15) ^ y
	aM = n
	Y = int32(uint32(aE*461845907)>>21) | aE*967612416
	goto W
N:
	C = A
	D = U
	aH = B
	goto P
Q:
	aI = cu
	goto R
S:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(p == 2) != 0 {
		goto al
	}
	aJ = D
am:
	X = aJ
	goto T
al:
	m.StepsLeft = b - 1
	cy = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		Z = C
		aa = D
		ab = B
		ac = V
		ad = 2
		goto a
	}
	aJ = cy
	goto am
U:
	aL = c
	goto V
X:
	aN = 16
	aO = (int32(uint32(Y)>>(uint(aN)%32)) ^ Y) * -2048144789
	aP = (int32(uint32(aO)>>13) ^ aO) * -1028477387
	aQ = int32(uint32(aP)>>(uint(aN)%32)) ^ aP | -2147483648
	goto Y
Z:
	m.StepsLeft = b
	return aR
}
func Fn7890(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var c, e, Z, p, q, r, h, i, j, aO, aP, aQ, aR, aS, aT, aU int32
	var s, aV, aW, n, aa, aX, ab, aY, aZ, ac, a0, t, u, a1, v, C int32
	var a2, ad, ae, a3, o, af, ag, ah, ai, aj, ak, w, x, y, al, am int32
	var k, z, a4, a5, a6, an, D, a7, a8, ao, l, A, a9, E, F, ba int32
	var ap, bb, B, bc, aq, G, ar, as, H, I, J, K, L, N, O, bd int32
	var at, au, av, aw, ax, ay, az, be, bf, P, bg, bh, bi, Q, R, S int32
	var T, U, V, W, X, Y, bj, bk, bl, bm, bn, bo, f, bp, bq, br int32
	g = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	c = l0
	e = l1
	Z = g
	p = g
	q = g
	r = g
	h = g
	i = g
	j = g
e:
	aO = m.G1
	if aO == 2 {
		goto f
	}
	s = g
g:
	aV = m.G1
	aW = m.G1
	if aW != 0 {
		goto h
	}
	n = base.B2i32(c == e)
i:
	if n != 0 {
		goto j
	}
	aa = 1
k:
	if aa == 0 {
		H = n
		I = p
		J = q
		K = r
		L = h
		N = i
		O = j
		goto b
	}
	aX = m.G1
	ab = 0
	if base.B2i32(aX == ab)|base.B2i32(s == ab) != 0 {
		goto l
	}
	ac = n
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	ah = ac
	ai = p
	aj = q
	ak = r
	w = h
	x = i
	y = j
o:
	al = ah
	am = ai
	k = aj
	z = ak
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	l = al
	A = am
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	F = A
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	B = F
c:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	ar = k
	as = z
x:
	H = l
	I = B
	J = ar
	K = as
	L = w
	N = x
	O = y
b:
	bd = m.G1
	if bd == 0 {
		goto y
	}
	at = H
	au = I
	av = J
	aw = K
	ax = L
	ay = N
	az = O
z:
	be = m.G1
	if be == 0 {
		goto A
	}
	P = c
B:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
D:
	bi = m.G1
	if bi == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 36
	aE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aF
	e = aN
	Z = aG
	p = aH
	q = aI
	r = aJ
	h = aL
	i = aK
	j = aM
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = Y
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = X
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 36
	m.StepsLeft = b
	return 0
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	s = aU
	goto g
h:
	n = Z
	goto i
j:
	aa = aV
	goto k
l:
	m.StepsLeft = b - 1
	aY = Fn6070(m, c, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Q = c
		R = n
		S = p
		T = q
		U = r
		V = h
		W = i
		X = j
		Y = 0
		goto a
	}
	ac = aY
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t & 1040384
	if u != 0 {
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	v = a1
G:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C&1040384 != 0 {
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ad = a2
I:
	if ad != v {
		at = t
		au = C
		av = v
		aw = u
		ax = h
		ay = i
		az = j
		goto z
	}
	ae = base.B2i32(u == 0)
	if u == 0 {
		goto J
	}
	o = int32(uint32(t)>>13) & 127
K:
	af = base.B2i32(o <= 0)
	if o <= 0 {
		H = af
		I = ae
		J = v
		K = o
		L = h
		N = i
		O = j
		goto b
	}
	ag = 16
	ah = af
	ai = ae
	aj = 0
	ak = o
	w = e + ag
	x = c + ag
	y = e + 20
	goto o
F:
	v = int32(uint32(t)>>13) & 127
	goto G
H:
	ad = int32(uint32(C)>>13) & 127
	goto I
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	o = a3
	goto K
q:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	if a5&4064 != 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	an = a6
M:
	D = *(*int32)(unsafe.Add(a, uint32(an+k)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if a7&4064 != 0 {
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ao = a8
O:
	*(*int32)(unsafe.Add(a, uint32(ao+k))) = D
	l = D
	A = base.B2i32(D == 0)
	goto r
L:
	an = w
	goto M
N:
	ao = x
	goto O
s:
	if A != 0 {
		B = A
		goto c
	}
	E = l & 3
	if E != 0 {
		B = E
		goto c
	}
	F = E
	goto t
u:
	m.StepsLeft = b - 1
	Fn4467(m, c, l)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bb = m.G1
	if bb == ap {
		Q = c
		R = l
		S = F
		T = k
		U = z
		V = w
		W = x
		X = y
		Y = ap
		goto a
	}
	goto v
w:
	aq = k + 4
	G = z - 1
	if G != 0 {
		al = l
		am = B
		k = aq
		z = G
		goto p
	}
	ar = aq
	as = G
	goto x
y:
	m.StepsLeft = b
	return c
A:
	bf = *(*int32)(unsafe.Add(a, _consts[38]))
	P = bf
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16857868, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		Q = P
		R = at
		S = au
		T = av
		U = aw
		V = ax
		W = ay
		X = az
		Y = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, a8, a9, ba, bb, bc, d, bd, be, bf, bg, bh, bi, bj, E, F int32
	var e, q, r, G, s, bk, bl, bm, bn, bo, bp, bq, j, br, bs, av int32
	var X, aw, bt, bu, H, bv, bw, Y, ax, bx, ay, by, bz, I, az, aA int32
	var bA, aB, J, Z, bB, aC, K, bC, bD, bE, bF, bG, k, bH, bI, bJ int32
	var bK, bL, bM, L, aa, ab, ac, ad, aD, bN, bO, bP, bQ, bR, bS, bT int32
	var aE, bU, bV, ae, bW, aF, bX, bY, aG, bZ, b0, b1, b2, b3, b4, b5 int32
	var l, b6, b7, b8, aH, b9, af, ca, aI, ag, ah, cb, ai, c, cc, n int32
	var cd, ce, cf, cg, ch, t, ci, cj, ck, cl, cm, aJ, aK, aL, aj, N int32
	var cn, co, cp, cq, cr, cs, ct, O, cu, cv, aM, cw, cx, u, P, Q int32
	var cy, aN, cz, aO, cA, cB, ak, cC, R, cD, aP, S, cE, cF, aQ, cG int32
	var v, cH, aR, aS, al, am, cI, cJ, cK, aT, cL, aU, cM, an, ao, ap int32
	var aq, cN, cO, cP, cQ, cR, cS, w, cT, cU, cV, aV, aW, cW, f, cX int32
	var aX, o, g, aY, h, cY, aZ, cZ, c0, a0, c1, T, c2, c3, c4, ar int32
	var c5, U, c6, c7, c8, a1, c9, V, da, db, dc, a2, as, dd, at, a3 int32
	var a4, au, a5, a6, de, a7, df, dg, W, dh, x, y, z, A, B, C int32
	var D, di, dj, dk, dl, dm, dn, i, do, dp, dq int32
	p = 0
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	E = l0
	F = l1
	e = l2
	q = p
	r = p
	G = p
	s = p
g:
	bk = m.G1
	if bk == 2 {
		goto h
	}
	j = p
i:
	br = m.G1
	if br == 0 {
		goto j
	}
	H = E
k:
	bv = m.G1
	if bv == 0 {
		goto l
	}
	J = H
	Z = F
m:
	bB = m.G1
	aC = 0
	if base.B2i32(bB == aC)|base.B2i32(j == aC) != 0 {
		goto n
	}
	af = r
o:
	ca = m.G1
	if ca == 0 {
		W = af
		goto b
	}
	aI = J
	ag = Z
	ah = af
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	ai = aI
	c = G
r:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	f = ah
t:
	cX = m.G1
	if cX == 0 {
		goto u
	}
	aX = q
	o = s
v:
	g = ai
	aY = ag
	h = aX
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = m.G1
	if cY == 0 {
		goto x
	}
	T = aY
y:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	ar = T
A:
	c5 = m.G1
	if c5 != 0 {
		goto B
	}
	U = base.B2i32(ar&-3 == 0)
C:
	c6 = m.G1
	if c6 == 0 {
		goto D
	}
	V = U
E:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	a2 = V
G:
	as = a2
H:
	dd = m.G1
	if dd == 0 {
		goto I
	}
	at = g
	a3 = as
	a4 = h
	au = f
	a5 = c
	a6 = o
J:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
L:
	dg = m.G1
	if dg == 0 {
		goto M
	}
	W = au
b:
	dh = m.G1
	if dh == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 28
	bc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = bd
	F = bj
	e = be
	q = bf
	r = bg
	G = bh
	s = bi
	goto g
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = D
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 28
	m.StepsLeft = b
	return 0
h:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	j = bq
	goto i
j:
	if E != 0 {
		at = E
		a3 = F
		a4 = q
		au = r
		a5 = G
		a6 = s
		goto J
	}
	bs = m.G0
	av = 16
	X = bs - av
	m.G0 = X
	aw = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aw
	bt = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	bu = Fn8588(m, bt)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + av
	H = base.B2i32(bu != 0)
	goto k
l:
	if H != 0 {
		aI = H
		ag = F
		ah = r
		goto p
	}
	bw = m.G0
	Y = bw - 16
	m.G0 = Y
	ax = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ax
	bx = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	ay = Fn8605(m, bx)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto O
	}
	I = 0
P:
	m.G0 = Y + 16
	az = 0
	aA = base.B2i32(I&1 == az)
	if aA == az {
		goto Q
	}
	m.StepsLeft = b - 1
	bA = Fn7945(m, I)
	a = m.M
	b = m.StepsLeft
	aB = bA
R:
	J = aB
	Z = aA
	goto m
O:
	by = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+32)))
	I = bz
	goto P
Q:
	aB = I<<8 | 14
	goto R
n:
	K = 0
	bC = m.G1
	if bC == 2 {
		goto S
	}
	L = e
	aa = J
	ab = K
	ac = K
	ad = 4376
	aD = K
T:
	bN = m.G1
	if bN == 2 {
		goto U
	}
	aE = K
V:
	bU = m.G1
	if bU == 0 {
		goto W
	}
	ae = aD
X:
	bW = m.G1
	aF = 0
	if base.B2i32(bW == aF)|base.B2i32(aE == aF) != 0 {
		goto Y
	}
	aG = L
Z:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b9 = m.G1
	if b9 == 1 {
		x = J
		y = Z
		z = q
		A = r
		B = G
		C = s
		D = 0
		goto a
	}
	af = aH
	goto o
S:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	L = bH
	aa = bI
	ab = bJ
	ac = bK
	ad = bL
	aD = bM
	goto T
ab:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ae
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	aH = 0
	goto d
U:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aE = bT
	goto V
W:
	m.StepsLeft = b - 1
	bV = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ae = bV
	goto X
Y:
	m.StepsLeft = b - 1
	bX = Fn3843(m, L, aa, ab, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ab
	}
	aG = bX
	goto Z
aa:
	aH = aG
	goto d
q:
	ai = 0
	c = e + 16
	goto r
s:
	n = 0
	cd = m.G1
	if cd == 2 {
		goto ac
	}
	aJ = n
	aK = n
	aL = n
	aj = n
	N = n
ad:
	cn = m.G1
	if cn == 2 {
		goto ae
	}
	O = n
af:
	cu = m.G1
	if cu == 0 {
		goto ag
	}
	u = aJ
	P = aK
	Q = aL
ah:
	cy = m.G1
	if P != 0 {
		goto ai
	}
	aN = 1
aj:
	if aN != 0 {
		goto ak
	}
	R = u
al:
	cD = m.G1
	if cD == 0 {
		goto am
	}
	S = P
an:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(O == 1) != 0 {
		goto ao
	}
	v = R
ap:
	cH = m.G1
	if cH == 0 {
		goto aq
	}
	al = S
	am = N
ar:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(O == 2) != 0 {
		goto as
	}
	aT = aj
at:
	cL = m.G1
	if cL == 0 {
		goto au
	}
av:
	aU = v
aw:
	cM = m.G1
	if cM == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = 1
	cW = m.G1
	if cW == aW {
		x = ai
		y = ag
		z = q
		A = ah
		B = c
		C = s
		D = aW
		goto a
	}
	f = aV
	goto t
ac:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aJ = ci
	aK = cj
	aL = ck
	aj = cm
	N = cl
	goto ad
c:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aq
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aj
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	aV = 0
	goto e
ae:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	O = ct
	goto af
ag:
	cv = m.G0
	aM = cv - 16
	m.G0 = aM
	cw = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	cx = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	u = cw
	P = base.B2i32(cx == 0)
	Q = aM
	goto ah
ai:
	aN = cy
	goto aj
ak:
	cz = m.G1
	aO = 0
	if base.B2i32(cz == aO)|base.B2i32(O == aO) != 0 {
		goto ay
	}
	ak = u
az:
	cC = m.G1
	if cC == 0 {
		aU = ak
		goto aw
	}
	R = ak
	goto al
ay:
	m.StepsLeft = b - 1
	cA = Fn4463(m, u, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		an = u
		ao = P
		ap = N
		aq = 0
		goto c
	}
	ak = cA
	goto az
am:
	aP = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aP
	S = aP
	goto an
ao:
	m.StepsLeft = b - 1
	cF = Fn4462(m, S, R, 7, 24)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cG = m.G1
	if cG == aQ {
		an = R
		ao = S
		ap = N
		aq = aQ
		goto c
	}
	v = cF
	goto ap
aq:
	aR = v + 20
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = v + 12
	*(*int64)(unsafe.Add(a, uint32(aS))) = 0
	al = aR
	am = aS
	goto ar
as:
	m.StepsLeft = b - 1
	cJ = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		an = v
		ao = al
		ap = am
		aq = 2
		goto c
	}
	aT = cJ
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = aT
	goto av
ax:
	m.G0 = Q + 16
	aV = aU
	goto e
u:
	aX = 0
	o = e + 20
	goto v
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ&1040384 == 0 {
		goto aA
	}
	if uint32(int32(uint32(aZ)>>13)&127) <= uint32(h) {
		W = f
		goto b
	}
	a0 = c
aB:
	c1 = *(*int32)(unsafe.Add(a, uint32(g+a0)))
	T = c1
	goto y
aA:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cZ <= h {
		W = f
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = c0
	goto aB
z:
	m.StepsLeft = b - 1
	c3 = Fn8777(m, T)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		x = g
		y = T
		z = h
		A = f
		B = c
		C = o
		D = 2
		goto a
	}
	ar = c3
	goto A
B:
	U = ar
	goto C
D:
	if U != 0 {
		as = U
		goto H
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	if c7&4064 != 0 {
		goto aC
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = c8
aD:
	c9 = *(*int32)(unsafe.Add(a, uint32(a1+g)))
	V = c9
	goto E
aC:
	a1 = c
	goto aD
F:
	m.StepsLeft = b - 1
	db = Fn3077(m, f, V)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		x = g
		y = V
		z = h
		A = f
		B = c
		C = o
		D = 3
		goto a
	}
	a2 = db
	goto G
I:
	g = g + 4
	aY = as
	h = h + 1
	goto w
K:
	a7 = 0
	m.StepsLeft = b - 1
	Fn8601(m, at, a7, a7)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		x = at
		y = a3
		z = a4
		A = au
		B = a5
		C = a6
		D = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b
	return W
}
func Fn7925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aO, aP, aQ, aR, aS, h, aT, aU, aV, aW, aX, aY, aZ, ac, G int32
	var l, H, ao, ap, ad, a0, a1, a2, a3, a4, a5, a6, i, a7, a8, I int32
	var a9, J, e, K, ba, aq, bb, bc, f, bd, w, be, ar, bf, x, n int32
	var bg, as, bh, o, bi, bj, bk, bl, bm, y, bn, bo, bp, bq, br, at int32
	var au, av, ae, L, bs, bt, bu, bv, bw, bx, by, N, bz, bA, aw, bB int32
	var bC, z, O, P, bD, ax, bE, ay, bF, bG, af, bH, Q, bI, az, R int32
	var bJ, bK, aA, bL, A, bM, aB, aC, ag, ah, bN, bO, bP, aD, bQ, aE int32
	var bR, ai, aj, ak, al, bS, bT, bU, bV, bW, bX, B, bY, bZ, b0, aF int32
	var aG, b1, am, b2, C, b3, b4, S, b5, b6, b7, an, b8, aH, c, d int32
	var b9, ca, j, T, D, U, aI, aJ, cb, cc, cd, aK, ce, aL, aM, g int32
	var p, cf, cg, aN, ch, ci, V, W, X, Y, cj, E, Z, aa, ab, ck int32
	var cl, cm, q, r, s, t, u, v, cn, co, cp, cq, cr, cs, k, ct int32
	var cu, cv int32
	F = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	ac = l0
	G = l1
	l = l2
	H = l3
	ao = F
	ap = F
	ad = F
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	i = F
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	J = ac
	e = ao
	K = ap
k:
	ba = m.G1
	aq = 0
	if base.B2i32(ba == aq)|base.B2i32(i == aq) != 0 {
		goto l
	}
	f = H
m:
	bd = m.G1
	if bd != 0 {
		goto n
	}
	w = base.B2i32(0 <= f)
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	x = G
	n = l
q:
	bg = m.G1
	if x != 0 {
		goto r
	}
	as = 1
s:
	if as != 0 {
		goto t
	}
	C = x
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	S = w
w:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	an = S
y:
	b8 = m.G1
	if b8 == 0 {
		V = an
		W = C
		X = n
		Y = e
		goto b
	}
	aH = an
	c = C
	d = n
z:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto A
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		E = j
		Z = c
		aa = d
		ab = e
		goto c
	}
	if j&3 != 0 {
		E = j
		Z = c
		aa = d
		ab = e
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T&2048 != 0 {
		E = j
		Z = c
		aa = d
		ab = T
		goto c
	}
	D = j
	U = T
	aI = base.B2i32(T&16415 != 16389)
B:
	if aI != 0 {
		goto C
	}
	aJ = 1
D:
	if aJ != 0 {
		goto E
	}
	g = D
	p = U
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
H:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	V = g
	W = c
	X = d
	Y = p
b:
	cj = m.G1
	if cj == 0 {
		goto K
	}
	E = V
	Z = W
	aa = X
	ab = Y
c:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 28
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = aT
	G = aZ
	l = aU
	H = aV
	ao = aW
	ap = aX
	ad = aY
	goto g
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = v
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ad
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 28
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
	i = a6
	goto i
j:
	a8 = m.G0
	I = a8 - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ac
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	J = a9
	e = I + 12
	K = I
	goto k
l:
	m.StepsLeft = b - 1
	bb = Fn7892(m, J, e, H)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		q = J
		r = G
		s = l
		t = H
		u = e
		v = 0
		goto a
	}
	f = bb
	goto m
n:
	w = J
	goto o
p:
	if w != 0 {
		aH = w
		c = G
		d = l
		goto z
	}
	ar = l + 4
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	x = bf
	n = ar
	goto q
r:
	as = bg
	goto s
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 1) != 0 {
		goto O
	}
	am = x
P:
	b2 = m.G1
	if b2 == 0 {
		goto Q
	}
R:
	C = am
	goto u
O:
	o = 0
	bi = m.G1
	if bi == 2 {
		goto S
	}
	at = o
	au = o
	av = o
	ae = o
	L = o
T:
	bs = m.G1
	if bs == 2 {
		goto U
	}
	N = o
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	z = at
	O = au
	P = av
X:
	bD = m.G1
	if O != 0 {
		goto Y
	}
	ax = 1
Z:
	if ax != 0 {
		goto aa
	}
	Q = z
ab:
	bI = m.G1
	if bI == 0 {
		goto ac
	}
	R = O
ad:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(N == 1) != 0 {
		goto ae
	}
	A = Q
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	ag = R
	ah = L
ah:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(N == 2) != 0 {
		goto ai
	}
	aD = ae
aj:
	bQ = m.G1
	if bQ == 0 {
		goto ak
	}
al:
	aE = A
am:
	bR = m.G1
	if bR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = 1
	b1 = m.G1
	if b1 == aG {
		q = w
		r = x
		s = n
		t = f
		u = e
		v = aG
		goto a
	}
	am = aF
	goto P
S:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	br = *(*int32)(unsafe.Add(a, uint32(y)+16))
	at = bn
	au = bo
	av = bp
	ae = br
	L = bq
	goto T
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = al
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ae
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
	aF = 0
	goto e
U:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	N = by
	goto V
W:
	bA = m.G0
	aw = bA - 16
	m.G0 = aw
	bB = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	bC = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	z = bB
	O = base.B2i32(bC == 0)
	P = aw
	goto X
Y:
	ax = bD
	goto Z
aa:
	bE = m.G1
	ay = 0
	if base.B2i32(bE == ay)|base.B2i32(N == ay) != 0 {
		goto ao
	}
	af = z
ap:
	bH = m.G1
	if bH == 0 {
		aE = af
		goto am
	}
	Q = af
	goto ab
ao:
	m.StepsLeft = b - 1
	bF = Fn4463(m, z, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		ai = z
		aj = O
		ak = L
		al = 0
		goto d
	}
	af = bF
	goto ap
ac:
	az = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = az
	R = az
	goto ad
ae:
	m.StepsLeft = b - 1
	bK = Fn4462(m, R, Q, 7, 24)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bL = m.G1
	if bL == aA {
		ai = Q
		aj = R
		ak = L
		al = aA
		goto d
	}
	A = bK
	goto af
ag:
	aB = A + 20
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = A + 12
	*(*int64)(unsafe.Add(a, uint32(aC))) = 0
	ag = aB
	ah = aC
	goto ah
ai:
	m.StepsLeft = b - 1
	bO = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ai = A
		aj = ag
		ak = ah
		al = 2
		goto d
	}
	aD = bO
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD
	goto al
an:
	m.G0 = P + 16
	aF = aE
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	goto R
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	S = b4
	goto w
x:
	m.StepsLeft = b - 1
	b6 = Fn3077(m, C, S)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		q = S
		r = C
		s = n
		t = f
		u = e
		v = 2
		goto a
	}
	an = b6
	goto y
A:
	D = aH
	U = e
	aI = ad
	goto B
C:
	aJ = b9
	goto D
E:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 3) != 0 {
		goto aq
	}
ar:
	cd = m.G1
	if cd != 0 {
		goto as
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = aK
	aM = ce
at:
	g = aL
	p = aM
	goto F
aq:
	m.StepsLeft = b - 1
	Fn7564(m, D)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		q = D
		r = c
		s = d
		t = f
		u = U
		v = 3
		goto a
	}
	goto ar
as:
	aL = D
	aM = U
	goto at
G:
	if p&1040384 != 0 {
		goto au
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aN = cg
av:
	*(*int32)(unsafe.Add(a, uint32(aN+f<<2))) = c
	if c == 0 {
		V = g
		W = c
		X = d
		Y = p
		goto b
	}
	if c&3 != 0 {
		V = g
		W = c
		X = d
		Y = p
		goto b
	}
	goto H
au:
	aN = g + 16
	goto av
I:
	m.StepsLeft = b - 1
	Fn4467(m, g, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		q = g
		r = c
		s = d
		t = f
		u = p
		v = 4
		goto a
	}
	goto J
K:
	m.G0 = K + 16
	m.StepsLeft = b
	return f
L:
	m.StepsLeft = b - 1
	Fn4103(m, E)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		q = E
		r = Z
		s = aa
		t = f
		u = ab
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7931(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bk, bl, bm, bn, bo, h, bp, bq, br, bs, bt, bu, c, s, ap int32
	var Q, aq, R, bv, bw, bx, by, bz, bA, bB, e, bC, bD, ar, t, i int32
	var bE, as, at, bF, bG, bH, bI, bJ, au, bK, bL, A, av, bM, S, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, aw, bV, bW, T, bX, ax, bY, bZ, U int32
	var b0, b1, b2, b3, b4, b5, ay, b6, b7, b8, az, b9, B, ca, cb, f int32
	var cc, cd, aA, V, u, ce, aB, cf, C, cg, ch, ci, cj, ck, D, cl int32
	var cm, cn, co, d, aC, aD, W, cp, cq, cr, cs, ct, cu, cv, X, cw int32
	var cx, aE, aF, E, Y, cy, aG, Z, cz, aH, cA, cB, aa, cC, aI, cD int32
	var cE, cF, cG, aJ, F, ab, ac, cH, cI, aK, cJ, ad, cK, cL, aL, aM int32
	var aN, aO, cM, cN, cO, cP, cQ, cR, G, cS, cT, cU, aP, aQ, cV, aR int32
	var g, cW, v, cX, H, cY, aS, cZ, c0, aT, c1, w, x, c2, aU, c3 int32
	var c4, c5, c6, c7, aV, c8, c9, I, aW, da, ae, db, dc, dd, de, df int32
	var dg, dh, di, aX, dj, dk, af, dl, aY, dm, dn, ag, do, dp, dq, dr int32
	var ds, dt, aZ, du, dv, dw, a0, dx, J, dy, a1, dz, dA, dB, dC, dD int32
	var K, dE, dF, dG, dH, L, ah, ai, a2, dI, dJ, dK, dL, dM, dN, dO int32
	var a3, dP, dQ, aj, dR, a4, dS, dT, a5, dU, dV, dW, dX, dY, dZ, d0 int32
	var N, d1, d2, d3, a6, d4, a7, y, ak, a8, d5, d6, z, d7, a9, d8 int32
	var d9, ea, eb, ec, ba, ed, ee, O, bb, ef, al, eg, eh, ei, ej, ek int32
	var el, em, en, bc, eo, ep, am, eq, bd, er, es, an, et, eu, ev, ew int32
	var ex, ey, be, ez, eA, eB, bf, eC, ao, eD, bg, bh, eE, eF, eG, bi int32
	var eH, bj, P, eI, j, k, l, n, o, p, eJ, eK, eL, eM, eN, eO int32
	var q, eP, eQ, eR int32
	r = 0
	bk = m.G1
	if bk == 2 {
		goto l
	}
	c = l0
	s = l1
	ap = r
	Q = r
	aq = r
	R = r
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	e = r
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	t = ap
	i = aq
q:
	bE = m.G1
	as = 0
	if base.B2i32(bE == as)|base.B2i32(e == as) != 0 {
		goto r
	}
	B = Q
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	f = R
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	V = t
	u = B
w:
	ce = m.G1
	if u != 0 {
		goto x
	}
	aB = 1
y:
	if aB != 0 {
		goto z
	}
	g = u
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	v = V
C:
	cX = m.G1
	if cX == 0 {
		goto D
	}
	H = s
E:
	cY = m.G1
	if cY == 0 {
		goto F
	}
	w = H
	x = v
G:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	J = c
I:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	a7 = J
K:
	y = a7
	ak = w
	a8 = x
L:
	d5 = m.G1
	if d5 == 0 {
		goto M
	}
	z = a8
N:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	ao = ak
P:
	eD = m.G1
	if eD == 0 {
		goto Q
	}
	bh = g
R:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
T:
	eG = m.G1
	if eG == 0 {
		goto U
	}
	bi = z
V:
	eH = m.G1
	if eH != 0 {
		goto W
	}
	bj = 0
X:
	P = bj
b:
	eI = m.G1
	if eI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bp
	s = bu
	ap = bq
	Q = br
	aq = bs
	R = bt
	goto m
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = p
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 24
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
	e = bB
	goto o
p:
	bD = m.G0
	ar = bD - 16
	m.G0 = ar
	t = 0
	i = ar
	goto q
r:
	at = 0
	bF = m.G1
	if bF == 2 {
		goto Z
	}
	A = c
	av = at
aa:
	bM = m.G1
	if bM != 0 {
		goto ab
	}
	S = 0
ac:
	bN = m.G1
	bO = m.G1
	if bO == 2 {
		goto ad
	}
	aw = at
ae:
	if base.B2i32(bN == 0)|base.B2i32(aw == 0) != 0 {
		goto af
	}
	T = A
ag:
	bX = m.G1
	if bX == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b9 = m.G1
	if b9 == 1 {
		j = c
		k = s
		l = t
		n = Q
		o = R
		p = 0
		goto a
	}
	B = az
	goto s
ai:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = A
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = S
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	az = 0
	goto c
Z:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	bL = *(*int32)(unsafe.Add(a, uint32(au)+4))
	A = bK
	av = bL
	goto aa
ab:
	S = av
	goto ac
ad:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aw = bU
	goto ae
af:
	m.StepsLeft = b - 1
	bV = Fn3568(m, A)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ai
	}
	T = bV
	goto ag
ah:
	if T < 0 {
		U = S
		goto d
	}
	ax = T & 16777215
	bY = *(*int32)(unsafe.Add(a, _consts[43]))
	if bY <= ax {
		U = 0
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[44])))
	U = bZ
d:
	az = U
	goto c
t:
	cb = *(*int32)(unsafe.Add(a, uint32(B+12)))
	f = base.B2i32(cb != 1)
	goto u
v:
	if f != 0 {
		P = t
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(B+71))))
	if cd&1 != 0 {
		P = t
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aA
	u = aA & 3145728
	goto w
x:
	aB = ce
	goto y
z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 1) != 0 {
		goto aj
	}
	aR = u
ak:
	g = aR
	goto A
aj:
	C = 0
	cg = m.G1
	if cg == 2 {
		goto al
	}
	d = c
	aC = C
	aD = C
	W = C
am:
	cp = m.G1
	if cp == 2 {
		goto an
	}
	X = C
ao:
	cw = m.G1
	if cw == 0 {
		goto ap
	}
	E = aC
	Y = aD
aq:
	cy = m.G1
	if E != 0 {
		goto ar
	}
	aG = 1
as:
	Z = 0
	cz = m.G1
	if base.B2i32(cz == Z)|base.B2i32(X == Z) != 0 {
		goto at
	}
	aH = Z
au:
	if aH != 0 {
		goto av
	}
	aa = Y
aw:
	cC = m.G1
	if cC == 0 {
		goto ax
	}
	F = E
	ab = aa
	ac = W
ay:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(X == 1) != 0 {
		goto az
	}
	ad = F
aA:
	cK = m.G1
	if cK == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = 1
	cV = m.G1
	if cV == aQ {
		j = c
		k = s
		l = V
		n = u
		o = f
		p = aQ
		goto a
	}
	aR = aP
	goto ak
al:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(D)))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	co = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = cl
	aC = co
	aD = cm
	W = cn
	goto am
f:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aO
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aN
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	aP = 0
	goto e
an:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	X = cv
	goto ao
ap:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = 127
	aF = int32(uint32(cx)>>22) & aE
	E = base.B2i32(aF != aE)
	Y = aF
	goto aq
ar:
	aG = cy
	goto as
at:
	aH = aG
	goto au
av:
	m.StepsLeft = b - 1
	cA = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aL = E
		aM = Y
		aN = W
		aO = 0
		goto f
	}
	aa = cA
	goto aw
ax:
	aI = d + 16
	m.StepsLeft = b - 1
	cD = Fn3575(m, aa)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cF&32 != 0 {
		goto aC
	}
	aJ = aI
aD:
	F = aJ
	ab = cD
	ac = cE
	goto ay
aC:
	cG = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cG
	goto aD
az:
	m.StepsLeft = b - 1
	cI = Fn7540(m, F, ac, ab)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cJ = m.G1
	if cJ == aK {
		aL = F
		aM = ab
		aN = ac
		aO = aK
		goto f
	}
	ad = cI
	goto aA
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cL&-3145729 | ad
	aP = ad
	goto e
B:
	if g == 1048576 {
		P = 1
		goto b
	}
	v = base.B2i32(g != 3145728)
	goto C
D:
	if v != 0 {
		bi = v
		goto V
	}
	H = base.B2i32(s == 0)
	goto E
F:
	if H != 0 {
		y = c
		ak = H
		a8 = v
		goto L
	}
	aS = c + 16
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cZ&32 != 0 {
		goto aE
	}
	aT = aS
aF:
	c1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	w = c1
	x = aT
	goto G
aE:
	c0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = c0
	goto aF
H:
	aU = 0
	c3 = m.G1
	if c3 == 2 {
		goto aG
	}
	I = c
	aW = aU
aH:
	da = m.G1
	if da != 0 {
		goto aI
	}
	ae = 0
aJ:
	db = m.G1
	dc = m.G1
	if dc == 2 {
		goto aK
	}
	aX = aU
aL:
	if base.B2i32(db == 0)|base.B2i32(aX == 0) != 0 {
		goto aM
	}
	af = I
aN:
	dl = m.G1
	if dl == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dx = m.G1
	if dx == 1 {
		j = c
		k = w
		l = x
		n = g
		o = f
		p = 2
		goto a
	}
	J = a0
	goto I
aP:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = I
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ae
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 8
	a0 = 0
	goto g
aG:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 8
	c7 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	I = c8
	aW = c9
	goto aH
aI:
	ae = aW
	goto aJ
aK:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aX = di
	goto aL
aM:
	m.StepsLeft = b - 1
	dj = Fn3568(m, I)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aP
	}
	af = dj
	goto aN
aO:
	if af < 0 {
		ag = ae
		goto h
	}
	aY = af & 16777215
	dm = *(*int32)(unsafe.Add(a, _consts[43]))
	if dm <= aY {
		ag = 0
		goto h
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aY<<4)+uint32(_consts[44])))
	ag = dn
h:
	a0 = ag
	goto g
J:
	a1 = 0
	dz = m.G1
	if dz == 2 {
		goto aQ
	}
	L = x
	ah = w
	ai = J
	a2 = a1
aR:
	dI = m.G1
	if dI == 2 {
		goto aS
	}
	a3 = a1
aT:
	dP = m.G1
	if dP == 0 {
		goto aU
	}
	aj = a2
aV:
	dR = m.G1
	a4 = 0
	if base.B2i32(dR == a4)|base.B2i32(a3 == a4) != 0 {
		goto aW
	}
	a5 = L
aX:
	dU = m.G1
	if dU == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d4 = m.G1
	if d4 == 1 {
		j = J
		k = w
		l = x
		n = g
		o = f
		p = 3
		goto a
	}
	a7 = a6
	goto K
aQ:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 16
	dD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	dF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = dE
	ah = dF
	ai = dG
	a2 = dH
	goto aR
aZ:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	a6 = 0
	goto i
aS:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	a3 = dO
	goto aT
aU:
	dQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = dQ
	goto aV
aW:
	m.StepsLeft = b - 1
	dS = Fn7527(m, aj, L, ah, ai)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aZ
	}
	a5 = dS
	goto aX
aY:
	a6 = a5
	goto i
M:
	d6 = *(*int32)(unsafe.Add(a, _consts[105]))
	z = d6
	goto N
O:
	a9 = 0
	d8 = m.G1
	if d8 == 2 {
		goto a0
	}
	O = y
	bb = a9
a1:
	ef = m.G1
	if ef != 0 {
		goto a2
	}
	al = 0
a3:
	eg = m.G1
	eh = m.G1
	if eh == 2 {
		goto a4
	}
	bc = a9
a5:
	if base.B2i32(eg == 0)|base.B2i32(bc == 0) != 0 {
		goto a6
	}
	am = O
a7:
	eq = m.G1
	if eq == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eC = m.G1
	if eC == 1 {
		j = y
		k = ak
		l = z
		n = g
		o = f
		p = 4
		goto a
	}
	ao = bf
	goto P
a9:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(be))) = O
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = al
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	bf = 0
	goto j
a0:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 8
	ec = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(ba)))
	ee = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	O = ed
	bb = ee
	goto a1
a2:
	al = bb
	goto a3
a4:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bc = en
	goto a5
a6:
	m.StepsLeft = b - 1
	eo = Fn3568(m, O)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto a9
	}
	am = eo
	goto a7
a8:
	if am < 0 {
		an = al
		goto k
	}
	bd = am & 16777215
	er = *(*int32)(unsafe.Add(a, _consts[43]))
	if er <= bd {
		an = 0
		goto k
	}
	es = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[44])))
	an = es
k:
	bf = an
	goto j
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	bh = bg
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16994304, i)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		j = y
		k = ao
		l = z
		n = bh
		o = f
		p = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bj = bi
	goto X
Y:
	m.G0 = i + 16
	m.StepsLeft = b
	return P
}
func Fn8027(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ag, ah, ai, aj, ak, g, al, am, an, ao, ap, c, N, h, i int32
	var O, aq, ar, as, at, au, av, aw, j, ax, ay, P, q, e, az, Q int32
	var R, aA, S, T, C, r, k, aB, s, D, E, aC, U, aD, aE, V int32
	var aF, W, aG, d, F, X, t, u, Y, Z, aa, ab, G, aH, ac, H int32
	var v, I, aI, ad, aJ, aK, l, n, o, aL, aM, aN, w, J, K, aO int32
	var aP, L, aQ, aR, aS, x, y, z, A, B, aT, aU, aV, aW, aX, aY int32
	var p, aZ, a0, a1 int32
	var ae, af int64
	f = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	c = l0
	N = f
	h = f
	i = f
	O = f
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	j = f
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	q = N
	e = O
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	C = q
	r = h
	k = i
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
	E = C
n:
	aC = m.G1
	U = 0
	if base.B2i32(aC == U)|base.B2i32(j == U) != 0 {
		goto o
	}
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	V = E
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	H = V
	v = r
	I = k
t:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	l = H
	n = v
	o = I
b:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	w = l
	J = n
	K = o
c:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	L = c
B:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = al
	N = am
	h = an
	i = ap
	O = ao
	goto f
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = B
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = e
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	j = aw
	goto h
i:
	ay = m.G0
	P = ay - 16
	m.G0 = P
	q = base.B2i32(c == 0)
	e = P
	goto j
k:
	if q != 0 {
		l = q
		n = h
		o = i
		goto b
	}
	Q = c & 3
	if Q != 0 {
		l = Q
		n = h
		o = i
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = base.B2i32(R&31 != 12)
	if R&31 != 12 {
		l = aA
		n = h
		o = i
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = S & -2
	C = T
	r = T
	k = S
	goto l
m:
	s = C
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18084512 {
		V = s
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if D != 0 {
		s = D
		goto F
	}
	E = D
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, r, 18084512)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		x = c
		y = E
		z = r
		A = k
		B = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	W = c + 20
	if k&1 == 0 {
		goto G
	}
	d = W
H:
	F = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	ae = *(*int64)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(F+28)))
	af = *(*int64)(unsafe.Add(a, uint32(F+32)))
	if af == 0 {
		goto d
	}
	if ae == af {
		goto d
	}
	w = 16830901
	J = d
	K = X
	goto c
G:
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	d = aG
	goto H
I:
	w = 16901415
	J = d
	K = k
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	t = X + 208
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		goto K
	}
	Z = t
L:
	aa = 0
	ab = base.B2i32(u == aa)
	if ab == aa {
		goto M
	}
	ac = ab
N:
	H = ac
	v = d
	I = Z
	goto t
K:
	Y = u + 12
	if u != d {
		t = Y
		goto J
	}
	Z = Y
	goto L
M:
	G = d + 12
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	ac = G
	goto N
u:
	m.StepsLeft = b - 1
	Fn8028(m, v)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aJ = m.G1
	if aJ == ad {
		x = c
		y = H
		z = v
		A = I
		B = ad
		goto a
	}
	goto v
w:
	m.G0 = e + 16
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16782526)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		x = c
		y = l
		z = n
		A = o
		B = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	aP = *(*int32)(unsafe.Add(a, _consts[106]))
	L = aP
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16819710, e)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		x = L
		y = w
		z = J
		A = K
		B = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, ao, j, d int32
	var f, i, R, n, o, ap, aq, ar, as, at, au, av, s, aw, ax, S int32
	var A, c, ay, az, aA, T, U, V, p, t, aB, B, W, aC, X, aD int32
	var aE, aF, Y, aG, g, Z, aH, C, aI, aa, D, E, ab, u, F, G int32
	var H, aJ, aK, ac, aL, I, aM, q, v, w, x, y, aN, aO, aP, J int32
	var K, L, N, O, P, aQ, aR, aS, aT, aU, aV, h, aW, aX, aY int32
	var aZ, r, a0, k, a1, z, Q int64
	l = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	j = l0
	d = l1
	f = l2
	i = l3
	R = l
	n = l
	o = l
	r = 0
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	s = l
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	A = l
	c = R
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	V = A
	p = n
	t = o
	k = r
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
l:
	aC = m.G1
	X = 0
	if base.B2i32(aC == X)|base.B2i32(s == X) != 0 {
		goto m
	}
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	u = d
	F = f
	G = i
	H = t
r:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	I = u
t:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	q = I
	v = F
	w = G
	x = p
	y = H
	z = k
a:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 36
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+32))
	j = ai
	d = aj
	f = ak
	i = al
	R = am
	n = ao
	o = an
	r = aZ
	goto d
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = P
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = N
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 36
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
	s = av
	goto f
g:
	ax = m.G0
	S = ax - 32
	m.G0 = S
	A = base.B2i32(d == 0)
	c = S
	goto h
i:
	if A != 0 {
		q = d
		v = f
		w = i
		x = n
		y = o
		z = r
		goto a
	}
	if d&3 != 0 {
		q = d
		v = f
		w = i
		x = n
		y = o
		z = r
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&31 != 12 {
		q = d
		v = f
		w = i
		x = n
		y = o
		z = r
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[75]))
	a0 = *(*int64)(unsafe.Add(a, uint32(aA+192)))
	T = *(*int32)(unsafe.Add(a, uint32(d+16)))
	U = T & -2
	V = U
	p = U
	t = T
	k = a0
	goto j
k:
	B = V
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 18085344 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if W != 0 {
		B = W
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, p, 18085344)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		J = d
		K = f
		L = i
		N = p
		O = t
		Q = k
		P = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Y = d + 20
	if t&1 == 0 {
		goto z
	}
	g = Y
A:
	Z = g + 8
	a1 = *(*int64)(unsafe.Add(a, uint32(Z)))
	if k != a1 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aH = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	C = *(*int32)(unsafe.Add(a, uint32(j+24)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[107]))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	aa = g + 4
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	E = c + 12
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(aa))) = E
	if int32(uint32(aI)>>3)&1 != 0 {
		goto D
	}
	ab = C
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	u = c + 20
	F = C
	G = D
	H = E
	goto r
z:
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	g = aG
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g
	*(*int64)(unsafe.Add(a, uint32(Z))) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	goto C
D:
	ab = 0
	goto E
s:
	m.StepsLeft = b - 1
	aK = Fn4149(m, j, 4412, u, 4413, c)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aL = m.G1
	if aL == ac {
		J = u
		K = F
		L = G
		N = p
		O = H
		Q = k
		P = ac
		goto b
	}
	I = aK
	goto t
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return I
v:
	m.StepsLeft = b - 1
	Fn4020(m, q, 16831364)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		J = q
		K = v
		L = w
		N = x
		O = y
		Q = z
		P = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8149(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a9, ba, bb, bc, bd, t, be, bf, bg, bh, bi, i, j, W, aq int32
	var X, bj, bk, bl, bm, bn, bo, bp, e, bq, br, ar, c, bs, as, A int32
	var bt, bu, bv, bw, bx, B, by, bz, bA, bB, f, q, u, at, bC, bD int32
	var bE, bF, bG, bH, bI, Y, bJ, r, bK, bL, au, av, aw, C, D, bM int32
	var Z, ax, bN, ay, bO, bP, bQ, az, bR, aA, E, F, bS, bT, aa, bU int32
	var aB, bV, bW, aC, aD, aE, aF, bX, bY, bZ, b0, b1, b2, G, b3, b4 int32
	var b5, aG, b6, d, b7, b8, aH, ab, aI, b9, ca, H, cb, cc, g, cd int32
	var ce, I, cf, ac, cg, ch, ci, cj, ck, ad, cl, cm, cn, J, aJ, ae int32
	var co, cp, cq, cr, cs, ct, cu, K, cv, cw, aK, s, cx, aL, aM, cy int32
	var cz, v, cA, cB, cC, aN, w, L, aO, cD, cE, cF, aP, cG, aQ, af int32
	var cH, N, cI, aR, cJ, cK, aS, aT, cL, ag, ah, ai, cM, cN, cO, cP int32
	var cQ, cR, aj, cS, cT, cU, aU, aV, cV, h, cW, cX, cY, aW, cZ, c0 int32
	var ak, al, am, O, c1, c2, c3, an, P, Q, c4, c5, R, c6, c7, c8 int32
	var x, S, ao, c9, da, aX, db, dc, dd, de, df, dg, dh, aY, di, dj int32
	var dk, dl, dm, dn, do, aZ, dp, dq, T, dr, a0, a1, ds, dt, a2, du int32
	var dv, dw, dx, dy, dz, a3, dA, dB, dC, dD, dE, a4, dF, U, dG, V int32
	var dH, dI, dJ, a5, a6, a7, a8, dK, dL, ap, dM, dN, dO, k, l, n int32
	var o, p, dP, dQ, dR, dS, dT, dU, y, dV, dW, dX int32
	var dY int64
	z = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	i = l0
	j = l1
	W = z
	aq = z
	X = z
j:
	bj = m.G1
	if bj == 2 {
		goto k
	}
	e = z
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	c = aq
n:
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(e == as) != 0 {
		goto o
	}
	d = W
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	H = X
r:
	cb = m.G1
	if cb == 0 {
		goto s
	}
	g = H
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	I = i
v:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	h = I
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	al = h
	am = j
	O = d
z:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	an = al
	P = am
	Q = O
d:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
	R = an
E:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	x = R
	S = P
	ao = Q
I:
	c9 = m.G1
	if c9 == 0 {
		goto J
	}
K:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	U = ao
M:
	dG = m.G1
	if dG == 0 {
		goto N
	}
	V = S
O:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	dJ = m.G1
	if dJ == 0 {
		goto R
	}
	a5 = x
	a6 = V
	a7 = U
	a8 = g
S:
	dK = m.G1
	if dK == 0 {
		goto T
	}
	ap = a5
U:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	dO = m.G1
	if dO == 0 {
		goto X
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
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = be
	j = bi
	W = bg
	aq = bf
	X = bh
	goto j
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = p
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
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
	e = bp
	goto l
m:
	br = m.G0
	ar = br - 32
	m.G0 = ar
	c = ar
	goto n
o:
	A = 0
	bt = m.G1
	if bt == 2 {
		goto Y
	}
	f = i
	q = 18089328
	u = A
	at = A
Z:
	bC = m.G1
	if bC == 2 {
		goto aa
	}
	Y = A
ab:
	bJ = m.G1
	if bJ != 0 {
		goto ac
	}
	r = base.B2i32(f == 0)
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
	aw = A
	C = u
	D = r
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
ah:
	bN = m.G1
	ay = 0
	if base.B2i32(bN == ay)|base.B2i32(Y == ay) != 0 {
		goto ai
	}
aj:
	bP = m.G1
	if bP == 0 {
		goto ak
	}
al:
	bQ = m.G1
	if bQ == 0 {
		goto am
	}
	E = C
	F = D
b:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	aa = q
ao:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(Y == 1) != 0 {
		goto ap
	}
aq:
	bW = m.G1
	if bW == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b6 = m.G1
	if b6 == 1 {
		k = i
		l = j
		n = W
		o = X
		p = 0
		goto a
	}
	d = aG
	goto p
Y:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f = by
	q = bz
	u = bB
	at = bA
	goto Z
f:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aF
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aD
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aG = 0
	goto e
aa:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Y = bI
	goto ab
ac:
	r = at
	goto ad
ae:
	if r != 0 {
		E = u
		F = r
		goto b
	}
	if f&3 != 0 {
		E = u
		F = r
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if bL&31 != 12 {
		E = u
		F = r
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	av = au & -2
	aw = av
	C = au
	D = av
	goto af
ag:
	Z = aw
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == Z {
		goto al
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if ax != 0 {
		Z = ax
		goto as
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4019(m, D, q)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aC = q
		aD = C
		aE = D
		aF = 0
		goto f
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	az = f + 20
	if C&1 != 0 {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bR
au:
	aG = aA
	goto e
at:
	aA = az
	goto au
an:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = bT
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4020(m, f, aa)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bV = m.G1
	if bV == aB {
		aC = aa
		aD = E
		aE = F
		aF = aB
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b8 = m.G0
	aH = 16
	ab = b8 - aH
	m.G0 = ab
	aI = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aI
	b9 = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	ca = Fn8588(m, b9)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aH
	H = base.B2i32(base.B2i32(ca != 0) == 0)
	goto r
s:
	if H != 0 {
		a5 = i
		a6 = j
		a7 = d
		a8 = H
		goto S
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+236)))
	g = cc
	goto t
u:
	switch g {
	case 0:
		x = i
		S = j
		ao = d
		goto I
	case 1:
	default:
		an = i
		P = j
		Q = d
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d+224)))
	I = ce
	goto v
w:
	ac = 0
	cg = m.G1
	if cg == 2 {
		goto av
	}
	J = I
	aJ = ac
	ae = ac
aw:
	co = m.G1
	if co == 2 {
		goto ax
	}
	K = ac
ay:
	cv = m.G1
	if cv == 0 {
		goto az
	}
	s = aJ
aA:
	cx = m.G1
	aL = 0
	if base.B2i32(cx == aL)|base.B2i32(K == aL) != 0 {
		goto aB
	}
	v = J
aC:
	cA = m.G1
	if cA == 0 {
		goto aD
	}
	w = v
	L = ae
aE:
	aO = 1
	cD = m.G1
	if cD|L == 0 {
		af = w<<(uint(aO)%32) | aO
		goto aF
	}
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(K == 1) != 0 {
		goto aG
	}
	aQ = w
aH:
	af = aQ
aF:
	cH = m.G1
	if cH == 0 {
		goto aI
	}
	N = af
aJ:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(K == 2) != 0 {
		goto aK
	}
	aS = N
aL:
	aT = aS
aM:
	cL = m.G1
	if cL == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = 1
	cV = m.G1
	if cV == aV {
		k = I
		l = j
		n = d
		o = g
		p = aV
		goto a
	}
	h = aU
	goto x
av:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	J = cl
	aJ = cn
	ae = cm
	goto aw
c:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ai
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	aU = 0
	goto g
ax:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	K = cu
	goto ay
az:
	cw = m.G0
	aK = cw - 16
	m.G0 = aK
	s = aK
	goto aA
aB:
	aM = 0
	m.StepsLeft = b - 1
	cy = Fn6429(m, J, aM)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		ag = J
		ah = ae
		ai = aM
		goto c
	}
	v = cy
	goto aC
aD:
	if v == 0 {
		aT = 2
		goto aM
	}
	m.StepsLeft = b - 1
	cB = Fn5667(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(cC+36)))
	w = aN
	L = base.B2i32(aN+1073741824 < 0)
	goto aE
aG:
	m.StepsLeft = b - 1
	cF = Fn3269(m, w)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cG = m.G1
	if cG == aP {
		ag = w
		ah = L
		ai = aP
		goto c
	}
	aQ = cF
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = af
	N = s + 8
	goto aJ
aK:
	aR = 2
	m.StepsLeft = b - 1
	cJ = Fn3068(m, aR, N)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ag = N
		ah = L
		ai = aR
		goto c
	}
	aS = cJ
	goto aL
aN:
	m.G0 = s + 16
	aU = aT
	goto g
y:
	cX = base.B2i32(h == 2)
	if h == 2 {
		an = h
		P = cX
		Q = d
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, _consts[106]))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cZ = base.B2i32(aW&32 == 0)
	if aW&32 == 0 {
		goto aO
	}
	ak = h + 12
aP:
	dY = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dY
	al = ak
	am = cZ
	O = cY
	goto z
aO:
	c0 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ak = c0
	goto aP
A:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16994840, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		k = al
		l = am
		n = O
		o = g
		p = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c5 = *(*int32)(unsafe.Add(a, _consts[106]))
	R = c5
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16903756, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		k = R
		l = P
		n = Q
		o = g
		p = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	goto K
L:
	aX = 0
	db = m.G1
	if db == 2 {
		goto aQ
	}
	aY = aX
aR:
	di = m.G1
	if di == 2 {
		goto aS
	}
	aZ = aX
aT:
	dp = m.G1
	if dp == 0 {
		goto aU
	}
	T = aY
aV:
	dr = m.G1
	a0 = 0
	if base.B2i32(dr == a0)|base.B2i32(aZ == a0) != 0 {
		goto aW
	}
	a2 = T
aX:
	du = m.G1
	if du == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dF = m.G1
	if dF == 1 {
		k = x
		l = S
		n = ao
		o = g
		p = 4
		goto a
	}
	U = a4
	goto M
aQ:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aY = dh
	goto aR
aZ:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a1
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + a3
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = T
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a3
	a4 = 0
	goto h
aS:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aZ = do
	goto aT
aU:
	dq = *(*int32)(unsafe.Add(a, _consts[69]))
	T = dq
	goto aV
aW:
	a1 = 0
	m.StepsLeft = b - 1
	ds = Fn6416(m, T, a1)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aZ
	}
	a2 = ds
	goto aX
aY:
	a4 = a2
	goto h
N:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	V = c + 12
	goto O
P:
	m.StepsLeft = b - 1
	Fn8083(m, x, V)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		k = x
		l = V
		n = U
		o = g
		p = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dL = *(*int32)(unsafe.Add(a, _consts[106]))
	ap = dL
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, ap, 16854672, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		k = ap
		l = a6
		n = a7
		o = a8
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ap, aq, ar, as, at, d, au, av, aw, ax, ay, az, aA, j, l int32
	var F, G, v, R, S, aB, aC, aD, aE, aF, aG, aH, k, aI, aJ, g int32
	var w, n, x, H, aK, T, aL, aM, y, aN, U, V, I, aO, W, aP int32
	var aQ, aR, aS, aT, J, aU, X, aV, aW, aX, aY, aZ, a0, a1, Y, a2 int32
	var Z, a3, z, a4, aa, ab, a5, a6, c, a7, ac, ad, ae, a8, af, a9 int32
	var ba, bb, bc, bd, be, bf, K, bg, bh, bi, L, ag, bj, N, bk, ah int32
	var bl, ai, o, bm, A, bn, bo, bp, h, bq, B, br, bs, bt, bu, O int32
	var bv, bw, bx, by, aj, bz, bA, p, q, r, bB, bC, bD, bE, bF, bG int32
	var e, bH, bI, bJ int32
	var bK, ak, bL, al, P, am, C, D, s, bM, bN, i, an, ao, f, Q int64
	var t, u int64
	E = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	j = l0
	l = l1
	F = l2
	G = l3
	v = l4
	R = E
	S = E
	ak = 0
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	k = E
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	w = F
	n = G
	x = R
	H = S
	P = ak
k:
	aK = m.G1
	T = 0
	if base.B2i32(aK == T)|base.B2i32(k == T) != 0 {
		goto l
	}
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
	y = w
	C = P
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	I = y
	s = C
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	N = I
s:
	bk = m.G1
	if bk == 0 {
		o = N
		t = s
		goto e
	}
	ah = N
	Q = s
t:
	bl = m.G1
	if bl != 0 {
		goto u
	}
	ai = base.I32_wrap_i64(Q)
v:
	o = ai
	t = Q
e:
	bm = m.G1
	if bm != 0 {
		goto w
	}
	A = l + 16
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	h = o
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	B = A
B:
	br = m.G1
	if br == 0 {
		goto C
	}
D:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
b:
	bu = m.G1
	if bu == 0 {
		goto F
	}
	O = h
G:
	bv = m.G1
	if bv == 0 {
		goto H
	}
I:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(k == 4) != 0 {
		goto J
	}
c:
	by = m.G1
	if by == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 36
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bK = *(*int64)(unsafe.Add(a, uint32(d)+24))
	az = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = au
	l = aA
	F = av
	G = aw
	v = ax
	R = ay
	S = az
	ak = bK
	goto g
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = r
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 36
	m.StepsLeft = b
	return
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	k = aH
	goto i
j:
	aJ = m.G0
	g = aJ - 32
	m.G0 = g
	bL = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bL
	al = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = al
	w = g + 24
	n = g + 16
	x = g
	H = g + 8
	P = al
	goto k
l:
	m.StepsLeft = b - 1
	Fn8234(m, w, n, H)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		p = w
		q = n
		u = P
		r = 0
		goto a
	}
	goto m
n:
	am = *(*int64)(unsafe.Add(a, uint32(x)+24))
	y = base.B2i32(am&1 == 0)
	C = am
	goto o
p:
	if y != 0 {
		ah = y
		Q = C
		goto t
	}
	D = C >> 1
	U = base.B2i32(2147483647 < uint64(D+1073741824))
	if U != 0 {
		I = U
		s = D
		goto q
	}
	V = 1
	o = base.I32_wrap_i64(D)<<(uint(V)%32) | V
	t = D
	goto e
r:
	W = 0
	aP = m.G1
	if aP == 2 {
		goto M
	}
	i = s
	X = W
	an = 0
N:
	aV = m.G1
	if aV == 2 {
		goto O
	}
	Y = W
P:
	a2 = m.G1
	if a2 == 0 {
		goto Q
	}
	z = X
	f = an
R:
	a4 = m.G1
	aa = 0
	if base.B2i32(a4 == aa)|base.B2i32(Y == aa) != 0 {
		goto S
	}
	c = z
T:
	a7 = m.G1
	if a7 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bj = m.G1
	if bj == ag {
		p = I
		q = n
		u = s
		r = ag
		goto a
	}
	N = L
	goto s
M:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aT)))
	bM = *(*int64)(unsafe.Add(a, uint32(J)))
	bN = *(*int64)(unsafe.Add(a, uint32(J)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	i = bM
	X = aU
	an = bN
	goto N
V:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = f
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	L = 0
	goto d
O:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	Y = a1
	goto P
Q:
	if !(uint64(i+1073741824) <= 2147483647) {
		ao = i >> 63
		a3 = *(*int32)(unsafe.Add(a, _consts[26]))
		z = a3
		f = ao ^ i - ao
		goto R
	}
	Z = 1
	L = base.I32_wrap_i64(i)<<(uint(Z)%32) | Z
	goto d
S:
	ab = 1
	m.StepsLeft = b - 1
	a5 = Fn3252(m, z, 2, ab)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == ab {
		goto V
	}
	c = a5
	goto T
U:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&16384 != 0 {
		goto W
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = f
	if 4294967296 <= uint64(f) {
		goto X
	}
	af = base.B2i32(base.I32_wrap_i64(f) != 0)
Y:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = af
Z:
	if i < 0 {
		goto aa
	}
ab:
	L = c
	goto d
W:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto ac
	}
	ad = 0
ad:
	if 4294967296 <= uint64(f) {
		goto ae
	}
	ae = ad
af:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac&-16744449 | ae
	goto Z
ac:
	ad = 32768
	goto ad
ae:
	ae = 65536
	goto af
X:
	af = 2
	goto Y
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 & -8193
	goto ab
u:
	ai = ah
	goto v
w:
	A = n
	goto x
y:
	m.StepsLeft = b - 1
	bo = Fn8219(m, o)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		p = o
		q = A
		u = t
		r = 2
		goto a
	}
	h = bo
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	B = base.B2i32(h == 0)
	goto B
C:
	if B != 0 {
		goto b
	}
	if h&3 != 0 {
		goto b
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn4467(m, v, h)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		p = h
		q = B
		u = t
		r = 3
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = j
	O = base.B2i32(j == 0)
	goto G
H:
	if O != 0 {
		goto c
	}
	if j&3 != 0 {
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4467(m, v, j)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		p = O
		q = B
		u = t
		r = 4
		goto a
	}
	goto c
K:
	aj = l + 28
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	bA = bz & 51199
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(bA)
	m.G0 = x + 32
	goto L
}
func Fn8309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bd, be, bf, bg, bh, f, bi, bj, bk, bl, bm, bn, c, T, w int32
	var x, at, au, bo, bp, bq, br, bs, bt, bu, g, bv, bw, av, aw, k int32
	var d, y, bx, ax, by, ay, bz, az, bA, z, A, U, bB, aA, B, bC int32
	var bD, bE, bF, bG, l, bH, bI, bJ, bK, bL, V, C, aB, W, aC, bM int32
	var bN, bO, bP, bQ, bR, bS, X, bT, aD, Y, Z, aa, bU, aE, bV, bW int32
	var h, bX, aF, bY, bZ, aG, ab, b0, aH, b1, b2, aI, aJ, aK, b3, b4 int32
	var b5, b6, b7, b8, n, b9, ca, cb, aL, cc, e, cd, aM, aN, D, E int32
	var i, ce, F, cf, aO, cg, ch, ci, cj, ck, G, cl, cm, cn, co, ac int32
	var ad, H, aP, cp, cq, cr, cs, ct, cu, cv, aQ, cw, cx, ae, af, cy int32
	var aR, cz, cA, cB, cC, cD, cE, cF, cG, cH, I, cI, cJ, cK, aS, cL int32
	var J, cM, aT, aU, aV, ag, cN, aW, cO, cP, cQ, cR, cS, K, cT, cU int32
	var cV, cW, ah, ai, o, aX, cX, cY, cZ, c0, c1, c2, c3, aY, c4, c5 int32
	var aj, ak, c6, aZ, c7, c8, a0, c9, da, db, dc, dd, de, df, L, dg int32
	var dh, di, a1, dj, a2, dk, dl, N, dm, a3, dn, do, dp, dq, dr, al int32
	var ds, dt, du, am, an, a4, dv, dw, dx, dy, dz, dA, dB, ao, dC, dD int32
	var p, dE, O, P, dF, a5, dG, dH, a6, dI, Q, dJ, ap, dK, dL, a7 int32
	var dM, a8, a9, dN, dO, dP, dQ, dR, dS, aq, dT, dU, dV, ba, dW, R int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, ar, d5, d6, d7, d8, d9, ea, eb int32
	var ec, bb, ed, ee, ef, eg, eh, ei, ej, bc, ek, el, em, en, eo, ep int32
	var eq, q, as, er, es, et, r, s, t, u, v, eu, ev, ew, ex, ey int32
	var ez, j, eA, eB, eC int32
	_ = cz
	S = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	c = l0
	T = l1
	w = l2
	x = l3
	at = S
	au = S
k:
	bo = m.G1
	if bo == 2 {
		goto l
	}
	g = S
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	k = T
	d = at
	y = au
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	A = w
	U = y
q:
	bB = m.G1
	aA = 0
	if base.B2i32(bB == aA)|base.B2i32(g == aA) != 0 {
		goto r
	}
	e = A
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	D = c
	E = x
	i = U
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	F = E
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	J = F
z:
	cM = m.G1
	if cM == 0 {
		goto A
	}
	ag = D
B:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	a2 = ag
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	N = a2
F:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	R = N
H:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	eq = m.G1
	if eq == 0 {
		goto K
	}
	q = R
	as = e
c:
	er = m.G1
	if er == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 24
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bi
	T = bn
	w = bj
	x = bk
	at = bl
	au = bm
	goto k
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = v
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 24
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
	g = bu
	goto m
n:
	bw = m.G0
	av = bw - 48
	m.G0 = av
	aw = T - c
	k = aw
	d = av
	y = base.B2i32(aw < 2)
	goto o
p:
	if y != 0 {
		z = y
		goto b
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	by = base.B2i32(uint32(ax-58) < 4294967286)
	if uint32(ax-58) < 4294967286 {
		z = by
		goto b
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	bz = base.B2i32(uint32(ay-58) < 4294967286)
	if uint32(ay-58) < 4294967286 {
		z = bz
		goto b
	}
	if k == 2 {
		q = c
		as = w
		goto c
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	bA = base.B2i32(uint32(az-58) < 4294967286)
	if uint32(az-58) < 4294967286 {
		q = c
		as = w
		goto c
	}
	z = bA
b:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	A = d + 32
	U = z
	goto q
r:
	B = 0
	bC = m.G1
	if bC == 2 {
		goto M
	}
	V = 16897885
	C = A
	aB = B
	W = B
	aC = B
N:
	bM = m.G1
	if bM == 2 {
		goto O
	}
	X = B
P:
	bT = m.G1
	if bT == 0 {
		goto Q
	}
	Z = aB
	aa = aC
R:
	bU = m.G1
	aE = 0
	if base.B2i32(bU == aE)|base.B2i32(X == aE) != 0 {
		goto S
	}
	h = Z
T:
	bX = m.G1
	if bX == 0 {
		goto U
	}
	ab = W
V:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(X == 1) != 0 {
		goto W
	}
X:
	b2 = m.G1
	if b2 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cc = m.G1
	if cc == 1 {
		r = c
		s = A
		t = x
		u = U
		v = 0
		goto a
	}
	e = aL
	goto s
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	V = bH
	C = bL
	aB = bI
	W = bJ
	aC = bK
	goto N
e:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aK
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aa
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
	aL = 0
	goto d
O:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	X = bS
	goto P
Q:
	aD = m.G0
	Y = aD - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = C
	Z = aD
	aa = Y
	goto R
S:
	m.StepsLeft = b - 1
	bV = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aI = Z
		aJ = W
		aK = 0
		goto e
	}
	h = bV
	goto T
U:
	aF = h + 16
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bY&32 != 0 {
		goto Z
	}
	aG = aF
aa:
	ab = aG
	goto V
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bZ
	goto aa
W:
	m.StepsLeft = b - 1
	Fn7445(m, h, ab, V, C)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b1 = m.G1
	if b1 == aH {
		aI = h
		aJ = ab
		aK = aH
		goto e
	}
	goto X
Y:
	m.G0 = aa + 16
	aL = h
	goto d
t:
	aM = c - 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	D = aM
	E = aN
	i = aN - 45
	goto u
v:
	switch i {
	case 0, 13:
	default:
		J = E
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	F = d + 16
	goto w
x:
	aO = 0
	cg = m.G1
	if cg == 2 {
		goto ab
	}
	ac = e
	ad = 16979008
	H = F
	aP = aO
ac:
	cp = m.G1
	if cp == 2 {
		goto ad
	}
	aQ = aO
ae:
	cw = m.G1
	if cw == 0 {
		goto af
	}
	af = aP
ag:
	cy = m.G1
	aR = 0
	if base.B2i32(cy == aR)|base.B2i32(aQ == aR) != 0 {
		goto ah
	}
ai:
	cB = m.G1
	if cB == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = 1
	cL = m.G1
	if cL == aS {
		r = D
		s = e
		t = F
		u = i
		v = aS
		goto a
	}
	goto y
ab:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(G)))
	cm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(G)+8))
	co = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ac = cl
	ad = cm
	H = cn
	aP = co
	goto ac
ak:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ac
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = af
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	goto f
ad:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aQ = cv
	goto ae
af:
	cx = m.G0
	ae = cx - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = H
	af = ae
	goto ag
ah:
	m.StepsLeft = b - 1
	cz = Fn7440(m, ac, ad, H)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto ak
	}
	goto ai
aj:
	m.G0 = af + 16
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	aT = 10
	if aT <= k {
		goto al
	}
	aU = k
am:
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	ag = aV
	goto B
al:
	aU = aT
	goto am
C:
	aW = 0
	cO = m.G1
	if cO == 2 {
		goto an
	}
	ah = e
	ai = 16811712
	o = d
	aX = aW
ao:
	cX = m.G1
	if cX == 2 {
		goto ap
	}
	aY = aW
aq:
	c4 = m.G1
	if c4 == 0 {
		goto ar
	}
	ak = aX
as:
	c6 = m.G1
	aZ = 0
	if base.B2i32(c6 == aZ)|base.B2i32(aY == aZ) != 0 {
		goto at
	}
	a0 = o
au:
	c9 = m.G1
	if c9 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		r = ag
		s = e
		t = J
		u = i
		v = 2
		goto a
	}
	a2 = a1
	goto D
an:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	cU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ah = cT
	ai = cU
	o = cV
	aX = cW
	goto ao
aw:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ak
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	a1 = 0
	goto g
ap:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aY = c3
	goto aq
ar:
	c5 = m.G0
	aj = c5 - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = o
	ak = aj
	goto as
at:
	m.StepsLeft = b - 1
	c7 = Fn7440(m, ah, ai, o)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aw
	}
	a0 = c7
	goto au
av:
	m.G0 = ak + 16
	a1 = a0
	goto g
E:
	dl = *(*int32)(unsafe.Add(a, _consts[5]))
	N = dl
	goto F
G:
	a3 = 0
	dn = m.G1
	if dn == 2 {
		goto ax
	}
	am = N
	an = e
	a4 = a3
ay:
	dv = m.G1
	if dv == 2 {
		goto az
	}
	ao = a3
aA:
	dC = m.G1
	if dC == 0 {
		goto aB
	}
	O = an
	P = a4
aC:
	dF = m.G1
	a5 = 0
	if base.B2i32(dF == a5)|base.B2i32(ao == a5) != 0 {
		goto aD
	}
	a6 = O
aE:
	dI = m.G1
	if dI != 0 {
		goto aF
	}
	Q = P + 8
aG:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(ao == 1) != 0 {
		goto aH
	}
	a7 = Q
aI:
	dM = m.G1
	if dM == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dW = m.G1
	if dW == 1 {
		r = N
		s = e
		t = J
		u = i
		v = 3
		goto a
	}
	R = ba
	goto H
ax:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 12
	dr = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(al)))
	dt = *(*int32)(unsafe.Add(a, uint32(al)+8))
	du = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = ds
	an = du
	a4 = dt
	goto ay
i:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = a9
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = P
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 12
	ba = 0
	goto h
az:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	ao = dB
	goto aA
aB:
	dD = m.G0
	p = dD - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = an
	dE = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dE
	O = p + 8
	P = p
	goto aC
aD:
	m.StepsLeft = b - 1
	dG = Fn7606(m, O)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		a8 = O
		a9 = 0
		goto i
	}
	a6 = dG
	goto aE
aF:
	Q = a6
	goto aG
aH:
	ap = 1
	m.StepsLeft = b - 1
	dK = Fn6087(m, ap, Q, am)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == ap {
		a8 = Q
		a9 = ap
		goto i
	}
	a7 = dK
	goto aI
aJ:
	m.G0 = P + 16
	ba = a7
	goto h
I:
	dY = m.G1
	if dY == 2 {
		goto aK
	}
	ar = R
aL:
	d5 = m.G1
	d6 = m.G1
	if d6 == 2 {
		goto aM
	}
	bb = 0
aN:
	if base.B2i32(d5 == 0)|base.B2i32(bb == 0) != 0 {
		goto aO
	}
aP:
	ee = m.G1
	if ee == 0 {
		goto aQ
	}
aR:
	ep = m.G1
	if ep == 1 {
		r = R
		s = e
		t = J
		u = i
		v = 4
		goto a
	}
	goto J
aK:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	ar = d4
	goto aL
aS:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + bc
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ar
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + bc
	goto aR
aM:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bb = ec
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4134(m, ar, 6, 10)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto aS
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(as))) = q + 2
	es = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	et = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	m.G0 = d + 48
	m.StepsLeft = b
	return es*10 + et - 528
}
func Fn8486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a2, a3, a4, a5, a6, g, a7, a8, a9, ba, bb, bc, bd, be, c int32
	var B, i, C, at, au, q, j, bf, bg, bh, bi, bj, bk, bl, r, bm int32
	var bn, ae, bo, af, e, bp, av, ag, bq, aw, ah, br, bs, bt, bu, bv int32
	var ax, bw, bx, ay, az, by, bz, bA, bB, bC, bD, bE, aA, bF, bG, aB int32
	var bH, D, E, bI, bJ, aC, F, bK, aD, bL, bM, aE, ai, bN, bO, bP int32
	var bQ, bR, bS, bT, aF, bU, bV, bW, aG, bX, f, bY, bZ, b0, b1, aH int32
	var o, G, b2, aj, b3, H, s, t, b4, b5, aI, b6, I, b7, aJ, b8 int32
	var aK, aL, J, p, K, L, b9, aM, aN, aO, aP, ak, al, N, u, ca int32
	var O, P, cb, cc, cd, am, ce, cf, Q, cg, an, ch, ci, cj, ck, cl int32
	var v, cm, cn, co, cp, cq, k, l, w, aQ, aR, cr, cs, ct, cu, cv int32
	var cw, cx, x, cy, cz, aS, cA, d, R, cB, aT, cC, S, cD, aU, cE int32
	var cF, aV, cG, cH, cI, y, z, cJ, cK, aW, cL, ao, cM, T, cN, cO int32
	var cP, ap, aq, ar, cQ, aX, as, aY, cR, cS, cT, U, V, W, X, cU int32
	var cV, cW, cX, cY, cZ, A, c0, c1, c2, c3, c4, aZ, c5, c6, a0, a1 int32
	var c7, Y, Z, aa, ab, ac, ad, c8, c9, da, db, dc, dd, h, de, df int32
	var dg int32
	n = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	B = l1
	i = l2
	C = n
	at = n
	au = n
	q = n
	j = n
i:
	bf = m.G1
	if bf == 2 {
		goto j
	}
	r = n
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	af = at
	e = au
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ag = af
o:
	bq = m.G1
	aw = 0
	if base.B2i32(bq == aw)|base.B2i32(r == aw) != 0 {
		goto p
	}
	f = C
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	o = ag
	G = q
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	H = f
	s = G
	t = j
u:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	I = H
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	aK = I
	aL = o
y:
	J = aK
	p = aL
	K = s
	L = t
c:
	b9 = m.G1
	if b9 != 0 {
		goto z
	}
	aM = c + 16
	if p != 0 {
		goto A
	}
	aN = aM
B:
	aO = aM
	aP = aN
C:
	ak = aO
	al = K
	N = L
	u = aP
d:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	O = ak
	P = al
E:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
	am = u
G:
	ce = m.G1
	if ce == 0 {
		goto H
	}
	Q = i
I:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(r == 3) != 0 {
		goto J
	}
K:
	c4 = m.G1
	if c4 == 0 {
		goto L
	}
	aZ = Q
M:
	c5 = m.G1
	if c5 == 0 {
		goto N
	}
	a0 = aZ
O:
	a1 = a0
P:
	c7 = m.G1
	if c7 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 32
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = a7
	B = be
	i = a8
	C = ba
	at = a9
	au = bb
	q = bc
	j = bd
	goto i
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ad
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ac
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 32
	m.StepsLeft = b
	return 0
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	r = bl
	goto k
l:
	bn = m.G0
	ae = bn - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 2
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	af = base.B2i32(bo&1 == 0)
	e = ae
	goto m
n:
	if af == 0 {
		goto R
	}
S:
	ak = C
	al = q
	N = j
	u = c + 16
	goto d
T:
	ag = av
	goto o
R:
	av = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if av != 0 {
		goto T
	}
	goto S
p:
	ah = 0
	br = m.G1
	if br == 2 {
		goto U
	}
	ay = ah
	az = ah
V:
	by = m.G1
	if by == 2 {
		goto W
	}
	aA = ah
X:
	bF = m.G1
	if bF == 0 {
		goto Y
	}
	D = ay
	E = az
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	F = D
ab:
	bK = m.G1
	aD = 0
	if base.B2i32(bK == aD)|base.B2i32(aA == aD) != 0 {
		goto ac
	}
	aE = F
ad:
	ai = aE
e:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bX = m.G1
	if bX == 1 {
		Y = i
		Z = C
		aa = ag
		ab = q
		ac = j
		ad = 0
		goto a
	}
	f = aG
	goto q
U:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = bw
	az = bx
	goto V
af:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = F
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = E
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	aG = 0
	goto f
W:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aA = bE
	goto X
Y:
	bG = m.G0
	aB = bG - 16
	m.G0 = aB
	bH = *(*int32)(unsafe.Add(a, _consts[108]))
	D = bH
	E = aB
	goto Z
aa:
	if D == 0 {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[109]))
	if bJ == 0 {
		ai = D
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aC
	F = aC
	goto ab
ag:
	ai = 18709248
	goto e
ac:
	m.StepsLeft = b - 1
	bL = Fn8865(m, F)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto af
	}
	aE = bL
	goto ad
ae:
	m.G0 = E + 16
	aG = ai
	goto f
r:
	if f == 0 {
		goto g
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if bZ != 0 {
		goto g
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if b0 == 0 {
		ak = f
		al = q
		N = j
		u = c + 16
		goto d
	}
g:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aH = 0
	o = aH
	G = base.B2i32(b1&1 == aH)
	goto s
t:
	if G != 0 {
		J = f
		p = o
		K = G
		L = j
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aj == 0 {
		J = f
		p = o
		K = aj
		L = j
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	H = b3
	s = aj
	t = e + 12
	goto u
v:
	m.StepsLeft = b - 1
	b5 = Fn7464(m, s, H, t)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b6 = m.G1
	if b6 == aI {
		Y = i
		Z = H
		aa = o
		ab = s
		ac = t
		ad = aI
		goto a
	}
	I = b5
	goto w
x:
	aJ = base.B2i32(I == 0)
	if I == 0 {
		J = aJ
		p = o
		K = s
		L = t
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = aJ
	aL = b8
	goto y
z:
	aO = J
	aP = p
	goto C
A:
	aN = p
	goto B
D:
	O = e + 8
	P = e + 4
	goto E
F:
	m.StepsLeft = b - 1
	cc = Fn6710(m, c, u, B, O, P)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		Y = i
		Z = O
		aa = u
		ab = P
		ac = N
		ad = 2
		goto a
	}
	am = cc
	goto G
H:
	switch am {
	case 0:
		a1 = i
		goto P
	case 1:
		aZ = i
		goto M
	default:
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = cf
	goto I
J:
	an = 0
	ch = m.G1
	if ch == 2 {
		goto ah
	}
	k = c
	l = B
	w = Q
	aQ = an
	aR = an
ai:
	cr = m.G1
	if cr == 2 {
		goto aj
	}
	x = an
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
	d = aQ
	R = aR
am:
	cB = m.G1
	if cB == 0 {
		goto an
	}
	S = R
ao:
	cD = m.G1
	aU = 0
	if base.B2i32(cD == aU)|base.B2i32(x == aU) != 0 {
		goto ap
	}
aq:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	aV = S
as:
	cG = m.G1
	if cG == 0 {
		goto at
	}
	y = l
	z = aV
au:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(x == 1) != 0 {
		goto av
	}
	ao = k
aw:
	cM = m.G1
	if cM == 0 {
		goto ax
	}
	T = ao
ay:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(x == 2) != 0 {
		goto az
	}
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	ap = T
	aq = y
	ar = z
aC:
	cQ = m.G1
	if cQ == 0 {
		goto aD
	}
	as = ap
	aY = aq
aE:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(x == 3) != 0 {
		goto aF
	}
aG:
	cT = m.G1
	if cT == 0 {
		goto aH
	}
aI:
	c3 = m.G1
	if c3 == 1 {
		Y = Q
		Z = O
		aa = am
		ab = P
		ac = N
		ad = 3
		goto a
	}
	goto K
ah:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 20
	cl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+8))
	co = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = cm
	l = cq
	w = cn
	aQ = co
	aR = cp
	goto ai
b:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = X
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = W
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	goto aI
aj:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	x = cx
	goto ak
al:
	cz = m.G0
	aS = cz - 48
	m.G0 = aS
	m.StepsLeft = b - 1
	cA = Fn7953(m, l)
	a = m.M
	b = m.StepsLeft
	d = aS
	R = cA
	goto am
an:
	if R != 0 {
		aV = R
		goto as
	}
	aT = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	cC = Fn7952(m, l)
	a = m.M
	b = m.StepsLeft
	if cC != 0 {
		ap = k
		aq = l
		ar = aT
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	S = aT
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn6673(m, S, w, 16821258, d)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		U = k
		V = l
		W = S
		X = 0
		goto b
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cH = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	cI = Fn7930(m, l)
	a = m.M
	b = m.StepsLeft
	y = cI
	z = cH
	goto au
av:
	m.StepsLeft = b - 1
	cK = Fn8428(m, k)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cL = m.G1
	if cL == aW {
		U = k
		V = y
		W = z
		X = aW
		goto b
	}
	ao = cK
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	T = d + 32
	goto ay
az:
	m.StepsLeft = b - 1
	Fn6673(m, z, w, 16976446, T)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		U = T
		V = y
		W = z
		X = 2
		goto b
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	aX = Fn7930(m, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aX
	as = d + 16
	aY = aX
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn6673(m, ar, w, 16821112, as)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		U = as
		V = aY
		W = ar
		X = 3
		goto b
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = c6
	goto O
Q:
	m.G0 = e + 16
	m.StepsLeft = b
	return a1
}
func Fn8518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a9, ba, bb, bc, bd, r, be, bf, bg, bh, bi, e, Z, aa, aI int32
	var ab, bj, bk, bl, bm, bn, bo, bp, f, bq, br, y, z, s, bs, aJ int32
	var bt, bu, c, bv, bw, l, n, bx, by, A, bz, bA, bB, bC, bD, B int32
	var bE, bF, bG, bH, ac, aK, ad, ae, bI, bJ, bK, bL, bM, bN, bO, C int32
	var bP, bQ, D, E, o, bR, aL, bS, bT, F, bU, aM, bV, G, H, bW int32
	var bX, aN, bY, I, bZ, b0, b1, aO, b2, af, ag, ah, ai, b3, b4, b5 int32
	var b6, b7, b8, J, b9, ca, cb, aP, aQ, cc, K, cd, p, ce, L, cf int32
	var aR, aj, N, cg, aS, ch, ci, cj, aT, ak, ck, cl, cm, q, cn, co int32
	var t, u, cp, cq, cr, al, O, cs, ct, P, cu, cv, cw, cx, cy, cz int32
	var am, cA, cB, cC, Q, an, ao, cD, cE, cF, cG, cH, cI, cJ, ap, cK int32
	var aU, cL, cM, aq, cN, aV, cO, cP, aW, aX, cQ, cR, cS, cT, cU, cV int32
	var ar, cW, cX, cY, cZ, c0, R, v, S, c1, aY, c2, c3, c4, c5, c6 int32
	var as, c7, c8, c9, T, k, aZ, da, db, dc, dd, de, df, dg, U, dh int32
	var di, at, d, dj, a0, au, dk, a1, dl, dm, V, dn, do, dp, W, dq int32
	var dr, a2, ds, av, dt, X, aw, du, dv, dw, a3, dx, ax, ay, az, dy int32
	var dz, dA, dB, dC, dD, aA, dE, dF, dG, a4, dH, aB, dI, dJ, dK, dL int32
	var dM, dN, aC, dO, dP, dQ, Y, aD, aE, dR, dS, dT, dU, dV, dW, dX int32
	var aF, dY, a5, dZ, d0, aG, d1, a6, d2, d3, a7, a8, d4, d5, d6, d7 int32
	var d8, d9, aH, ea, eb, ec, ed, ee, g, h, i, j, ef, eg, eh, ei int32
	var ej, ek, w, el, em, en int32
	x = 0
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	e = l0
	Z = l1
	aa = x
	aI = x
	ab = x
m:
	bj = m.G1
	if bj == 2 {
		goto n
	}
	f = x
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	z = Z
	s = aI
q:
	bs = m.G1
	aJ = 0
	if base.B2i32(bs == aJ)|base.B2i32(f == aJ) != 0 {
		goto r
	}
	c = z
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	l = aa
	n = ab
u:
	bx = m.G1
	if bx|n == 0 {
		goto v
	}
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	K = n
x:
	cd = m.G1
	if cd|K == 0 {
		R = c
		v = l
		S = K
		goto e
	}
	p = K
y:
	ce = m.G1
	if ce != 0 {
		goto z
	}
	L = base.B2i32(e == 0)
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	N = L
C:
	cg = m.G1
	if N != 0 {
		goto D
	}
	aS = 1
E:
	if aS != 0 {
		goto F
	}
G:
	cj = m.G1
	if cj == 0 {
		goto H
	}
	ak = N
I:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	q = c
K:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	t = q
	u = ak
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	cr = m.G1
	if cr == 0 {
		goto O
	}
	al = t
	O = u
f:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	P = al
Q:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	c0 = m.G1
	if c0 == 0 {
		goto T
	}
	R = P
	v = O
	S = p
e:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
	aB = R
V:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
X:
	ee = m.G1
	if ee == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = be
	Z = bi
	aa = bf
	aI = bg
	ab = bh
	goto m
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = j
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	m.StepsLeft = b
	return 0
n:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	f = bp
	goto o
p:
	br = m.G0
	y = br - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Z
	z = y + 12
	s = y
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn7957(m, z)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		g = z
		h = aa
		i = ab
		j = 0
		goto a
	}
	c = bt
	goto s
t:
	bw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	l = bw
	n = base.B2i32(c == 0)
	goto u
v:
	if base.B2i32(c&14 == 2)&base.B2i32(174 < uint32(c)) != 0 {
		p = n
		goto y
	}
	R = c
	v = l
	S = n
	goto e
w:
	A = 0
	bz = m.G1
	if bz == 2 {
		goto Z
	}
	ac = l
	aK = A
	ad = A
	ae = A
aa:
	bI = m.G1
	if bI == 2 {
		goto ab
	}
	C = A
ac:
	bP = m.G1
	if bP == 0 {
		goto ad
	}
	E = ac
	o = aK
ae:
	bR = m.G1
	aL = 0
	if base.B2i32(bR == aL)|base.B2i32(C == aL) != 0 {
		goto af
	}
	F = ad
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
	G = E
	H = ae
ai:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(C == 1) != 0 {
		goto aj
	}
	I = G
ak:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(C == 2) != 0 {
		goto al
	}
	aO = I
am:
	b2 = m.G1
	if b2 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = 1
	cc = m.G1
	if cc == aQ {
		g = c
		h = l
		i = n
		j = aQ
		goto a
	}
	K = aP
	goto x
Z:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	bF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ac = bE
	aK = bF
	ad = bH
	ae = bG
	goto aa
c:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ai
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ag
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aP = 0
	goto g
ab:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	C = bO
	goto ac
ad:
	bQ = m.G0
	D = bQ - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ac
	E = D + 12
	o = D
	goto ae
af:
	m.StepsLeft = b - 1
	bS = Fn7611(m, E)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		af = E
		ag = ad
		ah = ae
		ai = 0
		goto c
	}
	F = bS
	goto ag
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	G = aM
	H = bV
	goto ai
aj:
	m.StepsLeft = b - 1
	bX = Fn3570(m, G)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bY = m.G1
	if bY == aN {
		af = G
		ag = F
		ah = H
		ai = aN
		goto c
	}
	I = bX
	goto ak
al:
	m.StepsLeft = b - 1
	b0 = Fn7935(m, F, H, I, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		af = I
		ag = F
		ah = H
		ai = 2
		goto c
	}
	aO = b0
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	m.G0 = o + 16
	aP = base.B2i32(aO == 2)
	goto g
z:
	L = l
	goto A
B:
	if L != 0 {
		t = c
		u = L
		goto b
	}
	aR = e & 3
	if aR != 0 {
		t = c
		u = aR
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj&2048 != 0 {
		t = c
		u = aj
		goto b
	}
	N = base.B2i32(aj&16415 != 16389)
	goto C
D:
	aS = cg
	goto E
F:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 2) != 0 {
		goto ao
	}
ap:
	goto G
ao:
	m.StepsLeft = b - 1
	Fn7564(m, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		g = c
		h = N
		i = p
		j = 2
		goto a
	}
	goto ap
H:
	aT = base.B2i32(c == 0)
	if c == 0 {
		al = c
		O = aT
		goto f
	}
	ak = aT
	goto I
J:
	m.StepsLeft = b - 1
	cl = Fn8489(m, e, c, 10)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = c
		h = ak
		i = p
		j = 3
		goto a
	}
	q = cl
	goto K
L:
	co = base.B2i32(q == 10)
	if q == 10 {
		al = q
		O = co
		goto f
	}
	m.G0 = s + 16
	m.StepsLeft = b
	return q
M:
	m.StepsLeft = b - 1
	Fn4103(m, e)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		g = t
		h = u
		i = p
		j = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ct = *(*int32)(unsafe.Add(a, uint32(s)+12))
	P = ct
	goto Q
R:
	cv = m.G1
	if cv == 2 {
		goto aq
	}
	Q = 16900657
	an = e
	ao = P
ar:
	cD = m.G1
	if cD == 2 {
		goto as
	}
	ap = 0
at:
	cK = m.G1
	aU = 0
	if base.B2i32(cK == aU)|base.B2i32(ap == aU) != 0 {
		goto au
	}
	aq = Q
av:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ap == 1) != 0 {
		goto aw
	}
ax:
	cP = m.G1
	if cP == 0 {
		goto ay
	}
az:
	cZ = m.G1
	if cZ == 1 {
		g = P
		h = O
		i = p
		j = 5
		goto a
	}
	goto S
aq:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	cB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(am)+8))
	Q = cA
	an = cB
	ao = cC
	goto ar
h:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aX
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ao
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	goto az
as:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ap = cJ
	goto at
au:
	m.StepsLeft = b - 1
	cL = Fn7538(m, Q)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aW = Q
		aX = 0
		goto h
	}
	aq = cL
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4121(m, aq, an, ao)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cO = m.G1
	if cO == aV {
		aW = aq
		aX = aV
		goto h
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aY = 0
	c2 = m.G1
	if c2 == 2 {
		goto aA
	}
	T = 16878536
	k = 50
	aZ = aY
aB:
	da = m.G1
	if da == 2 {
		goto aC
	}
	U = aY
aD:
	dh = m.G1
	if dh == 0 {
		goto aE
	}
	d = aZ
aF:
	dj = m.G1
	if dj == 0 {
		goto aG
	}
	au = T
aH:
	dk = m.G1
	a1 = 0
	if base.B2i32(dk == a1)|base.B2i32(U == a1) != 0 {
		goto aI
	}
aJ:
	dm = m.G1
	if dm == 0 {
		goto aK
	}
	V = au
i:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	W = V
aM:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(U == 1) != 0 {
		goto aN
	}
	av = W
aO:
	dt = m.G1
	if dt == 0 {
		goto aP
	}
	X = av
	aw = k
aQ:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(U == 2) != 0 {
		goto aR
	}
	a3 = X
aS:
	dx = m.G1
	if dx == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dH = m.G1
	if dH == 1 {
		g = R
		h = v
		i = S
		j = 6
		goto a
	}
	aB = a4
	goto V
aA:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	c8 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	T = c7
	k = c9
	aZ = c8
	goto aB
d:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = az
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = d
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	a4 = 0
	goto j
aC:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	U = dg
	goto aD
aE:
	di = m.G0
	at = di - 32
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = 1610612736
	d = at
	goto aF
aG:
	if T != 0 {
		V = T
		goto i
	}
	a0 = 17013876
	if k == 0 {
		V = a0
		goto i
	}
	au = a0
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		ax = au
		ay = k
		az = 0
		goto d
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	do = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = do
	dp = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(dp)
	W = d + 4
	goto aM
aN:
	m.StepsLeft = b - 1
	dr = Fn7529(m, W)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	ds = m.G1
	if ds == a2 {
		ax = W
		ay = k
		az = a2
		goto d
	}
	av = dr
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = av
	X = d + 4
	aw = d + 30
	goto aQ
aR:
	m.StepsLeft = b - 1
	dv = Fn7513(m, 18726576, X, aw)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		ax = X
		ay = aw
		az = 2
		goto d
	}
	a3 = dv
	goto aS
aT:
	m.G0 = d + 32
	a4 = a3
	goto j
W:
	dJ = m.G1
	if dJ == 2 {
		goto aU
	}
	Y = aB
	aD = e
	aE = v
aV:
	dR = m.G1
	if dR == 2 {
		goto aW
	}
	aF = 0
aX:
	dY = m.G1
	a5 = 0
	if base.B2i32(dY == a5)|base.B2i32(aF == a5) != 0 {
		goto aY
	}
	aG = Y
aZ:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aF == 1) != 0 {
		goto a0
	}
a1:
	d3 = m.G1
	if d3 == 0 {
		goto a2
	}
a3:
	ed = m.G1
	if ed == 1 {
		g = aB
		h = v
		i = S
		j = 7
		goto a
	}
	goto X
aU:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aC)))
	dP = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Y = dO
	aD = dP
	aE = dQ
	goto aV
k:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = a8
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = a7
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aE
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	goto a3
aW:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aF = dX
	goto aX
aY:
	m.StepsLeft = b - 1
	dZ = Fn4032(m, Y, aD, aE)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		a7 = Y
		a8 = 0
		goto k
	}
	aG = dZ
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4122(m, aG)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	d2 = m.G1
	if d2 == a6 {
		a7 = aG
		a8 = a6
		goto k
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8525(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bU, bV, bW, bX, bY, l, bZ, b0, b1, b2, b3, b4, e, aW, aX int32
	var ah, aY, ai, b5, b6, b7, b8, b9, ca, cb, i, cc, cd, aZ, a0, N int32
	var c, O, ce, a1, cf, a2, a3, cg, ch, ci, cj, ck, a4, cl, cm, aj int32
	var ak, cn, co, cp, cq, cr, cs, ct, al, cu, cv, n, cw, a5, cx, cy int32
	var am, cz, a6, cA, cB, a7, cC, a8, a9, cD, ba, bb, cE, cF, cG, cH int32
	var cI, cJ, bc, cK, cL, cM, bd, cN, d, cO, be, bf, z, P, A, cP int32
	var Q, R, an, cQ, S, cR, cS, cT, cU, cV, B, cW, cX, cY, cZ, c0 int32
	var ao, T, bg, ap, bh, c1, c2, c3, c4, c5, c6, c7, aq, c8, bi, ar int32
	var as, at, c9, bj, da, db, o, dc, bk, dd, de, bl, au, df, bm, dg int32
	var dh, bn, bo, bp, di, dj, dk, dl, dm, dn, C, do, dp, dq, bq, br int32
	var dr, bs, av, U, f, ds, bt, dt, j, V, du, dv, W, dw, dx, dy int32
	var dz, dA, D, dB, dC, dD, dE, dF, E, p, bu, bv, aw, dG, dH, dI int32
	var dJ, dK, dL, dM, X, dN, dO, bw, dP, dQ, ax, g, dR, Y, dS, bx int32
	var dT, dU, Z, dV, dW, aa, dX, dY, by, dZ, ay, d0, d1, d2, az, aA int32
	var aB, d3, bz, d4, d5, d6, aC, aD, aE, aF, aG, d7, d8, d9, ea, eb int32
	var ec, F, ed, ee, ef, eg, eh, ei, ej, bA, aH, ek, bB, bC, ab, G int32
	var q, el, em, en, H, eo, ep, bD, bE, eq, bF, er, es, et, eu, ev int32
	var bG, ew, ex, I, bH, ey, ez, eA, eB, eC, eD, eE, bI, eF, eG, aI int32
	var eH, bJ, eI, eJ, bK, eK, eL, eM, eN, eO, eP, eQ, bL, eR, eS, eT int32
	var bM, eU, bN, aJ, eV, aK, eW, ac, eX, eY, eZ, e0, e1, J, e2, e3 int32
	var e4, e5, e6, K, r, bO, bP, aL, e7, e8, e9, fa, fb, fc, fd, ad int32
	var fe, ff, bQ, fg, fh, aM, h, fi, ae, fj, bR, fk, fl, af, fm, fn int32
	var ag, fo, fp, bS, fq, aN, fr, fs, ft, aO, aP, aQ, fu, bT, fv, fw int32
	var fx, aR, aS, aT, aU, aV, fy, fz, fA, fB, fC, fD, L, fE, fF, fG int32
	var fH, fI, s, t, u, v, w, x, fJ, fK, fL, fM, fN, fO, y, fP int32
	var fQ, fR int32
	_, _ = d4, fv
	k = 0
	bU = m.G1
	if bU == 2 {
		goto o
	}
	e = l0
	aW = k
	aX = k
	ah = k
	aY = k
	ai = k
p:
	b5 = m.G1
	if b5 == 2 {
		goto q
	}
	i = k
r:
	cc = m.G1
	if cc == 0 {
		goto s
	}
	N = aW
	c = aX
	O = aY
t:
	ce = m.G1
	if N != 0 {
		goto u
	}
	a1 = 1
v:
	if a1 == 0 {
		goto b
	}
	cf = m.G1
	a2 = 0
	if base.B2i32(cf == a2)|base.B2i32(i == a2) != 0 {
		goto w
	}
	d = O
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	z = N
	P = ah
	A = ai
z:
	cP = m.G1
	if cP == 0 {
		goto A
	}
	R = z
	an = P
B:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
	bs = A
D:
	av = R
	U = an
	f = bs
e:
	ds = m.G1
	if ds == 0 {
		goto E
	}
	j = e
	V = av
F:
	du = m.G1
	if du == 0 {
		goto G
	}
H:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
J:
	eh = m.G1
	if eh == 0 {
		goto b
	}
K:
	ei = m.G1
	if ei == 0 {
		goto L
	}
	ab = j
	G = V
	q = U
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	H = ab
O:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto P
	}
	bD = base.B2i32(H == 2)
Q:
	if bD != 0 {
		goto R
	}
	bE = 1
S:
	if bE != 0 {
		goto T
	}
	aJ = G
U:
	eV = m.G1
	if eV == 0 {
		goto V
	}
	aK = H
W:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
b:
	fI = m.G1
	if fI == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
o:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = bZ
	aW = b4
	aX = b0
	ah = b1
	aY = b2
	ai = b3
	goto p
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = x
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(y))) = s
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = w
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 24
	m.StepsLeft = b
	return
q:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	i = cb
	goto r
s:
	cd = m.G0
	aZ = cd - 48
	m.G0 = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	N = base.B2i32(a0 == 0)
	c = aZ
	O = a0
	goto t
u:
	a1 = ce
	goto v
w:
	a3 = 0
	cg = m.G1
	if cg == 2 {
		goto aa
	}
	aj = O
	ak = a3
ab:
	cn = m.G1
	if cn == 2 {
		goto ac
	}
	al = a3
ad:
	cu = m.G1
	if cu == 0 {
		goto ae
	}
	n = aj
af:
	cw = m.G1
	a5 = 0
	if base.B2i32(cw == a5)|base.B2i32(al == a5) != 0 {
		goto ag
	}
	am = ak
ah:
	cz = m.G1
	if am != 0 {
		goto ai
	}
	a6 = 1
aj:
	if a6 != 0 {
		goto ak
	}
	a9 = n
al:
	cD = m.G1
	if cD == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cN = m.G1
	if cN == 1 {
		s = e
		t = N
		u = ah
		v = O
		w = ai
		x = 0
		goto a
	}
	d = bd
	goto x
aa:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 8
	ck = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(a4)))
	cm = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aj = cl
	ak = cm
	goto ab
g:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bb
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	bd = 0
	goto f
ac:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	al = ct
	goto ad
ae:
	m.StepsLeft = b - 1
	cv = Fn7930(m, aj)
	a = m.M
	b = m.StepsLeft
	n = cv
	goto af
ag:
	m.StepsLeft = b - 1
	cx = Fn7672(m, n)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		ba = ak
		bb = 0
		goto g
	}
	am = cx
	goto ah
ai:
	a6 = cz
	goto aj
ak:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(al == 1) != 0 {
		goto an
	}
	a8 = n
ao:
	a9 = a8
	goto al
an:
	m.StepsLeft = b - 1
	cB = Fn7659(m, n)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cC = m.G1
	if cC == a7 {
		ba = am
		bb = a7
		goto g
	}
	a8 = cB
	goto ao
am:
	bd = a9
	goto f
y:
	be = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bf = 2
	z = be
	P = base.B2i32(be == bf)
	A = bf
	goto z
A:
	if P != 0 {
		av = z
		U = P
		f = A
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if Q == 0 {
		av = z
		U = Q
		f = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	R = c + 32
	an = Q
	goto B
C:
	S = 0
	cR = m.G1
	if cR == 2 {
		goto ap
	}
	ao = 16874511
	T = R
	bg = S
	ap = S
	bh = S
aq:
	c1 = m.G1
	if c1 == 2 {
		goto ar
	}
	aq = S
as:
	c8 = m.G1
	if c8 == 0 {
		goto at
	}
	as = bg
	at = bh
au:
	c9 = m.G1
	bj = 0
	if base.B2i32(c9 == bj)|base.B2i32(aq == bj) != 0 {
		goto av
	}
	o = as
aw:
	dc = m.G1
	if dc == 0 {
		goto ax
	}
	au = ap
ay:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(aq == 1) != 0 {
		goto az
	}
aA:
	dh = m.G1
	if dh == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = 1
	dr = m.G1
	if dr == br {
		s = e
		t = R
		u = an
		v = d
		w = A
		x = br
		goto a
	}
	bs = bq
	goto D
ap:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	cX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ao = cW
	T = c0
	bg = cX
	ap = cY
	bh = cZ
	goto aq
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bp
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ao
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = at
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	bq = 0
	goto h
ar:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aq = c7
	goto as
at:
	bi = m.G0
	ar = bi - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = T
	as = bi
	at = ar
	goto au
av:
	m.StepsLeft = b - 1
	da = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		bn = as
		bo = ap
		bp = 0
		goto i
	}
	o = da
	goto aw
ax:
	bk = o + 16
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if dd&32 != 0 {
		goto aC
	}
	bl = bk
aD:
	au = bl
	goto ay
aC:
	de = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = de
	goto aD
az:
	m.StepsLeft = b - 1
	Fn7445(m, o, au, ao, T)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dg = m.G1
	if dg == bm {
		bn = o
		bo = au
		bp = bm
		goto i
	}
	goto aA
aB:
	m.G0 = at + 16
	bq = o
	goto h
E:
	bt = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	j = bt
	V = base.B2i32(bt != dt)
	goto F
G:
	if V != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto H
I:
	W = 0
	dw = m.G1
	if dw == 2 {
		goto aE
	}
	E = 16997697
	p = c
	bu = W
	bv = W
	aw = W
aF:
	dG = m.G1
	if dG == 2 {
		goto aG
	}
	X = W
aH:
	dN = m.G1
	if dN == 0 {
		goto aI
	}
	ax = bu
	g = bv
aJ:
	dR = m.G1
	if dR == 0 {
		goto aK
	}
	Y = ax
aL:
	dS = m.G1
	bx = 0
	if base.B2i32(dS == bx)|base.B2i32(X == bx) != 0 {
		goto aM
	}
	Z = Y
aN:
	dV = m.G1
	if dV == 0 {
		goto aO
	}
	aa = aw
aP:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(X == 1) != 0 {
		goto aQ
	}
	ay = p
aR:
	d0 = m.G1
	if d0 == 0 {
		goto aS
	}
	az = E
	aA = ay
	aB = Z
aT:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(X == 2) != 0 {
		goto aU
	}
j:
	d6 = m.G1
	if d6 == 0 {
		goto aV
	}
k:
	eg = m.G1
	if eg == 1 {
		s = j
		t = V
		u = U
		v = d
		w = f
		x = 2
		goto a
	}
	goto J
aE:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 20
	dA = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = dB
	p = dF
	bu = dC
	bv = dD
	aw = dE
	goto aF
c:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aG
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aC
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aF
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 20
	goto k
aG:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	X = dM
	goto aH
aI:
	dO = m.G0
	bw = dO - 16
	m.G0 = bw
	m.StepsLeft = b - 1
	dP = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	ax = base.B2i32(dQ == 2)
	g = bw
	goto aJ
aK:
	if ax != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	Y = g + 8
	goto aL
aM:
	m.StepsLeft = b - 1
	dT = Fn8830(m, Y)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		aC = E
		aD = p
		aE = Y
		aF = aw
		aG = 0
		goto c
	}
	Z = dT
	goto aN
aO:
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = dW
	goto aP
aQ:
	m.StepsLeft = b - 1
	dY = Fn4000(m, 0, Z, aa, E, p)
	a = m.M
	b = m.StepsLeft
	by = 1
	dZ = m.G1
	if dZ == by {
		aC = E
		aD = p
		aE = Z
		aF = aa
		aG = by
		goto c
	}
	ay = dY
	goto aR
aS:
	d1 = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	d2 = *(*int32)(unsafe.Add(a, _consts[111]))
	az = d1
	aA = d2
	aB = g + 12
	goto aT
aU:
	bz = 1
	m.StepsLeft = b - 1
	d4 = Fn8712(m, az, aA, bz, aB)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == bz {
		aC = az
		aD = aA
		aE = aB
		aF = aa
		aG = 2
		goto c
	}
	goto j
aV:
	m.G0 = g + 16
	goto k
L:
	if j == 0 {
		goto aW
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if ej&8220 != 0 {
		goto aX
	}
	bB = j
aY:
	bC = bB
aZ:
	ab = bC
	G = 2
	q = c + 47
	goto M
aW:
	bC = 0
	goto aZ
aX:
	bA = j
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bA+20)))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if ek&8220 != 0 {
		bA = aH
		goto a0
	}
	bB = aH
	goto aY
N:
	m.StepsLeft = b - 1
	em = Fn8430(m, ab, q, 4644)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		s = ab
		t = G
		u = q
		v = d
		w = f
		x = 3
		goto a
	}
	H = em
	goto O
P:
	bD = q
	goto Q
R:
	bE = eo
	goto S
T:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(i == 4) != 0 {
		goto a1
	}
	bN = G
a2:
	aJ = bN
	goto U
a1:
	bF = 0
	er = m.G1
	if er == 2 {
		goto a3
	}
	I = H
	bH = bF
a4:
	ey = m.G1
	if ey == 2 {
		goto a5
	}
	bI = bF
a6:
	eF = m.G1
	if eF == 0 {
		goto a7
	}
	aI = bH
a8:
	eH = m.G1
	bJ = 0
	if base.B2i32(eH == bJ)|base.B2i32(bI == bJ) != 0 {
		goto a9
	}
	bK = I
ba:
	eK = m.G1
	if eK == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eU = m.G1
	if eU == 1 {
		s = H
		t = G
		u = q
		v = d
		w = f
		x = 4
		goto a
	}
	bN = bM
	goto a2
a3:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bG)))
	ex = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	I = ew
	bH = ex
	goto a4
bc:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = I
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aI
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 8
	bM = 0
	goto l
a5:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bI = eE
	goto a6
a7:
	m.StepsLeft = b - 1
	eG = Fn6057(m, I)
	a = m.M
	b = m.StepsLeft
	aI = eG
	goto a8
a9:
	m.StepsLeft = b - 1
	eI = Fn7557(m, aI, I)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bc
	}
	bK = eI
	goto ba
bb:
	bM = bK
	goto l
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	aK = c + 16
	goto W
X:
	ac = 0
	eX = m.G1
	if eX == 2 {
		goto bd
	}
	K = 16997653
	r = aK
	bO = ac
	bP = ac
	aL = ac
be:
	e7 = m.G1
	if e7 == 2 {
		goto bf
	}
	ad = ac
bg:
	fe = m.G1
	if fe == 0 {
		goto bh
	}
	aM = bO
	h = bP
bi:
	fi = m.G1
	if fi == 0 {
		goto bj
	}
	ae = aM
bk:
	fj = m.G1
	bR = 0
	if base.B2i32(fj == bR)|base.B2i32(ad == bR) != 0 {
		goto bl
	}
	af = ae
bm:
	fm = m.G1
	if fm == 0 {
		goto bn
	}
	ag = aL
bo:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(ad == 1) != 0 {
		goto bp
	}
	aN = r
bq:
	fr = m.G1
	if fr == 0 {
		goto br
	}
	aO = K
	aP = aN
	aQ = af
bs:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(ad == 2) != 0 {
		goto bt
	}
m:
	fx = m.G1
	if fx == 0 {
		goto bu
	}
n:
	fH = m.G1
	if fH == 1 {
		s = aK
		t = aJ
		u = q
		v = d
		w = f
		x = 5
		goto a
	}
	goto b
bd:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 20
	e1 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(J)))
	e3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = e2
	r = e6
	bO = e3
	bP = e4
	aL = e5
	goto be
d:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aV
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aR
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aU
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 20
	goto n
bf:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	ad = fd
	goto bg
bh:
	ff = m.G0
	bQ = ff - 16
	m.G0 = bQ
	m.StepsLeft = b - 1
	fg = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	aM = base.B2i32(fh == 2)
	h = bQ
	goto bi
bj:
	if aM != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	ae = h + 8
	goto bk
bl:
	m.StepsLeft = b - 1
	fk = Fn8830(m, ae)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		aR = K
		aS = r
		aT = ae
		aU = aL
		aV = 0
		goto d
	}
	af = fk
	goto bm
bn:
	fn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = fn
	goto bo
bp:
	m.StepsLeft = b - 1
	fp = Fn4000(m, 0, af, ag, K, r)
	a = m.M
	b = m.StepsLeft
	bS = 1
	fq = m.G1
	if fq == bS {
		aR = K
		aS = r
		aT = af
		aU = ag
		aV = bS
		goto d
	}
	aN = fp
	goto bq
br:
	fs = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aN
	ft = *(*int32)(unsafe.Add(a, _consts[111]))
	aO = fs
	aP = ft
	aQ = h + 12
	goto bs
bt:
	bT = 1
	m.StepsLeft = b - 1
	fv = Fn8712(m, aO, aP, bT, aQ)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bT {
		aR = aO
		aS = aP
		aT = aQ
		aU = ag
		aV = 2
		goto d
	}
	goto m
bu:
	m.G0 = h + 16
	goto n
Y:
	m.G0 = c + 48
	goto Z
}
func Fn8635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, T, U, V, W, X, e, Y, Z, aa, ab, ac, ad, ae, n, c int32
	var d, f, H, I, t, af, ag, ah, ai, aj, ak, al, o, am, u, J int32
	var K, i, an, p, q, ao, L, ap, aq, r, ar, s, as, N, h, at int32
	var v, j, au, w, av, aw, k, ax, ay, O, az, aA, P, aB, aC, Q int32
	var x, y, z, aD, aE, aF, A, aG, R, S, aH, B, C, D, E, F int32
	var G, aI, aJ, aK, aL, aM, aN, g, aO, aP, aQ int32
	l = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	n = l0
	c = l1
	d = l2
	f = l3
	H = l
	I = l
	t = l
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	o = l
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	p = H
	q = I
j:
	ao = m.G1
	L = 0
	if base.B2i32(ao == L)|base.B2i32(o == L) != 0 {
		goto k
	}
	r = p
l:
	ar = m.G1
	if ar != 0 {
		goto m
	}
	s = base.B2i32(r != -1)
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	v = r
	j = q
p:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	k = v
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	x = d
	y = f
	z = k
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
	A = c
v:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	R = z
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
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = Y
	c = ae
	d = Z
	f = aa
	H = ab
	I = ac
	t = ad
	goto f
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = G
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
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
	o = al
	goto h
i:
	u = 0
	J = base.B2i32(c == u) | base.B2i32(c&3 != u)
	if J == u {
		goto A
	}
	switch c {
	case 0:
		i = 18725124
		goto a
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	if c&1 != 0 {
		goto D
	}
	K = 18726620
E:
	i = K
a:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	p = an
	q = J
	goto j
A:
	i = c + 4
	goto a
C:
	i = 18725120
	goto a
B:
	i = 18725116
	goto a
D:
	K = 18725052
	goto E
k:
	m.StepsLeft = b - 1
	ap = Fn8732(m, n, p, c, d, f)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		B = d
		C = f
		D = p
		E = q
		F = t
		G = 0
		goto c
	}
	r = ap
	goto l
m:
	s = t
	goto n
o:
	if s != 0 {
		S = r
		goto y
	}
	if q == 0 {
		goto F
	}
	switch c {
	case 0:
		h = 18725124
		goto b
	default:
	case 2:
		goto G
	case 6:
		goto H
	}
	if c&1 != 0 {
		goto I
	}
	N = 18726620
J:
	h = N
b:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	v = h
	j = at
	goto p
F:
	h = c + 4
	goto b
H:
	h = 18725120
	goto b
G:
	h = 18725116
	goto b
I:
	N = 18725052
	goto J
q:
	w = 1
	m.StepsLeft = b - 1
	av = Fn8636(m, j, d, 0, w)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == w {
		B = d
		C = f
		D = v
		E = j
		F = s
		G = w
		goto c
	}
	k = av
	goto r
s:
	if k == 0 {
		goto d
	}
	if f == 0 {
		goto K
	}
L:
	O = 8
	az = *(*int32)(unsafe.Add(a, uint32(k+O)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	m.StepsLeft = b
	return base.B2i32(aA&15 != O)
d:
	if f != 0 {
		goto M
	}
	P = 0
N:
	aB = base.B2i32(d&1 == 0)
	if d&1 == 0 {
		goto O
	}
	Q = d<<8 | 14
P:
	x = Q
	y = P
	z = aB
	goto t
K:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ay&8 != 0 {
		goto d
	}
	goto L
M:
	P = 6
	goto N
O:
	m.StepsLeft = b - 1
	aC = Fn7945(m, d)
	a = m.M
	b = m.StepsLeft
	Q = aC
	goto P
u:
	m.StepsLeft = b - 1
	aE = Fn8733(m, n, j, c, x, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		B = x
		C = y
		D = z
		E = j
		F = s
		G = 2
		goto c
	}
	A = aE
	goto v
w:
	R = base.B2i32(A != 10) & base.B2i32(A&-3 != 0)
	goto x
z:
	m.StepsLeft = b
	return S
}
func Fn8657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a4, a5, a6, a7, a8, k, a9, ba, bb, bc, bd, c, h, an, ao int32
	var ap, be, bf, bg, bh, bi, bj, bk, s, bl, d, H, bm, aq, bn, t int32
	var u, bo, bp, I, v, w, bq, J, ar, as, at, x, K, br, au, L int32
	var bs, bt, bu, bv, bw, N, bx, by, bz, l, av, aw, bA, bB, bC, bD int32
	var bE, bF, bG, ax, bH, ay, bI, y, z, bJ, az, O, bK, bL, e, bM int32
	var P, aA, bN, aB, aC, bO, bP, bQ, bR, bS, bT, Q, bU, bV, bW, aD int32
	var bX, R, bY, A, S, bZ, b0, b1, b2, b3, b4, b5, b6, B, b7, b8 int32
	var b9, ca, cb, cc, cd, T, ce, aE, aF, cf, cg, i, ch, aG, aH, ci int32
	var cj, aI, ck, aJ, cl, aK, aL, cm, cn, co, cp, cq, aM, cr, cs, ct int32
	var cu, cv, U, aN, cw, V, cx, f, j, W, cy, cz, X, cA, cB, Y int32
	var cC, C, aO, aP, aQ, D, Z, aa, cD, ab, cE, cF, cG, cH, cI, ac int32
	var cJ, cK, cL, n, aR, aS, cM, cN, cO, cP, cQ, cR, cS, aT, cT, aU int32
	var cU, E, F, cV, aV, ad, cW, cX, g, cY, ae, aW, cZ, aX, aY, c0 int32
	var c1, c2, c3, c4, c5, af, c6, c7, c8, aZ, c9, ag, da, G, ah, o int32
	var db, dc, dd, a0, de, a1, a2, a3, p, df, ai, aj, ak, al, am, dg int32
	var dh, di, dj, dk, dl, q, dm, dn, do int32
	r = 0
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	c = l0
	h = l1
	an = r
	ao = r
	ap = r
j:
	be = m.G1
	if be == 2 {
		goto k
	}
	s = r
l:
	bl = m.G1
	if bl == 0 {
		goto m
	}
	d = an
	H = ap
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	t = ao
	u = H
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	v = h
	w = t
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	x = c
	K = v
t:
	br = m.G1
	au = 0
	if base.B2i32(br == au)|base.B2i32(s == au) != 0 {
		goto u
	}
	R = x
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	A = R
	S = K
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(s == 1) != 0 {
		goto y
	}
	V = A
z:
	cx = m.G1
	if cx == 0 {
		goto A
	}
	f = V
	j = S
	W = w
d:
	cy = m.G1
	if cy == 0 {
		goto B
	}
	X = W
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	D = f
	Z = j
	aa = d
E:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(s == 2) != 0 {
		goto F
	}
	ag = D
G:
	da = m.G1
	if da == 0 {
		goto H
	}
	G = ag
	ah = Z
	o = aa
e:
	db = m.G1
	if db == 0 {
		goto I
	}
	a3 = o
J:
	p = a3
a:
	df = m.G1
	if df == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = a9
	h = bd
	an = ba
	ao = bb
	ap = bc
	goto j
b:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = am
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = u
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 20
	m.StepsLeft = b
	return 0
k:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	s = bk
	goto l
m:
	d = 10
	H = base.B2i32(c == 0)
	goto n
o:
	if H != 0 {
		p = d
		goto a
	}
	if c&3 != 0 {
		p = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bn = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.B2i32(aq != bn)
	u = aq
	goto p
q:
	if t != 0 {
		f = c
		j = h
		W = t
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[112]))))
	I = bp & 4
	if I != 0 {
		f = c
		j = h
		W = I
		goto d
	}
	v = base.B2i32(h != 14)
	w = I
	goto r
s:
	if v != 0 {
		A = c
		S = v
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ar = 0
	as = base.B2i32(J+1073741824 < ar)
	if as != ar {
		x = J
		K = as
		goto t
	}
	at = 1
	m.StepsLeft = b
	return J<<(uint(at)%32) | at
u:
	L = 0
	bs = m.G1
	if bs == 2 {
		goto L
	}
	l = x
	av = L
	aw = L
M:
	bA = m.G1
	if bA == 2 {
		goto N
	}
	ax = L
O:
	bH = m.G1
	if bH == 0 {
		goto P
	}
	y = av
	z = aw
Q:
	bJ = m.G1
	az = 0
	if base.B2i32(bJ == az)|base.B2i32(ax == az) != 0 {
		goto R
	}
	e = y
S:
	bM = m.G1
	if bM == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bX = m.G1
	if bX == 1 {
		ai = x
		aj = K
		ak = d
		al = w
		am = 0
		goto b
	}
	R = aD
	goto v
L:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	by = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+8))
	l = bx
	av = by
	aw = bz
	goto M
U:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = z
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	aD = 0
	goto f
N:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ax = bG
	goto O
P:
	ay = l >> 31
	bI = *(*int32)(unsafe.Add(a, _consts[26]))
	y = bI
	z = ay ^ l - ay
	goto Q
R:
	O = 1
	m.StepsLeft = b - 1
	bK = Fn3252(m, y, O, O)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == O {
		goto U
	}
	e = bK
	goto S
T:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P&16384 != 0 {
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = z
	aB = P
	aC = 1
W:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aC
	if l < 0 {
		goto X
	}
Y:
	aD = e
	goto f
V:
	aA = P&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	aB = aA
	aC = z
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = aB & -8193
	goto Y
w:
	m.StepsLeft = b
	return R
y:
	b0 = m.G1
	if b0 == 2 {
		goto Z
	}
	B = A
aa:
	b7 = m.G1
	if b7 == 2 {
		goto ab
	}
	T = 0
ac:
	ce = m.G1
	aE = 0
	if base.B2i32(ce == aE)|base.B2i32(T == aE) != 0 {
		goto ad
	}
	i = B
ae:
	ch = m.G1
	aG = 0
	if base.B2i32(ch == aG)&base.B2i32(aG <= i+1073741824) != 0 {
		goto af
	}
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(T == 1) != 0 {
		goto ag
	}
	aJ = i
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = 1
	cw = m.G1
	if cw == aN {
		ai = A
		aj = S
		ak = d
		al = w
		am = aN
		goto b
	}
	V = U
	goto z
Z:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	B = b6
	goto aa
g:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aL
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aM
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aK
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aM
	U = 0
	goto c
ab:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	T = cd
	goto ac
ad:
	aF = 0
	m.StepsLeft = b - 1
	cf = Fn7601(m, B, aF)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aK = B
		aL = aF
		goto g
	}
	i = cf
	goto ae
af:
	aH = 1
	U = i<<(uint(aH)%32) | aH
	goto c
ag:
	m.StepsLeft = b - 1
	cj = Fn3269(m, i)
	a = m.M
	b = m.StepsLeft
	aI = 1
	ck = m.G1
	if ck == aI {
		aK = i
		aL = aI
		goto g
	}
	aJ = cj
	goto ah
ai:
	U = aJ
	goto c
A:
	m.StepsLeft = b
	return V
B:
	cz = *(*int32)(unsafe.Add(a, _consts[65]))
	X = base.B2i32(u != cz)
	goto C
D:
	if X != 0 {
		G = f
		ah = j
		o = d
		goto e
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[112]))))
	if cB&8 != 0 {
		G = f
		ah = j
		o = d
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y&8192 != 0 {
		goto aj
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	C = cC
ak:
	aO = 0
	aP = base.B2i32(C+1073741824 < aO)
	if aP == aO {
		goto al
	}
	D = C
	Z = aP
	aa = Y
	goto E
aj:
	C = int32(uint32(Y)>>15) & 127
	goto ak
al:
	aQ = 1
	m.StepsLeft = b
	return C<<(uint(aQ)%32) | aQ
F:
	ab = 0
	cE = m.G1
	if cE == 2 {
		goto am
	}
	n = D
	aR = ab
	aS = ab
an:
	cM = m.G1
	if cM == 2 {
		goto ao
	}
	aT = ab
ap:
	cT = m.G1
	if cT == 0 {
		goto aq
	}
	E = aR
	F = aS
ar:
	cV = m.G1
	aV = 0
	if base.B2i32(cV == aV)|base.B2i32(aT == aV) != 0 {
		goto as
	}
	g = E
at:
	cY = m.G1
	if cY == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c9 = m.G1
	if c9 == 1 {
		ai = D
		aj = Z
		ak = aa
		al = X
		am = 2
		goto b
	}
	ag = aZ
	goto G
am:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	n = cJ
	aR = cK
	aS = cL
	goto an
av:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(af))) = n
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = F
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	aZ = 0
	goto h
ao:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aT = cS
	goto ap
aq:
	aU = n >> 31
	cU = *(*int32)(unsafe.Add(a, _consts[26]))
	E = cU
	F = aU ^ n - aU
	goto ar
as:
	ad = 1
	m.StepsLeft = b - 1
	cW = Fn3252(m, E, ad, ad)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == ad {
		goto av
	}
	g = cW
	goto at
au:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ae&16384 != 0 {
		goto aw
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = F
	aX = ae
	aY = 1
ax:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aY
	if n < 0 {
		goto ay
	}
az:
	aZ = g
	goto h
aw:
	aW = ae&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	aX = aW
	aY = F
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(g))) = aX & -8193
	goto az
H:
	m.StepsLeft = b
	return ag
I:
	dc = *(*int32)(unsafe.Add(a, _consts[79]))
	if u != dc {
		p = o
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[112]))))
	if dd&16 != 0 {
		p = o
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a0&32768 == 0 {
		goto aA
	}
	de = *(*int32)(unsafe.Add(a, uint32(G+28)))
	a1 = de
aB:
	a2 = 1
	a3 = a1<<(uint(a2)%32) | a2
	goto J
aA:
	a1 = int32(uint32(a0)>>16) & 15
	goto aB
K:
	m.StepsLeft = b
	return p
}
func Fn8663(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aU, aV, aW, aX, aY, k, aZ, a0, a1, a2, a3, c, e, aa, t int32
	var ab, a4, a5, a6, a7, a8, a9, ba, d, bb, bc, ac, l, n, bd, u int32
	var ad, o, f, be, ae, bf, af, ag, bg, bh, bi, bj, bk, ah, bl, bm int32
	var v, ai, bn, bo, bp, bq, br, bs, bt, L, bu, bv, p, bw, aj, bx int32
	var ak, by, bz, N, bA, O, bB, bC, al, bD, am, bE, an, ao, bF, bG int32
	var bH, bI, bJ, bK, ap, bL, bM, bN, aq, bO, g, bP, ar, bQ, bR, bS int32
	var bT, bU, bV, w, x, bW, y, bX, q, bY, bZ, b0, b1, b2, z, b3 int32
	var b4, b5, b6, A, as, at, au, b7, b8, b9, ca, cb, cc, cd, av, ce int32
	var cf, P, aw, ax, ay, az, aA, cg, B, ch, aB, C, aC, D, ci, aD int32
	var cj, aE, aF, aG, aH, aI, ck, Q, R, cl, aJ, cm, cn, co, cp, cq int32
	var cr, cs, ct, E, cu, cv, cw, cx, aK, cy, S, aL, cz, cA, F, T int32
	var aM, cB, U, aN, aO, cC, aP, cD, cE, V, aQ, W, X, Y, cF, G int32
	var cG, cH, Z, cI, aR, cJ, aS, aT, H, I, cK, cL, cM, J, K, cN int32
	var cO, cP, h, i, j, cQ, cR, cS, cT, cU, cV, r, cW, cX, cY int32
	s = 0
	aU = m.G1
	if aU == 2 {
		goto k
	}
	c = l0
	e = l1
	aa = s
	t = s
	ab = s
l:
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	d = s
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	l = aa
	n = ab
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	o = l
	f = t
r:
	be = m.G1
	if o != 0 {
		goto s
	}
	ae = 1
t:
	if ae == 0 {
		H = o
		I = f
		goto c
	}
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(d == af) != 0 {
		goto u
	}
	g = o
v:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
x:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	w = g
	x = f
B:
	bW = m.G1
	if bW == 0 {
		goto C
	}
	y = x
D:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	aK = y
G:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	aS = w
	aT = aK
I:
	H = aS
	I = aT
c:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	cM = m.G1
	if cM == 0 {
		goto d
	}
	J = H
	K = I
b:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
d:
	cP = m.G1
	if cP == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aZ
	e = a3
	aa = a0
	t = a1
	ab = a2
	goto l
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = j
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	m.StepsLeft = b
	return
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	d = ba
	goto n
o:
	bc = m.G0
	ac = bc - 16
	m.G0 = ac
	l = base.B2i32(c == 0)
	n = ac
	goto p
q:
	if l != 0 {
		J = l
		K = t
		goto b
	}
	if c&3 != 0 {
		J = l
		K = t
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = base.B2i32(u&31 != 3)
	if u&31 != 3 {
		J = u
		K = ad
		goto b
	}
	o = base.B2i32(u&8192 == 0)
	f = ad
	goto r
s:
	ae = be
	goto t
u:
	ag = 0
	bg = m.G1
	if bg == 2 {
		goto O
	}
	v = c
	ai = ag
P:
	bn = m.G1
	if bn == 2 {
		goto Q
	}
	L = ag
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	p = ai
T:
	bw = m.G1
	if p != 0 {
		goto U
	}
	aj = 1
V:
	if aj != 0 {
		goto W
	}
	O = p
X:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(L == 1) != 0 {
		goto Y
	}
	am = v
Z:
	bE = m.G1
	if bE == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bO = m.G1
	if bO == 1 {
		h = o
		i = f
		j = 0
		goto a
	}
	g = aq
	goto v
O:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	v = bl
	ai = bm
	goto P
f:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ao
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = v
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 8
	aq = 0
	goto e
Q:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	L = bt
	goto R
S:
	bv = *(*int32)(unsafe.Add(a, _consts[113]))
	p = bv
	goto T
U:
	aj = bw
	goto V
W:
	bx = m.G1
	ak = 0
	if base.B2i32(bx == ak)|base.B2i32(L == ak) != 0 {
		goto ab
	}
	N = p
ac:
	bA = m.G1
	if bA == 0 {
		goto ad
	}
ae:
	O = N
	goto X
ab:
	m.StepsLeft = b - 1
	by = Fn7939(m, 16912535, 17)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		an = p
		ao = 0
		goto f
	}
	N = by
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[113])) = N
	goto ae
Y:
	m.StepsLeft = b - 1
	bC = Fn8487(m, v, O)
	a = m.M
	b = m.StepsLeft
	al = 1
	bD = m.G1
	if bD == al {
		an = O
		ao = al
		goto f
	}
	am = bC
	goto Z
aa:
	aq = am
	goto e
w:
	m.StepsLeft = b - 1
	Fn8663(m, g, e)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bQ = m.G1
	if bQ == ar {
		h = g
		i = f
		j = ar
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn3399(m, g, 4713, e)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = g
		i = f
		j = 2
		goto a
	}
	goto z
A:
	bU = *(*int32)(unsafe.Add(a, _consts[67]))
	bV = *(*int32)(unsafe.Add(a, _consts[75]))
	w = bV
	x = bU
	goto B
C:
	if x != 0 {
		aK = x
		goto G
	}
	y = n + 12
	goto D
E:
	q = 0
	bY = m.G1
	if bY == 2 {
		goto af
	}
	A = y
	as = q
	at = q
	au = q
ag:
	b7 = m.G1
	if b7 == 2 {
		goto ah
	}
	av = q
ai:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
	aB = q
	C = as
	aC = at
	D = au
ak:
	ci = m.G1
	if ci == 0 {
		goto al
	}
	R = aC
am:
	cl = m.G1
	aJ = 0
	if base.B2i32(cl == aJ)|base.B2i32(av == aJ) != 0 {
		goto an
	}
g:
	cn = m.G1
	if cn == 0 {
		goto ao
	}
h:
	cx = m.G1
	if cx == 1 {
		h = w
		i = y
		j = 3
		goto a
	}
	goto F
af:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(z)))
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = b3
	as = b6
	at = b4
	au = b5
	goto ag
ap:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(E))) = A
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	goto h
ah:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	av = cd
	goto ai
aj:
	cf = m.G0
	P = cf - 16
	m.G0 = P
	aw = *(*int32)(unsafe.Add(a, _consts[75]))
	ax = *(*int32)(unsafe.Add(a, _consts[67]))
	if ax != 0 {
		B = ax
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if aA == az {
		B = az
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	B = cg
i:
	ch = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	aB = base.B2i32(B != ch)
	C = P
	aC = B
	D = aw
	goto ak
al:
	if aB == 0 {
		goto aq
	}
	aF = *(*int32)(unsafe.Add(a, _consts[67]))
	if aF != 0 {
		Q = aF
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aG
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if aI == aH {
		Q = aH
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	Q = ck
j:
	R = Q
	goto am
aq:
	aD = D + 48
	cj = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cj + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	goto g
an:
	m.StepsLeft = b - 1
	Fn9086(m, R, D, A)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto ap
	}
	goto g
ao:
	m.G0 = C + 16
	goto h
H:
	S = *(*int32)(unsafe.Add(a, uint32(w+716)))
	aL = S + 20
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	if cz&1 == 0 {
		goto ar
	}
	F = aL
as:
	T = F + 4
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if aM != 0 {
		goto at
	}
	X = F
	Y = S
au:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	cF = *(*int32)(unsafe.Add(a, _consts[67]))
	if cF != 0 {
		H = X
		I = Y
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[75]))
	cG = *(*int32)(unsafe.Add(a, uint32(G+184)))
	cH = *(*int32)(unsafe.Add(a, uint32(G+44)))
	if cG == cH {
	}
	Z = G + 48
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	aR = cI - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR
	*(*int32)(unsafe.Add(a, uint32(n+12))) = aR
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cJ == 0 {
		goto av
	}
aw:
	aS = X
	aT = Y
	goto I
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(aL)))
	F = cA
	goto as
at:
	cB = *(*int32)(unsafe.Add(a, uint32(F)))
	U = cB
	aN = 0
	aO = aM
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	aP = cC + 4
	cD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cD != 10 {
		goto ay
	}
	V = aO
az:
	aQ = U + 4
	W = aN + 1
	if uint32(W) < uint32(V) {
		U = aQ
		aN = W
		aO = V
		goto ax
	}
	X = aQ
	Y = W
	goto au
ay:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 10
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	V = cE
	goto az
av:
	*(*int32)(unsafe.Add(a, uint32(G+44))) = 0
	goto aw
J:
	m.StepsLeft = b - 1
	Fn3399(m, c, 4714, e)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		h = H
		i = I
		j = 4
		goto a
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn8666(m, c, e)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		h = J
		i = K
		j = 5
		goto a
	}
	goto d
M:
	m.G0 = n + 16
	goto N
}
func Fn9020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, h, U, b, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, aR, aS, aT, aU, aV, aW, aX int32
	var z, aY, aZ, i, a0, a1, A, B, V, W, X, a2, Y, Z, a3, j int32
	var C, a4, aa, ab, a5, a6, g, D, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, bn, bo, ac, bp, ad, bq, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, br, bs int32
	var bt, bu, bv, bw, d, bx, by, bz int32
	e = 0
	av = m.G1
	if av == 2 {
		goto c
	}
	h = l0
	U = l1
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
	x = e
	y = e
d:
	aR = m.G1
	if aR == 2 {
		goto e
	}
	z = e
f:
	aY = m.G1
	if aY == 0 {
		goto g
	}
	i = U
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	j = h
	C = i
j:
	a4 = m.G1
	aa = 0
	if base.B2i32(a4 == aa)|base.B2i32(z == aa) != 0 {
		goto k
	}
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	g = j
	D = C
a:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	E = D
	F = b
	G = l
	H = n
	I = o
	J = p
	K = q
	L = r
	N = s
	O = t
	P = u
	Q = v
	R = w
	S = x
	T = y
o:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(z == 1) != 0 {
		goto p
	}
	ad = g
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 68
	az = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h = aA
	U = aB
	b = aC
	k = aD
	l = aQ
	n = aE
	o = aF
	p = aG
	q = aH
	r = aI
	s = aJ
	t = aK
	u = aL
	v = aM
	w = aN
	x = aO
	y = aP
	goto d
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = au
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ah
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 68
	m.StepsLeft = f
	return 0
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	z = aX
	goto f
g:
	aZ = *(*int32)(unsafe.Add(a, _consts[67]))
	i = aZ
	goto h
i:
	if i != 0 {
		g = h
		D = i
		goto a
	}
	a1 = m.G0
	A = 16
	B = a1 - A
	m.G0 = B
	V = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(V+28)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	a2 = *(*int32)(unsafe.Add(a, uint32(W+A)))
	Y = *(*int32)(unsafe.Add(a, uint32(a2+32)))
	m.G0 = B + A
	Z = base.B2i32(Y == X)
	if Y == X {
		g = h
		D = Z
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[114]))
	j = a3
	C = Z
	goto j
k:
	ab = 0
	m.StepsLeft = f - 1
	Fn3993(m, j, 16820765, ab)
	a = m.M
	f = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		ae = j
		af = C
		ag = b
		ah = l
		ai = n
		aj = o
		ak = p
		al = q
		am = r
		an = s
		ao = t
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = ab
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bd = *(*int32)(unsafe.Add(a, uint32(b+20)))
	be = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bf = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bh = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bi = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bj = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bk = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+52)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+56)))
	E = a8
	F = bm
	G = bl
	H = a9
	I = ba
	J = bb
	K = bc
	L = bd
	N = be
	O = bf
	P = bg
	Q = bh
	R = bi
	S = bj
	T = bk
	goto o
p:
	m.StepsLeft = f - 1
	bo = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, E, H, I, J, K, L, N, O, P, Q, R, S, T, G, F)
	a = m.M
	f = m.StepsLeft
	ac = 1
	bp = m.G1
	if bp == ac {
		ae = g
		af = E
		ag = F
		ah = G
		ai = H
		aj = I
		ak = J
		al = K
		am = L
		an = N
		ao = O
		ap = P
		aq = Q
		ar = R
		as = S
		at = T
		au = ac
		goto b
	}
	ad = bo
	goto q
r:
	m.StepsLeft = f
	return ad
}
func Fn9102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a7, a8, a9, ba, bb, c, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, H, T, g, au, av, aw, ax, ay, az, aA, aB, bn, bo, bp int32
	var bq, br, bs, bt, I, bu, U, bv, aC, aD, V, W, d, aE, aF, X int32
	var h, i, j, bw, aG, l, J, bx, Y, aH, by, Z, aa, bz, aI, n int32
	var o, bA, bB, K, bC, aJ, L, bD, bE, bF, bG, bH, ab, bI, bJ, bK int32
	var x, aK, aL, bL, bM, bN, bO, bP, bQ, bR, ac, bS, bT, bU, N, ad int32
	var bV, O, bW, bX, bY, p, q, y, aM, bZ, b0, b1, aN, z, aO, b2 int32
	var P, b3, aP, b4, b5, ae, b6, aQ, af, b7, b8, aR, b9, aS, A, ca int32
	var cb, aT, ag, cc, cd, aU, Q, ce, aV, aW, aX, cf, cg, ch, ci, cj int32
	var ck, ah, cl, cm, cn, aY, co, B, cp, aZ, cq, a0, a1, ai, a2, cr int32
	var cs, R, k, ct, a3, cu, cv, cw, cx, cy, C, D, E, F, G, cz int32
	var a4, cA, cB, a5, aj, ak, al, am, cC, cD, S, cE, cF, r, s, t int32
	var u, v, w, cG, a6, an, ao, ap, aq, ar, as, at, cH, cI, cJ, cK int32
	var cL, cM, e, cN, cO, cP int32
	f = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	H = l0
	T = l1
	g = l2
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
i:
	bn = m.G1
	if bn == 2 {
		goto j
	}
	I = f
k:
	bu = m.G1
	if bu == 0 {
		goto l
	}
	aC = T
	aD = av
	V = ax
	W = ay
m:
	d = aC
	aE = au
	aF = aD
	X = aw
	h = az
	i = aA
	j = aB
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto o
	}
	l = aE
	J = aF
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	n = J
	o = X
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	K = l
t:
	bC = m.G1
	aJ = 0
	if base.B2i32(bC == aJ)|base.B2i32(I == aJ) != 0 {
		goto u
	}
	B = K
v:
	cp = m.G1
	if cp == 0 {
		goto w
	}
	a0 = B
	a1 = n
x:
	ai = a0
	a2 = a1
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	R = ai
	k = a2
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	C = R
	D = o
	E = h
	F = i
	G = j
C:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(I == 1) != 0 {
		goto D
	}
E:
	cB = m.G1
	if cB == 0 {
		r = C
		s = k
		t = D
		u = E
		v = F
		w = G
		goto a
	}
	a5 = C
	aj = D
	ak = E
	al = F
	am = G
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	S = a5
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(I == 2) != 0 {
		goto I
	}
J:
	r = S
	s = k
	t = aj
	u = ak
	v = al
	w = am
a:
	cG = m.G1
	if cG == 0 {
		goto K
	}
b:
	m.StepsLeft = b
	return
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 44
	bb = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = bc
	T = bm
	g = bd
	au = be
	av = bf
	aw = bg
	ax = bi
	ay = bh
	az = bj
	aA = bk
	aB = bl
	goto i
c:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = at
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = as
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 44
	m.StepsLeft = b
	return
j:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	I = bt
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	bv = base.B2i32(U == 0)
	if U == 0 {
		goto b
	}
	aC = U
	aD = bv
	V = H + 28
	W = g + 16
	goto m
o:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	l = aG
	J = aG & 2
	goto p
q:
	if J != 0 {
		r = l
		s = J
		t = X
		u = h
		v = i
		w = j
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	by = base.B2i32(Y&aH == 0)
	if Y&aH == 0 {
		r = l
		s = by
		t = Y
		u = h
		v = i
		w = j
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if Z != 0 {
		goto L
	}
M:
	aI = *(*int32)(unsafe.Add(a, uint32(d+24)))
	n = aI
	o = base.B2i32(aI == 0)
	goto r
L:
	aa = *(*int32)(unsafe.Add(a, uint32(V)))
	bz = base.B2i32(aa != Z)
	if aa != Z {
		r = l
		s = bz
		t = aa
		u = h
		v = i
		w = j
		goto a
	}
	goto M
s:
	if o != 0 {
		ai = l
		a2 = n
		goto y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H+8)))
	K = bB
	goto t
u:
	L = 0
	bD = m.G1
	if bD == 2 {
		goto N
	}
	x = K
	aK = L
	aL = L
O:
	bL = m.G1
	if bL == 2 {
		goto P
	}
	ac = L
Q:
	bS = m.G1
	if bS == 0 {
		goto R
	}
	N = aK
	ad = aL
S:
	bV = m.G1
	if bV == 0 {
		goto T
	}
	p = x
	q = N
	y = ad
	aM = L
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	z = q
	aO = aM
W:
	b2 = m.G1
	if b2 == 0 {
		goto X
	}
	P = p
Y:
	b3 = m.G1
	aP = 0
	if base.B2i32(b3 == aP)|base.B2i32(ac == aP) != 0 {
		goto Z
	}
	ae = z
aa:
	b6 = m.G1
	if b6 == 0 {
		A = ae
		goto e
	}
	aQ = P
	af = ae
ab:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(ac == 1) != 0 {
		goto ac
	}
	aS = af
ad:
	A = aS
e:
	ca = m.G1
	if ca == 0 {
		goto ae
	}
	aT = A
af:
	ag = aT
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
	aU = ag
ai:
	Q = aU
d:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	co = m.G1
	if co == 1 {
		an = K
		ao = n
		ap = o
		aq = h
		ar = i
		as = j
		at = 0
		goto c
	}
	B = aY
	goto v
N:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	x = bI
	aK = bJ
	aL = bK
	goto O
g:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aX
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aV
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = y
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	aY = 0
	goto f
P:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ac = bR
	goto Q
R:
	bT = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	N = 0
	ad = bU & 128
	goto S
T:
	if ad != 0 {
		Q = N
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(x+8)))
	bW = base.B2i32(O == 0)
	if O == 0 {
		Q = N
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(O+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	p = bY
	q = bX
	y = O
	aM = bW
	goto U
V:
	if p != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(q)))
		z = aN
		aO = base.B2i32(aN == p)
		goto W
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+84))))
	if b0&31 == 0 {
		ag = q
		goto ag
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q+36)))
	A = b1
	goto e
X:
	if aO != 0 {
		aQ = p
		af = z
		goto ab
	}
	P = (p - z) >> 2
	goto Y
Z:
	m.StepsLeft = b - 1
	b4 = Fn5675(m, y, P)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aV = P
		aW = z
		aX = 0
		goto g
	}
	ae = b4
	goto aa
ac:
	m.StepsLeft = b - 1
	b8 = Fn5674(m, y, 0)
	a = m.M
	b = m.StepsLeft
	aR = 1
	b9 = m.G1
	if b9 == aR {
		aV = aQ
		aW = af
		aX = aR
		goto g
	}
	aS = b8
	goto ad
ae:
	if A != 0 {
		Q = A
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aT = cb
	goto af
ah:
	cd = *(*int32)(unsafe.Add(a, uint32(ag+36)))
	aU = cd
	goto ai
aj:
	aY = Q
	goto f
w:
	aZ = base.B2i32(B != n)
	if B != n {
		r = B
		s = aZ
		t = o
		u = h
		v = i
		w = j
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = cq
	a1 = aZ
	goto x
z:
	cs = *(*int32)(unsafe.Add(a, uint32(d+8)))
	R = ai & 4
	k = cs
	goto A
B:
	if R != 0 {
		a5 = R
		aj = o
		ak = h
		al = i
		am = j
		goto F
	}
	a3 = 12
	cu = *(*int32)(unsafe.Add(a, uint32(d+a3)))
	cv = *(*int32)(unsafe.Add(a, uint32(g+a3)))
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	cx = *(*int32)(unsafe.Add(a, uint32(g+24)))
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	C = cy
	D = cu
	E = cv
	F = cw
	G = cx
	goto C
D:
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32))(m, C, D, E, F, G)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cA = m.G1
	if cA == a4 {
		an = C
		ao = k
		ap = D
		aq = E
		ar = F
		as = G
		at = a4
		goto c
	}
	goto E
G:
	cD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	S = cD
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, S, g)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		an = S
		ao = k
		ap = aj
		aq = ak
		ar = al
		as = am
		at = 2
		goto c
	}
	goto J
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a6 != 0 {
		d = a6
		aE = r
		aF = s
		X = t
		h = u
		i = v
		j = w
		goto n
	}
	goto b
	goto b
}
func Fn9410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad, ae, af, e int32
	var i, o, j, x, y, z, A, ag, ah, ai, aj, ak, al, am, p, an int32
	var ao, q, ap, B, aq, ar, h, r, f, k, s, as, C, D, at, au int32
	var av, aw, ax, E, ay, az, l, n, aA, aB, aC, aD, aE, aF, aG, F int32
	var aH, aI, G, H, aJ, I, aK, aL, aM, J, aN, K, aO, aP, aQ, aR int32
	var aS, aT, L, aU, aV, aW, aX, aY, t, u, v, w, aZ, N, a0, a1 int32
	var O, P, Q, R, S, a2, a3, a4, a5, a6, a7, d, a8, a9, ba int32
	var bb int64
	g = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	e = l0
	i = l1
	o = l2
	j = l3
	x = g
	y = g
	z = g
	A = g
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	p = g
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	h = i
	r = x
	f = y
	k = z
	s = A
h:
	as = m.G1
	C = 0
	if base.B2i32(as == C)|base.B2i32(p == C) != 0 {
		goto i
	}
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	t = e
	u = h
	v = j
	w = k
l:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(p == 1) != 0 {
		goto m
	}
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 32
	X = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = Y
	i = Z
	o = aa
	j = ab
	x = af
	y = ac
	z = ad
	A = ae
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = S
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 32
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
	p = am
	goto f
g:
	ao = m.G0
	q = ao - 16
	m.G0 = q
	ap = *(*int32)(unsafe.Add(a, uint32(e+172)))
	B = 8
	aq = *(*int32)(unsafe.Add(a, uint32(i+B)))
	ar = *(*int32)(unsafe.Add(a, uint32(i+4)))
	h = ar
	r = q + B
	f = q
	k = ap
	s = aq
	goto h
i:
	D = 0
	at = m.G1
	if at == 2 {
		goto q
	}
	l = r
	n = j
r:
	aA = m.G1
	if aA == 2 {
		goto s
	}
	F = D
t:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto u
	}
	G = base.B2i32(4294967125 < uint32(n-171))
v:
	if G != 0 {
		goto w
	}
	H = 1
x:
	if H != 0 {
		goto y
	}
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
b:
	aX = m.G1
	if aX == 1 {
		O = e
		P = h
		Q = j
		R = k
		S = 0
		goto a
	}
	goto j
q:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	az = *(*int32)(unsafe.Add(a, uint32(E)+4))
	l = ay
	n = az
	goto r
B:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	goto b
s:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = aG
	goto t
u:
	G = D
	goto v
w:
	H = aH
	goto x
y:
	aJ = m.G1
	I = 0
	if base.B2i32(aJ == I)|base.B2i32(F == I) != 0 {
		goto C
	}
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	goto z
C:
	m.StepsLeft = b - 1
	Fn9753(m, 16983047, 16908607, 723, 16859501)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto B
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	J = n << 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(J)+uint32(_consts[115]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J)+uint32(_consts[116]))))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aN - K
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 18107472
	goto b
k:
	bb = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = bb
	t = e + 276
	u = s - h
	v = e + 4
	w = h - k
	goto l
m:
	m.StepsLeft = b - 1
	Fn9231(m, v, t, w, u, o, f)
	a = m.M
	b = m.StepsLeft
	N = 1
	a0 = m.G1
	if a0 == N {
		O = t
		P = u
		Q = v
		R = w
		S = N
		goto a
	}
	goto n
o:
	m.G0 = f + 16
	goto p
}
func Fn9542(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aM, aN, aO, aP, aQ, j, aR, aS, aT, aU, aV, aW, i, L, N int32
	var O, P, Q, aX, aY, aZ, a0, a1, a2, a3, z, a4, a5, R, a6, A int32
	var k, a7, S, a8, B, C, T, U, V, W, X, Y, Z, aa, a9, D int32
	var l, t, ab, g, d, ba, bb, ac, ad, e, f, bc, bd, p, be, ae int32
	var bf, af, bg, bh, bi, bj, bk, bl, bm, ag, bn, ah, ai, bo, bp, aj int32
	var bq, br, ak, bs, bt, al, am, bu, bv, bw, E, bx, an, by, bz, bA int32
	var bB, bC, bD, bE, q, bF, u, bG, bH, v, bI, ao, ap, F, aq, ar int32
	var bJ, G, w, as, bK, bL, at, n, r, au, bM, bN, s, bO, av, bP int32
	var bQ, aw, bR, x, bS, bT, y, bU, ax, ay, H, az, aA, bV, I, aB int32
	var aC, bW, J, K, aD, aE, aF, aG, c, bX, aH, aI, aJ, aK, aL, bY int32
	var bZ, b0, b1, b2, b3, o, b4, b5, b6 int32
	var b7 int64
	h = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	i = l0
	L = h
	N = h
	O = h
	P = h
	Q = h
i:
	aX = m.G1
	if aX == 2 {
		goto j
	}
	z = h
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	A = N
	k = O
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	D = i
	l = L
	t = A
	ab = h
	g = P
	d = Q
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	ac = D
q:
	ad = ac
	e = l
	f = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto s
	}
	p = ad
t:
	be = m.G1
	if p != 0 {
		goto u
	}
	ae = 1
v:
	if ae == 0 {
		v = p
		goto d
	}
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(z == af) != 0 {
		goto w
	}
	u = p
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	v = u
d:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	aq = e
	ar = f
A:
	bJ = m.G1
	if bJ == 0 {
		c = d
		goto a
	}
	G = v
	w = aq
	as = ar
B:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	at = g
D:
	n = w
	r = as
	au = at
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = m.G1
	if bM == 0 {
		goto F
	}
	s = au
G:
	bO = m.G1
	if s != 0 {
		goto H
	}
	av = 1
I:
	if av == 0 {
		y = s
		goto e
	}
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(z == 1) != 0 {
		goto J
	}
	x = s
K:
	bS = m.G1
	if bS == 0 {
		goto L
	}
	y = x
e:
	bU = m.G1
	if bU == 0 {
		goto M
	}
	az = n
	aA = r
N:
	bV = m.G1
	if bV == 0 {
		c = d
		goto a
	}
	I = az
	aB = aA
	aC = y
O:
	bW = m.G1
	if bW == 0 {
		goto P
	}
	aG = d
Q:
	c = aG
a:
	bX = m.G1
	if bX == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	i = aR
	L = aS
	N = aT
	O = aW
	P = aU
	Q = aV
	goto i
f:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aL
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = k
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	m.StepsLeft = b
	return 0
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	z = a3
	goto k
l:
	a5 = m.G0
	R = a5 - 16
	m.G0 = R
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+28))))
	A = base.B2i32(a6 != 1)
	k = R
	goto m
n:
	if A != 0 {
		X = 8
		Y = *(*int32)(unsafe.Add(a, uint32(i+X)))
		Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
		aa = *(*int32)(unsafe.Add(a, uint32(i+12)))
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+X))))
		D = aa
		l = Z
		t = Y
		ab = a9
		g = Y + Z
		d = 0
		goto o
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = b7
	S = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if S == 0 {
		goto S
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	B = a8
	C = S - 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	U = 0
	if T < U {
		goto U
	}
	V = 1
	if C != 0 {
		B = B + V
		C = C - V
		goto T
	}
U:
	W = base.B2i32(U <= T)
V:
	c = W ^ 1
	goto a
S:
	W = 1
	goto V
p:
	switch ab {
	case 0:
		I = l
		aB = t
		aC = g
		goto O
	case 1:
		c = d
		goto a
	case 2:
	default:
		G = D
		w = l
		as = t
		goto B
	}
	bb = base.B2i32(uint32(g) <= uint32(l))
	if uint32(g) <= uint32(l) {
		c = d
		goto a
	}
	ac = bb
	goto q
s:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	p = base.B2i32(0 <= bd)
	goto t
u:
	ae = be
	goto v
w:
	bg = m.G1
	if bg == 2 {
		goto W
	}
	ag = 0
X:
	bn = m.G1
	ah = 0
	if base.B2i32(bn == ah)&base.B2i32(ah <= f) != 0 {
		goto Y
	}
	bx = m.G1
	an = 0
	if base.B2i32(bx == an)|base.B2i32(ag == an) != 0 {
		goto Z
	}
aa:
	bz = m.G1
	if bz == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bF = m.G1
	if bF == 1 {
		aH = p
		aI = e
		aJ = f
		aK = g
		aL = 0
		goto f
	}
	u = q
	goto x
ac:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	q = 0
	goto b
W:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ag = bm
	goto X
Y:
	ai = 0
	if f == ai {
		E = ai
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[117]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[118]))))
	if aj == 0 {
		goto ad
	}
	if f == 1 {
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[117]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(br+aj<<4)+uint32(_consts[118]))))
	if ak == 0 {
		goto ae
	}
	if f == 2 {
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[117]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bt+ak<<4)+uint32(_consts[118]))))
	if al == 0 {
		goto af
	}
	if f == 3 {
		goto c
	}
	am = 4
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[117]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+al<<(uint(am)%32))+uint32(_consts[118]))))
	if bw == 0 {
		E = am
		goto g
	}
c:
	E = 0
g:
	q = E
	goto b
ad:
	q = 1
	goto b
ae:
	q = 2
	goto b
af:
	q = 3
	goto b
Z:
	m.StepsLeft = b - 1
	Fn9753(m, 16951989, 16908904, 365, 16856397)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ac
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bH = base.B2i32(u == 0)
	if u == 0 {
		v = bH
		goto d
	}
	c = 1
	goto a
z:
	ao = 1
	ap = e + ao
	F = f - ao
	if F != 0 {
		ad = v
		e = ap
		f = F
		goto r
	}
	aq = ap
	ar = F
	goto A
C:
	bL = base.B2i32(uint32(g) <= uint32(w))
	if uint32(g) <= uint32(w) {
		c = d
		goto a
	}
	at = bL
	goto D
F:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	s = base.B2i32(0 <= bN)
	goto G
H:
	av = bO
	goto I
J:
	m.StepsLeft = b - 1
	bQ = Fn9237(m, G, n, r)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bR = m.G1
	if bR == aw {
		aH = G
		aI = n
		aJ = r
		aK = s
		aL = aw
		goto f
	}
	x = bQ
	goto K
L:
	bT = base.B2i32(x == 0)
	if x == 0 {
		y = bT
		goto e
	}
	c = 1
	goto a
M:
	ax = 1
	ay = n + ax
	H = r - ax
	if H != 0 {
		n = ay
		r = H
		au = y
		goto E
	}
	az = ay
	aA = H
	goto N
P:
	if uint32(aC) <= uint32(I) {
		c = d
		goto a
	}
	J = I
	K = aB - 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	aE = base.B2i32(aD < 0)
	if aD < 0 {
		c = aE
		goto a
	}
	aF = 1
	if K != 0 {
		J = J + aF
		K = K - aF
		goto ag
	}
	aG = aE
	goto Q
R:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn9558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, al, am, an, ao, ap, d, aq, ar, as, at, au, av, aw, ax, b int32
	var u, v, w, G, H, o, j, ay, az, aA, aB, aC, aD, aE, x, aF int32
	var I, aG, f, k, aH, aI, l, aJ, J, K, g, i, L, p, q, aK int32
	var aL, y, N, O, r, P, aM, Q, aN, aO, R, S, s, aP, T, U int32
	var aQ, aR, V, W, t, z, X, Y, aS, n, A, B, C, D, aT, Z int32
	var aU, aV, aW, aX, aY, aZ, a0, aa, a1, a2, a3, a4, a5, a6, a7, ab int32
	var a8, a9, E, ba, ac, ad, bb, bc, bd, be, bf, bg, bh, bi, ae, bj int32
	var bk, bl, bm, bn, af, bo, bp, ag, ah, ai, aj, ak, bq, br, bs, bt int32
	var bu, bv, e, bw, bx, by int32
	var bz, F int64
	_ = bb
	h = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	b = l0
	u = l1
	v = l2
	w = l3
	F = l4
	G = h
	H = h
	o = h
	j = h
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	x = h
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
	f = G
	k = H
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	g = f
	i = k
	L = h
	p = o
	q = j
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
m:
	aM = m.G1
	Q = 0
	if base.B2i32(aM == Q)|base.B2i32(x == Q) != 0 {
		goto n
	}
	R = i
o:
	S = g
	s = R
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	W = S
r:
	t = W
	z = s
	X = p
	Y = q
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	A = t
	B = z
	C = X
	D = Y
a:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(x == 1) != 0 {
		goto u
	}
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	m.StepsLeft = c
	return
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 40
	ap = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	au = *(*int32)(unsafe.Add(a, uint32(d)+28))
	av = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aq
	u = ax
	v = ar
	w = as
	F = bz
	G = at
	H = au
	o = av
	j = aw
	goto e
b:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aj
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 40
	m.StepsLeft = c
	return
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = aE
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(b+96)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+100)))
	f = I
	k = base.B2i32(I == aG)
	goto i
j:
	if k == 0 {
		goto x
	}
	if f < 0 {
		A = f
		B = k
		C = o
		D = j
		goto a
	}
	if f != 0 {
		goto y
	}
	l = 4
z:
	if 178956971 <= uint32(l) {
		A = f
		B = k
		C = l
		D = j
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	J = aJ + 16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	g = K
	i = l * 24
	L = base.B2i32(K == 0)
	p = l
	q = J
	goto k
x:
	aI = *(*int32)(unsafe.Add(a, uint32(b+92)))
	t = f
	z = aI
	X = o
	Y = j
	goto s
y:
	l = f << 1
	goto z
l:
	if L != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	y = *(*int32)(unsafe.Add(a, uint32(g+8)))
	N = aL - y
	O = y + g
	r = (-12 - O) & 7
	if uint32(N) < uint32(r) {
		goto c
	}
	if !(uint32(N-r) < uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(g+8))) = r + (y + i)
		P = O + 12
		S = P
		s = r + P
		goto p
	}
c:
	goto m
n:
	m.StepsLeft = c - 1
	aN = Fn9182(m, q, i, 8)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		ag = g
		ah = i
		ai = p
		aj = q
		ak = 0
		goto b
	}
	R = aN
	goto o
q:
	T = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if T != 0 {
		goto A
	}
	V = 0
B:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = p
	*(*int32)(unsafe.Add(a, uint32(b+92))) = s
	W = V
	goto r
A:
	U = T * 24
	if U != 0 {
		goto C
	}
D:
	aR = *(*int32)(unsafe.Add(a, uint32(b+96)))
	V = aR
	goto B
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(b+92)))
	base.MemoryCopy(m, s, aQ, U)
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = t + 1
	n = z + t*24
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	m.StepsLeft = c
	return
u:
	Z = 0
	aU = m.G1
	if aU == 2 {
		goto E
	}
	aa = Z
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	ab = Z
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	E = aa
J:
	ba = m.G1
	ac = 0
	if base.B2i32(ba == ac)|base.B2i32(ab == ac) != 0 {
		goto K
	}
L:
	bd = m.G1
	if bd == 0 {
		goto M
	}
N:
	af = 1
	bo = m.G1
	if bo == af {
		ag = A
		ah = B
		ai = C
		aj = D
		ak = af
		goto b
	}
	goto v
E:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	aa = a0
	goto F
O:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + ae
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = E
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ae
	goto N
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ab = a7
	goto H
I:
	a9 = *(*int32)(unsafe.Add(a, _consts[77]))
	E = a9
	goto J
K:
	ad = 1
	m.StepsLeft = c - 1
	bb = Fn9814(m, 17003065, 33, ad, E)
	a = m.M
	c = m.StepsLeft
	bc = m.G1
	if bc == ad {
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
