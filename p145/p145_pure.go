package p145

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p135"
	"math"
	"unsafe"
)

func Fn361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, at, au, av, aw, ax, n, ay, az, aA, aB, V, c, f, W, aC int32
	var aD, aE, aF, aG, aH, aI, o, aJ, aK, X, e, aL, j, y, Y, Z int32
	var aa, ab, ac, z, aM, ad, aN, aO, aP, aQ, p, A, B, aR, ae, aS int32
	var aT, k, aU, g, aV, aW, aX, aY, aZ, h, a0, a1, a2, a3, a4, a5 int32
	var d, af, ag, q, C, r, a6, a7, a8, a9, ba, bb, bc, D, bd, E int32
	var be, ah, ai, s, F, bf, G, H, I, aj, bg, l, t, u, v, w int32
	var bh, ak, bi, bj, J, bk, K, L, N, O, P, bl, bm, al, bn, bo int32
	var am, an, ao, ap, aq, ar, bp, bq, br, bs, bt, bu, i, bv, bw, bx int32
	var as, by, bz, bA, Q, bB, bC, bD, bE, R, S, T, bF, bG, bH, bI int32
	var bJ, bK, x, bL, bM, bN int32
	_, _ = bm, bC
	U = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	V = l0
	c = l1
	f = l2
	W = U
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	o = U
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	p = V
	A = c
	B = W
k:
	aR = m.G1
	ae = 0
	if base.B2i32(aR == ae)|base.B2i32(o == ae) != 0 {
		goto l
	}
	k = A
m:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(o == 1) != 0 {
		goto n
	}
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	Q = f
q:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(o == 2) != 0 {
		goto r
	}
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = ay
	c = aB
	f = az
	W = aA
	goto g
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = T
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = B
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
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
	o = aI
	goto i
j:
	aK = m.G0
	X = 32
	e = aK - X
	m.G0 = e
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aL&X != 0 {
		goto u
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = j
	Y = j + 12
	Z = j + 8
	aa = j + 4
	ab = j + 16
v:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + z
	aM = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = aQ
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac<<(uint(z)%32) | z
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	p = e
	A = ad
	B = aM
	goto k
u:
	y = c + 12
	Y = c + 24
	Z = c + 20
	aa = c + 16
	ab = c + 28
	goto v
l:
	m.StepsLeft = b - 1
	aS = Fn4028(m, 6, p)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		R = A
		S = f
		T = 0
		goto b
	}
	k = aS
	goto m
n:
	g = 0
	aV = m.G1
	if aV == 2 {
		goto w
	}
	d = k
	af = g
	ag = g
	q = g
	C = g
	r = g
x:
	a6 = m.G1
	if a6 == 2 {
		goto y
	}
	D = g
z:
	bd = m.G1
	if bd != 0 {
		goto A
	}
	E = base.B2i32(d == 0)
B:
	be = m.G1
	if be == 0 {
		goto C
	}
	s = E
	F = ag
D:
	bf = m.G1
	if bf == 0 {
		goto E
	}
	l = s
	t = F
	u = q
	v = C
	w = r
F:
	bh = m.G1
	ak = 0
	if base.B2i32(bh == ak)|base.B2i32(D == ak) != 0 {
		goto G
	}
	J = t
H:
	bk = m.G1
	if bk == 0 {
		goto I
	}
J:
	K = l
	L = J
	N = u
	O = v
	P = w
c:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(D == 1) != 0 {
		goto K
	}
a:
	bo = m.G1
	if bo == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = 1
	by = m.G1
	if by == as {
		R = k
		S = f
		T = as
		goto b
	}
	goto o
w:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = a0
	af = a5
	ag = a4
	q = a1
	C = a2
	r = a3
	goto x
e:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ar
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aq
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
	goto d
y:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	D = bc
	goto z
A:
	E = af
	goto B
C:
	if E != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = ah & 2048
	if ai != 0 {
		goto a
	}
	s = ah & 16789504
	F = ai
	goto D
E:
	if s != 0 {
		K = s
		L = F
		N = q
		O = C
		P = r
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+12)))
	H = d + 16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I <= G {
		K = G
		L = I
		N = q
		O = H
		P = r
		goto c
	}
	aj = d + 20
	bg = *(*int32)(unsafe.Add(a, uint32(aj)))
	l = G
	t = I
	u = bg
	v = H
	w = aj
	goto F
G:
	m.StepsLeft = b - 1
	bi = Fn5861(m, u, l, 4, t)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		am = l
		an = t
		ao = u
		ap = v
		aq = w
		ar = 0
		goto e
	}
	J = bi
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	goto J
K:
	m.StepsLeft = b - 1
	bm = Fn7679(m, d)
	a = m.M
	b = m.StepsLeft
	al = 1
	bn = m.G1
	if bn == al {
		am = K
		an = L
		ao = N
		ap = O
		aq = P
		ar = al
		goto e
	}
	goto a
p:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = bA
	goto q
r:
	m.StepsLeft = b - 1
	bC = Fn6067(m, Q, k, B)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		R = k
		S = Q
		T = 2
		goto b
	}
	goto s
t:
	m.G0 = p + 32
	m.StepsLeft = b
	return 0
}
func Fn604(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aV, aW, aX, aY, aZ, l, a0, a1, a2, a3, a4, e, W, am, X int32
	var Y, a5, a6, a7, a8, a9, ba, bb, f, bc, bd, an, n, be, ao, o int32
	var bf, bg, bh, bi, bj, g, bk, bl, bm, bn, bo, bp, Z, h, A, ap int32
	var B, C, bq, br, bs, bt, bu, bv, bw, p, bx, by, D, E, c, bz int32
	var aq, bA, bB, ar, bC, bD, F, bE, as, bF, bG, aa, at, bH, bI, au int32
	var av, bJ, G, H, I, bK, bL, bM, q, bN, ab, bO, bP, J, bQ, bR int32
	var bS, K, bT, aw, L, N, O, P, Q, bU, bV, bW, bX, bY, bZ, i int32
	var b0, b1, b2, ax, b3, j, b4, b5, r, b6, ay, b7, b8, az, b9, ac int32
	var ca, s, cb, aA, t, aB, cc, aC, cd, ad, ce, cf, cg, ch, ci, ae int32
	var cj, ck, cl, u, aD, aE, cm, cn, co, cp, cq, cr, cs, aF, ct, aG int32
	var cu, R, S, cv, aH, af, cw, cx, d, cy, ag, aI, cz, aJ, aK, cA int32
	var cB, cC, cD, cE, cF, ah, cG, cH, cI, aL, cJ, aM, T, cK, cL, aN int32
	var cM, cN, U, cO, aO, cP, cQ, cR, cS, cT, ai, cU, cV, cW, V, aj int32
	var aP, cX, cY, cZ, c0, c1, c2, c3, aQ, c4, c5, ak, c6, aR, c7, c8 int32
	var aS, c9, da, db, dc, dd, de, df, al, dg, dh, di, aT, dj, aU, dk int32
	var v, w, x, y, dl, dm, dn, do, dp, dq, z, dr, ds, dt int32
	k = 0
	aV = m.G1
	if aV == 2 {
		goto g
	}
	e = l0
	W = k
	am = k
	X = k
	Y = k
h:
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	f = k
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	n = am
l:
	be = m.G1
	ao = 0
	if base.B2i32(be == ao)|base.B2i32(f == ao) != 0 {
		goto m
	}
	j = X
n:
	b4 = m.G1
	if b4 == 0 {
		goto o
	}
	r = W
p:
	b6 = m.G1
	if r != 0 {
		goto q
	}
	ay = 1
r:
	if ay != 0 {
		goto s
	}
	s = r
t:
	cb = m.G1
	if cb != 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = aA
	aB = base.B2i32(aA+1073741824 < 0)
v:
	cc = m.G1
	if aB|cc == 0 {
		goto w
	}
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	aM = t
y:
	T = aM
z:
	cK = m.G1
	if cK == 0 {
		goto A
	}
B:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	U = T
D:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	aU = U
F:
	dk = m.G1
	if dk == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = a0
	W = a4
	am = a1
	X = a2
	Y = a3
	goto h
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = y
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = Y
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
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
	f = bb
	goto j
k:
	bd = m.G0
	an = bd - 16
	m.G0 = an
	n = an
	goto l
m:
	o = 0
	bf = m.G1
	if bf == 2 {
		goto H
	}
	Z = e
	h = 10
	A = o
	ap = o
	B = o
	C = o
I:
	bq = m.G1
	if bq == 2 {
		goto J
	}
	p = o
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	E = Z
	c = ap
M:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)|base.B2i32(p == aq) != 0 {
		goto N
	}
	ar = E
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
	F = ar
Q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(p == 1) != 0 {
		goto R
	}
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
	G = F
	H = B
	I = C
U:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 2) != 0 {
		goto V
	}
	q = G
W:
	bN = m.G1
	if bN != 0 {
		goto X
	}
	ab = base.B2i32(A == 0)
Y:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
	J = q
aa:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(p == 3) != 0 {
		goto ab
	}
ac:
	bS = m.G1
	if bS == 0 {
		goto ad
	}
	K = J
c:
	bT = m.G1
	if bT == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b3 = m.G1
	if b3 == 1 {
		v = e
		w = W
		x = X
		y = 0
		goto a
	}
	j = ax
	goto n
H:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = bk
	h = bp
	A = bl
	ap = bm
	B = bn
	C = bo
	goto I
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = Q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	ax = 0
	goto d
J:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	p = bw
	goto K
L:
	by = m.G0
	D = by - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	E = D + 12
	c = D
	goto M
N:
	m.StepsLeft = b - 1
	bA = Fn9649(m, E)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		L = E
		N = h
		O = B
		P = C
		Q = 0
		goto b
	}
	ar = bA
	goto O
P:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = bD
	goto Q
R:
	m.StepsLeft = b - 1
	Fn9654(m, F)
	a = m.M
	b = m.StepsLeft
	as = 1
	bF = m.G1
	if bF == as {
		L = F
		N = h
		O = B
		P = C
		Q = as
		goto b
	}
	goto S
T:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = aa + 16
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if bH&32 != 0 {
		goto af
	}
	au = at
ag:
	if A != 0 {
		goto ah
	}
	av = c + 8
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	G = bJ
	H = au
	I = av
	goto U
af:
	bI = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bI
	goto ag
ah:
	av = 0
	goto ai
V:
	m.StepsLeft = b - 1
	bL = Fn4270(m, H, G, I, 0, h, 7)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		L = G
		N = h
		O = H
		P = I
		Q = 2
		goto b
	}
	q = bL
	goto W
X:
	ab = h
	goto Y
Z:
	if ab != 0 {
		K = q
		goto c
	}
	if q != 2 {
		K = q
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = bP
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4277(m, J)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		L = J
		N = ab
		O = H
		P = I
		Q = 3
		goto b
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.G0 = c + 16
	if K == 2 {
		goto aj
	}
	aw = K
ak:
	ax = aw
	goto d
aj:
	aw = 1
	goto ak
o:
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	r = b5
	goto p
q:
	ay = b6
	goto r
s:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 1) != 0 {
		goto al
	}
	ac = r
am:
	ca = m.G1
	if ca == 0 {
		goto an
	}
ao:
	s = ac
	goto t
al:
	m.StepsLeft = b - 1
	b8 = Fn10027(m, 25349725, 2)
	a = m.M
	b = m.StepsLeft
	az = 1
	b9 = m.G1
	if b9 == az {
		v = e
		w = r
		x = j
		y = az
		goto a
	}
	ac = b8
	goto am
an:
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	goto ao
u:
	t = e
	aB = Y
	goto v
w:
	aC = 1
	T = t<<(uint(aC)%32) | aC
	goto z
x:
	ad = 0
	ce = m.G1
	if ce == 2 {
		goto ap
	}
	u = t
	aD = ad
	aE = ad
aq:
	cm = m.G1
	if cm == 2 {
		goto ar
	}
	aF = ad
as:
	ct = m.G1
	if ct == 0 {
		goto at
	}
	R = aD
	S = aE
au:
	cv = m.G1
	aH = 0
	if base.B2i32(cv == aH)|base.B2i32(aF == aH) != 0 {
		goto av
	}
	d = R
aw:
	cy = m.G1
	if cy == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cJ = m.G1
	if cJ == 1 {
		v = t
		w = s
		x = j
		y = 2
		goto a
	}
	aM = aL
	goto y
ap:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	ck = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	u = cj
	aD = ck
	aE = cl
	goto aq
ay:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = u
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = S
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aL = 0
	goto e
ar:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aF = cs
	goto as
at:
	aG = u >> 31
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	R = cu
	S = aG ^ u - aG
	goto au
av:
	af = 1
	m.StepsLeft = b - 1
	cw = Fn4236(m, R, af, af)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == af {
		goto ay
	}
	d = cw
	goto aw
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag&16384 != 0 {
		goto az
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = S
	aJ = ag
	aK = 1
aA:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aK
	if u < 0 {
		goto aB
	}
aC:
	aL = d
	goto e
az:
	aI = ag&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	aJ = aI
	aK = S
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ & -8193
	goto aC
A:
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	goto B
C:
	aN = 1
	m.StepsLeft = b - 1
	cM = Fn10915(m, 21, s, aN, n)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == aN {
		v = T
		w = s
		x = j
		y = 3
		goto a
	}
	U = cM
	goto D
E:
	aO = 0
	cP = m.G1
	if cP == 2 {
		goto aD
	}
	V = j
	aj = U
	aP = aO
aE:
	cX = m.G1
	if cX == 2 {
		goto aF
	}
	aQ = aO
aG:
	c4 = m.G1
	if c4 == 0 {
		goto aH
	}
	ak = aP
aI:
	c6 = m.G1
	aR = 0
	if base.B2i32(c6 == aR)|base.B2i32(aQ == aR) != 0 {
		goto aJ
	}
	aS = V
aK:
	c9 = m.G1
	if c9 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dj = m.G1
	if dj == 1 {
		v = U
		w = s
		x = j
		y = 4
		goto a
	}
	aU = aT
	goto F
aD:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	cV = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	V = cU
	aj = cV
	aP = cW
	goto aE
aM:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(al))) = V
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	aT = 0
	goto f
aF:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aQ = c3
	goto aG
aH:
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = c5
	goto aI
aJ:
	m.StepsLeft = b - 1
	c7 = Fn8698(m, ak, V, aj)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aM
	}
	aS = c7
	goto aK
aL:
	aT = aS
	goto f
G:
	m.G0 = n + 16
	m.StepsLeft = b
	return aU
}
func Fn697(m *base.Module, l0 int32) int32 {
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
	Fn660(m, y, x, ar, as)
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
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	E = bX
	F = aL ^ r - aL
	goto ae
af:
	af = 1
	m.StepsLeft = b - 1
	bZ = Fn4236(m, E, af, af)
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
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	G = cw
	H = aZ ^ u - aZ
	goto as
at:
	ak = 1
	m.StepsLeft = b - 1
	cy = Fn4236(m, G, ak, ak)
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
	c4 = Fn4028(m, 2, K)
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
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, au, av, aw, ax, ay, r, az, aA, aB, aC, f, g, s, T, aD int32
	var aE, aF, aG, aH, aI, aJ, i, aK, t, aL, aM, U, d, aN, V, u int32
	var e, aO, aP, W, aQ, aR, X, j, aS, Y, D, aT, aU, Z, aV, E int32
	var aW, v, w, aX, aa, aY, aZ, a0, a1, a2, ab, a3, a4, h, c, a5 int32
	var a6, a7, a8, a9, ba, bb, F, bc, ac, x, bd, be, bf, G, ad, bg int32
	var H, bh, bi, ae, bj, af, ag, bk, bl, I, bm, k, bn, bo, ah, bp int32
	var ai, bq, aj, ak, br, bs, bt, bu, bv, bw, al, bx, by, bz, J, bA int32
	var K, bB, l, y, z, bC, am, bD, bE, bF, bG, bH, L, bI, bJ, bK int32
	var A, N, O, bL, bM, bN, bO, bP, bQ, bR, P, bS, an, bT, bU, Q int32
	var bV, ao, bW, bX, ap, aq, bY, bZ, b0, b1, b2, b3, R, b4, b5, b6 int32
	var b7, b8, ar, as, at, b9, ca, S, cb, cc, cd, n, o, p, q, ce int32
	var cf, cg, ch, ci, cj, B, ck, cl, cm int32
	C = 0
	au = m.G1
	if au == 2 {
		goto l
	}
	f = l0
	g = l1
	s = l2
	T = C
m:
	aD = m.G1
	if aD == 2 {
		goto n
	}
	i = C
o:
	aK = m.G1
	if aK != 0 {
		goto p
	}
	t = base.B2i32(f <= 0)
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	U = C
	d = t
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	u = f
	e = g
u:
	aO = m.G1
	if aO|u == 0 {
		j = e >> 1
		goto v
	}
	aP = m.G1
	W = 0
	if base.B2i32(aP == W)|base.B2i32(i == W) != 0 {
		goto w
	}
	X = u
x:
	j = X
v:
	aS = m.G1
	if aS == 0 {
		goto y
	}
	D = j
z:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	E = D
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
	v = E
	w = e
e:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
	K = v
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	l = K
	y = w
	z = d
f:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	ar = l
	as = y
	at = z
J:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	S = ar
L:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	cd = m.G1
	if cd == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = az
	g = aA
	s = aB
	T = aC
	goto m
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = q
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	m.StepsLeft = b
	return 0
n:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	i = aJ
	goto o
p:
	t = T
	goto q
r:
	if t != 0 {
		l = f
		y = g
		z = t
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	U = base.B2i32(f == 1)
	d = aM
	goto s
t:
	if U != 0 {
		v = f
		w = g
		goto e
	}
	if f != 2 {
		l = f
		y = g
		z = d
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = base.B2i32(V&1 == 0)
	e = V
	goto u
w:
	m.StepsLeft = b - 1
	aQ = Fn7484(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		n = u
		o = e
		p = d
		q = 0
		goto a
	}
	X = aQ
	goto x
y:
	if j < 0 {
		ar = j
		as = e
		at = d
		goto J
	}
	Y = base.B2i32(j == 0)
	if j == 0 {
		v = Y
		w = e
		goto e
	}
	D = Y
	goto z
A:
	m.StepsLeft = b - 1
	aU = Fn755(m, s, d, e)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aV = m.G1
	if aV == Z {
		n = D
		o = e
		p = d
		q = Z
		goto a
	}
	E = aU
	goto B
C:
	m.StepsLeft = b
	return E
D:
	aa = 0
	aY = m.G1
	if aY == 2 {
		goto P
	}
	h = s
	c = d
Q:
	a5 = m.G1
	if a5 == 2 {
		goto R
	}
	F = aa
S:
	bc = m.G1
	if bc == 0 {
		goto T
	}
	x = aa
U:
	bd = m.G1
	if bd == 0 {
		goto V
	}
W:
	bj = m.G1
	af = 0
	if base.B2i32(bj == af)|base.B2i32(F == af) != 0 {
		goto X
	}
	I = h
Y:
	bm = m.G1
	if bm == 0 {
		goto Z
	}
	k = I
b:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(F == 1) != 0 {
		goto aa
	}
	ai = k
ab:
	bq = m.G1
	if bq == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bA = m.G1
	if bA == 1 {
		n = v
		o = w
		p = d
		q = 2
		goto a
	}
	K = J
	goto E
P:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h = a3
	c = a4
	goto Q
g:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ak
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = c
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	J = 0
	goto c
R:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	F = bb
	goto S
T:
	ac = 0
	x = base.B2i32(c == ac) | base.B2i32(c&3 != ac)
	goto U
V:
	if x != 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be&31 != 12 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = bf & -2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 25615328 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if ad != 0 {
		G = ad
		goto ad
	}
h:
	if c&1 != 0 {
		goto d
	}
	if c == 0 {
		goto i
	}
	if c&2 != 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	H = bg & 31
	bh = base.B2i32(H == 10)
	if x|bh == 0 {
		ae = H
		goto j
	}
	if H != 10 {
		k = h
		goto b
	}
d:
	goto W
j:
	switch ae - 4 {
	case 0, 11:
		goto d
	default:
		k = h
		goto b
	}
i:
	if x != 0 {
		k = h
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = bi & 31
	goto j
X:
	ag = 1
	m.StepsLeft = b - 1
	bk = Fn755(m, h, c, ag)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == ag {
		aj = h
		ak = 0
		goto g
	}
	I = bk
	goto Y
Z:
	J = I
	goto c
aa:
	m.StepsLeft = b - 1
	bo = Fn7462(m, k, c, 47)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bp = m.G1
	if bp == ah {
		aj = k
		ak = ah
		goto g
	}
	ai = bo
	goto ab
ac:
	J = ai
	goto c
F:
	m.StepsLeft = b
	return K
G:
	am = 2
	bD = m.G1
	if bD == am {
		goto ae
	}
	A = l
	N = 1
	O = am
af:
	bL = m.G1
	if bL == 2 {
		goto ag
	}
	P = 0
ah:
	bS = m.G1
	an = 0
	if base.B2i32(bS == an)|base.B2i32(P == an) != 0 {
		goto ai
	}
	Q = A
aj:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(P == 1) != 0 {
		goto ak
	}
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
an:
	b7 = m.G1
	if b7 == 1 {
		n = l
		o = y
		p = z
		q = 3
		goto a
	}
	goto H
ae:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	A = bI
	N = bJ
	O = bK
	goto af
k:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aq
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = O
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	goto an
ag:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	P = bR
	goto ah
ai:
	m.StepsLeft = b - 1
	bT = Fn10881(m, A, N, O)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		ap = A
		aq = 0
		goto k
	}
	Q = bT
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5273(m, Q)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bW = m.G1
	if bW == ao {
		ap = Q
		aq = ao
		goto k
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ca = *(*int32)(unsafe.Add(a, _consts[3]))
	S = ca
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, S, 25234219, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		n = S
		o = as
		p = at
		q = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn783(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn12768(m, 24)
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
	c = Fn12768(m, int32(int64(int32(4)<<(uint(o)%32))+int64(int32(20))))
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
func Fn1125(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ad, ae, af, ag, ah, q, ai, aj, ak, al, c, d, E, i, am int32
	var an, ao, ap, aq, ar, as, g, at, h, au, av, F, G, r, H, e int32
	var aw, C, I, ax, J, ay, az, aA, K, L, aB, N, f, s, aC, t int32
	var aD, aE, aF, aG, aH, aI, O, aJ, aK, u, v, aL, aM, aN, aO, aP int32
	var aQ, aR, P, aS, Q, aT, R, aU, aV, aW, S, T, aX, aY, aZ, a0 int32
	var a1, a2, U, a3, a4, a5, V, a6, a7, D, a8, a9, ba, w, bb, bc int32
	var bd, be, bf, bg, W, bh, bi, x, y, bj, bk, bl, bm, bn, bo, bp int32
	var X, bq, Y, br, Z, bs, bt, bu, aa, ab, bv, bw, bx, by, bz, bA int32
	var ac, bB, bC, bD, bE, bF, j, z, A, bG, bH, bI, k, l, n, o int32
	var bJ, bK, bL, bM, bN, bO, B, bP, bQ, bR int32
	p = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	c = l0
	d = l1
	E = p
	i = p
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	g = p
h:
	at = m.G1
	if at != 0 {
		goto i
	}
	h = base.B2i32(c == 0)
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	r = h
	H = p
	e = i
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
n:
	ax = m.G1
	J = 0
	if base.B2i32(ax == J)|base.B2i32(g == J) != 0 {
		goto o
	}
p:
	az = m.G1
	if az == 0 {
		goto q
	}
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	f = c
	s = r
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	t = s
v:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	D = t
z:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	w = D
B:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bF = m.G1
	if bF == 0 {
		goto E
	}
	j = f
	z = w
	A = e
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = ai
	d = aj
	E = ak
	i = al
	goto f
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = o
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	m.StepsLeft = b
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	g = as
	goto h
i:
	h = E
	goto j
k:
	if h != 0 {
		j = c
		z = h
		A = i
		goto b
	}
	if c&3 != 0 {
		j = c
		z = h
		A = i
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 12 {
		j = c
		z = h
		A = i
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = F & -2
	r = G
	H = G
	e = F
	goto l
m:
	C = H
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 25647448 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if I != 0 {
		C = I
		goto I
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, r, 25647448)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		k = c
		l = r
		n = e
		o = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	K = c + 20
	L = 1
	if e&L != 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	N = aB
K:
	f = N
	s = base.B2i32(d&L == 0)
	goto t
J:
	N = K
	goto K
u:
	if s != 0 {
		D = s
		goto z
	}
	t = d >> 1
	goto v
w:
	aE = m.G1
	if aE == 2 {
		goto L
	}
	u = f
	v = t
M:
	aL = m.G1
	if aL == 2 {
		goto N
	}
	P = 0
O:
	aS = m.G1
	if u != 0 {
		goto P
	}
	Q = 1
Q:
	if Q != 0 {
		goto R
	}
S:
	aW = m.G1
	if aW == 0 {
		goto T
	}
c:
	V = 1
	a6 = m.G1
	if a6 == V {
		k = f
		l = t
		n = e
		o = V
		goto a
	}
	goto x
L:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	aK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	u = aJ
	v = aK
	goto M
U:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(U))) = u
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = v
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	goto c
N:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	P = aR
	goto O
P:
	Q = aS
	goto Q
R:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(P == R) != 0 {
		goto V
	}
W:
	aV = m.G1
	if aV == 0 {
		goto X
	}
	goto S
V:
	m.StepsLeft = b - 1
	Fn12616(m, 25215441, 25299534, 538, 25182230)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto U
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	S = 2
	if 8 <= uint32(v-S) {
		goto Y
	}
	T = v
Z:
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = T
	goto c
Y:
	T = S
	goto Z
y:
	m.StepsLeft = b
	return d
A:
	m.StepsLeft = b - 1
	a9 = Fn7484(m, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = f
		l = D
		n = e
		o = 2
		goto a
	}
	w = a9
	goto B
C:
	bc = m.G1
	if bc == 2 {
		goto aa
	}
	x = f
	y = w
ab:
	bj = m.G1
	if bj == 2 {
		goto ac
	}
	X = 0
ad:
	bq = m.G1
	if x != 0 {
		goto ae
	}
	Y = 1
af:
	if Y != 0 {
		goto ag
	}
ah:
	bu = m.G1
	if bu == 0 {
		goto ai
	}
d:
	bE = m.G1
	if bE == 1 {
		k = f
		l = w
		n = e
		o = 3
		goto a
	}
	goto D
aa:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	bi = *(*int32)(unsafe.Add(a, uint32(W)+4))
	x = bh
	y = bi
	goto ab
aj:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = y
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	goto d
ac:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	X = bp
	goto ad
ae:
	Y = bq
	goto af
ag:
	br = m.G1
	Z = 0
	if base.B2i32(br == Z)|base.B2i32(X == Z) != 0 {
		goto ak
	}
al:
	bt = m.G1
	if bt == 0 {
		goto am
	}
	goto ah
ak:
	m.StepsLeft = b - 1
	Fn12616(m, 25215441, 25299534, 538, 25182230)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto aj
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aa = 2
	if 8 <= uint32(y-aa) {
		goto an
	}
	ab = y
ao:
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = ab
	goto d
an:
	ab = aa
	goto ao
E:
	m.StepsLeft = b
	return d
F:
	m.StepsLeft = b - 1
	Fn5140(m, j, 25215435)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		k = j
		l = z
		n = A
		o = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ab, ac, ad, ae, af, q, ag, ah, ai, aj, c, d, E, i, ak int32
	var al, am, an, ao, ap, aq, g, ar, h, as, at, F, G, r, H, e int32
	var au, C, I, av, J, aw, ax, ay, K, L, az, N, f, s, aA, t int32
	var aB, aC, aD, aE, aF, aG, O, aH, aI, u, v, aJ, aK, aL, aM, aN int32
	var aO, aP, P, aQ, Q, aR, R, aS, aT, aU, S, aV, aW, aX, aY, aZ int32
	var a0, T, a1, a2, a3, U, a4, a5, D, a6, a7, a8, w, a9, ba, bb int32
	var bc, bd, be, V, bf, bg, x, y, bh, bi, bj, bk, bl, bm, bn, W int32
	var bo, X, bp, Y, bq, br, bs, Z, bt, bu, bv, bw, bx, by, aa, bz int32
	var bA, bB, bC, bD, j, z, A, bE, bF, bG, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, B, bN, bO, bP int32
	p = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	c = l0
	d = l1
	E = p
	i = p
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	g = p
h:
	ar = m.G1
	if ar != 0 {
		goto i
	}
	h = base.B2i32(c == 0)
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	r = h
	H = p
	e = i
l:
	au = m.G1
	if au == 0 {
		goto m
	}
n:
	av = m.G1
	J = 0
	if base.B2i32(av == J)|base.B2i32(g == J) != 0 {
		goto o
	}
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
r:
	ay = m.G1
	if ay == 0 {
		goto s
	}
	f = c
	s = r
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	t = s
v:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	D = t
z:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	w = D
B:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bD = m.G1
	if bD == 0 {
		goto E
	}
	j = f
	z = w
	A = e
b:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bG = m.G1
	if bG == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	d = ah
	E = ai
	i = aj
	goto f
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
	m.StepsLeft = b
	return 0
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	g = aq
	goto h
i:
	h = E
	goto j
k:
	if h != 0 {
		j = c
		z = h
		A = i
		goto b
	}
	if c&3 != 0 {
		j = c
		z = h
		A = i
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 12 {
		j = c
		z = h
		A = i
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = F & -2
	r = G
	H = G
	e = F
	goto l
m:
	C = H
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 25647448 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if I != 0 {
		C = I
		goto I
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, r, 25647448)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		k = c
		l = r
		n = e
		o = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	K = c + 20
	L = 1
	if e&L != 0 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	N = az
K:
	f = N
	s = base.B2i32(d&L == 0)
	goto t
J:
	N = K
	goto K
u:
	if s != 0 {
		D = s
		goto z
	}
	t = d >> 1
	goto v
w:
	aC = m.G1
	if aC == 2 {
		goto L
	}
	u = f
	v = t
M:
	aJ = m.G1
	if aJ == 2 {
		goto N
	}
	P = 0
O:
	aQ = m.G1
	if u != 0 {
		goto P
	}
	Q = 1
Q:
	if Q != 0 {
		goto R
	}
S:
	aU = m.G1
	if aU == 0 {
		goto T
	}
c:
	U = 1
	a4 = m.G1
	if a4 == U {
		k = f
		l = t
		n = e
		o = U
		goto a
	}
	goto x
L:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	u = aH
	v = aI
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
	T = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = v
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	goto c
N:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	P = aP
	goto O
P:
	Q = aQ
	goto Q
R:
	aR = m.G1
	R = 0
	if base.B2i32(aR == R)|base.B2i32(P == R) != 0 {
		goto V
	}
W:
	aT = m.G1
	if aT == 0 {
		goto X
	}
	goto S
V:
	m.StepsLeft = b - 1
	Fn12616(m, 25215441, 25299534, 550, 25246607)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto U
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if v < 0 {
		goto Y
	}
	S = v
Z:
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = S
	goto c
Y:
	S = -1
	goto Z
y:
	m.StepsLeft = b
	return d
A:
	m.StepsLeft = b - 1
	a7 = Fn7484(m, d)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		k = f
		l = D
		n = e
		o = 2
		goto a
	}
	w = a7
	goto B
C:
	ba = m.G1
	if ba == 2 {
		goto aa
	}
	x = f
	y = w
ab:
	bh = m.G1
	if bh == 2 {
		goto ac
	}
	W = 0
ad:
	bo = m.G1
	if x != 0 {
		goto ae
	}
	X = 1
af:
	if X != 0 {
		goto ag
	}
ah:
	bs = m.G1
	if bs == 0 {
		goto ai
	}
d:
	bC = m.G1
	if bC == 1 {
		k = f
		l = w
		n = e
		o = 3
		goto a
	}
	goto D
aa:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	bg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	x = bf
	y = bg
	goto ab
aj:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = y
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	goto d
ac:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	W = bn
	goto ad
ae:
	X = bo
	goto af
ag:
	bp = m.G1
	Y = 0
	if base.B2i32(bp == Y)|base.B2i32(W == Y) != 0 {
		goto ak
	}
al:
	br = m.G1
	if br == 0 {
		goto am
	}
	goto ah
ak:
	m.StepsLeft = b - 1
	Fn12616(m, 25215441, 25299534, 550, 25246607)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto aj
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if y < 0 {
		goto an
	}
	Z = y
ao:
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = Z
	goto d
an:
	Z = -1
	goto ao
E:
	m.StepsLeft = b
	return d
F:
	m.StepsLeft = b - 1
	Fn5140(m, j, 25215435)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		k = j
		l = z
		n = A
		o = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1157(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Z, aa, ab, ac, ad, w, ae, af, ag, K, x, i, ah, ai, aj int32
	var ak, al, am, an, c, ao, ap, j, aq, L, ar, as, k, at, au, N int32
	var av, l, aw, ax, ay, n, az, aA, aB, d, aC, aD, aE, q, aF, aG int32
	var o, aH, aI, aJ, aK, aL, aM, y, aN, aO, aP, z, A, r, aQ, aR int32
	var aS, aT, aU, aV, aW, B, aX, O, aY, aZ, s, a0, P, a1, a2, Q int32
	var R, a3, a4, a5, a6, a7, a8, C, a9, ba, bb, S, bc, t, bd, be int32
	var bf, D, bg, bh, bi, bj, bk, bl, E, bm, bn, bo, F, G, u, bp int32
	var bq, br, bs, bt, bu, bv, H, bw, T, bx, by, v, bz, U, bA, bB int32
	var V, W, bC, bD, bE, bF, bG, bH, I, bI, bJ, bK, X, bL, Y, bM int32
	var e, f, g, h, bN, bO, bP, bQ, bR, bS, J, bT, bU, bV int32
	p = 0
	Z = m.G1
	if Z == 2 {
		goto f
	}
	K = p
	x = p
	i = p
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	c = p
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	j = K
k:
	aq = m.G1
	L = 0
	if base.B2i32(aq == L)|base.B2i32(c == L) != 0 {
		goto l
	}
	k = x
m:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(c == 1) != 0 {
		goto n
	}
	l = j
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(c == 2) != 0 {
		goto p
	}
	n = k
q:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(c == 3) != 0 {
		goto r
	}
	d = l
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(c == 4) != 0 {
		goto t
	}
	q = n
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	o = i
w:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(c == 5) != 0 {
		goto x
	}
	t = q
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(c == 6) != 0 {
		goto z
	}
	D = o
A:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(c == 7) != 0 {
		goto B
	}
	Y = d
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	K = ae
	x = ag
	i = af
	goto g
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = h
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	m.StepsLeft = b
	return
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	c = an
	goto i
j:
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	j = ap
	goto k
l:
	m.StepsLeft = b - 1
	ar = Fn10027(m, 25248017, 5)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		e = j
		f = x
		g = i
		h = 0
		goto a
	}
	k = ar
	goto m
n:
	m.StepsLeft = b - 1
	au = Fn4458(m, j, k)
	a = m.M
	b = m.StepsLeft
	N = 1
	av = m.G1
	if av == N {
		e = j
		f = k
		g = i
		h = N
		goto a
	}
	l = au
	goto o
p:
	m.StepsLeft = b - 1
	ax = Fn10027(m, 25193242, 8)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		e = l
		f = k
		g = i
		h = 2
		goto a
	}
	n = ax
	goto q
r:
	m.StepsLeft = b - 1
	aA = Fn4458(m, l, n)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		e = l
		f = n
		g = i
		h = 3
		goto a
	}
	d = aA
	goto s
t:
	m.StepsLeft = b - 1
	aD = Fn10027(m, 25209967, 7)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		e = d
		f = n
		g = i
		h = 4
		goto a
	}
	q = aD
	goto u
v:
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	o = aG
	goto w
x:
	aI = m.G1
	if aI == 2 {
		goto F
	}
	z = d
	A = q
	r = o
G:
	aQ = m.G1
	if aQ == 2 {
		goto H
	}
	B = 0
I:
	aX = m.G1
	O = 0
	if base.B2i32(aX == O)|base.B2i32(B == O) != 0 {
		goto J
	}
	s = r
K:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(B == 1) != 0 {
		goto L
	}
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		e = d
		f = q
		g = o
		h = 5
		goto a
	}
	t = S
	goto y
F:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = aN
	A = aO
	r = aP
	goto G
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = R
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Q
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	S = 0
	goto b
H:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	B = aW
	goto I
J:
	m.StepsLeft = b - 1
	aY = Fn4453(m, z, A, r)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Q = r
		R = 0
		goto c
	}
	s = aY
	goto K
L:
	m.StepsLeft = b - 1
	Fn11152(m, s)
	a = m.M
	b = m.StepsLeft
	P = 1
	a1 = m.G1
	if a1 == P {
		Q = s
		R = P
		goto c
	}
	goto M
N:
	S = s
	goto b
z:
	m.StepsLeft = b - 1
	be = Fn10027(m, 25275649, 8)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		e = d
		f = t
		g = o
		h = 6
		goto a
	}
	D = be
	goto A
B:
	bh = m.G1
	if bh == 2 {
		goto O
	}
	F = d
	G = D
	u = t
P:
	bp = m.G1
	if bp == 2 {
		goto Q
	}
	H = 0
R:
	bw = m.G1
	T = 0
	if base.B2i32(bw == T)|base.B2i32(H == T) != 0 {
		goto S
	}
	v = u
T:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(H == 1) != 0 {
		goto U
	}
V:
	bB = m.G1
	if bB == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bL = m.G1
	if bL == 1 {
		e = d
		f = t
		g = D
		h = 7
		goto a
	}
	Y = X
	goto C
O:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 12
	bl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = bm
	G = bn
	u = bo
	goto P
e:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = W
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = V
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 12
	X = 0
	goto d
Q:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	H = bv
	goto R
S:
	m.StepsLeft = b - 1
	bx = Fn4453(m, F, G, u)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		V = u
		W = 0
		goto e
	}
	v = bx
	goto T
U:
	m.StepsLeft = b - 1
	Fn11152(m, v)
	a = m.M
	b = m.StepsLeft
	U = 1
	bA = m.G1
	if bA == U {
		V = v
		W = U
		goto e
	}
	goto V
W:
	X = v
	goto d
D:
	*(*int32)(unsafe.Add(a, _consts[5])) = Y
	goto E
}
func Fn1283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var u, F, G, p, q, H, I, i, r, v, J, K, L, N, O, P int64
	var w, x int64
	var Q, R, S, T, U, c, V, W, X, Y, Z, aa, ab, f, j, k int32
	var l, g, n, h, ac, ad, ae, af, ag, ah, ai, s, aj, y, z, ak int32
	var al, o, am, an, t, ao, ap, A, aq, b, ar, B, as, C, D, E int32
	var at, au, av, aw, ax, ay, d, az, aA, aB int32
	u = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	f = l0
	j = l1
	k = l2
	l = l3
	g = l4
	n = l5
	h = l6
	p = u
	q = u
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	s = 0
e:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(s == y) != 0 {
		goto f
	}
	o = k
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	t = j
	i = p
	r = q
i:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(s == 1) != 0 {
		goto j
	}
	b = l
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 44
	U = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = *(*int64)(unsafe.Add(a, uint32(c)+28))
	G = *(*int64)(unsafe.Add(a, uint32(c)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = V
	j = ab
	k = W
	l = X
	g = Y
	n = Z
	h = aa
	p = F
	q = G
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = E
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = x
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 44
	m.StepsLeft = e
	return 0
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	s = ai
	goto e
f:
	z = 0
	m.StepsLeft = e - 1
	ak = Fn1171(m, f, j, k, z, l)
	a = m.M
	e = m.StepsLeft
	al = m.G1
	if al == 1 {
		C = j
		D = k
		w = p
		x = q
		E = z
		goto a
	}
	o = ak
	goto g
h:
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	I = *(*int64)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+204))
	t = an
	i = H
	r = I
	goto i
j:
	m.StepsLeft = e - 1
	ap = Fn7443(m, t, 104, 76, 4)
	a = m.M
	e = m.StepsLeft
	A = 1
	aq = m.G1
	if aq == A {
		C = t
		D = o
		w = i
		x = r
		E = A
		goto a
	}
	b = ap
	goto k
l:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = v
	*(*int64)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26624
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = b
	B = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = as&32767 | base.I32_wrap_i64(i)<<15
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = B + 1
	J = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = K
	L = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = N
	O = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = P
	m.StepsLeft = e
	return b
}
func Fn1352(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, x, y, z, A, B, s, C, D, c, t, E, F, G, H, I int32
	var J, K, d, L, N, h, O, u, P, Q, R, i, S, v, T, U int32
	var V, j, W, X, Y, Z, k, aa, ab, ac, ad, l, ae, af, ag, ah int32
	var n, ai, aj, ak, al, o, am, an, ao, ap, p, aq, ar, as, at, q int32
	var au, av, e, f, g, aw, ax, ay, az, aA, aB, w, aC, aD, aE int32
	r = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	c = l0
	t = r
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	d = r
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	h = t
h:
	O = m.G1
	u = 0
	if base.B2i32(O == u)|base.B2i32(d == u) != 0 {
		goto i
	}
j:
	Q = m.G1
	if Q == 0 {
		goto k
	}
	i = h
l:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
n:
	U = m.G1
	if U == 0 {
		goto o
	}
	j = i
p:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
r:
	Y = m.G1
	if Y == 0 {
		goto s
	}
	k = j
t:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
v:
	ac = m.G1
	if ac == 0 {
		goto w
	}
	l = k
x:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
z:
	ag = m.G1
	if ag == 0 {
		goto A
	}
	n = l
B:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
D:
	ak = m.G1
	if ak == 0 {
		goto E
	}
	o = n
F:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 6) != 0 {
		goto G
	}
H:
	ao = m.G1
	if ao == 0 {
		goto I
	}
	p = o
J:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 7) != 0 {
		goto K
	}
L:
	as = m.G1
	if as == 0 {
		goto M
	}
	q = c
N:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(d == 8) != 0 {
		goto O
	}
b:
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	D = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = C
	t = D
	goto d
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = g
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 8
	m.StepsLeft = b
	return
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	d = K
	goto f
g:
	N = *(*int32)(unsafe.Add(a, uint32(c)+152))
	h = N
	goto h
i:
	m.StepsLeft = b - 1
	Fn5732(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto j
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)+256))
	i = R
	goto l
m:
	m.StepsLeft = b - 1
	Fn5732(m, i)
	a = m.M
	b = m.StepsLeft
	v = 1
	T = m.G1
	if T == v {
		e = c
		f = i
		g = v
		goto a
	}
	goto n
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)+260))
	j = V
	goto p
q:
	m.StepsLeft = b - 1
	Fn5732(m, j)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	goto r
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+264))
	k = Z
	goto t
u:
	m.StepsLeft = b - 1
	Fn5732(m, k)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		e = c
		f = k
		g = 3
		goto a
	}
	goto v
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+268))
	l = ad
	goto x
y:
	m.StepsLeft = b - 1
	Fn5732(m, l)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		e = c
		f = l
		g = 4
		goto a
	}
	goto z
A:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+272))
	n = ah
	goto B
C:
	m.StepsLeft = b - 1
	Fn5732(m, n)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		e = c
		f = n
		g = 5
		goto a
	}
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(c)+276))
	o = al
	goto F
G:
	m.StepsLeft = b - 1
	Fn5732(m, o)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		e = c
		f = o
		g = 6
		goto a
	}
	goto H
I:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+176))
	p = ap
	goto J
K:
	m.StepsLeft = b - 1
	Fn5732(m, p)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		e = c
		f = p
		g = 7
		goto a
	}
	goto L
M:
	at = *(*int32)(unsafe.Add(a, uint32(c)+180))
	q = at
	goto N
O:
	m.StepsLeft = b - 1
	Fn5732(m, q)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		e = q
		f = p
		g = 8
		goto a
	}
	goto b
	goto b
}
func Fn1415(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ah, ai, aj, ak, al, j, am, an, ao, ap, c, k, L, N, aq int32
	var ar, as, at, au, av, aw, f, ax, ay, l, n, O, P, Q, C, d int32
	var e, az, D, R, o, E, S, p, F, aA, q, g, h, aB, aC, r int32
	var aD, T, aE, aF, aG, s, aH, U, aI, aJ, aK, aL, aM, t, aN, aO int32
	var aP, aQ, u, G, H, V, aR, aS, aT, aU, aV, aW, aX, W, aY, aZ int32
	var I, a0, X, a1, a2, Y, a3, a4, a5, a6, a7, a8, a9, v, ba, bb int32
	var bc, Z, aa, bd, J, be, bf, bg, w, i, bh, ab, bi, bj, ac, bk int32
	var bl, ad, K, bm, bn, bo, ae, af, bp, bq, ag, br, x, y, z, bs int32
	var bt, bu, bv, bw, bx, A, by, bz, bA int32
	B = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	c = l0
	k = l1
	L = B
	N = B
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	f = B
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	q = k
	g = L
	h = N
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	r = q
l:
	aD = m.G1
	T = 0
	if base.B2i32(aD == T)|base.B2i32(f == T) != 0 {
		goto m
	}
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	s = r
p:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	J = s
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	w = J
	i = h
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	ac = w
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	K = ac
x:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
z:
	bo = m.G1
	if bo == 0 {
		goto A
	}
	ae = K
	af = i
B:
	bp = m.G1
	if bp == 0 {
		goto C
	}
D:
	ag = af
E:
	br = m.G1
	if br == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = am
	k = ap
	L = an
	N = ao
	goto f
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = z
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
	m.StepsLeft = b
	return 0
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	f = aw
	goto h
i:
	ay = m.G0
	l = 16
	n = ay - l
	m.G0 = n
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	P = n + 12
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	C = 2
	d = O
	e = Q
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	D = int32(*(*int8)(unsafe.Add(a, uint32(az)+uint32(_consts[6]))))
	if D == -1 {
		goto G
	}
	if l <= D {
		goto H
	}
	R = l * e
	o = R + D
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(l)*base.I64_extend_i32_u(e))>>32) == 0)&base.B2i32(uint32(R) <= uint32(o)) == 0 {
		goto I
	}
J:
	E = d + 1
	if C < 0 {
		d = E
		e = o
		goto b
	}
	S = C - 1
	if S != 0 {
		C = S
		d = E
		e = o
		goto b
	}
	p = o
	F = E
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = F - O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = p
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	q = aA
	g = n
	h = p
	goto j
G:
	p = e
	F = d
	goto c
H:
	p = e
	F = d
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	goto J
k:
	if q != 0 {
		ae = q
		af = h
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+156))
	r = aC
	goto l
m:
	m.StepsLeft = b - 1
	Fn1388(m, c, r, 2)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		x = r
		y = h
		z = 0
		goto a
	}
	goto n
o:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+156))
	s = aG
	goto p
q:
	U = 0
	aI = m.G1
	if aI == 2 {
		goto K
	}
	u = 25266004
	G = 18
	H = s
	V = U
L:
	aR = m.G1
	if aR == 2 {
		goto M
	}
	W = U
N:
	aY = m.G1
	if aY == 0 {
		goto O
	}
	I = V
P:
	a0 = m.G1
	X = 0
	if base.B2i32(a0 == X)|base.B2i32(W == X) != 0 {
		goto Q
	}
	Y = u
R:
	a3 = m.G1
	if a3 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = 1
	bd = m.G1
	if bd == aa {
		x = s
		y = h
		z = aa
		goto a
	}
	J = Z
	goto r
K:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = aN
	G = aO
	H = aP
	V = aQ
	goto L
T:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	Z = 0
	goto d
M:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	W = aX
	goto N
O:
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	I = aZ
	goto P
Q:
	m.StepsLeft = b - 1
	a1 = Fn9554(m, I, u, G, H)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto T
	}
	Y = a1
	goto R
S:
	Z = Y
	goto d
s:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	w = bg
	i = bf
	goto t
u:
	ab = 1
	m.StepsLeft = b - 1
	bi = Fn10915(m, i, w, ab, g)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == ab {
		x = w
		y = i
		z = 2
		goto a
	}
	ac = bi
	goto v
w:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	ad = bl | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(ad)
	K = ad
	goto x
y:
	m.StepsLeft = b - 1
	Fn1162(m, c, 321)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		x = K
		y = i
		z = 3
		goto a
	}
	goto z
A:
	ag = 0
	goto E
C:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bq + ae
	goto D
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return ag
}
func Fn1420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, d, c, q int32
	var G, W, X, aM, aN, aO, aP, aQ, aR, aS, j, aT, aU, Y, aV, f int32
	var k, aW, aX, g, aY, Z, aa, aZ, a0, a1, a2, a3, H, a4, a5, a6 int32
	var r, I, ab, a7, a8, a9, ba, bb, bc, bd, ac, be, bf, J, bg, ad int32
	var bh, bi, ae, bj, bk, bl, bm, bn, bo, bp, K, bq, br, bs, af, bt int32
	var l, bu, bv, s, bw, t, bx, ag, u, by, L, h, ah, ai, aj, ak int32
	var N, al, am, an, O, ao, ap, bz, n, aq, bA, v, o, bB, ar, bC int32
	var bD, bE, bF, bG, w, bH, bI, bJ, bK, x, P, Q, as, bL, bM, bN int32
	var bO, bP, bQ, bR, at, bS, bT, R, bU, au, bV, bW, av, bX, bY, bZ int32
	var b0, b1, b2, b3, y, b4, b5, b6, aw, ax, b7, S, b8, b9, z, ca int32
	var ay, cb, cc, az, cd, p, T, U, aA, ce, cf, cg, V, ch, ci, cj int32
	var ck, A, B, C, D, E, cl, cm, cn, co, cp, cq, i, cr, cs, ct int32
	F = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	d = l0
	c = l1
	q = l2
	G = l3
	W = F
	X = F
h:
	aM = m.G1
	if aM == 2 {
		goto i
	}
	j = F
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	f = W
	k = X
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	g = G
n:
	aY = m.G1
	Z = 0
	if base.B2i32(aY == Z)|base.B2i32(j == Z) != 0 {
		goto o
	}
	l = q
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	v = d
	o = k
r:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	S = v
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	z = S
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	az = z
x:
	cd = m.G1
	if cd == 0 {
		goto d
	}
	p = az
	T = l
	U = g
	aA = o
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	V = c
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
d:
	ck = m.G1
	if ck == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aG
	c = aL
	q = aH
	G = aI
	W = aJ
	X = aK
	goto h
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = E
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = D
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 24
	m.StepsLeft = b
	return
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
	aU = m.G0
	Y = aU - 16
	m.G0 = Y
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+241)))
	f = Y
	k = base.B2i32(aV&4 == 0)
	goto l
m:
	if k != 0 {
		p = d
		T = q
		U = G
		aA = k
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+256))
	g = aX
	goto n
o:
	aa = 0
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	r = 25196020
	I = 32
	ab = aa
F:
	a7 = m.G1
	if a7 == 2 {
		goto G
	}
	ac = aa
H:
	be = m.G1
	if be == 0 {
		goto I
	}
	J = ab
J:
	bg = m.G1
	ad = 0
	if base.B2i32(bg == ad)|base.B2i32(ac == ad) != 0 {
		goto K
	}
	ae = r
L:
	bj = m.G1
	if bj == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = m.G1
	if bt == 1 {
		A = d
		B = q
		C = g
		D = k
		E = 0
		goto a
	}
	l = af
	goto p
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	r = a4
	I = a5
	ab = a6
	goto F
N:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(K))) = r
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	af = 0
	goto e
G:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ac = bd
	goto H
I:
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	J = bf
	goto J
K:
	m.StepsLeft = b - 1
	bh = Fn9585(m, J, r, I, 2)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto N
	}
	ae = bh
	goto L
M:
	af = ae
	goto e
q:
	if c&3 == 0 {
		h = c
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bv == 0 {
		goto O
	}
	s = c + 1
	if s&3 == 0 {
		h = s
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bw == 0 {
		n = s
		goto c
	}
	t = c + 2
	if t&3 == 0 {
		h = t
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bx == 0 {
		n = t
		goto c
	}
	ag = 3
	u = c + ag
	if u&ag == 0 {
		h = u
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if by == 0 {
		n = u
		goto c
	}
	L = c + 4
	if L&3 != 0 {
		n = L
		goto c
	}
	h = L
b:
	ah = h - 5
	ai = h - 4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 4
	ak = ah + aj
	N = ai + aj
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	am = -2139062144
	if (16843008-al|al)&am == am {
		ah = ak
		ai = N
		goto P
	}
	an = ak
	O = N
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 1
	ap = an + ao
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bz != 0 {
		an = ap
		O = O + ao
		goto Q
	}
	n = ap
c:
	aq = n - c
R:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+156))
	v = bA
	o = aq
	goto r
O:
	aq = 0
	goto R
s:
	ar = 0
	bC = m.G1
	if bC == 2 {
		goto S
	}
	x = c
	P = o
	Q = v
	as = ar
T:
	bL = m.G1
	if bL == 2 {
		goto U
	}
	at = ar
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	R = as
X:
	bU = m.G1
	au = 0
	if base.B2i32(bU == au)|base.B2i32(at == au) != 0 {
		goto Y
	}
	av = x
Z:
	bX = m.G1
	if bX == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = 1
	b7 = m.G1
	if b7 == ax {
		A = v
		B = l
		C = g
		D = o
		E = ax
		goto a
	}
	S = aw
	goto t
S:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bH
	P = bI
	Q = bJ
	as = bK
	goto T
ab:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = R
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	aw = 0
	goto f
U:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	at = bR
	goto V
W:
	bT = *(*int32)(unsafe.Add(a, _consts[7]))
	R = bT
	goto X
Y:
	m.StepsLeft = b - 1
	bV = Fn9554(m, R, x, P, Q)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ab
	}
	av = bV
	goto Z
aa:
	aw = av
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	b9 = *(*int32)(unsafe.Add(a, _consts[9]))
	z = b9
	goto v
w:
	ay = 2
	m.StepsLeft = b - 1
	cb = Fn10915(m, g, z, ay, f)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		A = z
		B = l
		C = g
		D = o
		E = ay
		goto a
	}
	az = cb
	goto x
z:
	m.StepsLeft = b - 1
	cf = Fn1421(m, p, c, T, U)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		A = p
		B = T
		C = U
		D = aA
		E = 3
		goto a
	}
	V = cf
	goto A
B:
	if V < 0 {
		goto d
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(p)+240)))
	cj = ci&65532 | V
	*(*uint16)(unsafe.Add(a, uint32(p)+240)) = uint16(cj)
	goto d
C:
	m.G0 = f + 16
	goto D
}
func Fn1576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, af, ag, ah, ai, aj, z, ak, al, am, c, j, k, an, ao, ap int32
	var aq, ar, as, at, e, au, A, av, aw, I, J, K, B, ax, L, ay int32
	var az, p, aA, aB, aC, aD, aE, q, aF, aG, aH, aI, d, f, l, N int32
	var aJ, aK, aL, aM, aN, aO, aP, C, aQ, g, aR, aS, O, P, Q, r int32
	var s, aT, D, R, aU, S, aV, aW, aX, T, aY, U, t, u, aZ, a0 int32
	var E, a1, V, a2, a3, W, X, Y, Z, a4, a5, a6, a7, a8, a9, v int32
	var ba, bb, bc, aa, ab, bd, h, be, bf, w, bg, bh, ac, ad, bi, i int32
	var bj, bk, bl, ae, bm, bn, x, bo, bp, bq, y, br, bs, F, bt, bu int32
	var bv, n, o, bw, bx, by, bz, bA, bB, G, bC, bD, bE int32
	H = 0
	af = m.G1
	if af == 2 {
		goto h
	}
	c = l0
	j = l1
	k = l2
i:
	an = m.G1
	if an == 2 {
		goto j
	}
	e = H
k:
	au = m.G1
	if au != 0 {
		goto l
	}
	A = base.B2i32(c == 0)
m:
	av = m.G1
	aw = m.G1
	if aw != 0 {
		goto n
	}
	if A != 0 {
		i = c
		goto b
	}
	if c&3 != 0 {
		i = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&2048 != 0 {
		i = c
		goto b
	}
	J = base.B2i32(I&16415 != 16389)
o:
	if J != 0 {
		goto p
	}
	K = 1
q:
	B = 0
	ax = m.G1
	if base.B2i32(ax == B)|base.B2i32(e == B) != 0 {
		goto r
	}
	L = B
s:
	if L != 0 {
		goto t
	}
u:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	h = c
w:
	be = m.G1
	if be == 0 {
		goto x
	}
	i = h
b:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	ae = i
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	x = ae
D:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	bq = m.G1
	if bq == 0 {
		goto G
	}
	y = x
c:
	br = m.G1
	if br == 0 {
		goto H
	}
	F = y
I:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	m.StepsLeft = b
	return
h:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	al = *(*int32)(unsafe.Add(a, uint32(z)+4))
	am = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = ak
	j = al
	k = am
	goto i
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = o
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	m.StepsLeft = b
	return
j:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	e = at
	goto k
l:
	A = H
	goto m
n:
	J = A
	goto o
p:
	K = av
	goto q
r:
	L = K
	goto s
t:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		n = c
		o = 0
		goto a
	}
	goto u
v:
	p = 0
	aA = m.G1
	if aA == 2 {
		goto M
	}
	d = c
	f = 25746460
	l = p
	N = p
N:
	aJ = m.G1
	if aJ == 2 {
		goto O
	}
	C = p
P:
	aQ = m.G1
	if aQ != 0 {
		goto Q
	}
	g = base.B2i32(d == 0)
R:
	aR = m.G1
	if aR == 0 {
		goto S
	}
	Q = p
	r = l
	s = g
T:
	aT = m.G1
	if aT == 0 {
		goto U
	}
V:
	aU = m.G1
	S = 0
	if base.B2i32(aU == S)|base.B2i32(C == S) != 0 {
		goto W
	}
X:
	aW = m.G1
	if aW == 0 {
		goto Y
	}
Z:
	aX = m.G1
	if aX == 0 {
		goto aa
	}
	t = r
	u = s
d:
	aZ = m.G1
	if aZ == 0 {
		goto ab
	}
	E = f
ac:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(C == 1) != 0 {
		goto ad
	}
ae:
	a3 = m.G1
	if a3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = 1
	bd = m.G1
	if bd == ab {
		n = c
		o = ab
		goto a
	}
	h = aa
	goto w
M:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = aF
	f = aG
	l = aI
	N = aH
	goto N
f:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = X
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	aa = 0
	goto e
O:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	C = aP
	goto P
Q:
	g = N
	goto R
S:
	if g != 0 {
		t = l
		u = g
		goto d
	}
	if d&3 != 0 {
		t = l
		u = g
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 12 {
		t = l
		u = g
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+16)))
	P = O & -2
	Q = P
	r = O
	s = P
	goto T
U:
	D = Q
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == D {
		goto Z
	}
	R = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if R != 0 {
		D = R
		goto ag
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn5139(m, s, f)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		W = f
		X = r
		Y = s
		Z = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	T = d + 20
	if r&1 != 0 {
		goto ah
	}
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aY
ai:
	aa = U
	goto e
ah:
	U = T
	goto ai
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	E = a0
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5140(m, d, E)
	a = m.M
	b = m.StepsLeft
	V = 1
	a2 = m.G1
	if a2 == V {
		W = E
		X = t
		Y = u
		Z = V
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if h == 0 {
		ae = h
		goto B
	}
	bf = base.B2i32(h != j)
	if h != j {
		y = bf
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w == 2 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg != w {
		y = w
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bh != 1 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = base.B2i32(ac != ad)
	if ac != ad {
		y = bi
		goto c
	}
g:
	m.StepsLeft = b
	return
y:
	m.StepsLeft = b - 1
	Fn5243(m, i)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		n = i
		o = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bn = *(*int32)(unsafe.Add(a, _consts[10]))
	x = bn
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, x, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = x
		o = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bs = *(*int32)(unsafe.Add(a, _consts[10]))
	F = bs
	goto I
J:
	m.StepsLeft = b - 1
	Fn5099(m, F, 25292407, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		n = F
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1624(m *base.Module, l0 int32) int32 {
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
	g = 25746524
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
	Fn5139(m, s, g)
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
	Fn5140(m, d, S)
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
	cc = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	cd = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	W = cc
	X = cd
	goto ar
as:
	m.StepsLeft = b - 1
	cf = Fn9554(m, W, B, V, X)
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
	cK = Fn4623(m, F)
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
	cN = Fn4656(m, Y, aa)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = c1
	goto F
G:
	m.StepsLeft = b - 1
	Fn5099(m, ad, 25186807, 0)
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
func Fn1817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, K, L, N, O, P, f, Q, R, S, T, U, b, g, k, s int32
	var z, V, W, X, Y, Z, aa, ab, l, ac, e, A, ad, ae, B, C int32
	var D, E, af, ag, n, h, ah, F, G, ai, aj, d, ak, H, o, al int32
	var am, I, an, p, ao, ap, aq, t, q, ar, as, at, J, i, au, u int32
	var v, w, x, y, av, aw, ax, ay, az, aA, j, aB, aC, aD int32
	r = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	b = l0
	g = l1
	k = l2
	s = l3
	z = r
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	l = r
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	e = z
	A = r
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	n = k
	h = s
j:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(l == F) != 0 {
		goto k
	}
	d = n
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	o = e
n:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	p = h
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	t = g
	q = o
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	J = q
v:
	i = J
a:
	au = m.G1
	if au == 0 {
		goto w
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
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = Q
	g = R
	k = S
	s = T
	z = U
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = y
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
	m.StepsLeft = c
	return 0
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	l = ab
	goto f
g:
	e = -6
	A = base.B2i32(k == 0)
	goto h
i:
	if A != 0 {
		i = e
		goto a
	}
	if s != 56 {
		i = e
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae != 49 {
		i = e
		goto a
	}
	if b == 0 {
		goto x
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C == B {
		goto y
	}
	E = C
z:
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if af == 0 {
		goto A
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = E
	h = ag
	goto j
x:
	m.StepsLeft = c
	return -2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	D = 1124
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = D
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1125
	goto B
k:
	G = 1
	m.StepsLeft = c - 1
	ai = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, h, G, 7120)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == G {
		u = g
		v = n
		w = h
		x = e
		y = 0
		goto b
	}
	d = ai
	goto l
m:
	if d != 0 {
		H = 0
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = H
		*(*int32)(unsafe.Add(a, uint32(d))) = b
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16180
		o = H
		goto n
	}
	m.StepsLeft = c
	return -4
o:
	m.StepsLeft = c - 1
	am = Fn1816(m, b, g)
	a = m.M
	c = m.StepsLeft
	I = 1
	an = m.G1
	if an == I {
		u = g
		v = d
		w = h
		x = o
		y = I
		goto b
	}
	p = am
	goto p
q:
	if p == 0 {
		i = o
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = aq
	q = ap
	goto r
s:
	m.StepsLeft = c - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, t, d)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = t
		v = d
		w = p
		x = q
		y = 2
		goto b
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	J = p
	goto v
w:
	m.StepsLeft = c
	return i
}
func Fn1818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, K, L, N, O, P, f, Q, R, S, T, U, b, k, s, z int32
	var A, V, W, X, Y, Z, aa, ab, l, ac, e, g, ad, ae, B, C int32
	var D, E, af, ag, n, h, ah, F, G, ai, aj, d, ak, H, o, al int32
	var am, I, an, p, ao, ap, aq, q, t, ar, as, at, J, i, au, u int32
	var v, w, x, y, av, aw, ax, ay, az, aA, j, aB, aC, aD int32
	r = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	b = l0
	k = l1
	s = l2
	z = r
	A = r
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	l = r
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	e = z
	g = A
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	n = k
	h = s
j:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(l == F) != 0 {
		goto k
	}
	d = n
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	o = e
n:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	p = h
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	q = o
	t = g
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	J = q
v:
	i = J
a:
	au = m.G1
	if au == 0 {
		goto w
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
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = Q
	k = U
	s = R
	z = S
	A = T
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = y
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
	m.StepsLeft = c
	return 0
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	l = ab
	goto f
g:
	e = -6
	g = base.B2i32(k == 0)
	goto h
i:
	if g != 0 {
		i = e
		goto a
	}
	if s != 56 {
		i = e
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae != 49 {
		i = e
		goto a
	}
	if b == 0 {
		goto x
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C == B {
		goto y
	}
	E = C
z:
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if af == 0 {
		goto A
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = E
	h = ag
	goto j
x:
	m.StepsLeft = c
	return -2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	D = 1124
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = D
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1125
	goto B
k:
	G = 1
	m.StepsLeft = c - 1
	ai = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, h, G, 7120)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == G {
		u = n
		v = h
		w = e
		x = g
		y = 0
		goto b
	}
	d = ai
	goto l
m:
	if d != 0 {
		H = 0
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = H
		*(*int32)(unsafe.Add(a, uint32(d))) = b
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16180
		o = H
		goto n
	}
	m.StepsLeft = c
	return -4
o:
	m.StepsLeft = c - 1
	am = Fn1816(m, b, 15)
	a = m.M
	c = m.StepsLeft
	I = 1
	an = m.G1
	if an == I {
		u = d
		v = h
		w = o
		x = g
		y = I
		goto b
	}
	p = am
	goto p
q:
	if p == 0 {
		i = o
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = aq
	t = ap
	goto r
s:
	m.StepsLeft = c - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, q, d)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = d
		v = p
		w = q
		x = t
		y = 2
		goto b
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	J = p
	goto v
w:
	m.StepsLeft = c
	return i
}
func Fn1952(m *base.Module, l0 int32) int32 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = ao
	U = ar
	h = as
	i = ap
	j = aq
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
	X = base.B2i32(l == 27717600)
	if l == 27717600 {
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
	Fn5139(m, r, 27717600)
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
	aK = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aM = Fn10915(m, o, s, ac, ac)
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
	p = 25247129
	O = 1244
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
	a7 = Fn4464(m, v, ag, 10)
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
	ba = Fn10028(m, p)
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
	Fn10995(m, x, Q, O, P, ai)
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
	Fn5140(m, c, 25269691)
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
func Fn2014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aP, aQ, aR, aS, aT, d, aU, aV, aW, aX, aY, aZ, a0, c, e int32
	var ad, ae, af, J, K, a1, a2, a3, a4, a5, a6, a7, t, a8, a9, ag int32
	var ah, u, h, v, ba, ai, bb, aj, i, bc, bd, be, bf, bg, n, bh int32
	var bi, bj, bk, bl, w, ak, al, am, an, bm, bn, bo, bp, bq, br, bs int32
	var x, bt, bu, ao, ap, aq, L, bv, bw, o, p, q, y, bx, ar, z int32
	var by, as, bz, bA, r, bB, at, j, au, bC, av, A, bD, bE, aw, bF int32
	var k, bG, N, bH, B, bI, bJ, O, bK, bL, ax, bM, P, Q, R, S int32
	var bN, bO, bP, bQ, bR, bS, s, bT, bU, bV, ay, bW, T, bX, C, bY int32
	var bZ, b0, D, E, F, b1, az, b2, aA, b3, b4, b5, b6, b7, aB, b8 int32
	var b9, G, aC, ca, cb, cc, cd, ce, cf, cg, aD, ch, ci, H, cj, aE int32
	var U, ck, cl, l, cm, aF, cn, aG, co, cp, cq, cr, cs, ct, aH, cu int32
	var cv, cw, aI, aJ, cx, aK, cy, cz, aL, V, I, cA, W, cB, aM, cC int32
	var cD, aN, cE, cF, cG, aO, X, Y, Z, aa, ab, ac, cH, cI, cJ, cK int32
	var cL, cM, f, cN, cO, cP int32
	g = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	c = l0
	e = l1
	ad = g
	ae = g
	af = g
	J = g
	K = g
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	t = g
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	u = ad
	h = ae
	v = af
j:
	ba = m.G1
	if v != 0 {
		goto k
	}
	ai = 1
l:
	if ai != 0 {
		goto m
	}
	C = u
n:
	bY = m.G1
	if bY == 0 {
		goto o
	}
	D = v
	E = J
	F = K
p:
	b1 = m.G1
	if b1|F == 0 {
		goto q
	}
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
	aK = e
s:
	cy = m.G1
	if cy == 0 {
		goto t
	}
	aL = C
u:
	V = aK
	I = aL
v:
	cA = m.G1
	if cA == 0 {
		goto w
	}
	W = V
x:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(t == 2) != 0 {
		goto y
	}
	aN = I
z:
	cE = m.G1
	if cE == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 28
	aT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aU
	e = a0
	ad = aV
	ae = aW
	af = aX
	J = aY
	K = aZ
	goto f
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ac
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ab
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 28
	m.StepsLeft = b
	return 0
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	t = a7
	goto h
i:
	a9 = m.G0
	ag = a9 - 16
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	u = ah
	h = ag
	v = base.B2i32(ah != 2)
	goto j
k:
	ai = ba
	goto l
m:
	bb = m.G1
	aj = 0
	if base.B2i32(bb == aj)|base.B2i32(t == aj) != 0 {
		goto B
	}
	T = u
C:
	bX = m.G1
	if bX == 0 {
		goto D
	}
E:
	C = T
	goto n
B:
	i = 0
	bc = m.G1
	if bc == 2 {
		goto F
	}
	w = i
	ak = i
	al = i
	am = i
	an = i
G:
	bm = m.G1
	if bm == 2 {
		goto H
	}
	x = i
I:
	bt = m.G1
	if bt == 0 {
		goto J
	}
	o = ak
	p = al
	q = am
	y = an
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	z = w
M:
	by = m.G1
	as = 0
	if base.B2i32(by == as)|base.B2i32(x == as) != 0 {
		goto N
	}
	r = o
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	j = z
	au = r
Q:
	bC = m.G1
	if bC == 0 {
		goto R
	}
	A = au
S:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
	k = A
U:
	bG = m.G1
	if bG == 0 {
		goto V
	}
	N = p
W:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(x == 2) != 0 {
		goto X
	}
	O = j
Y:
	bK = m.G1
	if bK == 0 {
		goto Z
	}
aa:
	ax = k
ab:
	bM = m.G1
	if bM == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		X = e
		Y = u
		Z = v
		aa = J
		ab = K
		ac = 0
		goto a
	}
	T = ay
	goto C
F:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = bh
	ak = bl
	al = bi
	am = bj
	an = bk
	goto G
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = S
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = y
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	ay = 0
	goto c
H:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	x = bs
	goto I
J:
	bu = m.G0
	ao = bu - 16
	m.G0 = ao
	ap = w + 17
	aq = 24
	if uint32(aq) < uint32(ap) {
		goto ad
	}
	L = aq
ae:
	m.StepsLeft = b - 1
	bv = Fn5818(m, L)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, _consts[7]))
	o = base.B2i32(bv == 0)
	p = L
	q = ao
	y = bw
	goto K
ad:
	L = ap
	goto ae
L:
	if o != 0 {
		j = w
		au = o
		goto Q
	}
	m.StepsLeft = b - 1
	ar = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ar
	z = ar
	goto M
N:
	m.StepsLeft = b - 1
	bz = Fn5664(m, z, y, 5, p)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		P = z
		Q = o
		R = p
		S = 0
		goto b
	}
	r = bz
	goto O
P:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(r+16))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(r+12))) = at
	ax = r
	goto ab
R:
	m.StepsLeft = b - 1
	av = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = av
	A = av
	goto S
T:
	m.StepsLeft = b - 1
	bE = Fn5664(m, A, y, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bF = m.G1
	if bF == aw {
		P = j
		Q = A
		R = p
		S = aw
		goto b
	}
	k = bE
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = j
	*(*int64)(unsafe.Add(a, uint32(k+12))) = 0
	N = k + 16
	goto W
X:
	B = 1
	m.StepsLeft = b - 1
	bI = Fn5866(m, B, j, B, B)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == B {
		P = j
		Q = k
		R = N
		S = 2
		goto b
	}
	O = bI
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bL)
	goto aa
ac:
	m.G0 = q + 16
	ay = ax
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = T
	goto E
o:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	D = b0
	E = bZ
	F = base.B2i32(1073741823 < uint32(e))
	goto p
q:
	az = 1
	V = e<<(uint(az)%32) | az
	I = C
	goto v
r:
	aA = 0
	b3 = m.G1
	if b3 == 2 {
		goto af
	}
	G = e
	aC = aA
ag:
	ca = m.G1
	if ca == 2 {
		goto ah
	}
	aD = aA
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	H = aC
ak:
	cj = m.G1
	aE = 0
	if base.B2i32(cj == aE)|base.B2i32(aD == aE) != 0 {
		goto al
	}
	l = H
am:
	cm = m.G1
	if cm == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = 1
	cx = m.G1
	if cx == aJ {
		X = e
		Y = C
		Z = D
		aa = E
		ab = F
		ac = aJ
		goto a
	}
	aK = aI
	goto s
af:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	G = b8
	aC = b9
	goto ag
ao:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = G
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = H
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	aI = 0
	goto d
ah:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aD = cg
	goto ai
aj:
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	H = ci
	goto ak
al:
	U = 1
	m.StepsLeft = b - 1
	ck = Fn4236(m, H, U, U)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == U {
		goto ao
	}
	l = ck
	goto am
an:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF&16384 != 0 {
		goto ap
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = G
	aG = 1
aq:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aG
	aI = l
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(l))) = aF&-16744449 | 32768
	aG = G
	goto aq
t:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aL = cz
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	W = 0
	goto x
y:
	aM = 2
	m.StepsLeft = b - 1
	cC = Fn10915(m, E, D, aM, h)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		X = W
		Y = I
		Z = D
		aa = E
		ab = F
		ac = aM
		goto a
	}
	aN = cC
	goto z
A:
	if aN != 2 {
		goto ar
	}
	aO = W
as:
	m.G0 = h + 16
	m.StepsLeft = b
	return aO
ar:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aO = cG
	goto as
}
func Fn2089(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, T, U, V, W, X, p, Y, Z, aa, ab, c, H, e, f, ac int32
	var ad, ae, af, ag, ah, ai, g, aj, d, ak, al, I, J, h, A, i int32
	var am, q, B, C, an, K, ao, ap, L, aq, N, D, E, O, r, j int32
	var s, ar, as, t, at, F, au, av, P, aw, k, l, n, ax, ay, az int32
	var Q, R, S, aA, aB, G, aC, aD, aE, u, v, w, x, y, aF, aG int32
	var aH, aI, aJ, aK, z, aL, aM, aN int32
	_ = au
	o = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	c = l0
	H = o
	e = o
	f = o
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	g = o
f:
	aj = m.G1
	if aj != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	h = d
	A = e
	i = f
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	C = A
l:
	an = m.G1
	K = 0
	if base.B2i32(an == K)|base.B2i32(g == K) != 0 {
		goto m
	}
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	L = C
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	r = h
	j = L
	s = i
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
	t = r
t:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	P = t
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	k = P
	l = j
	n = s
b:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	Q = k
	R = l
	S = n
B:
	aA = m.G1
	if aA == 0 {
		goto C
	}
	G = c
D:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	aE = m.G1
	if aE == 0 {
		goto G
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
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = Y
	H = Z
	e = aa
	f = ab
	goto d
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = y
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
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
	g = ai
	goto f
g:
	d = H
	goto h
i:
	if d != 0 {
		k = d
		l = e
		n = f
		goto b
	}
	if c&3 != 0 {
		k = d
		l = e
		n = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&31 != 12 {
		k = d
		l = e
		n = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = I & -2
	h = J
	A = J
	i = I
	goto j
k:
	q = A
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27717860 {
		L = q
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if B != 0 {
		q = B
		goto H
	}
	C = B
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, h, 27717860)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		u = c
		v = h
		w = C
		x = i
		y = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = c + 20
	if i&1 == 0 {
		goto I
	}
	E = N
J:
	O = *(*int32)(unsafe.Add(a, uint32(E)+52))
	r = base.B2i32(O == 2)
	j = E
	s = O
	goto r
I:
	D = *(*int32)(unsafe.Add(a, uint32(N)))
	if D == 0 {
		Q = h
		R = D
		S = i
		goto B
	}
	E = D
	goto J
s:
	if r != 0 {
		P = r
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+60))
	t = as
	goto t
u:
	F = 1
	m.StepsLeft = b - 1
	au = Fn2009(m, j, s, t, F)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == F {
		u = c
		v = t
		w = j
		x = s
		y = F
		goto a
	}
	goto v
x:
	m.StepsLeft = b
	return c
y:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25218153)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		u = c
		v = k
		w = l
		x = n
		y = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	G = aB
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, G, 25186872, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		u = G
		v = Q
		w = R
		x = S
		y = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2257(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, Z, aa, ab, ac, ad, s, ae, af, ag, ah, c, g, K, h, ai int32
	var aj, ak, al, am, an, ao, d, ap, e, aq, ar, L, N, B, f, t int32
	var as, u, C, D, at, O, au, av, P, aw, Q, ax, v, E, w, x int32
	var ay, az, R, aA, aB, i, j, k, aC, aD, aE, F, G, H, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, y, aN, aO, aP, aQ, aR, aS, aT, I, aU int32
	var S, aV, aW, z, aX, aY, T, aZ, U, a0, V, W, a1, a2, a3, a4 int32
	var a5, X, a6, a7, a8, a9, ba, Y, bb, J, bc, bd, be, l, n, o int32
	var p, q, bf, bg, bh, bi, bj, bk, A, bl, bm, bn int32
	_ = az
	r = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	c = l0
	g = r
	K = r
	h = r
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	d = r
h:
	ap = m.G1
	if ap != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	B = g
	f = e
	t = h
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	D = B
n:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(d == O) != 0 {
		goto o
	}
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	P = D
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	w = P
	x = t
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	i = w
	j = f
	k = x
b:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	F = i
	G = j
	H = k
A:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
	J = c
C:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
E:
	be = m.G1
	if be == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	af = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = ae
	g = ah
	K = af
	h = ag
	goto f
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = q
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	m.StepsLeft = b
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	d = ao
	goto h
i:
	e = K
	goto j
k:
	if e != 0 {
		i = g
		j = e
		k = h
		goto b
	}
	if c&3 != 0 {
		i = g
		j = e
		k = h
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		i = g
		j = e
		k = h
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = L & -2
	B = N
	f = N
	t = L
	goto l
m:
	u = B
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27718248 {
		P = u
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if C != 0 {
		u = C
		goto G
	}
	D = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27718248)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		l = c
		n = D
		o = f
		p = t
		q = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Q = c + 20
	if t&1 == 0 {
		goto H
	}
	v = Q
I:
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if E == 0 {
		F = v
		G = f
		H = E
		goto A
	}
	w = v
	x = E
	goto t
H:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	v = ax
	goto I
u:
	m.StepsLeft = b - 1
	az = Fn2356(m, x)
	a = m.M
	b = m.StepsLeft
	R = 1
	aA = m.G1
	if aA == R {
		l = c
		n = w
		o = f
		p = x
		q = R
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25181882)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		l = c
		n = i
		o = j
		p = k
		q = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aG = m.G1
	if aG == 2 {
		goto J
	}
	y = 25229473
K:
	aN = m.G1
	if aN == 2 {
		goto L
	}
	I = 0
M:
	aU = m.G1
	S = 0
	if base.B2i32(aU == S)|base.B2i32(I == S) != 0 {
		goto N
	}
	z = y
O:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(I == 1) != 0 {
		goto P
	}
	U = z
Q:
	a0 = m.G1
	if a0 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bb = m.G1
	if bb == 1 {
		l = c
		n = F
		o = G
		p = H
		q = 3
		goto a
	}
	J = Y
	goto C
J:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	y = aM
	goto K
d:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = W
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + X
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + X
	Y = 0
	goto c
L:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	I = aT
	goto M
N:
	m.StepsLeft = b - 1
	aV = Fn9580(m, y)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		V = y
		W = 0
		goto d
	}
	z = aV
	goto O
P:
	m.StepsLeft = b - 1
	aY = Fn10647(m, z)
	a = m.M
	b = m.StepsLeft
	T = 1
	aZ = m.G1
	if aZ == T {
		V = z
		W = T
		goto d
	}
	U = aY
	goto Q
R:
	Y = U
	goto c
D:
	m.StepsLeft = b - 1
	Fn5099(m, J, 25180936, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		l = J
		n = F
		o = G
		p = H
		q = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, K, L, N, O, P, f, Q, R, S, T, U, c, g, l, s int32
	var t, V, W, X, Y, Z, aa, ab, u, ac, v, w, j, n, x, ad int32
	var k, ae, y, af, ag, o, ah, ai, z, A, B, aj, C, ak, D, e int32
	var p, d, E, F, al, G, q, am, an, ao, r, H, ap, I, J, aq int32
	var ar, as, at, au, av, aw, h, ax, ay, az int32
	i = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	c = l0
	g = l1
	l = l2
	s = i
	t = i
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	u = i
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	j = s
	n = t
	x = i
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	k = n
i:
	ae = m.G1
	y = 0
	if base.B2i32(ae == y)|base.B2i32(u == y) != 0 {
		goto j
	}
	o = j
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	z = o
m:
	A = z
	B = k
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	I = B
p:
	J = I
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = Q
	g = U
	l = R
	s = S
	t = T
	goto c
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 20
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
	u = ab
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+112))
	w = *(*int32)(unsafe.Add(a, uint32(c)+108))
	j = w
	n = v
	x = base.B2i32(w+g <= v)
	goto g
h:
	if x != 0 {
		A = j
		B = n
		goto n
	}
	k = 0
	goto i
j:
	m.StepsLeft = b - 1
	af = Fn2520(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto s
	}
	o = af
	goto k
l:
	if o != 0 {
		J = k
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+108))
	z = ai
	goto m
o:
	C = 20
	ak = *(*int32)(unsafe.Add(a, uint32(c)+104))
	D = ak + A*C
	e = l
	p = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = D + p
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	F = 1
	al = int32(*(*int8)(unsafe.Add(a, uint32(e+F))))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = al
	G = d + 8
	q = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	am = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[12]))))
	if am&F == 0 {
		goto a
	}
	if q <= 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(G))) = q + an
a:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ao
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = r
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(d+2))) = uint16(r)
	H = p + 20
	if g*C != H {
		e = e + 4
		p = H
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ap + g
	I = D
	goto p
r:
	m.StepsLeft = b
	return J
}
func Fn2641(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, U, V, W, X, d, Y, Z, aa, ab, ac, e, u, v, w int32
	var x, ad, ae, af, ag, ah, ai, aj, o, ak, al, y, am, j, an, z int32
	var c, A, p, B, q, ao, ap, k, aq, C, ar, as, i, at, l, D int32
	var f, au, r, E, F, G, H, av, aw, ax, I, s, J, ay, K, az int32
	var L, aA, N, O, P, aB, aC, aD, aE, aF, aG, g, aH, aI, aJ int32
	var aK, n, Q, R, aL, S, t int64
	h = 0
	T = m.G1
	if T == 2 {
		goto b
	}
	e = l0
	n = l1
	u = h
	v = h
	w = h
	x = h
c:
	ad = m.G1
	if ad == 2 {
		goto d
	}
	o = h
e:
	ak = m.G1
	if ak == 0 {
		goto f
	}
	t = n
	z = u
	c = v
	A = w
	p = x
g:
	B = z
	q = A
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = m.G1
	if ao == 0 {
		goto i
	}
	k = B
j:
	aq = m.G1
	C = 0
	if base.B2i32(aq == C)|base.B2i32(o == C) != 0 {
		goto k
	}
	i = q
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	D = k
n:
	f = D
o:
	au = m.G1
	if au == 0 {
		goto p
	}
	s = f
	J = i
q:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	L = s
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 28
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aK = *(*int64)(unsafe.Add(a, uint32(d)+4))
	e = Y
	n = aK
	u = Z
	v = aa
	w = ab
	x = ac
	goto c
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = P
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 28
	m.StepsLeft = b
	return 0
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	o = aj
	goto e
f:
	al = m.G0
	y = al - 32
	m.G0 = y
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)+40))
	an = base.B2i32(j <= 0)
	if j <= 0 {
		goto v
	}
	Q = base.I64_extend_i32_u(j)
	R = Q + n - 1
	aL = base.I64_rem_s(R, Q)
	S = R - aL
w:
	t = S
	z = j
	c = y
	A = an
	p = am
	goto g
v:
	S = n
	goto w
i:
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	k = ap
	goto j
k:
	m.StepsLeft = b - 1
	ar = m.T0[k].(func(*base.Module, int32, int64) int32)(m, p, t)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		N = k
		O = q
		P = 0
		goto a
	}
	i = ar
	goto l
m:
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	if 0 <= i {
		f = l
		goto o
	}
	if l == 27 {
		B = l
		q = i
		goto h
	}
	D = l
	goto n
p:
	if i == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	r = *(*int32)(unsafe.Add(a, uint32(e)+32))
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if E == 0 {
		goto y
	}
	G = E
z:
	if uint32(f) <= 76 {
		goto A
	}
	H = 0
B:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[16]))))
	aw = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.StepsLeft = b - 1
	ax = Fn12635(m, av+28457888, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ax
	if r != 0 {
		goto C
	}
	I = 25404859
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25261569
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 45897
	s = 1546
	J = r
	goto q
x:
	L = 0
	goto t
y:
	F = 28757700
	*(*int32)(unsafe.Add(a, _consts[15])) = F
	G = F
	goto z
A:
	H = f
	goto B
C:
	I = r
	goto D
r:
	m.StepsLeft = b - 1
	Fn2284(m, 1546, 25208819, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	az = m.G1
	if az == K {
		N = s
		O = J
		P = K
		goto a
	}
	goto s
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return L
}
func Fn2681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, F, c, a, G, H, I, J, K, L, N, O, x, d, y, z int32
	var A, B, e, P, Q, R, C, D, E int32
	f = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	g = f & 255
	if 0 <= f {
		c = g
		a = l1
	} else {
		h = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
		i = g<<7&16256 | h&127
		if 0 <= h {
			c = i
			a = l1 + 1
		} else {
			j = int32(*(*int8)(unsafe.Add(b, uint32(l1)+2)))
			k = j&127 | i<<7
			if 0 <= j {
				c = k
				a = l1 + 2
			} else {
				l = int32(*(*int8)(unsafe.Add(b, uint32(l1)+3)))
				n = l&127 | k<<7
				if 0 <= l {
					c = n
					a = l1 + 3
				} else {
					o = int32(*(*int8)(unsafe.Add(b, uint32(l1)+4)))
					p = o&127 | n<<7
					if 0 <= o {
						c = p
						a = l1 + 4
					} else {
						q = int32(*(*int8)(unsafe.Add(b, uint32(l1)+5)))
						r = q&127 | p<<7
						if 0 <= q {
							c = r
							a = l1 + 5
						} else {
							s = int32(*(*int8)(unsafe.Add(b, uint32(l1)+6)))
							t = s&127 | r<<7
							if 0 <= s {
								c = t
								a = l1 + 6
							} else {
								u = int32(*(*int8)(unsafe.Add(b, uint32(l1)+7)))
								v = 7
								w = u&127 | t<<(uint(v)%32)
								if 0 <= u {
									c = w
									a = l1 + v
								} else {
									F = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
									c = F&127 | w<<7
									a = l1 + 8
								}
							}
						}
					}
				}
			}
		}
	}
	G = int32(*(*int8)(unsafe.Add(b, uint32(a)+1)))
	if 0 <= G {
		d = a + 2
	} else {
		H = int32(*(*int8)(unsafe.Add(b, uint32(a)+2)))
		if 0 <= H {
			d = a + 3
		} else {
			I = int32(*(*int8)(unsafe.Add(b, uint32(a)+3)))
			if 0 <= I {
				d = a + 4
			} else {
				J = int32(*(*int8)(unsafe.Add(b, uint32(a)+4)))
				if 0 <= J {
					d = a + 5
				} else {
					K = int32(*(*int8)(unsafe.Add(b, uint32(a)+5)))
					if 0 <= K {
						d = a + 6
					} else {
						L = int32(*(*int8)(unsafe.Add(b, uint32(a)+6)))
						if 0 <= L {
							d = a + 7
						} else {
							N = int32(*(*int8)(unsafe.Add(b, uint32(a)+7)))
							if 0 <= N {
								d = a + 8
							} else {
								O = int32(*(*int8)(unsafe.Add(b, uint32(a)+8)))
								if O < 0 {
									x = 10
								} else {
									x = 9
								}
								d = a + x
							}
						}
					}
				}
			}
		}
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+14)))
	if uint32(c) <= uint32(y) {
		z = 4
		A = c - l1 + d
		if uint32(A) <= uint32(z) {
			B = z
		} else {
			B = A
		}
		E = B
	} else {
		e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
		P = *(*int32)(unsafe.Add(b, uint32(l0)+52))
		Q = *(*int32)(unsafe.Add(b, uint32(P)+40))
		R = base.I32_rem_u_s(c-e, Q-4)
		C = e + R
		if uint32(y) < uint32(C) {
			D = e
		} else {
			D = C
		}
		E = d - l1 + D + 4
	}
	return E & 65535
}
func Fn2808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, aK, aL, d, e int32
	var A, Y, Z, aa, B, aM, aN, aO, aP, aQ, aR, aS, C, aT, D, aU int32
	var ab, q, r, E, aV, ac, h, F, ad, aW, G, aX, ae, af, j, s int32
	var aY, ag, H, aZ, a0, a1, a2, a3, t, a4, a5, a6, a7, ah, k, I int32
	var ai, a8, a9, ba, bb, bc, bd, be, u, c, aj, bf, v, bg, ak, bh int32
	var bi, l, bj, bk, al, bl, J, bm, am, bn, bo, n, bp, an, bq, ao int32
	var br, bs, bt, bu, ap, bv, bw, bx, K, by, bz, w, bA, aq, bB, L int32
	var N, bC, bD, bE, bF, bG, bH, x, bI, bJ, bK, y, bL, o, bM, O int32
	var P, Q, bN, R, ar, z, S, T, bO, bP, as, bQ, U, p, bR, bS int32
	var bT, bU, V, W, X, bV, bW, at, bX, au, av, bY, aw, ax, ay, az int32
	var bZ, b0, b1, b2, b3, b4, g, b5, b6, b7 int32
	i = 0
	aA = m.G1
	if aA == 2 {
		goto h
	}
	d = l0
	e = l1
	A = l2
	Y = i
	Z = i
	aa = i
	B = i
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	C = i
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	q = Y
	r = Z
	E = aa
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	ac = q
o:
	h = ac
	F = r
	ad = B
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = m.G1
	if aW != 0 {
		goto q
	}
	G = base.B2i32(e == 0)
r:
	aX = m.G1
	if G|aX == 0 {
		goto s
	}
	j = F
	s = G
t:
	aY = m.G1
	ag = 0
	if base.B2i32(aY == ag)|base.B2i32(C == ag) != 0 {
		goto u
	}
	o = h
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	O = o
	P = j
	Q = s
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	ar = O
z:
	z = ar
	S = P
	T = Q
d:
	bO = m.G1
	if bO == 0 {
		goto A
	}
	X = z
B:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(C == 1) != 0 {
		goto C
	}
	au = X
D:
	av = au
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aF
	e = aL
	A = aG
	Y = aH
	Z = aI
	aa = aJ
	B = aK
	goto i
e:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = az
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ay
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 28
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
	C = aS
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aU
	ab = *(*int32)(unsafe.Add(a, uint32(D)+8))
	q = base.B2i32(ab == 0)
	r = ab
	E = D
	goto m
n:
	if q != 0 {
		z = q
		S = r
		T = B
		goto d
	}
	ac = r
	goto o
q:
	G = ad
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+64))
	af = base.B2i32(ae != e)
	if ae != e {
		O = h
		P = F
		Q = af
		goto x
	}
	j = h
	s = af
	goto t
u:
	H = 0
	aZ = m.G1
	if aZ == 2 {
		goto G
	}
	ah = j
	k = e
	I = H
	ai = H
H:
	a8 = m.G1
	if a8 == 2 {
		goto I
	}
	u = H
J:
	c = ah
	aj = ai
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = m.G1
	if bf != 0 {
		goto L
	}
	v = base.B2i32(c == I)
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	l = v
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	J = l
Q:
	bm = m.G1
	am = 0
	if base.B2i32(bm == am)|base.B2i32(u == am) != 0 {
		goto R
	}
	n = J
S:
	bp = m.G1
	if n != 0 {
		goto T
	}
	an = 1
U:
	if an != 0 {
		goto V
	}
W:
	bv = m.G1
	if bv == 0 {
		goto X
	}
	K = n
Y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(u == 2) != 0 {
		goto Z
	}
aa:
	w = K
b:
	bA = m.G1
	if bA == 0 {
		goto ab
	}
ac:
	bB = m.G1
	if bB == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bL = m.G1
	if bL == 1 {
		aw = h
		ax = j
		ay = s
		az = 0
		goto e
	}
	o = y
	goto v
G:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ah = a4
	k = a7
	I = a5
	ai = a6
	goto H
c:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = N
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = L
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	y = 0
	goto a
I:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	u = be
	goto J
L:
	v = aj
	goto M
N:
	if v != 0 {
		w = v
		goto b
	}
	if k != 0 {
		goto ae
	}
af:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = bi
	goto O
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bh = base.B2i32(ak != k)
	if ak != k {
		w = bh
		goto b
	}
	goto af
P:
	switch l {
	case 0, 2:
	default:
		K = l
		goto Y
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bk&64 != 0 {
		goto ag
	}
	al = base.B2i32(l != 2)
	if al == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
ai:
	J = al
	goto Q
ag:
	y = 2835
	goto a
ah:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	goto ai
R:
	m.StepsLeft = b - 1
	bn = Fn2739(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		L = J
		N = 0
		goto c
	}
	n = bn
	goto S
T:
	an = bp
	goto U
V:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(u == 1) != 0 {
		goto aj
	}
ak:
	bs = m.G1
	if bs == 0 {
		goto al
	}
	goto W
aj:
	m.StepsLeft = b - 1
	Fn2740(m, c)
	a = m.M
	b = m.StepsLeft
	ao = 1
	br = m.G1
	if br == ao {
		L = n
		N = ao
		goto c
	}
	goto ak
al:
	bt = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ap = bu & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ap)
	w = ap
	goto b
X:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bx = bw & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bx)
	y = n
	goto a
Z:
	m.StepsLeft = b - 1
	Fn2740(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		L = K
		N = 2
		goto c
	}
	goto aa
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aq != 0 {
		c = aq
		aj = w
		goto K
	}
	goto ac
ad:
	y = 0
	goto a
w:
	if o != 0 {
		av = o
		goto E
	}
	z = o
	S = j
	T = s
	goto d
y:
	R = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if R != 0 {
		h = R
		F = P
		ad = Q
		goto p
	}
	ar = R
	goto z
A:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if bP == 0 {
		W = z
		goto f
	}
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(as)
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if U == as {
		W = U
		goto f
	}
	p = U
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if bR&16 == 0 {
		goto g
	}
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if bT != e {
		goto g
	}
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bU)
g:
	V = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if V != 0 {
		p = V
		goto am
	}
	W = V
f:
	X = W
	goto B
C:
	m.StepsLeft = b - 1
	bW = Fn2850(m, E, e, 0, A)
	a = m.M
	b = m.StepsLeft
	at = 1
	bX = m.G1
	if bX == at {
		aw = X
		ax = S
		ay = T
		az = at
		goto e
	}
	au = bW
	goto D
F:
	m.StepsLeft = b
	return av
}
func Fn2873(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, z, A, B, C, D, n, E, F, G, c, o, p, H, I, J int32
	var K, L, N, O, e, P, t, Q, R, u, d, f, S, T, U, V int32
	var W, X, Y, Z, v, aa, ab, ac, ad, g, ae, af, h, ag, ah, ai int32
	var q, aj, ak, al, am, an, w, x, y, ao, ap, r, aq, ar, i, j int32
	var k, as, at, au, av, aw, ax, s, ay, az, aA int32
	_, _ = ak, am
	l = 0
	z = m.G1
	if z == 2 {
		goto d
	}
	c = l0
	o = l
	p = l
e:
	H = m.G1
	if H == 2 {
		goto f
	}
	e = l
g:
	P = m.G1
	t = 0
	if base.B2i32(P == t)|base.B2i32(e == t) != 0 {
		goto h
	}
i:
	R = m.G1
	if R == 0 {
		goto j
	}
	d = o
	f = p
k:
	S = m.G1
	if S == 0 {
		goto l
	}
m:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
o:
	ab = m.G1
	if ab == 0 {
		goto p
	}
b:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	g = d
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	h = g
t:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	q = h
v:
	aj = m.G1
	if aj == 0 {
		goto w
	}
	x = q
x:
	y = x
y:
	ao = m.G1
	if ao == 0 {
		goto z
	}
	r = y
A:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
c:
	m.StepsLeft = b
	return
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = E
	o = G
	p = F
	goto e
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = k
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	m.StepsLeft = b
	return
f:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	e = O
	goto g
h:
	m.StepsLeft = b - 1
	Fn2381(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		i = o
		j = p
		k = 0
		goto a
	}
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = u
	f = base.B2i32(u == 0)
	goto k
l:
	if f != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(T) <= uint32(c) {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(U) <= uint32(c) {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(W)) {
		X = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = X
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
C:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if Y == 0 {
		goto b
	}
	goto m
D:
	V = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn2290(m, d, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	aa = m.G1
	if aa == v {
		i = d
		j = f
		k = v
		goto a
	}
	goto o
p:
	m.StepsLeft = b
	return
q:
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
	g = base.B2i32(ad == 0)
	goto r
s:
	if g != 0 {
		y = g
		goto y
	}
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	h = af
	goto t
u:
	m.StepsLeft = b - 1
	ah = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		i = h
		j = f
		k = 2
		goto a
	}
	q = ah
	goto v
w:
	ak = 28492568
	al = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = al - q
	am = 28492604
	an = *(*int32)(unsafe.Add(a, _consts[21]))
	w = an - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = w
	x = w
	goto x
z:
	ap = *(*int32)(unsafe.Add(a, _consts[18]))
	r = ap
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		i = r
		j = f
		k = 3
		goto a
	}
	goto c
	goto c
}
func Fn3138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, F, G, H, I, J, g, K, L, N, O, d, b, h, v, P int32
	var Q, R, S, T, U, V, k, W, w, X, e, x, Y, Z, aa, ab int32
	var ac, y, ad, ae, f, af, z, ag, A, ah, ai, aj, l, B, ak, al int32
	var am, o, p, an, C, i, ao, D, q, r, s, t, ap, aq, ar, as int32
	var at, au, j, av, aw, ax int32
	var ay, E, u int64
	n = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	d = l0
	b = l1
	h = l2
	v = n
	E = 0
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	k = n
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	e = v
	x = n
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	u = E
k:
	ac = m.G1
	y = 0
	if base.B2i32(ac == y)|base.B2i32(k == y) != 0 {
		goto l
	}
	f = e
m:
	af = m.G1
	if f != 0 {
		goto n
	}
	z = 1
o:
	if z == 0 {
		i = f
		goto p
	}
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto s
	}
	l = base.B2i32(h == 0)
t:
	if l != 0 {
		goto u
	}
	B = 1
v:
	if B != 0 {
		goto w
	}
x:
	am = m.G1
	if am == 0 {
		goto y
	}
	o = l
	p = f
c:
	an = m.G1
	if an != 0 {
		goto z
	}
	C = o
A:
	i = C
p:
	ao = m.G1
	if ao == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 24
	J = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int64)(unsafe.Add(a, uint32(g)+16))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = K
	b = O
	h = L
	v = N
	E = ay
	goto e
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = t
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = u
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 24
	m.StepsLeft = c
	return 0
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	k = V
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w << 1
	X = *(*int32)(unsafe.Add(a, uint32(d)+380))
	e = w<<5 | 8
	x = base.B2i32(uint32(X) <= uint32(b))
	goto i
j:
	if x != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(Z) <= uint32(b) {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if uint32(b) < uint32(aa) {
		goto b
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	if uint32(e) <= uint32(ab) {
		o = b
		p = e
		goto c
	}
b:
	u = base.I64_extend_i32_u(e)
	goto k
C:
	if 129 <= uint32(e) {
		goto b
	}
	o = b
	p = e
	goto c
l:
	m.StepsLeft = c - 1
	ad = Fn2319(m, d, b, u)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		r = b
		s = e
		t = 0
		goto a
	}
	f = ad
	goto m
n:
	z = af
	goto o
q:
	m.StepsLeft = c - 1
	Fn2539(m, d, b)
	a = m.M
	c = m.StepsLeft
	A = 1
	ah = m.G1
	if ah == A {
		r = b
		s = f
		t = A
		goto a
	}
	goto r
s:
	l = b
	goto t
u:
	B = ai
	goto v
w:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	goto x
D:
	m.StepsLeft = c - 1
	Fn2291(m, d, h)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == 1 {
		r = l
		s = f
		t = 2
		goto a
	}
	goto E
y:
	m.StepsLeft = c
	return 0
z:
	C = p
	goto A
B:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	q = i + D<<4
	*(*int32)(unsafe.Add(a, uint32(q+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(q+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = h
	m.StepsLeft = c
	return i
}
func Fn3176(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var R, S, T, c, d, U, w, V, W, g, h, x, i, y, z, A int32
	var B, C, D, E, F, G, p, H, I, J, K, L, j, q, r, X int32
	var k, Y, Z, aa, s, N, l, ab int32
	var n, t, u, o, v, e, O, f, P, Q int64
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+13)))
	if R&528 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	d = c
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto e
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g == 0 {
		e = n
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h <= 0 {
		e = n
		goto b
	}
	x = 0
	if h != 1 {
		goto f
	}
	H = x
	v = n
g:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+H<<4)+20)))
	if I == 0 {
		e = v
		goto b
	}
	J = 63
	K = (I - 1) & 65535
	if uint32(J) <= uint32(K) {
		goto h
	}
	L = K
i:
	e = int64(1)<<(uint(base.I64_extend_i32_u(L))%64) | v
b:
	O = int64(*(*int16)(unsafe.Add(a, uint32(S)+34)))
	if O <= 0 {
		goto a
	}
	j = 0
	f = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 63 <= uint64(f) {
		goto k
	}
	P = int64(1) << (uint(f) % 64)
l:
	if P&e != 0 {
		l = j
		goto c
	}
	if c == 0 {
		l = j
		goto c
	}
	q = j
	r = c
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+20))
	k = *(*int32)(unsafe.Add(a, uint32(X+base.I32_wrap_i64(f)<<4)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Y != 122 {
		goto n
	}
	s = q
o:
	N = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if N != 0 {
		q = s
		r = N
		goto m
	}
	l = s
c:
	Q = f + 1
	if Q != O {
		j = l
		f = Q
		goto j
	}
	if l == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab | 16777216
a:
	m.StepsLeft = b
	return
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&9 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if w != 0 {
		goto p
	}
q:
	W = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if W == 0 {
		d = w
		goto d
	}
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if V != 136 {
		goto a
	}
	goto q
f:
	i = g + 36
	y = x
	t = n
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(i-16))))
	if z != 0 {
		goto s
	}
	u = t
t:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if D != 0 {
		goto u
	}
	o = u
v:
	p = y + 2
	if h&2147483646 != p {
		i = i + 32
		y = p
		t = o
		goto r
	}
	if h&1 == 0 {
		e = o
		goto b
	}
	H = p
	v = o
	goto g
s:
	A = 63
	B = (z - 1) & 65535
	if uint32(A) <= uint32(B) {
		goto w
	}
	C = B
x:
	u = int64(1)<<(uint(base.I64_extend_i32_u(C))%64) | t
	goto t
w:
	C = A
	goto x
u:
	E = 63
	F = (D - 1) & 65535
	if uint32(E) <= uint32(F) {
		goto y
	}
	G = F
z:
	o = int64(1)<<(uint(base.I64_extend_i32_u(G))%64) | u
	goto v
y:
	G = E
	goto z
h:
	L = J
	goto i
k:
	P = int64(-9223372036854775807 - 1)
	goto l
n:
	Z = 122
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aa & -532481
	s = q + 1
	goto o
}
func Fn3534(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aj, ak, al, am, an, g, ao, ap, aq, h, x, n, ar, as, at int32
	var au, av, aw, ax, o, ay, p, y, z, q, d, A, az, aA, aB, B int32
	var r, aC, C, D, aD, aE, E, c, aF, aG, i, F, G, s, H, I int32
	var J, K, L, N, j, O, P, Q, R, S, T, aH, U, f, V, W int32
	var aI, X, aJ, aK, aL, aM, aN, Y, aO, e, aP, aQ, aR, aS, aT, aU int32
	var aV, Z, aW, aX, aY, aa, ab, t, aZ, ac, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, ad, a9, ba, bb, ae, bc, bd, be, bf, af, ag, ah, bg int32
	var bh, bi, bj, bk, bl, k, bm, bn, bo int32
	var bp, u, l, bq, v, ai int64
	w = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	h = l0
	x = l1
	n = l2
	u = 0
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	o = w
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	q = x
	d = n
	A = w
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	r = q
k:
	aC = m.G1
	C = 0
	if base.B2i32(aC == C)|base.B2i32(o == C) != 0 {
		goto l
	}
	E = r
m:
	c = E
n:
	aF = m.G1
	aG = m.G1
	if aG != 0 {
		goto o
	}
	if c == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i == 0 {
		goto a
	}
	if 192 <= uint32(i) {
		goto p
	}
	R = c
	S = i
q:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	U = R
	f = T
	l = base.I64_extend_i32_s(S)
	V = base.B2i32(aH&144 == 0)
r:
	if V != 0 {
		goto s
	}
	W = 1
t:
	if W != 0 {
		goto u
	}
v:
	be = m.G1
	if be == 0 {
		goto w
	}
a:
	m.StepsLeft = b
	return
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ao
	x = aq
	n = ap
	u = bp
	goto e
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ah
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = ai
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	m.StepsLeft = b
	return
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	o = ax
	goto g
h:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	z = 514
	q = y
	d = p
	A = base.B2i32(y&z != z)
	goto i
j:
	if A != 0 {
		goto x
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if aA == 1 {
		aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
		c = aB
		goto n
	}
x:
	B = q & 1
	if B != 0 {
		goto a
	}
	r = B
	goto k
l:
	D = 1
	m.StepsLeft = b - 1
	aD = Fn2311(m, d, D)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == D {
		af = r
		ag = d
		ai = u
		ah = 0
		goto b
	}
	E = aD
	goto m
o:
	U = c
	f = d
	l = u
	V = h
	goto r
p:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))))
	G = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if G <= -65 {
		goto y
	}
	N = c
	j = F
z:
	O = 65533
	if j&-2048 == 55296 {
		goto A
	}
	P = j
B:
	if uint32(j) < 128 {
		goto C
	}
	Q = P
D:
	R = N
	S = Q
	goto q
y:
	s = c + 2
	H = G
	I = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = H&63 | I<<6
	K = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	L = s + 1
	if K < -64 {
		s = L
		H = K
		I = J
		goto E
	}
	N = L
	j = J
	goto z
A:
	P = O
	goto B
C:
	Q = O
	goto D
s:
	W = aF
	goto t
u:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(o == 1) != 0 {
		goto F
	}
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
	goto v
F:
	X = 0
	aJ = m.G1
	if aJ == 2 {
		goto I
	}
	e = f
	v = l
J:
	aP = m.G1
	if aP == 2 {
		goto K
	}
	Z = X
L:
	aW = m.G1
	aX = m.G1
	if aX != 0 {
		goto M
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	aa = base.B2i32(aY&144 == 0)
N:
	if aa != 0 {
		goto O
	}
	ab = 1
P:
	t = 0
	aZ = m.G1
	if base.B2i32(aZ == t)|base.B2i32(Z == t) != 0 {
		goto Q
	}
	ac = t
R:
	if ac != 0 {
		goto S
	}
T:
	a1 = m.G1
	if a1 == 0 {
		goto U
	}
c:
	ae = 1
	bc = m.G1
	if bc == ae {
		af = U
		ag = f
		ai = l
		ah = ae
		goto b
	}
	goto G
I:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	bq = *(*int64)(unsafe.Add(a, uint32(Y)+4))
	e = aO
	v = bq
	goto J
V:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = e
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = v
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	goto c
K:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	Z = aV
	goto L
M:
	aa = X
	goto N
O:
	ab = aW
	goto P
Q:
	ac = ab
	goto R
S:
	m.StepsLeft = b - 1
	Fn2367(m, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto V
	}
	goto T
U:
	a2 = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(a2)
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	goto c
H:
	m.StepsLeft = b
	return
w:
	bf = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bf)
	*(*int64)(unsafe.Add(a, uint32(f))) = l
	goto a
}
func Fn3663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, as, at, au, av, aw, B, ax, ay, az, p, O, P, aA, aB, aC int32
	var aD, aE, aF, aG, Q, aH, R, aI, C, l, aJ, S, aK, T, q, aL int32
	var aM, aN, aO, aP, r, aQ, aR, aS, aT, s, e, U, V, aU, aV, aW int32
	var aX, aY, aZ, a0, D, a1, a2, t, b, a3, a4, u, a5, W, a6, X int32
	var a7, a8, a9, ba, bb, Y, E, bc, bd, n, be, Z, bf, bg, aa, bh int32
	var ab, bi, bj, ac, bk, ad, ae, F, bl, bm, bn, bo, af, ag, ah, bp int32
	var bq, br, bs, bt, bu, v, bv, bw, bx, w, by, G, bz, ai, bA, bB int32
	var aj, f, bC, ak, H, I, J, al, g, x, j, o, h, am, y, d int32
	var i, k, K, z, an, ao, bD, bE, bF, bG, bH, bI, bJ, bK, L, bL int32
	var bM, bN int32
	var N, ap, aq, ar int64
	A = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	p = l0
	O = l1
	P = l2
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	Q = A
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	C = O
	l = P
l:
	aJ = m.G1
	if l != 0 {
		goto m
	}
	S = 1
n:
	if S != 0 {
		goto o
	}
	ai = l
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	aj = ai
r:
	f = aj
s:
	bC = m.G1
	if f != 0 {
		goto t
	}
	ak = 1
u:
	if ak == 0 {
		goto v
	}
w:
	m.StepsLeft = c
	return
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+4))
	az = *(*int32)(unsafe.Add(a, uint32(B)+8))
	p = ax
	O = ay
	P = az
	goto h
x:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = l
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	m.StepsLeft = c
	return
i:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	Q = aG
	goto j
k:
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(R)+16)))
	C = R
	l = base.B2i32(aI < 0)
	goto l
m:
	S = aJ
	goto n
o:
	aK = m.G1
	T = 0
	if base.B2i32(aK == T)|base.B2i32(Q == T) != 0 {
		goto y
	}
	G = l
z:
	bz = m.G1
	if bz == 0 {
		f = G
		goto s
	}
	ai = G
	goto p
y:
	q = 0
	aL = m.G1
	if aL == 2 {
		goto A
	}
	s = p
	e = q
	U = q
	V = q
B:
	aU = m.G1
	if aU == 2 {
		goto C
	}
	D = q
D:
	a1 = m.G1
	if a1 == 0 {
		goto E
	}
	t = U
	b = V
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	u = s
H:
	a5 = m.G1
	if u != 0 {
		goto I
	}
	W = 1
J:
	if W != 0 {
		goto K
	}
L:
	a9 = m.G1
	if a9 == 0 {
		goto M
	}
d:
	bb = m.G1
	if bb == 0 {
		goto N
	}
	E = u
O:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	n = t
Q:
	be = m.G1
	if n != 0 {
		goto R
	}
	Z = 1
S:
	if Z != 0 {
		goto T
	}
	ac = n
U:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	ae = ac
W:
	F = ae
X:
	bl = m.G1
	if bl == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	by = m.G1
	if by == 1 {
		goto x
	}
	G = w
	goto z
A:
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
	s = aQ
	e = aR
	U = aT
	V = aS
	goto B
e:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ah
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ag
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	w = 0
	goto a
C:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	D = a0
	goto D
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(0 < e)
	b = a2
	goto F
G:
	if t != 0 {
		E = s
		goto O
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	u = base.B2i32(a4&144 == 0)
	goto H
I:
	W = a5
	goto J
K:
	a6 = m.G1
	X = 0
	if base.B2i32(a6 == X)|base.B2i32(D == X) != 0 {
		goto Z
	}
aa:
	a8 = m.G1
	if a8 == 0 {
		goto d
	}
	goto L
Z:
	m.StepsLeft = c - 1
	Fn2367(m, b)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		af = u
		ag = t
		ah = 0
		goto e
	}
	goto aa
M:
	ba = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ba)
	goto d
N:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	w = Y
	goto a
P:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = base.B2i32(e <= bd)
	goto Q
R:
	Z = be
	goto S
T:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(D == 1) != 0 {
		goto ab
	}
	ab = n
ac:
	bi = m.G1
	if bi == 0 {
		goto ad
	}
	ac = ab
	goto U
ab:
	m.StepsLeft = c - 1
	bg = Fn2363(m, b, e, 0)
	a = m.M
	c = m.StepsLeft
	aa = 1
	bh = m.G1
	if bh == aa {
		af = E
		ag = n
		ah = aa
		goto e
	}
	ab = bg
	goto ac
ad:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = bj
	goto X
V:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = ad
	goto W
Y:
	bm = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	if F == 0 {
		goto ae
	}
	if e != 0 {
		goto af
	}
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = bo
	goto a
ae:
	w = 0
	goto a
af:
	base.MemoryFill(m, F, int32(0), e)
	goto ag
q:
	bB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aj = bB
	goto r
t:
	ak = bC
	goto u
v:
	N = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if uint64(N) < 2 {
		goto f
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = I + H
	al = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if al == 44 {
		an = H
		aq = 1
		goto ah
	}
	g = H
	x = 0
	j = al
	o = A
	h = A
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j != 92 {
		goto ai
	}
	y = g + 1
	d = x
	i = h
c:
	k = y + 1
	ap = base.I64_extend_i32_u(k)
	if uint64(N) <= uint64(ap) {
		goto f
	}
	K = base.B2i32(d != 0)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k+I))))
	if z != 44 {
		g = k
		x = d
		j = z
		o = K
		h = i
		goto b
	}
	if d != 0 {
		g = k
		x = d
		j = z
		o = K
		h = i
		goto b
	}
	if i != 0 {
		g = k
		x = d
		j = z
		o = K
		h = i
		goto b
	}
	an = k
	aq = ap
ah:
	ar = N - aq
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ar
	ao = base.I32_wrap_i64(ar) - 1
	if ao != 0 {
		goto aj
	}
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(I+bD))) = uint8(bE)
	goto w
f:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 1
	m.StepsLeft = c
	return
al:
	if o != 0 {
		y = g
		d = 1
		i = h
		goto c
	}
	am = j & 223
	y = g
	d = 0
	i = h + base.B2i32(am == 91) - base.B2i32(am == 93)
	goto c
ai:
	if j != 34 {
		goto al
	}
	y = g
	d = (o ^ -1) & 1
	i = h
	goto c
aj:
	base.MemoryCopy(m, J, an+J, ao)
	goto ak
}
func Fn3898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, L, N, O, P, Q, h, R, S, T, U, j, f, c, r, V int32
	var W, X, Y, Z, aa, ab, s, ac, t, ad, k, d, ae, u, v, af int32
	var ag, l, ah, ai, g, w, x, e, y, n, z, o, A, B, aj, C int32
	var ak, al, am, an, ao, ap, i, aq, ar, as int32
	var D, E, at, F, au, G, av, H, aw, p, I, J, ax, K, ay int64
	q = 0
	D = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	j = l0
	f = l1
	c = l2
	r = q
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	s = q
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	k = j
	d = r
g:
	ae = m.G1
	u = 0
	if base.B2i32(ae == u)|base.B2i32(s == u) != 0 {
		goto h
	}
	l = k
i:
	ah = m.G1
	if ah == 0 {
		goto j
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
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = R
	f = U
	c = S
	r = T
	goto c
k:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = v
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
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
	s = ab
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+20))
	k = t
	d = ad
	goto g
h:
	v = 0
	m.StepsLeft = b - 1
	af = Fn3754(m, d, v)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto k
	}
	l = af
	goto i
j:
	if l != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if f < 0 {
		goto m
	}
	if g <= f {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ay = *(*int64)(unsafe.Add(a, uint32(aj+f<<3)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
a:
	C = 0
o:
	m.StepsLeft = b
	return C
l:
	C = l
	goto o
m:
	if g <= 0 {
		goto a
	}
	w = g & 3
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(g) < 4 {
		goto p
	}
	e = x
	y = 0
	E = D
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	F = at + E
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	au = *(*int64)(unsafe.Add(a, uint32(e+8)))
	G = au + F
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	av = *(*int64)(unsafe.Add(a, uint32(e+16)))
	H = av + G
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	aw = *(*int64)(unsafe.Add(a, uint32(e+24)))
	p = aw + H
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	n = y + 4
	if g&2147483644 != n {
		e = e + 32
		y = n
		E = p
		goto q
	}
	if w == 0 {
		goto a
	}
	z = n
	I = p
r:
	o = x + z<<3
	A = w
	J = I
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int64)(unsafe.Add(a, uint32(o)))
	K = ax + J
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	B = A - 1
	if B != 0 {
		o = o + 8
		A = B
		J = K
		goto s
	}
	goto a
p:
	z = 0
	I = D
	goto r
n:
	m.StepsLeft = b
	return 25
}
func Fn3920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa, f int32
	var g, l, n, A, B, C, D, ab, ac, ad, ae, af, ag, ah, s, ai int32
	var aj, E, t, u, o, j, ak, al, k, am, p, an, ao, ap, F, aq int32
	var h, v, w, ar, G, H, as, at, q, au, av, x, r, y, aw, ax int32
	var I, ay, z, az, aA, aB, e, aC, J, K, L, N, aD, aE, aF, aG int32
	var aH, aI, d, aJ, aK, aL int32
	i = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	f = l0
	g = l1
	l = l2
	n = l3
	A = i
	B = i
	C = i
	D = i
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	s = i
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	u = A
	o = B
	j = C
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	h = u
	v = o
	w = D
j:
	ar = m.G1
	G = 0
	if base.B2i32(ar == G)|base.B2i32(s == G) != 0 {
		goto k
	}
	q = v
l:
	au = m.G1
	if au == 0 {
		goto m
	}
	x = f
	r = q
	y = w
n:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(s == 1) != 0 {
		goto o
	}
	z = r
p:
	az = m.G1
	if az == 0 {
		goto q
	}
r:
	e = z
a:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 32
	S = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = T
	g = aa
	l = U
	n = V
	A = W
	B = X
	C = Y
	D = Z
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = N
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 32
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
	s = ah
	goto f
g:
	aj = m.G0
	E = aj - 16
	m.G0 = E
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	u = base.B2i32(g < t)
	o = 25
	j = E
	goto h
i:
	if u != 0 {
		e = o
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if am <= g {
		e = o
		goto a
	}
	p = 0
	an = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+g))))
	if ao != 0 {
		e = p
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if ap&-3 == 1 {
		e = p
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+64))
	aq = base.B2i32(F == 0)
	if F == 0 {
		e = p
		goto a
	}
	h = k
	v = p
	w = aq
	goto j
k:
	H = 0
	m.StepsLeft = b - 1
	as = Fn3739(m, f, H)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		J = f
		K = v
		L = w
		N = H
		goto b
	}
	q = as
	goto l
m:
	if q != 0 {
		e = q
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+48))
	x = av
	r = j + 12
	y = j + 8
	goto n
o:
	m.StepsLeft = b - 1
	ax = Fn3740(m, h, x, g, r, y)
	a = m.M
	b = m.StepsLeft
	I = 1
	ay = m.G1
	if ay == I {
		J = x
		K = r
		L = y
		N = I
		goto b
	}
	z = ax
	goto p
q:
	if z == 0 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(h)+100)) = 0
	goto r
t:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+100))
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+104))
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	goto u
s:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
}
func Fn3932(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, B, C, w, h, D, E, F, G, H, i, e, f, I, J, x int32
	var j, K, L, N, O, P, d, k, Q, R, y, l, S, T, U, V int32
	var W, g, X, Y, z, n, Z, aa, ab, ac int32
	var ad, ae, o, af, ag, p, ah, ai, q, aj, A, ak, r int64
	var s, t, u, v float64
	_, _, _, _ = G, O, V, ac
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if c&36 != 0 {
		goto h
	}
	if c&8 != 0 {
		goto i
	}
	if c&18 == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		e = c
		f = c
		goto b
	}
	C = m.G0
	w = 16
	h = C - w
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	m.StepsLeft = b - 1
	G = Fn2511(m, D, h+8, E, F)
	a = m.M
	b = m.StepsLeft
	ae = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + w
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	o = ae
	i = H
d:
	if o < 0 {
		d = i
		goto a
	}
	e = i & 65535
	f = i
b:
	if e&36 != 0 {
		goto k
	}
	if e&8 != 0 {
		goto l
	}
	if e&18 == 0 {
		d = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I == 0 {
		d = f
		goto a
	}
	J = m.G0
	x = 16
	j = J - x
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	m.StepsLeft = b - 1
	O = Fn2511(m, K, j+8, L, N)
	a = m.M
	b = m.StepsLeft
	ag = *(*int64)(unsafe.Add(a, uint32(j)+8))
	m.G0 = j + x
	p = ag
e:
	if 2147483646 < p {
		goto m
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	d = P
a:
	if d&36 != 0 {
		goto n
	}
	k = d & 65535
	if k&8 != 0 {
		goto o
	}
	if k&18 == 0 {
		g = k
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q == 0 {
		g = k
		goto c
	}
	R = m.G0
	y = 16
	l = R - y
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	m.StepsLeft = b - 1
	V = Fn2511(m, S, l+8, T, U)
	a = m.M
	b = m.StepsLeft
	ai = *(*int64)(unsafe.Add(a, uint32(l)+8))
	m.G0 = l + y
	q = ai
f:
	if q < 0 {
		goto p
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	g = W
c:
	if g&36 != 0 {
		goto q
	}
	if g&8 != 0 {
		goto r
	}
	A = 0
	if g&18 == 0 {
		r = A
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X == 0 {
		r = A
		goto g
	}
	Y = m.G0
	z = 16
	n = Y - z
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	m.StepsLeft = b - 1
	ac = Fn2511(m, Z, n+8, aa, ab)
	a = m.M
	b = m.StepsLeft
	ak = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + z
	r = ak
g:
	m.StepsLeft = b
	return base.I32_wrap_i64(r)
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	o = ad
	i = c
	goto d
i:
	s = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(s, float64(-9.223372036854775e+18)) != 0 {
		goto s
	}
	if base.F64_gt(s, float64(9.223372036854775e+18)) != 0 {
		goto t
	}
	o = base.I64_trunc_sat_f64_s(s)
	i = c
	goto d
s:
	d = c
	goto a
t:
	e = c
	f = c
	goto b
j:
	e = c
	f = c
	goto b
k:
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	p = af
	goto e
l:
	t = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(t, float64(-9.223372036854775e+18)) != 0 {
		d = f
		goto a
	}
	if base.F64_gt(t, float64(9.223372036854775e+18)) == 0 {
		p = base.I64_trunc_sat_f64_s(t)
		goto e
	}
	m.StepsLeft = b
	return 2147483647
m:
	m.StepsLeft = b
	return 2147483647
n:
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	q = ah
	goto f
o:
	u = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(u, float64(-9.223372036854775e+18)) != 0 {
		goto u
	}
	if base.F64_gt(u, float64(9.223372036854775e+18)) != 0 {
		g = k
		goto c
	}
	q = base.I64_trunc_sat_f64_s(u)
	goto f
u:
	m.StepsLeft = b
	return -1
p:
	m.StepsLeft = b
	return -1
q:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return base.I32_wrap_i64(aj)
r:
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(v, float64(-9.223372036854775e+18)) != 0 {
		goto v
	}
	if base.F64_gt(v, float64(9.223372036854775e+18)) != 0 {
		goto w
	}
	m.StepsLeft = b
	return base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
v:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b
	return -1
}
func Fn4063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, k, l, e, x int32
	var K, ak, al, am, an, ao, ap, aq, f, ar, g, as, L, h, n, at int32
	var au, N, av, aw, O, c, ax, P, ay, i, y, az, Q, o, p, q int32
	var aA, aB, R, aC, z, aD, r, A, B, aE, S, aF, aG, aH, aI, aJ int32
	var C, aK, aL, aM, s, D, E, aN, aO, aP, aQ, aR, aS, aT, F, aU int32
	var T, aV, aW, G, aX, U, aY, aZ, V, W, a0, a1, a2, a3, a4, a5 int32
	var H, a6, a7, a8, a9, ba, X, Y, Z, bb, bc, I, bd, be, bf, t int32
	var u, v, w, bg, bh, bi, bj, bk, bl, j, bm, bn, bo int32
	J = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	k = l0
	l = l1
	e = l2
	x = l3
	K = J
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	f = J
f:
	ar = m.G1
	if ar != 0 {
		goto g
	}
	g = base.B2i32(2 <= uint32(k))
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	h = k
	n = l
j:
	at = m.G1
	if at|n == 0 {
		c = h >> 1
		goto k
	}
	au = m.G1
	N = 0
	if base.B2i32(au == N)|base.B2i32(f == N) != 0 {
		goto l
	}
	O = g
m:
	c = O
k:
	ax = m.G1
	if ax == 0 {
		goto n
	}
	o = h
	p = n
	q = c
o:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	z = o
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	r = z
	A = p
	B = q
s:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	X = r
	Y = A
	Z = B
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	I = X
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = af
	l = aj
	e = ag
	x = ah
	K = ai
	goto d
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = w
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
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
	f = aq
	goto f
g:
	g = K
	goto h
i:
	if g != 0 {
		r = k
		A = l
		B = g
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	h = L
	n = base.B2i32(L&1 == 0)
	goto j
l:
	m.StepsLeft = b - 1
	av = Fn7484(m, h)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		t = h
		u = n
		v = g
		w = 0
		goto a
	}
	O = av
	goto m
n:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P&8192 != 0 {
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+12)))
	i = ay
D:
	if c <= i {
		goto E
	}
	y = i
F:
	az = *(*int32)(unsafe.Add(a, _consts[23]))
	if x != 0 {
		goto G
	}
	Q = 0
H:
	o = Q
	p = y
	q = az
	goto o
C:
	i = int32(uint32(P)>>15) & 127
	goto D
E:
	if c < 0 {
		X = i
		Y = c
		Z = c
		goto w
	}
	y = c
	goto F
G:
	Q = i - y
	goto H
p:
	m.StepsLeft = b - 1
	aB = Fn4058(m, e, q, o, p)
	a = m.M
	b = m.StepsLeft
	R = 1
	aC = m.G1
	if aC == R {
		t = o
		u = p
		v = q
		w = R
		goto a
	}
	z = aB
	goto q
r:
	m.StepsLeft = b
	return z
t:
	S = 0
	aF = m.G1
	if aF == 2 {
		goto I
	}
	s = r
	D = S
	E = 1
J:
	aN = m.G1
	if aN == 2 {
		goto K
	}
	F = S
L:
	aU = m.G1
	T = 0
	if base.B2i32(aU == T)|base.B2i32(F == T) != 0 {
		goto M
	}
	G = s
N:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(F == 1) != 0 {
		goto O
	}
P:
	aZ = m.G1
	if aZ == 0 {
		goto Q
	}
R:
	a9 = m.G1
	if a9 == 1 {
		t = r
		u = A
		v = B
		w = 2
		goto a
	}
	goto u
I:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	s = aK
	D = aL
	E = aM
	goto J
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = W
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(H))) = V
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = E
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	goto R
K:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	F = aT
	goto L
M:
	m.StepsLeft = b - 1
	aV = Fn10881(m, s, D, E)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		V = s
		W = 0
		goto b
	}
	G = aV
	goto N
O:
	m.StepsLeft = b - 1
	Fn5273(m, G)
	a = m.M
	b = m.StepsLeft
	U = 1
	aY = m.G1
	if aY == U {
		V = G
		W = U
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	I = bc
	goto y
z:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25254783, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		t = I
		u = Y
		v = Z
		w = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4098(m *base.Module, l0 int32, l1 int32) int32 {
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
	ai = Fn7699(m, i, 7, 25170190, 3361)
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
	Fn4099(m, d, t, 0, v, u, s)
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
func Fn4149(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, av, aw, ax, ay, az, B, aA, aB, aC, j, W, X, aD, aE, aF int32
	var aG, aH, aI, aJ, d, aK, aL, C, Y, aM, D, Z, aN, aO, r, e int32
	var aP, aQ, E, aa, aR, ab, aS, aT, s, aU, ac, k, aV, ad, t, aW int32
	var aX, aY, aZ, a0, f, a1, a2, a3, a4, a5, a6, u, F, G, H, I int32
	var ae, a7, a8, a9, ba, bb, bc, bd, af, be, bf, J, bg, ag, bh, bi int32
	var ah, bj, bk, bl, bm, bn, bo, bp, g, bq, br, bs, ai, bt, K, bu int32
	var c, v, bv, L, l, bw, aj, bx, ak, by, bz, bA, bB, al, w, x int32
	var bC, N, bD, bE, bF, bG, bH, h, bI, bJ, bK, bL, bM, bN, O, P int32
	var Q, y, am, an, bO, bP, bQ, bR, bS, bT, bU, ao, bV, bW, R, ap int32
	var S, T, bX, aq, bY, bZ, ar, b0, b1, b2, b3, b4, b5, b6, i, b7 int32
	var b8, b9, as, ca, at, U, au, cb, n, z, cc, cd, ce, o, p, q int32
	var cf, cg, ch, ci, cj, ck, V, cl, cm, cn int32
	A = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	j = l0
	W = A
	X = A
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	d = A
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	r = W
	e = X
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	k = r
l:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(d == ad) != 0 {
		goto m
	}
	K = j
n:
	bu = m.G1
	if bu == 0 {
		U = K
		au = k
		goto o
	}
	c = K
	v = k
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	l = v
r:
	bw = m.G1
	if l != 0 {
		goto s
	}
	aj = 1
t:
	if aj != 0 {
		goto u
	}
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	w = c
	x = l
z:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	at = w
B:
	U = at
	au = x
o:
	cb = m.G1
	if cb == 0 {
		goto C
	}
	n = U
	z = au
b:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
E:
	ce = m.G1
	if ce == 0 {
		goto F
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
	B = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	aB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = aA
	W = aC
	X = aB
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(V))) = o
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = e
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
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
	d = aJ
	goto h
i:
	aL = m.G0
	C = 16
	Y = aL - C
	m.G0 = Y
	aM = m.G0
	D = aM - C
	m.G0 = D
	m.StepsLeft = b - 1
	Z = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	aN = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aO = Fn10862(m, aN)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + C
	r = base.B2i32(aO != 0)
	e = Y
	goto j
k:
	if r != 0 {
		c = j
		v = r
		goto p
	}
	aQ = m.G0
	E = aQ - 16
	m.G0 = E
	m.StepsLeft = b - 1
	aa = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aa
	aR = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn10886(m, aR)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto G
	}
	s = 0
H:
	m.G0 = E + 16
	if s&1 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	aU = Fn10035(m, s)
	a = m.M
	b = m.StepsLeft
	ac = aU
J:
	k = ac
	goto l
G:
	aS = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	s = aT
	goto H
I:
	ac = s<<8 | 14
	goto J
m:
	t = 0
	aW = m.G1
	if aW == 2 {
		goto K
	}
	u = j
	F = k
	G = t
	H = t
	I = 1948
	ae = t
L:
	a7 = m.G1
	if a7 == 2 {
		goto M
	}
	af = t
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	J = ae
P:
	bg = m.G1
	ag = 0
	if base.B2i32(bg == ag)|base.B2i32(af == ag) != 0 {
		goto Q
	}
	ah = u
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bt = m.G1
	if bt == 1 {
		o = j
		p = k
		q = 0
		goto a
	}
	K = ai
	goto n
K:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = a1
	F = a2
	G = a3
	H = a4
	I = a5
	ae = a6
	goto L
T:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = J
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
	ai = 0
	goto c
M:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	af = bd
	goto N
O:
	m.StepsLeft = b - 1
	bf = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	J = bf
	goto P
Q:
	m.StepsLeft = b - 1
	bh = Fn4933(m, u, F, G, H, I, J)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto T
	}
	ah = bh
	goto R
S:
	ai = ah
	goto c
q:
	if c == 0 {
		n = c
		z = v
		goto b
	}
	if c&3 != 0 {
		n = c
		z = v
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&2048 != 0 {
		n = c
		z = L
		goto b
	}
	l = base.B2i32(L&16415 != 16389)
	goto r
s:
	aj = bw
	goto t
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(d == 1) != 0 {
		goto U
	}
V:
	goto v
U:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	ak = 1
	by = m.G1
	if by == ak {
		o = c
		p = l
		q = ak
		goto a
	}
	goto V
w:
	m.StepsLeft = b - 1
	Fn4019(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		o = c
		p = l
		q = 2
		goto a
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	al = e + 4
	w = al
	x = al
	goto z
A:
	N = 0
	bD = m.G1
	if bD == 2 {
		goto W
	}
	O = 2057
	P = w
	Q = 2058
	y = x
	am = N
	an = N
X:
	bO = m.G1
	if bO == 2 {
		goto Y
	}
	ao = N
Z:
	bV = m.G1
	if bV == 0 {
		goto aa
	}
	S = am
	T = an
ab:
	bX = m.G1
	aq = 0
	if base.B2i32(bX == aq)|base.B2i32(ao == aq) != 0 {
		goto ac
	}
	ar = y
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
		o = w
		p = x
		q = 3
		goto a
	}
	at = as
	goto B
W:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	O = bI
	P = bJ
	Q = bK
	y = bL
	am = bN
	an = bM
	goto X
af:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 24
	as = 0
	goto d
Y:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ao = bU
	goto Z
aa:
	bW = m.G0
	R = bW - 16
	m.G0 = R
	m.StepsLeft = b - 1
	ap = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ap
	S = ap
	T = R
	goto ab
ac:
	m.StepsLeft = b - 1
	bY = Fn5316(m, S, O, P, Q, y)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto af
	}
	ar = bY
	goto ad
ae:
	m.G0 = T + 16
	as = ar
	goto d
C:
	m.G0 = e + 16
	m.StepsLeft = b
	return U
D:
	m.StepsLeft = b - 1
	Fn5243(m, n)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		o = n
		p = z
		q = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4153(m *base.Module, l0 int32) int32 {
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
	m.StepsLeft = b - 1
	ag = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ag
	aV = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	aW = Fn10862(m, aV)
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
	m.StepsLeft = b - 1
	ah = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ah
	aZ = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	m.StepsLeft = b - 1
	ai = Fn10886(m, aZ)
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
	a2 = Fn10035(m, q)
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
	O = 1948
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
	bn = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	P = bn
	goto N
O:
	m.StepsLeft = b - 1
	bp = Fn4933(m, t, K, L, N, O, P)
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
	Fn9598(m, c)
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
	V = 2059
	W = x
	X = 2058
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
	m.StepsLeft = b - 1
	ay = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ay
	aa = ay
	ab = Z
	goto Z
aa:
	m.StepsLeft = b - 1
	b4 = Fn5316(m, aa, V, W, X, Y)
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
	Fn5243(m, l)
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
func Fn4252(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, P, Q, R, S, T, h, U, V, W, X, b, u, v, w, Y int32
	var Z, aa, ab, ac, ad, ae, n, af, o, ag, x, y, f, ah, i, j int32
	var d, ai, z, aj, ak, e, al, am, an, p, ao, ap, q, A, B, C int32
	var aq, D, ar, as, at, au, av, E, aw, ax, r, F, ay, az, aA, aB int32
	var aC, aD, aE, G, aF, aG, k, aH, s, t, aI, H, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, I, aR, aS, aT, J, aU, aV, K, L, N, O, aW int32
	var aX, aY, aZ, a0, a1, l, a2, a3, a4 int32
	g = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	b = l0
	u = g
	v = g
	w = g
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	n = g
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	i = u
	j = v
	d = w
j:
	ai = m.G1
	z = 0
	if base.B2i32(ai == z)|base.B2i32(n == z) != 0 {
		goto k
	}
	e = j
l:
	al = m.G1
	if al == 0 {
		goto m
	}
	B = b
	C = i
n:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = U
	u = X
	v = W
	w = V
	goto f
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = O
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	n = ae
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&16384 == 0 {
		goto r
	}
	x = int32(uint32(o)>>15) & 511
s:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	f = b + 4
a:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	i = ah
	j = int32(uint32(o)>>13) & 1
	d = x
	goto j
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	x = ag
	goto s
c:
	switch b {
	case 0:
		f = 28518452
		goto a
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	if b&1 != 0 {
		goto v
	}
	y = 28520028
w:
	f = y
	goto a
u:
	f = 28518448
	goto a
t:
	f = 28518444
	goto a
v:
	y = 28518380
	goto w
k:
	m.StepsLeft = c - 1
	aj = Fn4236(m, i, d, j)
	a = m.M
	c = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		K = b
		L = i
		N = j
		O = 0
		goto b
	}
	e = aj
	goto l
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if am&64 != 0 {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+16)))
	p = an
y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ao&64 != 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+16)))
	q = ap
A:
	if uint32(d) < 1073741824 {
		goto B
	}
	B = q
	C = p
	goto n
x:
	p = e + 12
	goto y
z:
	q = b + 12
	goto A
B:
	if d == 0 {
		goto d
	}
	A = d << 2
	if A == 0 {
		goto d
	}
	base.MemoryCopy(m, p, q, A)
d:
	m.StepsLeft = c
	return e
o:
	D = 0
	ar = m.G1
	if ar == 2 {
		goto C
	}
	r = 4
	F = D
D:
	ay = m.G1
	if ay == 2 {
		goto E
	}
	G = D
F:
	aF = m.G1
	if aF == 0 {
		goto G
	}
	s = r
	t = F
H:
	aI = m.G1
	H = 0
	if base.B2i32(aI == H)|base.B2i32(G == H) != 0 {
		goto I
	}
J:
	aK = m.G1
	if aK == 0 {
		goto K
	}
L:
	J = 1
	aU = m.G1
	if aU == J {
		K = B
		L = C
		N = e
		O = J
		goto b
	}
	goto p
C:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 8
	av = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)+4))
	r = aw
	F = ax
	goto D
M:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = t
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	goto L
E:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto F
G:
	aG = m.G0
	k = aG - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	s = aH
	t = k
	goto H
I:
	m.StepsLeft = c - 1
	Fn5099(m, s, 25350631, t)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bg = Fn7699(m, d, 5, 25251021, 3377)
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
	bP = Fn4623(m, u)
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
		bV = *(*int32)(unsafe.Add(a, _consts[24]))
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
	x = Fn4630(m, j)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if bT != 1 {
		z = x
		goto f
	}
	m.StepsLeft = b - 1
	bU = Fn4620(m, x)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		z = x
		goto f
	}
	goto ap
ag:
	m.StepsLeft = b - 1
	Fn5099(m, y, 25187130, 0)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[25]))
	R = b1
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5099(m, R, 25206289, i)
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
	ck = Fn4270(m, B, A, C, 0, f, 7)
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
	cG = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = cG
	ab = Z
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5099(m, aa, 25385676, ab)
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
func Fn4297(m *base.Module, l0 int32, l1 int32) int32 {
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
	P = O
	Q = O
	A = z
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
	b = P
	h = A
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
	P = aH
	Q = aI
	A = ab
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
	b = x
	h = B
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
	ao = Fn4294(m, y)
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
	ar = Fn4255(m, n)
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
	au = Fn4298(m, g, o)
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
func Fn4336(m *base.Module, l0 int32, l1 int32) int32 {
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
	at = Fn4337(m, d, P, c)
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
	aw = Fn4255(m, u)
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
	aA = Fn7704(m, c)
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
	aF = Fn4330(m, v, z, y, x)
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
	aI = Fn4255(m, A)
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
func Fn4416(m *base.Module, l0 int32) int32 {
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
	var A, bj, bk, Y, Z, aa, ab, ac, bl, bm, bn, bo, bp, bq, h, br int32
	var bs, bt int32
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
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ac
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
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
	aQ = *(*int32)(unsafe.Add(a, _consts[26]))
	k = aQ
	l = K
	goto L
M:
	if k == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, _consts[27]))
	if aS == 0 {
		w = k
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	n = L
	goto N
S:
	w = 28502544
	goto d
O:
	m.StepsLeft = b - 1
	aU = Fn11228(m, n)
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
	be = Fn9464(m, y, o, z)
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
	bk = *(*int32)(unsafe.Add(a, uint32(A+4)))
	m.G0 = i + 16
	m.StepsLeft = b
	return bk
}
func Fn4552(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, aX, aY, aZ, a0, a1, am, a2, a3, c, an, a4, a5, a6, a7, a8 int32
	var a9, ba, i, bb, O, bc, bd, ao, ap, aq, P, be, ar, as, bf, bg int32
	var bh, bi, bj, bk, bl, d, bm, bn, bo, bp, bq, br, bs, Q, bt, at int32
	var bu, au, R, S, bv, T, bw, av, bx, by, v, bz, U, bA, aw, j int32
	var bB, bC, ax, bD, ay, bE, az, aA, bF, bG, bH, bI, bJ, aB, bK, bL int32
	var bM, bN, bO, k, bP, V, bQ, f, aC, bR, bS, l, bT, bU, bV, aD int32
	var bW, W, bX, w, bY, aE, bZ, b0, b1, b2, b3, b4, b5, e, b6, b7 int32
	var b8, b9, ca, cb, cc, X, cd, aF, ce, aG, Y, Z, cf, aa, cg, aH int32
	var ch, ci, x, cj, ab, ck, aI, n, cl, cm, aJ, cn, aK, co, aL, aM int32
	var cp, cq, cr, cs, ct, aN, cu, cv, cw, cx, cy, o, cz, ac, cA, y int32
	var cB, cC, cD, z, A, cE, cF, cG, cH, cI, cJ, B, cK, cL, q, ad int32
	var cM, cN, cO, cP, cQ, cR, cS, r, cT, aO, cU, cV, aP, cW, cX, C int32
	var cY, aQ, cZ, ae, c0, c1, c2, af, c3, D, c4, c5, c6, c7, aR, c8 int32
	var E, F, c9, da, db, dc, dd, de, G, df, dg, dh, ag, di, ah, dj int32
	var p, H, dk, dl, ai, dm, aS, dn, do, aT, dp, s, t, u, dq, dr int32
	var ds, dt, du, dv, aU, dw, dx, dy int32
	var dz, dA, aV, dB, dC, I, aj, dD, g, dE, h, aW, J, K, dF, ak float64
	var L, N float64
	al = 0
	aX = m.G1
	if aX == 2 {
		goto n
	}
	c = l0
	an = al
o:
	a4 = m.G1
	if a4 == 2 {
		goto p
	}
	i = al
q:
	bb = m.G1
	if bb != 0 {
		goto r
	}
	O = c & 1
s:
	bc = m.G1
	if O|bc == 0 {
		goto t
	}
	P = O
u:
	be = m.G1
	ar = 0
	if base.B2i32(be == ar)|base.B2i32(i == ar) != 0 {
		goto v
	}
	V = c
w:
	bQ = m.G1
	if bQ == 0 {
		goto x
	}
	f = V
	aC = P
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	l = aC
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
C:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	W = f
E:
	bX = m.G1
	if bX == 0 {
		goto F
	}
	w = W
G:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	ac = w
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	y = ac
K:
	cB = m.G1
	if cB == 0 {
		goto L
	}
	z = y
	A = l
M:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	ah = z
O:
	dj = m.G1
	if dj == 0 {
		goto P
	}
	p = ah
	H = A
g:
	dk = m.G1
	if dk == 0 {
		goto Q
	}
	ai = H
R:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 4) != 0 {
		goto S
	}
	aT = p
T:
	dp = m.G1
	if dp == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c = a2
	an = a3
	goto o
c:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = u
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = s
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = t
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 8
	m.StepsLeft = b
	return 0
p:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = ba
	goto q
r:
	O = an
	goto s
t:
	bd = base.B2i32(c == 0)
	if c == 0 {
		p = c
		H = bd
		goto g
	}
	ao = c & 2
	if ao != 0 {
		p = c
		H = ao
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = base.B2i32(ap&31 != 10)
	if ap&31 != 10 {
		f = c
		aC = aq
		goto y
	}
	P = aq
	goto u
v:
	as = 0
	bf = m.G1
	if bf == 2 {
		goto V
	}
	d = c
W:
	bm = m.G1
	if bm == 2 {
		goto X
	}
	Q = as
Y:
	bt = m.G1
	if bt != 0 {
		goto Z
	}
	at = d & 1
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
ac:
	bw = m.G1
	av = 0
	if base.B2i32(bw == av)|base.B2i32(Q == av) != 0 {
		goto ad
	}
	v = d
ae:
	bz = m.G1
	if bz == 0 {
		goto af
	}
	U = v
ag:
	bA = m.G1
	if bA == 0 {
		goto ah
	}
	j = U
d:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(Q == 1) != 0 {
		goto ai
	}
	ay = j
aj:
	bE = m.G1
	if bE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bP = m.G1
	if bP == 1 {
		s = c
		t = P
		u = 0
		goto c
	}
	V = k
	goto w
V:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	d = bl
	goto W
k:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aA
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + aB
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = az
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aB
	k = 0
	goto a
X:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	Q = bs
	goto Y
Z:
	at = as
	goto aa
ab:
	if at == 0 {
		goto al
	}
	R = int32(uint32(d) >> 31)
am:
	if R != 0 {
		j = R
		goto d
	}
	k = 1
	goto a
h:
	goto ac
an:
	S = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if S&1 != 0 {
		goto ao
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	T = base.B2i32(bv&32 == 0)
ap:
	if T != 0 {
		j = T
		goto d
	}
	k = 1
	goto a
aq:
	R = base.B2i32(au&8192 == 0)
	goto am
al:
	if d == 0 {
		goto h
	}
	if d&2 != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	switch au&31 - 4 {
	case 0:
		U = d
		goto ag
	default:
		goto h
	case 6:
		goto aq
	case 11:
		goto an
	}
ao:
	T = int32(uint32(S) >> 31)
	goto ap
ad:
	m.StepsLeft = b - 1
	bx = Fn7461(m, d)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		az = d
		aA = 0
		goto k
	}
	v = bx
	goto ae
af:
	if v != 0 {
		j = v
		goto d
	}
	k = 1
	goto a
ah:
	dz = *(*float64)(unsafe.Add(a, uint32(U+12)))
	aw = base.F64_lt(dz, float64(0))
	if aw != 0 {
		j = aw
		goto d
	}
	k = 1
	goto a
ai:
	m.StepsLeft = b - 1
	bC = Fn7468(m, float64(3.141592653589793))
	a = m.M
	b = m.StepsLeft
	ax = 1
	bD = m.G1
	if bD == ax {
		az = j
		aA = ax
		goto k
	}
	ay = bC
	goto aj
ak:
	k = ay
	goto a
x:
	m.StepsLeft = b
	return V
z:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	l = bS&31 - 4
	goto A
B:
	switch l {
	case 0:
	default:
		p = f
		H = l
		goto g
	case 10:
		y = f
		goto K
	case 11:
		w = f
		goto G
	}
	goto C
D:
	m.StepsLeft = b - 1
	bV = Fn4560(m, f)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bW = m.G1
	if bW == aD {
		s = f
		t = l
		u = aD
		goto c
	}
	W = bV
	goto E
F:
	m.StepsLeft = b
	return W
H:
	aE = 0
	bZ = m.G1
	if bZ == 2 {
		goto ar
	}
	e = w
as:
	b6 = m.G1
	if b6 == 2 {
		goto at
	}
	X = aE
au:
	cd = m.G1
	if cd != 0 {
		goto av
	}
	aF = e & 1
aw:
	ce = m.G1
	if ce == 0 {
		goto ax
	}
ay:
	cg = m.G1
	aH = 0
	if base.B2i32(cg == aH)|base.B2i32(X == aH) != 0 {
		goto az
	}
	x = e
aA:
	cj = m.G1
	if cj == 0 {
		goto aB
	}
	ab = x
aC:
	ck = m.G1
	if ck == 0 {
		goto aD
	}
	n = ab
e:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(X == 1) != 0 {
		goto aE
	}
	aK = n
aF:
	co = m.G1
	if co == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cz = m.G1
	if cz == 1 {
		s = w
		t = l
		u = 2
		goto c
	}
	ac = o
	goto I
ar:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	e = b5
	goto as
l:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aM
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aN
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aL
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aN
	o = 0
	goto b
at:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	X = cc
	goto au
av:
	aF = aE
	goto aw
ax:
	if aF == 0 {
		goto aH
	}
	Y = int32(uint32(e) >> 31)
aI:
	if Y != 0 {
		n = Y
		goto e
	}
	o = 1
	goto b
i:
	goto ay
aJ:
	Z = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if Z&1 != 0 {
		goto aK
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	aa = base.B2i32(cf&32 == 0)
aL:
	if aa != 0 {
		n = aa
		goto e
	}
	o = 1
	goto b
aM:
	Y = base.B2i32(aG&8192 == 0)
	goto aI
aH:
	if e == 0 {
		goto i
	}
	if e&2 != 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	switch aG&31 - 4 {
	case 0:
		ab = e
		goto aC
	default:
		goto i
	case 6:
		goto aM
	case 11:
		goto aJ
	}
aK:
	aa = int32(uint32(Z) >> 31)
	goto aL
az:
	m.StepsLeft = b - 1
	ch = Fn7461(m, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aL = e
		aM = 0
		goto l
	}
	x = ch
	goto aA
aB:
	if x != 0 {
		n = x
		goto e
	}
	o = 1
	goto b
aD:
	dA = *(*float64)(unsafe.Add(a, uint32(ab+12)))
	aI = base.F64_lt(dA, float64(0))
	if aI != 0 {
		n = aI
		goto e
	}
	o = 1
	goto b
aE:
	m.StepsLeft = b - 1
	cm = Fn7468(m, float64(3.141592653589793))
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cn = m.G1
	if cn == aJ {
		aL = n
		aM = aJ
		goto l
	}
	aK = cm
	goto aF
aG:
	o = aK
	goto b
J:
	m.StepsLeft = b
	return ac
L:
	cC = *(*int32)(unsafe.Add(a, uint32(y+16)))
	cD = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = cD
	A = cC
	goto M
N:
	aV = float64(0)
	cF = m.G1
	if cF == 2 {
		goto aN
	}
	q = A
	ad = z
	I = aV
	aj = aV
aO:
	cM = m.G1
	if cM == 2 {
		goto aP
	}
	r = 0
aQ:
	cT = m.G1
	aO = 0
	if base.B2i32(cT == aO)|base.B2i32(r == aO) != 0 {
		goto aR
	}
	g = aj
aS:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(r == 1) != 0 {
		goto aT
	}
	h = I
aU:
	cX = m.G1
	if cX != 0 {
		goto aV
	}
	C = base.F64_ne(g, float64(0))
aW:
	cY = m.G1
	if cY == 0 {
		goto aX
	}
	ae = C
	J = h
aY:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(r == 2) != 0 {
		goto aZ
	}
	af = ae
a0:
	c3 = m.G1
	if c3 == 0 {
		goto a1
	}
	D = af
	K = J
m:
	c4 = m.G1
	if c4 == 0 {
		goto a2
	}
	ak = K
a3:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(r == 3) != 0 {
		goto a4
	}
	aR = D
a5:
	c8 = m.G1
	if c8 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	di = m.G1
	if di == 1 {
		s = z
		t = A
		u = 3
		goto c
	}
	ah = ag
	goto O
aN:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 24
	cJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	dB = *(*float64)(unsafe.Add(a, uint32(B)+8))
	dC = *(*float64)(unsafe.Add(a, uint32(B)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	q = cK
	ad = cL
	I = dB
	aj = dC
	goto aO
f:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = F
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	*(*float64)(unsafe.Add(a, uint32(G)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = N
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 24
	ag = 0
	goto j
aP:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	r = cS
	goto aQ
aR:
	m.StepsLeft = b - 1
	dD = Fn7724(m, ad)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		E = q
		L = I
		N = aj
		F = 0
		goto f
	}
	g = dD
	goto aS
aT:
	m.StepsLeft = b - 1
	dE = Fn7724(m, q)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cW = m.G1
	if cW == aP {
		E = q
		L = I
		N = g
		F = aP
		goto f
	}
	h = dE
	goto aU
aV:
	C = q
	goto aW
aX:
	if C != 0 {
		D = C
		K = h
		goto m
	}
	aQ = base.F64_ne(h, float64(0))
	if aQ != 0 {
		D = aQ
		K = h
		goto m
	}
	cZ = base.B2i32(base.I64_reinterpret_f64(g) < 0)
	if base.I64_reinterpret_f64(g) < 0 {
		goto a7
	}
	aW = h
a8:
	ae = cZ
	J = aW
	goto aY
a7:
	aW = base.F64_copysign(float64(3.141592653589793), h)
	goto a8
aZ:
	m.StepsLeft = b - 1
	c1 = Fn7620(m, J)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		E = ae
		L = J
		N = g
		F = 2
		goto f
	}
	af = c1
	goto a0
a1:
	ag = af
	goto j
a2:
	m.StepsLeft = b - 1
	dF = Fn12644(m, K, g)
	a = m.M
	b = m.StepsLeft
	ak = dF
	goto a3
a4:
	m.StepsLeft = b - 1
	c6 = Fn7620(m, ak)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		E = D
		L = ak
		N = g
		F = 3
		goto f
	}
	aR = c6
	goto a5
a6:
	ag = aR
	goto j
P:
	m.StepsLeft = b
	return ah
Q:
	dl = *(*int32)(unsafe.Add(a, _consts[28]))
	ai = dl
	goto R
S:
	aS = 0
	m.StepsLeft = b - 1
	dn = Fn10915(m, p, ai, aS, aS)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		s = p
		t = ai
		u = 4
		goto c
	}
	aT = dn
	goto T
U:
	m.StepsLeft = b
	return aT
}
func Fn4593(m *base.Module, l0 int32, l1 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, _consts[29]))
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
	aD = Fn10723(m, q, x, 2)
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
	Fn5669(m, c, e)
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
	aV = *(*int32)(unsafe.Add(a, _consts[30]))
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
	bc = Fn10723(m, t, B, 2)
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
	Fn5669(m, c, f)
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
	Fn10641(m, c)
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
func Fn4683(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, X, Y, Z, aa, ab, o, ac, ad, ae, B, C, D, af, ag, ah int32
	var ai, aj, ak, al, p, am, E, F, an, g, q, c, ao, G, r, h int32
	var ap, s, aq, ar, t, d, as, H, at, au, i, av, u, aw, ax, I int32
	var J, j, v, ay, k, w, az, aA, l, K, aB, x, L, y, N, aC int32
	var aD, aE, aF, aG, aH, O, aI, aJ, z, n, aK, aL, aM, aN, aO, aP int32
	var aQ, P, aR, aS, Q, aT, R, aU, aV, aW, aX, aY, aZ, a0, a1, S int32
	var a2, a3, a4, T, a5, a6, e, a7, U, V, W, a8, a9, ba, bb, bc int32
	var bd, A, be, bf, bg int32
	f = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	B = f
	C = f
	D = f
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	p = f
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	g = B
	q = C
	c = D
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	r = g
	h = q
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	d = r
m:
	as = m.G1
	H = 0
	if base.B2i32(as == H)|base.B2i32(p == H) != 0 {
		goto n
	}
	i = h
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	I = d
	J = i
q:
	j = I
	v = J
r:
	ay = m.G1
	if ay == 0 {
		goto s
	}
	k = j
	w = v
b:
	az = m.G1
	if az == 0 {
		goto t
	}
	y = k
	N = w
u:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	e = y
a:
	a7 = m.G1
	if a7 == 0 {
		goto y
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
	o = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B = ac
	C = ae
	D = ad
	goto e
c:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = W
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 12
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
	p = al
	goto g
h:
	E = m.G0
	F = E - 16
	m.G0 = F
	an = *(*int32)(unsafe.Add(a, _consts[31]))
	g = an
	q = E
	c = F
	goto i
j:
	if g != 0 {
		k = g
		w = q
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	r = base.B2i32(G < 0)
	h = G
	goto k
l:
	if r != 0 {
		d = 2
		goto m
	}
	s = h & 16777215
	aq = *(*int32)(unsafe.Add(a, _consts[34]))
	if s < aq {
		goto z
	}
	t = 0
A:
	*(*int32)(unsafe.Add(a, _consts[31])) = t
	j = t
	v = s
	goto r
z:
	ar = *(*int32)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[35])))
	t = ar
	goto A
n:
	m.StepsLeft = b - 1
	at = Fn4678(m)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		U = d
		V = h
		W = 0
		goto c
	}
	i = at
	goto o
p:
	if i < 0 {
		e = d
		goto a
	}
	u = i & 16777215
	aw = *(*int32)(unsafe.Add(a, _consts[34]))
	if aw <= u {
		e = d
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[35])))
	I = ax
	J = u
	goto q
s:
	if j != 0 {
		k = j
		w = v
		goto b
	}
	e = 2
	goto a
t:
	aA = *(*int32)(unsafe.Add(a, uint32(k+68)))
	l = aA & 16777215
	K = base.B2i32(255 < uint32(l))
	if K == 0 {
		goto B
	}
	L = K
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	y = L
	N = l
	goto u
B:
	aB = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	x = Fn4056(m, aB, l)
	a = m.M
	b = m.StepsLeft
	if x != 2 {
		e = x
		goto a
	}
	L = x
	goto C
v:
	aD = m.G1
	if aD == 2 {
		goto D
	}
	z = 25184161
	n = c
E:
	aK = m.G1
	if aK == 2 {
		goto F
	}
	P = 0
G:
	aR = m.G1
	if aR == 0 {
		goto H
	}
I:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(P == R) != 0 {
		goto J
	}
K:
	aV = m.G1
	if aV == 0 {
		goto L
	}
M:
	T = 1
	a5 = m.G1
	if a5 == T {
		U = y
		V = N
		W = T
		goto c
	}
	goto w
D:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	z = aI
	n = aJ
	goto E
N:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(S))) = z
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	goto M
F:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	P = aQ
	goto G
H:
	aS = m.G0
	Q = aS - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = n
	goto I
J:
	m.StepsLeft = b - 1
	Fn5127(m, z, n)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto N
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn4898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, L, N, O, P, Q, h, R, S, T, U, V, c, v, w, i int32
	var A, W, X, Y, Z, aa, ab, ac, j, ad, d, ae, af, B, C, D int32
	var e, f, ag, x, E, ah, F, ai, aj, ak, G, al, p, q, am, an int32
	var H, ao, y, ap, g, k, l, aq, ar, as, I, J, K, at, au, z int32
	var av, aw, ax, r, s, t, u, ay, az, aA, aB, aC, aD, n, aE, aF int32
	var aG int32
	o = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	v = l1
	w = l2
	i = o
	A = o
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	j = o
f:
	ad = m.G1
	if ad != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	D = o
	e = i
	f = d
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(j == F) != 0 {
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
	q = c
r:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	y = q
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	g = y
	k = e
	l = f
b:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	as = m.G1
	if as == 0 {
		goto x
	}
	I = g
	J = k
	K = l
y:
	at = m.G1
	if at == 0 {
		goto z
	}
	z = I
A:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	ax = m.G1
	if ax == 0 {
		goto D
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
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = R
	v = S
	w = T
	i = V
	A = U
	goto d
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = u
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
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
	j = ac
	goto f
g:
	d = A
	goto h
i:
	if d != 0 {
		g = c
		k = i
		l = d
		goto b
	}
	if c&3 != 0 {
		g = c
		k = i
		l = d
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		g = c
		k = i
		l = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+16)))
	C = B & -2
	D = C
	e = B
	f = C
	goto j
k:
	x = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 27758948 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if E != 0 {
		x = E
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27758948)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		r = c
		s = e
		t = f
		u = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = c + 20
	if e&1 == 0 {
		goto F
	}
	p = G
G:
	if p == 0 {
		I = p
		J = e
		K = f
		goto y
	}
	q = p
	goto r
F:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	p = al
	goto G
s:
	m.StepsLeft = b - 1
	an = Fn4897(m, q, v, w, 0)
	a = m.M
	b = m.StepsLeft
	H = 1
	ao = m.G1
	if ao == H {
		r = q
		s = e
		t = f
		u = H
		goto a
	}
	y = an
	goto t
u:
	m.StepsLeft = b
	return y
v:
	m.StepsLeft = b - 1
	Fn5140(m, g, 25220606)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		r = g
		s = k
		t = l
		u = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	au = *(*int32)(unsafe.Add(a, _consts[36]))
	z = au
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, z, 25220515, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		r = z
		s = J
		t = K
		u = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ay, az, aA, aB, aC, q, aD, aE, aF, aG, aH, d, V, c, r int32
	var ad, aI, aJ, aK, aL, aM, aN, aO, s, aP, g, aQ, aR, ae, af, ag int32
	var h, i, aS, W, ah, aT, ai, aU, aV, aW, aj, aX, B, C, aY, D int32
	var aZ, a0, a1, a2, a3, j, a4, a5, a6, a7, a8, a9, E, F, f, ak int32
	var al, am, ba, bb, bc, bd, be, bf, bg, t, bh, bi, X, e, u, k int32
	var bj, an, Y, bk, bl, l, bm, Z, bn, bo, n, bp, ao, bq, br, ap int32
	var bs, aa, bt, v, bu, G, bv, aq, bw, bx, H, by, bz, bA, bB, bC int32
	var ar, bD, I, bE, J, K, L, N, O, P, bF, bG, bH, bI, bJ, bK int32
	var o, bL, bM, bN, as, at, bO, ab, bP, w, p, x, y, bQ, bR, bS int32
	var au, av, aw, ax, bT, bU, ac, bV, bW, bX, Q, R, S, T, U, bY int32
	var bZ, b0, b1, b2, b3, z, b4, b5, b6 int32
	A = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	d = l0
	V = l1
	c = l2
	r = A
	ad = A
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	s = A
i:
	aP = m.G1
	if aP != 0 {
		goto j
	}
	g = base.B2i32(c == 0)
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	ag = A
	h = r
	i = g
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
o:
	aT = m.G1
	ai = 0
	if base.B2i32(aT == ai)|base.B2i32(s == ai) != 0 {
		goto p
	}
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	C = c
u:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
	ab = d
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	w = ab
	p = C
	x = h
	y = i
c:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(s == 2) != 0 {
		goto y
	}
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	au = w
	av = p
	aw = x
	ax = y
B:
	bT = m.G1
	if bT == 0 {
		goto C
	}
	ac = au
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(s == 3) != 0 {
		goto E
	}
F:
	bX = m.G1
	if bX == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = aD
	V = aE
	c = aF
	r = aH
	ad = aG
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = U
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = S
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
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
	s = aO
	goto i
j:
	g = ad
	goto k
l:
	if g != 0 {
		w = d
		p = c
		x = r
		y = g
		goto c
	}
	if c&3 != 0 {
		w = d
		p = c
		x = r
		y = g
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR&31 != 12 {
		w = d
		p = c
		x = r
		y = g
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+16)))
	af = ae & -2
	ag = af
	h = ae
	i = af
	goto m
n:
	W = ag
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 27758948 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ah != 0 {
		W = ah
		goto H
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn5139(m, i, 27758948)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		Q = d
		R = c
		S = h
		T = i
		U = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aj = c + 20
	if h&1 == 0 {
		goto I
	}
	B = aj
J:
	if B == 0 {
		au = d
		av = B
		aw = h
		ax = i
		goto B
	}
	C = B + 48
	goto u
I:
	aX = *(*int32)(unsafe.Add(a, uint32(aj)))
	B = aX
	goto J
v:
	D = 0
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	E = d
	F = V
	f = C
	ak = D
	al = D
	am = D
L:
	ba = m.G1
	if ba == 2 {
		goto M
	}
	t = D
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	e = ak
	u = al
	k = am
P:
	bj = m.G1
	an = 0
	if base.B2i32(bj == an)|base.B2i32(t == an) != 0 {
		goto Q
	}
	l = F
R:
	bm = m.G1
	if bm != 0 {
		goto S
	}
	Z = base.B2i32(l < 0)
T:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	n = Z
V:
	bp = m.G1
	if n != 0 {
		goto W
	}
	ao = 1
X:
	if ao != 0 {
		goto Y
	}
	v = k
Z:
	bu = m.G1
	if bu != 0 {
		goto aa
	}
	G = e + 4
ab:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(t == 2) != 0 {
		goto ac
	}
	H = f
ad:
	by = m.G1
	if by == 0 {
		goto ae
	}
af:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(t == 3) != 0 {
		goto ag
	}
	ar = v
ah:
	bD = m.G1
	if bD == 0 {
		goto ai
	}
aj:
	I = ar
d:
	bE = m.G1
	if bE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	bO = m.G1
	if bO == at {
		Q = d
		R = C
		S = h
		T = i
		U = at
		goto a
	}
	ab = as
	goto w
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	E = a4
	F = a9
	f = a5
	ak = a6
	al = a7
	am = a8
	goto L
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = P
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = O
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
	as = 0
	goto e
M:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	t = bg
	goto N
O:
	bi = m.G0
	X = bi - 16
	m.G0 = X
	e = X
	u = X + 12
	k = 2
	goto P
Q:
	Y = 0
	m.StepsLeft = b - 1
	bk = Fn11481(m, f, E, F, Y, Y, u)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		J = E
		K = F
		L = f
		N = u
		O = k
		P = Y
		goto b
	}
	l = bk
	goto R
S:
	Z = E
	goto T
U:
	if Z != 0 {
		I = k
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = bo
	goto V
W:
	ao = bp
	goto X
Y:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(t == 1) != 0 {
		goto al
	}
	aa = k
am:
	bt = m.G1
	if bt == 0 {
		I = aa
		goto d
	}
	v = aa
	goto Z
al:
	m.StepsLeft = b - 1
	br = Fn4027(m)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bs = m.G1
	if bs == ap {
		J = n
		K = l
		L = f
		N = u
		O = k
		P = ap
		goto b
	}
	aa = br
	goto am
aa:
	G = u
	goto ab
ac:
	aq = 0
	m.StepsLeft = b - 1
	bw = Fn11468(m, f, l, n, G, aq, aq)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		J = n
		K = l
		L = f
		N = G
		O = v
		P = 2
		goto b
	}
	H = bw
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bz != 0 {
		I = v
		goto d
	}
	goto af
ag:
	m.StepsLeft = b - 1
	bB = Fn11470(m, H)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		J = n
		K = l
		L = H
		N = G
		O = v
		P = 3
		goto b
	}
	ar = bB
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 8
	goto aj
ak:
	m.G0 = e + 16
	as = I
	goto e
x:
	m.StepsLeft = b
	return ab
y:
	m.StepsLeft = b - 1
	Fn5140(m, p, 25220606)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		Q = w
		R = p
		S = x
		T = y
		U = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bU = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = bU
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, ac, 25220515, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		Q = ac
		R = av
		S = aw
		T = ax
		U = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ay, az, aA, aB, aC, q, aD, aE, aF, aG, aH, d, V, c, r int32
	var ad, aI, aJ, aK, aL, aM, aN, aO, s, aP, g, aQ, aR, ae, af, ag int32
	var h, i, aS, W, ah, aT, ai, aU, aV, aW, aj, aX, B, C, aY, D int32
	var aZ, a0, a1, a2, a3, j, a4, a5, a6, a7, a8, a9, E, F, f, ak int32
	var al, am, ba, bb, bc, bd, be, bf, bg, t, bh, bi, X, e, u, k int32
	var bj, an, Y, bk, bl, l, bm, Z, bn, bo, n, bp, ao, bq, br, ap int32
	var bs, aa, bt, v, bu, G, bv, aq, bw, bx, H, by, bz, bA, bB, bC int32
	var ar, bD, I, bE, J, K, L, N, O, P, bF, bG, bH, bI, bJ, bK int32
	var o, bL, bM, bN, as, at, bO, ab, bP, w, p, x, y, bQ, bR, bS int32
	var au, av, aw, ax, bT, bU, ac, bV, bW, bX, Q, R, S, T, U, bY int32
	var bZ, b0, b1, b2, b3, z, b4, b5, b6 int32
	A = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	d = l0
	V = l1
	c = l2
	r = A
	ad = A
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	s = A
i:
	aP = m.G1
	if aP != 0 {
		goto j
	}
	g = base.B2i32(c == 0)
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	ag = A
	h = r
	i = g
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
o:
	aT = m.G1
	ai = 0
	if base.B2i32(aT == ai)|base.B2i32(s == ai) != 0 {
		goto p
	}
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	C = c
u:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
	ab = d
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	w = ab
	p = C
	x = h
	y = i
c:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(s == 2) != 0 {
		goto y
	}
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	au = w
	av = p
	aw = x
	ax = y
B:
	bT = m.G1
	if bT == 0 {
		goto C
	}
	ac = au
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(s == 3) != 0 {
		goto E
	}
F:
	bX = m.G1
	if bX == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = aD
	V = aE
	c = aF
	r = aH
	ad = aG
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = U
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = S
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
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
	s = aO
	goto i
j:
	g = ad
	goto k
l:
	if g != 0 {
		w = d
		p = c
		x = r
		y = g
		goto c
	}
	if c&3 != 0 {
		w = d
		p = c
		x = r
		y = g
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR&31 != 12 {
		w = d
		p = c
		x = r
		y = g
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+16)))
	af = ae & -2
	ag = af
	h = ae
	i = af
	goto m
n:
	W = ag
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 27758948 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ah != 0 {
		W = ah
		goto H
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn5139(m, i, 27758948)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		Q = d
		R = c
		S = h
		T = i
		U = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aj = c + 20
	if h&1 == 0 {
		goto I
	}
	B = aj
J:
	if B == 0 {
		au = d
		av = B
		aw = h
		ax = i
		goto B
	}
	C = B + 48
	goto u
I:
	aX = *(*int32)(unsafe.Add(a, uint32(aj)))
	B = aX
	goto J
v:
	D = 0
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	E = d
	F = V
	f = C
	ak = D
	al = D
	am = D
L:
	ba = m.G1
	if ba == 2 {
		goto M
	}
	t = D
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	e = ak
	u = al
	k = am
P:
	bj = m.G1
	an = 0
	if base.B2i32(bj == an)|base.B2i32(t == an) != 0 {
		goto Q
	}
	l = F
R:
	bm = m.G1
	if bm != 0 {
		goto S
	}
	Z = base.B2i32(l < 0)
T:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	n = Z
V:
	bp = m.G1
	if n != 0 {
		goto W
	}
	ao = 1
X:
	if ao != 0 {
		goto Y
	}
	v = k
Z:
	bu = m.G1
	if bu != 0 {
		goto aa
	}
	G = e + 4
ab:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(t == 2) != 0 {
		goto ac
	}
	H = f
ad:
	by = m.G1
	if by == 0 {
		goto ae
	}
af:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(t == 3) != 0 {
		goto ag
	}
	ar = v
ah:
	bD = m.G1
	if bD == 0 {
		goto ai
	}
aj:
	I = ar
d:
	bE = m.G1
	if bE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	bO = m.G1
	if bO == at {
		Q = d
		R = C
		S = h
		T = i
		U = at
		goto a
	}
	ab = as
	goto w
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	E = a4
	F = a9
	f = a5
	ak = a6
	al = a7
	am = a8
	goto L
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = P
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = O
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
	as = 0
	goto e
M:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	t = bg
	goto N
O:
	bi = m.G0
	X = bi - 16
	m.G0 = X
	e = X
	u = X + 12
	k = 2
	goto P
Q:
	Y = 0
	m.StepsLeft = b - 1
	bk = Fn11481(m, f, E, F, Y, Y, u)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		J = E
		K = F
		L = f
		N = u
		O = k
		P = Y
		goto b
	}
	l = bk
	goto R
S:
	Z = E
	goto T
U:
	if Z != 0 {
		I = k
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = bo
	goto V
W:
	ao = bp
	goto X
Y:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(t == 1) != 0 {
		goto al
	}
	aa = k
am:
	bt = m.G1
	if bt == 0 {
		I = aa
		goto d
	}
	v = aa
	goto Z
al:
	m.StepsLeft = b - 1
	br = Fn4027(m)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bs = m.G1
	if bs == ap {
		J = n
		K = l
		L = f
		N = u
		O = k
		P = ap
		goto b
	}
	aa = br
	goto am
aa:
	G = u
	goto ab
ac:
	aq = 0
	m.StepsLeft = b - 1
	bw = Fn11468(m, f, l, n, G, aq, aq)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		J = n
		K = l
		L = f
		N = G
		O = v
		P = 2
		goto b
	}
	H = bw
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bz != 0 {
		I = v
		goto d
	}
	goto af
ag:
	m.StepsLeft = b - 1
	bB = Fn11473(m, H)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		J = n
		K = l
		L = H
		N = G
		O = v
		P = 3
		goto b
	}
	ar = bB
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 8
	goto aj
ak:
	m.G0 = e + 16
	as = I
	goto e
x:
	m.StepsLeft = b
	return ab
y:
	m.StepsLeft = b - 1
	Fn5140(m, p, 25220606)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		Q = w
		R = p
		S = x
		T = y
		U = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bU = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = bU
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, ac, 25220515, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		Q = ac
		R = av
		S = aw
		T = ax
		U = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4925(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, L, N, O, P, Q, s, R, S, T, c, g, y, U, V, W int32
	var X, Y, Z, aa, h, ab, d, ac, ad, z, A, e, f, B, ae, t int32
	var C, af, D, ag, ah, ai, E, aj, i, ak, F, al, j, k, am, G int32
	var an, ao, H, u, v, ap, aq, n, ar, as, at, I, J, K, au, av int32
	var w, aw, ax, ay, o, p, q, r, az, aA, aB, aC, aD, aE, x, aF int32
	var aG, aH int32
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
	e = g
	f = d
	B = l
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
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	H = c
	u = j
	v = k
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	n = H
w:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	at = m.G1
	if at == 0 {
		goto z
	}
	I = n
	J = u
	K = v
A:
	au = m.G1
	if au == 0 {
		goto B
	}
	w = I
C:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	ay = m.G1
	if ay == 0 {
		goto F
	}
	m.StepsLeft = b
	return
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
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = r
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	m.StepsLeft = b
	return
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
	z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = z & -2
	e = z
	f = A
	B = A
	goto j
k:
	t = B
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27758948 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if C != 0 {
		t = C
		goto G
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27758948)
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
	if i == 0 {
		H = i
		u = e
		v = f
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, _consts[37]))
	F = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	al = base.B2i32(F != i)
	if F != i {
		I = al
		J = e
		K = f
		goto A
	}
	m.StepsLeft = b
	return
H:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	i = aj
	goto I
r:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25220606)
	a = m.M
	b = m.StepsLeft
	G = 1
	an = m.G1
	if an == G {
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
	aq = *(*int32)(unsafe.Add(a, _consts[36]))
	n = aq
	goto w
x:
	m.StepsLeft = b - 1
	Fn5099(m, n, 25220515, 0)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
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
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	w = av
	goto C
D:
	m.StepsLeft = b - 1
	Fn5099(m, w, 25224841, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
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
func Fn4973(m *base.Module, l0 int32, l1 int32) int32 {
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
	av = Fn7484(m, f)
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
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	t = aR
	u = O ^ k - O
	goto M
N:
	A = 1
	m.StepsLeft = b - 1
	aT = Fn4236(m, t, A, A)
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
	a9 = Fn4028(m, X, i)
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
	bc = Fn5032(m, d, Y, Y, h, v, 27759544)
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
	bg = *(*int32)(unsafe.Add(a, _consts[3]))
	E = bg
	goto z
A:
	m.StepsLeft = b - 1
	Fn5099(m, E, 25254944, 0)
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
func Fn4991(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, Q, R, S, T, U, n, V, W, X, Y, c, w, F, h, Z int32
	var aa, ab, ac, ad, ae, af, i, ag, e, ah, ai, G, H, I, f, d int32
	var aj, x, J, ak, K, al, am, an, L, ao, o, y, ap, N, z, O int32
	var aq, ar, p, q, as, at, P, au, A, av, g, j, k, aw, ax, ay int32
	var B, C, D, az, aA, E, aB, aC, aD, r, s, t, u, aE, aF, aG int32
	var aH, aI, aJ, v, aK, aL, aM int32
	l = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	c = l0
	w = l1
	F = l
	h = l
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	i = l
g:
	ag = m.G1
	if ag != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	I = l
	f = e
	d = h
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
m:
	ak = m.G1
	K = 0
	if base.B2i32(ak == K)|base.B2i32(i == K) != 0 {
		goto n
	}
o:
	am = m.G1
	if am == 0 {
		goto p
	}
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	p = c
	q = f
s:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	A = p
u:
	av = m.G1
	if av == 0 {
		goto v
	}
	g = A
	j = q
	k = d
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	B = g
	C = j
	D = k
c:
	az = m.G1
	if az == 0 {
		goto z
	}
	E = B
A:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = V
	w = W
	F = X
	h = Y
	goto e
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = u
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 16
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	i = af
	goto g
h:
	e = F
	goto i
j:
	if e != 0 {
		g = c
		j = e
		k = h
		goto b
	}
	if c&3 != 0 {
		g = c
		j = e
		k = h
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 12 {
		g = c
		j = e
		k = h
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = G & -2
	I = H
	f = H
	d = G
	goto k
l:
	x = I
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 27759652 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if J != 0 {
		x = J
		goto E
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27759652)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		r = c
		s = f
		t = d
		u = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	L = c + 20
	if d&1 == 0 {
		goto F
	}
	o = L
G:
	if o == 0 {
		B = o
		C = f
		D = d
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y == 10 {
		B = y
		C = f
		D = d
		goto c
	}
	ap = m.G0
	N = 16
	z = ap - N
	m.G0 = z
	m.StepsLeft = b - 1
	O = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = b - 1
	ar = Fn10861(m, aq)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + N
	p = y
	q = base.B2i32(ar != 0)
	goto s
F:
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	o = ao
	goto G
t:
	m.StepsLeft = b - 1
	at = Fn8133(m, p, w, q)
	a = m.M
	b = m.StepsLeft
	P = 1
	au = m.G1
	if au == P {
		r = p
		s = q
		t = d
		u = P
		goto a
	}
	A = at
	goto u
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn5140(m, g, 25219435)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		r = g
		s = j
		t = k
		u = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	E = aA
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, E, 25219401, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		r = E
		s = C
		t = D
		u = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, H, I, J, K, L, n, N, O, P, Q, c, d, x, g, R int32
	var S, T, U, V, W, X, h, Y, e, Z, aa, y, z, A, i, f int32
	var ab, u, B, ac, C, ad, ae, af, D, ag, v, o, ah, ai, E, aj int32
	var ak, j, k, al, am, an, F, G, ao, ap, w, aq, ar, as, p, q int32
	var r, s, at, au, av, aw, ax, ay, t, az, aA, aB int32
	l = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	c = l0
	d = l1
	x = l
	g = l
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	h = l
g:
	Y = m.G1
	if Y != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	A = l
	i = e
	f = g
k:
	ab = m.G1
	if ab == 0 {
		goto l
	}
m:
	ac = m.G1
	C = 0
	if base.B2i32(ac == C)|base.B2i32(h == C) != 0 {
		goto n
	}
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	o = i
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
u:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
b:
	ak = m.G1
	if ak == 0 {
		goto w
	}
	j = o
	k = f
c:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	an = m.G1
	if an == 0 {
		goto z
	}
	F = j
	G = k
A:
	ao = m.G1
	if ao == 0 {
		goto B
	}
	w = c
C:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	as = m.G1
	if as == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = N
	d = O
	x = P
	g = Q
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
	t = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
	m.StepsLeft = b
	return 0
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	h = X
	goto g
h:
	e = x
	goto i
j:
	if e != 0 {
		j = e
		k = g
		goto c
	}
	if c&3 != 0 {
		j = e
		k = g
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 != 12 {
		j = e
		k = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = y & -2
	A = z
	i = z
	f = y
	goto k
l:
	u = A
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27759652 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if B != 0 {
		u = B
		goto G
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, i, 27759652)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		p = c
		q = i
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
	D = c + 20
	if f&1 == 0 {
		goto H
	}
	v = D
I:
	if v == 0 {
		F = i
		G = f
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	o = base.B2i32(d == 0)
	goto s
H:
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	v = ag
	goto I
t:
	if o != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5669(m, c, d)
	a = m.M
	b = m.StepsLeft
	E = 1
	aj = m.G1
	if aj == E {
		p = c
		q = o
		r = f
		s = E
		goto a
	}
	goto b
w:
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25219435)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		p = c
		q = j
		r = k
		s = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	w = ap
	goto C
D:
	m.StepsLeft = b - 1
	Fn5099(m, w, 25219423, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		p = w
		q = F
		r = G
		s = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5213(m *base.Module, l0 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[38]))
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
	bX = *(*int32)(unsafe.Add(a, _consts[23]))
	X = bX
	goto M
N:
	m.StepsLeft = b - 1
	bZ = Fn4026(m, X, z)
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
	cf = Fn10035(m, Y)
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
	ch = Fn4046(m, g, C)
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
	cr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = cq
	aX = cv
	aY = cu
	D = cr
	ae = cs
	E = ct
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
	cI = Fn5861(m, H, q, 4, G)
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
	cM = Fn7679(m, c)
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
	dh = *(*int32)(unsafe.Add(a, _consts[3]))
	au = dh
	av = L
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5099(m, au, 25350631, av)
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
func Fn5225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bh, bi, bj, bk, bl, C, bm, bn, bo, bp, e, p, aB, Y, bq int32
	var br, bs, bt, bu, bv, bw, i, bx, by, aC, d, bz, bA, aD, D, bB int32
	var bC, bD, bE, bF, E, bG, bH, bI, bJ, F, Z, aa, ab, bK, bL, bM int32
	var bN, bO, bP, bQ, ac, bR, bS, G, bT, aE, aF, bU, bV, q, bW, bX int32
	var bY, bZ, ad, ae, af, b0, b1, aG, b2, aH, b3, aI, aJ, aK, aL, aM int32
	var b4, b5, b6, b7, b8, b9, H, ca, cb, cc, aN, cd, aO, ag, ce, cf int32
	var I, j, cg, ch, aP, ci, J, cj, K, ck, ah, cl, cm, cn, co, cp int32
	var k, cq, cr, cs, ct, cu, cv, h, L, ai, N, aQ, aR, cw, cx, cy int32
	var cz, cA, cB, cC, aS, cD, cE, aT, O, c, cF, aU, aV, cG, aW, aj int32
	var ak, al, cH, aX, cI, cJ, am, cK, cL, cM, an, cN, cO, cP, cQ, cR int32
	var cS, cT, l, cU, cV, cW, aY, cX, aZ, cY, r, cZ, ao, c0, c1, c2 int32
	var c3, c4, P, c5, c6, c7, c8, f, s, a0, a1, c9, da, db, dc, dd int32
	var de, df, n, dg, dh, di, t, Q, dj, a2, dk, dl, R, dm, dn, o int32
	var do, dp, a3, dq, g, dr, ap, ds, aq, a4, ar, dt, du, dv, as, dw int32
	var at, a5, dx, a6, S, dy, dz, dA, dB, au, dC, dD, dE, u, v, w int32
	var x, dF, dG, dH, dI, dJ, dK, T, dL, dM, dN, a7, dO, av, dP, a8 int32
	var a9, dQ, dR, ba, U, bb, dS, aw, dT, dU, dV, dW, dX, dY, ax, dZ int32
	var d0, d1, V, ay, az, d2, d3, d4, d5, d6, d7, d8, d9, bc, bd, ea int32
	var eb, be, ec, ed, ee, ef, eg, eh, ei, aA, ej, ek, el, bf, em, bg int32
	var en, y, z, A, B, eo, ep, eq, er, es, et, W, eu, ev, ew int32
	X = 0
	bh = m.G1
	if bh == 2 {
		goto j
	}
	e = l0
	p = l1
	aB = X
	Y = X
k:
	bq = m.G1
	if bq == 2 {
		goto l
	}
	i = X
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	d = aB
o:
	bz = m.G1
	if bz|p != 0 {
		goto p
	}
	ag = 2
q:
	ce = m.G1
	if ce == 0 {
		goto r
	}
	I = ag
	j = Y
s:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	J = I
u:
	cj = m.G1
	if cj == 0 {
		goto v
	}
	K = J
w:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	aZ = K
y:
	cY = m.G1
	if cY != 0 {
		goto z
	}
	r = d + 15
A:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	av = e
C:
	dP = m.G1
	if dP == 0 {
		U = av
		bb = r
		goto D
	}
	a8 = av
	a9 = r
E:
	dQ = m.G1
	if dQ == 0 {
		goto F
	}
	ba = a8
G:
	U = ba
	bb = a9
D:
	dS = m.G1
	if dS != 0 {
		goto H
	}
	aw = d + 8
I:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
	bg = U
K:
	en = m.G1
	if en == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = bm
	p = bp
	aB = bn
	Y = bo
	goto k
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = B
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = A
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
	m.StepsLeft = b
	return 0
l:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	i = bw
	goto m
n:
	by = m.G0
	aC = by - 32
	m.G0 = aC
	d = aC
	goto o
p:
	bA = m.G1
	aD = 0
	if base.B2i32(bA == aD)|base.B2i32(i == aD) != 0 {
		goto M
	}
	aO = p
N:
	ag = aO
	goto q
M:
	D = 0
	bB = m.G1
	if bB == 2 {
		goto O
	}
	F = p
	Z = D
	aa = D
	ab = D
P:
	bK = m.G1
	if bK == 2 {
		goto Q
	}
	ac = D
R:
	bR = m.G1
	if bR == 0 {
		goto S
	}
	G = F
T:
	bT = m.G1
	aE = 0
	if base.B2i32(bT == aE)|base.B2i32(ac == aE) != 0 {
		goto U
	}
V:
	bV = m.G1
	if bV == 0 {
		goto W
	}
	q = G
X:
	bW = m.G1
	if bW == 0 {
		goto Y
	}
	ad = Z
	ae = aa
	af = ab
Z:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(ac == 1) != 0 {
		goto aa
	}
	aH = q
ab:
	b3 = m.G1
	if b3 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		y = e
		z = p
		A = Y
		B = 0
		goto a
	}
	aO = aN
	goto N
O:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	bH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bG
	Z = bJ
	aa = bH
	ab = bI
	goto P
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aM
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aI
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aJ
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	aN = 0
	goto c
Q:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ac = bQ
	goto R
S:
	if F != 0 {
		q = F
		goto X
	}
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	G = bS
	goto T
U:
	aF = 0
	m.StepsLeft = b - 1
	Fn5099(m, G, 25235615, aF)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		aI = G
		aJ = Z
		aK = aa
		aL = ab
		aM = aF
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bX = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	bY = Fn12754(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bZ = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	ad = bY
	ae = bZ
	af = bX
	goto Z
aa:
	m.StepsLeft = b - 1
	b1 = Fn9554(m, af, q, ad, ae)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b2 = m.G1
	if b2 == aG {
		aI = q
		aJ = ad
		aK = ae
		aL = af
		aM = aG
		goto d
	}
	aH = b1
	goto ab
ac:
	aN = aH
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	cf = *(*int32)(unsafe.Add(a, _consts[39]))
	I = cf
	j = d + 28
	goto s
t:
	m.StepsLeft = b - 1
	ch = Fn9464(m, I, e, j)
	a = m.M
	b = m.StepsLeft
	aP = 1
	ci = m.G1
	if ci == aP {
		y = e
		z = I
		A = j
		B = aP
		goto a
	}
	J = ch
	goto u
v:
	if J != 0 {
		a8 = e
		a9 = J
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	K = d + 15
	goto w
x:
	ah = 0
	cl = m.G1
	if cl == 2 {
		goto ad
	}
	h = K
	L = 13
	ai = 25294767
	N = d
	aQ = ah
	aR = ah
ae:
	cw = m.G1
	if cw == 2 {
		goto af
	}
	aS = ah
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	O = aQ
	c = aR
ai:
	cF = m.G1
	if cF == 0 {
		goto aj
	}
	ak = L
	al = O
ak:
	cH = m.G1
	aX = 0
	if base.B2i32(cH == aX)|base.B2i32(aS == aX) != 0 {
		goto al
	}
	am = al
am:
	cK = m.G1
	if cK == 0 {
		goto an
	}
ao:
	an = am
e:
	cN = m.G1
	if cN == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cX = m.G1
	if cX == 1 {
		y = e
		z = K
		A = j
		B = 2
		goto a
	}
	aZ = aY
	goto y
ad:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 24
	cp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+20))
	h = cq
	L = cr
	ai = cs
	N = ct
	aQ = cv
	aR = cu
	goto ae
aq:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = al
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 24
	aY = 0
	goto f
af:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aS = cC
	goto ag
ah:
	cE = m.G0
	aT = cE - 32
	m.G0 = aT
	O = base.B2i32(h == 0)
	c = aT
	goto ai
aj:
	if O == 0 {
		goto ar
	}
	aV = O
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	cG = 520
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4479
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aW
	if h != 0 {
		goto at
	}
	aj = aW
au:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	ak = c + 4
	al = aV
	goto ak
ar:
	aU = -1
	if L <= 0 {
		an = aU
		goto e
	}
	aV = aU
	goto as
at:
	aj = L - 1
	goto au
al:
	m.StepsLeft = b - 1
	cI = Fn9441(m, ak, ai, N)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aq
	}
	am = cI
	goto am
an:
	if h == 0 {
		an = am
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(cM)
	goto ao
ap:
	m.G0 = c + 32
	aY = an
	goto f
z:
	r = aZ
	goto A
B:
	ao = 0
	c0 = m.G1
	if c0 == 2 {
		goto av
	}
	f = e
	s = r
	a0 = ao
	a1 = ao
aw:
	c9 = m.G1
	if c9 == 2 {
		goto ax
	}
	n = ao
ay:
	dg = m.G1
	if dg == 0 {
		goto az
	}
	t = a0
	Q = a1
aA:
	dj = m.G1
	a2 = 0
	if base.B2i32(dj == a2)|base.B2i32(n == a2) != 0 {
		goto aB
	}
	R = s
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
	o = Q
aE:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(n == 1) != 0 {
		goto aF
	}
	g = R
aG:
	dr = m.G1
	if dr != 0 {
		goto aH
	}
	ap = base.B2i32(f != 26)
aI:
	ds = m.G1
	if ds == 0 {
		goto aJ
	}
	ar = ap
aK:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(n == 2) != 0 {
		goto aL
	}
	as = ar
aM:
	dw = m.G1
	if dw == 0 {
		S = as
		goto aN
	}
	at = as
g:
	a5 = 1
	dx = m.G1
	if dx != 0 {
		goto aO
	}
	a6 = f<<(uint(a5)%32) | a5
aP:
	S = a6
aN:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(n == 3) != 0 {
		goto aQ
	}
aR:
	dA = m.G1
	if dA == 0 {
		goto aS
	}
	au = S
aT:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(n == 4) != 0 {
		goto aU
	}
aV:
	dE = m.G1
	if dE == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dO = m.G1
	if dO == 1 {
		y = e
		z = r
		A = j
		B = 3
		goto a
	}
	av = a7
	goto C
av:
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
	f = c5
	s = c8
	a0 = c6
	a1 = c7
	goto aw
b:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = x
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = w
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	a7 = 0
	goto h
ax:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	n = df
	goto ay
az:
	dh = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	di = Fn12754(m, s)
	a = m.M
	b = m.StepsLeft
	t = dh
	Q = di
	goto aA
aB:
	m.StepsLeft = b - 1
	dk = Fn10027(m, s, Q)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		u = s
		v = t
		w = Q
		x = 0
		goto b
	}
	R = dk
	goto aC
aD:
	dn = *(*int32)(unsafe.Add(a, _consts[41]))
	o = dn
	goto aE
aF:
	m.StepsLeft = b - 1
	dp = Fn4454(m, t, R, o)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dq = m.G1
	if dq == a3 {
		u = R
		v = t
		w = o
		x = a3
		goto b
	}
	g = dp
	goto aG
aH:
	ap = t
	goto aI
aJ:
	if ap != 0 {
		goto aX
	}
	aq = 28513544
aY:
	*(*int32)(unsafe.Add(a, uint32(aq))) = g
	at = aq
	goto g
aZ:
	a4 = base.B2i32(0 <= f+1073741824)
	if 0 <= f+1073741824 {
		at = a4
		goto g
	}
	ar = a4
	goto aK
aX:
	if f != 6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = g
	aq = 28513540
	goto aY
aL:
	m.StepsLeft = b - 1
	du = Fn4257(m, f)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		u = g
		v = ar
		w = o
		x = 2
		goto b
	}
	as = du
	goto aM
aO:
	a6 = at
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn10817(m, g, 25226780, S)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		u = g
		v = S
		w = o
		x = 3
		goto b
	}
	goto aR
aS:
	dB = *(*int32)(unsafe.Add(a, _consts[39]))
	au = dB
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn9473(m, au, f, g)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		u = g
		v = au
		w = o
		x = 4
		goto b
	}
	goto aV
aW:
	a7 = g
	goto h
F:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ba = dR
	goto G
H:
	aw = bb
	goto I
J:
	dU = m.G1
	if dU == 2 {
		goto a0
	}
	V = 1
	ay = aw
	az = U
a1:
	d2 = m.G1
	d3 = m.G1
	if d3 == 2 {
		goto a2
	}
	bc = 0
a3:
	if base.B2i32(d2 == 0)|base.B2i32(bc == 0) != 0 {
		goto a4
	}
	be = V
a5:
	ec = m.G1
	if ec == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	em = m.G1
	if em == 1 {
		y = U
		z = aw
		A = j
		B = 4
		goto a
	}
	bg = bf
	goto K
a0:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	V = dZ
	ay = d0
	az = d1
	goto a1
a7:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bd
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = V
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	bf = 0
	goto i
a2:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bc = d9
	goto a3
a4:
	bd = 0
	m.StepsLeft = b - 1
	ea = Fn7689(m, V, ay, az, bd)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto a7
	}
	be = ea
	goto a5
a6:
	bf = be
	goto i
L:
	m.G0 = d + 32
	m.StepsLeft = b
	return bg
}
func Fn5578(m *base.Module, l0 int32) int32 {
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
	if x == 27760952 {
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
	Fn5139(m, f, 27760952)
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
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aO
	goto O
P:
	z = 1
	m.StepsLeft = b - 1
	aQ = Fn4236(m, r, z, z)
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
	Fn5140(m, h, 25187777)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25187782, 0)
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
func Fn5580(m *base.Module, l0 int32) int32 {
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
	if x == 27760952 {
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
	Fn5139(m, f, 27760952)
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
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aO
	goto O
P:
	z = 1
	m.StepsLeft = b - 1
	aQ = Fn4236(m, r, z, z)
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
	Fn5140(m, h, 25187777)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25187782, 0)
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
func Fn5581(m *base.Module, l0 int32) int32 {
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
	if x == 27760952 {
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
	Fn5139(m, f, 27760952)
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
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aO
	goto O
P:
	z = 1
	m.StepsLeft = b - 1
	aQ = Fn4236(m, r, z, z)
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
	Fn5140(m, h, 25187777)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25187782, 0)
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
func Fn5586(m *base.Module, l0 int32) int32 {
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
	if x == 27760952 {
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
	Fn5139(m, f, 27760952)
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
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aO
	goto O
P:
	z = 1
	m.StepsLeft = b - 1
	aQ = Fn4236(m, r, z, z)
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
	Fn5140(m, h, 25187777)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	B = a9
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25187782, 0)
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
func Fn5654(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, N, O, P, Q, f, R, S, T, U, s, t, u, v, V int32
	var W, X, Y, Z, aa, ab, w, ac, ad, l, n, x, o, y, ae, g int32
	var af, h, ag, ah, z, ai, aj, ak, al, A, am, B, an, p, q, ao int32
	var C, r, c, d, ap, D, E, aq, F, ar, G, i, j, as, H, at int32
	var I, au, av, aw, ax, J, K, ay, az, aA, aB, aC, aD, aE, aF, k int32
	var aG, aH, aI int32
	e = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	s = l0
	t = e
	u = e
	v = e
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	w = e
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	C = s
	r = t
	c = u
	d = v
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	G = C
	i = r
j:
	j = G
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	I = 0
	if base.B2i32(at == I)|base.B2i32(w == I) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
a:
	az = m.G1
	if az == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = R
	t = S
	u = U
	v = T
	goto d
u:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 16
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
	w = ab
	goto f
g:
	ad = m.G0
	l = ad - 16
	m.G0 = l
	n = 0
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	if x == n {
		goto v
	}
	g = x
w:
	if g != 0 {
		goto x
	}
y:
	h = g
b:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if ag == 1 {
		goto z
	}
A:
	if h == 0 {
		goto B
	}
	A = h + 328
C:
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	B = am
D:
	p = B
E:
	q = p + 476
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	C = q
	r = ao
	c = p
	d = l
	goto h
F:
	an = *(*int32)(unsafe.Add(a, uint32(g+328)))
	p = an
	goto E
v:
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	if o == 0 {
		h = n
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if y == 0 {
		h = n
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y+12)))
	g = ae
	goto w
x:
	af = *(*int32)(unsafe.Add(a, _consts[45]))
	if af == 0 {
		goto F
	}
	goto y
z:
	ah = *(*int32)(unsafe.Add(a, _consts[46]))
	z = ah + 616
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if ai != 0 {
		A = z
		goto C
	}
	goto A
B:
	aj = *(*int32)(unsafe.Add(a, _consts[46]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+32)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+328)))
	B = al
	goto D
i:
	if r != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	E = D + 20
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aq | 2
	F = c + 552
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ar
	i = F
	goto j
l:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if j == H {
		goto q
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5694(m, c, j)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto u
	}
	goto o
p:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	j = aw
	goto k
r:
	J = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	K = J + 20
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ay & -3
	*(*int32)(unsafe.Add(a, uint32(c+476))) = 0
	goto a
s:
	m.G0 = d + 16
	goto t
}
func Fn5658(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ad, ae, af, ag, ah, z, ai, aj, c, k, ak, al, am, an, ao int32
	var ap, aq, A, ar, as, B, at, C, au, e, D, E, f, l, F, G int32
	var av, n, H, I, J, o, p, q, r, K, s, aw, t, ax, g, u int32
	var v, L, N, ay, az, O, P, aA, aB, Q, aC, R, S, aD, aE, aF int32
	var aG, aH, T, aI, aJ, w, h, aK, aL, aM, aN, aO, aP, aQ, U, aR int32
	var aS, V, aT, W, aU, aV, aW, aX, aY, aZ, a0, a1, X, a2, a3, a4 int32
	var a5, a6, i, a7, Y, x, Z, aa, y, ab, a8, a9, ba, bb, bc, bd int32
	var be, ac, bf, bg, bh int32
	var d int64
	_, _ = ax, ay
	j = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	c = l0
	k = j
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	A = j
f:
	ar = m.G1
	if ar != 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	B = as
h:
	at = m.G1
	if B|at == 0 {
		goto i
	}
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(A == R) != 0 {
		goto j
	}
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	i = k
a:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	aj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = ai
	k = aj
	goto d
o:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = c
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = k
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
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
	A = aq
	goto f
g:
	B = j
	goto h
i:
	C = c + 568
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn12771(m, au)
	a = m.M
	b = m.StepsLeft
	e = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	D = c + 524
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == e {
		i = e
		goto a
	}
	f = E
	l = 8
	F = -1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + 1
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(av) <= uint32(G) {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(f+l)))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn10114(m, I)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, _consts[48]))
	o = *(*int32)(unsafe.Add(a, _consts[49]))
	if o != 0 {
		goto r
	}
	v = H
s:
	L = (o + (v ^ -1)) << 2
	if L != 0 {
		goto t
	}
u:
	ay = 28513936
	az = *(*int32)(unsafe.Add(a, _consts[49]))
	O = 1
	*(*int32)(unsafe.Add(a, _consts[49])) = az - O
	m.StepsLeft = b - 1
	Fn10115(m, I)
	a = m.M
	b = m.StepsLeft
	P = c + 532
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + O
	aB = *(*int32)(unsafe.Add(a, uint32(n+44)))
	m.StepsLeft = b - 1
	Fn12770(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12770(m, n)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if Q != 0 {
		f = Q
		l = l + 4
		F = G
		goto p
	}
	i = e
	goto a
q:
	i = f
	goto a
r:
	p = *(*int32)(unsafe.Add(a, uint32(n+44)))
	q = H
	r = o
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	s = int32(uint32(q+r) >> (uint(K) % 32))
	aw = *(*int32)(unsafe.Add(a, uint32(J+s<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	ax = base.B2i32(uint32(t) < uint32(p))
	if uint32(t) < uint32(p) {
		goto w
	}
	g = q
x:
	if uint32(t) < uint32(p) {
		goto y
	}
	u = s
z:
	if uint32(g) < uint32(u) {
		q = g
		r = u
		goto v
	}
	v = g
	goto s
w:
	g = s + K
	goto x
y:
	u = r
	goto z
t:
	N = J + v<<2
	base.MemoryCopy(m, N, N+4, L)
	goto u
j:
	S = 0
	aD = m.G1
	if aD == 2 {
		goto A
	}
	w = 25281301
	h = S
B:
	aK = m.G1
	if aK == 2 {
		goto C
	}
	U = S
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
F:
	aT = m.G1
	W = 0
	if base.B2i32(aT == W)|base.B2i32(U == W) != 0 {
		goto G
	}
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
J:
	a5 = m.G1
	if a5 == 1 {
		goto o
	}
	goto k
A:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	aJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	w = aI
	h = aJ
	goto B
K:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = h
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	goto J
C:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	U = aQ
	goto D
E:
	aS = m.G0
	V = aS - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = h
	goto F
G:
	m.StepsLeft = b - 1
	Fn5127(m, w, h)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto K
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn12771(m, i)
	a = m.M
	b = m.StepsLeft
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c+456))) = d
	*(*int64)(unsafe.Add(a, uint32(c+368))) = d
	*(*int64)(unsafe.Add(a, uint32(c+280))) = d
	*(*int64)(unsafe.Add(a, uint32(c+192))) = d
	*(*int64)(unsafe.Add(a, uint32(c+104))) = d
	*(*int64)(unsafe.Add(a, uint32(c+536))) = d
	Y = *(*int32)(unsafe.Add(a, uint32(c+480)))
	if Y != 0 {
		goto L
	}
M:
	aa = *(*int32)(unsafe.Add(a, uint32(c+484)))
	if aa != 0 {
		goto N
	}
b:
	*(*int64)(unsafe.Add(a, uint32(c+496))) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c+1328)))
	m.StepsLeft = b - 1
	Fn12771(m, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12771(m, c)
	a = m.M
	b = m.StepsLeft
	goto n
L:
	x = Y
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x+2000)))
	m.StepsLeft = b - 1
	Fn12771(m, x)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		x = Z
		goto O
	}
	goto M
N:
	y = aa
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y+2000)))
	m.StepsLeft = b - 1
	Fn12771(m, y)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		y = ab
		goto P
	}
	goto b
	goto b
}
func Fn5668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, R, S, T, U, V, e, W, X, Y, Z, aa, ab, h, k, l int32
	var y, z, A, ac, ad, ae, af, ag, ah, ai, q, aj, ak, n, B, C int32
	var al, am, an, i, o, f, ao, D, r, ap, aq, b, ar, as, s, d int32
	var t, p, u, at, E, v, w, x, au, F, G, H, I, J, av, K int32
	var aw, ax, L, N, O, P, Q, ay, az, aA, aB, aC, aD, g, aE, aF int32
	var aG int32
	j = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	h = l0
	k = l1
	l = l2
	y = j
	z = j
	A = j
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	q = j
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	i = y
	o = z
	f = A
i:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(q == D) != 0 {
		goto j
	}
	b = l
k:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if b&3 != 0 {
		t = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d&31 != 26 {
		t = d
		goto a
	}
	if d&127002 == 53274 {
		t = d
		goto a
	}
	if k&268435456 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d & -131078
	v = s
	w = d
	x = f
b:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	F = v
	G = w
	H = x
	I = base.B2i32(au&64 == 0)
n:
	if I != 0 {
		goto o
	}
	J = 1
p:
	if J != 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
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
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = W
	k = ab
	l = X
	y = Y
	z = Z
	A = aa
	goto e
c:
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
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 24
	m.StepsLeft = c
	return 0
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	q = ai
	goto g
h:
	ak = m.G0
	n = ak - 16
	m.G0 = n
	B = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	C = 12
	al = *(*int32)(unsafe.Add(a, uint32(B+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+C)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	i = an
	o = n
	f = n + C
	goto i
j:
	r = 1
	m.StepsLeft = c - 1
	ap = Fn5662(m, i, h, r, r, l, f)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == r {
		L = h
		N = l
		O = i
		P = f
		Q = 0
		goto c
	}
	b = ap
	goto k
l:
	F = h
	G = i
	H = f
	I = h
	goto n
a:
	p = int32(uint32(s-12) >> 2)
	u = 127
	at = base.B2i32(uint32(p) < uint32(u))
	if uint32(p) < uint32(u) {
		goto t
	}
	E = u
u:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k&-66584577 | E<<19
	v = p
	w = t
	x = at
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = d | 131072
	v = s
	w = d
	x = f
	goto b
t:
	E = p
	goto u
o:
	J = ar
	goto p
q:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
w:
	goto r
v:
	m.StepsLeft = c - 1
	Fn5663(m, b)
	a = m.M
	c = m.StepsLeft
	K = 1
	aw = m.G1
	if aw == K {
		L = F
		N = b
		O = G
		P = H
		Q = K
		goto c
	}
	goto w
s:
	m.G0 = o + 16
	m.StepsLeft = c
	return b
}
func Fn5680(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ab, ac, ad, ae, af, t, ag, ah, ai, c, G, H, aj, ak, al int32
	var am, an, ao, ap, I, aq, ar, u, J, v, K, as, i, at, j, au int32
	var av, L, aw, ax, ay, az, N, aA, O, aB, w, aC, k, P, x, aD int32
	var l, aE, aF, aG, Q, aH, aI, g, aJ, R, n, aK, aL, aM, aN, aO int32
	var S, aP, aQ, T, U, aR, aS, aT, aU, aV, aW, aX, o, aY, aZ, e int32
	var a0, y, a1, p, a2, f, z, V, h, A, q, a3, W, a4, a5, r int32
	var B, a6, X, a7, a8, Y, Z, a9, ba, bb, C, D, E, bc, bd, be int32
	var bf, bg, bh, aa, bi, bj, bk, bl, bm, s, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, F, bx, by, bz int32
	var bA int64
	d = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	c = l0
	G = d
	H = d
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	I = d
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	k = G
	P = d
	x = H
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	g = k
m:
	aJ = m.G1
	R = 0
	if base.B2i32(aJ == R)|base.B2i32(I == R) != 0 {
		goto n
	}
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
a:
	bp = m.G1
	if bp == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = ag
	G = ah
	H = ai
	goto g
s:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	m.StepsLeft = b
	return
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	I = ap
	goto i
j:
	ar = m.G0
	u = ar - 16
	m.G0 = u
	J = *(*int32)(unsafe.Add(a, _consts[43]))
	if J == 0 {
		goto t
	}
	i = J
u:
	if i != 0 {
		goto v
	}
w:
	j = i
c:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if au == 1 {
		goto x
	}
y:
	if j == 0 {
		goto z
	}
	N = j + 328
A:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aA
B:
	w = O
C:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w+1400))))
	k = w
	P = base.B2i32(aC != 1)
	x = u
	goto k
D:
	aB = *(*int32)(unsafe.Add(a, uint32(i+328)))
	w = aB
	goto C
t:
	v = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	if v == 0 {
		j = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if K == 0 {
		j = d
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(K+12)))
	i = as
	goto u
v:
	at = *(*int32)(unsafe.Add(a, _consts[45]))
	if at == 0 {
		goto D
	}
	goto w
x:
	av = *(*int32)(unsafe.Add(a, _consts[46]))
	L = av + 616
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if aw != 0 {
		N = L
		goto A
	}
	goto y
z:
	ax = *(*int32)(unsafe.Add(a, _consts[46]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+32)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+328)))
	O = az
	goto B
l:
	if P != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if aE != 0 {
		goto E
	}
F:
	bA = *(*int64)(unsafe.Add(a, uint32(l+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(l+4)))
	Q = base.I32_wrap_i64(int64(uint64(bA*base.I64_extend_i32_u(c-aG)) >> 48))
	aH = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(Q)>>3)&8188+316)))
	if int32(uint32(aH)>>(uint(Q)%32))&1 == 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aI&2 != 0 {
		goto a
	}
	g = k + 1328
	goto m
E:
	aF = *(*int32)(unsafe.Add(a, uint32(l+36)))
	if aF != k {
		goto a
	}
	goto F
n:
	n = 0
	aK = m.G1
	if aK == 2 {
		goto G
	}
	T = n
	U = n
H:
	aR = m.G1
	if aR == 2 {
		goto I
	}
	o = n
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
	e = n
L:
	a0 = m.G1
	if a0 == 0 {
		goto M
	}
	A = T
	q = U
N:
	a3 = m.G1
	W = 0
	if base.B2i32(a3 == W)|base.B2i32(o == W) != 0 {
		goto O
	}
P:
	a5 = m.G1
	if a5 == 0 {
		goto Q
	}
	r = A
	B = q
R:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(o == 1) != 0 {
		goto S
	}
T:
	a8 = m.G1
	if a8 == 0 {
		goto U
	}
	Y = r
	Z = B
V:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(o == 2) != 0 {
		goto W
	}
X:
	bb = m.G1
	if bb == 0 {
		goto Y
	}
d:
	bl = m.G1
	if bl == 1 {
		goto s
	}
	goto o
G:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = aP
	U = aQ
	goto H
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = E
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = D
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	goto d
I:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	o = aX
	goto J
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	e = aZ
	goto L
M:
	if e == 0 {
		goto Z
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(a1) < uint32(y) {
		goto aa
	}
	if y == 0 {
		f = 1
		goto e
	}
	p = y << 1
	a2 = base.B2i32(1073741824 <= uint32(p))
	if 1073741824 <= uint32(p) {
		goto ab
	}
	f = p
e:
	z = f << 2
	V = z + 8
	if uint32(V) < uint32(z) {
		r = z
		B = f
		goto R
	}
	m.StepsLeft = b - 1
	h = Fn12773(m, e, V)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		Y = h
		Z = f
		goto V
	}
	if e == 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(h+4))) = f
aa:
	goto d
ab:
	A = a2
	q = p
	goto N
Z:
	f = 1
	goto e
ac:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto ad
O:
	m.StepsLeft = b - 1
	Fn5773(m, q, 4)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		C = A
		D = q
		E = 0
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5774(m, r, 8)
	a = m.M
	b = m.StepsLeft
	X = 1
	a7 = m.G1
	if a7 == X {
		C = r
		D = B
		E = X
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn5129(m, 25291913, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		C = Y
		D = Z
		E = 2
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bn<<2+s+8))) = c
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bo + 1
	goto a
q:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq | 512
	m.G0 = x + 16
	goto r
}
func Fn5686(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, J, K, L, N, O, j, P, Q, R, S, b, v, w, x, T int32
	var U, V, W, X, Y, Z, y, aa, ab, z, A, k, g, e, ac, f int32
	var ad, ae, B, af, ag, ah, ai, aj, C, ak, al, q, l, am, an, ao int32
	var ap, aq, ar, as, D, at, au, E, av, F, aw, ax, ay, az, aA, aB int32
	var aC, aD, G, aE, aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, n, s int32
	var aO, aP, aQ, o, aR, t, aS, aT, H, u, aU, aV, h, aW, I, d int32
	var aX, aY, aZ, a0, a1, a2, a3, p, a4, a5, a6 int32
	i = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	b = l0
	v = i
	w = i
	x = i
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	y = i
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	k = v
	g = w
	e = x
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	f = k
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
m:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(y == B) != 0 {
		goto n
	}
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	H = f
u:
	u = H
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	h = u
b:
	aW = m.G1
	if aW != 0 {
		goto x
	}
	I = 1
y:
	d = I
a:
	aX = m.G1
	if aX == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = P
	v = Q
	w = S
	x = R
	goto e
A:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	m.StepsLeft = c
	return 0
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	y = Z
	goto g
h:
	ab = m.G0
	z = ab - 16
	m.G0 = z
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	k = base.B2i32(A == 0)
	g = A
	e = z
	goto i
j:
	if k != 0 {
		h = k
		goto b
	}
	f = g & 31
	goto k
l:
	switch f {
	case 0, 26, 28, 29, 30:
		h = f
		goto b
	case 1:
		goto s
	case 2:
		goto q
	default:
		u = f
		goto v
	case 27:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e))) = 27
	goto m
n:
	af = m.G1
	if af == 2 {
		goto B
	}
	q = 25170590
	l = e
C:
	am = m.G1
	if am == 2 {
		goto D
	}
	D = 0
E:
	at = m.G1
	if at == 0 {
		goto F
	}
G:
	av = m.G1
	F = 0
	if base.B2i32(av == F)|base.B2i32(D == F) != 0 {
		goto H
	}
I:
	ax = m.G1
	if ax == 0 {
		goto J
	}
K:
	aH = m.G1
	if aH == 1 {
		goto A
	}
	goto o
B:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 8
	aj = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	al = *(*int32)(unsafe.Add(a, uint32(C)+4))
	q = ak
	l = al
	goto C
L:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 8
	goto K
D:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	D = as
	goto E
F:
	au = m.G0
	E = au - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	goto G
H:
	m.StepsLeft = c - 1
	Fn5127(m, q, l)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto L
	}
	goto I
J:
	m.StepsLeft = c - 1
	Fn5130(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	r = 1
	aK = *(*int32)(unsafe.Add(a, _consts[52]))
	if aK == b {
		d = r
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aL == 0 {
		h = r
		goto b
	}
	if g&8223 != 8194 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+68)))
	aN = *(*int32)(unsafe.Add(a, _consts[53]))
	if aM == aN {
		d = r
		goto a
	}
	n = 0
	s = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if s == n {
		o = n
		goto c
	}
	if s&3 != 0 {
		o = n
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if aO&31 != 2 {
		o = n
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+68)))
	o = base.B2i32(aQ != b)
c:
	d = o
	goto a
M:
	d = 0
	goto a
t:
	t = 1
	aS = *(*int32)(unsafe.Add(a, _consts[54]))
	if aS == b {
		d = t
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[53]))
	if aT == b {
		d = t
		goto a
	}
	H = t
	goto u
w:
	aV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aV == 0 {
		h = u
		goto b
	}
	d = 0
	goto a
x:
	I = h
	goto y
z:
	m.G0 = e + 16
	m.StepsLeft = c
	return d
}
func Fn5728(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, V, W, X, Y, Z, d, aa, ab, ac, ad, ae, af, e, A, o int32
	var B, C, D, ag, ah, ai, aj, ak, al, am, p, an, ao, E, q, i int32
	var ap, r, F, j, G, aq, s, H, ar, h, t, I, as, u, k, v int32
	var at, au, J, av, aw, ax, ay, K, az, L, aA, N, w, O, aB, f int32
	var x, l, n, aC, P, aD, Q, aE, aF, aG, aH, aI, y, z, aJ, R int32
	var aK, aL, aM, S, T, U, aN, aO, aP, aQ, aR, aS, g, aT, aU, aV int32
	c = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	e = l0
	A = c
	o = c
	B = c
	C = c
	D = c
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	p = c
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	q = B
	i = D
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	f = A
	x = o
	l = q
	n = C
k:
	aC = m.G1
	if f != 0 {
		goto l
	}
	P = 1
m:
	if P != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	y = x
	z = l
q:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
a:
	aM = m.G1
	if aM == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = aa
	A = ab
	o = af
	B = ac
	C = ad
	D = ae
	goto e
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = U
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	p = am
	goto g
h:
	ao = m.G0
	E = ao - 16
	m.G0 = E
	q = base.B2i32(e == 0)
	i = E
	goto i
j:
	if q != 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	r = 0
	F = *(*int32)(unsafe.Add(a, _consts[43]))
	if F == r {
		goto w
	}
	h = F
	t = o
x:
	I = h + 156
	if h != 0 {
		goto y
	}
z:
	u = t
	k = h
	v = I
c:
	at = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if at == 1 {
		goto A
	}
B:
	if k == 0 {
		goto C
	}
	K = k + 328
D:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	L = az
E:
	N = u
	w = v
	O = L
F:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	f = aB
	x = N
	l = O
	n = w
	goto k
G:
	aA = *(*int32)(unsafe.Add(a, uint32(h+328)))
	N = t
	w = I
	O = aA
	goto F
w:
	j = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	G = 156
	aq = base.B2i32(j == 0)
	if j == 0 {
		u = aq
		k = r
		v = G
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+28)))
	H = base.B2i32(s == 0)
	if s == 0 {
		u = H
		k = r
		v = G
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s+12)))
	h = ar
	t = H
	goto x
y:
	as = *(*int32)(unsafe.Add(a, _consts[45]))
	if as == 0 {
		goto G
	}
	goto z
A:
	au = *(*int32)(unsafe.Add(a, _consts[46]))
	J = au + 616
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if av != 0 {
		K = J
		goto D
	}
	goto B
C:
	aw = *(*int32)(unsafe.Add(a, _consts[46]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+32)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+328)))
	L = ay
	goto E
l:
	P = aC
	goto m
n:
	aD = m.G1
	Q = 0
	if base.B2i32(aD == Q)|base.B2i32(p == Q) != 0 {
		goto H
	}
I:
	aF = m.G1
	if aF == 0 {
		goto a
	}
	goto o
H:
	m.StepsLeft = b - 1
	Fn5729(m, l, e)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		S = x
		T = l
		U = 0
		goto b
	}
	goto I
p:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	y = aI
	z = aH
	goto q
r:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, e, y)
	a = m.M
	b = m.StepsLeft
	R = 1
	aK = m.G1
	if aK == R {
		S = y
		T = z
		U = R
		goto b
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	goto a
u:
	m.G0 = i + 16
	goto v
}
func Fn5763(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, e, c, d, z, Y, A, Z, B, f, C, D, l int32
	var E, n, g, F, G, o, aa, H, I, ab, J, ac, K, h, L, N int32
	var p, O, q, i, P, Q, r, R, j, S, T, s, U, t, k, V int32
	var W, u, X int32
	if l1 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1-4)))
	w = v & 3
	if w == 1 {
		goto b
	}
	x = -8
	if w != 0 {
		goto d
	}
	y = x
e:
	e = v&x + y
f:
	m.StepsLeft = b - 1
	Fn12771(m, l1)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(e) <= 8191 {
		goto g
	}
	if c == 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = I
	if I < c {
		goto h
	}
	K = 0 - c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = h - K
	if uint32(L) <= uint32(h) {
		goto j
	}
	N = 0
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == p {
		goto l
	}
	O = p
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	if h != p {
		goto i
	}
	q = l0 + 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	P = i - K
	if uint32(P) <= uint32(i) {
		goto o
	}
	Q = 0
p:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if i == r {
		goto q
	}
	R = r
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if i != r {
		goto n
	}
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = j - e
	if uint32(S) <= uint32(j) {
		goto s
	}
	T = 0
t:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == s {
		goto u
	}
	U = s
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	if j != s {
		goto a
	}
	t = l0 + 4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	V = k - e
	if uint32(V) <= uint32(k) {
		goto x
	}
	W = 0
y:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if k == u {
		goto z
	}
	X = u
A:
	*(*int32)(unsafe.Add(a, uint32(t))) = X
	if k != u {
		goto w
	}
c:
	m.StepsLeft = b
	return
b:
	e = 0
	goto f
d:
	y = -4
	goto e
g:
	d = c - e
	*(*int32)(unsafe.Add(a, _consts[55])) = d
	if 4294950912 < uint32(d+-8192) {
		goto c
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = z
	if z < d {
		goto B
	}
	B = 0 - d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = f - B
	if uint32(C) <= uint32(f) {
		goto D
	}
	D = 0
E:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == l {
		goto F
	}
	E = l
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	if f != l {
		goto C
	}
	n = l0 + 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	F = g - B
	if uint32(F) <= uint32(g) {
		goto I
	}
	G = 0
J:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = base.B2i32(g == o)
	if g == o {
		goto K
	}
	H = o
L:
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if aa == 0 {
		goto H
	}
	goto c
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + d
	A = l0 + 4
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + d
	m.StepsLeft = b
	return
D:
	D = C
	goto E
F:
	E = D
	goto G
I:
	G = F
	goto J
K:
	H = G
	goto L
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab + c
	J = l0 + 4
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + c
	goto a
j:
	N = L
	goto k
l:
	O = N
	goto m
o:
	Q = P
	goto p
q:
	R = Q
	goto r
s:
	T = S
	goto t
u:
	U = T
	goto v
x:
	W = V
	goto y
z:
	X = W
	goto A
}
func Fn6006(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var u, an, ao, ap, aq, ar, r, as, at, au, av, b, c, G, H, aw int32
	var ax, ay, az, aA, aB, aC, v, aD, w, x, aE, I, J, y, s, aF int32
	var K, aG, g, aH, aI, L, N, z, aJ, O, i, aK, aL, aM, aN, aO int32
	var j, aP, aQ, aR, aS, aT, aU, h, k, P, Q, R, S, aV, aW, aX int32
	var aY, aZ, a0, a1, T, a2, U, a3, a4, V, W, X, a5, a6, Y, a7 int32
	var A, B, C, o, Z, a8, a9, aa, ba, bb, ab, bc, bd, ac, D, be int32
	var bf, bg, bh, bi, bj, bk, l, bl, bm, bn, ad, bo, E, bp, d, f int32
	var bq, ae, af, ag, br, p, bs, q, F, bt, bu, ah, bv, ai, bw, aj int32
	var n, bx, ak, al, am, by, bz, bA, bB, bC, bD, t, bE, bF, bG int32
	u = 0
	an = m.G1
	if an == 2 {
		goto g
	}
	b = l0
	c = l1
	G = u
	H = u
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	v = u
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	w = G
	x = H
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	y = w
	s = x
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	z = y
p:
	aJ = m.G1
	O = 0
	if base.B2i32(aJ == O)|base.B2i32(v == O) != 0 {
		goto q
	}
	E = b
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	d = E
	f = z
a:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	F = f
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ai = d
w:
	bw = m.G1
	if bw != 0 {
		goto x
	}
	aj = ai ^ 1
y:
	n = aj
b:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	at = *(*int32)(unsafe.Add(a, uint32(r)+8))
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b = as
	c = av
	G = at
	H = au
	goto h
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = am
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	m.StepsLeft = e
	return 0
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	v = aC
	goto j
k:
	w = 0
	x = base.B2i32(b == c)
	goto l
m:
	if x != 0 {
		n = w
		goto b
	}
	I = 0
	J = base.B2i32(b == I)
	y = J
	s = J | base.B2i32(b&3 != I)
	goto n
o:
	if s != 0 {
		d = b
		f = y
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = base.B2i32(K&31 != 5)
	if K&31 != 5 {
		d = b
		f = aG
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	if g != aH {
		d = b
		f = g
		goto a
	}
	if c == 0 {
		d = b
		f = g
		goto a
	}
	if c&3 != 0 {
		d = b
		f = g
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI&31 != 5 {
		d = b
		f = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	N = base.B2i32(L != g)
	if L != g {
		d = b
		f = N
		goto a
	}
	z = N
	goto p
q:
	i = 0
	aK = m.G1
	if aK == 2 {
		goto A
	}
	h = b
	k = c
	P = i
	Q = i
	R = i
	S = i
B:
	aV = m.G1
	if aV == 2 {
		goto C
	}
	T = i
D:
	a2 = m.G1
	if a2 != 0 {
		goto E
	}
	U = h + 16
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if a3&32 != 0 {
		goto F
	}
	V = U
G:
	W = k + 16
	X = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if a5&32 != 0 {
		goto H
	}
	Y = W
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	A = X
	B = V
	C = Y
	o = 1
	Z = base.B2i32(X != a7)
J:
	a8 = m.G1
	if Z&base.B2i32(a8 == 0) != 0 {
		D = o
		goto e
	}
	a9 = m.G1
	aa = 0
	if base.B2i32(a9 == aa)|base.B2i32(T == aa) != 0 {
		goto K
	}
	ab = h
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	ac = o
N:
	D = ac
e:
	be = m.G1
	if be == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = m.G1
	if bo == 1 {
		ak = b
		al = z
		am = 0
		goto d
	}
	E = ad
	goto r
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h = aP
	k = aQ
	P = aU
	Q = aR
	R = aS
	S = aT
	goto B
P:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 24
	ad = 0
	goto f
C:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	T = a1
	goto D
E:
	A = P
	B = Q
	C = R
	o = S
	Z = i
	goto J
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = a4
	goto G
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = a6
	goto I
K:
	m.StepsLeft = e - 1
	ba = Fn9697(m, h, k)
	a = m.M
	e = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto P
	}
	ab = ba
	goto L
M:
	if ab == 0 {
		D = o
		goto e
	}
	m.StepsLeft = e - 1
	bd = Fn12407(m, B, C, A)
	a = m.M
	e = m.StepsLeft
	ac = base.B2i32(bd != 0)
	goto N
O:
	ad = D
	goto f
s:
	m.StepsLeft = e
	return E
t:
	ae = -1
	if d == 10 {
		n = ae
		goto b
	}
	if c == 10 {
		n = ae
		goto b
	}
	af = base.B2i32(d&255 == 14)
	if af == 0 {
		goto Q
	}
R:
	p = 1
	if c&255 == 14 {
		n = p
		goto b
	}
	if c == 0 {
		q = p
		goto c
	}
	if c&3 != 0 {
		q = p
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs&31 == 20 {
		n = p
		goto b
	}
	q = p
c:
	F = q
	goto u
Q:
	if s != 0 {
		q = af
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	br = base.B2i32(ag&31 != 20)
	if ag&31 != 20 {
		q = br
		goto c
	}
	goto R
v:
	m.StepsLeft = e - 1
	bu = Fn6007(m, d, c)
	a = m.M
	e = m.StepsLeft
	ah = 1
	bv = m.G1
	if bv == ah {
		ak = d
		al = F
		am = ah
		goto d
	}
	ai = bu
	goto w
x:
	aj = F
	goto y
z:
	m.StepsLeft = e
	return n
}
func Fn6026(m *base.Module, l0 int32) {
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
	var j, bc, Y, bd, k, s, t, be, u, bf, bg, bh, bi, bj, bk, D int32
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
	aD = *(*int32)(unsafe.Add(a, _consts[57]))
	p = aD
	goto l
m:
	R = 0
	m.StepsLeft = b - 1
	Fn5099(m, p, 25172258, R)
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
	aI = *(*int32)(unsafe.Add(a, _consts[56]))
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
	aZ = Fn10723(m, r, C, 2)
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
	Y = j >> 1
	bd = *(*int32)(unsafe.Add(a, _consts[56]))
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
	bw = Fn10743(m, E, F, G)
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
	bZ = Fn10729(m, v, J, 2)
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
func Fn6081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, H, I, J, K, L, i, N, O, P, Q, R, c, e, d, A int32
	var B, S, T, U, V, W, X, Y, f, Z, aa, C, j, g, ab, x int32
	var k, ac, D, y, ad, E, ae, af, ag, F, ah, h, ai, l, aj, n int32
	var ak, al, am, z, an, ao, G, ap, t, u, v, aq, ar, as, o, p int32
	var q, r, at, au, av, aw, ax, ay, s, az, aA, aB int32
	w = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = l1
	d = l2
	A = w
	B = w
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	f = w
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	j = A
	g = B
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	k = j
j:
	ac = m.G1
	if k != 0 {
		goto k
	}
	D = 1
l:
	y = 0
	ad = m.G1
	if base.B2i32(ad == y)|base.B2i32(f == y) != 0 {
		goto m
	}
	E = y
n:
	if E != 0 {
		goto o
	}
p:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	h = e
r:
	ai = m.G1
	if ai != 0 {
		goto s
	}
	l = base.B2i32(d == 0)
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	n = d
v:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
x:
	am = m.G1
	if am == 0 {
		G = n
		goto y
	}
	z = n
z:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	G = z
y:
	ap = m.G1
	if ap == 0 {
		goto C
	}
	t = h
	u = G
	v = l
b:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	as = m.G1
	if as == 0 {
		goto F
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
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = N
	e = R
	d = O
	A = P
	B = Q
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = r
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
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
	f = Y
	goto f
g:
	aa = m.G0
	C = aa - 16
	m.G0 = C
	j = base.B2i32(c == 0)
	g = C
	goto h
i:
	if j != 0 {
		t = e
		u = d
		v = j
		goto b
	}
	if c&3 != 0 {
		t = e
		u = d
		v = j
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&2048 != 0 {
		t = e
		u = d
		v = x
		goto b
	}
	k = base.B2i32(x&16415 != 16389)
	goto j
k:
	D = ac
	goto l
m:
	E = D
	goto n
o:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		o = e
		p = d
		q = k
		r = 0
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	ag = Fn7699(m, e, 8, 25247948, 3409)
	a = m.M
	b = m.StepsLeft
	F = 1
	ah = m.G1
	if ah == F {
		o = e
		p = d
		q = k
		r = F
		goto a
	}
	h = ag
	goto r
s:
	l = k
	goto t
u:
	if l != 0 {
		z = d
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	n = g + 4
	goto v
w:
	m.StepsLeft = b - 1
	Fn6021(m, h, 2952, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		o = h
		p = n
		q = l
		r = 2
		goto a
	}
	goto x
A:
	m.StepsLeft = b - 1
	Fn6021(m, h, 2953, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		o = h
		p = z
		q = l
		r = 3
		goto a
	}
	goto B
C:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
D:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		o = t
		p = u
		q = v
		r = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aC, aD, aE, aF, aG, j, aH, aI, aJ, aK, aL, c, k, D, E int32
	var F, aM, aN, aO, aP, aQ, aR, aS, q, aT, r, aU, aV, S, aW, T int32
	var U, aX, V, s, W, t, l, n, aY, X, u, aZ, a0, a1, a2, a3 int32
	var f, a4, a5, a6, a7, a8, a9, g, v, w, Y, Z, aa, ba, bb, bc int32
	var bd, be, bf, bg, G, bh, bi, x, ab, ac, bj, bk, bl, y, o, H int32
	var bm, ad, ae, bn, bo, d, bp, bq, af, h, I, z, J, br, ag, ah int32
	var ai, aj, bs, ak, al, am, an, ao, bt, ap, bu, bv, aq, ar, as, at int32
	var au, bw, bx, by, bz, bA, bB, i, bC, bD, bE, av, bF, e, bG, bH int32
	var A, aw, K, bI, bJ, ax, bK, ay, B, az, aA, aB, bL, bM, bN, L int32
	var N, O, P, Q, bO, bP, bQ, bR, bS, bT, p, bU, bV, bW int32
	var R int64
	C = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	c = l0
	k = l1
	D = l2
	E = C
	F = C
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
	r = base.B2i32(D == 0)
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	t = r
	l = E
	n = F
m:
	aY = m.G1
	X = 0
	if base.B2i32(aY == X)|base.B2i32(q == X) != 0 {
		goto n
	}
	e = t
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	K = l
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	ay = c
s:
	B = ay
	az = e
	aA = K
	aB = n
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
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aH
	k = aL
	D = aI
	E = aJ
	F = aK
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = Q
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = P
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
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
	r = D
	goto k
l:
	if r != 0 {
		B = c
		az = r
		aA = E
		aB = F
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, _consts[58]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S&32768 == 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	T = aW
y:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if U&32768 == 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k+28)))
	V = aX
A:
	s = T + V
	if 4 < uint32(s) {
		goto c
	}
	if uint32(s) <= 2 {
		goto c
	}
	W = s<<3 + 20
B:
	t = W
	l = s
	n = aV
	goto m
c:
	W = 40
	goto B
x:
	T = int32(uint32(S)>>16) & 15
	goto y
z:
	V = int32(uint32(U)>>16) & 15
	goto A
n:
	u = 0
	aZ = m.G1
	if aZ == 2 {
		goto C
	}
	g = n
	v = 8
	w = t
	Y = u
	Z = u
	aa = u
D:
	ba = m.G1
	if ba == 2 {
		goto E
	}
	G = u
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	y = Y
	o = Z
	H = aa
H:
	bm = m.G1
	ad = 0
	if base.B2i32(bm == ad)|base.B2i32(G == ad) != 0 {
		goto I
	}
	d = w
J:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto K
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if d&3 != 0 {
		I = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h&31 != 26 {
		I = h
		goto b
	}
	if h&127002 == 53274 {
		I = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h & -131078
	ah = h
	ai = af
	aj = o
L:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	ak = ah
	al = ai
	am = aj
	an = base.B2i32(bs&64 == 0)
M:
	if an != 0 {
		goto N
	}
	ao = 1
O:
	if ao != 0 {
		goto P
	}
Q:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		L = c
		N = t
		O = l
		P = n
		Q = 0
		goto a
	}
	e = av
	goto o
C:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = a4
	v = a9
	w = a5
	Y = a6
	Z = a7
	aa = a8
	goto D
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = au
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = H
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	av = 0
	goto d
E:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	G = bg
	goto F
G:
	bi = m.G0
	x = bi - 16
	m.G0 = x
	m.StepsLeft = b - 1
	ab = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ab
	ac = 12
	bj = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ac)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	y = x
	o = bl
	H = x + ac
	goto H
I:
	ae = 1
	m.StepsLeft = b - 1
	bn = Fn5662(m, o, g, v, ae, w, H)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ae {
		aq = g
		ar = v
		as = w
		at = o
		au = 0
		goto e
	}
	d = bn
	goto J
K:
	ak = g
	al = v
	am = o
	an = g
	goto M
b:
	z = int32(uint32(af-12) >> 2)
	J = 127
	br = base.B2i32(uint32(z) < uint32(J))
	if uint32(z) < uint32(J) {
		goto S
	}
	ag = J
T:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ag<<19 | 1610612736
	ah = I
	ai = z
	aj = br
	goto L
S:
	ag = z
	goto T
N:
	ao = bp
	goto O
P:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(G == 1) != 0 {
		goto U
	}
V:
	goto Q
U:
	m.StepsLeft = b - 1
	Fn5663(m, d)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bu = m.G1
	if bu == ap {
		aq = ak
		ar = al
		as = d
		at = am
		au = ap
		goto e
	}
	goto V
R:
	m.G0 = y + 16
	av = d
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	if 5 <= uint32(l) {
		goto W
	}
	aw = l
X:
	K = aw
	goto q
W:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bH | 32768
	A = e + 16
	R = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(A))) = R
	aw = A
	goto X
r:
	m.StepsLeft = b - 1
	bJ = Fn6034(m, e, c)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bK = m.G1
	if bK == ax {
		L = c
		N = e
		O = K
		P = n
		Q = ax
		goto a
	}
	ay = bJ
	goto s
u:
	m.StepsLeft = b - 1
	Fn6021(m, k, 2953, B)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		L = B
		N = az
		O = aA
		P = aB
		Q = 2
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return B
}
func Fn6100(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, S, T, U, V, W, d, X, Y, Z, aa, ab, ac, ad, u, l int32
	var v, n, o, p, q, ae, af, ag, ah, ai, aj, ak, r, al, w, x int32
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
	v = c
	n = c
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
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = X
	l = ad
	v = Y
	n = ac
	o = Z
	p = aa
	q = ab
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
	an = Fn6101(m, z)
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
	at = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn6099(m, k, 0)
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
func Fn6170(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, S, T, U, V, W, d, X, Y, Z, aa, ab, ac, ad, u, l int32
	var v, n, o, p, q, ae, af, ag, ah, ai, aj, ak, r, al, w, x int32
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
	v = c
	n = c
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
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = X
	l = ad
	v = Y
	n = ac
	o = Z
	p = aa
	q = ab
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
	an = Fn6101(m, z)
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
	at = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn6099(m, k, 0)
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
func Fn6267(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, b1, b2, b3, b4, b5, J, b6, b7, b8, b9, j, aJ, aK, aL, ca int32
	var cb, cc, cd, ce, cf, cg, k, ch, aM, aN, x, y, i, ci, aO, cj int32
	var aP, z, ck, cl, cm, cn, co, l, cp, cq, cr, cs, ct, cu, n, K int32
	var L, aQ, aR, aS, cv, cw, cx, cy, cz, cA, cB, ai, cC, cD, N, aT int32
	var aU, cE, cF, cG, O, A, aj, cH, aV, aW, cI, cJ, d, cK, cL, aX int32
	var o, ak, P, al, cM, aY, aZ, a0, a1, cN, a2, a3, a4, a5, a6, cO int32
	var a7, cP, cQ, a8, a9, ba, bb, bc, cR, cS, cT, cU, cV, cW, p, cX int32
	var cY, cZ, bd, c0, e, c1, be, am, bf, bg, bh, an, ao, c2, q, c3 int32
	var c4, c5, c6, c7, ap, c8, c9, da, f, bi, bj, db, dc, dd, de, df int32
	var dg, dh, bk, di, dj, aq, bl, ar, bm, dk, Q, dl, as, dm, dn, at int32
	var do, R, bn, au, dp, S, dq, dr, ds, bo, dt, du, T, dv, bp, dw int32
	var dx, U, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, av, dI, dJ, dK int32
	var bq, dL, dM, r, aw, ax, dN, B, dO, dP, dQ, dR, dS, s, dT, dU int32
	var dV, dW, dX, dY, t, V, W, br, bs, bt, dZ, d0, d1, d2, d3, d4 int32
	var d5, ay, d6, d7, X, bu, bv, d8, d9, ea, Y, C, az, eb, bw, bx int32
	var ec, ed, g, ee, ef, by, u, aA, Z, aB, eg, bz, bA, bB, bC, eh int32
	var bD, bE, bF, bG, bH, ei, bI, ej, ek, bJ, bK, bL, bM, bN, el, em int32
	var en, eo, ep, eq, v, er, es, et, bO, eu, c, ev, bP, ew, bQ, aa int32
	var ab, ex, w, ey, ez, eA, eB, eC, aC, eD, eE, eF, h, bR, bS, eG int32
	var eH, eI, eJ, eK, eL, eM, bT, eN, eO, aD, bU, aE, bV, eP, ac, eQ int32
	var aF, eR, eS, aG, eT, ad, bW, aH, eU, ae, eV, eW, eX, bX, eY, eZ int32
	var af, e0, bY, e1, e2, ag, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var aI, fd, fe, ff, fg, fh, bZ, fi, fj, b0, fk, D, E, F, G, H int32
	var fl, fm, fn, fo, fp, fq, ah, fr, fs, ft int32
	var fu, fv int64
	I = 0
	b1 = m.G1
	if b1 == 2 {
		goto n
	}
	j = l0
	aJ = I
	aK = I
	aL = I
o:
	ca = m.G1
	if ca == 2 {
		goto p
	}
	k = I
q:
	ch = m.G1
	if ch == 0 {
		goto r
	}
	x = aJ
	y = aK
	i = aL
s:
	ci = m.G1
	if y != 0 {
		goto t
	}
	aO = 1
u:
	if aO != 0 {
		goto v
	}
	r = j
	aw = x
	ax = y
w:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	c = aw
y:
	ev = m.G1
	if ev == 0 {
		goto z
	}
	aa = ax
	ab = i
A:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(k == 4) != 0 {
		goto D
	}
	b0 = aa
E:
	fk = m.G1
	if fk == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = b6
	aJ = b9
	aK = b7
	aL = b8
	goto o
a:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = H
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = D
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = G
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	m.StepsLeft = b
	return 0
p:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	k = cg
	goto q
r:
	aM = j << 2
	aN = aM + 12
	x = aN
	y = base.B2i32(base.B2i32(uint32(aN) < 513) == 0)
	i = aM
	goto s
t:
	aO = ci
	goto u
v:
	cj = m.G1
	aP = 0
	if base.B2i32(cj == aP)|base.B2i32(k == aP) != 0 {
		goto G
	}
	e = x
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	an = j
	ao = y
J:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(k == 1) != 0 {
		goto K
	}
L:
	dM = m.G1
	if dM == 0 {
		goto M
	}
	r = an
	aw = e
	ax = ao
	goto w
G:
	z = 0
	ck = m.G1
	if ck == 2 {
		goto N
	}
	n = z
	K = 57626
	L = x
	aQ = z
	aR = z
	aS = z
O:
	cv = m.G1
	if cv == 2 {
		goto P
	}
	ai = z
Q:
	cC = m.G1
	if cC == 0 {
		goto R
	}
	O = aQ
	A = aR
	aj = aS
S:
	cH = m.G1
	aV = 0
	if base.B2i32(cH == aV)|base.B2i32(ai == aV) != 0 {
		goto T
	}
	d = L
U:
	cK = m.G1
	cL = m.G1
	if cL != 0 {
		goto V
	}
	aX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if d&3 != 0 {
		ak = n
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o&31 != 26 {
		ak = o
		goto d
	}
	if o&127002 == 53274 {
		ak = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o & -131078
	aZ = o
	a0 = aX
	a1 = A
W:
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	a2 = aZ
	a3 = a0
	a4 = a1
	a5 = base.B2i32(cN&64 == 0)
X:
	if a5 != 0 {
		goto Y
	}
	a6 = 1
Z:
	if a6 != 0 {
		goto aa
	}
ab:
	cQ = m.G1
	if cQ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c0 = m.G1
	if c0 == 1 {
		D = j
		E = x
		F = y
		G = i
		H = 0
		goto a
	}
	e = bd
	goto H
N:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 24
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = cp
	K = cu
	L = cq
	aQ = cr
	aR = cs
	aS = ct
	goto O
g:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = bc
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aj
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	bd = 0
	goto f
P:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	ai = cB
	goto Q
R:
	cD = m.G0
	N = cD - 16
	m.G0 = N
	m.StepsLeft = b - 1
	aT = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aT
	aU = 12
	cE = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+aU)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+328)))
	O = N
	A = cG
	aj = N + aU
	goto S
T:
	aW = 1
	m.StepsLeft = b - 1
	cI = Fn5662(m, A, n, K, aW, L, aj)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == aW {
		a8 = n
		a9 = K
		ba = L
		bb = A
		bc = 0
		goto g
	}
	d = cI
	goto U
V:
	a2 = n
	a3 = K
	a4 = A
	a5 = n
	goto X
d:
	P = int32(uint32(aX-12) >> 2)
	al = 127
	cM = base.B2i32(uint32(P) < uint32(al))
	if uint32(P) < uint32(al) {
		goto ad
	}
	aY = al
ae:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aY<<19 | 1610612736
	aZ = ak
	a0 = P
	a1 = cM
	goto W
ad:
	aY = P
	goto ae
Y:
	a6 = cK
	goto Z
aa:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(ai == 1) != 0 {
		goto af
	}
ag:
	goto ab
af:
	m.StepsLeft = b - 1
	Fn5663(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cP = m.G1
	if cP == a7 {
		a8 = a2
		a9 = a3
		ba = d
		bb = a4
		bc = a7
		goto g
	}
	goto ag
ac:
	m.G0 = O + 16
	bd = d
	goto f
I:
	be = e + 8
	*(*int32)(unsafe.Add(a, uint32(be))) = j
	am = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = am
	bf = base.B2i32(i == am)
	if bf == am {
		goto ah
	}
	bh = bf
ai:
	an = bh
	ao = be
	goto J
ah:
	bg = e + 12
	base.MemoryFill(m, bg, int32(0), i)
	bh = bg
	goto ai
K:
	q = 0
	c3 = m.G1
	if c3 == 2 {
		goto aj
	}
	f = e
	bi = q
	bj = q
ak:
	db = m.G1
	if db == 2 {
		goto al
	}
	bk = q
am:
	di = m.G1
	if di == 0 {
		goto an
	}
	R = bi
	bn = q
	au = bj
ao:
	dp = m.G1
	if dp == 0 {
		goto ap
	}
	T = R
aq:
	dv = m.G1
	bp = 0
	if base.B2i32(dv == bp)|base.B2i32(bk == bp) != 0 {
		goto ar
	}
as:
	dx = m.G1
	if dx == 0 {
		goto at
	}
b:
	dA = m.G1
	if dA == 0 {
		goto au
	}
h:
	bq = 1
	dL = m.G1
	if dL == bq {
		D = an
		E = e
		F = ao
		G = i
		H = bq
		goto a
	}
	goto L
aj:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f = c8
	bi = c9
	bj = da
	goto ak
av:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(av))) = f
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	goto h
al:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bk = dh
	goto am
an:
	dj = m.G0
	aq = dj - 16
	m.G0 = aq
	bl = *(*int32)(unsafe.Add(a, _consts[43]))
	if bl == 0 {
		goto aw
	}
	Q = bl
ax:
	if Q != 0 {
		goto ay
	}
az:
	as = Q
i:
	m.StepsLeft = b - 1
	dm = Fn5645(m, as)
	a = m.M
	b = m.StepsLeft
	at = dm
aA:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(at+1400))))
	R = at
	bn = base.B2i32(do != 1)
	au = aq
	goto ao
aB:
	dn = *(*int32)(unsafe.Add(a, uint32(Q+328)))
	at = dn
	goto aA
aw:
	m.StepsLeft = b - 1
	ar = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ar
	if ar == 0 {
		as = q
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if bm == 0 {
		as = q
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	Q = dk
	goto ax
ay:
	dl = *(*int32)(unsafe.Add(a, _consts[45]))
	if dl == 0 {
		goto aB
	}
	goto az
ap:
	if bn != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if dq != 0 {
		goto aC
	}
aD:
	fu = *(*int64)(unsafe.Add(a, uint32(S+8)))
	ds = *(*int32)(unsafe.Add(a, uint32(S+4)))
	bo = base.I32_wrap_i64(int64(uint64(fu*base.I64_extend_i32_u(f-ds)) >> 48))
	dt = *(*int32)(unsafe.Add(a, uint32(S+int32(uint32(bo)>>3)&8188+316)))
	if int32(uint32(dt)>>(uint(bo)%32))&1 == 0 {
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if du&2 != 0 {
		goto b
	}
	T = R + 1328
	goto aq
aC:
	dr = *(*int32)(unsafe.Add(a, uint32(S+36)))
	if dr != R {
		goto b
	}
	goto aD
ar:
	m.StepsLeft = b - 1
	Fn5681(m, T)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto av
	}
	goto as
at:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(dy<<2+U+8))) = f
	dz = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dz + 1
	goto b
au:
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dB | 512
	m.G0 = au + 16
	goto h
M:
	m.StepsLeft = b
	return e
x:
	B = 0
	dO = m.G1
	if dO == 2 {
		goto aE
	}
	t = B
	V = 57626
	W = 16
	br = B
	bs = B
	bt = B
aF:
	dZ = m.G1
	if dZ == 2 {
		goto aG
	}
	ay = B
aH:
	d6 = m.G1
	if d6 == 0 {
		goto aI
	}
	Y = br
	C = bs
	az = bt
aJ:
	eb = m.G1
	bw = 0
	if base.B2i32(eb == bw)|base.B2i32(ay == bw) != 0 {
		goto aK
	}
	g = W
aL:
	ee = m.G1
	ef = m.G1
	if ef != 0 {
		goto aM
	}
	by = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if g&3 != 0 {
		aA = t
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u&31 != 26 {
		aA = u
		goto e
	}
	if u&127002 == 53274 {
		aA = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u & -131078
	bA = u
	bB = by
	bC = C
aN:
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	bD = bA
	bE = bB
	bF = bC
	bG = base.B2i32(eh&64 == 0)
aO:
	if bG != 0 {
		goto aP
	}
	bH = 1
aQ:
	if bH != 0 {
		goto aR
	}
aS:
	ek = m.G1
	if ek == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eu = m.G1
	if eu == 1 {
		D = r
		E = aw
		F = ax
		G = i
		H = 2
		goto a
	}
	c = bO
	goto y
aE:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 24
	dS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(s)))
	dU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = dT
	V = dY
	W = dU
	br = dV
	bs = dW
	bt = dX
	goto aF
k:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bN
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = az
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 24
	bO = 0
	goto j
aG:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	ay = d5
	goto aH
aI:
	d7 = m.G0
	X = d7 - 16
	m.G0 = X
	m.StepsLeft = b - 1
	bu = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bu
	bv = 12
	d8 = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+bv)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+328)))
	Y = X
	C = ea
	az = X + bv
	goto aJ
aK:
	bx = 1
	m.StepsLeft = b - 1
	ec = Fn5662(m, C, t, V, bx, W, az)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == bx {
		bJ = t
		bK = V
		bL = W
		bM = C
		bN = 0
		goto k
	}
	g = ec
	goto aL
aM:
	bD = t
	bE = V
	bF = C
	bG = t
	goto aO
e:
	Z = int32(uint32(by-12) >> 2)
	aB = 127
	eg = base.B2i32(uint32(Z) < uint32(aB))
	if uint32(Z) < uint32(aB) {
		goto aU
	}
	bz = aB
aV:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bz<<19 | 1610612736
	bA = aA
	bB = Z
	bC = eg
	goto aN
aU:
	bz = Z
	goto aV
aP:
	bH = ee
	goto aQ
aR:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(ay == 1) != 0 {
		goto aW
	}
aX:
	goto aS
aW:
	m.StepsLeft = b - 1
	Fn5663(m, g)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ej = m.G1
	if ej == bI {
		bJ = bD
		bK = bE
		bL = g
		bM = bF
		bN = bI
		goto k
	}
	goto aX
aT:
	m.G0 = Y + 16
	bO = g
	goto j
z:
	*(*int64)(unsafe.Add(a, uint32(c+4))) = 0
	bP = c + 12
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = ew | 262144
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	aa = bQ
	ab = bP
	goto A
B:
	w = 0
	ey = m.G1
	if ey == 2 {
		goto aY
	}
	h = c
	bR = w
	bS = w
aZ:
	eG = m.G1
	if eG == 2 {
		goto a0
	}
	bT = w
a1:
	eN = m.G1
	if eN == 0 {
		goto a2
	}
	ad = bR
	bW = w
	aH = bS
a3:
	eU = m.G1
	if eU == 0 {
		goto a4
	}
	af = ad
a5:
	e0 = m.G1
	bY = 0
	if base.B2i32(e0 == bY)|base.B2i32(bT == bY) != 0 {
		goto a6
	}
a7:
	e2 = m.G1
	if e2 == 0 {
		goto a8
	}
c:
	e5 = m.G1
	if e5 == 0 {
		goto a9
	}
l:
	fg = m.G1
	if fg == 1 {
		D = r
		E = c
		F = aa
		G = ab
		H = 3
		goto a
	}
	goto C
aY:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aC)))
	eE = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	h = eD
	bR = eE
	bS = eF
	goto aZ
ba:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = h
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	goto l
a0:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bT = eM
	goto a1
a2:
	eO = m.G0
	aD = eO - 16
	m.G0 = aD
	bU = *(*int32)(unsafe.Add(a, _consts[43]))
	if bU == 0 {
		goto bb
	}
	ac = bU
bc:
	if ac != 0 {
		goto bd
	}
be:
	aF = ac
m:
	m.StepsLeft = b - 1
	eR = Fn5645(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = eR
bf:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1400))))
	ad = aG
	bW = base.B2i32(eT != 1)
	aH = aD
	goto a3
bg:
	eS = *(*int32)(unsafe.Add(a, uint32(ac+328)))
	aG = eS
	goto bf
bb:
	m.StepsLeft = b - 1
	aE = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	if aE == 0 {
		aF = w
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	if bV == 0 {
		aF = w
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	ac = eP
	goto bc
bd:
	eQ = *(*int32)(unsafe.Add(a, _consts[45]))
	if eQ == 0 {
		goto bg
	}
	goto be
a4:
	if bW != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	eV = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if eV != 0 {
		goto bh
	}
bi:
	fv = *(*int64)(unsafe.Add(a, uint32(ae+8)))
	eX = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bX = base.I32_wrap_i64(int64(uint64(fv*base.I64_extend_i32_u(h-eX)) >> 48))
	eY = *(*int32)(unsafe.Add(a, uint32(ae+int32(uint32(bX)>>3)&8188+316)))
	if int32(uint32(eY)>>(uint(bX)%32))&1 == 0 {
		goto c
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if eZ&2 != 0 {
		goto c
	}
	af = ad + 1328
	goto a5
bh:
	eW = *(*int32)(unsafe.Add(a, uint32(ae+36)))
	if eW != ad {
		goto c
	}
	goto bi
a6:
	m.StepsLeft = b - 1
	Fn5681(m, af)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto ba
	}
	goto a7
a8:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(e3<<2+ag+8))) = h
	e4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = e4 + 1
	goto c
a9:
	e6 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e6 | 512
	m.G0 = aH + 16
	goto l
D:
	bZ = 4
	m.StepsLeft = b - 1
	fi = Fn5677(m, r, bZ)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		D = r
		E = c
		F = aa
		G = ab
		H = bZ
		goto a
	}
	b0 = fi
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0
	m.StepsLeft = b
	return c
}
func Fn6325(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ai, aj, ak, al, am, i, an, ao, ap, aq, d, v, D, w, ar int32
	var as, at, au, av, aw, ax, f, ay, az, E, c, aA, F, G, H, aB int32
	var aC, e, aD, j, aE, I, k, g, aF, l, aG, aH, J, aI, n, aJ int32
	var K, L, aK, x, y, aL, N, O, P, Q, R, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, S, aV, aW, z, o, aX, aY, aZ, a0, a1, a2, a3 int32
	var T, a4, a5, U, a6, V, a7, a8, a9, ba, bb, bc, bd, be, W, bf int32
	var bg, bh, bi, bj, X, A, bk, Y, Z, aa, ab, ac, bl, bm, bn, B int32
	var bo, bp, bq, br, bs, bt, ad, bu, bv, C, p, bw, bx, by, bz, bA int32
	var bB, bC, ae, bD, bE, af, bF, ag, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var ah, bO, bP, bQ, bR, bS, q, r, s, t, bT, bU, bV, bW, bX, bY int32
	var u, bZ, b0, b1 int32
	h = 0
	ai = m.G1
	if ai == 2 {
		goto b
	}
	d = l0
	v = h
	D = h
	w = h
c:
	ar = m.G1
	if ar == 2 {
		goto d
	}
	f = h
e:
	ay = m.G1
	if ay == 0 {
		goto f
	}
	c = D
g:
	aA = m.G1
	F = 0
	if base.B2i32(aA == F)|base.B2i32(f == F) != 0 {
		goto h
	}
	e = v
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	j = base.B2i32(e == -1)
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	k = e
	g = j
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	l = k
o:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	n = l
q:
	aJ = m.G1
	if n != 0 {
		goto r
	}
	K = 1
s:
	if K == 0 {
		X = n
		A = g
		goto t
	}
	L = n
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	x = L
	y = g
w:
	aL = m.G1
	if aL == 0 {
		goto x
	}
y:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	bj = m.G1
	if bj == 0 {
		goto B
	}
	X = x
	A = y
t:
	bk = m.G1
	if bk == 0 {
		goto C
	}
	B = d
D:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	bS = m.G1
	if bS == 0 {
		goto G
	}
	m.StepsLeft = b
	return
b:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = an
	v = ap
	D = aq
	w = ao
	goto c
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = t
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	m.StepsLeft = b
	return
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	f = ax
	goto e
f:
	az = m.G0
	E = az - 48
	m.G0 = E
	c = E
	goto g
h:
	G = 1
	H = 0
	m.StepsLeft = b - 1
	aB = Fn12493(m, d, G, H)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == G {
		q = d
		r = v
		s = w
		t = H
		goto a
	}
	e = aB
	goto i
j:
	j = w
	goto k
l:
	if j != 0 {
		x = e
		y = j
		goto w
	}
	I = e&-2 | base.B2i32(2 < d)
	k = base.B2i32(I == e)
	g = I
	goto m
n:
	if k != 0 {
		L = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	l = c + 32
	goto o
p:
	m.StepsLeft = b - 1
	aH = Fn12493(m, d, 2, l)
	a = m.M
	b = m.StepsLeft
	J = 1
	aI = m.G1
	if aI == J {
		q = d
		r = l
		s = g
		t = J
		goto a
	}
	n = aH
	goto q
r:
	K = aJ
	goto s
v:
	m.G0 = c + 48
	m.StepsLeft = b
	return
x:
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	if O == 0 {
		goto H
	}
	Q = O
I:
	if uint32(N) <= 76 {
		goto J
	}
	R = 0
K:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[16]))))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	aO = Fn12635(m, aM+28457888, aN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto y
H:
	P = 28757700
	*(*int32)(unsafe.Add(a, _consts[15])) = P
	Q = P
	goto I
J:
	R = N
	goto K
z:
	aQ = m.G1
	if aQ == 2 {
		goto L
	}
	z = 25208067
	o = c
M:
	aX = m.G1
	if aX == 2 {
		goto N
	}
	T = 0
O:
	a4 = m.G1
	if a4 == 0 {
		goto P
	}
Q:
	a6 = m.G1
	V = 0
	if base.B2i32(a6 == V)|base.B2i32(T == V) != 0 {
		goto R
	}
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
U:
	bi = m.G1
	if bi == 1 {
		q = d
		r = x
		s = y
		t = 2
		goto a
	}
	goto A
L:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 8
	aU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	aW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	z = aV
	o = aW
	goto M
V:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = o
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	goto U
N:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	T = a3
	goto O
P:
	a5 = m.G0
	U = a5 - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = o
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5127(m, z, o)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto V
	}
	goto S
T:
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
C:
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	if Z == 0 {
		goto W
	}
	ab = Z
X:
	if uint32(Y) <= 76 {
		goto Y
	}
	ac = 0
Z:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[16]))))
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.StepsLeft = b - 1
	bn = Fn12635(m, bl+28457888, bm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	B = c + 16
	goto D
W:
	aa = 28757700
	*(*int32)(unsafe.Add(a, _consts[15])) = aa
	ab = aa
	goto X
Y:
	ac = Y
	goto Z
E:
	bp = m.G1
	if bp == 2 {
		goto aa
	}
	C = 25208007
	p = B
ab:
	bw = m.G1
	if bw == 2 {
		goto ac
	}
	ae = 0
ad:
	bD = m.G1
	if bD == 0 {
		goto ae
	}
af:
	bF = m.G1
	ag = 0
	if base.B2i32(bF == ag)|base.B2i32(ae == ag) != 0 {
		goto ag
	}
ah:
	bH = m.G1
	if bH == 0 {
		goto ai
	}
aj:
	bR = m.G1
	if bR == 1 {
		q = B
		r = X
		s = A
		t = 3
		goto a
	}
	goto F
aa:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(ad)))
	bv = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	C = bu
	p = bv
	goto ab
ak:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = p
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 8
	goto aj
ac:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ae = bC
	goto ad
ae:
	bE = m.G0
	af = bE - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = p
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5127(m, C, p)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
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
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6341(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ao, ap, aq, ar, as, k, at, au, av, aw, ax, c, N, O, w int32
	var x, ay, az, aA, aB, aC, aD, aE, r, aF, aG, y, P, Q, aH, aI int32
	var z, l, s, aJ, aK, aL, aM, aN, f, g, h, aO, R, S, aP, aQ int32
	var aR, aS, aT, n, aU, aV, aW, aX, aY, A, B, t, o, T, aZ, a0 int32
	var a1, a2, a3, a4, a5, C, a6, a7, U, d, a8, V, a9, ba, u, bb int32
	var bc, bd, W, be, X, bf, Y, Z, bg, bh, bi, bj, bk, bl, p, bm int32
	var bn, bo, aa, bp, e, bq, ab, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var v, bA, bB, bC, bD, bE, bF, bG, bH, ac, ad, bI, bJ, ae, bK, bL int32
	var bM, bN, bO, bP, af, bQ, bR, bS, bT, bU, ag, ah, bV, ai, i, bW int32
	var aj, bX, ak, bY, D, E, F, G, bZ, al, b0, b1, am, b2, H, I int32
	var J, K, L, b3, b4, b5, b6, b7, b8, q, b9, ca, cb int32
	var an int64
	j = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	c = l0
	N = j
	O = j
	w = j
	x = j
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	r = j
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	l = N
	s = O
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	f = s
	g = w
	h = x
m:
	aO = m.G1
	R = 0
	if base.B2i32(aO == R)|base.B2i32(r == R) != 0 {
		goto n
	}
	e = l
o:
	bq = m.G1
	if bq != 0 {
		goto p
	}
	if e == 10 {
		D = e
		E = f
		F = g
		G = h
		goto b
	}
	ab = base.B2i32(e&1 == 0)
q:
	br = m.G1
	if ab|br == 0 {
		goto r
	}
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
	ai = e
t:
	i = ai
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	D = i
	E = f
	F = g
	G = h
b:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(r == 2) != 0 {
		goto w
	}
	am = c
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	N = ax
	O = au
	w = av
	x = aw
	goto g
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = L
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = K
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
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
	r = aE
	goto i
j:
	aG = m.G0
	y = aG - 16
	m.G0 = y
	m.StepsLeft = b - 1
	P = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P+28)))
	aH = *(*int32)(unsafe.Add(a, uint32(Q+248)))
	if aH == 0 {
		goto z
	}
	z = 2
A:
	m.G0 = y + 16
	l = z
	s = base.B2i32(z == 2)
	goto k
z:
	aI = *(*int32)(unsafe.Add(a, uint32(Q+244)))
	z = aI
	goto A
l:
	if s != 0 {
		D = l
		E = s
		F = w
		G = x
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aL = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aM = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	f = aN
	g = aK + aL
	h = aM
	goto m
n:
	S = 0
	aP = m.G1
	if aP == 2 {
		goto B
	}
	A = l
	B = f
	t = g
	o = h
	T = S
C:
	aZ = m.G1
	if aZ == 2 {
		goto D
	}
	C = S
E:
	a6 = m.G1
	if a6 == 0 {
		goto F
	}
	d = T
G:
	a8 = m.G1
	V = 0
	if base.B2i32(a8 == V)|base.B2i32(C == V) != 0 {
		goto H
	}
	u = t
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
K:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(C == 1) != 0 {
		goto L
	}
	X = o
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		H = l
		I = f
		J = g
		K = h
		L = 0
		goto a
	}
	e = aa
	goto o
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	A = aU
	B = aY
	t = aV
	o = aW
	T = aX
	goto C
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = Z
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = d
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	aa = 0
	goto c
D:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	C = a5
	goto E
F:
	a7 = m.G0
	U = a7 - 32
	m.G0 = U
	d = U
	goto G
H:
	m.StepsLeft = b - 1
	a9 = Fn6669(m, t, o, 128)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		Y = t
		Z = 0
		goto d
	}
	u = a9
	goto I
J:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	goto K
L:
	m.StepsLeft = b - 1
	bd = Fn5317(m, 4369, d, 4368, u)
	a = m.M
	b = m.StepsLeft
	W = 1
	be = m.G1
	if be == W {
		Y = u
		Z = W
		goto d
	}
	X = bd
	goto M
N:
	m.G0 = d + 32
	aa = X
	goto c
p:
	ab = f
	goto q
r:
	if !(e < 0) {
		i = int32(uint32(e) >> 1)
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 0 - e>>1
	m.StepsLeft = b
	return -1
s:
	bt = m.G1
	if bt == 2 {
		goto O
	}
	v = e
P:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto Q
	}
	ac = 0
R:
	if base.B2i32(bA == 0)|base.B2i32(ac == 0) != 0 {
		goto S
	}
	ae = v
T:
	bK = m.G1
	if bK == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = 1
	bV = m.G1
	if bV == ah {
		H = e
		I = f
		J = g
		K = h
		L = ah
		goto a
	}
	ai = ag
	goto t
O:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	v = bz
	goto P
V:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ad
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + af
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = v
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + af
	ag = 0
	goto e
Q:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ac = bH
	goto R
S:
	ad = 0
	m.StepsLeft = b - 1
	bI = Fn7510(m, v, ad)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto V
	}
	ae = bI
	goto T
U:
	ag = ae
	goto e
v:
	if 0 < i {
		goto W
	}
X:
	m.StepsLeft = b
	return i >> 31
W:
	aj = c + 36
	bX = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bX + i
	ak = c + 40
	bY = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bY - i
	goto X
w:
	al = 2
	m.StepsLeft = b - 1
	b0 = Fn10242(m, c, 3142, c, al)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		H = D
		I = E
		J = F
		K = G
		L = al
		goto a
	}
	am = b0
	goto x
y:
	m.StepsLeft = b
	return am
}
func Fn6360(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aE, aF, aG, aH, aI, C, aJ, aK, aL, e, ab, ac, aM, aN, aO int32
	var aP, aQ, aR, aS, f, aT, aU, aV, s, t, aW, ad, ae, D, aX, aY int32
	var aZ, a0, a1, u, a2, a3, a4, a5, d, g, v, E, a6, a7, a8, a9 int32
	var ba, bb, bc, h, bd, af, F, ag, be, bf, ah, bg, ai, aj, G, H int32
	var bh, ak, bi, bj, I, w, bk, bl, al, bm, am, bn, an, ao, ap, J int32
	var bo, aq, K, bp, bq, x, br, bs, bt, L, N, bu, bv, bw, bx, O int32
	var by, bz, bA, j, k, l, bB, bC, bD, bE, bF, bG, y, bH, bI, bJ int32
	var P, bK, c, bL, i, bM, bN, z, bO, ar, bP, bQ, Q, bR, bS, bT int32
	var as, R, A, bU, at, au, av, bV, S, n, bW, aw, bX, T, bY, U int32
	var bZ, b0, b1, b2, b3, ax, b4, b5, ay, az, b6, b7, b8, b9, ca, cb int32
	var cc, aA, cd, ce, V, aB, W, X, cf, aC, cg, ch, ci, cj, ck, cl int32
	var cm, cn, aD, co, cp, cq, cr, cs, ct, Y, cu, cv, cw, Z, cx, o int32
	var p, q, r, cy, cz, cA, cB, cC, cD, aa, cE, cF, cG int32
	B = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	e = l0
	ab = B
	ac = B
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	f = B
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	s = ab
	t = ac
k:
	aW = m.G1
	ad = 0
	if base.B2i32(aW == ad)|base.B2i32(f == ad) != 0 {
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
	as = c
w:
	R = Q
	A = as
x:
	bU = m.G1
	if A != 0 {
		goto y
	}
	at = 1
z:
	if at == 0 {
		S = R
		n = A
		goto A
	}
	au = R
	av = A
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	S = au
	n = av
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
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = aJ
	ab = aL
	ac = aK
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
	aU = *(*int32)(unsafe.Add(a, _consts[14]))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	s = aU
	t = aV
	goto k
l:
	ae = 2
	D = 0
	aX = m.G1
	if aX == ae {
		goto N
	}
	d = s
	g = t
	v = 3
	E = ae
O:
	a6 = m.G1
	if a6 == 2 {
		goto P
	}
	h = D
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	F = D
	ag = D
S:
	be = m.G1
	if be == 0 {
		goto T
	}
	ah = F
U:
	bg = m.G1
	if bg == 0 {
		goto V
	}
	G = d
	H = g
W:
	bh = m.G1
	ak = 0
	if base.B2i32(bh == ak)|base.B2i32(h == ak) != 0 {
		goto X
	}
Y:
	bj = m.G1
	if bj == 0 {
		goto Z
	}
	I = G
	w = H
aa:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 1) != 0 {
		goto ab
	}
	am = w
ac:
	bn = m.G1
	if bn == 0 {
		goto ad
	}
	ao = I
ae:
	ap = ao
	J = am
af:
	bo = m.G1
	if bo == 0 {
		goto ag
	}
	aq = ap
	K = J
ah:
	bp = m.G1
	if bp == 0 {
		goto ai
	}
	x = aq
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
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d = a2
	g = a3
	v = a4
	E = a5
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
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	h = bc
	goto Q
R:
	af = *(*int32)(unsafe.Add(a, uint32(g+12)))
	F = af
	ag = base.B2i32(af == 0)
	goto S
T:
	if ag != 0 {
		aq = d
		K = g
		goto ah
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if bf < 0 {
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
		ap = aj
		J = ai
		goto af
	}
	G = aj
	H = ai
	goto W
X:
	m.StepsLeft = b - 1
	Fn10227(m)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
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
	bl = Fn6345(m, w, v, E)
	a = m.M
	b = m.StepsLeft
	al = 1
	bm = m.G1
	if bm == al {
		j = I
		k = w
		l = al
		goto b
	}
	am = bl
	goto ac
ad:
	m.StepsLeft = b - 1
	an = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an))) = 6
	ao = an
	goto ae
ag:
	P = J
	goto c
ai:
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	x = bq
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5099(m, x, 25238697, 0)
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
	Fn10227(m)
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
	bx = *(*int32)(unsafe.Add(a, _consts[10]))
	O = bx
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5099(m, O, 27762336, 0)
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
		au = e
		av = c
		goto B
	}
	bN = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn5099(m, z, 25377262, 0)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bP = m.G1
	if bP == ar {
		o = z
		p = c
		q = i
		r = ar
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	bS = Fn7484(m, c)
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
	as = bS
	goto w
y:
	at = bU
	goto z
C:
	Z = 0
	goto d
D:
	aw = *(*int32)(unsafe.Add(a, uint32(S+8)))
	bX = base.B2i32(0 <= aw)
	if 0 <= aw {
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
	ay = U
	az = U
ax:
	b6 = m.G1
	if b6 == 2 {
		goto ay
	}
	aA = U
az:
	cd = m.G1
	if cd == 0 {
		goto aA
	}
	W = ay
	X = az
aB:
	cf = m.G1
	aC = 0
	if base.B2i32(cf == aC)|base.B2i32(aA == aC) != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = b5
	az = b4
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
	aD = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = X
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = W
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
	aA = cc
	goto az
aA:
	ce = m.G0
	V = ce - 16
	m.G0 = V
	m.StepsLeft = b - 1
	aB = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aB
	W = aB
	X = V
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn10226(m, W)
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
	ct = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = ct
	goto I
J:
	m.StepsLeft = b - 1
	Fn5099(m, Y, 27762336, 0)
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
func Fn6515(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ae, af, ag, ah, ai, aj, ak, c, al, am, an, ao, ap, aq, ar int32
	var d, as, q, at, au, F, G, H, r, av, I, aw, ax, i, ay, k int32
	var J, l, az, s, aA, aB, aC, aD, aE, t, aF, aG, aH, j, K, L int32
	var aI, aJ, aK, aL, aM, aN, aO, N, aP, O, aQ, n, o, aR, P, u int32
	var aS, aT, e, aU, v, Q, aV, R, S, aW, aX, aY, aZ, a0, a1, w int32
	var a2, a3, a4, T, U, a5, x, a6, f, a7, a8, a9, V, ba, bb, p int32
	var bc, bd, be, y, bf, z, bg, bh, bi, bj, bk, W, bl, bm, X, Y int32
	var bn, bo, bp, bq, br, bs, bt, Z, bu, bv, A, aa, B, C, bw, ab int32
	var bx, by, bz, bA, bB, bC, bD, bE, ac, bF, bG, bH, bI, bJ, bK, D int32
	var bL, bM, bN, g, h, bO, bP, bQ, bR, bS, ad, bT, bU, bV, bW, bX int32
	E = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	c = l0
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	d = E
h:
	as = m.G1
	if as != 0 {
		goto i
	}
	q = base.B2i32(c == 0)
j:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto k
	}
	if q != 0 {
		f = c
		goto b
	}
	if c&3 != 0 {
		f = c
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		f = c
		goto b
	}
	G = base.B2i32(F&16415 != 16389)
l:
	if G != 0 {
		goto m
	}
	H = 1
n:
	r = 0
	av = m.G1
	if base.B2i32(av == r)|base.B2i32(d == r) != 0 {
		goto o
	}
	I = r
p:
	if I != 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	l = c
t:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	x = l
v:
	a6 = m.G1
	if a6 == 0 {
		goto w
	}
	f = x
b:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
y:
	a9 = m.G1
	if a9 == 0 {
		goto z
	}
	V = f
A:
	ba = m.G1
	if ba == 0 {
		goto B
	}
	p = V
C:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
E:
	be = m.G1
	if be == 0 {
		goto F
	}
	y = p
G:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	D = y
K:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	c = ak
	goto f
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = h
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + ad
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = g
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ad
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
	d = ar
	goto h
i:
	q = E
	goto j
k:
	G = q
	goto l
m:
	H = at
	goto n
o:
	I = H
	goto p
q:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		g = c
		h = 0
		goto a
	}
	goto r
s:
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		V = i
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ay < 0 {
		y = i
		goto G
	}
	k = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if k == 0 {
		goto O
	}
	if 0 <= k+1073741824 {
		goto P
	}
	l = k
	goto t
O:
	m.StepsLeft = b
	return 2
P:
	J = 1
	m.StepsLeft = b
	return k<<(uint(J)%32) | J
u:
	s = 0
	aA = m.G1
	if aA == 2 {
		goto Q
	}
	j = l
	K = s
	L = s
R:
	aI = m.G1
	if aI == 2 {
		goto S
	}
	N = s
T:
	aP = m.G1
	if aP == 0 {
		goto U
	}
	n = K
	o = L
V:
	aR = m.G1
	P = 0
	if base.B2i32(aR == P)|base.B2i32(N == P) != 0 {
		goto W
	}
	e = n
X:
	aU = m.G1
	if aU == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	a5 = m.G1
	if a5 == U {
		g = l
		h = U
		goto a
	}
	x = T
	goto v
Q:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = aF
	K = aG
	L = aH
	goto R
Z:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	T = 0
	goto c
S:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	N = aO
	goto T
U:
	O = j >> 31
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	n = aQ
	o = O ^ j - O
	goto V
W:
	u = 1
	m.StepsLeft = b - 1
	aS = Fn4236(m, n, u, u)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == u {
		goto Z
	}
	e = aS
	goto X
Y:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&16384 != 0 {
		goto aa
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = o
	R = v
	S = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = S
	if j < 0 {
		goto ac
	}
ad:
	T = e
	goto c
aa:
	Q = v&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	R = Q
	S = o
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = R & -8193
	goto ad
w:
	m.StepsLeft = b
	return x
x:
	m.StepsLeft = b - 1
	Fn5243(m, f)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		g = f
		h = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	p = bb
	goto C
D:
	m.StepsLeft = b - 1
	Fn5099(m, p, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = p
		h = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	z = 0
	bg = m.G1
	if bg == 2 {
		goto ae
	}
	X = z
	Y = z
af:
	bn = m.G1
	if bn == 2 {
		goto ag
	}
	Z = z
ah:
	bu = m.G1
	if bu == 0 {
		goto ai
	}
	B = X
	C = Y
aj:
	bw = m.G1
	ab = 0
	if base.B2i32(bw == ab)|base.B2i32(Z == ab) != 0 {
		goto ak
	}
al:
	by = m.G1
	if by == 0 {
		goto am
	}
d:
	bI = m.G1
	if bI == 1 {
		g = y
		h = 4
		goto a
	}
	goto I
ae:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	bm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = bm
	Y = bl
	goto af
an:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = C
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = B
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	goto d
ag:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	Z = bt
	goto ah
ai:
	bv = m.G0
	A = bv - 16
	m.G0 = A
	m.StepsLeft = b - 1
	aa = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aa
	B = aa
	C = A
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn10226(m, B)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto an
	}
	goto al
am:
	m.G0 = C + 16
	goto d
J:
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	D = bK
	goto K
L:
	m.StepsLeft = b - 1
	Fn5099(m, D, 27762336, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = D
		h = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, am, an, ao, ap, aq, f, ar, as, at, au, av, c, e, d, J int32
	var K, aw, ax, ay, az, aA, aB, aC, k, aD, t, aE, aF, aG, aH, L int32
	var l, n, N, O, aI, P, u, aJ, aK, aL, aM, aN, o, aO, aP, aQ int32
	var aR, p, v, Q, R, aS, aT, aU, aV, aW, aX, aY, S, aZ, a0, a1 int32
	var w, x, a2, T, a3, a4, U, a5, a6, a7, a8, a9, ba, bb, q, bc int32
	var bd, be, V, bf, r, bg, s, bh, bi, W, bj, X, Y, y, bk, bl int32
	var z, bm, bn, bo, bp, bq, br, Z, bs, bt, g, h, bu, bv, bw, bx int32
	var by, bz, bA, A, bB, aa, bC, ab, ac, bD, bE, ad, bF, B, bG, bH int32
	var C, bI, bJ, ae, bK, bL, af, ag, ah, bM, bN, bO, bP, bQ, bR, ai int32
	var bS, bT, bU, bV, bW, D, bX, E, aj, ak, F, bY, bZ, al, G, H int32
	var I, b0, b1, b2, b3, b4, b5, i, b6, b7, b8 int32
	_ = bJ
	j = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	c = l0
	e = l1
	d = l2
	J = j
	K = j
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	k = j
j:
	aD = m.G1
	if aD != 0 {
		goto k
	}
	t = base.B2i32(d == 0)
l:
	aE = m.G1
	aF = m.G1
	if aF != 0 {
		goto m
	}
	if t != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+92)))
	aH = *(*int32)(unsafe.Add(a, uint32(c+88)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	l = aG + aH
	n = L
	N = base.B2i32(L != 2)
n:
	if N != 0 {
		goto o
	}
	O = 1
p:
	if O != 0 {
		goto q
	}
	s = n
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	X = d
t:
	Y = X
	y = s
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	z = Y
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
c:
	bW = m.G1
	if bW == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = ar
	e = as
	d = at
	J = av
	K = au
	goto h
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = I
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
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
	k = aC
	goto j
k:
	t = j
	goto l
m:
	l = J
	n = K
	N = t
	goto n
o:
	O = aE
	goto p
q:
	aI = m.G1
	P = 0
	if base.B2i32(aI == P)|base.B2i32(k == P) != 0 {
		goto A
	}
	r = n
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	s = r
	goto r
A:
	u = 0
	aJ = m.G1
	if aJ == 2 {
		goto D
	}
	p = l
	v = e
	Q = u
	R = u
E:
	aS = m.G1
	if aS == 2 {
		goto F
	}
	S = u
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	w = Q
	x = R
I:
	a2 = m.G1
	T = 0
	if base.B2i32(a2 == T)|base.B2i32(S == T) != 0 {
		goto J
	}
	U = p
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bf = m.G1
	if bf == 1 {
		G = d
		H = n
		I = 0
		goto a
	}
	r = V
	goto B
D:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aO
	v = aP
	Q = aR
	R = aQ
	goto E
M:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
	V = 0
	goto d
F:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	S = aY
	goto G
H:
	a0 = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	a1 = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	w = a0
	x = a1
	goto I
J:
	m.StepsLeft = b - 1
	a3 = Fn9554(m, w, p, v, x)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto M
	}
	U = a3
	goto K
L:
	V = U
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	Y = d
	y = r
	goto u
s:
	m.StepsLeft = b - 1
	bi = Fn9599(m, s, l, e)
	a = m.M
	b = m.StepsLeft
	W = 1
	bj = m.G1
	if bj == W {
		G = d
		H = s
		I = W
		goto a
	}
	X = bi
	goto t
v:
	bl = *(*int32)(unsafe.Add(a, uint32(c+68)))
	z = bl
	goto w
x:
	bn = m.G1
	if bn == 2 {
		goto N
	}
	g = y
	h = z
O:
	bu = m.G1
	if bu == 2 {
		goto P
	}
	A = 0
Q:
	bB = m.G1
	if h != 0 {
		goto R
	}
	aa = 1
S:
	if aa != 0 {
		goto T
	}
	B = g
U:
	bG = m.G1
	if bG == 0 {
		goto V
	}
	C = h
W:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(A == 1) != 0 {
		goto X
	}
Y:
	bL = m.G1
	if bL == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bV = m.G1
	if bV == 1 {
		G = z
		H = y
		I = 2
		goto a
	}
	goto c
N:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 8
	br = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	bt = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	g = bs
	h = bt
	goto O
e:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ah
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = af
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	goto b
P:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	A = bA
	goto Q
R:
	aa = bB
	goto S
T:
	bC = m.G1
	ab = 0
	if base.B2i32(bC == ab)|base.B2i32(A == ab) != 0 {
		goto Z
	}
	ad = g
aa:
	bF = m.G1
	if bF == 0 {
		goto b
	}
	B = ad
	goto U
Z:
	ac = 0
	m.StepsLeft = b - 1
	bD = Fn4656(m, g, ac)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		af = g
		ag = h
		ah = ac
		goto e
	}
	ad = bD
	goto aa
V:
	bH = *(*int32)(unsafe.Add(a, uint32(h+68)))
	C = bH & 16777215
	goto W
X:
	m.StepsLeft = b - 1
	bJ = Fn4656(m, B, C)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bK = m.G1
	if bK == ae {
		af = B
		ag = C
		ah = ae
		goto e
	}
	goto Y
y:
	D = c + 92
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	E = bX + e
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	aj = c + 96
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	F = ak - e
	*(*int32)(unsafe.Add(a, uint32(aj))) = F
	if e == ak {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+100)))
	bZ = base.I32_div_s(bY, int32(2))
	if E <= bZ {
		goto ab
	}
	if F == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+88)))
	base.MemoryCopy(m, al, E+al, F)
f:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
ab:
	goto z
}
func Fn6658(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aR, aS, aT, aU, aV, t, aW, aX, aY, aZ, c, i, ar, j, a0 int32
	var a1, a2, a3, a4, a5, a6, k, a7, e, a8, a9, as, at, T, u, l int32
	var ba, v, U, V, bb, au, bc, bd, av, be, aw, ax, bf, ay, w, W int32
	var bg, x, bh, bi, bj, bk, bl, y, bm, bn, bo, bp, z, X, az, Y int32
	var bq, br, bs, bt, bu, bv, bw, A, bx, by, B, bz, aA, Z, f, g int32
	var h, bA, d, bB, aB, aC, C, n, D, aa, bC, E, ab, ac, bD, aD int32
	var bE, bF, ad, bG, aE, bH, F, bI, ae, aF, aG, af, aH, aI, aJ, bJ int32
	var aK, ag, ah, ai, bK, bL, G, bM, aL, bN, bO, o, H, I, J, bP int32
	var bQ, bR, aj, ak, al, am, an, bS, bT, bU, bV, bW, bX, K, bY, bZ int32
	var b0, aM, aN, b1, L, b2, ao, ap, p, q, r, b3, b4, b5, aO, aP int32
	var aQ, b6, b7, aq, b8, b9, ca, N, O, P, Q, R, cb, cc, cd, ce int32
	var cf, cg, S, ch, ci, cj int32
	s = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	c = l0
	i = s
	ar = s
	j = s
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	k = s
i:
	a7 = m.G1
	if a7 != 0 {
		goto j
	}
	e = base.B2i32(c == 0)
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	T = i
	u = e
	l = j
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	V = T
o:
	bb = m.G1
	au = 0
	if base.B2i32(bb == au)|base.B2i32(k == au) != 0 {
		goto p
	}
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	av = V
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	w = av
	W = u
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	L = W
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	p = w
	q = L
	r = l
b:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	aO = p
	aP = q
	aQ = r
B:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	aq = c
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aW
	i = aZ
	ar = aY
	j = aX
	goto g
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = R
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = N
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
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
	k = a6
	goto i
j:
	e = ar
	goto k
l:
	if e != 0 {
		p = i
		q = e
		r = j
		goto b
	}
	if c&3 != 0 {
		p = i
		q = e
		r = j
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&31 != 12 {
		p = i
		q = e
		r = j
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	T = at
	u = at
	l = as
	goto m
n:
	v = T
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27762560 {
		av = v
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if U != 0 {
		v = U
		goto H
	}
	V = U
	goto o
p:
	m.StepsLeft = b - 1
	Fn5139(m, u, 27762560)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		N = c
		O = V
		P = u
		Q = l
		R = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = c + 20
	ax = l & 1
	if ax != 0 {
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = bf
J:
	w = ay
	W = ax
	goto u
I:
	ay = aw
	goto J
v:
	x = 0
	bh = m.G1
	if bh == 2 {
		goto K
	}
	z = w
	X = x
	az = x
	Y = x
L:
	bq = m.G1
	if bq == 2 {
		goto M
	}
	A = x
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
	B = az
P:
	bz = m.G1
	if B != 0 {
		goto Q
	}
	aA = 1
R:
	if aA != 0 {
		goto S
	}
	af = z
	aH = X
	aI = B
	aJ = Y
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	aK = af
	ag = aH
	ah = aI
	ai = aJ
V:
	bK = m.G1
	if bK == 0 {
		goto W
	}
	G = aK
X:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(A == 1) != 0 {
		goto Y
	}
Z:
	bO = m.G1
	if bO == 0 {
		goto aa
	}
	o = G
	H = ag
	I = ah
	J = ai
c:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	b1 = m.G1
	if b1 == aN {
		N = c
		O = w
		P = W
		Q = l
		R = aN
		goto a
	}
	L = aM
	goto w
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = bm
	X = bp
	az = bn
	Y = bo
	goto L
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = an
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ak
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	aM = 0
	goto e
M:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	A = bw
	goto N
O:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	B = base.B2i32(by&2 == 0)
	goto P
Q:
	aA = bz
	goto R
S:
	Z = z
	f = X
	g = B
	h = Y
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto af
	}
	C = Z
	n = f
	D = g
	aa = h
ag:
	bC = m.G1
	if bC == 0 {
		goto ah
	}
	ac = aa
ai:
	bD = m.G1
	aD = 0
	if base.B2i32(bD == aD)|base.B2i32(A == aD) != 0 {
		goto aj
	}
ak:
	bF = m.G1
	if bF == 0 {
		goto al
	}
	ad = ac
am:
	bG = m.G1
	if bG == 0 {
		goto an
	}
	aF = C
	aG = D
ao:
	af = aF
	aH = n
	aI = aG
	aJ = ad
	goto T
af:
	d = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if d == 2 {
		aK = d
		ag = f
		ah = g
		ai = h
		goto V
	}
	if d == 0 {
		o = d
		H = f
		I = g
		J = h
		goto c
	}
	if d&3 != 0 {
		o = d
		H = f
		I = g
		J = h
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if bB&31 != 12 {
		o = d
		H = f
		I = g
		J = h
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = aB & -2
	C = d
	n = aB
	D = aC
	aa = aC
	goto ag
ah:
	E = aa
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 27762560 {
		ad = E
		goto am
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if ab != 0 {
		E = ab
		goto ap
	}
	ac = ab
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5139(m, D, 27762560)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		aj = C
		ak = n
		al = D
		am = ac
		an = 0
		goto d
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aE = C + 20
	if n&1 == 0 {
		goto aq
	}
	F = aE
ar:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(F+9))))
	ae = bI & 2
	if ae != 0 {
		Z = F
		f = n
		g = ae
		h = ad
		goto ae
	}
	aF = F
	aG = ae
	goto ao
aq:
	bH = *(*int32)(unsafe.Add(a, uint32(aE)))
	F = bH
	goto ar
U:
	aM = af
	goto e
W:
	bL = *(*int32)(unsafe.Add(a, _consts[61]))
	G = bL
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5099(m, G, 25377368, 0)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bN = m.G1
	if bN == aL {
		aj = G
		ak = ag
		al = ah
		am = ai
		an = aL
		goto d
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5140(m, o, 25219230)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		aj = o
		ak = H
		al = I
		am = J
		an = 2
		goto d
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ao = L + 16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		aO = ao
		aP = L
		aQ = ap
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	m.StepsLeft = b
	return c
y:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25219230)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		N = c
		O = p
		P = q
		Q = r
		R = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b7 = *(*int32)(unsafe.Add(a, _consts[62]))
	aq = b7
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, aq, 25376276, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		N = aq
		O = aO
		P = aP
		Q = aQ
		R = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6662(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, V, W, X, Y, Z, f, aa, ab, ac, ad, n, A, B, C, ae int32
	var af, ag, ah, ai, aj, ak, o, al, am, p, q, an, D, r, E, F int32
	var G, ao, H, c, s, d, g, t, h, ap, aq, I, ar, as, at, J int32
	var K, u, i, v, au, j, w, x, av, L, aw, ax, N, ay, O, y int32
	var az, z, P, aA, Q, k, aB, R, S, T, U, aC, aD, aE, aF, aG int32
	var aH, l, aI, aJ, aK int32
	e = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	n = l0
	A = e
	B = e
	C = e
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	o = e
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	p = A
	q = C
h:
	an = m.G1
	if q != 0 {
		goto i
	}
	D = 1
j:
	if D == 0 {
		k = p
		goto a
	}
	r = n
	E = p
	F = B
	G = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = m.G1
	if ao == 0 {
		goto l
	}
	d = r
	g = E
	t = F
	h = G
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
o:
	aq = m.G1
	I = 0
	if base.B2i32(aq == I)|base.B2i32(o == I) != 0 {
		goto p
	}
q:
	as = m.G1
	if as == 0 {
		goto r
	}
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	u = g
	i = t
	v = h
u:
	au = m.G1
	if au == 0 {
		goto v
	}
	x = u
w:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	N = x
A:
	ay = m.G1
	if ay == 0 {
		goto B
	}
	Q = N
C:
	k = Q
a:
	aB = m.G1
	if aB == 0 {
		goto D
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
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = aa
	A = ab
	B = ad
	C = ac
	goto d
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = U
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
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
	o = ak
	goto f
g:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	p = 1
	q = am & 128
	goto h
i:
	D = an
	goto j
l:
	H = 0
	c = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if c == 2 {
		k = H
		goto a
	}
	if c == 0 {
		goto E
	}
	if c&3 != 0 {
		goto F
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&2048 != 0 {
		goto G
	}
	d = c
	g = H
	t = s
	h = s&31 - 5
	goto m
E:
	m.StepsLeft = b
	return 1
F:
	m.StepsLeft = b
	return 1
G:
	m.StepsLeft = b
	return 1
n:
	switch h {
	case 0:
		k = g
		goto a
	default:
	case 7:
		goto s
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25219230)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		R = g
		S = t
		T = h
		U = 0
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	J = *(*int32)(unsafe.Add(a, uint32(d+16)))
	K = J & -2
	u = K
	i = J
	v = K
	goto u
v:
	j = u
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 27762560 {
		N = j
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(j+52)))
	if w != 0 {
		j = w
		goto H
	}
	x = w
	goto w
x:
	m.StepsLeft = b - 1
	Fn5139(m, v, 27762560)
	a = m.M
	b = m.StepsLeft
	L = 1
	aw = m.G1
	if aw == L {
		R = x
		S = i
		T = v
		U = L
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	O = d + 20
	y = 1
	if i&y == 0 {
		goto I
	}
	z = O
J:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	aA = base.B2i32(P&128 == 0)
	if P&128 == 0 {
		r = z
		E = y
		F = i
		G = aA
		goto k
	}
	Q = y
	goto C
I:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	z = az
	goto J
D:
	m.StepsLeft = b
	return k
}
func Fn6777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, U, V, W, X, Y, g, Z, aa, ab, ac, h, k, w, x, ad int32
	var ae, af, ag, ah, ai, aj, p, ak, al, y, q, z, d, e, r, A int32
	var am, l, an, B, C, ao, D, ap, aq, E, F, s, ar, t, n, as int32
	var at, u, au, G, av, aw, H, I, J, ax, ay, az, aA, aB, aC, i int32
	var aD, aE, aF int32
	var aG, o, c, K, L, N, O, P, Q, R, S, j, v, T int64
	f = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	h = l0
	k = l1
	o = 0
	w = f
	x = f
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	p = f
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	d = w
	e = x
	r = f
	A = f
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	l = h
	j = o
j:
	an = m.G1
	if an|l == 0 {
		goto k
	}
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(p == D) != 0 {
		goto l
	}
	E = e
m:
	F = l
	s = E
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	t = F
	v = j
	n = s
a:
	as = m.G1
	if as == 0 {
		goto p
	}
	u = t
q:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	aw = m.G1
	if aw == 0 {
		goto t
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
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int64)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = Z
	k = aa
	o = aG
	w = ac
	x = ab
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 24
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
	p = aj
	goto f
g:
	al = m.G0
	y = al - 16
	m.G0 = y
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = q + 8
	d = y
	e = q
	r = z
	A = base.B2i32(uint32(z) < uint32(q))
	goto h
i:
	if A != 0 {
		t = h
		v = o
		n = e
		goto a
	}
	if uint32(k) < uint32(r) {
		t = h
		v = o
		n = e
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(h+e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	K = 40
	L = 65280
	N = 56
	O = 8
	P = 4278190080
	Q = 24
	R = 16711680
	S = int64(uint64(c)>>(uint(K)%64))&L | int64(uint64(c)>>(uint(N)%64)) | (int64(uint64(c)>>(uint(O)%64))&P | int64(uint64(c)>>(uint(Q)%64))&R) | (c&R<<(uint(Q)%64) | c&P<<(uint(O)%64) | (c&L<<(uint(K)%64) | c<<(uint(N)%64)))
	l = base.B2i32(1073741823 < uint64(S))
	j = S
	goto j
k:
	B = 1
	C = base.I32_wrap_i64(j) << (uint(B) % 32)
	F = C
	s = C | B
	goto n
l:
	m.StepsLeft = b - 1
	ap = Fn4279(m, j)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		H = l
		T = j
		I = e
		J = 0
		goto b
	}
	E = ap
	goto m
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return s
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	u = at
	goto q
r:
	m.StepsLeft = b - 1
	Fn5099(m, u, 25359034, d)
	a = m.M
	b = m.StepsLeft
	G = 1
	av = m.G1
	if av == G {
		H = u
		T = v
		I = n
		J = G
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6809(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, J, K, L, N, O, g, P, Q, R, S, T, c, l, w, x int32
	var y, U, V, W, X, Y, Z, aa, h, ab, ac, e, z, ad, ae, n int32
	var d, o, i, af, A, ag, ah, ai, B, aj, ak, C, p, al, D, am int32
	var E, an, f, ao, u, v, ap, aq, ar, q, as, at, F, G, au, av int32
	var aw, H, I, ax, r, s, t, ay, az, aA, aB, aC, aD, j, aE, aF int32
	var aG int32
	k = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	c = l0
	l = l1
	w = k
	x = k
	y = k
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	h = k
e:
	ab = m.G1
	if ab == 0 {
		goto f
	}
	n = l
	d = w
	o = x
	i = y
g:
	af = m.G1
	A = 0
	if base.B2i32(af == A)|base.B2i32(h == A) != 0 {
		goto h
	}
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	p = n
k:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	f = p
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	v = i
o:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
	q = f
q:
	as = m.G1
	at = m.G1
	if at != 0 {
		goto r
	}
	F = base.B2i32(q == 0)
s:
	if F != 0 {
		goto t
	}
	G = 1
u:
	if G != 0 {
		goto v
	}
	I = o
w:
	ax = m.G1
	if ax == 0 {
		goto x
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
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = P
	l = T
	w = Q
	x = S
	y = R
	goto c
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = t
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = o
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
	m.StepsLeft = b
	return 0
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = aa
	goto e
f:
	ac = m.G0
	e = ac - 16
	m.G0 = e
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e
	n = ae
	d = e
	o = z
	i = ad
	goto g
h:
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, c, d, n)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		r = n
		s = i
		t = 0
		goto a
	}
	goto i
j:
	ai = *(*int32)(unsafe.Add(a, uint32(c+8)))
	B = *(*int32)(unsafe.Add(a, uint32(ai - -64)))
	if B == 0 {
		goto y
	}
	C = B
z:
	p = C
	goto k
y:
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+36)))
	C = ak
	goto z
l:
	D = 0
	m.StepsLeft = b - 1
	am = Fn6810(m, c, p, -1, 10, D, D)
	a = m.M
	b = m.StepsLeft
	E = 1
	an = m.G1
	if an == E {
		r = p
		s = i
		t = E
		goto a
	}
	f = am
	goto m
n:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = u
	*(*int32)(unsafe.Add(a, uint32(u+4))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	v = u
	goto o
p:
	m.StepsLeft = b - 1
	aq = Fn6811(m, c, d)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		r = f
		s = v
		t = 2
		goto a
	}
	q = aq
	goto q
r:
	F = q
	goto s
t:
	G = as
	goto u
v:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	H = o
B:
	I = H
	goto w
A:
	m.StepsLeft = b - 1
	av = Fn6812(m, c, d)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		r = q
		s = v
		t = 3
		goto a
	}
	H = av
	goto B
x:
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn7023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, am, s, an, ao, ap, t, d, g, aq, ar, as, at int32
	var au, av, aw, u, ax, l, ay, v, h, az, w, N, aA, aB, x, O int32
	var aC, aD, y, P, aE, aF, Q, n, z, A, R, aG, aH, e, B, c int32
	var aI, aJ, o, aK, aL, aM, i, p, aN, S, aO, T, aP, aQ, C, aR int32
	var D, aS, U, E, aT, aU, aV, j, F, aW, V, aX, aY, W, aZ, G int32
	var a0, X, a1, a2, Y, H, f, I, k, Z, J, aa, ab, q, r, ac int32
	var ad, a3, ae, K, a4, a5, af, ag, ah, a6, a7, a8, a9, ba, bb, L int32
	var bc, bd, be int32
	ai = m.G1
	if ai == 2 {
		goto g
	}
	t = l0
	d = l1
	g = l2
h:
	aq = m.G1
	if aq == 2 {
		goto i
	}
	u = 0
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	B = t
	c = g
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	o = B
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	i = o
	p = d
p:
	aN = m.G1
	if i != 0 {
		goto q
	}
	S = 1
r:
	if S != 0 {
		goto s
	}
	D = i
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	U = D
	E = p
v:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	j = U
	F = E
x:
	aW = m.G1
	if j != 0 {
		goto y
	}
	V = 1
z:
	if V != 0 {
		goto A
	}
	X = j
B:
	a1 = m.G1
	if a1 == 0 {
		goto C
	}
D:
	a2 = m.G1
	if a2 == 0 {
		goto E
	}
	ae = c
F:
	K = ae
d:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
a:
	a5 = m.G1
	if a5 == 0 {
		goto H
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
	s = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = an
	d = ao
	g = ap
	goto h
e:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ah
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(L))) = af
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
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
	u = aw
	goto j
k:
	l = 0
	ay = m.G0
	v = ay - 16
	if 174 < uint32(g) {
		goto I
	}
	h = g
J:
	if h == 0 {
		e = l
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(az) <= uint32(h) {
		e = l
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	N = w + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if aA&1 == 0 {
		goto K
	}
	x = N
L:
	O = int32(uint32(h) >> 9)
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aC) <= uint32(O) {
		n = l
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = *(*int32)(unsafe.Add(a, uint32(aD+O<<2)))
	if y == 0 {
		n = l
		goto f
	}
	P = y + 20
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if aE&1 == 0 {
		goto M
	}
	Q = P
N:
	n = Q + h&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 12
	z = 0
	if n == z {
		e = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if A == 0 {
		e = z
		goto b
	}
	R = A + 16
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if aG&32 == 0 {
		e = R
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	e = aH
b:
	B = t - 36
	c = e
	goto l
I:
	h = int32(uint32(g) >> 4)
	goto J
K:
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	x = aB
	goto L
M:
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aF
	goto N
m:
	switch B {
	case 0:
	default:
		goto a
	case 2, 3:
		goto D
	}
	if d == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(uint32(aJ)>>8)&127 - 39
	goto n
o:
	switch o {
	case 0:
	default:
		goto a
	case 13:
		U = o
		E = d
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aM = *(*int32)(unsafe.Add(a, _consts[65]))
	i = aM
	p = aL
	goto p
q:
	S = aN
	goto r
s:
	aO = m.G1
	T = 0
	if base.B2i32(aO == T)|base.B2i32(u == T) != 0 {
		goto O
	}
	C = i
P:
	aR = m.G1
	if aR == 0 {
		goto Q
	}
R:
	D = C
	goto t
O:
	m.StepsLeft = b - 1
	aP = Fn10027(m, 25234696, 9)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		af = i
		ag = p
		ah = 0
		goto e
	}
	C = aP
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[65])) = C
	goto R
u:
	if D != p {
		goto a
	}
	K = c
	goto d
w:
	aU = *(*int32)(unsafe.Add(a, uint32(E+24)))
	aV = *(*int32)(unsafe.Add(a, _consts[66]))
	j = aV
	F = aU
	goto x
y:
	V = aW
	goto z
A:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(u == 1) != 0 {
		goto S
	}
	G = j
T:
	a0 = m.G1
	if a0 == 0 {
		goto U
	}
V:
	X = G
	goto B
S:
	m.StepsLeft = b - 1
	aY = Fn10027(m, 25255804, 9)
	a = m.M
	b = m.StepsLeft
	W = 1
	aZ = m.G1
	if aZ == W {
		af = j
		ag = F
		ah = W
		goto e
	}
	G = aY
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[66])) = G
	goto V
C:
	if X == F {
		K = c
		goto d
	}
	goto a
E:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if Y == 0 {
		goto W
	}
	H = 27763005
	f = c
	I = 9
	k = Y
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != Z {
		q = f
		r = k
		goto c
	}
	if Z == 0 {
		q = f
		r = k
		goto c
	}
	if I == 0 {
		q = f
		r = k
		goto c
	}
	J = 1
	aa = f + J
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ab != 0 {
		H = H + J
		f = aa
		I = I - J
		k = ab
		goto X
	}
	q = aa
	r = 0
c:
	ac = q
	ad = r
Y:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ad-a3 != 0 {
		goto a
	}
	ae = c + 10
	goto F
W:
	ac = c
	ad = 0
	goto Y
G:
	m.StepsLeft = b
	return K
H:
	m.StepsLeft = b
	return 0
}
func Fn7106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, l, n, o int32
	var g, H, I, ar, as, at, au, av, aw, ax, h, ay, J, e, p, az int32
	var aA, K, L, aB, i, aC, aD, N, q, aE, O, aF, aG, aH, aI, aJ int32
	var aK, aL, r, aM, aN, aO, aP, aQ, aR, aS, aT, P, aU, aV, Q, aW int32
	var aX, aY, aZ, a0, a1, R, a2, a3, a4, a5, a6, S, a7, s, a8, T int32
	var U, a9, ba, V, c, t, bb, bc, bd, u, j, be, W, bf, bg, bh int32
	var bi, bj, v, bk, bl, bm, bn, w, D, E, X, bo, bp, bq, br, bs int32
	var bt, bu, Y, bv, bw, F, bx, Z, by, bz, aa, bA, bB, bC, bD, bE int32
	var bF, bG, x, bH, bI, bJ, ab, ac, bK, k, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, G, bT, bU, bV, bW, bX, bY, bZ, b0, ad, b1, b2, b3, b4 int32
	var b5, b6, b7, ae, b8, b9, ca, cb, cc, cd, ce, cf, cg, af, ch, y int32
	var z, A, B, ci, cj, ck, cl, cm, cn, f, co, cp, cq int32
	C = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	l = l0
	n = l1
	o = l2
	g = l3
	H = C
	I = C
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	h = C
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	e = H
	p = I
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	i = p
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
	q = e
o:
	aE = m.G1
	O = 0
	if base.B2i32(aE == O)|base.B2i32(h == O) != 0 {
		goto p
	}
	s = q
q:
	a8 = m.G1
	if s != 0 {
		goto r
	}
	T = 1
s:
	if T == 0 {
		c = s
		t = i
		goto b
	}
	U = s
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	V = U
v:
	c = V
	t = i
b:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	u = g
	j = t
x:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	k = u
z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	af = l
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	l = al
	n = aq
	o = am
	g = an
	H = ao
	I = ap
	goto g
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = B
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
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
	h = ax
	goto i
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	e = J
	p = base.B2i32(J&2176 == 0)
	goto k
l:
	if p == 0 {
		goto F
	}
	K = 0
	L = base.B2i32(e&512 == K)
	if L == K {
		goto G
	}
	i = base.B2i32(e&64 == 0)
	goto m
F:
	aA = *(*int32)(unsafe.Add(a, _consts[68]))
	c = aA
	t = p
	goto b
G:
	aB = *(*int32)(unsafe.Add(a, _consts[69]))
	c = aB
	t = L
	goto b
n:
	if i != 0 {
		goto H
	}
	N = 10
I:
	q = N
	goto o
H:
	aD = base.B2i32(e&256 == 0)
	if e&256 == 0 {
		U = aD
		goto t
	}
	N = 11
	goto I
p:
	aF = m.G1
	if aF == 2 {
		goto J
	}
	r = q
K:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto L
	}
	P = 0
M:
	if base.B2i32(aM == 0)|base.B2i32(P == 0) != 0 {
		goto N
	}
	Q = r
O:
	aW = m.G1
	if aW == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G1
	if a7 == 1 {
		y = g
		z = q
		A = i
		B = 0
		goto a
	}
	s = S
	goto q
J:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	r = aL
	goto K
Q:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + R
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = r
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + R
	S = 0
	goto c
L:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = aT
	goto M
N:
	m.StepsLeft = b - 1
	aU = Fn4648(m, r)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto Q
	}
	Q = aU
	goto O
P:
	S = Q
	goto c
r:
	T = a8
	goto s
u:
	ba = *(*int32)(unsafe.Add(a, uint32(n+68)))
	V = ba
	goto v
w:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	u = bd
	j = bc
	goto x
y:
	W = 0
	bf = m.G1
	if bf == 2 {
		goto R
	}
	w = j
	D = u
	E = c
	X = W
S:
	bo = m.G1
	if bo == 2 {
		goto T
	}
	Y = W
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
	F = X
W:
	bx = m.G1
	Z = 0
	if base.B2i32(bx == Z)|base.B2i32(Y == Z) != 0 {
		goto X
	}
	aa = w
Y:
	bA = m.G1
	if bA == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = 1
	bK = m.G1
	if bK == ac {
		y = u
		z = c
		A = j
		B = ac
		goto a
	}
	k = ab
	goto z
R:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bk
	D = bl
	E = bm
	X = bn
	goto S
aa:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	ab = 0
	goto d
T:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	Y = bu
	goto U
V:
	bw = *(*int32)(unsafe.Add(a, _consts[7]))
	F = bw
	goto W
X:
	m.StepsLeft = b - 1
	by = Fn9554(m, F, w, D, E)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto aa
	}
	aa = by
	goto Y
Z:
	ab = aa
	goto d
A:
	bM = m.G1
	if bM == 2 {
		goto ab
	}
	G = k
ac:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto ad
	}
	ad = 0
ae:
	if base.B2i32(bT == 0)|base.B2i32(ad == 0) != 0 {
		goto af
	}
ag:
	b2 = m.G1
	if b2 == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		y = k
		z = c
		A = j
		B = 2
		goto a
	}
	goto B
ab:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	G = bS
	goto ac
ah:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + ae
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = G
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + ae
	goto e
ad:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ad = b0
	goto ae
af:
	m.StepsLeft = b - 1
	Fn8395(m, G)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ah
	}
	goto ag
C:
	m.StepsLeft = b - 1
	cf = Fn7105(m, l, n, o, k)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		y = k
		z = c
		A = j
		B = 3
		goto a
	}
	af = cf
	goto D
E:
	m.StepsLeft = b
	return af
}
func Fn7288(m *base.Module, l0 int32, l1 int32) int32 {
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
	if bH == 0 {
		goto s
	}
	d = w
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
	a8 = *(*int32)(unsafe.Add(a, _consts[70]))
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
	bb = Fn10027(m, 25246887, 7)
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
	*(*int32)(unsafe.Add(a, _consts[70])) = K
	goto ah
U:
	af = 0
	m.StepsLeft = b - 1
	bf = Fn11096(m, c, y, af, af, c)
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
	bj = Fn9649(m, z)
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
	bz = *(*int32)(unsafe.Add(a, _consts[43]))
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
	m.StepsLeft = b - 1
	al = Fn11174(m)
	a = m.M
	b = m.StepsLeft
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
	bE = Fn8492(m, i, v, U)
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
	d = e
	goto t
u:
	m.StepsLeft = b - 1
	bJ = Fn5505(m, d)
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
	bP = Fn5499(m, r)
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
	Fn7283(m, F, v)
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
	Fn5240(m, Y, 25269855)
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
func Fn7368(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, bT, bU, bV, bW, bX, aH, bY, bZ, c, aI, b0, b1, b2, b3, b4 int32
	var b5, b6, i, b7, b8, t, b9, aJ, G, ca, cb, cc, cd, ce, H, cf int32
	var cg, ch, u, aK, aL, ci, cj, ck, cl, cm, cn, co, aM, cp, cq, aN int32
	var I, d, cr, J, aO, K, aP, aQ, cs, n, aR, ct, L, N, cu, cv int32
	var O, aS, aT, cw, aU, aV, cx, P, cy, aW, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, Q, cI, cJ, cK, cL, cM, cN, v, cO, w, cP, R, cQ int32
	var cR, cS, cT, cU, S, cV, cW, cX, x, aX, aY, cY, cZ, c0, c1, c2 int32
	var c3, c4, aZ, c5, c6, a0, T, e, c7, U, a1, V, a2, a3, c8, o int32
	var a4, c9, W, X, da, db, Y, a5, a6, dc, a7, a8, dd, Z, de, a9 int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, aa, do, dp, dq, ba, dr, bb int32
	var ds, dt, y, du, z, dv, ab, dw, dx, dy, dz, dA, ac, dB, dC, dD int32
	var A, bc, bd, dE, dF, dG, dH, dI, dJ, dK, be, dL, dM, bf, ad, f int32
	var dN, ae, bg, af, bh, bi, dO, p, bj, dP, ag, ah, dQ, dR, ai, bk int32
	var bl, dS, bm, bn, dT, aj, dU, bo, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, ak, d4, d5, d6, d7, bp, d8, d9, B, ea, C, eb, al, ec, ed int32
	var ee, ef, eg, am, eh, ei, ej, D, bq, br, ek, el, em, en, eo, ep int32
	var eq, bs, er, es, bt, an, g, et, ao, bu, ap, bv, bw, eu, q, bx int32
	var ev, aq, ar, ew, ex, as, by, bz, ey, bA, bB, ez, at, eA, bC, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, au, eK, eL, eM, eN, bD, eO, eP int32
	var E, eQ, F, eR, av, eS, eT, eU, eV, eW, aw, eX, eY, eZ, r, bE int32
	var bF, e0, e1, e2, e3, e4, e5, e6, bG, e7, e8, bH, ax, h, e9, fa int32
	var ay, bI, az, bJ, bK, fb, s, bL, fc, aA, aB, fd, fe, aC, bM, bN int32
	var ff, bO, bP, fg, aD, fh, bQ, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var aE, fr, fs, ft, fu, bR, fv, fw, aF, fx, fy, j, k, l, fz, fA int32
	var fB, fC, fD, fE, bS, fF, fG, fH int32
	_, _, _, _, _ = cz, df, dV, eB, fi
	aG = 0
	bT = m.G1
	if bT == 2 {
		goto r
	}
	c = l0
	aI = aG
s:
	b0 = m.G1
	if b0 == 2 {
		goto t
	}
	i = aG
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	t = aI
w:
	b9 = m.G1
	aJ = 0
	if base.B2i32(b9 == aJ)|base.B2i32(i == aJ) != 0 {
		goto x
	}
y:
	cM = m.G1
	if cM == 0 {
		goto z
	}
	v = t
A:
	cO = m.G1
	if cO == 0 {
		goto B
	}
	w = v
C:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
E:
	bb = w
F:
	ds = m.G1
	if ds == 0 {
		goto G
	}
	y = bb
H:
	du = m.G1
	if du == 0 {
		goto I
	}
	z = y
J:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
L:
	bp = z
M:
	d8 = m.G1
	if d8 == 0 {
		goto N
	}
	B = bp
O:
	ea = m.G1
	if ea == 0 {
		goto P
	}
	C = B
Q:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
S:
	bD = C
T:
	eO = m.G1
	if eO == 0 {
		goto U
	}
	E = bD
V:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	F = E
X:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
Z:
	bR = F
aa:
	fv = m.G1
	if fv == 0 {
		goto ab
	}
	aF = c
ac:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(i == 5) != 0 {
		goto ad
	}
b:
	m.StepsLeft = b
	return
r:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	c = bY
	aI = bZ
	goto s
a:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = l
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = j
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = k
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	m.StepsLeft = b
	return
t:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	i = b6
	goto u
v:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+128))))
	if b8 != 1 {
		goto b
	}
	t = c + 8
	goto w
x:
	G = 0
	ca = m.G1
	if ca == 2 {
		goto ae
	}
	u = t
	aK = G
	aL = G
af:
	ci = m.G1
	if ci == 2 {
		goto ag
	}
	aM = G
ah:
	cp = m.G1
	if cp == 0 {
		goto ai
	}
	I = aK
	d = aL
aj:
	cr = m.G1
	if cr == 0 {
		goto ak
	}
	P = I
al:
	cy = m.G1
	aW = 0
	if base.B2i32(cy == aW)|base.B2i32(aM == aW) != 0 {
		goto am
	}
d:
	cB = m.G1
	if cB == 0 {
		goto an
	}
e:
	cL = m.G1
	if cL == 1 {
		j = c
		k = t
		l = 0
		goto a
	}
	goto y
ae:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+8))
	u = cf
	aK = ch
	aL = cg
	goto af
ao:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	goto e
ag:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aM = co
	goto ah
ai:
	cq = m.G0
	aN = cq - 16
	m.G0 = aN
	I = base.B2i32(u == 0)
	d = aN
	goto aj
ak:
	if I != 0 {
		goto d
	}
	J = 0
	aO = *(*int32)(unsafe.Add(a, _consts[43]))
	if aO == J {
		goto ap
	}
	n = aO
aq:
	aR = n + 156
	if n != 0 {
		goto ar
	}
as:
	L = n
	N = aR
f:
	m.StepsLeft = b - 1
	cu = Fn5645(m, L)
	a = m.M
	b = m.StepsLeft
	O = N
	aS = cu
at:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if aT != 0 {
		goto au
	}
	aU = 0
av:
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(aV)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aV)
	cx = aU & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cx)
	P = d + 4
	goto al
aw:
	cv = *(*int32)(unsafe.Add(a, uint32(n+328)))
	O = aR
	aS = cv
	goto at
ap:
	m.StepsLeft = b - 1
	K = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	aP = 156
	if K == 0 {
		L = J
		N = aP
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if aQ == 0 {
		L = J
		N = aP
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	n = cs
	goto aq
ar:
	ct = *(*int32)(unsafe.Add(a, _consts[45]))
	if ct == 0 {
		goto aw
	}
	goto as
au:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aT+8))))
	aU = cw
	goto av
am:
	m.StepsLeft = b - 1
	cz = Fn9485(m, u, 2845, P)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto ao
	}
	goto d
an:
	m.G0 = d + 16
	goto e
z:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c+129))))
	v = base.B2i32(cN != 1)
	goto A
B:
	if v != 0 {
		bb = v
		goto F
	}
	w = c + 32
	goto C
D:
	R = 0
	cQ = m.G1
	if cQ == 2 {
		goto ax
	}
	x = w
	aX = R
	aY = R
ay:
	cY = m.G1
	if cY == 2 {
		goto az
	}
	aZ = R
aA:
	c5 = m.G1
	if c5 == 0 {
		goto aB
	}
	T = aX
	e = aY
aC:
	c7 = m.G1
	if c7 == 0 {
		goto aD
	}
	Z = T
aE:
	de = m.G1
	a9 = 0
	if base.B2i32(de == a9)|base.B2i32(aZ == a9) != 0 {
		goto aF
	}
g:
	dh = m.G1
	if dh == 0 {
		goto aG
	}
h:
	ba = 1
	dr = m.G1
	if dr == ba {
		j = c
		k = w
		l = ba
		goto a
	}
	goto E
ax:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(S)))
	cW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	x = cV
	aX = cX
	aY = cW
	goto ay
aH:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	goto h
az:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aZ = c4
	goto aA
aB:
	c6 = m.G0
	a0 = c6 - 16
	m.G0 = a0
	T = base.B2i32(x == 0)
	e = a0
	goto aC
aD:
	if T != 0 {
		goto g
	}
	U = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[43]))
	if a1 == U {
		goto aI
	}
	o = a1
aJ:
	a4 = o + 156
	if o != 0 {
		goto aK
	}
aL:
	W = o
	X = a4
i:
	m.StepsLeft = b - 1
	da = Fn5645(m, W)
	a = m.M
	b = m.StepsLeft
	Y = X
	a5 = da
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a6 != 0 {
		goto aN
	}
	a7 = 0
aO:
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+13)) = uint16(a8)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(a8)
	dd = a7 & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dd)
	Z = e + 4
	goto aE
aP:
	db = *(*int32)(unsafe.Add(a, uint32(o+328)))
	Y = a4
	a5 = db
	goto aM
aI:
	m.StepsLeft = b - 1
	V = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	a2 = 156
	if V == 0 {
		W = U
		X = a2
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if a3 == 0 {
		W = U
		X = a2
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	o = c8
	goto aJ
aK:
	c9 = *(*int32)(unsafe.Add(a, _consts[45]))
	if c9 == 0 {
		goto aP
	}
	goto aL
aN:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a6+8))))
	a7 = dc
	goto aO
aF:
	m.StepsLeft = b - 1
	df = Fn9485(m, x, 2845, Z)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aH
	}
	goto g
aG:
	m.G0 = e + 16
	goto h
G:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c+132))))
	y = base.B2i32(dt != 1)
	goto H
I:
	if y != 0 {
		bp = y
		goto M
	}
	z = c + 104
	goto J
K:
	ab = 0
	dw = m.G1
	if dw == 2 {
		goto aQ
	}
	A = z
	bc = ab
	bd = ab
aR:
	dE = m.G1
	if dE == 2 {
		goto aS
	}
	be = ab
aT:
	dL = m.G1
	if dL == 0 {
		goto aU
	}
	ad = bc
	f = bd
aV:
	dN = m.G1
	if dN == 0 {
		goto aW
	}
	aj = ad
aX:
	dU = m.G1
	bo = 0
	if base.B2i32(dU == bo)|base.B2i32(be == bo) != 0 {
		goto aY
	}
j:
	dX = m.G1
	if dX == 0 {
		goto aZ
	}
k:
	d7 = m.G1
	if d7 == 1 {
		j = c
		k = z
		l = 2
		goto a
	}
	goto L
aQ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	dC = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	A = dB
	bc = dD
	bd = dC
	goto aR
a0:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = A
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aj
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 12
	goto k
aS:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	be = dK
	goto aT
aU:
	dM = m.G0
	bf = dM - 16
	m.G0 = bf
	ad = base.B2i32(A == 0)
	f = bf
	goto aV
aW:
	if ad != 0 {
		goto j
	}
	ae = 0
	bg = *(*int32)(unsafe.Add(a, _consts[43]))
	if bg == ae {
		goto a1
	}
	p = bg
a2:
	bj = p + 156
	if p != 0 {
		goto a3
	}
a4:
	ag = p
	ah = bj
l:
	m.StepsLeft = b - 1
	dQ = Fn5645(m, ag)
	a = m.M
	b = m.StepsLeft
	ai = ah
	bk = dQ
a5:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bl != 0 {
		goto a6
	}
	bm = 0
a7:
	bn = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+13)) = uint16(bn)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(bn)
	dT = bm & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(dT)
	aj = f + 4
	goto aX
a8:
	dR = *(*int32)(unsafe.Add(a, uint32(p+328)))
	ai = bj
	bk = dR
	goto a5
a1:
	m.StepsLeft = b - 1
	af = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	bh = 156
	if af == 0 {
		ag = ae
		ah = bh
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if bi == 0 {
		ag = ae
		ah = bh
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	p = dO
	goto a2
a3:
	dP = *(*int32)(unsafe.Add(a, _consts[45]))
	if dP == 0 {
		goto a8
	}
	goto a4
a6:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bl+8))))
	bm = dS
	goto a7
aY:
	m.StepsLeft = b - 1
	dV = Fn9485(m, A, 2846, aj)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a0
	}
	goto j
aZ:
	m.G0 = f + 16
	goto k
N:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+130))))
	B = base.B2i32(d9 != 1)
	goto O
P:
	if B != 0 {
		bD = B
		goto T
	}
	C = c + 56
	goto Q
R:
	al = 0
	ec = m.G1
	if ec == 2 {
		goto a9
	}
	D = C
	bq = al
	br = al
ba:
	ek = m.G1
	if ek == 2 {
		goto bb
	}
	bs = al
bc:
	er = m.G1
	if er == 0 {
		goto bd
	}
	an = bq
	g = br
be:
	et = m.G1
	if et == 0 {
		goto bf
	}
	at = an
bg:
	eA = m.G1
	bC = 0
	if base.B2i32(eA == bC)|base.B2i32(bs == bC) != 0 {
		goto bh
	}
m:
	eD = m.G1
	if eD == 0 {
		goto bi
	}
n:
	eN = m.G1
	if eN == 1 {
		j = c
		k = C
		l = 3
		goto a
	}
	goto S
a9:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(am)))
	ei = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(am)+8))
	D = eh
	bq = ej
	br = ei
	goto ba
bj:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(au))) = D
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 12
	goto n
bb:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bs = eq
	goto bc
bd:
	es = m.G0
	bt = es - 16
	m.G0 = bt
	an = base.B2i32(D == 0)
	g = bt
	goto be
bf:
	if an != 0 {
		goto m
	}
	ao = 0
	bu = *(*int32)(unsafe.Add(a, _consts[43]))
	if bu == ao {
		goto bk
	}
	q = bu
bl:
	bx = q + 156
	if q != 0 {
		goto bm
	}
bn:
	aq = q
	ar = bx
o:
	m.StepsLeft = b - 1
	ew = Fn5645(m, aq)
	a = m.M
	b = m.StepsLeft
	as = ar
	by = ew
bo:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	if bz != 0 {
		goto bp
	}
	bA = 0
bq:
	bB = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+13)) = uint16(bB)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(bB)
	ez = bA & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ez)
	at = g + 4
	goto bg
br:
	ex = *(*int32)(unsafe.Add(a, uint32(q+328)))
	as = bx
	by = ex
	goto bo
bk:
	m.StepsLeft = b - 1
	ap = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap
	bv = 156
	if ap == 0 {
		aq = ao
		ar = bv
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	if bw == 0 {
		aq = ao
		ar = bv
		goto o
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	q = eu
	goto bl
bm:
	ev = *(*int32)(unsafe.Add(a, _consts[45]))
	if ev == 0 {
		goto br
	}
	goto bn
bp:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bz+8))))
	bA = ey
	goto bq
bh:
	m.StepsLeft = b - 1
	eB = Fn9485(m, D, 2845, at)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bj
	}
	goto m
bi:
	m.G0 = g + 16
	goto n
U:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c+131))))
	E = base.B2i32(eP != 1)
	goto V
W:
	if E != 0 {
		bR = E
		goto aa
	}
	F = c + 80
	goto X
Y:
	av = 0
	eS = m.G1
	if eS == 2 {
		goto bs
	}
	r = F
	bE = av
	bF = av
bt:
	e0 = m.G1
	if e0 == 2 {
		goto bu
	}
	bG = av
bv:
	e7 = m.G1
	if e7 == 0 {
		goto bw
	}
	ax = bE
	h = bF
bx:
	e9 = m.G1
	if e9 == 0 {
		goto by
	}
	aD = ax
bz:
	fh = m.G1
	bQ = 0
	if base.B2i32(fh == bQ)|base.B2i32(bG == bQ) != 0 {
		goto bA
	}
c:
	fk = m.G1
	if fk == 0 {
		goto bB
	}
p:
	fu = m.G1
	if fu == 1 {
		j = c
		k = F
		l = 4
		goto a
	}
	goto Z
bs:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	r = eX
	bE = eZ
	bF = eY
	goto bt
bC:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = r
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 12
	goto p
bu:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bG = e6
	goto bv
bw:
	e8 = m.G0
	bH = e8 - 16
	m.G0 = bH
	ax = base.B2i32(r == 0)
	h = bH
	goto bx
by:
	if ax != 0 {
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if fa == 0 {
		goto c
	}
	ay = 0
	bI = *(*int32)(unsafe.Add(a, _consts[43]))
	if bI == ay {
		goto bD
	}
	s = bI
bE:
	bL = s + 156
	if s != 0 {
		goto bF
	}
bG:
	aA = s
	aB = bL
q:
	m.StepsLeft = b - 1
	fd = Fn5645(m, aA)
	a = m.M
	b = m.StepsLeft
	aC = aB
	bM = fd
bH:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aC
	bN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bN != 0 {
		goto bI
	}
	bO = 0
bJ:
	bP = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+13)) = uint16(bP)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(bP)
	fg = bO & 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(fg)
	aD = h + 4
	goto bz
bK:
	fe = *(*int32)(unsafe.Add(a, uint32(s+328)))
	aC = bL
	bM = fe
	goto bH
bD:
	m.StepsLeft = b - 1
	az = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = az
	bJ = 156
	if az == 0 {
		aA = ay
		aB = bJ
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(az+28)))
	if bK == 0 {
		aA = ay
		aB = bJ
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	s = fb
	goto bE
bF:
	fc = *(*int32)(unsafe.Add(a, _consts[45]))
	if fc == 0 {
		goto bK
	}
	goto bG
bI:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bN+8))))
	bO = ff
	goto bJ
bA:
	m.StepsLeft = b - 1
	fi = Fn9485(m, r, 2847, aD)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bC
	}
	goto c
bB:
	m.G0 = h + 16
	goto p
ab:
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = fw
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5732(m, aF)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		j = aF
		k = bR
		l = 5
		goto a
	}
	goto b
	goto b
}
func Fn7556(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ai, aj, ak, al, am, y, an, ao, d, c, ap, aq, ar, as, at int32
	var au, av, e, aw, ax, z, f, ay, A, g, az, B, C, aA, D, E int32
	var aB, aC, aD, aE, aF, F, aG, aH, i, G, aI, aJ, aK, aL, aM, aN int32
	var aO, H, aP, aQ, j, k, aR, I, aS, aT, J, aU, aV, aW, aX, aY int32
	var aZ, a0, K, a1, a2, a3, L, a4, v, a5, l, a6, a7, a8, a9, ba int32
	var bb, bc, bd, n, be, bf, bg, bh, bi, bj, bk, bl, N, O, bm, bn int32
	var P, bo, bp, bq, br, bs, bt, Q, bu, bv, bw, bx, by, R, S, bz int32
	var h, bA, bB, bC, bD, bE, bF, bG, bH, o, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, T, U, bQ, bR, V, bS, bT, bU, bV, bW, bX, W, bY, bZ int32
	var b0, b1, b2, X, b3, w, b4, Y, b5, b6, b7, b8, b9, Z, ca, cb int32
	var p, aa, cc, cd, ce, cf, cg, ch, ci, ab, cj, ck, q, r, cl, ac int32
	var cm, cn, ad, co, cp, cq, cr, cs, ct, cu, ae, cv, cw, cx, af, cy int32
	var ag, cz, s, t, u, cA, cB, cC, cD, cE, cF, ah, cG, cH, cI int32
	x = 0
	ai = m.G1
	if ai == 2 {
		goto j
	}
	d = l0
	c = l1
k:
	ap = m.G1
	if ap == 2 {
		goto l
	}
	e = x
m:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto n
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	f = d + 4
a:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	g = c + 4
b:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	B = base.B2i32(ay != az)
o:
	if B != 0 {
		goto p
	}
	C = 1
q:
	if C != 0 {
		goto r
	}
	l = d
s:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	h = l
u:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	w = c
w:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	ag = h
y:
	cz = m.G1
	if cz == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = an
	c = ao
	goto k
c:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = u
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = s
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = t
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	m.StepsLeft = b
	return 0
l:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	e = av
	goto m
n:
	B = x
	goto o
d:
	switch d {
	case 0:
		f = 28518452
		goto a
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	if d&1 != 0 {
		goto C
	}
	z = 28520028
D:
	f = z
	goto a
B:
	f = 28518448
	goto a
A:
	f = 28518444
	goto a
C:
	z = 28518380
	goto D
e:
	switch c {
	case 0:
		g = 28518452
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
	A = 28520028
H:
	g = A
	goto b
F:
	g = 28518448
	goto b
E:
	g = 28518444
	goto b
G:
	A = 28518380
	goto H
p:
	C = aw
	goto q
r:
	aA = m.G1
	D = 0
	if base.B2i32(aA == D)|base.B2i32(e == D) != 0 {
		goto I
	}
	v = d
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	l = v
	goto s
I:
	E = 0
	aB = m.G1
	if aB == 2 {
		goto L
	}
	i = d
	G = E
M:
	aI = m.G1
	if aI == 2 {
		goto N
	}
	H = E
O:
	aP = m.G1
	if aP == 0 {
		goto P
	}
	k = G
Q:
	aR = m.G1
	I = 0
	if base.B2i32(aR == I)|base.B2i32(H == I) != 0 {
		goto R
	}
	J = i
S:
	aU = m.G1
	if aU == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G1
	if a4 == 1 {
		s = d
		t = c
		u = 0
		goto c
	}
	v = L
	goto J
L:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	aH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = aG
	G = aH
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
	K = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = k
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	L = 0
	goto f
N:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	H = aO
	goto O
P:
	aQ = m.G0
	j = aQ - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	k = j
	goto Q
R:
	m.StepsLeft = b - 1
	aS = Fn4028(m, 2, k)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto U
	}
	J = aS
	goto S
T:
	m.G0 = k + 16
	L = J
	goto f
K:
	m.StepsLeft = b
	return v
t:
	a7 = m.G1
	if a7 == 2 {
		goto V
	}
	n = l
W:
	be = m.G1
	bf = m.G1
	if bf == 2 {
		goto X
	}
	N = 0
Y:
	if base.B2i32(be == 0)|base.B2i32(N == 0) != 0 {
		goto Z
	}
	P = n
aa:
	bo = m.G1
	if bo == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = 1
	bz = m.G1
	if bz == S {
		s = l
		t = c
		u = S
		goto c
	}
	h = R
	goto u
V:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	n = bd
	goto W
ac:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + Q
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = n
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + Q
	R = 0
	goto g
X:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	N = bl
	goto Y
Z:
	O = 1
	m.StepsLeft = b - 1
	bm = Fn7718(m, n, O)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == O {
		goto ac
	}
	P = bm
	goto aa
ab:
	R = P
	goto g
v:
	bB = m.G1
	if bB == 2 {
		goto ad
	}
	o = c
ae:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto af
	}
	T = 0
ag:
	if base.B2i32(bI == 0)|base.B2i32(T == 0) != 0 {
		goto ah
	}
	V = o
ai:
	bS = m.G1
	if bS == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b3 = m.G1
	if b3 == 1 {
		s = h
		t = c
		u = 2
		goto c
	}
	w = X
	goto w
ad:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	o = bH
	goto ae
ak:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + W
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = o
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + W
	X = 0
	goto h
af:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	T = bP
	goto ag
ah:
	U = 1
	m.StepsLeft = b - 1
	bQ = Fn7718(m, o, U)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == U {
		goto ak
	}
	V = bQ
	goto ai
aj:
	X = V
	goto h
x:
	Y = 0
	b5 = m.G1
	if b5 == 2 {
		goto al
	}
	p = h
	aa = Y
am:
	cc = m.G1
	if cc == 2 {
		goto an
	}
	ab = Y
ao:
	cj = m.G1
	if cj == 0 {
		goto ap
	}
	r = aa
aq:
	cl = m.G1
	ac = 0
	if base.B2i32(cl == ac)|base.B2i32(ab == ac) != 0 {
		goto ar
	}
	ad = p
as:
	co = m.G1
	if co == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cy = m.G1
	if cy == 1 {
		s = h
		t = w
		u = 3
		goto c
	}
	ag = af
	goto y
al:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	cb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	p = ca
	aa = cb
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
	ae = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = r
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	af = 0
	goto i
an:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ab = ci
	goto ao
ap:
	ck = m.G0
	q = ck - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	r = q
	goto aq
ar:
	m.StepsLeft = b - 1
	cm = Fn4028(m, 2, r)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto au
	}
	ad = cm
	goto as
at:
	m.G0 = r + 16
	af = ad
	goto i
z:
	m.StepsLeft = b
	return ag
}
func Fn7692(m *base.Module, l0 int32) int32 {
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
	var A, bj, bk, Y, Z, aa, ab, ac, bl, bm, bn, bo, bp, bq, h, br int32
	var bs, bt int32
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
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ac
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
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
	aQ = *(*int32)(unsafe.Add(a, _consts[26]))
	k = aQ
	l = K
	goto L
M:
	if k == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, _consts[27]))
	if aS == 0 {
		w = k
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	n = L
	goto N
S:
	w = 28502544
	goto d
O:
	m.StepsLeft = b - 1
	aU = Fn11228(m, n)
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
	be = Fn9464(m, y, o, z)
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
	bk = *(*int32)(unsafe.Add(a, uint32(A+4)))
	m.G0 = i + 16
	m.StepsLeft = b
	return bk
}
func Fn7710(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, Y, Z, aa, ab, ac, j, ad, ae, af, ag, b, B, C, k, ah int32
	var ai, aj, ak, al, am, an, s, ao, ap, D, t, e, aq, ar, E, as int32
	var F, u, f, at, G, v, au, av, aw, ax, ay, l, az, aA, aB, aC int32
	var n, w, x, y, aD, aE, aF, aG, aH, aI, aJ, aK, H, I, aL, aM int32
	var J, aN, aO, aP, aQ, aR, aS, aT, o, aU, aV, aW, K, aX, c, aY int32
	var L, aZ, N, O, P, Q, R, S, z, p, A, a0, g, h, q, a1 int32
	var T, a2, a3, U, V, W, X, a4, a5, a6, a7, a8, a9, r, ba, bb int32
	var bc int32
	i = 0
	Y = m.G1
	if Y == 2 {
		goto f
	}
	b = l0
	B = i
	C = i
	k = i
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	s = i
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	t = B
	e = C
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	u = t
	f = k
m:
	at = m.G1
	G = 0
	if base.B2i32(at == G)|base.B2i32(s == G) != 0 {
		goto n
	}
	c = u
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	R = b
	S = c
q:
	z = R
	p = S
	A = f
c:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	g = z
	h = p
	q = A
a:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = ad
	B = ag
	C = ae
	k = af
	goto g
d:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = X
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = W
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	m.StepsLeft = d
	return 0
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	s = an
	goto i
j:
	ap = m.G0
	D = ap - 16
	m.G0 = D
	t = base.B2i32(b&1 == 0)
	e = D
	goto k
l:
	if t == 0 {
		goto v
	}
	if b == 0 {
		goto b
	}
	if b&2 != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if ar&31 != 10 {
		goto b
	}
	z = b
	p = b
	A = k
	goto c
v:
	z = b
	p = b
	A = k
	goto c
b:
	E = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	as = *(*int32)(unsafe.Add(a, uint32(E+8)))
	F = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	u = F
	f = as
	goto m
n:
	v = 0
	au = m.G1
	if au == 2 {
		goto w
	}
	n = b
	w = 3345
	x = v
	y = v
x:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto y
	}
	H = v
z:
	if base.B2i32(aD == 0)|base.B2i32(H == 0) != 0 {
		goto A
	}
	J = n
B:
	aN = m.G1
	if aN == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = m.G1
	if aX == 1 {
		U = b
		V = u
		W = f
		X = 0
		goto d
	}
	c = K
	goto o
w:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = az
	w = aA
	x = aB
	y = aC
	goto x
D:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	K = 0
	goto e
y:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	H = aK
	goto z
A:
	I = 0
	m.StepsLeft = d - 1
	aL = Fn10930(m, n, w, x, y, 10, I)
	a = m.M
	d = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto D
	}
	J = aL
	goto B
C:
	K = J
	goto e
p:
	switch c - 2 {
	case 0, 8:
		goto E
	default:
	}
	if c&1 == 0 {
		goto F
	}
G:
	N = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	O = c
	P = N
H:
	Q = P + 8
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	R = Q
	S = O
	goto q
E:
	L = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	O = 2
	P = L
	goto H
F:
	if c == 0 {
		g = b
		h = c
		q = f
		goto a
	}
	if c&2 != 0 {
		g = b
		h = c
		q = f
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 != 10 {
		g = b
		h = c
		q = f
		goto a
	}
	goto G
r:
	m.G0 = e + 16
	m.StepsLeft = d
	return p
s:
	m.StepsLeft = d - 1
	Fn5165(m, g, 25219080, 25178195, h)
	a = m.M
	d = m.StepsLeft
	T = 1
	a2 = m.G1
	if a2 == T {
		U = g
		V = h
		W = q
		X = T
		goto d
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7725(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ad, ae, af, ag, ah, l, ai, aj, c, B, ak, al, am, an, ao int32
	var ap, aq, e, ar, n, as, at, C, D, o, au, E, av, aw, ax, ay int32
	var az, F, aA, aB, p, q, aC, aD, aE, aF, aG, aH, aI, aJ, G, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, H, aS, aT, aU, aV, aW, I, aX, aY int32
	var f, aZ, a0, a1, a2, a3, a4, a5, J, a6, k, a7, a8, a9, ba, bb int32
	var bc, bd, r, be, K, bf, bg, bh, L, N, bi, O, bj, bk, bl, P int32
	var bm, bn, bo, bp, bq, br, Q, bs, bt, bu, R, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, S, bG, bH, s, t, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, T, bQ, bR, bS, bT, bU, bV, bW, bX, U, bY, bZ, b0 int32
	var b1, b2, b3, V, b4, b5, W, b6, h, i, b7, b8, b9, ca, cb, cc int32
	var u, cd, ce, cf int32
	var cg, d, ch, ci, v, cj, g, X, Y, Z, aa, ab, w, x, ck, y float64
	var z, ac, cl, j float64
	A = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	c = l0
	B = A
	d = float64(0)
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	e = A
g:
	ar = m.G1
	if ar != 0 {
		goto h
	}
	n = base.B2i32(c == 0)
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	o = n
k:
	au = m.G1
	E = 0
	if base.B2i32(au == E)|base.B2i32(e == E) != 0 {
		goto l
	}
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	I = o
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	f = I
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
s:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	w = d
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
	x = w
w:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	y = x
y:
	bz = m.G1
	if bz == 0 {
		goto z
	}
	z = y
A:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
	ac = z
E:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	W = c
G:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	cg = *(*float64)(unsafe.Add(a, uint32(l)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = ai
	B = aj
	d = cg
	goto e
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = i
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = j
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	m.StepsLeft = b
	return float64(0)
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
	goto g
h:
	n = B
	goto i
j:
	if n == 0 {
		goto I
	}
J:
	C = 0
	D = base.B2i32(c&1 == C)
	if D == C {
		goto K
	}
	o = D
	goto k
I:
	at = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		I = at
		goto o
	}
	goto J
K:
	m.StepsLeft = b
	return base.F64_convert_i32_s(c >> 1)
l:
	av = m.G1
	if av == 2 {
		goto L
	}
	p = c
	q = 25187920
M:
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto N
	}
	G = 0
O:
	if base.B2i32(aC == 0)|base.B2i32(G == 0) != 0 {
		goto P
	}
Q:
	aL = m.G1
	if aL == 0 {
		goto R
	}
S:
	aV = m.G1
	if aV == 1 {
		h = o
		j = d
		i = 0
		goto a
	}
	goto m
L:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	aB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = aA
	q = aB
	goto M
T:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	goto S
N:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	G = aJ
	goto O
P:
	m.StepsLeft = b - 1
	Fn5162(m, p, q, 25253605)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto T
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
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	f = aY&31 - 4
	goto q
r:
	switch f {
	case 0:
		goto U
	case 1:
		z = d
		goto A
	default:
		ac = d
		goto E
	case 6:
	case 11:
		x = d
		goto w
	}
	goto s
U:
	ch = *(*float64)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b
	return ch
t:
	a1 = m.G1
	if a1 == 2 {
		goto V
	}
	k = c
	v = float64(0)
W:
	a7 = m.G1
	if a7 == 2 {
		goto X
	}
	r = 0
Y:
	be = m.G1
	K = 0
	if base.B2i32(be == K)|base.B2i32(r == K) != 0 {
		goto Z
	}
	g = v
aa:
	bg = m.G1
	bh = m.G1
	if bh != 0 {
		goto ab
	}
	L = base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000)))
ac:
	if L != 0 {
		goto ad
	}
	N = 1
ae:
	if N != 0 {
		goto af
	}
	Z = g
ag:
	bl = m.G1
	if bl == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = 1
	bv = m.G1
	if bv == R {
		h = f
		j = d
		i = R
		goto a
	}
	w = ab
	goto u
V:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	ci = *(*float64)(unsafe.Add(a, uint32(J)+4))
	k = a6
	v = ci
	goto W
c:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = P
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = k
	*(*float64)(unsafe.Add(a, uint32(Q)+4)) = aa
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	ab = float64(0)
	goto b
X:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	r = bd
	goto Y
Z:
	m.StepsLeft = b - 1
	cj = Fn4296(m, k)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		aa = v
		P = 0
		goto c
	}
	g = cj
	goto aa
ab:
	L = k
	goto ac
ad:
	N = bg
	goto ae
af:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(r == 1) != 0 {
		goto ai
	}
aj:
	bk = m.G1
	if bk != 0 {
		goto ak
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto al
	}
	X = math.Float64frombits(uint64(0x7ff0000000000000))
am:
	Y = X
an:
	Z = Y
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn5117(m, 25274016, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	bj = m.G1
	if bj == O {
		aa = g
		P = O
		goto c
	}
	goto aj
ak:
	Y = g
	goto an
al:
	X = math.Float64frombits(uint64(0xfff0000000000000))
	goto am
ah:
	ab = Z
	goto b
v:
	m.StepsLeft = b
	return w
x:
	m.StepsLeft = b - 1
	ck = Fn7722(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		h = f
		j = x
		i = 2
		goto a
	}
	y = ck
	goto y
z:
	m.StepsLeft = b
	return y
B:
	bB = m.G1
	if bB == 2 {
		goto ao
	}
	s = c
	t = 25187920
ap:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto aq
	}
	T = 0
ar:
	if base.B2i32(bI == 0)|base.B2i32(T == 0) != 0 {
		goto as
	}
at:
	bR = m.G1
	if bR == 0 {
		goto au
	}
av:
	b1 = m.G1
	if b1 == 1 {
		h = f
		j = z
		i = 3
		goto a
	}
	goto C
ao:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	bH = *(*int32)(unsafe.Add(a, uint32(S)+4))
	s = bG
	t = bH
	goto ap
aw:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = t
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	goto av
aq:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	T = bP
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5162(m, s, t, 25253605)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	V = 4
	m.StepsLeft = b - 1
	b4 = Fn7699(m, c, V, 25187920, 3505)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = f
		j = ac
		i = V
		goto a
	}
	W = b4
	goto G
H:
	cl = *(*float64)(unsafe.Add(a, uint32(W+12)))
	m.StepsLeft = b
	return cl
}
func Fn7880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var p, w, x, y, z, A, c, B, C, D, E, F, G, H, I, J int32
	var g, l, n, o, f, h, i, j, q, K, L, N, O, P, Q, R int32
	var r, S, T, k, U, s, V, W, b, X, t, u, Y, Z, aa, ab int32
	var ac, ad, ae, af, d, ag, ah, ai int32
	var v, aj, ak, al, am, an, ao, ap, aq int64
	p = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	g = l0
	l = l1
	n = l2
	o = l3
	f = l4
	h = l5
	i = l6
	j = l7
	q = p
b:
	K = m.G1
	if K == 2 {
		goto c
	}
	r = p
d:
	S = m.G1
	if S == 0 {
		goto e
	}
	k = q
f:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(r == s) != 0 {
		goto g
	}
	b = k
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 36
	A = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = B
	l = C
	n = D
	o = E
	f = F
	h = G
	i = H
	j = I
	q = J
	goto b
j:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 36
	m.StepsLeft = e
	return 0
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	r = R
	goto d
e:
	T = *(*int32)(unsafe.Add(a, uint32(g+204)))
	k = T
	goto f
g:
	m.StepsLeft = e - 1
	V = Fn7443(m, k, 8, 84, 4)
	a = m.M
	e = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto j
	}
	b = V
	goto h
i:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = v
	*(*int64)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2048
	aj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ak
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	t = g + 208
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y&32767 | Z<<15
	al = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = al
	am = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b+76))) = aq
	m.StepsLeft = e
	return b
}
func Fn7973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, D, E, F, G, e, H, I, J, K, L, i, l, j, f, g int32
	var N, O, P, Q, R, S, T, o, U, n, V, W, k, X, p, Y int32
	var Z, b, aa, q, r, s, ab, t, u, v, ac, w, d, x, ad, y int32
	var ae, z, A, af, ag, ah, ai, aj, ak, al, h, am, an, ao int32
	var B, ap, aq, ar int64
	C = m.G1
	if C == 2 {
		goto b
	}
	i = l0
	l = l1
	j = l2
	f = l3
	g = l4
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	o = 0
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	n = l
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	k = n
i:
	X = m.G1
	p = 0
	if base.B2i32(X == p)|base.B2i32(o == p) != 0 {
		goto j
	}
	b = k
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
a:
	af = m.G1
	if af == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	i = H
	l = I
	j = J
	f = K
	g = L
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
	h = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 20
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
	o = T
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(f+24))) = l
	n = base.B2i32(j == 0)
	goto g
h:
	if n != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i+204)))
	k = W
	goto i
j:
	m.StepsLeft = c - 1
	Y = Fn7443(m, k, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto n
	}
	b = Y
	goto k
l:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = B
	*(*int64)(unsafe.Add(a, uint32(b+12))) = B
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	ap = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aq
	q = i + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r + s
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	t = 28
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(u))) = s
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	v = b + 32
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac&32767 | ab<<15
	w = f + t
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	goto a
o:
	x = d + 28
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
	y = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if y != 0 {
		goto q
	}
	z = d
r:
	*(*int32)(unsafe.Add(a, uint32(x))) = z
	A = 12
	ar = *(*int64)(unsafe.Add(a, uint32(d+A)))
	*(*int64)(unsafe.Add(a, uint32(b+A))) = ar
	goto p
q:
	ae = *(*int32)(unsafe.Add(a, uint32(y+28)))
	z = ae
	goto r
m:
	m.StepsLeft = c
	return f
}
func Fn8225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, c, g, h, F int32
	var G, aj, ak, al, am, an, ao, ap, q, aq, ar, H, d, i, as, at int32
	var I, J, j, t, k, au, r, u, v, av, K, aw, ax, L, ay, N int32
	var az, O, aA, aB, w, x, P, l, n, o, aC, Q, aD, aE, R, S int32
	var y, T, aF, aG, aH, aI, aJ, aK, aL, U, aM, aN, z, s, aO, aP int32
	var aQ, aR, aS, aT, aU, V, aV, aW, W, aX, X, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, Y, a6, a7, a8, a9, ba, A, B, C, D, E, bb, bc int32
	var bd, be, bf, bg, p, bh, bi, bj int32
	e = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	c = l0
	g = e
	h = e
	F = e
	G = e
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	q = e
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	d = F
	i = G
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	j = g
	t = h
	k = d
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	v = t
l:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(q == K) != 0 {
		goto m
	}
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	L = v
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	l = j
	n = L
	o = k
a:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
s:
	aE = m.G1
	if aE == 0 {
		goto t
	}
	R = c
	S = l
	y = n
	T = o
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
w:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
y:
	ba = m.G1
	if ba == 0 {
		goto z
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
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = ae
	g = ai
	h = af
	F = ag
	G = ah
	goto d
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = E
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = B
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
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
	q = ap
	goto f
g:
	ar = m.G0
	H = ar - 16
	m.G0 = H
	d = base.B2i32(c == 0)
	i = H
	goto h
i:
	if d != 0 {
		l = g
		n = h
		o = d
		goto a
	}
	if c&3 != 0 {
		l = g
		n = h
		o = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 12 {
		l = g
		n = h
		o = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	J = I & -2
	j = I
	t = J
	k = J
	goto j
k:
	r = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 27867632 {
		L = r
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if u != 0 {
		r = u
		goto A
	}
	v = u
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, k, 27867632)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		A = c
		B = j
		C = v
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
	N = c + 20
	if j&1 != 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	O = az
C:
	aA = *(*int32)(unsafe.Add(a, uint32(O+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	w = *(*int32)(unsafe.Add(a, uint32(aB+44)))
	if w == 0 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		R = x
		S = j
		y = w
		T = k
		goto u
	}
	P = x
E:
	m.G0 = i + 16
	m.StepsLeft = b
	return P
B:
	O = N
	goto C
D:
	P = 2
	goto E
r:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25282722)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aD = m.G1
	if aD == Q {
		A = c
		B = l
		C = n
		D = o
		E = Q
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	goto w
x:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	z = 25224722
	s = i
G:
	aO = m.G1
	if aO == 2 {
		goto H
	}
	V = 0
I:
	aV = m.G1
	if aV == 0 {
		goto J
	}
K:
	aX = m.G1
	X = 0
	if base.B2i32(aX == X)|base.B2i32(V == X) != 0 {
		goto L
	}
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
O:
	a9 = m.G1
	if a9 == 1 {
		A = R
		B = S
		C = y
		D = T
		E = 2
		goto b
	}
	goto y
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	aN = *(*int32)(unsafe.Add(a, uint32(U)+4))
	z = aM
	s = aN
	goto G
P:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = s
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	goto O
H:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	V = aU
	goto I
J:
	aW = m.G0
	W = aW - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = s
	goto K
L:
	m.StepsLeft = b - 1
	Fn5127(m, z, s)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto P
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn5130(m)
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
func Fn8240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, P, Q, R, S, T, e, U, V, W, X, Y, Z, aa, b, j int32
	var p, q, B, r, C, ab, ac, ad, ae, af, ag, ah, s, ai, aj, k int32
	var l, n, ak, D, al, am, an, ao, ap, t, aq, ar, as, o, u, v int32
	var at, au, av, aw, ax, ay, az, aA, E, F, aB, aC, G, aD, aE, aF int32
	var aG, aH, aI, aJ, w, aK, aL, aM, H, aN, h, aO, f, x, aP, aQ int32
	var y, I, J, c, z, aR, A, aS, aT, K, aU, L, N, O, aV, aW int32
	var aX, aY, aZ, a0, g, a1, a2, a3 int32
	i = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	b = l0
	j = l1
	p = l2
	q = l3
	B = i
	r = i
	C = i
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	s = i
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	l = B
	n = C
i:
	ak = m.G1
	D = 0
	if base.B2i32(ak == D)|base.B2i32(s == D) != 0 {
		goto j
	}
	h = r
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	z = l
m:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(s == 1) != 0 {
		goto n
	}
	K = h
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 28
	T = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = U
	j = aa
	p = V
	q = W
	B = X
	r = Y
	C = Z
	goto e
b:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = O
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 28
	m.StepsLeft = d
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	s = ah
	goto g
h:
	aj = m.G0
	k = aj - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 2
	l = k + 12
	n = k
	goto i
j:
	al = m.G1
	if al == 2 {
		goto q
	}
	o = b
	u = j
	v = l
r:
	at = m.G1
	au = m.G1
	if au == 2 {
		goto s
	}
	E = 0
t:
	if base.B2i32(at == 0)|base.B2i32(E == 0) != 0 {
		goto u
	}
	G = o
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = m.G1
	if aN == 1 {
		L = l
		N = r
		O = 0
		goto b
	}
	h = H
	goto k
q:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	o = aq
	u = ar
	v = as
	goto r
x:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	H = 0
	goto c
s:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	E = aA
	goto t
u:
	F = 1
	m.StepsLeft = d - 1
	aB = Fn11038(m, o, u, F, v)
	a = m.M
	d = m.StepsLeft
	aC = m.G1
	if aC == F {
		goto x
	}
	G = aB
	goto v
w:
	H = G
	goto c
l:
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if h == 0 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if x == 0 {
		goto z
	}
	if x&3 != 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if aP&8223 != 8195 {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ&31 != 28 {
		c = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if y == 0 {
		c = b
		goto a
	}
	if y&3 != 0 {
		c = b
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if I&31 != 3 {
		c = b
		goto a
	}
	if I&8192 != 0 {
		goto C
	}
	J = b
D:
	c = J
a:
	z = c
	goto m
y:
	c = f
	goto a
z:
	c = f
	goto a
A:
	c = f
	goto a
B:
	c = f
	goto a
C:
	J = f
	goto D
n:
	A = 1
	m.StepsLeft = d - 1
	aS = Fn8160(m, h, b, z, 10, j, p, q, A)
	a = m.M
	d = m.StepsLeft
	aT = m.G1
	if aT == A {
		L = z
		N = h
		O = A
		goto b
	}
	K = aS
	goto o
p:
	m.G0 = n + 16
	m.StepsLeft = d
	return K
}
func Fn8243(m *base.Module, l0 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, _consts[71]))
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
	r = 27867568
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
	m.StepsLeft = b - 1
	Q = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Q
	aQ = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+328)))
	F = aS
	G = E
	goto E
F:
	m.StepsLeft = b - 1
	aU = Fn5676(m, F, C, D, r)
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
	Fn11186(m, c, d, e)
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
	Fn5669(m, c, o)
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
	bl = Fn7661(m, h, c, 2)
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
func Fn8244(m *base.Module, l0 int32) int32 {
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
	aI = *(*int32)(unsafe.Add(a, _consts[71]))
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
	t = 27867568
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
	m.StepsLeft = b - 1
	X = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = X
	a3 = *(*int32)(unsafe.Add(a, uint32(X+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+328)))
	I = a5
	J = H
	goto G
H:
	m.StepsLeft = b - 1
	a7 = Fn5676(m, I, F, G, t)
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
	Fn11186(m, c, d, e)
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
	Fn5669(m, c, o)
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
	Fn7662(m, p, v)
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
	bT = Fn10915(m, p, 3329, P, q)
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
func Fn8252(m *base.Module, l0 int32, l1 int32) int32 {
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
	a3 = Fn10050(m, g)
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
	a8 = Fn10047(m, d)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	a9 = Fn8151(m, d)
	a = m.M
	b = m.StepsLeft
	r = a9
	goto J
K:
	m.StepsLeft = b - 1
	Fn8165(m, 25209409, q, r)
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
	be = Fn10062(m, j)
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
	Fn8165(m, 25209409, q, j)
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
	bG = Fn8257(m, A, e, 0)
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
	C = 25216374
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
	b2 = Fn9570(m, C)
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
	Fn8156(m, Y, V, W)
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
func Fn8297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, N, O, P, Q, R, e, S, T, U, V, W, c, j, k, u int32
	var v, X, Y, Z, aa, ab, ac, ad, o, ae, w, x, p, f, af, y int32
	var ag, ah, q, ai, aj, ak, z, A, al, am, l, B, an, d, r, ao int32
	var ap, aq, ar, as, at, C, D, s, E, au, av, F, G, aw, g, h int32
	var H, t, ax, ay, I, az, aA, J, K, L, aB, aC, aD, aE, aF, aG int32
	var i, aH, aI, aJ int32
	_, _, _ = aq, ar, ay
	n = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	j = l1
	k = l2
	u = n
	v = n
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	o = n
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	p = u
	f = v
h:
	af = m.G1
	y = 0
	if base.B2i32(af == y)|base.B2i32(o == y) != 0 {
		goto i
	}
	q = p
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	H = c
	t = q
l:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(o == 1) != 0 {
		goto m
	}
n:
	aA = m.G1
	if aA == 0 {
		goto o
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
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = S
	j = W
	k = T
	u = U
	v = V
	goto d
b:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = L
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 20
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
	w = m.G0
	x = w - 96
	m.G0 = x
	p = w
	f = x
	goto h
i:
	m.StepsLeft = b - 1
	ag = Fn8299(m, c, f, j, k)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		J = c
		K = p
		L = 0
		goto b
	}
	q = ag
	goto j
k:
	if q < 0 {
		goto p
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	if ak&1 != 0 {
		goto q
	}
	D = 44
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if s == 2 {
		g = c
		h = D
		goto a
	}
	E = s + 16
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if au&32 != 0 {
		goto r
	}
	F = E
s:
	if F == 0 {
		g = c
		h = D
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if G != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 58
u:
	aw = *(*int32)(unsafe.Add(a, _consts[14]))
	g = G
	h = aw
a:
	H = g
	t = h
	goto l
p:
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	g = c
	h = aj
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = z + 16
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if al&32 != 0 {
		goto v
	}
	l = A
w:
	B = *(*int32)(unsafe.Add(a, uint32(c+20)))
	an = m.G0
	d = an - 32
	m.G0 = d
	r = l
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch ao {
	case 0:
		goto y
	default:
	case 9, 10, 32:
		goto z
	}
	if B != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = 25299646
	m.StepsLeft = b - 1
	ar = Fn12413(m, 25247953, 25247958, d)
	a = m.M
	b = m.StepsLeft
B:
	m.StepsLeft = b - 1
	as = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	C = at
C:
	m.G0 = d + 32
	g = c
	h = C
	goto a
v:
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	l = am
	goto w
y:
	C = 44
	goto C
z:
	r = r + 1
	goto x
A:
	ap = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25299646
	m.StepsLeft = b - 1
	aq = Fn12414(m, 25247953, 25247958, d+16)
	a = m.M
	b = m.StepsLeft
	goto B
r:
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	F = av
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[14])) = 58
	goto u
m:
	m.StepsLeft = b - 1
	ay = Fn8299(m, f, 0, j, k)
	a = m.M
	b = m.StepsLeft
	I = 1
	az = m.G1
	if az == I {
		J = H
		K = t
		L = I
		goto b
	}
	goto n
o:
	m.G0 = f + 96
	m.StepsLeft = b
	return t
}
func Fn8721(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, b1, b2, b3, b4, b5, au, b6, b7, b8, I, aT, aU, b9, ca, cb int32
	var cc, cd, ce, cf, j, cg, ch, aV, k, av, i, ci, aW, cj, aw, ck int32
	var aX, aY, cl, cm, cn, co, cp, aZ, cq, cr, w, a0, cs, ct, cu, cv int32
	var cw, cx, cy, ax, cz, J, cA, a1, a2, a3, a4, a5, ay, K, cB, a6 int32
	var cC, cD, az, cE, L, a7, cF, cG, a8, cH, a9, cI, ba, bb, bc, cJ int32
	var cK, cL, cM, cN, cO, bd, cP, cQ, cR, N, cS, be, x, e, cT, cU int32
	var bf, cV, O, cW, aA, cX, cY, cZ, c0, c1, P, c2, c3, c4, c5, s int32
	var l, bg, bh, c6, c7, c8, c9, da, db, dc, y, dd, de, bi, c, Q int32
	var df, bj, dg, bk, dh, di, aB, dj, f, dk, z, dl, dm, dn, do, bl int32
	var dp, aC, dq, A, dr, R, S, ds, bm, dt, du, dv, dw, T, dx, bn int32
	var dy, dz, bo, aD, dA, U, V, W, X, dB, dC, dD, dE, dF, dG, Y int32
	var dH, dI, dJ, bp, dK, Z, dL, aE, dM, dN, dO, dP, dQ, aa, dR, dS int32
	var dT, dU, t, n, bq, br, dV, dW, dX, dY, dZ, d0, d1, B, d2, d3 int32
	var bs, d, ab, d4, bt, d5, bu, d6, d7, aF, d8, g, d9, C, ea, eb int32
	var ec, ed, bv, ee, aG, ef, D, eg, ac, ad, eh, bw, ei, ej, ek, el int32
	var ae, em, bx, en, eo, by, aH, ep, af, ag, ah, ai, eq, er, es, et int32
	var eu, ev, aj, ew, ex, ey, bz, ez, E, eA, eB, eC, ak, eD, bA, eE int32
	var eF, eG, eH, eI, aI, eJ, eK, eL, u, F, bB, eM, eN, eO, eP, eQ int32
	var eR, eS, al, eT, bC, eU, am, bD, eV, bE, eW, eX, aJ, eY, h, eZ int32
	var an, e0, e1, e2, e3, bF, e4, aK, e5, v, e6, e7, e8, bG, e9, aL int32
	var aM, aN, fa, fb, fc, fd, fe, ff, aO, fg, fh, fi, ao, fj, G, fk int32
	var fl, bH, bI, fm, bJ, fn, fo, fp, fq, fr, bK, fs, ft, H, bL, fu int32
	var fv, fw, fx, fy, fz, fA, aP, fB, ap, fC, bM, bN, bO, bP, bQ, aQ int32
	var aq, fD, bR, fE, fF, aR, fG, ar, bS, fH, fI, bT, fJ, bU, fK, bV int32
	var bW, bX, fL, fM, fN, fO, fP, fQ, bY, fR, fS, fT, as, fU, bZ, b0 int32
	var fV, o, p, q, r, fW, fX, fY, fZ, f0, f1, aS, f2, f3, f4 int32
	at = 0
	b1 = m.G1
	if b1 == 2 {
		goto r
	}
	I = l0
	aT = at
	aU = at
s:
	b9 = m.G1
	if b9 == 2 {
		goto t
	}
	j = at
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	k = I
	av = aT
	i = aU
w:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	aw = av
y:
	ck = m.G1
	aX = 0
	if base.B2i32(ck == aX)|base.B2i32(j == aX) != 0 {
		goto z
	}
	be = k
A:
	x = be
	e = aw
k:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 1) != 0 {
		goto B
	}
	O = x
C:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	Z = O
E:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	E = Z
G:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
	ak = i
I:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(j == 5) != 0 {
		goto J
	}
	G = E
K:
	fk = m.G1
	fl = m.G1
	if fl != 0 {
		goto L
	}
	bH = base.B2i32(e == 0)
M:
	if bH != 0 {
		goto N
	}
	bI = 1
O:
	if bI != 0 {
		goto P
	}
	b0 = G
Q:
	fV = m.G1
	if fV == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 12
	b5 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(au)))
	b7 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	I = b6
	aT = b8
	aU = b7
	goto s
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = r
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = o
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = q
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 12
	m.StepsLeft = b
	return 0
t:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	j = cf
	goto u
v:
	ch = *(*int32)(unsafe.Add(a, uint32(I+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(I+12)))
	k = aV
	av = base.B2i32(aV&1 == 0)
	i = ch
	goto w
x:
	if av == 0 {
		goto S
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cj&32 != 0 {
		x = k
		e = 0
		goto k
	}
T:
	aw = 1
	goto y
S:
	aW = 0
	if k < aW {
		goto T
	}
	x = k
	e = aW
	goto k
z:
	aY = 0
	cl = m.G1
	if cl == 2 {
		goto U
	}
	w = k
	a0 = aY
V:
	cs = m.G1
	if cs == 2 {
		goto W
	}
	ax = aY
X:
	cz = m.G1
	if cz != 0 {
		goto Y
	}
	J = base.B2i32(w&1 == 0)
Z:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	ay = w
	K = J
ab:
	cB = m.G1
	a6 = 0
	if base.B2i32(cB == a6)|base.B2i32(ax == a6) != 0 {
		goto ac
	}
	az = ay
ad:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	L = az
	a7 = K
af:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(ax == 1) != 0 {
		goto ag
	}
	a9 = L
ah:
	cI = m.G1
	if cI == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cS = m.G1
	if cS == 1 {
		o = k
		p = aw
		q = i
		r = 0
		goto a
	}
	be = N
	goto A
U:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cr = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	w = cq
	a0 = cr
	goto V
l:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = bc
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ba
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bb
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	N = 0
	goto b
W:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	ax = cy
	goto X
Y:
	J = a0
	goto Z
aa:
	if J != 0 {
		L = w
		a7 = J
		goto af
	}
	a1 = 0
	a2 = w >> 1
	a3 = a1 - a2
	a4 = base.B2i32(a2 == -1073741824)
	if a4 != a1 {
		ay = a4
		K = a3
		goto ab
	}
	a5 = 1
	N = a3<<(uint(a5)%32) | a5
	goto b
ac:
	m.StepsLeft = b - 1
	cC = Fn4257(m, K)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		ba = ay
		bb = K
		bc = 0
		goto l
	}
	az = cC
	goto ad
ae:
	N = az
	goto b
ag:
	m.StepsLeft = b - 1
	cG = Fn4308(m, L)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cH = m.G1
	if cH == a8 {
		ba = L
		bb = a7
		bc = a8
		goto l
	}
	a9 = cG
	goto ah
ai:
	N = a9
	goto b
B:
	m.StepsLeft = b - 1
	cU = Fn7496(m, x, 5)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cV = m.G1
	if cV == bf {
		o = x
		p = e
		q = i
		r = bf
		goto a
	}
	O = cU
	goto C
D:
	aA = 0
	cX = m.G1
	if cX == 2 {
		goto aj
	}
	s = O
	l = i
	bg = aA
	bh = aA
ak:
	c6 = m.G1
	if c6 == 2 {
		goto al
	}
	y = aA
am:
	dd = m.G1
	if dd == 0 {
		goto an
	}
	c = bg
	Q = bh
ao:
	df = m.G1
	if Q != 0 {
		goto ap
	}
	bj = 1
aq:
	if bj != 0 {
		goto ar
	}
	f = s
as:
	dk = m.G1
	if dk != 0 {
		goto at
	}
	z = base.B2i32(f == 0)
au:
	dl = m.G1
	if dl == 0 {
		goto av
	}
aw:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(y == 1) != 0 {
		goto ax
	}
	aC = f
ay:
	dq = m.G1
	if dq == 0 {
		aD = aC
		goto m
	}
	A = aC
g:
	dr = m.G1
	if dr == 0 {
		goto az
	}
	R = A
	S = l
aA:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(y == 2) != 0 {
		goto aB
	}
aC:
	du = m.G1
	if du == 0 {
		goto aD
	}
	T = R
aE:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(y == 3) != 0 {
		goto aF
	}
	bo = T
aG:
	aD = bo
m:
	dA = m.G1
	if dA == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dK = m.G1
	if dK == 1 {
		o = O
		p = e
		q = i
		r = 2
		goto a
	}
	Z = bp
	goto E
aj:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 16
	c1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	s = c2
	l = c5
	bg = c3
	bh = c4
	goto ak
c:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = X
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 16
	bp = 0
	goto n
al:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	y = dc
	goto am
an:
	de = m.G0
	bi = de - 16
	m.G0 = bi
	c = bi
	Q = base.B2i32(s&1 == 0)
	goto ao
ap:
	bj = df
	goto aq
ar:
	dg = m.G1
	bk = 0
	if base.B2i32(dg == bk)|base.B2i32(y == bk) != 0 {
		goto aI
	}
	aB = s
aJ:
	dj = m.G1
	if dj == 0 {
		aD = aB
		goto m
	}
	f = aB
	goto as
aI:
	m.StepsLeft = b - 1
	dh = Fn7502(m, s, l)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		U = s
		V = l
		W = Q
		X = 0
		goto c
	}
	aB = dh
	goto aJ
at:
	z = Q
	goto au
av:
	if z != 0 {
		A = f
		goto g
	}
	if f&2 != 0 {
		A = f
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if dm&31 != 10 {
		A = f
		goto g
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	do = Fn4310(m, f, l)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dp = m.G1
	if dp == bl {
		U = f
		V = l
		W = z
		X = bl
		goto c
	}
	aC = do
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	R = c + 12
	S = c + 8
	goto aA
aB:
	bm = 1
	m.StepsLeft = b - 1
	Fn7463(m, R, S, bm)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bm {
		U = R
		V = S
		W = z
		X = 2
		goto c
	}
	goto aC
aD:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = dw
	goto aE
aF:
	bn = 1
	m.StepsLeft = b - 1
	dy = Fn10915(m, T, 43, bn, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == bn {
		U = T
		V = S
		W = z
		X = 3
		goto c
	}
	bo = dy
	goto aG
aH:
	m.G0 = c + 16
	bp = aD
	goto n
F:
	aE = 0
	dM = m.G1
	if dM == 2 {
		goto aK
	}
	t = Z
	n = 3
	bq = aE
	br = aE
aL:
	dV = m.G1
	if dV == 2 {
		goto aM
	}
	B = aE
aN:
	d2 = m.G1
	if d2 == 0 {
		goto aO
	}
	d = bq
	ab = br
aP:
	d4 = m.G1
	if ab != 0 {
		goto aQ
	}
	bt = 1
aR:
	if bt != 0 {
		goto aS
	}
	g = t
aT:
	d9 = m.G1
	if d9 != 0 {
		goto aU
	}
	C = base.B2i32(g == 0)
aV:
	ea = m.G1
	if ea == 0 {
		goto aW
	}
aX:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(B == 1) != 0 {
		goto aY
	}
	aG = g
aZ:
	ef = m.G1
	if ef == 0 {
		aH = aG
		goto o
	}
	D = aG
h:
	eg = m.G1
	if eg == 0 {
		goto a0
	}
	ac = D
	ad = n
a1:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(B == 2) != 0 {
		goto a2
	}
a3:
	ej = m.G1
	if ej == 0 {
		goto a4
	}
	ae = ac
a5:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(B == 3) != 0 {
		goto a6
	}
	by = ae
a7:
	aH = by
o:
	ep = m.G1
	if ep == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ez = m.G1
	if ez == 1 {
		o = Z
		p = e
		q = i
		r = 3
		goto a
	}
	E = bz
	goto G
aK:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 16
	dQ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aa)))
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	t = dR
	n = dU
	bq = dS
	br = dT
	goto aL
d:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = ai
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ah
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	bz = 0
	goto p
aM:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	B = d1
	goto aN
aO:
	d3 = m.G0
	bs = d3 - 16
	m.G0 = bs
	d = bs
	ab = base.B2i32(t&1 == 0)
	goto aP
aQ:
	bt = d4
	goto aR
aS:
	d5 = m.G1
	bu = 0
	if base.B2i32(d5 == bu)|base.B2i32(B == bu) != 0 {
		goto a9
	}
	aF = t
ba:
	d8 = m.G1
	if d8 == 0 {
		aH = aF
		goto o
	}
	g = aF
	goto aT
a9:
	m.StepsLeft = b - 1
	d6 = Fn7503(m, t, n)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		af = t
		ag = n
		ah = ab
		ai = 0
		goto d
	}
	aF = d6
	goto ba
aU:
	C = ab
	goto aV
aW:
	if C != 0 {
		D = g
		goto h
	}
	if g&2 != 0 {
		D = g
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)))
	if eb&31 != 10 {
		D = g
		goto h
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	ed = Fn4315(m, g, n)
	a = m.M
	b = m.StepsLeft
	bv = 1
	ee = m.G1
	if ee == bv {
		af = g
		ag = n
		ah = C
		ai = bv
		goto d
	}
	aG = ed
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	ac = d + 12
	ad = d + 8
	goto a1
a2:
	bw = 1
	m.StepsLeft = b - 1
	Fn7463(m, ac, ad, bw)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == bw {
		af = ac
		ag = ad
		ah = C
		ai = 2
		goto d
	}
	goto a3
a4:
	ek = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = ek
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = el
	goto a5
a6:
	bx = 1
	m.StepsLeft = b - 1
	en = Fn10915(m, ae, 45, bx, d)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == bx {
		af = ae
		ag = ad
		ah = C
		ai = 3
		goto d
	}
	by = en
	goto a7
a8:
	m.G0 = d + 16
	bz = aH
	goto p
H:
	m.StepsLeft = b - 1
	eB = Fn7496(m, i, 5)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		o = E
		p = e
		q = i
		r = 4
		goto a
	}
	ak = eB
	goto I
J:
	bA = 0
	eE = m.G1
	if eE == 2 {
		goto bb
	}
	u = E
	F = ak
	bB = bA
bc:
	eM = m.G1
	if eM == 2 {
		goto bd
	}
	al = bA
be:
	eT = m.G1
	bC = 1
	eU = m.G1
	if eU != 0 {
		goto bf
	}
	am = base.B2i32(u&bC == 0)
bg:
	if am != 0 {
		goto bh
	}
	bD = bC
bi:
	if bD != 0 {
		goto bj
	}
	h = u
bk:
	eZ = m.G1
	if eZ != 0 {
		goto bl
	}
	an = base.B2i32(h == 0)
bm:
	e0 = m.G1
	if e0 == 0 {
		goto bn
	}
bo:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(al == 1) != 0 {
		goto bp
	}
	aK = h
bq:
	e5 = m.G1
	if e5 == 0 {
		goto br
	}
	v = aK
i:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(al == 2) != 0 {
		goto bs
	}
	bG = v
bt:
	e9 = m.G1
	if e9 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fj = m.G1
	if fj == 1 {
		o = E
		p = e
		q = ak
		r = 5
		goto a
	}
	G = ao
	goto K
bb:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 12
	eI = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	eK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	u = eJ
	F = eL
	bB = eK
	goto bc
j:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = aN
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aM
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 12
	ao = 0
	goto e
bd:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	al = eS
	goto be
bf:
	am = bB
	goto bg
bh:
	bD = eT
	goto bi
bj:
	eV = m.G1
	bE = 0
	if base.B2i32(eV == bE)|base.B2i32(al == bE) != 0 {
		goto bv
	}
	aJ = u
bw:
	eY = m.G1
	if eY == 0 {
		goto bx
	}
	h = aJ
	goto bk
bv:
	m.StepsLeft = b - 1
	eW = Fn7495(m, u, F, 3697)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		aL = u
		aM = am
		aN = 0
		goto j
	}
	aJ = eW
	goto bw
bx:
	ao = aJ
	goto e
bl:
	an = am
	goto bm
bn:
	if an != 0 {
		v = h
		goto i
	}
	if h&2 != 0 {
		v = h
		goto i
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if e1&31 != 10 {
		v = h
		goto i
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	e3 = Fn4322(m, h, F)
	a = m.M
	b = m.StepsLeft
	bF = 1
	e4 = m.G1
	if e4 == bF {
		aL = h
		aM = an
		aN = bF
		goto j
	}
	aK = e3
	goto bq
br:
	ao = aK
	goto e
bs:
	m.StepsLeft = b - 1
	e7 = Fn7528(m, v, F)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		aL = v
		aM = an
		aN = 2
		goto j
	}
	bG = e7
	goto bt
bu:
	ao = bG
	goto e
L:
	bH = e
	goto M
N:
	bI = fk
	goto O
P:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(j == 6) != 0 {
		goto by
	}
	bZ = G
bz:
	b0 = bZ
	goto Q
by:
	bJ = 0
	fn = m.G1
	if fn == 2 {
		goto bA
	}
	H = G
	bL = bJ
bB:
	fu = m.G1
	if fu == 2 {
		goto bC
	}
	aP = bJ
bD:
	fB = m.G1
	if fB != 0 {
		goto bE
	}
	ap = base.B2i32(H&1 == 0)
bF:
	fC = m.G1
	if fC == 0 {
		goto bG
	}
	aQ = H
	aq = ap
bH:
	fD = m.G1
	bR = 0
	if base.B2i32(fD == bR)|base.B2i32(aP == bR) != 0 {
		goto bI
	}
	aR = aQ
bJ:
	fG = m.G1
	if fG == 0 {
		goto bK
	}
	ar = aR
	bS = aq
bL:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(aP == 1) != 0 {
		goto bM
	}
	bU = ar
bN:
	fK = m.G1
	if fK == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fU = m.G1
	if fU == 1 {
		o = G
		p = e
		q = ak
		r = 6
		goto a
	}
	bZ = as
	goto bz
bA:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(bK)))
	ft = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	H = fs
	bL = ft
	goto bB
q:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bX
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bV
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bW
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 8
	as = 0
	goto f
bC:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aP = fA
	goto bD
bE:
	ap = bL
	goto bF
bG:
	if ap != 0 {
		ar = H
		bS = ap
		goto bL
	}
	bM = 0
	bN = H >> 1
	bO = bM - bN
	bP = base.B2i32(bN == -1073741824)
	if bP != bM {
		aQ = bP
		aq = bO
		goto bH
	}
	bQ = 1
	as = bO<<(uint(bQ)%32) | bQ
	goto f
bI:
	m.StepsLeft = b - 1
	fE = Fn4257(m, aq)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		bV = aQ
		bW = aq
		bX = 0
		goto q
	}
	aR = fE
	goto bJ
bK:
	as = aR
	goto f
bM:
	m.StepsLeft = b - 1
	fI = Fn4308(m, ar)
	a = m.M
	b = m.StepsLeft
	bT = 1
	fJ = m.G1
	if fJ == bT {
		bV = ar
		bW = bS
		bX = bT
		goto q
	}
	bU = fI
	goto bN
bO:
	as = bU
	goto f
R:
	m.StepsLeft = b
	return b0
}
func Fn8760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, a3, a4, a5, a6, a7, i, a8, a9, ba, bb, bc, d, c, aq, U int32
	var j, bd, be, bf, bg, bh, bi, bj, k, bk, s, bl, bm, bn, ar, V int32
	var as, bo, bp, t, l, bq, br, at, W, bs, bt, bu, bv, bw, au, bx int32
	var by, g, av, bz, bA, bB, bC, bD, bE, bF, X, bG, aw, u, ax, bH int32
	var v, bI, ay, bJ, bK, Y, bL, n, az, bM, bN, Z, bO, bP, aA, bQ int32
	var aB, bR, aC, aD, aE, bS, bT, bU, bV, bW, bX, aF, bY, bZ, b0, aa int32
	var b1, w, b2, aG, h, e, b3, aH, aI, b4, aJ, x, y, o, p, b5 int32
	var aK, b6, ab, b7, b8, b9, ca, cb, z, cc, cd, ce, cf, A, B, aL int32
	var aM, cg, ch, ci, cj, ck, cl, cm, ac, cn, co, ad, f, ae, cp, aN int32
	var aO, aP, cq, cr, af, cs, ag, ct, cu, C, D, cv, cw, ah, cx, aQ int32
	var cy, cz, cA, aR, ai, cB, aS, aT, aU, cC, cD, cE, cF, cG, cH, E int32
	var cI, cJ, cK, aV, aW, cL, aX, F, cM, cN, G, cO, cP, cQ, aj, cR int32
	var q, H, I, J, K, cS, aY, cT, cU, cV, cW, cX, ak, cY, cZ, c0 int32
	var L, al, am, c1, c2, c3, c4, c5, c6, c7, an, c8, aZ, c9, da, ao int32
	var db, a0, dc, dd, a1, a2, de, df, dg, dh, di, dj, ap, dk, dl, dm int32
	var dn, do, N, O, P, Q, R, S, dp, dq, dr, ds, dt, du, r, dv int32
	var dw, dx int32
	T = 0
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	d = l0
	c = l1
	aq = l2
	U = T
	j = T
k:
	bd = m.G1
	if bd == 2 {
		goto l
	}
	k = T
m:
	bk = m.G1
	if bk != 0 {
		goto n
	}
	s = base.B2i32(d <= 0)
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	t = s
	l = U
q:
	bq = m.G1
	if bq|l == 0 {
		goto r
	}
	br = m.G1
	at = 0
	if base.B2i32(br == at)|base.B2i32(k == at) != 0 {
		goto s
	}
	w = t
t:
	b2 = m.G1
	if b2 == 0 {
		goto u
	}
	h = d
	e = w
d:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	x = h
	y = c
	o = l
	p = j
w:
	b5 = m.G1
	if y != 0 {
		goto x
	}
	aK = 1
y:
	if aK != 0 {
		goto z
	}
	F = x
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	G = y
C:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	aj = F
E:
	cR = m.G1
	if cR == 0 {
		goto F
	}
	q = aj
	H = G
	I = e
	J = o
	K = p
b:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
H:
	do = m.G1
	if do == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = a8
	c = bc
	aq = a9
	U = ba
	j = bb
	goto k
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = S
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = R
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	m.StepsLeft = b
	return 0
l:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	k = bj
	goto m
n:
	s = aq
	goto o
p:
	if s != 0 {
		q = d
		H = c
		I = s
		J = U
		K = j
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d<<2+c-4)))
	bn = m.G0
	ar = 16
	V = bn - ar
	m.G0 = V
	m.StepsLeft = b - 1
	as = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = as
	bo = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bp = Fn10861(m, bo)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + ar
	t = bm
	l = bp
	goto q
r:
	h = d
	e = 2
	goto d
s:
	W = 0
	bs = m.G1
	if bs == 2 {
		goto J
	}
	g = t
	av = W
K:
	bz = m.G1
	if bz == 2 {
		goto L
	}
	X = W
M:
	bG = m.G1
	if bG == 0 {
		goto N
	}
	u = av
	ax = W
O:
	bH = m.G1
	if bH == 0 {
		goto P
	}
	v = u
Q:
	bI = m.G1
	ay = 0
	if base.B2i32(bI == ay)|base.B2i32(X == ay) != 0 {
		goto R
	}
	Y = g
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	n = Y
	az = v
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	Z = az
W:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(X == 1) != 0 {
		goto X
	}
	aB = n
Y:
	bR = m.G1
	if bR == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b1 = m.G1
	if b1 == 1 {
		N = d
		O = c
		P = t
		Q = l
		R = j
		S = 0
		goto a
	}
	w = aa
	goto t
J:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(au)))
	by = *(*int32)(unsafe.Add(a, uint32(au)+4))
	g = bx
	av = by
	goto K
e:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aE
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aC
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	aa = 0
	goto c
L:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	X = bF
	goto M
N:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	u = aw
	ax = aw & 32768
	goto O
P:
	if ax != 0 {
		n = g
		az = u
		goto U
	}
	v = int32(uint32(u)>>16) & 15
	goto Q
R:
	m.StepsLeft = b - 1
	bJ = Fn6033(m, g, v)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aC = g
		aD = v
		aE = 0
		goto e
	}
	Y = bJ
	goto S
T:
	aa = Y
	goto c
V:
	bN = *(*int32)(unsafe.Add(a, uint32(n+28)))
	Z = bN
	goto W
X:
	m.StepsLeft = b - 1
	bP = Fn6033(m, n, Z)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bQ = m.G1
	if bQ == aA {
		aC = n
		aD = Z
		aE = aA
		goto e
	}
	aB = bP
	goto Y
Z:
	aa = aB
	goto c
u:
	aG = d - 1
	if aG != 0 {
		h = aG
		e = w
		goto d
	}
	q = 0
	H = c
	I = w
	J = l
	K = j
	goto b
v:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = 10
	if 2 <= uint32(h) {
		goto aa
	}
	aJ = aI
ab:
	x = 1
	y = base.B2i32(e == 2)
	o = aJ
	p = aH
	goto w
aa:
	if h != 2 {
		q = h
		H = c
		I = e
		J = aI
		K = aH
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aJ = b4
	goto ab
x:
	aK = b5
	goto y
z:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 1) != 0 {
		goto ac
	}
	aX = x
ad:
	F = aX
	goto A
ac:
	ab = 0
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	A = e
	B = 1
	aL = ab
	aM = ab
af:
	cg = m.G1
	if cg == 2 {
		goto ag
	}
	ac = ab
ah:
	cn = m.G1
	if cn == 0 {
		goto ai
	}
	f = aL
	ae = aM
aj:
	cp = m.G1
	aN = 0
	if base.B2i32(cp == aN)|base.B2i32(ac == aN) != 0 {
		goto ak
	}
	af = A
al:
	cs = m.G1
	if cs != 0 {
		goto am
	}
	ag = base.B2i32(af == 0)
an:
	ct = m.G1
	if ct == 0 {
		goto ao
	}
	C = ag
	D = B
ap:
	cv = m.G1
	if cv == 0 {
		goto aq
	}
	ah = C
ar:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(ac == 1) != 0 {
		goto as
	}
at:
	cz = m.G1
	if cz == 0 {
		goto au
	}
av:
	cA = m.G1
	if cA != 0 {
		goto aw
	}
	aR = 0
ax:
	ai = aR
f:
	cB = m.G1
	if cB == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = 1
	cL = m.G1
	if cL == aW {
		N = x
		O = y
		P = e
		Q = o
		R = p
		S = aW
		goto a
	}
	aX = aV
	goto ad
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	cd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cc
	B = cf
	aL = cd
	aM = ce
	goto af
h:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aU
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ae
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	aV = 0
	goto g
ag:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ac = cm
	goto ah
ai:
	co = m.G0
	ad = co - 16
	m.G0 = ad
	f = ad
	ae = ad + 12
	goto aj
ak:
	aO = 0
	aP = 1
	m.StepsLeft = b - 1
	cq = Fn4514(m, A, 27770484, aO, aP, ae)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == aP {
		aS = A
		aT = B
		aU = aO
		goto h
	}
	af = cq
	goto al
am:
	ag = af
	goto an
ao:
	if ag != 0 {
		ai = B
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = cu
	D = 1
	goto ap
aq:
	switch C {
	case 0:
		goto av
	default:
	case 6:
		ai = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 25228762
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	cw = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = cw
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5099(m, ah, 27770448, f)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cy = m.G1
	if cy == aQ {
		aS = ah
		aT = D
		aU = aQ
		goto h
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aR = D
	goto ax
ay:
	m.G0 = f + 16
	aV = ai
	goto g
B:
	cN = *(*int32)(unsafe.Add(a, _consts[2]))
	G = cN
	goto C
D:
	m.StepsLeft = b - 1
	cP = Fn8728(m, G, p, o, F)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		N = F
		O = G
		P = e
		Q = o
		R = p
		S = 2
		goto a
	}
	aj = cP
	goto E
F:
	m.StepsLeft = b
	return aj
G:
	aY = 2
	cT = m.G1
	if cT == aY {
		goto az
	}
	L = q
	al = 1
	am = aY
aA:
	c1 = m.G1
	if c1 == 2 {
		goto aB
	}
	an = 0
aC:
	c8 = m.G1
	aZ = 0
	if base.B2i32(c8 == aZ)|base.B2i32(an == aZ) != 0 {
		goto aD
	}
	ao = L
aE:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(an == 1) != 0 {
		goto aF
	}
aG:
	dd = m.G1
	if dd == 0 {
		goto aH
	}
aI:
	dn = m.G1
	if dn == 1 {
		N = q
		O = H
		P = I
		Q = J
		R = K
		S = 3
		goto a
	}
	goto H
az:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	L = cY
	al = cZ
	am = c0
	goto aA
i:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = a2
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a1
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = am
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	goto aI
aB:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	an = c7
	goto aC
aD:
	m.StepsLeft = b - 1
	c9 = Fn10881(m, L, al, am)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		a1 = L
		a2 = 0
		goto i
	}
	ao = c9
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5273(m, ao)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	dc = m.G1
	if dc == a0 {
		a1 = ao
		a2 = a0
		goto i
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, g, h, l int32
	var e, am, t, aY, aZ, a0, a1, a2, a3, a4, u, a5, a6, v, c, a7 int32
	var an, a8, a9, ao, w, ba, bb, bc, bd, be, n, bf, bg, bh, bi, bj int32
	var o, i, ap, aq, G, bk, bl, bm, bn, bo, bp, bq, x, br, bs, ar int32
	var bt, bu, H, d, bv, y, bw, as, bx, by, z, bz, bA, A, bB, bC int32
	var at, bD, I, bE, bF, bG, J, K, L, bH, au, bI, bJ, bK, N, O int32
	var P, Q, R, bL, bM, bN, bO, bP, bQ, p, bR, bS, bT, bU, bV, bW int32
	var B, bX, S, bY, bZ, b0, b1, b2, q, b3, b4, b5, b6, b7, C, D int32
	var E, r, av, b8, b9, ca, cb, cc, cd, ce, T, cf, cg, aw, ch, ci int32
	var j, ax, cj, ck, ay, az, cl, cm, U, cn, co, cp, V, W, X, cq int32
	var Y, cr, cs, ct, aA, aB, aC, aD, aE, cu, cv, cw, cx, cy, cz, s int32
	var cA, cB, cC, aF, cD, cE, aG, cF, cG, aH, aI, aJ, aK, cH, Z, cI int32
	var aa, aL, cJ, ab, ac, ad, ae, af, cK, cL, cM, cN, cO, aM, cP, cQ int32
	var cR, ag, ah, ai, aj, ak, al, cS, cT, cU, cV, cW, cX, k, cY, cZ int32
	var c0 int32
	_, _, _ = bI, cr, cL
	F = 0
	aN = m.G1
	if aN == 2 {
		goto j
	}
	g = l0
	h = l1
	l = l2
	e = l3
	am = F
	t = F
k:
	aY = m.G1
	if aY == 2 {
		goto l
	}
	u = F
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	c = am
o:
	a7 = m.G1
	if g != 0 {
		goto p
	}
	an = 1
q:
	if an != 0 {
		goto r
	}
	aG = g
s:
	cF = m.G1
	if cF == 0 {
		goto t
	}
	ab = aG
	ac = h
	ad = l
	ae = e
	af = t
u:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(u == 2) != 0 {
		goto v
	}
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
a:
	cR = m.G1
	if cR == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = aS
	h = aT
	l = aU
	e = aV
	am = aW
	t = aX
	goto k
b:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = al
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ak
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 24
	m.StepsLeft = b
	return
l:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	u = a4
	goto m
n:
	a6 = m.G0
	v = a6 - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	c = v
	goto o
p:
	an = a7
	goto q
r:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
B:
	a9 = m.G1
	ao = 0
	if base.B2i32(a9 == ao)|base.B2i32(u == ao) != 0 {
		goto C
	}
D:
	bV = m.G1
	if bV == 0 {
		goto a
	}
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	B = g
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
I:
	cE = m.G1
	if cE == 0 {
		goto a
	}
	aG = B
	goto s
A:
	if h != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	goto B
C:
	w = 0
	ba = m.G1
	if ba == 2 {
		goto J
	}
	o = 25209015
	i = c
	ap = w
	aq = w
	G = w
K:
	bk = m.G1
	if bk == 2 {
		goto L
	}
	x = w
M:
	br = m.G1
	if br == 0 {
		goto N
	}
	H = ap
	d = aq
O:
	bv = m.G1
	if bv == 0 {
		goto P
	}
	y = H
Q:
	bw = m.G1
	as = 0
	if base.B2i32(bw == as)|base.B2i32(x == as) != 0 {
		goto R
	}
	z = y
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	A = G
U:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(x == 1) != 0 {
		goto V
	}
	I = i
W:
	bE = m.G1
	if bE == 0 {
		goto X
	}
	J = o
	K = I
	L = z
Y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(x == 2) != 0 {
		goto Z
	}
d:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
e:
	bU = m.G1
	if bU == 1 {
		ag = g
		ah = h
		ai = l
		aj = e
		ak = t
		al = 0
		goto b
	}
	goto D
J:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = bf
	i = bj
	ap = bg
	aq = bh
	G = bi
	goto K
c:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = R
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Q
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	goto e
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	x = bq
	goto M
N:
	bs = m.G0
	ar = bs - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	bt = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	H = base.B2i32(bu == 2)
	d = ar
	goto O
P:
	if H != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	y = d + 8
	goto Q
R:
	m.StepsLeft = b - 1
	bx = Fn11179(m, y)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		N = o
		O = i
		P = y
		Q = G
		R = 0
		goto c
	}
	z = bx
	goto S
T:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = bA
	goto U
V:
	m.StepsLeft = b - 1
	bC = Fn5107(m, 0, z, A, o, i)
	a = m.M
	b = m.StepsLeft
	at = 1
	bD = m.G1
	if bD == at {
		N = o
		O = i
		P = z
		Q = A
		R = at
		goto c
	}
	I = bC
	goto W
X:
	bF = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	bG = *(*int32)(unsafe.Add(a, _consts[73]))
	J = bF
	K = bG
	L = d + 12
	goto Y
Z:
	au = 1
	m.StepsLeft = b - 1
	bI = Fn11034(m, J, K, au, L)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == au {
		N = J
		O = K
		P = L
		Q = A
		R = 2
		goto c
	}
	goto d
aa:
	m.G0 = d + 16
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	B = c + 16
	goto G
H:
	S = 0
	bY = m.G1
	if bY == 2 {
		goto ab
	}
	C = h
	D = l
	E = 25209015
	r = B
	av = S
ac:
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	T = S
ae:
	cf = m.G1
	if cf == 0 {
		goto af
	}
	j = av
	ax = S
ag:
	cj = m.G1
	if cj == 0 {
		goto ah
	}
ai:
	ck = m.G1
	ay = 0
	if base.B2i32(ck == ay)|base.B2i32(T == ay) != 0 {
		goto aj
	}
	U = r
ak:
	cn = m.G1
	if cn == 0 {
		goto al
	}
	V = C
	W = D
	X = E
am:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(T == 1) != 0 {
		goto an
	}
f:
	ct = m.G1
	if ct == 0 {
		goto ao
	}
g:
	aF = 1
	cD = m.G1
	if cD == aF {
		ag = B
		ah = h
		ai = l
		aj = e
		ak = t
		al = aF
		goto b
	}
	goto I
ab:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	C = b3
	D = b4
	E = b5
	r = b6
	av = b7
	goto ac
h:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aE
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	goto g
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	T = ce
	goto ae
af:
	cg = m.G0
	aw = cg - 16
	m.G0 = aw
	m.StepsLeft = b - 1
	ch = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	j = aw
	ax = base.B2i32(ci == 2)
	goto ag
ah:
	if ax != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	goto ai
aj:
	az = 0
	m.StepsLeft = b - 1
	cl = Fn5107(m, az, C, D, E, r)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aA = C
		aB = D
		aC = E
		aD = r
		aE = az
		goto h
	}
	U = cl
	goto ak
al:
	co = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	cp = *(*int32)(unsafe.Add(a, _consts[73]))
	V = cp
	W = j + 12
	X = co
	goto am
an:
	Y = 1
	m.StepsLeft = b - 1
	cr = Fn11034(m, X, V, Y, W)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == Y {
		aA = V
		aB = W
		aC = X
		aD = U
		aE = Y
		goto h
	}
	goto f
ao:
	m.G0 = j + 16
	goto g
t:
	cG = m.G0
	aH = *(*int32)(unsafe.Add(a, _consts[43]))
	if aH != 0 {
		Z = aH
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(cG-16)+12)) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	if aK == aJ {
		Z = aJ
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	Z = cH
i:
	cI = *(*int32)(unsafe.Add(a, uint32(Z+312)))
	if cI == 2 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	aL = aa + 76
	cJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	ab = aa
	ac = cJ
	ad = c + 20
	ae = aL
	af = c + 28
	goto u
v:
	m.StepsLeft = b - 1
	cL = Fn5315(m, 4245, ad, af)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		ag = ab
		ah = ac
		ai = ad
		aj = ae
		ak = af
		al = 2
		goto b
	}
	goto w
x:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cO == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac
	aM = ab + 84
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cQ = cP & 251
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cQ)
	goto a
y:
	m.G0 = c + 32
	goto z
}
func Fn9001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var l, c, u, f, v, n, w, x, g, y, o, z, p, q, d, r int32
	var A, B, s, t, i, j, k, b int32
	var h int64
	l = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	p = 0
g:
	if p == 0 {
		goto h
	}
	h = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l6))) = h
	*(*int32)(unsafe.Add(a, uint32(l6+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l6+60))) = h
	*(*int64)(unsafe.Add(a, uint32(l6+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l6+40))) = h
	*(*int64)(unsafe.Add(a, uint32(l6+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l6+20))) = h
	*(*int64)(unsafe.Add(a, uint32(l6+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l6+k))) = i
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
	*(*int64)(unsafe.Add(a, uint32(l6))) = 4294967297
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*int32)(unsafe.Add(a, uint32(l6+8))) = u + 32
	f = 1
	if l2 == 0 {
		b = f
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if v != 83 {
		b = f
		goto a
	}
	n = l4 + 1
	if uint32(l5) <= uint32(n) {
		b = f
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w|32 != 115 {
		b = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l6+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l6))) = 4294967297
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*int32)(unsafe.Add(a, uint32(l6+8))) = x - 32
	g = 1
	if l2 == 0 {
		b = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if y != 115 {
		b = g
		goto a
	}
	o = l4 + 1
	if uint32(l5) <= uint32(o) {
		b = g
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if z|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l6+20))) = 4294967298
	goto c
i:
	q = l0
	d = l1
j:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == r {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != B {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l6))) = 4294967297
	t = r
m:
	i = t
	j = 1
	k = 8
	goto b
f:
	p = l2
	goto g
h:
	if l0 <= 0 {
		b = l
		goto a
	}
	goto i
k:
	*(*int64)(unsafe.Add(a, uint32(l6))) = 4294967297
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	t = A
	goto m
l:
	s = q - 1
	if s == 0 {
		b = l
		goto a
	}
	q = s
	d = d + 8
	goto j
}
func Fn9056(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, al, am, p, f int32
	var F, G, H, q, r, an, ao, ap, aq, ar, as, at, s, au, av, I int32
	var J, t, c, k, aw, ax, l, i, ay, K, az, aA, d, aB, L, N int32
	var u, v, aC, aD, w, aE, O, aF, aG, aH, aI, aJ, n, aK, aL, aM int32
	var aN, x, y, z, P, aO, aP, aQ, aR, aS, aT, aU, Q, aV, aW, j int32
	var A, B, aX, R, C, aY, aZ, a0, a1, a2, a3, a4, a5, a6, o, a7 int32
	var a8, a9, S, ba, bb, bc, bd, D, be, T, bf, U, bg, V, E, bh int32
	var W, X, Y, Z, aa, bi, bj, bk, bl, bm, bn, g, bo, bp, bq int32
	_ = aY
	h = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	p = l0
	f = l1
	F = h
	G = h
	H = h
	q = h
	r = h
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	s = h
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	t = F
	c = G
	k = H
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	l = t
	i = k
l:
	ay = m.G1
	K = 0
	if base.B2i32(ay == K)|base.B2i32(s == K) != 0 {
		goto m
	}
	d = l
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	u = q
	v = r
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	w = f
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
a:
	bf = m.G1
	if bf == 0 {
		goto v
	}
w:
	U = i
x:
	bg = m.G1
	if bg != 0 {
		goto y
	}
	V = 0
z:
	E = V
b:
	bh = m.G1
	if bh == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = ag
	f = am
	F = ah
	G = ai
	H = aj
	q = ak
	r = al
	goto f
c:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aa
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Z
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 28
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
	s = at
	goto h
i:
	av = m.G0
	I = av - 32
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, uint32(f+68)))
	t = J
	c = I
	k = base.B2i32(J == 0)
	goto j
k:
	if k != 0 {
		U = k
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t+12)))
	l = ax
	i = -5
	goto l
m:
	m.StepsLeft = b - 1
	az = Fn9450(m, 27872680, l)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		W = f
		X = l
		Y = q
		Z = r
		aa = 0
		goto c
	}
	d = az
	goto n
o:
	if d == 0 {
		E = i
		goto b
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f+68)))
	u = base.B2i32(N == L)
	v = N
	goto p
q:
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4320
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	aD = *(*int32)(unsafe.Add(a, uint32(f+60)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	w = c + 12
	goto r
s:
	O = 0
	aF = m.G1
	if aF == 2 {
		goto B
	}
	x = v
	y = 4321
	z = w
	P = O
C:
	aO = m.G1
	if aO == 2 {
		goto D
	}
	Q = O
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	A = y
	B = P
G:
	aX = m.G1
	R = 0
	if base.B2i32(aX == R)|base.B2i32(Q == R) != 0 {
		goto H
	}
I:
	a0 = m.G1
	if a0 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = 1
	ba = m.G1
	if ba == S {
		W = w
		X = d
		Y = u
		Z = v
		aa = S
		goto c
	}
	goto t
B:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	x = aK
	y = aL
	z = aM
	P = aN
	goto C
K:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = C
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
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
	j = aW - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	A = j + 8
	B = j
	goto G
H:
	C = 0
	m.StepsLeft = b - 1
	aY = Fn9484(m, x, 4482, C, A, C)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto K
	}
	goto I
J:
	m.G0 = B + 16
	goto d
u:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bc == 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+20)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 5 <= uint32(D) {
		goto L
	}
	T = 0
M:
	m.StepsLeft = b - 1
	Fn5863(m, bd, int32(int64(T)+int64(int32(12)<<(uint(D)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, d, 24)
	a = m.M
	b = m.StepsLeft
	E = i
	goto b
L:
	be = *(*int32)(unsafe.Add(a, uint32(D<<3)+uint32(_consts[74])))
	T = be << 2
	goto M
v:
	*(*int32)(unsafe.Add(a, uint32(p+68))) = d
	goto w
y:
	V = U
	goto z
A:
	m.G0 = c + 32
	m.StepsLeft = b
	return E
}
func Fn9064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, C, D, E, F, G, f, H, I, J, K, L, k, l, n, i int32
	var t, N, O, P, Q, R, S, T, u, U, V, o, W, g, c, X int32
	var p, q, Y, v, Z, aa, w, ab, j, e, ac, x, y, r, z, A int32
	var ad, ae, af, B, d, ag, ah, ai, aj, ak, al, am, h, an, ao, ap int32
	s = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	k = l0
	l = l1
	n = l2
	i = l3
	t = s
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	u = s
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	g = k
	c = t
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	p = l
	q = n
j:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(u == v) != 0 {
		goto k
	}
	w = g
l:
	ab = m.G1
	if ab == 0 {
		goto m
	}
	B = w
n:
	d = B
a:
	ag = m.G1
	if ag == 0 {
		goto o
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
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = H
	l = L
	n = I
	i = J
	t = K
	goto d
p:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 20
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
	u = T
	goto f
g:
	V = m.G0
	o = V - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(k+68)))
	g = W
	c = o
	goto h
i:
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
		p = c + 8
		q = c + 4
		goto j
	}
	d = -217
	goto a
k:
	m.StepsLeft = b - 1
	Z = Fn9464(m, g, p, q)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto p
	}
	w = Z
	goto l
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+8)))
	switch e {
	case 0:
		d = -11
		goto a
	case 1:
		goto r
	default:
	}
	if e < 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if i == 0 {
		goto b
	}
	y = e + 1
	r = x + e<<2 - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y - 1
	if z <= 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+A<<2)))
	if ae == -1 {
		y = z
		r = r - 4
		goto t
	}
	d = A
	goto a
q:
	d = -217
	goto a
r:
	ac = *(*int32)(unsafe.Add(a, uint32(j+16)))
	d = ac
	goto a
s:
	d = e
	goto a
b:
	af = *(*int32)(unsafe.Add(a, uint32(x+e<<2-4)))
	B = af
	goto n
o:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
}
func Fn9334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, av, aw, ax, ay, az, p, aA, aB, aC, aD, c, f, R, S, aE int32
	var aF, aG, aH, aI, aJ, aK, h, aL, T, U, B, aM, C, V, D, W int32
	var aN, q, aO, E, aP, aQ, X, aR, Y, aS, F, aT, i, r, G, aU int32
	var Z, aV, aW, H, aX, I, aY, aZ, aa, a0, j, k, l, a1, ab, n int32
	var s, a2, ac, J, a3, ad, ae, a4, a5, a6, af, a7, a8, a9, ba, bb int32
	var bc, bd, d, be, bf, bg, bh, bi, bj, bk, K, bl, ag, t, bm, bn int32
	var ah, ai, L, o, aj, bo, ak, N, al, bp, am, bq, br, bs, an, bt int32
	var bu, O, bv, g, bw, bx, ao, by, ap, bz, aq, ar, bA, bB, bC, bD int32
	var bE, as, bF, bG, bH, bI, bJ, P, at, bK, au, e, bL, bM, bN, Q int32
	var bO, bP, bQ, bR, u, v, w, x, y, bS, bT, bU, bV, bW, bX, z int32
	var bY, bZ, b0 int32
	A = 0
	av = m.G1
	if av == 2 {
		goto m
	}
	c = l0
	f = l1
	R = A
	S = A
n:
	aE = m.G1
	if aE == 2 {
		goto o
	}
	h = A
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	i = f
	r = R
	G = S
r:
	aU = m.G1
	Z = 0
	if base.B2i32(aU == Z)|base.B2i32(h == Z) != 0 {
		goto s
	}
	H = r
t:
	aX = m.G1
	if aX != 0 {
		goto u
	}
	I = base.B2i32(H == 0)
v:
	aY = m.G1
	if aY == 0 {
		goto w
	}
	j = i
	k = I
	l = G
x:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
z:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	au = c
B:
	e = au
a:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	Q = j
D:
	bO = m.G1
	if bO == 0 {
		goto E
	}
F:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
b:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aA
	f = aD
	R = aB
	S = aC
	goto n
c:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = y
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	m.StepsLeft = b
	return 0
o:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	h = aK
	goto p
q:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = T & 2048
	if U != 0 {
		goto I
	}
	B = 0
	aM = m.G0
	C = aM - 16
	m.G0 = C
	V = *(*int32)(unsafe.Add(a, _consts[43]))
	if V == B {
		goto J
	}
	q = V
K:
	if q != 0 {
		goto L
	}
M:
	E = q
j:
	m.StepsLeft = b - 1
	aP = Fn5645(m, E)
	a = m.M
	b = m.StepsLeft
	X = aP
N:
	m.StepsLeft = b - 1
	Fn5770(m, X, f)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + 16
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = aR
O:
	if Y&8192 != 0 {
		goto P
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+20)))
	F = aS
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(F+16)))
	i = F
	r = aT
	G = U
	goto r
I:
	Y = T
	goto O
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(q+328)))
	X = aQ
	goto N
J:
	m.StepsLeft = b - 1
	D = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	if D == 0 {
		E = B
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if W == 0 {
		E = B
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W+12)))
	q = aN
	goto K
L:
	aO = *(*int32)(unsafe.Add(a, _consts[45]))
	if aO == 0 {
		goto R
	}
	goto M
P:
	F = f + 12
	goto Q
s:
	m.StepsLeft = b - 1
	aV = Fn9511(m, r, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		u = c
		v = i
		w = r
		x = G
		y = 0
		goto c
	}
	H = aV
	goto t
u:
	I = H
	goto v
w:
	if I != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(i+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	j = aa
	k = aZ
	l = base.B2i32(a0 == 27874252)
	goto x
y:
	if l != 0 {
		e = c
		goto a
	}
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	n = c + 4
d:
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s == 0 {
		goto S
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if a2&8220 != 0 {
		goto T
	}
	ad = s
U:
	ae = ad
V:
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	if ae != a4 {
		e = c
		goto a
	}
	if c == 0 {
		e = c
		goto a
	}
	if c&3 != 0 {
		e = c
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a5&8 != 0 {
		e = c
		goto a
	}
	goto z
k:
	switch c {
	case 0:
		n = 28518452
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
	ab = 28520028
Z:
	n = ab
	goto d
X:
	n = 28518448
	goto d
W:
	n = 28518444
	goto d
Y:
	ab = 28518380
	goto Z
S:
	ae = 0
	goto V
T:
	ac = s
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if a3&8220 != 0 {
		ac = J
		goto aa
	}
	ad = J
	goto U
A:
	af = 0
	a7 = m.G1
	if a7 == 2 {
		goto ab
	}
	d = c
ac:
	be = m.G1
	if be == 2 {
		goto ad
	}
	K = af
ae:
	bl = m.G1
	if bl == 0 {
		goto af
	}
	t = af
ag:
	bm = m.G1
	if bm == 0 {
		goto ah
	}
ai:
	bs = m.G1
	an = 0
	if base.B2i32(bs == an)|base.B2i32(K == an) != 0 {
		goto aj
	}
	O = d
ak:
	bv = m.G1
	if bv == 0 {
		goto al
	}
	g = O
e:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(K == 1) != 0 {
		goto am
	}
	ap = g
an:
	bz = m.G1
	if bz == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = 1
	bK = m.G1
	if bK == at {
		u = c
		v = j
		w = k
		x = l
		y = at
		goto c
	}
	au = P
	goto B
ab:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	d = bd
	goto ac
l:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + as
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aq
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + as
	P = 0
	goto g
ad:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	K = bk
	goto ae
af:
	ag = 0
	t = base.B2i32(d == ag) | base.B2i32(d&3 != ag)
	goto ag
ah:
	if t == 0 {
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
	L = d&1 | 20
as:
	if uint32(L) < 4 {
		goto h
	}
	if L == 26 {
		goto at
	}
	if t != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N&31 != 26 {
		goto f
	}
	if N&127002 == 53274 {
		goto f
	}
	if N&131072 != 0 {
		goto au
	}
	al = 1610612736
av:
	am = al
aw:
	if am&67633151 != 0 {
		g = d
		goto e
	}
h:
	bq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	br = *(*int32)(unsafe.Add(a, _consts[7]))
	if bq != br {
		g = d
		goto e
	}
	goto ai
ax:
	if o&131072 != 0 {
		g = d
		goto e
	}
	goto h
f:
	bp = *(*int32)(unsafe.Add(a, uint32(d+8)))
	am = bp
	goto aw
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	L = bn & 31
	goto as
aq:
	ai = base.B2i32(uint32(ah) <= 5)
	goto ar
at:
	if t != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o&127007 == 53274 {
		goto ax
	}
	if o&31 != 26 {
		goto i
	}
	if o&127002 == 53274 {
		goto i
	}
	if o&131072 != 0 {
		goto ay
	}
	aj = 1610612736
az:
	ak = aj
aA:
	if ak&67633151 == 0 {
		goto h
	}
	g = d
	goto e
i:
	bo = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ak = bo
	goto aA
ay:
	aj = 1879048193
	goto az
au:
	al = 1879048193
	goto av
aj:
	m.StepsLeft = b - 1
	bt = Fn9553(m, d)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aq = d
		ar = 0
		goto l
	}
	O = bt
	goto ak
al:
	P = O
	goto g
am:
	m.StepsLeft = b - 1
	bx = Fn9608(m, g)
	a = m.M
	b = m.StepsLeft
	ao = 1
	by = m.G1
	if by == ao {
		aq = g
		ar = ao
		goto l
	}
	ap = bx
	goto an
ao:
	P = ap
	goto g
C:
	m.StepsLeft = b - 1
	bM = Fn9513(m, j, e)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		u = e
		v = j
		w = k
		x = l
		y = 2
		goto c
	}
	Q = bM
	goto D
E:
	if Q != 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn5669(m, k, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		u = e
		v = Q
		w = k
		x = l
		y = 3
		goto c
	}
	goto b
H:
	m.StepsLeft = b
	return 0
}
func Fn9375(m *base.Module, l0 int32) int32 {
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
	var A, bj, bk, Y, Z, aa, ab, ac, bl, bm, bn, bo, bp, bq, h, br int32
	var bs, bt int32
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
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ac
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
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
	aQ = *(*int32)(unsafe.Add(a, _consts[26]))
	k = aQ
	l = K
	goto L
M:
	if k == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, _consts[27]))
	if aS == 0 {
		w = k
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	n = L
	goto N
S:
	w = 28502544
	goto d
O:
	m.StepsLeft = b - 1
	aU = Fn11228(m, n)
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
	be = Fn9464(m, y, o, z)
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
	bk = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.G0 = i + 16
	m.StepsLeft = b
	return bk
}
func Fn9683(m *base.Module, l0 int32) {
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
	u = am
	v = an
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
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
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
	Fn5245(m, d)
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
	Fn9638(m, d)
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
	Fn9639(m, d)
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
	p = a7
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
	bb = Fn4623(m, c)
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
	be = *(*int32)(unsafe.Add(a, _consts[34]))
	if be <= Z {
		A = 0
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Z<<4)+uint32(_consts[35])))
	A = bf
f:
	aa = A + 12
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aa
	ac = bg
	goto z
B:
	m.StepsLeft = b - 1
	Fn9544(m, c, p, 0, C)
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
func Fn9759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ai = Fn7484(m, e)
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
	ao = Fn7699(m, d, 5, 25251021, 3377)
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
	as = Fn9688(m, g, p)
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
	Fn9712(m, g, B, 0, A)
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
func Fn9762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aN, aO, aP, aQ, aR, j, aS, aT, aU, aV, aW, e, d, k, ag int32
	var y, aX, aY, aZ, a0, a1, a2, a3, f, a4, z, a5, a6, l, a7, ah int32
	var ai, a8, a9, ba, bb, bc, aj, bd, be, c, ak, bf, bg, bh, bi, bj int32
	var bk, bl, n, bm, A, bn, al, bo, P, bp, am, bq, br, B, bs, an int32
	var bt, C, bu, bv, ao, bw, D, bx, g, by, bz, bA, ap, Q, aq, bB int32
	var E, R, bC, bD, bE, F, G, H, bF, bG, bH, bI, bJ, bK, ar, bL int32
	var bM, bN, as, bO, h, bP, bQ, o, bR, at, bS, bT, au, bU, S, bV int32
	var p, bW, q, bX, bY, bZ, b0, b1, b2, I, b3, b4, b5, b6, J, T int32
	var U, V, b7, b8, b9, ca, cb, cc, cd, ce, av, aw, cf, cg, ax, ch int32
	var ci, cj, ck, cl, cm, cn, K, co, cp, cq, ay, cr, i, cs, L, ct int32
	var cu, az, W, aA, cv, cw, aB, X, cx, cy, cz, aC, aD, Y, cA, Z int32
	var aE, aF, aG, aH, cB, aI, cC, cD, cE, cF, cG, aa, cH, cI, cJ, N int32
	var ab, ac, cK, cL, cM, cN, cO, cP, cQ, ad, cR, aJ, cS, cT, ae, cU int32
	var aK, cV, cW, aL, aM, cX, cY, cZ, c0, c1, c2, af, c3, c4, c5, c6 int32
	var c7, r, s, t, u, v, w, c8, c9, da, db, dc, dd, x, de, df int32
	var dg int32
	O = 0
	aN = m.G1
	if aN == 2 {
		goto i
	}
	e = l0
	d = l1
	k = l2
	ag = O
	y = O
j:
	aX = m.G1
	if aX == 2 {
		goto k
	}
	f = O
l:
	a4 = m.G1
	if a4 != 0 {
		goto m
	}
	z = base.B2i32(e <= 0)
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	l = z
p:
	a7 = m.G1
	ah = 0
	if base.B2i32(a7 == ah)|base.B2i32(f == ah) != 0 {
		goto q
	}
	h = y
r:
	bP = m.G1
	if bP == 0 {
		goto s
	}
	o = k
t:
	bR = m.G1
	if o != 0 {
		goto u
	}
	at = 1
v:
	if at != 0 {
		goto w
	}
	p = o
x:
	bW = m.G1
	if bW != 0 {
		goto y
	}
	q = 2
z:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	i = d
B:
	cs = m.G1
	if cs != 0 {
		goto C
	}
	L = base.B2i32(i == 2)
D:
	ct = m.G1
	if ct == 0 {
		goto E
	}
	X = L
F:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	aC = q
H:
	aD = X
	Y = aC
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	Z = aD
	aE = i
	aF = p
	aG = Y
	aH = h
K:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	c7 = m.G1
	if c7 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 20
	aR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = aS
	d = aW
	k = aT
	ag = aU
	y = aV
	goto j
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = w
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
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
	f = a3
	goto l
m:
	z = ag
	goto n
o:
	if z != 0 {
		Z = e
		aE = d
		aF = k
		aG = z
		aH = y
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = a6
	goto p
q:
	ai = 0
	a8 = m.G1
	if a8 == 2 {
		goto O
	}
	c = l
	ak = ai
P:
	bf = m.G1
	if bf == 2 {
		goto Q
	}
	n = ai
R:
	bm = m.G1
	if bm != 0 {
		goto S
	}
	A = base.B2i32(c == 0)
T:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	P = A
V:
	bp = m.G1
	am = 0
	if base.B2i32(bp == am)|base.B2i32(n == am) != 0 {
		goto W
	}
	B = P
X:
	bs = m.G1
	if bs == 0 {
		goto Y
	}
	C = B
d:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(n == 1) != 0 {
		goto Z
	}
	D = C
aa:
	bx = m.G1
	if base.B2i32(bx == 0)&base.B2i32(D == 2) != 0 {
		E = c
		R = D
		goto e
	}
	g = D
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 2) != 0 {
		goto ab
	}
	ap = c
ac:
	Q = ap
	aq = g
ad:
	bB = m.G1
	if bB == 0 {
		goto ae
	}
	E = Q
	R = aq
e:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(n == 3) != 0 {
		goto af
	}
ag:
	bE = m.G1
	if bE == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bO = m.G1
	if bO == 1 {
		r = e
		s = d
		t = k
		u = l
		v = y
		w = 0
		goto a
	}
	h = as
	goto r
O:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 8
	bc = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	be = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	c = bd
	ak = be
	goto P
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = H
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = F
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = G
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 8
	as = 0
	goto f
Q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	n = bl
	goto R
S:
	A = ak
	goto T
U:
	if A != 0 {
		C = A
		goto d
	}
	al = c & 3
	if al != 0 {
		C = al
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bo&31 - 5 {
	case 0:
		g = c
		goto c
	case 1:
		Q = c
		aq = c
		goto ad
	default:
	}
	P = c
	goto V
W:
	m.StepsLeft = b - 1
	bq = Fn7702(m, c, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		F = c
		G = P
		H = 0
		goto b
	}
	B = bq
	goto X
Y:
	if B != 2 {
		g = B
		goto c
	}
	an = 2
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt&31 == 6 {
		g = an
		goto c
	}
	E = c
	R = an
	goto e
Z:
	m.StepsLeft = b - 1
	bv = Fn7702(m, c, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bw = m.G1
	if bw == ao {
		F = c
		G = C
		H = ao
		goto b
	}
	D = bv
	goto aa
ab:
	m.StepsLeft = b - 1
	bz = Fn8848(m, g)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		F = c
		G = g
		H = 2
		goto b
	}
	ap = bz
	goto ac
ae:
	as = Q
	goto f
af:
	m.StepsLeft = b - 1
	Fn5102(m, E, 6)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		F = E
		G = R
		H = 3
		goto b
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bQ = *(*int32)(unsafe.Add(a, _consts[75]))
	o = bQ
	goto t
u:
	at = bR
	goto v
w:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 1) != 0 {
		goto ai
	}
	S = o
aj:
	bV = m.G1
	if bV == 0 {
		goto ak
	}
al:
	p = S
	goto x
ai:
	m.StepsLeft = b - 1
	bT = Fn10027(m, 25248265, 5)
	a = m.M
	b = m.StepsLeft
	au = 1
	bU = m.G1
	if bU == au {
		r = e
		s = d
		t = o
		u = l
		v = h
		w = au
		goto a
	}
	S = bT
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[75])) = S
	goto al
y:
	q = l
	goto z
A:
	bY = m.G1
	if bY == 2 {
		goto am
	}
	J = h
	T = p
	U = e
	V = d
an:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto ao
	}
	av = 0
ap:
	if base.B2i32(b7 == 0)|base.B2i32(av == 0) != 0 {
		goto aq
	}
	ax = J
ar:
	ch = m.G1
	if ch == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cr = m.G1
	if cr == 1 {
		r = e
		s = d
		t = p
		u = q
		v = h
		w = 2
		goto a
	}
	i = ay
	goto B
am:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = b3
	T = b4
	U = b5
	V = b6
	goto an
at:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = V
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	ay = 0
	goto g
ao:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	av = ce
	goto ap
aq:
	aw = 1
	m.StepsLeft = b - 1
	cf = Fn10948(m, J, T, U, V, aw)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == aw {
		goto at
	}
	ax = cf
	goto ar
as:
	ay = ax
	goto g
C:
	L = e
	goto D
E:
	if L != 0 {
		aD = L
		Y = q
		goto I
	}
	cu = m.G0
	az = 16
	W = cu - az
	m.G0 = W
	m.StepsLeft = b - 1
	aA = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aA
	cv = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	cw = Fn10862(m, cv)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + az
	aB = base.B2i32(cw != 0)
	if aB != 0 {
		X = aB
		goto F
	}
	m.StepsLeft = b
	return i
G:
	m.StepsLeft = b - 1
	cy = Fn11114(m, i)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		r = X
		s = i
		t = p
		u = q
		v = h
		w = 3
		goto a
	}
	aC = cy
	goto H
J:
	m.StepsLeft = b
	return Y
L:
	aI = 2
	cC = m.G1
	if cC == aI {
		goto au
	}
	N = Z
	ab = 1
	ac = aI
av:
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	ad = 0
ax:
	cR = m.G1
	aJ = 0
	if base.B2i32(cR == aJ)|base.B2i32(ad == aJ) != 0 {
		goto ay
	}
	ae = N
az:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ad == 1) != 0 {
		goto aA
	}
aB:
	cW = m.G1
	if cW == 0 {
		goto aC
	}
aD:
	c6 = m.G1
	if c6 == 1 {
		r = Z
		s = aE
		t = aF
		u = aG
		v = aH
		w = 4
		goto a
	}
	goto M
au:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aa)))
	cI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	N = cH
	ab = cI
	ac = cJ
	goto av
h:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aL
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	goto aD
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ad = cQ
	goto ax
ay:
	m.StepsLeft = b - 1
	cS = Fn10881(m, N, ab, ac)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		aL = N
		aM = 0
		goto h
	}
	ae = cS
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5273(m, ae)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cV = m.G1
	if cV == aK {
		aL = ae
		aM = aK
		goto h
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9809(m *base.Module, l0 int32) int32 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = ap
	I = av
	s = au
	J = aq
	t = ar
	u = as
	v = at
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
	m.StepsLeft = b - 1
	N = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = N
	aF = *(*int32)(unsafe.Add(a, uint32(N+8)))
	m.StepsLeft = b - 1
	aG = Fn10862(m, aF)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[23]))
	x = aZ
	goto G
H:
	m.StepsLeft = b - 1
	a1 = Fn4026(m, x, q)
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
	bn = Fn4046(m, f, j)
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
	br = Fn11114(m, z)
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
func Fn9836(m *base.Module, l0 int32) int32 {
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
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aJ
	C = aL
	D = aM
	n = aK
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
	E = a2
	F = a3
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
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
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
	Fn9560(m, c)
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
	t = bh
	u = base.B2i32(uint32(e&532676608) < 12582912)
	goto M
N:
	if u != 0 {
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
	bl = Fn4623(m, c)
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
	bo = Fn4630(m, H)
	a = m.M
	b = m.StepsLeft
	al = bo + 12
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	am = al
	an = bp
	goto U
W:
	m.StepsLeft = b - 1
	Fn9544(m, c, t, 0, J)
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
	bI = Fn9910(m, d)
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
	bQ = Fn4623(m, d)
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
	bT = *(*int32)(unsafe.Add(a, _consts[34]))
	if bT <= aC {
		U = 0
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aC<<4)+uint32(_consts[35])))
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
func Fn9864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aB, aC, aD, aE, aF, d, aG, aH, aI, aJ, aK, aL, c, h, p int32
	var Y, Z, aa, aM, aN, aO, aP, aQ, aR, aS, i, aT, aU, ab, aV, aW int32
	var j, e, F, aX, ac, aY, ad, q, aZ, a0, a1, a2, a3, r, a4, a5 int32
	var a6, a7, k, ae, af, ag, a8, a9, ba, bb, bc, bd, be, G, bf, bg int32
	var f, bh, H, I, J, bi, ah, ai, bj, bk, s, bl, K, bm, bn, aj int32
	var bo, ak, al, bp, bq, br, bs, bt, bu, t, bv, bw, bx, am, by, an int32
	var bz, bA, ao, bB, u, bC, bD, bE, v, l, n, bF, bG, bH, bI, bJ int32
	var bK, w, bL, bM, bN, bO, x, L, N, O, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, ap, aq, bX, bY, ar, bZ, b0, b1, b2, b3, b4, b5, y, b6 int32
	var b7, b8, as, at, b9, z, ca, cb, cc, P, cd, Q, au, av, ce, aw int32
	var cf, cg, ch, ci, cj, R, ck, cl, cm, A, S, T, cn, co, cp, cq int32
	var cr, cs, ct, U, cu, ax, cv, cw, V, cx, ay, cy, cz, az, aA, cA int32
	var cB, cC, cD, cE, cF, W, cG, cH, cI, cJ, cK, B, C, D, E, cL int32
	var cM, cN, cO, cP, cQ, g, cR, cS, cT int32
	var X int64
	o = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	c = l0
	h = l1
	p = l2
	Y = o
	Z = o
	aa = o
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	i = o
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	j = Y
	e = Z
	F = aa
k:
	aX = m.G1
	if j != 0 {
		goto l
	}
	ac = 1
m:
	if ac != 0 {
		goto n
	}
	ao = j
o:
	bB = m.G1
	if bB == 0 {
		goto p
	}
	u = ao
q:
	bC = m.G1
	if bC == 0 {
		goto r
	}
	v = c
	l = h
	n = u
s:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	z = v
u:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	P = z
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	Q = P
	au = l
	av = n
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
A:
	cK = m.G1
	if cK == 0 {
		goto B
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
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aG
	h = aL
	p = aH
	Y = aI
	Z = aJ
	aa = aK
	goto g
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = E
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 24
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
	i = aS
	goto i
j:
	aU = m.G0
	ab = aU - 16
	m.G0 = ab
	aV = *(*int32)(unsafe.Add(a, _consts[76]))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	j = aW
	e = ab
	F = aV
	goto k
l:
	ac = aX
	goto m
n:
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(i == ad) != 0 {
		goto C
	}
	an = j
D:
	bz = m.G1
	if bz == 0 {
		goto E
	}
F:
	ao = an
	goto o
C:
	q = 0
	aZ = m.G1
	if aZ == 2 {
		goto G
	}
	k = 25300253
	ae = q
	af = q
	ag = q
H:
	a8 = m.G1
	if a8 == 2 {
		goto I
	}
	G = q
J:
	bf = m.G1
	if bf == 0 {
		goto K
	}
	H = ae
	I = af
	J = ag
L:
	bi = m.G1
	ah = 0
	if base.B2i32(bi == ah)|base.B2i32(G == ah) != 0 {
		goto M
	}
	s = k
N:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(G == 1) != 0 {
		goto O
	}
	aj = s
P:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	by = m.G1
	if by == 1 {
		B = c
		C = h
		D = j
		E = 0
		goto a
	}
	an = am
	goto D
G:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = a4
	ae = a7
	af = a5
	ag = a6
	goto H
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = al
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = J
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	am = 0
	goto b
I:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	G = be
	goto J
K:
	bg = m.G0
	f = bg - 32
	m.G0 = f
	X = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = X
	m.StepsLeft = b - 1
	bh = Fn12754(m, k)
	a = m.M
	b = m.StepsLeft
	H = f
	I = f + 8
	J = bh
	goto L
M:
	ai = 0
	m.StepsLeft = b - 1
	bj = Fn9567(m, I, k, J, ai)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		ak = k
		al = ai
		goto c
	}
	s = bj
	goto N
O:
	K = 1
	m.StepsLeft = b - 1
	bm = Fn7290(m, s, K)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == K {
		ak = s
		al = K
		goto c
	}
	aj = bm
	goto P
Q:
	m.G0 = H + 32
	am = aj
	goto b
E:
	bA = 1
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(bA)
	goto F
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	u = base.B2i32(2 <= uint32(c))
	goto q
r:
	if u != 0 {
		Q = c
		au = h
		av = u
		goto y
	}
	if c != 0 {
		goto R
	}
S:
	bE = *(*int32)(unsafe.Add(a, _consts[78]))
	v = c + 1
	l = bE
	n = e + 8
	goto s
R:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bD
	goto S
t:
	bG = m.G1
	if bG == 2 {
		goto T
	}
	x = l
	L = F
	N = v
	O = n
U:
	bP = m.G1
	bQ = m.G1
	if bQ == 2 {
		goto V
	}
	ap = 0
W:
	if base.B2i32(bP == 0)|base.B2i32(ap == 0) != 0 {
		goto X
	}
	ar = x
Y:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	b9 = m.G1
	if b9 == at {
		B = v
		C = l
		D = n
		E = at
		goto a
	}
	z = as
	goto u
T:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bL
	L = bM
	N = bN
	O = bO
	goto U
aa:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = O
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	as = 0
	goto d
V:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ap = bW
	goto W
X:
	aq = 1
	m.StepsLeft = b - 1
	bX = Fn10948(m, x, L, N, O, aq)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == aq {
		goto aa
	}
	ar = bX
	goto Y
Z:
	as = ar
	goto d
v:
	m.StepsLeft = b - 1
	cb = Fn9640(m, p, z)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		B = z
		C = l
		D = n
		E = 2
		goto a
	}
	P = cb
	goto w
x:
	m.G0 = e + 16
	m.StepsLeft = b
	return P
z:
	aw = 0
	cf = m.G1
	if cf == 2 {
		goto ab
	}
	A = Q
	S = aw
	T = 1
ac:
	cn = m.G1
	if cn == 2 {
		goto ad
	}
	U = aw
ae:
	cu = m.G1
	ax = 0
	if base.B2i32(cu == ax)|base.B2i32(U == ax) != 0 {
		goto af
	}
	V = A
ag:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(U == 1) != 0 {
		goto ah
	}
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
ak:
	cJ = m.G1
	if cJ == 1 {
		B = Q
		C = au
		D = av
		E = 3
		goto a
	}
	goto A
ab:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	cl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(R)+8))
	A = ck
	S = cl
	T = cm
	goto ac
e:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aA
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(W))) = az
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = T
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	goto ak
ad:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	U = ct
	goto ae
af:
	m.StepsLeft = b - 1
	cv = Fn10881(m, A, S, T)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		az = A
		aA = 0
		goto e
	}
	V = cv
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5273(m, V)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cy = m.G1
	if cy == ay {
		az = V
		aA = ay
		goto e
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = Fn8997(m, q, f, d, n)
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
func Fn9998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, ba, bb, bc, bd, be, G, bf, bg, bh, bi, f, H, c, aw, bj int32
	var bk, bl, bm, bn, bo, bp, i, bq, br, ax, ay, o, bs, az, bt, aA int32
	var Z, aB, bu, bv, I, bw, aC, aa, bx, by, bz, bA, bB, aD, bC, bD int32
	var j, aE, bE, bF, bG, bH, bI, bJ, bK, ab, bL, aF, J, aG, bM, K int32
	var bN, aH, bO, bP, ac, bQ, p, aI, bR, bS, ad, bT, bU, aJ, bV, aK int32
	var bW, aL, aM, aN, bX, bY, bZ, b0, b1, b2, aO, b3, b4, b5, ae, b6 int32
	var g, b7, aP, b8, af, b9, ca, aQ, cb, q, cc, cd, L, ce, cf, cg int32
	var ch, ci, r, cj, ck, cl, cm, cn, d, h, e, aR, aS, co, cp, cq int32
	var cr, cs, ct, cu, k, cv, cw, aT, s, l, cx, ag, t, cy, aU, ah int32
	var cz, aV, cA, cB, cC, aW, cD, n, cE, u, cF, v, cG, cH, cI, ai int32
	var cJ, cK, aX, cL, N, O, P, cM, cN, cO, w, x, y, z, cP, cQ int32
	var cR, cS, cT, cU, A, cV, cW, cX, aY, cY, aZ, cZ, a0, B, Q, c0 int32
	var a1, aj, c1, a2, a3, R, S, c2, ak, c3, c4, al, c5, am, a4, an int32
	var c6, a5, T, ao, U, c7, ap, c8, c9, da, db, dc, aq, dd, de, df int32
	var V, ar, as, dg, dh, di, dj, dk, dl, dm, at, dn, a6, do, dp, au int32
	var dq, a7, dr, ds, a8, a9, dt, du, dv, dw, dx, dy, av, dz, dA, dB int32
	var dC, dD, W, dE, C, D, E, F, dF, dG, dH, dI, dJ, dK, X, dL int32
	var dM, dN int32
	Y = 0
	ba = m.G1
	if ba == 2 {
		goto l
	}
	f = l0
	H = l1
	c = l2
	aw = Y
m:
	bj = m.G1
	if bj == 2 {
		goto n
	}
	i = Y
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	ay = Y
	o = aw
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	I = H
s:
	bw = m.G1
	aC = 0
	if base.B2i32(bw == aC)|base.B2i32(i == aC) != 0 {
		goto t
	}
	g = I
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	af = f
w:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	q = af
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
A:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	aZ = q
C:
	cZ = m.G1
	if cZ == 0 {
		goto D
	}
	R = aZ
	S = g
E:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	al = c
G:
	c5 = m.G1
	if c5 == 0 {
		W = al
		goto d
	}
	am = R
	a4 = S
	an = al
H:
	c6 = m.G1
	a5 = 0
	if base.B2i32(c6 == a5)&base.B2i32(a5 <= am) != 0 {
		W = an
		goto d
	}
	T = am
	ao = a4
	U = an
g:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	dD = m.G1
	if dD == 0 {
		goto K
	}
	W = U
d:
	dE = m.G1
	if dE == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f = bf
	H = bg
	c = bh
	aw = bi
	goto m
a:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = F
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(X))) = C
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = o
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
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
	i = bp
	goto o
p:
	br = m.G0
	ax = br - 16
	m.G0 = ax
	ay = base.B2i32(f <= 0)
	o = ax
	goto q
r:
	if ay != 0 {
		am = f
		a4 = H
		an = c
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(f<<2+H-4)))
	bt = m.G0
	aA = 16
	Z = bt - aA
	m.G0 = Z
	m.StepsLeft = b - 1
	aB = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aB
	bu = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	m.StepsLeft = b - 1
	bv = Fn10861(m, bu)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aA
	if bv == 0 {
		T = f
		ao = az
		U = c
		goto g
	}
	I = az
	goto s
t:
	aa = 0
	bx = m.G1
	if bx == 2 {
		goto M
	}
	j = I
	aE = aa
N:
	bE = m.G1
	if bE == 2 {
		goto O
	}
	ab = aa
P:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
	J = aE
	aG = aa
R:
	bM = m.G1
	if bM == 0 {
		goto S
	}
	K = J
T:
	bN = m.G1
	aH = 0
	if base.B2i32(bN == aH)|base.B2i32(ab == aH) != 0 {
		goto U
	}
	ac = j
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
	p = ac
	aI = K
X:
	bR = m.G1
	if bR == 0 {
		goto Y
	}
	ad = aI
Z:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(ab == 1) != 0 {
		goto aa
	}
	aK = p
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b6 = m.G1
	if b6 == 1 {
		C = f
		D = I
		E = c
		F = 0
		goto a
	}
	g = ae
	goto u
M:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(aD)))
	bD = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	j = bC
	aE = bD
	goto N
h:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aN
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	ae = 0
	goto e
O:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ab = bK
	goto P
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	J = aF
	aG = aF & 32768
	goto R
S:
	if aG != 0 {
		p = j
		aI = J
		goto X
	}
	K = int32(uint32(J)>>16) & 15
	goto T
U:
	m.StepsLeft = b - 1
	bO = Fn6033(m, j, K)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		aL = j
		aM = K
		aN = 0
		goto h
	}
	ac = bO
	goto V
W:
	ae = ac
	goto e
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(p+28)))
	ad = bS
	goto Z
aa:
	m.StepsLeft = b - 1
	bU = Fn6033(m, p, ad)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bV = m.G1
	if bV == aJ {
		aL = p
		aM = ad
		aN = aJ
		goto h
	}
	aK = bU
	goto ab
ac:
	ae = aK
	goto e
v:
	aP = f - 1
	if aP != 0 {
		T = aP
		ao = g
		U = c
		goto g
	}
	b8 = base.B2i32(g == 2)
	if g == 2 {
		W = c
		goto d
	}
	af = b8
	goto w
x:
	m.StepsLeft = b - 1
	ca = Fn9985(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cb = m.G1
	if cb == aQ {
		C = af
		D = g
		E = c
		F = aQ
		goto a
	}
	q = ca
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	goto A
B:
	L = 0
	ce = m.G1
	if ce == 2 {
		goto ad
	}
	d = q
	h = g
	e = L
	aR = L
	aS = L
ae:
	co = m.G1
	if co == 2 {
		goto af
	}
	k = L
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	s = aR
	l = aS
ai:
	cx = m.G1
	if cx == 0 {
		goto aj
	}
	t = s
ak:
	cy = m.G1
	if t != 0 {
		goto al
	}
	aU = 1
am:
	ah = 0
	cz = m.G1
	if base.B2i32(cz == ah)|base.B2i32(k == ah) != 0 {
		goto an
	}
	aV = ah
ao:
	if aV != 0 {
		goto ap
	}
aq:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(k == 1) != 0 {
		goto ar
	}
	n = h
as:
	cE = m.G1
	if cE != 0 {
		goto at
	}
	u = base.B2i32(e == 0)
au:
	cF = m.G1
	if cF == 0 {
		goto av
	}
	v = e
aw:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(k == 2) != 0 {
		goto ax
	}
ay:
	cI = m.G1
	if cI == 0 {
		aX = v
		goto az
	}
	ai = v
aA:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 3) != 0 {
		goto aB
	}
aC:
	aX = ai
az:
	cL = m.G1
	if cL == 0 {
		goto aD
	}
	N = n
	O = aX
	P = u
f:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(k == 4) != 0 {
		goto aE
	}
aF:
	cO = m.G1
	if cO == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cY = m.G1
	if cY == 1 {
		C = q
		D = g
		E = c
		F = 2
		goto a
	}
	aZ = aY
	goto C
ad:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = cj
	h = cn
	e = ck
	aR = cl
	aS = cm
	goto ae
b:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = z
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 20
	aY = 0
	goto i
af:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	k = cu
	goto ag
ah:
	cw = m.G0
	aT = cw - 16
	m.G0 = aT
	s = base.B2i32(d == 0)
	l = aT
	goto ai
aj:
	if s != 0 {
		N = h
		O = e
		P = s
		goto f
	}
	if d&3 != 0 {
		N = h
		O = e
		P = s
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag&2048 != 0 {
		N = h
		O = e
		P = ag
		goto f
	}
	t = base.B2i32(ag&16415 != 16389)
	goto ak
al:
	aU = cy
	goto am
an:
	aV = aU
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn9598(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		w = h
		x = e
		y = t
		z = 0
		goto b
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	cC = Fn7699(m, h, 8, 25247948, 3409)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cD = m.G1
	if cD == aW {
		w = h
		x = e
		y = t
		z = aW
		goto b
	}
	n = cC
	goto as
at:
	u = t
	goto au
av:
	if u != 0 {
		ai = e
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	v = l + 4
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn6021(m, n, 2952, v)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		w = n
		x = v
		y = u
		z = 2
		goto b
	}
	goto ay
aB:
	m.StepsLeft = b - 1
	Fn6021(m, n, 2953, d)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		w = n
		x = ai
		y = u
		z = 3
		goto b
	}
	goto aC
aD:
	m.G0 = l + 16
	aY = d
	goto i
aE:
	m.StepsLeft = b - 1
	Fn5243(m, d)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		w = N
		x = O
		y = P
		z = 4
		goto b
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	B = c + 4
c:
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if Q == 0 {
		goto aH
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if c0&8220 != 0 {
		goto aI
	}
	a2 = Q
aJ:
	a3 = a2
aK:
	R = o + 12
	S = a3
	goto E
j:
	switch c {
	case 0:
		B = 28518452
		goto c
	default:
	case 2:
		goto aL
	case 6:
		goto aM
	}
	if c&1 != 0 {
		goto aN
	}
	a0 = 28520028
aO:
	B = a0
	goto c
aM:
	B = 28518448
	goto c
aL:
	B = 28518444
	goto c
aN:
	a0 = 28518380
	goto aO
aH:
	a3 = 0
	goto aK
aI:
	a1 = Q
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(a1+20)))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if c1&8220 != 0 {
		a1 = aj
		goto aP
	}
	a2 = aj
	goto aJ
F:
	ak = 1
	m.StepsLeft = b - 1
	c3 = Fn7689(m, ak, R, S, ak)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == ak {
		C = R
		D = S
		E = c
		F = 3
		goto a
	}
	al = c3
	goto G
I:
	ap = 0
	c8 = m.G1
	if c8 == 2 {
		goto aQ
	}
	V = T
	ar = ap
	as = ap
aR:
	dg = m.G1
	if dg == 2 {
		goto aS
	}
	at = ap
aT:
	dn = m.G1
	a6 = 0
	if base.B2i32(dn == a6)|base.B2i32(at == a6) != 0 {
		goto aU
	}
	au = V
aV:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(at == 1) != 0 {
		goto aW
	}
aX:
	ds = m.G1
	if ds == 0 {
		goto aY
	}
aZ:
	dC = m.G1
	if dC == 1 {
		C = T
		D = ao
		E = U
		F = 4
		goto a
	}
	goto J
aQ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(aq)))
	de = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	V = dd
	ar = de
	as = df
	goto aR
k:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = a9
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a8
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = as
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	goto aZ
aS:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	at = dm
	goto aT
aU:
	m.StepsLeft = b - 1
	do = Fn10881(m, V, ar, as)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		a8 = V
		a9 = 0
		goto k
	}
	au = do
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5273(m, au)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dr = m.G1
	if dr == a7 {
		a8 = au
		a9 = a7
		goto k
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = o + 16
	m.StepsLeft = b
	return W
}
func Fn10269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var aA, dS, dT, dU, aB, N, v, dV, dW, dX, dY, dZ, d0, d1, w, d2 int32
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
	k = 27882336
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
	Fn5139(m, C, k)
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
	Fn5140(m, f, ad)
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
	cM = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(am)+4))
	h = cL
	an = cN
	ao = cM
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
	cW = Fn5838(m, 16)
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
	c1 = Fn5677(m, as, I)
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
	Fn10071(m, aw, ay, ax)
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
	N = 25196699
	v = bu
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
	N = dT
	v = dU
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
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = S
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
	d5 = Fn9446(m, N, v)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		R = N
		S = v
		T = 0
		goto b
	}
	O = d5
	goto aY
aZ:
	d8 = *(*int32)(unsafe.Add(a, _consts[79]))
	P = d8
	goto a0
a1:
	m.StepsLeft = b - 1
	ea = Fn5103(m, P, O)
	a = m.M
	b = m.StepsLeft
	bx = 1
	eb = m.G1
	if eb == bx {
		R = P
		S = O
		T = bx
		goto b
	}
	x = ea
	goto a2
a3:
	ed = *(*int32)(unsafe.Add(a, _consts[80]))
	Q = ed
	goto a4
a5:
	m.StepsLeft = b - 1
	ef = Fn10742(m, x, Q, aB)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		R = Q
		S = x
		T = 2
		goto b
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5273(m, x)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		R = Q
		S = x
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
func Fn10701(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, t, f, H, I int32
	var J, aj, ak, al, am, an, ao, ap, k, aq, ar, K, as, c, u, at int32
	var g, au, v, L, av, w, x, l, N, aw, n, h, ax, O, P, ay int32
	var az, aA, aB, aC, o, aD, aE, aF, aG, y, z, p, Q, aH, aI, aJ int32
	var aK, aL, aM, aN, R, aO, aP, i, A, B, aQ, S, C, aR, aS, T int32
	var aT, aU, aV, aW, aX, aY, aZ, q, a0, a1, a2, U, a3, D, a4, r int32
	var V, a5, s, a6, a7, W, a8, X, Y, a9, ba, bb, bc, bd, be, E int32
	var F, G, bf, bg, bh, bi, bj, bk, j, bl, bm, bn int32
	_, _ = a7, bc
	d = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	t = l0
	f = l1
	H = d
	I = d
	J = d
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	k = d
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	c = H
	u = I
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	x = u
	l = J
	N = d
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	n = x
	h = l
n:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(k == O) != 0 {
		goto o
	}
	D = n
p:
	a4 = m.G1
	if a4 == 0 {
		X = D
		Y = h
		goto q
	}
	r = D
	V = h
r:
	a5 = m.G1
	if a5 != 0 {
		goto s
	}
	s = c + 15
t:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	X = r
	Y = s
q:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
x:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
a:
	be = m.G1
	if be == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = ae
	f = af
	H = ai
	I = ag
	J = ah
	goto f
b:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = G
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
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
	k = ap
	goto h
i:
	ar = m.G0
	K = ar - 16
	m.G0 = K
	as = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = K
	u = as
	goto j
k:
	if u != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if g == 0 {
		goto a
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(au)
	if g&3 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v&31 != 26 {
		goto c
	}
	if v&127002 == 53274 {
		goto c
	}
	if v&131072 != 0 {
		goto B
	}
	L = 1610612736
C:
	w = L
D:
	x = w
	l = g
	N = base.B2i32(w&67108864 == 0)
	goto l
c:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	w = av
	goto D
B:
	L = 1879048193
	goto C
m:
	if N != 0 {
		r = x
		V = l
		goto r
	}
	n = l + 12
	h = c + 15
	goto n
o:
	P = 0
	ay = m.G1
	if ay == 2 {
		goto E
	}
	y = n
	z = 4994
	p = h
	Q = P
F:
	aH = m.G1
	if aH == 2 {
		goto G
	}
	R = P
H:
	aO = m.G1
	if aO == 0 {
		goto I
	}
	A = z
	B = Q
J:
	aQ = m.G1
	S = 0
	if base.B2i32(aQ == S)|base.B2i32(R == S) != 0 {
		goto K
	}
	T = p
L:
	aT = m.G1
	if aT == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a3 = m.G1
	if a3 == 1 {
		E = n
		F = h
		G = 0
		goto b
	}
	D = U
	goto p
E:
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
	y = aD
	z = aE
	p = aF
	Q = aG
	goto F
N:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = C
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	U = 0
	goto d
G:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	R = aN
	goto H
I:
	aP = m.G0
	i = aP - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	A = i + 8
	B = i
	goto J
K:
	C = 0
	m.StepsLeft = b - 1
	aR = Fn9484(m, y, 4482, C, A, C)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto N
	}
	T = aR
	goto L
M:
	m.G0 = B + 16
	U = T
	goto d
s:
	s = V
	goto t
u:
	m.StepsLeft = b - 1
	a7 = Fn9393(m, r, 4995, s)
	a = m.M
	b = m.StepsLeft
	W = 1
	a8 = m.G1
	if a8 == W {
		E = r
		F = s
		G = W
		goto b
	}
	goto v
w:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if ba != 1 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	bc = Fn10698(m, t, f)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		E = X
		F = Y
		G = 2
		goto b
	}
	goto a
z:
	m.G0 = c + 16
	goto A
}
func Fn10800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aQ, aR, aS, aT, aU, o, aV, aW, aX, aY, aZ, p, P, at, Q int32
	var R, a0, a1, a2, a3, a4, a5, a6, f, a7, a8, t, u, q, a9, au int32
	var ba, bb, d, bc, bd, e, g, be, bf, bg, av, bh, S, bi, T, bj int32
	var v, bk, bl, bm, bn, bo, w, bp, bq, br, bs, U, aw, V, W, bt int32
	var bu, bv, bw, bx, by, bz, x, bA, bB, y, z, i, bC, ax, bD, bE int32
	var A, bF, ay, bG, B, C, bH, bI, az, bJ, D, bK, bL, bM, aA, bN int32
	var X, Y, Z, aa, bO, bP, bQ, bR, bS, bT, E, bU, bV, bW, aB, bX int32
	var F, bY, bZ, b0, G, b1, b2, b3, b4, b5, b6, aC, b7, b8, ab, ac int32
	var b9, ca, cb, cc, cd, ce, cf, cg, aD, ch, ci, cj, ck, cl, cm, cn int32
	var co, aE, cp, cq, cr, cs, ct, H, cu, aF, cv, cw, cx, cy, cz, ad int32
	var cA, cB, cC, I, h, aG, cD, cE, cF, cG, cH, cI, cJ, J, cK, cL int32
	var ae, c, cM, aH, af, cN, aI, cO, cP, K, cQ, cR, cS, L, cT, cU int32
	var aJ, cV, ag, cW, N, ah, cX, cY, cZ, aK, c0, ai, aj, ak, c1, c2 int32
	var c3, c4, c5, c6, al, c7, c8, c9, aL, da, am, db, dc, dd, de, df int32
	var dg, an, dh, di, dj, O, ao, ap, dk, dl, dm, dn, do, dp, dq, aq int32
	var dr, aM, ds, dt, ar, du, aN, dv, dw, aO, aP, dx, dy, dz, dA, dB int32
	var dC, as, dD, dE, dF, dG, dH, j, k, l, n, dI, dJ, dK, dL, dM int32
	var dN, r, dO, dP, dQ int32
	s = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	p = l0
	P = l1
	at = s
	Q = s
	R = s
j:
	a0 = m.G1
	if a0 == 2 {
		goto k
	}
	f = s
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	u = P
	q = at
n:
	a9 = m.G1
	au = 0
	if base.B2i32(a9 == au)|base.B2i32(f == au) != 0 {
		goto o
	}
	d = u
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	e = Q
	g = R
r:
	be = m.G1
	if be == 0 {
		goto s
	}
t:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	S = d
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	T = S
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	F = T
z:
	bY = m.G1
	if bY == 0 {
		goto A
	}
	G = F
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	ct = m.G1
	if ct == 0 {
		goto E
	}
	H = G
d:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	am = H
G:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	dH = m.G1
	if dH == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = aV
	P = aZ
	at = aW
	Q = aX
	R = aY
	goto j
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = n
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 20
	m.StepsLeft = b
	return 0
k:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	f = a6
	goto l
m:
	a8 = m.G0
	t = a8 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = P
	u = t + 12
	q = t
	goto n
o:
	m.StepsLeft = b - 1
	ba = Fn10050(m, u)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = u
		k = Q
		l = R
		n = 0
		goto a
	}
	d = ba
	goto p
q:
	bd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e = bd
	g = base.B2i32(d == 0)
	goto r
s:
	if g != 0 {
		T = d
		goto x
	}
	if base.B2i32(d&14 == 10)&base.B2i32(174 < uint32(d)) == 0 {
		H = d
		goto d
	}
	goto t
u:
	m.StepsLeft = b - 1
	bg = Fn10787(m, p, d)
	a = m.M
	b = m.StepsLeft
	av = 1
	bh = m.G1
	if bh == av {
		j = d
		k = e
		l = g
		n = av
		goto a
	}
	S = bg
	goto v
w:
	m.G0 = q + 16
	m.StepsLeft = b
	return S
y:
	v = 0
	bk = m.G1
	if bk == 2 {
		goto K
	}
	U = e
	aw = v
	V = v
	W = v
L:
	bt = m.G1
	if bt == 2 {
		goto M
	}
	x = v
N:
	bA = m.G1
	if bA == 0 {
		goto O
	}
	z = U
	i = aw
P:
	bC = m.G1
	ax = 0
	if base.B2i32(bC == ax)|base.B2i32(x == ax) != 0 {
		goto Q
	}
	A = W
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	B = z
	C = V
T:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(x == 1) != 0 {
		goto U
	}
	D = B
V:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(x == 2) != 0 {
		goto W
	}
	aA = D
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bX = m.G1
	if bX == 1 {
		j = T
		k = e
		l = g
		n = 2
		goto a
	}
	F = aB
	goto z
K:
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
	U = bp
	aw = bs
	V = bq
	W = br
	goto L
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aa
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Z
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	aB = 0
	goto e
M:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	x = bz
	goto N
O:
	bB = m.G0
	y = bB - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = U
	z = y + 12
	i = y
	goto P
Q:
	m.StepsLeft = b - 1
	bD = Fn9655(m, z)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		X = z
		Y = V
		Z = W
		aa = 0
		goto b
	}
	A = bD
	goto R
S:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	B = ay
	C = bG
	goto T
U:
	m.StepsLeft = b - 1
	bI = Fn4625(m, B)
	a = m.M
	b = m.StepsLeft
	az = 1
	bJ = m.G1
	if bJ == az {
		X = B
		Y = C
		Z = A
		aa = az
		goto b
	}
	D = bI
	goto V
W:
	m.StepsLeft = b - 1
	bL = Fn10020(m, A, C, D, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		X = D
		Y = C
		Z = A
		aa = 2
		goto b
	}
	aA = bL
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	m.G0 = i + 16
	aB = base.B2i32(aA == 10)
	goto e
A:
	bZ = base.B2i32(F == 0)
	if F == 0 {
		H = bZ
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = b0
	goto B
C:
	b2 = m.G1
	if b2 == 2 {
		goto Z
	}
	ab = p
	ac = G
aa:
	b9 = m.G1
	ca = m.G1
	if ca == 2 {
		goto ab
	}
	aD = 0
ac:
	if base.B2i32(b9 == 0)|base.B2i32(aD == 0) != 0 {
		goto ad
	}
ae:
	ci = m.G1
	if ci == 0 {
		goto af
	}
ag:
	cs = m.G1
	if cs == 1 {
		j = G
		k = e
		l = g
		n = 3
		goto a
	}
	goto D
Z:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ab = b7
	ac = b8
	goto aa
ah:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ab
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ac
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	goto ag
ab:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aD = cg
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn10768(m, 25291206, ab, ac)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ah
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aF = 0
	cv = m.G1
	if cv == 2 {
		goto ai
	}
	I = 25268348
	h = 49
	aG = aF
aj:
	cD = m.G1
	if cD == 2 {
		goto ak
	}
	J = aF
al:
	cK = m.G1
	if cK == 0 {
		goto am
	}
	c = aG
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	af = I
ap:
	cN = m.G1
	aI = 0
	if base.B2i32(cN == aI)|base.B2i32(J == aI) != 0 {
		goto aq
	}
ar:
	cP = m.G1
	if cP == 0 {
		goto as
	}
	K = af
f:
	cQ = m.G1
	if cQ == 0 {
		goto at
	}
	L = K
au:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(J == 1) != 0 {
		goto av
	}
	ag = L
aw:
	cW = m.G1
	if cW == 0 {
		goto ax
	}
	N = ag
	ah = h
ay:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(J == 2) != 0 {
		goto az
	}
	aK = N
aA:
	c0 = m.G1
	if c0 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	da = m.G1
	if da == 1 {
		j = H
		k = e
		l = g
		n = 4
		goto a
	}
	am = aL
	goto G
ai:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	cB = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	I = cA
	h = cC
	aG = cB
	goto aj
c:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ak
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = c
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	aL = 0
	goto g
ak:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	J = cJ
	goto al
am:
	cL = m.G0
	ae = cL - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 1610612736
	c = ae
	goto an
ao:
	if I != 0 {
		K = I
		goto f
	}
	aH = 25404859
	if h == 0 {
		K = aH
		goto f
	}
	af = aH
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343042)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		ai = af
		aj = h
		ak = 0
		goto c
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	cR = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cR
	cS = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(cS)
	L = c + 4
	goto au
av:
	m.StepsLeft = b - 1
	cU = Fn9558(m, L)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cV = m.G1
	if cV == aJ {
		ai = L
		aj = h
		ak = aJ
		goto c
	}
	ag = cU
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	N = c + 4
	ah = c + 30
	goto ay
az:
	m.StepsLeft = b - 1
	cY = Fn9532(m, 28519984, N, ah)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ai = N
		aj = ah
		ak = 2
		goto c
	}
	aK = cY
	goto aA
aB:
	m.G0 = c + 32
	aL = aK
	goto g
H:
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	O = am
	ao = p
	ap = e
aD:
	dk = m.G1
	if dk == 2 {
		goto aE
	}
	aq = 0
aF:
	dr = m.G1
	aM = 0
	if base.B2i32(dr == aM)|base.B2i32(aq == aM) != 0 {
		goto aG
	}
	ar = O
aH:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aq == 1) != 0 {
		goto aI
	}
aJ:
	dw = m.G1
	if dw == 0 {
		goto aK
	}
aL:
	dG = m.G1
	if dG == 1 {
		j = am
		k = e
		l = g
		n = 5
		goto a
	}
	goto I
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(an)))
	di = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(an)+8))
	O = dh
	ao = di
	ap = dj
	goto aD
h:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = aP
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aO
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	goto aL
aE:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aq = dq
	goto aF
aG:
	m.StepsLeft = b - 1
	ds = Fn5157(m, O, ao, ap)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aO = O
		aP = 0
		goto h
	}
	ar = ds
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5273(m, ar)
	a = m.M
	b = m.StepsLeft
	aN = 1
	dv = m.G1
	if dv == aN {
		aO = ar
		aP = aN
		goto h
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
}
func Fn10891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aq, ar, as, at, au, g, av, aw, ax, ay, az, c, B, p, h int32
	var Q, aA, aB, aC, aD, aE, aF, aG, i, aH, C, aI, D, q, aJ, R int32
	var aK, S, aL, E, aM, T, f, j, aN, U, aO, aP, r, aQ, V, aR int32
	var aS, d, k, l, s, aT, e, aU, aV, aW, aX, F, G, W, X, Y int32
	var aY, Z, aa, aZ, H, ab, ac, a0, a1, ad, ae, n, I, a2, af, ag int32
	var a3, a4, t, a5, a6, ah, a7, J, a8, K, L, a9, ai, ba, bb, bc int32
	var bd, be, aj, bf, bg, N, u, bh, bi, bj, bk, bl, bm, bn, ak, bo int32
	var bp, al, bq, am, br, bs, bt, bu, bv, bw, bx, by, an, bz, bA, bB int32
	var bC, bD, v, w, bE, bF, bG, x, bH, bI, bJ, ao, bK, y, z, A int32
	var bL, bM, bN, bO, bP, bQ, o, bR, bS, bT int32
	var bU, bV, O, ap int64
	P = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	c = l0
	B = l1
	p = l2
	h = l3
	Q = P
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	i = P
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	l = B
	s = Q
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	I = s
n:
	a2 = m.G1
	af = 0
	if base.B2i32(a2 == af)|base.B2i32(i == af) != 0 {
		goto o
	}
	t = I
p:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	J = c
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	K = J
	L = t
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	v = K
	w = L
d:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	x = v
y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	ao = x
A:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = av
	B = az
	p = aw
	h = ax
	Q = ay
	goto h
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = A
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = z
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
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
	i = aG
	goto j
k:
	C = *(*int32)(unsafe.Add(a, uint32(B+16)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aI&2 == 0 {
		goto C
	}
	T = C
D:
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(T-8)))
	if j == f {
		d = f
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	switch int32(uint32(aN)>>12)&31 - 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		d = f
	case 5:
		goto G
	}
a:
	k = d
e:
	l = k
	s = base.B2i32(k == 0)
	goto l
C:
	D = C
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(D-8)))
	if q == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	switch int32(uint32(aJ)>>12)&31 - 1 {
	case 0:
		d = q
		goto a
	default:
	case 5:
		goto I
	}
f:
	aL = *(*int32)(unsafe.Add(a, uint32(D-4)))
	E = aL & -4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aM&2 == 0 {
		D = E
		goto H
	}
	T = E
	goto D
I:
	R = *(*int32)(unsafe.Add(a, uint32(q+8)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aK&15 != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if S != 0 {
		d = S
		goto a
	}
	goto f
F:
	r = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if r == 0 {
		d = f
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	switch int32(uint32(aQ)>>12)&31 - 1 {
	case 0:
		goto J
	default:
		d = f
		goto a
	case 5:
		goto K
	}
E:
	k = j
	goto e
G:
	U = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aO&15 != 0 {
		d = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(U+12)))
	k = aP
	goto e
J:
	d = r
	goto a
K:
	V = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aR&15 != 0 {
		d = f
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(V+12)))
	k = aS
	goto e
m:
	if s != 0 {
		K = c
		L = s
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		n = e
		goto c
	}
	bU = *(*int64)(unsafe.Add(a, uint32(e+8)))
	bV = *(*int64)(unsafe.Add(a, _consts[81]))
	if bU != bV {
		n = e
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if aU != l {
		n = e
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+20)))
	O = *(*int64)(unsafe.Add(a, uint32(aV+80)))
	if O == 0 {
		goto L
	}
	aZ = m.G0
	H = aZ - 16
	m.G0 = H
	ab = *(*int32)(unsafe.Add(a, _consts[43]))
	if ab == 0 {
		goto M
	}
	ad = ab
N:
	ap = *(*int64)(unsafe.Add(a, uint32(ad+8)))
	m.G0 = H + 16
	ae = base.B2i32(O == ap)
	if O == ap {
		v = c
		w = ae
		goto d
	}
	n = ae
c:
	I = n
	goto n
L:
	aW = *(*int32)(unsafe.Add(a, _consts[43]))
	if aW != 0 {
		v = c
		w = e
		goto d
	}
	aX = m.G0
	F = 16
	G = aX - F
	m.G0 = G
	m.StepsLeft = b - 1
	W = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(X+F)))
	Z = *(*int32)(unsafe.Add(a, uint32(aY+32)))
	m.G0 = G + F
	aa = base.B2i32(base.B2i32(Z == Y) == 0)
	if base.B2i32(Z == Y) == 0 {
		n = aa
		goto c
	}
	v = c
	w = aa
	goto d
M:
	m.StepsLeft = b - 1
	ac = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ac
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	ad = a1
	goto N
o:
	ag = 1
	m.StepsLeft = b - 1
	a3 = Fn10892(m, l, ag)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == ag {
		y = c
		z = I
		A = 0
		goto b
	}
	t = a3
	goto p
q:
	m.StepsLeft = b - 1
	a6 = Fn10893(m, c, t, p, l, h)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a7 = m.G1
	if a7 == ah {
		y = c
		z = t
		A = ah
		goto b
	}
	J = a6
	goto r
s:
	m.StepsLeft = b
	return J
u:
	ai = 0
	ba = m.G1
	if ba == 2 {
		goto O
	}
	N = 25272984
	u = ai
P:
	bh = m.G1
	if bh == 2 {
		goto Q
	}
	ak = ai
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
T:
	bq = m.G1
	am = 0
	if base.B2i32(bq == am)|base.B2i32(ak == am) != 0 {
		goto U
	}
V:
	bs = m.G1
	if bs == 0 {
		goto W
	}
X:
	bC = m.G1
	if bC == 1 {
		y = K
		z = L
		A = 2
		goto b
	}
	goto v
O:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	bg = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	N = bf
	u = bg
	goto P
Y:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(an))) = N
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = u
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	goto X
Q:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ak = bn
	goto R
S:
	bp = m.G0
	al = bp - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = u
	goto T
U:
	m.StepsLeft = b - 1
	Fn5127(m, N, u)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto Y
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+20)))
	x = bG
	goto y
z:
	m.StepsLeft = b - 1
	bI = Fn10723(m, x, p, 10)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		y = x
		z = w
		A = 3
		goto b
	}
	ao = bI
	goto A
B:
	m.StepsLeft = b
	return ao
}
func Fn10946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, F, G, H, I, J, f, K, L, N, O, P, n, g, d, v int32
	var w, Q, R, S, T, U, V, W, o, X, x, h, y, z, A, Y int32
	var i, p, q, Z, aa, ab, r, ac, ad, s, t, k, u, ae, B, af int32
	var ag, b, ah, ai, aj, C, ak, e, al, am, D, E, an, ao, ap, aq int32
	var ar, as, j, at, au, av int32
	l = 0
	F = m.G1
	if F == 2 {
		goto e
	}
	n = l0
	g = l1
	d = l2
	v = l
	w = l
f:
	Q = m.G1
	if Q == 2 {
		goto g
	}
	o = l
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	i = d
	p = v
	q = w
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	s = n
	t = g
	k = i
	u = p
l:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(o == B) != 0 {
		goto m
	}
	b = u
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
p:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
r:
	e = b
a:
	al = m.G1
	if al == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 20
	J = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = K
	g = P
	d = L
	v = N
	w = O
	goto f
c:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = E
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 20
	m.StepsLeft = c
	return 0
g:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	o = W
	goto h
i:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	h = d + 4
b:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = 4
	A = *(*int32)(unsafe.Add(a, uint32(g+z)))
	Y = *(*int32)(unsafe.Add(a, uint32(A+z)))
	i = A
	p = base.B2i32(y != Y)
	q = y
	goto j
d:
	switch d {
	case 0:
		h = 28518452
		goto b
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	if d&1 != 0 {
		goto v
	}
	x = 28520028
w:
	h = x
	goto b
u:
	h = 28518448
	goto b
t:
	h = 28518444
	goto b
v:
	x = 28518380
	goto w
k:
	if p != 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if ab&128 == 0 {
		e = i
		goto a
	}
x:
	r = 27882224
	if i == r {
		e = r
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	s = g + 4
	t = ad
	k = ac
	u = r
	goto l
m:
	m.StepsLeft = c - 1
	af = Fn10904(m, t, q)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		D = u
		E = 0
		goto c
	}
	b = af
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	if k == 0 {
		e = b
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ai&64 != 0 {
		e = b
		goto a
	}
	if b&3 != 0 {
		e = b
		goto a
	}
	goto p
q:
	m.StepsLeft = c - 1
	Fn5669(m, k, b)
	a = m.M
	c = m.StepsLeft
	C = 1
	ak = m.G1
	if ak == C {
		D = b
		E = C
		goto c
	}
	goto r
s:
	am = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = c
	return am
}
func Fn10968(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bA, bB, bC, bD, bE, i, bF, bG, bH, bI, bJ, c, ap, aq, ar int32
	var B, bK, bL, bM, bN, bO, bP, bQ, C, bR, bS, as, bT, bU, o, h int32
	var f, bV, p, bW, at, j, bX, bY, bZ, b0, b1, q, b2, b3, b4, b5 int32
	var r, au, av, aw, b6, b7, b8, b9, ca, cb, cc, ax, cd, ce, D, ay int32
	var az, aA, aB, aC, cf, s, cg, aD, t, aE, u, ch, aF, ci, aG, aH int32
	var aI, aJ, aK, cj, E, F, ck, aL, G, cl, cm, cn, co, cp, cq, cr int32
	var cs, v, ct, cu, cv, cw, aM, cx, aN, cy, aO, H, I, w, aP, aQ int32
	var aR, aS, aT, J, aU, aV, K, aW, aX, L, aY, aZ, cz, N, O, d int32
	var cA, P, a0, cB, Q, x, a1, a2, R, a3, a4, S, T, U, a5, a6 int32
	var a7, V, W, X, a8, a9, ba, cC, bb, cD, bc, cE, g, cF, Y, cG int32
	var cH, cI, cJ, cK, y, cL, cM, cN, cO, Z, aa, ab, bd, cP, cQ, cR int32
	var cS, cT, cU, cV, be, cW, cX, k, ac, ad, cY, bf, ae, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, z, c8, c9, da, bg, db, dc, dd, de, af int32
	var A, bh, bi, ag, bj, bk, ah, ai, aj, bl, bm, bn, ak, al, am, bo int32
	var bp, bq, df, br, dg, bs, dh, an, bt, di, bu, dj, dk, dl, e, dm int32
	var bv, dn, do, ao, dp, bw, dq, bx, by, bz, dr, ds, dt, du, dv, dw int32
	var l, dx, dy, dz int32
	var dA, dB, dC int64
	_, _, _ = cB, cZ, dd
	n = 0
	bA = m.G1
	if bA == 2 {
		goto l
	}
	c = l0
	ap = l1
	aq = n
	ar = n
	B = n
m:
	bK = m.G1
	if bK == 2 {
		goto n
	}
	C = n
o:
	bR = m.G1
	if bR == 0 {
		goto p
	}
	o = ap
	h = aq
	f = ar
q:
	bV = m.G1
	if bV == 0 {
		goto r
	}
	p = o
s:
	bW = m.G1
	at = 0
	if base.B2i32(bW == at)|base.B2i32(C == at) != 0 {
		goto t
	}
u:
	aM = p
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	O = aM
	d = B
x:
	cA = m.G1
	if cA == 0 {
		goto y
	}
	g = O
z:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(C == 1) != 0 {
		goto A
	}
B:
	dc = m.G1
	if dc == 0 {
		goto C
	}
a:
	dk = m.G1
	if dk == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
l:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 20
	bE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = bF
	ap = bG
	aq = bJ
	ar = bH
	B = bI
	goto m
b:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bz
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = h
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 20
	m.StepsLeft = b
	return
n:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	C = bQ
	goto o
p:
	bS = m.G0
	as = bS - 16
	m.G0 = as
	bT = *(*int32)(unsafe.Add(a, _consts[46]))
	bU = *(*int32)(unsafe.Add(a, _consts[43]))
	o = bU
	h = bT
	f = as
	goto q
r:
	if o != 0 {
		aM = o
		goto v
	}
	p = f + 8
	goto s
t:
	j = 0
	bX = m.G1
	if bX == 2 {
		goto F
	}
	r = p
	au = j
	av = j
	aw = j
G:
	b6 = m.G1
	if b6 == 2 {
		goto H
	}
	ax = j
I:
	cd = m.G1
	if cd == 0 {
		goto J
	}
	aD = j
	t = au
	aE = av
	u = aw
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	F = aE
M:
	ck = m.G1
	aL = 0
	if base.B2i32(ck == aL)|base.B2i32(ax == aL) != 0 {
		goto N
	}
c:
	cm = m.G1
	if cm == 0 {
		goto O
	}
d:
	cw = m.G1
	if cw == 1 {
		bx = p
		by = B
		bz = 0
		goto b
	}
	goto u
F:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = b2
	au = b5
	av = b3
	aw = b4
	goto G
P:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = G
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	goto d
H:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ax = cc
	goto I
J:
	ce = m.G0
	D = ce - 16
	m.G0 = D
	ay = *(*int32)(unsafe.Add(a, _consts[46]))
	az = *(*int32)(unsafe.Add(a, _consts[43]))
	if az != 0 {
		s = az
		goto e
	}
	m.StepsLeft = b - 1
	aA = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aA
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if aC == aB {
		s = aB
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	s = cf
e:
	cg = *(*int32)(unsafe.Add(a, uint32(ay+44)))
	aD = base.B2i32(s != cg)
	t = D
	aE = s
	u = ay
	goto K
L:
	if aD == 0 {
		goto Q
	}
	aH = *(*int32)(unsafe.Add(a, _consts[43]))
	if aH != 0 {
		E = aH
		goto f
	}
	m.StepsLeft = b - 1
	aI = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	if aK == aJ {
		E = aJ
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	E = cj
f:
	F = E
	goto M
Q:
	aF = u + 48
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = ci + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	goto c
N:
	G = 0
	m.StepsLeft = b - 1
	Fn11518(m, F, u, G, G, r)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto P
	}
	goto c
O:
	m.G0 = t + 16
	goto d
w:
	aN = h + 740
	cy = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cy + 1
	aO = h + 720
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(aO)))
	if I <= H {
		N = H
		goto g
	}
	if 174 < uint32(c) {
		goto R
	}
	w = c
S:
	aP = *(*int32)(unsafe.Add(a, uint32(h+732)))
	aQ = 2
	aR = aP + I<<(uint(aQ)%32)
	aS = 1
	aT = I - aS
	J = w & aT
	aU = *(*int32)(unsafe.Add(a, uint32(aR+J<<(uint(aQ)%32))))
	if w != int32(uint32(aU)>>(uint(aS)%32)) {
		goto T
	}
	aZ = J
U:
	cz = *(*int32)(unsafe.Add(a, uint32(aP+aZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = cz
	N = 1
g:
	O = base.B2i32(N == 0)
	d = aO
	goto x
R:
	w = int32(uint32(c) >> 4)
	goto S
T:
	aV = J
	K = 1
	aW = aU
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW&1 == 0 {
		N = H
		goto g
	}
	aX = 1
	L = (aV + K) & aT
	aY = *(*int32)(unsafe.Add(a, uint32(aR+L<<2)))
	if w != int32(uint32(aY)>>(uint(aX)%32)) {
		aV = L
		K = K + aX
		aW = aY
		goto V
	}
	aZ = L
	goto U
y:
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P&1 == 0 {
		g = P
		goto z
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(P&-2))) = a0
	cB = 28521552
	dA = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, _consts[82])) = dA + 1
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q <= a0 {
		goto h
	}
	if 174 < uint32(c) {
		goto W
	}
	x = c
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a2 = 2
	R = a1 + Q<<(uint(a2)%32)
	a3 = 1
	a4 = Q - a3
	S = x & a4
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<(uint(a2)%32))))
	if x != int32(uint32(T)>>(uint(a3)%32)) {
		goto Y
	}
	X = S
	a8 = T
Z:
	a9 = R + X<<2
	if a8&1 == 0 {
		goto aa
	}
ab:
	bb = d + 4
	cD = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cD - bc
	*(*int32)(unsafe.Add(a, uint32(a1+X<<2))) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cE & bc
h:
	goto a
W:
	x = int32(uint32(c) >> 4)
	goto X
Y:
	U = 1
	a5 = S
	a6 = T
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6&1 == 0 {
		goto h
	}
	a7 = 1
	V = (U + a5) & a4
	W = *(*int32)(unsafe.Add(a, uint32(R+V<<2)))
	if x != int32(uint32(W)>>(uint(a7)%32)) {
		U = U + a7
		a5 = V
		a6 = W
		goto ac
	}
	X = V
	a8 = W
	goto Z
aa:
	ba = d + 8
	cC = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cC - 1
	goto ab
A:
	Y = 0
	cG = m.G1
	if cG == 2 {
		goto ad
	}
	Z = g
	aa = 5040
	ab = Y
	bd = Y
ae:
	cP = m.G1
	if cP == 2 {
		goto af
	}
	be = Y
ag:
	cW = m.G1
	if cW == 0 {
		goto ah
	}
	ac = aa
	ad = bd
ai:
	cY = m.G1
	bf = 0
	if base.B2i32(cY == bf)|base.B2i32(be == bf) != 0 {
		goto aj
	}
ak:
	c1 = m.G1
	if c1 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = 1
	db = m.G1
	if db == bg {
		bx = g
		by = d
		bz = bg
		goto b
	}
	goto B
ad:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	cM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Z = cL
	aa = cM
	ab = cN
	bd = cO
	goto ae
am:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ae
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ad
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	goto i
af:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	be = cV
	goto ag
ah:
	cX = m.G0
	k = cX - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	ac = k + 8
	ad = k
	goto ai
aj:
	ae = 0
	m.StepsLeft = b - 1
	cZ = Fn9519(m, Z, 4483, ae, ac, ae)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto am
	}
	goto ak
al:
	m.G0 = ad + 16
	goto i
C:
	dd = 28521552
	dB = *(*int64)(unsafe.Add(a, _consts[82]))
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(g+12))))
	*(*int64)(unsafe.Add(a, _consts[82])) = dB + dC
	de = *(*int32)(unsafe.Add(a, uint32(h+736)))
	if de == c {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 0 {
		goto j
	}
	if 174 < uint32(c) {
		goto an
	}
	A = c
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bi = 2
	ag = bh + af<<(uint(bi)%32)
	bj = 1
	bk = af - bj
	ah = A & bk
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<(uint(bi)%32))))
	if A != int32(uint32(ai)>>(uint(bj)%32)) {
		goto ap
	}
	am = ah
	bo = ai
aq:
	bp = ag + am<<2
	if bo&1 == 0 {
		goto ar
	}
as:
	br = d + 4
	dg = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(br))) = dg - bs
	*(*int32)(unsafe.Add(a, uint32(bh+am<<2))) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = dh & bs
j:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bt = int32(8) << (uint(an) % 32)
	if 5 <= uint32(an) {
		goto at
	}
	bu = bt
au:
	dj = *(*int32)(unsafe.Add(a, uint32(g+20)))
	m.StepsLeft = b - 1
	Fn5863(m, dj, bu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, g, 24)
	a = m.M
	b = m.StepsLeft
	goto a
an:
	A = int32(uint32(c) >> 4)
	goto ao
ap:
	aj = 1
	bl = ah
	bm = ai
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm&1 == 0 {
		goto j
	}
	bn = 1
	ak = (aj + bl) & bk
	al = *(*int32)(unsafe.Add(a, uint32(ag+ak<<2)))
	if A != int32(uint32(al)>>(uint(bn)%32)) {
		aj = aj + bn
		bl = ak
		bm = al
		goto av
	}
	am = ak
	bo = al
	goto aq
ar:
	bq = d + 8
	df = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = df - 1
	goto as
at:
	di = *(*int32)(unsafe.Add(a, uint32(an<<3)+uint32(_consts[74])))
	bu = int32(int64(di<<2) + int64(bt))
	goto au
D:
	dl = *(*int32)(unsafe.Add(a, _consts[43]))
	if dl == 0 {
		goto aw
	}
ax:
	m.G0 = f + 16
	goto E
aw:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	dm = *(*int32)(unsafe.Add(a, uint32(e+184)))
	bv = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if dm != bv {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e+188)))
	do = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if dn != do {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10133(m, e, bv)
	a = m.M
	b = m.StepsLeft
k:
	ao = e + 48
	dp = *(*int32)(unsafe.Add(a, uint32(ao)))
	bw = dp - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bw
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bw
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dq == 0 {
		goto ay
	}
az:
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto az
}
func Fn11143(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, au, av, aw, ax, ay, n, az, aA, aB, aC, c, o, T, U, aD int32
	var aE, aF, aG, aH, aI, aJ, d, aK, aL, A, B, V, p, e, aM, W int32
	var q, aN, f, aO, X, C, aP, aQ, aR, aS, aT, r, aU, aV, aW, aX int32
	var D, E, F, G, aY, aZ, a0, a1, a2, a3, a4, a5, Y, H, a6, a7 int32
	var g, a8, a9, ba, bb, bc, bd, be, s, bf, bg, bh, Z, bi, t, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, I, bs, bt, bu, bv, bw, bx, by int32
	var aa, bz, ab, bA, J, bB, ac, ad, bC, bD, bE, bF, bG, bH, bI, ae int32
	var bJ, bK, bL, bM, bN, af, bO, bP, u, v, bQ, bR, ag, bS, bT, bU int32
	var bV, bW, ah, bX, bY, h, ai, bZ, b0, b1, b2, b3, b4, b5, aj, b6 int32
	var b7, K, b8, ak, b9, ca, al, cb, cc, cd, ce, cf, cg, ch, am, ci int32
	var cj, ck, an, cl, L, cm, cn, w, x, co, cp, cq, cr, cs, ct, N int32
	var cu, cv, cw, y, O, P, cx, cy, cz, cA, cB, cC, cD, cE, ao, ap int32
	var cF, cG, aq, cH, cI, cJ, cK, cL, cM, cN, Q, cO, cP, cQ, ar, cR int32
	var R, cS, cT, cU, cV, cW, cX, cY, cZ, S, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, as, c8, c9, da, db, dc, dd, de, at, df, dg, dh, di, dj int32
	var dk, dl, i, j, k, dm, dn, do, dp, dq, dr, z, ds, dt, du int32
	l = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	c = l0
	o = l1
	T = l
	U = l
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	d = l
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	V = l
	p = T
	e = U
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	f = o
l:
	aO = m.G1
	X = 0
	if base.B2i32(aO == X)|base.B2i32(d == X) != 0 {
		goto m
	}
	t = c
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
p:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	bP = m.G1
	if bP == 0 {
		goto s
	}
	u = t
	v = f
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
v:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	L = u
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	w = L
	x = v
z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	R = w
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
D:
	dl = m.G1
	if dl == 0 {
		goto E
	}
	m.StepsLeft = b
	return
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = az
	o = aA
	T = aC
	U = aB
	goto f
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = k
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	m.StepsLeft = b
	return
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	d = aJ
	goto h
i:
	aL = m.G0
	A = aL - 16
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = B
	V = B
	p = B
	e = A
	goto j
k:
	W = V
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if q == 0 {
		u = c
		v = o
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if aN != c {
		W = q
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = o
	f = p + 76
	goto l
m:
	C = 0
	aP = m.G1
	if aP == 2 {
		goto G
	}
	D = c
	E = C
	F = 7
	G = C
H:
	aY = m.G1
	aZ = m.G1
	if aZ == 2 {
		goto I
	}
	Y = C
J:
	if base.B2i32(aY == 0)|base.B2i32(Y == 0) != 0 {
		goto K
	}
	g = G
L:
	a8 = m.G1
	if a8 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bi = m.G1
	if bi == 1 {
		i = c
		j = f
		k = 0
		goto a
	}
	t = Z
	goto n
G:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = aU
	E = aV
	F = aW
	G = aX
	goto H
N:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = H
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	Z = 0
	goto b
I:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	Y = a5
	goto J
K:
	H = 0
	m.StepsLeft = b - 1
	a6 = Fn6255(m, 3, H, 16, H)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto N
	}
	g = a6
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = F
	*(*int32)(unsafe.Add(a, uint32(g+8))) = E
	*(*int32)(unsafe.Add(a, uint32(g+4))) = D
	Z = g
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	goto p
q:
	bl = m.G1
	if bl == 2 {
		goto O
	}
	I = p
P:
	bs = m.G1
	if bs == 2 {
		goto Q
	}
	aa = 0
R:
	bz = m.G1
	if bz == 0 {
		goto S
	}
	J = I
T:
	bB = m.G1
	ac = 0
	if base.B2i32(bB == ac)|base.B2i32(aa == ac) != 0 {
		goto U
	}
V:
	bD = m.G1
	if bD == 0 {
		goto W
	}
X:
	af = 1
	bO = m.G1
	if bO == af {
		i = t
		j = f
		k = af
		goto a
	}
	goto r
O:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	I = br
	goto P
Y:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + ae
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = J
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + ae
	goto X
Q:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	aa = by
	goto R
S:
	ab = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(ab+16))) = 7
	bA = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	J = bA
	goto T
U:
	ad = 1
	m.StepsLeft = b - 1
	Fn12436(m, J, ad)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == ad {
		goto Y
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	goto v
w:
	ag = 0
	bS = m.G1
	if bS == 2 {
		goto Z
	}
	h = 25224552
	ai = ag
aa:
	bZ = m.G1
	if bZ == 2 {
		goto ab
	}
	aj = ag
ac:
	b6 = m.G1
	if b6 == 0 {
		goto ad
	}
	K = ai
ae:
	b8 = m.G1
	ak = 0
	if base.B2i32(b8 == ak)|base.B2i32(aj == ak) != 0 {
		goto af
	}
	al = h
ag:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cl = m.G1
	if cl == 1 {
		i = u
		j = v
		k = 2
		goto a
	}
	L = an
	goto x
Z:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(ah)))
	bY = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = bX
	ai = bY
	goto aa
ai:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(am))) = h
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = K
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	an = 0
	goto c
ab:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aj = b5
	goto ac
ad:
	m.StepsLeft = b - 1
	b7 = Fn12754(m, h)
	a = m.M
	b = m.StepsLeft
	K = b7
	goto ae
af:
	m.StepsLeft = b - 1
	b9 = Fn9584(m, h, K)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ai
	}
	al = b9
	goto ag
ah:
	an = al
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	cn = *(*int32)(unsafe.Add(a, _consts[83]))
	w = e + 4
	x = cn
	goto z
A:
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	y = 3
	O = w
	P = x
ak:
	cx = m.G1
	cy = m.G1
	if cy == 2 {
		goto al
	}
	ao = 0
am:
	if base.B2i32(cx == 0)|base.B2i32(ao == 0) != 0 {
		goto an
	}
	aq = y
ao:
	cH = m.G1
	if cH == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cR = m.G1
	if cR == 1 {
		i = w
		j = x
		k = 3
		goto a
	}
	R = ar
	goto B
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	cv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	y = cu
	O = cv
	P = cw
	goto ak
aq:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ap
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	ar = 0
	goto d
al:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	ao = cE
	goto am
an:
	ap = 0
	m.StepsLeft = b - 1
	cF = Fn7689(m, y, O, P, ap)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aq
	}
	aq = cF
	goto ao
ap:
	ar = aq
	goto d
C:
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	S = R
as:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto at
	}
	as = 0
au:
	if base.B2i32(c0 == 0)|base.B2i32(as == 0) != 0 {
		goto av
	}
aw:
	c9 = m.G1
	if c9 == 0 {
		goto ax
	}
ay:
	dk = m.G1
	if dk == 1 {
		i = R
		j = x
		k = 4
		goto a
	}
	goto D
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	S = cZ
	goto as
az:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + at
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = S
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + at
	goto ay
at:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	as = c7
	goto au
av:
	m.StepsLeft = b - 1
	Fn5297(m, S, 6, 10)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ak, al, am, an, ao, d, ap, aq, ar, as, at, au, av, c, x int32
	var y, N, O, P, z, aw, ax, ay, az, aA, aB, aC, o, aD, aE, e int32
	var Q, aF, aG, k, aH, R, l, p, aI, S, A, aJ, T, U, aK, aL int32
	var q, B, C, i, r, aM, V, aN, aO, aP, aQ, aR, W, aS, aT, s int32
	var D, aU, aV, aW, aX, aY, aZ, a0, X, a1, Y, E, a2, Z, a3, a4 int32
	var aa, a5, a6, a7, a8, a9, ba, bb, ab, bc, bd, be, ac, bf, f, bg int32
	var bh, g, t, bi, ad, bj, bk, bl, bm, bn, F, bo, bp, bq, br, bs int32
	var u, bt, bu, bv, bw, n, G, ae, af, bx, by, bz, bA, bB, bC, bD int32
	var ag, bE, ah, bF, bG, bH, ai, H, v, bI, aj, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, w, bU, bV, bW, bX, bY, I, J, K, L int32
	var bZ, b0, b1, b2, b3, b4, h, b5, b6, b7 int32
	var b8 int64
	_ = bJ
	j = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	c = l0
	x = l1
	y = l2
	N = j
	O = j
	P = j
	z = j
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	o = j
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	q = c
	B = x
	C = N
	i = O
	r = P
k:
	aM = m.G1
	V = 0
	if base.B2i32(aM == V)|base.B2i32(o == V) != 0 {
		goto l
	}
	f = q
m:
	bg = m.G1
	if bg == 0 {
		goto n
	}
	g = C
	t = z
o:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
s:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ap
	x = av
	y = aq
	N = ar
	O = as
	P = at
	z = au
	goto g
b:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = L
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 28
	m.StepsLeft = b
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	o = aC
	goto i
j:
	aE = m.G0
	e = aE - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	Q = c + 20
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aF&1 == 0 {
		goto w
	}
	k = Q
x:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aH
	b8 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b8
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	l = c + 4
a:
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if p == 0 {
		goto y
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if aI&8220 != 0 {
		goto z
	}
	T = p
A:
	U = T
B:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	q = U
	B = aL
	C = k
	i = e
	r = aK
	goto k
w:
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = aG
	goto x
c:
	switch c {
	case 0:
		l = 28518452
		goto a
	default:
	case 2:
		goto C
	case 6:
		goto D
	}
	if c&1 != 0 {
		goto E
	}
	R = 28520028
F:
	l = R
	goto a
D:
	l = 28518448
	goto a
C:
	l = 28518444
	goto a
E:
	R = 28518380
	goto F
y:
	U = 0
	goto B
z:
	S = p
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(S+20)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aJ&8220 != 0 {
		S = A
		goto G
	}
	T = A
	goto A
l:
	aN = m.G1
	if aN == 2 {
		goto H
	}
	s = q
	D = r
I:
	aU = m.G1
	if aU == 2 {
		goto J
	}
	X = 0
K:
	a1 = m.G1
	if a1 == 0 {
		goto L
	}
	E = D
M:
	a2 = m.G1
	Z = 0
	if base.B2i32(a2 == Z)|base.B2i32(X == Z) != 0 {
		goto N
	}
	aa = s
O:
	a5 = m.G1
	if a5 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bf = m.G1
	if bf == 1 {
		I = q
		J = C
		K = z
		L = 0
		goto b
	}
	f = ac
	goto m
H:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	aT = *(*int32)(unsafe.Add(a, uint32(W)+4))
	s = aS
	D = aT
	goto I
Q:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = s
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = E
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 8
	ac = 0
	goto d
J:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto K
L:
	if D&-2 == 2 {
		goto R
	}
	Y = 16
S:
	E = Y
	goto M
R:
	Y = 8
	goto S
N:
	m.StepsLeft = b - 1
	a3 = Fn5675(m, s, E, 27867504)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto Q
	}
	aa = a3
	goto O
P:
	ac = aa
	goto d
n:
	bh = *(*int32)(unsafe.Add(a, uint32(f+20)))
	g = bh
	t = i + 8
	goto o
p:
	m.StepsLeft = b - 1
	Fn11186(m, f, g, t)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bj = m.G1
	if bj == ad {
		I = f
		J = g
		K = t
		L = ad
		goto b
	}
	goto q
r:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(r)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	bm = B&768 | bl&64767
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bm)
	goto s
t:
	F = 0
	bo = m.G1
	if bo == 2 {
		goto T
	}
	n = f
	G = y
	ae = F
	af = F
U:
	bx = m.G1
	if bx == 2 {
		goto V
	}
	ag = F
W:
	bE = m.G1
	if bE == 0 {
		goto X
	}
	H = ae
	v = af
Y:
	bI = m.G1
	aj = 0
	if base.B2i32(bI == aj)|base.B2i32(ag == aj) != 0 {
		goto Z
	}
aa:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
e:
	bX = m.G1
	if bX == 1 {
		I = f
		J = g
		K = t
		L = 2
		goto b
	}
	goto u
T:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	n = bt
	G = bu
	ae = bw
	af = bv
	goto U
ac:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = H
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	goto e
V:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ag = bD
	goto W
X:
	ah = n + 20
	bF = *(*int32)(unsafe.Add(a, _consts[84]))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if bG&1 != 0 {
		goto ad
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bH
ae:
	H = bF
	v = ai
	goto Y
ad:
	ai = ah
	goto ae
Z:
	m.StepsLeft = b - 1
	bJ = Fn10742(m, n, H, G)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ac
	}
	goto aa
ab:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	bN = bM | 2048
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bN)
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 28
	m.G0 = i + 32
	m.StepsLeft = b
	return f
}
func Fn11318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, K, L, N, O, P, f, Q, R, S, T, U, y, k, e, g int32
	var z, V, W, X, Y, Z, aa, ab, l, ac, A, c, h, ad, n, B int32
	var ae, af, d, o, C, ag, D, ah, E, ai, aj, ak, F, p, al, am int32
	var G, an, H, ao, ap, aq, q, ar, as, I, at, au, J, av, r, s int32
	var t, aw, ax, ay, u, v, w, x, az, aA, aB, aC, aD, aE, i, aF int32
	var aG, aH int32
	j = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	y = l0
	k = l1
	e = l2
	g = j
	z = j
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	l = j
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	c = y
	h = z
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	d = g
	o = h
	C = j
k:
	ag = m.G1
	D = 0
	if C&base.B2i32(ag == D) == D {
		goto l
	}
	p = o
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	q = e
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
q:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
a:
	au = m.G1
	if au == 0 {
		goto s
	}
	r = q
	s = d
	t = p
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 2) != 0 {
		goto t
	}
u:
	ay = m.G1
	if ay == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = Q
	k = R
	e = S
	g = U
	z = T
	goto e
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = x
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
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
	l = ab
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c = A
	h = base.B2i32(A == 0)
	goto i
j:
	if h != 0 {
		r = e
		s = g
		t = h
		goto b
	}
	if c&3 != 0 {
		r = e
		s = g
		t = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&2048 != 0 {
		r = e
		s = g
		t = n
		goto b
	}
	B = 4
	ae = *(*int32)(unsafe.Add(a, uint32(k+B)))
	af = *(*int32)(unsafe.Add(a, uint32(ae-B)))
	d = af
	o = n
	C = base.B2i32(n&16415 != 16389)
	goto k
l:
	ah = m.G1
	E = 0
	if base.B2i32(ah == E)|base.B2i32(l == E) != 0 {
		goto w
	}
x:
	aj = m.G1
	if aj != 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ak
z:
	p = F
	goto m
w:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = e
		v = d
		w = o
		x = 0
		goto c
	}
	goto x
y:
	F = o
	goto z
n:
	if p&1040384 != 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+20)))
	G = am
B:
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	H = 8
	ao = *(*int32)(unsafe.Add(a, uint32(an+H)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+H)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	*(*int32)(unsafe.Add(a, uint32(G+aq<<2))) = d
	q = base.B2i32(d == 0)
	goto o
A:
	G = c + 16
	goto B
p:
	if q != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn5669(m, c, d)
	a = m.M
	b = m.StepsLeft
	I = 1
	at = m.G1
	if at == I {
		u = q
		v = d
		w = p
		x = I
		goto c
	}
	goto a
s:
	J = k + 4
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = av - 8
	m.StepsLeft = b
	return d
t:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		u = r
		v = s
		w = t
		x = 2
		goto c
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	L = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = L
	q = L
	goto u
v:
	O = 1
	m.StepsLeft = b - 1
	Fn10873(m, q, O)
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
func Fn11397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11654(m *base.Module, l0 int32, l1 int32) {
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
	aO = Fn5858(m, u, o, i)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[85]))
	S = a9
	goto J
K:
	ae = 1
	m.StepsLeft = b - 1
	bb = Fn12712(m, 25394003, 33, ae, S)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == ae {
		goto O
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn12559(m)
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
func Fn12068(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ab, ac, ad, ae, af, i, ag, ah, ai, aj, c, j, J, t, ak int32
	var al, am, an, ao, ap, aq, k, ar, as, l, at, au, av, n, u, d int32
	var aw, ax, ay, az, o, p, v, q, aA, K, aB, aC, e, w, h, x int32
	var aD, aE, y, z, A, B, aF, L, aG, aH, aI, aJ, aK, aL, aM, N int32
	var aN, aO, aP, aQ, aR, aS, aT, O, aU, aV, f, C, aW, P, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, Q, a5, a6, a7, a8, a9, R, ba, bb, S int32
	var T, U, V, bc, W, bd, be, bf, bg, bh, bi, bj, X, bk, bl, bm int32
	var bn, bo, bp, bq, Y, br, bs, g, D, bt, Z, bu, bv, bw, bx, by int32
	var bz, bA, bB, aa, bC, bD, bE, bF, bG, bH, bI, E, F, G, H, I int32
	var bJ, bK, bL, bM, bN, bO, r, bP, bQ, bR int32
	_, _ = aX, bu
	s = 0
	ab = m.G1
	if ab == 2 {
		goto b
	}
	c = l0
	j = l1
	J = s
	t = s
c:
	ak = m.G1
	if ak == 2 {
		goto d
	}
	k = s
e:
	ar = m.G1
	if ar == 0 {
		goto f
	}
	l = J
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	o = c
	p = j
	v = l
	q = t
i:
	aA = m.G1
	K = 0
	if base.B2i32(aA == K)|base.B2i32(k == K) != 0 {
		goto j
	}
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	e = o
	w = p
	h = v
	x = q
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	y = e
	z = w
	A = h
	B = x
o:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	S = y
	T = z
	U = A
	V = B
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	m.StepsLeft = b
	return
b:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = ag
	j = ah
	J = ai
	t = aj
	goto c
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = I
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	m.StepsLeft = b
	return
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	k = aq
	goto e
f:
	as = *(*int32)(unsafe.Add(a, uint32(c+212)))
	l = as
	goto g
h:
	if l != 0 {
		e = c
		w = j
		h = l
		x = t
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+204)))
	av = *(*int32)(unsafe.Add(a, uint32(c+172)))
	n = au - av + j
	u = c + 380
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	if d != 0 {
		goto w
	}
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c+384)))
	if uint32(d) < uint32(ay) {
		goto y
	}
	o = c + 4
	p = n
	v = d
	q = u
	goto i
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c+388)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+d<<2-4)))
	if uint32(n) <= uint32(ax) {
		y = c
		z = n
		A = d
		B = u
		goto o
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c+380))) = d + 1
	az = *(*int32)(unsafe.Add(a, uint32(c+388)))
	*(*int32)(unsafe.Add(a, uint32(az+d<<2))) = n
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn11741(m, o, q, p)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		E = o
		F = p
		G = v
		H = q
		I = 0
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return
n:
	aE = *(*int32)(unsafe.Add(a, uint32(e+176)))
	if uint32(aE) < uint32(h) {
		S = e
		T = w
		U = h
		V = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e+212))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+208))) = h
	m.StepsLeft = b
	return
p:
	L = 0
	aG = m.G1
	if aG == 2 {
		goto z
	}
	N = L
A:
	aN = m.G1
	if aN == 2 {
		goto B
	}
	O = L
C:
	aU = m.G1
	if aU == 0 {
		goto D
	}
	C = N
E:
	aW = m.G1
	P = 0
	if base.B2i32(aW == P)|base.B2i32(O == P) != 0 {
		goto F
	}
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
I:
	R = 1
	ba = m.G1
	if ba == R {
		E = y
		F = z
		G = A
		H = B
		I = R
		goto a
	}
	goto q
z:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = aM
	goto A
J:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + Q
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = C
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + Q
	goto I
B:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	O = aT
	goto C
D:
	aV = m.G0
	f = aV - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25283302
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25248481
	*(*int32)(unsafe.Add(a, uint32(f))) = 25303944
	C = f
	goto E
F:
	m.StepsLeft = b - 1
	aX = Fn12706(m, 28487072, 25402882, C)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto J
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	W = 0
	bd = m.G1
	if bd == 2 {
		goto K
	}
	X = W
L:
	bk = m.G1
	if bk == 2 {
		goto M
	}
	Y = W
N:
	br = m.G1
	if br == 0 {
		goto O
	}
	D = X
P:
	bt = m.G1
	Z = 0
	if base.B2i32(bt == Z)|base.B2i32(Y == Z) != 0 {
		goto Q
	}
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
T:
	bH = m.G1
	if bH == 1 {
		E = S
		F = T
		G = U
		H = V
		I = 2
		goto a
	}
	goto u
K:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	X = bj
	goto L
U:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + aa
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = D
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + aa
	goto T
M:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	Y = bq
	goto N
O:
	bs = m.G0
	g = bs - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 9156
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25283598
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(g))) = 25283637
	D = g
	goto P
Q:
	m.StepsLeft = b - 1
	bu = Fn12706(m, 28487072, 25402882, D)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, am, an, ao, ap, aq, g, ar, as, at, au, av, aw, d, w, h int32
	var L, N, x, ax, ay, az, aA, aB, aC, aD, o, aE, aF, O, aG, c int32
	var p, aH, P, aI, Q, R, aJ, aK, aL, aM, aN, aO, aP, S, aQ, aR int32
	var aS, aT, aU, aV, aW, T, aX, aY, i, y, aZ, U, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, V, a8, a9, ba, bb, bc, bd, be, bf, W, bg, X int32
	var Y, z, Z, bh, bi, q, r, s, bj, bk, aa, bl, t, bm, bn, ab int32
	var A, bo, bp, bq, br, bs, j, bt, bu, bv, bw, bx, by, u, B, C int32
	var D, E, ac, bz, bA, bB, bC, bD, bE, bF, ad, bG, ae, e, af, bH int32
	var bI, F, ag, ah, v, bJ, ai, bK, bL, aj, f, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, k, bU, bV, bW, ak, bX, al, bY, G, H, I, J, K int32
	var bZ, b0, b1, b2, b3, b4, l, b5, b6, b7 int32
	var b8, b9 int64
	_ = a0
	n = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	d = l0
	w = l1
	h = l2
	L = n
	N = n
	x = n
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	o = n
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	c = L
	p = N
i:
	aH = m.G1
	if p != 0 {
		goto j
	}
	P = 1
k:
	if P != 0 {
		goto l
	}
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	q = h
	r = p
	s = x
o:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	t = d
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
s:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
	al = t
u:
	bY = m.G1
	if bY == 0 {
		goto v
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
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ar
	w = aw
	h = as
	L = at
	N = au
	x = av
	goto e
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = K
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = J
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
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
	o = aD
	goto g
h:
	aF = m.G0
	O = aF - 32
	m.G0 = O
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	c = O
	p = base.B2i32(aG == 73)
	goto i
j:
	P = aH
	goto k
l:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(o == Q) != 0 {
		goto w
	}
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	goto m
w:
	R = 0
	aJ = m.G1
	if aJ == 2 {
		goto z
	}
	S = R
A:
	aQ = m.G1
	if aQ == 2 {
		goto B
	}
	T = R
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	y = S
E:
	aZ = m.G1
	U = 0
	if base.B2i32(aZ == U)|base.B2i32(T == U) != 0 {
		goto F
	}
G:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
I:
	bd = m.G1
	if bd == 1 {
		G = d
		H = h
		I = p
		J = x
		K = 0
		goto a
	}
	goto x
z:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	S = aP
	goto A
J:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + V
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = y
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + V
	goto I
B:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	T = aW
	goto C
D:
	aY = m.G0
	i = aY - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4808
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25259401
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(i))) = 25304330
	y = i
	goto E
F:
	m.StepsLeft = b - 1
	a0 = Fn12706(m, 28487072, 25402882, y)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto J
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn12559(m)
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
	W = d + 28
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 1
	Y = bg + X
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 72
	z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	Z = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z - z
	bh = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z - bh
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z - X
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	q = bi
	r = c + 12
	s = Y
	goto o
p:
	m.StepsLeft = b - 1
	bk = Fn12097(m, d, w, r)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bl = m.G1
	if bl == aa {
		G = d
		H = q
		I = r
		J = s
		K = aa
		goto a
	}
	t = bk
	goto q
r:
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = b8
	goto s
t:
	ab = 2
	A = 0
	bo = m.G1
	if bo == ab {
		goto K
	}
	u = q
	B = s
	C = ab
	D = c
	E = t
	ac = A
L:
	bz = m.G1
	if bz == 2 {
		goto M
	}
	ad = A
N:
	bG = m.G1
	if bG == 0 {
		goto O
	}
	e = ac
	af = A
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
R:
	bJ = m.G1
	ai = 0
	if base.B2i32(bJ == ai)|base.B2i32(ad == ai) != 0 {
		goto S
	}
	aj = e
T:
	f = aj
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		G = t
		H = q
		I = r
		J = s
		K = 2
		goto a
	}
	al = ak
	goto u
K:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = bt
	B = by
	C = bu
	D = bv
	E = bw
	ac = bx
	goto L
W:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = e
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	ak = 0
	goto b
M:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ad = bF
	goto N
O:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	e = ae
	af = base.B2i32(ae == 0)
	goto P
Q:
	if af != 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e+4)))
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ag = bI - F
	ah = e + F
	v = (-12 - ah) & 3
	if uint32(ag) < uint32(v) {
		goto c
	}
	if !(uint32(ag-v) < 20) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = v + F + 20
		f = v + (ah + 12)
		goto U
	}
c:
	goto R
S:
	m.StepsLeft = b - 1
	bK = Fn11646(m, u, 20, 4)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto W
	}
	aj = bK
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(C)
	bN = 69
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bN)
	b9 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b9
	ak = f
	goto b
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return al
}
func Fn12100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, am, an, ao, ap, aq, g, ar, as, at, au, av, aw, d, w, h int32
	var L, N, x, ax, ay, az, aA, aB, aC, aD, o, aE, aF, O, aG, c int32
	var p, aH, P, aI, Q, R, aJ, aK, aL, aM, aN, aO, aP, S, aQ, aR int32
	var aS, aT, aU, aV, aW, T, aX, aY, i, y, aZ, U, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, V, a8, a9, ba, bb, bc, bd, be, bf, W, bg, X int32
	var Y, z, Z, bh, bi, q, r, s, bj, bk, aa, bl, t, bm, bn, ab int32
	var A, bo, bp, bq, br, bs, j, bt, bu, bv, bw, bx, by, u, B, C int32
	var D, E, ac, bz, bA, bB, bC, bD, bE, bF, ad, bG, ae, e, af, bH int32
	var bI, F, ag, ah, v, bJ, ai, bK, bL, aj, f, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, k, bU, bV, bW, ak, bX, al, bY, G, H, I, J, K int32
	var bZ, b0, b1, b2, b3, b4, l, b5, b6, b7 int32
	var b8, b9 int64
	_ = a0
	n = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	d = l0
	w = l1
	h = l2
	L = n
	N = n
	x = n
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	o = n
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	c = L
	p = N
i:
	aH = m.G1
	if p != 0 {
		goto j
	}
	P = 1
k:
	if P != 0 {
		goto l
	}
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	q = h
	r = p
	s = x
o:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	t = d
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
s:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
	al = t
u:
	bY = m.G1
	if bY == 0 {
		goto v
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
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ar
	w = aw
	h = as
	L = at
	N = au
	x = av
	goto e
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = K
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = J
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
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
	o = aD
	goto g
h:
	aF = m.G0
	O = aF - 32
	m.G0 = O
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	c = O
	p = base.B2i32(aG == 75)
	goto i
j:
	P = aH
	goto k
l:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(o == Q) != 0 {
		goto w
	}
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	goto m
w:
	R = 0
	aJ = m.G1
	if aJ == 2 {
		goto z
	}
	S = R
A:
	aQ = m.G1
	if aQ == 2 {
		goto B
	}
	T = R
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	y = S
E:
	aZ = m.G1
	U = 0
	if base.B2i32(aZ == U)|base.B2i32(T == U) != 0 {
		goto F
	}
G:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
I:
	bd = m.G1
	if bd == 1 {
		G = d
		H = h
		I = p
		J = x
		K = 0
		goto a
	}
	goto x
z:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	S = aP
	goto A
J:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + V
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = y
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + V
	goto I
B:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	T = aW
	goto C
D:
	aY = m.G0
	i = aY - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4860
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25259328
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(i))) = 25304421
	y = i
	goto E
F:
	m.StepsLeft = b - 1
	a0 = Fn12706(m, 28487072, 25402882, y)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto J
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn12559(m)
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
	W = d + 28
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 1
	Y = bg + X
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 74
	z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	Z = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z - z
	bh = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z - bh
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z - X
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	q = bi
	r = c + 12
	s = Y
	goto o
p:
	m.StepsLeft = b - 1
	bk = Fn12099(m, d, w, r)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bl = m.G1
	if bl == aa {
		G = d
		H = q
		I = r
		J = s
		K = aa
		goto a
	}
	t = bk
	goto q
r:
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = b8
	goto s
t:
	ab = 2
	A = 0
	bo = m.G1
	if bo == ab {
		goto K
	}
	u = q
	B = s
	C = ab
	D = c
	E = t
	ac = A
L:
	bz = m.G1
	if bz == 2 {
		goto M
	}
	ad = A
N:
	bG = m.G1
	if bG == 0 {
		goto O
	}
	e = ac
	af = A
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
R:
	bJ = m.G1
	ai = 0
	if base.B2i32(bJ == ai)|base.B2i32(ad == ai) != 0 {
		goto S
	}
	aj = e
T:
	f = aj
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		G = t
		H = q
		I = r
		J = s
		K = 2
		goto a
	}
	al = ak
	goto u
K:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = bt
	B = by
	C = bu
	D = bv
	E = bw
	ac = bx
	goto L
W:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = e
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	ak = 0
	goto b
M:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ad = bF
	goto N
O:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	e = ae
	af = base.B2i32(ae == 0)
	goto P
Q:
	if af != 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e+4)))
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ag = bI - F
	ah = e + F
	v = (-12 - ah) & 3
	if uint32(ag) < uint32(v) {
		goto c
	}
	if !(uint32(ag-v) < 20) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = v + F + 20
		f = v + (ah + 12)
		goto U
	}
c:
	goto R
S:
	m.StepsLeft = b - 1
	bK = Fn11646(m, u, 20, 4)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto W
	}
	aj = bK
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(C)
	bN = 69
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bN)
	b9 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b9
	ak = f
	goto b
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return al
}
func Fn12250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, r, s, t, u, v, e, w, x, y, z, f, c, i, l, A int32
	var B, C, D, E, F, G, n, H, I, b, J, K, o, L, N, O int32
	var j, g, P, p, Q, R, q, S, T, U, V, W, X, Y, h, Z int32
	var aa, ab int32
	var ac int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	c = l1
	i = l2
	l = k
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	n = k
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	j = f
	g = l
f:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(n == p) != 0 {
		goto g
	}
	q = c
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = w
	c = z
	i = x
	l = y
	goto b
j:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 16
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
	n = G
	goto d
e:
	I = m.G0
	b = I - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	J = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	L = *(*int32)(unsafe.Add(a, uint32(f+336)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(N)
	ac = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ac
	O = *(*int32)(unsafe.Add(a, uint32(c+24)))
	j = O
	g = b
	goto f
g:
	m.StepsLeft = d - 1
	Q = Fn12251(m, g, i, j, c)
	a = m.M
	d = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	q = Q
	goto h
i:
	m.G0 = g + 32
	m.StepsLeft = d
	return q
}
func Fn12624(m *base.Module, l0 int64, l1 int32) int32 {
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
func Fn12663(m *base.Module, l0 float64, l1 float64) float64 {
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
	return base.F64_reinterpret_i64(b&int64(-9223372036854775807-1) | F)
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
func Fn12757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var K, L, N, s, t, i, O, u, P, v, w, j, Q, x, R, k int32
	var y, l, S, z, T, A, U, e, b, c, h, ae, n, B, o, C int32
	var V, D, W, X, E, F, p, q, Y, Z, aa, G, H, r, ab, I int32
	var ac, ad, J, f, g int32
	if (l0^l1)&3 != 0 {
		goto h
	}
	K = 0
	L = base.B2i32(l2 != K)
	if l1&3 == K {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	if N == 0 {
		goto k
	}
	s = 1
	t = l0 + s
	i = l2 - s
	O = 0
	u = l1 + s
	if u&3 == O {
		goto c
	}
	if i == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(P)
	if P == 0 {
		f = t
		g = i
		goto a
	}
	v = 2
	w = l0 + v
	j = l2 - v
	Q = 0
	x = l1 + v
	if x&3 == Q {
		goto d
	}
	if j == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(R)
	if R == 0 {
		f = w
		g = j
		goto a
	}
	k = 3
	y = l0 + k
	l = l2 - k
	S = 0
	z = l1 + k
	if z&k == S {
		goto e
	}
	if l == 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(T)
	if T == 0 {
		f = y
		g = l
		goto a
	}
	A = 4
	U = l2 - A
	e = l1 + A
	b = U
	c = l0 + A
	h = base.B2i32(U != 0)
b:
	if h == 0 {
		J = c
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ae == 0 {
		goto l
	}
	if uint32(b) < 4 {
		F = e
		p = b
		q = c
		goto g
	}
	n = e
	B = b
	o = c
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	V = -2139062144
	if (16843008-C|C)&V != V {
		Y = n
		Z = B
		aa = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	D = 4
	W = o + D
	X = n + D
	E = B - D
	if 3 < uint32(E) {
		n = X
		B = E
		o = W
		goto m
	}
	F = X
	p = E
	q = W
g:
	if p == 0 {
		J = q
		goto f
	}
	Y = F
	Z = p
	aa = q
n:
	G = Y
	H = Z
	r = aa
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ab)
	if ab == 0 {
		goto p
	}
	I = 1
	ac = r + I
	ad = H - I
	if ad != 0 {
		G = G + I
		H = ad
		r = ac
		goto o
	}
	J = ac
f:
	f = J
	g = 0
a:
	if g != 0 {
		goto q
	}
r:
	m.StepsLeft = d
	return f
h:
	F = l1
	p = l2
	q = l0
	goto g
i:
	e = l1
	b = l2
	c = l0
	h = L
	goto b
j:
	e = l1
	b = l2
	c = l0
	h = L
	goto b
k:
	f = l0
	g = l2
	goto a
c:
	e = u
	b = i
	c = t
	h = base.B2i32(i != O)
	goto b
d:
	e = x
	b = j
	c = w
	h = base.B2i32(j != Q)
	goto b
e:
	e = z
	b = l
	c = y
	h = base.B2i32(l != S)
	goto b
l:
	f = c
	g = b
	goto a
p:
	f = r
	g = H
	goto a
q:
	base.MemoryFill(m, f, int32(0), g)
	goto r
}
