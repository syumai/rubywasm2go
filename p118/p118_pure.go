package p118

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p108"
	"math"
	"unsafe"
)

func Fn51(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, aY, aZ, a0, a1, a2, s, a3, a4, a5, a6, a7, ai, c, d, f int32
	var e, a8, a9, ba, bb, bc, bd, be, g, bf, K, bg, aj, ak, bh, bi int32
	var L, bj, al, bk, bl, N, bm, bn, am, bo, bp, an, ao, bq, br, ap int32
	var aq, bs, ar, as, V, bt, at, bu, bv, bw, bx, by, au, bz, bA, n int32
	var av, bB, bC, bD, bE, bF, bG, bH, aw, bI, bJ, W, bK, bL, X, bM int32
	var ax, ay, bN, bO, az, aA, bP, bQ, bR, bS, bT, bU, bV, aB, bW, bX int32
	var bY, aC, aD, bZ, t, b0, u, b1, b2, b3, b4, b5, v, b6, b7, b8 int32
	var b9, ca, Y, Z, w, aE, aF, cb, cc, cd, ce, cf, cg, ch, aa, ci int32
	var cj, ab, aG, ck, ac, aH, O, cl, cm, P, cn, aI, aJ, co, cp, ad int32
	var cq, cr, cs, ct, ae, cu, cv, aK, cw, aL, cx, aM, aN, aO, cy, cz int32
	var cA, cB, cC, cD, x, cE, cF, cG, aP, cH, y, cI, aQ, o, Q, cJ int32
	var aR, cK, cL, p, cM, aS, cN, cO, aT, z, q, A, B, cP, cQ, cR int32
	var af, R, S, T, cS, cT, U, cU, cV, cW, C, D, r, E, cX, cY int32
	var cZ, F, G, H, I, c0, c1, c2, aU, aV, aW, aX, c3, c4, ag, c5 int32
	var c6, c7, h, i, j, k, l, c8, c9, da, db, dc, dd, J, de, df int32
	var dg int32
	ah = 0
	aY = m.G1
	if aY == 2 {
		goto i
	}
	ai = l0
	c = l1
	d = l2
	f = l3
	e = ah
j:
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	g = ah
l:
	bf = m.G1
	if bf != 0 {
		goto m
	}
	K = base.B2i32(c == 0)
n:
	bg = m.G1
	if bg == 0 {
		goto o
	}
	L = K
p:
	bj = m.G1
	al = 0
	if base.B2i32(bj == al)|base.B2i32(g == al) != 0 {
		goto q
	}
	N = L
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	V = N
t:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	t = V
v:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	y = e
x:
	cI = m.G1
	if cI == 0 {
		goto y
	}
	o = c
	Q = d
z:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	p = Q
B:
	cM = m.G1
	if cM == 0 {
		goto C
	}
	z = t
	q = o
	A = p
	B = y
b:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 4) != 0 {
		goto D
	}
E:
	cR = m.G1
	if cR == 0 {
		goto F
	}
	af = z
	R = q
	S = A
	T = B
e:
	cS = m.G1
	if cS == 0 {
		goto G
	}
	U = af
H:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 5) != 0 {
		goto I
	}
J:
	cW = m.G1
	if cW == 0 {
		goto K
	}
	C = U
	D = R
	r = S
	E = T
c:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 6) != 0 {
		goto L
	}
M:
	cZ = m.G1
	if cZ == 0 {
		goto N
	}
	F = C
	G = D
	H = r
	I = E
d:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 7) != 0 {
		goto O
	}
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
	aU = F
	aV = G
	aW = H
	aX = I
R:
	c3 = m.G1
	if c3 == 0 {
		goto S
	}
	ag = aU
T:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 8) != 0 {
		goto U
	}
V:
	c7 = m.G1
	if c7 == 0 {
		goto W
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
	s = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = a3
	c = a7
	d = a4
	f = a5
	e = a6
	goto j
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = l
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = k
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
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
	g = be
	goto l
m:
	K = ai
	goto n
o:
	if K != 0 {
		z = K
		q = c
		A = d
		B = e
		goto b
	}
	aj = c & 3
	if aj != 0 {
		z = aj
		q = c
		A = d
		B = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = base.B2i32(ak&31 != 2)
	if ak&31 != 2 {
		z = bh
		q = c
		A = d
		B = e
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	L = bi
	goto p
q:
	m.StepsLeft = b - 1
	bk = Fn6083(m, c, L)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		h = L
		i = c
		j = d
		k = e
		l = 0
		goto a
	}
	N = bk
	goto r
s:
	bn = base.B2i32(N != 6)
	if N != 6 {
		af = bn
		R = c
		S = d
		T = e
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = base.B2i32(c == am)
	if c == am {
		af = bo
		R = c
		S = d
		T = e
		goto e
	}
	bp = base.B2i32(d == 0)
	if d == 0 {
		C = bp
		D = c
		r = d
		E = e
		goto c
	}
	an = d & 3
	if an != 0 {
		C = an
		D = c
		r = d
		E = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = base.B2i32(ao&31 != 5)
	if ao&31 != 5 {
		C = bq
		D = c
		r = d
		E = e
		goto c
	}
	br = base.B2i32(f == 0)
	if f == 0 {
		F = br
		G = c
		H = d
		I = e
		goto d
	}
	ap = f & 3
	if ap != 0 {
		F = ap
		G = c
		H = d
		I = e
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	bs = base.B2i32(aq&31 != 5)
	if aq&31 != 5 {
		F = bs
		G = c
		H = d
		I = e
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = base.B2i32(65537 <= ar)
	if 65537 <= ar {
		aU = as
		aV = c
		aW = d
		aX = e
		goto R
	}
	V = as
	goto t
u:
	at = 0
	bu = m.G1
	if bu == 2 {
		goto X
	}
	n = d
	av = at
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	aw = at
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	W = av
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	X = W
ae:
	bM = m.G1
	ax = 0
	if base.B2i32(bM == ax)|base.B2i32(aw == ax) != 0 {
		goto af
	}
	az = n
ag:
	aA = az
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = 1
	bZ = m.G1
	if bZ == aD {
		h = V
		i = c
		j = d
		k = e
		l = aD
		goto a
	}
	t = aC
	goto v
X:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	bA = *(*int32)(unsafe.Add(a, uint32(au)+4))
	n = bz
	av = bA
	goto Y
aj:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = n
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = X
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	aC = 0
	goto f
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aw = bH
	goto aa
ab:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	W = base.B2i32(bJ&18432 == 2048)
	goto ac
ad:
	if W != 0 {
		aA = n
		goto ah
	}
	m.StepsLeft = b - 1
	bL = Fn6057(m, n)
	a = m.M
	b = m.StepsLeft
	X = bL
	goto ae
af:
	ay = 1
	m.StepsLeft = b - 1
	bN = Fn7532(m, X, n, ay)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == ay {
		goto aj
	}
	az = bN
	goto ag
ai:
	aC = aA
	goto f
w:
	u = 0
	b1 = m.G1
	if b1 == 2 {
		goto ak
	}
	Y = c
	Z = u
	w = 17013880
	aE = u
	aF = u
al:
	cb = m.G1
	if cb == 2 {
		goto am
	}
	aa = u
an:
	ci = m.G1
	if ci == 0 {
		goto ao
	}
	ac = aE
	aH = u
	O = aF
ap:
	cl = m.G1
	if cl == 0 {
		goto aq
	}
	P = Y
ar:
	cn = m.G1
	aI = 0
	if base.B2i32(cn == aI)|base.B2i32(aa == aI) != 0 {
		goto as
	}
at:
	cp = m.G1
	if cp == 0 {
		goto au
	}
	ad = P
av:
	cq = m.G1
	if cq == 0 {
		goto aw
	}
	ae = O
ax:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(aa == 1) != 0 {
		goto ay
	}
	aL = w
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
		h = t
		i = c
		j = d
		k = e
		l = 2
		goto a
	}
	y = aP
	goto x
ak:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+16))
	Y = b6
	Z = b7
	w = b8
	aE = ca
	aF = b9
	goto al
h:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aO
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ac
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	aP = 0
	goto g
am:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aa = ch
	goto an
ao:
	cj = m.G0
	ab = cj - 16
	m.G0 = ab
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aG
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(w+60))))
	ac = ab
	aH = base.B2i32(ck&2 == 0)
	O = aG
	goto ap
aq:
	if aH != 0 {
		ad = Y
		goto av
	}
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	P = cm
	goto ar
as:
	aJ = 0
	m.StepsLeft = b - 1
	Fn3993(m, P, 16910086, aJ)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aM = P
		aN = O
		aO = aJ
		goto h
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(O+28)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+12)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+328)))
	ae = ct
	goto ax
ay:
	m.StepsLeft = b - 1
	cv = Fn4471(m, ae, ad, 0, Z, w, 24)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cw = m.G1
	if cw == aK {
		aM = ad
		aN = ae
		aO = aK
		goto h
	}
	aL = cv
	goto az
aA:
	m.G0 = ac + 16
	aP = aL
	goto g
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = aQ
	Q = aQ + 17
	goto z
A:
	aR = 1
	m.StepsLeft = b - 1
	cK = Fn4475(m, aR, Q)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == aR {
		h = t
		i = o
		j = Q
		k = y
		l = 3
		goto a
	}
	p = cK
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	aS = f + 16
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cN&32 != 0 {
		goto aB
	}
	aT = aS
aC:
	if o != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	m.StepsLeft = b
	return y
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cO
	goto aC
aD:
	base.MemoryCopy(m, p+16, aT, o)
	goto aE
D:
	m.StepsLeft = b - 1
	Fn3996(m, q, 2)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		h = z
		i = q
		j = A
		k = B
		l = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	U = cT
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16803972, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		h = U
		i = R
		j = S
		k = T
		l = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn3996(m, r, 5)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		h = C
		i = D
		j = r
		k = E
		l = 6
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn3996(m, f, 5)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		h = F
		i = G
		j = H
		k = I
		l = 7
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = c4
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16883409, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		h = ag
		i = aV
		j = aW
		k = aX
		l = 8
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn155(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7564(m, c)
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
	if L == 17198544 {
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
	Fn4019(m, K, 17198544)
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
	a6 = Fn5901(m, d)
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
	Fn7564(m, c)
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
	Fn4103(m, c)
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
	Fn4020(m, c, 16868816)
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
	*(*int32)(unsafe.Add(a, uint32(w))) = 16859075
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = X
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = bm
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16969724, w)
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
func Fn166(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7564(m, c)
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
	if L == 17198544 {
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
	Fn4019(m, K, 17198544)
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
	a6 = Fn5901(m, d)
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
	Fn7564(m, c)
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
	Fn4103(m, c)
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
	Fn4020(m, c, 16868816)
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
	*(*int32)(unsafe.Add(a, uint32(w))) = 16856074
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = X
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = bm
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16969724, w)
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
func Fn382(m *base.Module, l0 int32, l1 int32) int32 {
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
	aQ = Fn7939(m, 16783926, 3)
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
	aV = Fn8625(m, c, z, N, A)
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
	aZ = Fn8625(m, c, 37, af, B)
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
	a5 = Fn7939(m, 16835376, ah)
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
	ba = Fn8625(m, l, C, ai, d)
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
	bh = Fn7939(m, 16855864, 4)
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
	bl = Fn8625(m, n, S, ak, ak)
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
func Fn383(m *base.Module, l0 int32, l1 int32) int32 {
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
	aQ = Fn7939(m, 16783926, 3)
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
	aV = Fn8625(m, c, z, N, A)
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
	aZ = Fn8625(m, c, 37, af, B)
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
	a5 = Fn7939(m, 16835376, ah)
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
	ba = Fn8625(m, l, C, ai, d)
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
	bh = Fn7939(m, 16855864, 4)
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
	bl = Fn8625(m, n, S, ak, ak)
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
func Fn384(m *base.Module, l0 int32, l1 int32) int32 {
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
	aQ = Fn7939(m, 16783926, 3)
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
	aV = Fn8625(m, c, z, N, A)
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
	aZ = Fn8625(m, c, 37, af, B)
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
	a5 = Fn7939(m, 16835376, ah)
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
	ba = Fn8625(m, l, C, ai, d)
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
	bh = Fn7939(m, 16855864, 4)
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
	bl = Fn8625(m, n, S, ak, ak)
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
func Fn530(m *base.Module, l0 int32) int32 {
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
	de = Fn7945(m, dd)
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
	dA = Fn4759(m, aM, Z, aP)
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
	em = Fn6096(m, f, 5, 16860765, 3377)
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
	ce = 16846052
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
	eM = Fn9832(m, ah)
	a = m.M
	b = m.StepsLeft
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	m.StepsLeft = b - 1
	eO = Fn9832(m, eN)
	a = m.M
	b = m.StepsLeft
	if eM-eO == 0 {
		goto a1
	}
	cj = 16837199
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
	co = Fn9832(m, aj)
	a = m.M
	b = m.StepsLeft
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	m.StepsLeft = b - 1
	cp = Fn9832(m, eR)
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
	b6 = 16832894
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
	eH = Fn9832(m, af)
	a = m.M
	b = m.StepsLeft
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	m.StepsLeft = b - 1
	eJ = Fn9832(m, eI)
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
	eF = Fn9832(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eG = Fn9832(m, a1)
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
	eK = Fn9832(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eL = Fn9832(m, a5)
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
	eP = Fn9832(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eQ = Fn9832(m, a9)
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
	eU = *(*int32)(unsafe.Add(a, _consts[3]))
	al = eU
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, al, 16976162, D)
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
	fm = Fn4021(m, ao, 18089328)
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
	fs = Fn7974(m, cA, ap, K+12)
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
	f6 = Fn4021(m, e, 18089328)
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
	gb = Fn7977(m, h, N)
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
	ge = Fn7969(m, 0)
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
	gj = Fn7975(m, au, N, g)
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
	Fn4102(m, R)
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
	gU = Fn5926(m, aD, aF)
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
	Fn3993(m, aH, 16977281, aI)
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
	Fn3993(m, aJ, 16977334, y)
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
func Fn573(m *base.Module, l0 int32) int32 {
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
	a7 = Fn8625(m, i, x, I, I)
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
	bc = Fn8625(m, i, k, aa, aa)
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
	by = Fn6094(m, f, 5, 16860765, 3377)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[19]))
	O = b9
	P = b8
	goto ae
af:
	m.StepsLeft = b - 1
	cb = Fn7527(m, O, E, N, P)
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
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aI&15)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(aH)+1)) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>4))+uint32(_consts[20]))))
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
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aB&aC)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(G+az))) = uint8(cr)
	T = 4
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(T)%32)))+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(cs)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aA+az))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aD&aC)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(G+3))) = uint8(ct)
	aE = 2
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(T)%32)))+uint32(_consts[20]))))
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
	cy = *(*int32)(unsafe.Add(a, _consts[21]))
	V = cy
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, V, 16858851, 0)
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
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	z = a5
	goto o
p:
	aj = 0
	m.StepsLeft = b - 1
	Fn3993(m, z, 16845959, aj)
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
	bu = Fn6094(m, j, 5, 16860765, 3377)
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
	bJ = Fn6068(m, g)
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
	cA = Fn8768(m, ad, T, U, V, W, aa, ab)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[22]))
	G = c1
	ae = c0
	goto E
F:
	aJ = 1
	m.StepsLeft = b - 1
	c3 = Fn8625(m, ae, G, aJ, c)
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
func Fn981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aQ = Fn765(m, b, P)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16865660
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16830534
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
	a3 = Fn765(m, b, G)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16865660
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16830570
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
func Fn1001(m *base.Module) {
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
	cr = Fn7939(m, 16909913, 8)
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
	v = 16787299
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
	cM = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	ag = t
	ah = t + 8
	ai = cM
	goto ap
aq:
	a2 = 0
	m.StepsLeft = b - 1
	cO = Fn7535(m, ah, v, ai, a2)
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
	cR = Fn5739(m, D, aj)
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
	F = 16787306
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
	dk = Fn7547(m, F)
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
	dn = Fn8435(m, G)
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
	dC = Fn7939(m, 16873872, 4)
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
	dU = Fn8538(m, I, am, an, bh, an)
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
	d8 = Fn7939(m, 16947035, 6)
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
	er = Fn3423(m, ap, aq, K)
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
	Fn8806(m, L)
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
	N = 17314192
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
	eW = Fn4470(m, br, N, 17213192)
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
	eZ = Fn6077(m, O)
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
	Fn8498(m, P)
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
	fw = Fn8501(m, P, av, Q)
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
	fK = Fn7939(m, 16947778, 6)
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
	f3 = Fn3423(m, aA, aB, S)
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
	Fn8806(m, T)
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
	U = 17314220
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
	gz = Fn4470(m, bI, U, 17213192)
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
	gC = Fn6077(m, V)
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
	Fn8498(m, W)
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
	g9 = Fn8501(m, W, aG, X)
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
	hn = Fn7939(m, 16949268, 6)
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
	hG = Fn3423(m, aL, aM, Y)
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
	Fn8806(m, Z)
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
	ab = 17314248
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
	ib = Fn4470(m, bZ, ab, 17213192)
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
	ie = Fn6077(m, ac)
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
	Fn8498(m, ad)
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
	iM = Fn8501(m, ad, aS, aT)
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
func Fn1122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = 17317340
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
	Fn4019(m, P, l)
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
	Fn4020(m, f, aj)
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
	cb = Fn5901(m, U)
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
	ce = Fn1135(m, c, o)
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
	cr = Fn3281(m, ab, ad, ac, 0, p, 7)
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
	cv = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = cv
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16797766, 0)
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
	Fn8601(m, af, a5, 2)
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
func Fn1297(m *base.Module, l0 int32, l1 int32) int32 {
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
	if L == 17924504 {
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
	Fn4019(m, B, 17924504)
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
	bY = Fn6094(m, q, 5, 16860765, 3377)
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
	cy = Fn6094(m, r, 5, 16860765, 3377)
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
	df = Fn1229(m, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dg = Fn1229(m, df, T, F)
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
	dj = Fn1245(m, g, al, F)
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
	Fn4020(m, w, 16848381)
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
	dC = *(*int32)(unsafe.Add(a, _consts[23]))
	X = dC
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16780922, 0)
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
	dH = *(*int32)(unsafe.Add(a, _consts[24]))
	Y = dH
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16802708, 0)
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
	Fn1350(m, av, aw)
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
func Fn1324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if ap == 17924592 {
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
	Fn4019(m, t, 17924592)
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
	Fn4020(m, d, 16879315)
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
	dc = *(*int32)(unsafe.Add(a, _consts[25]))
	U = dc
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16848438, 0)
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
	dh = *(*int32)(unsafe.Add(a, _consts[24]))
	as = dh
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3993(m, as, 16802708, 0)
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
	dT = Fn8625(m, f, 3473, aE, aE)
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
	dZ = Fn6072(m, f)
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
	ac = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ew = Fn3568(m, ad)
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
	ez = *(*int32)(unsafe.Add(a, _consts[27]))
	if ez <= bK {
		aO = 0
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bK<<4)+uint32(_consts[28])))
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
	e4 = Fn7556(m, ag, aQ, aR, bO, 2)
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
	Fn1374(m, e, ai, ah)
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
	fJ = *(*int32)(unsafe.Add(a, _consts[29]))
	al = fJ
	goto bw
bx:
	a2 = 1
	m.StepsLeft = b - 1
	fL = Fn3252(m, al, a2, a2)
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
func Fn1431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bt, bu, bv, bw, bx, e, by, bz, bA, bB, bC, bD, bE, bF, i int32
	var j, k, aD, aE, aj, ak, y, bG, bH, bI, bJ, bK, bL, bM, g, bN int32
	var bO, aF, bP, P, d, bQ, bR, bS, al, bT, am, z, A, B, C, Q int32
	var aG, bU, bV, aH, aI, bW, bX, bY, bZ, b0, aJ, b1, b2, R, aK, b3 int32
	var b4, b5, b6, b7, b8, b9, aL, ca, cb, S, cc, aM, an, cd, ce, l int32
	var cf, aN, cg, aO, ch, ci, cj, ck, cl, cm, aP, cn, co, cp, aQ, cq int32
	var aR, T, cr, cs, ct, aS, cu, ao, cv, cw, c, D, aT, aU, ap, cx int32
	var aV, U, V, cy, aW, cz, n, cA, cB, cC, cD, cE, E, cF, cG, cH int32
	var cI, cJ, W, aX, aY, aZ, a0, cK, cL, cM, cN, cO, cP, cQ, X, cR int32
	var cS, a1, a2, a3, aq, cT, cU, F, G, H, Y, cV, a4, Z, cW, a5 int32
	var cX, cY, I, cZ, a6, o, a7, c0, a8, aa, c1, c2, a9, c3, p, c4 int32
	var ar, c5, ba, c6, c7, as, c8, c9, bb, da, at, au, av, aw, db, dc int32
	var dd, de, df, dg, J, dh, di, dj, bc, dk, ax, dl, ab, dm, dn, bd int32
	var ay, do, K, L, N, O, dp, be, dq, bf, dr, ds, dt, du, dv, bg int32
	var dw, dx, ac, bh, dy, dz, dA, dB, dC, dD, dE, bi, dF, dG, ad, dH int32
	var bj, az, dI, dJ, q, dK, bk, dL, bl, dM, dN, dO, dP, dQ, dR, bm int32
	var dS, dT, dU, bn, dV, bo, dW, dX, bp, aA, ae, dY, af, dZ, d0, d1 int32
	var aB, d2, ag, bq, d3, d4, d5, br, ah, bs, aC, d6, d7, d8, ai, d9 int32
	var r, s, t, u, v, w, x, ea, eb, ec, ed, ee, ef, f, eg, eh int32
	var ei int32
	_ = d7
	h = 0
	bt = m.G1
	if bt == 2 {
		goto g
	}
	i = l0
	j = l1
	k = l2
	aD = h
	aE = h
	aj = h
	ak = h
	y = h
h:
	bG = m.G1
	if bG == 2 {
		goto i
	}
	g = h
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	P = aD
	d = aE
l:
	bQ = m.G1
	if bQ == 0 {
		goto m
	}
	z = i
	A = k
	B = P
	C = aj
	Q = ak
n:
	aG = 1
	bU = m.G1
	if bU|A == 0 {
		T = z<<(uint(aG)%32) | aG
		goto o
	}
	bV = m.G1
	aH = 0
	if base.B2i32(bV == aH)|base.B2i32(g == aH) != 0 {
		goto p
	}
	aR = z
q:
	T = aR
o:
	cr = m.G1
	if cr == 0 {
		goto r
	}
s:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	ao = T
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	c = ao
	D = A
	aT = B
	aU = C
	ap = Q
w:
	cx = m.G1
	if cx == 0 {
		goto x
	}
	U = aT
	V = aU
y:
	cy = m.G1
	if V != 0 {
		goto z
	}
	aW = 1
A:
	if aW != 0 {
		goto B
	}
	ab = U
C:
	dm = m.G1
	if dm == 0 {
		goto D
	}
	K = D
	L = V
	N = ap
	O = y
E:
	dp = m.G1
	if dp|N == 0 {
		goto F
	}
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	bo = K
H:
	dW = m.G1
	if dW == 0 {
		goto I
	}
	bp = ab
J:
	aA = bo
	ae = bp
K:
	dY = m.G1
	if dY == 0 {
		goto L
	}
	af = aA
M:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	aB = af
O:
	d2 = m.G1
	if d2 == 0 {
		goto P
	}
	ah = c
	bs = aB
	aC = ae
Q:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	ai = ah
b:
	d9 = m.G1
	if d9 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = by
	j = bF
	k = bz
	aD = bA
	aE = bB
	aj = bC
	ak = bD
	y = bE
	goto h
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = x
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 32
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
	g = bM
	goto j
k:
	bO = m.G0
	aF = bO - 32
	m.G0 = aF
	bP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = bP
	d = aF
	goto l
m:
	if P != 0 {
		c = i
		D = k
		aT = P
		aU = aj
		ap = ak
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+64))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+52))
	al = *(*int32)(unsafe.Add(a, uint32(i)+76))
	bT = base.B2i32(uint32(al) < uint32(k))
	if uint32(al) < uint32(k) {
		goto U
	}
	am = k
V:
	z = am
	A = base.B2i32(1073741823 < uint32(am))
	B = bR
	C = bS
	Q = bT
	goto n
U:
	am = al
	goto V
p:
	aI = 0
	bW = m.G1
	if bW == 2 {
		goto W
	}
	R = z
	aK = aI
X:
	b3 = m.G1
	if b3 == 2 {
		goto Y
	}
	aL = aI
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
	S = aK
ab:
	cc = m.G1
	aM = 0
	if base.B2i32(cc == aM)|base.B2i32(aL == aM) != 0 {
		goto ac
	}
	l = S
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G1
	if cq == 1 {
		r = z
		s = A
		t = B
		u = C
		v = Q
		w = y
		x = 0
		goto a
	}
	aR = aQ
	goto q
W:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	R = b1
	aK = b2
	goto X
af:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = R
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = S
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	aQ = 0
	goto d
Y:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aL = b9
	goto Z
aa:
	cb = *(*int32)(unsafe.Add(a, _consts[29]))
	S = cb
	goto ab
ac:
	an = 1
	m.StepsLeft = b - 1
	cd = Fn3252(m, S, an, an)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == an {
		goto af
	}
	l = cd
	goto ad
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if aN&16384 != 0 {
		goto ag
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = R
	aO = 1
ah:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aO
	aQ = l
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(l))) = aN&-16744449 | 32768
	aO = R
	goto ah
r:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	goto s
t:
	m.StepsLeft = b - 1
	ct = Fn8625(m, C, B, 2, d)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cu = m.G1
	if cu == aS {
		r = T
		s = A
		t = B
		u = C
		v = Q
		w = y
		x = aS
		goto a
	}
	ao = ct
	goto u
v:
	if ao != 2 {
		cw = *(*int32)(unsafe.Add(a, uint32(j)+12))
		ai = cw
		goto b
	}
	ai = 0
	goto b
x:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	U = aV
	V = base.B2i32(aV != 2)
	goto y
z:
	aW = cy
	goto A
B:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 2) != 0 {
		goto ai
	}
	ax = U
aj:
	dl = m.G1
	if dl == 0 {
		goto ak
	}
al:
	ab = ax
	goto C
ai:
	n = 0
	cA = m.G1
	if cA == 2 {
		goto am
	}
	W = n
	aX = n
	aY = n
	aZ = n
	a0 = n
an:
	cK = m.G1
	if cK == 2 {
		goto ao
	}
	X = n
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	F = aX
	G = aY
	H = aZ
	Y = a0
ar:
	cV = m.G1
	if cV == 0 {
		goto as
	}
	Z = W
at:
	cW = m.G1
	a5 = 0
	if base.B2i32(cW == a5)|base.B2i32(X == a5) != 0 {
		goto au
	}
	I = F
av:
	cZ = m.G1
	if cZ == 0 {
		goto aw
	}
	o = Z
	a7 = I
ax:
	c0 = m.G1
	if c0 == 0 {
		goto ay
	}
	aa = a7
az:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(X == 1) != 0 {
		goto aA
	}
	p = aa
aB:
	c4 = m.G1
	if c4 == 0 {
		goto aC
	}
	ar = G
aD:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(X == 2) != 0 {
		goto aE
	}
	as = o
aF:
	c8 = m.G1
	if c8 == 0 {
		goto aG
	}
aH:
	bb = p
aI:
	da = m.G1
	if da == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dk = m.G1
	if dk == 1 {
		r = c
		s = D
		t = U
		u = V
		v = ap
		w = y
		x = 2
		goto a
	}
	ax = bc
	goto aj
am:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	cG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	W = cF
	aX = cJ
	aY = cG
	aZ = cH
	a0 = cI
	goto an
c:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aw
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(J))) = at
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = Y
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	bc = 0
	goto e
ao:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	X = cQ
	goto ap
aq:
	cS = m.G0
	a1 = cS - 16
	m.G0 = a1
	a2 = W + 17
	a3 = 24
	if uint32(a3) < uint32(a2) {
		goto aK
	}
	aq = a3
aL:
	m.StepsLeft = b - 1
	cT = Fn4579(m, aq)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, _consts[19]))
	F = base.B2i32(cT == 0)
	G = aq
	H = a1
	Y = cU
	goto ar
aK:
	aq = a2
	goto aL
as:
	if F != 0 {
		o = W
		a7 = F
		goto ax
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a4
	Z = a4
	goto at
au:
	m.StepsLeft = b - 1
	cX = Fn4462(m, Z, Y, 5, G)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		at = Z
		au = F
		av = G
		aw = 0
		goto c
	}
	I = cX
	goto av
aw:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(I+16))) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(I+12))) = a6
	bb = I
	goto aI
ay:
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a8
	aa = a8
	goto az
aA:
	m.StepsLeft = b - 1
	c2 = Fn4462(m, aa, Y, 8197, 24)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	c3 = m.G1
	if c3 == a9 {
		at = o
		au = aa
		av = G
		aw = a9
		goto c
	}
	p = c2
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = o
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	ar = p + 16
	goto aD
aE:
	ba = 1
	m.StepsLeft = b - 1
	c6 = Fn4617(m, o, ba)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == ba {
		at = o
		au = p
		av = ar
		aw = 2
		goto c
	}
	as = c6
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(c9)
	goto aH
aJ:
	m.G0 = H + 16
	bc = bb
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ax
	goto al
D:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(bd) < uint32(D) {
		goto aM
	}
	ay = D
aN:
	do = *(*int32)(unsafe.Add(a, uint32(c)+64))
	K = ay
	L = do
	N = base.B2i32(1073741823 < uint32(ay))
	O = dn
	goto E
aM:
	ay = bd
	goto aN
F:
	be = 1
	aA = K<<(uint(be)%32) | be
	ae = ab
	goto K
G:
	bf = 0
	dr = m.G1
	if dr == 2 {
		goto aO
	}
	ac = K
	bh = bf
aP:
	dy = m.G1
	if dy == 2 {
		goto aQ
	}
	bi = bf
aR:
	dF = m.G1
	if dF == 0 {
		goto aS
	}
	ad = bh
aT:
	dH = m.G1
	bj = 0
	if base.B2i32(dH == bj)|base.B2i32(bi == bj) != 0 {
		goto aU
	}
	q = ad
aV:
	dK = m.G1
	if dK == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		r = c
		s = K
		t = ab
		u = L
		v = N
		w = O
		x = 3
		goto a
	}
	bo = bn
	goto H
aO:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 8
	dv = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(bg)))
	dx = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ac = dw
	bh = dx
	goto aP
aX:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ac
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ad
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	bn = 0
	goto f
aQ:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bi = dE
	goto aR
aS:
	dG = *(*int32)(unsafe.Add(a, _consts[29]))
	ad = dG
	goto aT
aU:
	az = 1
	m.StepsLeft = b - 1
	dI = Fn3252(m, ad, az, az)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == az {
		goto aX
	}
	q = dI
	goto aV
aW:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if bk&16384 != 0 {
		goto aY
	}
	dL = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = ac
	bl = 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bl
	bn = q
	goto f
aY:
	*(*int32)(unsafe.Add(a, uint32(q))) = bk&-16744449 | 32768
	bl = ac
	goto aZ
I:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bp = dX
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	af = d + 16
	goto M
N:
	m.StepsLeft = b - 1
	d0 = Fn8625(m, O, L, 2, af)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		r = c
		s = af
		t = ae
		u = L
		v = N
		w = O
		x = 4
		goto a
	}
	aB = d0
	goto O
P:
	if aB == 2 {
		goto a0
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bq = ag + 16
	d3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if d4&32 != 0 {
		goto a1
	}
	br = bq
a2:
	ah = d3
	bs = ag
	aC = br
	goto Q
a0:
	ai = 0
	goto b
a1:
	d5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = d5
	goto a2
R:
	m.StepsLeft = b - 1
	d7 = Fn7565(m, j, aC, ah)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		r = ah
		s = bs
		t = aC
		u = L
		v = N
		w = O
		x = 5
		goto a
	}
	goto S
T:
	m.G0 = d + 32
	m.StepsLeft = b
	return ai
}
func Fn1526(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bo, bp, bq, br, bs, t, bt, bu, bv, bw, bx, c, ax, ay, ad int32
	var ae, by, bz, bA, bB, bC, bD, bE, d, bF, bG, bH, N, n, bI, af int32
	var bJ, bK, az, aA, aB, aC, O, bL, bM, aD, P, bN, aE, Q, ag, bO int32
	var aF, u, bP, bQ, bR, bS, bT, v, bU, bV, bW, bX, bY, R, aG, aH int32
	var aI, aJ, bZ, b0, b1, b2, b3, b4, b5, S, b6, b7, aK, aL, aM, ah int32
	var b8, b9, w, x, y, T, ca, aN, U, cb, aO, cc, cd, z, ce, aP int32
	var o, aQ, cf, aR, V, cg, ch, aS, ci, p, cj, ai, ck, aT, cl, cm int32
	var aj, cn, co, aU, cp, ak, al, am, an, cq, cr, cs, ct, cu, cv, A int32
	var cw, cx, cy, aV, cz, ao, cA, aW, aX, aY, e, aZ, a0, cB, a1, cC int32
	var cD, cE, cF, B, g, C, cG, a2, cH, cI, a3, cJ, ap, cK, W, cL int32
	var cM, cN, cO, cP, a4, q, cQ, a5, X, a6, D, cR, cS, a7, Y, r int32
	var E, cT, cU, Z, F, cV, a8, cW, cX, cY, cZ, c0, a9, c1, c2, f int32
	var aa, c3, c4, c5, c6, c7, c8, c9, G, da, aq, db, dc, ba, bb, bc int32
	var ar, dd, bd, de, df, dg, be, dh, di, dj, dk, dl, dm, dn, ab, do int32
	var dp, dq, dr, ds, dt, bf, du, dv, dw, dx, dy, dz, dA, H, I, dB int32
	var bg, dC, dD, dE, bh, bi, dF, bj, J, as, dG, dH, K, dI, bk, dJ int32
	var dK, dL, bl, bm, dM, at, au, av, dN, dO, dP, bn, aw, dQ, ac, dR int32
	var h, i, j, k, l, dS, dT, dU, dV, dW, dX, L, dY, dZ, d0 int32
	_ = dg
	s = 0
	bo = m.G1
	if bo == 2 {
		goto i
	}
	c = l0
	ax = s
	ay = s
	ad = s
	ae = s
j:
	by = m.G1
	if by == 2 {
		goto k
	}
	d = s
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	N = ax
	n = ay
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
	Q = N
	ag = ad
p:
	bO = m.G1
	aF = 0
	if base.B2i32(bO == aF)|base.B2i32(d == aF) != 0 {
		goto q
	}
	ao = Q
r:
	cA = m.G1
	if cA == 0 {
		goto s
	}
t:
	aW = ao
	aX = ag
u:
	aY = aW
	e = n
	aZ = aX
	a0 = ae
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto w
	}
	B = aY
	g = aZ
	C = a0
x:
	cG = m.G1
	a2 = 0
	if C&base.B2i32(cG == a2) == a2 {
		goto y
	}
	W = B
z:
	cL = m.G1
	if cL == 0 {
		goto A
	}
B:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	a4 = W
D:
	q = a4
E:
	cQ = m.G1
	if cQ == 0 {
		goto F
	}
	a6 = e
	D = C
G:
	cR = m.G1
	if cR == 0 {
		goto H
	}
	Y = q
	r = a6
	E = g
I:
	cT = m.G1
	if cT == 0 {
		goto J
	}
	Z = Y
	F = E
K:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
M:
	dy = m.G1
	if dy == 0 {
		goto N
	}
	H = Z
	I = r
O:
	dB = m.G1
	if H != 0 {
		goto P
	}
	bg = 1
Q:
	if bg != 0 {
		goto R
	}
	bi = H
S:
	dF = m.G1
	if dF == 0 {
		goto T
	}
	bj = bi
	J = I
	as = F
U:
	dG = m.G1
	if dG == 0 {
		goto V
	}
	K = bj
W:
	dI = m.G1
	if K != 0 {
		goto X
	}
	bk = 1
Y:
	if bk != 0 {
		goto Z
	}
	bm = K
aa:
	dM = m.G1
	if dM == 0 {
		goto ab
	}
	at = bm
	au = J
	av = as
ac:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
	bn = av
ae:
	aw = bn
f:
	dQ = m.G1
	if dQ == 0 {
		goto af
	}
ag:
	ac = aw
c:
	dR = m.G1
	if dR == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bt
	ax = bx
	ay = bu
	ad = bv
	ae = bw
	goto j
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = l
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = k
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	m.StepsLeft = b
	return 0
k:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	d = bE
	goto l
m:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+364))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+360))
	N = base.B2i32(bH != 2)
	n = bG
	goto n
o:
	if N != 0 {
		aW = N
		aX = ad
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	az = bJ - bK
	aA = c + 8
	if aA != af {
		goto ai
	}
	P = az
aj:
	bN = base.B2i32(uint32(n) < uint32(P))
	if uint32(n) < uint32(P) {
		goto ak
	}
	aE = P
al:
	Q = aE
	ag = bN
	goto p
ai:
	aB = af
	aC = az
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	aD = bL - bM + aC
	if aA != O {
		aB = O
		aC = aD
		goto am
	}
	P = aD
	goto aj
ak:
	aE = n
	goto al
q:
	u = 0
	bP = m.G1
	if bP == 2 {
		goto an
	}
	R = Q
	aG = u
	aH = u
	aI = u
	aJ = u
ao:
	bZ = m.G1
	if bZ == 2 {
		goto ap
	}
	S = u
aq:
	b6 = m.G1
	if b6 == 0 {
		goto ar
	}
	w = aG
	x = aH
	y = aI
	T = aJ
as:
	ca = m.G1
	if ca == 0 {
		goto at
	}
	U = R
au:
	cb = m.G1
	aO = 0
	if base.B2i32(cb == aO)|base.B2i32(S == aO) != 0 {
		goto av
	}
	z = w
aw:
	ce = m.G1
	if ce == 0 {
		goto ax
	}
	o = U
	aQ = z
ay:
	cf = m.G1
	if cf == 0 {
		goto az
	}
	V = aQ
aA:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(S == 1) != 0 {
		goto aB
	}
	p = V
aC:
	cj = m.G1
	if cj == 0 {
		goto aD
	}
	ai = x
aE:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(S == 2) != 0 {
		goto aF
	}
	aj = o
aG:
	cn = m.G1
	if cn == 0 {
		goto aH
	}
aI:
	aU = p
aJ:
	cp = m.G1
	if cp == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cz = m.G1
	if cz == 1 {
		h = Q
		i = n
		j = ag
		k = ae
		l = 0
		goto a
	}
	ao = aV
	goto r
an:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 20
	bT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	R = bU
	aG = bY
	aH = bV
	aI = bW
	aJ = bX
	goto ao
d:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = an
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = T
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	aV = 0
	goto g
ap:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	S = b5
	goto aq
ar:
	b7 = m.G0
	aK = b7 - 16
	m.G0 = aK
	aL = R + 17
	aM = 24
	if uint32(aM) < uint32(aL) {
		goto aL
	}
	ah = aM
aM:
	m.StepsLeft = b - 1
	b8 = Fn4579(m, ah)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, _consts[19]))
	w = base.B2i32(b8 == 0)
	x = ah
	y = aK
	T = b9
	goto as
aL:
	ah = aL
	goto aM
at:
	if w != 0 {
		o = R
		aQ = w
		goto ay
	}
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aN
	U = aN
	goto au
av:
	m.StepsLeft = b - 1
	cc = Fn4462(m, U, T, 5, x)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ak = U
		al = w
		am = x
		an = 0
		goto d
	}
	z = cc
	goto aw
ax:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(z+16))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(z+12))) = aP
	aU = z
	goto aJ
az:
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aR
	V = aR
	goto aA
aB:
	m.StepsLeft = b - 1
	ch = Fn4462(m, V, T, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ci = m.G1
	if ci == aS {
		ak = o
		al = V
		am = x
		an = aS
		goto d
	}
	p = ch
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = o
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	ai = p + 16
	goto aE
aF:
	aT = 1
	m.StepsLeft = b - 1
	cl = Fn4617(m, o, aT)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == aT {
		ak = o
		al = p
		am = ai
		an = 2
		goto d
	}
	aj = cl
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(co)
	goto aI
aK:
	m.G0 = y + 16
	aV = aU
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = ao
	goto t
w:
	a1 = -1
	if e == 0 {
		ac = a1
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+360))
	B = cF
	g = a1
	C = base.B2i32(cD == cE)
	goto x
y:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 1) != 0 {
		goto aN
	}
	ap = B
aO:
	cK = m.G1
	if cK == 0 {
		q = ap
		goto E
	}
	W = ap
	goto z
aN:
	m.StepsLeft = b - 1
	cI = Fn1421(m, c, B, e)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cJ = m.G1
	if cJ == a3 {
		h = B
		i = e
		j = g
		k = C
		l = a3
		goto a
	}
	ap = cI
	goto aO
A:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cM == 2 {
		ac = g
		goto c
	}
	goto B
C:
	m.StepsLeft = b - 1
	cO = Fn1431(m, c, W, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		h = W
		i = e
		j = g
		k = C
		l = 2
		goto a
	}
	a4 = cO
	goto D
F:
	a5 = base.B2i32(q == 0)
	if q == 0 {
		ac = g
		goto c
	}
	X = e - q
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = X
	if X != 0 {
		aY = q
		e = X
		aZ = g
		a0 = a5
		goto v
	}
	a6 = X
	D = a5
	goto G
H:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+360))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	Y = a7
	r = cS
	E = a7 - 256
	goto I
J:
	switch E {
	case 0:
	case 1:
		bj = Y
		J = r
		as = E
		goto U
	default:
		at = Y
		au = r
		av = E
		goto ac
	}
	cU = *(*int32)(unsafe.Add(a, _consts[30]))
	Z = cU
	F = 0
	goto K
L:
	a8 = 0
	cW = m.G1
	if cW == 2 {
		goto aP
	}
	f = r
	aa = Z
aQ:
	c3 = m.G1
	if c3 == 2 {
		goto aR
	}
	G = a8
aS:
	da = m.G1
	if da != 0 {
		goto aT
	}
	aq = base.B2i32(f == 0)
aU:
	db = m.G1
	dc = m.G1
	if dc != 0 {
		goto aV
	}
	if aq != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba&2048 != 0 {
		goto e
	}
	bb = base.B2i32(ba&16415 != 16389)
aW:
	if bb != 0 {
		goto aX
	}
	bc = 1
aY:
	ar = 0
	dd = m.G1
	if base.B2i32(dd == ar)|base.B2i32(G == ar) != 0 {
		goto aZ
	}
	bd = ar
a0:
	if bd != 0 {
		goto a1
	}
a2:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(G == 1) != 0 {
		goto a3
	}
a4:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(G == 2) != 0 {
		goto a5
	}
a6:
	dk = m.G1
	if dk == 0 {
		goto h
	}
e:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(G == 3) != 0 {
		goto a7
	}
a8:
	dn = m.G1
	if dn == 0 {
		goto a9
	}
h:
	dx = m.G1
	if dx == 1 {
		h = Z
		i = r
		j = F
		k = D
		l = 3
		goto a
	}
	goto M
aP:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	f = c1
	aa = c2
	goto aQ
b:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = ab
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = f
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aa
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 8
	goto h
aR:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	G = c9
	goto aS
aT:
	aq = a8
	goto aU
aV:
	bb = aq
	goto aW
aX:
	bc = db
	goto aY
aZ:
	bd = bc
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn7564(m, f)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ab = 0
		goto b
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	dg = Fn3590(m, aa)
	a = m.M
	b = m.StepsLeft
	be = 1
	dh = m.G1
	if dh == be {
		ab = be
		goto b
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn3596(m, f, aa)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		ab = 2
		goto b
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn4103(m, f)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		ab = 3
		goto b
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+360))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	H = base.B2i32(dA&4 == 0)
	I = dz
	goto O
P:
	bg = dB
	goto Q
R:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 4) != 0 {
		goto ba
	}
	bh = H
bb:
	bi = bh
	goto S
ba:
	m.StepsLeft = b - 1
	dD = Fn6077(m, I)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		h = H
		i = I
		j = F
		k = D
		l = 4
		goto a
	}
	bh = dD
	goto bb
T:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = I
	aw = F
	goto f
V:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	K = base.B2i32(dH&4 == 0)
	goto W
X:
	bk = dI
	goto Y
Z:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 5) != 0 {
		goto bc
	}
	bl = K
bd:
	bm = bl
	goto aa
bc:
	m.StepsLeft = b - 1
	dK = Fn6077(m, J)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		h = K
		i = J
		j = as
		k = D
		l = 5
		goto a
	}
	bl = dK
	goto bd
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = J
	aw = 0
	goto f
ad:
	m.StepsLeft = b - 1
	dO = Fn1528(m, c, at, au)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		h = at
		i = au
		j = av
		k = D
		l = 6
		goto a
	}
	bn = dO
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 2
	goto ag
ah:
	m.StepsLeft = b
	return ac
}
func Fn1586(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aN, aO, aP, aQ, aR, u, aS, aT, aU, aV, d, o, Z, p, aW int32
	var aX, aY, aZ, a0, a1, a2, f, a3, g, a4, a5, aa, ab, I, v, e int32
	var a6, w, J, K, a7, ac, a8, a9, ad, ba, ae, af, bb, ag, c, L int32
	var bc, bd, be, bf, bg, bh, bi, bj, N, bk, bl, bm, bn, bo, bp, bq int32
	var O, br, ah, x, bs, ai, P, bt, aj, bu, bv, bw, bx, by, bz, bA int32
	var y, bB, bC, bD, bE, bF, bG, bH, Q, bI, ak, bJ, bK, z, bL, bM int32
	var al, bN, am, bO, an, ao, bP, bQ, bR, bS, bT, ap, bU, bV, bW, bX int32
	var bY, aq, bZ, R, b0, ar, b1, b2, as, at, b3, b4, b5, b6, b7, au int32
	var b8, b9, ca, cb, cc, av, cd, ce, cf, A, cg, ch, S, ci, aw, ax int32
	var T, cj, q, ck, cl, cm, cn, co, r, cp, cq, cr, cs, ct, B, U int32
	var ay, az, aA, cu, cv, cw, cx, cy, cz, cA, aB, cB, aC, aD, V, cC int32
	var aE, W, h, aF, cD, cE, s, cF, cG, C, cH, aG, cI, cJ, aH, aI int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, t, cS, cT, cU, cV, cW, cX, D int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, X, c6, c7, c8, c9, da, db, dc int32
	var dd, aJ, aK, de, df, dg, dh, di, dj, dk, dl, aL, dm, dn, do, dp int32
	var dq, dr, ds, Y, dt, du, aM, dv, E, F, G, dw, dx, dy, i, j int32
	var k, l, dz, dA, dB, dC, dD, dE, H, dF, dG, dH int32
	_ = de
	n = 0
	aN = m.G1
	if aN == 2 {
		goto i
	}
	d = l0
	o = n
	Z = n
	p = n
j:
	aW = m.G1
	if aW == 2 {
		goto k
	}
	f = n
l:
	a3 = m.G1
	if a3 != 0 {
		goto m
	}
	g = base.B2i32(d == 0)
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	I = o
	v = g
	e = p
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	K = I
r:
	a7 = m.G1
	ac = 0
	if base.B2i32(a7 == ac)|base.B2i32(f == ac) != 0 {
		goto s
	}
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	ad = K
v:
	ba = m.G1
	if ba == 0 {
		goto w
	}
	c = ad
	L = v
x:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	A = L
B:
	cg = m.G1
	if cg == 0 {
		goto C
	}
	S = A
D:
	ci = m.G1
	if ci|S == 0 {
		goto E
	}
	T = S
F:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	D = T
J:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	ds = m.G1
	if ds == 0 {
		goto M
	}
	Y = D
N:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
P:
	aM = Y
Q:
	dv = m.G1
	if dv == 0 {
		goto R
	}
	E = c
	F = aM
	G = e
b:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	dy = m.G1
	if dy == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d = aS
	o = aT
	Z = aU
	p = aV
	goto j
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = l
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	m.StepsLeft = b
	return 0
k:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	f = a2
	goto l
m:
	g = Z
	goto n
o:
	if g != 0 {
		E = o
		F = g
		G = p
		goto b
	}
	if d&3 != 0 {
		E = o
		F = g
		G = p
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a5&31 != 12 {
		E = o
		F = g
		G = p
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	v = ab
	e = aa
	goto p
q:
	w = I
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 17925172 {
		ad = w
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if J != 0 {
		w = J
		goto V
	}
	K = J
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, v, 17925172)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		i = K
		j = v
		k = e
		l = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ae = d + 20
	af = e & 1
	if af != 0 {
		goto W
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = bb
X:
	c = ag
	L = af
	goto x
W:
	ag = ae
	goto X
y:
	bd = m.G1
	if bd == 2 {
		goto Y
	}
	N = c
Z:
	bk = m.G1
	if bk == 2 {
		goto aa
	}
	O = n
ab:
	br = m.G1
	if br == 0 {
		goto ac
	}
	P = N
ad:
	bt = m.G1
	aj = 0
	if base.B2i32(bt == aj)|base.B2i32(O == aj) != 0 {
		goto ae
	}
	R = P
af:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(O == 1) != 0 {
		goto ag
	}
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
c:
	av = 1
	cd = m.G1
	if cd == av {
		i = c
		j = L
		k = e
		l = av
		goto a
	}
	goto z
Y:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	N = bj
	goto Z
d:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = at
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + au
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = as
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + au
	goto c
aa:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	O = bq
	goto ab
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+60))
	if ah == 0 {
		goto c
	}
	x = ah
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if bs != 0 {
		P = x
		goto ad
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ai != 0 {
		x = ai
		goto aj
	}
	goto c
ae:
	bu = m.G1
	if bu == 2 {
		goto ak
	}
	y = 16839278
al:
	bB = m.G1
	if bB == 2 {
		goto am
	}
	Q = 0
an:
	bI = m.G1
	ak = 0
	if base.B2i32(bI == ak)|base.B2i32(Q == ak) != 0 {
		goto ao
	}
	z = y
ap:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(Q == 1) != 0 {
		goto aq
	}
	am = z
ar:
	bO = m.G1
	if bO == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bZ = m.G1
	if bZ == 1 {
		as = P
		at = 0
		goto d
	}
	R = aq
	goto af
ak:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	y = bA
	goto al
f:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ao
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + ap
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = an
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + ap
	aq = 0
	goto e
am:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	Q = bH
	goto an
ao:
	m.StepsLeft = b - 1
	bJ = Fn7547(m, y)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		an = y
		ao = 0
		goto f
	}
	z = bJ
	goto ap
aq:
	m.StepsLeft = b - 1
	bM = Fn8435(m, z)
	a = m.M
	b = m.StepsLeft
	al = 1
	bN = m.G1
	if bN == al {
		an = z
		ao = al
		goto f
	}
	am = bM
	goto ar
as:
	aq = am
	goto e
ag:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16833809, 0)
	a = m.M
	b = m.StepsLeft
	ar = 1
	b1 = m.G1
	if b1 == ar {
		as = R
		at = ar
		goto d
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	A = base.B2i32(cf == 0)
	goto B
C:
	if A != 0 {
		aM = A
		goto Q
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	S = ch & 1
	goto D
E:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ax = base.B2i32(aw != 42)
	if aw != 42 {
		Y = ax
		goto N
	}
	T = ax
	goto F
G:
	q = 0
	ck = m.G1
	if ck == 2 {
		goto at
	}
	B = c
	U = q
	ay = q
	az = q
	aA = q
au:
	cu = m.G1
	if cu == 2 {
		goto av
	}
	aB = q
aw:
	cB = m.G1
	if cB == 0 {
		goto ax
	}
	aD = az
	V = aA
ay:
	cC = m.G1
	if V != 0 {
		goto az
	}
	aE = 1
aA:
	if aE != 0 {
		goto aB
	}
aC:
	cL = m.G1
	if cL == 0 {
		goto aD
	}
g:
	cV = m.G1
	if cV == 1 {
		i = c
		j = T
		k = e
		l = 2
		goto a
	}
	goto H
at:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 20
	co = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+16))
	B = cp
	U = cq
	ay = ct
	az = cr
	aA = cs
	goto au
aE:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(t))) = B
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = C
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	goto g
av:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aB = cA
	goto aw
ax:
	aC = *(*int32)(unsafe.Add(a, uint32(B)+60))
	aD = aC
	V = base.B2i32(aC == 0)
	goto ay
az:
	aE = cC
	goto aA
aB:
	W = ay
	h = aD
	aF = V
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = m.G1
	if cD == 0 {
		goto aG
	}
	s = aF
aH:
	cF = m.G1
	if cF == 0 {
		goto aI
	}
	C = W
aJ:
	cH = m.G1
	aG = 0
	if base.B2i32(cH == aG)|base.B2i32(aB == aG) != 0 {
		goto aK
	}
	aH = C
aL:
	aI = aH
aM:
	cK = m.G1
	if cK == 0 {
		goto aN
	}
aO:
	goto aC
aG:
	cE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = cE
	goto aH
aI:
	if U != 0 {
		aI = W
		goto aM
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	C = cG
	goto aJ
aK:
	m.StepsLeft = b - 1
	cI = Fn1778(m, C)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aE
	}
	aH = cI
	goto aL
aN:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if s != 0 {
		W = aI
		h = s
		aF = s
		goto aF
	}
	goto aO
aD:
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = 0
	goto g
I:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	D = cX
	goto J
K:
	cZ = m.G1
	if cZ == 2 {
		goto aP
	}
	X = D
aQ:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto aR
	}
	aJ = 0
aS:
	if base.B2i32(c6 == 0)|base.B2i32(aJ == 0) != 0 {
		goto aT
	}
aU:
	dg = m.G1
	if dg == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dr = m.G1
	if dr == 1 {
		i = c
		j = D
		k = e
		l = 3
		goto a
	}
	goto L
aP:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	X = c5
	goto aQ
aV:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + aL
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = X
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + aL
	goto h
aR:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aJ = dd
	goto aS
aT:
	aK = 1
	m.StepsLeft = b - 1
	de = Fn1889(m, X, aK)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == aK {
		goto aV
	}
	goto aU
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return d
O:
	m.StepsLeft = b - 1
	Fn1610(m, c)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		i = c
		j = Y
		k = e
		l = 4
		goto a
	}
	goto P
R:
	m.StepsLeft = b
	return d
S:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16873807)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		i = E
		j = F
		k = G
		l = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aO, aP, aQ, aR, aS, r, aT, aU, aV, aW, aX, aY, c, e, f int32
	var u, ah, v, aZ, a0, a1, a2, a3, a4, a5, g, a6, s, a7, a8, ai int32
	var aj, P, w, h, a9, D, Q, R, ba, ak, bb, bc, al, bd, am, be int32
	var E, bf, d, q, bg, bh, S, bi, bj, bk, F, an, ao, ap, aq, G int32
	var bl, bm, ar, T, as, bn, bo, at, U, bp, au, bq, br, bs, bt, bu int32
	var bv, bw, av, bx, by, bz, bA, bB, bC, bD, aw, bE, bF, H, bG, ax int32
	var ay, bH, bI, az, bJ, bK, bL, bM, bN, bO, aA, bP, bQ, bR, bS, bT int32
	var aB, bU, aC, i, aD, bV, I, bW, V, W, bX, bY, X, bZ, aE, aF int32
	var aG, Y, b0, J, Z, b1, K, L, b2, b3, b4, x, y, z, A, B int32
	var b5, b6, b7, aa, ab, ac, ad, ae, b8, b9, ca, cb, cc, cd, ce, cf int32
	var N, cg, ch, ci, cj, ck, cl, cm, af, cn, aH, co, cp, O, cq, cr int32
	var aI, cs, aJ, ct, aK, aL, cu, cv, cw, cx, cy, aM, cz, cA, cB, cC int32
	var cD, aN, cE, ag, cF, cG, cH, j, k, l, n, o, p, cI, cJ, cK int32
	var cL, cM, cN, t, cO, cP, cQ int32
	C = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	c = l0
	e = l1
	f = l2
	u = C
	ah = C
	v = C
h:
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	g = C
j:
	a6 = m.G1
	if a6 != 0 {
		goto k
	}
	s = base.B2i32(f == 0)
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	P = u
	w = s
	h = v
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	R = P
p:
	ba = m.G1
	ak = 0
	if base.B2i32(ba == ak)|base.B2i32(g == ak) != 0 {
		goto q
	}
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
	al = R
t:
	bd = m.G1
	if bd == 0 {
		goto u
	}
	d = al
	q = w
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
x:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
z:
	bj = m.G1
	if bj == 0 {
		goto A
	}
B:
	bk = m.G1
	if bk == 0 {
		goto C
	}
	ao = c
	ap = e
D:
	aq = ao
	G = ap
E:
	bl = m.G1
	if bl == 0 {
		goto F
	}
	U = aq
G:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	aC = U
I:
	i = aC
	aD = G
J:
	bV = m.G1
	if bV == 0 {
		goto K
	}
	I = aD
L:
	bW = m.G1
	if bW == 0 {
		goto M
	}
	W = I
N:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
P:
	X = W
c:
	bZ = m.G1
	if bZ != 0 {
		goto Q
	}
	if i != 2 {
		goto R
	}
	aE = 0
S:
	aF = aE
T:
	aG = X
	Y = aF
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	K = Y
	L = aG
W:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	x = K
	y = L
	z = d
	A = q
	B = h
b:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
ab:
	b7 = m.G1
	if b7 == 0 {
		goto ac
	}
	aa = x
	ab = y
	ac = z
	ad = A
	ae = B
ad:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 6) != 0 {
		goto ae
	}
	ag = aa
af:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	cH = m.G1
	if cH == 0 {
		goto ai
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
	r = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aT
	e = aY
	f = aU
	u = aV
	ah = aW
	v = aX
	goto h
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = p
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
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
	s = ah
	goto l
m:
	if s != 0 {
		x = c
		y = e
		z = u
		A = s
		B = v
		goto b
	}
	if f&3 != 0 {
		x = c
		y = e
		z = u
		A = s
		B = v
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a8&31 != 12 {
		x = c
		y = e
		z = u
		A = s
		B = v
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = ai & -2
	P = aj
	w = aj
	h = ai
	goto n
o:
	D = P
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17925172 {
		al = D
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if Q != 0 {
		D = Q
		goto aj
	}
	R = Q
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, w, 17925172)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = c
		k = e
		l = R
		n = w
		o = h
		p = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	am = f + 20
	if h&1 == 0 {
		goto ak
	}
	E = am
al:
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if bf == 0 {
		aa = c
		ab = e
		ac = E
		ad = w
		ae = h
		goto ad
	}
	d = E
	q = base.B2i32(c < 0)
	goto v
ak:
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	E = be
	goto al
w:
	if q != 0 {
		goto am
	}
	switch c {
	case 0:
		aq = c
		G = e
		goto E
	case 1:
		goto B
	default:
	}
am:
	goto x
y:
	S = 1
	m.StepsLeft = b - 1
	Fn8601(m, c, 0, S)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == S {
		j = c
		k = e
		l = d
		n = q
		o = h
		p = S
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	an = base.B2i32(F != 2)
	if F != 2 {
		i = F
		aD = an
		goto J
	}
	ao = F
	ap = an
	goto D
F:
	bm = m.G0
	ar = 16
	T = bm - ar
	m.G0 = T
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = as
	bn = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bo = Fn8588(m, bn)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + ar
	at = base.B2i32(bo != 0)
	if at != 0 {
		U = at
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	aG = G
	Y = 0
	goto U
H:
	au = 0
	bq = m.G1
	if bq == 2 {
		goto an
	}
	av = au
ao:
	bx = m.G1
	if bx == 2 {
		goto ap
	}
	aw = au
aq:
	bE = m.G1
	if bE == 0 {
		goto ar
	}
	H = av
as:
	bG = m.G1
	ax = 0
	if base.B2i32(bG == ax)|base.B2i32(aw == ax) != 0 {
		goto at
	}
	az = H
au:
	bJ = m.G1
	if bJ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		j = U
		k = G
		l = d
		n = q
		o = h
		p = 2
		goto a
	}
	aC = aB
	goto I
an:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	av = bw
	goto ao
aw:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ay
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aA
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = H
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aA
	aB = 0
	goto d
ap:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aw = bD
	goto aq
ar:
	bF = *(*int32)(unsafe.Add(a, _consts[31]))
	H = bF
	goto as
at:
	ay = 0
	m.StepsLeft = b - 1
	bH = Fn6416(m, H, ay)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto aw
	}
	az = bH
	goto au
av:
	aB = az
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	I = base.B2i32(i == 0)
	goto L
M:
	if I != 0 {
		X = I
		goto c
	}
	V = i & 3
	if V != 0 {
		X = V
		goto c
	}
	W = V
	goto N
O:
	m.StepsLeft = b - 1
	Fn4467(m, f, i)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		j = i
		k = W
		l = d
		n = q
		o = h
		p = 3
		goto a
	}
	goto P
Q:
	aF = i
	goto T
R:
	aE = 1105
	goto S
V:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(J)+524)) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+480)) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(J)+472)) = Y
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	K = Z
	L = b1
	goto W
X:
	m.StepsLeft = b - 1
	Fn1556(m, L, K)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		j = K
		k = L
		l = d
		n = q
		o = h
		p = 4
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b
	return f
aa:
	m.StepsLeft = b - 1
	Fn4020(m, f, 16873807)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		j = x
		k = y
		l = z
		n = A
		o = B
		p = 5
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	b9 = m.G1
	if b9 == 2 {
		goto ax
	}
	N = 16839278
ay:
	cg = m.G1
	if cg == 2 {
		goto az
	}
	af = 0
aA:
	cn = m.G1
	aH = 0
	if base.B2i32(cn == aH)|base.B2i32(af == aH) != 0 {
		goto aB
	}
	O = N
aC:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(af == 1) != 0 {
		goto aD
	}
	aJ = O
aE:
	ct = m.G1
	if ct == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cE = m.G1
	if cE == 1 {
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = 6
		goto a
	}
	ag = aN
	goto af
ax:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	N = cf
	goto ay
f:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aL
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aM
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aK
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aM
	aN = 0
	goto e
az:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	af = cm
	goto aA
aB:
	m.StepsLeft = b - 1
	co = Fn7547(m, N)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		aK = N
		aL = 0
		goto f
	}
	O = co
	goto aC
aD:
	m.StepsLeft = b - 1
	cr = Fn8435(m, O)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cs = m.G1
	if cs == aI {
		aK = O
		aL = aI
		goto f
	}
	aJ = cr
	goto aE
aF:
	aN = aJ
	goto e
ag:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16873695, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		j = ag
		k = ab
		l = ac
		n = ad
		o = ae
		p = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1619(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bW, bX, bY, bZ, b0, aN, b1, b2, c, aO, b3, b4, b5, b6, b7 int32
	var b8, b9, e, ca, cb, K, cc, aP, cd, ce, cf, L, cg, aQ, ch, ci int32
	var cj, N, ck, cl, cm, cn, O, co, r, cp, cq, cr, cs, ct, s, cu int32
	var cv, cw, cx, cy, f, ag, ah, ai, aj, cz, cA, cB, cC, cD, cE, cF int32
	var ak, cG, cH, aR, cI, cJ, aS, P, aT, aU, aV, t, Q, cK, aW, cL int32
	var cM, aX, cN, R, cO, aY, cP, cQ, aZ, a0, a1, a2, a3, cR, cS, cT int32
	var cU, cV, cW, u, cX, cY, cZ, c0, c1, c2, S, c3, v, c4, c5, c6 int32
	var c7, c8, w, c9, da, db, dc, dd, g, al, am, an, ao, de, df, dg int32
	var dh, di, dj, dk, ap, dl, dm, a4, dn, do, a5, T, a6, a7, a8, x int32
	var U, dp, a9, dq, dr, ba, ds, V, dt, bb, du, dv, bc, bd, be, bf int32
	var bg, dw, dx, dy, dz, dA, dB, y, dC, dD, dE, dF, dG, dH, aq, dI int32
	var dJ, dK, dL, dM, dN, k, dO, dP, dQ, dR, dS, dT, ar, h, as, at int32
	var au, av, dU, dV, dW, dX, dY, dZ, d0, W, d1, d2, bh, z, d3, d4 int32
	var d5, d6, d7, A, d8, d9, ea, eb, ec, i, aw, ax, ay, az, ed, ee int32
	var ef, eg, eh, ei, ej, aA, ek, el, bi, em, en, bj, X, bk, bl, bm int32
	var B, Y, eo, bn, ep, eq, bo, er, Z, es, bp, et, eu, bq, br, bs int32
	var bt, bu, ev, ew, ex, ey, ez, eA, C, eB, eC, eD, eE, eF, bv, bw int32
	var bx, D, by, l, E, bz, eG, bA, eH, eI, bB, eJ, eK, aa, F, eL int32
	var eM, eN, eO, eP, eQ, bC, eR, eS, ab, aB, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, bD, e1, e2, bE, e3, e4, e5, e6, e7, e8, e9, bF, fa, fb int32
	var fc, bG, bH, fd, ac, fe, G, ff, fg, fh, fi, fj, H, fk, fl, fm int32
	var fn, fo, j, aC, aD, aE, aF, fp, fq, fr, fs, ft, fu, fv, aG, fw int32
	var fx, bI, fy, fz, bJ, ad, bK, bL, bM, I, ae, fA, bN, fB, fC, bO int32
	var fD, af, fE, bP, fF, fG, bQ, bR, bS, bT, bU, fH, fI, fJ, fK, fL int32
	var fM, J, fN, fO, fP, fQ, fR, aH, aI, aJ, aK, aL, aM, fS, fT, fU int32
	var fV, fW, fX, n, fY, fZ, f0, f1, o, p, q, f2, f3, f4, f5, f6 int32
	var f7, bV, f8, f9, ga int32
	d = 0
	bW = m.G1
	if bW == 2 {
		goto m
	}
	c = l0
	aO = d
n:
	b3 = m.G1
	if b3 == 2 {
		goto o
	}
	e = d
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	K = aO
r:
	cc = m.G1
	aP = 0
	if base.B2i32(cc == aP)|base.B2i32(e == aP) != 0 {
		goto s
	}
t:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	L = K
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	N = L
z:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	O = N
D:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	S = O
H:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
	aq = c
L:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	c = b1
	aO = b2
	goto n
a:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = q
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = o
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = p
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 8
	m.StepsLeft = b
	return
o:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e = b9
	goto p
q:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = cb
	goto r
s:
	m.StepsLeft = b - 1
	Fn4514(m, K)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		o = c
		p = K
		q = 0
		goto a
	}
	goto t
u:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = cf
	goto v
w:
	m.StepsLeft = b - 1
	Fn4514(m, L)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	ch = m.G1
	if ch == aQ {
		o = c
		p = L
		q = aQ
		goto a
	}
	goto x
y:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = cj
	goto z
A:
	m.StepsLeft = b - 1
	Fn4514(m, N)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = c
		p = N
		q = 2
		goto a
	}
	goto B
C:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = cn
	goto D
E:
	r = 0
	cp = m.G1
	if cp == 2 {
		goto O
	}
	f = O
	ag = r
	ah = r
	ai = r
	aj = r
P:
	cz = m.G1
	if cz == 2 {
		goto Q
	}
	ak = r
R:
	cG = m.G1
	if cG == 0 {
		goto S
	}
T:
	cH = m.G1
	aR = 0
	if base.B2i32(cH == aR)|base.B2i32(ak == aR) != 0 {
		goto U
	}
V:
	cJ = m.G1
	if cJ == 0 {
		goto W
	}
	P = ag
	aT = ai
	aU = aj
X:
	aV = ah
	t = aT
	Q = aU
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = m.G1
	if cK == 0 {
		goto Z
	}
	R = aV
aa:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(ak == 1) != 0 {
		goto ab
	}
ac:
	cQ = m.G1
	if cQ == 0 {
		goto ad
	}
b:
	c0 = m.G1
	if c0 == 1 {
		o = c
		p = O
		q = 3
		goto a
	}
	goto F
O:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = cu
	ag = cy
	ah = cv
	ai = cw
	aj = cx
	goto P
h:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a3
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aZ
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	goto b
Q:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ak = cF
	goto R
S:
	switch f {
	case 0, 2:
		goto b
	default:
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn4514(m, f)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aZ = ag
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = 0
		goto h
	}
	goto V
W:
	aS = 0
	P = f + 12
	aT = aS
	aU = aS
	goto X
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW&8192 == 0 {
		goto ae
	}
	if uint32(int32(uint32(aW)>>15)&127) <= uint32(t) {
		goto b
	}
	aX = P
af:
	cN = *(*int32)(unsafe.Add(a, uint32(aX+Q)))
	R = cN
	goto aa
ae:
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	if cL <= t {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aX = cM
	goto af
ab:
	m.StepsLeft = b - 1
	Fn4514(m, R)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cP = m.G1
	if cP == aY {
		aZ = P
		a0 = R
		a1 = t
		a2 = Q
		a3 = aY
		goto h
	}
	goto ac
ad:
	aV = R
	t = t + 1
	Q = Q + 4
	goto Y
G:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = c2
	goto H
I:
	v = 0
	c4 = m.G1
	if c4 == 2 {
		goto ag
	}
	g = S
	al = v
	am = v
	an = v
	ao = v
ah:
	de = m.G1
	if de == 2 {
		goto ai
	}
	ap = v
aj:
	dl = m.G1
	if dl == 0 {
		goto ak
	}
al:
	dm = m.G1
	a4 = 0
	if base.B2i32(dm == a4)|base.B2i32(ap == a4) != 0 {
		goto am
	}
an:
	do = m.G1
	if do == 0 {
		goto ao
	}
	T = al
	a6 = an
	a7 = ao
ap:
	a8 = am
	x = a6
	U = a7
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = m.G1
	if dp == 0 {
		goto ar
	}
	V = a8
as:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(ap == 1) != 0 {
		goto at
	}
au:
	dv = m.G1
	if dv == 0 {
		goto av
	}
c:
	dF = m.G1
	if dF == 1 {
		o = c
		p = S
		q = 4
		goto a
	}
	goto J
ag:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 20
	c8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	da = *(*int32)(unsafe.Add(a, uint32(w)+4))
	db = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(w)+16))
	g = c9
	al = dd
	am = da
	an = db
	ao = dc
	goto ah
i:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = bg
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bc
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	goto c
ai:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	ap = dk
	goto aj
ak:
	switch g {
	case 0, 2:
		goto c
	default:
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn4514(m, g)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		bc = al
		bd = am
		be = an
		bf = ao
		bg = 0
		goto i
	}
	goto an
ao:
	a5 = 0
	T = g + 12
	a6 = a5
	a7 = a5
	goto ap
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9&8192 == 0 {
		goto aw
	}
	if uint32(int32(uint32(a9)>>15)&127) <= uint32(x) {
		goto c
	}
	ba = T
ax:
	ds = *(*int32)(unsafe.Add(a, uint32(ba+U)))
	V = ds
	goto as
aw:
	dq = *(*int32)(unsafe.Add(a, uint32(T)))
	if dq <= x {
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ba = dr
	goto ax
at:
	m.StepsLeft = b - 1
	Fn4514(m, V)
	a = m.M
	b = m.StepsLeft
	bb = 1
	du = m.G1
	if du == bb {
		bc = T
		bd = V
		be = x
		bf = U
		bg = bb
		goto i
	}
	goto au
av:
	a8 = V
	x = x + 1
	U = U + 4
	goto aq
K:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = dH
	goto L
M:
	dJ = m.G1
	if dJ == 2 {
		goto ay
	}
	ar = 0
	h = aq
	as = d
	at = d
	au = d
	av = d
az:
	dU = m.G1
	if dU == 2 {
		goto aA
	}
	W = d
aB:
	d1 = m.G1
	if d1 == 0 {
		goto aC
	}
aD:
	d2 = m.G1
	bh = 0
	if base.B2i32(d2 == bh)|base.B2i32(W == bh) != 0 {
		goto aE
	}
aF:
	eF = m.G1
	if eF == 0 {
		goto aG
	}
	bw = as
	bx = at
	D = au
aH:
	by = ar
	l = bw
	E = bx
	bz = av
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto aJ
	}
	aa = by
	F = bz
aK:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(W == 1) != 0 {
		goto aL
	}
	ac = aa
aM:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(W == 2) != 0 {
		goto aN
	}
aO:
	fR = m.G1
	if fR == 0 {
		goto aP
	}
d:
	f1 = m.G1
	if f1 == 1 {
		o = aq
		p = S
		q = 5
		goto a
	}
	goto N
ay:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 24
	dN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(k)))
	dP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = dT
	h = dO
	as = dP
	at = dQ
	au = dR
	av = dS
	goto az
g:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = aM
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aL
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 24
	goto d
aA:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	W = d0
	goto aB
aC:
	switch h {
	case 0, 2:
		goto d
	default:
	}
	goto aD
aE:
	z = 0
	d3 = m.G1
	if d3 == 2 {
		goto aQ
	}
	i = h
	aw = z
	ax = z
	ay = z
	az = z
aR:
	ed = m.G1
	if ed == 2 {
		goto aS
	}
	aA = z
aT:
	ek = m.G1
	if ek == 0 {
		goto aU
	}
aV:
	el = m.G1
	bi = 0
	if base.B2i32(el == bi)|base.B2i32(aA == bi) != 0 {
		goto aW
	}
aX:
	en = m.G1
	if en == 0 {
		goto aY
	}
	X = aw
	bk = ay
	bl = az
aZ:
	bm = ax
	B = bk
	Y = bl
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = m.G1
	if eo == 0 {
		goto a1
	}
	Z = bm
a2:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(aA == 1) != 0 {
		goto a3
	}
a4:
	eu = m.G1
	if eu == 0 {
		goto a5
	}
e:
	eE = m.G1
	if eE == 1 {
		aH = ar
		aI = as
		aJ = at
		aK = au
		aL = av
		aM = 0
		goto g
	}
	goto aF
aQ:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 20
	d7 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(A)+16))
	i = d8
	aw = ec
	ax = d9
	ay = ea
	az = eb
	goto aR
j:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bu
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bq
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	goto e
aS:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aA = ej
	goto aT
aU:
	switch i {
	case 0, 2:
		goto e
	default:
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4514(m, i)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		bq = aw
		br = ax
		bs = ay
		bt = az
		bu = 0
		goto j
	}
	goto aX
aY:
	bj = 0
	X = i + 12
	bk = bj
	bl = bj
	goto aZ
a1:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if bn&8192 == 0 {
		goto a6
	}
	if uint32(int32(uint32(bn)>>15)&127) <= uint32(B) {
		goto e
	}
	bo = X
a7:
	er = *(*int32)(unsafe.Add(a, uint32(bo+Y)))
	Z = er
	goto a2
a6:
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if ep <= B {
		goto e
	}
	eq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bo = eq
	goto a7
a3:
	m.StepsLeft = b - 1
	Fn4514(m, Z)
	a = m.M
	b = m.StepsLeft
	bp = 1
	et = m.G1
	if et == bp {
		bq = X
		br = Z
		bs = B
		bt = Y
		bu = bp
		goto j
	}
	goto a4
a5:
	bm = Z
	B = B + 1
	Y = Y + 4
	goto a0
aG:
	bv = 0
	bw = bv
	bx = bv
	D = h + 12
	goto aH
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if bA&8192 == 0 {
		goto a8
	}
	if uint32(int32(uint32(bA)>>15)&127) <= uint32(l) {
		goto d
	}
	bB = D
a9:
	eJ = *(*int32)(unsafe.Add(a, _consts[32]))
	eK = *(*int32)(unsafe.Add(a, uint32(bB+E)))
	aa = eK
	F = eJ
	goto aK
a8:
	eH = *(*int32)(unsafe.Add(a, uint32(D)))
	if eH <= l {
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bB = eI
	goto a9
aL:
	eM = m.G1
	if eM == 2 {
		goto ba
	}
	ab = aa
	aB = F
bb:
	eT = m.G1
	eU = m.G1
	if eU == 2 {
		goto bc
	}
	bD = 0
bd:
	if base.B2i32(eT == 0)|base.B2i32(bD == 0) != 0 {
		goto be
	}
	bE = ab
bf:
	e3 = m.G1
	if e3 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bH = 1
	fd = m.G1
	if fd == bH {
		aH = aa
		aI = l
		aJ = E
		aK = D
		aL = F
		aM = bH
		goto g
	}
	ac = bG
	goto aM
ba:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 8
	eQ = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(bC)))
	eS = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ab = eR
	aB = eS
	goto bb
bh:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ab
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aB
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 8
	bG = 0
	goto k
bc:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bD = e0
	goto bd
be:
	m.StepsLeft = b - 1
	e1 = Fn8485(m, ab, aB, 2)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto bh
	}
	bE = e1
	goto bf
bg:
	bG = bE
	goto k
aN:
	G = 0
	ff = m.G1
	if ff == 2 {
		goto bi
	}
	j = ac
	aC = G
	aD = G
	aE = G
	aF = G
bj:
	fp = m.G1
	if fp == 2 {
		goto bk
	}
	aG = G
bl:
	fw = m.G1
	if fw == 0 {
		goto bm
	}
bn:
	fx = m.G1
	bI = 0
	if base.B2i32(fx == bI)|base.B2i32(aG == bI) != 0 {
		goto bo
	}
bp:
	fz = m.G1
	if fz == 0 {
		goto bq
	}
	ad = aC
	bK = aE
	bL = aF
br:
	bM = aD
	I = bK
	ae = bL
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = m.G1
	if fA == 0 {
		goto bt
	}
	af = bM
bu:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(aG == 1) != 0 {
		goto bv
	}
bw:
	fG = m.G1
	if fG == 0 {
		goto bx
	}
f:
	fQ = m.G1
	if fQ == 1 {
		aH = ac
		aI = l
		aJ = E
		aK = D
		aL = F
		aM = 2
		goto g
	}
	goto aO
bi:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 20
	fj = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(H)))
	fl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(H)+16))
	j = fk
	aC = fo
	aD = fl
	aE = fm
	aF = fn
	goto bj
l:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bU
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(J))) = j
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bQ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 20
	goto f
bk:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	aG = fv
	goto bl
bm:
	switch j {
	case 0, 2:
		goto f
	default:
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn4514(m, j)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		bQ = aC
		bR = aD
		bS = aE
		bT = aF
		bU = 0
		goto l
	}
	goto bp
bq:
	bJ = 0
	ad = j + 12
	bK = bJ
	bL = bJ
	goto br
bt:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if bN&8192 == 0 {
		goto by
	}
	if uint32(int32(uint32(bN)>>15)&127) <= uint32(I) {
		goto f
	}
	bO = ad
bz:
	fD = *(*int32)(unsafe.Add(a, uint32(bO+ae)))
	af = fD
	goto bu
by:
	fB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if fB <= I {
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bO = fC
	goto bz
bv:
	m.StepsLeft = b - 1
	Fn4514(m, af)
	a = m.M
	b = m.StepsLeft
	bP = 1
	fF = m.G1
	if fF == bP {
		bQ = ad
		bR = af
		bS = I
		bT = ae
		bU = bP
		goto l
	}
	goto bw
bx:
	bM = af
	I = I + 1
	ae = ae + 4
	goto bs
aP:
	by = ac
	l = l + 1
	E = E + 4
	bz = F
	goto aI
}
func Fn1752(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aB, aC, aD, aE, aF, i, aG, aH, aI, aJ, aK, aL, c, g, ac int32
	var ad, ae, F, aM, aN, aO, aP, aQ, aR, aS, h, aT, G, H, aU, aV int32
	var aW, I, J, j, aX, K, L, aY, af, N, aZ, a0, x, a1, ag, ah int32
	var a2, ai, O, a3, a4, a5, P, k, d, a6, aj, ak, Q, a7, a8, al int32
	var a9, R, ba, am, bb, bc, y, bd, v, be, bf, z, A, bg, bh, bi int32
	var an, ao, B, bj, bk, ap, S, T, C, bl, U, bm, bn, l, D, e int32
	var bo, aq, ar, V, as, bp, W, X, bq, br, bs, Y, bt, f, Z, bu int32
	var bv, at, au, bw, E, av, aw, bx, by, bz, aa, bA, ab, bB, bC, bD int32
	var ax, w, bE, ay, az, bF, aA, n, bG, bH, bI, o, p, q, r, s int32
	var bJ, bK, bL, bM, bN, bO, t, bP, bQ, bR int32
	u = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	c = l0
	g = l1
	ac = u
	ad = u
	ae = u
	F = u
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	h = u
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	I = ac
	J = ad
	j = ae
k:
	aX = m.G1
	if aX|I == 0 {
		goto l
	}
	L = I
m:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(h == af) != 0 {
		goto n
	}
	x = L
o:
	a1 = m.G1
	if x != 0 {
		goto p
	}
	ag = 1
q:
	if ag == 0 {
		n = x
		goto b
	}
	ah = x
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	P = ah
	k = J
	d = F
t:
	a6 = m.G1
	if a6|P == 0 {
		goto u
	}
	Q = P
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	R = Q
x:
	ba = m.G1
	if ba == 0 {
		ao = c
		B = R
		goto y
	}
	am = R
z:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	z = c
	A = am
B:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	an = A
D:
	ao = z
	B = an
y:
	bj = m.G1
	if bj == 0 {
		goto E
	}
	ap = k
F:
	S = ao
	T = B
	C = ap
c:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	l = S
	D = T
	e = C
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	W = l
	X = D
J:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	Y = X
L:
	bt = m.G1
	if bt == 0 {
		w = Y
		goto d
	}
	f = W
	Z = Y
e:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if at != 0 {
		n = at
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+156))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+168))
	E = au
	av = base.B2i32(uint32(au) <= uint32(bw))
N:
	if av != 0 {
		goto O
	}
	aw = 1
P:
	if aw != 0 {
		goto Q
	}
	ab = E
R:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	ax = ab
T:
	w = ax
d:
	bE = m.G1
	if w != 0 {
		goto U
	}
	ay = 1
V:
	if ay == 0 {
		n = w
		goto b
	}
	az = w
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	aA = az
Y:
	n = aA
b:
	bG = m.G1
	if bG == 0 {
		goto Z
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
	i = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aG
	g = aL
	ac = aH
	ad = aI
	ae = aJ
	F = aK
	goto g
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = s
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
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
	h = aS
	goto i
j:
	if g == 1 {
		goto aa
	}
	G = 0
ab:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(H)+24)))
	aV = G | aU&65503
	*(*uint16)(unsafe.Add(a, uint32(H)+24)) = uint16(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	I = aW
	J = G
	j = H
	goto k
aa:
	G = 32
	goto ab
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K != 0 {
		ah = K
		goto r
	}
	L = K
	goto m
n:
	N = 0
	m.StepsLeft = b - 1
	aZ = Fn1745(m, c, N, N)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		o = c
		p = L
		q = J
		r = F
		s = N
		goto a
	}
	x = aZ
	goto o
p:
	ag = a1
	goto q
s:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+18)))
	if g == a3 {
		goto ac
	}
ad:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	P = a5
	k = ai
	d = O
	goto t
ac:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+19)))
	if a4 == g {
		n = 0
		goto b
	}
	goto ad
u:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ak = base.B2i32(1 < uint32(aj))
	if 1 < uint32(aj) {
		am = ak
		goto z
	}
	Q = ak
	goto v
w:
	m.StepsLeft = b - 1
	a8 = Fn1745(m, c, 2, 0)
	a = m.M
	b = m.StepsLeft
	al = 1
	a9 = m.G1
	if a9 == al {
		o = c
		p = Q
		q = k
		r = d
		s = al
		goto a
	}
	R = a8
	goto x
A:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(bc)+528))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(v)+104))
	if y <= be {
		S = v
		T = y
		C = k
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	if bf == 0 {
		S = v
		T = y
		C = k
		goto c
	}
	z = v
	A = y
	goto B
C:
	m.StepsLeft = b - 1
	bh = Fn1747(m, z, A)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		o = z
		p = A
		q = k
		r = d
		s = 2
		goto a
	}
	an = bh
	goto D
E:
	if B != 0 {
		n = B
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = bk
	goto F
G:
	U = *(*int32)(unsafe.Add(a, uint32(C)+72))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+20))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(U)+28)))
	l = bm
	D = base.B2i32(bn&4 == 0)
	e = U
	goto H
I:
	if D != 0 {
		f = l
		Z = D
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+24))
	V = base.B2i32(uint32(aq) < uint32(ar))
	if uint32(aq) < uint32(ar) {
		f = l
		Z = V
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+104))
	bp = base.B2i32(as == 0)
	if as == 0 {
		az = V
		goto W
	}
	W = bp
	X = V
	goto J
K:
	m.StepsLeft = b - 1
	br = Fn1753(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		o = W
		p = X
		q = e
		r = d
		s = 3
		goto a
	}
	Y = br
	goto L
M:
	E = Z
	av = f
	goto N
O:
	aw = bu
	goto P
Q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
	aa = E
af:
	bA = m.G1
	if bA == 0 {
		w = aa
		goto d
	}
	ab = aa
	goto R
ae:
	m.StepsLeft = b - 1
	by = Fn1754(m, e)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		o = f
		p = E
		q = e
		r = d
		s = 4
		goto a
	}
	aa = by
	goto af
S:
	m.StepsLeft = b - 1
	bC = Fn1755(m, e)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		o = f
		p = ab
		q = e
		r = d
		s = 5
		goto a
	}
	ax = bC
	goto T
U:
	ay = bE
	goto V
X:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(g)
	aA = 0
	goto Y
Z:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+24)))
	bI = bH & 65503
	*(*uint16)(unsafe.Add(a, uint32(j)+24)) = uint16(bI)
	m.StepsLeft = b
	return n
}
func Fn1779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aQ, aR, aS, aT, aU, n, aV, aW, aX, aY, aZ, a0, k, C, X int32
	var ah, ai, aj, a1, a2, a3, a4, a5, a6, a7, e, a8, a9, ak, al, am int32
	var d, q, r, ba, D, bb, E, F, bc, an, G, bd, be, bf, bg, bh int32
	var H, bi, bj, bk, bl, ao, s, Y, ap, bm, bn, bo, bp, bq, br, bs int32
	var I, c, aq, bt, J, bu, ar, bv, bw, t, bx, by, as, bz, Z, bA int32
	var at, bB, bC, u, bD, au, bE, av, bF, bG, bH, bI, aw, bJ, bK, bL int32
	var aa, bM, bN, K, bO, ax, bP, ab, ac, bQ, bR, bS, bT, bU, bV, L int32
	var bW, bX, bY, N, bZ, v, b0, ay, az, O, P, ad, b1, b2, aA, b3 int32
	var aB, ae, w, x, b4, b5, Q, b6, b7, R, b8, b9, ca, aC, cb, aD int32
	var cc, S, y, z, cd, aE, ce, cf, T, cg, af, f, ch, ci, cj, aF int32
	var aG, aH, aI, aJ, aK, ck, cl, aL, aM, cm, l, o, A, cn, co, cp int32
	var cq, cr, cs, ag, U, V, ct, cu, cv, W, cw, cx, cy, aN, aO, aP int32
	var cz, cA, cB, g, h, i, j, cC, cD, cE, cF, cG, cH, p, cI, cJ int32
	var cK int32
	var cL int64
	B = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	k = l0
	C = l1
	X = l2
	ah = B
	ai = B
	aj = B
h:
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	e = B
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	d = ah
	q = ai
	r = aj
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	E = C
	F = X
n:
	bc = m.G1
	an = 0
	if base.B2i32(bc == an)|base.B2i32(e == an) != 0 {
		goto o
	}
	v = E
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	az = q
r:
	O = v
	P = F
	ad = az
s:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	aB = O
u:
	ae = aB
	w = P
	x = ad
e:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
	Q = ae
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	R = Q
y:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	aC = R
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	S = aC
	y = w
	z = x
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	T = S
E:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	l = T
	o = y
	A = z
G:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
K:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
M:
	ag = l
	U = o
	V = A
f:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	W = ag
O:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	cy = m.G1
	if cy == 0 {
		goto R
	}
S:
	aN = W
	aO = U
	aP = V
T:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
V:
	cB = m.G1
	if cB == 0 {
		goto W
	}
X:
	m.StepsLeft = b
	return
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k = aV
	C = a0
	X = aW
	ah = aX
	ai = aY
	aj = aZ
	goto h
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = j
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = r
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	m.StepsLeft = b
	return
i:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	e = a7
	goto j
k:
	a9 = m.G0
	ak = a9 - 16
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = am
	d = al
	q = am
	r = ak
	goto l
m:
	if C != 0 {
		O = C
		P = X
		ad = q
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = base.B2i32(D == 0)
	if D == 0 {
		ae = D
		w = bb
		x = q
		goto e
	}
	E = D
	F = 0
	goto n
o:
	G = 0
	bd = m.G1
	if bd == 2 {
		goto Y
	}
	ao = E
	s = G
	Y = G
	ap = G
Z:
	bm = m.G1
	if bm == 2 {
		goto aa
	}
	I = G
ab:
	c = ao
	aq = ap
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = m.G1
	if bt != 0 {
		goto ad
	}
	J = base.B2i32(c == Y)
ae:
	bu = m.G1
	if bu == 0 {
		goto af
	}
	t = J
ag:
	bx = m.G1
	if bx == 0 {
		goto ah
	}
	Z = t
ai:
	bA = m.G1
	at = 0
	if base.B2i32(bA == at)|base.B2i32(I == at) != 0 {
		goto aj
	}
	u = Z
ak:
	bD = m.G1
	if u != 0 {
		goto al
	}
	au = 1
am:
	if au != 0 {
		goto an
	}
ao:
	bJ = m.G1
	if bJ == 0 {
		goto ap
	}
	aa = u
aq:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(I == 2) != 0 {
		goto ar
	}
as:
	K = aa
c:
	bO = m.G1
	if bO == 0 {
		goto at
	}
au:
	bP = m.G1
	if bP == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bZ = m.G1
	if bZ == 1 {
		g = E
		h = F
		i = q
		j = 0
		goto a
	}
	v = N
	goto p
Y:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ao = bi
	s = bl
	Y = bj
	ap = bk
	goto Z
d:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ac
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ab
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	N = 0
	goto b
aa:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	I = bs
	goto ab
ad:
	J = aq
	goto ae
af:
	if J != 0 {
		K = J
		goto c
	}
	if s != 0 {
		goto aw
	}
ax:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = bw
	goto ag
aw:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bv = base.B2i32(ar != s)
	if ar != s {
		K = bv
		goto c
	}
	goto ax
ah:
	switch t {
	case 0, 2:
	default:
		aa = t
		goto aq
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if by&64 != 0 {
		goto ay
	}
	as = base.B2i32(t != 2)
	if as == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
aA:
	Z = as
	goto ai
ay:
	N = 2835
	goto b
az:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bz)
	goto aA
aj:
	m.StepsLeft = b - 1
	bB = Fn2010(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ab = Z
		ac = 0
		goto d
	}
	u = bB
	goto ak
al:
	au = bD
	goto am
an:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(I == 1) != 0 {
		goto aB
	}
aC:
	bG = m.G1
	if bG == 0 {
		goto aD
	}
	goto ao
aB:
	m.StepsLeft = b - 1
	Fn2011(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bF = m.G1
	if bF == av {
		ab = u
		ac = av
		goto d
	}
	goto aC
aD:
	bH = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = bI & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aw)
	K = aw
	goto c
ap:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bL = bK & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bL)
	N = u
	goto b
ar:
	m.StepsLeft = b - 1
	Fn2011(m, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		ab = aa
		ac = 2
		goto d
	}
	goto as
at:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ax != 0 {
		c = ax
		aq = K
		goto ac
	}
	goto au
av:
	N = 0
	goto b
q:
	ay = base.B2i32(v == 0)
	if v == 0 {
		ae = v
		w = F
		x = ay
		goto e
	}
	az = ay
	goto r
t:
	m.StepsLeft = b - 1
	b2 = Fn1780(m, k, O, P)
	a = m.M
	b = m.StepsLeft
	aA = 1
	b3 = m.G1
	if b3 == aA {
		g = O
		h = P
		i = ad
		j = aA
		goto a
	}
	aB = b2
	goto u
v:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	Q = base.B2i32(b5 != 2)
	goto w
x:
	if Q != 0 {
		aN = Q
		aO = w
		aP = x
		goto T
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	R = b7
	goto y
z:
	m.StepsLeft = b - 1
	b9 = Fn1777(m, R)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		g = R
		h = w
		i = x
		j = 2
		goto a
	}
	aC = b9
	goto A
B:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	cc = *(*int32)(unsafe.Add(a, uint32(aD)+220))
	S = aD
	y = r + 12
	z = cc
	goto C
D:
	aE = 1
	m.StepsLeft = b - 1
	ce = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, aE, y, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == aE {
		g = S
		h = y
		i = z
		j = 3
		goto a
	}
	T = ce
	goto E
F:
	if T != 0 {
		ag = T
		U = y
		V = z
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ch == 1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = d
	cj = 100
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aF
	aG = aF
aF:
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	aI = 16711935
	aJ = base.I32_rotr(aH&aI, int32(8))
	aK = aJ | base.I32_rotr(aH, int32(24))&aI
	if aK != 0 {
		goto aG
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+28))
	aL = cl
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+72))
	cm = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	l = cm
	o = aM
	A = aJ
	goto G
aE:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aG = ci
	goto aF
aG:
	aL = aK
	goto aH
H:
	m.StepsLeft = b - 1
	Fn1719(m, o)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = l
		h = o
		i = A
		j = 4
		goto a
	}
	goto I
J:
	cq = *(*int32)(unsafe.Add(a, uint32(l)+228))
	cL = *(*int64)(unsafe.Add(a, uint32(cq)+16))
	if cL != 0 {
		ag = l
		U = o
		V = A
		goto f
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn1781(m, l)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		g = l
		h = o
		i = A
		j = 5
		goto a
	}
	goto M
N:
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(d)+64))
	W = cv
	goto O
P:
	m.StepsLeft = b - 1
	Fn1773(m, W)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		g = W
		h = U
		i = V
		j = 6
		goto a
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	goto S
U:
	m.StepsLeft = b - 1
	Fn1774(m, k)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		g = aN
		h = aO
		i = aP
		j = 7
		goto a
	}
	goto V
W:
	m.G0 = r + 16
	goto X
}
func Fn1847(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, aA, aB, aC, aD, aE, i, aF, aG, aH, aI, aJ, o, X, Y, L int32
	var Z, aK, aL, aM, aN, aO, aP, aQ, p, aR, aa, ab, t, b, u, aS int32
	var v, aT, aU, aV, aW, N, aX, O, aY, w, P, Q, aZ, ac, ad, a0 int32
	var a1, R, ae, af, q, a2, ag, h, ah, x, a3, a4, r, a5, ai, a6 int32
	var a7, aj, a8, S, a9, e, ba, ak, bb, bc, al, am, bd, an, y, T int32
	var be, bf, bg, ao, z, ap, bh, A, aq, ar, as, d, g, U, bi, at int32
	var bj, bk, au, bl, bm, j, B, s, bn, bo, V, bp, bq, br, av, C int32
	var D, bs, bt, aw, k, bu, E, F, G, H, I, bv, bw, bx, by, bz int32
	var bA, l, bB, bC, bD int32
	var bE, ax, ay, W, bF, J, f, az, K int64
	n = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	o = l0
	X = n
	Y = n
	L = n
	Z = n
	ax = 0
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	p = n
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	t = X
	b = Y
	u = Z
	J = ax
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	w = o
	P = t
	Q = L
n:
	aZ = m.G1
	ac = 0
	if base.B2i32(aZ == ac)|base.B2i32(p == ac) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	h = w
	ah = P
	x = Q
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	r = ah
	f = J
t:
	a5 = m.G1
	if r != 0 {
		goto u
	}
	ai = 1
v:
	if ai != 0 {
		goto w
	}
	e = r
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	T = x
z:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
	ao = e
B:
	z = ao
	ap = T
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	ar = b
	as = ap
E:
	d = z
	g = ar
	U = as
e:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	j = d
	B = g
	s = U
c:
	bn = m.G1
	if bn == 0 {
		goto G
	}
	V = B
H:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
	av = s
J:
	C = j
	D = av
f:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	aw = C
L:
	k = aw
a:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int64)(unsafe.Add(a, uint32(i)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	o = aF
	X = aJ
	Y = aG
	L = aH
	Z = aI
	ax = bE
	goto h
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = I
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = u
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
	m.StepsLeft = c
	return 0
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	p = aQ
	goto j
k:
	ay = int64(*(*int32)(unsafe.Add(a, uint32(o)+112)))
	if ay == 0 {
		goto N
	}
	W = ay << 1
O:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	bF = int64(*(*int32)(unsafe.Add(a, uint32(ab)+148)))
	t = base.B2i32(W <= bF)
	b = ab
	u = aa
	J = W
	goto l
N:
	W = 51
	goto O
m:
	if t != 0 {
		h = o
		ah = t
		x = L
		goto r
	}
	v = 7
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if aT != 0 {
		k = v
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if aU != 0 {
		k = v
		goto a
	}
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < aW {
		goto P
	}
Q:
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(N)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aX + 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aY = base.B2i32(O == N)
	if O == N {
		k = v
		goto a
	}
	w = O
	P = v
	Q = aY
	goto n
P:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto Q
o:
	ad = 0
	m.StepsLeft = c - 1
	Fn1725(m, w, 16779118, ad)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		E = w
		F = P
		G = b
		H = Q
		K = J
		I = ad
		goto b
	}
	goto p
q:
	R = 7
	ae = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = R
	af = *(*int32)(unsafe.Add(a, uint32(ae)+164))
	if af == 0 {
		k = R
		goto a
	}
	q = af
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 7
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = a2 + 1
	ag = *(*int32)(unsafe.Add(a, uint32(q)+164))
	if ag != 0 {
		q = ag
		goto R
	}
	k = R
	goto a
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+104))
	r = a4
	f = J * 20
	goto t
u:
	ai = a5
	goto v
w:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(p == 1) != 0 {
		goto S
	}
	S = r
T:
	a9 = m.G1
	if a9 == 0 {
		z = S
		ap = x
		goto C
	}
	e = S
	goto x
S:
	m.StepsLeft = c - 1
	a7 = Fn1684(m, b, f)
	a = m.M
	c = m.StepsLeft
	aj = 1
	a8 = m.G1
	if a8 == aj {
		E = h
		F = r
		G = b
		H = x
		K = f
		I = aj
		goto b
	}
	S = a7
	goto T
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+380))
	bb = base.B2i32(uint32(ak) <= uint32(e))
	if uint32(ak) <= uint32(e) {
		y = bb
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bc) <= uint32(e) {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+376))
	bd = base.B2i32(uint32(e) < uint32(am))
	if uint32(e) < uint32(am) {
		y = bd
		goto d
	}
	az = int64(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	an = base.B2i32(uint64(f) <= uint64(az))
	if uint64(f) <= uint64(az) {
		d = e
		g = b
		U = an
		goto e
	}
	y = an
d:
	T = y
	goto z
U:
	al = base.B2i32(129 <= uint64(f))
	if 129 <= uint64(f) {
		y = al
		goto d
	}
	d = e
	g = b
	U = al
	goto e
A:
	m.StepsLeft = c - 1
	bf = Fn1685(m, b, e, f)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		E = h
		F = e
		G = b
		H = T
		K = f
		I = 2
		goto b
	}
	ao = bf
	goto B
D:
	if z == 0 {
		goto V
	}
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	aq = base.B2i32(A == 0)
	if A == 0 {
		j = z
		B = A
		s = aq
		goto c
	}
	ar = A
	as = aq
	goto E
V:
	m.StepsLeft = c
	return 7
F:
	at = *(*int32)(unsafe.Add(a, uint32(g)+384))
	bj = base.B2i32(uint32(at) <= uint32(d))
	if uint32(at) <= uint32(d) {
		j = d
		B = g
		s = bj
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(bk) <= uint32(d) {
		C = d
		D = 128
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+376))
	bl = base.B2i32(uint32(d) < uint32(au))
	if uint32(d) < uint32(au) {
		j = d
		B = g
		s = bl
		goto c
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(g)+334)))
	C = d
	D = bm
	goto f
G:
	bo = *(*int32)(unsafe.Add(a, _consts[33]))
	V = bo
	goto H
I:
	m.StepsLeft = c - 1
	bq = m.T0[V].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		E = h
		F = j
		G = V
		H = s
		K = f
		I = 3
		goto b
	}
	av = bq
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = C
	bt = base.I32_div_u_s(D, int32(20))
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = bt
	aw = 0
	goto L
M:
	m.StepsLeft = c
	return k
}
func Fn1983(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, c, P, q, G int32
	var r, aF, aG, aH, aI, aJ, aK, aL, l, aM, H, aN, s, aO, Q, t int32
	var I, aP, R, S, T, e, u, aQ, aR, aS, d, v, aT, aU, w, aV int32
	var U, aW, aX, J, aY, aZ, V, a0, a1, W, X, Y, Z, x, a2, a3 int32
	var n, a4, aa, a5, a6, ab, ac, ad, ae, af, a7, ag, ah, ai, aj, ak int32
	var a8, al, o, am, an, K, p, a9, ao, g, ap, aq, ba, bb, bc, h int32
	var y, bd, be, z, bf, bg, bh, L, bi, bj, bk, bl, bm, ar, as, at int32
	var bn, bo, A, bp, bq, br, bs, N, bt, bu, B, C, D, E, F, bv int32
	var bw, bx, by, bz, bA, i, bB, bC, bD int32
	var bE, j, bF, au, O int64
	_, _, _, _ = aZ, a0, bj, bl
	k = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	c = l0
	j = l1
	P = k
	q = k
	G = k
	r = k
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	l = k
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	H = P
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	s = H
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	t = s
	I = G
m:
	aP = m.G1
	if t != 0 {
		goto n
	}
	R = 1
o:
	if R != 0 {
		goto p
	}
	ac = t
	ad = q
	ae = I
	af = r
q:
	a7 = m.G1
	if a7 == 0 {
		goto r
	}
	ah = ac
	ai = ad
	aj = ae
	ak = af
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	an = ah
	K = ai
	p = aj
u:
	a9 = m.G1
	if K != 0 {
		goto v
	}
	ao = 1
w:
	if ao != 0 {
		goto x
	}
y:
	bs = m.G1
	if bs == 0 {
		goto z
	}
A:
	N = p
b:
	bt = m.G1
	if bt == 0 {
		goto B
	}
c:
	bu = m.G1
	if bu == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bE = *(*int64)(unsafe.Add(a, uint32(f)+4))
	c = aA
	j = bE
	P = aB
	q = aC
	G = aD
	r = aE
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = F
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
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
	l = aL
	goto g
h:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	H = base.B2i32(bF <= j)
	goto i
j:
	if H != 0 {
		goto c
	}
	s = base.B2i32(j != 0)
	goto k
l:
	if s != 0 {
		ah = s
		ai = q
		aj = G
		ak = r
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = base.B2i32(Q == 0)
	I = Q
	goto m
n:
	R = aP
	goto o
p:
	S = t
	T = q
	e = I
	u = r
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = m.G1
	if aQ == 0 {
		goto E
	}
	d = S
	v = T
F:
	aT = m.G1
	if aT == 0 {
		goto G
	}
	w = v
H:
	aV = m.G1
	U = 0
	if base.B2i32(aV == U)|base.B2i32(l == U) != 0 {
		goto I
	}
	J = w
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
	X = J
	Y = u
L:
	Z = X
	x = Y
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
	n = Z
O:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(l == 1) != 0 {
		goto P
	}
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	ab = e
S:
	ac = d
	ad = n
	ae = ab
	af = x
	goto q
E:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, _consts[34]))
	d = aR
	v = base.B2i32(aS == 0)
	goto F
G:
	if v != 0 {
		Z = v
		x = u
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, _consts[33]))
	w = aU
	goto H
I:
	m.StepsLeft = b - 1
	aW = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		B = d
		C = w
		D = e
		E = u
		F = 0
		goto a
	}
	J = aW
	goto J
K:
	aZ = 18699368
	V = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = V - J
	a0 = 18699404
	a1 = *(*int32)(unsafe.Add(a, _consts[36]))
	W = a1 - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = W
	X = W
	Y = V
	goto L
N:
	a3 = *(*int32)(unsafe.Add(a, _consts[37]))
	n = a3
	goto O
P:
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a5 = m.G1
	if a5 == aa {
		B = d
		C = n
		D = e
		E = x
		F = aa
		goto a
	}
	goto Q
R:
	if d != 0 {
		S = d
		T = n
		e = d
		u = x
		goto D
	}
	ab = d
	goto S
r:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	N = ag
	goto b
t:
	au = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
	al = c + 12
	O = au
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(al)))
	if o != 0 {
		goto U
	}
V:
	if o == 0 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	an = am
	K = base.B2i32(am == 0)
	p = o
	goto u
U:
	if O < j {
		al = o
		O = O + au
		goto T
	}
	goto V
W:
	N = 0
	goto b
v:
	ao = a9
	goto w
x:
	g = an
	ap = K
	aq = ak
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = m.G1
	if ba == 0 {
		goto Y
	}
	h = ap
	y = aq
Z:
	bd = m.G1
	if bd == 0 {
		goto aa
	}
	z = y
ab:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 2) != 0 {
		goto ac
	}
	L = z
ad:
	bi = m.G1
	if bi == 0 {
		goto ae
	}
	as = L
af:
	at = as
ag:
	bn = m.G1
	if bn == 0 {
		goto ah
	}
	A = at
ai:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 3) != 0 {
		goto aj
	}
ak:
	br = m.G1
	if br == 0 {
		goto al
	}
am:
	goto y
Y:
	bb = *(*int32)(unsafe.Add(a, _consts[34]))
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	h = bc
	y = base.B2i32(bb == 0)
	goto Z
aa:
	if y != 0 {
		at = y
		goto ag
	}
	be = *(*int32)(unsafe.Add(a, _consts[33]))
	z = be
	goto ab
ac:
	m.StepsLeft = b - 1
	bg = m.T0[z].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		B = g
		C = h
		D = p
		E = z
		F = 2
		goto a
	}
	L = bg
	goto ad
ae:
	bj = 18699368
	bk = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = bk - L
	bl = 18699404
	bm = *(*int32)(unsafe.Add(a, _consts[36]))
	ar = bm - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = ar
	as = ar
	goto af
ah:
	bo = *(*int32)(unsafe.Add(a, _consts[37]))
	A = bo
	goto ai
aj:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		B = g
		C = h
		D = p
		E = A
		F = 3
		goto a
	}
	goto ak
al:
	if h != 0 {
		g = h
		ap = h
		aq = A
		goto X
	}
	goto am
z:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	goto c
C:
	m.StepsLeft = b
	return 0
}
func Fn2021(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, S, T, U, V, W, o, X, Y, Z, aa, b, e, p, E, ab int32
	var ac, ad, ae, af, ag, ah, h, ai, aj, q, ak, z, i, d, al, am int32
	var an, ao, ap, aq, F, G, r, ar, H, as, at, A, au, av, s, aw int32
	var ax, t, ay, az, I, aA, B, aB, aC, aD, aE, aF, J, K, L, aG int32
	var aH, u, aI, aJ, g, f, aK, aL, aM, aN, aO, aP, aQ, aR, N, O int32
	var aS, aT, aU, aV, aW, v, aX, aY, w, aZ, a0, a1, C, a2, a3, a4 int32
	var a5, a6, P, Q, R, a7, a8, D, a9, ba, j, k, l, n, bb, bc int32
	var bd, be, bf, bg, x, bh, bi, bj int32
	_, _, _, _ = aC, aE, a3, a5
	y = 0
	S = m.G1
	if S == 2 {
		goto f
	}
	b = l0
	e = l1
	p = y
	E = y
g:
	ab = m.G1
	if ab == 2 {
		goto h
	}
	h = y
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	q = E
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	i = p
	d = q
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	r = i
o:
	ar = m.G1
	H = 0
	if base.B2i32(ar == H)|base.B2i32(h == H) != 0 {
		goto p
	}
q:
	at = m.G1
	if at == 0 {
		g = r
		f = d
		goto b
	}
	A = r
c:
	au = m.G1
	if au == 0 {
		goto r
	}
	s = A
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	t = s
u:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	B = t
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	K = B
y:
	L = K
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	u = L
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	g = u
	f = d
b:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aM) <= uint32(e) {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aN) <= uint32(e) {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if uint32(e) < uint32(aP) {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
	m.StepsLeft = c
	return
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = X
	e = aa
	p = Y
	E = Z
	goto g
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	m.StepsLeft = c
	return
h:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	h = ah
	goto i
j:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	q = base.B2i32(aj == 0)
	goto k
l:
	if q != 0 {
		g = p
		f = q
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if z == 0 {
		g = p
		f = z
		goto b
	}
	i = base.B2i32(b == 0)
	d = z
	goto m
n:
	if i != 0 {
		A = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(am) <= uint32(d) {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(an) <= uint32(d) {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(ap)) {
		aq = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		g = i
		f = d
		goto b
	}
G:
	F = *(*int32)(unsafe.Add(a, uint32(b)+552))
	G = base.B2i32(F == 0)
	if F == 0 {
		A = G
		goto c
	}
	r = G
	goto o
H:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	g = i
	f = d
	goto b
p:
	m.StepsLeft = c - 1
	Fn1663(m, b, d)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		j = b
		k = r
		l = d
		n = 0
		goto a
	}
	goto q
r:
	av = *(*int32)(unsafe.Add(a, _consts[34]))
	s = base.B2i32(av == 0)
	goto s
t:
	if s != 0 {
		L = s
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, _consts[33]))
	t = ax
	goto u
v:
	m.StepsLeft = c - 1
	az = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	I = 1
	aA = m.G1
	if aA == I {
		j = b
		k = t
		l = d
		n = I
		goto a
	}
	B = az
	goto w
x:
	aC = 18699368
	aD = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = aD - B
	aE = 18699404
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	J = aF - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = J
	K = J
	goto y
A:
	aH = *(*int32)(unsafe.Add(a, _consts[37]))
	u = aH
	goto B
C:
	m.StepsLeft = c - 1
	m.T0[u].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		j = b
		k = u
		l = d
		n = 2
		goto a
	}
	goto D
E:
	N = f
I:
	if N != 0 {
		goto J
	}
	O = 1
K:
	if O != 0 {
		goto L
	}
M:
	aV = m.G1
	if aV == 0 {
		goto N
	}
	v = b
O:
	aX = m.G1
	if aX == 0 {
		goto P
	}
	w = v
Q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	C = w
S:
	a2 = m.G1
	if a2 == 0 {
		goto T
	}
	Q = C
U:
	R = Q
V:
	a7 = m.G1
	if a7 == 0 {
		goto W
	}
	D = R
X:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
e:
	m.StepsLeft = c
	return
d:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+552))
	N = base.B2i32(aR == 0)
	goto I
F:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	m.StepsLeft = c
	return
J:
	O = aK
	goto K
L:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 3) != 0 {
		goto Z
	}
aa:
	aU = m.G1
	if aU == 0 {
		goto ab
	}
	goto M
Z:
	m.StepsLeft = c - 1
	Fn1663(m, b, e)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		j = b
		k = g
		l = f
		n = 3
		goto a
	}
	goto aa
ab:
	m.StepsLeft = c
	return
N:
	aW = *(*int32)(unsafe.Add(a, _consts[34]))
	v = base.B2i32(aW == 0)
	goto O
P:
	if v != 0 {
		R = v
		goto V
	}
	aY = *(*int32)(unsafe.Add(a, _consts[33]))
	w = aY
	goto Q
R:
	m.StepsLeft = c - 1
	a0 = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		j = w
		k = g
		l = f
		n = 4
		goto a
	}
	C = a0
	goto S
T:
	a3 = 18699368
	a4 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = a4 - C
	a5 = 18699404
	a6 = *(*int32)(unsafe.Add(a, _consts[36]))
	P = a6 - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = P
	Q = P
	goto U
W:
	a8 = *(*int32)(unsafe.Add(a, _consts[37]))
	D = a8
	goto X
Y:
	m.StepsLeft = c - 1
	m.T0[D].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		j = D
		k = g
		l = f
		n = 5
		goto a
	}
	goto e
	goto e
}
func Fn2185(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ac, ad, ae, af, ag, p, ah, ai, aj, ak, d, y, G, g, al int32
	var am, an, ao, ap, aq, ar, h, as, at, q, au, av, H, r, f, aw int32
	var ax, s, ay, az, t, aA, I, aB, aC, z, aD, aE, J, aF, aG, K int32
	var L, N, O, A, aH, aI, u, aJ, P, aK, Q, R, aL, B, S, T int32
	var U, aM, aN, C, aO, V, D, c, aP, W, e, i, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, v, a2, a3, w, a4, a5, a6, E int32
	var a7, a8, a9, ba, bb, X, Y, Z, bc, bd, F, be, bf, bg, j, k int32
	var l, n, bh, bi, bj, bk, bl, bm, x, bn, bo, bp int32
	var aa, ab int64
	_, _, _, _ = aE, aF, a8, ba
	o = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	d = l0
	y = o
	G = o
	g = o
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	h = o
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	q = G
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	r = y
	f = q
	ab = 0
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	s = r
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	t = s
p:
	aA = m.G1
	I = 0
	if base.B2i32(aA == I)|base.B2i32(h == I) != 0 {
		goto q
	}
	z = t
r:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	L = z
	N = g
t:
	O = L
	A = N
u:
	aH = m.G1
	if aH == 0 {
		goto v
	}
	u = O
w:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
y:
	Q = u
	R = A
z:
	aL = m.G1
	if aL == 0 {
		goto A
	}
B:
	S = Q
	T = f
	U = R
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	C = T
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
	D = S
	c = C
G:
	aP = m.G1
	if aP == 0 {
		goto H
	}
	e = D
	i = U
I:
	aQ = m.G1
	if aQ == 0 {
		goto J
	}
K:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
M:
	aZ = m.G1
	if aZ == 0 {
		goto a
	}
c:
	a0 = m.G1
	if a0 == 0 {
		goto N
	}
	v = e
O:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
	w = v
Q:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	E = w
S:
	a7 = m.G1
	if a7 == 0 {
		goto T
	}
	Y = E
U:
	Z = Y
V:
	bc = m.G1
	if bc == 0 {
		goto W
	}
	F = Z
X:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 4) != 0 {
		goto Y
	}
a:
	bg = m.G1
	if bg == 0 {
		goto Z
	}
d:
	m.StepsLeft = b
	return
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = ah
	y = ak
	G = ai
	g = aj
	goto f
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = n
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	m.StepsLeft = b
	return
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	h = ar
	goto h
i:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	q = base.B2i32(at == 0)
	goto j
k:
	if q != 0 {
		S = y
		T = q
		U = g
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = av - 8
	aa = *(*int64)(unsafe.Add(a, uint32(H)))
	r = base.B2i32(uint64(aa) < 2)
	f = H
	ab = aa
	goto l
m:
	if r != 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[34]))
		s = base.B2i32(ax == 0)
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = ab - 1
	Q = r
	R = g
	goto z
o:
	if s != 0 {
		O = s
		A = g
		goto u
	}
	az = *(*int32)(unsafe.Add(a, _consts[33]))
	t = az
	goto p
q:
	m.StepsLeft = b - 1
	aB = m.T0[t].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		j = t
		k = f
		l = g
		n = 0
		goto b
	}
	z = aB
	goto r
s:
	aE = 18699368
	J = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = J - z
	aF = 18699404
	aG = *(*int32)(unsafe.Add(a, _consts[36]))
	K = aG - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = K
	L = K
	N = J
	goto t
v:
	aI = *(*int32)(unsafe.Add(a, _consts[37]))
	u = aI
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	P = 1
	aK = m.G1
	if aK == P {
		j = u
		k = f
		l = A
		n = P
		goto b
	}
	goto y
A:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	goto B
D:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = base.B2i32(aN == 0)
	goto E
F:
	if C != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	D = base.B2i32(V == 0)
	c = V
	goto G
H:
	if D != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = W
	i = base.B2i32(W == 0)
	goto I
J:
	if i != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(aR) <= uint32(c) {
		goto aa
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(aS) <= uint32(c) {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(c) < uint32(aU)) {
		aV = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = aV
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = c
		goto a
	}
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+552))
	if aW == 0 {
		goto c
	}
	goto K
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = c
	goto a
L:
	m.StepsLeft = b - 1
	Fn1663(m, e, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		j = e
		k = c
		l = i
		n = 2
		goto b
	}
	goto M
N:
	a1 = *(*int32)(unsafe.Add(a, _consts[34]))
	v = base.B2i32(a1 == 0)
	goto O
P:
	if v != 0 {
		Z = v
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[33]))
	w = a3
	goto Q
R:
	m.StepsLeft = b - 1
	a5 = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		j = w
		k = c
		l = i
		n = 3
		goto b
	}
	E = a5
	goto S
T:
	a8 = 18699368
	a9 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = a9 - E
	ba = 18699404
	bb = *(*int32)(unsafe.Add(a, _consts[36]))
	X = bb - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = X
	Y = X
	goto U
W:
	bd = *(*int32)(unsafe.Add(a, _consts[37]))
	F = bd
	goto X
Y:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = F
		k = c
		l = i
		n = 4
		goto b
	}
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto d
}
func Fn2219(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aw, ax, ay, az, aA, v, aB, aC, aD, aE, aF, f, G, S, T int32
	var w, aG, aH, aI, aJ, aK, aL, aM, j, aN, aO, e, aP, aQ, aR, U int32
	var i, H, aS, V, W, aT, aU, X, aV, aW, aX, A, c, aY, B, aZ int32
	var Y, d, h, a0, a1, a2, a3, a4, a5, a6, a7, Z, a8, a9, ba, bb int32
	var C, bc, bd, D, be, bf, bg, I, bh, bi, bj, bk, bl, aa, ab, ac int32
	var bm, bn, E, bo, bp, l, n, bq, br, F, bs, ad, bt, bu, bv, bw int32
	var bx, ae, by, bz, o, J, bA, bB, bC, bD, bE, bF, bG, K, bH, bI int32
	var af, bJ, x, ag, ah, bK, ai, bL, bM, bN, bO, bP, L, bQ, aj, bR int32
	var g, N, bS, bT, bU, bV, ak, bW, al, O, bX, am, bY, bZ, an, ao int32
	var y, b0, ap, aq, ar, as, b1, b2, b3, b4, b5, b6, at, b7, b8, b9 int32
	var ca, cb, P, au, av, cc, cd, ce, Q, R, cf, cg, ch, p, q, r int32
	var s, t, ci, cj, ck, cl, cm, cn, z, co, cp, cq int32
	var k, cr int64
	_, _ = bi, bk
	u = 0
	aw = m.G1
	if aw == 2 {
		goto g
	}
	f = l0
	G = u
	S = u
	T = u
	w = u
h:
	aG = m.G1
	if aG == 2 {
		goto i
	}
	j = u
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	i = S
	H = T
l:
	aS = m.G1
	V = 0
	if base.B2i32(aS == V)|base.B2i32(j == V) != 0 {
		goto m
	}
	X = H
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	A = G
	c = X
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	B = A
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	d = B
	h = w
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
x:
	a9 = m.G1
	if a9 == 0 {
		l = d
		n = h
		goto c
	}
d:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	C = d
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	D = C
B:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	I = D
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	ab = I
F:
	ac = ab
G:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	E = ac
I:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
K:
	l = E
	n = h
c:
	bq = m.G1
	if bq == 0 {
		goto L
	}
	F = f
M:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
O:
	cb = m.G1
	if cb == 0 {
		goto e
	}
	P = F
	au = l
	av = n
P:
	cc = m.G1
	if cc == 0 {
		goto Q
	}
	Q = P
	R = au
R:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
e:
	ch = m.G1
	if ch == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = aB
	G = aF
	S = aC
	T = aD
	w = aE
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = t
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = s
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	j = aM
	goto j
k:
	aO = m.G0
	e = aO + -64
	m.G0 = e
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aP
	cr = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*uint32)(unsafe.Add(a, uint32(e)+20)) = uint32(cr)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	U = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	i = e
	H = U
	goto l
m:
	W = 0
	m.StepsLeft = b - 1
	aT = Fn2183(m, i, W)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		p = f
		q = G
		r = H
		s = w
		t = W
		goto a
	}
	X = aT
	goto n
o:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+35)))
	A = base.B2i32(aX == 0)
	c = aW
	goto p
q:
	if A != 0 {
		P = f
		au = A
		av = w
		goto P
	}
	B = base.B2i32(c == 0)
	goto r
s:
	if B != 0 {
		l = B
		n = w
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d = Y
	h = base.B2i32(Y == 0)
	goto t
u:
	if h != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(a1) <= uint32(c) {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(a2) <= uint32(c) {
		goto W
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(a4)) {
		a5 = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = a5
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		l = d
		n = h
		goto c
	}
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if a6 == 0 {
		goto d
	}
	goto v
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	l = d
	n = h
	goto c
w:
	m.StepsLeft = b - 1
	Fn1663(m, d, c)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a8 = m.G1
	if a8 == Z {
		p = f
		q = d
		r = c
		s = h
		t = Z
		goto a
	}
	goto x
y:
	bb = *(*int32)(unsafe.Add(a, _consts[34]))
	C = base.B2i32(bb == 0)
	goto z
A:
	if C != 0 {
		ac = C
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, _consts[33]))
	D = bd
	goto B
C:
	m.StepsLeft = b - 1
	bf = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		p = f
		q = D
		r = c
		s = h
		t = 2
		goto a
	}
	I = bf
	goto D
E:
	bi = 18699368
	bj = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = bj - I
	bk = 18699404
	bl = *(*int32)(unsafe.Add(a, _consts[36]))
	aa = bl - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = aa
	ab = aa
	goto F
H:
	bn = *(*int32)(unsafe.Add(a, _consts[37]))
	E = bn
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		p = f
		q = E
		r = c
		s = h
		t = 3
		goto a
	}
	goto K
L:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	F = br
	goto M
N:
	ad = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	o = F
	J = ad
Y:
	bA = m.G1
	if bA == 2 {
		goto Z
	}
	K = ad
aa:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto ab
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	x = af
	ag = base.B2i32(bJ&144 == 0)
ac:
	if ag != 0 {
		goto ad
	}
	ah = 1
ae:
	if ah != 0 {
		goto af
	}
ag:
	bO = m.G1
	if bO == 0 {
		goto ah
	}
ai:
	L = x
aj:
	bQ = m.G1
	if bQ == 0 {
		goto ak
	}
	g = o
	N = L
al:
	bS = m.G1
	if bS == 0 {
		goto am
	}
	O = N
an:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(K == 1) != 0 {
		goto ao
	}
ap:
	bZ = m.G1
	if bZ == 0 {
		goto aq
	}
b:
	ca = m.G1
	if ca == 1 {
		p = F
		q = l
		r = c
		s = n
		t = 4
		goto a
	}
	goto O
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	o = by
	J = bz
	goto Y
f:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = as
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	goto b
Z:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	K = bG
	goto aa
ab:
	x = J
	ag = J
	goto ac
ad:
	ah = bH
	goto ae
af:
	bK = m.G1
	ai = 0
	if base.B2i32(bK == ai)|base.B2i32(K == ai) != 0 {
		goto ar
	}
as:
	bM = m.G1
	if bM == 0 {
		goto at
	}
	goto ag
ar:
	m.StepsLeft = b - 1
	Fn1730(m, x)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aq = o
		ar = x
		as = 0
		goto f
	}
	goto as
at:
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	L = bN
	goto aj
ah:
	bP = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bP)
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 7
	aj = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+83)))
	g = aj
	N = bR
	goto al
am:
	if N != 0 {
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if bT != 0 {
		goto b
	}
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if 0 < bV {
		goto au
	}
av:
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(ak)
	bW = *(*int32)(unsafe.Add(a, uint32(g)+328))
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = bW + 1
	al = *(*int32)(unsafe.Add(a, uint32(g)+288))
	if al == ak {
		goto b
	}
	O = al
	goto an
au:
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = 1
	goto av
ao:
	m.StepsLeft = b - 1
	Fn1725(m, O, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	bY = m.G1
	if bY == am {
		aq = g
		ar = O
		as = am
		goto f
	}
	goto ap
aq:
	an = *(*int32)(unsafe.Add(a, uint32(g)+288))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 7
	ao = *(*int32)(unsafe.Add(a, uint32(an)+164))
	if ao == 0 {
		goto b
	}
	y = ao
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 7
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+40))
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = b0 + 1
	ap = *(*int32)(unsafe.Add(a, uint32(y)+164))
	if ap != 0 {
		y = ap
		goto aw
	}
	goto b
Q:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ce
	R = cd
	goto R
S:
	m.StepsLeft = b - 1
	Fn1800(m, Q, c, R, 0, 1149)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		p = Q
		q = R
		r = c
		s = av
		t = 5
		goto a
	}
	goto e
T:
	m.G0 = i - -64
	goto U
}
func Fn2236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bd, be, bf, bg, bh, e, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, j, f, g, N, aC, aD, aE, aF, O, ad, bs, bt, bu, bv, bw int32
	var bx, by, r, bz, bA, aG, bB, aH, s, c, t, h, bC, bD, bE, ae int32
	var bF, bG, bH, bI, bJ, x, P, bK, aI, bL, aJ, aK, bM, bN, bO, bP int32
	var bQ, af, bR, bS, bT, Q, y, ag, bU, bV, bW, bX, bY, bZ, b0, ah int32
	var b1, aL, b2, b3, k, b4, b5, aM, b6, b7, b8, b9, aN, aO, ca, cb int32
	var cc, cd, ce, cf, ai, cg, ch, ci, aj, cj, ak, ck, q, cl, cm, aP int32
	var cn, u, aQ, aR, co, al, cp, cq, cr, cs, ct, z, cu, cv, cw, cx int32
	var l, d, A, aS, cy, cz, cA, cB, cC, cD, cE, R, cF, aT, cG, n int32
	var aU, cH, cI, cJ, cK, cL, aV, cM, cN, v, cO, aW, cP, aX, cQ, cR int32
	var cS, S, aY, cT, cU, cV, am, an, cW, aZ, B, cX, a0, ao, ap, aq int32
	var ar, cY, cZ, c0, c1, c2, c3, C, c4, c5, c6, as, a1, c7, at, c8 int32
	var T, c9, au, a2, a3, o, U, D, da, db, V, dc, W, dd, de, df int32
	var a4, dg, a5, a6, av, a7, X, dh, di, a8, aw, ax, a9, ba, bb, dj int32
	var Y, ay, az, aA, dk, dl, dm, w, Z, aa, E, ab, ac, dn, do, dp int32
	var dq, F, G, H, I, J, K, L, dr, ds, dt, du, dv, dw, i, dx int32
	var dy, dz int32
	var dA, bc, aB int64
	p = 0
	bd = m.G1
	if bd == 2 {
		goto l
	}
	j = l0
	f = l1
	g = l2
	N = l3
	aC = p
	aD = p
	aE = p
	aF = p
	O = p
	ad = p
m:
	bs = m.G1
	if bs == 2 {
		goto n
	}
	r = p
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	s = aC
	c = aD
	t = aE
	h = aF
q:
	bC = m.G1
	if bC == 0 {
		goto r
	}
	x = s
	P = O
s:
	bK = m.G1
	if x != 0 {
		goto t
	}
	aI = 1
u:
	if aI != 0 {
		goto v
	}
	q = x
w:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	u = aP
	aQ = base.B2i32(aP < cn)
y:
	if aQ != 0 {
		goto z
	}
	aR = 1
A:
	if aR != 0 {
		goto B
	}
	T = q
C:
	c9 = m.G1
	if c9 == 0 {
		goto D
	}
	a3 = c
E:
	o = T
	U = a3
	D = u
h:
	da = m.G1
	if da == 0 {
		goto F
	}
	V = f
G:
	dc = m.G1
	if dc == 0 {
		goto H
	}
	W = V
I:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(r == 2) != 0 {
		goto J
	}
K:
	df = m.G1
	if df == 0 {
		goto b
	}
	a4 = W
L:
	dg = m.G1
	if dg == 0 {
		goto M
	}
	Y = a4
	ay = g
	az = U
	aA = h
N:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(r == 3) != 0 {
		goto O
	}
P:
	dm = m.G1
	if dm == 0 {
		goto b
	}
	w = Y
	Z = ay
	aa = o
	E = az
	ab = aA
	ac = D
c:
	dn = m.G1
	if dn|w == 0 {
		goto b
	}
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(r == 4) != 0 {
		goto Q
	}
b:
	dq = m.G1
	if dq == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
l:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 40
	bh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+36))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = bi
	f = br
	g = bj
	N = bk
	aC = bl
	aD = bm
	aE = bn
	aF = bo
	O = bp
	ad = bq
	goto m
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = L
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ad
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 40
	m.StepsLeft = b
	return
n:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	r = by
	goto o
p:
	bA = m.G0
	aG = bA - 16
	m.G0 = aG
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+268))
	s = base.B2i32(aH == 0)
	c = bB
	t = aG
	h = aH
	goto q
r:
	if s != 0 {
		w = f
		Z = g
		aa = s
		E = c
		ab = h
		ac = O
		goto c
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+242)))
	if bD == 1 {
		w = f
		Z = g
		aa = s
		E = c
		ab = h
		ac = O
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	ae = bE << 4
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(ae+bF)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+24)))
	if bI&1 != 0 {
		w = f
		Z = g
		aa = s
		E = c
		ab = h
		ac = ae
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = bJ
	P = ae
	goto s
t:
	aI = bK
	goto u
v:
	bL = m.G1
	aJ = 0
	if base.B2i32(bL == aJ)|base.B2i32(r == aJ) != 0 {
		goto T
	}
	ak = x
U:
	ck = m.G1
	if ck == 0 {
		o = ak
		U = c
		D = P
		goto h
	}
	q = ak
	goto w
T:
	aK = 0
	bM = m.G1
	if bM == 2 {
		goto V
	}
	Q = c
	y = f
	ag = aK
W:
	bU = m.G1
	if bU == 2 {
		goto X
	}
	ah = aK
Y:
	b1 = m.G1
	aL = 0
	if base.B2i32(b1 == aL)|base.B2i32(ah == aL) != 0 {
		goto Z
	}
	k = ag
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
ac:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(ah == 1) != 0 {
		goto ad
	}
ae:
	b7 = m.G1
	if b7 == 0 {
		goto af
	}
ag:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
i:
	b9 = m.G1
	if b9 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cj = m.G1
	if cj == 1 {
		F = f
		G = g
		H = x
		I = c
		J = h
		K = P
		L = 0
		goto a
	}
	ak = aj
	goto U
V:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	bS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Q = bR
	y = bT
	ag = bS
	goto W
j:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aO
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = Q
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aN
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	aj = 0
	goto d
X:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ah = b0
	goto Y
Z:
	m.StepsLeft = b - 1
	b2 = Fn1684(m, Q, 72)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aN = ag
		aO = 0
		goto j
	}
	k = b2
	goto aa
ab:
	if k != 0 {
		goto ag
	}
	if y == 0 {
		goto i
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1664(m, Q, y)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b6 = m.G1
	if b6 == aM {
		aN = k
		aO = aM
		goto j
	}
	goto ae
af:
	aj = k
	goto d
ah:
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	goto i
ai:
	aj = k
	goto d
x:
	u = P
	aQ = ad
	goto y
z:
	aR = cl
	goto A
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(r == 1) != 0 {
		goto aj
	}
	at = q
ak:
	c8 = m.G1
	if c8 == 0 {
		o = at
		U = c
		D = u
		goto h
	}
	T = at
	goto C
aj:
	al = 0
	cp = m.G1
	if cp == 2 {
		goto al
	}
	l = c
	d = q
	A = f
	aS = al
	bc = 0
am:
	cy = m.G1
	if cy == 2 {
		goto an
	}
	R = al
ao:
	cF = m.G1
	if cF == 0 {
		goto ap
	}
	n = aS
	aU = al
aq:
	cH = m.G1
	if cH == 0 {
		goto ar
	}
	aB = bc
as:
	cL = m.G1
	aV = 0
	if base.B2i32(cL == aV)|base.B2i32(R == aV) != 0 {
		goto at
	}
	v = n
au:
	cO = m.G1
	if v != 0 {
		goto av
	}
	aW = 1
aw:
	if aW == 0 {
		B = v
		goto ax
	}
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(R == 1) != 0 {
		goto ay
	}
az:
	cR = m.G1
	cS = m.G1
	if cS != 0 {
		goto aA
	}
	S = base.B2i32(A == 0)
aB:
	if S != 0 {
		goto aC
	}
	aY = 1
aD:
	if aY != 0 {
		goto aE
	}
aF:
	cV = m.G1
	if cV == 0 {
		goto aG
	}
	am = S
	an = v
k:
	cW = m.G1
	if cW != 0 {
		goto aH
	}
	aZ = am
aI:
	B = aZ
ax:
	cX = m.G1
	if cX == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a1 = 1
	c7 = m.G1
	if c7 == a1 {
		F = f
		G = g
		H = q
		I = c
		J = h
		K = u
		L = a1
		goto a
	}
	at = as
	goto ak
al:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 24
	ct = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(z)))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dA = *(*int64)(unsafe.Add(a, uint32(z)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = cu
	d = cx
	A = cv
	aS = cw
	bc = dA
	goto am
f:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ar
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aq
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = aB
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 24
	as = 0
	goto e
an:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	R = cE
	goto ao
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aT << 1
	cG = *(*int32)(unsafe.Add(a, uint32(l)+380))
	n = aT<<5 | 8
	aU = base.B2i32(uint32(cG) <= uint32(d))
	goto aq
ar:
	if aU != 0 {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)+372))
	if uint32(cI) <= uint32(d) {
		goto aK
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+376))
	if uint32(d) < uint32(cJ) {
		goto g
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(l)+334)))
	if uint32(n) <= uint32(cK) {
		am = d
		an = n
		goto k
	}
g:
	aB = base.I64_extend_i32_u(n)
	goto as
aK:
	if 129 <= uint32(n) {
		goto g
	}
	am = d
	an = n
	goto k
at:
	m.StepsLeft = b - 1
	cM = Fn1685(m, l, d, aB)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		ap = d
		aq = n
		ar = 0
		goto f
	}
	v = cM
	goto au
av:
	aW = cO
	goto aw
ay:
	m.StepsLeft = b - 1
	Fn1864(m, l, d)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cQ = m.G1
	if cQ == aX {
		ap = d
		aq = v
		ar = aX
		goto f
	}
	goto az
aA:
	S = d
	goto aB
aC:
	aY = cR
	goto aD
aE:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(R == 2) != 0 {
		goto aL
	}
aM:
	goto aF
aL:
	m.StepsLeft = b - 1
	Fn1664(m, l, A)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ap = S
		aq = v
		ar = 2
		goto f
	}
	goto aM
aG:
	as = 0
	goto e
aH:
	aZ = an
	goto aI
aJ:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
	ao = B + a0<<4
	*(*int32)(unsafe.Add(a, uint32(ao+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ao+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = A
	as = B
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(T))) = u + 1
	au = u<<4 + T
	*(*int32)(unsafe.Add(a, uint32(au+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(au+12))) = 0
	a2 = au + 8
	*(*int32)(unsafe.Add(a, uint32(a2))) = f
	a3 = a2
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	db = *(*int32)(unsafe.Add(a, uint32(j)+192))
	V = base.B2i32(db == 0)
	goto G
H:
	if V != 0 {
		a4 = V
		goto L
	}
	W = j + 188
	goto I
J:
	m.StepsLeft = b - 1
	Fn2246(m, j, o, W)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		F = W
		G = g
		H = o
		I = U
		J = h
		K = D
		L = 2
		goto a
	}
	goto K
M:
	a5 = N - g + 1
	a6 = g
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 1
	a7 = a5 - av
	X = a6 + av
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[38]))))
	if di&av != 0 {
		a5 = a7
		a6 = X
		goto aN
	}
	a8 = a7
	aw = N - 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 1
	a9 = a8 - ax
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bb = aw - ax
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[38]))))
	if dj&ax != 0 {
		a8 = a9
		aw = bb
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = X
	Y = t + 8
	ay = X
	az = bb
	aA = ba
	goto N
O:
	m.StepsLeft = b - 1
	Fn2246(m, j, o, Y)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		F = Y
		G = ay
		H = o
		I = az
		J = aA
		K = D
		L = 3
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1664(m, E, w)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		F = w
		G = Z
		H = aa
		I = E
		J = ab
		K = ac
		L = 4
		goto a
	}
	goto b
R:
	m.G0 = t + 16
	goto S
}
func Fn2301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aC, aD, aE, aF, aG, c, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, g, j, J, K, L, N, O, P, Q, R, S, T, aT int32
	var aU, aV, aW, aX, aY, aZ, v, a0, U, V, W, d, a1, X, Y, w int32
	var Z, aa, ab, x, ac, y, z, A, a2, ad, ae, B, af, h, ag, C int32
	var l, k, D, a3, ah, i, n, a4, a5, a6, ai, aj, ak, o, p, E int32
	var a7, a8, al, a9, ba, bb, q, bc, bd, am, be, an, bf, r, bg, bh int32
	var s, F, ao, bi, ap, aq, bj, bk, ar, as, at, au, av, t, aw, ax int32
	var G, H, bl, I, bm, ay, az, bn, u, bo, aA, aB, bp, bq, br, bs int32
	var bt, bu, e, bv, bw, bx int32
	f = 0
	aC = m.G1
	if aC == 2 {
		goto c
	}
	g = l0
	j = l1
	J = f
	K = f
	L = f
	N = f
	O = f
	P = f
	Q = f
	R = f
	S = f
	T = f
d:
	aT = m.G1
	if aT == 2 {
		goto e
	}
	v = f
f:
	a0 = m.G1
	if a0 == 0 {
		goto g
	}
	W = J
	d = L
h:
	a1 = m.G1
	if a1 == 0 {
		goto i
	}
	ab = W
	x = K
	ac = N
	y = P
	z = Q
	A = S
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	ad = R
	ae = T
l:
	B = ab
	af = x
	h = ac
	ag = O
	C = z
	l = ad
	k = A
	D = ae
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	i = af
	n = ag
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	o = B
	p = n
	E = C
q:
	a7 = m.G1
	if a7 == 0 {
		goto r
	}
s:
	a8 = m.G1
	al = 0
	if base.B2i32(a8 == al)|base.B2i32(v == al) != 0 {
		goto t
	}
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
w:
	bb = m.G1
	if bb != 0 {
		goto x
	}
	q = d + 4
y:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(v == 1) != 0 {
		goto z
	}
	an = q
A:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	ar = an
	as = h
	at = p
	au = E
	av = k
C:
	t = ar
	aw = as
	ax = at
	G = au
	H = av
D:
	bl = m.G1
	if bl == 0 {
		goto E
	}
F:
	ay = G
	az = H
G:
	bn = m.G1
	if bn == 0 {
		goto H
	}
I:
	u = y
a:
	bo = m.G1
	if bo == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 48
	aG = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aH
	j = aS
	J = aI
	K = aK
	L = aJ
	N = aL
	O = aM
	P = aN
	Q = aO
	R = aQ
	S = aP
	T = aR
	goto d
b:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aB
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = D
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 48
	m.StepsLeft = b
	return 0
e:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	v = aZ
	goto f
g:
	U = m.G0
	V = U - 32
	m.G0 = V
	W = U
	d = V
	goto h
i:
	if j != 0 {
		X = *(*int32)(unsafe.Add(a, uint32(g)+24))
		Y = X & -134254609
		*(*int32)(unsafe.Add(a, uint32(g)+24)) = Y
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
		w = 0
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1212
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1213
		Z = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(j)))
		ab = aa
		x = base.B2i32(aa <= w)
		ac = Z
		y = w
		z = Y
		A = X & 134254608
		goto j
	}
	u = 0
	goto a
k:
	if x != 0 {
		ay = z
		az = A
		goto G
	}
	ad = j + 8
	ae = 0
	goto l
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	i = ah
	n = base.B2i32(ah == 0)
	goto o
p:
	if n != 0 {
		t = B
		aw = h
		ax = n
		G = C
		H = k
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+248))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ai = a5 + a6
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+140))
	o = base.B2i32(ai <= ak)
	p = ak
	E = aj
	goto q
r:
	if o != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	goto s
t:
	m.StepsLeft = b - 1
	Fn1725(m, h, 16970054, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		aA = o
		aB = 0
		goto b
	}
	goto u
v:
	u = 1
	goto a
x:
	q = o
	goto y
z:
	m.StepsLeft = b - 1
	bd = Fn1844(m, q, i)
	a = m.M
	b = m.StepsLeft
	am = 1
	be = m.G1
	if be == am {
		aA = q
		aB = am
		goto b
	}
	an = bd
	goto A
B:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+248))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+248)) = bg - bh
	s = *(*int32)(unsafe.Add(a, uint32(g)+24))
	F = s & 134254608
	if F == 0 {
		goto K
	}
	ao = s & -134254609
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ao
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bi | s&32784
	ap = ao
	aq = F | k
L:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if 0 < bj {
		goto M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = bk
	as = r
	at = F
	au = ap
	av = aq
	goto C
K:
	ap = s
	aq = k
	goto L
M:
	u = 1
	goto a
E:
	I = D + 1
	bm = base.B2i32(I < t)
	if I < t {
		B = t
		af = bm
		h = aw
		ag = ax
		C = G
		l = l + 16
		k = H
		D = I
		goto m
	}
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ay | az
	goto I
J:
	m.G0 = d + 32
	m.StepsLeft = b
	return u
}
func Fn2618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bJ, bK, bL, bM, bN, o, bO, bP, bQ, bR, bS, g, aE, W, aF int32
	var X, bT, bU, bV, bW, bX, bY, bZ, l, b0, b1, aG, b2, h, z, A int32
	var b3, aH, b4, aI, Y, b5, b6, b7, b8, b9, B, ca, cb, cc, cd, C int32
	var i, aJ, aK, ce, cf, cg, ch, ci, cj, ck, Z, cl, cm, D, f, cn int32
	var co, E, cp, aL, cq, aM, cr, cs, ct, cu, cv, aN, aa, cw, cx, p int32
	var cy, aO, cz, cA, aP, cB, aQ, cC, cD, aR, cE, aS, aT, ab, cF, cG int32
	var cH, cI, aU, aV, aW, cJ, cK, cL, cM, cN, cO, F, cP, cQ, cR, G int32
	var cS, ac, cT, ad, cU, cV, aX, c, cW, ae, cX, aY, aZ, cY, H, af int32
	var cZ, c0, c1, c2, c3, c4, c5, I, J, c6, c7, a0, c8, n, c9, a1 int32
	var a2, q, da, db, K, dc, a3, dd, de, df, ag, ah, dg, a4, ai, aj int32
	var dh, ak, di, dj, dk, dl, dm, al, dn, do, dp, d, a5, a6, dq, dr int32
	var ds, dt, du, dv, dw, am, dx, a7, j, an, dy, L, dz, dA, dB, a8 int32
	var a9, ba, N, O, dC, bb, bc, dD, dE, ao, dF, bd, dG, dH, dI, dJ int32
	var dK, be, bf, r, ap, dL, dM, dN, dO, dP, dQ, bg, dR, P, dS, dT int32
	var bh, Q, dU, dV, bi, aq, dW, bj, bk, bl, dX, dY, dZ, d0, d1, d2 int32
	var ar, d3, d4, d5, bm, d6, bn, d7, R, bo, d8, d9, as, bp, bq, ea int32
	var eb, ec, S, at, ed, ee, br, bs, ef, au, eg, eh, ei, ej, ek, av int32
	var el, em, en, e, bt, bu, eo, ep, eq, er, es, et, eu, aw, ev, bv int32
	var k, ax, ew, T, ex, ey, ez, bw, bx, by, ay, U, eA, bz, bA, eB int32
	var eC, az, eD, bB, eE, eF, eG, eH, eI, bC, bD, s, aA, eJ, eK, eL int32
	var eM, eN, eO, bE, eP, aB, eQ, eR, bF, aC, eS, eT, eU, bG, bH, bI int32
	var eV, eW, eX, eY, eZ, e0, aD, e1, e2, e3, e4, t, u, v, w, x int32
	var e5, e6, e7, e8, e9, fa, y, fb, fc, fd int32
	var fe, ff, fg, fh, fi int64
	V = 0
	bJ = m.G1
	if bJ == 2 {
		goto p
	}
	g = l0
	aE = l1
	W = l2
	aF = V
	X = V
q:
	bT = m.G1
	if bT == 2 {
		goto r
	}
	l = V
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	h = aE
	z = W
	A = aF
u:
	b3 = m.G1
	if A != 0 {
		goto v
	}
	aH = 1
w:
	if aH != 0 {
		goto x
	}
	ad = z
y:
	cU = m.G1
	if cU == 0 {
		goto z
	}
	aX = ad
A:
	c = aX
B:
	cW = m.G1
	if cW != 0 {
		goto C
	}
	ae = base.B2i32(c == 0)
D:
	cX = m.G1
	if cX == 0 {
		goto E
	}
	H = ae
	af = X
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	I = H
	J = af
H:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 1) != 0 {
		goto I
	}
	n = J
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	q = I
L:
	da = m.G1
	if da == 0 {
		goto M
	}
	K = g
N:
	dc = m.G1
	if K != 0 {
		goto O
	}
	a3 = 1
P:
	if a3 != 0 {
		goto Q
	}
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	ai = K
	aj = q
T:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(l == 3) != 0 {
		goto U
	}
	bn = ai
V:
	d7 = m.G1
	if d7 == 0 {
		goto W
	}
	R = bn
	bo = aj
X:
	d8 = m.G1
	if d8 == 0 {
		goto Y
	}
	as = R
	bp = bo
	bq = n
Z:
	ea = m.G1
	if ea == 0 {
		goto aa
	}
	br = as
	bs = bp
ab:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(l == 4) != 0 {
		goto ac
	}
a:
	m.StepsLeft = b
	return
p:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 20
	bN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = bO
	aE = bS
	W = bP
	aF = bQ
	X = bR
	goto q
b:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = x
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 20
	m.StepsLeft = b
	return
r:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	l = bZ
	goto s
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(aG)+16)))
	h = b1
	z = aG
	A = base.B2i32(b2 < 0)
	goto u
v:
	aH = b3
	goto w
x:
	b4 = m.G1
	aI = 0
	if base.B2i32(b4 == aI)|base.B2i32(l == aI) != 0 {
		goto ad
	}
	ac = z
ae:
	cT = m.G1
	if cT == 0 {
		c = ac
		goto B
	}
	ad = ac
	goto y
ad:
	Y = 0
	b5 = m.G1
	if b5 == 2 {
		goto af
	}
	C = g
	i = 40
	aJ = Y
	aK = Y
ag:
	ce = m.G1
	if ce == 2 {
		goto ah
	}
	Z = Y
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
	D = aJ
	f = aK
ak:
	cn = m.G1
	if cn == 0 {
		goto al
	}
	E = C
am:
	cp = m.G1
	if E != 0 {
		goto an
	}
	aL = 1
ao:
	if aL != 0 {
		goto ap
	}
aq:
	ct = m.G1
	if ct == 0 {
		goto ar
	}
f:
	cv = m.G1
	if cv == 0 {
		goto as
	}
	aa = E
at:
	cw = m.G1
	if cw == 0 {
		goto au
	}
	p = D
av:
	cy = m.G1
	if p != 0 {
		goto aw
	}
	aO = 1
ax:
	if aO != 0 {
		goto ay
	}
	aR = p
az:
	cE = m.G1
	if cE == 0 {
		goto aA
	}
	aT = aR
aB:
	ab = aT
aC:
	cF = m.G1
	if cF == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cS = m.G1
	if cS == 1 {
		t = g
		u = z
		v = A
		w = X
		x = 0
		goto b
	}
	ac = G
	goto ae
af:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = ca
	i = cb
	aJ = cd
	aK = cc
	goto ag
g:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aW
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aV
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	G = 0
	goto c
ah:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	Z = ck
	goto ai
aj:
	cm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(0 < i)
	f = cm
	goto ak
al:
	if D != 0 {
		aa = C
		goto at
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	E = base.B2i32(co&144 == 0)
	goto am
an:
	aL = cp
	goto ao
ap:
	cq = m.G1
	aM = 0
	if base.B2i32(cq == aM)|base.B2i32(Z == aM) != 0 {
		goto aE
	}
aF:
	cs = m.G1
	if cs == 0 {
		goto f
	}
	goto aq
aE:
	m.StepsLeft = b - 1
	Fn1730(m, f)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aU = E
		aV = D
		aW = 0
		goto g
	}
	goto aF
ar:
	cu = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cu)
	goto f
as:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aN
	G = aN
	goto c
au:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+24))
	p = base.B2i32(i <= cx)
	goto av
aw:
	aO = cy
	goto ax
ay:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(Z == 1) != 0 {
		goto aG
	}
	aQ = p
aH:
	cC = m.G1
	if cC == 0 {
		goto aI
	}
	aR = aQ
	goto az
aG:
	m.StepsLeft = b - 1
	cA = Fn1726(m, f, i, 0)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cB = m.G1
	if cB == aP {
		aU = aa
		aV = p
		aW = aP
		goto g
	}
	aQ = cA
	goto aH
aI:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = cD
	goto aC
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aS
	aT = aS
	goto aB
aD:
	cG = 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if ab == 0 {
		goto aJ
	}
	if i != 0 {
		goto aK
	}
aL:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = cI
	goto c
aJ:
	G = 0
	goto c
aK:
	base.MemoryFill(m, ab, int32(0), i)
	goto aL
z:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aX = cV
	goto A
C:
	ae = A
	goto D
E:
	if ae != 0 {
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	fe = int64(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	aZ = base.B2i32(int64(1)<<(uint(fe)%64)&-6148914691236517206 == 0)
	if aZ != 0 {
		H = base.B2i32(aY&65535 == 0)
		af = aZ
		goto F
	}
	if aY&65535 == 0 {
		goto a
	}
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = -1
	m.StepsLeft = b
	return
G:
	if H != 0 {
		as = g
		bp = H
		bq = af
		goto Z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+104))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(c3+c4*20-4)))
	I = c1
	J = c5
	goto H
I:
	m.StepsLeft = b - 1
	c7 = Fn2046(m, c, h, J)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c8 = m.G1
	if c8 == a0 {
		t = g
		u = c
		v = I
		w = J
		x = a0
		goto b
	}
	n = c7
	goto J
K:
	a1 = 0
	if I != 0 {
		goto aM
	}
	a2 = base.B2i32(n <= a1)
aN:
	q = a2
	goto L
aM:
	a2 = base.B2i32(a1 <= n)
	goto aN
M:
	if q != 0 {
		R = g
		bo = q
		goto X
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	K = base.B2i32(db&144 == 0)
	goto N
O:
	a3 = dc
	goto P
Q:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(l == 2) != 0 {
		goto aO
	}
aP:
	goto R
aO:
	m.StepsLeft = b - 1
	Fn1730(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		t = K
		u = c
		v = q
		w = n
		x = 2
		goto b
	}
	goto aP
S:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	ff = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = fg
	ah = ag & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ah)
	if ag&18 == 0 {
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if dg&32 != 0 {
		goto a
	}
	a4 = ah | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a4)
	ai = a4
	aj = ah
	goto T
U:
	ak = 0
	di = m.G1
	if di == 2 {
		goto aQ
	}
	d = c
	a5 = ak
	a6 = ak
aR:
	dq = m.G1
	if dq == 2 {
		goto aS
	}
	am = ak
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
	j = a5
	an = a6
aV:
	dy = m.G1
	if dy == 0 {
		goto aW
	}
	L = an
aX:
	dz = m.G1
	if dz == 0 {
		goto aY
	}
	N = j
	O = L
aZ:
	dC = m.G1
	bb = 0
	if base.B2i32(dC == bb)|base.B2i32(am == bb) != 0 {
		goto a0
	}
	ao = O
a1:
	dF = m.G1
	if dF == 0 {
		goto a2
	}
	bf = N
a3:
	r = bf
	ap = ao
h:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
a5:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(am == 1) != 0 {
		goto a6
	}
	P = r
a7:
	dS = m.G1
	if dS == 0 {
		goto a8
	}
	bh = P
a9:
	Q = bh
i:
	dU = m.G1
	if dU == 0 {
		goto ba
	}
	bi = Q
bb:
	aq = bi
j:
	dW = m.G1
	if dW == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d6 = m.G1
	if d6 == 1 {
		t = ai
		u = c
		v = aj
		w = n
		x = 3
		goto b
	}
	bn = bm
	goto V
aQ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(al)))
	do = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d = dn
	a5 = dp
	a6 = do
	goto aR
l:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bl
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = d
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bk
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	bm = 0
	goto k
aS:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	am = dw
	goto aT
aU:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	j = a7
	an = base.B2i32(a7&18 == 0)
	goto aV
aW:
	if an != 0 {
		Q = j
		goto i
	}
	L = base.B2i32(j&1024 == 0)
	goto aX
aY:
	if L != 0 {
		r = j
		ap = L
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = dA + dB
	if a8 <= 0 {
		goto bd
	}
	ba = a8
be:
	N = 7
	O = ba
	goto aZ
bd:
	a9 = 1
	if j&16 == 0 {
		r = j
		ap = a9
		goto h
	}
	ba = a9
	goto be
a0:
	bc = 1
	m.StepsLeft = b - 1
	dD = Fn1726(m, d, O, bc)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bc {
		bj = N
		bk = O
		bl = 0
		goto l
	}
	ao = dD
	goto a1
a2:
	if ao != 0 {
		aq = N
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd != 0 {
		goto bf
	}
bg:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dI + dJ
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	be = dK & -1537
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(be)
	bf = be
	goto a3
bf:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, dG+dH, int32(0), bd)
	goto bg
a4:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dM != 0 {
		goto bh
	}
bi:
	goto a5
bh:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dN == dO {
		Q = r
		goto i
	}
	goto bi
a6:
	m.StepsLeft = b - 1
	dQ = Fn1799(m, d)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dR = m.G1
	if dR == bg {
		bj = r
		bk = ap
		bl = bg
		goto l
	}
	P = dQ
	goto a7
a8:
	if P != 0 {
		aq = P
		goto j
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	bh = dT
	goto a9
ba:
	dV = Q & 49151
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(dV)
	bi = 0
	goto bb
bc:
	bm = aq
	goto k
W:
	m.StepsLeft = b
	return
Y:
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+25)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = -1
	m.StepsLeft = b
	return
aa:
	eb = *(*int32)(unsafe.Add(a, uint32(as)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ec
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	fh = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fi
	at = S & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(at)
	if S&18 == 0 {
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if ed&32 != 0 {
		goto a
	}
	ee = at | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ee)
	br = S
	bs = at
	goto ab
ac:
	au = 0
	eg = m.G1
	if eg == 2 {
		goto bj
	}
	e = c
	bt = au
	bu = au
bk:
	eo = m.G1
	if eo == 2 {
		goto bl
	}
	aw = au
bm:
	ev = m.G1
	if ev == 0 {
		goto bn
	}
	k = bt
	ax = bu
bo:
	ew = m.G1
	if ew == 0 {
		goto bp
	}
	T = ax
bq:
	ex = m.G1
	if ex == 0 {
		goto br
	}
	ay = k
	U = T
bs:
	eA = m.G1
	bz = 0
	if base.B2i32(eA == bz)|base.B2i32(aw == bz) != 0 {
		goto bt
	}
	az = U
bu:
	eD = m.G1
	if eD == 0 {
		goto bv
	}
	bD = ay
bw:
	s = bD
	aA = az
m:
	eJ = m.G1
	if eJ == 0 {
		goto bx
	}
by:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aw == 1) != 0 {
		goto bz
	}
	aB = s
bA:
	eQ = m.G1
	if eQ == 0 {
		goto bB
	}
	bF = aB
bC:
	aC = bF
n:
	eS = m.G1
	if eS == 0 {
		goto bD
	}
d:
	eU = m.G1
	if eU == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e4 = m.G1
	if e4 == 1 {
		t = br
		u = c
		v = bs
		w = bq
		x = 4
		goto b
	}
	goto a
bj:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(av)))
	em = *(*int32)(unsafe.Add(a, uint32(av)+8))
	en = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e = el
	bt = en
	bu = em
	goto bk
o:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bI
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = e
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bH
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 12
	goto e
bl:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aw = eu
	goto bm
bn:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	k = bv
	ax = base.B2i32(bv&18 == 0)
	goto bo
bp:
	if ax != 0 {
		aC = k
		goto n
	}
	T = base.B2i32(k&1024 == 0)
	goto bq
br:
	if T != 0 {
		s = k
		aA = T
		goto m
	}
	ey = *(*int32)(unsafe.Add(a, uint32(e)))
	ez = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bw = ey + ez
	if bw <= 0 {
		goto bE
	}
	by = bw
bF:
	ay = 7
	U = by
	goto bs
bE:
	bx = 1
	if k&16 == 0 {
		s = k
		aA = bx
		goto m
	}
	by = bx
	goto bF
bt:
	bA = 1
	m.StepsLeft = b - 1
	eB = Fn1726(m, e, U, bA)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bA {
		bG = ay
		bH = U
		bI = 0
		goto o
	}
	az = eB
	goto bu
bv:
	if az != 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB != 0 {
		goto bG
	}
bH:
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	eH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eG + eH
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	bC = eI & -1537
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bC)
	bD = bC
	goto bw
bG:
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryFill(m, eE+eF, int32(0), bB)
	goto bH
bx:
	eK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if eK != 0 {
		goto bI
	}
bJ:
	goto by
bI:
	eL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if eL == eM {
		aC = s
		goto n
	}
	goto bJ
bz:
	m.StepsLeft = b - 1
	eO = Fn1799(m, e)
	a = m.M
	b = m.StepsLeft
	bE = 1
	eP = m.G1
	if eP == bE {
		bG = s
		bH = aA
		bI = bE
		goto o
	}
	aB = eO
	goto bA
bB:
	if aB != 0 {
		goto d
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	bF = eR
	goto bC
bD:
	eT = aC & 49151
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(eT)
	goto d
	goto e
}
func Fn2653(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, a2, a3, a4, a5, a6, i, a7, a8, a9, e, ak, al, ba, bb, bc int32
	var bd, be, bf, bg, j, bh, am, bi, C, D, bj, an, bk, ao, E, bl int32
	var bm, bn, bo, bp, F, bq, br, bs, bt, G, f, ap, aq, bu, bv, bw int32
	var bx, by, bz, bA, Y, bB, bC, H, c, bD, bE, I, bF, ar, bG, as int32
	var bH, bI, bJ, bK, bL, at, Z, bM, bN, q, bO, au, bP, bQ, av, bR int32
	var aw, bS, bT, ax, bU, ay, az, aa, bV, bW, bX, bY, aA, aB, aC, bZ int32
	var b0, b1, b2, b3, b4, J, b5, b6, b7, K, b8, ab, b9, ac, ca, cb int32
	var aD, d, cc, ad, cd, ce, L, cf, cg, k, ch, ci, N, cj, ae, ck int32
	var cl, aE, cm, O, cn, P, co, aF, cp, Q, g, cq, aG, cr, cs, ct int32
	var cu, cv, cw, cx, af, aH, cy, aI, cz, R, h, cA, aJ, cB, cC, cD int32
	var cE, cF, cG, cH, S, ag, aK, cI, cJ, aL, cK, r, aM, aN, cL, aO int32
	var cM, cN, cO, cP, cQ, aP, cR, l, cS, cT, cU, cV, cW, cX, cY, aQ int32
	var cZ, c0, c1, aR, aS, ah, c2, aT, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, aU, dc, dd, de, df, dg, dh, di, s, t, u, v, dj, dk, dl int32
	var dm, dn, do, n, dp, dq, dr int32
	var aV, ds, dt, w, x, du, aW, T, y, o, p, aX, aY, z, A float64
	var dv, ai, aZ, U, a0, V, a1, dw, W, dx, aj, B int64
	X = 0
	aV = float64(0)
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	e = l0
	ak = X
	al = X
	w = aV
	x = aV
	ai = 0
j:
	ba = m.G1
	if ba == 2 {
		goto k
	}
	j = X
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	C = ak
	D = al
n:
	bj = m.G1
	if D != 0 {
		goto o
	}
	an = 1
p:
	if an != 0 {
		goto q
	}
	ac = C
r:
	ca = m.G1
	if ca == 0 {
		goto s
	}
	aD = ac
t:
	d = aD
u:
	cc = m.G1
	if cc != 0 {
		goto v
	}
	ad = base.B2i32(d == 0)
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	L = ad
	U = ai
y:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	k = L
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	N = e
C:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 1) != 0 {
		goto D
	}
	aE = N
E:
	cm = m.G1
	if cm == 0 {
		goto F
	}
	O = aE
G:
	cn = m.G1
	if cn == 0 {
		goto H
	}
	P = d
	T = w
	y = x
	V = U
I:
	co = m.G1
	if co == 0 {
		goto J
	}
	Q = O
	g = P
	o = T
K:
	cq = m.G1
	if Q != 0 {
		goto L
	}
	aG = 1
M:
	if aG != 0 {
		goto N
	}
O:
	cu = m.G1
	if cu == 0 {
		goto P
	}
d:
	cw = m.G1
	if cw == 0 {
		goto Q
	}
	af = Q
	aH = g
	p = o
R:
	cy = m.G1
	if cy == 0 {
		goto S
	}
	R = af
	h = aH
T:
	cA = m.G1
	if R != 0 {
		goto U
	}
	aJ = 1
V:
	if aJ != 0 {
		goto W
	}
X:
	cE = m.G1
	if cE == 0 {
		goto Y
	}
e:
	cG = m.G1
	if cG == 0 {
		goto Z
	}
	S = R
	ag = h
	aK = k
	aX = p
	aY = y
	a1 = V
aa:
	cI = m.G1
	cJ = m.G1
	if cJ != 0 {
		goto ab
	}
	dw = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+17)))
	r = aL
	W = dw
	aM = base.B2i32(cK&144 == 0)
ac:
	if aM != 0 {
		goto ad
	}
	aN = 1
ae:
	if aN != 0 {
		goto af
	}
ag:
	dh = m.G1
	if dh == 0 {
		goto ah
	}
a:
	m.StepsLeft = b
	return
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 36
	a6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ds = *(*float64)(unsafe.Add(a, uint32(i)+12))
	dv = *(*int64)(unsafe.Add(a, uint32(i)+20))
	dt = *(*float64)(unsafe.Add(a, uint32(i)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = a7
	ak = a9
	al = a8
	w = ds
	x = dt
	ai = dv
	goto j
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = v
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = B
	*(*float64)(unsafe.Add(a, uint32(n)+28)) = A
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	j = bg
	goto l
m:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(am)+16)))
	C = am
	D = base.B2i32(bi < 0)
	goto n
o:
	an = bj
	goto p
q:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(j == ao) != 0 {
		goto ai
	}
	ab = C
aj:
	b9 = m.G1
	if b9 == 0 {
		d = ab
		goto u
	}
	ac = ab
	goto r
ai:
	E = 0
	bl = m.G1
	if bl == 2 {
		goto ak
	}
	G = e
	f = E
	ap = E
	aq = E
al:
	bu = m.G1
	if bu == 2 {
		goto am
	}
	Y = E
an:
	bB = m.G1
	if bB == 0 {
		goto ao
	}
	H = ap
	c = aq
ap:
	bD = m.G1
	if bD == 0 {
		goto aq
	}
	I = G
ar:
	bF = m.G1
	if I != 0 {
		goto as
	}
	ar = 1
at:
	if ar != 0 {
		goto au
	}
av:
	bJ = m.G1
	if bJ == 0 {
		goto aw
	}
f:
	bL = m.G1
	if bL == 0 {
		goto ax
	}
	Z = I
ay:
	bM = m.G1
	if bM == 0 {
		goto az
	}
	q = H
aA:
	bO = m.G1
	if q != 0 {
		goto aB
	}
	au = 1
aC:
	if au != 0 {
		goto aD
	}
	ax = q
aE:
	bU = m.G1
	if bU == 0 {
		goto aF
	}
	az = ax
aG:
	aa = az
aH:
	bV = m.G1
	if bV == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b8 = m.G1
	if b8 == 1 {
		s = e
		t = C
		u = D
		z = w
		A = x
		B = ai
		v = 0
		goto b
	}
	ab = K
	goto aj
ak:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	br = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bq
	f = br
	ap = bt
	aq = bs
	goto al
g:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aC
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aA
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aB
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	K = 0
	goto c
am:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Y = bA
	goto an
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(0 < f)
	c = bC
	goto ap
aq:
	if H != 0 {
		Z = G
		goto ay
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	I = base.B2i32(bE&144 == 0)
	goto ar
as:
	ar = bF
	goto at
au:
	bG = m.G1
	as = 0
	if base.B2i32(bG == as)|base.B2i32(Y == as) != 0 {
		goto aJ
	}
aK:
	bI = m.G1
	if bI == 0 {
		goto f
	}
	goto av
aJ:
	m.StepsLeft = b - 1
	Fn1730(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		aA = I
		aB = H
		aC = 0
		goto g
	}
	goto aK
aw:
	bK = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bK)
	goto f
ax:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	K = at
	goto c
az:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = base.B2i32(f <= bN)
	goto aA
aB:
	au = bO
	goto aC
aD:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(Y == 1) != 0 {
		goto aL
	}
	aw = q
aM:
	bS = m.G1
	if bS == 0 {
		goto aN
	}
	ax = aw
	goto aE
aL:
	m.StepsLeft = b - 1
	bQ = Fn1726(m, c, f, 0)
	a = m.M
	b = m.StepsLeft
	av = 1
	bR = m.G1
	if bR == av {
		aA = Z
		aB = q
		aC = av
		goto g
	}
	aw = bQ
	goto aM
aN:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = bT
	goto aH
aF:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	az = ay
	goto aG
aI:
	bW = 32768
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if aa == 0 {
		goto aO
	}
	if f != 0 {
		goto aP
	}
aQ:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = bY
	goto c
aO:
	K = 0
	goto c
aP:
	base.MemoryFill(m, aa, int32(0), f)
	goto aQ
s:
	cb = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aD = cb
	goto t
v:
	ad = D
	goto w
x:
	if ad != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if aZ <= 0 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	L = base.B2i32(ce == 0)
	U = aZ
	goto y
z:
	if L != 0 {
		S = e
		ag = d
		aK = L
		aX = w
		aY = x
		a1 = U
		goto aa
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	k = base.B2i32(cg == 0)
	goto A
B:
	if k != 0 {
		O = e
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	N = ci
	goto C
D:
	ae = 1
	m.StepsLeft = b - 1
	ck = Fn1729(m, N, 16783311, -1, ae, -1)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == ae {
		s = N
		t = d
		u = k
		z = w
		A = x
		B = U
		v = ae
		goto b
	}
	aE = ck
	goto E
F:
	m.StepsLeft = b
	return
H:
	du = *(*float64)(unsafe.Add(a, uint32(d)))
	aW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a0 = base.I64_reinterpret_f64(aW) & 9223372036854775807
	P = base.B2i32(9218868437227405311 < uint64(a0))
	T = du
	y = aW
	V = a0
	goto I
J:
	if P != 0 {
		af = O
		aH = P
		p = T
		goto R
	}
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+17)))
	Q = base.B2i32(cp&144 == 0)
	g = aF
	o = base.F64_add(y, T)
	goto K
L:
	aG = cq
	goto M
N:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 2) != 0 {
		goto aR
	}
aS:
	ct = m.G1
	if ct == 0 {
		goto d
	}
	goto O
aR:
	m.StepsLeft = b - 1
	Fn1730(m, g)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		s = Q
		t = g
		u = k
		z = o
		A = y
		B = V
		v = 2
		goto b
	}
	goto aS
P:
	cv = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(cv)
	goto d
Q:
	if base.F64_ne(o, o) != 0 {
		goto a
	}
	cx = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(cx)
	*(*float64)(unsafe.Add(a, uint32(g))) = o
	m.StepsLeft = b
	return
S:
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+17)))
	R = base.B2i32(cz&144 == 0)
	h = aI
	goto T
U:
	aJ = cA
	goto V
W:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 3) != 0 {
		goto aT
	}
aU:
	cD = m.G1
	if cD == 0 {
		goto e
	}
	goto X
aT:
	m.StepsLeft = b - 1
	Fn1730(m, h)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		s = R
		t = h
		u = k
		z = p
		A = y
		B = V
		v = 3
		goto b
	}
	goto aU
Y:
	cF = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(cF)
	goto e
Z:
	if base.F64_ne(p, p) != 0 {
		goto a
	}
	cH = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(cH)
	*(*float64)(unsafe.Add(a, uint32(h))) = p
	m.StepsLeft = b
	return
ab:
	r = ag
	W = a1
	aM = S
	goto ac
ad:
	aN = cI
	goto ae
af:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 4) != 0 {
		goto aV
	}
aW:
	dg = m.G1
	if dg == 0 {
		goto aX
	}
	goto ag
aV:
	aO = 0
	cM = m.G1
	if cM == 2 {
		goto aY
	}
	l = r
	aj = W
aZ:
	cS = m.G1
	if cS == 2 {
		goto a0
	}
	aQ = aO
a1:
	cZ = m.G1
	c0 = m.G1
	if c0 != 0 {
		goto a2
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	aR = base.B2i32(c1&144 == 0)
a3:
	if aR != 0 {
		goto a4
	}
	aS = 1
a5:
	ah = 0
	c2 = m.G1
	if base.B2i32(c2 == ah)|base.B2i32(aQ == ah) != 0 {
		goto a6
	}
	aT = ah
a7:
	if aT != 0 {
		goto a8
	}
a9:
	c4 = m.G1
	if c4 == 0 {
		goto ba
	}
h:
	df = m.G1
	if df == 1 {
		s = S
		t = r
		u = aK
		z = aX
		A = aY
		B = W
		v = 4
		goto b
	}
	goto aW
aY:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aP)))
	dx = *(*int64)(unsafe.Add(a, uint32(aP)+4))
	l = cR
	aj = dx
	goto aZ
bb:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = l
	*(*int64)(unsafe.Add(a, uint32(aU)+4)) = aj
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	goto h
a0:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aQ = cY
	goto a1
a2:
	aR = aO
	goto a3
a4:
	aS = cZ
	goto a5
a6:
	aT = aS
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1730(m, l)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto bb
	}
	goto a9
ba:
	c5 = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(c5)
	*(*int64)(unsafe.Add(a, uint32(l))) = aj
	goto h
aX:
	m.StepsLeft = b
	return
ah:
	di = 4
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(di)
	*(*int64)(unsafe.Add(a, uint32(r))) = W
	goto a
}
func Fn2932(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bF, bG, bH, bI, bJ, f, bK, bL, bM, bN, bO, bP, bQ, bR, d int32
	var c, ai, aF, aj, aG, ak, al, bS, bT, bU, bV, bW, bX, bY, l, bZ int32
	var aH, K, am, b0, n, aI, aJ, aK, L, N, b1, t, aL, aM, O, b2 int32
	var aN, aO, aP, aQ, b3, b4, u, P, b5, aR, o, b6, j, b7, an, ao int32
	var ap, b8, b9, aS, aT, ca, cb, aU, aq, aV, aW, cc, cd, ce, cf, cg int32
	var Q, R, p, q, e, ch, ci, S, cj, aX, ck, T, U, cl, aY, aZ int32
	var cm, a0, ar, cn, co, V, a1, a2, a3, a4, g, as, cp, a5, a6, a7 int32
	var W, cq, a8, a9, ba, bb, cr, cs, v, X, ct, bc, r, cu, k, cv int32
	var at, au, av, cw, cx, bd, be, cy, cz, bf, aw, bg, bh, cA, cB, cC int32
	var cD, cE, Y, w, Z, cF, bi, cG, aa, ab, cH, bj, cI, cJ, cK, bk int32
	var ax, ay, cL, ac, bl, bm, bn, x, y, z, cM, bo, bp, bq, br, bs int32
	var bt, ad, ae, cN, bu, cO, cP, az, bv, bw, cQ, s, af, A, B, cR int32
	var bx, cS, by, bz, ag, aA, cT, cU, cV, ah, cW, aB, cX, cY, cZ, bA int32
	var c0, c1, aC, c2, c3, c4, c5, aD, aE, c6, c7, C, D, E, F, G int32
	var H, I, J, c8, c9, da, db, dc, dd, h, de, df, dg int32
	var bB, bC, bD, bE, dh int64
	i = 0
	bF = m.G1
	if bF == 2 {
		goto i
	}
	d = l0
	c = l1
	ai = i
	aF = i
	aj = i
	aG = i
	ak = i
	al = i
j:
	bS = m.G1
	if bS == 2 {
		goto k
	}
	l = i
l:
	bZ = m.G1
	if bZ == 0 {
		goto m
	}
	K = aF
	am = aG
n:
	b0 = m.G1
	if b0 == 0 {
		goto o
	}
	n = al
p:
	aI = ai
	aJ = K
	aK = aj
	L = am
	N = ak
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	R = aI
	p = aJ
	q = aK
	e = L
s:
	ch = m.G1
	if ch == 0 {
		goto t
	}
	S = R
u:
	cj = m.G1
	if cj == 0 {
		goto v
	}
	T = S
	U = N
w:
	cl = m.G1
	aY = 0
	if base.B2i32(cl == aY)|base.B2i32(l == aY) != 0 {
		goto x
	}
y:
	a0 = T
	ar = U
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	a2 = a0
	a3 = q
B:
	a4 = a2
	g = a3
	as = ar
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = m.G1
	if cp == 0 {
		goto D
	}
	w = a4
	Z = as
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	aa = g
	ab = Z
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(l == 1) != 0 {
		goto H
	}
I:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	bk = aa
K:
	ax = bk
	ay = ab
L:
	cL = m.G1
	if cL == 0 {
		goto M
	}
	bm = w
	bn = ax
N:
	x = bm
	y = bn
	z = ay
b:
	cM = m.G1
	if cM == 0 {
		goto O
	}
	bp = p
P:
	bq = x
	br = bp
	bs = y
	bt = e
	ad = z
	ae = n
Q:
	cN = m.G1
	if cN == 0 {
		goto R
	}
	s = bq
	af = br
	A = bs
	B = bt
S:
	cR = m.G1
	if cR == 0 {
		goto T
	}
	aA = af
U:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(l == 2) != 0 {
		goto V
	}
	ah = aA
W:
	cW = m.G1
	if cW|ah == 0 {
		bA = ah
		goto X
	}
	aB = ah
Y:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 3) != 0 {
		goto Z
	}
aa:
	cZ = m.G1
	if cZ == 0 {
		goto ab
	}
	bA = aB
X:
	c0 = m.G1
	if c0 == 0 {
		goto ac
	}
	aC = d
ad:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	aD = aC
	aE = B
af:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 4) != 0 {
		goto ag
	}
c:
	m.StepsLeft = b
	return
i:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 32
	bJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bK
	c = bR
	ai = bL
	aF = bM
	aj = bN
	aG = bO
	ak = bP
	al = bQ
	goto j
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = J
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = I
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 32
	m.StepsLeft = b
	return
k:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	l = bY
	goto l
m:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	K = base.B2i32(aH < 2)
	am = aH
	goto n
o:
	if K != 0 {
		bq = ai
		br = K
		bs = aj
		bt = am
		ad = ak
		ae = al
		goto Q
	}
	n = c + 80
	goto p
r:
	t = L - 1
	aL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aM = 2
	O = aL + t<<(uint(aM)%32)
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aN = base.I32_div_s(b2, aM)
	if aN <= t {
		goto ah
	}
	aQ = aL + t<<3
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+4)))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	u = b3
	P = b4
ai:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(b5)
	aR = c + 80
	o = aR + P*104
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if b6 != 0 {
		goto aj
	}
	aW = u
ak:
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(aW)
	Q = 0
e:
	R = base.B2i32(Q == 0)
	p = L
	q = Q
	e = t
	goto s
ah:
	aO = 1
	aP = (t - aN) << (uint(aO) % 32)
	u = aP | aO
	P = aP
	goto ai
al:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+101)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+101)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(j)+100)))
	cf = cc | (cd | ce)
	*(*uint8)(unsafe.Add(a, uint32(o)+101)) = uint8(cf)
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+101)) = uint8(cg)
	Q = u
	goto e
aj:
	j = aR + u*104
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if b7 == 0 {
		goto am
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+76))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if an < ao {
		goto an
	}
	ap = ao
ao:
	if 0 < ap {
		goto ap
	}
aq:
	aT = an - ao
	if aT != 0 {
		aq = aT
		goto f
	}
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(ca)
	bB = *(*int64)(unsafe.Add(a, uint32(o)+88))
	bC = *(*int64)(unsafe.Add(a, uint32(j)+88))
	if bB == bC {
		goto al
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cb == base.B2i32(bC < bB) {
		goto ar
	}
	aU = 1
as:
	aq = aU
f:
	if aq < 0 {
		goto at
	}
	aV = u
au:
	aW = aV
	goto ak
am:
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(P)
	Q = 0
	goto e
an:
	ap = an
	goto ao
ap:
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+72))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	m.StepsLeft = b - 1
	aS = Fn9657(m, b8, b9, ap)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		aq = aS
		goto f
	}
	goto aq
ar:
	aU = -1
	goto as
at:
	aV = P
	goto au
t:
	if R != 0 {
		x = R
		y = q
		z = N
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+44))
	S = ci
	goto u
v:
	if S != 0 {
		a0 = S
		ar = N
		goto z
	}
	aX = n + q*104
	ck = *(*int32)(unsafe.Add(a, uint32(aX)+36))
	T = aX
	U = ck
	goto w
x:
	aZ = 0
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32, int32))(m, d, T, aZ)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		C = d
		D = T
		E = p
		F = q
		G = e
		H = U
		I = n
		J = aZ
		goto a
	}
	goto y
A:
	co = *(*int32)(unsafe.Add(a, uint32(c)+52))
	V = base.I32_div_s(co+q, int32(2))
	a1 = base.B2i32(V < e)
	if V < e {
		x = a1
		y = V
		z = ar
		goto b
	}
	a2 = a1
	a3 = V
	goto B
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if a5 != 0 {
		x = a5
		y = g
		z = as
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a7 = 2
	W = a6 + g<<(uint(a7)%32)
	cq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a8 = base.I32_div_s(cq, a7)
	if a8 <= g {
		goto av
	}
	bb = a6 + g<<3
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+4)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	v = cr
	X = cs
aw:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+2)) = uint8(ct)
	bc = c + 80
	r = bc + X*104
	cu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cu != 0 {
		goto ax
	}
	bh = v
ay:
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bh)
	Y = 0
g:
	w = Y
	Z = base.B2i32(Y == 0)
	goto E
av:
	a9 = 1
	ba = (g - a8) << (uint(a9) % 32)
	v = ba | a9
	X = ba
	goto aw
az:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+101)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+101)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+100)))
	cD = cA | (cB | cC)
	*(*uint8)(unsafe.Add(a, uint32(r)+101)) = uint8(cD)
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+101)) = uint8(cE)
	Y = v
	goto g
ax:
	k = bc + v*104
	cv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cv == 0 {
		goto aA
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+76))
	au = *(*int32)(unsafe.Add(a, uint32(k)+76))
	if at < au {
		goto aB
	}
	av = au
aC:
	if 0 < av {
		goto aD
	}
aE:
	be = at - au
	if be != 0 {
		aw = be
		goto h
	}
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+2)) = uint8(cy)
	bD = *(*int64)(unsafe.Add(a, uint32(r)+88))
	bE = *(*int64)(unsafe.Add(a, uint32(k)+88))
	if bD == bE {
		goto az
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cz == base.B2i32(bE < bD) {
		goto aF
	}
	bf = 1
aG:
	aw = bf
h:
	if aw < 0 {
		goto aH
	}
	bg = v
aI:
	bh = bg
	goto ay
aA:
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(X)
	Y = 0
	goto g
aB:
	av = at
	goto aC
aD:
	cw = *(*int32)(unsafe.Add(a, uint32(r)+72))
	cx = *(*int32)(unsafe.Add(a, uint32(k)+72))
	m.StepsLeft = b - 1
	bd = Fn9657(m, cw, cx, av)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		aw = bd
		goto h
	}
	goto aE
aF:
	bf = -1
	goto aG
aH:
	bg = X
	goto aI
F:
	if Z != 0 {
		ax = g
		ay = Z
		goto L
	}
	bi = n + w*104
	cG = *(*int32)(unsafe.Add(a, uint32(bi)+36))
	aa = bi
	ab = cG
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32, int32))(m, d, aa, 0)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cI = m.G1
	if cI == bj {
		C = d
		D = w
		E = p
		F = aa
		G = e
		H = ab
		I = n
		J = bj
		goto a
	}
	goto I
J:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bk = w + cK
	goto K
M:
	ac = base.I32_div_s(ax, int32(2))
	bl = base.B2i32(e <= ac)
	if e <= ac {
		a4 = bl
		g = ac
		as = ay
		goto C
	}
	bm = bl
	bn = ac
	goto N
O:
	bo = base.B2i32(2 < p)
	if 2 < p {
		aI = x
		aJ = bo
		aK = y
		L = e
		N = z
		goto q
	}
	bp = bo
	goto P
R:
	bu = c + 80
	cO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+4)))
	az = bu + cP*104
	dh = *(*int64)(unsafe.Add(a, uint32(az)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dh
	bv = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(bv == bw))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	s = bv
	af = base.B2i32(cQ == bw)
	A = az
	B = bu
	goto S
T:
	if af != 0 {
		ag = af
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bx != 0 {
		ag = bx
		goto d
	}
	cS = base.B2i32(s == 0)
	if s == 0 {
		ag = cS
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)+96))
	bz = base.B2i32(by == 0)
	if by == 0 {
		aB = bz
		goto Y
	}
	ag = bz
d:
	aA = ag
	goto U
V:
	m.StepsLeft = b - 1
	cU = Fn2907(m, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		C = d
		D = s
		E = aA
		F = A
		G = B
		H = ad
		I = ae
		J = 2
		goto a
	}
	ah = cU
	goto W
Z:
	m.StepsLeft = b - 1
	Fn2894(m, d, c, 0, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		C = d
		D = s
		E = aB
		F = A
		G = B
		H = ad
		I = ae
		J = 3
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return
ac:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aC = c1
	goto ad
ae:
	if aC != 0 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c3)+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aD = B + c4*104
	aE = c5
	goto af
ag:
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32, int32))(m, c, aD)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		C = aD
		D = s
		E = bA
		F = A
		G = aE
		H = ad
		I = ae
		J = 4
		goto a
	}
	goto c
	goto c
}
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bg, bh, bi, bj, bk, f, bl, bm, bn, bo, bp, bq, br, F, g int32
	var G, n, aj, ak, al, bs, bt, bu, bv, bw, bx, by, am, bz, bA, an int32
	var H, l, bB, ao, ap, aq, r, ar, as, x, bC, e, at, I, au, av int32
	var aw, i, J, ax, ay, az, K, aA, s, aB, y, aC, L, aD, aE, N int32
	var z, aF, aG, aH, aI, aJ, aK, bD, aL, j, bE, t, A, aM, O, aN int32
	var u, bF, aO, aP, P, Q, bG, aQ, bH, bI, aR, bJ, aS, R, S, aT int32
	var bK, T, aU, bL, bM, c, aV, bN, bO, bP, v, w, U, B, bQ, V int32
	var W, bR, bS, aW, aX, o, X, C, aY, bT, aZ, a0, bU, bV, bW, a1 int32
	var D, a2, a3, Y, Z, a4, bX, aa, a5, ab, k, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, a6, ac, ad, b6, ae, b7, b8, b9, ca, cb, cc, cd, ce int32
	var h, cf, cg, ch int32
	var af, ci, cj, ck, a7, a8, a9, cl, ag, ba, bb, cm, bc, bd, p, E int64
	var cn, d, ah, be, bf, ai int64
	q = 0
	af = 0
	bg = m.G1
	if bg == 2 {
		goto g
	}
	F = l0
	g = l1
	G = l2
	n = l3
	aj = q
	ak = q
	al = q
	a7 = af
	a8 = af
	a9 = af
h:
	bs = m.G1
	if bs == 2 {
		goto i
	}
	am = q
j:
	bz = m.G1
	if bz == 0 {
		goto k
	}
	H = aj
	l = ak
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	ap = H
	aq = al
	ag = a8
n:
	r = F
	ar = ap
	as = q
	x = aq
	ba = a7
	bb = a9
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto p
	}
	O = ar
	aN = as
	u = x
	p = ba
	E = bb
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	P = r
	Q = O
s:
	bG = m.G1
	aQ = 0
	if base.B2i32(bG == aQ)|base.B2i32(am == aQ) != 0 {
		goto t
	}
u:
	bI = m.G1
	if bI == 0 {
		goto b
	}
	aR = P
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
b:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
g:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 52
	bk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ci = *(*int64)(unsafe.Add(a, uint32(f)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cj = *(*int64)(unsafe.Add(a, uint32(f)+36))
	ck = *(*int64)(unsafe.Add(a, uint32(f)+44))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = bl
	g = br
	G = bm
	n = bn
	aj = bo
	ak = bp
	al = bq
	a7 = ci
	a8 = cj
	a9 = ck
	goto h
z:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = ag
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = E
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 52
	m.StepsLeft = b
	return
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	am = by
	goto j
k:
	bA = m.G0
	an = bA - 16
	m.G0 = an
	H = base.B2i32(n <= 0)
	l = an
	goto l
m:
	if H != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	cl = int64(*(*int32)(unsafe.Add(a, uint32(ao)+16)))
	ap = ao
	aq = 0
	ag = cl
	goto n
p:
	e = G + x
	at = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	I = at & 255
	if 0 <= at {
		t = I
		A = 1
		goto c
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	av = au & 255
	if 0 <= au {
		goto A
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= aw {
		goto B
	}
	i = l + 8
	J = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= J {
		goto C
	}
	ax = 255
	ay = J & ax
	az = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	K = az & ax
	if 0 <= az {
		goto D
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	s = (aA&127 | ay<<14) & 2080895
	if 0 <= aA {
		goto E
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	y = (K<<14 | aB&127) & 2080895
	if 0 <= aB {
		goto F
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	L = aC | s<<14
	aD = base.I32_extend8_s(aC)
	if 0 <= aD {
		goto G
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	N = aE&255 | y<<14
	z = y | s<<7
	if 0 <= aE {
		goto H
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	aG = aF&255 | L<<14
	if 0 <= aF {
		goto I
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	aJ = aI&255 | N<<14
	aK = aG & 2080895
	if 0 <= aI {
		goto J
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	aL = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aJ<<8&532709120|(bD|aK<<(uint(aL)%32))) | base.I64_extend_i32_u(int32(uint32(aD)>>3)&aL|z<<4)<<32
	j = 9
a:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	t = bE & 2147483647
	A = j
c:
	cm = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bc = cm + base.I64_extend_i32_u(t)
	bd = bc - 2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bd
	aM = A + x
	O = t
	aN = base.B2i32(n < aM)
	u = aM
	p = bd
	E = bc
	goto q
A:
	t = av | I<<7&16256
	A = 2
	goto c
B:
	t = aw | (I<<14&2080768 | av<<7&16256)
	A = 3
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(J) & 255
	j = 1
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ay<<7&16256 | K)
	j = 2
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(s | K<<7&16256)
	j = 3
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(y | s<<7)
	j = 4
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(L|y<<7) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
	j = 5
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(N|L<<7&266354560) | base.I64_extend_i32_u(int32(uint32(z)>>18))<<32
	j = 6
	goto a
I:
	aH = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aG&-266354561|N<<(uint(aH)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(z)>>11))<<32
	j = aH
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aJ&-266354561|aK<<7) | base.I64_extend_i32_u(int32(uint32(z)>>4))<<32
	j = 8
	goto a
r:
	if aN != 0 {
		goto d
	}
	if uint32(O) < 2 {
		goto d
	}
	if p < ag {
		aR = r
		goto v
	}
d:
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = 267
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	P = aP
	Q = aO
	goto s
t:
	m.StepsLeft = b - 1
	Fn2848(m, Q, 16982033, l)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto z
	}
	goto u
w:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aS)))
	if R <= 0 {
		ae = R
		ai = p
		goto e
	}
	S = aS + 4
	aT = R
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if base.I32_wrap_i64(p) != bK {
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(aU)))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	c = bL + bM
	cn = *(*int64)(unsafe.Add(a, uint32(g)+16))
	d = E - cn
	if uint64(d) <= 127 {
		goto M
	}
	if uint64(d) <= 16383 {
		goto N
	}
	if uint64(d) <= 72057594037927935 {
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(d)
	ab = base.I32_wrap_i64(d)
	k = 128
	bY = int32(uint32(ab)>>8) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bY)
	bZ = int32(uint32(ab)>>15) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bZ)
	b0 = int32(uint32(ab)>>22) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(b0)
	b1 = base.I32_wrap_i64(int64(uint64(d)>>29)) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b1)
	b2 = base.I32_wrap_i64(int64(uint64(d)>>36)) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(b2)
	b3 = base.I32_wrap_i64(int64(uint64(d)>>43)) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(b3)
	b4 = base.I32_wrap_i64(int64(uint64(d)>>50)) | k
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b4)
	b5 = base.I32_wrap_i64(int64(uint64(d)>>57)) | k
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b5)
	a6 = 9
P:
	ac = a6
f:
	bf = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bf
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b6 + ac
	ae = ad
	ai = bf
e:
	b7 = base.B2i32(u < n)
	if u < n {
		r = aR
		ar = b7
		as = ae
		x = u
		ba = ai
		bb = E
		goto o
	}
	goto b
L:
	T = aT - 1
	if T != 0 {
		S = S + 4
		aT = T
		goto K
	}
	ae = T
	ai = p
	goto e
M:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
	ac = 1
	goto f
N:
	aV = base.I32_wrap_i64(d)
	bN = aV & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bN)
	bO = int32(uint32(aV)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bO)
	ac = 2
	goto f
O:
	bP = m.G0
	v = bP - 16
	ah = d
	w = 1
	U = v + 3
	B = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = base.I32_wrap_i64(ah) | 128
	*(*uint8)(unsafe.Add(a, uint32(B+(v+6)))) = uint8(bQ)
	V = 1
	W = B + V
	be = int64(uint64(ah) >> 7)
	if be != 0 {
		ah = be
		w = w + V
		U = U + V
		B = W
		goto Q
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	bS = bR & 127
	*(*uint8)(unsafe.Add(a, uint32(v)+6)) = uint8(bS)
	aW = w & 3
	aX = 0
	if 4 <= uint32(w) {
		goto R
	}
	a2 = B
	a3 = aX
S:
	Y = c + a3
	Z = v + 6 + a2
	a4 = aW
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bX)
	aa = 1
	a5 = a4 - aa
	if a5 != 0 {
		Y = Y + aa
		Z = Z - aa
		a4 = a5
		goto T
	}
U:
	a6 = W
	goto P
R:
	o = U
	X = aX
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = c + X
	aY = 3
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(o+aY))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bT)
	aZ = 1
	a0 = 2
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(o+a0))))
	*(*uint8)(unsafe.Add(a, uint32(C+aZ))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(C+a0))) = uint8(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(C+aY))) = uint8(bW)
	a1 = 4
	D = X + a1
	if w&-4 != D {
		o = o - a1
		X = D
		goto V
	}
	if aW == 0 {
		goto U
	}
	a2 = D ^ -1 + W
	a3 = D
	goto S
x:
	m.G0 = l + 16
	goto y
}
func Fn2997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aC, aD, aE, aF, aG, d, aH, aI, aJ, aK, aL, aM, aN, aO, o int32
	var j, g, c, P, Q, R, S, aP, aQ, aR, aS, aT, aU, aV, v, aW int32
	var w, p, x, aX, y, T, z, A, U, q, k, aY, V, aZ, W, a0 int32
	var X, a1, B, Y, Z, aa, a2, ab, ac, C, D, ad, a3, ae, af, ag int32
	var ah, r, E, ai, F, l, a4, a5, a6, G, H, aj, a7, a8, ak, I int32
	var al, am, J, an, a9, n, s, K, t, h, ba, ao, bb, ap, bc, bd int32
	var L, be, aq, ar, bf, bg, bh, as, bi, u, bj, at, au, bk, av, f int32
	var bl, aw, bm, ax, ay, bn, az, aA, bo, bp, bq, br, bs, bt, e, bu int32
	var bv, bw int32
	var bx, N, O, aB int64
	i = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	o = l0
	j = l1
	g = l2
	c = l3
	P = i
	Q = i
	R = i
	S = i
	N = 0
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	v = i
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	p = Q
	x = R
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	n = o
	s = P
	K = p
	t = x
	h = S
k:
	ba = m.G1
	if n != 0 {
		goto l
	}
	ao = 1
m:
	if ao != 0 {
		goto n
	}
	ar = n
o:
	bf = m.G1
	if bf != 0 {
		goto p
	}
	O = base.I64_extend_i32_u(h)
q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	u = s
s:
	bj = m.G1
	if u != 0 {
		goto t
	}
	at = 1
u:
	if at == 0 {
		f = u
		goto v
	}
	au = u
w:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	f = au
v:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	ax = K
z:
	ay = ax
A:
	bn = m.G1
	if bn == 0 {
		goto B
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
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bx = *(*int64)(unsafe.Add(a, uint32(d)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = aH
	j = aO
	g = aI
	c = aJ
	P = aK
	Q = aL
	R = aM
	S = aN
	N = bx
	goto e
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aA
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aB
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 40
	m.StepsLeft = b
	return 0
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	v = aV
	goto g
h:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = w
	p = w
	x = base.B2i32(o == w)
	goto i
j:
	if x != 0 {
		ay = p
		goto A
	}
	if c <= 0 {
		goto C
	}
	y = c & 3
	T = 13
	if 4 <= uint32(c) {
		goto D
	}
	ab = T
	ac = c
E:
	C = ab
	D = g + ac - 1
	ad = y
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ae = a3 ^ C<<3 ^ C
	af = 1
	ag = D - af
	ah = ad - af
	if ah != 0 {
		C = ae
		D = ag
		ad = ah
		goto F
	}
	r = ae
	E = ag
c:
	ai = (r<<3^j^r)&511<<2 + o
	F = *(*int32)(unsafe.Add(a, uint32(ai)))
	if F != 0 {
		goto G
	}
	an = F
H:
	a9 = *(*int32)(unsafe.Add(a, _consts[39]))
	n = a9
	s = an
	K = E
	t = ai
	h = c + 16
	goto k
C:
	r = 13
	E = p
	goto c
D:
	z = T
	A = c
	U = c & 2147483644
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = A + (g - 4)
	k = 3
	aY = int32(*(*int8)(unsafe.Add(a, uint32(q+k))))
	V = aY ^ z<<(uint(k)%32) ^ z
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(q+2))))
	W = aZ ^ V<<(uint(k)%32) ^ V
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	X = a0 ^ W<<(uint(k)%32) ^ W
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	B = X<<(uint(k)%32) ^ a1 ^ X
	Y = 4
	Z = A - Y
	aa = U - Y
	if aa != 0 {
		z = B
		A = Z
		U = aa
		goto I
	}
	a2 = base.B2i32(y == 0)
	if y == 0 {
		r = B
		E = a2
		goto c
	}
	ab = B
	ac = Z
	goto E
G:
	l = F
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if j != a4 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if c != a5 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c != 0 {
		goto K
	}
L:
	am = 0
M:
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	m.StepsLeft = b
	return 0
N:
	an = J
	goto H
a:
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if J != 0 {
		l = J
		goto J
	}
	goto N
K:
	G = a6
	H = g
	aj = c
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ak = a7 - a8
	if ak != 0 {
		am = ak
		goto M
	}
	I = 1
	al = aj - I
	if al != 0 {
		G = G + I
		H = H + I
		aj = al
		goto O
	}
	goto L
l:
	ao = ba
	goto m
n:
	bb = m.G1
	ap = 0
	if base.B2i32(bb == ap)|base.B2i32(v == ap) != 0 {
		goto P
	}
	L = n
Q:
	be = m.G1
	if L != 0 {
		goto R
	}
	aq = 1
S:
	if aq == 0 {
		au = s
		goto w
	}
	ar = L
	goto o
P:
	m.StepsLeft = b - 1
	bc = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		az = n
		aB = N
		aA = 0
		goto b
	}
	L = bc
	goto Q
R:
	aq = be
	goto S
p:
	O = N
	goto q
r:
	m.StepsLeft = b - 1
	bh = Fn1669(m, O)
	a = m.M
	b = m.StepsLeft
	as = 1
	bi = m.G1
	if bi == as {
		az = ar
		aB = O
		aA = as
		goto b
	}
	u = bh
	goto s
t:
	at = bj
	goto u
x:
	if h != 0 {
		goto T
	}
	av = 0
U:
	m.StepsLeft = b
	return av
T:
	av = 7
	goto U
y:
	if h != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	aw = f + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if c != 0 {
		goto X
	}
Y:
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	ax = 0
	goto z
V:
	base.MemoryFill(m, f, int32(0), h)
	goto W
X:
	base.MemoryCopy(m, aw, g, c)
	goto Y
B:
	m.StepsLeft = b
	return ay
}
func Fn3017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, ap, w, x, y, z, k, f, A, B, C, D, E, F, G, l int32
	var g, q, H, I, J, K, L, N, O, n, aq, P, Q, R, h, S int32
	var T, i, U, V, W, o, r, p, X, Y, Z, aa, ab, s, ac, t int32
	var d, j, ad, ae, af, ag, ah, ai, aj, ak, u, al, ar, am, an, v int32
	var ao, e int32
	c = 0
	if l1 <= c {
		goto i
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	w = ap - 97
	x = 1
	y = (w<<7 | int32(uint32(w&254)>>(uint(x)%32))) & 255
	if x<<(uint(y)%32)&1173 != 0 {
		goto j
	}
	z = 0
k:
	if z != 0 {
		l = c
		goto b
	}
	k = 1
	if l1 == k {
		g = k
		q = k
		goto e
	}
	f = k
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f))))
	B = A - 97
	C = 1
	D = (B<<7 | int32(uint32(B&254)>>(uint(C)%32))) & 255
	if C<<(uint(D)%32)&1173 != 0 {
		goto m
	}
	E = 0
n:
	if E != 0 {
		l = f
		goto b
	}
	if A&255 == 121 {
		l = f
		goto b
	}
	F = 1
	G = f + F
	if l1 != G {
		f = G
		goto l
	}
	g = l1
	q = F
e:
	H = g + 1
	if l1 <= H {
		e = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0+H))))
	J = I - 97
	K = 1
	L = (J<<7 | int32(uint32(J&254)>>(uint(K)%32))) & 255
	if K<<(uint(L)%32)&1173 != 0 {
		goto o
	}
	N = 0
p:
	if N == 0 {
		goto q
	}
r:
	O = g + 2
	if O == l1 {
		e = c
		goto a
	}
	n = O
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0+n))))
	P = aq - 97
	Q = (P<<7 | int32(uint32(P&254)>>1)) & 255
	if 10 < uint32(Q) {
		goto f
	}
	if int32(1)<<(uint(Q)%32)&1173 == 0 {
		goto f
	}
	R = n + 1
	if l1 != R {
		n = R
		goto s
	}
	e = c
a:
	m.StepsLeft = a
	return e
b:
	g = l
	q = 0
	goto e
i:
	l = c
	goto b
j:
	z = base.B2i32(uint32(y) <= 10)
	goto k
m:
	E = base.B2i32(uint32(D) <= 10)
	goto n
g:
	S = h + 2
	T = l0 + S
	i = l1 - S
	if i <= 0 {
		goto t
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	V = U - 97
	W = (V<<7 | int32(uint32(V&254)>>1)) & 255
	if uint32(W) <= 10 {
		goto u
	}
v:
	if U == 121 {
		t = 0
		goto d
	}
	o = 1
	if i == o {
		d = o
		j = o
		goto c
	}
	r = o
	p = 3
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p+(l0+h)))))
	Y = X - 97
	Z = 1
	aa = (Y<<7 | int32(uint32(Y&254)>>(uint(Z)%32))) & 255
	if Z<<(uint(aa)%32)&1173 != 0 {
		goto x
	}
	ab = 0
y:
	if ab != 0 {
		goto z
	}
	if X == 121 {
		t = r
		goto d
	}
	s = 1
	ac = p + s
	if l1-h != ac {
		r = r + s
		p = ac
		goto w
	}
	d = i
	j = s
c:
	ad = d + 1
	if i <= ad {
		e = 1
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad+T))))
	af = ae - 97
	ag = 1
	ah = (af<<7 | int32(uint32(af&254)>>(uint(ag)%32))) & 255
	if ag<<(uint(ah)%32)&1173 != 0 {
		goto A
	}
	ai = 0
B:
	if ai != 0 {
		goto h
	}
	if j^1|base.B2i32(ae&255 != 121) == 0 {
		goto h
	}
	m.StepsLeft = a
	return 0
o:
	N = base.B2i32(uint32(L) <= 10)
	goto p
q:
	if q^1|base.B2i32(I&255 != 121) != 0 {
		h = g
		goto g
	}
	goto r
C:
	h = n - 1
	goto g
f:
	goto C
t:
	d = 0
	j = 1
	goto c
u:
	if int32(1)<<(uint(W)%32)&1173 != 0 {
		d = 0
		j = c
		goto c
	}
	goto v
d:
	d = t
	j = 0
	goto c
z:
	t = p - 2
	goto d
x:
	ab = base.B2i32(uint32(aa) <= 10)
	goto y
h:
	if i == d+2 {
		goto D
	}
	aj = d + h + 4
	ak = aj - l1
	u = l0 + aj
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 0
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	am = ar - 97
	an = (am<<7 | int32(uint32(am&254)>>1)) & 255
	if 10 < uint32(an) {
		e = al
		goto a
	}
	if int32(1)<<(uint(an)%32)&1173 == 0 {
		e = al
		goto a
	}
	v = 1
	ao = ak + v
	if ao != 0 {
		ak = ao
		u = u + v
		goto E
	}
	e = v
	goto a
A:
	ai = base.B2i32(uint32(ah) <= 10)
	goto B
D:
	m.StepsLeft = a
	return 1
}
func Fn3019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, aq, w, x, y, z, l, f, A, B, C, D, E, F, G, n int32
	var g, r, H, I, J, K, L, N, O, o, ar, P, Q, R, h, S int32
	var T, U, i, V, W, X, Y, p, s, q, Z, aa, ab, ac, ad, t int32
	var ae, u, c, j, af, k, ag, ah, ai, aj, ak, al, v, as, am, an int32
	var ao, ap, d int32
	e = 0
	if l1 <= e {
		goto j
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	w = aq - 97
	x = 1
	y = (w<<7 | int32(uint32(w&254)>>(uint(x)%32))) & 255
	if x<<(uint(y)%32)&1173 != 0 {
		goto k
	}
	z = 0
l:
	if z != 0 {
		n = e
		goto b
	}
	l = 1
	if l1 == l {
		g = l
		r = l
		goto e
	}
	f = l
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f))))
	B = A - 97
	C = 1
	D = (B<<7 | int32(uint32(B&254)>>(uint(C)%32))) & 255
	if C<<(uint(D)%32)&1173 != 0 {
		goto n
	}
	E = 0
o:
	if E != 0 {
		n = f
		goto b
	}
	if A&255 == 121 {
		n = f
		goto b
	}
	F = 1
	G = f + F
	if l1 != G {
		f = G
		goto m
	}
	g = l1
	r = F
e:
	H = g + 1
	if l1 <= H {
		d = e
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0+H))))
	J = I - 97
	K = 1
	L = (J<<7 | int32(uint32(J&254)>>(uint(K)%32))) & 255
	if K<<(uint(L)%32)&1173 != 0 {
		goto p
	}
	N = 0
q:
	if N == 0 {
		goto r
	}
s:
	O = g + 2
	if O == l1 {
		d = e
		goto a
	}
	o = O
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0+o))))
	P = ar - 97
	Q = (P<<7 | int32(uint32(P&254)>>1)) & 255
	if 10 < uint32(Q) {
		goto f
	}
	if int32(1)<<(uint(Q)%32)&1173 == 0 {
		goto f
	}
	R = o + 1
	if l1 != R {
		o = R
		goto t
	}
	d = e
a:
	m.StepsLeft = a
	return d
b:
	g = n
	r = 0
	goto e
j:
	n = e
	goto b
k:
	z = base.B2i32(uint32(y) <= 10)
	goto l
n:
	E = base.B2i32(uint32(D) <= 10)
	goto o
g:
	S = h + 2
	T = l0 + S
	U = 0
	i = l1 - S
	if i <= U {
		c = U
		j = 1
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	W = V - 97
	X = (W<<7 | int32(uint32(W&254)>>1)) & 255
	if uint32(X) <= 10 {
		goto u
	}
v:
	if V&255 == 121 {
		u = 0
		goto d
	}
	p = 1
	if i == p {
		c = p
		j = p
		goto c
	}
	s = p
	q = 3
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q+(l0+h)))))
	aa = Z - 97
	ab = 1
	ac = (aa<<7 | int32(uint32(aa&254)>>(uint(ab)%32))) & 255
	if ab<<(uint(ac)%32)&1173 != 0 {
		goto x
	}
	ad = 0
y:
	if ad != 0 {
		goto z
	}
	if Z&255 == 121 {
		u = s
		goto d
	}
	t = 1
	ae = q + t
	if l1-h != ae {
		s = s + t
		q = ae
		goto w
	}
	c = i
	j = t
c:
	af = c + 1
	if i <= af {
		goto h
	}
	k = 1
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(T+af))))
	ah = ag - 97
	ai = (ah<<7 | int32(uint32(ah&254)>>(uint(k)%32))) & 255
	if k<<(uint(ai)%32)&1173 != 0 {
		goto A
	}
	aj = 0
B:
	if aj == 0 {
		goto C
	}
i:
	if c+2 == i {
		goto h
	}
	ak = c + h + 4
	al = ak - l1
	v = l0 + ak
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	am = as - 97
	an = (am<<7 | int32(uint32(am&254)>>1)) & 255
	if 10 < uint32(an) {
		d = k
		goto a
	}
	if int32(1)<<(uint(an)%32)&1173 == 0 {
		d = k
		goto a
	}
	ao = 1
	ap = al + ao
	if ap != 0 {
		al = ap
		v = v + ao
		goto D
	}
h:
	d = 0
	goto a
p:
	N = base.B2i32(uint32(L) <= 10)
	goto q
r:
	if r^1|base.B2i32(I&255 != 121) != 0 {
		h = g
		goto g
	}
	goto s
E:
	h = o - 1
	goto g
f:
	goto E
u:
	Y = 0
	if int32(1)<<(uint(X)%32)&1173 != 0 {
		c = Y
		j = Y
		goto c
	}
	goto v
d:
	c = u
	j = 0
	goto c
z:
	u = q - 2
	goto d
x:
	ad = base.B2i32(uint32(ac) <= 10)
	goto y
A:
	aj = base.B2i32(uint32(ai) <= 10)
	goto B
C:
	if j^1|base.B2i32(ag&255 != 121) != 0 {
		d = k
		goto a
	}
	goto i
	goto i
}
func Fn3076(m *base.Module, l0 int32, l1 int32) {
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
	aT = Fn4537(m, d, 4)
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
	a1 = Fn4613(m, u, d, 4, t)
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
	Fn4615(m, ai)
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
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	H = bo
	I = y
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn3993(m, H, 16959708, I)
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
func Fn3080(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ae, af, ag, ah, ai, j, aj, ak, al, am, an, b, R, e, k int32
	var f, ao, ap, aq, ar, as, at, au, o, av, l, aw, p, q, r, ax int32
	var S, ay, T, az, aA, aB, U, d, aC, V, aD, F, s, g, t, aE int32
	var u, W, aF, v, X, aG, aH, Y, aI, aJ, G, H, h, Z, aK, w int32
	var aa, aL, aM, ab, aN, aO, I, J, x, K, aP, ac, aQ, y, z, aR int32
	var A, ad, aS, aT, aU, B, C, D, E, aV, aW, aX, L, N, O, P int32
	var Q, aY, aZ, a0, a1, a2, a3, n, a4, a5, a6 int32
	i = 0
	ae = m.G1
	if ae == 2 {
		goto g
	}
	b = l0
	R = i
	e = i
	k = i
	f = i
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	o = i
j:
	av = m.G1
	if av != 0 {
		goto k
	}
	l = base.B2i32(b == 0)
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	q = l
	r = k
n:
	ax = m.G1
	if r != 0 {
		goto o
	}
	S = 1
p:
	if S != 0 {
		goto q
	}
	d = q
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	s = e
	g = r
	t = f
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
	x = d
	K = t
v:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
x:
	y = x
	z = K
a:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	B = y
	C = s
	D = g
	E = z
b:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
A:
	aX = m.G1
	if aX == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b = aj
	R = ak
	e = an
	k = al
	f = am
	goto h
c:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Q
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = N
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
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
	o = au
	goto j
k:
	l = R
	goto l
m:
	if l != 0 {
		B = l
		C = e
		D = k
		E = f
		goto b
	}
	if b&3 != 0 {
		B = l
		C = e
		D = k
		E = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&2048 != 0 {
		B = p
		C = e
		D = k
		E = f
		goto b
	}
	q = p
	r = base.B2i32(p&16415 != 16389)
	goto n
o:
	S = ax
	goto p
q:
	ay = m.G1
	T = 0
	if base.B2i32(ay == T)|base.B2i32(o == T) != 0 {
		goto C
	}
D:
	aA = m.G1
	if aA != 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	U = aB
F:
	d = U
	goto r
C:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		L = q
		N = e
		O = r
		P = f
		Q = 0
		goto c
	}
	goto D
E:
	U = q
	goto F
s:
	V = d & 8192
	if V != 0 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = aD
H:
	if F == 0 {
		goto I
	}
	s = V
	g = F
	t = d & 12288
	goto t
G:
	F = int32(uint32(d)>>15) & 127
	goto H
I:
	m.StepsLeft = c
	return 2
u:
	if t != 0 {
		y = d
		z = t
		goto a
	}
	u = g * 3
	if s != 0 {
		goto J
	}
	if d&16777216 != 0 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	G = d
	H = aJ
d:
	if H <= u {
		y = G
		z = u
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h&8192 != 0 {
		goto L
	}
	if h&16777216 != 0 {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+16)))
	I = h
	J = aO
e:
	if J < 17 {
		y = I
		z = u
		goto a
	}
	x = g << 1
	K = u
	goto v
J:
	if d&31 != 26 {
		goto f
	}
	if d&127002 == 53274 {
		goto f
	}
	if d&131072 != 0 {
		goto N
	}
	W = 1610612736
O:
	v = W
P:
	X = 66584576
	if v&X != X {
		goto Q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG+16))))
	Y = aH - 12
R:
	G = v
	H = int32(uint32(Y) >> 2)
	goto d
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b+8)))
	v = aF
	goto P
N:
	W = 1879048193
	goto O
Q:
	Y = int32(uint32(v)>>17) & 508
	goto R
K:
	aI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	G = d
	H = aI
	goto d
L:
	if h&31 == 26 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	w = aK
T:
	aa = 66584576
	if w&aa != aa {
		goto U
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL+16))))
	ab = aM - 12
V:
	I = w
	J = int32(uint32(ab) >> 2)
	goto e
S:
	if h&131072 != 0 {
		goto W
	}
	Z = 1610612736
X:
	w = Z
	goto T
W:
	Z = 1879048193
	goto X
U:
	ab = int32(uint32(w)>>17) & 508
	goto V
M:
	aN = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = h
	J = aN
	goto e
w:
	m.StepsLeft = c - 1
	Fn3076(m, b, x)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aQ = m.G1
	if aQ == ac {
		L = x
		N = s
		O = g
		P = K
		Q = ac
		goto c
	}
	goto x
y:
	A = g - 1
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad&8192 == 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(b+20)))
		aU = *(*int32)(unsafe.Add(a, uint32(aT+A<<2)))
		*(*int32)(unsafe.Add(a, uint32(b+12))) = A
		m.StepsLeft = c
		return aU
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A<<2+b+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad&-4161537 | A<<15
	m.StepsLeft = c
	return aS
z:
	m.StepsLeft = c - 1
	Fn4103(m, b)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		L = B
		N = C
		O = D
		P = E
		Q = 2
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = 16913311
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
	cX = *(*int32)(unsafe.Add(a, _consts[19]))
	aP = cX
	goto ak
al:
	m.StepsLeft = b - 1
	cZ = Fn7552(m, aP, ar, aO, 2)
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
	dy = Fn4579(m, aS)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, _consts[19]))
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
	dC = Fn4462(m, av, au, 5, V)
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
	dH = Fn4462(m, aw, au, 8197, 24)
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
	dL = Fn4617(m, I, bH)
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
	d1 = Fn7565(m, ax, 16913368, bL)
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
	ep = Fn8712(m, az, 2865, a2, a2)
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
	es = Fn7586(m, aB)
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
	ev = Fn3621(m)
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
	ey = Fn3617(m)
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
	bR = Fn3565(m, K)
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
	eE = Fn7542(m, f)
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
	eI = Fn3570(m, f)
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
	eN = Fn7542(m, f)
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
	eR = Fn7659(m, f)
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
	fk = Fn3568(m, aF)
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
	fn = Fn3597(m, a8, ba)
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
	fA = Fn7633(m, e, L)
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
	fY = Fn8712(m, aH, 2865, be, be)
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
	f1 = Fn7586(m, aJ)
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
	f4 = Fn3621(m)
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
	f7 = Fn3617(m)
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
	cd = Fn3565(m, N)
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
	gd = Fn7542(m, g)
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
	gh = Fn3570(m, g)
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
	gm = Fn7542(m, g)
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
	gr = Fn7659(m, g)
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
	gF = Fn7565(m, e, 16994187, 2)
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
	gI = Fn7633(m, e, ak)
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
	gM = Fn7565(m, e, 16913328, ck)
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
func Fn3260(m *base.Module, l0 int32, l1 int32) {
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
	ay = Fn4537(m, c, 4)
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
	Fn4615(m, A)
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
	aG = Fn4537(m, c, 4)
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
	aM = Fn4613(m, C, c, 4, i)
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
func Fn3310(m *base.Module, l0 int32, l1 int32) int32 {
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
	a9 = *(*int32)(unsafe.Add(a, _consts[29]))
	q = int32(uint32(B)>>13) & 1
	r = a9
	goto j
k:
	m.StepsLeft = b - 1
	bb = Fn3252(m, r, e, q)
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
	Fn3265(m, c)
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
	bq = Fn3267(m, c)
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
func Fn3444(m *base.Module, l0 int32) int32 {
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
	Fn3445(m, B, c)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[40]))
	ab = b9
	goto ag
ah:
	m.StepsLeft = b - 1
	cb = Fn3063(m, ab, F)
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
	aX = *(*int32)(unsafe.Add(a, _consts[41]))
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
	cs = Fn4448(m, af)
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
	cr = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn3445(m, L, c)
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
	be = *(*int32)(unsafe.Add(a, _consts[41]))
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
	cK = Fn4448(m, ar)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn4013(m, 16801439, 0)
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
func Fn3585(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aP, aQ, aR, aS, aT, o, aU, aV, aW, aX, aY, d, ae, af, S int32
	var T, aZ, a0, a1, a2, a3, a4, a5, f, a6, a7, ag, a8, v, c, a9 int32
	var w, ba, ah, p, bb, bc, bd, be, bf, x, bg, bh, bi, bj, y, ai int32
	var aj, ak, bk, bl, bm, bn, bo, bp, bq, al, br, bs, U, am, an, ao int32
	var ap, aq, bt, z, bu, ar, A, as, B, bv, at, bw, au, av, aw, ax int32
	var ay, bx, V, W, by, az, bz, bA, bB, bC, bD, bE, bF, bG, C, bH int32
	var bI, bJ, bK, aA, bL, bM, aB, D, q, E, bN, X, F, G, bO, bP int32
	var aC, bQ, Y, bR, aD, aE, aF, aG, r, s, bS, bT, bU, e, bV, bW int32
	var aH, bX, aI, aJ, bY, H, bZ, b0, Z, b1, aK, b2, t, I, b3, b4 int32
	var J, b5, b6, b7, aa, b8, b9, K, L, ca, cb, cc, N, O, cd, aL int32
	var P, Q, ce, ab, cf, cg, aM, R, ac, ch, ci, cj, aN, aO, ck, cl int32
	var ad, cm, cn, co, g, h, i, j, k, l, cp, cq, cr, cs, ct, cu int32
	var u, cv, cw, cx int32
	n = 0
	aP = m.G1
	if aP == 2 {
		goto g
	}
	d = l0
	ae = n
	af = n
	S = n
	T = n
h:
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	f = n
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	v = ae
	c = af
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	w = v
n:
	ba = m.G1
	ah = 0
	if base.B2i32(ba == ah)|base.B2i32(f == ah) != 0 {
		goto o
	}
p:
	aA = w
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	D = aA
	q = S
	E = T
s:
	bN = m.G1
	if bN == 0 {
		goto t
	}
	F = D
	G = E
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	Y = F
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	aF = Y
	aG = G
y:
	r = aF
	s = aG
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	e = r
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	t = q
	I = s
C:
	b3 = m.G1
	if b3 == 0 {
		goto D
	}
	J = d
E:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	b7 = m.G1
	if b7 == 0 {
		goto H
	}
	aa = J
I:
	b8 = m.G1
	if b8 == 0 {
		goto J
	}
	K = aa
	L = c
K:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	cc = m.G1
	if cc == 0 {
		goto N
	}
	N = K
	O = L
O:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	P = t
	Q = I
Q:
	ce = m.G1
	if ce == 0 {
		goto R
	}
	R = P
	ac = Q
S:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	cj = m.G1
	if cj == 0 {
		goto V
	}
	aN = R
	aO = ac
W:
	ck = m.G1
	if ck == 0 {
		goto X
	}
	ad = N
Y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	co = m.G1
	if co == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = aU
	ae = aY
	af = aV
	S = aW
	T = aX
	goto h
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = l
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 20
	m.StepsLeft = b
	return
i:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f = a5
	goto j
k:
	a7 = m.G0
	ag = a7 - 32
	m.G0 = ag
	a8 = *(*int32)(unsafe.Add(a, _consts[41]))
	v = a8
	c = ag
	goto l
m:
	if v != 0 {
		aA = v
		goto q
	}
	w = c + 24
	goto n
o:
	p = 0
	bb = m.G1
	if bb == 2 {
		goto ac
	}
	y = w
	ai = p
	aj = p
	ak = p
ad:
	bk = m.G1
	if bk == 2 {
		goto ae
	}
	al = p
af:
	br = m.G1
	if br == 0 {
		goto ag
	}
	ar = p
	A = ai
	as = aj
	B = ak
ah:
	bv = m.G1
	if bv == 0 {
		goto ai
	}
	W = as
aj:
	by = m.G1
	az = 0
	if base.B2i32(by == az)|base.B2i32(al == az) != 0 {
		goto ak
	}
c:
	bA = m.G1
	if bA == 0 {
		goto al
	}
d:
	bK = m.G1
	if bK == 1 {
		g = d
		h = w
		i = c
		j = S
		k = T
		l = 0
		goto a
	}
	goto p
ac:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bg
	ai = bj
	aj = bh
	ak = bi
	goto ad
am:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	goto d
ae:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	al = bq
	goto af
ag:
	bs = m.G0
	U = bs - 16
	m.G0 = U
	am = *(*int32)(unsafe.Add(a, _consts[43]))
	an = *(*int32)(unsafe.Add(a, _consts[41]))
	if an != 0 {
		z = an
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ao
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	if aq == ap {
		z = ap
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	z = bt
e:
	bu = *(*int32)(unsafe.Add(a, uint32(am+44)))
	ar = base.B2i32(z != bu)
	A = U
	as = z
	B = am
	goto ah
ai:
	if ar == 0 {
		goto an
	}
	av = *(*int32)(unsafe.Add(a, _consts[41]))
	if av != 0 {
		V = av
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	if ay == ax {
		V = ax
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	V = bx
f:
	W = V
	goto aj
an:
	at = B + 48
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bw + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	goto c
ak:
	m.StepsLeft = b - 1
	Fn9086(m, W, B, y)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto am
	}
	goto c
al:
	m.G0 = A + 16
	goto d
r:
	bM = *(*int32)(unsafe.Add(a, _consts[26]))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	D = -1
	q = bM
	E = base.B2i32(d == aB)
	goto s
t:
	if E != 0 {
		r = D
		s = E
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[44]))
	if X == 0 {
		r = D
		s = X
		goto b
	}
	F = c + 28
	G = X
	goto u
v:
	m.StepsLeft = b - 1
	bP = Fn7464(m, G, d, F)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bQ = m.G1
	if bQ == aC {
		g = d
		h = F
		i = c
		j = q
		k = G
		l = aC
		goto a
	}
	Y = bP
	goto w
x:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if Y != 0 {
		goto ao
	}
	aE = -1
ap:
	aF = aE
	aG = aD
	goto y
ao:
	aE = aD
	goto ap
z:
	m.StepsLeft = b - 1
	bT = Fn3583(m, d, q, r)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		g = d
		h = r
		i = c
		j = q
		k = s
		l = 2
		goto a
	}
	e = bT
	goto A
B:
	if 0 <= e {
		goto aq
	}
	aJ = s
ar:
	bY = *(*int32)(unsafe.Add(a, _consts[41]))
	if bY == 0 {
		goto as
	}
at:
	t = e + 3
	I = aJ
	goto C
aq:
	bW = *(*int32)(unsafe.Add(a, uint32(e<<4)+uint32(_consts[28])))
	aH = bW + 68
	bX = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bX | 16777216
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	aJ = aI
	goto ar
as:
	H = *(*int32)(unsafe.Add(a, _consts[43]))
	bZ = *(*int32)(unsafe.Add(a, uint32(H+184)))
	b0 = *(*int32)(unsafe.Add(a, uint32(H+44)))
	if bZ == b0 {
	}
	Z = H + 48
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aK = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aK
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aK
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b2 == 0 {
		goto au
	}
av:
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(H+44))) = 0
	goto av
D:
	switch t {
	case 0:
		aa = d
		goto I
	case 1:
	default:
		N = d
		O = c
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 256
	b4 = *(*int32)(unsafe.Add(a, _consts[45]))
	J = b4
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16970147, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		g = J
		h = e
		i = c
		j = t
		k = I
		l = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	b9 = *(*int32)(unsafe.Add(a, _consts[3]))
	K = b9
	L = c + 16
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16899670, L)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		g = K
		h = e
		i = L
		j = t
		k = I
		l = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aL = 0
	P = aL
	Q = base.B2i32(e < aL)
	goto Q
R:
	if Q != 0 {
		aN = P
		aO = Q
		goto W
	}
	ab = e & 16777215
	cf = *(*int32)(unsafe.Add(a, _consts[27]))
	if ab < cf {
		goto aw
	}
	aM = P
ax:
	R = aM
	ac = ab
	goto S
aw:
	cg = *(*int32)(unsafe.Add(a, uint32(ab<<4)+uint32(_consts[28])))
	aM = cg
	goto ax
T:
	m.StepsLeft = b - 1
	Fn3578(m, N, R)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		g = N
		h = e
		i = O
		j = R
		k = ac
		l = 5
		goto a
	}
	goto U
V:
	m.G0 = O + 32
	m.StepsLeft = b
	return
X:
	cl = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = cl
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3993(m, ad, 16861964, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		g = ad
		h = e
		i = O
		j = aN
		k = aO
		l = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3824(m *base.Module, l0 int32, l1 int32) int32 {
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
	bg = *(*int32)(unsafe.Add(a, _consts[46]))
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
	Fn4004(m, 2, 16986144, az)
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
	if af == 17965940 {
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
	Fn4019(m, v, 17965940)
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
	Fn4020(m, g, 16831287)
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
	bP = *(*int32)(unsafe.Add(a, _consts[47]))
	U = bP
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16831196, 0)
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
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = bU
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3993(m, ai, 16835416, 0)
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
	Fn4734(m, h, 2054, 10)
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
	cd = Fn6067(m, h)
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
	if Z == 17965940 {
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
	Fn4019(m, I, 17965940)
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
	Fn3993(m, ab, 16857555, 0)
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
	ct = *(*int32)(unsafe.Add(a, _consts[48]))
	ac = ct
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16845250, 0)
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
	Fn4020(m, y, 16831287)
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
	cB = *(*int32)(unsafe.Add(a, _consts[47]))
	av = cB
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3993(m, av, 16831196, 0)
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
func Fn3879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = 17966524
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
	b9 = Fn8588(m, b8)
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
	cr = Fn8697(m, R, ap, aN)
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
	cW = *(*int32)(unsafe.Add(a, _consts[40]))
	ar = cW
	goto az
aA:
	m.StepsLeft = b - 1
	cY = Fn3063(m, ar, U)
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
	dy = Fn6096(m, k, 7, 16781400, 3361)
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
	ba = 17966512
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
	ea = Fn8635(m, aw, au, ab, bj)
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
	eq = Fn3077(m, c, ae)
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
	ev = Fn3077(m, c, ai)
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
	ez = Fn3937(m, am, bs, bs, c, c, E)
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
		P = 18725124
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
	bG = 18726620
a8:
	P = bG
	goto b
a6:
	P = 18725120
	goto b
a5:
	P = 18725116
	goto b
a7:
	bG = 18725052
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
	Fn3993(m, aE, 16966020, H)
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
func Fn3921(m *base.Module, l0 int32) int32 {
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
	if E == 17966032 {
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
	Fn4019(m, D, 17966032)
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
	bw = *(*int32)(unsafe.Add(a, _consts[49]))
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
	bO = Fn8485(m, G, X, 2)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	b5 = Fn6075(m, f, I)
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
	aH = 17013876
ao:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aH
	if Z != 0 {
		goto ap
	}
	aa = 17013876
aq:
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	ab = aa
	ac = Z
	goto F
an:
	aH = 16976825
	goto ao
ap:
	aa = 16976911
	goto aq
G:
	J = 0
	b9 = m.G1
	if b9 == 2 {
		goto ar
	}
	ad = 16954469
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
	cs = Fn7558(m, 120)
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
	Fn7445(m, q, aj, ad, K)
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
	cV = Fn7633(m, l, O)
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
	cY = *(*int32)(unsafe.Add(a, _consts[51]))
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
	df = Fn8485(m, P, aq, 2)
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
	dv = Fn3949(m, Q, l, z)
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
	dy = Fn7565(m, A, 16976825, a5)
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
	Fn4020(m, B, 16823649)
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
func Fn3952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a0 = base.B2i32(D == 17966032)
	if D == 17966032 {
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
	Fn4019(m, C, 17966032)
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
	F = 2188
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
	cz = Fn6413(m, F, an, a9, -1)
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
	cD = Fn8784(m, 4743, at, as, au)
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
	cR = *(*int32)(unsafe.Add(a, _consts[52]))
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
	V = 16893200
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
	dc = Fn7543(m, V, W)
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
	dg = Fn6087(m, az, ay, av)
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
	Fn4467(m, c, f)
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
	dA = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn8498(m, Z)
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
	dU = Fn8501(m, Z, aC, aa)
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
	er = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[54])))
	aJ = bB + 49372
	I = er
	goto a2
a3:
	if I != 0 {
		ae = aH
		goto a8
	}
	et = *(*int32)(unsafe.Add(a, _consts[47]))
	ad = et
	goto a4
a5:
	bD = 0
	m.StepsLeft = b - 1
	Fn3993(m, ad, 16831253, bD)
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
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[55]))) = bE
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bE
	goto ba
bb:
	bF = 0
	aK = 1
	m.StepsLeft = b - 1
	ez = Fn3802(m, I, ae, aG, bF, bF, aK)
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
	Fn4020(m, w, 16823649)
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
	eR = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = eR
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3993(m, aR, 16823612, 0)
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
func Fn4043(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bm, bn, bo, bp, bq, N, br, bs, bt, c, h, al, bu, bv, bw int32
	var bx, by, bz, bA, j, bB, bC, am, an, bD, O, k, bE, ao, P, bF int32
	var bG, bH, bI, bJ, B, bK, bL, bM, bN, e, o, C, ap, bO, bP, bQ int32
	var bR, bS, bT, bU, Q, bV, bW, aq, i, ar, bX, bY, bZ, b0, b1, b2 int32
	var as, at, b3, b4, b5, R, b6, S, b7, b8, au, av, b9, ca, cb, cc int32
	var cd, ce, D, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, T, cp, cq int32
	var cr, aw, ax, ay, cs, ct, cu, cv, cw, cx, cy, l, cz, az, p, E int32
	var d, cA, aA, cB, aB, U, cC, cD, cE, cF, cG, aC, cH, cI, aD, V int32
	var cJ, cK, cL, cM, cN, cO, cP, W, cQ, cR, F, cS, aE, cT, cU, f int32
	var cV, cW, X, cX, cY, aF, cZ, c0, c1, aG, aH, aI, c2, c3, c4, c5 int32
	var c6, c7, aJ, c8, c9, da, aK, db, q, dc, g, dd, de, df, dg, dh int32
	var di, aL, dj, dk, G, Y, dl, dm, dn, do, dp, dq, dr, ds, aM, aN int32
	var dt, du, aO, dv, aP, dw, dx, dy, dz, dA, dB, aQ, dC, dD, dE, aR int32
	var aS, dF, r, dG, aT, dH, dI, dJ, aU, dK, dL, H, dM, dN, dO, dP int32
	var dQ, dR, aV, dS, dT, I, Z, dU, dV, dW, dX, dY, dZ, d0, d1, aW int32
	var d2, d3, aX, d4, d5, d6, d7, d8, d9, ea, aY, eb, ec, ed, aZ, ee int32
	var s, ef, a0, a1, eg, a2, a3, eh, ei, aa, ej, ek, el, t, u, v int32
	var w, em, en, eo, ep, eq, er, ab, es, et, eu, a4, ev, ew, ex, ey int32
	var ez, eA, eB, a5, eC, eD, J, ac, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var a6, eM, eN, a7, eO, eP, eQ, eR, eS, eT, eU, a8, eV, eW, eX, a9 int32
	var eY, x, eZ, e0, e1, e2, e3, e4, ba, e5, e6, K, ad, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, bb, ff, fg, bc, fh, fi, fj, fk, fl, fm, fn int32
	var bd, fo, fp, fq, be, fr, ae, fs, ft, bf, bg, fu, bh, fv, fw, fx int32
	var fy, fz, af, fA, fB, fC, L, ag, ah, fD, fE, fF, fG, fH, fI, fJ int32
	var ai, fK, bi, fL, fM, fN, bj, fO, fP, bk, fQ, fR, fS, fT, fU, fV int32
	var aj, fW, fX, fY, fZ, f0, y, z, A, f1, f2, f3, f4, f5, f6, ak int32
	var f7, f8, f9 int32
	var bl int64
	_, _ = cY, fN
	n = 0
	bm = m.G1
	if bm == 2 {
		goto s
	}
	c = l0
	h = l1
	al = n
t:
	bu = m.G1
	if bu == 2 {
		goto u
	}
	j = n
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	k = al
x:
	bE = m.G1
	ao = 0
	if base.B2i32(bE == ao)|base.B2i32(j == ao) != 0 {
		goto y
	}
z:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
B:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	x = h
D:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	ae = k
F:
	fs = m.G1
	ft = m.G1
	if ft != 0 {
		goto G
	}
	bf = base.B2i32(x != ae)
H:
	if bf != 0 {
		goto I
	}
	bg = 1
J:
	if bg != 0 {
		goto K
	}
L:
	f0 = m.G1
	if f0 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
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
	h = bt
	al = bs
	goto t
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = A
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = c
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = z
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 12
	m.StepsLeft = b
	return 0
u:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	j = bA
	goto v
w:
	bC = base.B2i32(c == 0)
	if c == 0 {
		O = bC
		goto d
	}
	am = c & 3
	if am != 0 {
		O = am
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = base.B2i32(an&31 != 2)
	if an&31 != 2 {
		O = bD
		goto d
	}
	m.StepsLeft = b
	return h
d:
	k = O
	goto x
y:
	P = 0
	bF = m.G1
	if bF == 2 {
		goto N
	}
	e = h
	o = 2278
	C = c
	ap = P
O:
	bO = m.G1
	if bO == 2 {
		goto P
	}
	Q = P
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	i = ap
	ar = P
S:
	bX = m.G1
	if bX == 0 {
		goto T
	}
U:
	b2 = m.G1
	as = 0
	if base.B2i32(b2 == as)|base.B2i32(Q == as) != 0 {
		goto V
	}
W:
	b4 = m.G1
	if b4 == 0 {
		goto f
	}
g:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
	R = o
Y:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(Q == 1) != 0 {
		goto Z
	}
f:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
h:
	ci = m.G1
	if ci == 1 {
		y = h
		z = k
		A = 0
		goto a
	}
	goto z
N:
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
	e = bK
	o = bL
	C = bM
	ap = bN
	goto O
i:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = av
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	goto h
P:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	Q = bU
	goto Q
R:
	bW = m.G0
	aq = bW - 16
	m.G0 = aq
	i = aq
	ar = base.B2i32(e == 0)
	goto S
T:
	if ar != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if bY&30 != 2 {
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(e+80)))
	if bl == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	b1 = Fn3400(m, bl)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto g
	}
b:
	goto U
ab:
	bZ = *(*int32)(unsafe.Add(a, _consts[41]))
	if bZ != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	b0 = Fn6638(m)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto b
	}
	goto g
V:
	at = 1
	m.StepsLeft = b - 1
	Fn8493(m, e, o, C, at)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == at {
		au = o
		av = 0
		goto i
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	R = i + 4
	goto Y
Z:
	S = 1
	m.StepsLeft = b - 1
	Fn8493(m, e, 4672, R, S)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == S {
		au = R
		av = S
		goto i
	}
	goto f
aa:
	m.G0 = i + 16
	goto h
A:
	ck = m.G1
	if ck == 2 {
		goto ac
	}
	aw = n
	ax = n
	ay = c
ad:
	cs = m.G1
	if cs == 2 {
		goto ae
	}
	l = n
af:
	cz = m.G1
	if cz != 0 {
		goto ag
	}
	az = 0
ah:
	p = az
	E = ax
	d = ay
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if p != 0 {
		goto aj
	}
	aA = 1
ak:
	if aA != 0 {
		goto al
	}
	g = p
am:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(l == 1) != 0 {
		goto an
	}
	r = E
ao:
	dG = m.G1
	if r != 0 {
		goto ap
	}
	aT = 1
aq:
	if aT == 0 {
		a2 = r
		a3 = d
		goto ar
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(l == 2) != 0 {
		goto as
	}
	aU = r
at:
	dK = m.G1
	if dK == 0 {
		goto au
	}
	H = aU
av:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(l == 3) != 0 {
		goto aw
	}
	s = d
ax:
	ef = m.G1
	if ef == 0 {
		goto ay
	}
	a1 = H
az:
	eg = m.G1
	if eg == 0 {
		goto j
	}
	a2 = a1
	a3 = s
ar:
	eh = m.G1
	if eh == 0 {
		goto aA
	}
	aa = a3
aB:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(l == 4) != 0 {
		goto aC
	}
aD:
	el = m.G1
	if el == 0 {
		goto aE
	}
j:
	a4 = 1
	ev = m.G1
	if ev == a4 {
		y = h
		z = k
		A = a4
		goto a
	}
	goto B
ac:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	cq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aw = cq
	ax = cr
	ay = cp
	goto ad
c:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = w
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = v
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = u
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 12
	goto j
ae:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	l = cy
	goto af
ag:
	az = aw
	goto ah
aj:
	aA = cA
	goto ak
al:
	cB = m.G1
	aB = 0
	if base.B2i32(cB == aB)|base.B2i32(l == aB) != 0 {
		goto aF
	}
	q = p
aG:
	dc = m.G1
	if dc != 0 {
		goto e
	}
	if q == 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 0
e:
	g = q
	goto am
aF:
	U = 0
	cC = m.G1
	if cC == 2 {
		goto aH
	}
	aD = U
	V = U
aI:
	cJ = m.G1
	if cJ == 2 {
		goto aJ
	}
	W = U
aK:
	cQ = m.G1
	if cQ == 0 {
		goto aL
	}
	F = aD
aM:
	cS = m.G1
	aE = 0
	if base.B2i32(cS == aE)|base.B2i32(W == aE) != 0 {
		goto aN
	}
	f = F
aO:
	cV = m.G1
	if cV == 0 {
		goto aP
	}
	X = V
aQ:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(W == 1) != 0 {
		goto aR
	}
aS:
	c0 = m.G1
	if c0 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	db = m.G1
	if db == 1 {
		t = p
		u = E
		v = d
		w = 0
		goto c
	}
	q = aK
	goto aG
aH:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 8
	cG = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aC)))
	cI = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = cH
	V = cI
	goto aI
l:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aI
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aG
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	aK = 0
	goto k
aJ:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	W = cP
	goto aK
aL:
	cR = *(*int32)(unsafe.Add(a, _consts[56]))
	F = cR
	goto aM
aN:
	m.StepsLeft = b - 1
	cT = Fn4463(m, F, 8, 40)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		aG = F
		aH = V
		aI = 0
		goto l
	}
	f = cT
	goto aO
aP:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 2
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cW | 16777216
	X = f + 16
	goto aQ
aR:
	m.StepsLeft = b - 1
	cY = Fn7450(m, X, 17968592, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cZ = m.G1
	if cZ == aF {
		aG = f
		aH = X
		aI = aF
		goto l
	}
	goto aS
aT:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c1 | 32768
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	aK = f
	goto k
an:
	de = m.G1
	if de == 2 {
		goto aU
	}
	G = g
	Y = d
aV:
	dl = m.G1
	dm = m.G1
	if dm == 2 {
		goto aW
	}
	aM = 0
aX:
	if base.B2i32(dl == 0)|base.B2i32(aM == 0) != 0 {
		goto aY
	}
	aO = G
aZ:
	dv = m.G1
	if dv == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aS = 1
	dF = m.G1
	if dF == aS {
		t = g
		u = E
		v = d
		w = aS
		goto c
	}
	r = aR
	goto ao
aU:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(aL)))
	dk = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	G = dj
	Y = dk
	goto aV
a1:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aN
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = G
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = Y
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	aR = 0
	goto m
aW:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aM = ds
	goto aX
aY:
	aN = 0
	m.StepsLeft = b - 1
	dt = Fn4759(m, G, Y, aN)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto a1
	}
	aO = dt
	goto aZ
a0:
	if aO != 0 {
		goto a2
	}
	aP = 0
a3:
	aR = aP
	goto m
a2:
	aP = 6
	goto a3
ap:
	aT = dG
	goto aq
as:
	m.StepsLeft = b - 1
	dI = Fn4775(m, g, d, 6)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		t = g
		u = r
		v = d
		w = 2
		goto c
	}
	aU = dI
	goto at
au:
	dL = *(*int32)(unsafe.Add(a, _consts[57]))
	H = dL
	goto av
aw:
	dN = m.G1
	if dN == 2 {
		goto a4
	}
	I = d
	Z = H
a5:
	dU = m.G1
	dV = m.G1
	if dV == 2 {
		goto a6
	}
	aW = 0
a7:
	if base.B2i32(dU == 0)|base.B2i32(aW == 0) != 0 {
		goto a8
	}
	aX = I
a9:
	d4 = m.G1
	if d4 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ee = m.G1
	if ee == 1 {
		t = g
		u = H
		v = d
		w = 3
		goto c
	}
	s = aZ
	goto ax
a4:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 8
	dR = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aV)))
	dT = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	I = dS
	Z = dT
	goto a5
bb:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = I
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = Z
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	aZ = 0
	goto n
a6:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aW = d1
	goto a7
a8:
	m.StepsLeft = b - 1
	d2 = Fn8485(m, I, Z, 2)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto bb
	}
	aX = d2
	goto a9
ba:
	aZ = aX
	goto n
ay:
	a0 = base.B2i32(s != 2)
	if s != 2 {
		p = g
		E = a0
		d = s
		goto ai
	}
	a1 = a0
	goto az
aA:
	ei = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = ei
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16808785, 0)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		t = g
		u = a2
		v = aa
		w = 4
		goto c
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ex = m.G1
	if ex == 2 {
		goto bc
	}
	J = c
	ac = 3537
bd:
	eE = m.G1
	eF = m.G1
	if eF == 2 {
		goto be
	}
	a6 = 0
bf:
	if base.B2i32(eE == 0)|base.B2i32(a6 == 0) != 0 {
		goto bg
	}
	a7 = J
bh:
	eO = m.G1
	if eO == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eY = m.G1
	if eY == 1 {
		y = h
		z = k
		A = 2
		goto a
	}
	x = a9
	goto D
bc:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(a5)))
	eD = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	J = eC
	ac = eD
	goto bd
bj:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = J
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ac
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 8
	a9 = 0
	goto o
be:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	a6 = eL
	goto bf
bg:
	m.StepsLeft = b - 1
	eM = Fn8485(m, J, ac, 2)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto bj
	}
	a7 = eM
	goto bh
bi:
	a9 = a7
	goto o
E:
	e0 = m.G1
	if e0 == 2 {
		goto bk
	}
	K = c
	ad = 3553
bl:
	e7 = m.G1
	e8 = m.G1
	if e8 == 2 {
		goto bm
	}
	bb = 0
bn:
	if base.B2i32(e7 == 0)|base.B2i32(bb == 0) != 0 {
		goto bo
	}
	bc = K
bp:
	fh = m.G1
	if fh == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fr = m.G1
	if fr == 1 {
		y = x
		z = k
		A = 3
		goto a
	}
	ae = be
	goto F
bk:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	K = e5
	ad = e6
	goto bl
br:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = K
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ad
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 8
	be = 0
	goto p
bm:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	bb = fe
	goto bn
bo:
	m.StepsLeft = b - 1
	ff = Fn8485(m, K, ad, 2)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto br
	}
	bc = ff
	goto bp
bq:
	be = bc
	goto p
G:
	bf = x
	goto H
I:
	bg = fs
	goto J
K:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(j == 4) != 0 {
		goto bs
	}
bt:
	goto L
bs:
	bh = 2
	fv = m.G1
	if fv == bh {
		goto bu
	}
	L = c
	ag = 3553
	ah = bh
bv:
	fD = m.G1
	if fD == 2 {
		goto bw
	}
	ai = 0
bx:
	fK = m.G1
	bi = 0
	if base.B2i32(fK == bi)|base.B2i32(ai == bi) != 0 {
		goto by
	}
bz:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(ai == 1) != 0 {
		goto bA
	}
bB:
	fP = m.G1
	if fP == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fZ = m.G1
	if fZ == 1 {
		y = x
		z = ae
		A = 4
		goto a
	}
	goto bt
bu:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	fB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	L = fA
	ag = fB
	ah = fC
	goto bv
r:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = bk
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = L
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	goto q
bw:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	ai = fJ
	goto bx
by:
	m.StepsLeft = b - 1
	Fn8498(m, L)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		bk = 0
		goto r
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	fN = Fn8501(m, L, ag, ah)
	a = m.M
	b = m.StepsLeft
	bj = 1
	fO = m.G1
	if fO == bj {
		bk = bj
		goto r
	}
	goto bB
M:
	m.StepsLeft = b
	return c
}
func Fn4300(m *base.Module, l0 int32, l1 int32) int32 {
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
	b1 = Fn3568(m, I)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if b4 <= aG {
		aa = 0
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aG<<4)+uint32(_consts[28])))
	aa = b5
j:
	aI = aa
	goto i
w:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[58]))
	if aK < aJ {
		J = aJ
		goto k
	}
	aL = aK & 16777215
	ch = *(*int32)(unsafe.Add(a, _consts[27]))
	if ch <= aL {
		J = 0
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[28])))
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
	cB = Fn7556(m, L, ac, ad, aN, 2)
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
	*(*int32)(unsafe.Add(a, _consts[59])) = 58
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
	n = 16930168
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
	Fn9730(m)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aI
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	a5 = Fn9834(m, n, 61)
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
	aj = *(*int32)(unsafe.Add(a, _consts[60]))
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
	db = Fn9842(m, n, ak, ai)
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
	dv = Fn7528(m, i, o)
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
	dA = *(*int32)(unsafe.Add(a, _consts[58]))
	S = dA
	ar = aq
	goto N
aS:
	dz = *(*int32)(unsafe.Add(a, uint32(bl)))
	aq = dz
	goto aT
O:
	m.StepsLeft = b - 1
	dC = Fn3597(m, i, S)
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
	dG = *(*int32)(unsafe.Add(a, _consts[3]))
	as = dG
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, as, 16786325, B)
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
func Fn4577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, at, au, av, aw, ax, q, ay, az, aA, aB, e, r, c, S, aC int32
	var aD, aE, aF, aG, aH, aI, i, aJ, T, aK, aL, z, aM, aN, j, aO int32
	var aP, aQ, U, aR, A, B, V, f, g, d, W, C, aS, X, D, aT int32
	var aU, aV, aW, aX, Y, aY, aZ, Z, aa, a0, a1, E, a2, h, a3, ab int32
	var a4, a5, a6, F, a7, s, a8, a9, ba, bb, bc, t, bd, be, bf, bg int32
	var ac, ad, ae, af, bh, bi, bj, bk, bl, bm, bn, ag, bo, bp, G, H int32
	var ah, I, ai, bq, u, br, J, bs, bt, K, L, bu, aj, N, k, l int32
	var bv, ak, al, bw, am, bx, an, v, w, by, ao, bz, ap, bA, bB, bC int32
	var bD, aq, ar, bE, bF, bG, bH, bI, bJ, bK, bL, x, bM, bN, bO, bP int32
	var bQ, bR, O, bS, P, bT, bU, bV, bW, bX, Q, bY, as, bZ, b0, b1 int32
	var n, o, p, b2, b3, b4, b5, b6, b7, y, b8, b9, ca int32
	R = 0
	at = m.G1
	if at == 2 {
		goto i
	}
	e = l0
	r = l1
	c = l4
	S = R
j:
	aC = m.G1
	if aC == 2 {
		goto k
	}
	i = R
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	d = r
	W = l2
	C = S
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
p:
	aZ = m.G1
	Z = 0
	if base.B2i32(aZ == Z)|base.B2i32(i == Z) != 0 {
		goto q
	}
	E = d
r:
	a2 = m.G1
	if a2 == 0 {
		F = E
		goto s
	}
	h = E
d:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	F = h
s:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	O = F
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	as = c
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 4) != 0 {
		goto D
	}
a:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
i:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e = ay
	r = az
	c = aA
	S = aB
	goto j
c:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = p
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = C
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	m.StepsLeft = b
	return
k:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	i = aI
	goto l
m:
	T = e + 12
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if r|c != 0 {
		goto G
	}
H:
	if c != 0 {
		goto I
	}
	if r != 0 {
		goto J
	}
	A = 41984
K:
	if l2 != 0 {
		goto L
	}
	B = A & 74752
M:
	if l3 != 0 {
		goto N
	}
	V = B & 99328
O:
	f = V
	g = l5
b:
	d = f
	W = base.B2i32(g == 0)
	C = aK
	goto n
G:
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aL)
	goto H
I:
	z = *(*int32)(unsafe.Add(a, _consts[43]))
	aM = *(*int32)(unsafe.Add(a, _consts[41]))
	if aM != 0 {
		goto P
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z+24)))
	if aN != 1 {
		f = 238592
		g = 1
		goto b
	}
P:
	j = 238592
	aO = *(*int32)(unsafe.Add(a, uint32(z+584)))
	if aO != 0 {
		goto Q
	}
	aP = *(*int32)(unsafe.Add(a, _consts[61]))
	if aP != 0 {
		goto R
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if aQ&1 != 0 {
		goto S
	}
	U = *(*int32)(unsafe.Add(a, uint32(z+32)))
	if U == 0 {
		f = j
		g = l5
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(U+332)))
	if aR == 0 {
		f = j
		g = l5
		goto b
	}
	f = j
	g = 1
	goto b
Q:
	f = j
	g = 1
	goto b
R:
	f = j
	g = 1
	goto b
S:
	f = j
	g = 1
	goto b
J:
	A = 107520
	goto K
L:
	B = A
	goto M
N:
	V = B
	goto O
o:
	if W != 0 {
		h = d
		goto d
	}
	X = 106496
	if d&X != X {
		h = d
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[43]))
	aT = *(*int32)(unsafe.Add(a, _consts[41]))
	if aT == 0 {
		goto T
	}
U:
	aV = *(*int32)(unsafe.Add(a, uint32(D+584)))
	if aV != 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, _consts[61]))
	if aW != 0 {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if aX&1 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D+32)))
	if Y == 0 {
		h = d
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Y+332)))
	if aY == 0 {
		h = d
		goto d
	}
e:
	goto p
T:
	aU = *(*int32)(unsafe.Add(a, uint32(D+24)))
	if aU != 1 {
		goto e
	}
	goto U
q:
	aa = 0
	m.StepsLeft = b - 1
	a0 = Fn4581(m, e, d, c, aa)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		n = d
		o = c
		p = aa
		goto c
	}
	E = a0
	goto r
t:
	m.StepsLeft = b - 1
	Fn4497(m, e)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a4 = m.G1
	if a4 == ab {
		n = h
		o = c
		p = ab
		goto c
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn4558(m, e, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		n = h
		o = c
		p = 2
		goto c
	}
	goto w
x:
	s = 0
	a8 = m.G1
	if a8 == 2 {
		goto V
	}
	ac = e
	ad = s
	ae = s
	af = s
W:
	bh = m.G1
	if bh == 2 {
		goto X
	}
	ag = s
Y:
	bo = m.G1
	if bo == 0 {
		goto Z
	}
	aj = ac
	N = ad
	k = ae
	l = af
aa:
	bv = m.G1
	if bv == 0 {
		goto ab
	}
	an = aj
	v = N
ac:
	w = an
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = m.G1
	if by == 0 {
		goto ae
	}
af:
	bz = m.G1
	ap = 0
	if base.B2i32(bz == ap)|base.B2i32(ag == ap) != 0 {
		goto ag
	}
ah:
	bB = m.G1
	if bB == 0 {
		goto ai
	}
aj:
	bD = m.G1
	if bD == 0 {
		goto ak
	}
f:
	bF = m.G1
	if bF == 0 {
		goto al
	}
g:
	bP = m.G1
	if bP == 1 {
		n = F
		o = c
		p = 3
		goto c
	}
	goto y
V:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	be = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ac = bd
	ad = be
	ae = bg
	af = bf
	goto W
am:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	goto g
X:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ag = bn
	goto Y
Z:
	bp = m.G0
	G = bp - 16
	m.G0 = G
	H = 0
	ah = *(*int32)(unsafe.Add(a, _consts[41]))
	if ah == H {
		goto an
	}
	u = ah
ao:
	if u != 0 {
		goto ap
	}
aq:
	J = u
h:
	m.StepsLeft = b - 1
	bs = Fn4448(m, J)
	a = m.M
	b = m.StepsLeft
	K = bs
ar:
	L = K + 476
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	aj = L
	N = bu
	k = K
	l = G
	goto aa
as:
	bt = *(*int32)(unsafe.Add(a, uint32(u+328)))
	K = bt
	goto ar
an:
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = I
	if I == 0 {
		J = H
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if ai == 0 {
		J = H
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	u = bq
	goto ao
ap:
	br = *(*int32)(unsafe.Add(a, _consts[42]))
	if br == 0 {
		goto as
	}
	goto aq
ab:
	if N != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	al = ak + 20
	bw = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bw | 2
	am = k + 552
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bx
	v = am
	goto ac
ae:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if w == ao {
		goto aj
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4483(m, k, w)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto am
	}
	goto ah
ai:
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	w = bC
	goto ad
ak:
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aq
	ar = aq + 20
	bE = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE & -3
	*(*int32)(unsafe.Add(a, uint32(k+476))) = 0
	goto f
al:
	m.G0 = l + 16
	goto g
z:
	bR = *(*int32)(unsafe.Add(a, _consts[63]))
	O = base.B2i32(bR == 0)
	goto A
B:
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[43]))
	bT = *(*int32)(unsafe.Add(a, _consts[41]))
	if bT == 0 {
		goto at
	}
au:
	bV = *(*int32)(unsafe.Add(a, uint32(P+584)))
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[61]))
	if bW != 0 {
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if bX&1 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P+32)))
	if Q != 0 {
		goto av
	}
aw:
	as = Q
	goto C
at:
	bU = *(*int32)(unsafe.Add(a, uint32(P+24)))
	if bU != 1 {
		goto a
	}
	goto au
av:
	bY = *(*int32)(unsafe.Add(a, uint32(Q+332)))
	if bY != 0 {
		goto a
	}
	goto aw
D:
	m.StepsLeft = b - 1
	Fn4582(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		n = O
		o = as
		p = 4
		goto c
	}
	goto a
E:
	*(*uint8)(unsafe.Add(a, uint32(e+12))) = uint8(C)
	goto F
}
func Fn4594(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, I, J, K, L, N, f, O, P, Q, R, c, k, l, r, S int32
	var T, U, V, W, X, Y, n, Z, aa, s, t, e, ab, o, u, p int32
	var v, ac, g, ad, h, ae, af, w, ag, ah, ai, aj, x, ak, y, al int32
	var z, am, an, ao, ap, A, B, aq, ar, as, at, q, C, au, D, E int32
	var av, F, b, aw, G, ax, ay, H, az, aA, aB, aC, aD, aE, i, aF int32
	var aG, aH int32
	j = 0
	I = m.G1
	if I == 2 {
		goto g
	}
	c = l0
	k = l1
	l = l2
	r = j
h:
	S = m.G1
	if S == 2 {
		goto i
	}
	n = j
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	t = j
	e = r
l:
	ab = m.G1
	if ab == 0 {
		goto m
	}
n:
	ap = m.G1
	A = 0
	if base.B2i32(ap == A)|base.B2i32(n == A) != 0 {
		goto o
	}
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
r:
	as = m.G1
	if as == 0 {
		goto s
	}
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
v:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	m.StepsLeft = d
	return
g:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = O
	k = R
	l = P
	r = Q
	goto h
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = H
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 16
	m.StepsLeft = d
	return
i:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto j
k:
	aa = m.G0
	s = aa - 16
	m.G0 = s
	t = base.B2i32(c == 0)
	e = s
	goto l
m:
	if t != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	o = 0
	u = *(*int32)(unsafe.Add(a, _consts[41]))
	if u == o {
		goto x
	}
	g = u
y:
	if g != 0 {
		goto z
	}
A:
	h = g
d:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if ae == 1 {
		goto B
	}
C:
	if h == 0 {
		goto D
	}
	x = h + 328
E:
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ak
F:
	z = y
G:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if am == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+36)))
	if z != ao {
		goto r
	}
b:
	goto n
H:
	al = *(*int32)(unsafe.Add(a, uint32(g+328)))
	z = al
	goto G
x:
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	if p == 0 {
		h = o
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(p+28)))
	if v == 0 {
		h = o
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v+12)))
	g = ac
	goto y
z:
	ad = *(*int32)(unsafe.Add(a, _consts[42]))
	if ad == 0 {
		goto H
	}
	goto A
B:
	af = *(*int32)(unsafe.Add(a, _consts[43]))
	w = af + 616
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if ag != 0 {
		x = w
		goto E
	}
	goto C
D:
	ah = *(*int32)(unsafe.Add(a, _consts[43]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+32)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+328)))
	y = aj
	goto F
o:
	B = 1
	m.StepsLeft = d - 1
	Fn4591(m, c, k, l, B)
	a = m.M
	d = m.StepsLeft
	aq = m.G1
	if aq == B {
		H = 0
		goto c
	}
	goto p
q:
	m.G0 = e + 16
	m.StepsLeft = d
	return
s:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	C = at & 31
I:
	switch C {
	case 0:
		F = 16930049
		goto f
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto P
	case 8:
		goto Q
	case 9:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	case 13:
		goto V
	case 14:
		goto W
	case 15:
		goto X
	default:
	case 17:
		goto Y
	case 18:
		goto Z
	case 19:
		goto aa
	case 20:
		goto ab
	case 21:
		goto ac
	case 22:
		goto ad
	case 26:
		goto ae
	case 28:
		goto af
	case 29:
		goto ag
	case 30:
		goto ah
	}
	b = 16837158
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	goto t
f:
	b = F
	goto a
ai:
	av = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[64])))
	F = av
	goto f
e:
	q = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(q) <= 5)&(int32(base.Ui32(int32(43))>>(uint(q)%32))&1) != 0 {
		goto ai
	}
	C = c&1 | 20
	goto I
U:
	if c == 0 {
		goto aj
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = *(*int32)(unsafe.Add(a, uint32(au&-2)))
	if D != 0 {
		goto ak
	}
	E = 16937949
al:
	b = E
	goto a
ag:
	b = 16930895
	goto a
ah:
	b = 16936521
	goto a
af:
	b = 16918474
	goto a
ae:
	b = 16922946
	goto a
ad:
	b = 16928763
	goto a
ac:
	b = 16925460
	goto a
ab:
	b = 16925686
	goto a
aa:
	b = 16929653
	goto a
Z:
	b = 16929284
	goto a
Y:
	b = 16926050
	goto a
X:
	b = 16926758
	goto a
W:
	b = 16914471
	goto a
V:
	b = 16927518
	goto a
T:
	b = 16930603
	goto a
S:
	b = 16925469
	goto a
R:
	b = 16917447
	goto a
Q:
	b = 16927486
	goto a
P:
	b = 16914181
	goto a
O:
	b = 16922629
	goto a
N:
	b = 16927898
	goto a
M:
	b = 16917587
	goto a
L:
	b = 16930526
	goto a
K:
	b = 16918418
	goto a
J:
	b = 16917571
	goto a
aj:
	b = 16937949
	goto a
ak:
	E = D
	goto al
u:
	m.StepsLeft = d - 1
	Fn4013(m, 16821391, e)
	a = m.M
	d = m.StepsLeft
	G = 1
	ax = m.G1
	if ax == G {
		H = G
		goto c
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4786(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ao, ap, aq, ar, as, k, at, au, av, aw, ax, d, F, L, N int32
	var O, ay, az, aA, aB, aC, aD, aE, l, aF, aG, P, Q, R, S, aH int32
	var T, U, e, f, G, aI, V, W, aJ, aK, aL, aM, aN, X, aO, aP int32
	var q, Y, aQ, aR, aS, aT, aU, aV, aW, Z, aX, aY, H, aZ, aa, a0 int32
	var a1, ab, a2, a3, a4, a5, a6, a7, a8, ac, a9, ba, bb, ad, bc, c int32
	var bd, h, be, bf, bg, ae, af, bh, ag, bi, bj, bk, bl, g, r, bm int32
	var ah, s, t, u, bn, bo, n, ai, v, w, bp, bq, br, bs, bt, i int32
	var aj, I, ak, bu, J, x, y, bv, bw, o, z, al, K, am, an, bx int32
	var by, bz, A, B, C, D, E, bA, bB, bC, bD, bE, bF, p, bG, bH int32
	var bI int32
	j = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	d = l0
	F = j
	L = j
	N = j
	O = j
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	l = j
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	e = L
	f = N
	G = O
k:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(l == V) != 0 {
		goto l
	}
	c = F
m:
	bd = m.G1
	if bd != 0 {
		goto n
	}
	h = base.B2i32(e == 0)
o:
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto p
	}
	if h != 0 {
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ae = bg & 128
q:
	if ae != 0 {
		goto r
	}
	af = 1
s:
	if af != 0 {
		goto t
	}
u:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	al = d
y:
	K = al
	am = e
	an = h
z:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
d:
	bz = m.G1
	if bz == 0 {
		goto B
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
	d = at
	F = ax
	L = au
	N = av
	O = aw
	goto g
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = E
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = D
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 20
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
	l = aE
	goto i
j:
	aG = m.G0
	P = aG - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&32768 == 0 {
		goto C
	}
	S = d + 28
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	T = S
	U = aH
D:
	e = U
	f = P
	G = T
	goto k
C:
	R = int32(uint32(Q) >> 16)
	T = R
	U = R & 15
	goto D
l:
	W = 0
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	q = e
	Y = W
F:
	aQ = m.G1
	if aQ == 2 {
		goto G
	}
	Z = W
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	H = Y
J:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(Z == aa) != 0 {
		goto K
	}
	ab = q
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = m.G1
	if bc == 1 {
		A = d
		B = F
		C = e
		D = G
		E = 0
		goto a
	}
	c = ad
	goto m
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	q = aO
	Y = aP
	goto F
N:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = H
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	ad = 0
	goto e
G:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	Z = aW
	goto H
I:
	aY = *(*int32)(unsafe.Add(a, _consts[40]))
	H = aY
	goto J
K:
	m.StepsLeft = b - 1
	a0 = Fn3063(m, H, q)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto N
	}
	ab = a0
	goto L
M:
	ad = ab
	goto e
n:
	h = G
	goto o
p:
	ae = h
	goto q
r:
	af = be
	goto s
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(l == 1) != 0 {
		goto O
	}
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	goto u
O:
	m.StepsLeft = b - 1
	Fn4544(m, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bi = m.G1
	if bi == ag {
		A = d
		B = c
		C = e
		D = h
		E = ag
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bk&32 != 0 {
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	g = bl
S:
	r = e << 2
	if r == 0 {
		v = g
		w = r
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = int32(uint32(bm)>>20) & 15
	if ah == 0 {
		v = g
		w = r
		goto b
	}
	s = 1
	t = g
	u = d + 24
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(s+(d+16)-1))))
	if bn != 0 {
		goto U
	}
	n = t
V:
	if uint32(ah) <= uint32(s) {
		v = n
		w = u
		goto b
	}
	ai = u + 8
	if n != g+r {
		s = s + 1
		t = n
		u = ai
		goto T
	}
	v = n
	w = ai
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	K = (v - g) >> 2
	am = w
	an = g
	goto z
R:
	g = c + 12
	goto S
U:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	n = t + 4
	goto V
v:
	m.StepsLeft = b - 1
	Fn4544(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		A = d
		B = c
		C = e
		D = h
		E = 2
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bs&32 != 0 {
		goto W
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+20)))
	i = bt
X:
	aj = e << 2
	if aj == 0 {
		z = i
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if uint32(ak) <= uint32(I) {
		z = i
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+36)))
	J = I + 1
	x = bu + I*12
	y = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if bv != -1 {
		goto Z
	}
	o = y
aa:
	if uint32(ak) <= uint32(J) {
		z = o
		goto c
	}
	if o != aj+i {
		J = J + 1
		x = x + 12
		y = o
		goto Y
	}
	z = o
c:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	al = (z - i) >> 2
	goto y
W:
	i = c + 12
	goto X
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(x+8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	o = y + 4
	goto aa
A:
	m.StepsLeft = b - 1
	Fn3095(m, c, K)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		A = K
		B = c
		C = am
		D = an
		E = 3
		goto a
	}
	goto d
B:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
}
func Fn4873(m *base.Module, l0 int32) int32 {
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
	bT = Fn8588(m, bS)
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
	aJ = Fn8605(m, bW)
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
	bZ = Fn7945(m, S)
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
	ap = 2770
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
	ck = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	aq = ck
	goto ad
ae:
	m.StepsLeft = b - 1
	cm = Fn3843(m, V, am, an, ao, ap, aq)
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
	cB = *(*int32)(unsafe.Add(a, _consts[56]))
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
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	c1 = Fn4460(m, L, r, aa, a2, ab, au)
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
	Fn4461(m, j)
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
	dm = Fn4805(m, 0)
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
	dv = Fn4858(m, i, e)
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
	dA = Fn8779(m, 2, g)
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
	dE = Fn4775(m, h, e, n)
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
func Fn4875(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cE, cF, cG, cH, cI, u, cJ, cK, cL, cM, cN, a3, ap, aq, E int32
	var a4, cO, cP, cQ, cR, cS, cT, cU, c, cV, cW, a5, cX, F, k, cY int32
	var G, cZ, a6, v, c0, c1, c2, c3, c4, H, c5, c6, c7, c8, I, a7 int32
	var a8, a9, c9, da, db, dc, dd, de, df, ba, dg, dh, ar, bb, bc, bd int32
	var be, bf, di, J, dj, bg, K, bh, L, dk, bi, dl, bj, bk, bl, bm int32
	var bn, dm, as, at, dn, bo, do, dp, dq, dr, ds, dt, du, dv, N, dw int32
	var dx, dy, dz, bp, dA, dB, bq, o, O, P, dC, br, bs, dD, p, bt int32
	var Q, au, av, dE, aw, dF, dG, dH, dI, dJ, R, dK, dL, dM, dN, S int32
	var ax, bu, bv, dO, dP, dQ, dR, dS, dT, dU, bw, dV, dW, dX, ay, az int32
	var dY, bx, dZ, d0, by, d1, d2, d3, d4, d5, d6, d7, T, d8, d9, ea int32
	var bz, bA, eb, bB, l, aA, q, ec, ed, U, ee, ef, aB, eg, bC, eh int32
	var bD, V, w, ei, bE, ej, aC, ek, el, em, en, eo, bF, ep, eq, aD int32
	var bG, er, aE, es, et, eu, ev, ew, ex, ey, ez, bH, eA, eB, aF, eC int32
	var bI, eD, eE, aG, eF, eG, eH, eI, eJ, eK, bJ, eL, eM, eN, bK, eO int32
	var W, eP, eQ, eR, d, eS, bL, bM, eT, eU, bN, r, aH, eV, aI, eW int32
	var eX, eY, eZ, e0, bO, e1, e2, aJ, bP, e3, aK, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, bQ, fc, fd, aL, fe, bR, ff, fg, aM, fh, fi, fj, fk int32
	var fl, fm, bS, fn, fo, fp, bT, fq, j, fr, fs, X, ft, Y, fu, x int32
	var fv, fw, fx, fy, fz, Z, fA, fB, fC, fD, aa, bU, bV, bW, fE, fF int32
	var fG, fH, fI, fJ, fK, bX, fL, fM, aN, bY, bZ, b0, b1, b2, fN, ab int32
	var fO, b3, ac, b4, ad, fP, b5, fQ, b6, b7, b8, b9, ca, fR, aO, aP int32
	var fS, cb, fT, fU, fV, fW, fX, fY, fZ, f0, ae, f1, f2, f3, f4, s int32
	var f5, y, f6, f7, f8, f9, ga, gb, gc, n, gd, ge, gf, gg, gh, gi int32
	var gj, gk, cc, gl, gm, cd, aQ, gn, aR, ce, aS, aT, gp, cf, gq, cg int32
	var z, gr, gs, gt, gu, gv, ch, gw, gx, gy, gz, gA, aU, gB, A, gC int32
	var gD, af, gE, gF, gG, gH, gI, ag, gJ, gK, gL, gM, ah, aV, aW, aX int32
	var gN, gO, gP, gQ, gR, gS, gT, aY, gU, gV, ai, gW, ci, cj, gX, gY int32
	var B, gZ, g0, g1, g2, aZ, a0, a1, g3, g4, ck, g5, cl, g6, cm, cn int32
	var co, cp, cq, g7, g8, g9, ha, hb, hc, aj, hd, he, hf, cr, hg, cs int32
	var ak, hh, hi, al, hj, hk, a2, hl, ct, hm, hn, ho, hp, C, hq, hr int32
	var hs, ht, cu, hu, hv, hw, hx, hy, cv, hz, hA, am, cw, hB, hC, hD int32
	var hE, hF, hG, hH, cx, hI, hJ, an, ao, hK, cy, hL, hM, cz, hN, hO int32
	var hP, hQ, hR, hS, hT, cA, hU, hV, hW, cB, hX, cC, cD, hY, e, f int32
	var g, h, i, hZ, h0, h1, h2, h3, h4, D, h5, h6, h7 int32
	_ = hr
	t = 0
	cE = m.G1
	if cE == 2 {
		goto u
	}
	a3 = l0
	ap = t
	aq = t
	E = t
	a4 = t
v:
	cO = m.G1
	if cO == 2 {
		goto w
	}
	c = t
x:
	cV = m.G1
	if cV == 0 {
		goto y
	}
	F = a3
	k = a4
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	G = F
B:
	cZ = m.G1
	a6 = 0
	if base.B2i32(cZ == a6)|base.B2i32(c == a6) != 0 {
		goto C
	}
D:
	bp = G
E:
	dA = m.G1
	if dA == 0 {
		goto F
	}
	o = bp
	O = ap
	P = aq
G:
	dC = m.G1
	if dC == 0 {
		goto H
	}
	Q = O
	au = P
	av = E
I:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(c == 1) != 0 {
		goto J
	}
	bB = Q
K:
	l = bB
	aA = au
	q = av
d:
	ec = m.G1
	if ec == 0 {
		goto L
	}
	V = o
	w = aA
M:
	ei = m.G1
	if w != 0 {
		goto N
	}
	bE = 1
O:
	if bE != 0 {
		goto P
	}
	cD = V
Q:
	hY = m.G1
	if hY == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 20
	cI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a3 = cJ
	ap = cN
	aq = cK
	E = cL
	a4 = cM
	goto v
a:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = i
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 20
	m.StepsLeft = b
	return 0
w:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	c = cU
	goto x
y:
	cW = m.G0
	a5 = cW - 16
	m.G0 = a5
	cX = *(*int32)(unsafe.Add(a, _consts[41]))
	F = cX
	k = a5
	goto z
A:
	if F != 0 {
		bp = F
		goto E
	}
	G = k + 8
	goto B
C:
	v = 0
	c0 = m.G1
	if c0 == 2 {
		goto S
	}
	I = G
	a7 = v
	a8 = v
	a9 = v
T:
	c9 = m.G1
	if c9 == 2 {
		goto U
	}
	ba = v
V:
	dg = m.G1
	if dg == 0 {
		goto W
	}
	bg = v
	K = a7
	bh = a8
	L = a9
X:
	dk = m.G1
	if dk == 0 {
		goto Y
	}
	at = bh
Z:
	dn = m.G1
	bo = 0
	if base.B2i32(dn == bo)|base.B2i32(ba == bo) != 0 {
		goto aa
	}
e:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
f:
	dz = m.G1
	if dz == 1 {
		e = G
		f = ap
		g = aq
		h = E
		i = 0
		goto a
	}
	goto D
S:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(H)))
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = c5
	a7 = c8
	a8 = c6
	a9 = c7
	goto T
ac:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	goto f
U:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	ba = df
	goto V
W:
	dh = m.G0
	ar = dh - 16
	m.G0 = ar
	bb = *(*int32)(unsafe.Add(a, _consts[43]))
	bc = *(*int32)(unsafe.Add(a, _consts[41]))
	if bc != 0 {
		J = bc
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bd
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(bd+28)))
	if bf == be {
		J = be
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	J = di
g:
	dj = *(*int32)(unsafe.Add(a, uint32(bb+44)))
	bg = base.B2i32(J != dj)
	K = ar
	bh = J
	L = bb
	goto X
Y:
	if bg == 0 {
		goto ad
	}
	bk = *(*int32)(unsafe.Add(a, _consts[41]))
	if bk != 0 {
		as = bk
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bl
	bm = 0
	bn = *(*int32)(unsafe.Add(a, uint32(bl+28)))
	if bn == bm {
		as = bm
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	as = dm
h:
	at = as
	goto Z
ad:
	bi = L + 48
	dl = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = dl + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	goto e
aa:
	m.StepsLeft = b - 1
	Fn9086(m, at, L, I)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto ac
	}
	goto e
ab:
	m.G0 = K + 16
	goto f
F:
	dB = *(*int32)(unsafe.Add(a, _consts[60]))
	bq = *(*int32)(unsafe.Add(a, uint32(dB)))
	o = bq
	O = 2
	P = base.B2i32(bq == 0)
	goto G
H:
	if P != 0 {
		l = O
		aA = P
		q = E
		goto d
	}
	br = 61
	m.StepsLeft = b - 1
	bs = Fn9834(m, o, br)
	a = m.M
	b = m.StepsLeft
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if dD == br {
		goto ae
	}
	p = 0
af:
	bt = base.B2i32(p == 0)
	if p == 0 {
		l = O
		aA = p
		q = bt
		goto d
	}
	Q = p - o
	au = p
	av = bt
	goto I
ae:
	p = bs
	goto af
J:
	aw = 0
	dF = m.G1
	if dF == 2 {
		goto ag
	}
	S = o
	ax = Q
	bu = aw
	bv = aw
ah:
	dO = m.G1
	if dO == 2 {
		goto ai
	}
	bw = aw
aj:
	dV = m.G1
	if dV == 0 {
		goto ak
	}
	ay = bu
	az = bv
al:
	dY = m.G1
	bx = 0
	if base.B2i32(dY == bx)|base.B2i32(bw == bx) != 0 {
		goto am
	}
	by = S
an:
	d1 = m.G1
	if d1 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bA = 1
	eb = m.G1
	if eb == bA {
		e = o
		f = Q
		g = au
		h = av
		i = bA
		goto a
	}
	bB = bz
	goto K
ag:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	dL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dK
	ax = dL
	bu = dN
	bv = dM
	goto ah
ap:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	bz = 0
	goto i
ai:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bw = dU
	goto aj
ak:
	dW = *(*int32)(unsafe.Add(a, _consts[26]))
	dX = *(*int32)(unsafe.Add(a, _consts[19]))
	ay = dX
	az = dW
	goto al
am:
	m.StepsLeft = b - 1
	dZ = Fn7527(m, ay, S, ax, az)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto ap
	}
	by = dZ
	goto an
ao:
	bz = by
	goto i
L:
	ed = *(*int32)(unsafe.Add(a, _consts[41]))
	if ed == 0 {
		goto aq
	}
ar:
	bD = 2
	V = bD
	w = base.B2i32(l == bD)
	goto M
aq:
	U = *(*int32)(unsafe.Add(a, _consts[43]))
	ee = *(*int32)(unsafe.Add(a, uint32(U+184)))
	ef = *(*int32)(unsafe.Add(a, uint32(U+44)))
	if ee == ef {
	}
	aB = U + 48
	eg = *(*int32)(unsafe.Add(a, uint32(aB)))
	bC = eg - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bC
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bC
	eh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eh == 0 {
		goto as
	}
at:
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(U+44))) = 0
	goto at
N:
	bE = ei
	goto O
P:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(c == 2) != 0 {
		goto au
	}
	W = V
av:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(c == 3) != 0 {
		goto aw
	}
	d = l
ax:
	eS = m.G1
	if eS == 0 {
		goto ay
	}
	r = W
	aH = w
az:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 4) != 0 {
		goto aA
	}
	j = aH
aB:
	fr = m.G1
	if fr == 0 {
		goto aC
	}
	X = q
aD:
	ft = m.G1
	if ft == 0 {
		goto aE
	}
	Y = X
aF:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(c == 5) != 0 {
		goto aG
	}
aH:
	s = Y
aI:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(c == 6) != 0 {
		goto aJ
	}
	A = r
aK:
	gC = m.G1
	if gC|A != 0 {
		goto aL
	}
	ak = 2
aM:
	hh = m.G1
	if hh == 0 {
		goto aN
	}
aO:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(c == 8) != 0 {
		goto aP
	}
	C = ak
aQ:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(c == 9) != 0 {
		goto aR
	}
aS:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(c == 10) != 0 {
		goto aT
	}
	cC = C
aU:
	cD = cC
	goto Q
au:
	aC = 0
	ek = m.G1
	if ek == 2 {
		goto aV
	}
	aD = aC
	bG = aC
aW:
	er = m.G1
	if er != 0 {
		goto aX
	}
	aE = 0
aY:
	es = m.G1
	et = m.G1
	if et == 2 {
		goto aZ
	}
	bH = aC
a0:
	if base.B2i32(es == 0)|base.B2i32(bH == 0) != 0 {
		goto a1
	}
	aF = aD
a2:
	eC = m.G1
	if eC == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eO = m.G1
	if eO == 1 {
		e = V
		f = l
		g = w
		h = q
		i = 2
		goto a
	}
	W = bK
	goto av
aV:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bF)))
	eq = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aD = eq
	bG = ep
	goto aW
a4:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aE
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aD
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	bK = 0
	goto j
aX:
	aE = bG
	goto aY
aZ:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bH = ez
	goto a0
a1:
	m.StepsLeft = b - 1
	eA = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto a4
	}
	aF = eA
	goto a2
a3:
	if aF < 0 {
		aG = aE
		goto k
	}
	bI = aF & 16777215
	eD = *(*int32)(unsafe.Add(a, _consts[27]))
	if eD <= bI {
		aG = 0
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[28])))
	aG = eE
k:
	bK = aG
	goto j
aw:
	m.StepsLeft = b - 1
	eQ = Fn4806(m, l, W)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		e = W
		f = l
		g = w
		h = q
		i = 3
		goto a
	}
	d = eQ
	goto ax
ay:
	bL = d + 16
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	eT = base.B2i32(bM&32 == 0)
	if bM&32 == 0 {
		goto a5
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = eU
a6:
	r = bN
	aH = eT
	goto az
a5:
	bN = bL
	goto a6
aA:
	aI = 0
	eW = m.G1
	if eW == 2 {
		goto a7
	}
	aJ = aI
	bP = aI
a8:
	e3 = m.G1
	if e3 != 0 {
		goto a9
	}
	aK = 0
ba:
	e4 = m.G1
	e5 = m.G1
	if e5 == 2 {
		goto bb
	}
	bQ = aI
bc:
	if base.B2i32(e4 == 0)|base.B2i32(bQ == 0) != 0 {
		goto bd
	}
	aL = aJ
be:
	fe = m.G1
	if fe == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fq = m.G1
	if fq == 1 {
		e = r
		f = d
		g = aH
		h = q
		i = 4
		goto a
	}
	j = bT
	goto aB
a7:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 8
	e0 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bO)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	aJ = e2
	bP = e1
	goto a8
bg:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aK
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aJ
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 8
	bT = 0
	goto l
a9:
	aK = bP
	goto ba
bb:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bQ = fb
	goto bc
bd:
	m.StepsLeft = b - 1
	fc = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto bg
	}
	aL = fc
	goto be
bf:
	if aL < 0 {
		aM = aK
		goto m
	}
	bR = aL & 16777215
	ff = *(*int32)(unsafe.Add(a, _consts[27]))
	if ff <= bR {
		aM = 0
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bR<<4)+uint32(_consts[28])))
	aM = fg
m:
	bT = aM
	goto l
aC:
	fs = *(*int32)(unsafe.Add(a, _consts[41]))
	X = fs
	goto aD
aE:
	if X != 0 {
		s = X
		goto aI
	}
	Y = k + 12
	goto aF
aG:
	x = 0
	fv = m.G1
	if fv == 2 {
		goto bh
	}
	aa = Y
	bU = x
	bV = x
	bW = x
bi:
	fE = m.G1
	if fE == 2 {
		goto bj
	}
	bX = x
bk:
	fL = m.G1
	if fL == 0 {
		goto bl
	}
	b3 = x
	ac = bU
	b4 = bV
	ad = bW
bm:
	fP = m.G1
	if fP == 0 {
		goto bn
	}
	aP = b4
bo:
	fS = m.G1
	cb = 0
	if base.B2i32(fS == cb)|base.B2i32(bX == cb) != 0 {
		goto bp
	}
n:
	fU = m.G1
	if fU == 0 {
		goto bq
	}
o:
	f4 = m.G1
	if f4 == 1 {
		e = r
		f = d
		g = j
		h = Y
		i = 5
		goto a
	}
	goto aH
bh:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 16
	fz = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(Z)))
	fB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = fA
	bU = fD
	bV = fB
	bW = fC
	goto bi
br:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 16
	goto o
bj:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bX = fK
	goto bk
bl:
	fM = m.G0
	aN = fM - 16
	m.G0 = aN
	bY = *(*int32)(unsafe.Add(a, _consts[43]))
	bZ = *(*int32)(unsafe.Add(a, _consts[41]))
	if bZ != 0 {
		ab = bZ
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = b0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	if b2 == b1 {
		ab = b1
		goto p
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	ab = fN
p:
	fO = *(*int32)(unsafe.Add(a, uint32(bY+44)))
	b3 = base.B2i32(ab != fO)
	ac = aN
	b4 = ab
	ad = bY
	goto bm
bn:
	if b3 == 0 {
		goto bs
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[41]))
	if b7 != 0 {
		aO = b7
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b8
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b8+28)))
	if ca == b9 {
		aO = b9
		goto q
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	aO = fR
q:
	aP = aO
	goto bo
bs:
	b5 = ad + 48
	fQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = fQ + 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	*(*int32)(unsafe.Add(a, uint32(aa))) = b6
	goto n
bp:
	m.StepsLeft = b - 1
	Fn9086(m, aP, ad, aa)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto br
	}
	goto n
bq:
	m.G0 = ac + 16
	goto o
aJ:
	y = 0
	f6 = m.G1
	if f6 == 2 {
		goto bt
	}
	n = r
bu:
	gd = m.G1
	ge = m.G1
	if ge == 2 {
		goto bv
	}
	cc = y
bw:
	if base.B2i32(gd == 0)|base.B2i32(cc == 0) != 0 {
		goto bx
	}
by:
	gm = m.G1
	if gm == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gB = m.G1
	if gB == 1 {
		e = r
		f = d
		g = j
		h = s
		i = 6
		goto a
	}
	A = aU
	goto aK
bt:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	n = gc
	goto bu
bA:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	ch = 4
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + ch
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = n
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + ch
	aU = 0
	goto c
bv:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cc = gk
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn9730(m)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto bA
	}
	goto by
bz:
	m.StepsLeft = b - 1
	cd = Fn9834(m, n, 61)
	a = m.M
	b = m.StepsLeft
	if n == cd {
		goto bB
	}
	aQ = cd - n
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+n))))
	if gn != 0 {
		z = y
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[60]))
	if aR == 0 {
		z = y
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ce == 0 {
		z = y
		goto b
	}
	aS = ce
	aT = aR + 4
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gp = Fn9842(m, n, aS, aQ)
	a = m.M
	b = m.StepsLeft
	if gp == 0 {
		goto bD
	}
bE:
	cg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cg != 0 {
		aS = cg
		aT = aT + 4
		goto bC
	}
	z = y
b:
	aU = z
	goto c
bB:
	aU = 0
	goto c
bF:
	z = cf + 1
	goto b
bD:
	cf = aS + aQ
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if gq == 61 {
		goto bF
	}
	goto bE
aL:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(c == 7) != 0 {
		goto bG
	}
	cs = A
bH:
	ak = cs
	goto aM
bG:
	af = 0
	gE = m.G1
	if gE == 2 {
		goto bI
	}
	ah = A
	aV = af
	aW = af
	aX = af
bJ:
	gN = m.G1
	if gN == 2 {
		goto bK
	}
	aY = af
bL:
	gU = m.G1
	if gU == 0 {
		goto bM
	}
	ai = ah
bN:
	gW = m.G1
	ci = 0
	if base.B2i32(gW == ci)|base.B2i32(aY == ci) != 0 {
		goto bO
	}
bP:
	gY = m.G1
	if gY == 0 {
		goto bQ
	}
	B = ai
bR:
	gZ = m.G1
	if gZ == 0 {
		goto bS
	}
	aZ = aV
	a0 = aW
	a1 = aX
bT:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(aY == 1) != 0 {
		goto bU
	}
	cl = B
bV:
	g6 = m.G1
	if g6 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hg = m.G1
	if hg == 1 {
		e = A
		f = d
		g = j
		h = s
		i = 7
		goto a
	}
	cs = cr
	goto bH
bI:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 16
	gI = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	gK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = gJ
	aV = gM
	aW = gK
	aX = gL
	goto bJ
s:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = cq
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = cm
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cn
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 16
	cr = 0
	goto r
bK:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	aY = gT
	goto bL
bM:
	if ah != 0 {
		B = ah
		goto bR
	}
	gV = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = gV
	goto bN
bO:
	cj = 0
	m.StepsLeft = b - 1
	Fn3993(m, ai, 16845420, cj)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		cm = ai
		cn = aV
		co = aW
		cp = aX
		cq = cj
		goto s
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	g0 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	g1 = Fn9840(m, B)
	a = m.M
	b = m.StepsLeft
	g2 = *(*int32)(unsafe.Add(a, _consts[26]))
	aZ = g1
	a0 = g2
	a1 = g0
	goto bT
bU:
	m.StepsLeft = b - 1
	g4 = Fn7527(m, a1, B, aZ, a0)
	a = m.M
	b = m.StepsLeft
	ck = 1
	g5 = m.G1
	if g5 == ck {
		cm = B
		cn = aZ
		co = a0
		cp = a1
		cq = ck
		goto s
	}
	cl = g4
	goto bV
bW:
	cr = cl
	goto r
aN:
	hi = *(*int32)(unsafe.Add(a, _consts[41]))
	if hi == 0 {
		goto bX
	}
bY:
	goto aO
bX:
	al = *(*int32)(unsafe.Add(a, _consts[43]))
	hj = *(*int32)(unsafe.Add(a, uint32(al+184)))
	hk = *(*int32)(unsafe.Add(a, uint32(al+44)))
	if hj == hk {
	}
	a2 = al + 48
	hl = *(*int32)(unsafe.Add(a, uint32(a2)))
	ct = hl - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ct
	*(*int32)(unsafe.Add(a, uint32(k+12))) = ct
	hm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if hm == 0 {
		goto bZ
	}
b0:
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(al+44))) = 0
	goto b0
aP:
	m.StepsLeft = b - 1
	ho = Fn4806(m, ak, j)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		e = ak
		f = d
		g = j
		h = s
		i = 8
		goto a
	}
	C = ho
	goto aQ
aR:
	m.StepsLeft = b - 1
	hr = Fn4931(m, d)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		e = C
		f = d
		g = j
		h = s
		i = 9
		goto a
	}
	goto aS
aT:
	cu = 0
	hu = m.G1
	if hu == 2 {
		goto b1
	}
	am = C
	cw = cu
b2:
	hB = m.G1
	if hB == 2 {
		goto b3
	}
	cx = cu
b4:
	hI = m.G1
	if hI == 0 {
		goto b5
	}
	ao = cw
b6:
	hK = m.G1
	cy = 0
	if base.B2i32(hK == cy)|base.B2i32(cx == cy) != 0 {
		goto b7
	}
	cz = am
b8:
	hN = m.G1
	if hN == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hX = m.G1
	if hX == 1 {
		e = C
		f = d
		g = j
		h = s
		i = 10
		goto a
	}
	cC = cB
	goto aU
b1:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 8
	hy = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(cv)))
	hA = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	am = hz
	cw = hA
	goto b2
ca:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = am
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = ao
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 8
	cB = 0
	goto t
b3:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	cx = hH
	goto b4
b5:
	hJ = m.G0
	an = hJ - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = d
	ao = an
	goto b6
b7:
	m.StepsLeft = b - 1
	hL = Fn3065(m, 2, ao)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		goto ca
	}
	cz = hL
	goto b8
b9:
	m.G0 = ao + 16
	cB = cz
	goto t
R:
	m.G0 = k + 16
	m.StepsLeft = b
	return cD
}
func Fn4947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cb = *(*int32)(unsafe.Add(a, _consts[68]))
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
	cs = Fn8485(m, Q, aq, 2)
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
	cH = *(*int32)(unsafe.Add(a, _consts[21]))
	S = cH
	as = R
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16806117, 0)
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
	cN = *(*int32)(unsafe.Add(a, _consts[68]))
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
	c5 = Fn8501(m, av, aw, ax)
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
	dk = Fn8779(m, a7, n)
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
	dG = *(*int32)(unsafe.Add(a, _consts[21]))
	Z = dG
	goto az
aA:
	be = 0
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16783468, be)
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
	dL = *(*int32)(unsafe.Add(a, _consts[68]))
	aa = dL
	goto aF
aG:
	m.StepsLeft = b - 1
	dN = Fn8487(m, f, aa)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[68]))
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
	Fn8505(m, f, G, ad)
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
	dW = Fn8488(m, f, G)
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
	eh = *(*int32)(unsafe.Add(a, _consts[19]))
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
		I = 18725124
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
	bo = 18726620
a2:
	I = bo
	goto d
a0:
	I = 18725120
	goto d
aZ:
	I = 18725116
	goto d
a1:
	bo = 18725052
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
	eE = *(*int32)(unsafe.Add(a, _consts[19]))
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
	eG = Fn7526(m, c)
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
	eK = Fn7572(m, o)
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
func Fn5333(m *base.Module, l0 int32) int32 {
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
	Fn7564(m, c)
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
	if G == 17969552 {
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
	Fn4019(m, F, 17969552)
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
	Fn4020(m, u, 16829911)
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
	if O == 17969552 {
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
	Fn4019(m, ak, 17969552)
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
	cn = Fn5324(m, d, w, S)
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
	cr = Fn5324(m, d, V, U)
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
	Fn4103(m, p)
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
	Fn4020(m, W, 16829911)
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
	cB = *(*int32)(unsafe.Add(a, _consts[69]))
	X = cB
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16986228, 0)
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
	cG = *(*int32)(unsafe.Add(a, _consts[70]))
	av = cG
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, av, 16986524, 0)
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
func Fn5429(m *base.Module, l0 int32, l1 int32) int32 {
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
	b0 = Fn7639(m, q, u)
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
	b3 = Fn9657(m, af, ag, ae)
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
	ch = Fn3303(m, c, I)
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
	cC = Fn5900(m, y, L)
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
	cH = Fn5901(m, r)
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
	Fn3479(m, ap, L, 16850235)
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
	c2 = Fn5429(m, Q, B)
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
	c8 = Fn5429(m, S, T)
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
	df = Fn5429(m, U, F)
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
	dl = Fn5429(m, W, X)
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
	dp = Fn6977(m, Y, ay)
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
func Fn5545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aH = Fn5418(m, o, 36)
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
	aO = Fn5523(m, g, f, r, y, x)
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
func Fn5579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aI = Fn7464(m, j, i, b)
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
	aO = Fn7467(m, j, i, s)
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
	aV = Fn7565(m, w, x, v)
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
	a2 = Fn7565(m, O, P, N)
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
func Fn5828(m *base.Module, l0 int32, l1 int32) int32 {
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
	ej = Fn9784(m, D)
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
	Fn8601(m, k, aP, 2)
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
	ed = Fn5829(m, e, G)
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
	ee = Fn5829(m, z, x)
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
	bv = Fn9787(m, s)
	a = m.M
	b = m.StepsLeft
	if H|I != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	eg = Fn9787(m, c)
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
	ef = Fn9787(m, c)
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
	eh = Fn5829(m, A, K)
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
	cp = *(*int32)(unsafe.Add(a, _consts[71]))
	O = aY
	P = cp
	ao = an
	goto am
an:
	m.StepsLeft = b - 1
	cr = Fn4462(m, O, P, 4, 20)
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
	Fn8431(m, g)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[71]))
	W = bb
	X = c3
	at = as
	goto aA
aB:
	m.StepsLeft = b - 1
	c5 = Fn4462(m, W, X, 4, 20)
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
	Fn8431(m, h)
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
	dG = *(*int32)(unsafe.Add(a, _consts[71]))
	ac = bl
	ad = dG
	aA = az
	goto aO
aP:
	m.StepsLeft = b - 1
	dI = Fn4462(m, ac, ad, 4, 20)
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
	Fn8431(m, i)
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
func Fn6067(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a7, a8, a9, ba, bb, y, bc, bd, be, bf, c, an, z, ao, bg int32
	var bh, bi, bj, bk, bl, bm, f, bn, ap, aq, ar, d, bo, bp, as, o int32
	var A, bq, at, B, br, bs, q, C, bt, au, bu, av, aw, bv, bw, bx int32
	var by, bz, ax, bA, bB, W, D, bC, bD, bE, bF, bG, bH, bI, ay, bJ int32
	var az, bK, E, aA, F, bL, aB, bM, bN, X, bO, bP, bQ, bR, bS, bT int32
	var bU, aC, bV, bW, bX, aD, bY, Y, bZ, r, b0, b1, aE, aF, aG, Z int32
	var b2, aH, aI, aJ, G, H, b3, b4, b5, b6, b7, b8, aK, b9, ca, aa int32
	var I, cb, cc, cd, ce, cf, cg, ch, aL, ci, aM, cj, J, aN, K, ck int32
	var aO, cl, cm, ab, cn, co, cp, cq, cr, cs, ct, aP, cu, cv, cw, aQ int32
	var aR, cx, ac, cy, ad, L, cz, N, aS, aT, ae, aU, e, l, aV, aW int32
	var O, P, Q, cA, cB, cC, aX, n, s, cD, cE, cF, cG, aY, cH, cI int32
	var aZ, R, t, S, cJ, a0, af, ag, cK, cL, T, cM, cN, cO, ah, U int32
	var ai, cP, a1, cQ, cR, cS, cT, cU, a2, cV, cW, aj, a3, cX, cY, cZ int32
	var c0, c1, c2, c3, a4, c4, c5, ak, c6, al, am, c7, a5, c8, c9, da int32
	var db, dc, dd, de, df, a6, dg, dh, di, dj, dk, u, p, v, w, dl int32
	var dm, dn, g, h, i, j, k, do, dp, dq, dr, ds, dt, V, du, dv int32
	var dw int32
	x = 0
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	c = l0
	an = x
	z = x
	ao = x
k:
	bg = m.G1
	if bg == 2 {
		goto l
	}
	f = x
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	ar = an
	d = ao
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	o = ar
	A = z
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	q = o
	C = A
s:
	bt = m.G1
	if q != 0 {
		goto t
	}
	au = 1
u:
	if au != 0 {
		goto v
	}
	r = q
w:
	b0 = m.G1
	if b0 == 0 {
		goto x
	}
	G = r
	H = C
y:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	ac = G
A:
	cy = m.G1
	if cy == 0 {
		n = ac
		s = H
		goto d
	}
	ad = ac
	L = H
e:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	P = ad
	Q = L
C:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	aX = P
E:
	n = aX
	s = Q
d:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	cF = m.G1
	if cF == 0 {
		goto H
	}
I:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	aZ = c
K:
	R = aZ
	t = n
	S = s
c:
	cJ = m.G1
	if cJ == 0 {
		goto L
	}
	a0 = R
	af = t
	ag = S
M:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	T = a0
O:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	cO = m.G1
	if cO == 0 {
		goto R
	}
	ah = T
	U = af
	ai = ag
S:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
U:
	dk = m.G1
	if dk == 0 {
		goto V
	}
	u = ah
	p = U
	v = ai
	w = d
b:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
X:
	dn = m.G1
	if dn == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	be = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = bc
	an = bf
	z = bd
	ao = be
	goto k
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = k
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(V))) = g
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = j
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	m.StepsLeft = b
	return 0
l:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	f = bm
	goto m
n:
	ap = m.G0
	aq = ap - 16
	m.G0 = aq
	ar = ap
	d = aq
	goto o
p:
	if c == 0 {
		goto Z
	}
	if c&3 != 0 {
		goto aa
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bp & 31
	o = as
	A = base.B2i32(20 < uint32(as))
	goto q
Z:
	R = c
	t = c
	S = z
	goto c
aa:
	R = c
	t = c
	S = z
	goto c
r:
	if A != 0 {
		ad = o
		L = A
		goto e
	}
	at = 0
	B = base.B2i32(int32(1)<<(uint(o)%32)&1098768 == at)
	if B == at {
		goto ab
	}
	br = base.B2i32(o != 8)
	if o != 8 {
		ad = br
		L = B
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = bs
	C = B
	goto s
ab:
	R = c
	t = c
	S = B
	goto c
t:
	au = bt
	goto u
v:
	bu = m.G1
	av = 0
	if base.B2i32(bu == av)|base.B2i32(f == av) != 0 {
		goto ac
	}
	Y = q
ad:
	bZ = m.G1
	if bZ == 0 {
		n = Y
		s = C
		goto d
	}
	r = Y
	goto w
ac:
	aw = 0
	bv = m.G1
	if bv == 2 {
		goto ae
	}
	W = aw
	D = c
af:
	bC = m.G1
	if bC == 2 {
		goto ag
	}
	ay = aw
ah:
	bJ = m.G1
	if bJ == 0 {
		goto ai
	}
	F = D
aj:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(ay == aB) != 0 {
		goto ak
	}
	X = F
al:
	bO = m.G1
	if bO == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bY = m.G1
	if bY == 1 {
		g = c
		h = q
		i = C
		j = d
		k = 0
		goto a
	}
	Y = aD
	goto ad
ae:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	bB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	W = bA
	D = bB
	goto af
an:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = W
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = F
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	aD = 0
	goto f
ag:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ay = bI
	goto ah
ai:
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if az&32768 == 0 {
		goto ao
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D+28)))
	E = bK
ap:
	if 4 < uint32(E) {
		goto g
	}
	if uint32(E) <= 2 {
		goto g
	}
	aA = E<<3 + 20
aq:
	F = aA
	goto aj
g:
	aA = 40
	goto aq
ao:
	E = int32(uint32(az)>>16) & 15
	goto ap
ak:
	m.StepsLeft = b - 1
	bM = Fn4463(m, W, 8, F)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto an
	}
	X = bM
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(X+12))) = 2
	aD = X
	goto f
x:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	aE = 0
	aF = base.B2i32(b1&8220 == aE)
	if aF == aE {
		goto ar
	}
	aI = r
	aJ = aF
as:
	G = aI
	H = aJ
	goto y
ar:
	aG = r
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	aH = b2 & 8220
	if aH != 0 {
		aG = Z
		goto at
	}
	aI = Z
	aJ = aH
	goto as
z:
	b4 = m.G1
	if b4 == 2 {
		goto au
	}
	aa = G
	I = c
av:
	cb = m.G1
	if cb == 2 {
		goto aw
	}
	aL = 0
ax:
	ci = m.G1
	if ci == 0 {
		goto ay
	}
	K = I
az:
	ck = m.G1
	aO = 0
	if base.B2i32(ck == aO)|base.B2i32(aL == aO) != 0 {
		goto aA
	}
	ab = K
aB:
	cn = m.G1
	if cn == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aR = 1
	cx = m.G1
	if cx == aR {
		g = c
		h = G
		i = H
		j = d
		k = aR
		goto a
	}
	ac = aQ
	goto A
au:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	ca = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aa = b9
	I = ca
	goto av
aD:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = K
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	aQ = 0
	goto h
aw:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aL = ch
	goto ax
ay:
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	if aM&32768 == 0 {
		goto aE
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I+28)))
	J = cj
aF:
	if 4 < uint32(J) {
		goto i
	}
	if uint32(J) <= 2 {
		goto i
	}
	aN = J<<3 + 20
aG:
	K = aN
	goto az
i:
	aN = 40
	goto aG
aE:
	J = int32(uint32(aM)>>16) & 15
	goto aF
aA:
	m.StepsLeft = b - 1
	cl = Fn4463(m, aa, 8, K)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aD
	}
	ab = cl
	goto aB
aC:
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = 2
	aQ = ab
	goto h
B:
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if N == 0 {
		goto aH
	}
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	if aS&8220 != 0 {
		goto aI
	}
	e = N
	l = aS
aJ:
	if e == 0 {
		u = c
		p = e
		v = l
		w = d
		goto b
	}
	if e&3 != 0 {
		u = c
		p = e
		v = l
		w = d
		goto b
	}
	if l&31 != 2 {
		u = c
		p = e
		v = l
		w = d
		goto b
	}
	aV = 8194
	if l&aV == aV {
		a0 = c
		af = e
		ag = l
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+68)))
	if aW != -1 {
		goto aK
	}
	O = 0
aL:
	if O == 0 {
		ah = c
		U = e
		ai = O
		goto S
	}
	P = e
	Q = O
	goto C
aH:
	u = c
	p = 0
	v = L
	w = d
	goto b
aI:
	aT = N
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aT+20)))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aU&8220 != 0 {
		aT = ae
		goto aM
	}
	e = ae
	l = aU
	goto aJ
aK:
	O = aW
	goto aL
D:
	m.StepsLeft = b - 1
	cB = m.T0[Q].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		g = c
		h = P
		i = Q
		j = d
		k = 2
		goto a
	}
	aX = cB
	goto E
F:
	m.StepsLeft = b - 1
	Fn6062(m, n, c)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		g = c
		h = n
		i = s
		j = d
		k = 3
		goto a
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	goto I
J:
	aY = 1
	m.StepsLeft = b - 1
	cH = Fn8625(m, n, 3329, aY, d)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aY {
		g = c
		h = n
		i = s
		j = d
		k = 4
		goto a
	}
	aZ = cH
	goto K
L:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
N:
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	T = cL
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16803726, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = T
		h = af
		i = ag
		j = d
		k = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a1 = 0
	cQ = m.G1
	if cQ == 2 {
		goto aN
	}
	aj = U
	a3 = a1
aO:
	cX = m.G1
	if cX == 2 {
		goto aP
	}
	a4 = a1
aQ:
	c4 = m.G1
	if c4 == 0 {
		goto aR
	}
	al = aj
	am = a3
aS:
	c7 = m.G1
	a5 = 0
	if base.B2i32(c7 == a5)|base.B2i32(a4 == a5) != 0 {
		goto aT
	}
aU:
	c9 = m.G1
	if c9 == 0 {
		goto aV
	}
aW:
	dj = m.G1
	if dj == 1 {
		g = ah
		h = U
		i = ai
		j = d
		k = 6
		goto a
	}
	goto U
aN:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	cW = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	aj = cV
	a3 = cW
	goto aO
aX:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = al
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = am
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto aW
aP:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a4 = c3
	goto aQ
aR:
	c5 = m.G0
	ak = c5 - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	al = c6
	am = ak
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn3993(m, al, 16995594, am)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aX
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn3996(m, p, 2)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = u
		h = p
		i = v
		j = w
		k = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6198(m *base.Module, l0 int32, l1 int32) int32 {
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
	dx = Fn4285(m, e)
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
	aZ = Fn3565(m, K)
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
	dC = Fn7615(m, e)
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
	dG = *(*int32)(unsafe.Add(a, _consts[72]))
	dH = *(*int32)(unsafe.Add(a, uint32(al+4)))
	R = dH
	S = dG
	goto az
aA:
	m.StepsLeft = b - 1
	dJ = Fn7660(m, e)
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
	Fn3993(m, S, 16997357, J)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[3]))
	a2 = dQ
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3993(m, a2, 16868077, 0)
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
	em = Fn3568(m, ao)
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
	ep = *(*int32)(unsafe.Add(a, _consts[27]))
	if ep <= bW {
		a6 = 0
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bW<<4)+uint32(_consts[28])))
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
	eX = Fn7622(m, ar, a9, as)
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
	Fn7608(m, at, ar)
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
	fw = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	fx = Fn4579(m, 24)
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
	fA = Fn4463(m, aa, 8199, 24)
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
	fF = Fn4462(m, az, ay, 7, 24)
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
	fJ = Fn4537(m, 0, 4)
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
	gi = Fn3564(m, aC)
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
	gp = Fn3608(m, G, N, aC)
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
	gX = Fn7622(m, aH, bt, aI)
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
	Fn7608(m, aJ, aH)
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
	hd = Fn3077(m, B, aK)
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
	hz = Fn3065(m, 2, aP)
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
	Fn3996(m, d, 5)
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
func Fn6273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ax = Fn6337(m, e, x)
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
	Fn6219(m, e, z, 16843290)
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
	aE = Fn6337(m, e, j)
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
	Fn6219(m, e, A, 16843290)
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
	aN = Fn5868(m, B, 43, 36)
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
	aT = Fn5868(m, D, 37, 36)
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
func Fn6434(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aA, aB, aC, aD, aE, r, aF, aG, aH, aI, aJ, aK, aL, c, U int32
	var V, z, W, I, A, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, X int32
	var Y, Z, B, C, s, aV, aa, ab, aW, aX, aY, aZ, a0, ac, a1, a2 int32
	var D, ad, a3, a4, a5, a6, a7, a8, a9, ae, ba, bb, J, bc, af, bd int32
	var be, ag, bf, bg, bh, bi, bj, bk, bl, ah, bm, bn, bo, ai, bp, d int32
	var bq, br, w, bs, aj, bt, bu, ak, bv, K, bw, x, bx, al, by, L int32
	var am, u, E, N, g, bz, an, bA, bB, e, bC, F, bD, ao, bE, O int32
	var P, bF, bG, h, bH, bI, ap, aq, G, bJ, bK, bL, bM, Q, ar, as int32
	var bN, H, bO, bP, y, bQ, at, bR, bS, bT, R, bU, v, bV, au, av int32
	var aw, bW, ax, ay, S, bX, az, bY, bZ, T, b0, b1, b2, i, j, k int32
	var l, n, o, p, b3, b4, b5, b6, b7, b8, t, b9, ca, cb int32
	_ = bK
	q = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	c = l0
	U = q
	V = q
	z = q
	W = q
	I = q
	A = q
f:
	aM = m.G1
	if aM == 2 {
		goto g
	}
	f = q
h:
	aT = m.G1
	if aT == 0 {
		goto i
	}
	B = U
	C = V
	s = W
j:
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(f == aa) != 0 {
		goto k
	}
	d = I
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	w = B
n:
	bs = m.G1
	if w != 0 {
		goto o
	}
	aj = 1
p:
	if aj != 0 {
		goto q
	}
	x = w
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	u = x
	E = C
	N = z
	g = A
t:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	e = E
v:
	bC = m.G1
	if bC != 0 {
		goto w
	}
	F = base.B2i32(e == 0)
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	P = F
z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	h = P
b:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto C
	}
	ap = base.B2i32(u == 0)
D:
	if ap != 0 {
		goto E
	}
	aq = 1
F:
	if aq != 0 {
		goto G
	}
	as = u
H:
	bN = m.G1
	if bN != 0 {
		goto I
	}
	H = base.B2i32(0 <= c)
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	y = as
L:
	bQ = m.G1
	if y != 0 {
		goto M
	}
	at = 1
N:
	if at != 0 {
		goto O
	}
	v = y
P:
	bV = m.G1
	if bV == 0 {
		goto Q
	}
	S = H
R:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
	T = S
T:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 7) != 0 {
		goto U
	}
c:
	b2 = m.G1
	if b2 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aF
	U = aL
	V = aG
	z = aH
	W = aI
	I = aJ
	A = aK
	goto f
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = p
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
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
	f = aS
	goto h
i:
	aU = m.G0
	X = aU - 32
	m.G0 = X
	Y = c >> 31
	Z = Y ^ c
	B = Z - Y
	C = Z
	s = X
	goto j
k:
	ab = 0
	aW = m.G1
	if aW == 2 {
		goto W
	}
	D = B
	ad = ab
X:
	a3 = m.G1
	if a3 == 2 {
		goto Y
	}
	ae = ab
Z:
	ba = m.G1
	if ba == 0 {
		goto aa
	}
	J = ad
ab:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(ae == af) != 0 {
		goto ac
	}
	ag = D
ad:
	bf = m.G1
	if bf == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = m.G1
	if bp == 1 {
		i = c
		j = B
		k = C
		l = z
		n = I
		o = A
		p = 0
		goto a
	}
	d = ai
	goto l
W:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	D = a1
	ad = a2
	goto X
af:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = D
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = J
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 8
	ai = 0
	goto d
Y:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ae = a9
	goto Z
aa:
	bb = *(*int32)(unsafe.Add(a, _consts[40]))
	J = bb
	goto ab
ac:
	m.StepsLeft = b - 1
	bd = Fn3063(m, J, D)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto af
	}
	ag = bd
	goto ad
ae:
	ai = ag
	goto d
m:
	br = *(*int32)(unsafe.Add(a, _consts[73]))
	w = br
	goto n
o:
	aj = bs
	goto p
q:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto ag
	}
	K = w
ah:
	bw = m.G1
	if bw == 0 {
		goto ai
	}
aj:
	x = K
	goto r
ag:
	m.StepsLeft = b - 1
	bu = Fn7939(m, 16832212, 3)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bv = m.G1
	if bv == ak {
		i = c
		j = w
		k = C
		l = z
		n = d
		o = A
		p = ak
		goto a
	}
	K = bu
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[73])) = K
	goto aj
s:
	al = c ^ -1
	if x&1 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	by = Fn7945(m, x)
	a = m.M
	b = m.StepsLeft
	L = by
al:
	if c < 0 {
		goto am
	}
	am = c
an:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L
	u = am
	E = s + 16
	N = L
	g = al
	goto t
ak:
	L = x<<8 | 14
	goto al
am:
	am = al
	goto an
u:
	an = 1
	m.StepsLeft = b - 1
	bA = Fn3065(m, an, E)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == an {
		i = c
		j = u
		k = E
		l = N
		n = d
		o = g
		p = 2
		goto a
	}
	e = bA
	goto v
w:
	F = N
	goto x
y:
	if F != 0 {
		h = F
		goto b
	}
	ao = e & 3
	if ao != 0 {
		h = ao
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	O = bE & 8
	if O != 0 {
		h = O
		goto b
	}
	P = O
	goto z
A:
	m.StepsLeft = b - 1
	Fn8431(m, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		i = c
		j = u
		k = e
		l = P
		n = d
		o = g
		p = 3
		goto a
	}
	goto B
C:
	ap = h
	goto D
E:
	aq = bH
	goto F
G:
	G = u
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 4) != 0 {
		goto ap
	}
aq:
	bM = m.G1
	if bM == 0 {
		goto ar
	}
	ar = G
as:
	as = ar
	goto H
ap:
	m.StepsLeft = b - 1
	bK = Fn3077(m, d, e)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = c
		j = G
		k = e
		l = h
		n = d
		o = g
		p = 4
		goto a
	}
	goto aq
ar:
	Q = G - 1
	if Q != 0 {
		G = Q
		goto ao
	}
	ar = Q
	goto as
I:
	H = c
	goto J
K:
	if H != 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, _consts[74]))
	y = bP
	goto L
M:
	at = bQ
	goto N
O:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 5) != 0 {
		goto at
	}
	R = y
au:
	bU = m.G1
	if bU == 0 {
		goto av
	}
aw:
	v = R
	goto P
at:
	m.StepsLeft = b - 1
	bS = Fn7939(m, 16787291, 4)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		i = H
		j = y
		k = e
		l = h
		n = d
		o = g
		p = 5
		goto a
	}
	R = bS
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[74])) = R
	goto aw
Q:
	au = 0
	av = base.B2i32(v&1 == au)
	if av == au {
		goto ax
	}
	m.StepsLeft = b - 1
	bW = Fn7945(m, v)
	a = m.M
	b = m.StepsLeft
	ax = av
	ay = bW
ay:
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	S = ax
	goto R
ax:
	aw = v << 8
	ax = aw
	ay = aw | 14
	goto ay
S:
	az = 1
	m.StepsLeft = b - 1
	bY = Fn3065(m, az, s)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == az {
		i = S
		j = v
		k = e
		l = h
		n = d
		o = g
		p = 6
		goto a
	}
	T = bY
	goto T
U:
	m.StepsLeft = b - 1
	Fn3075(m, d, g, T)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = T
		j = v
		k = e
		l = h
		n = d
		o = g
		p = 7
		goto a
	}
	goto c
V:
	m.G0 = s + 32
	m.StepsLeft = b
	return d
}
func Fn6571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bg, bh, bi, bj, bk, p, bl, bm, bn, bo, bp, bq, t, e, aC int32
	var W, aD, X, br, bs, bt, bu, bv, bw, bx, f, by, bz, Y, aE, Z int32
	var g, bA, aF, D, bB, bC, bD, bE, bF, u, bG, bH, bI, bJ, bK, aa int32
	var ab, E, aG, aH, bL, bM, bN, bO, bP, bQ, bR, aI, bS, bT, ac, aJ int32
	var bU, bV, bW, ad, ae, bX, aK, bY, bZ, aL, b0, b1, b2, b3, b4, b5 int32
	var b6, v, b7, b8, b9, aM, ca, c, cb, af, cc, cd, aN, h, d, ce int32
	var ag, cf, cg, ch, F, ci, cj, aO, aP, ck, aQ, aR, G, q, ah, cl int32
	var H, ai, aj, cm, cn, co, aS, cp, cq, ak, cr, I, J, K, cs, aT int32
	var ct, cu, cv, cw, cx, al, cy, cz, cA, w, am, aU, cB, cC, cD, cE int32
	var cF, cG, cH, aV, cI, cJ, r, an, ao, cK, aW, cL, cM, aX, cN, cO int32
	var cP, cQ, cR, cS, cT, ap, cU, cV, cW, aY, cX, L, cY, cZ, aZ, aq int32
	var ar, as, c0, c1, N, c2, c3, c4, x, y, z, A, c5, c6, c7, a0 int32
	var at, O, P, c8, c9, Q, R, da, a1, db, dc, dd, de, df, au, dg int32
	var dh, di, S, B, a2, dj, dk, dl, dm, dn, do, dp, av, dq, dr, T int32
	var ds, dt, a3, U, du, a4, dv, dw, a5, dx, aw, dy, dz, ax, dA, a6 int32
	var dB, dC, a7, a8, a9, dD, dE, dF, dG, dH, dI, ay, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, ba, dU, dV, V, az, dW, dX, dY, dZ int32
	var d0, d1, d2, aA, d3, bb, d4, d5, aB, d6, bc, d7, d8, bd, be, d9 int32
	var ea, eb, ec, ed, ee, bf, ef, eg, eh, ei, ej, i, j, k, l, n int32
	var o, ek, el, em, en, eo, ep, s, eq, er, es int32
	C = 0
	bg = m.G1
	if bg == 2 {
		goto h
	}
	t = l0
	e = l1
	aC = l2
	W = C
	aD = C
	X = C
i:
	br = m.G1
	if br == 2 {
		goto j
	}
	f = C
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	Z = aC
	g = aD
m:
	bA = m.G1
	aF = 0
	if base.B2i32(bA == aF)|base.B2i32(f == aF) != 0 {
		goto n
	}
	c = W
o:
	cb = m.G1
	if cb == 0 {
		goto p
	}
	h = Z
	d = X
q:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	F = t
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	G = F
	q = e
	ah = h
w:
	cl = m.G1
	if cl == 0 {
		goto x
	}
	aj = ah
y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	aS = aj
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	I = G
	J = aS
	K = d
E:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	L = I
G:
	cY = m.G1
	if cY == 0 {
		goto H
	}
	aZ = L
	aq = q
	ar = J
	as = K
I:
	c0 = m.G1
	if c0 == 0 {
		goto J
	}
	N = aZ
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
	x = N
	y = aq
	z = ar
	A = as
b:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	c7 = m.G1
	if c7 == 0 {
		goto Q
	}
	a0 = x
	at = y
	O = z
	P = A
R:
	c8 = m.G1
	if c8 == 0 {
		goto S
	}
	Q = a0
	R = c
T:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	dN = m.G1
	if dN == 0 {
		goto W
	}
X:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	ej = m.G1
	if ej == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	t = bl
	e = bq
	aC = bm
	W = bn
	aD = bo
	X = bp
	goto i
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = o
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 24
	m.StepsLeft = b
	return 0
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	f = bx
	goto k
l:
	bz = m.G0
	Y = bz - 96
	m.G0 = Y
	aE = Y + 16
	base.MemoryFill(m, aE, int32(0), int32(80))
	Z = aE
	g = Y
	goto m
n:
	D = 0
	bB = m.G1
	if bB == 2 {
		goto ab
	}
	aa = D
	ab = 96
	E = 18074892
	aG = D
	aH = D
ac:
	bL = m.G1
	if bL == 2 {
		goto ad
	}
	aI = D
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	ad = aG
	ae = aH
ag:
	bX = m.G1
	aK = 0
	if base.B2i32(bX == aK)|base.B2i32(aI == aK) != 0 {
		goto ah
	}
	aL = E
ai:
	b0 = m.G1
	if b0 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ca = m.G1
	if ca == 1 {
		i = t
		j = e
		k = Z
		l = W
		n = X
		o = 0
		goto a
	}
	c = aM
	goto o
ab:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 20
	bF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aa = bG
	ab = bH
	E = bI
	aG = bK
	aH = bJ
	goto ac
ak:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ad
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	aM = 0
	goto c
ad:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aI = bR
	goto ae
af:
	bT = m.G0
	ac = bT - 16
	m.G0 = ac
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aJ
	bU = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+328)))
	ad = bW
	ae = ac
	goto ag
ah:
	m.StepsLeft = b - 1
	bY = Fn4474(m, ad, aa, ab, E)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ak
	}
	aL = bY
	goto ai
aj:
	m.G0 = ae + 16
	aM = aL
	goto c
p:
	af = c + 20
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if cc&1 != 0 {
		goto al
	}
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	aN = cd
am:
	h = aN
	d = af
	goto q
al:
	aN = af
	goto am
r:
	ag = 1
	m.StepsLeft = b - 1
	Fn6545(m, t, e, ag, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == ag {
		i = t
		j = e
		k = h
		l = c
		n = d
		o = ag
		goto a
	}
	goto s
t:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h+33))))
	F = ch & 32
	goto u
v:
	if F != 0 {
		aZ = F
		aq = e
		ar = h
		as = d
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	cj = base.B2i32(c == 0)
	if c == 0 {
		x = cj
		y = e
		z = h
		A = d
		goto b
	}
	aO = c & 3
	if aO != 0 {
		x = aO
		y = e
		z = h
		A = d
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = base.B2i32(aP&31 != 12)
	if aP&31 != 12 {
		x = ck
		y = e
		z = h
		A = d
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aR = aQ & -2
	G = aR
	q = aQ
	ah = aR
	goto w
x:
	H = ah
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 18074892 {
		aS = H
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ai != 0 {
		H = ai
		goto an
	}
	aj = ai
	goto y
z:
	m.StepsLeft = b - 1
	Fn4019(m, G, 18074892)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		i = G
		j = q
		k = aj
		l = c
		n = d
		o = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if q&1 == 0 {
		goto ao
	}
	ak = d
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(ak)))
	I = g + 16
	J = cr
	K = ak
	goto E
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = cq
	goto ap
F:
	aT = 0
	ct = m.G1
	if ct == 2 {
		goto aq
	}
	w = c
	am = I
	aU = aT
ar:
	cB = m.G1
	if cB == 2 {
		goto as
	}
	aV = aT
at:
	cI = m.G1
	if cI == 0 {
		goto au
	}
	an = am
	ao = aU
av:
	cK = m.G1
	aW = 0
	if base.B2i32(cK == aW)|base.B2i32(aV == aW) != 0 {
		goto aw
	}
	aX = w
ax:
	cN = m.G1
	if cN == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cX = m.G1
	if cX == 1 {
		i = I
		j = q
		k = J
		l = c
		n = K
		o = 3
		goto a
	}
	L = aY
	goto G
aq:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	cz = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(al)+8))
	w = cy
	am = cz
	aU = cA
	goto ar
az:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = w
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	aY = 0
	goto d
as:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aV = cH
	goto at
au:
	cJ = m.G0
	r = cJ - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 80
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = w
	an = r + 4
	ao = r
	goto av
aw:
	m.StepsLeft = b - 1
	cL = Fn4150(m, 3642, an, 3643, w)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto az
	}
	aX = cL
	goto ax
ay:
	m.G0 = ao + 16
	aY = aX
	goto d
H:
	cZ = base.B2i32(L == -1)
	if L == -1 {
		a0 = cZ
		at = q
		O = J
		P = K
		goto R
	}
	m.G0 = g + 96
	m.StepsLeft = b
	return 2
J:
	c1 = *(*int32)(unsafe.Add(a, _consts[3]))
	N = c1
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, N, 16896338, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = N
		j = aq
		k = ar
		l = c
		n = as
		o = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16858711)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		i = x
		j = y
		k = z
		l = c
		n = A
		o = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c9 = *(*int32)(unsafe.Add(a, _consts[59]))
	Q = g + 16
	R = c9
	goto T
U:
	a1 = 0
	db = m.G1
	if db == 2 {
		goto aA
	}
	S = P
	B = Q
	a2 = a1
aB:
	dj = m.G1
	if dj == 2 {
		goto aC
	}
	av = a1
aD:
	dq = m.G1
	if dq == 0 {
		goto aE
	}
	T = a2
aF:
	ds = m.G1
	if ds == 0 {
		goto aG
	}
	U = T
aH:
	du = m.G1
	a4 = 0
	if base.B2i32(du == a4)|base.B2i32(av == a4) != 0 {
		goto aI
	}
aJ:
	dw = m.G1
	if dw == 0 {
		goto aK
	}
	a5 = U
aL:
	dx = m.G1
	if dx == 0 {
		goto aM
	}
	aw = a5
aN:
	dy = m.G1
	if dy == 0 {
		goto aO
	}
	ax = S
aP:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(av == 1) != 0 {
		goto aQ
	}
aR:
	dC = m.G1
	if dC == 0 {
		goto aS
	}
e:
	dM = m.G1
	if dM == 1 {
		i = Q
		j = at
		k = O
		l = R
		n = P
		o = 6
		goto a
	}
	goto V
aA:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 12
	df = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	dh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	di = *(*int32)(unsafe.Add(a, uint32(au)+8))
	S = dg
	B = dh
	a2 = di
	goto aB
f:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = a9
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = a8
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	goto e
aC:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	av = dp
	goto aD
aE:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	T = base.B2i32(dr == 0)
	goto aF
aG:
	if T != 0 {
		a5 = T
		goto aL
	}
	m.StepsLeft = b - 1
	dt = Fn9835(m, B, 16825758)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, _consts[59]))
	if dt == 0 {
		aw = a3
		goto aN
	}
	U = a3
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4095(m, U, B)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		a7 = S
		a8 = U
		a9 = 0
		goto f
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	goto e
aO:
	dz = *(*int32)(unsafe.Add(a, uint32(S+92)))
	ax = dz
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4096(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dB = m.G1
	if dB == a6 {
		a7 = ax
		a8 = aw
		a9 = a6
		goto f
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	goto X
Y:
	dP = m.G1
	if dP == 2 {
		goto aT
	}
	V = R
	az = O
aU:
	dW = m.G1
	if dW == 2 {
		goto aV
	}
	aA = 0
aW:
	d3 = m.G1
	bb = 0
	if base.B2i32(d3 == bb)|base.B2i32(aA == bb) != 0 {
		goto aX
	}
	aB = V
aY:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aA == 1) != 0 {
		goto aZ
	}
a0:
	d8 = m.G1
	if d8 == 0 {
		goto a1
	}
a2:
	ei = m.G1
	if ei == 1 {
		i = Q
		j = at
		k = O
		l = R
		n = P
		o = 7
		goto a
	}
	goto Z
aT:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 8
	dT = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(ba)))
	dV = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	V = dU
	az = dV
	goto aU
g:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = be
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = az
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 8
	goto a2
aV:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aA = d2
	goto aW
aX:
	m.StepsLeft = b - 1
	d4 = Fn4094(m, V, az)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bd = V
		be = 0
		goto g
	}
	aB = d4
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4122(m, aB)
	a = m.M
	b = m.StepsLeft
	bc = 1
	d7 = m.G1
	if d7 == bc {
		bd = aB
		be = bc
		goto g
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6609(m *base.Module, l0 int32, l1 int32) int32 {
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
	bR = Fn5901(m, D)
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
	cc = Fn5926(m, N, aM)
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
	cs = Fn6534(m, l, e)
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
	A = 18074828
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
	Fn4019(m, R, A)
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
	Fn4020(m, i, ag)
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
	dc = 18890484
	a7 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	*(*int32)(unsafe.Add(a, _consts[59])) = a7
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
	dy = *(*int32)(unsafe.Add(a, _consts[29]))
	W = dy
	X = bg ^ H - bg
	goto aS
aT:
	am = 1
	m.StepsLeft = b - 1
	dA = Fn3252(m, W, am, am)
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
	Fn8601(m, Z, 0, 2)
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
	dT = *(*int32)(unsafe.Add(a, _consts[59]))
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
	ea = Fn4092(m, aa, aA)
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
	Fn4122(m, aC)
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
func Fn7023(m *base.Module, l0 int32, l1 int32) int32 {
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
	bI = Fn6944(m, d, B)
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
	b8 = Fn3065(m, 2, I)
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
	Fn3993(m, J, 16910062, 0)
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
	cs = *(*int32)(unsafe.Add(a, _consts[75]))
	O = cs
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16810026, w)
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
	cP = *(*int32)(unsafe.Add(a, _consts[29]))
	P = cP
	Q = aS ^ y - aS
	goto ar
as:
	al = 1
	m.StepsLeft = b - 1
	cR = Fn3252(m, P, al, al)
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
	ds = *(*int32)(unsafe.Add(a, _consts[29]))
	T = ds
	U = a7 ^ A - a7
	goto aF
aG:
	aq = 1
	m.StepsLeft = b - 1
	du = Fn3252(m, T, aq, aq)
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
	d0 = Fn3065(m, 2, Y)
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
func Fn7089(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, d, am, t, u, H, I, J, k, K, v, w, an, L, N int32
	var O, x, P, Q, e, g, R, y, h, ao, S, T, U, l, ap, z int32
	var aq, V, W, X, Y, f, n, o, ar, A, i, as, Z, aa, ab, p int32
	var at, B, au, ac, ad, C, ae, af, j, q, D, r, av, ag, ah, ai int32
	var s, aw, E, ax, aj, ak, al, ay, c int32
	F = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	d = G + F
	if d < 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(u) < uint32(d) {
		goto e
	}
	L = G
	N = t
f:
	O = 3
	x = (d + t) & O
	*(*int32)(unsafe.Add(a, uint32(L+N))) = am + O
	P = l1 + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(Q) < uint32(d) {
		goto g
	}
	e = Q
h:
	g = 4 - x
	if x == 0 {
		f = e
		goto b
	}
	R = -226
	if 536870911 < uint32(e) {
		c = R
		goto a
	}
	if uint32(536870911-e) < uint32(g) {
		c = R
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = e + g
	if uint32(h) <= uint32(y) {
		goto i
	}
	S = 1
	if uint32(y) <= uint32(S) {
		goto j
	}
	T = y
k:
	U = T
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = U << 1
	if uint32(l) < uint32(h) {
		U = l
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	z = Fn9851(m, ap, l)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = l
	aq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	V = aq
	W = z
n:
	if g != 0 {
		goto o
	}
p:
	X = l1 + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(h) <= uint32(Y) {
		f = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = h
	f = h
b:
	n = -226
	if 536870911 < uint32(f) {
		c = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(536870911-f) < uint32(o) {
		c = n
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	i = f + o
	if uint32(i) <= uint32(A) {
		goto q
	}
	Z = 1
	if uint32(A) <= uint32(Z) {
		goto r
	}
	aa = A
s:
	ab = aa
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = ab << 1
	if uint32(p) < uint32(i) {
		ab = p
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	B = Fn9851(m, at, p)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = p
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ac = B
	ad = au
v:
	if o != 0 {
		goto w
	}
x:
	if x != 0 {
		goto y
	}
	C = 0
z:
	ae = l1 + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(af) < uint32(i) {
		goto A
	}
	j = af
B:
	if C == 3 {
		goto c
	}
	if 536870911 < uint32(j) {
		c = n
		goto a
	}
	q = 3 - C
	if uint32(536870911-j) < uint32(q) {
		c = n
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	r = q + j
	if uint32(r) <= uint32(D) {
		goto C
	}
	ag = 1
	if uint32(D) <= uint32(ag) {
		goto D
	}
	ah = D
E:
	ai = ah
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ai << 1
	if uint32(s) < uint32(r) {
		ai = s
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn9851(m, aw, s)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		c = -5
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = s
	ax = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aj = ax
	ak = E
G:
	if q != 0 {
		goto H
	}
I:
	al = l1 + 4
	ay = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(r) <= uint32(ay) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = r
c:
	c = 0
a:
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b
	return -5
e:
	H = 1
	if uint32(u) <= uint32(H) {
		goto J
	}
	I = u
K:
	J = I
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = J << 1
	if uint32(k) < uint32(d) {
		J = k
		goto L
	}
	K = 2147483647
	if uint32(K) <= uint32(k) {
		goto M
	}
	v = k
N:
	m.StepsLeft = b - 1
	w = Fn9851(m, t, v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = v
	an = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = an
	N = w
	goto f
J:
	I = H
	goto K
M:
	v = K
	goto N
O:
	m.StepsLeft = b
	return -5
g:
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	e = d
	goto h
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = e
	W = ao
	goto n
j:
	T = S
	goto k
m:
	m.StepsLeft = b
	return -5
o:
	base.MemoryCopy(m, V+W, int32(18076928), g)
	goto p
q:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = as
	ad = f
	goto v
r:
	aa = Z
	goto s
u:
	m.StepsLeft = b
	return -5
w:
	base.MemoryCopy(m, ac+ad, ar, o)
	goto x
y:
	C = g
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(ae))) = i
	j = i
	goto B
C:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = j
	ak = av
	goto G
D:
	ah = ag
	goto E
H:
	base.MemoryCopy(m, aj+ak, int32(18076928), q)
	goto I
}
func Fn7326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, a6, a7, d int32
	var c, au, g, h, i, ad, av, a8, a9, ba, bb, bc, bd, be, o, bf int32
	var bg, aw, bh, S, F, bi, ax, bj, bk, j, bl, G, bm, ay, az, aA int32
	var aB, p, ae, q, k, bn, H, bo, aC, af, ag, ah, bp, aD, bq, br int32
	var I, aE, bs, aF, bt, J, bu, aG, aH, r, ai, e, T, bv, U, aj int32
	var ak, bw, bx, by, aI, bz, aJ, bA, s, u, bB, aK, aL, bC, bD, V int32
	var al, am, an, bE, aM, bF, bG, bH, bI, bJ, K, bK, bL, bM, bN, bO int32
	var W, ao, X, ap, aq, bP, bQ, bR, bS, bT, bU, bV, ar, bW, aN, bX int32
	var bY, as, bZ, b0, at, b1, b2, aO, b3, aP, b4, aQ, aR, aS, b5, b6 int32
	var b7, b8, b9, ca, L, cb, cc, cd, aT, ce, aU, v, w, x, y, t int32
	var cf, N, O, P, Q, R, cg, ch, ci, Y, Z, aa, ab, ac, cj, ck int32
	var cl, z, A, B, C, D, E, cm, cn, co, cp, cq, cr, l, cs, ct int32
	var cu int32
	n = 0
	aV = m.G1
	if aV == 2 {
		goto g
	}
	d = l0
	c = l1
	au = n
	g = n
	h = n
	i = n
	ad = n
	av = n
h:
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	o = n
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	S = au
	F = av
l:
	bi = m.G1
	ax = 0
	if base.B2i32(bi == ax)|base.B2i32(o == ax) != 0 {
		goto m
	}
	j = S
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	aB = j
	p = g
	ae = h
	q = i
	k = ad
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	ag = aB
	ah = ae
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	br = m.G1
	if br == 0 {
		goto u
	}
	I = ag
	aE = ah
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	r = I
	ai = p
	e = aE
	T = q
x:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	ak = ai
z:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	aI = ak
D:
	bz = m.G1
	if bz == 0 {
		goto E
	}
	V = r
	al = aI
	am = T
	an = k
F:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	aU = an
H:
	v = V
	w = al
	x = e
	y = am
	t = aU
b:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	N = v
	O = w
	P = x
	Q = y
	R = t
c:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 4) != 0 {
		goto J
	}
K:
	ci = m.G1
	if ci == 0 {
		goto L
	}
	Y = N
	Z = O
	aa = P
	ab = Q
	ac = R
d:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(o == 5) != 0 {
		goto M
	}
N:
	cl = m.G1
	if cl == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 32
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = a0
	c = a7
	au = a1
	g = a2
	h = a3
	i = a4
	ad = a5
	av = a6
	goto h
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = E
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = F
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 32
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
	o = be
	goto j
k:
	bg = m.G0
	aw = bg - 16
	m.G0 = aw
	bh = *(*int32)(unsafe.Add(a, _consts[76]))
	S = bh
	F = aw
	goto l
m:
	m.StepsLeft = b - 1
	bj = Fn6075(m, c, S)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		z = S
		A = g
		B = h
		C = i
		D = ad
		E = 0
		goto a
	}
	j = bj
	goto n
o:
	if j == 0 {
		goto P
	}
	G = 6
	if d == c {
		v = j
		w = g
		x = h
		y = i
		t = G
		goto b
	}
	if d == 0 {
		N = j
		O = g
		P = h
		Q = i
		R = G
		goto c
	}
	if d&3 != 0 {
		N = j
		O = g
		P = h
		Q = i
		R = G
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm&31 != 12 {
		N = j
		O = g
		P = h
		Q = i
		R = G
		goto c
	}
	ay = d + 16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = az & -2
	aB = ay
	p = az
	ae = aA
	q = aA
	k = G
	goto p
P:
	v = j
	w = g
	x = h
	y = i
	t = 0
	goto b
q:
	H = ae
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = base.B2i32(H == 18081180)
	if H == 18081180 {
		I = bo
		aE = H
		goto v
	}
	aC = H + 52
	af = *(*int32)(unsafe.Add(a, uint32(aC)))
	if af != 0 {
		H = af
		goto Q
	}
	ag = aC
	ah = af
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, q, 18081180)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bq = m.G1
	if bq == aD {
		z = ag
		A = p
		B = ah
		C = q
		D = k
		E = aD
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aF = d + 20
	if p&1 == 0 {
		goto R
	}
	J = aF
S:
	if c == 0 {
		Y = I
		Z = p
		aa = J
		ab = q
		ac = k
		goto d
	}
	if c&3 != 0 {
		Y = I
		Z = p
		aa = J
		ab = q
		ac = k
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu&31 != 12 {
		Y = I
		Z = p
		aa = J
		ab = q
		ac = k
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	r = aH
	ai = aH
	e = J
	T = aG
	goto x
R:
	bt = *(*int32)(unsafe.Add(a, uint32(aF)))
	J = bt
	goto S
y:
	U = ai
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 18081180 {
		aI = U
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aj != 0 {
		U = aj
		goto T
	}
	ak = aj
	goto z
A:
	m.StepsLeft = b - 1
	Fn4019(m, r, 18081180)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		z = r
		A = ak
		B = e
		C = T
		D = k
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aJ = c + 20
	if T&1 == 0 {
		goto U
	}
	s = aJ
V:
	u = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bB != u {
		goto W
	}
	if u == 0 {
		v = r
		w = s
		x = e
		y = u
		t = k
		goto b
	}
	aK = 0
	aL = 8
	bC = *(*int32)(unsafe.Add(a, uint32(s+aL)))
	bD = *(*int32)(unsafe.Add(a, uint32(e+aL)))
	if bC != bD {
		v = r
		w = s
		x = e
		y = u
		t = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	V = F + 8
	al = s
	am = u
	an = aK
	goto F
U:
	bA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	s = bA
	goto V
W:
	v = r
	w = s
	x = e
	y = u
	t = 0
	goto b
G:
	aM = 0
	bF = m.G1
	if bF == 2 {
		goto X
	}
	W = 4110
	ao = d
	X = c
	ap = V
	aq = aM
Y:
	bP = m.G1
	if bP == 2 {
		goto Z
	}
	ar = aM
aa:
	bW = m.G1
	aN = 0
	if base.B2i32(bW == aN)|base.B2i32(ar == aN) != 0 {
		goto ab
	}
	as = X
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	at = aq
ae:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(ar == 1) != 0 {
		goto af
	}
	aP = W
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ce = m.G1
	if ce == 1 {
		z = V
		A = al
		B = e
		C = am
		D = an
		E = 3
		goto a
	}
	aU = aT
	goto H
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	bL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	W = bK
	ao = bO
	X = bL
	ap = bM
	aq = bN
	goto Y
f:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aS
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(L))) = W
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aR
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aT = 0
	goto e
Z:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ar = bV
	goto aa
ab:
	m.StepsLeft = b - 1
	bX = Fn4500(m, X)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aQ = X
		aR = aq
		aS = 0
		goto f
	}
	as = bX
	goto ac
ad:
	m.StepsLeft = b - 1
	b0 = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	at = b0
	goto ae
af:
	m.StepsLeft = b - 1
	b2 = Fn8127(m, W, ao, as, ap, 0, at)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b3 = m.G1
	if b3 == aO {
		aQ = as
		aR = at
		aS = aO
		goto f
	}
	aP = b2
	goto ag
ah:
	aT = aP
	goto e
I:
	m.G0 = F + 16
	m.StepsLeft = b
	return t
J:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16796388)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		z = N
		A = O
		B = P
		C = Q
		D = R
		E = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		z = Y
		A = Z
		B = aa
		C = ab
		D = ac
		E = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, a9, ba, bb, bc, bd, k, be, bf, bg, bh, bi, bj, d, e, w int32
	var am, U, an, bk, bl, bm, bn, bo, bp, bq, f, br, bs, ao, E, c int32
	var bt, ap, bu, bv, aq, V, ar, bw, bx, as, F, x, by, bz, at, W int32
	var bA, bB, bC, bD, bE, au, bF, bG, l, av, bH, bI, bJ, bK, bL, bM int32
	var bN, X, bO, aw, G, ax, bP, H, bQ, ay, bR, bS, Y, bT, y, az int32
	var bU, bV, Z, bW, bX, aA, bY, aB, bZ, aC, aD, aE, b0, b1, b2, b3 int32
	var b4, b5, aF, b6, b7, b8, aa, b9, I, ca, aG, n, g, cb, aH, cc int32
	var cd, h, z, ab, ce, aI, cf, cg, aJ, ch, ac, ci, aK, cj, A, i int32
	var ck, aL, cl, cm, aM, cn, co, aN, J, aO, aP, cp, ad, cq, cr, cs int32
	var ct, cu, K, cv, cw, cx, cy, o, L, aQ, aR, cz, cA, cB, cC, cD int32
	var cE, cF, ae, cG, cH, aS, B, j, cI, cJ, aT, cK, cL, aU, N, cM int32
	var aV, cN, cO, af, ag, cP, aW, cQ, cR, aX, aY, aZ, a0, cS, cT, cU int32
	var cV, cW, cX, O, cY, cZ, c0, a1, c1, ah, c2, a2, C, c3, P, c4 int32
	var c5, c6, Q, c7, a3, c8, c9, a4, a5, ai, da, db, dc, a6, dd, a7 int32
	var a8, D, R, S, T, de, aj, df, dg, p, q, r, s, t, dh, di int32
	var dj, dk, dl, dm, u, dn, do, dp int32
	var dq, ak, al int64
	v = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	d = l0
	e = l1
	w = l2
	am = v
	U = v
	an = v
j:
	bk = m.G1
	if bk == 2 {
		goto k
	}
	f = v
l:
	br = m.G1
	if br == 0 {
		goto m
	}
	E = am
	c = an
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	as = v
	F = E
	x = U
p:
	by = m.G1
	if as&base.B2i32(by == 0) != 0 {
		n = d
		g = F
		goto d
	}
	bz = m.G1
	at = 0
	if base.B2i32(bz == at)|base.B2i32(f == at) != 0 {
		goto q
	}
	I = F
r:
	ca = m.G1
	if ca == 0 {
		goto s
	}
	n = d
	g = I
d:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	h = n
	z = e
	ab = x
u:
	ce = m.G1
	if z != 0 {
		goto v
	}
	aI = 1
w:
	if aI != 0 {
		goto x
	}
	aK = z
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	A = aK
	i = ab
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aM = g
C:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = aN
	aO = base.B2i32(aN == 10)
E:
	if aO != 0 {
		goto F
	}
	aP = 1
G:
	if aP != 0 {
		goto H
	}
	C = A
I:
	c3 = m.G1
	if c3 != 0 {
		goto J
	}
	P = c + 8
K:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	c6 = m.G1
	if c6 == 0 {
		goto N
	}
	D = h
	R = C
	S = P
	T = i
b:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	dg = m.G1
	if dg == 0 {
		goto Q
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
	k = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+20))
	d = be
	e = bf
	w = bg
	am = bh
	U = bj
	an = bi
	goto j
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = t
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 24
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
	f = bq
	goto l
m:
	bs = m.G0
	ao = bs - 32
	m.G0 = ao
	E = base.B2i32(d <= 0)
	c = ao
	goto n
o:
	if E != 0 {
		D = d
		R = e
		S = E
		T = U
		goto b
	}
	ap = 2
	bu = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ap)%32)+e-4)))
	bv = m.G0
	aq = 16
	V = bv - aq
	m.G0 = V
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ar
	bw = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	bx = Fn8587(m, bw)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + aq
	as = base.B2i32(bx == 0)
	F = ap
	x = bu
	goto p
q:
	W = 0
	bA = m.G1
	if bA == 2 {
		goto R
	}
	l = x
	av = W
S:
	bH = m.G1
	if bH == 2 {
		goto T
	}
	X = W
U:
	bO = m.G1
	if bO == 0 {
		goto V
	}
	G = av
	ax = W
W:
	bP = m.G1
	if bP == 0 {
		goto X
	}
	H = G
Y:
	bQ = m.G1
	ay = 0
	if base.B2i32(bQ == ay)|base.B2i32(X == ay) != 0 {
		goto Z
	}
	Y = l
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	y = Y
	az = H
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
	Z = az
ae:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(X == 1) != 0 {
		goto af
	}
	aB = y
ag:
	bZ = m.G1
	if bZ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b9 = m.G1
	if b9 == 1 {
		p = d
		q = e
		r = F
		s = x
		t = 0
		goto a
	}
	I = aa
	goto r
R:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	bG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	l = bF
	av = bG
	goto S
e:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aE
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aC
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	aa = 0
	goto c
T:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	X = bN
	goto U
V:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	G = aw
	ax = aw & 32768
	goto W
X:
	if ax != 0 {
		y = l
		az = G
		goto ac
	}
	H = int32(uint32(G)>>16) & 15
	goto Y
Z:
	m.StepsLeft = b - 1
	bR = Fn4745(m, l, H)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aC = l
		aD = H
		aE = 0
		goto e
	}
	Y = bR
	goto aa
ab:
	aa = Y
	goto c
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(y+28)))
	Z = bV
	goto ae
af:
	m.StepsLeft = b - 1
	bX = Fn4745(m, y, Z)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bY = m.G1
	if bY == aA {
		aC = y
		aD = Z
		aE = aA
		goto e
	}
	aB = bX
	goto ag
ah:
	aa = aB
	goto c
s:
	aG = d - 1
	if aG != 0 {
		n = aG
		g = I
		goto d
	}
	D = 0
	R = e
	S = I
	T = x
	goto b
t:
	aH = base.B2i32(n != 1)
	if n != 1 {
		D = n
		R = e
		S = g
		T = aH
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	cd = *(*int32)(unsafe.Add(a, _consts[77]))
	h = cc
	z = cd
	ab = aH
	goto u
v:
	aI = ce
	goto w
x:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto ai
	}
	ac = z
aj:
	ci = m.G1
	if ci == 0 {
		goto ak
	}
al:
	aK = ac
	goto y
ai:
	m.StepsLeft = b - 1
	cg = Fn7939(m, 16786084, 9)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	ch = m.G1
	if ch == aJ {
		p = h
		q = z
		r = g
		s = ab
		t = aJ
		goto a
	}
	ac = cg
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[77])) = ac
	goto al
z:
	A = 1
	i = c + 28
	goto A
B:
	aL = 1
	m.StepsLeft = b - 1
	cl = Fn3477(m, g, 18726628, aL, i)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == aL {
		p = h
		q = A
		r = g
		s = i
		t = 2
		goto a
	}
	aM = cl
	goto C
D:
	J = aM
	aO = i
	goto E
F:
	aP = cn
	goto G
H:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto am
	}
	ah = A
an:
	c2 = m.G1
	if c2 != 0 {
		goto ao
	}
	a2 = base.B2i32(ah != 0)
ap:
	C = a2
	goto I
am:
	ad = 0
	cq = m.G1
	if cq == 2 {
		goto aq
	}
	o = J
	L = 16786084
	aQ = ad
	aR = ad
ar:
	cz = m.G1
	if cz == 2 {
		goto as
	}
	ae = ad
at:
	cG = m.G1
	if cG == 0 {
		goto au
	}
	B = aQ
	j = aR
av:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
	cJ = m.G1
	aT = 0
	if base.B2i32(cJ == aT)|base.B2i32(ae == aT) != 0 {
		goto ax
	}
ay:
	cL = m.G1
	if cL != 0 {
		goto az
	}
	aU = base.B2i32(o != 2)
aA:
	N = aU
f:
	cM = m.G1
	if cM == 0 {
		goto aB
	}
	aV = N
aC:
	cN = m.G1
	if cN == 0 {
		goto aD
	}
	af = o
	ag = L
aE:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(ae == 1) != 0 {
		goto aF
	}
aG:
	cR = m.G1
	if cR == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c1 = m.G1
	if c1 == 1 {
		p = h
		q = A
		r = J
		s = i
		t = 3
		goto a
	}
	ah = a1
	goto an
aq:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(K)))
	cw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = cv
	L = cw
	aQ = cy
	aR = cx
	goto ar
h:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = a0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aX
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aZ
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	a1 = 0
	goto g
as:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ae = cF
	goto at
au:
	cH = m.G0
	aS = cH - 32
	m.G0 = aS
	B = 1
	j = aS
	goto av
aw:
	switch o {
	case 0:
		goto aI
	default:
	case 6:
		N = B
		goto f
	}
	aV = B
	goto aC
aI:
	N = 0
	goto f
ax:
	m.StepsLeft = b - 1
	Fn4006(m, 17977440, j)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aX = o
		aY = L
		aZ = B
		a0 = 0
		goto h
	}
	goto ay
az:
	aU = B
	goto aA
aB:
	m.G0 = j + 32
	a1 = N
	goto g
aD:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = o
	cO = *(*int32)(unsafe.Add(a, _consts[3]))
	af = cO
	ag = j + 16
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3993(m, af, 17977440, ag)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cQ = m.G1
	if cQ == aW {
		aX = af
		aY = ag
		aZ = aV
		a0 = aW
		goto h
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	a2 = ah
	goto ap
J:
	P = J
	goto K
L:
	m.StepsLeft = b - 1
	Fn7824(m, P, h, 10)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		p = h
		q = C
		r = P
		s = i
		t = 4
		goto a
	}
	goto M
N:
	dq = int64(*(*int32)(unsafe.Add(a, uint32(w+12))))
	ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(dq) <= uint64(int64(uint64(ak)>>3)) {
		goto aJ
	}
	Q = w + 16
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	a3 = c7 & 8192
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if c8 == 1 {
		goto aK
	}
	if a3 != 0 {
		goto aL
	}
	a6 = Q
aM:
	if C != 0 {
		goto aN
	}
	al = ak ^ 7
aO:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(a6+base.I32_wrap_i64(int64(uint64(al)>>3))))))
	a7 = int32(uint32(dd) >> (uint(base.I32_wrap_i64(al)&7) % 32))
aP:
	a8 = (0 - a7&1) & 6
aQ:
	m.G0 = c + 32
	m.StepsLeft = b
	return a8
aJ:
	a8 = 2
	goto aQ
aK:
	if a3 != 0 {
		goto aR
	}
	a4 = Q
aS:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C != 0 {
		goto aT
	}
	ai = a5 ^ 7
aU:
	da = base.I32_div_s(ai, int32(8))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da+a4))))
	a7 = int32(uint32(db) >> (uint(ai&7) % 32))
	goto aP
aR:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a4 = c9
	goto aS
aT:
	ai = a5
	goto aU
aL:
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	a6 = dc
	goto aM
aN:
	al = ak
	goto aO
O:
	aj = 1
	m.StepsLeft = b - 1
	Fn8601(m, D, aj, aj)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == aj {
		p = D
		q = R
		r = S
		s = T
		t = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, _consts[78]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[79]))
	if aT == ac {
		goto aa
	}
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn3993(m, z, 16838417, ae)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[79]))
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
	a2 = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn3993(m, B, 16838417, 0)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[80]))
	if a8 == d {
		goto ad
	}
	ag = *(*int32)(unsafe.Add(a, _consts[81]))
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
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	D = bc
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16859359, 0)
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
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	E = bh
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16838439, 0)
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
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	F = bm
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16805787, 0)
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
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = br
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16805787, 0)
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
func Fn7836(m *base.Module, l0 int32, l1 int32) int32 {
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
	a9 = Fn3568(m, h)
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
	bc = *(*int32)(unsafe.Add(a, _consts[27]))
	if bc <= ao {
		D = 0
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[28])))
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
	bh = Fn7834(m, h, q)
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
		x = 18725124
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
	ar = 18726620
aq:
	x = ar
	goto b
ao:
	x = 18725120
	goto b
an:
	x = 18725116
	goto b
ap:
	ar = 18725052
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
	bq = Fn7532(m, H, f, av)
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
	bv = *(*int32)(unsafe.Add(a, _consts[82]))
	z = bv
	goto L
M:
	ay = bw
	goto N
O:
	m.StepsLeft = b - 1
	by = Fn7864(m, d)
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
	bB = 18726640
	K = *(*int32)(unsafe.Add(a, _consts[82]))
	if K != 0 {
		goto au
	}
	az = o
av:
	*(*int32)(unsafe.Add(a, _consts[82])) = az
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
	Fn7059(m, A)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto aC
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn9849(m, A)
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
	b9 = Fn7865(m, L)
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
	cd = Fn7864(m, d)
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
	Y = 4331
	Z = W
	aa = 4332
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
	cC = Fn4149(m, ad, Y, Z, aa, ab)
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
func Fn8050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aC = Fn5901(m, f)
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
	if y == 18085280 {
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
	Fn4019(m, w, 18085280)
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
	aN = *(*int32)(unsafe.Add(a, _consts[43]))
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
	aQ = Fn4537(m, 8, 4)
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
	Fn4020(m, e, 16867768)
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
	aX = *(*int32)(unsafe.Add(a, _consts[3]))
	B = aX
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16865401, 0)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = a2
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16890136, 0)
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
func Fn8105(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[83]))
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
	a9 = Fn8093(m, c, e, i, h, 0)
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
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[85]))) = 0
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
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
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
	Fn9753(m, 16982940, 16908789, 108, 16851700)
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
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[90])) = d
	m.StepsLeft = b - 1
	Fn9862(m, d)
	a = m.M
	b = m.StepsLeft
	L = -1
	goto b
ah:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = 2
	*(*int32)(unsafe.Add(a, _consts[88])) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	L = bv
	goto b
ag:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = 2
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = ag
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
	bM = *(*int32)(unsafe.Add(a, _consts[84]))
	x = bM
	goto C
D:
	am = 1
	m.StepsLeft = b - 1
	bO = Fn9814(m, 17006130, 61, am, x)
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
	Fn9754(m, an)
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
	Fn4017(m, 16908950, 2360, 16848640, 16898931)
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
func Fn8293(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aV, aW, aX, aY, aZ, o, a0, a1, a2, a3, a4, a5, d, c, ar int32
	var J, as, p, a6, a7, a8, a9, ba, bb, bc, e, bd, be, at, K, v int32
	var bf, au, bg, av, bh, U, V, W, bi, aw, bj, bk, X, bl, ax, w int32
	var bm, bn, ay, bo, x, bp, y, bq, az, z, br, bs, L, n, q, bt int32
	var aA, bu, bv, bw, bx, by, A, bz, bA, bB, bC, bD, N, Y, Z, aa int32
	var ab, bE, bF, bG, bH, bI, bJ, bK, bL, aB, aC, bM, bN, aD, bO, bP int32
	var bQ, bR, bS, bT, bU, B, bV, bW, bX, aE, bY, r, bZ, b0, aF, aG int32
	var b1, b2, b3, ac, b4, aH, ad, b5, aI, b6, b7, b8, b9, ca, aJ, cb int32
	var cc, ae, aK, cd, ce, cf, cg, ch, ci, cj, aL, ck, cl, af, cm, ag int32
	var ah, cn, aM, co, cp, cq, cr, cs, ct, cu, cv, aN, cw, cx, cy, cz int32
	var cA, ai, aj, ak, cB, cC, cD, aO, cE, al, C, O, P, cF, cG, cH int32
	var Q, cI, aP, cJ, cK, cL, cM, cN, am, cO, cP, cQ, f, R, an, cR int32
	var cS, cT, cU, cV, cW, cX, s, cY, aQ, cZ, c0, g, c1, D, c2, ao int32
	var E, c3, aR, c4, aS, c5, c6, c7, c8, F, c9, aT, da, db, S, dc int32
	var dd, de, df, T, dg, dh, di, G, H, I, dj, dk, dl, dm, dn, do int32
	var ap, dp, dq, dr, aU, ds, aq, dt, du, dv, dw, h, i, j, k, l int32
	var dx, dy, dz, dA, dB, dC, t, dD, dE, dF int32
	_ = du
	u = 0
	aV = m.G1
	if aV == 2 {
		goto l
	}
	d = l0
	c = l1
	ar = u
	J = u
	as = u
	p = u
m:
	a6 = m.G1
	if a6 == 2 {
		goto n
	}
	e = u
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	K = ar
	v = as
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	W = K
s:
	bi = m.G1
	aw = 0
	if base.B2i32(bi == aw)|base.B2i32(e == aw) != 0 {
		goto t
	}
	X = W
u:
	bl = m.G1
	if X != 0 {
		goto v
	}
	ax = 1
w:
	if ax == 0 {
		goto c
	}
	w = X
e:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	x = w
y:
	bp = m.G1
	if bp != 0 {
		goto z
	}
	y = x - 2
A:
	bq = m.G1
	if bq == 0 {
		goto B
	}
	L = x
	n = y
	q = p
C:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	r = L
E:
	bZ = m.G1
	b0 = m.G1
	if b0 != 0 {
		goto F
	}
	aF = base.B2i32(r == 2)
G:
	if aF != 0 {
		goto H
	}
	aG = 1
I:
	if aG != 0 {
		goto J
	}
	ad = r
K:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	cA = m.G1
	if cA == 0 {
		goto N
	}
	ai = ad
	aj = n
	ak = q
O:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	aO = c
Q:
	cE = m.G1
	if cE == 0 {
		goto c
	}
	al = aO
	C = ai
	O = aj
	P = ak
R:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	Q = al
T:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	aq = Q
V:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
c:
	dw = m.G1
	if dw == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = a0
	c = a5
	ar = a1
	J = a2
	as = a3
	p = a4
	goto m
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = l
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 24
	m.StepsLeft = b
	return 0
n:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	e = bc
	goto o
p:
	be = m.G0
	at = be - 16
	m.G0 = at
	K = base.B2i32(c == 2)
	v = at
	goto q
r:
	if K != 0 {
		w = K
		goto e
	}
	au = c & 1
	if au != 0 {
		w = au
		goto e
	}
	bg = base.B2i32(c == 0)
	if c == 0 {
		V = bg
		goto h
	}
	av = c & 2
	if av != 0 {
		V = av
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	U = bh&31 - 5
	switch U {
	case 0, 5:
		w = U
		goto e
	default:
		V = U
	}
h:
	W = V
	goto s
t:
	m.StepsLeft = b - 1
	bj = Fn8294(m, c, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = c
		i = W
		j = J
		k = p
		l = 0
		goto a
	}
	X = bj
	goto u
v:
	ax = bl
	goto w
x:
	m.StepsLeft = b - 1
	bn = Fn8217(m, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bo = m.G1
	if bo == ay {
		h = c
		i = w
		j = J
		k = p
		l = ay
		goto a
	}
	x = bn
	goto y
z:
	y = J
	goto A
B:
	switch y {
	case 0:
	default:
		al = c
		C = x
		O = y
		P = p
		goto R
	case 8:
		ai = x
		aj = y
		ak = p
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	if d == 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	z = d + 4
d:
	br = *(*int32)(unsafe.Add(a, _consts[91]))
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	L = bs
	n = br
	q = v + 12
	goto C
i:
	switch d {
	case 0:
		z = 18725124
		goto d
	default:
	case 2:
		goto Y
	case 6:
		goto Z
	}
	if d&1 != 0 {
		goto aa
	}
	az = 18726620
ab:
	z = az
	goto d
Z:
	z = 18725120
	goto d
Y:
	z = 18725116
	goto d
aa:
	az = 18725052
	goto ab
D:
	aA = 2
	bu = m.G1
	if bu == aA {
		goto ac
	}
	N = L
	Y = n
	Z = 1
	aa = q
	ab = aA
ad:
	bE = m.G1
	bF = m.G1
	if bF == 2 {
		goto ae
	}
	aB = 0
af:
	if base.B2i32(bE == 0)|base.B2i32(aB == 0) != 0 {
		goto ag
	}
	aD = N
ah:
	bO = m.G1
	if bO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bY = m.G1
	if bY == 1 {
		h = c
		i = L
		j = n
		k = q
		l = 2
		goto a
	}
	r = aE
	goto E
ac:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+16))
	N = bz
	Y = bA
	Z = bB
	aa = bC
	ab = bD
	goto ad
aj:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aC
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(B))) = N
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ab
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	aE = 0
	goto j
ae:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aB = bL
	goto af
ag:
	aC = 0
	m.StepsLeft = b - 1
	bM = Fn8637(m, N, Y, Z, aa, ab, aC)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto aj
	}
	aD = bM
	goto ah
ai:
	aE = aD
	goto j
F:
	aF = n
	goto G
H:
	aG = bZ
	goto I
J:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 3) != 0 {
		goto ak
	}
	ac = r
al:
	b4 = m.G1
	if ac != 0 {
		goto am
	}
	aH = 1
an:
	if aH == 0 {
		goto c
	}
	ad = ac
	goto K
ak:
	m.StepsLeft = b - 1
	b2 = Fn8294(m, r, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		h = c
		i = r
		j = n
		k = q
		l = 3
		goto a
	}
	ac = b2
	goto al
am:
	aH = b4
	goto an
L:
	aI = 0
	b6 = m.G1
	if b6 == 2 {
		goto ao
	}
	ae = c
	aK = aI
ap:
	cd = m.G1
	if cd == 2 {
		goto aq
	}
	aL = aI
ar:
	ck = m.G1
	if ck == 0 {
		goto as
	}
	ag = ae
	ah = aK
at:
	cn = m.G1
	aM = 0
	if base.B2i32(cn == aM)|base.B2i32(aL == aM) != 0 {
		goto au
	}
av:
	cp = m.G1
	if cp == 0 {
		goto aw
	}
ax:
	cz = m.G1
	if cz == 1 {
		h = c
		i = ad
		j = n
		k = q
		l = 4
		goto a
	}
	goto M
ao:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ae = cb
	aK = cc
	goto ap
ay:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ag
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ah
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	goto ax
aq:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aL = cj
	goto ar
as:
	cl = m.G0
	af = cl - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	cm = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = cm
	ah = af
	goto at
au:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16996517, ah)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ay
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	cC = Fn8215(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = c
		i = ai
		j = aj
		k = ak
		l = 5
		goto a
	}
	aO = cC
	goto Q
S:
	m.StepsLeft = b - 1
	cG = Fn8219(m, C)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		h = al
		i = C
		j = O
		k = P
		l = 6
		goto a
	}
	Q = cG
	goto T
U:
	aP = 0
	cJ = m.G1
	if cJ == 2 {
		goto az
	}
	f = d
	R = Q
	an = aP
aA:
	cR = m.G1
	if cR == 2 {
		goto aB
	}
	s = aP
aC:
	cY = m.G1
	aQ = 0
	if base.B2i32(cY == aQ)|base.B2i32(s == aQ) != 0 {
		goto aD
	}
	g = R
aE:
	c1 = m.G1
	if c1 != 0 {
		goto aF
	}
	D = base.B2i32(f == 0)
aG:
	c2 = m.G1
	if c2 == 0 {
		goto aH
	}
	E = D
aI:
	c3 = m.G1
	if E != 0 {
		goto aJ
	}
	aR = 1
aK:
	if aR != 0 {
		goto aL
	}
aM:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(s == 2) != 0 {
		goto aN
	}
	F = E
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
	S = F
aQ:
	dc = m.G1
	if dc == 0 {
		goto aR
	}
aS:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(s == 3) != 0 {
		goto aT
	}
f:
	df = m.G1
	if df == 0 {
		goto aU
	}
	T = S
g:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(s == 4) != 0 {
		goto aV
	}
aW:
	di = m.G1
	if di == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ds = m.G1
	if ds == 1 {
		h = Q
		i = C
		j = O
		k = P
		l = 7
		goto a
	}
	aq = aU
	goto V
az:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	cP = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	f = cO
	R = cQ
	an = cP
	goto aA
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = I
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = f
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = H
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	aU = 0
	goto k
aB:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	s = cX
	goto aC
aD:
	m.StepsLeft = b - 1
	cZ = Fn8226(m, R)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		G = R
		H = an
		I = 0
		goto b
	}
	g = cZ
	goto aE
aF:
	D = an
	goto aG
aH:
	if D != 0 {
		T = D
		goto g
	}
	if f&3 != 0 {
		T = D
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao&2048 != 0 {
		T = ao
		goto g
	}
	E = base.B2i32(ao&16415 != 16389)
	goto aI
aJ:
	aR = c3
	goto aK
aL:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(s == 1) != 0 {
		goto aY
	}
aZ:
	goto aM
aY:
	m.StepsLeft = b - 1
	Fn7564(m, f)
	a = m.M
	b = m.StepsLeft
	aS = 1
	c5 = m.G1
	if c5 == aS {
		G = g
		H = E
		I = aS
		goto b
	}
	goto aZ
aN:
	m.StepsLeft = b - 1
	c7 = Fn8214(m, f)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		G = g
		H = E
		I = 2
		goto b
	}
	F = c7
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(F+20))) = 2
	*(*int32)(unsafe.Add(a, uint32(F+16))) = g
	aT = F + 28
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	db = da&34815 | 4096
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(db)
	S = base.B2i32(g == 0)
	goto aQ
aR:
	if S != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4467(m, f, g)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		G = g
		H = S
		I = 3
		goto b
	}
	goto f
aU:
	aU = f
	goto k
aV:
	m.StepsLeft = b - 1
	Fn4103(m, f)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		G = g
		H = T
		I = 4
		goto b
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	du = Fn8232(m, aq)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = aq
		i = C
		j = O
		k = P
		l = 8
		goto a
	}
	goto c
X:
	m.G0 = v + 16
	m.StepsLeft = b
	return d
}
func Fn8370(m *base.Module, l0 int32) int32 {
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
	b5 = Fn3569(m, n)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(aw<<4)+uint32(_consts[28])))
	ax = b9
	goto aa
x:
	if o != 0 {
		am = o
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, _consts[41]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[43]))
	aF = *(*int32)(unsafe.Add(a, _consts[41]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9086(m, W, v, s)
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
	dh = *(*int32)(unsafe.Add(a, _consts[41]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[43]))
	a2 = *(*int32)(unsafe.Add(a, _consts[41]))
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
	ba = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9086(m, ac, E, B)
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
	bh = *(*int32)(unsafe.Add(a, _consts[44]))
	if bh == 0 {
		af = G
		goto h
	}
	H = d + 12
	ae = bh
	goto aB
aC:
	m.StepsLeft = b - 1
	dX = Fn7464(m, ae, j, H)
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
	d2 = *(*int32)(unsafe.Add(a, _consts[41]))
	if d2 == 0 {
		goto aV
	}
aW:
	m.G0 = d + 16
	bq = af
	goto i
aV:
	I = *(*int32)(unsafe.Add(a, _consts[43]))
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
	em = *(*int32)(unsafe.Add(a, _consts[27]))
	if em <= bt {
		aj = 0
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(bt<<4)+uint32(_consts[28])))
	aj = en
o:
	bu = aj
a2:
	ak = bu
	goto J
aZ:
	m.StepsLeft = b - 1
	ej = Fn3584(m, e)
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
	ep = *(*int32)(unsafe.Add(a, _consts[41]))
	if ep != 0 {
		am = ak
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[43]))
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
func Fn8469(m *base.Module, l0 int32, l1 int32) {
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
	b0 = *(*int32)(unsafe.Add(a, _consts[41]))
	b1 = *(*int32)(unsafe.Add(a, _consts[92]))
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
	aD = *(*int32)(unsafe.Add(a, _consts[41]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[43]))
	aK = *(*int32)(unsafe.Add(a, _consts[41]))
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
	aS = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9086(m, Z, L, I)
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
	cK = Fn8450(m, l, i)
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
	cQ = Fn4475(m, ba, 12)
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
	Fn7976(m, ai, ak, aj)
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
	Fn4615(m, e)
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
	Fn4615(m, ap)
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
	bw = *(*int32)(unsafe.Add(a, _consts[41]))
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
	T = *(*int32)(unsafe.Add(a, _consts[43]))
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
	dC = *(*int32)(unsafe.Add(a, _consts[93]))
	U = dC
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16804211, 0)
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
	dH = *(*int32)(unsafe.Add(a, _consts[21]))
	aw = dH
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16830376, 0)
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
func Fn8629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aP, aQ, aR, aS, aT, g, aU, aV, aW, aX, aY, aZ, a0, e, z int32
	var d, ai, aj, P, A, a1, a2, a3, a4, a5, a6, a7, h, a8, ak, a9 int32
	var x, B, ba, C, al, y, D, Q, bb, am, an, bc, bd, k, be, E int32
	var bf, R, S, bg, ao, bh, T, bi, bj, F, U, V, bk, bl, ap, bm int32
	var aq, ar, as, at, G, H, l, n, bn, bo, bp, bq, br, bs, W, bt int32
	var bu, bv, X, Y, Z, bw, bx, by, bz, bA, bB, bC, au, bD, I, bE int32
	var av, bF, bG, aw, bH, bI, bJ, bK, bL, bM, bN, aa, bO, bP, bQ, ax int32
	var bR, c, bS, bT, ab, bU, bV, bW, bX, i, ac, o, ay, bY, az, aA int32
	var bZ, J, ad, K, b0, aB, b1, aC, b2, b3, f, b4, b5, aD, b6, aE int32
	var ae, b7, af, b8, b9, ca, cb, cc, aF, cd, ce, aG, aH, cf, cg, ch int32
	var ci, cj, ck, cl, aI, cm, cn, aJ, co, L, N, cp, cq, aK, O, cr int32
	var aL, cs, ct, aM, ag, cu, cv, cw, cx, cy, cz, cA, aN, cB, cC, cD int32
	var aO, cE, ah, cF, cG, cH, cI, p, q, r, s, t, u, v, cJ, cK int32
	var cL, cM, cN, cO, j, cP, cQ, cR int32
	_ = b5
	w = 0
	aP = m.G1
	if aP == 2 {
		goto g
	}
	e = l0
	z = l1
	d = l2
	ai = w
	aj = w
	P = w
	A = w
h:
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	h = w
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	x = ai
	B = aj
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	y = x
	D = B
	Q = P
n:
	bb = m.G1
	am = 0
	if base.B2i32(bb == am)|base.B2i32(h == am) != 0 {
		goto o
	}
	k = Q
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	E = D
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	S = E
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	T = S
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	F = y
	U = T
	V = k
c:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	ar = U
	as = V
	at = A
y:
	G = F
	H = ar
	l = as
	n = at
z:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	c = d
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	J = e
	ad = G
	K = H
D:
	b0 = m.G1
	if J != 0 {
		goto E
	}
	aB = 1
F:
	if aB != 0 {
		goto G
	}
H:
	cI = m.G1
	if cI == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 28
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aU
	z = a0
	d = aV
	ai = aW
	aj = aX
	P = aY
	A = aZ
	goto h
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = v
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 28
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
	h = a7
	goto j
k:
	ak = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	x = ak
	B = base.B2i32(a9&15 != 11)
	goto l
m:
	if B != 0 {
		F = x
		U = B
		V = P
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(x+8)))
	al = base.B2i32(C == 0)
	if C == 0 {
		F = x
		U = C
		V = al
		goto c
	}
	y = 0
	D = C
	Q = al
	goto n
o:
	an = 0
	m.StepsLeft = b - 1
	bc = Fn8670(m, D, an)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		p = e
		q = d
		r = y
		s = D
		t = Q
		u = A
		v = an
		goto a
	}
	k = bc
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = d
	E = base.B2i32(d == 0)
	goto r
s:
	if E != 0 {
		T = E
		goto b
	}
	R = d & 3
	if R != 0 {
		T = R
		goto b
	}
	S = R
	goto t
u:
	m.StepsLeft = b - 1
	Fn4467(m, k, d)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bh = m.G1
	if bh == ao {
		p = e
		q = d
		r = y
		s = S
		t = k
		u = A
		v = ao
		goto a
	}
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, uint32(e+16)))
	G = y
	H = bj
	l = k
	n = 1
	goto z
x:
	bl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ap = F + 4
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bm + 1
	aq = 0
	ar = bl
	as = aq
	at = aq
	goto y
A:
	bo = m.G1
	if bo == 2 {
		goto J
	}
	X = 6
	Y = d
	Z = 20
K:
	bw = m.G1
	if bw == 2 {
		goto L
	}
	au = 0
M:
	bD = m.G1
	if bD == 0 {
		goto N
	}
	I = X
O:
	bE = m.G1
	av = 0
	if base.B2i32(bE == av)|base.B2i32(au == av) != 0 {
		goto P
	}
	aw = I
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bR = m.G1
	if bR == 1 {
		p = e
		q = d
		r = G
		s = H
		t = l
		u = n
		v = 2
		goto a
	}
	c = ax
	goto B
J:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	bu = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = bt
	Y = bu
	Z = bv
	goto K
S:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	ax = 0
	goto d
L:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	au = bC
	goto M
N:
	I = X<<12 | 256 | 26
	goto O
P:
	m.StepsLeft = b - 1
	bF = Fn4463(m, Y, I, Z)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto S
	}
	aw = bF
	goto Q
R:
	ax = aw
	goto d
C:
	bT = m.G0
	ab = bT - 16
	m.G0 = ab
	bU = *(*int32)(unsafe.Add(a, _consts[41]))
	if bU == 0 {
		goto T
	}
U:
	m.G0 = ab + 16
	*(*int32)(unsafe.Add(a, uint32(c+16))) = H
	*(*int32)(unsafe.Add(a, uint32(c+12))) = z
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	i = bW
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = bX&3932160 | i&-3932161
	if ac != i {
		goto W
	}
	az = i
	aA = ac
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ | 2097152
	J = base.B2i32(n == 0)
	ad = az
	K = aA
	goto D
T:
	bV = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bV
	goto U
W:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == i {
		goto Y
	}
	ay = o
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	bY = base.B2i32(o != i)
	if o != i {
		i = o
		goto V
	}
	az = o
	aA = bY
	goto X
Y:
	ay = ac
	goto Z
E:
	aB = b0
	goto F
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 3) != 0 {
		goto aa
	}
	f = ad
ab:
	b4 = m.G1
	if b4 == 0 {
		goto ac
	}
	ae = J
ad:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
	ah = ae
af:
	cF = m.G1
	if cF == 0 {
		goto ag
	}
ah:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
aj:
	goto H
aa:
	aC = 1
	m.StepsLeft = b - 1
	b2 = Fn4475(m, aC, 48)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == aC {
		p = J
		q = c
		r = ad
		s = K
		t = l
		u = n
		v = 3
		goto a
	}
	f = b2
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	b5 = 18691708
	aD = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aD
	*(*int32)(unsafe.Add(a, _consts[94])) = aD + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aE = b6&240 | 11
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aE)
	ae = aE
	goto ad
ae:
	af = 0
	b8 = m.G1
	if b8 == 2 {
		goto ak
	}
	aG = af
	aH = af
al:
	cf = m.G1
	if cf == 2 {
		goto am
	}
	aI = af
an:
	cm = m.G1
	if cm == 0 {
		goto ao
	}
	L = aG
	N = aH
ap:
	cp = m.G1
	if cp == 0 {
		goto aq
	}
	O = L
ar:
	cr = m.G1
	aL = 0
	if base.B2i32(cr == aL)|base.B2i32(aI == aL) != 0 {
		goto as
	}
	aM = O
at:
	ag = aM
e:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cE = m.G1
	if cE == 1 {
		p = ae
		q = c
		r = f
		s = K
		t = l
		u = n
		v = 4
		goto a
	}
	ah = aO
	goto af
ak:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aF)))
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = cd
	aH = ce
	goto al
av:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = O
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = N
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	aO = 0
	goto f
am:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aI = cl
	goto an
ao:
	cn = m.G0
	aJ = cn - 16
	m.G0 = aJ
	co = *(*int32)(unsafe.Add(a, _consts[95]))
	L = co
	N = aJ
	goto ap
aq:
	if L == 0 {
		goto aw
	}
	cq = *(*int32)(unsafe.Add(a, _consts[96]))
	if cq == 0 {
		ag = L
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aK
	O = aK
	goto ar
aw:
	ag = 18709248
	goto e
as:
	m.StepsLeft = b - 1
	cs = Fn8865(m, O)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto av
	}
	aM = cs
	goto at
au:
	m.G0 = N + 16
	aO = ag
	goto f
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ah
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn8630(m, c, f, l)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		p = ah
		q = c
		r = f
		s = K
		t = l
		u = n
		v = 5
		goto a
	}
	goto aj
I:
	m.StepsLeft = b
	return c
}
func Fn8703(m *base.Module, l0 int32, l1 int32) int32 {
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
	aV = Fn6432(m, s, t)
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
	Fn4013(m, 16906875, k)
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
func Fn8770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aM, aN, aO, aP, aQ, e, aR, aS, aT, aU, aV, aW, aX, aY, x int32
	var y, f, ad, ae, af, ag, j, aZ, a0, a1, a2, a3, a4, a5, k, a6 int32
	var a7, L, ah, l, z, N, n, a8, ai, o, d, a9, aj, ba, ak, al int32
	var bb, bc, c, bd, am, be, h, A, bf, an, O, P, bg, ao, bh, bi int32
	var bj, ap, p, B, bk, bl, aq, Q, bm, bn, C, D, E, bo, ar, bp int32
	var bq, R, br, F, G, H, bs, bt, as, bu, bv, bw, bx, by, at, bz int32
	var bA, S, au, bB, bC, bD, bE, bF, bG, bH, av, bI, bJ, I, bK, T int32
	var U, bL, aw, bM, bN, bO, bP, bQ, bR, bS, bT, ax, bU, bV, bW, bX int32
	var bY, V, W, X, Y, bZ, ay, az, aA, aB, Z, aa, aC, ab, b0, aD int32
	var aE, b1, aF, aG, aH, J, aI, ac, q, K, b2, b3, aJ, b4, b5, aK int32
	var aL, b6, r, s, t, u, v, w, b7, b8, b9, ca, cb, cc, g, cd int32
	var ce, cf int32
	i = 0
	aM = m.G1
	if aM == 2 {
		goto d
	}
	x = l0
	y = l1
	f = l2
	ad = i
	ae = i
	af = i
	ag = i
	j = i
e:
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	k = i
g:
	a6 = m.G1
	if a6 == 0 {
		goto h
	}
	l = ad
	z = ae
	N = af
	n = ag
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	o = z
	d = N
k:
	a9 = m.G1
	if o != 0 {
		goto l
	}
	aj = 1
m:
	if aj != 0 {
		goto n
	}
	F = f
	G = l
	H = o
o:
	bs = m.G1
	if base.B2i32(bs == 0)&base.B2i32(uint32(d) < 1073741824) != 0 {
		Z = F
		aa = G
		aC = H
		ab = d
		goto p
	}
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 3) != 0 {
		goto q
	}
r:
	bY = m.G1
	if bY == 0 {
		goto s
	}
	V = F
	W = G
	X = H
	Y = d
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	Z = V
	aa = W
	aC = X
	ab = Y
p:
	b0 = m.G1
	if b0 != 0 {
		goto v
	}
	aD = ab << 2
	aE = aa - (aD+15)&-16
	m.G0 = aE
	b1 = *(*int32)(unsafe.Add(a, uint32(Z+20)))
	aF = aE
	aG = aD
	aH = b1
w:
	J = aF
	aI = aC
	ac = ab
	q = aG
	K = aH
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
z:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(k == 4) != 0 {
		goto A
	}
	aK = K
B:
	aL = aK
C:
	b6 = m.G1
	if b6 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 32
	aQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = aR
	y = aY
	f = aS
	ad = aT
	ae = aU
	af = aV
	ag = aW
	j = aX
	goto e
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = w
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 32
	m.StepsLeft = b
	return 0
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto g
h:
	a7 = m.G0
	L = a7 - 16
	m.G0 = L
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	l = L
	z = ah & 8192
	N = ah
	n = L
	goto i
j:
	if z != 0 {
		V = f
		W = l
		X = z
		Y = N
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+12)))
	o = base.B2i32(ai < 256)
	d = ai
	goto k
l:
	aj = a9
	goto m
n:
	ba = m.G1
	ak = 0
	if base.B2i32(ba == ak)|base.B2i32(k == ak) != 0 {
		goto E
	}
	c = f
F:
	bd = m.G1
	if bd == 0 {
		goto G
	}
	h = l
	A = o
H:
	bf = m.G1
	if bf == 0 {
		goto I
	}
	P = A
J:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto K
	}
L:
	bi = m.G1
	if bi == 0 {
		goto M
	}
	ap = h
N:
	p = ap
	B = P
b:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	C = c
	D = p
	E = B
P:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 2) != 0 {
		goto Q
	}
	R = C
R:
	br = m.G1
	if br == 0 {
		goto S
	}
	F = R
	G = D
	H = E
	goto o
E:
	al = 0
	m.StepsLeft = b - 1
	bb = Fn3088(m, f, al, d)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		r = f
		s = l
		t = o
		u = d
		v = j
		w = al
		goto a
	}
	c = bb
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = am
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	h = be
	A = base.B2i32(c == am)
	goto H
I:
	if A != 0 {
		p = h
		B = A
		goto b
	}
	an = c & 3
	if an != 0 {
		p = h
		B = an
		goto b
	}
	O = h & 2048
	if O != 0 {
		p = h
		B = O
		goto b
	}
	P = O
	goto J
K:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bh = m.G1
	if bh == ao {
		r = c
		s = h
		t = P
		u = d
		v = j
		w = ao
		goto a
	}
	goto L
M:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = bj
	goto N
O:
	if p&8192 != 0 {
		goto T
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aq = bl
U:
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	bm = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	C = aq
	D = Q
	E = bn
	goto P
T:
	aq = c + 12
	goto U
Q:
	ar = 1
	m.StepsLeft = b - 1
	bp = Fn8768(m, D, x, y, d, C, ar, E)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == ar {
		r = C
		s = D
		t = E
		u = d
		v = j
		w = 2
		goto a
	}
	R = bp
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 8
	aL = R
	goto C
q:
	as = 0
	bu = m.G1
	if bu == 2 {
		goto V
	}
	S = 4
	au = as
W:
	bB = m.G1
	if bB == 2 {
		goto X
	}
	av = as
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	T = S
	U = au
aa:
	bL = m.G1
	aw = 0
	if base.B2i32(bL == aw)|base.B2i32(av == aw) != 0 {
		goto ab
	}
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
ae:
	bX = m.G1
	if bX == 1 {
		r = F
		s = G
		t = H
		u = d
		v = j
		w = 3
		goto a
	}
	goto r
V:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	bA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	S = bz
	au = bA
	goto W
af:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = T
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = U
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	goto ae
X:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	av = bH
	goto Y
Z:
	bJ = m.G0
	I = bJ - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I))) = S
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d
	bK = *(*int32)(unsafe.Add(a, _consts[3]))
	T = bK
	U = I
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16959708, U)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ay = 15
	az = int32(uint32(Y)>>(uint(ay)%32)) & 127
	aA = az << 2
	aB = W - (aA+ay)&1008
	m.G0 = aB
	J = aB
	aI = X
	ac = az
	q = aA
	K = V + 12
	goto x
v:
	aF = aa
	aG = j
	aH = Z
	goto w
y:
	if q == 0 {
		goto c
	}
	if q == 0 {
		goto c
	}
	base.MemoryCopy(m, J, K, q)
c:
	goto z
A:
	aJ = 1
	m.StepsLeft = b - 1
	b4 = Fn8649(m, x, y, ac, J, aJ)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == aJ {
		r = K
		s = J
		t = aI
		u = ac
		v = q
		w = 4
		goto a
	}
	aK = b4
	goto B
D:
	m.G0 = n + 16
	m.StepsLeft = b
	return aL
}
func Fn8854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, n, G, o, ao, aT int32
	var aU, aV, aW, aX, aY, aZ, e, a0, a1, H, a2, ap, I, a3, a4, a5 int32
	var a6, a7, p, a8, a9, ba, bb, J, j, aq, ar, bc, bd, be, bf, bg int32
	var bh, bi, K, bj, bk, as, bl, k, L, bm, at, bn, bo, N, bp, q int32
	var bq, O, br, bs, au, bt, av, aw, bu, bv, bw, bx, by, bz, r, bA int32
	var bB, bC, ax, bD, d, bE, i, bF, P, Q, bG, bH, ay, bI, s, bJ int32
	var az, bK, R, S, bL, bM, bN, t, bO, aA, bP, T, U, bQ, bR, bS int32
	var u, bT, aB, bU, V, W, bV, aC, bW, bX, v, bY, aD, bZ, X, Y int32
	var b0, b1, b2, w, b3, aE, b4, Z, aa, b5, b6, b7, ab, b8, c, b9 int32
	var ca, cb, cc, cd, ce, ac, cf, cg, ch, x, y, ad, ci, cj, ck, cl int32
	var cm, cn, co, z, cp, aF, cq, cr, A, cs, aG, ct, cu, cv, cw, cx int32
	var ae, af, cy, cz, cA, cB, cC, cD, ag, cE, cF, cG, cH, cI, cJ, aH int32
	var ah, cK, cL, cM, cN, cO, cP, ai, cQ, cR, cS, B, C, aj, cT, cU int32
	var cV, cW, cX, cY, cZ, D, c0, aI, c1, c2, E, c3, aJ, c4, c5, c6 int32
	var c7, c8, ak, al, c9, da, db, dc, dd, de, am, df, dg, dh, di, dj int32
	var f, g, h, dk, dl, dm, dn, do, dp, F, dq, dr, ds int32
	_, _ = cv, c6
	an = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	n = l0
	G = l1
	o = l2
	ao = an
j:
	aT = m.G1
	if aT == 2 {
		goto k
	}
	e = an
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	H = ao
n:
	a2 = m.G1
	ap = 0
	if base.B2i32(a2 == ap)|base.B2i32(e == ap) != 0 {
		goto o
	}
	d = n
p:
	bE = m.G1
	if bE != 0 {
		goto q
	}
	i = o - 1
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	Q = i
t:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	s = Q
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	az = s
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	S = az
z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	t = S
B:
	bO = m.G1
	if bO == 0 {
		goto C
	}
	aA = t
D:
	bP = m.G1
	if bP == 0 {
		goto E
	}
	U = aA
F:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	u = U
H:
	bT = m.G1
	if bT == 0 {
		goto I
	}
	aB = u
J:
	bU = m.G1
	if bU == 0 {
		goto K
	}
	W = aB
L:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	v = W
N:
	bY = m.G1
	if bY == 0 {
		goto O
	}
	aD = v
P:
	bZ = m.G1
	if bZ == 0 {
		goto Q
	}
	Y = aD
R:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	w = Y
T:
	b3 = m.G1
	if b3 == 0 {
		goto U
	}
	aE = w
V:
	b4 = m.G1
	if b4 == 0 {
		goto W
	}
	aa = aE
X:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
	ab = aa
Z:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
ab:
	c = ab
a:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	cI = m.G1
	if cI == 0 {
		goto ae
	}
	ah = c
af:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
ah:
	dj = m.G1
	if dj == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aP
	G = aS
	o = aQ
	ao = aR
	goto j
b:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = h
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = H
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	m.StepsLeft = b
	return 0
k:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	e = aZ
	goto l
m:
	a1 = *(*int32)(unsafe.Add(a, _consts[97]))
	H = a1
	goto n
o:
	I = 0
	a3 = m.G1
	if a3 == 2 {
		goto aj
	}
	J = H
	j = n
	aq = I
	ar = I
ak:
	bc = m.G1
	if bc == 2 {
		goto al
	}
	K = I
am:
	bj = m.G1
	if bj == 0 {
		goto an
	}
	k = aq
	L = ar
ao:
	bm = m.G1
	at = 0
	if base.B2i32(bm == at)|base.B2i32(K == at) != 0 {
		goto ap
	}
	N = j
aq:
	bp = m.G1
	if bp == 0 {
		goto ar
	}
	q = N
as:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(K == 1) != 0 {
		goto at
	}
	au = q
au:
	bt = m.G1
	if bt == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bD = m.G1
	if bD == 1 {
		f = n
		g = o
		h = 0
		goto b
	}
	d = ax
	goto p
aj:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = a8
	j = bb
	aq = a9
	ar = ba
	goto ak
f:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aw
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	ax = 0
	goto e
al:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	K = bi
	goto am
an:
	bk = m.G0
	as = bk - 16
	m.G0 = as
	m.StepsLeft = b - 1
	bl = Fn9840(m, j)
	a = m.M
	b = m.StepsLeft
	k = as
	L = bl
	goto ao
ap:
	m.StepsLeft = b - 1
	bn = Fn7543(m, j, L)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		av = j
		aw = 0
		goto f
	}
	N = bn
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	q = k + 12
	goto as
at:
	O = 1
	m.StepsLeft = b - 1
	br = Fn6087(m, O, q, J)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == O {
		av = q
		aw = O
		goto f
	}
	au = br
	goto au
av:
	m.G0 = k + 16
	ax = au
	goto e
q:
	i = o
	goto r
s:
	switch i {
	case 0:
		aD = i
		goto P
	case 1:
	case 2:
		aB = i
		goto J
	case 3:
		aA = i
		goto D
	case 4:
		az = i
		goto x
	default:
		aE = i
		goto V
	}
	P = *(*int32)(unsafe.Add(a, _consts[99]))
	if P != 0 {
		c = P
		goto a
	}
	Q = P
	goto t
u:
	m.StepsLeft = b - 1
	bH = Fn7939(m, 16855595, 5)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bI = m.G1
	if bI == ay {
		f = d
		g = Q
		h = ay
		goto b
	}
	s = bH
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[99])) = s
	c = s
	goto a
y:
	R = *(*int32)(unsafe.Add(a, _consts[100]))
	if R != 0 {
		c = R
		goto a
	}
	S = R
	goto z
A:
	m.StepsLeft = b - 1
	bM = Fn7939(m, 16837090, 4)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		f = d
		g = S
		h = 2
		goto b
	}
	t = bM
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[100])) = t
	c = t
	goto a
E:
	T = *(*int32)(unsafe.Add(a, _consts[101]))
	if T != 0 {
		c = T
		goto a
	}
	U = T
	goto F
G:
	m.StepsLeft = b - 1
	bR = Fn7939(m, 16778505, 5)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = d
		g = U
		h = 3
		goto b
	}
	u = bR
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[101])) = u
	c = u
	goto a
K:
	V = *(*int32)(unsafe.Add(a, _consts[102]))
	if V != 0 {
		c = V
		goto a
	}
	W = V
	goto L
M:
	aC = 4
	m.StepsLeft = b - 1
	bW = Fn7939(m, 16785617, aC)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = d
		g = W
		h = aC
		goto b
	}
	v = bW
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[102])) = v
	c = v
	goto a
Q:
	X = *(*int32)(unsafe.Add(a, _consts[98]))
	if X != 0 {
		c = X
		goto a
	}
	Y = X
	goto R
S:
	m.StepsLeft = b - 1
	b1 = Fn7939(m, 16837484, 6)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = d
		g = Y
		h = 5
		goto b
	}
	w = b1
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[98])) = w
	c = w
	goto a
W:
	Z = *(*int32)(unsafe.Add(a, _consts[103]))
	if Z != 0 {
		c = Z
		goto a
	}
	aa = Z
	goto X
Y:
	m.StepsLeft = b - 1
	b6 = Fn7939(m, 16838027, 8)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		f = d
		g = aa
		h = 6
		goto b
	}
	ab = b6
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[103])) = ab
	goto ab
ac:
	ca = m.G1
	if ca == 2 {
		goto aw
	}
	x = d
	y = 16866903
	ad = G
ax:
	ci = m.G1
	if ci == 2 {
		goto ay
	}
	z = 0
az:
	cp = m.G1
	aF = 0
	if base.B2i32(cp == aF)|base.B2i32(z == aF) != 0 {
		goto aA
	}
	A = y
aB:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(z == 1) != 0 {
		goto aC
	}
aD:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(z == 2) != 0 {
		goto aE
	}
aF:
	cx = m.G1
	if cx == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G1
	if cH == 1 {
		f = d
		g = c
		h = 7
		goto b
	}
	goto ad
aw:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	x = cf
	y = cg
	ad = ch
	goto ax
c:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = af
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = x
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	goto g
ay:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	z = co
	goto az
aA:
	m.StepsLeft = b - 1
	cq = Fn7940(m, y)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ae = y
		af = 0
		goto c
	}
	A = cq
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn8498(m, x)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ct = m.G1
	if ct == aG {
		ae = A
		af = aG
		goto c
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	cv = Fn8501(m, x, A, ad)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		ae = A
		af = 2
		goto c
	}
	goto aF
ae:
	if c&1 != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	cJ = Fn7945(m, c)
	a = m.M
	b = m.StepsLeft
	aH = cJ
aH:
	ah = aH
	goto af
aG:
	aH = c<<8 | 14
	goto aH
ag:
	cL = m.G1
	if cL == 2 {
		goto aI
	}
	B = d
	C = 16838036
	aj = ah
aJ:
	cT = m.G1
	if cT == 2 {
		goto aK
	}
	D = 0
aL:
	c0 = m.G1
	aI = 0
	if base.B2i32(c0 == aI)|base.B2i32(D == aI) != 0 {
		goto aM
	}
	E = C
aN:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(D == 1) != 0 {
		goto aO
	}
aP:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(D == 2) != 0 {
		goto aQ
	}
aR:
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
		f = d
		g = ah
		h = 8
		goto b
	}
	goto ah
aI:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	B = cQ
	C = cR
	aj = cS
	goto aJ
d:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = al
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aj
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	goto h
aK:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	D = cZ
	goto aL
aM:
	m.StepsLeft = b - 1
	c1 = Fn7940(m, C)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ak = C
		al = 0
		goto d
	}
	E = c1
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn8498(m, B)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	c4 = m.G1
	if c4 == aJ {
		ak = E
		al = aJ
		goto d
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	c6 = Fn8501(m, B, E, aj)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		ak = E
		al = 2
		goto d
	}
	goto aR
ai:
	m.StepsLeft = b
	return d
}
func Fn9534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aR = Fn9182(m, q, 28, 4)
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
func Fn9538(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bg, bh, bi, bj, bk, n, bl, bm, bn, bo, bp, bq, e, ay, az int32
	var aA, aB, aC, br, bs, bt, bu, bv, bw, bx, y, c, T, f, U, g int32
	var by, aD, d, o, bz, z, bA, V, bB, aE, aF, aG, p, q, A, r int32
	var aH, bC, bD, W, D, bE, aI, bF, bG, aJ, E, aK, aL, X, Y, Z int32
	var bH, aa, F, G, H, I, bI, ab, J, aM, aN, aO, aP, bJ, aQ, K int32
	var s, bK, B, bL, bM, C, bN, ac, aR, bO, bP, bQ, aS, aT, bR, bS int32
	var L, bT, ad, ae, af, ag, ah, ai, aj, bU, ak, aU, h, i, j, k int32
	var l, bV, al, am, an, ao, ap, bW, aV, bX, bY, bZ, b0, b1, b2, b3 int32
	var aW, b4, b5, b6, b7, b8, b9, ca, aX, cb, cc, t, aq, cd, aY, ce int32
	var cf, cg, ch, ci, cj, ck, cl, aZ, cm, cn, co, cp, cq, a0, cr, cs int32
	var ar, as, at, au, av, ct, a1, cu, cv, cw, cx, cy, cz, cA, a2, cB int32
	var cC, cD, cE, cF, cG, cH, a3, cI, cJ, u, aw, cK, a4, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, a5, cT, cU, cV, cW, cX, cY, cZ, a6, a7, a8 int32
	var a9, ba, c0, bb, c1, c2, c3, c4, c5, c6, c7, bc, c8, c9, da, db int32
	var dc, dd, de, bd, df, dg, v, ax, dh, be, di, dj, dk, dl, dm, dn int32
	var do, dp, bf, dq, dr, ds, dt, du, dv, dw, N, O, P, Q, R, S int32
	var dx, dy, dz, dA, dB, dC, w, dD, dE, dF int32
	_, _, _ = ce, cL, di
	x = 0
	bg = m.G1
	if bg == 2 {
		goto d
	}
	e = l0
	ay = l1
	az = x
	aA = x
	aB = x
	aC = x
e:
	br = m.G1
	if br == 2 {
		goto f
	}
	y = x
g:
	c = ay
	T = az
	f = aA
	U = aB
	g = aC
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = m.G1
	if by == 0 {
		goto h
	}
	d = T
	o = U
i:
	bz = m.G1
	if bz == 0 {
		goto j
	}
	z = o
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	aF = c
	aG = d
	p = f
	q = z
m:
	A = aF
	r = aG
	aH = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto o
	}
	D = aH
p:
	bE = m.G1
	aI = 0
	if base.B2i32(bE == aI)|base.B2i32(y == aI) != 0 {
		goto q
	}
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	X = A
	Y = r
	Z = D
t:
	bH = m.G1
	if bH == 0 {
		h = X
		i = Y
		j = p
		k = q
		l = Z
		goto a
	}
	aa = X
	F = Y
	G = p
	H = q
	I = Z
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	J = aa
	aM = F
	aN = G
	aO = H
	aP = I
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	af = J
	ag = aM
	ah = aN
	ai = aO
	aj = aP
y:
	bU = m.G1
	if bU == 0 {
		goto z
	}
	aU = af
A:
	h = aU
	i = ag
	j = ah
	k = ai
	l = aj
a:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	al = h
	am = i
	an = j
	ao = k
	ap = l
C:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(y == 1) != 0 {
		goto D
	}
E:
	cs = m.G1
	if cs == 0 {
		goto F
	}
	ar = al
	as = am
	at = an
	au = ao
	av = ap
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(y == 2) != 0 {
		goto H
	}
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	a6 = ar
	a7 = as
	a8 = at
	a9 = au
	ba = av
K:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(y == 3) != 0 {
		goto L
	}
M:
	dw = m.G1
	if dw == 0 {
		goto N
	}
	m.StepsLeft = b
	return
d:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	e = bl
	ay = bm
	az = bn
	aA = bq
	aB = bo
	aC = bp
	goto e
b:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = S
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = P
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 24
	m.StepsLeft = b
	return
f:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	y = bx
	goto g
h:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	d = aD
	o = aD - 99
	goto i
j:
	switch o {
	case 0:
		J = c
		aM = d
		aN = f
		aO = o
		aP = g
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		h = c
		i = d
		j = f
		k = o
		l = g
		goto a
	case 18:
		af = c
		ag = d
		ah = f
		ai = o
		aj = g
		goto y
	default:
	}
	z = base.B2i32(d == 11)
	goto k
l:
	if z != 0 {
		aa = c
		F = d
		G = f
		H = z
		I = g
		goto u
	}
	if d != 141 {
		h = c
		i = d
		j = f
		k = z
		l = g
		goto a
	}
	V = c + 16
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if bB == 0 {
		h = c
		i = d
		j = f
		k = V
		l = g
		goto a
	}
	aE = 0
	aF = aE
	aG = aE
	p = c + 20
	q = V
	goto m
o:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	W = *(*int32)(unsafe.Add(a, uint32(bD+r)))
	if W == 0 {
		h = A
		i = r
		j = p
		k = q
		l = W
		goto a
	}
	D = W
	goto p
q:
	m.StepsLeft = b - 1
	Fn9538(m, e, D)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		N = A
		O = r
		P = p
		Q = q
		R = D
		S = 0
		goto b
	}
	goto r
s:
	aJ = r + 4
	E = A + 1
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = base.B2i32(uint32(E) < uint32(aK))
	if uint32(E) < uint32(aK) {
		A = E
		r = aJ
		aH = aL
		goto n
	}
	X = E
	Y = aJ
	Z = aL
	goto t
v:
	ab = *(*int32)(unsafe.Add(a, uint32(aa+24)))
	if ab != 0 {
		c = ab
		T = F
		f = G
		U = H
		g = I
		goto c
	}
	h = ab
	i = F
	j = G
	k = H
	l = I
	goto a
x:
	aQ = 0
	K = -1
	s = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bK = *(*int32)(unsafe.Add(a, uint32(e+308)))
	B = base.B2i32(uint32(bK) <= uint32(s))
	if B == aQ {
		goto O
	}
	C = aQ
P:
	bN = *(*int32)(unsafe.Add(a, uint32(J+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(e+288)))
	aR = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if uint32(aR) <= uint32(C) {
		goto Q
	}
	aS = K
R:
	if bN != aS {
		al = ac
		am = C
		an = B
		ao = s
		ap = K
		goto C
	}
	aT = 0
	if B == aT {
		goto S
	}
	L = aT
T:
	if uint32(L) < uint32(aR) {
		ar = L
		as = C
		at = B
		au = s
		av = K
		goto G
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e+292)))
	ad = bT + L*24 + 12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == -1 {
		a6 = ad
		a7 = ae
		a8 = B
		a9 = s
		ba = K
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae + 1
	m.StepsLeft = b
	return
O:
	bL = *(*int32)(unsafe.Add(a, uint32(e+304)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+s<<2)))
	C = bM
	goto P
Q:
	bO = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	bP = *(*int32)(unsafe.Add(a, uint32(e+292)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+C*24+16)))
	aS = bO - bQ
	goto R
S:
	bR = *(*int32)(unsafe.Add(a, uint32(e+304)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+s<<2)))
	L = bS
	goto T
z:
	ak = *(*int32)(unsafe.Add(a, uint32(af+16)))
	if ak != 0 {
		c = ak
		T = ag
		f = ah
		U = ai
		g = aj
		goto c
	}
	aU = ak
	goto A
B:
	m.StepsLeft = b
	return
D:
	aV = 0
	bX = m.G1
	if bX == 2 {
		goto U
	}
	aW = aV
V:
	b4 = m.G1
	if b4 == 2 {
		goto W
	}
	aX = aV
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
	aq = aW
Z:
	cd = m.G1
	aY = 0
	if base.B2i32(cd == aY)|base.B2i32(aX == aY) != 0 {
		goto aa
	}
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
ad:
	a0 = 1
	cr = m.G1
	if cr == a0 {
		N = al
		O = am
		P = an
		Q = ao
		R = ap
		S = a0
		goto b
	}
	goto E
U:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aW = b3
	goto V
ae:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aZ
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aq
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aZ
	goto ad
W:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aX = ca
	goto X
Y:
	cc = m.G0
	t = cc - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 21517
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16852308
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(t))) = 16855876
	aq = t
	goto Z
aa:
	m.StepsLeft = b - 1
	ce = Fn9809(m, 18694048, 17011899, aq)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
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
H:
	a1 = 0
	cu = m.G1
	if cu == 2 {
		goto af
	}
	a2 = a1
ag:
	cB = m.G1
	if cB == 2 {
		goto ah
	}
	a3 = a1
ai:
	cI = m.G1
	if cI == 0 {
		goto aj
	}
	aw = a2
ak:
	cK = m.G1
	a4 = 0
	if base.B2i32(cK == a4)|base.B2i32(a3 == a4) != 0 {
		goto al
	}
am:
	cN = m.G1
	if cN == 0 {
		goto an
	}
ao:
	cY = m.G1
	if cY == 1 {
		N = ar
		O = as
		P = at
		Q = au
		R = av
		S = 2
		goto b
	}
	goto I
af:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	a2 = cA
	goto ag
ap:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + a5
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aw
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + a5
	goto ao
ah:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	a3 = cH
	goto ai
aj:
	cJ = m.G0
	u = cJ - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 947
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16796700
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(u))) = 16825441
	aw = u
	goto ak
al:
	m.StepsLeft = b - 1
	cL = Fn9809(m, 18694048, 17011899, aw)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bb = 0
	c1 = m.G1
	if c1 == 2 {
		goto aq
	}
	bc = bb
ar:
	c8 = m.G1
	if c8 == 2 {
		goto as
	}
	bd = bb
at:
	df = m.G1
	if df == 0 {
		goto au
	}
	ax = bc
av:
	dh = m.G1
	be = 0
	if base.B2i32(dh == be)|base.B2i32(bd == be) != 0 {
		goto aw
	}
ax:
	dk = m.G1
	if dk == 0 {
		goto ay
	}
az:
	dv = m.G1
	if dv == 1 {
		N = a6
		O = a7
		P = a8
		Q = a9
		R = ba
		S = 3
		goto b
	}
	goto M
aq:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bc = c7
	goto ar
aA:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + bf
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ax
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bf
	goto az
as:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bd = de
	goto at
au:
	dg = m.G0
	v = dg - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 959
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 16903921
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(v))) = 16959915
	ax = v
	goto av
aw:
	m.StepsLeft = b - 1
	di = Fn9809(m, 18694048, 17011899, ax)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aA
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
