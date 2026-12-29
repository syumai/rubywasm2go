package p117

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p107"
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
	bk = Fn6082(m, c, L)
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
	bL = Fn6056(m, n)
	a = m.M
	b = m.StepsLeft
	X = bL
	goto ae
af:
	ay = 1
	m.StepsLeft = b - 1
	bN = Fn7531(m, X, n, ay)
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
	w = 17012828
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
	Fn3992(m, P, 16909914, aJ)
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
	cv = Fn4470(m, ae, ad, 0, Z, w, 24)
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
	cK = Fn4474(m, aR, Q)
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
	Fn3995(m, q, 2)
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
	Fn3992(m, U, 16803835, 0)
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
	Fn3995(m, r, 5)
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
	Fn3995(m, f, 5)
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
	Fn3992(m, ag, 16883237, 0)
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
func Fn182(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bk, bl, bm, bn, bo, s, bp, bq, br, bs, bt, t, ar, as, W int32
	var at, bu, bv, bw, bx, by, bz, bA, f, bB, bC, au, av, bD, c, A int32
	var u, bE, bF, aw, ax, bG, ay, az, bH, aA, aB, bI, aC, aD, bJ, aE int32
	var aF, bK, aG, aH, bL, aI, B, aJ, aK, g, h, i, bM, C, X, Y int32
	var bN, aL, bO, bP, e, Z, aa, bQ, bR, bS, bT, D, E, F, bU, aM int32
	var bV, bW, G, bX, bY, bZ, d, H, q, j, b0, ab, b1, b2, b3, b4 int32
	var b5, I, b6, b7, b8, b9, J, ac, aN, aO, ca, cb, cc, cd, ce, cf int32
	var cg, aP, ch, ci, cj, ad, ae, ck, aQ, cl, cm, aR, cn, co, cp, cq int32
	var cr, cs, ct, K, cu, cv, cw, aS, cx, v, cy, cz, aT, aU, cA, af int32
	var cB, cC, cD, cE, cF, L, cG, cH, cI, cJ, ag, ah, aV, aW, cK, cL int32
	var cM, cN, cO, cP, cQ, aX, cR, cS, N, cT, O, ai, aj, cU, aY, aZ int32
	var cV, cW, a0, cX, cY, cZ, c0, c1, c2, c3, P, c4, c5, c6, a1, c7 int32
	var a2, c8, c9, da, w, x, db, a3, dc, dd, de, ak, df, Q, dg, al int32
	var dh, di, dj, dk, dl, R, dm, dn, do, dp, am, S, a4, a5, dq, dr int32
	var ds, dt, du, dv, dw, a6, dx, dy, an, a7, ao, ap, dz, a8, a9, dA int32
	var dB, ba, dC, dD, dE, dF, dG, dH, dI, T, dJ, dK, dL, bb, dM, aq int32
	var dN, U, dO, dP, V, dQ, dR, dS, dT, dU, dV, dW, dX, y, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, bc, d6, d7, bd, d8, d9, ea, eb, ec, ed int32
	var be, ee, ef, eg, eh, ei, bf, ej, bg, bh, ek, el, bi, bj, em, k int32
	var l, n, o, p, en, eo, ep, eq, er, es, z, et, eu, ev int32
	r = 0
	bk = m.G1
	if bk == 2 {
		goto h
	}
	t = l0
	ar = r
	as = r
	W = r
	at = r
i:
	bu = m.G1
	if bu == 2 {
		goto j
	}
	f = r
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	c = ar
	A = as
	u = at
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	C = t
	X = c
	Y = A
o:
	bN = m.G1
	aL = 0
	if base.B2i32(bN == aL)|base.B2i32(f == aL) != 0 {
		goto p
	}
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	e = C
	Z = X
	aa = Y
c:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	D = Z
	E = aa
	F = W
t:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	d = e
	H = D
	q = E
	j = F
x:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	v = H
z:
	cy = m.G1
	cz = m.G1
	if cz != 0 {
		goto A
	}
	aT = base.B2i32(q == 0)
B:
	if aT != 0 {
		goto C
	}
	aU = 1
D:
	if aU != 0 {
		goto E
	}
	bj = v
F:
	em = m.G1
	if em == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bp
	ar = bt
	as = bq
	W = br
	at = bs
	goto i
a:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = p
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = u
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 20
	m.StepsLeft = b
	return 0
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	f = bA
	goto k
l:
	bC = m.G0
	au = bC - 16
	m.G0 = au
	av = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(av)+41)))
	c = av
	A = base.B2i32(bD != 1)
	u = au
	goto m
n:
	if A != 0 {
		e = t
		Z = c
		aa = A
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = 0
	ax = base.B2i32(bF == aw)
	if ax == aw {
		g = c
		h = ax
		i = 16793339
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = 0
	az = base.B2i32(bG == ay)
	if az == ay {
		g = c
		h = az
		i = 16890786
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = 0
	aB = base.B2i32(bH == aA)
	if aB == aA {
		g = c
		h = aB
		i = 16874098
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = 0
	aD = base.B2i32(bI == aC)
	if aD == aC {
		g = c
		h = aD
		i = 16849076
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = 0
	aF = base.B2i32(bJ == aE)
	if aF == aE {
		g = c
		h = aF
		i = 16849067
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	aG = 0
	aH = base.B2i32(bK == aG)
	if aH == aG {
		g = c
		h = aH
		i = 16780008
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	aI = 0
	B = base.B2i32(bL == aI)
	if B == aI {
		g = c
		h = B
		i = 16884771
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	aK = base.B2i32(aJ != 1)
	if aJ != 1 {
		e = t
		Z = aK
		aa = B
		goto c
	}
	g = aK
	h = B
	i = 16846812
b:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	bM = *(*int32)(unsafe.Add(a, _consts[3]))
	C = bM
	X = g
	Y = h
	goto o
p:
	m.StepsLeft = b - 1
	Fn3992(m, C, 16946320, u)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		k = C
		l = X
		n = Y
		o = W
		p = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	D = bT
	E = bR
	F = bS
	goto t
u:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, D, e, E)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bV = m.G1
	if bV == aM {
		k = e
		l = D
		n = E
		o = F
		p = aM
		goto a
	}
	goto v
w:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	bX = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d = G
	H = bZ
	q = bX
	j = bY
	goto x
y:
	ab = 0
	b1 = m.G1
	if b1 == 2 {
		goto H
	}
	J = H
	ac = j
	aN = ab
	aO = ab
I:
	ca = m.G1
	if ca == 2 {
		goto J
	}
	aP = ab
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	ad = aN
	ae = aO
M:
	ck = m.G1
	aQ = 0
	if base.B2i32(ck == aQ)|base.B2i32(aP == aQ) != 0 {
		goto N
	}
	aR = J
O:
	cn = m.G1
	if cn == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cx = m.G1
	if cx == 1 {
		k = d
		l = H
		n = q
		o = j
		p = 2
		goto a
	}
	v = aS
	goto z
H:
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
	J = b6
	ac = b7
	aN = b9
	aO = b8
	goto I
Q:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ad
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aS = 0
	goto d
J:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aP = cg
	goto K
L:
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
	cj = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = cj
	ae = ci
	goto M
N:
	m.StepsLeft = b - 1
	cl = Fn7526(m, ad, J, ac, ae)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto Q
	}
	aR = cl
	goto O
P:
	aS = aR
	goto d
A:
	aT = j
	goto B
C:
	aU = cy
	goto D
E:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
	a2 = v
S:
	c8 = m.G1
	if c8 == 0 {
		goto T
	}
	w = a2
	x = q
U:
	db = m.G1
	if w != 0 {
		goto V
	}
	a3 = 1
W:
	if a3 != 0 {
		goto X
	}
	Q = w
Y:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	aq = Q
aa:
	dN = m.G1
	if dN != 0 {
		goto ab
	}
	U = base.B2i32(aq == 0)
ac:
	dO = m.G1
	if dO == 0 {
		goto ad
	}
	V = U
ae:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	bg = V
ag:
	bh = bg
ah:
	ek = m.G1
	if ek != 0 {
		goto ai
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = el
aj:
	bj = bi
	goto F
R:
	af = 0
	cB = m.G1
	if cB == 2 {
		goto ak
	}
	ag = q
	ah = v
	aV = af
	aW = af
al:
	cK = m.G1
	if cK == 2 {
		goto am
	}
	aX = af
an:
	cR = m.G1
	if cR == 0 {
		goto ao
	}
	O = ah
	ai = aV
	aj = aW
ap:
	cU = m.G1
	aY = 0
	if base.B2i32(cU == aY)|base.B2i32(aX == aY) != 0 {
		goto aq
	}
	a0 = O
ar:
	cX = m.G1
	if cX == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c7 = m.G1
	if c7 == 1 {
		k = d
		l = v
		n = q
		o = j
		p = 3
		goto a
	}
	a2 = a1
	goto S
ak:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	cH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ag = cG
	ah = cH
	aV = cJ
	aW = cI
	goto al
at:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ag
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ai
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a1 = 0
	goto e
am:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aX = cQ
	goto an
ao:
	cS = m.G0
	N = cS - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ah
	cT = *(*int32)(unsafe.Add(a, _consts[6]))
	O = cT
	ai = N + 12
	aj = N
	goto ap
aq:
	aZ = 1
	m.StepsLeft = b - 1
	cV = Fn8711(m, ag, O, aZ, ai)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == aZ {
		goto at
	}
	a0 = cV
	goto ar
as:
	m.G0 = aj + 16
	a1 = a0
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	da = *(*int32)(unsafe.Add(a, _consts[7]))
	w = da
	x = c9
	goto U
V:
	a3 = db
	goto W
X:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 4) != 0 {
		goto au
	}
	ak = w
av:
	df = m.G1
	if df == 0 {
		goto aw
	}
ax:
	Q = ak
	goto Y
au:
	m.StepsLeft = b - 1
	dd = Fn7938(m, 16856802, 5)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		k = d
		l = w
		n = x
		o = j
		p = 4
		goto a
	}
	ak = dd
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[7])) = ak
	goto ax
Z:
	al = 0
	dh = m.G1
	if dh == 2 {
		goto ay
	}
	am = x
	S = Q
	a4 = al
	a5 = al
az:
	dq = m.G1
	if dq == 2 {
		goto aA
	}
	a6 = al
aB:
	dx = m.G1
	if dx == 0 {
		goto aC
	}
	ao = a4
	ap = a5
aD:
	dz = m.G1
	a8 = 0
	if base.B2i32(dz == a8)|base.B2i32(a6 == a8) != 0 {
		goto aE
	}
	ba = S
aF:
	dC = m.G1
	if dC == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dM = m.G1
	if dM == 1 {
		k = d
		l = Q
		n = x
		o = j
		p = 5
		goto a
	}
	aq = bb
	goto aa
ay:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	dn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	do = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	am = dm
	S = dn
	a4 = dp
	a5 = do
	goto az
aH:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = a9
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(T))) = am
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ao
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	bb = 0
	goto f
aA:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	a6 = dw
	goto aB
aC:
	dy = m.G0
	an = dy - 16
	m.G0 = an
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a7
	ao = a7
	ap = an
	goto aD
aE:
	a9 = 0
	m.StepsLeft = b - 1
	dA = Fn8634(m, ao, am, S, a9)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aH
	}
	ba = dA
	goto aF
aG:
	m.G0 = ap + 16
	bb = ba
	goto f
ab:
	U = aq
	goto ac
ad:
	if U != 0 {
		bh = U
		goto ah
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = dP
	goto ae
af:
	dR = m.G1
	if dR == 2 {
		goto aI
	}
	y = V
aJ:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto aK
	}
	bc = 0
aL:
	if base.B2i32(dY == 0)|base.B2i32(bc == 0) != 0 {
		goto aM
	}
	bd = y
aN:
	d8 = m.G1
	if d8 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ej = m.G1
	if ej == 1 {
		k = d
		l = V
		n = x
		o = j
		p = 6
		goto a
	}
	bg = bf
	goto ag
aI:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	y = dX
	goto aJ
aP:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + be
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = y
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + be
	bf = 0
	goto g
aK:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bc = d5
	goto aL
aM:
	m.StepsLeft = b - 1
	d6 = Fn5030(m, y, y)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aP
	}
	bd = d6
	goto aN
aO:
	bf = bd
	goto g
ai:
	bi = bh
	goto aj
G:
	m.G0 = u + 16
	m.StepsLeft = b
	return bj
}
func Fn192(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aP, aQ, aR, aS, aT, e, aU, aV, aW, aX, aY, aZ, c, f, ae int32
	var D, af, E, a0, a1, a2, a3, a4, a5, a6, r, a7, a8, a9, g, h int32
	var ba, bb, ag, bc, bd, be, bf, bg, s, bh, bi, bj, bk, ah, i, ai int32
	var aj, bl, bm, bn, bo, bp, bq, br, F, bs, bt, bu, bv, t, G, H int32
	var bw, ak, I, bx, by, bz, bA, bB, u, bC, bD, bE, bF, v, J, al int32
	var am, bG, bH, bI, bJ, bK, bL, bM, an, bN, bO, bP, K, L, bQ, ao int32
	var bR, bS, ap, bT, bU, bV, bW, bX, bY, bZ, w, b0, b1, b2, aq, b3 int32
	var N, b4, O, b5, b6, b7, b8, b9, x, ca, cb, cc, cd, P, Q, ar int32
	var as, ce, cf, cg, ch, ci, cj, ck, at, cl, cm, y, cn, R, S, T int32
	var co, au, av, cp, cq, cr, cs, ct, cu, cv, cw, cx, z, cy, cz, cA int32
	var aw, cB, cC, ax, ay, cD, cE, cF, cG, cH, cI, A, cJ, cK, cL, cM int32
	var cN, U, cO, az, aA, aB, j, cP, aC, aD, aE, aF, aG, aH, cQ, cR int32
	var aI, aJ, V, o, B, cS, cT, p, cU, cV, k, l, q, cW, aK, cX int32
	var W, cY, cZ, C, c0, aL, X, aM, c1, aN, c2, c3, aO, c4, c5, Y int32
	var Z, aa, ab, ac, ad, c6, c7, c8, c9, da, db, n, dc, dd, de int32
	_ = cp
	d = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	c = l0
	f = l1
	ae = d
	D = d
	af = d
	E = d
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	r = d
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	g = ae
	h = af
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
o:
	bb = m.G1
	ag = 0
	if base.B2i32(bb == ag)|base.B2i32(r == ag) != 0 {
		goto p
	}
q:
	cN = m.G1
	if cN == 0 {
		goto r
	}
	az = g
	aA = h
s:
	aB = az
	j = aA
t:
	cP = m.G1
	if cP == 0 {
		goto u
	}
	aD = aB
	aE = E
v:
	aF = aD
	aG = j
	aH = aE
w:
	cQ = m.G1
	if cQ == 0 {
		goto x
	}
	aI = aF
	aJ = aG
y:
	V = aI
	o = aJ
	B = aH
z:
	cS = m.G1
	if cS == 0 {
		goto A
	}
	k = f
	l = V
	q = D
B:
	cW = m.G1
	if q != 0 {
		goto C
	}
	aK = 1
D:
	if aK != 0 {
		goto E
	}
	aM = q
F:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(r == 2) != 0 {
		goto G
	}
	aO = l
H:
	c4 = m.G1
	if c4 == 0 {
		goto I
	}
a:
	c5 = m.G1
	if c5 == 0 {
		goto J
	}
b:
	m.StepsLeft = b
	return
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aU
	f = aZ
	ae = aV
	D = aX
	af = aW
	E = aY
	goto i
c:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ad
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ac
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	m.StepsLeft = b
	return
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	r = a6
	goto k
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = base.B2i32(a9 == 0)
	h = a8
	goto m
n:
	if g != 0 {
		aB = g
		j = h
		goto t
	}
	if h != 0 {
		goto o
	}
	aF = g
	aG = h
	aH = c + 12
	goto w
p:
	bc = m.G1
	if bc == 2 {
		goto K
	}
	ah = d
	i = c
	ai = d
	aj = d
L:
	bl = m.G1
	if bl == 2 {
		goto M
	}
	F = d
N:
	bs = m.G1
	if bs == 0 {
		goto O
	}
	t = ah
	G = ai
	H = aj
P:
	bw = m.G1
	ak = 0
	if base.B2i32(bw == ak)|base.B2i32(F == ak) != 0 {
		goto Q
	}
	N = t
R:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(F == 1) != 0 {
		goto S
	}
T:
	cC = m.G1
	if cC == 0 {
		goto U
	}
d:
	cM = m.G1
	if cM == 1 {
		Y = f
		Z = g
		aa = D
		ab = h
		ac = E
		ad = 0
		goto c
	}
	goto q
K:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 16
	bg = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = bk
	i = bh
	ai = bi
	aj = bj
	goto L
e:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = ay
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = H
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	goto d
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	F = br
	goto N
O:
	bt = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = bv
	G = bt
	H = bu
	goto P
Q:
	I = 0
	bx = m.G1
	if bx == 2 {
		goto V
	}
	v = t
	J = H
	al = I
	am = I
W:
	bG = m.G1
	if bG == 2 {
		goto X
	}
	an = I
Y:
	bN = m.G1
	if bN == 0 {
		goto Z
	}
	K = al
	L = am
aa:
	bQ = m.G1
	ao = 0
	if base.B2i32(bQ == ao)|base.B2i32(an == ao) != 0 {
		goto ab
	}
	ap = v
ac:
	bT = m.G1
	if bT == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = m.G1
	if b3 == 1 {
		ax = t
		ay = 0
		goto e
	}
	N = aq
	goto R
V:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bC
	J = bD
	al = bF
	am = bE
	goto W
ae:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	aq = 0
	goto f
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	an = bM
	goto Y
Z:
	bO = *(*int32)(unsafe.Add(a, _consts[4]))
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	K = bP
	L = bO
	goto aa
ab:
	m.StepsLeft = b - 1
	bR = Fn7526(m, K, v, J, L)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto ae
	}
	ap = bR
	goto ac
ad:
	aq = ap
	goto f
S:
	O = 0
	b5 = m.G1
	if b5 == 2 {
		goto af
	}
	P = G
	Q = N
	ar = O
	as = O
ag:
	ce = m.G1
	if ce == 2 {
		goto ah
	}
	at = O
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
	R = Q
	S = ar
	T = as
ak:
	co = m.G1
	au = 0
	if base.B2i32(co == au)|base.B2i32(at == au) != 0 {
		goto al
	}
am:
	cr = m.G1
	if cr == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = 1
	cB = m.G1
	if cB == aw {
		ax = N
		ay = aw
		goto e
	}
	goto T
af:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	P = ca
	Q = cb
	ar = cd
	as = cc
	goto ag
ao:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(z))) = P
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = S
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	goto g
ah:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	at = ck
	goto ai
aj:
	cm = m.G0
	y = cm - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Q
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	R = cn
	S = y + 12
	T = y
	goto ak
al:
	av = 1
	m.StepsLeft = b - 1
	cp = Fn8711(m, P, R, av, S)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == av {
		goto ao
	}
	goto am
an:
	m.G0 = T + 16
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	goto d
r:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cO = base.B2i32(uint32(f) < uint32(U))
	if uint32(f) < uint32(U) {
		goto b
	}
	az = cO
	aA = U
	goto s
u:
	aC = c + 12
	if j != 0 {
		V = j
		o = j
		B = aC
		goto z
	}
	aD = j
	aE = aC
	goto v
x:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = cR
	aJ = 0
	goto y
A:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = V
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) < uint32(cT+f) {
		p = p << 1
		goto ap
	}
	if uint32(p) <= uint32(o) {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = p
	l = cV
	q = base.B2i32(cU != 1)
	goto B
C:
	aK = cW
	goto D
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(r == 1) != 0 {
		goto aq
	}
	C = q
ar:
	c0 = m.G1
	if c0 == 0 {
		goto as
	}
	aM = C
	goto F
aq:
	W = 1
	m.StepsLeft = b - 1
	cY = Fn4536(m, k, W)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == W {
		Y = k
		Z = l
		aa = q
		ab = o
		ac = B
		ad = W
		goto c
	}
	C = cY
	goto ar
as:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X == aL {
		goto a
	}
	if X == 0 {
		goto a
	}
	base.MemoryCopy(m, C, l, X)
	goto a
G:
	aN = 1
	m.StepsLeft = b - 1
	c2 = Fn4612(m, l, k, aN, o)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == aN {
		Y = k
		Z = l
		aa = aM
		ab = o
		ac = B
		ad = 2
		goto c
	}
	aO = c2
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	goto b
}
func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, br, bs, bt, bu, bv, j, bw, bx, by, bz, bA, bB, bC, e, p int32
	var aU, Q, R, aV, aW, bD, bE, bF, bG, bH, bI, bJ, k, bK, bL, aX int32
	var aY, S, q, T, bM, aZ, bN, ak, a0, bO, bP, bQ, g, U, V, d int32
	var h, bR, a1, bS, bT, al, bU, W, bV, bW, X, Y, bX, bY, a2, bZ int32
	var l, b0, a3, G, Z, b1, b2, b3, b4, a4, A, b5, a5, b6, b7, b8 int32
	var b9, ca, am, cb, cc, c, a6, cd, ce, cf, cg, ch, ci, cj, B, ck int32
	var an, cl, cm, a7, a8, ao, cn, a9, co, cp, ba, cq, cr, C, cs, ct int32
	var bb, cu, cv, cw, cx, cy, cz, cA, cB, cC, bc, cD, cE, bd, cF, H int32
	var I, cG, cH, cI, cJ, cK, cL, ap, cM, cN, cO, cP, cQ, aa, cR, be int32
	var bf, bg, aq, ar, cS, J, cT, cU, cV, cW, cX, K, cY, cZ, c0, c1 int32
	var c2, L, D, bh, bi, as, c3, c4, c5, c6, c7, c8, c9, ab, da, db int32
	var bj, dc, dd, at, n, de, ac, df, bk, dg, dh, ad, di, dj, ae, dk int32
	var dl, bl, dm, au, dn, do, dp, av, aw, ax, dq, bm, dr, ds, dt, ay int32
	var az, aA, aB, aC, du, dv, dw, dx, dy, dz, N, dA, dB, dC, dD, dE int32
	var aD, dF, af, ag, ah, dG, dH, dI, aE, bn, dJ, bo, aF, ai, aG, aH int32
	var aI, dK, aj, aJ, aK, aL, aM, aN, dL, dM, dN, r, s, t, u, v int32
	var w, x, dO, dP, dQ, dR, dS, dT, o, dU, dV, dW int32
	var dX, i, dY, y, dZ, d0, aO, aP, d1, aQ, aR, bp, d2, O, E, f float64
	var bq, P, aS, aT, z float64
	_ = dr
	F = 0
	br = m.G1
	if br == 2 {
		goto k
	}
	e = l0
	p = l1
	aU = l2
	Q = F
	R = F
	aV = F
	aW = F
	i = float64(0)
l:
	bD = m.G1
	if bD == 2 {
		goto m
	}
	k = F
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	S = aU
	q = aV
	T = aW
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
	g = p
	U = S
	V = Q
	d = R
	h = T
r:
	bR = m.G1
	a1 = 0
	if base.B2i32(bR == a1)|base.B2i32(k == a1) != 0 {
		goto s
	}
	al = V
t:
	bU = m.G1
	if bU != 0 {
		goto u
	}
	W = base.B2i32(al&-3 == 0)
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	X = U
	Y = W
x:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	l = Y
z:
	b0 = m.G1
	if b0 == 0 {
		goto A
	}
	G = e
	Z = X
B:
	b1 = m.G1
	if b1|Z != 0 {
		goto C
	}
	A = d >> 1
D:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	f = i
F:
	cQ = m.G1
	if cQ != 0 {
		goto G
	}
	aa = base.F64_ne(f, f)
H:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	ar = aa
J:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	dE = m.G1
	if dE != 0 {
		goto M
	}
	bq = float64(0)
N:
	aD = ar
	P = bq
e:
	dF = m.G1
	if dF == 0 {
		goto O
	}
	af = aD
	ag = d
	ah = h
P:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
	aE = af
R:
	if aE != 0 {
		goto S
	}
	bn = 0
T:
	dJ = m.G1
	if dJ != 0 {
		goto U
	}
	bo = bn
V:
	aF = aE
	ai = bo
	aG = l
	aH = ag
	aI = ah
	aS = P
f:
	dK = m.G1
	if dK == 0 {
		goto W
	}
	aj = aF
	aJ = g
	aK = ai
	aL = aG
	aM = aH
	aN = aI
	aT = aS
g:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(k == 6) != 0 {
		goto X
	}
Y:
	dN = m.G1
	if dN == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 36
	bv = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	by = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dX = *(*float64)(unsafe.Add(a, uint32(j)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bw
	p = bC
	aU = bx
	Q = by
	R = bz
	aV = bA
	aW = bB
	i = dX
	goto l
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = x
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = w
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 36
	m.StepsLeft = b
	return 0
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	k = bJ
	goto n
o:
	bL = m.G0
	aX = bL - 16
	m.G0 = aX
	aY = 2
	S = base.B2i32(e < aY)
	q = aX
	T = aY
	goto p
q:
	if S != 0 {
		aj = e
		aJ = p
		aK = S
		aL = Q
		aM = R
		aN = T
		aT = i
		goto g
	}
	aZ = 1
	if e != 2 {
		goto aa
	}
	ak = T
	a0 = aZ
ab:
	if a0 == 0 {
		aj = e
		aJ = p
		aK = aZ
		aL = Q
		aM = R
		aN = ak
		aT = i
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	g = bQ
	U = 0
	V = bP
	d = bO
	h = ak
	goto r
aa:
	bN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ak = bN
	a0 = base.B2i32(e == 3)
	goto ab
s:
	m.StepsLeft = b - 1
	bS = Fn6074(m, g, V)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		r = e
		s = g
		t = U
		u = V
		v = d
		w = h
		z = i
		x = 0
		goto a
	}
	al = bS
	goto t
u:
	W = al
	goto v
w:
	if W != 0 {
		aF = e
		ai = U
		aG = W
		aH = d
		aI = h
		aS = i
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, _consts[8]))
	X = 0
	Y = bW
	goto x
y:
	m.StepsLeft = b - 1
	bY = Fn6074(m, d, Y)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	bZ = m.G1
	if bZ == a2 {
		r = e
		s = g
		t = X
		u = Y
		v = d
		w = h
		z = i
		x = a2
		goto a
	}
	l = bY
	goto z
A:
	if l&-3 == 0 {
		aF = e
		ai = X
		aG = l
		aH = d
		aI = h
		aS = i
		goto f
	}
	if e == 2 {
		goto ac
	}
	a3 = h
ad:
	G = a3
	Z = base.B2i32(d&1 == 0)
	goto B
ac:
	a3 = 4598323
	goto ad
C:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 2) != 0 {
		goto ae
	}
	a4 = Z
af:
	A = a4
	goto D
ae:
	m.StepsLeft = b - 1
	b3 = Fn5900(m, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		r = G
		s = g
		t = Z
		u = l
		v = d
		w = h
		z = i
		x = 2
		goto a
	}
	a4 = b3
	goto af
E:
	a5 = 0
	b6 = m.G1
	if b6 == 2 {
		goto ag
	}
	c = G
	a6 = a5
	y = float64(0)
ah:
	cd = m.G1
	if cd == 2 {
		goto ai
	}
	B = a5
aj:
	ck = m.G1
	if ck != 0 {
		goto ak
	}
	an = base.B2i32(c == 0)
al:
	cl = m.G1
	if cl == 0 {
		goto am
	}
	ao = an
an:
	cn = m.G1
	a9 = 0
	if base.B2i32(cn == a9)|base.B2i32(B == a9) != 0 {
		goto ao
	}
ap:
	cp = m.G1
	if cp == 0 {
		goto aq
	}
	ba = ao
ar:
	cq = m.G1
	if cq == 0 {
		goto as
	}
	C = ba
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
av:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(B == 1) != 0 {
		goto aw
	}
	aO = y
ax:
	cv = m.G1
	if cv == 0 {
		goto ay
	}
	aP = aO
az:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(B == 2) != 0 {
		goto aA
	}
	aQ = aP
aB:
	cy = m.G1
	if cy == 0 {
		goto aC
	}
	aR = aQ
aD:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(B == 3) != 0 {
		goto aE
	}
aF:
	cB = m.G1
	if cB == 0 {
		goto aG
	}
	bp = aR
aH:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(B == 4) != 0 {
		goto aI
	}
	bd = c
aJ:
	cF = m.G1
	if cF == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cP = m.G1
	if cP == 1 {
		r = G
		s = g
		t = A
		u = l
		v = d
		w = h
		z = i
		x = 3
		goto a
	}
	f = E
	goto F
ag:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(am)))
	cc = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dY = *(*float64)(unsafe.Add(a, uint32(am)+8))
	c = cb
	a6 = cc
	y = dY
	goto ah
c:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = I
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = c
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = H
	*(*float64)(unsafe.Add(a, uint32(ap)+8)) = O
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	E = float64(0)
	goto b
ai:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	B = cj
	goto aj
ak:
	an = a6
	goto al
am:
	if an == 0 {
		goto aL
	}
aM:
	a7 = 0
	a8 = base.B2i32(c&1 == a7)
	if a8 == a7 {
		goto aN
	}
	ao = a8
	goto an
aL:
	cm = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		ba = cm
		goto ar
	}
	goto aM
aN:
	E = base.F64_convert_i32_s(c >> 1)
	goto b
ao:
	m.StepsLeft = b - 1
	Fn4035(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		H = ao
		O = y
		I = 0
		goto c
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	C = cr&31 - 4
	goto at
au:
	switch C {
	case 0:
		goto aO
	case 1:
		aR = y
		goto aD
	default:
		bp = y
		goto aH
	case 6:
	case 11:
		aP = y
		goto az
	}
	goto av
aO:
	dZ = *(*float64)(unsafe.Add(a, uint32(c+12)))
	E = dZ
	goto b
aw:
	m.StepsLeft = b - 1
	d0 = Fn3299(m, c)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cu = m.G1
	if cu == bb {
		H = C
		O = y
		I = bb
		goto c
	}
	aO = d0
	goto ax
ay:
	E = aO
	goto b
aA:
	m.StepsLeft = b - 1
	d1 = Fn6114(m, c)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		H = C
		O = aP
		I = 2
		goto c
	}
	aQ = d1
	goto aB
aC:
	E = aQ
	goto b
aE:
	m.StepsLeft = b - 1
	Fn4035(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		H = C
		O = aR
		I = 3
		goto c
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bc = 4
	m.StepsLeft = b - 1
	cD = Fn6093(m, c, bc, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		H = C
		O = bp
		I = bc
		goto c
	}
	bd = cD
	goto aJ
aK:
	d2 = *(*float64)(unsafe.Add(a, uint32(bd+12)))
	E = d2
	goto b
G:
	aa = G
	goto H
I:
	if aa != 0 {
		aq = aa
		goto h
	}
	be = base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000)))
	if be != 0 {
		aD = be
		P = f
		goto e
	}
	bf = base.F64_lt(f, float64(2.298874e+06))
	if bf != 0 {
		aq = bf
		goto h
	}
	bg = base.B2i32(base.F64_gt(f, float64(2.426355e+06)) == 0)
	if base.F64_gt(f, float64(2.426355e+06)) == 0 {
		aD = bg
		P = f
		goto e
	}
	aq = bg
h:
	ar = aq
	goto J
K:
	J = 0
	cT = m.G1
	if cT == 2 {
		goto aP
	}
	L = 16898920
	D = J
	bh = J
	bi = J
	as = J
aQ:
	c3 = m.G1
	if c3 == 2 {
		goto aR
	}
	ab = J
aS:
	da = m.G1
	if da == 0 {
		goto aT
	}
	at = bh
	n = bi
aU:
	de = m.G1
	if de == 0 {
		goto aV
	}
	ac = at
aW:
	df = m.G1
	bk = 0
	if base.B2i32(df == bk)|base.B2i32(ab == bk) != 0 {
		goto aX
	}
	ad = ac
aY:
	di = m.G1
	if di == 0 {
		goto aZ
	}
	ae = as
a0:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ab == 1) != 0 {
		goto a1
	}
	au = D
a2:
	dn = m.G1
	if dn == 0 {
		goto a3
	}
	av = L
	aw = au
	ax = ad
a4:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(ab == 2) != 0 {
		goto a5
	}
i:
	dt = m.G1
	if dt == 0 {
		goto a6
	}
j:
	dD = m.G1
	if dD == 1 {
		r = ar
		s = g
		t = A
		u = l
		v = d
		w = h
		z = f
		x = 4
		goto a
	}
	goto L
aP:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = cY
	D = c2
	bh = cZ
	bi = c0
	as = c1
	goto aQ
d:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aC
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ay
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aB
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 20
	goto j
aR:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ab = c9
	goto aS
aT:
	db = m.G0
	bj = db - 16
	m.G0 = bj
	m.StepsLeft = b - 1
	dc = Fn8727(m)
	a = m.M
	b = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	at = base.B2i32(dd&-3 == 0)
	n = bj
	goto aU
aV:
	if at != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	ac = n + 8
	goto aW
aX:
	m.StepsLeft = b - 1
	dg = Fn8829(m, ac)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		ay = L
		az = D
		aA = ac
		aB = as
		aC = 0
		goto d
	}
	ad = dg
	goto aY
aZ:
	dj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ae = dj
	goto a0
a1:
	m.StepsLeft = b - 1
	dl = Fn3999(m, 0, ad, ae, L, D)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dm = m.G1
	if dm == bl {
		ay = L
		az = D
		aA = ad
		aB = ae
		aC = bl
		goto d
	}
	au = dl
	goto a2
a3:
	do = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = au
	dp = *(*int32)(unsafe.Add(a, _consts[10]))
	av = do
	aw = dp
	ax = n + 12
	goto a4
a5:
	bm = 1
	m.StepsLeft = b - 1
	dr = Fn8711(m, av, aw, bm, ax)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == bm {
		ay = av
		az = aw
		aA = ax
		aB = ae
		aC = 2
		goto d
	}
	goto i
a6:
	m.G0 = n + 16
	goto j
M:
	bq = f
	goto N
O:
	af = q + 12
	ag = q + 8
	ah = q + 4
	goto P
Q:
	m.StepsLeft = b - 1
	dH = Fn349(m, g, A, P, af, ag, ah, q)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		r = af
		s = g
		t = A
		u = l
		v = ag
		w = ah
		z = P
		x = 5
		goto a
	}
	aE = dH
	goto R
S:
	bn = 6
	goto T
U:
	bo = A
	goto V
W:
	m.G0 = q + 16
	m.StepsLeft = b
	return ai
X:
	m.StepsLeft = b - 1
	Fn8600(m, aj, 2, 3)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		r = aj
		s = aJ
		t = aK
		u = aL
		v = aM
		w = aN
		z = aT
		x = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn364(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, bF, bG, bH, bI, bJ, l, bK, bL, bM, bN, bO, b, W, ap, aq int32
	var ar, bP, bQ, bR, bS, bT, bU, bV, j, bW, bX, as, at, E, g, F int32
	var bY, au, bZ, av, G, b0, b1, b2, b3, b4, H, b5, b6, b7, d, aw int32
	var ax, b8, b9, ca, cb, cc, cd, ce, ay, cf, cg, az, aA, I, aB, h int32
	var ch, ci, cj, X, aC, aD, z, aE, aF, Y, aG, aH, ck, aI, aJ, Z int32
	var cl, aK, cm, cn, aL, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, J, cA, cB, cC, cD, cE, cF, aM, A, cG, cH, n, f, cI, aN int32
	var cJ, k, cK, aO, cL, cM, aP, aQ, aR, aS, aa, aT, aU, aV, aW, aX int32
	var aY, aZ, ab, cN, cO, a0, a1, a2, cP, a3, cQ, cR, cS, a4, cT, a5 int32
	var ac, cU, K, cV, cW, cX, cY, cZ, L, c0, c1, c2, e, a6, a7, c3 int32
	var c4, c5, c6, c7, c8, c9, a8, da, db, a9, ba, N, bb, i, dc, dd int32
	var de, ad, bc, bd, B, be, bf, ae, bg, bh, df, bi, bj, af, dg, bk int32
	var dh, di, bl, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, O int32
	var dv, dw, dx, dy, ag, ah, dz, dA, P, o, dB, dC, ai, bm, Q, bn int32
	var dD, dE, R, dF, bo, dG, dH, S, dI, bp, dJ, C, dK, dL, dM, aj int32
	var dN, T, dO, dP, dQ, dR, U, bq, dS, br, bs, dT, p, q, r, s int32
	var t, dU, dV, dW, dX, dY, dZ, u, d0, d1, d2 int32
	var d3, v, d4, ak, d5, bt, d6, w, V, bu, bv, bw, bx, by, bz, al float64
	var bA, bB, am, d7, an, d8, bC, D, bD, ao, x float64
	var bE int64
	y = 0
	bF = m.G1
	if bF == 2 {
		goto k
	}
	b = l0
	W = y
	ap = y
	aq = y
	ar = y
	v = float64(0)
l:
	bP = m.G1
	if bP == 2 {
		goto m
	}
	j = y
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	E = ap
	g = aq
	F = ar
p:
	bY = m.G1
	if F != 0 {
		goto q
	}
	au = 1
r:
	if au != 0 {
		goto s
	}
	A = E
t:
	cG = m.G1
	if cG == 0 {
		goto u
	}
	n = W
	f = F
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	k = A
x:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	w = v
z:
	cM = m.G1
	if cM == 0 {
		goto A
	}
	ac = k
	am = w
B:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
D:
	ag = n
	ah = ac
	D = am
d:
	dz = m.G1
	if dz == 0 {
		goto E
	}
	P = ag
	o = ah
F:
	dB = m.G1
	if dB == 0 {
		goto G
	}
	R = P
H:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
	S = R
J:
	dI = m.G1
	if dI == 0 {
		goto K
	}
	bp = S
L:
	dJ = m.G1
	if base.B2i32(dJ == 0)&base.B2i32(uint32(f) < 2) != 0 {
		U = b
		goto b
	}
	C = bp
c:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
	aj = b
N:
	dN = m.G1
	if dN == 0 {
		goto O
	}
	T = aj
	ao = D
P:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
R:
	dQ = m.G1
	if dQ == 0 {
		goto S
	}
	U = T
b:
	bq = 1
	dS = m.G1
	if dS != 0 {
		goto T
	}
	br = o<<(uint(bq)%32) | bq
U:
	bs = br
V:
	dT = m.G1
	if dT == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 28
	bJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d3 = *(*float64)(unsafe.Add(a, uint32(l)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b = bK
	W = bO
	ap = bL
	aq = bM
	ar = bN
	v = d3
	goto l
a:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = t
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(u)+20)) = x
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 28
	m.StepsLeft = c
	return 0
m:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	j = bV
	goto n
o:
	bX = m.G0
	as = bX - 16
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	E = at
	g = as
	F = base.B2i32(at&128 == 0)
	goto p
q:
	au = bY
	goto r
s:
	bZ = m.G1
	av = 0
	if base.B2i32(bZ == av)|base.B2i32(j == av) != 0 {
		goto X
	}
Y:
	cE = m.G1
	if cE != 0 {
		goto Z
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = cF
aa:
	A = aM
	goto t
X:
	G = 0
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	d = b
	aw = G
	ax = G
	ak = float64(0)
ac:
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	ay = G
ae:
	cf = m.G1
	if cf == 0 {
		goto af
	}
	I = aw
	aB = G
	h = ax
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	Z = I
ai:
	cl = m.G1
	aK = 0
	if base.B2i32(cl == aK)|base.B2i32(ay == aK) != 0 {
		goto aj
	}
	bt = ak
ak:
	cn = m.G1
	if cn == 0 {
		goto al
	}
e:
	ct = m.G1
	if ct == 0 {
		goto am
	}
f:
	cD = m.G1
	if cD == 1 {
		p = b
		q = W
		r = E
		s = F
		x = v
		t = 0
		goto a
	}
	goto Y
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d4 = *(*float64)(unsafe.Add(a, uint32(H)+12))
	d = b5
	aw = b6
	ax = b7
	ak = d4
	goto ac
an:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(J)+12)) = ak
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	goto f
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ay = ce
	goto ae
af:
	cg = m.G0
	az = cg - 16
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	I = aA
	aB = aA & 4
	h = az
	goto ag
ah:
	if aB != 0 {
		goto e
	}
	if I&2 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I | 2
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = 63
	aD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	z = X&aC - aD + int32(uint32(X)>>12)&31*3600 + int32(uint32(X)>>6)&aC*60
	aE = 86400
	if 86399 < uint32(z) {
		goto ap
	}
	aF = z
aq:
	if z < 0 {
		goto ar
	}
	Y = aF
as:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	aG = Y
	aH = aD
at:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = aG + aH
	if aI < 0 {
		goto au
	}
	aJ = base.B2i32(86399 < uint32(aI))
av:
	Z = ck + aJ
	goto ai
ao:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aG = cj
	aH = ci
	goto at
ap:
	aF = z - aE
	goto aq
ar:
	Y = z + aE
	goto as
au:
	aJ = -1
	goto av
aj:
	m.StepsLeft = c - 1
	d5 = Fn366(m, d)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto an
	}
	bt = d5
	goto ak
al:
	aL = 4
	m.StepsLeft = c - 1
	Fn367(m, Z, bt, h+12, h+8, h+aL)
	a = m.M
	c = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cp | aL
	cq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cq&131071 | cr<<22 | cs<<17
	goto e
am:
	m.G0 = h + 16
	goto f
Z:
	aM = E
	goto aa
u:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = A & 128
	f = cH
	goto v
w:
	if n != 0 {
		ac = A
		am = v
		goto B
	}
	aN = A & 4
	if aN != 0 {
		ag = n
		ah = aN
		D = v
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = cJ
	goto x
y:
	m.StepsLeft = c - 1
	d6 = Fn366(m, b)
	a = m.M
	c = m.StepsLeft
	aO = 1
	cL = m.G1
	if cL == aO {
		p = b
		q = n
		r = k
		s = f
		x = v
		t = aO
		goto a
	}
	w = d6
	goto z
A:
	aP = g + 12
	aQ = g + 8
	aR = g + 4
	V = base.F64_convert_i32_s(k)
	if uint32(k-538000001) < 3392967295 {
		goto g
	}
	if base.B2i32(base.F64_le(w, V) == 0)&base.F64_ne(w, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto g
	}
	aS = k << 2
	aa = aS - 6884477
	if aa < 0 {
		goto aw
	}
	aW = 146097
	aX = base.I32_div_u_s(aa, aW)
	aY = aa - aX*aW
	aZ = aX
ax:
	bE = base.I64_extend_i32_u(aY|3) * 2939745
	ab = base.I32_wrap_i64(bE)
	cN = base.B2i32(3598247879 < uint32(ab))
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.I32_wrap_i64(int64(uint64(bE)>>32)) + aZ*100 + cN
	cO = base.I32_div_u_s(ab, int32(11758980))
	a0 = cO*2141 + 197913
	a1 = int32(uint32(a0) >> 16)
	if 3598247879 < uint32(ab) {
		goto ay
	}
	a2 = a1
az:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = a2
	cP = base.I32_div_u_s(a0&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cP + 1
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR | 4
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a4 = cS << 22
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = a4 | cT<<17
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	ag = a4
	ah = a5
	D = w
	goto d
g:
	if base.F64_gt(w, V) != 0 {
		goto aB
	}
	bu = base.F64_floor(base.F64_div(base.F64_add(V, float64(-1.86721625e+06)), float64(36524.25)))
	bv = base.F64_sub(base.F64_add(bu, base.F64_convert_i32_s(k+1)), base.F64_floor(base.F64_mul(bu, float64(0.25))))
aC:
	bw = base.F64_add(bv, float64(1524))
	bx = float64(365.25)
	by = base.F64_floor(base.F64_div(base.F64_add(bw, float64(-122.1)), bx))
	bz = base.F64_sub(bw, base.F64_floor(base.F64_mul(by, bx)))
	al = base.F64_floor(base.F64_div(bz, float64(30.6001)))
	a3 = base.F64_le(al, float64(13))
	if a3 != 0 {
		goto aD
	}
	bA = float64(-4715)
aE:
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.I32_trunc_sat_f64_s(base.F64_add(by, bA))
	if a3 != 0 {
		goto aF
	}
	bB = float64(-13)
aG:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.I32_trunc_sat_f64_s(base.F64_add(al, bB))
	*(*int32)(unsafe.Add(a, uint32(aR))) = base.I32_trunc_sat_f64_s(base.F64_sub(bz, base.F64_floor(base.F64_mul(al, float64(30.6001)))))
	goto aA
aw:
	aT = 6884476 - aS
	aU = 146097
	aV = base.I32_div_u_s(aT, aU)
	aY = aV*aU - aT + 146096
	aZ = aV ^ -1
	goto ax
ay:
	a2 = a1 - 12
	goto az
aB:
	bv = V
	goto aC
aD:
	bA = float64(-4716)
	goto aE
aF:
	bB = float64(-1)
	goto aG
C:
	K = 0
	cV = m.G1
	if cV == 2 {
		goto aH
	}
	e = b
	a6 = K
	a7 = K
	an = float64(0)
aI:
	c3 = m.G1
	if c3 == 2 {
		goto aJ
	}
	a8 = K
aK:
	da = m.G1
	if da == 0 {
		goto aL
	}
	N = a6
	bb = K
	i = a7
aM:
	dc = m.G1
	if dc == 0 {
		goto aN
	}
	af = N
aO:
	dg = m.G1
	bk = 0
	if base.B2i32(dg == bk)|base.B2i32(a8 == bk) != 0 {
		goto aP
	}
	bC = an
aQ:
	di = m.G1
	if di == 0 {
		goto aR
	}
h:
	do = m.G1
	if do == 0 {
		goto aS
	}
i:
	dy = m.G1
	if dy == 1 {
		p = b
		q = n
		r = ac
		s = f
		x = am
		t = 2
		goto a
	}
	goto D
aH:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 20
	cZ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	c1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d7 = *(*float64)(unsafe.Add(a, uint32(L)+12))
	e = c0
	a6 = c1
	a7 = c2
	an = d7
	goto aI
aT:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(O)+12)) = an
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	goto i
aJ:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	a8 = c9
	goto aK
aL:
	db = m.G0
	a9 = db - 16
	m.G0 = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	N = ba
	bb = ba & 4
	i = a9
	goto aM
aN:
	if bb != 0 {
		goto h
	}
	if N&2 != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N | 2
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = 63
	bd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	B = ad&bc - bd + int32(uint32(ad)>>12)&31*3600 + int32(uint32(ad)>>6)&bc*60
	be = 86400
	if 86399 < uint32(B) {
		goto aV
	}
	bf = B
aW:
	if B < 0 {
		goto aX
	}
	ae = bf
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ae
	bg = ae
	bh = bd
aZ:
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = bg + bh
	if bi < 0 {
		goto a0
	}
	bj = base.B2i32(86399 < uint32(bi))
a1:
	af = df + bj
	goto aO
aU:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	de = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bg = de
	bh = dd
	goto aZ
aV:
	bf = B - be
	goto aW
aX:
	ae = B + be
	goto aY
a0:
	bj = -1
	goto a1
aP:
	m.StepsLeft = c - 1
	d8 = Fn366(m, e)
	a = m.M
	c = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aT
	}
	bC = d8
	goto aQ
aR:
	bl = 4
	m.StepsLeft = c - 1
	Fn367(m, af, bC, i+12, i+8, i+bl)
	a = m.M
	c = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dk | bl
	dl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dl&131071 | dm<<22 | dn<<17
	goto h
aS:
	m.G0 = i + 16
	goto i
E:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = base.B2i32(f == 0)
	o = dA
	goto F
G:
	if P != 0 {
		goto j
	}
	if f&3 != 0 {
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = P
	bn = dC & 31
a2:
	switch bn - 10 {
	case 0:
		C = Q
		goto c
	default:
	case 5:
		goto a3
	case 11:
		bp = Q
		goto L
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	dE = *(*int32)(unsafe.Add(a, _consts[11]))
	R = dE
	goto H
a3:
	dD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if dD == 1 {
		U = b
		goto b
	}
	C = Q
	goto c
j:
	ai = base.I32_rotl(f, int32(31))
	if int32(1)<<(uint(ai)%32)&43 != 0 {
		goto a5
	}
	bm = 0
a6:
	if bm != 0 {
		goto a4
	}
	Q = ai
	bn = f&1 | 20
	goto a2
a5:
	bm = base.B2i32(uint32(ai) <= 5)
	goto a6
I:
	bo = 1
	m.StepsLeft = c - 1
	dG = Fn8624(m, f, R, bo, g)
	a = m.M
	c = m.StepsLeft
	dH = m.G1
	if dH == bo {
		p = b
		q = R
		r = o
		s = f
		x = D
		t = 3
		goto a
	}
	S = dG
	goto J
K:
	if S == 0 {
		C = S
		goto c
	}
	U = b
	goto b
M:
	m.StepsLeft = c - 1
	dL = Fn370(m, b)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		p = b
		q = C
		r = o
		s = f
		x = D
		t = 4
		goto a
	}
	aj = dL
	goto N
O:
	if aj != 0 {
		goto a7
	}
	bD = float64(-1)
a8:
	T = g + 12
	ao = bD
	goto P
a7:
	bD = float64(1)
	goto a8
Q:
	m.StepsLeft = c - 1
	Fn399(m, f, o, ao, T)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		p = T
		q = C
		r = o
		s = f
		x = ao
		t = 5
		goto a
	}
	goto R
S:
	dR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = dR
	goto V
T:
	br = U
	goto U
W:
	m.G0 = g + 16
	m.StepsLeft = c
	return bs
}
func Fn426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, dS, dT, dU, dV, dW, ac, dX, dY, dZ, d0, d1, s, ad, bB, ae int32
	var av, d2, d3, d4, d5, d6, d7, d8, f, d9, cn, bC, ea, eb, ec, ed int32
	var ee, aw, ef, eg, eh, ei, o, c, co, cp, ej, ek, el, em, en, eo int32
	var ep, bD, eq, cq, C, t, er, es, bE, bF, D, et, cr, cs, bG, ct int32
	var eu, bH, ev, bI, bJ, ew, ex, ax, ay, bK, az, ey, cu, ez, eA, cv int32
	var E, F, u, G, eB, cw, cx, cy, cz, eC, eD, bL, eE, cA, eF, eG int32
	var cB, cC, cD, cE, cF, eH, eI, eJ, eK, eL, eM, aA, eN, eO, eP, cG int32
	var eQ, p, eR, cH, bM, eS, eT, eU, eV, eW, aB, eX, eY, eZ, e0, q int32
	var d, cI, cJ, e1, e2, e3, e4, e5, e6, e7, bN, e8, cK, H, v, e9 int32
	var fa, bO, bP, I, fb, cL, cM, bQ, cN, fc, bR, fd, bS, bT, fe, ff int32
	var aC, aD, bU, aE, fg, cO, fh, fi, cP, J, K, w, L, fj, cQ, cR int32
	var cS, cT, fk, fl, bV, fm, cU, fn, fo, cV, cW, cX, cY, cZ, fp, fq int32
	var fr, fs, ft, fu, aF, fv, fw, fx, c0, c1, fy, g, fz, bW, fA, fB int32
	var fC, fD, fE, aG, fF, fG, fH, fI, r, e, c2, c3, fJ, fK, fL, fM int32
	var fN, fO, fP, bX, fQ, c4, N, x, fR, fS, bY, bZ, O, fT, c5, c6 int32
	var b0, c7, fU, b1, fV, b2, b3, fW, fX, aH, aI, b4, aJ, fY, c8, fZ int32
	var f0, c9, P, Q, y, R, f1, da, db, dc, dd, f2, f3, b5, f4, de int32
	var f5, f6, df, dg, dh, di, dj, f7, f8, f9, ga, gb, gc, aK, gd, ge int32
	var gf, dk, gg, h, gh, aL, gi, gj, af, gk, dl, gl, gm, gn, b6, gp int32
	var b7, gq, gr, ag, gs, ah, gt, gu, gv, gw, gx, S, gy, gz, gA, gB int32
	var gC, gD, b8, T, aM, dm, aN, aO, gE, gF, gG, gH, gI, gJ, gK, ai int32
	var gL, gM, aP, aQ, z, gN, dn, gO, gP, do, gQ, gR, aR, gS, dp, gT int32
	var gU, b9, dq, gV, gW, dr, ds, gX, aS, aT, aU, gY, gZ, g0, aj, g1 int32
	var ca, g2, g3, aV, g4, g5, g6, aW, g7, dt, aX, aY, aZ, a0, a1, g8 int32
	var g9, ha, hb, hc, hd, U, he, hf, hg, du, hh, a2, hi, hj, hk, dv int32
	var dw, a3, hl, hm, ak, hn, dx, ho, hp, hq, cb, hr, cc, hs, ht, al int32
	var hu, am, hv, hw, hx, hy, hz, V, hA, hB, hC, hD, hE, hF, cd, W int32
	var a4, dy, a5, a6, hG, hH, hI, hJ, hK, hL, hM, an, hN, hO, a7, a8 int32
	var A, hP, dz, hQ, hR, dA, hS, hT, a9, hU, dB, hV, hW, ce, dC, hX int32
	var hY, dD, dE, hZ, ba, bb, bc, h0, h1, h2, ao, h3, cf, h4, h5, bd int32
	var h6, h7, h8, be, h9, dF, bf, bg, bh, bi, bj, ia, ib, ic, id, ie int32
	var ig, X, ih, ii, ij, dG, ik, Y, il, im, in, dH, io, cg, ip, iq int32
	var ap, ir, dI, is, it, iu, ch, iv, ci, iw, ix, bk, iy, aq, iz, iA int32
	var iB, iC, iD, Z, iE, iF, iG, iH, iI, iJ, cj, aa, bl, dJ, bm, bn int32
	var iK, iL, iM, iN, iO, iP, iQ, ar, iR, iS, bo, bp, B, iT, dK, iU int32
	var iV, dL, iW, iX, bq, iY, dM, iZ, i0, ck, dN, i1, i2, dO, dP, i3 int32
	var br, bs, bt, i4, i5, i6, as, i7, cl, i8, i9, bu, ja, jb, jc, bv int32
	var jd, dQ, bw, bx, by, bz, bA, je, jf, jg, jh, ji, jj, ab, jk, jl int32
	var jm, dR, jn, cm, jo, jp, jq, jr, i, j, k, l, n, js, jt, ju int32
	var jv, jw, jx, at, jy, jz, jA int32
	_ = jp
	au = 0
	dS = m.G1
	if dS == 2 {
		goto u
	}
	s = l0
	ad = l1
	bB = au
	ae = au
	av = au
v:
	d2 = m.G1
	if d2 == 2 {
		goto w
	}
	f = au
x:
	d9 = m.G1
	cn = 0
	if base.B2i32(d9 == cn)|base.B2i32(f == cn) != 0 {
		goto y
	}
	p = bB
z:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	g = av
B:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	h = s
D:
	gh = m.G1
	if gh != 0 {
		goto E
	}
	aL = base.B2i32(p == 2)
F:
	gi = m.G1
	if gi == 0 {
		goto G
	}
	af = aL
H:
	gk = m.G1
	if af != 0 {
		goto I
	}
	dl = 1
J:
	if dl != 0 {
		goto K
	}
	b7 = af
L:
	gq = m.G1
	if gq == 0 {
		goto M
	}
	ag = b7
N:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	a2 = p
P:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	dv = a2
R:
	dw = dv
	a3 = ag
S:
	hl = m.G1
	if hl == 0 {
		goto T
	}
	ak = dw
U:
	hn = m.G1
	if ak != 0 {
		goto V
	}
	dx = 1
W:
	if dx != 0 {
		goto X
	}
	cc = ak
Y:
	hs = m.G1
	if hs == 0 {
		goto Z
	}
	al = cc
aa:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
	Y = a3
ac:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(f == 8) != 0 {
		goto ad
	}
	dH = al
ae:
	io = m.G1
	if io != 0 {
		goto af
	}
	cg = base.B2i32(h == 2)
ag:
	ip = m.G1
	if ip == 0 {
		goto ah
	}
	ap = cg
ai:
	ir = m.G1
	if ap != 0 {
		goto aj
	}
	dI = 1
ak:
	if dI != 0 {
		goto al
	}
	ci = ap
am:
	iw = m.G1
	if iw == 0 {
		goto an
	}
	bk = ci
ao:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(f == 10) != 0 {
		goto ap
	}
	cm = h
aq:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(f == 11) != 0 {
		goto ar
	}
h:
	jr = m.G1
	if jr == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 20
	dW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	s = dX
	ad = d1
	bB = dY
	ae = dZ
	av = d0
	goto v
a:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = n
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(at))) = i
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = l
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 20
	m.StepsLeft = b
	return 0
w:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	f = d8
	goto x
y:
	bC = 0
	ea = m.G1
	if ea == 2 {
		goto at
	}
	o = 1
	c = s
	co = bC
	cp = bC
au:
	ej = m.G1
	if ej == 2 {
		goto av
	}
	bD = bC
aw:
	eq = m.G1
	if eq == 0 {
		goto ax
	}
	C = co
	t = cp
ay:
	er = m.G1
	if er == 0 {
		goto az
	}
	ax = o
	ay = c
	bK = C
	az = t
aA:
	ey = m.G1
	cu = 0
	if base.B2i32(ey == cu)|base.B2i32(bD == cu) != 0 {
		goto aB
	}
	cv = bK
aC:
	E = ax
	F = ay
	u = cv
	G = az
b:
	eB = m.G1
	if eB == 0 {
		goto aD
	}
	cw = E
	cx = F
	cy = u
	cz = G
aE:
	eC = m.G1
	if eC == 0 {
		goto aF
	}
	bL = cw
aG:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(bD == 1) != 0 {
		goto aH
	}
aI:
	eG = m.G1
	if eG == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eQ = m.G1
	if eQ == 1 {
		i = s
		j = bB
		k = ae
		l = av
		n = 0
		goto a
	}
	p = cG
	goto z
at:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(aw)))
	eg = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	o = ef
	c = ei
	co = eg
	cp = eh
	goto au
j:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = cF
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = cB
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cE
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	cG = 0
	goto i
av:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bD = ep
	goto aw
ax:
	cq = 2
	C = cq
	t = base.B2i32(c == cq)
	goto ay
az:
	if t != 0 {
		E = o
		F = c
		u = C
		G = t
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if es == 0 {
		cw = o
		cx = c
		cy = C
		cz = t
		goto aE
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bE <= o {
		E = o
		F = c
		u = C
		G = t
		goto b
	}
	if o < 0 {
		goto aK
	}
	D = o
aL:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if et&32 == 0 {
		goto aM
	}
	ct = 2
	eu = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bH = *(*int32)(unsafe.Add(a, uint32(eu+D<<(uint(ct)%32))))
	if bH == -1 {
		E = D
		F = c
		u = ct
		G = bH
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c+48)))
	bI = bH
	bJ = ev
aN:
	ew = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ex = *(*int32)(unsafe.Add(a, uint32(bJ+D<<2)))
	ax = ex - bI
	ay = ew
	bK = bJ
	az = bI
	goto aA
aK:
	bF = o + bE
	if bF <= 0 {
		E = bF
		F = c
		u = C
		G = t
		goto b
	}
	D = bF
	goto aL
aM:
	cr = 2
	cs = c + 36
	bG = *(*int32)(unsafe.Add(a, uint32(cs+D<<(uint(cr)%32))))
	if bG == -1 {
		E = D
		F = c
		u = cr
		G = bG
		goto b
	}
	bI = bG
	bJ = cs + bE<<2
	goto aN
aB:
	m.StepsLeft = b - 1
	ez = Fn7620(m, ay, az, ax)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		cB = ax
		cC = ay
		cD = bK
		cE = az
		cF = 0
		goto j
	}
	cv = ez
	goto aC
aD:
	cG = u
	goto i
aF:
	eD = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = eD
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3992(m, bL, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	cA = 1
	eF = m.G1
	if eF == cA {
		cB = bL
		cC = cx
		cD = cy
		cE = cz
		cF = cA
		goto j
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cH = 2
	bM = 0
	eS = m.G1
	if eS == cH {
		goto aO
	}
	q = cH
	d = s
	cI = bM
	cJ = bM
aP:
	e1 = m.G1
	if e1 == 2 {
		goto aQ
	}
	bN = bM
aR:
	e8 = m.G1
	if e8 == 0 {
		goto aS
	}
	H = cI
	v = cJ
aT:
	e9 = m.G1
	if e9 == 0 {
		goto aU
	}
	aC = q
	aD = d
	bU = H
	aE = v
aV:
	fg = m.G1
	cO = 0
	if base.B2i32(fg == cO)|base.B2i32(bN == cO) != 0 {
		goto aW
	}
	cP = bU
aX:
	J = aC
	K = aD
	w = cP
	L = aE
c:
	fj = m.G1
	if fj == 0 {
		goto aY
	}
	cQ = J
	cR = K
	cS = w
	cT = L
aZ:
	fk = m.G1
	if fk == 0 {
		goto a0
	}
	bV = cQ
a1:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(bN == 1) != 0 {
		goto a2
	}
a3:
	fo = m.G1
	if fo == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c1 = 1
	fy = m.G1
	if fy == c1 {
		i = s
		j = p
		k = ae
		l = av
		n = c1
		goto a
	}
	g = c0
	goto B
aO:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aB)))
	eY = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	q = eX
	d = e0
	cI = eY
	cJ = eZ
	goto aP
l:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = cZ
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cY
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 16
	c0 = 0
	goto k
aQ:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bN = e7
	goto aR
aS:
	cK = 2
	H = cK
	v = base.B2i32(d == cK)
	goto aT
aU:
	if v != 0 {
		J = q
		K = d
		w = H
		L = v
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if fa == 0 {
		cQ = q
		cR = d
		cS = H
		cT = v
		goto aZ
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bO <= q {
		J = q
		K = d
		w = H
		L = v
		goto c
	}
	if q < 0 {
		goto a5
	}
	I = q
a6:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fb&32 == 0 {
		goto a7
	}
	cN = 2
	fc = *(*int32)(unsafe.Add(a, uint32(d+44)))
	bR = *(*int32)(unsafe.Add(a, uint32(fc+I<<(uint(cN)%32))))
	if bR == -1 {
		J = I
		K = d
		w = cN
		L = bR
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bS = bR
	bT = fd
a8:
	fe = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ff = *(*int32)(unsafe.Add(a, uint32(bT+I<<2)))
	aC = ff - bS
	aD = fe
	bU = bT
	aE = bS
	goto aV
a5:
	bP = q + bO
	if bP <= 0 {
		J = bP
		K = d
		w = H
		L = v
		goto c
	}
	I = bP
	goto a6
a7:
	cL = 2
	cM = d + 36
	bQ = *(*int32)(unsafe.Add(a, uint32(cM+I<<(uint(cL)%32))))
	if bQ == -1 {
		J = I
		K = d
		w = cL
		L = bQ
		goto c
	}
	bS = bQ
	bT = cM + bO<<2
	goto a8
aW:
	m.StepsLeft = b - 1
	fh = Fn7620(m, aD, aE, aC)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		cV = aC
		cW = aD
		cX = bU
		cY = aE
		cZ = 0
		goto l
	}
	cP = fh
	goto aX
aY:
	c0 = w
	goto k
a0:
	fl = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = fl
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn3992(m, bV, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	cU = 1
	fn = m.G1
	if fn == cU {
		cV = bV
		cW = cR
		cX = cS
		cY = cT
		cZ = cU
		goto l
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bW = 0
	fA = m.G1
	if fA == 2 {
		goto a9
	}
	r = 3
	e = s
	c2 = bW
	c3 = bW
ba:
	fJ = m.G1
	if fJ == 2 {
		goto bb
	}
	bX = bW
bc:
	fQ = m.G1
	if fQ == 0 {
		goto bd
	}
	N = c2
	x = c3
be:
	fR = m.G1
	if fR == 0 {
		goto bf
	}
	aH = r
	aI = e
	b4 = N
	aJ = x
bg:
	fY = m.G1
	c8 = 0
	if base.B2i32(fY == c8)|base.B2i32(bX == c8) != 0 {
		goto bh
	}
	c9 = b4
bi:
	P = aH
	Q = aI
	y = c9
	R = aJ
d:
	f1 = m.G1
	if f1 == 0 {
		goto bj
	}
	da = P
	db = Q
	dc = y
	dd = R
bk:
	f2 = m.G1
	if f2 == 0 {
		goto bl
	}
	b5 = da
bm:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(bX == 1) != 0 {
		goto bn
	}
bo:
	f6 = m.G1
	if f6 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gg = m.G1
	if gg == 1 {
		i = s
		j = p
		k = ae
		l = g
		n = 2
		goto a
	}
	h = dk
	goto D
a9:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 16
	fE = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(aG)))
	fG = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	r = fF
	e = fI
	c2 = fG
	c3 = fH
	goto ba
n:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = dj
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = df
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = di
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 16
	dk = 0
	goto m
bb:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bX = fP
	goto bc
bd:
	c4 = 2
	N = c4
	x = base.B2i32(e == c4)
	goto be
bf:
	if x != 0 {
		P = r
		Q = e
		y = N
		R = x
		goto d
	}
	fS = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if fS == 0 {
		da = r
		db = e
		dc = N
		dd = x
		goto bk
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if bY <= r {
		P = r
		Q = e
		y = N
		R = x
		goto d
	}
	if r < 0 {
		goto bq
	}
	O = r
br:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fT&32 == 0 {
		goto bs
	}
	c7 = 2
	fU = *(*int32)(unsafe.Add(a, uint32(e+44)))
	b1 = *(*int32)(unsafe.Add(a, uint32(fU+O<<(uint(c7)%32))))
	if b1 == -1 {
		P = O
		Q = e
		y = c7
		R = b1
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e+48)))
	b2 = b1
	b3 = fV
bt:
	fW = *(*int32)(unsafe.Add(a, uint32(e+12)))
	fX = *(*int32)(unsafe.Add(a, uint32(b3+O<<2)))
	aH = fX - b2
	aI = fW
	b4 = b3
	aJ = b2
	goto bg
bq:
	bZ = r + bY
	if bZ <= 0 {
		P = bZ
		Q = e
		y = N
		R = x
		goto d
	}
	O = bZ
	goto br
bs:
	c5 = 2
	c6 = e + 36
	b0 = *(*int32)(unsafe.Add(a, uint32(c6+O<<(uint(c5)%32))))
	if b0 == -1 {
		P = O
		Q = e
		y = c5
		R = b0
		goto d
	}
	b2 = b0
	b3 = c6 + bY<<2
	goto bt
bh:
	m.StepsLeft = b - 1
	fZ = Fn7620(m, aI, aJ, aH)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		df = aH
		dg = aI
		dh = b4
		di = aJ
		dj = 0
		goto n
	}
	c9 = fZ
	goto bi
bj:
	dk = y
	goto m
bl:
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = f3
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3992(m, b5, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	de = 1
	f5 = m.G1
	if f5 == de {
		df = b5
		dg = db
		dh = dc
		di = dd
		dj = de
		goto n
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aL = ae
	goto F
G:
	if aL != 0 {
		dw = p
		a3 = aL
		goto S
	}
	gj = *(*int32)(unsafe.Add(a, _consts[12]))
	af = gj
	goto H
I:
	dl = gk
	goto J
K:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(f == 3) != 0 {
		goto bu
	}
	b6 = af
bv:
	gp = m.G1
	if gp == 0 {
		goto bw
	}
bx:
	b7 = b6
	goto L
bu:
	m.StepsLeft = b - 1
	gm = Fn7938(m, 16831868, 6)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		i = h
		j = p
		k = af
		l = g
		n = 3
		goto a
	}
	b6 = gm
	goto bv
bw:
	*(*int32)(unsafe.Add(a, _consts[12])) = b6
	goto bx
M:
	m.StepsLeft = b - 1
	gr = Fn7944(m, b7)
	a = m.M
	b = m.StepsLeft
	ag = gr
	goto N
O:
	ah = 0
	gt = m.G1
	if gt == 2 {
		goto by
	}
	b8 = p
	T = 10
	aM = ah
	dm = ah
	aN = ah
	aO = ah
bz:
	gE = m.G1
	if gE == 2 {
		goto bA
	}
	ai = ah
bB:
	gL = m.G1
	if gL == 0 {
		goto bC
	}
	aQ = b8
	z = dm
bD:
	gN = m.G1
	dn = 0
	if base.B2i32(gN == dn)|base.B2i32(ai == dn) != 0 {
		goto bE
	}
	do = aQ
bF:
	gQ = m.G1
	if gQ == 0 {
		goto bG
	}
	aR = do
bH:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(ai == 1) != 0 {
		goto bI
	}
bJ:
	gU = m.G1
	if gU == 0 {
		goto bK
	}
	aS = aR
	aT = aN
	aU = aO
bL:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(ai == 2) != 0 {
		goto bM
	}
	aj = aS
bN:
	g1 = m.G1
	if g1 != 0 {
		goto bO
	}
	ca = base.B2i32(aM == 0)
bP:
	g2 = m.G1
	if g2 == 0 {
		goto bQ
	}
	aV = aj
bR:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(ai == 3) != 0 {
		goto bS
	}
bT:
	g6 = m.G1
	if g6 == 0 {
		goto bU
	}
	aW = aV
o:
	g7 = m.G1
	if g7 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hh = m.G1
	if hh == 1 {
		i = h
		j = p
		k = ag
		l = g
		n = 4
		goto a
	}
	a2 = du
	goto P
by:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 24
	gx = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(S)))
	gz = *(*int32)(unsafe.Add(a, uint32(S)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(S)+16))
	gC = *(*int32)(unsafe.Add(a, uint32(S)+20))
	gD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b8 = gy
	T = gD
	aM = gz
	dm = gA
	aN = gB
	aO = gC
	goto bz
e:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = a1
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aX
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = a0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 24
	du = 0
	goto p
bA:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ai = gK
	goto bB
bC:
	gM = m.G0
	aP = gM - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = b8
	aQ = aP + 12
	z = aP
	goto bD
bE:
	m.StepsLeft = b - 1
	gO = Fn7605(m, aQ)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		aX = aQ
		aY = T
		aZ = aN
		a0 = aO
		a1 = 0
		goto e
	}
	do = gO
	goto bF
bG:
	gR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aR = gR
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn7609(m, aR)
	a = m.M
	b = m.StepsLeft
	dp = 1
	gT = m.G1
	if gT == dp {
		aX = aR
		aY = T
		aZ = aN
		a0 = aO
		a1 = dp
		goto e
	}
	goto bJ
bK:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dq = b9 + 16
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+1)))
	if gV&32 != 0 {
		goto bW
	}
	dr = dq
bX:
	if aM != 0 {
		goto bY
	}
	ds = z + 8
bZ:
	gX = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	aS = gX
	aT = dr
	aU = ds
	goto bL
bW:
	gW = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = gW
	goto bX
bY:
	ds = 0
	goto bZ
bM:
	m.StepsLeft = b - 1
	gZ = Fn3280(m, aT, aS, aU, 0, T, 7)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		aX = aS
		aY = T
		aZ = aT
		a0 = aU
		a1 = 2
		goto e
	}
	aj = gZ
	goto bN
bO:
	ca = T
	goto bP
bQ:
	if ca != 0 {
		aW = aj
		goto o
	}
	if aj != 2 {
		aW = aj
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aV = g3
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn3285(m, aV)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		aX = aV
		aY = ca
		aZ = aT
		a0 = aU
		a1 = 3
		goto e
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.G0 = z + 16
	if aW == 2 {
		goto b0
	}
	dt = aW
b1:
	du = dt
	goto p
b0:
	dt = 1
	goto b1
Q:
	m.StepsLeft = b - 1
	hj = Fn4774(m, ad, ag, a2)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		i = h
		j = a2
		k = ag
		l = g
		n = 5
		goto a
	}
	dv = hj
	goto R
T:
	hm = *(*int32)(unsafe.Add(a, _consts[13]))
	ak = hm
	goto U
V:
	dx = hn
	goto W
X:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(f == 6) != 0 {
		goto b2
	}
	cb = ak
b3:
	hr = m.G1
	if hr == 0 {
		goto b4
	}
b5:
	cc = cb
	goto Y
b2:
	m.StepsLeft = b - 1
	hp = Fn7938(m, 16852680, 5)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		i = h
		j = ak
		k = a3
		l = g
		n = 6
		goto a
	}
	cb = hp
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[13])) = cb
	goto b5
Z:
	m.StepsLeft = b - 1
	ht = Fn7944(m, cc)
	a = m.M
	b = m.StepsLeft
	al = ht
	goto aa
ab:
	am = 0
	hv = m.G1
	if hv == 2 {
		goto b6
	}
	cd = g
	W = 10
	a4 = am
	dy = am
	a5 = am
	a6 = am
b7:
	hG = m.G1
	if hG == 2 {
		goto b8
	}
	an = am
b9:
	hN = m.G1
	if hN == 0 {
		goto ca
	}
	a8 = cd
	A = dy
cb:
	hP = m.G1
	dz = 0
	if base.B2i32(hP == dz)|base.B2i32(an == dz) != 0 {
		goto cc
	}
	dA = a8
cd:
	hS = m.G1
	if hS == 0 {
		goto ce
	}
	a9 = dA
cf:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(an == 1) != 0 {
		goto cg
	}
ch:
	hW = m.G1
	if hW == 0 {
		goto ci
	}
	ba = a9
	bb = a5
	bc = a6
cj:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(an == 2) != 0 {
		goto ck
	}
	ao = ba
cl:
	h3 = m.G1
	if h3 != 0 {
		goto cm
	}
	cf = base.B2i32(a4 == 0)
cn:
	h4 = m.G1
	if h4 == 0 {
		goto co
	}
	bd = ao
cp:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(an == 3) != 0 {
		goto cq
	}
cr:
	h8 = m.G1
	if h8 == 0 {
		goto cs
	}
	be = bd
q:
	h9 = m.G1
	if h9 == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ik = m.G1
	if ik == 1 {
		i = h
		j = al
		k = a3
		l = g
		n = 7
		goto a
	}
	Y = dG
	goto ac
b6:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 24
	hz = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(V)))
	hB = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(V)+16))
	hE = *(*int32)(unsafe.Add(a, uint32(V)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cd = hA
	W = hF
	a4 = hB
	dy = hC
	a5 = hD
	a6 = hE
	goto b7
f:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = bj
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bf
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bi
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 24
	dG = 0
	goto r
b8:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	an = hM
	goto b9
ca:
	hO = m.G0
	a7 = hO - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cd
	a8 = a7 + 12
	A = a7
	goto cb
cc:
	m.StepsLeft = b - 1
	hQ = Fn7605(m, a8)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		bf = a8
		bg = W
		bh = a5
		bi = a6
		bj = 0
		goto f
	}
	dA = hQ
	goto cd
ce:
	hT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a9 = hT
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn7609(m, a9)
	a = m.M
	b = m.StepsLeft
	dB = 1
	hV = m.G1
	if hV == dB {
		bf = a9
		bg = W
		bh = a5
		bi = a6
		bj = dB
		goto f
	}
	goto ch
ci:
	ce = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dC = ce + 16
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+1)))
	if hX&32 != 0 {
		goto cu
	}
	dD = dC
cv:
	if a4 != 0 {
		goto cw
	}
	dE = A + 8
cx:
	hZ = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	ba = hZ
	bb = dD
	bc = dE
	goto cj
cu:
	hY = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = hY
	goto cv
cw:
	dE = 0
	goto cx
ck:
	m.StepsLeft = b - 1
	h1 = Fn3280(m, bb, ba, bc, 0, W, 7)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		bf = ba
		bg = W
		bh = bb
		bi = bc
		bj = 2
		goto f
	}
	ao = h1
	goto cl
cm:
	cf = W
	goto cn
co:
	if cf != 0 {
		be = ao
		goto q
	}
	if ao != 2 {
		be = ao
		goto q
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bd = h5
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn3285(m, bd)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		bf = bd
		bg = cf
		bh = bb
		bi = bc
		bj = 3
		goto f
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.G0 = A + 16
	if be == 2 {
		goto cy
	}
	dF = be
cz:
	dG = dF
	goto r
cy:
	dF = 1
	goto cz
ad:
	m.StepsLeft = b - 1
	im = Fn4774(m, ad, al, Y)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		i = h
		j = al
		k = Y
		l = g
		n = 8
		goto a
	}
	dH = im
	goto ae
af:
	cg = dH
	goto ag
ah:
	if cg != 0 {
		goto h
	}
	iq = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = iq
	goto ai
aj:
	dI = ir
	goto ak
al:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(f == 9) != 0 {
		goto cA
	}
	ch = ap
cB:
	iv = m.G1
	if iv == 0 {
		goto cC
	}
cD:
	ci = ch
	goto am
cA:
	m.StepsLeft = b - 1
	it = Fn7938(m, 16781419, 5)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		i = h
		j = ap
		k = Y
		l = g
		n = 9
		goto a
	}
	ch = it
	goto cB
cC:
	*(*int32)(unsafe.Add(a, _consts[14])) = ch
	goto cD
an:
	m.StepsLeft = b - 1
	ix = Fn7944(m, ci)
	a = m.M
	b = m.StepsLeft
	bk = ix
	goto ao
ap:
	aq = 0
	iz = m.G1
	if iz == 2 {
		goto cE
	}
	cj = h
	aa = 10
	bl = aq
	dJ = aq
	bm = aq
	bn = aq
cF:
	iK = m.G1
	if iK == 2 {
		goto cG
	}
	ar = aq
cH:
	iR = m.G1
	if iR == 0 {
		goto cI
	}
	bp = cj
	B = dJ
cJ:
	iT = m.G1
	dK = 0
	if base.B2i32(iT == dK)|base.B2i32(ar == dK) != 0 {
		goto cK
	}
	dL = bp
cL:
	iW = m.G1
	if iW == 0 {
		goto cM
	}
	bq = dL
cN:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(ar == 1) != 0 {
		goto cO
	}
cP:
	i0 = m.G1
	if i0 == 0 {
		goto cQ
	}
	br = bq
	bs = bm
	bt = bn
cR:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(ar == 2) != 0 {
		goto cS
	}
	as = br
cT:
	i7 = m.G1
	if i7 != 0 {
		goto cU
	}
	cl = base.B2i32(bl == 0)
cV:
	i8 = m.G1
	if i8 == 0 {
		goto cW
	}
	bu = as
cX:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(ar == 3) != 0 {
		goto cY
	}
cZ:
	jc = m.G1
	if jc == 0 {
		goto c0
	}
	bv = bu
s:
	jd = m.G1
	if jd == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jn = m.G1
	if jn == 1 {
		i = h
		j = bk
		k = Y
		l = g
		n = 10
		goto a
	}
	cm = dR
	goto aq
cE:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 24
	iD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(Z)))
	iF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cj = iE
	aa = iJ
	bl = iF
	dJ = iG
	bm = iH
	bn = iI
	goto cF
g:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = bA
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bw
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = bz
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 24
	dR = 0
	goto t
cG:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	ar = iQ
	goto cH
cI:
	iS = m.G0
	bo = iS - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cj
	bp = bo + 12
	B = bo
	goto cJ
cK:
	m.StepsLeft = b - 1
	iU = Fn7605(m, bp)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		bw = bp
		bx = aa
		by = bm
		bz = bn
		bA = 0
		goto g
	}
	dL = iU
	goto cL
cM:
	iX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bq = iX
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn7609(m, bq)
	a = m.M
	b = m.StepsLeft
	dM = 1
	iZ = m.G1
	if iZ == dM {
		bw = bq
		bx = aa
		by = bm
		bz = bn
		bA = dM
		goto g
	}
	goto cP
cQ:
	ck = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = ck + 16
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+1)))
	if i1&32 != 0 {
		goto c2
	}
	dO = dN
c3:
	if bl != 0 {
		goto c4
	}
	dP = B + 8
c5:
	i3 = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	br = i3
	bs = dO
	bt = dP
	goto cR
c2:
	i2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = i2
	goto c3
c4:
	dP = 0
	goto c5
cS:
	m.StepsLeft = b - 1
	i5 = Fn3280(m, bs, br, bt, 0, aa, 7)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		bw = br
		bx = aa
		by = bs
		bz = bt
		bA = 2
		goto g
	}
	as = i5
	goto cT
cU:
	cl = aa
	goto cV
cW:
	if cl != 0 {
		bv = as
		goto s
	}
	if as != 2 {
		bv = as
		goto s
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bu = i9
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn3285(m, bu)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		bw = bu
		bx = cl
		by = bs
		bz = bt
		bA = 3
		goto g
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	m.G0 = B + 16
	if bv == 2 {
		goto c6
	}
	dQ = bv
c7:
	dR = dQ
	goto t
c6:
	dQ = 1
	goto c7
ar:
	m.StepsLeft = b - 1
	jp = Fn4774(m, ad, bk, cm)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		i = cm
		j = bk
		k = Y
		l = g
		n = 11
		goto a
	}
	goto h
as:
	m.StepsLeft = b
	return 1
}
func Fn458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, ct, cu, cv, cw, cx, C, cy, cz, cA, cB, cC, c, d, bk, bl int32
	var bm, cD, cE, cF, cG, cH, cI, cJ, e, cK, cL, bn, aR, bo, cM, cN int32
	var cO, D, ad, ae, cP, bp, bq, cQ, cR, cS, cT, cU, aS, cV, cW, cX int32
	var af, ag, br, cY, cZ, c0, c1, c2, c3, c4, bs, c5, c6, bt, E, c7 int32
	var bu, c8, c9, aT, da, db, dc, dd, bv, de, df, bw, aU, dg, dh, di int32
	var dj, dk, dl, aV, dm, dn, do, bx, dp, ah, dq, ai, dr, ds, by, aW int32
	var bz, dt, du, dv, aj, F, dw, aX, dx, dy, dz, dA, dB, G, dC, dD int32
	var dE, dF, dG, f, H, o, bA, v, dH, dI, dJ, dK, dL, dM, dN, I int32
	var dO, J, dP, dQ, aY, aZ, dR, bB, dS, dT, w, dU, bC, dV, p, K int32
	var dW, dX, dY, bD, dZ, d0, bE, d1, a0, d2, d3, ak, d4, d5, d6, bF int32
	var bG, d7, L, al, am, d8, d9, ea, an, ao, ap, aq, eb, ec, ed, ee int32
	var ef, eg, N, eh, ei, ej, ar, bH, ek, a1, el, x, as, em, at, en int32
	var eo, ep, eq, er, es, et, eu, ev, au, ew, ex, ey, ez, eA, eB, eC int32
	var eD, bI, bJ, eE, eF, bK, eG, eH, eI, eJ, eK, eL, bL, eM, eN, eO int32
	var eP, eQ, bM, eR, bN, O, eS, bO, bP, a2, a3, a4, bQ, eT, av, a5 int32
	var a6, eU, bR, eV, eW, eX, eY, eZ, bS, e0, e1, aw, bT, e2, e3, e4 int32
	var e5, e6, e7, e8, bU, e9, fa, ax, fb, bV, a7, fc, fd, y, fe, bW int32
	var ff, bX, fg, fh, fi, fj, fk, fl, bY, fm, fn, fo, bZ, fp, b0, b1 int32
	var q, u, fq, ay, fr, az, fs, a8, aA, P, Q, aB, ft, fu, fv, fw int32
	var b2, r, fx, fy, b3, a9, b4, fz, fA, fB, R, S, T, fC, fD, b5 int32
	var fE, fF, fG, fH, fI, b6, fJ, fK, aC, b7, fL, fM, fN, fO, fP, fQ int32
	var fR, b8, fS, fT, aD, fU, b9, ba, fV, fW, z, fX, ca, fY, cb, fZ int32
	var f0, f1, f2, f3, f4, cc, f5, f6, f7, cd, f8, ce, cf, aE, f9, bb int32
	var ga, gb, gc, gd, ge, U, gf, gg, gh, gi, gj, g, V, s, cg, A int32
	var gk, gl, gm, gn, gp, gq, gr, W, gs, X, gt, gu, bc, bd, gv, ch int32
	var gw, gx, B, gy, ci, gz, t, Y, gA, gB, gC, cj, gD, gE, ck, gF int32
	var be, gG, gH, aF, gI, gJ, gK, cl, cm, gL, Z, aG, aH, gM, gN, gO int32
	var aI, aJ, aK, aL, gP, gQ, gR, gS, gT, gU, aa, gV, gW, gX, aM, gY int32
	var cn, bf, bg, bh, bi, gZ, ab, aN, aO, aP, g0, co, g1, g2, cp, cq int32
	var cr, cs, g3, g4, bj, g5, g6, g7, h, i, j, k, l, n, g8, g9 int32
	var ha, hb, hc, hd, ac, he, hf, hg int32
	_, _ = dX, gB
	aQ = 0
	ct = m.G1
	if ct == 2 {
		goto o
	}
	c = l0
	d = l1
	bk = l2
	bl = aQ
	bm = aQ
p:
	cD = m.G1
	if cD == 2 {
		goto q
	}
	e = aQ
r:
	cK = m.G1
	if cK == 0 {
		goto s
	}
	D = bk
	ad = bl
	ae = bm
t:
	cP = m.G1
	bp = 0
	if base.B2i32(cP == bp)|base.B2i32(e == bp) != 0 {
		goto u
	}
	ah = ad
v:
	dq = m.G1
	if dq != 0 {
		goto w
	}
	ai = base.B2i32(ah != 2)
x:
	dr = m.G1
	if dr == 0 {
		goto y
	}
	aj = ah
	F = ai
z:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	a1 = aj
B:
	el = m.G1
	if el == 0 {
		a2 = D
		a3 = a1
		a4 = F
		goto C
	}
	x = a1
	as = F
D:
	em = m.G1
	if em != 0 {
		goto E
	}
	at = base.B2i32(x&1 == 0)
F:
	en = m.G1
	if at|en != 0 {
		goto G
	}
	O = x >> 1
H:
	eS = m.G1
	if eS == 0 {
		goto I
	}
	bP = x
J:
	a2 = O
	a3 = bP
	a4 = as
C:
	bQ = 1
	eT = m.G1
	if eT == 0 {
		b1 = a3
		q = a4
		u = a2<<(uint(bQ)%32) | bQ
		goto K
	}
	av = a2
	a5 = a3
	a6 = a4
L:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	b0 = av
N:
	b1 = a5
	q = a6
	u = b0
K:
	fq = m.G1
	if fq != 0 {
		goto O
	}
	ay = base.B2i32(c < 0)
P:
	fr = m.G1
	if fr == 0 {
		goto Q
	}
	az = ay
R:
	fs = m.G1
	if fs == 0 {
		goto S
	}
	P = c
	Q = d
	aB = az
T:
	ft = m.G1
	if ft|Q == 0 {
		r = P >> 1
		goto U
	}
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	b2 = P
W:
	r = b2
U:
	fx = m.G1
	if fx == 0 {
		goto X
	}
	R = Q
	S = aB
	T = q
Y:
	fC = m.G1
	if fC|T != 0 {
		goto Z
	}
	cf = 1
	aE = r<<(uint(cf)%32) | cf
aa:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
	cn = aE
ac:
	bf = cn
	bg = R
	bh = S
	bi = T
h:
	gZ = m.G1
	if gZ == 0 {
		goto ad
	}
	ab = bf
	aN = bg
	aO = bh
	aP = bi
i:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	g2 = m.G1
	if g2 == 0 {
		goto ag
	}
	cp = ab
	cq = aN
	cr = aO
	cs = aP
ah:
	g3 = m.G1
	if g3 == 0 {
		goto ai
	}
	bj = cp
aj:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
al:
	g7 = m.G1
	if g7 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 20
	cx = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	cz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = cy
	d = cC
	bk = cz
	bl = cA
	bm = cB
	goto p
a:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = n
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = h
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = l
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 20
	m.StepsLeft = b
	return 0
q:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	e = cJ
	goto r
s:
	cL = m.G0
	bn = 16
	aR = cL - bn
	m.G0 = aR
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bo
	cM = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+8)))
	m.G0 = aR + bn
	cO = *(*int32)(unsafe.Add(a, _consts[15]))
	D = 0
	ad = cN
	ae = cO
	goto t
u:
	bq = 0
	cQ = m.G1
	if cQ == 2 {
		goto an
	}
	af = ad
	ag = ae
	br = bq
ao:
	cY = m.G1
	if cY == 2 {
		goto ap
	}
	bs = bq
aq:
	c5 = m.G1
	if c5 == 0 {
		goto ar
	}
	E = br
as:
	c7 = m.G1
	bu = 0
	if base.B2i32(c7 == bu)|base.B2i32(bs == bu) != 0 {
		goto at
	}
	aT = af
au:
	da = m.G1
	if da == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dp = m.G1
	if dp == 1 {
		h = c
		i = d
		j = D
		k = ad
		l = ae
		n = 0
		goto a
	}
	ah = bx
	goto v
an:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aS)))
	cW = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	af = cV
	ag = cW
	br = cX
	goto ao
aw:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = af
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = E
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	bx = 0
	goto j
ap:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bs = c4
	goto aq
ar:
	c6 = m.G0
	bt = c6 - 16
	m.G0 = bt
	E = bt
	goto as
at:
	m.StepsLeft = b - 1
	c8 = Fn4020(m, af, 18088272)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aw
	}
	aT = c8
	goto au
av:
	if ag == 3249 {
		goto ax
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	bv = *(*int32)(unsafe.Add(a, uint32(dd+48)))
	if bv == 0 {
		aU = 2
		goto k
	}
	m.StepsLeft = b - 1
	de = Fn7973(m, bv, ag, E+12)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if de != 0 {
		goto ay
	}
	bw = 2
az:
	aU = bw
k:
	m.G0 = E + 16
	bx = aU
	goto j
ax:
	db = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+52)))
	aU = dc
	goto k
ay:
	bw = df
	goto az
w:
	ai = ae
	goto x
y:
	if ai != 0 {
		x = ah
		as = ai
		goto D
	}
	ds = m.G0
	by = 16
	aW = ds - by
	m.G0 = aW
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bz
	dt = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+8)))
	m.G0 = aW + by
	dv = *(*int32)(unsafe.Add(a, _consts[15]))
	aj = du
	F = dv
	goto z
A:
	aX = 0
	dx = m.G1
	if dx == 2 {
		goto aA
	}
	f = aj
	H = F
	o = 1
	bA = aX
	v = aX
aB:
	dH = m.G1
	if dH == 2 {
		goto aC
	}
	I = aX
aD:
	dO = m.G1
	if dO != 0 {
		goto aE
	}
	J = base.B2i32(f == 0)
aF:
	dP = m.G1
	if dP == 0 {
		goto aG
	}
	aZ = J
aH:
	dR = m.G1
	bB = 0
	if base.B2i32(dR == bB)|base.B2i32(I == bB) != 0 {
		goto aI
	}
	w = aZ
aJ:
	dU = m.G1
	if dU == 0 {
		goto aK
	}
	p = f
	K = v
aL:
	dW = m.G1
	if dW|K == 0 {
		goto aM
	}
	dY = m.G1
	if p != 0 {
		goto aN
	}
	bD = 1
aO:
	if bD != 0 {
		goto aP
	}
	ak = p
aQ:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(I == 2) != 0 {
		goto aR
	}
	bF = ak
aS:
	bG = bF
aT:
	d7 = m.G1
	if d7 == 0 {
		goto aU
	}
	L = bG
	al = w
	am = K
f:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(I == 3) != 0 {
		goto aV
	}
aW:
	ea = m.G1
	if ea == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bH = 1
	ek = m.G1
	if ek == bH {
		h = c
		i = d
		j = D
		k = aj
		l = F
		n = bH
		goto a
	}
	a1 = ar
	goto B
aA:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 20
	dB = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	dD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = dC
	H = dG
	o = dD
	bA = dE
	v = dF
	goto aB
c:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aq
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ap
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 20
	ar = 0
	goto b
aC:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	I = dN
	goto aD
aE:
	J = bA
	goto aF
aG:
	if J != 0 {
		L = f
		al = J
		am = v
		goto f
	}
	if f&3 != 0 {
		L = f
		al = J
		am = v
		goto f
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aY = dQ & 8
	if aY != 0 {
		L = f
		al = aY
		am = v
		goto f
	}
	aZ = aY
	goto aH
aI:
	m.StepsLeft = b - 1
	dS = Fn4020(m, f, 18088272)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		an = f
		ao = aZ
		ap = v
		aq = 0
		goto c
	}
	w = dS
	goto aJ
aK:
	bC = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if H != 3249 {
		dV = *(*int32)(unsafe.Add(a, uint32(bC+48)))
		p = dV
		K = base.B2i32(o != 2)
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bC+52))) = o
	ar = o
	goto b
aM:
	if p == 0 {
		bG = p
		goto aT
	}
	m.StepsLeft = b - 1
	dX = Fn7976(m, p, H)
	a = m.M
	b = m.StepsLeft
	ar = o
	goto b
aN:
	bD = dY
	goto aO
aP:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(I == 1) != 0 {
		goto aY
	}
	a0 = p
aZ:
	d2 = m.G1
	if d2 == 0 {
		goto a0
	}
a1:
	ak = a0
	goto aQ
aY:
	m.StepsLeft = b - 1
	d0 = Fn7968(m, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d1 = m.G1
	if d1 == bE {
		an = p
		ao = w
		ap = K
		aq = bE
		goto c
	}
	a0 = d0
	goto aZ
a0:
	d3 = *(*int32)(unsafe.Add(a, uint32(w+24)))
	*(*int32)(unsafe.Add(a, uint32(d3+48))) = a0
	goto a1
aR:
	m.StepsLeft = b - 1
	d5 = Fn7974(m, ak, H, o)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		an = ak
		ao = w
		ap = K
		aq = 2
		goto c
	}
	bF = d5
	goto aS
aU:
	ar = o
	goto b
aV:
	m.StepsLeft = b - 1
	Fn4101(m, L)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		an = L
		ao = al
		ap = am
		aq = 3
		goto c
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	at = D
	goto F
G:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 2) != 0 {
		goto a2
	}
	bN = at
a3:
	O = bN
	goto H
a2:
	ep = m.G1
	if ep == 2 {
		goto a4
	}
	au = x
a5:
	ew = m.G1
	ex = m.G1
	if ex == 2 {
		goto a6
	}
	bI = 0
a7:
	if base.B2i32(ew == 0)|base.B2i32(bI == 0) != 0 {
		goto a8
	}
	bK = au
a9:
	eG = m.G1
	if eG == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eR = m.G1
	if eR == 1 {
		h = c
		i = d
		j = at
		k = x
		l = as
		n = 2
		goto a
	}
	bN = bM
	goto a3
a4:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	au = ev
	goto a5
bb:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bJ
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + bL
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = au
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + bL
	bM = 0
	goto l
a6:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bI = eD
	goto a7
a8:
	bJ = 0
	m.StepsLeft = b - 1
	eE = Fn5925(m, au, bJ)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto bb
	}
	bK = eE
	goto a9
ba:
	bM = bK
	goto l
I:
	bO = base.B2i32(1073741823 < uint32(O))
	if 1073741823 < uint32(O) {
		av = O
		a5 = bO
		a6 = as
		goto L
	}
	bP = bO
	goto J
M:
	bR = 0
	eV = m.G1
	if eV == 2 {
		goto bc
	}
	aw = av
	bT = bR
bd:
	e2 = m.G1
	if e2 == 2 {
		goto be
	}
	bU = bR
bf:
	e9 = m.G1
	if e9 == 0 {
		goto bg
	}
	ax = bT
bh:
	fb = m.G1
	bV = 0
	if base.B2i32(fb == bV)|base.B2i32(bU == bV) != 0 {
		goto bi
	}
	y = ax
bj:
	fe = m.G1
	if fe == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fp = m.G1
	if fp == 1 {
		h = c
		i = d
		j = av
		k = a5
		l = a6
		n = 3
		goto a
	}
	b0 = bZ
	goto N
bc:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 8
	eZ = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	aw = e0
	bT = e1
	goto bd
bl:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aw
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = ax
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 8
	bZ = 0
	goto m
be:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bU = e8
	goto bf
bg:
	fa = *(*int32)(unsafe.Add(a, _consts[16]))
	ax = fa
	goto bh
bi:
	a7 = 1
	m.StepsLeft = b - 1
	fc = Fn3251(m, ax, a7, a7)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == a7 {
		goto bl
	}
	y = fc
	goto bj
bk:
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if bW&16384 != 0 {
		goto bm
	}
	ff = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = aw
	bX = 1
bn:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = bX
	bZ = y
	goto m
bm:
	*(*int32)(unsafe.Add(a, uint32(y))) = bW&-16744449 | 32768
	bX = aw
	goto bn
O:
	ay = b1
	goto P
Q:
	if ay != 0 {
		ab = c
		aN = d
		aO = ay
		aP = q
		goto i
	}
	az = base.B2i32(c == 0)
	goto R
S:
	if az != 0 {
		bf = c
		bg = d
		bh = az
		bi = q
		goto h
	}
	a8 = base.B2i32(c != 1)
	if c != 1 {
		ab = c
		aN = d
		aO = a8
		aP = q
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA == 2 {
		bf = aA
		bg = d
		bh = a8
		bi = q
		goto h
	}
	P = aA
	Q = base.B2i32(aA&1 == 0)
	aB = a8
	goto T
V:
	m.StepsLeft = b - 1
	fv = Fn5900(m, P)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		h = P
		i = Q
		j = u
		k = aB
		l = q
		n = 4
		goto a
	}
	b2 = fv
	goto W
X:
	if r < 0 {
		cp = r
		cq = Q
		cr = aB
		cs = q
		goto ah
	}
	fy = m.G0
	b3 = 16
	a9 = fy - b3
	m.G0 = a9
	b4 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = b4
	fz = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz+8)))
	m.G0 = a9 + b3
	fB = *(*int32)(unsafe.Add(a, _consts[15]))
	R = fB
	S = fA
	T = base.B2i32(1073741823 < uint32(r))
	goto Y
Z:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 5) != 0 {
		goto bo
	}
	ce = r
bp:
	aE = ce
	goto aa
bo:
	b5 = 0
	fE = m.G1
	if fE == 2 {
		goto bq
	}
	aC = r
	b7 = b5
br:
	fL = m.G1
	if fL == 2 {
		goto bs
	}
	b8 = b5
bt:
	fS = m.G1
	if fS == 0 {
		goto bu
	}
	aD = b7
bv:
	fU = m.G1
	b9 = 0
	if base.B2i32(fU == b9)|base.B2i32(b8 == b9) != 0 {
		goto bw
	}
	z = aD
bx:
	fX = m.G1
	if fX == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f8 = m.G1
	if f8 == 1 {
		h = r
		i = R
		j = u
		k = S
		l = T
		n = 5
		goto a
	}
	ce = cd
	goto bp
bq:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 8
	fI = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	fK = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	aC = fJ
	b7 = fK
	goto br
bz:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aC
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = aD
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 8
	cd = 0
	goto n
bs:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	b8 = fR
	goto bt
bu:
	fT = *(*int32)(unsafe.Add(a, _consts[16]))
	aD = fT
	goto bv
bw:
	ba = 1
	m.StepsLeft = b - 1
	fV = Fn3251(m, aD, ba, ba)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == ba {
		goto bz
	}
	z = fV
	goto bx
by:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if ca&16384 != 0 {
		goto bA
	}
	fY = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = aC
	cb = 1
bB:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = cb
	cd = z
	goto n
bA:
	*(*int32)(unsafe.Add(a, uint32(z))) = ca&-16744449 | 32768
	cb = aC
	goto bB
ab:
	bb = 0
	ga = m.G1
	if ga == 2 {
		goto bC
	}
	g = S
	V = R
	s = aE
	cg = bb
	A = bb
bD:
	gk = m.G1
	if gk == 2 {
		goto bE
	}
	W = bb
bF:
	gs = m.G1
	if gs != 0 {
		goto bG
	}
	X = base.B2i32(g == 0)
bH:
	gt = m.G1
	if gt == 0 {
		goto bI
	}
	bd = X
bJ:
	gv = m.G1
	ch = 0
	if base.B2i32(gv == ch)|base.B2i32(W == ch) != 0 {
		goto bK
	}
	B = bd
bL:
	gy = m.G1
	if gy == 0 {
		goto bM
	}
	t = g
	Y = A
bN:
	gA = m.G1
	if gA|Y == 0 {
		goto bO
	}
	gC = m.G1
	if t != 0 {
		goto bP
	}
	cj = 1
bQ:
	if cj != 0 {
		goto bR
	}
	aF = t
bS:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(W == 2) != 0 {
		goto bT
	}
	cl = aF
bU:
	cm = cl
bV:
	gL = m.G1
	if gL == 0 {
		goto bW
	}
	Z = cm
	aG = B
	aH = Y
g:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(W == 3) != 0 {
		goto bX
	}
bY:
	gO = m.G1
	if gO == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gY = m.G1
	if gY == 1 {
		h = aE
		i = R
		j = u
		k = S
		l = T
		n = 6
		goto a
	}
	cn = aM
	goto ac
bC:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 20
	ge = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(U)))
	gg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = gf
	V = gj
	s = gg
	cg = gh
	A = gi
	goto bD
e:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = aL
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = aK
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 20
	aM = 0
	goto d
bE:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	W = gr
	goto bF
bG:
	X = cg
	goto bH
bI:
	if X != 0 {
		Z = g
		aG = X
		aH = A
		goto g
	}
	if g&3 != 0 {
		Z = g
		aG = X
		aH = A
		goto g
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bc = gu & 8
	if bc != 0 {
		Z = g
		aG = bc
		aH = A
		goto g
	}
	bd = bc
	goto bJ
bK:
	m.StepsLeft = b - 1
	gw = Fn4020(m, g, 18088272)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		aI = g
		aJ = bd
		aK = A
		aL = 0
		goto e
	}
	B = gw
	goto bL
bM:
	ci = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if V != 3249 {
		gz = *(*int32)(unsafe.Add(a, uint32(ci+48)))
		t = gz
		Y = base.B2i32(s != 2)
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ci+52))) = s
	aM = s
	goto d
bO:
	if t == 0 {
		cm = t
		goto bV
	}
	m.StepsLeft = b - 1
	gB = Fn7976(m, t, V)
	a = m.M
	b = m.StepsLeft
	aM = s
	goto d
bP:
	cj = gC
	goto bQ
bR:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(W == 1) != 0 {
		goto b0
	}
	be = t
b1:
	gG = m.G1
	if gG == 0 {
		goto b2
	}
b3:
	aF = be
	goto bS
b0:
	m.StepsLeft = b - 1
	gE = Fn7968(m, 0)
	a = m.M
	b = m.StepsLeft
	ck = 1
	gF = m.G1
	if gF == ck {
		aI = t
		aJ = B
		aK = Y
		aL = ck
		goto e
	}
	be = gE
	goto b1
b2:
	gH = *(*int32)(unsafe.Add(a, uint32(B+24)))
	*(*int32)(unsafe.Add(a, uint32(gH+48))) = be
	goto b3
bT:
	m.StepsLeft = b - 1
	gJ = Fn7974(m, aF, V, s)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		aI = aF
		aJ = B
		aK = Y
		aL = 2
		goto e
	}
	cl = gJ
	goto bU
bW:
	aM = s
	goto d
bX:
	m.StepsLeft = b - 1
	Fn4101(m, Z)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		aI = Z
		aJ = aG
		aK = aH
		aL = 3
		goto e
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b
	return u
ae:
	co = 1
	m.StepsLeft = b - 1
	Fn8600(m, ab, 0, co)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == co {
		h = ab
		i = aN
		j = u
		k = aO
		l = aP
		n = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	g4 = *(*int32)(unsafe.Add(a, _consts[3]))
	bj = g4
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3992(m, bj, 16865210, 0)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		h = bj
		i = cq
		j = u
		k = cr
		l = cs
		n = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn487(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a5, a6, a7, a8, a9, l, ba, bb, bc, bd, be, bf, J, aC, K int32
	var n, ad, aD, bg, bh, bi, bj, bk, bl, bm, o, bn, bo, ae, c, h int32
	var bp, aE, aF, aG, bq, br, af, bs, bt, aH, bu, L, e, bv, u, bw int32
	var bx, by, bz, bA, v, bB, bC, bD, bE, bF, p, aI, ag, aJ, q, bG int32
	var bH, bI, bJ, bK, bL, bM, w, bN, bO, aK, aL, N, i, bP, aM, bQ int32
	var bR, f, bS, r, bT, bU, aN, aO, ah, x, y, bV, O, ai, aj, bW int32
	var aP, bX, bY, aQ, bZ, b0, ak, b1, aR, b2, al, aS, aT, b3, b4, b5 int32
	var P, Q, R, b6, b7, b8, S, T, U, V, W, b9, ca, cb, cc, cd int32
	var ce, z, cf, cg, ch, aU, aV, ci, g, cj, A, ck, cl, aW, aX, am int32
	var X, j, cm, Y, an, ao, cn, co, cp, aY, cq, aZ, cr, d, cs, a0 int32
	var s, ct, B, ap, a1, aq, a2, a3, ar, Z, C, aa, ab, a4, cu, as int32
	var at, au, av, aw, cv, cw, cx, ax, cy, ay, ac, az, aA, aB, cz, cA int32
	var cB, D, E, F, G, H, I, cC, cD, cE, cF, cG, cH, t, cI, cJ int32
	var cK int32
	var cL int64
	k = 0
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	J = l0
	aC = k
	K = k
	n = k
	ad = k
	aD = k
j:
	bg = m.G1
	if bg == 2 {
		goto k
	}
	o = k
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	c = aC
	h = aD
n:
	bp = m.G1
	aE = 0
	if base.B2i32(bp == aE)|base.B2i32(o == aE) != 0 {
		goto o
	}
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	L = J
	e = ad
r:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	g = K
t:
	cj = m.G1
	if cj != 0 {
		goto u
	}
	A = g & 3
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	am = A
	X = n
	j = h
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	ao = am
z:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
B:
	cp = m.G1
	if cp == 0 {
		goto C
	}
	aY = ao
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	as = aY
	at = g
	au = X
	av = e
	aw = j
F:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	ax = as
H:
	cy = m.G1
	if cy == 0 {
		goto I
	}
	ay = ax
	ac = at
	az = au
	aA = av
	aB = aw
e:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(o == 4) != 0 {
		goto J
	}
K:
	cB = m.G1
	if cB == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 24
	a9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	J = ba
	aC = bb
	K = bf
	n = bc
	ad = bd
	aD = be
	goto j
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = I
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = H
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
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
	o = bm
	goto l
m:
	bo = m.G0
	ae = bo - 32
	m.G0 = ae
	c = ae
	h = ae + 24
	goto n
o:
	aF = 0
	aG = 1
	m.StepsLeft = b - 1
	Fn520(m, h, J, aF, aG)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == aG {
		D = J
		E = K
		F = n
		G = ad
		H = h
		I = aF
		goto a
	}
	goto p
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aH = 9
	bu = base.I32_div_u_s(bt*aH+8, aH)
	L = bu
	e = af
	goto r
s:
	u = 0
	bw = m.G1
	if bw == 2 {
		goto M
	}
	p = L
	aI = u
	ag = u
	aJ = u
	q = u
N:
	bG = m.G1
	if bG == 2 {
		goto O
	}
	w = u
P:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
	N = aI
	i = aJ
R:
	bP = m.G1
	aM = 0
	if base.B2i32(bP == aM)|base.B2i32(w == aM) != 0 {
		goto S
	}
	f = ag
T:
	bS = m.G1
	if bS != 0 {
		goto U
	}
	r = base.B2i32(f == 0)
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
	ah = r
	x = i
	y = q
X:
	bV = m.G1
	if bV == 0 {
		goto Y
	}
	aj = ah
Z:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(w == 1) != 0 {
		goto aa
	}
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	aQ = aj
ad:
	bZ = m.G1
	b0 = m.G1
	if b0 != 0 {
		goto ae
	}
	ak = f + 20
	if y&1 != 0 {
		goto af
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	aR = b1
ag:
	*(*int32)(unsafe.Add(a, uint32(aR))) = p
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	al = ak
	aS = b2 & 8
ah:
	if aS != 0 {
		goto ai
	}
	aT = 1
aj:
	if aT != 0 {
		goto ak
	}
al:
	b5 = m.G1
	if b5 == 0 {
		goto am
	}
	P = al
	Q = x
	R = y
c:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(w == 3) != 0 {
		goto an
	}
ao:
	b8 = m.G1
	if b8 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = 1
	ci = m.G1
	if ci == aV {
		D = L
		E = K
		F = n
		G = e
		H = h
		I = aV
		goto a
	}
	g = aU
	goto t
M:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	p = bB
	aI = bC
	ag = bF
	aJ = bD
	q = bE
	goto N
b:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = W
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = V
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	aU = 0
	goto f
O:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	w = bM
	goto P
Q:
	bO = *(*int32)(unsafe.Add(a, _consts[17]))
	aK = 1
	if uint32(p) <= uint32(aK) {
		goto aq
	}
	aL = p
ar:
	N = bO
	i = aL<<2 + 16
	goto R
aq:
	aL = aK
	goto ar
S:
	m.StepsLeft = b - 1
	bQ = Fn4472(m, N, i, 17211728)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		S = N
		T = ag
		U = i
		V = q
		W = 0
		goto b
	}
	f = bQ
	goto T
U:
	r = N
	goto V
W:
	if r != 0 {
		P = r
		Q = i
		R = q
		goto c
	}
	if f&3 != 0 {
		P = r
		Q = i
		R = q
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if bU&31 != 12 {
		P = r
		Q = i
		R = q
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = aN & -2
	ah = aO
	x = aO
	y = aN
	goto X
Y:
	O = ah
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 17211728 {
		aQ = O
		goto ad
	}
	ai = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if ai != 0 {
		O = ai
		goto as
	}
	aj = ai
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4018(m, x, 17211728)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bX = m.G1
	if bX == aP {
		S = aj
		T = f
		U = x
		V = y
		W = aP
		goto b
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	al = aQ
	aS = p
	goto ah
af:
	aR = ak
	goto ag
ai:
	aT = bZ
	goto aj
ak:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(w == 2) != 0 {
		goto at
	}
au:
	goto al
at:
	m.StepsLeft = b - 1
	Fn8430(m, f)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		S = al
		T = f
		U = x
		V = y
		W = 2
		goto b
	}
	goto au
am:
	aU = f
	goto f
an:
	m.StepsLeft = b - 1
	Fn4019(m, f, 16852003)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		S = P
		T = f
		U = Q
		V = R
		W = 3
		goto b
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	A = L
	goto v
w:
	if A != 0 {
		ay = A
		ac = g
		az = n
		aA = e
		aB = h
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if cl&31 != 12 {
		ay = A
		ac = g
		az = n
		aA = e
		aB = h
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aX = aW & -2
	am = aX
	X = aW
	j = aX
	goto x
y:
	Y = am
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 17211728 {
		aY = Y
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if an != 0 {
		Y = an
		goto av
	}
	ao = an
	goto z
A:
	m.StepsLeft = b - 1
	Fn4018(m, j, 17211728)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		D = ao
		E = g
		F = X
		G = e
		H = j
		I = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aZ = g + 20
	if X&1 == 0 {
		goto aw
	}
	d = aZ
ax:
	cs = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cs)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	switch s {
	case 0:
		goto ay
	case 1:
		goto g
	case 2:
		goto az
	case 3:
		goto h
	default:
	}
	switch s - 65533 {
	case 0:
		goto h
	default:
	case 2:
		goto g
	}
az:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ct
	if 0 < base.I32_extend16_s(s) {
		goto aA
	}
	B = -2
aB:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(B)
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(a1) < uint32(ap) {
		goto aC
	}
	aq = ap
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	a2 = aq << 2
	if a2 != 0 {
		goto aE
	}
aF:
	ar = B >> 15
	Z = B
	C = ar ^ B - ar
	aa = ar
	ab = ap
d:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(C)
	a4 = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a4
	cu = *(*int32)(unsafe.Add(a, uint32(a4)))
	cL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = cL
	as = cu
	at = Z
	au = C
	av = aa
	aw = ab
	goto F
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d = cr
	goto ax
g:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	Z = s
	C = 1
	aa = e
	ab = j
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	Z = s
	C = 3
	aa = e
	ab = j
	goto d
ay:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	Z = s
	C = a0
	aa = e
	ab = j
	goto d
aA:
	B = 2
	goto aB
aC:
	aq = a1
	goto aD
aE:
	a3 = 16
	base.MemoryCopy(m, d+a3, e+a3, a2)
	goto aF
G:
	m.StepsLeft = b - 1
	cw = Fn517(m, c)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		D = as
		E = at
		F = au
		G = av
		H = aw
		I = 3
		goto a
	}
	ax = cw
	goto H
I:
	m.G0 = c + 32
	m.StepsLeft = b
	return ax
J:
	m.StepsLeft = b - 1
	Fn4019(m, ac, 16852003)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		D = ay
		E = ac
		F = az
		G = aA
		H = aB
		I = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bp, bq, br, bs, bt, c, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, d, o, g, h, p, t, i, L, aG, aH, aI, bF, bG, bH int32
	var bI, bJ, bK, bL, u, bM, bN, aJ, ap, aK, bO, bP, bQ, N, O, v int32
	var bR, aL, aM, bS, bT, bU, bV, bW, aq, bX, bY, bZ, P, Q, aN, b0 int32
	var b1, b2, b3, b4, b5, b6, aO, b7, b8, aP, w, b9, aQ, ca, cb, ar int32
	var cc, cd, ce, cf, aR, cg, ch, aS, as, ci, cj, ck, cl, cm, cn, at int32
	var co, cp, cq, aT, cr, R, cs, S, ct, cu, aU, au, aV, cv, cw, cx int32
	var T, x, cy, av, cz, cA, cB, cC, cD, y, cE, cF, cG, cH, cI, f int32
	var z, j, aW, q, cJ, cK, cL, cM, cN, cO, cP, A, cQ, B, cR, cS int32
	var aw, ax, cT, aX, cU, cV, r, cW, aY, cX, k, C, cY, cZ, c0, aZ int32
	var c1, c2, a0, c3, ay, c4, c5, U, c6, c7, c8, a1, a2, c9, D, V int32
	var W, da, db, dc, X, Y, Z, aa, dd, de, df, dg, dh, di, E, dj int32
	var dk, dl, ab, a3, dm, az, dn, n, ac, do, a4, a5, aA, dp, dq, dr int32
	var ds, dt, du, dv, dw, ad, dx, dy, dz, dA, dB, dC, dD, dE, a6, a7 int32
	var dF, dG, a8, dH, dI, dJ, dK, dL, dM, a9, dN, dO, dP, dQ, dR, ba int32
	var dS, bb, aB, aC, ae, dT, aD, bc, bd, dU, dV, F, be, bf, af, bg int32
	var G, s, dW, dX, l, ag, ah, dY, dZ, H, I, J, d0, bh, aE, bi int32
	var bj, bk, bl, aF, d1, bm, d2, d3, bn, d4, bo, ai, aj, ak, al, am int32
	var an, ao, d5, d6, d7, d8, d9, ea, e, eb, ec, ed int32
	_ = cZ
	K = 0
	bp = m.G1
	if bp == 2 {
		goto k
	}
	d = l0
	o = l1
	g = l2
	h = l3
	p = l4
	t = l5
	i = l6
	L = l7
	aG = K
	aH = K
	aI = K
l:
	bF = m.G1
	if bF == 2 {
		goto m
	}
	u = K
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	N = aG
	O = aH
	v = aI
p:
	bR = m.G1
	aL = 0
	if base.B2i32(bR == aL)|base.B2i32(u == aL) != 0 {
		goto q
	}
	R = N
r:
	cs = m.G1
	if cs != 0 {
		goto s
	}
	S = base.B2i32(R != 2)
t:
	ct = m.G1
	if ct == 0 {
		goto u
	}
	T = R
	x = S
v:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
	az = T
x:
	dn = m.G1
	if dn == 0 {
		aB = az
		aC = x
		ae = v
		goto f
	}
	n = az
	ac = x
y:
	do = m.G1
	if do == 0 {
		goto z
	}
	aA = v
A:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(u == 2) != 0 {
		goto B
	}
	bb = aA
C:
	aB = n
	aC = ac
	ae = bb
f:
	dT = m.G1
	if dT == 0 {
		goto D
	}
	aE = d
	bi = h
	bj = i
	bk = aB
	bl = aC
	aF = ae
E:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(u == 3) != 0 {
		goto F
	}
	bn = aE
G:
	d4 = m.G1
	if d4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 44
	bt = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = bu
	o = bE
	g = bv
	h = bw
	p = bx
	t = by
	i = bz
	L = bA
	aG = bB
	aH = bC
	aI = bD
	goto l
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ao
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = an
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 44
	m.StepsLeft = b
	return 0
m:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	u = bL
	goto n
o:
	bN = m.G0
	aJ = 16
	ap = bN - aJ
	m.G0 = ap
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aK
	bO = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	m.G0 = ap + aJ
	bQ = *(*int32)(unsafe.Add(a, _consts[15]))
	N = bP
	O = bQ
	v = 0
	goto p
q:
	aM = 0
	bS = m.G1
	if bS == 2 {
		goto I
	}
	P = N
	Q = O
	aN = aM
J:
	b0 = m.G1
	if b0 == 2 {
		goto K
	}
	aO = aM
L:
	b7 = m.G1
	if b7 == 0 {
		goto M
	}
	w = aN
N:
	b9 = m.G1
	aQ = 0
	if base.B2i32(b9 == aQ)|base.B2i32(aO == aQ) != 0 {
		goto O
	}
	ar = P
P:
	cc = m.G1
	if cc == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cr = m.G1
	if cr == 1 {
		ai = d
		aj = h
		ak = i
		al = N
		am = O
		an = v
		ao = 0
		goto a
	}
	R = aT
	goto r
I:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	bY = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	P = bX
	Q = bY
	aN = bZ
	goto J
R:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(at))) = P
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = w
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 12
	aT = 0
	goto g
K:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aO = b6
	goto L
M:
	b8 = m.G0
	aP = b8 - 16
	m.G0 = aP
	w = aP
	goto N
O:
	m.StepsLeft = b - 1
	ca = Fn4020(m, P, 18088272)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto R
	}
	ar = ca
	goto P
Q:
	if Q == 3249 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ar+24)))
	aR = *(*int32)(unsafe.Add(a, uint32(cf+48)))
	if aR == 0 {
		as = 2
		goto h
	}
	m.StepsLeft = b - 1
	cg = Fn7973(m, aR, Q, w+12)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cg != 0 {
		goto T
	}
	aS = 2
U:
	as = aS
h:
	m.G0 = w + 16
	aT = as
	goto g
S:
	cd = *(*int32)(unsafe.Add(a, uint32(ar+24)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+52)))
	as = ce
	goto h
T:
	aS = ch
	goto U
s:
	S = O
	goto t
u:
	if S != 0 {
		n = R
		ac = S
		goto y
	}
	cu = m.G0
	aU = 16
	au = cu - aU
	m.G0 = au
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aV
	cv = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	m.G0 = au + aU
	cx = *(*int32)(unsafe.Add(a, _consts[15]))
	T = cw
	x = cx
	goto v
w:
	av = 0
	cz = m.G1
	if cz == 2 {
		goto V
	}
	f = T
	z = x
	j = 1
	aW = av
	q = av
W:
	cJ = m.G1
	if cJ == 2 {
		goto X
	}
	A = av
Y:
	cQ = m.G1
	if cQ != 0 {
		goto Z
	}
	B = base.B2i32(f == 0)
aa:
	cR = m.G1
	if cR == 0 {
		goto ab
	}
	ax = B
ac:
	cT = m.G1
	aX = 0
	if base.B2i32(cT == aX)|base.B2i32(A == aX) != 0 {
		goto ad
	}
	r = ax
ae:
	cW = m.G1
	if cW == 0 {
		goto af
	}
	k = f
	C = q
ag:
	cY = m.G1
	if cY|C == 0 {
		goto ah
	}
	c0 = m.G1
	if k != 0 {
		goto ai
	}
	aZ = 1
aj:
	if aZ != 0 {
		goto ak
	}
	U = k
al:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(A == 2) != 0 {
		goto am
	}
	a1 = U
an:
	a2 = a1
ao:
	c9 = m.G1
	if c9 == 0 {
		goto ap
	}
	D = a2
	V = r
	W = C
e:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(A == 3) != 0 {
		goto aq
	}
ar:
	dc = m.G1
	if dc == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a3 = 1
	dm = m.G1
	if dm == a3 {
		ai = d
		aj = h
		ak = i
		al = T
		am = x
		an = v
		ao = a3
		goto a
	}
	az = ab
	goto x
V:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 20
	cD = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	cF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = cE
	z = cI
	j = cF
	aW = cG
	q = cH
	goto W
c:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aa
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = Z
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	ab = 0
	goto b
X:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	A = cP
	goto Y
Z:
	B = aW
	goto aa
ab:
	if B != 0 {
		D = f
		V = B
		W = q
		goto e
	}
	if f&3 != 0 {
		D = f
		V = B
		W = q
		goto e
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aw = cS & 8
	if aw != 0 {
		D = f
		V = aw
		W = q
		goto e
	}
	ax = aw
	goto ac
ad:
	m.StepsLeft = b - 1
	cU = Fn4020(m, f, 18088272)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		X = f
		Y = ax
		Z = q
		aa = 0
		goto c
	}
	r = cU
	goto ae
af:
	aY = *(*int32)(unsafe.Add(a, uint32(r+24)))
	if z != 3249 {
		cX = *(*int32)(unsafe.Add(a, uint32(aY+48)))
		k = cX
		C = base.B2i32(j != 2)
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aY+52))) = j
	ab = j
	goto b
ah:
	if k == 0 {
		a2 = k
		goto ao
	}
	m.StepsLeft = b - 1
	cZ = Fn7976(m, k, z)
	a = m.M
	b = m.StepsLeft
	ab = j
	goto b
ai:
	aZ = c0
	goto aj
ak:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(A == 1) != 0 {
		goto at
	}
	ay = k
au:
	c4 = m.G1
	if c4 == 0 {
		goto av
	}
aw:
	U = ay
	goto al
at:
	m.StepsLeft = b - 1
	c2 = Fn7968(m, 0)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c3 = m.G1
	if c3 == a0 {
		X = k
		Y = r
		Z = C
		aa = a0
		goto c
	}
	ay = c2
	goto au
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(r+24)))
	*(*int32)(unsafe.Add(a, uint32(c5+48))) = ay
	goto aw
am:
	m.StepsLeft = b - 1
	c7 = Fn7974(m, U, z, j)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		X = U
		Y = r
		Z = C
		aa = 2
		goto c
	}
	a1 = c7
	goto an
ap:
	ab = j
	goto b
aq:
	m.StepsLeft = b - 1
	Fn4101(m, D)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		X = D
		Y = V
		Z = W
		aa = 3
		goto c
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a4 = 0
	a5 = base.B2i32(n&1 == a4)
	if a5 != a4 {
		aA = a5
		goto A
	}
	aB = n
	aC = ac
	ae = n >> 1
	goto f
B:
	dq = m.G1
	if dq == 2 {
		goto ax
	}
	ad = n
ay:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto az
	}
	a6 = 0
aA:
	if base.B2i32(dx == 0)|base.B2i32(a6 == 0) != 0 {
		goto aB
	}
	a8 = ad
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dS = m.G1
	if dS == 1 {
		ai = d
		aj = h
		ak = i
		al = n
		am = ac
		an = aA
		ao = 2
		goto a
	}
	bb = ba
	goto C
ax:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ad = dw
	goto ay
aE:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = a7
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	a9 = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + a9
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = ad
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + a9
	ba = 0
	goto i
az:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a6 = dE
	goto aA
aB:
	a7 = 0
	m.StepsLeft = b - 1
	dF = Fn5925(m, ad, a7)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aE
	}
	a8 = dF
	goto aC
aD:
	ba = a8
	goto i
D:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(L))) = aD
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	bc = base.I32_div_u_s(ae+8, int32(9))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	F = dU - dV
	be = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = F + be
	if uint32(bf) < uint32(bd) {
		goto aF
	}
	af = bf
aG:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	G = bg - 1
	if uint32(G) < uint32(af) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
	H = h
	I = i
	J = af
d:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d0
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bh
	aE = bh
	bi = H
	bj = I
	bk = G
	bl = J
	aF = F
	goto E
aF:
	af = bd
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(dW) <= uint32(s) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
j:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(l) <= uint32(F+ag) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	H = ag
	I = l
	J = s
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if uint32(bc) < uint32(G) {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G<<2+d)+16))
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	goto j
aJ:
	if !(uint32(F+1) <= uint32(l)) {
		*(*int32)(unsafe.Add(a, uint32(p))) = -1
		H = ag
		I = l
		J = s
		goto d
	}
	ah = l + (F ^ -1)
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if uint32(bc) < uint32(l-1) {
		H = ah
		I = l
		J = s
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ah<<2+o)+16))
	*(*int32)(unsafe.Add(a, uint32(L))) = dY
	H = ah
	I = l
	J = s
	goto d
F:
	bm = 1
	m.StepsLeft = b - 1
	d2 = Fn531(m, g, bm)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bm {
		ai = aE
		aj = bi
		ak = bj
		al = bk
		am = bl
		an = aF
		ao = 3
		goto a
	}
	bn = d2
	goto G
H:
	if bn != 0 {
		goto aK
	}
	bo = -1
aL:
	m.StepsLeft = b
	return bo
aK:
	bo = aF
	goto aL
}
func Fn893(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, a3, a4, d, h int32
	var as, H, o, at, p, a5, a6, a7, a8, a9, ba, bb, k, bc, bd, au int32
	var I, f, be, av, J, aw, K, X, bf, ax, Y, bg, bh, bi, bj, bk int32
	var q, bl, bm, bn, bo, bp, r, L, s, ay, Z, bq, br, bs, bt, bu int32
	var bv, bw, N, bx, by, aa, t, bz, az, bA, bB, O, bC, bD, bE, u int32
	var P, bF, aA, bG, bH, aB, bI, ab, bJ, ac, bK, bL, aC, bM, bN, bO int32
	var bP, bQ, ad, ae, af, ag, bR, bS, bT, bU, bV, bW, v, bX, bY, bZ int32
	var b0, Q, R, b1, b2, aD, c, w, b3, x, b4, aE, b5, b6, S, b7 int32
	var aF, b8, b9, l, y, T, ca, aG, U, cb, cc, cd, ah, ce, cf, aH int32
	var V, ai, aI, cg, aJ, aK, aL, aM, aj, ak, al, ch, ci, aN, am, e int32
	var cj, W, ck, cl, cm, cn, co, cp, aO, cq, cr, n, z, an, ao, cs int32
	var aP, ap, ct, aQ, cu, cv, aq, cw, cx, aR, ar, aS, cy, cz, A, B int32
	var C, D, E, F, G, cA, cB, cC, cD, cE, cF, i, cG, cH, cI int32
	_ = bM
	j = 0
	aT = m.G1
	if aT == 2 {
		goto f
	}
	d = l0
	h = l1
	as = j
	H = j
	o = j
	at = j
	p = j
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	k = j
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	I = as
	f = at
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	K = I
	X = H
m:
	bf = m.G1
	ax = 0
	if base.B2i32(bf == ax)|base.B2i32(k == ax) != 0 {
		goto n
	}
o:
	Q = K
	R = X
b:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	c = Q
	w = R
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	x = h
s:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
u:
	b6 = m.G1
	if b6 == 0 {
		aL = x
		aM = c
		aj = w
		ak = o
		al = p
		goto v
	}
	S = x
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	l = w
	y = o
	T = p
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	U = T
A:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
	ah = y
C:
	ce = m.G1
	if ce == 0 {
		goto D
	}
	aH = l
E:
	V = aH
	ai = ah
	aI = U
F:
	cg = m.G1
	if cg == 0 {
		goto G
	}
	aK = c
H:
	aL = S
	aM = aK
	aj = V
	ak = ai
	al = aI
v:
	ch = m.G1
	if ch == 0 {
		goto I
	}
	am = aL
	e = aM
J:
	cj = m.G1
	if cj == 0 {
		goto K
	}
	W = am
L:
	ck = m.G1
	if ck == 0 {
		goto M
	}
N:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 3) != 0 {
		goto O
	}
P:
	cn = m.G1
	if cn == 0 {
		goto c
	}
Q:
	co = m.G1
	if co == 0 {
		goto R
	}
	n = d
	z = W
	an = aj
	ao = ak
S:
	cs = m.G1
	if cs == 0 {
		goto T
	}
	ap = ao
U:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 4) != 0 {
		goto V
	}
	aq = z
W:
	cw = m.G1
	if cw == 0 {
		goto X
	}
	aR = n
Y:
	ar = aR
	aS = aq
Z:
	cy = m.G1
	if cy == 0 {
		goto aa
	}
c:
	cz = m.G1
	if cz == 0 {
		goto ab
	}
ac:
	m.StepsLeft = b
	return
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 28
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aY
	h = a4
	as = aZ
	H = a0
	o = a1
	at = a2
	p = a3
	goto g
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = G
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = F
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 28
	m.StepsLeft = b
	return
h:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	k = bb
	goto i
j:
	bd = m.G0
	au = bd - 48
	m.G0 = au
	I = base.B2i32(uint32(h) < 3904)
	f = au
	goto k
l:
	if I != 0 {
		Q = I
		R = H
		goto b
	}
	av = h & 14
	if av != 0 {
		Q = av
		R = H
		goto b
	}
	J = int32(uint32(h)>>4) - 243
	aw = base.B2i32(9 < uint32(J))
	if 9 < uint32(J) {
		Q = J
		R = aw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = J
	K = f + 32
	X = aw
	goto m
n:
	Y = 0
	bg = m.G1
	if bg == 2 {
		goto ad
	}
	r = d
	L = 16827439
	s = K
	ay = Y
	Z = Y
ae:
	bq = m.G1
	if bq == 2 {
		goto af
	}
	N = Y
ag:
	bx = m.G1
	if bx == 0 {
		goto ah
	}
	t = ay
ai:
	bz = m.G1
	az = 0
	if base.B2i32(bz == az)|base.B2i32(N == az) != 0 {
		goto aj
	}
	O = L
ak:
	bC = m.G1
	if bC == 0 {
		goto al
	}
	u = s
	P = Z
am:
	bF = m.G1
	if u != 0 {
		goto an
	}
	aA = 1
ao:
	if aA != 0 {
		goto ap
	}
	ac = u
aq:
	bK = m.G1
	if bK == 0 {
		goto ar
	}
as:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(N == 2) != 0 {
		goto at
	}
au:
	bO = m.G1
	if bO == 0 {
		goto av
	}
e:
	b0 = m.G1
	if b0 == 1 {
		A = d
		B = h
		C = K
		D = X
		E = o
		F = p
		G = 0
		goto a
	}
	goto o
ad:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = bl
	L = bp
	s = bm
	ay = bn
	Z = bo
	goto ae
d:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ag
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = af
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	goto e
af:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	N = bw
	goto ag
ah:
	by = m.G0
	aa = by - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = s
	t = aa
	goto ai
aj:
	m.StepsLeft = b - 1
	bA = Fn7447(m, L, s)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		ad = L
		ae = s
		af = Z
		ag = 0
		goto d
	}
	O = bA
	goto ak
al:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+256))
	bE = *(*int32)(unsafe.Add(a, _consts[18]))
	u = bE
	P = bD
	goto am
an:
	aA = bF
	goto ao
ap:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(N == 1) != 0 {
		goto aw
	}
	ab = u
ax:
	bJ = m.G1
	if bJ == 0 {
		goto ay
	}
az:
	ac = ab
	goto aq
aw:
	m.StepsLeft = b - 1
	bH = Fn7938(m, 16824006, 13)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bI = m.G1
	if bI == aB {
		ad = O
		ae = u
		af = P
		ag = aB
		goto d
	}
	ab = bH
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[18])) = ab
	goto az
ar:
	*(*int32)(unsafe.Add(a, uint32(t))) = O
	goto as
at:
	aC = 1
	m.StepsLeft = b - 1
	bM = Fn8624(m, P, ac, aC, t)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aC {
		ad = O
		ae = ac
		af = P
		ag = 2
		goto d
	}
	goto au
av:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(r)+240)))
	bQ = bP | 4096
	*(*uint16)(unsafe.Add(a, uint32(r)+240)) = uint16(bQ)
	m.G0 = t + 16
	goto e
p:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aD = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	c = aD
	w = base.B2i32(1 < uint32(aD))
	goto q
r:
	if w != 0 {
		S = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	x = f + 16
	goto s
t:
	m.StepsLeft = b - 1
	Fn6342(m, d, 16963399, x)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b5 = m.G1
	if b5 == aE {
		A = d
		B = x
		C = c
		D = w
		E = o
		F = p
		G = aE
		goto a
	}
	goto u
x:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	l = aF
	y = b9
	T = base.B2i32(aF != b8)
	goto y
z:
	if T != 0 {
		V = l
		ai = y
		aI = T
		goto F
	}
	aG = l << 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	U = aG
	goto A
B:
	m.StepsLeft = b - 1
	cc = Fn4612(m, y, U, 4, l)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		A = d
		B = S
		C = c
		D = l
		E = y
		F = U
		G = 2
		goto a
	}
	ah = cc
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = cf
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 1
	aJ = ai + V<<2
	*(*int32)(unsafe.Add(a, uint32(aJ))) = S
	aK = aJ
	goto H
I:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	am = base.B2i32(aN == 0)
	e = aN
	goto J
K:
	if am != 0 {
		goto c
	}
	W = base.B2i32(1 < uint32(e))
	goto L
M:
	if W != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto N
O:
	m.StepsLeft = b - 1
	Fn6342(m, d, 16963399, f)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		A = d
		B = W
		C = e
		D = aj
		E = ak
		F = al
		G = 3
		goto a
	}
	goto P
R:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	n = aO
	z = cr
	an = cp
	ao = base.B2i32(aO != cq)
	goto S
T:
	if ao != 0 {
		ar = n
		aS = z
		goto Z
	}
	aP = n << 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	ap = aP
	goto U
V:
	aQ = 4
	m.StepsLeft = b - 1
	cu = Fn4612(m, z, ap, aQ, n)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		A = n
		B = z
		C = e
		D = an
		E = ap
		F = al
		G = aQ
		goto a
	}
	aq = cu
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = cx
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(aS+ar<<2))) = an
	goto c
ab:
	m.G0 = f + 48
	goto ac
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, c, P int32
	var e, as, x, at, y, bi, bj, bk, bl, bm, bn, bo, f, bp, au, av int32
	var bq, s, Q, t, br, aw, bs, bt, R, bu, z, bv, S, ax, bw, ay int32
	var az, bx, aA, by, bz, aB, T, U, V, bA, p, A, W, h, bB, aC int32
	var bC, bD, bE, bF, bG, B, bH, bI, bJ, bK, C, X, Y, aD, bL, bM int32
	var bN, bO, bP, bQ, bR, aE, bS, bT, Z, bU, aF, bV, bW, aG, bX, bY int32
	var bZ, b0, b1, b2, b3, D, b4, b5, b6, aH, aI, b7, aa, b8, b9, ca int32
	var E, q, cb, aJ, cc, cd, aK, ce, cf, cg, aL, aM, ch, u, ab, ci int32
	var F, cj, ck, cl, cm, cn, G, co, cp, cq, cr, H, ac, ad, aN, cs int32
	var ct, cu, cv, cw, cx, cy, aO, cz, cA, cB, ae, af, cC, aP, cD, cE int32
	var aQ, cF, cG, cH, cI, cJ, cK, cL, I, cM, cN, cO, aR, cP, ag, cQ int32
	var J, ah, ai, aj, cR, ak, cS, cT, cU, cV, cW, al, cX, cY, cZ, v int32
	var aS, aT, c0, c1, c2, c3, c4, c5, c6, am, c7, c8, c9, da, K, L int32
	var an, db, aU, dc, dd, w, de, df, dg, aV, aW, dh, di, aX, dj, dk int32
	var aY, aZ, dl, dm, dn, do, dp, dq, ao, dr, ds, dt, a0, du, a1, a2 int32
	var N, ap, aq, dv, dw, O, dx, dy, dz, d, dA, ar, dB, dC, a3, dD int32
	var dE, dF, a4, dG, i, j, k, l, n, dH, dI, dJ, dK, dL, dM, o int32
	var dN, dO, dP int32
	var a5, dQ, dR int64
	_ = di
	r = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	c = l0
	P = l1
	e = l2
	as = r
	x = r
	at = r
	y = r
h:
	bi = m.G1
	if bi == 2 {
		goto i
	}
	f = r
j:
	bp = m.G1
	if bp == 0 {
		goto k
	}
	s = P
	Q = as
	t = at
l:
	br = m.G1
	aw = 0
	if base.B2i32(br == aw)|base.B2i32(f == aw) != 0 {
		goto m
	}
	R = Q
n:
	bu = m.G1
	if bu != 0 {
		goto o
	}
	z = base.B2i32(R != 3)
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	p = s
	A = z
	W = x
	h = y
r:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	aa = A
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	E = aa
	q = W
v:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	aK = E
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	u = p
	ab = aK
z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	ag = ab
B:
	cQ = m.G1
	if cQ == 0 {
		a2 = u
		N = ag
		ap = q
		aq = h
		goto C
	}
	J = u
	ah = ag
	ai = q
	aj = h
D:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	a1 = ah
F:
	a2 = J
	N = a1
	ap = ai
	aq = aj
C:
	dv = m.G1
	if dv == 0 {
		goto G
	}
	O = a2
H:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	d = O
J:
	dA = m.G1
	if dA == 0 {
		goto K
	}
	a3 = ap
L:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
	a4 = c
N:
	dG = m.G1
	if dG == 0 {
		goto O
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
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bb
	P = bh
	e = bc
	as = bd
	x = be
	at = bf
	y = bg
	goto h
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = n
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 28
	m.StepsLeft = b
	return 0
i:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	f = bo
	goto j
k:
	au = m.G0
	av = au - 16
	m.G0 = av
	bq = *(*int32)(unsafe.Add(a, uint32(P)+24))
	s = bq
	Q = au
	t = av
	goto l
m:
	m.StepsLeft = b - 1
	bs = Fn908(m, s)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		i = s
		j = Q
		k = x
		l = y
		n = 0
		goto a
	}
	R = bs
	goto n
o:
	z = R
	goto p
q:
	if z != 0 {
		J = s
		ah = z
		ai = x
		aj = y
		goto D
	}
	S = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = base.B2i32(ax == bw)
	if ay == S {
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if az != ax {
		T = S
		U = az
		V = 0
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aA + by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aB + aA
	T = bz
	U = aB
	V = bx
b:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+156))
	p = T
	A = bA
	W = U
	h = V
	goto r
P:
	T = S
	U = ay
	V = 0
	goto b
s:
	aC = 0
	bC = m.G1
	if bC == 2 {
		goto Q
	}
	C = 16848859
	X = 14
	Y = A
	aD = aC
R:
	bL = m.G1
	if bL == 2 {
		goto S
	}
	aE = aC
T:
	bS = m.G1
	if bS == 0 {
		goto U
	}
	Z = aD
V:
	bU = m.G1
	aF = 0
	if base.B2i32(bU == aF)|base.B2i32(aE == aF) != 0 {
		goto W
	}
	aG = C
X:
	bX = m.G1
	if bX == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = 1
	b7 = m.G1
	if b7 == aI {
		i = p
		j = A
		k = W
		l = h
		n = aI
		goto a
	}
	aa = aH
	goto t
Q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	bI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bH
	X = bI
	Y = bJ
	aD = bK
	goto R
Z:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	aH = 0
	goto c
S:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aE = bR
	goto T
U:
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = bT
	goto V
W:
	m.StepsLeft = b - 1
	bV = Fn7526(m, Z, C, X, Y)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto Z
	}
	aG = bV
	goto X
Y:
	aH = aG
	goto c
u:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	ca = *(*int32)(unsafe.Add(a, _consts[19]))
	E = ca
	q = b9
	goto v
w:
	aJ = 1
	m.StepsLeft = b - 1
	cc = Fn8624(m, q, E, aJ, t)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aJ {
		i = p
		j = E
		k = q
		l = h
		n = 2
		goto a
	}
	aK = cc
	goto x
y:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	cg = cf | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(cg)
	aL = 0
	aM = base.B2i32(p == aL)
	if aM == aL {
		goto aa
	}
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+156))
	u = ch
	ab = aM
	goto z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	goto ab
A:
	F = 0
	cj = m.G1
	if cj == 2 {
		goto ac
	}
	H = F
	ac = F
	ad = u
	aN = F
ad:
	cs = m.G1
	if cs == 2 {
		goto ae
	}
	aO = F
af:
	cz = m.G1
	if cz == 0 {
		goto ag
	}
	ae = ad
	af = aN
ah:
	cC = m.G1
	aP = 0
	if base.B2i32(cC == aP)|base.B2i32(aO == aP) != 0 {
		goto ai
	}
	aQ = H
aj:
	cF = m.G1
	if cF == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cP = m.G1
	if cP == 1 {
		i = u
		j = ab
		k = q
		l = h
		n = 3
		goto a
	}
	ag = aR
	goto B
ac:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(G)))
	cp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = co
	ac = cp
	ad = cq
	aN = cr
	goto ad
al:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = af
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	aR = 0
	goto d
ae:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aO = cy
	goto af
ag:
	cA = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	cB = Fn3563(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = cB
	af = cA
	goto ah
ai:
	m.StepsLeft = b - 1
	cD = Fn7551(m, af, H, ac, ae)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto al
	}
	aQ = cD
	goto aj
ak:
	aR = aQ
	goto d
E:
	ak = 0
	cS = m.G1
	if cS == 2 {
		goto am
	}
	v = J
	aS = ak
	aT = ak
an:
	c0 = m.G1
	if c0 == 2 {
		goto ao
	}
	am = ak
ap:
	c7 = m.G1
	if c7 == 0 {
		goto aq
	}
	K = v
	L = aS
	an = aT
ar:
	db = m.G1
	aU = 0
	if base.B2i32(db == aU)|base.B2i32(am == aU) != 0 {
		goto as
	}
	w = K
at:
	de = m.G1
	df = m.G1
	if df != 0 {
		goto au
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	aV = dg & 48
av:
	if aV != 0 {
		goto aw
	}
	aW = 1
ax:
	if aW != 0 {
		goto ay
	}
az:
	dk = m.G1
	if dk == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	du = m.G1
	if du == 1 {
		i = J
		j = ah
		k = ai
		l = aj
		n = 4
		goto a
	}
	a1 = a0
	goto F
am:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	cY = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	v = cX
	aS = cZ
	aT = cY
	goto an
f:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aZ
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aY
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	a0 = 0
	goto e
ao:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	am = c6
	goto ap
aq:
	c8 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	c9 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	da = *(*int32)(unsafe.Add(a, uint32(v+4)))
	K = da
	L = c8
	an = c9
	goto ar
as:
	m.StepsLeft = b - 1
	dc = Fn7681(m, L, an, K)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aY = K
		aZ = 0
		goto f
	}
	w = dc
	goto at
au:
	aV = L
	goto av
aw:
	aW = de
	goto ax
ay:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(am == 1) != 0 {
		goto aB
	}
aC:
	goto az
aB:
	m.StepsLeft = b - 1
	di = Fn7540(m, w)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dj = m.G1
	if dj == aX {
		aY = w
		aZ = aX
		goto f
	}
	goto aC
aA:
	a0 = w
	goto e
G:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+204))
	O = dw
	goto H
I:
	m.StepsLeft = b - 1
	dy = Fn5867(m, O, 101, 28)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = O
		j = N
		k = ap
		l = aq
		n = 5
		goto a
	}
	d = dy
	goto J
K:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = a5
	*(*int64)(unsafe.Add(a, uint32(d+12))) = a5
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 25856
	dQ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = dR
	ar = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = ar + 1
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dB&32767 | dC<<15
	a3 = ar
	goto L
M:
	m.StepsLeft = b - 1
	dE = Fn6201(m, c, N)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		i = d
		j = N
		k = a3
		l = aq
		n = 6
		goto a
	}
	a4 = dE
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a4
	m.G0 = t + 16
	m.StepsLeft = b
	return d
}
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bF, bG, bH, bI, bJ, h, bK, bL, bM, bN, bO, bP, bQ, p, c int32
	var G, aU, ae, aV, af, bR, bS, bT, bU, bV, bW, bX, d, bY, bZ, aW int32
	var b0, aX, ag, aY, b1, e, ah, b2, aZ, b3, b4, r, b5, f, b6, b7 int32
	var b8, H, b9, ai, ca, cb, cc, cd, ce, s, cf, cg, ch, ci, cj, t int32
	var I, u, a0, aj, ck, cl, cm, cn, co, cp, cq, J, cr, cs, ak, v int32
	var ct, a1, cu, cv, K, cw, cx, cy, w, L, cz, a2, cA, cB, a3, cC int32
	var al, cD, am, cE, cF, a4, cG, cH, cI, cJ, cK, an, ao, ap, aq, cL int32
	var cM, cN, cO, cP, cQ, x, cR, cS, cT, a5, cU, q, cV, ar, cW, cX int32
	var cY, cZ, c0, as, c1, c2, c3, y, a6, a7, c4, c5, c6, c7, c8, c9 int32
	var da, at, db, dc, dd, de, N, O, au, df, a8, dg, dh, z, di, dj int32
	var dk, a9, ba, dl, dm, bb, dn, do, bc, bd, dp, dq, dr, ds, dt, du int32
	var av, dv, dw, dx, be, dy, P, dz, dA, dB, dC, dD, dE, Q, dF, dG int32
	var dH, dI, R, bf, aw, ax, dJ, dK, dL, dM, dN, dO, dP, bg, dQ, dR int32
	var dS, S, ay, az, dT, bh, dU, dV, bi, dW, dX, dY, dZ, d0, d1, d2 int32
	var T, d3, d4, d5, bj, d6, aA, d7, aB, d8, d9, bk, aC, bl, ea, U int32
	var eb, ec, ed, ee, ef, eg, bm, eh, ei, V, aD, ej, ek, el, em, en int32
	var eo, ep, eq, bn, er, es, bo, et, eu, ev, ew, ex, ey, ez, bp, eA int32
	var eB, eC, bq, eD, W, eE, aE, eF, eG, eH, eI, eJ, aF, eK, eL, eM int32
	var i, br, bs, eN, eO, eP, eQ, eR, eS, eT, aG, eU, eV, bt, aH, X int32
	var eW, eX, Y, eY, bu, eZ, e0, aI, e1, e2, Z, e3, bv, e4, e5, aJ int32
	var e6, bw, bx, by, bz, e7, e8, e9, fa, fb, fc, aK, fd, fe, ff, fg int32
	var fh, fi, aL, fj, fk, fl, fm, fn, A, fo, fp, fq, fr, fs, B, aa int32
	var C, bA, aM, ft, fu, fv, fw, fx, fy, fz, ab, fA, fB, aN, D, fC int32
	var bB, fD, fE, ac, fF, fG, fH, E, ad, fI, bC, fJ, fK, bD, fL, aO int32
	var fM, aP, fN, fO, bE, fP, fQ, fR, fS, fT, aQ, aR, aS, aT, fU, fV int32
	var fW, fX, fY, fZ, F, f0, f1, f2, f3, f4, j, k, l, n, f5, f6 int32
	var f7, f8, f9, ga, o, gb, gc, gd int32
	_, _, _ = cG, dm, fP
	g = 0
	bF = m.G1
	if bF == 2 {
		goto n
	}
	p = l0
	c = l1
	G = l2
	aU = g
	ae = g
	aV = g
	af = g
o:
	bR = m.G1
	if bR == 2 {
		goto p
	}
	d = g
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	e = aU
	ah = aV
s:
	b2 = m.G1
	aZ = 0
	if base.B2i32(b2 == aZ)|base.B2i32(d == aZ) != 0 {
		goto t
	}
	r = ae
u:
	b5 = m.G1
	if b5 != 0 {
		goto v
	}
	f = base.B2i32(r == 0)
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	H = r
y:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
A:
	q = H
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	P = c
D:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	aA = P
F:
	d7 = m.G1
	if d7 != 0 {
		goto G
	}
	aB = base.B2i32(aA != 2)
H:
	d8 = m.G1
	if d8 == 0 {
		goto I
	}
	U = aB
J:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	W = U
L:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
N:
	fh = m.G1
	if fh == 0 {
		goto O
	}
P:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
d:
	f4 = m.G1
	if f4 == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
n:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 28
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = bK
	c = bQ
	G = bL
	aU = bM
	ae = bN
	aV = bO
	af = bP
	goto o
a:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = n
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 28
	m.StepsLeft = b
	return
p:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	d = bX
	goto q
r:
	bZ = m.G0
	aW = bZ - 32
	m.G0 = aW
	b0 = m.G0
	aX = 16
	ag = b0 - aX
	m.G0 = ag
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aY
	b1 = *(*int32)(unsafe.Add(a, uint32(aY+76)))
	m.G0 = ag + aX
	e = aW
	ah = b1
	goto s
t:
	m.StepsLeft = b - 1
	b3 = Fn6356(m, p, c, G)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		j = c
		k = ae
		l = af
		n = 0
		goto a
	}
	r = b3
	goto u
v:
	f = af
	goto w
x:
	if f != 0 {
		q = r
		goto B
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	H = e + 16
	goto y
z:
	ai = 0
	ca = m.G1
	if ca == 2 {
		goto T
	}
	t = p
	I = 16976571
	u = H
	a0 = ai
	aj = ai
U:
	ck = m.G1
	if ck == 2 {
		goto V
	}
	J = ai
W:
	cr = m.G1
	if cr == 0 {
		goto X
	}
	v = a0
Y:
	ct = m.G1
	a1 = 0
	if base.B2i32(ct == a1)|base.B2i32(J == a1) != 0 {
		goto Z
	}
	K = I
aa:
	cw = m.G1
	if cw == 0 {
		goto ab
	}
	w = u
	L = aj
ac:
	cz = m.G1
	if w != 0 {
		goto ad
	}
	a2 = 1
ae:
	if a2 != 0 {
		goto af
	}
	am = w
ag:
	cE = m.G1
	if cE == 0 {
		goto ah
	}
ai:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(J == 2) != 0 {
		goto aj
	}
ak:
	cI = m.G1
	if cI == 0 {
		goto al
	}
e:
	a5 = 1
	cU = m.G1
	if cU == a5 {
		j = c
		k = H
		l = f
		n = a5
		goto a
	}
	goto A
T:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 20
	ce = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(s)))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = cf
	I = cj
	u = cg
	a0 = ch
	aj = ci
	goto U
b:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aq
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ap
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	goto e
V:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	J = cq
	goto W
X:
	cs = m.G0
	ak = cs - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = u
	v = ak
	goto Y
Z:
	m.StepsLeft = b - 1
	cu = Fn7447(m, I, u)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		an = I
		ao = u
		ap = aj
		aq = 0
		goto b
	}
	K = cu
	goto aa
ab:
	cx = *(*int32)(unsafe.Add(a, uint32(t)+256))
	cy = *(*int32)(unsafe.Add(a, _consts[18]))
	w = cy
	L = cx
	goto ac
ad:
	a2 = cz
	goto ae
af:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(J == 1) != 0 {
		goto am
	}
	al = w
an:
	cD = m.G1
	if cD == 0 {
		goto ao
	}
ap:
	am = al
	goto ag
am:
	m.StepsLeft = b - 1
	cB = Fn7938(m, 16824006, 13)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cC = m.G1
	if cC == a3 {
		an = K
		ao = w
		ap = L
		aq = a3
		goto b
	}
	al = cB
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[18])) = al
	goto ap
ah:
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	goto ai
aj:
	a4 = 1
	m.StepsLeft = b - 1
	cG = Fn8624(m, L, am, a4, v)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == a4 {
		an = K
		ao = am
		ap = L
		aq = 2
		goto b
	}
	goto ak
al:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(t)+240)))
	cK = cJ | 4096
	*(*uint16)(unsafe.Add(a, uint32(t)+240)) = uint16(cK)
	m.G0 = v + 16
	goto e
C:
	ar = 0
	cW = m.G1
	if cW == 2 {
		goto aq
	}
	y = c
	a6 = ar
	a7 = ar
ar:
	c4 = m.G1
	if c4 == 2 {
		goto as
	}
	at = ar
at:
	db = m.G1
	if db == 0 {
		goto au
	}
	N = y
	O = a6
	au = a7
av:
	df = m.G1
	a8 = 0
	if base.B2i32(df == a8)|base.B2i32(at == a8) != 0 {
		goto aw
	}
	z = N
ax:
	di = m.G1
	dj = m.G1
	if dj != 0 {
		goto ay
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	a9 = dk & 48
az:
	if a9 != 0 {
		goto aA
	}
	ba = 1
aB:
	if ba != 0 {
		goto aC
	}
aD:
	do = m.G1
	if do == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dy = m.G1
	if dy == 1 {
		j = c
		k = q
		l = f
		n = 2
		goto a
	}
	P = be
	goto D
aq:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(as)))
	c2 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	y = c1
	a6 = c3
	a7 = c2
	goto ar
g:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bd
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bc
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	be = 0
	goto f
as:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	at = da
	goto at
au:
	dc = *(*int32)(unsafe.Add(a, uint32(y+12)))
	dd = *(*int32)(unsafe.Add(a, uint32(y+8)))
	de = *(*int32)(unsafe.Add(a, uint32(y+4)))
	N = de
	O = dc
	au = dd
	goto av
aw:
	m.StepsLeft = b - 1
	dg = Fn7681(m, O, au, N)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bc = N
		bd = 0
		goto g
	}
	z = dg
	goto ax
ay:
	a9 = O
	goto az
aA:
	ba = di
	goto aB
aC:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(at == 1) != 0 {
		goto aF
	}
aG:
	goto aD
aF:
	m.StepsLeft = b - 1
	dm = Fn7540(m, z)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dn = m.G1
	if dn == bb {
		bc = z
		bd = bb
		goto g
	}
	goto aG
aE:
	be = z
	goto f
E:
	dA = m.G1
	if dA == 2 {
		goto aH
	}
	R = p
	bf = g
	aw = G
	ax = P
aI:
	dJ = m.G1
	if dJ == 2 {
		goto aJ
	}
	bg = g
aK:
	dQ = m.G1
	if dQ == 0 {
		goto aL
	}
	S = R
	ay = bf
	az = aw
aM:
	dT = m.G1
	bh = 0
	if base.B2i32(dT == bh)|base.B2i32(bg == bh) != 0 {
		goto aN
	}
	bi = S
aO:
	dW = m.G1
	if dW == 0 {
		bj = bi
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d6 = m.G1
	if d6 == 1 {
		j = P
		k = q
		l = f
		n = 3
		goto a
	}
	aA = bj
	goto F
aH:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 16
	dE = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(Q)))
	dG = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = dF
	bf = dI
	aw = dH
	ax = dG
	goto aI
aP:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bj = 0
	goto h
aJ:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bg = dP
	goto aK
aL:
	dR = *(*int32)(unsafe.Add(a, uint32(R+148)))
	dS = *(*int32)(unsafe.Add(a, uint32(R+144)))
	S = dS
	ay = dR
	az = aw & 255
	goto aM
aN:
	m.StepsLeft = b - 1
	dU = Fn6973(m, ax, az, ay, S)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aP
	}
	bi = dU
	goto aO
G:
	aB = aA
	goto H
I:
	if aB != 0 {
		goto d
	}
	d9 = m.G0
	bk = 16
	aC = d9 - bk
	m.G0 = aC
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bl
	ea = *(*int32)(unsafe.Add(a, uint32(bl+76)))
	m.G0 = aC + bk
	U = ea
	goto J
K:
	ec = m.G1
	if ec == 2 {
		goto aQ
	}
	V = U
	aD = 3601
aR:
	ej = m.G1
	ek = m.G1
	if ek == 2 {
		goto aS
	}
	bn = 0
aT:
	if base.B2i32(ej == 0)|base.B2i32(bn == 0) != 0 {
		goto aU
	}
	bo = V
aV:
	et = m.G1
	if et == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eD = m.G1
	if eD == 1 {
		j = U
		k = q
		l = f
		n = 4
		goto a
	}
	W = bq
	goto L
aQ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 8
	eg = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bm)))
	ei = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	V = eh
	aD = ei
	goto aR
aX:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = V
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aD
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 8
	bq = 0
	goto i
aS:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bn = eq
	goto aT
aU:
	m.StepsLeft = b - 1
	er = Fn8484(m, V, aD, 2)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto aX
	}
	bo = er
	goto aV
aW:
	bq = bo
	goto i
M:
	aE = 0
	eF = m.G1
	if eF == 2 {
		goto aY
	}
	i = ah
	br = aE
	bs = aE
aZ:
	eN = m.G1
	if eN == 2 {
		goto a0
	}
	aG = aE
a1:
	eU = m.G1
	if eU == 0 {
		goto a2
	}
	aH = br
	X = bs
a3:
	eW = m.G1
	if eW == 0 {
		goto a4
	}
	Y = aH
a5:
	eY = m.G1
	bu = 0
	if base.B2i32(eY == bu)|base.B2i32(aG == bu) != 0 {
		goto a6
	}
	aI = Y
a7:
	e1 = m.G1
	if e1 == 0 {
		goto a8
	}
	Z = i
a9:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(aG == 1) != 0 {
		goto ba
	}
bb:
	e5 = m.G1
	if e5 == 0 {
		goto bc
	}
	aJ = Z
j:
	e6 = m.G1
	if e6 == 0 {
		goto bd
	}
k:
	fg = m.G1
	if fg == 1 {
		j = W
		k = q
		l = f
		n = 5
		goto a
	}
	goto N
aY:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(aF)))
	eL = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	i = eK
	br = eM
	bs = eL
	goto aZ
l:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bz
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bx
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = X
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	goto k
a0:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aG = eT
	goto a1
a2:
	eV = m.G0
	bt = eV - 16
	m.G0 = bt
	aH = base.B2i32(i == 2)
	X = bt
	goto a3
a4:
	if aH != 0 {
		aJ = i
		goto j
	}
	eX = *(*int32)(unsafe.Add(a, _consts[20]))
	Y = eX
	goto a5
a6:
	m.StepsLeft = b - 1
	eZ = Fn6074(m, i, Y)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bx = i
		by = Y
		bz = 0
		goto l
	}
	aI = eZ
	goto a7
a8:
	if aI != 0 {
		aJ = i
		goto j
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = e2
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn3992(m, Z, 16985932, 0)
	a = m.M
	b = m.StepsLeft
	bv = 1
	e4 = m.G1
	if e4 == bv {
		bx = Z
		by = aI
		bz = bv
		goto l
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(bw+76))) = aJ
	m.G0 = X + 16
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	goto P
Q:
	aL = 0
	fj = m.G1
	if fj == 2 {
		goto be
	}
	B = p
	aa = 16996692
	C = e
	bA = aL
	aM = aL
bf:
	ft = m.G1
	if ft == 2 {
		goto bg
	}
	ab = aL
bh:
	fA = m.G1
	if fA == 0 {
		goto bi
	}
	D = bA
bj:
	fC = m.G1
	bB = 0
	if base.B2i32(fC == bB)|base.B2i32(ab == bB) != 0 {
		goto bk
	}
	ac = aa
bl:
	fF = m.G1
	if fF == 0 {
		goto bm
	}
	E = C
	ad = aM
bn:
	fI = m.G1
	if E != 0 {
		goto bo
	}
	bC = 1
bp:
	if bC != 0 {
		goto bq
	}
	aP = E
br:
	fN = m.G1
	if fN == 0 {
		goto bs
	}
bt:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(ab == 2) != 0 {
		goto bu
	}
bv:
	fR = m.G1
	if fR == 0 {
		goto bw
	}
m:
	f3 = m.G1
	if f3 == 1 {
		j = W
		k = q
		l = f
		n = 6
		goto a
	}
	goto d
be:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 20
	fn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(A)))
	fp = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = fo
	aa = fs
	C = fp
	bA = fq
	aM = fr
	goto bf
c:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = aT
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aS
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 20
	goto m
bg:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	ab = fz
	goto bh
bi:
	fB = m.G0
	aN = fB - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = C
	D = aN
	goto bj
bk:
	m.StepsLeft = b - 1
	fD = Fn7447(m, aa, C)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		aQ = aa
		aR = C
		aS = aM
		aT = 0
		goto c
	}
	ac = fD
	goto bl
bm:
	fG = *(*int32)(unsafe.Add(a, uint32(B)+256))
	fH = *(*int32)(unsafe.Add(a, _consts[18]))
	E = fH
	ad = fG
	goto bn
bo:
	bC = fI
	goto bp
bq:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(ab == 1) != 0 {
		goto bx
	}
	aO = E
by:
	fM = m.G1
	if fM == 0 {
		goto bz
	}
bA:
	aP = aO
	goto br
bx:
	m.StepsLeft = b - 1
	fK = Fn7938(m, 16824006, 13)
	a = m.M
	b = m.StepsLeft
	bD = 1
	fL = m.G1
	if fL == bD {
		aQ = ac
		aR = E
		aS = ad
		aT = bD
		goto c
	}
	aO = fK
	goto by
bz:
	*(*int32)(unsafe.Add(a, _consts[18])) = aO
	goto bA
bs:
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	goto bt
bu:
	bE = 1
	m.StepsLeft = b - 1
	fP = Fn8624(m, ad, aP, bE, D)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == bE {
		aQ = ac
		aR = aP
		aS = ad
		aT = 2
		goto c
	}
	goto bv
bw:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(B)+240)))
	fT = fS | 4096
	*(*uint16)(unsafe.Add(a, uint32(B)+240)) = uint16(fT)
	m.G0 = D + 16
	goto m
R:
	m.G0 = e + 32
	goto S
}
func Fn1266(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, a5, a6, a7, a8, a9, u, ba, bb, bc, bd, be, c, v, w, x int32
	var as, bf, bg, bh, bi, bj, bk, bl, f, bm, q, bn, bo, at, au, h int32
	var N, Z, bp, O, aa, ab, bq, av, br, bs, ac, bt, aw, bu, i, y int32
	var P, ax, d, j, Q, e, bv, ay, bw, z, bx, by, bz, bA, bB, A int32
	var bC, bD, bE, bF, bG, R, az, aA, aB, aC, bH, bI, bJ, bK, bL, bM int32
	var bN, S, bO, bP, aD, aE, aF, ad, bQ, bR, B, C, D, T, bS, aG int32
	var U, bT, aH, bU, bV, E, bW, aI, r, aJ, bX, aK, V, bY, bZ, aL int32
	var b0, s, b1, ae, b2, aM, b3, b4, af, b5, b6, aN, b7, ag, ah, ai int32
	var aj, b8, b9, ca, cb, cc, cd, F, ce, cf, cg, aO, aP, ch, g, ci int32
	var aQ, cj, ck, aR, G, cl, cm, cn, aS, aT, co, cp, cq, W, aU, cr int32
	var cs, ak, ct, aV, aW, aX, aY, cu, t, H, I, J, cv, cw, cx, aZ int32
	var al, am, an, cy, cz, X, cA, cB, cC, a0, ao, ap, aq, cD, cE, Y int32
	var cF, cG, cH, a1, a2, a3, a4, cI, cJ, ar, cK, cL, cM, k, l, n int32
	var o, p, cN, cO, cP, cQ, cR, cS, K, cT, cU, cV int32
	L = 0
	a5 = m.G1
	if a5 == 2 {
		goto f
	}
	c = l0
	v = l1
	w = L
	x = L
	as = L
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	f = L
i:
	bm = m.G1
	if bm != 0 {
		goto j
	}
	q = base.B2i32(c == 0)
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	h = w
	N = x
	Z = q
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ab = Z
o:
	bq = m.G1
	av = 0
	if base.B2i32(bq == av)|base.B2i32(f == av) != 0 {
		goto p
	}
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	ac = ab
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	d = c
	j = h
	Q = N
	e = ac
u:
	bv = m.G1
	if j != 0 {
		goto v
	}
	ay = 1
w:
	if ay != 0 {
		goto x
	}
	G = Q
y:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aS = base.B2i32(cn == e)
A:
	if aS != 0 {
		goto B
	}
	aT = 1
C:
	if aT != 0 {
		goto D
	}
	aX = j
	aY = G
E:
	cu = m.G1
	if cu == 0 {
		goto F
	}
	t = d
	H = aX
	I = aY
	J = e
b:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	cx = m.G1
	if cx == 0 {
		goto I
	}
	aZ = t
	al = H
	am = I
	an = J
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	X = aZ
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	cC = m.G1
	if cC == 0 {
		goto O
	}
	a0 = X
	ao = al
	ap = am
	aq = an
P:
	cD = m.G1
	if cD == 0 {
		goto Q
	}
	Y = a0
R:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	cH = m.G1
	if cH == 0 {
		goto U
	}
	a1 = Y
	a2 = ao
	a3 = ap
	a4 = aq
V:
	cI = m.G1
	if cI == 0 {
		goto W
	}
	ar = a1
X:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
Z:
	cM = m.G1
	if cM == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	be = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = ba
	v = be
	w = bb
	x = bd
	as = bc
	goto g
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = p
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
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
	f = bl
	goto i
j:
	q = as
	goto k
l:
	if q != 0 {
		t = c
		H = w
		I = x
		J = q
		goto b
	}
	if c&3 != 0 {
		t = c
		H = w
		I = x
		J = q
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo&31 != 12 {
		t = c
		H = w
		I = x
		J = q
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = at & -2
	h = au
	N = at
	Z = au
	goto m
n:
	O = Z
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 17923448 {
		ac = O
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if aa != 0 {
		O = aa
		goto ab
	}
	ab = aa
	goto o
p:
	m.StepsLeft = b - 1
	Fn4018(m, h, 17923448)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		k = c
		l = h
		n = N
		o = ab
		p = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = c + 20
	if N&1 == 0 {
		goto ac
	}
	i = aw
ad:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y&1 == 0 {
		aZ = i
		al = h
		am = y
		an = ac
		goto J
	}
	P = v >> 1
	if P < 0 {
		a0 = i
		ao = h
		ap = y
		aq = P
		goto P
	}
	if y&64 != 0 {
		a1 = i
		a2 = h
		a3 = y
		a4 = P
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = i
	j = base.B2i32(ax != 2)
	Q = ax
	e = P
	goto u
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(aw)))
	i = bu
	goto ad
v:
	ay = bv
	goto w
x:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(f == 1) != 0 {
		goto ae
	}
	g = Q
af:
	ci = m.G1
	if ci == 0 {
		goto ag
	}
	G = g
	goto y
ae:
	z = 0
	bx = m.G1
	if bx == 2 {
		goto ah
	}
	R = e
	az = z
	aA = z
	aB = z
	aC = z
ai:
	bH = m.G1
	if bH == 2 {
		goto aj
	}
	S = z
ak:
	bO = m.G1
	if bO == 0 {
		goto al
	}
	B = az
	C = aA
	D = aB
	T = aC
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	U = R
ao:
	bT = m.G1
	aH = 0
	if base.B2i32(bT == aH)|base.B2i32(S == aH) != 0 {
		goto ap
	}
	E = B
aq:
	bW = m.G1
	if bW == 0 {
		goto ar
	}
	r = U
	aJ = E
as:
	bX = m.G1
	if bX == 0 {
		goto at
	}
	V = aJ
au:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(S == 1) != 0 {
		goto av
	}
	s = V
aw:
	b1 = m.G1
	if b1 == 0 {
		goto ax
	}
	ae = C
ay:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(S == 2) != 0 {
		goto az
	}
	af = r
aA:
	b5 = m.G1
	if b5 == 0 {
		goto aB
	}
aC:
	aN = s
aD:
	b7 = m.G1
	if b7 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = 1
	ch = m.G1
	if ch == aP {
		k = d
		l = j
		n = Q
		o = e
		p = aP
		goto a
	}
	g = aO
	goto af
ah:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	R = bC
	az = bG
	aA = bD
	aB = bE
	aC = bF
	goto ai
c:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aj
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = T
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aO = 0
	goto d
aj:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	S = bN
	goto ak
al:
	bP = m.G0
	aD = bP - 16
	m.G0 = aD
	aE = R + 17
	aF = 24
	if uint32(aF) < uint32(aE) {
		goto aF
	}
	ad = aF
aG:
	m.StepsLeft = b - 1
	bQ = Fn4578(m, ad)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, _consts[5]))
	B = base.B2i32(bQ == 0)
	C = ad
	D = aD
	T = bR
	goto am
aF:
	ad = aE
	goto aG
an:
	if B != 0 {
		r = R
		aJ = B
		goto as
	}
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aG
	U = aG
	goto ao
ap:
	m.StepsLeft = b - 1
	bU = Fn4461(m, U, T, 5, C)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		ag = U
		ah = B
		ai = C
		aj = 0
		goto c
	}
	E = bU
	goto aq
ar:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(E+16))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(E+12))) = aI
	aN = E
	goto aD
at:
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aK
	V = aK
	goto au
av:
	m.StepsLeft = b - 1
	bZ = Fn4461(m, V, T, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b0 = m.G1
	if b0 == aL {
		ag = r
		ah = V
		ai = C
		aj = aL
		goto c
	}
	s = bZ
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(s+20))) = r
	*(*int64)(unsafe.Add(a, uint32(s+12))) = 0
	ae = s + 16
	goto ay
az:
	aM = 1
	m.StepsLeft = b - 1
	b3 = Fn4616(m, r, aM)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aM {
		ag = r
		ah = s
		ai = ae
		aj = 2
		goto c
	}
	af = b3
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(b6)
	goto aC
aE:
	m.G0 = D + 16
	aO = aN
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	aQ = g + 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cj&32 != 0 {
		goto aH
	}
	aR = aQ
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aR
	if g == 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
e:
	m.StepsLeft = b
	return v
aH:
	ck = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = ck
	goto aI
z:
	aS = j
	goto A
B:
	aT = cl
	goto C
D:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 2) != 0 {
		goto aJ
	}
aK:
	cq = m.G1
	if cq == 0 {
		goto aL
	}
	aV = j
	aW = G
aM:
	aX = aV
	aY = aW
	goto E
aJ:
	m.StepsLeft = b - 1
	Fn7608(m, G, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		k = d
		l = j
		n = G
		o = e
		p = 2
		goto a
	}
	goto aK
aL:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = W + 16
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if cr&32 != 0 {
		goto aN
	}
	ak = aU
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	ct = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ak + ct
	aV = ak
	aW = W
	goto aM
aN:
	cs = *(*int32)(unsafe.Add(a, uint32(aU)))
	ak = cs
	goto aO
F:
	m.StepsLeft = b
	return v
G:
	m.StepsLeft = b - 1
	Fn4019(m, t, 16848225)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		k = t
		l = H
		n = I
		o = J
		p = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cz = *(*int32)(unsafe.Add(a, _consts[21]))
	X = cz
	goto L
M:
	m.StepsLeft = b - 1
	Fn3992(m, X, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		k = X
		l = al
		n = am
		o = an
		p = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cE = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = cE
	goto R
S:
	m.StepsLeft = b - 1
	Fn3992(m, Y, 16864458, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		k = Y
		l = ao
		n = ap
		o = aq
		p = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cJ = *(*int32)(unsafe.Add(a, _consts[22]))
	ar = cJ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3992(m, ar, 16802571, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		k = ar
		l = a2
		n = a3
		o = a4
		p = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1291(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, fE, fF, fG, fH, fI, s, fJ, fK, fL, fM, fN, fO, fP, ac, l int32
	var bF, bG, A, ax, ay, fQ, fR, fS, fT, fU, fV, fW, j, fX, fY, bH int32
	var fZ, ad, g, f0, bI, f1, f2, f3, f4, f5, bJ, f6, f7, ae, az, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, bK, gg, gh, bL, gi, gj, gk, gl, gm int32
	var gn, gp, bM, gq, gr, gs, bN, gt, k, gu, af, t, gv, gw, ag, gx int32
	var gy, bO, gz, aA, gA, ah, gB, gC, ai, P, gD, bP, gE, gF, Q, gG int32
	var bQ, bR, bS, aB, R, gH, aj, gI, aC, gJ, gK, gL, gM, gN, bT, gO int32
	var gP, ak, bU, gQ, gR, gS, gT, gU, gV, gW, bV, gX, bW, u, bX, gY int32
	var gZ, g0, bY, g1, g2, aD, g3, bZ, g4, g5, g6, g7, g8, g9, ha, b0 int32
	var hb, hc, hd, b1, he, b2, hf, aE, aF, hg, hh, v, i, B, C, b3 int32
	var hi, aG, aH, b4, b5, b6, aI, b7, b8, b9, ca, cb, aJ, e, hj, cc int32
	var hk, cd, hl, ce, hm, cf, hn, cg, ho, ch, hp, ci, hq, cj, hr, ck int32
	var hs, cl, ht, cm, hu, cn, hv, co, hw, cp, hx, cq, hy, aK, cr, cs int32
	var ct, al, am, cu, aL, D, cv, cw, cx, cy, c, cz, cA, cB, hz, cC int32
	var hA, cD, hB, cE, hC, cF, hD, cG, hE, cH, hF, cI, hG, cJ, hH, cK int32
	var hI, cL, hJ, cM, hK, cN, hL, cO, hM, cP, hN, cQ, cR, hO, an, aM int32
	var cS, cT, ao, aN, S, aO, aP, cU, cV, cW, aQ, cX, cY, cZ, aR, c0 int32
	var c1, hP, aS, c2, c3, c4, c5, aT, aU, c6, E, c7, c8, hQ, c9, hR int32
	var da, hS, db, hT, aV, dc, dd, de, T, aW, df, hU, dg, dh, aX, di int32
	var dj, dk, aY, dl, dm, hV, aZ, dn, do, dp, dq, a0, a1, dr, F, ds int32
	var dt, hW, du, hX, dv, hY, dw, hZ, a2, dx, dy, dz, a3, a4, dA, h0 int32
	var h1, dB, dC, dD, a5, h2, ap, U, V, h3, dE, h4, h5, W, h6, dF int32
	var a6, h7, dG, a7, X, h8, aq, h9, a8, ia, ib, ic, id, ie, dH, ig int32
	var ih, ar, dI, ii, ij, ik, il, im, in, io, dJ, ip, dK, w, dL, iq int32
	var ir, is, dM, it, iu, a9, iv, dN, iw, ix, iy, iz, iA, iB, iC, dO int32
	var iD, iE, iF, dP, iG, dQ, iH, ba, bb, iI, iJ, x, h, G, H, dR int32
	var iK, bc, bd, dS, dT, dU, be, dV, dW, dX, dY, dZ, bf, f, iL, d0 int32
	var iM, d1, iN, d2, iO, d3, iP, d4, iQ, d5, iR, d6, iS, d7, iT, d8 int32
	var iU, d9, iV, ea, iW, eb, iX, ec, iY, ed, iZ, ee, i0, bg, ef, eg int32
	var eh, as, at, ei, bh, I, ej, ek, el, em, d, en, eo, ep, i1, eq int32
	var i2, er, i3, es, i4, et, i5, eu, i6, ev, i7, ew, i8, ex, i9, ey int32
	var ja, ez, jb, eA, jc, eB, jd, eC, je, eD, jf, eE, eF, jg, au, bi int32
	var eG, eH, av, bj, Y, bk, bl, eI, eJ, eK, bm, eL, eM, eN, bn, eO int32
	var eP, jh, bo, eQ, eR, eS, eT, bp, bq, eU, J, eV, eW, ji, eX, jj int32
	var eY, jk, eZ, jl, br, e0, e1, e2, Z, bs, e3, jm, e4, e5, bt, e6 int32
	var e7, e8, bu, e9, fa, jn, bv, fb, fc, fd, fe, bw, bx, ff, K, fg int32
	var fh, jo, fi, jp, fj, jq, fk, jr, by, fl, fm, fn, bz, bA, fo, js int32
	var jt, fp, fq, fr, bB, fs, ft, fu, aa, ab, L, ju, fv, jv, jw, jx int32
	var jy, jz, fw, jA, jB, N, fx, jC, jD, jE, jF, jG, jH, jI, fy, jJ int32
	var fz, jK, aw, jL, fA, bC, jM, jN, O, jO, fB, jP, fC, jQ, jR, jS int32
	var jT, jU, jV, fD, jW, jX, jY, bD, jZ, bE, j0, j1, j2, j3, n, o int32
	var p, q, r, j4, j5, j6, j7, j8, j9, y, ka, kb, kc int32
	_ = j1
	z = 0
	fE = m.G1
	if fE == 2 {
		goto s
	}
	ac = l0
	l = l1
	bF = z
	bG = z
	A = z
	ax = z
	ay = z
t:
	fQ = m.G1
	if fQ == 2 {
		goto u
	}
	j = z
v:
	fX = m.G1
	if fX == 0 {
		goto w
	}
	ad = bF
	g = bG
x:
	f0 = m.G1
	bI = 0
	if base.B2i32(f0 == bI)|base.B2i32(j == bI) != 0 {
		goto y
	}
	k = ay
z:
	gu = m.G1
	if gu == 0 {
		goto A
	}
	af = ad
	t = ax
B:
	gv = m.G1
	if gv == 0 {
		goto C
	}
	ag = af
D:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	aA = ag
F:
	gA = m.G1
	if gA != 0 {
		goto G
	}
	ah = base.B2i32(aA == 0)
H:
	gB = m.G1
	if gB == 0 {
		goto I
	}
	ai = ah
	P = A
J:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(j == 2) != 0 {
		goto K
	}
	Q = ai
L:
	gG = m.G1
	if gG == 0 {
		goto M
	}
	bR = Q
N:
	bS = bR
	aB = P
	R = t
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = m.G1
	if gH != 0 {
		goto P
	}
	aj = g + 24
Q:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(j == 3) != 0 {
		goto R
	}
	b2 = aj
S:
	hf = m.G1
	if hf == 0 {
		goto T
	}
	ap = b2
	U = aB
	V = R
U:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(j == 4) != 0 {
		goto V
	}
	W = ap
W:
	h6 = m.G1
	if h6 == 0 {
		goto X
	}
	a6 = W
Y:
	h7 = m.G1
	if h7 == 0 {
		aa = a6
		ab = U
		L = V
		goto b
	}
	dG = a6
	a7 = U
	X = V
Z:
	h8 = m.G1
	if h8 != 0 {
		goto aa
	}
	aq = g + 28
ab:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(j == 5) != 0 {
		goto ac
	}
	dQ = aq
ad:
	iH = m.G1
	if iH == 0 {
		goto ae
	}
	fs = dQ
	ft = a7
	fu = X
af:
	aa = fs
	ab = ft
	L = fu
b:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(j == 6) != 0 {
		goto ag
	}
	bE = aa
ah:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(j == 7) != 0 {
		goto ai
	}
aj:
	j3 = m.G1
	if j3 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 28
	fI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(s)))
	fK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fO = *(*int32)(unsafe.Add(a, uint32(s)+24))
	fP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ac = fJ
	l = fP
	bF = fK
	bG = fL
	A = fM
	ax = fN
	ay = fO
	goto t
a:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = r
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = q
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 28
	m.StepsLeft = b
	return 0
u:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	j = fW
	goto v
w:
	fY = m.G0
	bH = fY - 32
	m.G0 = bH
	fZ = *(*int32)(unsafe.Add(a, _consts[23]))
	ad = fZ
	g = bH
	goto x
y:
	f1 = m.G1
	if f1 == 2 {
		goto al
	}
	ae = ac
	az = ad
am:
	f8 = m.G1
	f9 = m.G1
	if f9 == 2 {
		goto an
	}
	bK = 0
ao:
	if base.B2i32(f8 == 0)|base.B2i32(bK == 0) != 0 {
		goto ap
	}
	bL = ae
aq:
	gi = m.G1
	if gi == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gt = m.G1
	if gt == 1 {
		n = ad
		o = A
		p = ax
		q = ay
		r = 0
		goto a
	}
	k = bN
	goto z
al:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 8
	f5 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ae = f6
	az = f7
	goto am
as:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ae
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = az
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	bN = 0
	goto f
an:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	bK = gf
	goto ao
ap:
	m.StepsLeft = b - 1
	gg = Fn8484(m, ae, az, 2)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto as
	}
	bL = gg
	goto aq
ar:
	bN = bL
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	af = base.B2i32(l == 2)
	t = 1
	goto B
C:
	if af != 0 {
		aa = af
		ab = A
		L = t
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, _consts[24]))
	ag = gw
	goto D
E:
	m.StepsLeft = b - 1
	gy = Fn6074(m, l, ag)
	a = m.M
	b = m.StepsLeft
	bO = 1
	gz = m.G1
	if gz == bO {
		n = ag
		o = A
		p = t
		q = k
		r = bO
		goto a
	}
	aA = gy
	goto F
G:
	ah = aA
	goto H
I:
	if ah != 0 {
		dG = ah
		a7 = A
		X = t
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16385
	gC = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = gC
	P = g + 16
	goto J
K:
	bP = 1
	m.StepsLeft = b - 1
	gE = Fn8624(m, l, ai, bP, P)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == bP {
		n = ai
		o = P
		p = t
		q = k
		r = 2
		goto a
	}
	Q = gE
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Q
	bQ = base.B2i32(Q == 2)
	if Q == 2 {
		aa = bQ
		ab = P
		L = t
		goto b
	}
	bR = bQ
	goto N
P:
	aj = bS
	goto Q
R:
	aC = 0
	gJ = m.G1
	if gJ == 2 {
		goto at
	}
	ak = aj
	bU = aC
au:
	gQ = m.G1
	if gQ == 2 {
		goto av
	}
	bV = aC
aw:
	gX = m.G1
	if gX == 0 {
		goto ax
	}
	u = bU
	bX = aC
ay:
	gY = m.G1
	if gY == 0 {
		goto az
	}
aA:
	g0 = m.G1
	bY = 0
	if base.B2i32(g0 == bY)|base.B2i32(bV == bY) != 0 {
		goto aB
	}
	aD = u
aC:
	g3 = m.G1
	if g3 == 0 {
		goto aD
	}
aE:
	bZ = aD
aF:
	g4 = m.G1
	if g4 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	he = m.G1
	if he == 1 {
		n = aj
		o = aB
		p = R
		q = k
		r = 3
		goto a
	}
	b2 = b1
	goto S
at:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 8
	gN = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bT)))
	gP = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ak = gO
	bU = gP
	goto au
aH:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ak
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = u
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	b1 = 0
	goto g
av:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	bV = gW
	goto aw
ax:
	bW = *(*int32)(unsafe.Add(a, uint32(ak)))
	u = bW
	bX = base.B2i32(bW == 0)
	goto ay
az:
	if bX != 0 {
		goto h
	}
	if u&3 != 0 {
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if gZ&31 == 5 {
		bZ = u
		goto aF
	}
h:
	goto aA
aB:
	m.StepsLeft = b - 1
	g1 = Fn6093(m, u, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		goto aH
	}
	aD = g1
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD
	goto aE
aG:
	b1 = bZ
	goto g
T:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aF = aE + 16
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if hg&32 != 0 {
		goto aI
	}
	v = aF
aJ:
	i = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	B = R & 65535
	C = int32(uint32(R) >> 16)
	b3 = 1
	if i == b3 {
		goto aK
	}
	if v != 0 {
		goto aL
	}
	dD = b3
aM:
	a5 = dD
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = 16385
	h2 = *(*int32)(unsafe.Add(a, _consts[25]))
	ap = h2
	U = aF
	V = a5
	goto U
aI:
	hh = *(*int32)(unsafe.Add(a, uint32(aF)))
	v = hh
	goto aJ
aK:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aG = B + hi
	if 65520 < uint32(aG) {
		goto aN
	}
	aH = aG
aO:
	b4 = aH + C
	b5 = b4 << 16
	if 65520 < uint32(b4) {
		goto aP
	}
	b6 = b5
aQ:
	a5 = b6 | aH
	goto i
aN:
	aH = aG - 65521
	goto aO
aP:
	b6 = b5 + 983040
	goto aQ
aL:
	if 16 <= uint32(i) {
		goto aR
	}
	if i == 0 {
		T = B
		aW = C
		goto j
	}
	cV = i & 3
	if cV == 0 {
		goto aS
	}
	cW = i
	aQ = v
	cX = B
	cY = C
	cZ = cV
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	c0 = aQ + aR
	c1 = cW - aR
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aS = cX + hP
	c2 = aS + cY
	c3 = cZ - aR
	if c3 != 0 {
		cW = c1
		aQ = c0
		cX = aS
		cY = c2
		cZ = c3
		goto aT
	}
	c4 = c1
	c5 = c0
	aT = aS
	aU = c2
aU:
	if uint32(i) < 4 {
		T = aT
		aW = aU
		goto j
	}
	c6 = c4
	E = c5
	c7 = aT
	c8 = aU
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	c9 = c7 + hQ
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	da = c9 + hR
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	db = da + hS
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	aV = db + hT
	dc = aV + (db + (da + (c8 + c9)))
	dd = 4
	de = c6 - dd
	if de != 0 {
		c6 = de
		E = E + dd
		c7 = aV
		c8 = dc
		goto aV
	}
	T = aV
	aW = dc
j:
	df = 65521
	hU = base.I32_rem_u_s(aW, df)
	if 65520 < uint32(T) {
		goto aW
	}
	dg = T
aX:
	a5 = hU<<16 | dg
	goto i
k:
	dD = dC<<16 | dB
	goto aM
c:
	dA = 65521
	h0 = base.I32_rem_u_s(a4, dA)
	h1 = base.I32_rem_u_s(a3, dA)
	dB = h1
	dC = h0
	goto k
l:
	if uint32(S) < 4 {
		a3 = a0
		a4 = a1
		goto c
	}
	dr = dp
	F = dq
	ds = a0
	dt = a1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	du = ds + hW
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	dv = du + hX
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(F+2))))
	dw = dv + hY
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(F+3))))
	a2 = dw + hZ
	dx = a2 + (dw + (dv + (dt + du)))
	dy = 4
	dz = dr - dy
	if dz != 0 {
		dr = dz
		F = F + dy
		ds = a2
		dt = dx
		goto aY
	}
	a3 = a2
	a4 = dx
	goto c
aZ:
	dh = S
	aX = aN
	di = aO
	dj = aP
	dk = cU
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 1
	dl = aX + aY
	dm = dh - aY
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aZ = di + hV
	dn = aZ + dj
	do = dk - aY
	if do != 0 {
		dh = dm
		aX = dl
		di = aZ
		dj = dn
		dk = do
		goto a0
	}
	dp = dm
	dq = dl
	a0 = aZ
	a1 = dn
	goto l
aR:
	if 5552 <= uint32(i) {
		goto a1
	}
	cv = v
	cw = i
	cx = B
	cy = C
a2:
	c = cv
	cz = cw
	cA = cx
	cB = cy
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cC = cA + hz
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	cD = cC + hA
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	cE = cD + hB
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	cF = cE + hC
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	cG = cF + hD
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	cH = cG + hE
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	cI = cH + hF
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	cJ = cI + hG
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	cK = cJ + hH
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	cL = cK + hI
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	cM = cL + hJ
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	cN = cM + hK
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	cO = cN + hL
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	cP = cO + hM
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	cQ = cP + hN
	cR = 15
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(c+cR))))
	an = cQ + hO
	aM = cC + cB + cD + cE + cF + cG + cH + cI + cJ + cK + cL + cM + cN + cO + cP + cQ + an
	cS = 16
	cT = c + cS
	ao = cz - cS
	if uint32(cR) < uint32(ao) {
		c = cT
		cz = ao
		cA = an
		cB = aM
		goto a3
	}
	if ao == 0 {
		a3 = an
		a4 = aM
		goto c
	}
	aN = cT
	S = ao
	aO = an
	aP = aM
a4:
	cU = S & 3
	if cU != 0 {
		goto aZ
	}
	dp = S
	dq = aN
	a0 = aO
	a1 = aP
	goto l
a1:
	aI = v
	b7 = i
	b8 = B
	b9 = C
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = b8
	cb = b9
	aJ = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = aI + aJ
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cc = ca + hj
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	cd = cc + hk
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	ce = cd + hl
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	cf = ce + hm
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	cg = cf + hn
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	ch = cg + ho
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	ci = ch + hp
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	cj = ci + hq
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	ck = cj + hr
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	cl = ck + hs
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	cm = cl + ht
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	cn = cm + hu
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	co = cn + hv
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	cp = co + hw
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	cq = cp + hx
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	aK = cq + hy
	cr = cc + cb + cd + ce + cf + cg + ch + ci + cj + ck + cl + cm + cn + co + cp + cq + aK
	cs = aJ + 16
	if cs != 5552 {
		ca = aK
		cb = cr
		aJ = cs
		goto a6
	}
	ct = 65521
	al = base.I32_rem_u_s(cr, ct)
	am = base.I32_rem_u_s(aK, ct)
	cu = 5552
	aL = aI + cu
	D = b7 - cu
	if 5551 < uint32(D) {
		aI = aL
		b7 = D
		b8 = am
		b9 = al
		goto a5
	}
	if D == 0 {
		dB = am
		dC = al
		goto k
	}
	if uint32(D) < 16 {
		aN = aL
		S = D
		aO = am
		aP = al
		goto a4
	}
	cv = aL
	cw = D
	cx = am
	cy = al
	goto a2
aS:
	c4 = i
	c5 = v
	aT = B
	aU = C
	goto aU
aW:
	dg = T - df
	goto aX
V:
	dE = 1
	m.StepsLeft = b - 1
	h4 = Fn8624(m, l, ap, dE, g)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == dE {
		n = ap
		o = U
		p = V
		q = k
		r = 4
		goto a
	}
	W = h4
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W
	dF = base.B2i32(W != 2)
	if W != 2 {
		bS = dF
		aB = U
		R = V
		goto O
	}
	a6 = dF
	goto Y
aa:
	aq = dG
	goto ab
ac:
	a8 = 0
	ia = m.G1
	if ia == 2 {
		goto a7
	}
	ar = aq
	dI = a8
a8:
	ii = m.G1
	if ii == 2 {
		goto a9
	}
	dJ = a8
ba:
	ip = m.G1
	if ip == 0 {
		goto bb
	}
	w = dI
	dL = a8
bc:
	iq = m.G1
	if iq == 0 {
		goto bd
	}
be:
	is = m.G1
	dM = 0
	if base.B2i32(is == dM)|base.B2i32(dJ == dM) != 0 {
		goto bf
	}
	a9 = w
bg:
	iv = m.G1
	if iv == 0 {
		goto bh
	}
bi:
	dN = a9
bj:
	iw = m.G1
	if iw == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iG = m.G1
	if iG == 1 {
		n = aq
		o = a7
		p = X
		q = k
		r = 5
		goto a
	}
	dQ = dP
	goto ad
a7:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 8
	ie = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(dH)))
	ih = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	ar = ig
	dI = ih
	goto a8
bl:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = 0
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = ar
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = w
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 8
	dP = 0
	goto m
a9:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	dJ = io
	goto ba
bb:
	dK = *(*int32)(unsafe.Add(a, uint32(ar)))
	w = dK
	dL = base.B2i32(dK == 0)
	goto bc
bd:
	if dL != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	ir = *(*int32)(unsafe.Add(a, uint32(w)))
	if ir&31 == 5 {
		dN = w
		goto bj
	}
n:
	goto be
bf:
	m.StepsLeft = b - 1
	it = Fn6093(m, w, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto bl
	}
	a9 = it
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a9
	goto bi
bk:
	dP = dN
	goto m
ae:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bb = ba + 16
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+1)))
	if iI&32 != 0 {
		goto bm
	}
	x = bb
bn:
	h = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	G = X & 65535
	H = int32(uint32(X) >> 16)
	dR = 1
	if h == dR {
		goto bo
	}
	if x != 0 {
		goto bp
	}
	fr = dR
bq:
	bB = fr
o:
	fs = h
	ft = bb
	fu = bB
	goto af
bm:
	iJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	x = iJ
	goto bn
bo:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bc = G + iK
	if 65520 < uint32(bc) {
		goto br
	}
	bd = bc
bs:
	dS = bd + H
	dT = dS << 16
	if 65520 < uint32(dS) {
		goto bt
	}
	dU = dT
bu:
	bB = dU | bd
	goto o
br:
	bd = bc - 65521
	goto bs
bt:
	dU = dT + 983040
	goto bu
bp:
	if 16 <= uint32(h) {
		goto bv
	}
	if h == 0 {
		Z = G
		bs = H
		goto p
	}
	eJ = h & 3
	if eJ == 0 {
		goto bw
	}
	eK = h
	bm = x
	eL = G
	eM = H
	eN = eJ
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 1
	eO = bm + bn
	eP = eK - bn
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	bo = eL + jh
	eQ = bo + eM
	eR = eN - bn
	if eR != 0 {
		eK = eP
		bm = eO
		eL = bo
		eM = eQ
		eN = eR
		goto bx
	}
	eS = eP
	eT = eO
	bp = bo
	bq = eQ
by:
	if uint32(h) < 4 {
		Z = bp
		bs = bq
		goto p
	}
	eU = eS
	J = eT
	eV = bp
	eW = bq
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	eX = eV + ji
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	eY = eX + jj
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	eZ = eY + jk
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(J+3))))
	br = eZ + jl
	e0 = br + (eZ + (eY + (eW + eX)))
	e1 = 4
	e2 = eU - e1
	if e2 != 0 {
		eU = e2
		J = J + e1
		eV = br
		eW = e0
		goto bz
	}
	Z = br
	bs = e0
p:
	e3 = 65521
	jm = base.I32_rem_u_s(bs, e3)
	if 65520 < uint32(Z) {
		goto bA
	}
	e4 = Z
bB:
	bB = jm<<16 | e4
	goto o
q:
	fr = fq<<16 | fp
	goto bq
d:
	fo = 65521
	js = base.I32_rem_u_s(bA, fo)
	jt = base.I32_rem_u_s(bz, fo)
	fp = jt
	fq = js
	goto q
r:
	if uint32(Y) < 4 {
		bz = bw
		bA = bx
		goto d
	}
	ff = fd
	K = fe
	fg = bw
	fh = bx
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	fi = fg + jo
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	fj = fi + jp
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	fk = fj + jq
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	by = fk + jr
	fl = by + (fk + (fj + (fh + fi)))
	fm = 4
	fn = ff - fm
	if fn != 0 {
		ff = fn
		K = K + fm
		fg = by
		fh = fl
		goto bC
	}
	bz = by
	bA = fl
	goto d
bD:
	e5 = Y
	bt = bj
	e6 = bk
	e7 = bl
	e8 = eI
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = 1
	e9 = bt + bu
	fa = e5 - bu
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bv = e6 + jn
	fb = bv + e7
	fc = e8 - bu
	if fc != 0 {
		e5 = fa
		bt = e9
		e6 = bv
		e7 = fb
		e8 = fc
		goto bE
	}
	fd = fa
	fe = e9
	bw = bv
	bx = fb
	goto r
bv:
	if 5552 <= uint32(h) {
		goto bF
	}
	ej = x
	ek = h
	el = G
	em = H
bG:
	d = ej
	en = ek
	eo = el
	ep = em
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	eq = eo + i1
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	er = eq + i2
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	es = er + i3
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	et = es + i4
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	eu = et + i5
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ev = eu + i6
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ew = ev + i7
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	ex = ew + i8
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	ey = ex + i9
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	ez = ey + ja
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	eA = ez + jb
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	eB = eA + jc
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	eC = eB + jd
	je = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	eD = eC + je
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	eE = eD + jf
	eF = 15
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(d+eF))))
	au = eE + jg
	bi = eq + ep + er + es + et + eu + ev + ew + ex + ey + ez + eA + eB + eC + eD + eE + au
	eG = 16
	eH = d + eG
	av = en - eG
	if uint32(eF) < uint32(av) {
		d = eH
		en = av
		eo = au
		ep = bi
		goto bH
	}
	if av == 0 {
		bz = au
		bA = bi
		goto d
	}
	bj = eH
	Y = av
	bk = au
	bl = bi
bI:
	eI = Y & 3
	if eI != 0 {
		goto bD
	}
	fd = Y
	fe = bj
	bw = bk
	bx = bl
	goto r
bF:
	be = x
	dV = h
	dW = G
	dX = H
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = dW
	dZ = dX
	bf = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = be + bf
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d0 = dY + iL
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	d1 = d0 + iM
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	d2 = d1 + iN
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	d3 = d2 + iO
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	d4 = d3 + iP
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	d5 = d4 + iQ
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	d6 = d5 + iR
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	d7 = d6 + iS
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	d8 = d7 + iT
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	d9 = d8 + iU
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(f+10))))
	ea = d9 + iV
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(f+11))))
	eb = ea + iW
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	ec = eb + iX
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(f+13))))
	ed = ec + iY
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+14))))
	ee = ed + iZ
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+15))))
	bg = ee + i0
	ef = d0 + dZ + d1 + d2 + d3 + d4 + d5 + d6 + d7 + d8 + d9 + ea + eb + ec + ed + ee + bg
	eg = bf + 16
	if eg != 5552 {
		dY = bg
		dZ = ef
		bf = eg
		goto bK
	}
	eh = 65521
	as = base.I32_rem_u_s(ef, eh)
	at = base.I32_rem_u_s(bg, eh)
	ei = 5552
	bh = be + ei
	I = dV - ei
	if 5551 < uint32(I) {
		be = bh
		dV = I
		dW = at
		dX = as
		goto bJ
	}
	if I == 0 {
		fp = at
		fq = as
		goto q
	}
	if uint32(I) < 16 {
		bj = bh
		Y = I
		bk = at
		bl = as
		goto bI
	}
	ej = bh
	ek = I
	el = at
	em = as
	goto bG
bw:
	eS = h
	eT = x
	bp = G
	bq = H
	goto by
bA:
	e4 = Z - e3
	goto bB
ag:
	fv = 0
	jv = m.G1
	if jv == 2 {
		goto bL
	}
	N = L
	fx = fv
bM:
	jC = m.G1
	if jC == 2 {
		goto bN
	}
	fy = fv
bO:
	jJ = m.G1
	if jJ == 0 {
		goto bP
	}
	aw = fx
bQ:
	jL = m.G1
	fA = 0
	if base.B2i32(jL == fA)|base.B2i32(fy == fA) != 0 {
		goto bR
	}
	O = aw
bS:
	jO = m.G1
	if jO == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jZ = m.G1
	if jZ == 1 {
		n = aa
		o = ab
		p = L
		q = k
		r = 6
		goto a
	}
	bE = bD
	goto ah
bL:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 8
	jz = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(jz)))
	jA = *(*int32)(unsafe.Add(a, uint32(fw)))
	jB = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	N = jA
	fx = jB
	goto bM
bU:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = 0
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = N
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = aw
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 8
	bD = 0
	goto e
bN:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	fy = jI
	goto bO
bP:
	if !(uint32(N) <= 1073741823) {
		jK = *(*int32)(unsafe.Add(a, _consts[16]))
		aw = jK
		goto bQ
	}
	fz = 1
	bD = N<<(uint(fz)%32) | fz
	goto e
bR:
	bC = 1
	m.StepsLeft = b - 1
	jM = Fn3251(m, aw, bC, bC)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == bC {
		goto bU
	}
	O = jM
	goto bS
bT:
	fB = *(*int32)(unsafe.Add(a, uint32(O)))
	if fB&16384 != 0 {
		goto bV
	}
	jP = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = N
	fC = 1
bW:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = fC
	bD = O
	goto e
bV:
	*(*int32)(unsafe.Add(a, uint32(O))) = fB&-16744449 | 32768
	fC = N
	goto bW
ai:
	m.StepsLeft = b - 1
	j1 = Fn4774(m, k, bE, l)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		n = bE
		o = ab
		p = L
		q = k
		r = 7
		goto a
	}
	goto aj
ak:
	m.G0 = g + 32
	m.StepsLeft = b
	return ac
}
func Fn1374(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, dk, dl, dm, dn, do, L, dp, dq, dr, ds, dt, f, h, bB, aT int32
	var af, du, dv, dw, dx, dy, dz, dA, j, dB, dC, ag, bC, aU, dD, bD int32
	var dE, dF, bE, aV, ah, dG, bF, aW, aX, dH, bG, dI, dJ, ai, bH, bI int32
	var bJ, aj, bK, dK, bL, ak, al, dL, am, bM, bN, bO, bP, an, G, H int32
	var dM, bQ, dN, dO, dP, dQ, N, bR, dR, dS, dT, aY, dU, dV, ao, dW int32
	var dX, dY, dZ, d0, d1, bS, d2, d3, O, P, d4, d5, d6, d7, d8, d9 int32
	var ea, aZ, eb, bT, ec, bU, bV, ed, ee, a0, ef, ap, eg, eh, a1, ei int32
	var ej, bW, ek, bX, el, bY, bZ, b0, em, en, eo, ep, eq, er, b1, es int32
	var et, eu, a2, ev, b2, ew, a3, a4, ex, ey, aq, ez, ar, eA, eB, eC int32
	var eD, eE, as, eF, eG, eH, eI, at, a5, a6, b3, eJ, eK, eL, eM, eN int32
	var eO, eP, b4, eQ, eR, eS, a7, a8, eT, b5, eU, eV, b6, eW, eX, eY int32
	var eZ, e0, e1, e2, au, e3, e4, e5, b7, e6, a9, e7, k, b8, ba, bb int32
	var e8, av, e9, fa, fb, w, fc, bc, fd, aw, ax, b9, fe, ff, fg, ca int32
	var i, B, o, ay, fh, fi, bd, cb, cc, cd, fj, be, fk, bf, ce, cf int32
	var fl, fm, bg, cg, ch, ci, fn, fo, cj, I, C, J, bh, ck, cl, D int32
	var cm, cn, co, cp, cq, fp, az, Q, g, fq, R, fr, S, fs, T, U int32
	var ft, cr, fu, aA, fv, fw, fx, fy, cs, fz, aB, fA, fB, fC, fD, ct int32
	var fE, aC, fF, fG, fH, fI, cu, fJ, aD, fK, fL, fM, fN, cv, cw, cx int32
	var cy, E, cz, cA, cB, cC, fO, fP, fQ, fR, fS, cD, c, d, e, fT int32
	var cE, fU, cF, fV, cG, fW, cH, fX, cI, fY, cJ, fZ, cK, f0, cL, f1 int32
	var cM, f2, cN, f3, cO, f4, cP, f5, cQ, f6, cR, f7, cS, f8, cT, f9 int32
	var cU, ga, cV, gb, cW, gc, bi, bj, aE, bk, l, cX, gd, x, p, ge int32
	var n, cY, gf, gg, cZ, gh, gi, c0, gj, gk, c1, gl, gm, c2, gn, gp int32
	var c3, gq, gr, c4, c5, gs, gt, c6, c7, bl, aF, y, z, gu, gv, bm int32
	var gw, c8, gx, bn, gy, gz, bo, gA, gB, bp, gC, gD, bq, gE, gF, br int32
	var gG, gH, A, c9, bs, bt, bu, gI, aG, gJ, gK, gL, gM, gN, V, gO int32
	var gP, gQ, gR, gS, W, q, bv, da, bw, gT, gU, gV, gW, gX, gY, gZ int32
	var X, g0, g1, Y, g2, g3, aH, g4, db, g5, g6, dc, g7, F, g8, dd int32
	var aI, Z, g9, de, df, aJ, ha, hb, dg, hc, aa, hd, he, aK, hf, hg int32
	var hh, dh, hi, K, aL, bx, hj, hk, hl, hm, aM, by, bz, hn, ho, hp int32
	var di, hq, aN, aO, aP, aQ, aR, hr, hs, ht, hu, hv, hw, ab, hx, hy int32
	var hz, aS, hA, ac, hB, hC, hD, hE, dj, bA, hF, r, s, t, u, v int32
	var hG, hH, hI, hJ, hK, hL, ad, hM, hN, hO int32
	ae = 0
	dk = m.G1
	if dk == 2 {
		goto n
	}
	f = l0
	h = l1
	bB = ae
	aT = ae
	af = ae
o:
	du = m.G1
	if du == 2 {
		goto p
	}
	j = ae
q:
	dB = m.G1
	dC = m.G1
	if dC != 0 {
		goto r
	}
	ag = base.B2i32(h == 2)
s:
	if ag != 0 {
		goto t
	}
	bC = 1
u:
	aU = 0
	dD = m.G1
	if base.B2i32(dD == aU)|base.B2i32(j == aU) != 0 {
		goto v
	}
	bD = aU
w:
	if bD != 0 {
		goto x
	}
y:
	dF = m.G1
	if dF == 0 {
		goto z
	}
	aV = ag
	ah = aT
A:
	dG = m.G1
	if ah != 0 {
		goto B
	}
	bF = 1
C:
	if bF != 0 {
		goto D
	}
	aj = aV
	bK = ah
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	ak = bK
	al = af
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	an = aj
	G = ak
	H = al
I:
	dM = m.G1
	if an != 0 {
		goto J
	}
	bQ = 1
K:
	if bQ != 0 {
		goto L
	}
M:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto N
	}
	N = base.B2i32(h == 2)
O:
	if N != 0 {
		goto P
	}
	bR = 1
Q:
	if bR != 0 {
		goto R
	}
	a3 = f
	a4 = N
S:
	ex = m.G1
	if ex == 0 {
		goto T
	}
	aq = a3
U:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
	a9 = aq
W:
	e7 = m.G1
	if e7 == 0 {
		goto X
	}
	k = a9
	b8 = a4
	ba = G
	bb = H
Y:
	e8 = m.G1
	if e8 != 0 {
		goto Z
	}
	av = 2
aa:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(j == 6) != 0 {
		goto ab
	}
	w = ba
ac:
	fc = m.G1
	if fc != 0 {
		goto ad
	}
	bc = base.B2i32(w == 2)
ae:
	fd = m.G1
	if fd == 0 {
		goto af
	}
	bt = av
	bu = bc
ag:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(j == 7) != 0 {
		goto ah
	}
	ac = bt
ai:
	hB = m.G1
	if base.B2i32(hB == 0)&base.B2i32(h == 2) != 0 {
		bA = ac
		goto g
	}
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(j == 8) != 0 {
		goto aj
	}
	dj = ac
ak:
	bA = dj
g:
	hF = m.G1
	if hF == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 20
	do = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(L)))
	dq = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f = dp
	h = dt
	bB = dq
	aT = dr
	af = ds
	goto o
a:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = v
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = r
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = u
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 20
	m.StepsLeft = b
	return 0
p:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	j = dA
	goto q
r:
	ag = bB
	goto s
t:
	bC = dB
	goto u
v:
	bD = bC
	goto w
x:
	m.StepsLeft = b - 1
	Fn7563(m, h)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		r = f
		s = ag
		t = aT
		u = af
		v = 0
		goto a
	}
	goto y
z:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = bE
	ah = bE & 4
	goto A
B:
	bF = dG
	goto C
D:
	aW = aV
	aX = ah
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(j == 1) != 0 {
		goto an
	}
ao:
	dJ = m.G1
	if dJ == 0 {
		goto ap
	}
	bI = aW
	bJ = aX
aq:
	aj = bI
	bK = bJ
	goto E
an:
	m.StepsLeft = b - 1
	Fn1367(m, f, h)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dI = m.G1
	if dI == bG {
		r = f
		s = aW
		t = aX
		u = af
		v = bG
		goto a
	}
	goto ao
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = base.B2i32(ai&4 == 0)
	if ai&4 == 0 {
		aW = ai
		aX = bH
		goto am
	}
	bI = ai
	bJ = bH
	goto aq
F:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = bL
	al = base.B2i32(bL == 2)
	goto G
H:
	if al == 0 {
		goto ar
	}
	bO = ak
	bP = al
as:
	an = aj & 512
	G = bO
	H = bP
	goto I
ar:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bN = base.B2i32(am != bM)
	if am != bM {
		k = f
		b8 = aj
		ba = bN
		bb = am
		goto Y
	}
	bO = bN
	bP = am
	goto as
J:
	bQ = dM
	goto K
L:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(j == 2) != 0 {
		goto at
	}
au:
	goto M
at:
	m.StepsLeft = b - 1
	Fn1377(m, f, h)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		r = f
		s = an
		t = G
		u = H
		v = 2
		goto a
	}
	goto au
N:
	N = an
	goto O
P:
	bR = dP
	goto Q
R:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(j == 3) != 0 {
		goto av
	}
	aY = N
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	ao = f
ay:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(j == 4) != 0 {
		goto az
	}
	b2 = ao
aA:
	ew = m.G1
	if ew == 0 {
		goto aB
	}
	a3 = b2
	a4 = aY
	goto S
av:
	m.StepsLeft = b - 1
	dS = Fn7527(m, h, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		r = f
		s = N
		t = G
		u = H
		v = 3
		goto a
	}
	aY = dS
	goto aw
ax:
	dV = *(*int32)(unsafe.Add(a, uint32(f)+132))
	ao = dV
	goto ay
az:
	dX = m.G1
	if dX == 2 {
		goto aC
	}
	O = h
	P = ao
aD:
	d4 = m.G1
	if d4 == 2 {
		goto aE
	}
	aZ = 0
aF:
	eb = m.G1
	if P != 0 {
		goto aG
	}
	bT = 1
aH:
	if bT != 0 {
		goto aI
	}
	ap = O
aJ:
	eg = m.G1
	if eg == 0 {
		goto aK
	}
	a1 = P
aL:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aZ == 1) != 0 {
		goto aM
	}
	bX = ap
aN:
	el = m.G1
	if el == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ev = m.G1
	if ev == 1 {
		r = ao
		s = aY
		t = G
		u = H
		v = 4
		goto a
	}
	b2 = a2
	goto aA
aC:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	O = d2
	P = d3
	goto aD
h:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = b0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = bY
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = bZ
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	a2 = 0
	goto f
aE:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aZ = ea
	goto aF
aG:
	bT = eb
	goto aH
aI:
	ec = m.G1
	bU = 0
	if base.B2i32(ec == bU)|base.B2i32(aZ == bU) != 0 {
		goto aP
	}
	a0 = O
aQ:
	ef = m.G1
	if ef == 0 {
		goto aR
	}
	ap = a0
	goto aJ
aP:
	bV = 0
	m.StepsLeft = b - 1
	ed = Fn3596(m, O, bV)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		bY = O
		bZ = P
		b0 = bV
		goto h
	}
	a0 = ed
	goto aQ
aR:
	a2 = a0
	goto f
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(P+68)))
	a1 = eh & 16777215
	goto aL
aM:
	m.StepsLeft = b - 1
	ej = Fn3596(m, ap, a1)
	a = m.M
	b = m.StepsLeft
	bW = 1
	ek = m.G1
	if ek == bW {
		bY = ap
		bZ = a1
		b0 = bW
		goto h
	}
	bX = ej
	goto aN
aO:
	a2 = bX
	goto f
aB:
	m.StepsLeft = b
	return h
T:
	ey = *(*int32)(unsafe.Add(a, uint32(a3)+132))
	aq = ey
	goto U
V:
	ar = 0
	eA = m.G1
	if eA == 2 {
		goto aS
	}
	at = ar
	a5 = ar
	a6 = aq
	b3 = ar
aT:
	eJ = m.G1
	if eJ == 2 {
		goto aU
	}
	b4 = ar
aV:
	eQ = m.G1
	if eQ == 0 {
		goto aW
	}
	a7 = a6
	a8 = b3
aX:
	eT = m.G1
	b5 = 0
	if base.B2i32(eT == b5)|base.B2i32(b4 == b5) != 0 {
		goto aY
	}
	b6 = at
aZ:
	eW = m.G1
	if eW == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e6 = m.G1
	if e6 == 1 {
		r = aq
		s = a4
		t = G
		u = H
		v = 5
		goto a
	}
	a9 = b7
	goto W
aS:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	eG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = eF
	a5 = eG
	a6 = eH
	b3 = eI
	goto aT
a1:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a8
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	b7 = 0
	goto i
aU:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	b4 = eP
	goto aV
aW:
	eR = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	eS = Fn3563(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = eS
	a8 = eR
	goto aX
aY:
	m.StepsLeft = b - 1
	eU = Fn7551(m, a8, at, a5, a7)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto a1
	}
	b6 = eU
	goto aZ
a0:
	b7 = b6
	goto i
X:
	m.StepsLeft = b
	return a9
Z:
	av = b8
	goto aa
ab:
	m.StepsLeft = b - 1
	fa = Fn1352(m, k)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		r = k
		s = av
		t = ba
		u = bb
		v = 6
		goto a
	}
	w = fa
	goto ac
ad:
	bc = bb
	goto ae
af:
	if bc != 0 {
		bA = av
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+124))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ax <= aw {
		goto a2
	}
	b9 = w + 16
	fe = *(*int32)(unsafe.Add(a, uint32(k)+112))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if ff&32 != 0 {
		goto a3
	}
	ca = b9
a4:
	i = ca + aw
	B = ax - aw
	o = 0
	if i == o {
		goto a5
	}
	ay = fe ^ -1
	if 23 <= uint32(B) {
		goto a6
	}
	bi = ay
	bj = i
	aE = B
a7:
	if 8 <= uint32(aE) {
		goto a8
	}
	aF = bi
	y = bj
	z = aE
a9:
	if z == 0 {
		A = aF
		goto b
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	gv = *(*int32)(unsafe.Add(a, uint32((gu^aF)&255<<2)+uint32(_consts[26])))
	bm = gv ^ int32(uint32(aF)>>8)
	if z == 1 {
		A = bm
		goto b
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	c8 = 2
	gx = *(*int32)(unsafe.Add(a, uint32((gw^bm)&255<<(uint(c8)%32))+uint32(_consts[26])))
	bn = gx ^ int32(uint32(bm)>>8)
	if z == c8 {
		A = bn
		goto b
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	gz = *(*int32)(unsafe.Add(a, uint32((gy^bn)&255<<2)+uint32(_consts[26])))
	bo = gz ^ int32(uint32(bn)>>8)
	if z == 3 {
		A = bo
		goto b
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	gB = *(*int32)(unsafe.Add(a, uint32((gA^bo)&255<<2)+uint32(_consts[26])))
	bp = gB ^ int32(uint32(bo)>>8)
	if z == 4 {
		A = bp
		goto b
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	gD = *(*int32)(unsafe.Add(a, uint32((gC^bp)&255<<2)+uint32(_consts[26])))
	bq = gD ^ int32(uint32(bp)>>8)
	if z == 5 {
		A = bq
		goto b
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	gF = *(*int32)(unsafe.Add(a, uint32((gE^bq)&255<<2)+uint32(_consts[26])))
	br = gF ^ int32(uint32(bq)>>8)
	if z == 6 {
		A = br
		goto b
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	gH = *(*int32)(unsafe.Add(a, uint32((gG^br)&255<<2)+uint32(_consts[26])))
	A = gH ^ int32(uint32(br)>>8)
b:
	c9 = A ^ -1
ba:
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = c9
	bs = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(k)+124)) = bs
	bt = bs
	bu = ax
	goto ag
a2:
	bs = aw - ax
	goto bb
a3:
	fg = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = fg
	goto a4
a5:
	c9 = 0
	goto ba
a6:
	if i&3 == 0 {
		I = ay
		C = i
		J = B
		goto c
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	fi = *(*int32)(unsafe.Add(a, uint32((fh^ay)&255<<2)+uint32(_consts[26])))
	bd = fi ^ int32(uint32(ay)>>8)
	cb = 1
	cc = i + cb
	cd = B - cb
	if cd == 0 {
		goto j
	}
	if cc&3 == 0 {
		goto j
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	be = 2
	fk = *(*int32)(unsafe.Add(a, uint32((fj^bd)&255<<(uint(be)%32))+uint32(_consts[26])))
	bf = fk ^ int32(uint32(bd)>>8)
	ce = i + be
	cf = B - be
	if cf == 0 {
		goto k
	}
	if ce&3 == 0 {
		goto k
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	fm = *(*int32)(unsafe.Add(a, uint32((fl^bf)&255<<2)+uint32(_consts[26])))
	bg = fm ^ int32(uint32(bf)>>8)
	cg = 3
	ch = i + cg
	ci = B - cg
	if ci == 0 {
		goto l
	}
	if ch&3 == 0 {
		goto l
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	fo = *(*int32)(unsafe.Add(a, uint32((fn^bg)&255<<2)+uint32(_consts[26])))
	cj = 4
	I = fo ^ int32(uint32(bg)>>8)
	C = i + cj
	J = B - cj
c:
	bh = base.I32_div_u_s(J, int32(20))
	ck = bh - 1
	if ck == 0 {
		goto bc
	}
	cl = I
	D = C
	cm = o
	cn = o
	co = o
	cp = o
	cq = ck
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(D)))
	az = fp ^ cl
	Q = 22
	g = 1020
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(Q)%32))&g)+uint32(_consts[27])))
	R = 14
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(R)%32))&g)+uint32(_consts[28])))
	S = 6
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(S)%32))&g)+uint32(_consts[29])))
	T = 255
	U = 2
	ft = *(*int32)(unsafe.Add(a, uint32(az&T<<(uint(U)%32))+uint32(_consts[30])))
	cr = fq ^ (fr ^ (fs ^ ft))
	fu = *(*int32)(unsafe.Add(a, uint32(D+16)))
	aA = fu ^ cp
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(Q)%32))&g)+uint32(_consts[27])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(R)%32))&g)+uint32(_consts[28])))
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(S)%32))&g)+uint32(_consts[29])))
	fy = *(*int32)(unsafe.Add(a, uint32(aA&T<<(uint(U)%32))+uint32(_consts[30])))
	cs = fv ^ (fw ^ (fx ^ fy))
	fz = *(*int32)(unsafe.Add(a, uint32(D+12)))
	aB = fz ^ co
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(Q)%32))&g)+uint32(_consts[27])))
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(R)%32))&g)+uint32(_consts[28])))
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(S)%32))&g)+uint32(_consts[29])))
	fD = *(*int32)(unsafe.Add(a, uint32(aB&T<<(uint(U)%32))+uint32(_consts[30])))
	ct = fA ^ (fB ^ (fC ^ fD))
	fE = *(*int32)(unsafe.Add(a, uint32(D+8)))
	aC = fE ^ cm
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(Q)%32))&g)+uint32(_consts[27])))
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(R)%32))&g)+uint32(_consts[28])))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(S)%32))&g)+uint32(_consts[29])))
	fI = *(*int32)(unsafe.Add(a, uint32(aC&T<<(uint(U)%32))+uint32(_consts[30])))
	cu = fF ^ (fG ^ (fH ^ fI))
	fJ = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aD = fJ ^ cn
	fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(Q)%32))&g)+uint32(_consts[27])))
	fL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(R)%32))&g)+uint32(_consts[28])))
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(S)%32))&g)+uint32(_consts[29])))
	fN = *(*int32)(unsafe.Add(a, uint32(aD&T<<(uint(U)%32))+uint32(_consts[30])))
	cv = fK ^ (fL ^ (fM ^ fN))
	cw = cq - 1
	if cw != 0 {
		cl = cr
		D = D + 20
		cm = cu
		cn = cv
		co = ct
		cp = cs
		cq = cw
		goto bd
	}
	cx = 20
	cy = cr
	E = C + bh*cx - cx
	cz = cu
	cA = cv
	cB = ct
	cC = cs
be:
	fO = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(E)))
	cD = fS ^ cy
	c = 8
	d = 255
	e = 2
	fT = *(*int32)(unsafe.Add(a, uint32(cD&d<<(uint(e)%32))+uint32(_consts[26])))
	cE = int32(uint32(cD)>>(uint(c)%32)) ^ fT
	fU = *(*int32)(unsafe.Add(a, uint32(cE&d<<(uint(e)%32))+uint32(_consts[26])))
	cF = int32(uint32(cE)>>(uint(c)%32)) ^ fU
	fV = *(*int32)(unsafe.Add(a, uint32(cF&d<<(uint(e)%32))+uint32(_consts[26])))
	cG = int32(uint32(cF)>>(uint(c)%32)) ^ fV
	fW = *(*int32)(unsafe.Add(a, uint32(cG&d<<(uint(e)%32))+uint32(_consts[26])))
	cH = fR ^ (fW ^ cA) ^ int32(uint32(cG)>>(uint(c)%32))
	fX = *(*int32)(unsafe.Add(a, uint32(cH&d<<(uint(e)%32))+uint32(_consts[26])))
	cI = int32(uint32(cH)>>(uint(c)%32)) ^ fX
	fY = *(*int32)(unsafe.Add(a, uint32(cI&d<<(uint(e)%32))+uint32(_consts[26])))
	cJ = int32(uint32(cI)>>(uint(c)%32)) ^ fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cJ&d<<(uint(e)%32))+uint32(_consts[26])))
	cK = int32(uint32(cJ)>>(uint(c)%32)) ^ fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(cK&d<<(uint(e)%32))+uint32(_consts[26])))
	cL = fQ ^ (f0 ^ cz) ^ int32(uint32(cK)>>(uint(c)%32))
	f1 = *(*int32)(unsafe.Add(a, uint32(cL&d<<(uint(e)%32))+uint32(_consts[26])))
	cM = int32(uint32(cL)>>(uint(c)%32)) ^ f1
	f2 = *(*int32)(unsafe.Add(a, uint32(cM&d<<(uint(e)%32))+uint32(_consts[26])))
	cN = int32(uint32(cM)>>(uint(c)%32)) ^ f2
	f3 = *(*int32)(unsafe.Add(a, uint32(cN&d<<(uint(e)%32))+uint32(_consts[26])))
	cO = int32(uint32(cN)>>(uint(c)%32)) ^ f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cO&d<<(uint(e)%32))+uint32(_consts[26])))
	cP = fP ^ (f4 ^ cB) ^ int32(uint32(cO)>>(uint(c)%32))
	f5 = *(*int32)(unsafe.Add(a, uint32(cP&d<<(uint(e)%32))+uint32(_consts[26])))
	cQ = int32(uint32(cP)>>(uint(c)%32)) ^ f5
	f6 = *(*int32)(unsafe.Add(a, uint32(cQ&d<<(uint(e)%32))+uint32(_consts[26])))
	cR = int32(uint32(cQ)>>(uint(c)%32)) ^ f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cR&d<<(uint(e)%32))+uint32(_consts[26])))
	cS = int32(uint32(cR)>>(uint(c)%32)) ^ f7
	f8 = *(*int32)(unsafe.Add(a, uint32(cS&d<<(uint(e)%32))+uint32(_consts[26])))
	cT = fO ^ (f8 ^ cC) ^ int32(uint32(cS)>>(uint(c)%32))
	f9 = *(*int32)(unsafe.Add(a, uint32(cT&d<<(uint(e)%32))+uint32(_consts[26])))
	cU = int32(uint32(cT)>>(uint(c)%32)) ^ f9
	ga = *(*int32)(unsafe.Add(a, uint32(cU&d<<(uint(e)%32))+uint32(_consts[26])))
	cV = int32(uint32(cU)>>(uint(c)%32)) ^ ga
	gb = *(*int32)(unsafe.Add(a, uint32(cV&d<<(uint(e)%32))+uint32(_consts[26])))
	cW = int32(uint32(cV)>>(uint(c)%32)) ^ gb
	gc = *(*int32)(unsafe.Add(a, uint32(cW&d<<(uint(e)%32))+uint32(_consts[26])))
	bi = int32(uint32(cW)>>(uint(c)%32)) ^ gc
	bj = E + 20
	aE = J + bh*-20
	goto a7
j:
	I = bd
	C = cc
	J = cd
	goto c
k:
	I = bf
	C = ce
	J = cf
	goto c
l:
	I = bg
	C = ch
	J = ci
	goto c
bc:
	cy = I
	E = C
	cz = o
	cA = o
	cB = o
	cC = o
	goto be
a8:
	bk = bi
	l = bj
	cX = aE
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = 255
	p = 2
	ge = *(*int32)(unsafe.Add(a, uint32((gd^bk)&x<<(uint(p)%32))+uint32(_consts[26])))
	n = 8
	cY = ge ^ int32(uint32(bk)>>(uint(n)%32))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	gg = *(*int32)(unsafe.Add(a, uint32((gf^cY)&x<<(uint(p)%32))+uint32(_consts[26])))
	cZ = int32(uint32(cY)>>(uint(n)%32)) ^ gg
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l+p))))
	gi = *(*int32)(unsafe.Add(a, uint32((gh^cZ)&x<<(uint(p)%32))+uint32(_consts[26])))
	c0 = int32(uint32(cZ)>>(uint(n)%32)) ^ gi
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	gk = *(*int32)(unsafe.Add(a, uint32((gj^c0)&x<<(uint(p)%32))+uint32(_consts[26])))
	c1 = int32(uint32(c0)>>(uint(n)%32)) ^ gk
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	gm = *(*int32)(unsafe.Add(a, uint32((gl^c1)&x<<(uint(p)%32))+uint32(_consts[26])))
	c2 = int32(uint32(c1)>>(uint(n)%32)) ^ gm
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	gp = *(*int32)(unsafe.Add(a, uint32((gn^c2)&x<<(uint(p)%32))+uint32(_consts[26])))
	c3 = int32(uint32(c2)>>(uint(n)%32)) ^ gp
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	gr = *(*int32)(unsafe.Add(a, uint32((gq^c3)&x<<(uint(p)%32))+uint32(_consts[26])))
	c4 = int32(uint32(c3)>>(uint(n)%32)) ^ gr
	c5 = 7
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l+c5))))
	gt = *(*int32)(unsafe.Add(a, uint32((gs^c4)&x<<(uint(p)%32))+uint32(_consts[26])))
	c6 = int32(uint32(c4)>>(uint(n)%32)) ^ gt
	c7 = l + n
	bl = cX - n
	if uint32(c5) < uint32(bl) {
		bk = c6
		l = c7
		cX = bl
		goto bf
	}
	aF = c6
	y = c7
	z = bl
	goto a9
ah:
	aG = 0
	gJ = m.G1
	if gJ == 2 {
		goto bg
	}
	W = k
	q = w
	bv = aG
	da = aG
	bw = aG
bh:
	gT = m.G1
	if gT == 2 {
		goto bi
	}
	X = aG
bj:
	g0 = m.G1
	if g0 == 0 {
		goto bk
	}
	Y = da
bl:
	g2 = m.G1
	if g2 == 0 {
		goto bm
	}
	aH = W
bn:
	g4 = m.G1
	db = 0
	if base.B2i32(g4 == db)|base.B2i32(X == db) != 0 {
		goto bo
	}
	dc = aH
bp:
	g7 = m.G1
	if g7 == 0 {
		goto bq
	}
	F = dc
br:
	g8 = m.G1
	if g8 == 0 {
		goto bs
	}
	aI = bv
	Z = bw
bt:
	g9 = m.G1
	if g9 == 0 {
		goto bu
	}
	aJ = aI
bv:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(X == 1) != 0 {
		goto bw
	}
	aa = q
bx:
	hd = m.G1
	if hd == 0 {
		goto by
	}
	aK = F
bz:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(X == 2) != 0 {
		goto bA
	}
	dh = aK
bB:
	hi = m.G1
	if hi == 0 {
		goto bC
	}
	K = dh
	aL = aa
	bx = aJ
m:
	hj = m.G1
	if hj == 0 {
		goto bD
	}
	aM = K
	by = bx
	bz = Z
bE:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(X == 3) != 0 {
		goto bF
	}
	di = aM
bG:
	hq = m.G1
	if hq == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hA = m.G1
	if hA == 1 {
		r = k
		s = bt
		t = w
		u = bu
		v = 7
		goto a
	}
	ac = aS
	goto ai
bg:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 20
	gN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(V)))
	gP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(V)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = gO
	q = gS
	bv = gP
	da = gQ
	bw = gR
	goto bh
e:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = aR
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aQ
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 20
	aS = 0
	goto d
bi:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	X = gZ
	goto bj
bk:
	g1 = *(*int32)(unsafe.Add(a, uint32(W)+136))
	Y = g1
	goto bl
bm:
	if Y != 0 {
		F = W
		goto br
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(W)+132))
	aH = g3
	goto bn
bo:
	m.StepsLeft = b - 1
	g5 = Fn3597(m, q, aH)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		aN = aH
		aO = q
		aP = bv
		aQ = bw
		aR = 0
		goto e
	}
	dc = g5
	goto bp
bq:
	aS = q
	goto d
bs:
	dd = *(*int32)(unsafe.Add(a, uint32(F)+140))
	aI = base.B2i32(dd == 0)
	Z = dd
	goto bt
bu:
	if aI != 0 {
		K = F
		aL = q
		bx = aI
		goto m
	}
	m.StepsLeft = b - 1
	de = Fn3564(m, Y)
	a = m.M
	b = m.StepsLeft
	df = base.B2i32(de == 0)
	if de == 0 {
		K = F
		aL = q
		bx = df
		goto m
	}
	aJ = df
	goto bv
bw:
	m.StepsLeft = b - 1
	hb = Fn8352(m, Z, q)
	a = m.M
	b = m.StepsLeft
	dg = 1
	hc = m.G1
	if hc == dg {
		aN = F
		aO = q
		aP = aJ
		aQ = Z
		aR = dg
		goto e
	}
	aa = hb
	goto bx
by:
	he = *(*int32)(unsafe.Add(a, uint32(F)+132))
	aK = he
	goto bz
bA:
	m.StepsLeft = b - 1
	hg = Fn3597(m, aa, aK)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		aN = aK
		aO = aa
		aP = aJ
		aQ = Z
		aR = 2
		goto e
	}
	dh = hg
	goto bB
bC:
	aS = aa
	goto d
bD:
	hk = *(*int32)(unsafe.Add(a, uint32(K)+132))
	hl = *(*int32)(unsafe.Add(a, uint32(K)+116))
	hm = *(*int32)(unsafe.Add(a, uint32(K)+144))
	aM = hm
	by = hl
	bz = hk
	goto bE
bF:
	m.StepsLeft = b - 1
	ho = Fn7555(m, aL, Y, bz, by, aM)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		aN = aM
		aO = aL
		aP = by
		aQ = bz
		aR = 3
		goto e
	}
	di = ho
	goto bG
bH:
	aS = di
	goto d
aj:
	m.StepsLeft = b - 1
	hD = Fn7597(m, h, ac)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		r = k
		s = ac
		t = w
		u = bu
		v = 8
		goto a
	}
	dj = hD
	goto ak
al:
	m.StepsLeft = b
	return bA
}
func Fn1408(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bS, bT, bU, bV, bW, n, bX, bY, bZ, b0, b1, b2, b3, d, aP int32
	var aQ, aR, aS, aT, aU, b4, b5, b6, b7, b8, b9, ca, o, cb, cc, aV int32
	var aW, c, Z, t, aa, ab, p, cd, as, aX, aY, ce, cf, aZ, g, a0 int32
	var cg, h, ch, a1, I, a2, a3, J, ci, a4, K, a5, a6, L, cj, at int32
	var N, a7, a8, O, ck, a9, ba, e, f, j, cl, ac, au, cm, bb, bc int32
	var bd, be, av, aw, ad, u, v, ae, bf, cn, bg, bh, bi, af, ag, w int32
	var x, co, ax, cp, cq, bj, P, ah, cr, bk, cs, ct, Q, cu, cv, bl int32
	var bm, ay, bn, cw, cx, az, ai, cy, bo, q, r, i, aj, k, cz, bp int32
	var cA, R, cB, cC, cD, cE, cF, S, cG, cH, cI, cJ, cK, ak, bq, br int32
	var bs, bt, cL, cM, cN, cO, cP, cQ, cR, al, cS, cT, bu, bv, bw, aA int32
	var cU, cV, T, U, V, am, cW, bx, an, cX, by, cY, cZ, W, c0, bz int32
	var y, bA, c1, bB, ao, c2, c3, bC, c4, z, c5, aB, c6, bD, c7, c8 int32
	var aC, c9, da, bE, db, aD, aE, aF, aG, dc, dd, de, df, dg, dh, X int32
	var di, dj, dk, bF, bG, dl, A, dm, dn, do, dp, bH, dq, ap, aq, Y int32
	var dr, ds, dt, aH, du, bI, aI, bJ, bK, bL, dv, aJ, aK, aL, aM, aN int32
	var dw, dx, ar, dy, dz, dA, bM, bN, bO, bP, bQ, bR, dB, dC, aO, dD int32
	var dE, dF, B, C, D, E, F, G, H, dG, dH, dI, dJ, dK, dL, s int32
	var dM, dN, dO int32
	l = 0
	bS = m.G1
	if bS == 2 {
		goto k
	}
	d = l0
	aP = l
	aQ = l
	aR = l
	aS = l
	aT = l
	aU = l
l:
	b4 = m.G1
	if b4 == 2 {
		goto m
	}
	o = l
n:
	cb = m.G1
	if cb == 0 {
		goto o
	}
	aW = aQ
	c = aR
p:
	Z = aP
	t = aW
	aa = aS
	ab = aT
	p = aU
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto q
	}
	af = Z
	ag = t
	w = aa
	x = ab
r:
	co = m.G1
	if co == 0 {
		goto s
	}
	P = af
	ah = ag
t:
	cr = m.G1
	bk = 0
	if base.B2i32(cr == bk)|base.B2i32(o == bk) != 0 {
		goto u
	}
	Q = ah
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	q = P
	r = Q
	i = w
	aj = x
	k = p
x:
	cz = m.G1
	bp = 0
	if k&base.B2i32(cz == bp) == bp {
		goto y
	}
	aq = q
	Y = aj
z:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(o == 3) != 0 {
		goto A
	}
	aH = aq
B:
	du = m.G1
	if du == 0 {
		Z = aH
		t = r
		aa = i
		ab = Y
		p = k
		goto d
	}
	bI = aH
	aI = r
	bJ = i
	bK = Y
	bL = k
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	aJ = bI
	aK = aI
	aL = bJ
	aM = bK
	aN = bL
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	ar = d
G:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(o == 4) != 0 {
		goto H
	}
I:
	dA = m.G1
	if dA == 0 {
		goto J
	}
	bM = ar
	bN = aJ
	bO = aK
	bP = aL
	bQ = aM
	bR = aN
K:
	dB = m.G1
	if dB == 0 {
		goto L
	}
	aO = bM
M:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(o == 5) != 0 {
		goto N
	}
O:
	dF = m.G1
	if dF == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = bX
	aP = b3
	aQ = bY
	aR = bZ
	aS = b0
	aT = b1
	aU = b2
	goto l
b:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = H
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = G
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 28
	m.StepsLeft = b
	return 0
m:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	o = ca
	goto n
o:
	cc = m.G0
	aV = cc - 32
	m.G0 = aV
	aW = 0
	c = aV
	goto p
q:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = as + 16
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	ce = base.B2i32(aY&32 == 0)
	if aY&32 == 0 {
		goto Q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = cf
R:
	g = aZ + t
	a0 = 0
	cg = *(*int32)(unsafe.Add(a, uint32(as)+12))
	h = cg - t
	if g&3 == a0 {
		goto f
	}
	if h == 0 {
		goto f
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ch == 0 {
		goto S
	}
	a1 = 1
	I = h - a1
	a2 = 0
	a3 = base.B2i32(I != a2)
	J = g + a1
	if J&3 == a2 {
		e = J
		f = I
		j = a3
		goto a
	}
	if I == 0 {
		e = J
		f = I
		j = a3
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ci == 0 {
		u = J
		v = I
		goto c
	}
	a4 = 2
	K = h - a4
	a5 = 0
	a6 = base.B2i32(K != a5)
	L = g + a4
	if L&3 == a5 {
		e = L
		f = K
		j = a6
		goto a
	}
	if K == 0 {
		e = L
		f = K
		j = a6
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cj == 0 {
		u = L
		v = K
		goto c
	}
	at = 3
	N = h - at
	a7 = 0
	a8 = base.B2i32(N != a7)
	O = g + at
	if O&at == a7 {
		e = O
		f = N
		j = a8
		goto a
	}
	if N == 0 {
		e = O
		f = N
		j = a8
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ck == 0 {
		u = O
		v = N
		goto c
	}
	a9 = 4
	ba = h - a9
	e = g + a9
	f = ba
	j = base.B2i32(ba != 0)
a:
	if j == 0 {
		goto g
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cl == 0 {
		aw = e
		ad = f
		goto h
	}
	if uint32(f) < 4 {
		aw = e
		ad = f
		goto h
	}
	ac = e
	au = f
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	bb = cm ^ 0
	bc = -2139062144
	if (16843008-bb|bb)&bc != bc {
		u = ac
		v = au
		goto c
	}
	bd = 4
	be = ac + bd
	av = au - bd
	if 3 < uint32(av) {
		ac = be
		au = av
		goto T
	}
	aw = be
	ad = av
h:
	if ad == 0 {
		goto g
	}
	u = aw
	v = ad
c:
	ae = u
	bf = v
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if 0 == cn {
		goto V
	}
	bg = 1
	bh = bf - bg
	if bh != 0 {
		ae = ae + bg
		bf = bh
		goto U
	}
g:
	bi = 0
W:
	af = h
	ag = bi
	w = g
	x = ce
	goto r
Q:
	aZ = aX
	goto R
f:
	e = g
	f = h
	j = base.B2i32(h != a0)
	goto a
S:
	u = g
	v = h
	goto c
V:
	bi = ae
	goto W
s:
	if ag != 0 {
		bI = af
		aI = ag
		bJ = w
		bK = x
		bL = p
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if ax == 10 {
		aJ = af
		aK = ax
		aL = w
		aM = x
		aN = p
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 8589938689
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	cp = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	cq = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cq
	bj = c + 20
	P = bj
	ah = bj
	goto t
u:
	m.StepsLeft = b - 1
	cs = Fn4145(m, 938, P, 939, ah, c)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		B = d
		C = P
		D = ah
		E = w
		F = x
		G = p
		H = 0
		goto b
	}
	Q = cs
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	if Q == 2 {
		bM = d
		bN = P
		bO = Q
		bP = w
		bQ = x
		bR = p
		goto K
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	bm = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + bm
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = ay + bm
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if cw&32 != 0 {
		goto X
	}
	az = bn
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	cy = base.B2i32(ai <= 0)
	if ai <= 0 {
		Z = ai
		t = bl
		aa = az
		ab = cy
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = ai
	r = bl
	i = az
	aj = bo
	k = base.B2i32(bo != 2)
	goto x
X:
	cx = *(*int32)(unsafe.Add(a, uint32(bn)))
	az = cx
	goto Y
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(o == 1) != 0 {
		goto Z
	}
	A = aj
aa:
	dm = m.G1
	if dm == 0 {
		goto ab
	}
ac:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(o == 2) != 0 {
		goto ad
	}
	bH = q
ae:
	dq = m.G1
	if dq == 0 {
		goto af
	}
	aq = bH
	Y = A
	goto z
Z:
	R = 0
	cB = m.G1
	if cB == 2 {
		goto ag
	}
	ak = q
	bq = R
	br = R
	bs = R
	bt = R
ah:
	cL = m.G1
	if cL == 2 {
		goto ai
	}
	al = R
aj:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
	T = bq
	U = br
	V = bs
	am = bt
al:
	cW = m.G1
	if cW == 0 {
		goto am
	}
	an = ak
an:
	cX = m.G1
	by = 0
	if base.B2i32(cX == by)|base.B2i32(al == by) != 0 {
		goto ao
	}
	W = T
ap:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
	y = an
	bA = W
ar:
	c1 = m.G1
	if c1 == 0 {
		goto as
	}
	ao = bA
at:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(al == 1) != 0 {
		goto au
	}
	z = ao
av:
	c5 = m.G1
	if c5 == 0 {
		goto aw
	}
	aB = U
ax:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(al == 2) != 0 {
		goto ay
	}
	aC = y
az:
	c9 = m.G1
	if c9 == 0 {
		goto aA
	}
aB:
	bE = z
aC:
	db = m.G1
	if db == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bG = 1
	dl = m.G1
	if dl == bG {
		B = d
		C = q
		D = r
		E = i
		F = aj
		G = k
		H = bG
		goto b
	}
	A = bF
	goto aa
ag:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 20
	cF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	cH = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ak = cG
	bq = cK
	br = cH
	bs = cI
	bt = cJ
	goto ah
e:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aG
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aD
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = am
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	bF = 0
	goto i
ai:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	al = cR
	goto aj
ak:
	cT = m.G0
	bu = cT - 16
	m.G0 = bu
	bv = ak + 17
	bw = 24
	if uint32(bw) < uint32(bv) {
		goto aE
	}
	aA = bw
aF:
	m.StepsLeft = b - 1
	cU = Fn4578(m, aA)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, _consts[5]))
	T = base.B2i32(cU == 0)
	U = aA
	V = bu
	am = cV
	goto al
aE:
	aA = bv
	goto aF
am:
	if T != 0 {
		y = ak
		bA = T
		goto ar
	}
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bx
	an = bx
	goto an
ao:
	m.StepsLeft = b - 1
	cY = Fn4461(m, an, am, 5, U)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aD = an
		aE = T
		aF = U
		aG = 0
		goto e
	}
	W = cY
	goto ap
aq:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(W+16))) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(W+12))) = bz
	bE = W
	goto aC
as:
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bB
	ao = bB
	goto at
au:
	m.StepsLeft = b - 1
	c3 = Fn4461(m, ao, am, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bC = 1
	c4 = m.G1
	if c4 == bC {
		aD = y
		aE = ao
		aF = U
		aG = bC
		goto e
	}
	z = c3
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(z+20))) = y
	*(*int64)(unsafe.Add(a, uint32(z+12))) = 0
	aB = z + 16
	goto ax
ay:
	bD = 1
	m.StepsLeft = b - 1
	c7 = Fn4616(m, y, bD)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == bD {
		aD = y
		aE = z
		aF = aB
		aG = 2
		goto e
	}
	aC = c7
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(da)
	goto aB
aD:
	m.G0 = V + 16
	bF = bE
	goto i
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	goto ac
ad:
	m.StepsLeft = b - 1
	do = Fn7564(m, A, i, q)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		B = d
		C = q
		D = r
		E = i
		F = A
		G = k
		H = 2
		goto b
	}
	bH = do
	goto ae
af:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ap == 0 {
		goto j
	}
	if ap&3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = 0
j:
	Z = ap
	t = r
	aa = i
	ab = A
	p = k
	goto d
A:
	m.StepsLeft = b - 1
	ds = Fn7564(m, Y, i, aq)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		B = d
		C = aq
		D = r
		E = i
		F = Y
		G = k
		H = 3
		goto b
	}
	aH = ds
	goto B
D:
	m.G0 = c + 32
	m.StepsLeft = b
	return aI
F:
	dx = *(*int32)(unsafe.Add(a, _consts[33]))
	ar = dx
	goto G
H:
	m.StepsLeft = b - 1
	Fn3992(m, ar, 16860108, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		B = ar
		C = aJ
		D = aK
		E = aL
		F = aM
		G = aN
		H = 4
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dC = *(*int32)(unsafe.Add(a, _consts[33]))
	aO = dC
	goto M
N:
	m.StepsLeft = b - 1
	Fn3992(m, aO, 16879712, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		B = aO
		C = bN
		D = bO
		E = bP
		F = bQ
		G = bR
		H = 5
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cb = *(*int32)(unsafe.Add(a, _consts[16]))
	S = cb
	goto ab
ac:
	an = 1
	m.StepsLeft = b - 1
	cd = Fn3251(m, S, an, an)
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
	ct = Fn8624(m, C, B, 2, d)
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
	cT = Fn4578(m, aq)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, _consts[5]))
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
	cX = Fn4461(m, Z, Y, 5, G)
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
	c2 = Fn4461(m, aa, Y, 8197, 24)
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
	c6 = Fn4616(m, o, ba)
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
	dG = *(*int32)(unsafe.Add(a, _consts[16]))
	ad = dG
	goto aT
aU:
	az = 1
	m.StepsLeft = b - 1
	dI = Fn3251(m, ad, az, az)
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
	d0 = Fn8624(m, O, L, 2, af)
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
	d7 = Fn7564(m, j, aC, ah)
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
func Fn1514(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bo, bp, bq, br, bs, q, bt, bu, bv, bw, bx, by, bz, c, ar int32
	var y, as, f, z, A, bA, bB, bC, bD, bE, bF, bG, e, bH, bI, at int32
	var t, u, bJ, bK, au, av, ab, R, r, bL, B, aw, ac, ad, ae, bM int32
	var ax, bN, bO, C, D, bP, ay, az, S, aA, aB, aC, af, d, bQ, aD int32
	var bR, bS, bT, bU, bV, bW, bX, aE, bY, bZ, b0, b1, b2, b3, b4, aF int32
	var b5, b6, T, b7, aG, b8, b9, ag, ca, cb, cc, cd, ce, cf, aH, cg int32
	var ch, ci, cj, ck, aI, aJ, cl, g, cm, cn, U, co, aK, aL, E, F int32
	var aM, V, cp, cq, cr, aN, G, aO, aP, cs, ct, cu, cv, aQ, W, aR int32
	var aS, aT, aU, aV, v, H, I, cw, cx, aW, J, aX, aY, cy, ah, cz int32
	var cA, cB, cC, cD, aZ, cE, cF, w, a0, cG, cH, cI, cJ, cK, cL, cM int32
	var ai, cN, a1, X, a2, cO, Y, cP, a3, cQ, cR, aj, cS, K, a4, cT int32
	var cU, ak, cV, cW, a5, cX, a6, cY, a7, a8, a9, cZ, c0, c1, c2, c3 int32
	var c4, ba, c5, c6, c7, al, c8, am, c9, an, da, bb, db, dc, dd, de int32
	var df, dg, dh, bc, di, dj, dk, dl, dm, dn, do, bd, dp, dq, Z, dr int32
	var be, ds, dt, ao, du, dv, dw, dx, dy, dz, bf, dA, dB, dC, dD, dE int32
	var bg, dF, bh, aa, dG, dH, dI, dJ, ap, dK, x, L, N, O, P, Q int32
	var dL, dM, dN, bi, bj, bk, bl, bm, bn, dO, dP, aq, dQ, dR, dS, h int32
	var i, j, k, l, n, o, dT, dU, dV, dW, dX, dY, s, dZ, d0, d1 int32
	_ = ct
	p = 0
	bo = m.G1
	if bo == 2 {
		goto g
	}
	c = l0
	ar = p
	y = p
	as = p
	f = p
	z = p
	A = p
h:
	bA = m.G1
	if bA == 2 {
		goto i
	}
	e = p
j:
	bH = m.G1
	if bH == 0 {
		goto k
	}
	t = ar
	u = as
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	ab = t
	R = y
	r = z
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	ad = ab
	ae = A
p:
	bM = m.G1
	ax = 0
	if base.B2i32(bM == ax)|base.B2i32(e == ax) != 0 {
		goto q
	}
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	C = ad
	D = ae
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	af = c
	d = R
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	g = f
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	U = af
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	aK = U
	aL = C
B:
	E = aK
	F = aL
	aM = r
	V = D
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = m.G1
	cq = m.G1
	if cq != 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(cr+E)))
	G = aN
	aO = base.B2i32(aN == 2)
E:
	if aO != 0 {
		goto F
	}
	aP = 1
G:
	if aP != 0 {
		goto H
	}
I:
	cv = m.G1
	if cv == 0 {
		goto J
	}
	aS = E
	aT = F
	aU = V
K:
	aV = aS
	v = aT
	H = G
	I = aU
L:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aW
	aX = base.B2i32(aW&-3 == 0)
N:
	if aX != 0 {
		goto O
	}
	aY = 1
P:
	if aY != 0 {
		goto Q
	}
	an = J
R:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	bh = an
T:
	aa = bh
U:
	dG = m.G1
	if dG == 0 {
		goto V
	}
W:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
	ap = aa
Y:
	dK = m.G1
	if dK == 0 {
		goto Z
	}
	x = ap
	L = v
	N = d
	O = g
	P = H
	Q = I
b:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	dN = m.G1
	if dN == 0 {
		goto ac
	}
	bi = x
	bj = L
	bk = N
	bl = O
	bm = P
	bn = Q
ad:
	dO = m.G1
	if dO == 0 {
		goto ae
	}
	aq = bi
af:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	dS = m.G1
	if dS == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 28
	bs = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+16))
	by = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+24))
	c = bt
	ar = bu
	y = bv
	as = bw
	f = bz
	z = bx
	A = by
	goto h
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = o
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = k
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 28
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
	e = bG
	goto j
k:
	bI = m.G0
	at = bI - 16
	m.G0 = at
	t = base.B2i32(c == 0)
	u = at
	goto l
m:
	if t != 0 {
		x = c
		L = t
		N = y
		O = f
		P = z
		Q = A
		goto b
	}
	if c&3 != 0 {
		x = c
		L = t
		N = y
		O = f
		P = z
		Q = A
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK&31 != 12 {
		x = c
		L = t
		N = y
		O = f
		P = z
		Q = A
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = au & -2
	ab = av
	R = av
	r = au
	goto n
o:
	B = ab
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(B == 17923860)
	if B == 17923860 {
		C = B
		D = aw
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if ac != 0 {
		B = ac
		goto aj
	}
	ad = ac
	ae = aw
	goto p
q:
	m.StepsLeft = b - 1
	Fn4018(m, R, 17923860)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		h = c
		i = ad
		j = R
		k = f
		l = r
		n = ae
		o = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ay = c + 20
	az = r & 1
	if az == 0 {
		goto ak
	}
	aB = az
	aC = ay
al:
	af = aB
	d = aC
	goto v
ak:
	S = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = base.B2i32(S == 0)
	if S == 0 {
		bi = aA
		bj = C
		bk = S
		bl = f
		bm = r
		bn = D
		goto ad
	}
	aB = aA
	aC = S
	goto al
w:
	aD = 0
	bR = m.G1
	if bR == 2 {
		goto am
	}
	aE = aD
an:
	bY = m.G1
	if bY == 2 {
		goto ao
	}
	aF = aD
ap:
	b5 = m.G1
	if b5 == 0 {
		goto aq
	}
	T = aE
ar:
	b7 = m.G1
	aG = 0
	if base.B2i32(b7 == aG)|base.B2i32(aF == aG) != 0 {
		goto as
	}
	ag = T
at:
	ca = m.G1
	if ca == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = 1
	cl = m.G1
	if cl == aJ {
		h = af
		i = C
		j = d
		k = f
		l = r
		n = D
		o = aJ
		goto a
	}
	g = aI
	goto x
am:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aE = bX
	goto an
av:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + aH
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = T
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aH
	aI = 0
	goto d
ao:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aF = b4
	goto ap
aq:
	b6 = *(*int32)(unsafe.Add(a, _consts[34]))
	T = b6
	goto ar
as:
	m.StepsLeft = b - 1
	b8 = Fn4462(m, T, 8, 40)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto av
	}
	ag = b8
	goto at
au:
	*(*int64)(unsafe.Add(a, uint32(ag+12))) = 2
	aI = ag
	goto d
y:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = base.B2i32(cn == 0)
	goto z
A:
	if U != 0 {
		aV = U
		v = C
		H = r
		I = D
		goto L
	}
	aK = 4
	aL = -255
	goto B
D:
	G = aM
	aO = V
	goto E
F:
	aP = cp
	goto G
H:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 2) != 0 {
		goto aw
	}
ax:
	goto I
aw:
	m.StepsLeft = b - 1
	ct = Fn4774(m, g, F, G)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		h = E
		i = F
		j = d
		k = g
		l = G
		n = V
		o = 2
		goto a
	}
	goto ax
J:
	aQ = E + 4
	W = F + 2
	aR = base.B2i32(W != 257)
	if W != 257 {
		E = aQ
		F = W
		aM = G
		V = aR
		goto C
	}
	aS = aQ
	aT = W
	aU = aR
	goto K
M:
	J = aV
	aX = v
	goto N
O:
	aY = cw
	goto P
Q:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 3) != 0 {
		goto ay
	}
	am = J
az:
	c9 = m.G1
	if c9 == 0 {
		aa = am
		goto U
	}
	an = am
	goto R
ay:
	ah = 0
	cz = m.G1
	if cz == 2 {
		goto aA
	}
	w = J
	a0 = ah
aB:
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	ai = ah
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	X = a0
	a2 = ah
aF:
	cO = m.G1
	if cO == 0 {
		goto aG
	}
	Y = X
aH:
	cP = m.G1
	a3 = 0
	if base.B2i32(cP == a3)|base.B2i32(ai == a3) != 0 {
		goto aI
	}
	aj = w
aJ:
	cS = m.G1
	if cS == 0 {
		goto aK
	}
	K = aj
	a4 = Y
aL:
	cT = m.G1
	if cT == 0 {
		goto aM
	}
	ak = a4
aN:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ai == 1) != 0 {
		goto aO
	}
	a6 = K
aP:
	cY = m.G1
	if cY == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c8 = m.G1
	if c8 == 1 {
		h = J
		i = v
		j = d
		k = g
		l = H
		n = I
		o = 3
		goto a
	}
	am = al
	goto az
aA:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	w = cE
	a0 = cF
	goto aB
e:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a9
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a7
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	al = 0
	goto c
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ai = cM
	goto aD
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	X = a1
	a2 = a1 & 32768
	goto aF
aG:
	if a2 != 0 {
		K = w
		a4 = X
		goto aL
	}
	Y = int32(uint32(X)>>16) & 15
	goto aH
aI:
	m.StepsLeft = b - 1
	cQ = Fn4744(m, w, Y)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a7 = w
		a8 = Y
		a9 = 0
		goto e
	}
	aj = cQ
	goto aJ
aK:
	al = aj
	goto c
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(K+28)))
	ak = cU
	goto aN
aO:
	m.StepsLeft = b - 1
	cW = Fn4744(m, K, ak)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cX = m.G1
	if cX == a5 {
		a7 = K
		a8 = ak
		a9 = a5
		goto e
	}
	a6 = cW
	goto aP
aQ:
	al = a6
	goto c
S:
	bb = 0
	db = m.G1
	if db == 2 {
		goto aR
	}
	bc = bb
aS:
	di = m.G1
	if di == 2 {
		goto aT
	}
	bd = bb
aU:
	dp = m.G1
	if dp == 0 {
		goto aV
	}
	Z = bc
aW:
	dr = m.G1
	be = 0
	if base.B2i32(dr == be)|base.B2i32(bd == be) != 0 {
		goto aX
	}
	ao = Z
aY:
	du = m.G1
	if du == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dF = m.G1
	if dF == 1 {
		h = an
		i = v
		j = d
		k = g
		l = H
		n = I
		o = 4
		goto a
	}
	bh = bg
	goto T
aR:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bc = dh
	goto aS
a0:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bf
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = Z
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + bf
	bg = 0
	goto f
aT:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bd = do
	goto aU
aV:
	dq = *(*int32)(unsafe.Add(a, _consts[34]))
	Z = dq
	goto aW
aX:
	m.StepsLeft = b - 1
	ds = Fn4462(m, Z, 8, 40)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto a0
	}
	ao = ds
	goto aY
aZ:
	*(*int64)(unsafe.Add(a, uint32(ao+12))) = 2
	bg = ao
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	goto W
X:
	m.StepsLeft = b - 1
	dI = Fn3064(m, 2, u)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		h = aa
		i = v
		j = d
		k = g
		l = H
		n = I
		o = 5
		goto a
	}
	ap = dI
	goto Y
Z:
	m.G0 = u + 16
	m.StepsLeft = b
	return ap
aa:
	m.StepsLeft = b - 1
	Fn4019(m, x, 16778620)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		h = x
		i = L
		j = N
		k = O
		l = P
		n = Q
		o = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dP = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = dP
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3992(m, aq, 16797618, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		h = aq
		i = bj
		j = bk
		k = bl
		l = bm
		n = bn
		o = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if D == 17924116 {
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
	Fn4018(m, w, 17924116)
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
	Fn8600(m, c, 0, S)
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
	bo = Fn8587(m, bn)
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
	bF = *(*int32)(unsafe.Add(a, _consts[35]))
	H = bF
	goto as
at:
	ay = 0
	m.StepsLeft = b - 1
	bH = Fn6415(m, H, ay)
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
	Fn4466(m, f, i)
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
	aE = 1104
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
	Fn1555(m, L, K)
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
	Fn4019(m, f, 16873642)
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
	N = 16839122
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
	co = Fn7546(m, N)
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
	cr = Fn8434(m, O)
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
	Fn3992(m, ag, 16873530, 0)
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
func Fn2005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ar, as, at, au, av, d, aw, ax, ay, az, aA, aB, aC, aD, j int32
	var g, o, p, K, L, N, O, aE, aF, aG, aH, aI, aJ, aK, k, aL int32
	var aM, z, P, Q, aN, aO, R, aP, S, aQ, aR, aS, T, U, V, aT int32
	var q, l, e, A, B, aU, W, X, aV, aW, r, aX, Y, aY, b, C int32
	var h, aZ, a0, Z, aa, s, ab, a1, ac, D, a2, ad, a3, a4, E, a5 int32
	var a6, ae, a7, af, ag, ah, ai, a8, t, F, a9, n, aj, ba, ak, bb int32
	var bc, al, am, an, bd, ao, be, ap, aq, G, u, H, bf, I, bg, bh int32
	var J, bi, v, w, x, y, bj, bk, bl, bm, bn, bo, f, bp, bq, br int32
	i = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	j = l0
	g = l1
	o = l2
	p = l3
	K = i
	L = i
	N = i
	O = i
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	k = i
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	q = j
	l = K
	e = L
	A = N
	B = O
i:
	aU = m.G1
	W = 0
	if base.B2i32(aU == W)|base.B2i32(k == W) != 0 {
		goto j
	}
	r = q
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	b = r
	C = g
	h = l
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	D = C
o:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	E = D
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	t = E
	F = h
u:
	a9 = m.G1
	if a9|t == 0 {
		goto v
	}
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	al = b
	am = t
	an = F
y:
	bd = m.G1
	if bd == 0 {
		goto z
	}
	ap = al
	aq = am
A:
	G = ap
	u = aq
	H = an
b:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	I = G
C:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	J = I
c:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 32
	av = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = aw
	g = aD
	o = ax
	p = ay
	K = az
	L = aA
	N = aB
	O = aC
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = y
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 32
	m.StepsLeft = c
	return 0
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	k = aK
	goto g
h:
	aM = m.G0
	z = aM - 16
	m.G0 = z
	if 2 <= uint32(g) {
		goto G
	}
	U = 0
H:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)+220))
	q = V
	l = U
	e = z
	A = z + 12
	B = aT
	goto i
G:
	P = 2
	Q = g - P
	aN = *(*int32)(unsafe.Add(a, uint32(j)+40))
	aO = base.I32_div_u_s(aN, int32(5))
	R = 1
	aP = base.I32_rem_u_s(Q, aO+R)
	S = Q - aP
	aQ = *(*int32)(unsafe.Add(a, _consts[36]))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+36))
	aS = base.I32_div_u_s(aQ, aR)
	if S+R == aS {
		goto I
	}
	T = P
J:
	U = S + T
	goto H
I:
	T = 3
	goto J
j:
	X = 0
	m.StepsLeft = c - 1
	aV = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, l, A, X)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		v = q
		w = g
		x = l
		y = X
		goto a
	}
	r = aV
	goto k
l:
	if r != 0 {
		J = r
		goto c
	}
	Y = (l ^ -1 + g) * 5
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = aY
	C = Y
	h = base.B2i32(0 <= Y)
	goto m
n:
	if h != 0 {
		E = C
		goto s
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	Z = 0
	aa = base.B2i32(a0&32 == Z)
	if aa != Z {
		D = aa
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+144))
	*(*int32)(unsafe.Add(a, uint32(s)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+128))
	ac = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(s)+128)) = ac
	G = ac
	u = 75295
	H = ab
	goto b
p:
	m.StepsLeft = c - 1
	Fn1718(m, b)
	a = m.M
	c = m.StepsLeft
	ad = 1
	a3 = m.G1
	if a3 == ad {
		v = b
		w = D
		x = h
		y = ad
		goto a
	}
	goto q
r:
	G = b
	u = 75295
	H = h
	goto b
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = a6 + E
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(a7)
	if p != 0 {
		goto K
	}
	ai = h
L:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	t = base.B2i32(a8&32 == 0)
	F = ai
	goto u
K:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+1))
	ag = 16711935
	ah = base.I32_rotr(af&ag, int32(8))
	*(*int32)(unsafe.Add(a, uint32(p))) = ah | base.I32_rotr(af, int32(24))&ag
	ai = ah
	goto L
v:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+144))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	ba = *(*int32)(unsafe.Add(a, uint32(n)+128))
	ak = ba - 1
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = ak
	al = ak
	am = n
	an = aj
	goto y
w:
	m.StepsLeft = c - 1
	Fn1718(m, b)
	a = m.M
	c = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		v = b
		w = t
		x = F
		y = 2
		goto a
	}
	goto x
z:
	ao = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 250 < uint32((be-6)&255) {
		J = ao
		goto c
	}
	ap = ao
	aq = 75303
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = 16838025
	I = 11
	goto C
D:
	m.StepsLeft = c - 1
	Fn1657(m, 11, 16912874, e)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		v = I
		w = u
		x = H
		y = 3
		goto a
	}
	goto E
F:
	m.G0 = e + 16
	m.StepsLeft = c
	return J
}
func Fn2020(m *base.Module, l0 int32, l1 int32) {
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
	Fn1662(m, b, d)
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
	av = *(*int32)(unsafe.Add(a, _consts[37]))
	s = base.B2i32(av == 0)
	goto s
t:
	if s != 0 {
		L = s
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, _consts[39]))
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
	aC = 18698216
	aD = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = aD - B
	aE = 18698252
	aF = *(*int32)(unsafe.Add(a, _consts[41]))
	J = aF - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = J
	K = J
	goto y
A:
	aH = *(*int32)(unsafe.Add(a, _consts[38]))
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
	Fn1662(m, b, e)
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
	aW = *(*int32)(unsafe.Add(a, _consts[37]))
	v = base.B2i32(aW == 0)
	goto O
P:
	if v != 0 {
		R = v
		goto V
	}
	aY = *(*int32)(unsafe.Add(a, _consts[39]))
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
	a3 = 18698216
	a4 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = a4 - C
	a5 = 18698252
	a6 = *(*int32)(unsafe.Add(a, _consts[41]))
	P = a6 - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = P
	Q = P
	goto U
W:
	a8 = *(*int32)(unsafe.Add(a, _consts[38]))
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
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var k, f, d, g, l, an, ao, ap, x, a1, a2, a3, a4, a5, a6, a7 int32
	var r, a8, a9, aq, ba, y, N, c, bb, bc, ar, bd, be, as, bf, bg int32
	var bh, O, P, Q, bi, at, bj, R, z, A, bk, bl, S, bm, bn, bo int32
	var au, bp, B, C, D, T, bq, av, br, ac, bs, bt, bu, bv, bw, n int32
	var bx, by, bz, bA, bB, bC, bD, h, U, V, W, X, ad, aw, bE, bF int32
	var bG, bH, bI, bJ, bK, ax, bL, bM, ay, bN, Y, az, aA, bO, aB, bP int32
	var bQ, ae, bR, Z, bS, bT, o, af, ag, bU, bV, bW, bX, aC, bY, bZ int32
	var b0, b1, b2, b3, b4, p, b5, b6, b7, aD, aE, b8, aF, b9, ah, ca int32
	var cb, q, cc, cd, s, ai, aG, aH, ce, aj, aI, aa, cf, aJ, ab, aK int32
	var cg, ch, t, u, v, E, ci, aL, cj, ck, cl, ak, cm, cn, co, al int32
	var cp, cq, j, am, aM, cr, cs, F, G, H, I, J, K, L, ct, cu int32
	var cv, cw, cx, cy, i, cz, cA, cB int32
	w = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	k = l0
	f = l1
	d = l2
	g = l3
	l = l4
	an = w
	ao = w
	ap = w
	x = w
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	r = w
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	y = an
	N = ao
	c = ap
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	O = y
	P = N
	Q = x
m:
	bi = m.G1
	at = 0
	if base.B2i32(bi == at)|base.B2i32(r == at) != 0 {
		goto n
	}
o:
	R = O
	z = P
	A = Q
b:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	S = R
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	B = k
	C = g
	D = S
	T = z
s:
	bq = m.G1
	if T != 0 {
		goto t
	}
	av = 1
u:
	if av != 0 {
		goto v
	}
	ah = B
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	s = ah
	ai = C
	aG = D
	aH = T
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	t = ai
	u = aG
	v = aH
	E = A
A:
	ci = m.G1
	if E != 0 {
		goto B
	}
	aL = 1
C:
	if aL != 0 {
		goto D
	}
	al = f
E:
	cp = m.G1
	if cp == 0 {
		goto F
	}
	aM = t
G:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(r == 4) != 0 {
		goto H
	}
c:
	m.StepsLeft = b
	return
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = aS
	f = a0
	d = aT
	g = aU
	l = aV
	an = aW
	ao = aX
	ap = aY
	x = aZ
	goto g
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = L
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 36
	m.StepsLeft = b
	return
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	r = a7
	goto i
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+91)))
	y = aq
	N = ba
	c = a9
	goto k
l:
	if N != 0 {
		R = y
		z = N
		A = x
		goto b
	}
	bc = base.B2i32(d == 1)
	if d == 1 {
		R = y
		z = bc
		A = x
		goto b
	}
	ar = d << 4
	bd = *(*int32)(unsafe.Add(a, uint32(y)+16))
	be = *(*int32)(unsafe.Add(a, uint32(ar+bd)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(be)+9)))
	bf = base.B2i32(as == 0)
	if as == 0 {
		R = bf
		z = ar
		A = x
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	O = bh
	P = base.B2i32(l == 114)
	Q = bg
	goto m
n:
	m.StepsLeft = b - 1
	Fn2457(m, k, d, O, P, Q)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		F = k
		G = f
		H = g
		I = O
		J = P
		K = Q
		L = 0
		goto a
	}
	goto o
p:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	S = bl & 128
	goto q
r:
	if S != 0 {
		s = k
		ai = g
		aG = S
		aH = z
		goto y
	}
	bn = int32(*(*int16)(unsafe.Add(a, uint32(g)+36)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+112))
	B = bn
	C = au
	D = bo
	T = base.B2i32(au < bp)
	goto s
t:
	av = bq
	goto u
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 1) != 0 {
		goto I
	}
	aF = B
J:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	ah = aF
	goto w
I:
	ac = 0
	bs = m.G1
	if bs == 2 {
		goto L
	}
	h = c
	U = l
	V = f
	W = D
	X = d
	ad = B
	aw = ac
M:
	bE = m.G1
	if bE == 2 {
		goto N
	}
	ax = ac
O:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+108))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+112))
	Y = ay
	az = base.B2i32(ay < bN)
Q:
	if az != 0 {
		goto R
	}
	aA = 1
S:
	if aA != 0 {
		goto T
	}
	Z = Y
U:
	bS = m.G1
	if bS == 0 {
		goto V
	}
W:
	ag = Z
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = 1
	b8 = m.G1
	if b8 == aE {
		F = B
		G = f
		H = C
		I = D
		J = T
		K = A
		L = aE
		goto a
	}
	aF = aD
	goto J
L:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 28
	bw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	by = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	h = bx
	U = by
	V = bz
	W = bA
	X = bB
	ad = bC
	aw = bD
	goto M
Z:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = Y
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 28
	aD = 0
	goto d
N:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ax = bK
	goto O
P:
	Y = aw
	az = ac
	goto Q
R:
	aA = bL
	goto S
T:
	bO = m.G1
	aB = 0
	if base.B2i32(bO == aB)|base.B2i32(ax == aB) != 0 {
		goto aa
	}
	ae = Y
ab:
	bR = m.G1
	if bR == 0 {
		ag = ae
		goto X
	}
	Z = ae
	goto U
aa:
	m.StepsLeft = b - 1
	bP = Fn1857(m, h, U, V, W, X)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto Z
	}
	ae = bP
	goto ab
V:
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = Z + 1
	bT = *(*int32)(unsafe.Add(a, uint32(h)+104))
	o = bT + Z*20
	af = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = V
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(af)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(af)
	goto W
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+83)))
	if bW == 0 {
		goto ac
	}
ad:
	aD = ag
	goto d
ac:
	bX = *(*int32)(unsafe.Add(a, uint32(h)+104))
	aC = bX + ag*20
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = ad
	bY = 253
	*(*uint8)(unsafe.Add(a, uint32(aC)+1)) = uint8(bY)
	goto ad
K:
	m.StepsLeft = b
	return
x:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = C + 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	q = cb + C*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	cc = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(cc)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(l)
	cd = 253
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(cd)
	m.StepsLeft = b
	return
z:
	aj = 0
	aI = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aI == aj {
		ab = aj
		goto e
	}
	aa = aI
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+55)))
	if cf&3 == 2 {
		goto af
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aJ != 0 {
		aa = aJ
		goto ae
	}
	ab = aj
e:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	t = aK
	u = ab
	v = ch
	E = base.B2i32(aK < cg)
	goto A
af:
	ab = aa
	goto e
B:
	aL = ci
	goto C
D:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(r == 2) != 0 {
		goto ag
	}
	ak = f
ah:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(r == 3) != 0 {
		goto ai
	}
aj:
	co = m.G1
	if co == 0 {
		goto ak
	}
	al = ak
	goto E
ag:
	m.StepsLeft = b - 1
	ck = Fn1857(m, c, l, f, v, d)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		F = s
		G = f
		H = t
		I = u
		J = v
		K = E
		L = 2
		goto a
	}
	ak = ck
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2397(m, s, u)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		F = s
		G = ak
		H = t
		I = u
		J = v
		K = E
		L = 3
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b
	return
F:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = t + 1
	cq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j = cq + t*20
	am = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = al
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(am)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(am)
	aM = j
	goto G
H:
	m.StepsLeft = b - 1
	Fn2397(m, s, u)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		F = s
		G = al
		H = aM
		I = u
		J = v
		K = E
		L = 4
		goto a
	}
	goto c
	goto c
}
func Fn2470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, an int32
	var i, t, D, E, h, c, u, N, O, ao, ap, aq, ar, as, at, au int32
	var j, av, aw, ax, v, k, ay, P, az, aA, w, aB, Q, aC, f, aD int32
	var aE, aF, aG, aH, aI, x, n, l, aJ, R, aK, S, aL, aM, aN, aO int32
	var y, aP, aQ, z, aR, aS, aT, F, aU, aV, aW, aX, aY, T, U, V int32
	var G, aZ, a0, A, a1, a2, a3, B, H, g, a4, I, a5, W, J, a6 int32
	var a7, a8, a9, X, ba, bb, Y, K, bc, bd, o, p, q, r, s, be int32
	var bf, bg, bh, bi, bj, e, bk, bl, bm int32
	var bn, Z, L int64
	_, _, _ = aV, aX, a7
	C = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	i = l0
	t = l1
	D = l2
	E = l3
	h = l4
	c = l5
	u = l6
	N = C
	O = C
	Z = 0
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	j = C
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	v = N
	k = O
	L = Z
h:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(j == P) != 0 {
		goto i
	}
	w = v
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	x = i
	n = t
	l = w
l:
	aJ = m.G1
	if x != 0 {
		goto m
	}
	R = 1
n:
	if R != 0 {
		goto o
	}
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	y = x
r:
	aP = m.G1
	if aP == 0 {
		goto s
	}
	z = y
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	F = l
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	U = z
x:
	V = U
	G = F
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	A = V
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	a3 = m.G1
	if a3 == 0 {
		goto D
	}
	B = A
	H = n
	g = G
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	J = h
G:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
b:
	m.StepsLeft = b
	return
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 44
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bn = *(*int64)(unsafe.Add(a, uint32(d)+36))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = af
	t = an
	D = ag
	E = ah
	h = ai
	c = aj
	u = ak
	N = al
	O = am
	Z = bn
	goto d
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = s
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = L
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 44
	m.StepsLeft = b
	return
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	j = au
	goto f
g:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	v = ax
	k = aw
	L = base.I64_extend_i32_u(h<<2 + 28)
	goto h
i:
	m.StepsLeft = b - 1
	az = Fn1683(m, v, L)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		o = i
		p = t
		q = h
		r = v
		s = 0
		goto a
	}
	w = az
	goto j
k:
	if w != 0 {
		B = i
		H = t
		g = w
		goto E
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aC = base.B2i32(Q&16 == 0)
	if Q&16 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(aD) <= uint32(c) {
		goto K
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(aE) <= uint32(c) {
		goto L
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if !(uint32(c) < uint32(aG)) {
		aH = *(*int32)(unsafe.Add(a, uint32(f)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = aH
		*(*int32)(unsafe.Add(a, uint32(f)+360)) = c
		m.StepsLeft = b
		return
	}
K:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+552))
	x = base.B2i32(aI == 0)
	n = aC
	l = f
	goto l
L:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = c
	m.StepsLeft = b
	return
m:
	R = aJ
	goto n
o:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(j == 1) != 0 {
		goto M
	}
N:
	aM = m.G1
	if aM == 0 {
		goto O
	}
	goto p
M:
	m.StepsLeft = b - 1
	Fn1662(m, l, c)
	a = m.M
	b = m.StepsLeft
	S = 1
	aL = m.G1
	if aL == S {
		o = x
		p = n
		q = h
		r = l
		s = S
		goto a
	}
	goto N
O:
	m.StepsLeft = b
	return
q:
	aO = *(*int32)(unsafe.Add(a, _consts[37]))
	y = base.B2i32(aO == 0)
	goto r
s:
	if y != 0 {
		V = y
		G = l
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[39]))
	z = aQ
	goto t
u:
	m.StepsLeft = b - 1
	aS = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		o = z
		p = n
		q = h
		r = l
		s = 2
		goto a
	}
	F = aS
	goto v
w:
	aV = 18698216
	aW = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = aW - F
	aX = 18698252
	aY = *(*int32)(unsafe.Add(a, _consts[41]))
	T = aY - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = T
	U = T
	goto x
z:
	a0 = *(*int32)(unsafe.Add(a, _consts[38]))
	A = a0
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		o = A
		p = n
		q = h
		r = G
		s = 3
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return
F:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(h)
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a5
	if u != 0 {
		goto P
	}
	W = 67
Q:
	J = W
	goto G
P:
	W = 66
	goto Q
H:
	m.StepsLeft = b - 1
	a7 = Fn2288(m, k, J, H, D, E, g, -14)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		o = B
		p = H
		q = J
		r = g
		s = 4
		goto a
	}
	goto I
J:
	X = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if 0 < X {
		goto R
	}
S:
	Y = *(*int32)(unsafe.Add(a, uint32(B)+112))
	if Y != 0 {
		goto T
	}
	K = B
U:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(K)+27)))
	bd = bc | 2
	*(*uint16)(unsafe.Add(a, uint32(K)+27)) = uint16(bd)
	goto b
R:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+104))
	bb = u & 46
	*(*uint16)(unsafe.Add(a, uint32(ba+X*20-18))) = uint16(bb)
	goto S
T:
	K = Y
	goto U
}
func Fn2570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bh, bi, bj, bk, bl, c, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, P, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, bz, bA, bB, bC, bD, bE, bF, au, bG, av, aw, ax, ay, az, aA int32
	var Q, R, s, aB, aC, aD, g, S, T, aE, U, V, aF, bH, aG, bI int32
	var aH, t, u, W, bJ, bK, o, aI, v, f, w, x, y, bL, bM, z int32
	var bN, aJ, aK, aL, aM, aN, aO, j, X, Y, bO, aP, bP, bQ, A, Z int32
	var bR, aQ, bS, aa, B, C, bT, aR, ab, p, bU, ac, ad, ae, D, E int32
	var h, i, bV, aS, aT, bW, bX, F, bY, bZ, G, af, b0, b1, H, q int32
	var b2, b3, aU, b4, aV, b5, aW, r, k, l, n, b6, I, aX, aY, aZ int32
	var a0, J, K, L, N, O, b7, ag, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var b8, ah, a9, ba, bb, b9, bc, bd, ca, be, bf, bg, cb, cc, cd, ce int32
	var cf, cg, d, ch, ci, cj int32
	e = 0
	bh = m.G1
	if bh == 2 {
		goto f
	}
	P = l0
	ai = l1
	aj = l2
	ak = l3
	al = e
	am = e
	an = e
	ao = e
	ap = e
	aq = e
	ar = e
	as = e
	at = e
g:
	bz = m.G1
	if bz == 2 {
		goto h
	}
	au = e
i:
	bG = m.G1
	if bG == 0 {
		goto j
	}
	ax = al
	ay = ao
	az = ar
k:
	aA = P
	Q = ai
	R = aj
	s = ak
	aB = ax
	aC = am
	aD = an
	g = ay
	S = ap
	T = aq
	aE = az
	U = as
	V = at
	aF = au
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto m
	}
	t = aB
	u = aC
	W = aD
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	o = T
p:
	aI = t
	v = u
	f = W
	w = S
	x = U
	y = V
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL == 0 {
		goto r
	}
	z = aI
s:
	bN = m.G1
	if bN == 0 {
		goto t
	}
	aL = z
	aM = w
u:
	aN = aL
	aO = v
	j = aM
	X = x
	Y = y
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto w
	}
	A = aN
	Z = aO
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	D = A
	E = Z
	h = X
	i = Y
z:
	bV = m.G1
	aS = 0
	if base.B2i32(bV == aS)|base.B2i32(aF == aS) != 0 {
		goto A
	}
	F = D
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	H = F
	q = E
D:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(aF == 1) != 0 {
		goto E
	}
	aV = H
F:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	r = aV
	k = q
	l = h
	n = i
a:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	aZ = r
	a0 = j
I:
	J = aZ
	K = k
	L = a0
	N = l
	O = n
b:
	b7 = m.G1
	if b7 == 0 {
		goto J
	}
	a1 = f
K:
	a2 = J
	a3 = K
	a4 = a1
	a5 = L
	a6 = o
	a7 = N
	a8 = O
L:
	b8 = m.G1
	if b8 == 0 {
		goto M
	}
	bb = a2
N:
	b9 = m.G1
	if b9 != 0 {
		goto O
	}
	bc = 0
P:
	bd = bc
Q:
	ca = m.G1
	if ca == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 52
	bl = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = bm
	ai = by
	aj = bn
	ak = bo
	al = bp
	am = bq
	an = br
	ao = bs
	ap = bt
	aq = bu
	ar = bv
	as = bw
	at = bx
	goto g
c:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = bg
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = i
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 52
	m.StepsLeft = b
	return 0
h:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	au = bF
	goto i
j:
	av = m.G0
	aw = av - 32
	m.G0 = aw
	ax = av
	ay = aw
	az = P + 8
	goto k
m:
	aG = aE + s*48
	bI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	t = aG
	u = base.B2i32(aH == 0)
	W = aH
	goto n
o:
	if u != 0 {
		a2 = t
		a3 = u
		a4 = W
		a5 = S
		a6 = T
		a7 = U
		a8 = V
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	o = bK
	goto p
r:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+40))
	z = base.B2i32(bM == 0)
	goto s
t:
	if z != 0 {
		J = z
		K = v
		L = w
		N = x
		O = y
		goto b
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	aK = base.B2i32(aJ == 0)
	if aJ == 0 {
		J = aK
		K = v
		L = w
		N = x
		O = y
		goto b
	}
	aL = aK
	aM = 0
	goto u
w:
	aP = j << 1
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+bP))))
	A = base.B2i32(bQ != 65534)
	Z = aP
	goto x
y:
	if A != 0 {
		r = A
		k = Z
		l = X
		n = Y
		goto a
	}
	aQ = j << 4
	bS = *(*int32)(unsafe.Add(a, uint32(f)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(aQ+bS)+8))
	B = 0
	if R == B {
		ab = B
		goto d
	}
	C = R
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if bT&32 == 0 {
		ab = C
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aR != 0 {
		C = aR
		goto S
	}
	ab = 0
d:
	if aa == 0 {
		ad = aa
		ae = B
		goto e
	}
	p = aa
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if bU&32 == 0 {
		goto U
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ac != 0 {
		p = ac
		goto T
	}
	ad = ac
	ae = B
e:
	D = ab
	E = ad
	h = ae
	i = aQ
	goto z
U:
	ad = p
	ae = p
	goto e
A:
	aT = 0
	m.StepsLeft = b - 1
	bW = Fn2471(m, aT, D, h, o)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		be = D
		bf = E
		bg = aT
		goto c
	}
	F = bW
	goto B
C:
	if F != 0 {
		r = F
		k = E
		l = h
		n = i
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	G = *(*int32)(unsafe.Add(a, uint32(i+bZ)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1160
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1161
	af = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = af
	b0 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(b0)
	b1 = base.B2i32(G == af)
	if G == af {
		r = G
		k = b1
		l = h
		n = i
		goto a
	}
	H = G
	q = g + 4
	goto D
E:
	m.StepsLeft = b - 1
	b3 = Fn1843(m, q, H)
	a = m.M
	b = m.StepsLeft
	aU = 1
	b4 = m.G1
	if b4 == aU {
		be = H
		bf = q
		bg = aU
		goto c
	}
	aV = b3
	goto F
G:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	if aW != 0 {
		r = aW
		k = q
		l = h
		n = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = -2
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	bd = 1
	goto Q
H:
	I = j + 1
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	aY = base.B2i32(uint32(I) < uint32(aX))
	if uint32(I) < uint32(aX) {
		aN = aY
		aO = k
		j = I
		X = l
		Y = n
		goto v
	}
	aZ = aY
	a0 = I
	goto I
J:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ag != 0 {
		aI = J
		v = K
		f = ag
		w = L
		x = N
		y = O
		goto q
	}
	a1 = ag
	goto K
M:
	ah = s + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	ba = base.B2i32(ah < a9)
	if ah < a9 {
		s = ah
		aB = ba
		aC = a3
		aD = a4
		S = a5
		T = a6
		U = a7
		V = a8
		goto l
	}
	bb = ba
	goto N
O:
	bc = bb
	goto P
R:
	m.G0 = g + 32
	m.StepsLeft = b
	return bd
}
func Fn2957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, f, aD, aE, aF, aG, aH, aI, aJ, aK, i int32
	var j, e, c, aa, ab, ac, ad, aL, aM, aN, aO, aP, aQ, aR, k, aS int32
	var aT, ae, af, ag, ah, ai, z, aj, n, J, d, ak, aU, aV, al, aW int32
	var aX, o, p, aY, am, aZ, an, a0, a1, K, a2, ao, L, a3, a4, ap int32
	var a5, A, a6, a7, a8, aq, ar, N, q, r, a9, as, O, ba, at, bb int32
	var bc, bd, be, bf, bg, B, bh, C, D, bi, E, P, bj, au, Q, R int32
	var S, F, G, T, U, V, bk, bl, bm, W, X, av, aw, bn, Y, bo int32
	var bp, bq, br, bs, s, t, u, v, w, x, bt, bu, bv, bw, bx, by int32
	var g, bz, bA, bB int32
	var bC, Z, H, l, I, ax, y int64
	h = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	i = l0
	j = l1
	e = l2
	c = l3
	aa = h
	ab = h
	ac = h
	ad = h
	Z = 0
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	k = h
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	z = aa
	aj = h
	n = ab
	J = ac
	d = ad
	ak = h
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	o = z
	p = J
	l = Z
l:
	aY = m.G1
	if p != 0 {
		goto m
	}
	am = 1
n:
	if am != 0 {
		goto o
	}
	L = p
p:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	A = o
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	aq = n
	ar = L
t:
	N = A
	q = aq
	r = ar
	I = l
u:
	a9 = m.G1
	if a9 == 0 {
		goto v
	}
	O = N
w:
	ba = m.G1
	if e != 0 {
		goto x
	}
	at = 1
y:
	if at != 0 {
		goto z
	}
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	B = O
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	G = e
	T = c
	U = B
	V = r
E:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	bm = m.G1
	if bm == 0 {
		goto b
	}
	W = G
	X = T
	av = U
	aw = V
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	Y = W
J:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	bq = m.G1
	if bq == 0 {
		goto b
	}
c:
	br = m.G1
	if br == 0 {
		goto M
	}
b:
	bs = m.G1
	if bs == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 40
	aC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bC = *(*int64)(unsafe.Add(a, uint32(f)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	i = aD
	j = aE
	e = aF
	c = aG
	aa = aH
	ab = aK
	ac = aJ
	ad = aI
	Z = bC
	goto f
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = x
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 40
	m.StepsLeft = b
	return
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	k = aR
	goto h
i:
	aT = m.G0
	ae = aT - 32
	m.G0 = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+96))
	ai = ag + ah + 8
	z = af
	aj = base.B2i32(uint32(af) < uint32(ai))
	n = ah
	J = ag
	d = ae
	ak = ai
	goto j
k:
	if aj == 0 {
		goto P
	}
	if z != 0 {
		goto Q
	}
	al = 64
R:
	H = base.I64_extend_i32_s(al)
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(H) < uint64(base.I64_extend_i32_u(ak)) {
		H = H << 1
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, _consts[42]))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	o = aX
	p = aW
	l = H
	goto l
P:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	N = aV
	q = n
	r = J
	I = Z
	goto u
Q:
	al = z
	goto R
m:
	am = aY
	goto n
o:
	aZ = m.G1
	an = 0
	if base.B2i32(aZ == an)|base.B2i32(k == an) != 0 {
		goto T
	}
	K = p
U:
	a2 = m.G1
	if K != 0 {
		goto V
	}
	ao = 1
W:
	if ao == 0 {
		goto c
	}
	L = K
	goto p
T:
	m.StepsLeft = b - 1
	a0 = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		s = e
		t = c
		u = o
		v = n
		w = p
		y = l
		x = 0
		goto a
	}
	K = a0
	goto U
V:
	ao = a2
	goto W
q:
	m.StepsLeft = b - 1
	a4 = Fn1671(m, o, l)
	a = m.M
	b = m.StepsLeft
	ap = 1
	a5 = m.G1
	if a5 == ap {
		s = e
		t = c
		u = o
		v = n
		w = L
		y = l
		x = ap
		goto a
	}
	A = a4
	goto r
s:
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(l)
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+96))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = a7
	ar = a8
	goto t
v:
	as = q + (N + r)
	*(*int64)(unsafe.Add(a, uint32(as))) = 0
	O = as
	goto w
x:
	at = ba
	goto y
z:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 2) != 0 {
		goto X
	}
Y:
	bd = m.G1
	if bd == 0 {
		goto b
	}
	goto A
X:
	m.StepsLeft = b - 1
	Fn2953(m, i, j, c, 1303)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		s = e
		t = c
		u = O
		v = q
		w = r
		y = I
		x = 2
		goto a
	}
	goto Y
B:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+68))
	B = bg
	goto C
D:
	if B != 0 {
		W = e
		X = c
		av = B
		aw = r
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = base.B2i32(D <= C)
	if D <= C {
		R = bi
		S = D
		F = C
		goto d
	}
	E = e + 4
	P = D
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if bj != 0 {
		goto aa
	}
	R = E
	S = P
	F = 1
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	G = d + 8
	T = R
	U = S
	V = F
	goto E
aa:
	au = E + 4
	Q = P - 1
	if Q != 0 {
		E = au
		P = Q
		goto Z
	}
	R = au
	S = Q
	F = C
	goto d
F:
	m.StepsLeft = b - 1
	Fn2953(m, i, j, G, 1304)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		s = G
		t = T
		u = U
		v = q
		w = V
		y = I
		x = 3
		goto a
	}
	goto G
I:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	Y = d + 8
	goto J
K:
	m.StepsLeft = b - 1
	Fn2953(m, i, j, Y, 1305)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		s = Y
		t = X
		u = av
		v = q
		w = aw
		y = I
		x = 4
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 7
	goto b
N:
	m.G0 = d + 32
	goto O
}
func Fn2960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2847(m, Q, 16980982, l)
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
func Fn3079(m *base.Module, l0 int32) int32 {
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
	Fn7563(m, b)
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
	Fn3075(m, b, x)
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
	Fn4102(m, b)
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
func Fn3181(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, b8, b9, ca, cb, cc, d, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var n, aQ, aq, P, o, p, aR, q, r, cm, cn, co, cp, cq, cr, cs int32
	var h, ct, cu, ar, aS, cv, as, aT, cw, cx, Q, R, cy, cz, at, aU int32
	var cA, aV, cB, cC, S, aW, aX, aY, cD, aZ, a0, au, T, cE, a1, U int32
	var cF, cG, cH, cI, cJ, s, cK, cL, cM, cN, cO, cP, V, av, aw, ax int32
	var ay, a2, cQ, cR, cS, cT, cU, cV, cW, a3, cX, cY, az, cZ, a4, c0 int32
	var c1, a5, c2, c3, c4, c5, c6, c7, c8, t, c9, da, db, a6, dc, aA int32
	var dd, a7, a8, W, de, df, I, i, dg, a9, dh, X, di, dj, dk, dl int32
	var dm, u, dn, do, dp, dq, dr, ds, v, Y, Z, ba, bb, bc, dt, du int32
	var dv, dw, dx, dy, dz, aB, dA, dB, aa, bd, be, dC, dD, dE, ab, J int32
	var aC, dF, bf, bg, dG, dH, f, dI, dJ, bh, w, aD, ac, aE, dK, bi int32
	var bj, bk, bl, dL, bm, bn, bo, bp, bq, dM, br, dN, dO, bs, bt, bu int32
	var bv, bw, dP, dQ, dR, dS, dT, dU, x, dV, dW, dX, bx, by, dY, aF int32
	var dZ, aG, d0, bz, K, d1, aH, d2, d3, d4, d5, d6, y, d7, d8, d9 int32
	var ea, eb, ec, aI, ad, ae, af, bA, bB, ed, ee, ef, eg, eh, ei, ej int32
	var aJ, ek, el, aK, bC, em, en, eo, ag, ah, aL, ep, bD, bE, eq, er int32
	var g, es, et, bF, ai, aj, aM, eu, bG, bH, bI, ev, bJ, bK, bL, bM int32
	var ew, bN, ex, ey, bO, bP, bQ, bR, ez, eA, eB, eC, eD, eE, z, eF int32
	var eG, eH, bS, eI, L, eJ, bT, bU, ak, al, eK, eL, eM, aN, eN, bV int32
	var bW, j, bX, eO, bY, bZ, b0, N, am, b1, k, b2, O, eP, an, eQ int32
	var eR, eS, b3, b4, eT, l, aO, eU, eV, eW, aP, eX, eY, ao, b5, eZ int32
	var e0, e1, b6, b7, e2, ap, e3, A, B, C, D, E, F, G, H, e4 int32
	var e5, e6, e7, e8, e9, e, fa, fb, fc int32
	c = 0
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	n = l0
	aQ = c
	aq = c
	P = c
	o = c
	p = c
	aR = c
	q = c
	r = c
k:
	cm = m.G1
	if cm == 2 {
		goto l
	}
	h = c
m:
	ct = m.G1
	if ct == 0 {
		goto n
	}
	Q = aQ
	R = aR
o:
	cy = m.G1
	if cy == 0 {
		goto p
	}
	au = Q
	T = aq
q:
	cE = m.G1
	a1 = 0
	if base.B2i32(cE == a1)|base.B2i32(h == a1) != 0 {
		goto r
	}
	aA = P
s:
	dd = m.G1
	if dd == 0 {
		ap = aA
		goto b
	}
	a7 = au
	a8 = T
	W = aA
t:
	de = m.G1
	if de == 0 {
		goto u
	}
	I = a7
	i = a8
v:
	dg = m.G1
	if I != 0 {
		goto w
	}
	a9 = 1
x:
	if a9 != 0 {
		goto y
	}
	aG = W
z:
	d0 = m.G1
	if d0 == 0 {
		goto A
	}
	K = I
B:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	L = aG
D:
	eJ = m.G1
	if eJ == 0 {
		goto E
	}
	ak = i
	al = p
F:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	aN = K
H:
	eN = m.G1
	if eN == 0 {
		goto I
	}
J:
	bV = aN
	bW = ak
	j = L
	bX = al
K:
	eO = m.G1
	if eO == 0 {
		goto L
	}
	bZ = bW
	b0 = bX
	N = q
	am = r
M:
	b1 = bV
	k = bZ
	b2 = o
	O = b0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if eP == 0 {
		goto O
	}
	l = b1
	aO = b2
P:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	aP = aO
R:
	eX = m.G1
	eY = m.G1
	if eY != 0 {
		goto S
	}
	ao = aP & -3
T:
	if ao != 0 {
		goto U
	}
	b5 = 1
V:
	if b5 != 0 {
		goto W
	}
	b7 = l
X:
	e2 = m.G1
	if e2 == 0 {
		goto Y
	}
	ap = j
b:
	e3 = m.G1
	if e3 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 36
	cc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = cd
	aQ = cl
	aq = ce
	P = cf
	o = cg
	p = ch
	aR = ci
	q = cj
	r = ck
	goto k
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = H
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 36
	m.StepsLeft = b
	return 0
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	h = cs
	goto m
n:
	cu = m.G0
	ar = 16
	aS = cu - ar
	m.G0 = aS
	cv = m.G0
	as = cv - ar
	m.G0 = as
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aT
	cw = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	m.StepsLeft = b - 1
	cx = Fn8587(m, cw)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + ar
	Q = base.B2i32(cx != 0)
	R = aS
	goto o
p:
	if Q != 0 {
		a7 = Q
		a8 = aq
		W = P
		goto t
	}
	cz = m.G0
	at = cz - 16
	m.G0 = at
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aU
	cA = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	m.StepsLeft = b - 1
	aV = Fn8604(m, cA)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto aa
	}
	S = 0
ab:
	m.G0 = at + 16
	aW = 0
	aX = base.B2i32(S&1 == aW)
	if aX == aW {
		goto ac
	}
	m.StepsLeft = b - 1
	cD = Fn7944(m, S)
	a = m.M
	b = m.StepsLeft
	aZ = aX
	a0 = cD
ad:
	au = aZ
	T = a0
	goto q
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+32)))
	S = cC
	goto ab
ac:
	aY = S << 8
	aZ = aY
	a0 = aY | 14
	goto ad
r:
	U = 0
	cF = m.G1
	if cF == 2 {
		goto ae
	}
	V = n
	av = T
	aw = U
	ax = U
	ay = 1636
	a2 = U
af:
	cQ = m.G1
	if cQ == 2 {
		goto ag
	}
	a3 = U
ah:
	cX = m.G1
	if cX == 0 {
		goto ai
	}
	az = a2
aj:
	cZ = m.G1
	a4 = 0
	if base.B2i32(cZ == a4)|base.B2i32(a3 == a4) != 0 {
		goto ak
	}
	a5 = V
al:
	c2 = m.G1
	if c2 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dc = m.G1
	if dc == 1 {
		A = au
		B = T
		C = P
		D = o
		E = p
		F = q
		G = r
		H = 0
		goto a
	}
	aA = a6
	goto s
ae:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 24
	cJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	cL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+20))
	V = cK
	av = cL
	aw = cM
	ax = cN
	ay = cO
	a2 = cP
	goto af
an:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = az
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 24
	a6 = 0
	goto e
ag:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a3 = cW
	goto ah
ai:
	m.StepsLeft = b - 1
	cY = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	az = cY
	goto aj
ak:
	m.StepsLeft = b - 1
	c0 = Fn3842(m, V, av, aw, ax, ay, az)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto an
	}
	a5 = c0
	goto al
am:
	a6 = a5
	goto e
u:
	df = *(*int32)(unsafe.Add(a, _consts[43]))
	I = 0
	i = df
	goto v
w:
	a9 = dg
	goto x
y:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 1) != 0 {
		goto ao
	}
	aF = W
ap:
	dZ = m.G1
	if dZ == 0 {
		bV = I
		bW = i
		j = aF
		bX = p
		goto K
	}
	aG = aF
	goto z
ao:
	X = 0
	di = m.G1
	if di == 2 {
		goto aq
	}
	v = i
	Y = 8199
	Z = 24
	ba = X
	bb = X
	bc = X
ar:
	dt = m.G1
	if dt == 2 {
		goto as
	}
	aB = X
at:
	dA = m.G1
	if dA == 0 {
		goto au
	}
	ab = ba
	J = bb
	aC = bc
av:
	dF = m.G1
	bf = 0
	if base.B2i32(dF == bf)|base.B2i32(aB == bf) != 0 {
		goto aw
	}
	f = Z
ax:
	dI = m.G1
	dJ = m.G1
	if dJ != 0 {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if f&3 != 0 {
		aD = v
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w&31 != 26 {
		aD = w
		goto c
	}
	if w&127002 == 53274 {
		aD = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w & -131078
	bj = w
	bk = bh
	bl = J
az:
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	bm = bj
	bn = bk
	bo = bl
	bp = base.B2i32(dL&64 == 0)
aA:
	if bp != 0 {
		goto aB
	}
	bq = 1
aC:
	if bq != 0 {
		goto aD
	}
aE:
	dO = m.G1
	if dO == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	by = 1
	dY = m.G1
	if dY == by {
		A = I
		B = i
		C = W
		D = o
		E = p
		F = q
		G = r
		H = by
		goto a
	}
	aF = bx
	goto ap
aq:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 24
	dm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(u)))
	do = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = dn
	Y = ds
	Z = do
	ba = dp
	bb = dq
	bc = dr
	goto ar
g:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bw
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aC
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 24
	bx = 0
	goto f
as:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aB = dz
	goto at
au:
	dB = m.G0
	aa = dB - 16
	m.G0 = aa
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bd
	be = 12
	dC = *(*int32)(unsafe.Add(a, uint32(bd+28)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+be)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+328)))
	ab = aa
	J = dE
	aC = aa + be
	goto av
aw:
	bg = 1
	m.StepsLeft = b - 1
	dG = Fn4459(m, J, v, Y, bg, Z, aC)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bg {
		bs = v
		bt = Y
		bu = Z
		bv = J
		bw = 0
		goto g
	}
	f = dG
	goto ax
ay:
	bm = v
	bn = Y
	bo = J
	bp = v
	goto aA
c:
	ac = int32(uint32(bh-12) >> 2)
	aE = 127
	dK = base.B2i32(uint32(ac) < uint32(aE))
	if uint32(ac) < uint32(aE) {
		goto aG
	}
	bi = aE
aH:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bi<<19 | 1610612736
	bj = aD
	bk = ac
	bl = dK
	goto az
aG:
	bi = ac
	goto aH
aB:
	bq = dI
	goto aC
aD:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aB == 1) != 0 {
		goto aI
	}
aJ:
	goto aE
aI:
	m.StepsLeft = b - 1
	Fn4460(m, f)
	a = m.M
	b = m.StepsLeft
	br = 1
	dN = m.G1
	if dN == br {
		bs = bm
		bt = bn
		bu = f
		bv = bo
		bw = br
		goto g
	}
	goto aJ
aF:
	m.G0 = ab + 16
	bx = f
	goto f
A:
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bz
	K = bz
	goto B
C:
	aH = 0
	d2 = m.G1
	if d2 == 2 {
		goto aK
	}
	aI = K
	ad = i
	ae = 7
	af = 24
	bA = aH
	bB = aH
aL:
	ed = m.G1
	if ed == 2 {
		goto aM
	}
	aJ = aH
aN:
	ek = m.G1
	if ek == 0 {
		goto aO
	}
	ag = aI
	ah = bA
	aL = bB
aP:
	ep = m.G1
	bD = 0
	if base.B2i32(ep == bD)|base.B2i32(aJ == bD) != 0 {
		goto aQ
	}
	g = ag
aR:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto aS
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if g&3 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai&31 != 26 {
		goto d
	}
	if ai&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai & -131078
	bH = ai
	bI = bF
aT:
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	bJ = bH
	bK = bI
	bL = base.B2i32(ev&64 == 0)
aU:
	if bL != 0 {
		goto aV
	}
	bM = 1
aW:
	if bM != 0 {
		goto aX
	}
aY:
	ey = m.G1
	if ey == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eI = m.G1
	if eI == 1 {
		A = K
		B = i
		C = aG
		D = o
		E = p
		F = q
		G = r
		H = 2
		goto a
	}
	L = bS
	goto D
aK:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 24
	d6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)))
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aI = d7
	ad = ec
	ae = d8
	af = d9
	bA = ea
	bB = eb
	goto aL
i:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bR
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aL
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 24
	bS = 0
	goto h
aM:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aJ = ej
	goto aN
aO:
	el = m.G0
	aK = el - 16
	m.G0 = aK
	bC = 12
	em = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	en = *(*int32)(unsafe.Add(a, uint32(em+bC)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+328)))
	ag = eo
	ah = aK
	aL = aK + bC
	goto aP
aQ:
	bE = 1
	m.StepsLeft = b - 1
	eq = Fn4459(m, ag, ad, ae, bE, af, aL)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == bE {
		bO = ag
		bP = ae
		bQ = af
		bR = 0
		goto i
	}
	g = eq
	goto aR
aS:
	bJ = ae
	bK = af
	bL = ad
	goto aU
d:
	aj = int32(uint32(bF-12) >> 2)
	aM = 127
	eu = base.B2i32(uint32(aj) < uint32(aM))
	if uint32(aj) < uint32(aM) {
		goto a0
	}
	bG = aM
a1:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bG<<19 | 1610612736
	bH = eu
	bI = aj
	goto aT
a0:
	bG = aj
	goto a1
aV:
	bM = es
	goto aW
aX:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aJ == 1) != 0 {
		goto a2
	}
a3:
	goto aY
a2:
	m.StepsLeft = b - 1
	Fn4460(m, g)
	a = m.M
	b = m.StepsLeft
	bN = 1
	ex = m.G1
	if ex == bN {
		bO = g
		bP = bJ
		bQ = bK
		bR = bN
		goto i
	}
	goto a3
aZ:
	m.G0 = ah + 16
	bS = g
	goto h
E:
	bT = L + 20
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = L + 12
	*(*int64)(unsafe.Add(a, uint32(bU))) = 0
	ak = bT
	al = bU
	goto F
G:
	m.StepsLeft = b - 1
	eL = Fn4536(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		A = K
		B = ak
		C = L
		D = o
		E = al
		F = q
		G = r
		H = 3
		goto a
	}
	aN = eL
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = aN
	goto J
L:
	bY = 0
	bZ = bY
	b0 = bY
	N = n + 12
	am = n + 20
	goto M
O:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if an&8192 == 0 {
		goto a4
	}
	eS = base.B2i32(uint32(int32(uint32(an)>>15)&127) <= uint32(k))
	if uint32(int32(uint32(an)>>15)&127) <= uint32(k) {
		ap = j
		goto b
	}
	b3 = N
	b4 = eS
a5:
	eT = *(*int32)(unsafe.Add(a, uint32(b3+O)))
	l = eT
	aO = b4
	goto P
a4:
	eQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if eQ <= k {
		ap = j
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(am)))
	b3 = eR
	b4 = an
	goto a5
Q:
	m.StepsLeft = b - 1
	eV = Fn8776(m, l)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		A = l
		B = k
		C = j
		D = aO
		E = O
		F = N
		G = am
		H = 4
		goto a
	}
	aP = eV
	goto R
S:
	ao = aP
	goto T
U:
	b5 = eX
	goto V
W:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(h == 5) != 0 {
		goto a6
	}
	b6 = l
a7:
	b7 = b6
	goto X
a6:
	m.StepsLeft = b - 1
	e0 = Fn3076(m, j, l)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		A = l
		B = k
		C = j
		D = ao
		E = O
		F = N
		G = am
		H = 5
		goto a
	}
	b6 = e0
	goto a7
Y:
	b1 = b7
	k = k + 1
	b2 = ao
	O = O + 4
	goto N
Z:
	m.G0 = R + 16
	m.StepsLeft = b
	return ap
}
func Fn3584(m *base.Module, l0 int32) {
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
	a8 = *(*int32)(unsafe.Add(a, _consts[45]))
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
	am = *(*int32)(unsafe.Add(a, _consts[48]))
	an = *(*int32)(unsafe.Add(a, _consts[45]))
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
	av = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn9085(m, W, B, y)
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
	bM = *(*int32)(unsafe.Add(a, _consts[46]))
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
	X = *(*int32)(unsafe.Add(a, _consts[49]))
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
	bP = Fn7463(m, G, d, F)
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
	bT = Fn3582(m, d, q, r)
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
	bY = *(*int32)(unsafe.Add(a, _consts[45]))
	if bY == 0 {
		goto as
	}
at:
	t = e + 3
	I = aJ
	goto C
aq:
	bW = *(*int32)(unsafe.Add(a, uint32(e<<4)+uint32(_consts[47])))
	aH = bW + 68
	bX = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bX | 16777216
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	aJ = aI
	goto ar
as:
	H = *(*int32)(unsafe.Add(a, _consts[48]))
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
	b4 = *(*int32)(unsafe.Add(a, _consts[50]))
	J = b4
	goto E
F:
	m.StepsLeft = b - 1
	Fn3992(m, J, 16969096, c)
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
	Fn3992(m, K, 16899498, L)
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
	cf = *(*int32)(unsafe.Add(a, _consts[51]))
	if ab < cf {
		goto aw
	}
	aM = P
ax:
	R = aM
	ac = ab
	goto S
aw:
	cg = *(*int32)(unsafe.Add(a, uint32(ab<<4)+uint32(_consts[47])))
	aM = cg
	goto ax
T:
	m.StepsLeft = b - 1
	Fn3577(m, N, R)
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
	Fn3992(m, ad, 16861808, 0)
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
func Fn3708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, aV, v, w, x, am int32
	var an, aW, aX, aY, aZ, a0, a1, a2, f, a3, a4, ao, a5, y, i, a6 int32
	var ap, aq, N, d, b, a7, ar, a8, as, z, a9, at, ba, q, bb, g int32
	var bc, bd, au, be, bf, O, P, bg, av, bh, bi, Q, bj, aw, bk, bl int32
	var ax, ay, bm, bn, R, S, bo, T, bp, bq, br, bs, bt, A, bu, bv int32
	var bw, bx, r, B, U, V, by, bz, bA, bB, bC, bD, bE, C, bF, az int32
	var bG, bH, h, bI, D, bJ, aA, aB, W, bK, bL, aC, bM, X, bN, Y int32
	var bO, bP, bQ, Z, aa, ab, ac, bR, bS, bT, bU, bV, bW, E, bX, bY int32
	var bZ, ad, aD, b0, ae, b1, e, b2, F, b3, b4, b5, b6, b7, b8, G int32
	var b9, ca, cb, cc, H, af, ag, ah, cd, ce, cf, cg, ch, ci, cj, ck int32
	var aE, aF, cl, cm, aG, cn, co, cp, cq, cr, cs, ct, I, cu, cv, cw int32
	var aH, cx, J, cy, cz, s, cA, cB, cC, ai, cD, cE, j, t, cF, aI int32
	var aj, ak, cG, cH, K, cI, cJ, cK, aJ, aK, aL, cL, cM, al, cN, cO int32
	var cP, k, l, n, o, cQ, cR, cS, cT, cU, cV, u, cW, cX, cY int32
	L = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	v = l0
	w = l1
	x = l2
	am = L
	an = L
i:
	aW = m.G1
	if aW == 2 {
		goto j
	}
	f = L
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	y = am
	i = an
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	N = v
	d = w
	b = y
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	z = N
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	q = z
s:
	bb = m.G1
	if bb == 0 {
		goto t
	}
	P = q
u:
	bg = m.G1
	av = 0
	if base.B2i32(bg == av)|base.B2i32(f == av) != 0 {
		goto v
	}
	Q = P
w:
	bj = m.G1
	if bj == 0 {
		j = Q
		t = b
		goto c
	}
	aw = Q
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	S = aw
z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	ae = S
B:
	b1 = m.G1
	if b1 == 0 {
		j = ae
		t = b
		goto c
	}
	e = ae
a:
	b2 = m.G1
	if b2 != 0 {
		goto C
	}
	F = i + 12
D:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	J = F
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	s = b
H:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	ai = J
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
L:
	j = ai
	t = s
c:
	cF = m.G1
	if cF == 0 {
		goto M
	}
	aI = j
	aj = d
	ak = t
N:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	K = aI
P:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	cK = m.G1
	if cK == 0 {
		goto S
	}
	aJ = K
	aK = aj
	aL = ak
T:
	cL = m.G1
	if cL == 0 {
		goto U
	}
	al = aJ
V:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	cP = m.G1
	if cP == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	v = aR
	w = aV
	x = aS
	am = aT
	an = aU
	goto i
b:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = o
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	m.StepsLeft = c
	return 0
j:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	f = a2
	goto k
l:
	a4 = m.G0
	ao = a4 - 16
	m.G0 = ao
	a5 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = a5
	i = ao
	goto m
n:
	if y != 0 {
		aI = v
		aj = w
		ak = y
		goto N
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(aq&1 == 0)
	d = aq
	b = ap
	goto o
p:
	if N != 0 {
		goto d
	}
	if b&1 == 0 {
		goto d
	}
	ar = 1
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if a8&ar != 0 {
		goto d
	}
	if b < d {
		j = ar
		t = b
		goto c
	}
	if d < b {
		goto Z
	}
	as = 0
aa:
	j = as
	t = b
	goto c
d:
	z = base.B2i32(d == 0)
	goto q
Z:
	as = -1
	goto aa
r:
	if z != 0 {
		e = z
		goto a
	}
	at = d & 3
	if at != 0 {
		e = at
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	q = ba&31 - 4
	goto s
t:
	switch q {
	case 0:
		aw = q
		goto x
	case 1:
	default:
		e = q
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	if g != bc {
		e = g
		goto a
	}
	if b == 0 {
		e = g
		goto a
	}
	if b&3 != 0 {
		e = g
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd&31 != 5 {
		e = g
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+4)))
	be = base.B2i32(au != g)
	if au != g {
		e = be
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	O = bf & 4
	if O != 0 {
		e = O
		goto a
	}
	P = O
	goto u
v:
	m.StepsLeft = c - 1
	bh = Fn7639(m, d, b)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		k = P
		l = d
		n = b
		o = 0
		goto b
	}
	Q = bh
	goto w
y:
	bl = base.B2i32(b == 0)
	if b == 0 {
		e = bl
		goto a
	}
	ax = b & 3
	if ax != 0 {
		e = ax
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = base.B2i32(ay&31 != 4)
	if ay&31 != 4 {
		e = bm
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	R = bn & 2
	if R != 0 {
		e = R
		goto a
	}
	S = R
	goto z
A:
	T = 0
	bp = m.G1
	if bp == 2 {
		goto ab
	}
	r = d
	B = b
	U = T
	V = T
ac:
	by = m.G1
	if by == 2 {
		goto ad
	}
	C = T
ae:
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(C == az) != 0 {
		goto af
	}
	h = U
ag:
	bI = m.G1
	if bI != 0 {
		goto ah
	}
	D = base.B2i32(h == 2)
ai:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	W = r
ak:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(C == 1) != 0 {
		goto al
	}
	X = W
am:
	bN = m.G1
	if bN == 0 {
		goto an
	}
	Y = X
ao:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(C == 2) != 0 {
		goto ap
	}
aq:
	bQ = m.G1
	if bQ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = 1
	b0 = m.G1
	if b0 == aD {
		k = S
		l = d
		n = b
		o = aD
		goto b
	}
	ae = ad
	goto B
ab:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	bv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	r = bu
	B = bx
	U = bv
	V = bw
	goto ac
f:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ac
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ab
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	ad = 0
	goto e
ad:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	C = bE
	goto ae
af:
	m.StepsLeft = c - 1
	bG = Fn5899(m, r, B)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		Z = r
		aa = U
		ab = V
		ac = 0
		goto f
	}
	h = bG
	goto ag
ah:
	D = V
	goto ai
aj:
	if D != 0 {
		Y = r
		goto ao
	}
	aA = 0
	aB = base.B2i32(h&1 == aA)
	if aB != aA {
		W = aB
		goto ak
	}
	ad = h >> 1
	goto e
al:
	m.StepsLeft = c - 1
	bL = Fn5900(m, h)
	a = m.M
	c = m.StepsLeft
	aC = 1
	bM = m.G1
	if bM == aC {
		Z = W
		aa = h
		ab = D
		ac = aC
		goto f
	}
	X = bL
	goto am
an:
	ad = X
	goto e
ap:
	m.StepsLeft = c - 1
	Fn3478(m, Y, B, 16850079)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		Z = Y
		aa = h
		ab = D
		ac = 2
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	F = e
	goto D
E:
	b4 = m.G1
	if b4 == 2 {
		goto as
	}
	H = d
	af = 135
	ag = 1
	ah = F
at:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto au
	}
	aE = 0
av:
	if base.B2i32(cd == 0)|base.B2i32(aE == 0) != 0 {
		goto aw
	}
	aG = H
ax:
	cn = m.G1
	if cn == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cx = m.G1
	if cx == 1 {
		k = F
		l = d
		n = b
		o = 2
		goto b
	}
	J = aH
	goto F
as:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	ca = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = b9
	af = ca
	ag = cb
	ah = cc
	goto at
az:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ah
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aH = 0
	goto g
au:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aE = ck
	goto av
aw:
	aF = 1
	m.StepsLeft = c - 1
	cl = Fn8648(m, H, af, ag, ah, aF)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == aF {
		goto az
	}
	aG = cl
	goto ax
ay:
	aH = aG
	goto g
G:
	cz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = cz
	goto H
I:
	m.StepsLeft = c - 1
	cB = Fn3262(m, J, d, s)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		k = J
		l = d
		n = s
		o = 3
		goto b
	}
	ai = cB
	goto J
K:
	cE = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cE != 0 {
		aJ = ai
		aK = d
		aL = s
		goto T
	}
	goto L
M:
	m.G0 = i + 16
	m.StepsLeft = c
	return j
O:
	cH = *(*int32)(unsafe.Add(a, _consts[52]))
	K = cH
	goto P
Q:
	m.StepsLeft = c - 1
	Fn3992(m, K, 16899615, 0)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		k = K
		l = aj
		n = ak
		o = 4
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cM = *(*int32)(unsafe.Add(a, _consts[52]))
	al = cM
	goto V
W:
	m.StepsLeft = c - 1
	Fn3992(m, al, 16899615, 0)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		k = al
		l = aK
		n = aL
		o = 5
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, aL, aM, aN, aO, aP, s, aQ, aR, aS, aT, aU, aV, ag, j, v int32
	var w, ah, ai, aW, aX, aY, aZ, a0, a1, a2, h, a3, a4, aj, ak, al int32
	var P, a5, Q, am, R, an, a6, B, a7, S, a8, a9, ao, ba, ap, bb int32
	var aq, c, C, d, T, bc, bd, be, ar, U, bf, bg, bh, bi, bj, D int32
	var bk, bl, bm, bn, k, E, as, V, bo, bp, bq, br, bs, bt, bu, W int32
	var bv, bw, F, bx, at, by, bz, f, bA, X, bB, bC, au, bD, bE, av int32
	var bF, aw, ax, ay, bG, bH, bI, bJ, bK, bL, G, bM, bN, bO, Y, bP int32
	var az, e, bQ, aA, aB, g, H, x, bR, I, bS, bT, aC, bU, J, bV int32
	var bW, bX, y, bY, aD, Z, K, aE, aF, t, L, aa, i, bZ, b0, b1 int32
	var N, b2, b3, z, b4, b5, b6, ab, b7, aG, aH, aI, aJ, ac, A, ad int32
	var b8, b9, ca, O, cb, cc, ae, cd, ce, cf, aK, cg, ch, l, n, o int32
	var p, q, r, ci, cj, ck, cl, cm, cn, u, co, cp, cq int32
	af = 0
	aL = m.G1
	if aL == 2 {
		goto h
	}
	ag = l0
	j = l1
	v = l2
	w = l3
	ah = l4
	ai = af
i:
	aW = m.G1
	if aW == 2 {
		goto j
	}
	h = af
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	c = ag
	C = j
	d = ah
	T = ai
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
o:
	be = m.G1
	ar = 0
	if base.B2i32(be == ar)|base.B2i32(h == ar) != 0 {
		goto p
	}
	az = C
q:
	e = az
e:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	g = v
	H = w
	x = T
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	I = H
u:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	J = I
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	y = J
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	t = e
	L = g
	aa = y
	i = x
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
	N = L
C:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
	z = aa
E:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	ab = N
G:
	b7 = m.G1
	if b7 == 0 {
		goto H
	}
	ac = c
	A = t
	ad = ab
I:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 5) != 0 {
		goto J
	}
	O = ac
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
	ae = ad
M:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 6) != 0 {
		goto N
	}
	aK = O
O:
	cg = m.G1
	if cg == 0 {
		goto P
	}
b:
	ch = m.G1
	if ch == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ag = aQ
	j = aV
	v = aR
	w = aS
	ah = aT
	ai = aU
	goto i
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = r
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	m.StepsLeft = b
	return 0
j:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	h = a2
	goto k
l:
	a4 = m.G0
	aj = a4 - 48
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	al = ak & 2048
	if al != 0 {
		goto R
	}
	P = 0
	a5 = m.G0
	Q = a5 - 16
	m.G0 = Q
	am = *(*int32)(unsafe.Add(a, _consts[45]))
	if am == P {
		goto S
	}
	B = am
T:
	if B != 0 {
		goto U
	}
V:
	S = B
f:
	m.StepsLeft = b - 1
	a8 = Fn4447(m, S)
	a = m.M
	b = m.StepsLeft
	ao = a8
W:
	m.StepsLeft = b - 1
	Fn4542(m, ao, j)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + 16
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = ba
X:
	if ap&8192 != 0 {
		goto Y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aq = bb
Z:
	c = aq
	C = 2
	d = aj
	T = al
	goto m
R:
	ap = ak
	goto X
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(B+328)))
	ao = a9
	goto W
S:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = R
	if R == 0 {
		S = P
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(R+28)))
	if an == 0 {
		S = P
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	B = a6
	goto T
U:
	a7 = *(*int32)(unsafe.Add(a, _consts[54]))
	if a7 == 0 {
		goto aa
	}
	goto V
Y:
	aq = j + 12
	goto Z
n:
	switch v {
	case 0:
		e = C
		goto e
	case 1:
		goto ab
	default:
	}
	goto o
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	e = bd
	goto e
p:
	U = 0
	bf = m.G1
	if bf == 2 {
		goto ac
	}
	k = v
	E = w
	as = U
	V = U
ad:
	bo = m.G1
	if bo == 2 {
		goto ae
	}
	W = U
af:
	bv = m.G1
	if bv == 0 {
		goto ag
	}
	F = as
ah:
	bx = m.G1
	at = 0
	if base.B2i32(bx == at)|base.B2i32(W == at) != 0 {
		goto ai
	}
	f = F
aj:
	bA = m.G1
	if bA != 0 {
		goto ak
	}
	X = base.B2i32(k <= 0)
al:
	bB = m.G1
	if bB == 0 {
		goto am
	}
an:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(W == 1) != 0 {
		goto ao
	}
ap:
	bE = m.G1
	if bE == 0 {
		goto aq
	}
c:
	bF = m.G1
	if bF == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bP = m.G1
	if bP == 1 {
		l = c
		n = C
		o = v
		p = w
		q = T
		r = 0
		goto a
	}
	az = Y
	goto q
ac:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	k = bk
	E = bn
	as = bl
	V = bm
	goto ad
g:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ay
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ax
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	Y = 0
	goto d
ae:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	W = bu
	goto af
ag:
	bw = *(*int32)(unsafe.Add(a, _consts[43]))
	F = bw
	goto ah
ai:
	m.StepsLeft = b - 1
	by = Fn3062(m, F, k)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		aw = F
		ax = V
		ay = 0
		goto g
	}
	f = by
	goto aj
ak:
	X = V
	goto al
am:
	if X != 0 {
		goto c
	}
	if E == 0 {
		goto c
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3066(m, f, 0, k, E, f)
	a = m.M
	b = m.StepsLeft
	au = 1
	bD = m.G1
	if bD == au {
		aw = f
		ax = X
		ay = au
		goto g
	}
	goto ap
aq:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f+12))) = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av&-4161537 | k<<15
	Y = f
	goto d
ar:
	Y = f
	goto d
r:
	aA = c + 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	g = aB
	H = aA
	x = base.B2i32(aB != 10)
	goto s
t:
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(H))) = 10
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
		I = d + 32
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	goto b
v:
	m.StepsLeft = b - 1
	bT = Fn8778(m, 2, I)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bU = m.G1
	if bU == aC {
		l = c
		n = e
		o = g
		p = I
		q = x
		r = aC
		goto a
	}
	J = bT
	goto w
x:
	m.StepsLeft = b - 1
	bW = Fn3262(m, J, g, e)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		l = c
		n = e
		o = g
		p = J
		q = x
		r = 2
		goto a
	}
	y = bW
	goto y
z:
	if y < 0 {
		goto as
	}
	aD = g
at:
	if y != 0 {
		goto au
	}
	Z = g
av:
	if y <= 0 {
		goto aw
	}
	K = e
ax:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = base.B2i32(aE != 10)
	if aF == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	t = K
	L = d + 16
	aa = aF
	i = Z
	goto A
as:
	aD = e
	goto at
au:
	Z = aD
	goto av
aw:
	K = g
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c+4))) = Z
	goto b
B:
	m.StepsLeft = b - 1
	b0 = Fn8778(m, 2, L)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = c
		n = t
		o = L
		p = aa
		q = i
		r = 3
		goto a
	}
	N = b0
	goto C
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	z = b3
	goto E
F:
	m.StepsLeft = b - 1
	b5 = Fn3262(m, N, t, z)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		l = c
		n = t
		o = N
		p = z
		q = i
		r = 4
		goto a
	}
	ab = b5
	goto G
H:
	aG = 0
	aH = base.B2i32(aG <= ab)
	if aH == aG {
		goto az
	}
aA:
	aI = c + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	ac = aJ
	A = aI
	ad = aH
	goto I
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto aA
J:
	m.StepsLeft = b - 1
	b9 = Fn8778(m, 2, d)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		l = ac
		n = A
		o = ad
		p = z
		q = i
		r = 5
		goto a
	}
	O = b9
	goto K
L:
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = cc
	goto M
N:
	m.StepsLeft = b - 1
	ce = Fn3262(m, O, i, ae)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		l = O
		n = A
		o = ae
		p = z
		q = i
		r = 6
		goto a
	}
	aK = ce
	goto O
P:
	if aK <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	goto b
Q:
	m.G0 = d + 48
	m.StepsLeft = b
	return 2
}
func Fn3892(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, av, aw, ax, ay, az, y, aA, aB, aC, aD, aE, c, d, r, af int32
	var s, aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, z, ag, aO, ah, aP int32
	var aQ, A, aR, aS, ai, aj, X, g, h, aT, K, Y, Z, aU, ak, aV int32
	var aW, t, aX, al, aY, L, v, aZ, am, an, e, aa, i, j, a0, N int32
	var ab, ac, a1, a2, a3, ao, a4, ap, a5, u, ad, a6, a7, O, P, Q int32
	var R, a8, w, B, C, D, a9, ba, bb, S, T, U, V, bc, bd, W int32
	var be, bf, bg, x, E, F, G, H, bh, bi, bj, aq, ar, as, at, au int32
	var bk, bl, ae, bm, bn, bo, k, l, n, o, p, q, bp, bq, br, bs int32
	var bt, bu, I, bv, bw, bx int32
	J = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	d = l1
	r = J
	af = J
	s = J
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	f = J
i:
	aM = m.G1
	aN = m.G1
	if aN != 0 {
		goto j
	}
	z = base.B2i32(c == d)
k:
	if z != 0 {
		goto l
	}
	ag = 1
m:
	if ag == 0 {
		O = d
		P = r
		Q = z
		R = s
		goto b
	}
	aO = m.G1
	ah = 0
	if base.B2i32(aO == ah)|base.B2i32(f == ah) != 0 {
		goto n
	}
	A = z
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	X = r
	g = A
	h = s
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	Z = X
s:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	t = Z
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	e = d
	aa = t
	i = g
	j = h
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	ac = aa
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	a3 = m.G1
	if a3 == 0 {
		goto D
	}
	ao = ac
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	ad = ao
G:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	O = e
	P = ad
	Q = i
	R = j
b:
	a8 = m.G1
	if a8 == 0 {
		goto J
	}
	w = O
	B = P
	C = Q
	D = R
c:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	S = w
	T = B
	U = C
	V = D
e:
	bc = m.G1
	if bc == 0 {
		goto N
	}
	W = c
O:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	bg = m.G1
	if bg == 0 {
		goto R
	}
	x = W
	E = S
	F = T
	G = U
	H = V
d:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	bj = m.G1
	if bj == 0 {
		goto U
	}
	aq = x
	ar = E
	as = F
	at = G
	au = H
V:
	bk = m.G1
	if bk == 0 {
		goto W
	}
	ae = aq
X:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	bo = m.G1
	if bo == 0 {
		goto aa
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
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aA
	d = aE
	r = aB
	af = aC
	s = aD
	goto g
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = q
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = p
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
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
	f = aL
	goto i
j:
	z = af
	goto k
l:
	ag = aM
	goto m
n:
	m.StepsLeft = b - 1
	aP = Fn6069(m, c, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		k = c
		l = d
		n = r
		o = z
		p = s
		q = 0
		goto a
	}
	A = aP
	goto o
p:
	if d == 0 {
		w = d
		B = r
		C = A
		D = s
		goto c
	}
	if d&3 != 0 {
		w = d
		B = r
		C = A
		D = s
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 12 {
		w = d
		B = r
		C = A
		D = s
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aj = ai & -2
	X = aj
	g = aj
	h = ai
	goto q
r:
	K = X
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17965208 {
		t = K
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if Y != 0 {
		K = Y
		goto ab
	}
	Z = Y
	goto s
t:
	m.StepsLeft = b - 1
	Fn4018(m, g, 17965208)
	a = m.M
	b = m.StepsLeft
	ak = 1
	aV = m.G1
	if aV == ak {
		k = c
		l = d
		n = Z
		o = g
		p = h
		q = ak
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	al = d + 20
	if h&1 == 0 {
		goto ac
	}
	L = al
ad:
	if L == 0 {
		S = L
		T = t
		U = g
		V = h
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(L)))
	if v == 10 {
		S = v
		T = t
		U = g
		V = h
		goto e
	}
	if c == 0 {
		x = c
		E = v
		F = t
		G = g
		H = h
		goto d
	}
	if c&3 != 0 {
		x = c
		E = v
		F = t
		G = g
		H = h
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 != 12 {
		x = c
		E = v
		F = t
		G = g
		H = h
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = am & -2
	e = v
	aa = an
	i = an
	j = am
	goto y
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	L = aY
	goto ad
z:
	N = aa
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 17965208 {
		ao = N
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if ab != 0 {
		N = ab
		goto ae
	}
	ac = ab
	goto A
B:
	m.StepsLeft = b - 1
	Fn4018(m, i, 17965208)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		k = c
		l = e
		n = ac
		o = i
		p = j
		q = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ap = c + 20
	if j&1 == 0 {
		goto af
	}
	u = ap
ag:
	if u == 0 {
		aq = c
		ar = e
		as = u
		at = i
		au = j
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	if e == 0 {
		O = e
		P = u
		Q = i
		R = j
		goto b
	}
	if e&3 != 0 {
		O = e
		P = u
		Q = i
		R = j
		goto b
	}
	ad = u
	goto G
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	u = a5
	goto ag
H:
	m.StepsLeft = b - 1
	Fn4466(m, c, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		k = c
		l = e
		n = ad
		o = i
		p = j
		q = 3
		goto a
	}
	goto I
J:
	m.StepsLeft = b
	return c
K:
	m.StepsLeft = b - 1
	Fn4019(m, w, 16823455)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = c
		l = w
		n = B
		o = C
		p = D
		q = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	W = bd
	goto O
P:
	m.StepsLeft = b - 1
	Fn3992(m, W, 16823419, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = W
		l = S
		n = T
		o = U
		p = V
		q = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn4019(m, x, 16823455)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		k = x
		l = E
		n = F
		o = G
		p = H
		q = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = bl
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3992(m, ae, 16823443, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		k = ae
		l = ar
		n = as
		o = at
		p = au
		q = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3911(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, av, aw, ax, ay, az, y, aA, aB, aC, aD, aE, c, d, r, af int32
	var s, aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, z, ag, aO, ah, aP int32
	var aQ, A, aR, aS, ai, aj, X, g, h, aT, K, Y, Z, aU, ak, aV int32
	var aW, t, aX, al, aY, L, v, aZ, am, an, e, aa, i, j, a0, N int32
	var ab, ac, a1, a2, a3, ao, a4, ap, a5, u, ad, a6, a7, O, P, Q int32
	var R, a8, w, B, C, D, a9, ba, bb, S, T, U, V, bc, bd, W int32
	var be, bf, bg, x, E, F, G, H, bh, bi, bj, aq, ar, as, at, au int32
	var bk, bl, ae, bm, bn, bo, k, l, n, o, p, q, bp, bq, br, bs int32
	var bt, bu, I, bv, bw, bx int32
	J = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	d = l1
	r = J
	af = J
	s = J
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	f = J
i:
	aM = m.G1
	aN = m.G1
	if aN != 0 {
		goto j
	}
	z = base.B2i32(c == d)
k:
	if z != 0 {
		goto l
	}
	ag = 1
m:
	if ag == 0 {
		O = d
		P = r
		Q = z
		R = s
		goto b
	}
	aO = m.G1
	ah = 0
	if base.B2i32(aO == ah)|base.B2i32(f == ah) != 0 {
		goto n
	}
	A = z
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	X = r
	g = A
	h = s
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	Z = X
s:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	t = Z
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	e = d
	aa = t
	i = g
	j = h
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	ac = aa
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	a3 = m.G1
	if a3 == 0 {
		goto D
	}
	ao = ac
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	ad = ao
G:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	O = e
	P = ad
	Q = i
	R = j
b:
	a8 = m.G1
	if a8 == 0 {
		goto J
	}
	w = O
	B = P
	C = Q
	D = R
c:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	S = w
	T = B
	U = C
	V = D
e:
	bc = m.G1
	if bc == 0 {
		goto N
	}
	W = c
O:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	bg = m.G1
	if bg == 0 {
		goto R
	}
	x = W
	E = S
	F = T
	G = U
	H = V
d:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	bj = m.G1
	if bj == 0 {
		goto U
	}
	aq = x
	ar = E
	as = F
	at = G
	au = H
V:
	bk = m.G1
	if bk == 0 {
		goto W
	}
	ae = aq
X:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	bo = m.G1
	if bo == 0 {
		goto aa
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
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aA
	d = aE
	r = aB
	af = aC
	s = aD
	goto g
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = q
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = p
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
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
	f = aL
	goto i
j:
	z = af
	goto k
l:
	ag = aM
	goto m
n:
	m.StepsLeft = b - 1
	aP = Fn6069(m, c, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		k = c
		l = d
		n = r
		o = z
		p = s
		q = 0
		goto a
	}
	A = aP
	goto o
p:
	if d == 0 {
		w = d
		B = r
		C = A
		D = s
		goto c
	}
	if d&3 != 0 {
		w = d
		B = r
		C = A
		D = s
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 12 {
		w = d
		B = r
		C = A
		D = s
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aj = ai & -2
	X = aj
	g = aj
	h = ai
	goto q
r:
	K = X
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17965780 {
		t = K
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if Y != 0 {
		K = Y
		goto ab
	}
	Z = Y
	goto s
t:
	m.StepsLeft = b - 1
	Fn4018(m, g, 17965780)
	a = m.M
	b = m.StepsLeft
	ak = 1
	aV = m.G1
	if aV == ak {
		k = c
		l = d
		n = Z
		o = g
		p = h
		q = ak
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	al = d + 20
	if h&1 == 0 {
		goto ac
	}
	L = al
ad:
	if L == 0 {
		S = L
		T = t
		U = g
		V = h
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(L)))
	if v == 10 {
		S = v
		T = t
		U = g
		V = h
		goto e
	}
	if c == 0 {
		x = c
		E = v
		F = t
		G = g
		H = h
		goto d
	}
	if c&3 != 0 {
		x = c
		E = v
		F = t
		G = g
		H = h
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 != 12 {
		x = c
		E = v
		F = t
		G = g
		H = h
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = am & -2
	e = v
	aa = an
	i = an
	j = am
	goto y
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	L = aY
	goto ad
z:
	N = aa
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 17965780 {
		ao = N
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if ab != 0 {
		N = ab
		goto ae
	}
	ac = ab
	goto A
B:
	m.StepsLeft = b - 1
	Fn4018(m, i, 17965780)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		k = c
		l = e
		n = ac
		o = i
		p = j
		q = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ap = c + 20
	if j&1 == 0 {
		goto af
	}
	u = ap
ag:
	if u == 0 {
		aq = c
		ar = e
		as = u
		at = i
		au = j
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	if e == 0 {
		O = e
		P = u
		Q = i
		R = j
		goto b
	}
	if e&3 != 0 {
		O = e
		P = u
		Q = i
		R = j
		goto b
	}
	ad = u
	goto G
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	u = a5
	goto ag
H:
	m.StepsLeft = b - 1
	Fn4466(m, c, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		k = c
		l = e
		n = ad
		o = i
		p = j
		q = 3
		goto a
	}
	goto I
J:
	m.StepsLeft = b
	return c
K:
	m.StepsLeft = b - 1
	Fn4019(m, w, 16797160)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = c
		l = w
		n = B
		o = C
		p = D
		q = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	W = bd
	goto O
P:
	m.StepsLeft = b - 1
	Fn3992(m, W, 16797126, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = W
		l = S
		n = T
		o = U
		p = V
		q = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn4019(m, x, 16797160)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		k = x
		l = E
		n = F
		o = G
		p = H
		q = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = bl
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3992(m, ae, 16797148, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		k = ae
		l = ar
		n = as
		o = at
		p = au
		q = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4042(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = 2277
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
	b1 = Fn3399(m, bl)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto g
	}
b:
	goto U
ab:
	bZ = *(*int32)(unsafe.Add(a, _consts[45]))
	if bZ != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	b0 = Fn6637(m)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto b
	}
	goto g
V:
	at = 1
	m.StepsLeft = b - 1
	Fn8492(m, e, o, C, at)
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
	Fn8492(m, e, 4671, R, S)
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
	cR = *(*int32)(unsafe.Add(a, _consts[34]))
	F = cR
	goto aM
aN:
	m.StepsLeft = b - 1
	cT = Fn4462(m, F, 8, 40)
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
	cY = Fn7449(m, X, 17967536, 0)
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
	Fn4468(m)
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
	dt = Fn4758(m, G, Y, aN)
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
	dI = Fn4774(m, g, d, 6)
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
	dL = *(*int32)(unsafe.Add(a, _consts[55]))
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
	d2 = Fn8484(m, I, Z, 2)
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
	Fn3992(m, aa, 16808648, 0)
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
	eM = Fn8484(m, J, ac, 2)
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
	ff = Fn8484(m, K, ad, 2)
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
	Fn8497(m, L)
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
	fN = Fn8500(m, L, ag, ah)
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
func Fn4067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aL, aM, aN, aO, aP, v, aQ, aR, aS, aT, aU, aV, d, c, at int32
	var ai, au, k, aW, aX, aY, aZ, a0, a1, a2, i, a3, j, aj, a4, w int32
	var av, D, T, a5, aw, ak, a6, ax, x, a7, a8, ay, az, l, al, e int32
	var n, a9, U, am, an, ba, aA, bb, bc, E, bd, aB, be, F, bf, aC int32
	var aD, f, V, ao, g, bg, W, ap, aq, bh, aE, bi, bj, aF, bk, aG int32
	var bl, bm, ar, bn, h, X, G, bo, bp, bq, Y, br, aH, bs, bt, Z int32
	var y, bu, bv, bw, aa, bx, aI, by, bz, ab, ac, bA, bB, bC, as, aJ int32
	var bD, aK, H, I, J, K, z, L, bE, A, N, O, P, Q, R, bF int32
	var bG, bH, ad, S, ae, af, ag, ah, bI, bJ, bK, o, p, q, r, s int32
	var t, u, bL, bM, bN, bO, bP, bQ, B, bR, bS, bT int32
	C = 0
	aL = m.G1
	if aL == 2 {
		goto g
	}
	d = l0
	c = l1
	at = C
	ai = C
	au = C
	k = C
h:
	aW = m.G1
	if aW == 2 {
		goto i
	}
	i = C
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	j = at
	aj = au
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	l = j
	al = ai
	e = aj
	n = k
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	an = al
p:
	ba = m.G1
	aA = 0
	if base.B2i32(ba == aA)|base.B2i32(i == aA) != 0 {
		goto q
	}
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
	E = an
t:
	bd = m.G1
	if bd == 0 {
		goto u
	}
	f = d
	V = l
	ao = E
	g = n
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	aq = ao
x:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
z:
	bj = m.G1
	if bj == 0 {
		goto A
	}
	aF = aq
B:
	bk = m.G1
	if bk == 0 {
		goto C
	}
	h = c
	X = V
	G = aF
D:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	Y = X
F:
	br = m.G1
	if br == 0 {
		goto G
	}
	Z = Y
	y = G
H:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
	aa = Z
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	ab = f
	ac = aa
L:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
	as = ab
N:
	if as != 0 {
		goto O
	}
	aJ = 0
P:
	bD = m.G1
	if bD != 0 {
		goto Q
	}
	aK = aJ
R:
	H = as
	I = h
	J = ac
	K = y
	z = aK
	L = g
b:
	bE = m.G1
	if bE == 0 {
		goto S
	}
	A = H
	N = I
	O = J
	P = K
	Q = z
	R = L
d:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
U:
	bH = m.G1
	if bH == 0 {
		goto V
	}
	ad = A
	S = N
	ae = O
	af = P
	ag = Q
	ah = R
e:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 6) != 0 {
		goto W
	}
X:
	bK = m.G1
	if bK == 0 {
		goto Y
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
	v = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = aQ
	c = aV
	at = aR
	ai = aS
	au = aT
	k = aU
	goto h
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = u
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = t
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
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
	i = a2
	goto j
k:
	j = base.B2i32(d == c)
	aj = 6
	goto l
m:
	if j != 0 {
		H = d
		I = c
		J = j
		K = ai
		z = aj
		L = k
		goto b
	}
	w = 0
	if c == w {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	D = c + 4
c:
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T == 0 {
		goto Z
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if a5&8220 != 0 {
		goto aa
	}
	ax = T
ab:
	x = ax
ac:
	a7 = *(*int32)(unsafe.Add(a, _consts[56]))
	if x != a7 {
		H = d
		I = c
		J = j
		K = x
		z = w
		L = k
		goto b
	}
	if d == 0 {
		A = d
		N = c
		O = j
		P = x
		Q = w
		R = k
		goto d
	}
	if d&3 != 0 {
		A = d
		N = c
		O = j
		P = x
		Q = w
		R = k
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8&31 != 12 {
		A = d
		N = c
		O = j
		P = x
		Q = w
		R = k
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+16)))
	az = ay & -2
	l = az
	al = az
	e = w
	n = ay
	goto n
f:
	switch c {
	case 0:
		D = 18723972
		goto c
	default:
	case 2:
		goto ad
	case 6:
		goto ae
	}
	if c&1 != 0 {
		goto af
	}
	av = 18725468
ag:
	D = av
	goto c
ae:
	D = 18723968
	goto c
ad:
	D = 18723964
	goto c
af:
	av = 18723900
	goto ag
Z:
	x = 0
	goto ac
aa:
	aw = T
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aw+20)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if a6&8220 != 0 {
		aw = ak
		goto ah
	}
	ax = ak
	goto ab
o:
	U = al
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 17966320 {
		E = U
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if am != 0 {
		U = am
		goto ai
	}
	an = am
	goto p
q:
	m.StepsLeft = b - 1
	Fn4018(m, l, 17966320)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		o = d
		p = c
		q = l
		r = an
		s = e
		t = n
		u = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aB = d + 20
	if n&1 == 0 {
		goto aj
	}
	F = aB
ak:
	if c == 0 {
		ad = F
		S = c
		ae = l
		af = E
		ag = e
		ah = n
		goto e
	}
	if c&3 != 0 {
		ad = F
		S = c
		ae = l
		af = E
		ag = e
		ah = n
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&31 != 12 {
		ad = F
		S = c
		ae = l
		af = E
		ag = e
		ah = n
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aD = aC & -2
	f = F
	V = aD
	ao = aD
	g = aC
	goto v
aj:
	be = *(*int32)(unsafe.Add(a, uint32(aB)))
	F = be
	goto ak
w:
	W = ao
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17966320 {
		aF = W
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ap != 0 {
		W = ap
		goto al
	}
	aq = ap
	goto x
y:
	m.StepsLeft = b - 1
	Fn4018(m, V, 17966320)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bi = m.G1
	if bi == aE {
		o = f
		p = c
		q = V
		r = aq
		s = e
		t = g
		u = aE
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aG = c + 20
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if g&1 == 0 {
		goto am
	}
	ar = aG
an:
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	h = ar
	X = bn
	G = bl
	goto D
am:
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	ar = bm
	goto an
E:
	m.StepsLeft = b - 1
	bp = Fn3122(m, G, X)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		o = f
		p = h
		q = X
		r = G
		s = e
		t = g
		u = 2
		goto a
	}
	Y = bp
	goto F
G:
	if Y == 0 {
		H = f
		I = h
		J = Y
		K = G
		z = e
		L = g
		goto b
	}
	aH = 4
	bs = *(*int32)(unsafe.Add(a, uint32(f+aH)))
	bt = *(*int32)(unsafe.Add(a, uint32(h+aH)))
	Z = bt
	y = bs
	goto H
I:
	m.StepsLeft = b - 1
	bv = Fn3122(m, y, Z)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = f
		p = h
		q = Z
		r = y
		s = e
		t = g
		u = 3
		goto a
	}
	aa = bv
	goto J
K:
	if aa == 0 {
		H = f
		I = h
		J = aa
		K = y
		z = e
		L = g
		goto b
	}
	aI = 8
	by = *(*int32)(unsafe.Add(a, uint32(f+aI)))
	bz = *(*int32)(unsafe.Add(a, uint32(h+aI)))
	ab = bz
	ac = by
	goto L
M:
	m.StepsLeft = b - 1
	bB = Fn3122(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = ab
		p = h
		q = ac
		r = y
		s = e
		t = g
		u = 4
		goto a
	}
	as = bB
	goto N
O:
	aJ = 6
	goto P
Q:
	aK = e
	goto R
S:
	m.StepsLeft = b
	return z
T:
	m.StepsLeft = b - 1
	Fn4019(m, A, 16858223)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = A
		p = N
		q = O
		r = P
		s = Q
		t = R
		u = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn4019(m, S, 16858223)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = ad
		p = S
		q = ae
		r = af
		s = ag
		t = ah
		u = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a7, a8, a9, ba, bb, al, bc, bd, A, K, be, bf, bg, bh, bi int32
	var bj, bk, bl, am, bm, bn, bo, bp, bq, q, br, bs, bt, bu, bv, bw int32
	var c, e, an, ao, L, N, bx, by, bz, bA, bB, bC, bD, f, bE, bF int32
	var ap, B, v, bG, O, bH, bI, bJ, aq, ar, P, Q, bK, as, at, bL int32
	var bM, R, S, bN, au, bO, bP, bQ, bR, bS, bT, bU, av, bV, bW, bX int32
	var bY, bZ, b0, b1, aw, b2, b3, C, b4, ax, ay, b5, b6, az, b7, b8 int32
	var b9, ca, cb, cc, aA, cd, ce, cf, cg, ch, aB, aC, ci, aD, h, g int32
	var cj, ck, aE, aF, cl, cm, cn, T, co, U, cp, V, cq, cr, cs, ct int32
	var cu, W, cv, cw, cx, d, aG, aH, cy, cz, cA, cB, cC, cD, cE, w int32
	var cF, cG, aI, X, x, cH, cI, aJ, aK, aL, D, cJ, aM, cK, cL, Y int32
	var cM, r, aN, cN, aO, cO, i, y, cP, cQ, aP, cR, E, cS, Z, F int32
	var cT, cU, cV, aQ, aa, aR, cW, ab, aS, cX, cY, ac, cZ, c0, c1, G int32
	var H, I, c2, c3, c4, c5, c6, c7, ad, c8, c9, da, aT, db, s, dc int32
	var J, dd, de, df, z, dg, dh, di, dj, dk, j, dl, dm, ae, dn, aU int32
	var aV, af, aW, do, ag, aX, dp, ah, dq, dr, ds, dt, du, aY, dv, dw int32
	var aZ, a0, dx, dy, dz, dA, dB, dC, dD, a1, dE, dF, ai, dG, dH, aj int32
	var ak, dI, a2, dJ, dK, dL, dM, dN, dO, dP, dQ, a3, dR, dS, dT, dU int32
	var dV, k, l, n, o, p, dW, dX, dY, dZ, d0, d1, t, d2, d3, d4 int32
	var a4, d5, a5, d6, d7, d8, d9, ea, eb, ec, a6, ed, ee, ef int32
	u = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	A = l0
	K = l1
i:
	be = m.G1
	bf = m.G1
	if bf == 2 {
		goto j
	}
	am = 0
k:
	if base.B2i32(be == 0)|base.B2i32(am == 0) != 0 {
		goto l
	}
	a5 = A
m:
	d6 = m.G1
	if d6 == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 8
	bb = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	bd = *(*int32)(unsafe.Add(a, uint32(al)+4))
	A = bc
	K = bd
	goto i
o:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = A
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = K
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 8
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
	am = bl
	goto k
l:
	bm = m.G1
	if bm == 2 {
		goto p
	}
	c = A
	e = K
	an = u
	ao = u
	L = u
	N = u
q:
	bx = m.G1
	if bx == 2 {
		goto r
	}
	f = u
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	B = an
	v = ao
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	P = B
	Q = L
w:
	bK = m.G1
	as = 0
	if base.B2i32(bK == as)|base.B2i32(f == as) != 0 {
		goto x
	}
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
	R = P
	S = Q
A:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	aD = R
C:
	h = S
	g = aD
D:
	cj = m.G1
	ck = m.G1
	if ck != 0 {
		goto E
	}
	aE = base.B2i32(g != 2)
F:
	if aE != 0 {
		goto G
	}
	aF = 1
H:
	if aF != 0 {
		goto I
	}
	U = c
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	s = U
L:
	dc = m.G1
	if dc != 0 {
		goto M
	}
	J = v + 15
N:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	z = J
P:
	dg = m.G1
	if dg == 0 {
		goto Q
	}
R:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	j = s
T:
	dl = m.G1
	if dl == 0 {
		goto U
	}
	aU = j
	aV = z
V:
	af = aU
	aW = aV
W:
	do = m.G1
	if do == 0 {
		goto X
	}
	ag = af
	aX = aW
Y:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	dV = m.G1
	if dV == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d5 = m.G1
	if d5 == 1 {
		goto o
	}
	a5 = a4
	goto m
p:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = br
	e = bw
	an = bs
	ao = bt
	L = bu
	N = bv
	goto q
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = p
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = N
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
	a4 = 0
	goto d
r:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	f = bD
	goto s
t:
	bF = m.G0
	ap = bF - 16
	m.G0 = ap
	B = base.B2i32(c <= 0)
	v = ap
	goto u
v:
	if B != 0 {
		aq = B
		ar = L
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = base.B2i32(c == 1)
	if c == 1 {
		R = bH
		S = O
		goto A
	}
	bI = base.B2i32(c != 2)
	if c != 2 {
		aq = bI
		ar = O
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	h = O
	g = bJ
	goto D
e:
	P = aq
	Q = ar
	goto w
x:
	at = 1
	m.StepsLeft = b - 1
	Fn8600(m, c, at, 2)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == at {
		k = c
		l = e
		n = P
		o = Q
		p = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	au = 0
	bO = m.G1
	if bO == 2 {
		goto ac
	}
	av = au
ad:
	bV = m.G1
	if bV == 2 {
		goto ae
	}
	aw = au
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	C = av
ah:
	b4 = m.G1
	ax = 0
	if base.B2i32(b4 == ax)|base.B2i32(aw == ax) != 0 {
		goto ai
	}
	az = C
aj:
	b7 = m.G1
	if b7 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = 1
	ci = m.G1
	if ci == aC {
		k = c
		l = e
		n = R
		o = S
		p = aC
		goto a
	}
	aD = aB
	goto C
ac:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	av = bU
	goto ad
al:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ay
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + aA
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = C
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + aA
	aB = 0
	goto f
ae:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aw = b1
	goto af
ag:
	b3 = *(*int32)(unsafe.Add(a, _consts[35]))
	C = b3
	goto ah
ai:
	ay = 0
	m.StepsLeft = b - 1
	b5 = Fn6415(m, C, ay)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto al
	}
	az = b5
	goto aj
ak:
	aB = az
	goto f
E:
	aE = N
	goto F
G:
	aF = cj
	goto H
I:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 2) != 0 {
		goto am
	}
	T = c
an:
	co = m.G1
	if co == 0 {
		af = T
		aW = e
		goto W
	}
	U = T
	goto J
am:
	m.StepsLeft = b - 1
	cm = Fn8463(m, c, e)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = c
		l = e
		n = g
		o = h
		p = 2
		goto a
	}
	T = cm
	goto an
K:
	V = 0
	cq = m.G1
	if cq == 2 {
		goto ao
	}
	d = h
	aG = V
	aH = V
ap:
	cy = m.G1
	if cy == 2 {
		goto aq
	}
	w = V
ar:
	cF = m.G1
	if cF == 0 {
		goto as
	}
	X = aG
	x = aH
at:
	cH = m.G1
	if cH|X == 0 {
		goto au
	}
	D = X
av:
	cJ = m.G1
	aM = 0
	if base.B2i32(cJ == aM)|base.B2i32(w == aM) != 0 {
		goto aw
	}
	Y = d
ax:
	cM = m.G1
	if cM == 0 {
		aa = Y
		aR = D
		goto ay
	}
	r = Y
	aN = D
az:
	cN = m.G1
	if cN == 0 {
		goto aA
	}
	i = r
	y = aN
c:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(w == 1) != 0 {
		goto aB
	}
	E = y
aC:
	cS = m.G1
	if base.B2i32(cS == 0)&base.B2i32(E == 2) != 0 {
		ab = i
		aS = E
		goto aD
	}
	Z = i
	F = E
aE:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(w == 2) != 0 {
		goto aF
	}
	aQ = Z
aG:
	aa = aQ
	aR = F
ay:
	cW = m.G1
	if cW == 0 {
		goto aH
	}
	ab = aa
	aS = aR
aD:
	cX = m.G1
	if cX == 0 {
		goto aI
	}
	ac = ab
aJ:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(w == 3) != 0 {
		goto aK
	}
aL:
	c1 = m.G1
	if c1 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		k = U
		l = e
		n = g
		o = h
		p = 3
		goto a
	}
	s = aT
	goto L
ao:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d = cv
	aG = cx
	aH = cw
	goto ap
b:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = I
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = G
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = x
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	aT = 0
	goto g
aq:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	w = cE
	goto ar
as:
	cG = m.G0
	aI = cG - 16
	m.G0 = aI
	X = base.B2i32(d&255 == 14)
	x = aI
	goto at
au:
	cI = base.B2i32(d == 0)
	if d == 0 {
		i = d
		y = cI
		goto c
	}
	aJ = d & 3
	if aJ != 0 {
		i = d
		y = aJ
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = base.B2i32(aK&31 != 20)
	if aK&31 != 20 {
		r = d
		aN = aL
		goto az
	}
	D = aL
	goto av
aw:
	m.StepsLeft = b - 1
	cK = Fn7931(m, d)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		G = d
		H = D
		I = 0
		goto b
	}
	Y = cK
	goto ax
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	cO = base.B2i32(aO&31 != 5)
	if aO&31 != 5 {
		i = r
		y = cO
		goto c
	}
	Z = r
	F = r
	goto aE
aB:
	m.StepsLeft = b - 1
	cQ = Fn6095(m, i, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cR = m.G1
	if cR == aP {
		G = i
		H = y
		I = aP
		goto b
	}
	E = cQ
	goto aC
aF:
	m.StepsLeft = b - 1
	cU = Fn7940(m, F)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		G = Z
		H = F
		I = 2
		goto b
	}
	aQ = cU
	goto aG
aH:
	m.G0 = x + 16
	aT = aa
	goto g
aI:
	*(*int32)(unsafe.Add(a, uint32(x))) = ab
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = cY
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3992(m, ac, 16860552, x)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		G = ac
		H = aS
		I = 3
		goto b
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	J = e
	goto N
O:
	m.StepsLeft = b - 1
	de = Fn8449(m, s, J)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		k = s
		l = J
		n = g
		o = h
		p = 4
		goto a
	}
	z = de
	goto P
Q:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+15)))
	if dh == 1 {
		ag = s
		aX = z
		goto Y
	}
	goto R
S:
	m.StepsLeft = b - 1
	dj = Fn4591(m, 16)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		k = s
		l = z
		n = g
		o = h
		p = 5
		goto a
	}
	j = dj
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4659
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = dm + 28
	dn = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(ae))) = j
	aU = 2
	aV = ae
	goto V
X:
	m.G0 = v + 16
	a4 = af
	goto d
Z:
	ah = 0
	dq = m.G1
	if dq == 2 {
		goto aN
	}
	aZ = ah
	a0 = ah
aO:
	dx = m.G1
	if dx == 2 {
		goto aP
	}
	a1 = ah
aQ:
	dE = m.G1
	if dE == 0 {
		goto aR
	}
	aj = aZ
	ak = a0
aS:
	dI = m.G1
	a2 = 0
	if base.B2i32(dI == a2)|base.B2i32(a1 == a2) != 0 {
		goto aT
	}
aU:
	dK = m.G1
	if dK == 0 {
		goto aV
	}
aW:
	dU = m.G1
	if dU == 1 {
		k = ag
		l = aX
		n = g
		o = h
		p = 6
		goto a
	}
	goto aa
aN:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(aY)))
	dw = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = dw
	a0 = dv
	goto aO
aX:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ak
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aj
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	goto aW
aP:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	a1 = dD
	goto aQ
aR:
	dF = m.G0
	ai = dF - 16
	m.G0 = ai
	dG = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	dH = Fn7946(m, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai))) = dH
	aj = dG
	ak = ai
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn3992(m, aj, 16821552, ak)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto aX
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b
	return a5
}
func Fn4276(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cf, cg, ch, ci, cj, E, ck, cl, cm, cn, c, aV, aW, aX, co int32
	var cp, cq, cr, cs, ct, cu, d, cv, ag, aY, aZ, cw, cx, a0, F, l int32
	var ah, cy, a1, a2, cz, cA, ai, cB, G, cC, cD, H, cE, t, cF, n int32
	var cG, cH, cI, cJ, cK, I, cL, cM, cN, cO, o, a3, a4, a5, cP, cQ int32
	var cR, cS, cT, cU, cV, a6, cW, cX, aj, J, cY, cZ, a7, a8, a9, ba int32
	var K, ak, al, bb, c0, L, c1, c2, bc, u, N, c3, bd, c4, be, c5 int32
	var c6, am, c7, bf, c8, c9, da, bg, an, db, dc, dd, de, df, dg, dh int32
	var O, di, dj, dk, bh, bi, dl, p, dm, dn, bj, bk, do, bl, dp, dq int32
	var dr, ds, dt, bm, du, dv, v, bn, dw, dx, dy, dz, dA, dB, dC, bo int32
	var dD, dE, ao, dF, bp, dG, dH, bq, dI, dJ, dK, dL, dM, dN, dO, br int32
	var dP, dQ, dR, bs, dS, e, dT, P, dU, bt, dV, ap, aq, dW, dX, w int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, Q, d6, d7, d8, d9, ea, eb, ec int32
	var ed, bu, ee, ef, eg, eh, ei, ej, ek, bv, el, em, en, eo, ep, bw int32
	var eq, bx, ar, by, er, es, bz, as, x, et, eu, R, ev, ew, bA, at int32
	var bB, ex, ey, S, ez, T, eA, eB, eC, eD, eE, U, eF, eG, eH, eI int32
	var k, q, y, bC, eJ, eK, eL, eM, eN, eO, eP, au, eQ, r, eR, eS int32
	var bD, bE, bF, V, W, eT, av, bG, eU, bH, eV, eW, eX, bI, eY, bJ int32
	var X, Y, eZ, e0, aw, e1, bK, e2, e3, bL, bM, bN, bO, e4, e5, e6 int32
	var e7, e8, e9, Z, fa, fb, fc, bP, fd, ax, fe, bQ, ff, fg, z, fh int32
	var fi, aa, fj, fk, fl, ay, fm, az, fn, f, fo, fp, fq, fr, fs, A int32
	var ft, fu, fv, fw, fx, aA, aB, bR, bS, bT, fy, fz, fA, fB, fC, fD int32
	var fE, aC, fF, fG, bU, aD, aE, fH, bV, bW, bX, bY, s, aF, aG, aH int32
	var bZ, fI, b0, fJ, aI, b1, ab, aJ, aK, B, aL, fK, b2, b3, fL, fM int32
	var ac, fN, ad, fO, b4, fP, b5, fQ, b6, b7, fR, fS, fT, fU, fV, fW int32
	var C, fX, fY, fZ, b8, f0, aM, f1, b9, ca, aN, f2, f3, aO, f4, f5 int32
	var f6, f7, f8, f9, aP, ga, gb, gc, ae, aQ, aR, gd, ge, gf, gg, gh int32
	var gi, gj, aS, gk, cb, gl, gm, aT, gn, cc, gp, gq, cd, ce, gr, gs int32
	var gt, gu, gv, gw, aU, gx, gy, gz, gA, gB, g, h, i, j, gC, gD int32
	var gE, gF, gG, gH, af, gI, gJ, gK int32
	D = 0
	cf = m.G1
	if cf == 2 {
		goto n
	}
	c = l0
	aV = D
	aW = D
	aX = D
o:
	co = m.G1
	if co == 2 {
		goto p
	}
	d = D
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	F = aV
	l = aW
	ah = aX
s:
	cy = m.G1
	a1 = 0
	if base.B2i32(cy == a1)|base.B2i32(d == a1) != 0 {
		goto t
	}
	ai = F
u:
	cB = m.G1
	if cB != 0 {
		goto v
	}
	G = base.B2i32(ai < 0)
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	H = G
y:
	cE = m.G1
	if cE == 0 {
		goto z
	}
	t = H
A:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
	p = l
C:
	dm = m.G1
	dn = m.G1
	if dn != 0 {
		goto D
	}
	bj = base.B2i32(p == 2)
E:
	if bj != 0 {
		goto F
	}
	bk = 1
G:
	if bk != 0 {
		goto H
	}
	ar = t
	by = p
I:
	er = m.G1
	if er == 0 {
		goto J
	}
	bz = ar
K:
	as = bz
	x = by
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	R = as
N:
	ev = m.G1
	if ev == 0 {
		goto O
	}
	S = R
P:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
	ax = S
R:
	fe = m.G1
	if fe == 0 {
		goto S
	}
T:
	bQ = ax
U:
	ff = m.G1
	if ff == 0 {
		goto V
	}
	z = bQ
W:
	fh = m.G1
	if fh == 0 {
		goto X
	}
	aa = c
Y:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	ay = aa
aa:
	fm = m.G1
	if fm == 0 {
		goto ab
	}
	az = ay
ac:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 7) != 0 {
		goto ad
	}
	aM = az
ae:
	f1 = m.G1
	if f1 == 0 {
		goto af
	}
	b9 = aM
	ca = z
	aN = x
ag:
	f2 = m.G1
	if f2 == 0 {
		goto ah
	}
	aO = b9
ai:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
ak:
	gB = m.G1
	if gB == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	cl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = ck
	aV = cn
	aW = cl
	aX = cm
	goto o
a:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = j
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(af))) = g
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ah
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	m.StepsLeft = b
	return 0
p:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	d = cu
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aY = ag + 16
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	cw = base.B2i32(aZ&32 == 0)
	if aZ&32 == 0 {
		goto am
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = cx
an:
	F = a0
	l = ag
	ah = cw
	goto s
am:
	a0 = aY
	goto an
t:
	a2 = 0
	m.StepsLeft = b - 1
	cz = Fn8091(m, 2370, F, -1, a2, 4)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		g = c
		h = F
		i = l
		j = a2
		goto a
	}
	ai = cz
	goto u
v:
	G = ai
	goto w
x:
	if G != 0 {
		b9 = c
		ca = G
		aN = l
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	cD = *(*int32)(unsafe.Add(a, _consts[58]))
	H = cD
	goto y
z:
	if H != 0 {
		as = H
		x = l
		goto L
	}
	t = 2
	goto A
B:
	n = 0
	cG = m.G1
	if cG == 2 {
		goto ao
	}
	o = 18690112
	a3 = n
	a4 = n
	a5 = n
ap:
	cP = m.G1
	if cP == 2 {
		goto aq
	}
	a6 = n
ar:
	cW = m.G1
	if cW == 0 {
		goto as
	}
	ba = n
	K = a3
	ak = a4
	al = a5
	bb = n
at:
	c0 = m.G1
	if c0 == 0 {
		goto au
	}
	u = K
	N = al
av:
	c3 = m.G1
	if u != 0 {
		goto aw
	}
	bd = 1
ax:
	if bd != 0 {
		goto ay
	}
	bf = u
az:
	c8 = m.G1
	if c8 == 0 {
		goto aA
	}
	bg = bf
aB:
	an = bg
e:
	db = m.G1
	if db == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	dl = m.G1
	if dl == bi {
		g = c
		h = t
		i = l
		j = bi
		goto a
	}
	p = bh
	goto C
ao:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	cM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = cL
	a3 = cN
	a4 = cO
	a5 = cM
	goto ap
aD:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ak
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bh = 0
	goto f
aq:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a6 = cV
	goto ar
as:
	cX = m.G0
	aj = cX - 16
	m.G0 = aj
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = J
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	cZ = *(*int32)(unsafe.Add(a, uint32(J+4)))
	a7 = 2
	a8 = cY + cZ<<(uint(a7)%32)
	a9 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	ba = a8
	K = a7
	ak = aj
	al = a9
	bb = base.B2i32(uint32(a8) <= uint32(a9))
	goto at
au:
	if bb == 0 {
		goto aE
	}
aF:
	if o == 0 {
		an = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	an = K
	goto e
aG:
	u = base.B2i32(o == 0)
	N = L
	goto av
aE:
	L = al
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(L+16)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if c2&128 == 0 {
		goto aG
	}
	bc = L + 28
	if uint32(bc) < uint32(ba) {
		L = bc
		goto aH
	}
	goto aF
aw:
	bd = c3
	goto ax
ay:
	c4 = m.G1
	be = 0
	if base.B2i32(c4 == be)|base.B2i32(a6 == be) != 0 {
		goto aI
	}
	am = u
aJ:
	c7 = m.G1
	if c7 == 0 {
		goto aK
	}
aL:
	bf = am
	goto az
aI:
	m.StepsLeft = b - 1
	c5 = Fn9044(m, N)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aD
	}
	am = c5
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	goto aL
aA:
	c9 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	m.StepsLeft = b - 1
	da = Fn5666(m, c9)
	a = m.M
	b = m.StepsLeft
	bg = da
	goto aB
aC:
	m.G0 = ak + 16
	bh = an
	goto f
D:
	bj = ah
	goto E
F:
	bk = dm
	goto G
H:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(d == 2) != 0 {
		goto aM
	}
	e = t
aN:
	dT = m.G1
	if dT != 0 {
		goto aO
	}
	P = base.B2i32(e == 0)
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	aq = P
aR:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 3) != 0 {
		goto aS
	}
aT:
	w = aq
c:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 4) != 0 {
		goto aU
	}
	bx = w
aV:
	ar = e
	by = bx
	goto I
aM:
	bl = 0
	dp = m.G1
	if dp == 2 {
		goto aW
	}
	v = p
	bn = bl
aX:
	dw = m.G1
	if dw == 2 {
		goto aY
	}
	bo = bl
aZ:
	dD = m.G1
	if dD == 0 {
		goto a0
	}
	ao = bn
a1:
	dF = m.G1
	bp = 0
	if base.B2i32(dF == bp)|base.B2i32(bo == bp) != 0 {
		goto a2
	}
	bq = v
a3:
	dI = m.G1
	if dI == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dS = m.G1
	if dS == 1 {
		g = c
		h = t
		i = p
		j = 2
		goto a
	}
	e = bs
	goto aN
aW:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bm)))
	dv = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	v = du
	bn = dv
	goto aX
a5:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(br))) = v
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = ao
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	bs = 0
	goto g
aY:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bo = dC
	goto aZ
a0:
	m.StepsLeft = b - 1
	dE = Fn6056(m, v)
	a = m.M
	b = m.StepsLeft
	ao = dE
	goto a1
a2:
	m.StepsLeft = b - 1
	dG = Fn7556(m, ao, v)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto a5
	}
	bq = dG
	goto a3
a4:
	bs = bq
	goto g
aO:
	P = p
	goto aP
aQ:
	if P != 0 {
		w = P
		goto c
	}
	bt = e & 3
	if bt != 0 {
		w = bt
		goto c
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ap = dV & 8
	if ap != 0 {
		w = ap
		goto c
	}
	aq = ap
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn8430(m, e)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		g = c
		h = e
		i = aq
		j = 3
		goto a
	}
	goto aT
aU:
	dZ = m.G1
	if dZ == 2 {
		goto a6
	}
	Q = e
a7:
	d6 = m.G1
	d7 = m.G1
	if d7 == 2 {
		goto a8
	}
	bu = 0
a9:
	if base.B2i32(d6 == 0)|base.B2i32(bu == 0) != 0 {
		goto ba
	}
bb:
	ef = m.G1
	if ef == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eq = m.G1
	if eq == 1 {
		g = c
		h = e
		i = w
		j = 4
		goto a
	}
	bx = bw
	goto aV
a6:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	Q = d5
	goto a7
bd:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bv = 4
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + bv
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = Q
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bv
	bw = 0
	goto h
a8:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bu = ed
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn6629(m, Q)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bd
	}
	goto bb
bc:
	bw = Q
	goto h
J:
	*(*int32)(unsafe.Add(a, _consts[59])) = ar
	es = *(*int32)(unsafe.Add(a, _consts[58]))
	bz = es
	goto K
M:
	*(*int32)(unsafe.Add(a, _consts[58])) = as + 1
	eu = *(*int32)(unsafe.Add(a, _consts[60]))
	R = eu
	goto N
O:
	if R != 0 {
		bQ = R
		goto U
	}
	ew = m.G0
	bA = 16
	at = ew - bA
	m.G0 = at
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bB
	ex = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+8)))
	m.G0 = at + bA
	S = ey
	goto P
Q:
	T = 0
	eA = m.G1
	if eA == 2 {
		goto be
	}
	k = S
	q = 18088272
	y = T
	bC = T
bf:
	eJ = m.G1
	if eJ == 2 {
		goto bg
	}
	au = T
bh:
	eQ = m.G1
	if eQ != 0 {
		goto bi
	}
	r = base.B2i32(k == 0)
bj:
	eR = m.G1
	if eR == 0 {
		goto bk
	}
	bF = T
	V = y
	W = r
bl:
	eT = m.G1
	if eT == 0 {
		goto bm
	}
bn:
	eU = m.G1
	bH = 0
	if base.B2i32(eU == bH)|base.B2i32(au == bH) != 0 {
		goto bo
	}
bp:
	eW = m.G1
	if eW == 0 {
		goto bq
	}
br:
	eX = m.G1
	if eX == 0 {
		goto bs
	}
	X = V
	Y = W
d:
	eZ = m.G1
	if eZ == 0 {
		goto bt
	}
	aw = q
bu:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(au == 1) != 0 {
		goto bv
	}
bw:
	e3 = m.G1
	if e3 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fd = m.G1
	if fd == 1 {
		g = c
		h = S
		i = x
		j = 5
		goto a
	}
	ax = bP
	goto R
be:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(U)))
	eG = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	k = eF
	q = eG
	y = eI
	bC = eH
	goto bf
j:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bO
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = k
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bM
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	bP = 0
	goto i
bg:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	au = eP
	goto bh
bi:
	r = bC
	goto bj
bk:
	if r != 0 {
		X = y
		Y = r
		goto d
	}
	if k&3 != 0 {
		X = y
		Y = r
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if eS&31 != 12 {
		X = y
		Y = r
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k+16)))
	bE = bD & -2
	bF = bE
	V = bD
	W = bE
	goto bl
bm:
	av = bF
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == av {
		goto br
	}
	bG = *(*int32)(unsafe.Add(a, uint32(av+52)))
	if bG != 0 {
		av = bG
		goto by
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn4018(m, W, q)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bL = q
		bM = V
		bN = W
		bO = 0
		goto j
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	bI = k + 20
	if V&1 != 0 {
		goto bz
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = eY
bA:
	bP = bJ
	goto i
bz:
	bJ = bI
	goto bA
bt:
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = e0
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4019(m, k, aw)
	a = m.M
	b = m.StepsLeft
	bK = 1
	e2 = m.G1
	if e2 == bK {
		bL = aw
		bM = X
		bN = Y
		bO = bK
		goto j
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, _consts[60])) = ax
	goto T
V:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	z = base.B2i32(fg != 1)
	goto W
X:
	if z != 0 {
		az = c
		goto ac
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = fi
	goto Y
Z:
	m.StepsLeft = b - 1
	fk = Fn8776(m, aa)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		g = aa
		h = z
		i = x
		j = 6
		goto a
	}
	ay = fk
	goto aa
ab:
	m.StepsLeft = b
	return ay
ad:
	f = 0
	fo = m.G1
	if fo == 2 {
		goto bB
	}
	aA = f
	aB = f
	bR = f
	bS = f
	bT = f
bC:
	fy = m.G1
	if fy == 2 {
		goto bD
	}
	aC = f
bE:
	fF = m.G1
	if fF == 0 {
		goto bF
	}
	bY = f
	s = bR
	aF = bS
	aG = f
	aH = bT
	bZ = f
bG:
	fI = m.G1
	if fI == 0 {
		goto bH
	}
	aL = s
bI:
	fK = m.G1
	b2 = 0
	if base.B2i32(fK == b2)|base.B2i32(aC == b2) != 0 {
		goto bJ
	}
bK:
	fM = m.G1
	if fM == 0 {
		goto bL
	}
	ac = aL
bM:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aC == 1) != 0 {
		goto bN
	}
	b5 = ac
bO:
	fQ = m.G1
	if fQ == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f0 = m.G1
	if f0 == 1 {
		g = az
		h = z
		i = x
		j = 7
		goto a
	}
	aM = b8
	goto ae
bB:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 20
	fs = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(A)))
	fu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aA = ft
	aB = fu
	bR = fv
	bS = fx
	bT = fw
	goto bC
l:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = b7
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aF
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 20
	b8 = 0
	goto k
bD:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aC = fE
	goto bE
bF:
	fG = m.G0
	bU = 16
	aD = fG - bU
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	fH = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(fH+bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = bW & 2147418113
	bY = base.B2i32(bX == 858980353)
	s = bV
	aF = aE
	aG = bX
	aH = aD
	bZ = bW
	goto bG
bH:
	if bY != 0 {
		B = s
		goto b
	}
	if aG == 1145307137 {
		B = s
		goto b
	}
	if bZ&2 == 0 {
		goto bQ
	}
	ab = s
	aJ = aG
bR:
	if aJ == 858980353 {
		B = ab
		goto b
	}
	if aJ == 1145307137 {
		B = ab
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ab-4)))
	if aK != 0 {
		ac = aK
		goto bM
	}
	B = aK
b:
	aL = B
	goto bI
bQ:
	b0 = s
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b0-4)))
	aI = fJ & -4
	b1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if b1&2 == 0 {
		b0 = aI
		goto bS
	}
	ab = aI
	aJ = b1 & 2147418113
	goto bR
bJ:
	b3 = 0
	m.StepsLeft = b - 1
	Fn8613(m, 16845341, 2, b3)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		b6 = aL
		b7 = b3
		goto l
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	ad = 0
	m.StepsLeft = b - 1
	fO = Fn8775(m, aF, ac, aA, aB, ad, ad, ad, ad)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fP = m.G1
	if fP == b4 {
		b6 = ac
		b7 = b4
		goto l
	}
	b5 = fO
	goto bO
bP:
	m.G0 = aH + 16
	b8 = b5
	goto k
af:
	m.StepsLeft = b
	return aM
ah:
	f3 = *(*int32)(unsafe.Add(a, _consts[61]))
	aO = f3
	goto ai
aj:
	f5 = m.G1
	if f5 == 2 {
		goto bT
	}
	ae = 16949321
	aQ = aO
	aR = aN
bU:
	gd = m.G1
	if gd == 2 {
		goto bV
	}
	aS = 0
bW:
	gk = m.G1
	cb = 0
	if base.B2i32(gk == cb)|base.B2i32(aS == cb) != 0 {
		goto bX
	}
	aT = ae
bY:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(aS == 1) != 0 {
		goto bZ
	}
b0:
	gq = m.G1
	if gq == 0 {
		goto b1
	}
b2:
	gA = m.G1
	if gA == 1 {
		g = aO
		h = ca
		i = aN
		j = 8
		goto a
	}
	goto ak
bT:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 12
	f9 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(aP)))
	gb = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ae = ga
	aQ = gb
	aR = gc
	goto bU
m:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = ce
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cd
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aR
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	goto b2
bV:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	aS = gj
	goto bW
bX:
	m.StepsLeft = b - 1
	gl = Fn4098(m, ae, aQ, aR)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		cd = ae
		ce = 0
		goto m
	}
	aT = gl
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn4121(m, aT)
	a = m.M
	b = m.StepsLeft
	cc = 1
	gp = m.G1
	if gp == cc {
		cd = aT
		ce = cc
		goto m
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bd, be, bf, bg, bh, f, bi, bj, bk, bl, bm, bn, bo, bp, y int32
	var d, c, h, as, O, P, Q, bq, br, bs, bt, bu, bv, bw, i, bx int32
	var by, at, e, bz, au, av, bA, bB, bC, bD, bE, aw, bF, bG, z, ax int32
	var bH, R, bI, bJ, bK, bL, bM, bN, bO, bP, ay, bQ, bR, S, bS, az int32
	var bT, bU, T, bV, bW, bX, bY, bZ, b0, aA, b1, b2, b3, aB, b4, v int32
	var b5, b6, aC, aD, aE, aF, b7, b8, U, A, b9, aG, ca, V, aH, W int32
	var j, B, k, cb, C, cc, aI, aJ, aK, X, cd, ce, aL, cf, D, cg int32
	var aM, w, ch, aN, ci, cj, x, Y, Z, aO, ck, aP, aQ, aR, aS, E int32
	var aT, cl, aU, cm, aV, aW, cn, aa, aX, aY, F, aZ, G, co, a0, cp int32
	var cq, a1, H, I, J, cr, cs, ct, ab, cu, ac, ad, ae, af, ag, cv int32
	var a2, cw, cx, cy, cz, cA, cB, cC, a3, cD, cE, cF, cG, cH, cI, cJ int32
	var a4, cK, cL, ah, cM, a5, a6, cN, cO, cP, cQ, cR, cS, cT, a7, cU int32
	var cV, cW, cX, cY, cZ, c0, a8, ai, K, aj, ak, c1, c2, L, c3, c4 int32
	var c5, al, c6, c7, c8, c9, da, db, am, dc, dd, de, N, an, ao, df int32
	var dg, dh, di, dj, dk, dl, ap, dm, a9, dn, do, aq, dp, ba, dq, dr int32
	var bb, bc, ds, dt, du, dv, dw, dx, ar, dy, dz, dA, dB, dC, l, n int32
	var o, p, q, r, s, t, dD, dE, dF, dG, dH, dI, g, dJ, dK, dL int32
	u = 0
	bd = m.G1
	if bd == 2 {
		goto g
	}
	y = l0
	d = l1
	c = l2
	h = l3
	as = u
	O = u
	P = u
	Q = u
h:
	bq = m.G1
	if bq == 2 {
		goto i
	}
	i = u
j:
	bx = m.G1
	if bx == 0 {
		goto k
	}
	e = as
l:
	bz = m.G1
	au = 0
	if base.B2i32(bz == au)|base.B2i32(i == au) != 0 {
		goto m
	}
	v = O
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	W = y
	j = v
	B = P
	k = Q
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	C = W
r:
	cc = m.G1
	if cc == 0 {
		goto s
	}
	X = C
t:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	D = X
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	w = D
b:
	ch = m.G1
	if ch == 0 {
		goto x
	}
	aP = w
	aQ = c
	aR = B
y:
	aS = aP
	E = aQ
	aT = aR
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	aX = aS
	aY = E
B:
	F = aX
	aZ = aY
	G = aT
C:
	co = m.G1
	if co == 0 {
		goto D
	}
	H = d
	I = aZ
	J = h
E:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	ab = I
G:
	cu = m.G1
	if cu == 0 {
		goto H
	}
	ac = F
	ad = H
	ae = ab
	af = J
	ag = G
I:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	a8 = ac
	ai = ad
	K = ae
	aj = af
	ak = ag
M:
	c1 = m.G1
	if c1 == 0 {
		goto N
	}
	L = a8
O:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
	al = ai
Q:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
S:
	dC = m.G1
	if dC == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 32
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = bi
	d = bp
	c = bj
	h = bk
	as = bl
	O = bm
	P = bn
	Q = bo
	goto h
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = t
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 32
	m.StepsLeft = b
	return 0
i:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	i = bw
	goto j
k:
	by = m.G0
	at = by - 32
	m.G0 = at
	e = at
	goto l
m:
	av = 0
	bA = m.G1
	if bA == 2 {
		goto U
	}
	z = d
	ax = av
V:
	bH = m.G1
	if bH != 0 {
		goto W
	}
	R = 0
X:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto Y
	}
	ay = av
Z:
	if base.B2i32(bI == 0)|base.B2i32(ay == 0) != 0 {
		goto aa
	}
	S = z
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		l = y
		n = d
		o = c
		p = h
		q = O
		r = P
		s = Q
		t = 0
		goto a
	}
	v = aB
	goto n
ad:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = z
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = R
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 8
	aB = 0
	goto c
U:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	bG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	z = bF
	ax = bG
	goto V
W:
	R = ax
	goto X
Y:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ay = bP
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn3567(m, z)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ad
	}
	S = bQ
	goto ab
ac:
	if S < 0 {
		T = R
		goto d
	}
	az = S & 16777215
	bT = *(*int32)(unsafe.Add(a, _consts[51]))
	if bT <= az {
		T = 0
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(az<<4)+uint32(_consts[47])))
	T = bU
d:
	aB = T
	goto c
o:
	if v == 0 {
		goto ae
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v+68)))
	aC = b6 & 16777215
af:
	if aC == 2 {
		goto ag
	}
	A = v
ah:
	if A == 0 {
		goto ai
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(A+68)))
	aG = b9 & 16777215
aj:
	if aG == 2 {
		goto ak
	}
	V = A
al:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2381
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aH
	W = aH
	j = V
	B = -2
	k = base.B2i32(c == 2)
	goto p
ae:
	aC = 0
	goto af
ag:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[62]))
	if aE < aD {
		U = aD
		goto e
	}
	aF = aE & 16777215
	b7 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b7 <= aF {
		U = 0
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[47])))
	U = b8
e:
	A = U
	goto ah
ai:
	aG = 0
	goto aj
ak:
	ca = *(*int32)(unsafe.Add(a, _consts[46]))
	V = ca
	goto al
q:
	if k != 0 {
		F = W
		aZ = c
		G = B
		goto C
	}
	C = base.B2i32(c == 0)
	goto r
s:
	if C != 0 {
		w = C
		goto b
	}
	aI = c & 3
	if aI != 0 {
		w = aI
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = base.B2i32(aJ&31 != 5)
	if aJ&31 != 5 {
		w = aK
		goto b
	}
	X = aK
	goto t
u:
	m.StepsLeft = b - 1
	ce = Fn3601(m, d, c)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cf = m.G1
	if cf == aL {
		l = X
		n = d
		o = c
		p = h
		q = j
		r = B
		s = k
		t = aL
		goto a
	}
	D = ce
	goto v
w:
	aM = base.B2i32(D == 0)
	if D == 0 {
		w = aM
		goto b
	}
	aS = aM
	E = c
	aT = -2
	goto z
x:
	aN = c + 20
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if ci&1 == 0 {
		goto am
	}
	x = aN
an:
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y == 0 {
		ac = x
		ad = d
		ae = c
		af = h
		ag = Y
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == -1 {
		a8 = x
		ai = d
		K = c
		aj = h
		ak = Z
		goto M
	}
	aO = x + 4
	ck = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = aO
	aQ = ck
	aR = Z
	goto y
am:
	cj = *(*int32)(unsafe.Add(a, uint32(aN)))
	x = cj
	goto an
A:
	aU = E + 16
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	aV = 0
	aW = base.B2i32(cm&32 == aV)
	if aW == aV {
		goto ao
	}
	aa = aU
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	aX = aa
	aY = aW
	goto B
ao:
	cn = *(*int32)(unsafe.Add(a, uint32(aU)))
	aa = cn
	goto ap
D:
	a0 = d + 16
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cp&32 != 0 {
		goto aq
	}
	a1 = a0
ar:
	H = h | -2147483648
	I = a1
	J = e + 8
	goto E
aq:
	cq = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = cq
	goto ar
F:
	m.StepsLeft = b - 1
	cs = Fn4196(m, I, G, F, H, 17966660, J, j)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		l = F
		n = H
		o = I
		p = J
		q = j
		r = G
		s = k
		t = 2
		goto a
	}
	ab = cs
	goto G
H:
	m.G0 = e + 32
	m.StepsLeft = b
	return ab
J:
	a2 = 0
	cw = m.G1
	if cw == 2 {
		goto as
	}
	a3 = a2
at:
	cD = m.G1
	if cD == 2 {
		goto au
	}
	a4 = a2
av:
	cK = m.G1
	if cK == 0 {
		goto aw
	}
	ah = a3
ax:
	cM = m.G1
	a5 = 0
	if base.B2i32(cM == a5)|base.B2i32(a4 == a5) != 0 {
		goto ay
	}
az:
	cO = m.G1
	if cO == 0 {
		goto aA
	}
aB:
	cZ = m.G1
	if cZ == 1 {
		l = ac
		n = ad
		o = ae
		p = af
		q = j
		r = ag
		s = k
		t = 3
		goto a
	}
	goto K
as:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a3 = cC
	goto at
aC:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a6
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + a7
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ah
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + a7
	goto aB
au:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a4 = cJ
	goto av
aw:
	cL = *(*int32)(unsafe.Add(a, _consts[63]))
	ah = cL
	goto ax
ay:
	a6 = 0
	m.StepsLeft = b - 1
	Fn3992(m, ah, 16778589, a6)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aC
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	c2 = *(*int32)(unsafe.Add(a, _consts[61]))
	L = c2
	goto O
P:
	m.StepsLeft = b - 1
	c4 = Fn4210(m, K)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		l = L
		n = ai
		o = K
		p = aj
		q = j
		r = ak
		s = k
		t = 4
		goto a
	}
	al = c4
	goto Q
R:
	c7 = m.G1
	if c7 == 2 {
		goto aD
	}
	N = 16909560
	an = L
	ao = al
aE:
	df = m.G1
	if df == 2 {
		goto aF
	}
	ap = 0
aG:
	dm = m.G1
	a9 = 0
	if base.B2i32(dm == a9)|base.B2i32(ap == a9) != 0 {
		goto aH
	}
	aq = N
aI:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(ap == 1) != 0 {
		goto aJ
	}
aK:
	dr = m.G1
	if dr == 0 {
		goto aL
	}
aM:
	dB = m.G1
	if dB == 1 {
		l = L
		n = al
		o = K
		p = aj
		q = j
		r = ak
		s = k
		t = 5
		goto a
	}
	goto S
aD:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 12
	db = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	dd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	de = *(*int32)(unsafe.Add(a, uint32(am)+8))
	N = dc
	an = dd
	ao = de
	goto aE
f:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bc
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bb
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ao
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 12
	goto aM
aF:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ap = dl
	goto aG
aH:
	m.StepsLeft = b - 1
	dn = Fn4098(m, N, an, ao)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		bb = N
		bc = 0
		goto f
	}
	aq = dn
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4121(m, aq)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dq = m.G1
	if dq == ba {
		bb = aq
		bc = ba
		goto f
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4523(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aO, aP, aQ, aR, aS, c, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, I, ab, ac, ad, J, ae, af, ag, ah, ai, a3, a4, a5, a6, a7 int32
	var a8, a9, K, ba, bb, aj, L, s, bc, N, ak, p, al, bd, t, am int32
	var be, i, O, an, bf, P, Q, u, R, bg, bh, ao, bi, bj, bk, bl int32
	var ap, bm, aq, bn, ar, as, at, S, au, av, q, r, T, U, v, w int32
	var aw, ax, h, bo, ay, g, x, bp, V, bq, y, W, br, d, bs, bt int32
	var bu, X, Y, Z, az, bv, bw, bx, j, by, aA, aB, aC, z, aD, aa int32
	var bz, aE, k, l, n, A, B, C, bA, aF, bB, bC, o, aG, aH, bD int32
	var bE, bF, D, E, bG, aI, bH, bI, F, G, H, bJ, aJ, bK, aK, aL int32
	var aM, aN, bL, bM, bN, bO, bP, bQ, e, bR, bS, bT int32
	var bU int64
	f = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	I = l0
	ab = l1
	ac = f
	ad = f
	J = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	K = f
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	L = ae
	s = ah
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	au = ad
	av = J
	q = L
	r = ag
	T = ai
m:
	U = I
	v = ab
	w = ac
	aw = au
	ax = av
	h = af
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo == 0 {
		goto o
	}
	g = aw
	x = ax
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	y = w
	W = x
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	A = y
	B = W
	C = h
t:
	bA = m.G1
	aF = 0
	if base.B2i32(bA == aF)|base.B2i32(K == aF) != 0 {
		goto u
	}
v:
	bC = m.G1
	if bC == 0 {
		F = A
		G = B
		H = C
		goto b
	}
	o = A
	aG = B
	aH = C
w:
	bD = m.G1
	if bD == 0 {
		goto x
	}
	D = aG
	E = aH
y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(K == 1) != 0 {
		goto z
	}
A:
	bI = m.G1
	if bI == 0 {
		goto B
	}
C:
	F = o
	G = D
	H = E
b:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
c:
	bK = m.G1
	if bK == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 40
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
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = aT
	ab = a2
	ac = aU
	ad = aV
	J = aW
	ae = aX
	af = aY
	ag = aZ
	ah = a0
	ai = a1
	goto g
d:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aN
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 40
	m.StepsLeft = b
	return
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	K = a9
	goto i
j:
	bb = m.G0
	aj = bb - 16
	m.G0 = aj
	L = base.B2i32(I <= 0)
	s = aj
	goto k
l:
	if L != 0 {
		goto c
	}
	N = 0
	ak = *(*int32)(unsafe.Add(a, _consts[45]))
	if ak == N {
		goto G
	}
	i = ak
	O = J
H:
	an = i + 156
	if i != 0 {
		goto I
	}
J:
	P = i
	Q = O
	u = i
	R = an
e:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if bg == 1 {
		goto K
	}
L:
	if u == 0 {
		goto M
	}
	ap = u + 328
N:
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bm
O:
	ar = P
	as = Q
	at = R
	S = aq
P:
	au = ar
	av = as
	q = S
	r = at
	T = S + 16
	goto m
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(i+328)))
	ar = i
	as = O
	at = an
	S = bn
	goto P
G:
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	al = 156
	bd = base.B2i32(p == 0)
	if p == 0 {
		P = p
		Q = bd
		u = N
		R = al
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(p+28)))
	am = base.B2i32(t == 0)
	if t == 0 {
		P = t
		Q = am
		u = N
		R = al
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(t+12)))
	i = be
	O = am
	goto H
I:
	bf = *(*int32)(unsafe.Add(a, _consts[54]))
	if bf == 0 {
		goto Q
	}
	goto J
K:
	bh = *(*int32)(unsafe.Add(a, _consts[48]))
	ao = bh + 616
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bi != 0 {
		ap = ao
		goto N
	}
	goto L
M:
	bj = *(*int32)(unsafe.Add(a, _consts[48]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+32)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	aq = bl
	goto O
o:
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	g = ay
	x = base.B2i32(ay == 0)
	goto p
q:
	if x != 0 {
		F = w
		G = x
		H = h
		goto b
	}
	V = g & 3
	if V != 0 {
		F = w
		G = V
		H = h
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	y = bq
	W = V
	goto r
s:
	if y != 0 {
		o = y
		aG = W
		aH = h
		goto w
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	bs = base.B2i32(d&256 == 0)
	if d&256 == 0 {
		k = d
		l = bs
		n = h
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if bt != 0 {
		goto R
	}
	bw = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		k = d
		l = bw
		n = h
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	j = bx
S:
	bU = *(*int64)(unsafe.Add(a, uint32(j+8)))
	by = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aA = base.I32_wrap_i64(int64(uint64(bU*base.I64_extend_i32_u(g-by)) >> 48))
	aB = int32(1) << (uint(aA) % 32)
	aC = j + int32(uint32(aA)>>3)&8188 + 1852
	z = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aB & z
	if aD != 0 {
		k = j
		l = aD
		n = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = int32(int64(z) | int64(aB))
	aa = j + 24
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	aE = bz + 1
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(aE)
	k = aa
	l = aE
	n = z
a:
	A = k
	B = l
	C = n
	goto t
R:
	bu = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		k = d
		l = bu
		n = h
		goto a
	}
	X = 0
	Y = base.B2i32(d&128 == X)
	Z = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	az = *(*int32)(unsafe.Add(a, uint32(Z+36)))
	bv = base.B2i32(Y&base.B2i32(q != az) == X)
	if Y&base.B2i32(q != az) == X {
		j = Z
		goto S
	}
	k = Z
	l = bv
	n = Y
	goto a
u:
	m.StepsLeft = b - 1
	Fn4511(m, q, g)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aK = A
		aL = B
		aM = C
		aN = 0
		goto d
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	bF = *(*int32)(unsafe.Add(a, uint32(o+4)))
	D = bF
	E = bE
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, g, E)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bH = m.G1
	if bH == aI {
		aK = o
		aL = D
		aM = E
		aN = aI
		goto d
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	goto C
D:
	aJ = U - 1
	if aJ != 0 {
		U = aJ
		v = v + 4
		w = F
		aw = g
		ax = G
		h = H
		goto n
	}
	goto c
E:
	m.G0 = s + 16
	goto F
}
func Fn4576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[48]))
	aM = *(*int32)(unsafe.Add(a, _consts[45]))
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
	aP = *(*int32)(unsafe.Add(a, _consts[66]))
	if aP != 0 {
		goto R
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	D = *(*int32)(unsafe.Add(a, _consts[48]))
	aT = *(*int32)(unsafe.Add(a, _consts[45]))
	if aT == 0 {
		goto T
	}
U:
	aV = *(*int32)(unsafe.Add(a, uint32(D+584)))
	if aV != 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, _consts[66]))
	if aW != 0 {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	a0 = Fn4580(m, e, d, c, aa)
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
	Fn4496(m, e)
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
	Fn4557(m, e, h)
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
	ah = *(*int32)(unsafe.Add(a, _consts[45]))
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
	bs = Fn4447(m, J)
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
	br = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn4482(m, k, w)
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
	bR = *(*int32)(unsafe.Add(a, _consts[68]))
	O = base.B2i32(bR == 0)
	goto A
B:
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[48]))
	bT = *(*int32)(unsafe.Add(a, _consts[45]))
	if bT == 0 {
		goto at
	}
au:
	bV = *(*int32)(unsafe.Add(a, uint32(P+584)))
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[66]))
	if bW != 0 {
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	Fn4581(m)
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
func Fn4666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, al, am, an, ao, ap, c, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, d, r, C, D, E, F, G, H, I, s, J int32
	var K, L, N, aE, aF, aG, aH, aI, aJ, aK, O, aL, P, aM, j, Q int32
	var k, l, n, t, u, v, w, x, o, p, aN, aO, g, R, S, T int32
	var U, aP, aQ, aR, aS, V, aT, W, i, X, aU, aV, h, aW, Y, aX int32
	var aY, y, z, aZ, Z, q, a0, a1, aa, a2, ab, a3, ac, ad, a4, ae int32
	var af, a5, A, B, ag, ah, a6, a7, ai, aj, ak, a8, a9, ba, bb, bc int32
	var bd, be, e, bf, bg, bh int32
	var bi int64
	f = 0
	al = m.G1
	if al == 2 {
		goto b
	}
	d = l0
	r = l1
	C = f
	D = f
	E = f
	F = f
	G = f
	H = f
	I = f
	s = 1
	J = f
	K = f
	L = f
	N = f
c:
	aE = m.G1
	if aE == 2 {
		goto d
	}
	O = f
e:
	aL = m.G1
	if aL == 0 {
		goto f
	}
	j = D
	Q = E
	k = F
	l = G
	n = H
	t = I
	u = J
	v = K
	w = L
	x = N
g:
	o = C
	p = Q
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto h
	}
	h = o
i:
	aW = m.G1
	Y = 0
	if base.B2i32(aW == Y)|base.B2i32(O == Y) != 0 {
		goto j
	}
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	aa = h
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	ac = aa
o:
	ad = ac
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	aj = ad
r:
	ak = aj
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 56
	ap = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+40))
	az = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = aq
	r = aD
	C = ar
	D = as
	E = at
	F = au
	G = av
	H = aw
	I = aB
	s = aC
	J = ax
	K = ay
	L = az
	N = aA
	goto c
u:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = t
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 56
	m.StepsLeft = b
	return 0
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = aK
	goto e
f:
	P = d + 504
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	j = d + 488
	Q = 0
	k = d + 480
	l = d + 484
	n = d + 496
	t = d + 780
	u = d + 776
	v = P
	w = aM
	x = d + 492
	goto g
h:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	g = aO
	R = o
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		ad = R
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if S == 1 {
		goto w
	}
	V = S - 1
	aT = *(*int32)(unsafe.Add(a, uint32(V<<2+g)))
	W = g
	i = aT
	X = V
x:
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if i == 10 {
		g = W
		R = i
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aV = int32(uint32(aU)>>5) & 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aV)
	h = i
	goto i
w:
	T = g + 2000
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aP
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	W = U
	i = aQ
	X = aS
	goto x
j:
	m.StepsLeft = b - 1
	Fn4592(m, h)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto u
	}
	goto k
l:
	y = p + 1
	if s == 0 {
		o = h
		p = y
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	bi = *(*int64)(unsafe.Add(a, uint32(z+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(z+4)))
	Z = base.I32_wrap_i64(int64(uint64(bi*base.I64_extend_i32_u(h-aZ)) >> 48))
	q = z + int32(uint32(Z)>>3)&8188 + 828
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a0 & base.I32_rotl(int32(-2), Z)
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(a1+(y-w)) <= uint32(r) {
		o = q
		p = y
		goto a
	}
	aa = q
	goto m
n:
	ab = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(d+480)))
	if a3 != 0 {
		ak = ab
		goto s
	}
	ac = ab
	goto o
q:
	ae = 1
	af = d + 500
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	A = d + 496
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(int32(uint32(B)>>(uint(ae)%32))) < uint32(a5) {
		goto y
	}
	ai = B
z:
	*(*int32)(unsafe.Add(a, uint32(af))) = ai
	aj = ae
	goto r
y:
	*(*int32)(unsafe.Add(a, uint32(A))) = B - 1
	ag = d + 484
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah+2000)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6
	m.StepsLeft = b - 1
	Fn9848(m, ah)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = a7
	goto z
t:
	m.StepsLeft = b
	return ak
}
func Fn4758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var f, d, i, Z, aa, N, ab, q, E, aS, aT, aU, aV, aW, aX, aY int32
	var n, aZ, a0, ac, ad, o, F, j, a1, G, a2, H, r, O, a3, a4 int32
	var a5, ae, a6, a7, af, I, a8, ag, J, k, a9, K, ba, bb, ah, bc int32
	var P, bd, s, l, be, bf, ai, aj, Q, bg, R, ak, al, S, bh, t int32
	var p, u, am, an, bi, bj, bk, ao, v, bl, L, bm, bn, bo, bp, T int32
	var bq, ap, br, aq, bs, U, ar, V, as, at, au, bt, W, bu, bv, bw int32
	var av, g, bx, w, x, y, z, A, B, C, by, bz, bA, bB, bC, bD int32
	var e, bE, bF, bG int32
	var X, aw, D, ax, ay, Y, az, aA, aB, aC, aD, bH, bI int64
	h = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	f = l0
	d = l1
	i = l2
	Z = h
	aa = h
	N = h
	ab = h
	q = h
	E = h
d:
	aS = m.G1
	if aS == 2 {
		goto e
	}
	n = h
f:
	aZ = m.G1
	if aZ == 0 {
		goto g
	}
	o = Z
	F = aa
	j = ab
h:
	a1 = m.G1
	if a1 == 0 {
		goto i
	}
	H = o
	r = F
	O = N
j:
	a3 = m.G1
	if a3|H == 0 {
		goto k
	}
	a5 = m.G1
	ae = 0
	if base.B2i32(a5 == ae)|base.B2i32(n == ae) != 0 {
		goto l
	}
	af = H
m:
	I = af
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	J = O
	k = E
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	K = f
r:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	P = r
t:
	bd = m.G1
	if bd == 0 {
		g = P
		goto a
	}
	s = K
	l = P
u:
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto v
	}
	ai = I & 255
	aj = 1
	Q = s + 16
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aj) < uint32(ai) {
		goto w
	}
	R = aj
x:
	ak = bg ^ R*16843009
	al = 2139062143
	S = int32(uint32(base.I32_ctz((ak&al+al|ak^-1)&-2139062144)) >> 3)
	if uint32(int32(uint32(k)>>20)&15) <= uint32(S) {
		g = l
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q+S<<3+4)))
	t = S
	p = Q
	u = R
	am = base.B2i32(bh == d)
y:
	if am != 0 {
		goto z
	}
	an = 1
A:
	if an != 0 {
		goto B
	}
	v = t
C:
	bl = m.G1
	if bl != 0 {
		goto D
	}
	L = v - 4
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
G:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
	T = l
I:
	bq = m.G1
	if bq == 0 {
		g = T
		goto a
	}
	ap = T
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	U = L
	ar = v
	V = ap
	as = p
	at = u
	au = k
L:
	bt = m.G1
	if bt != 0 {
		goto M
	}
	W = U + 16
N:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(n == 4) != 0 {
		goto O
	}
	av = V
P:
	g = av
a:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 36
	aI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aJ
	d = aR
	i = aK
	Z = aL
	aa = aM
	N = aN
	ab = aO
	q = aP
	E = aQ
	goto d
b:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = C
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 36
	m.StepsLeft = b
	return 0
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	n = aY
	goto f
g:
	a0 = m.G0
	ac = a0 - 16
	m.G0 = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	o = ad
	F = ad & 32768
	j = ac
	goto h
i:
	if F != 0 {
		U = f
		ar = o
		V = F
		as = N
		at = q
		au = E
		goto L
	}
	G = 0
	a2 = base.B2i32(o&983040 == G)
	if o&983040 == G {
		g = G
		goto a
	}
	H = base.B2i32(o&16777216 == 0)
	r = G
	O = a2
	goto j
k:
	a4 = *(*int32)(unsafe.Add(a, _consts[69]))
	X = base.I64_extend_i32_u(a4+d) + 2198850233
	aw = 0
	D = 32
	ax = 772520036
	ay = int64(uint64(X) >> (uint(D) % 64))
	Y = 4294967295
	az = 3924458997
	aA = X & Y
	aB = az * aA
	aC = int64(uint64(aB)>>(uint(D)%64)) + az*ay
	aD = aA*ax + aC&Y
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = X*aw + aw + ax*ay + int64(uint64(aC)>>(uint(D)%64)) + int64(uint64(aD)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(j))) = aB&Y | aD<<(uint(D)%64)
	bH = *(*int64)(unsafe.Add(a, uint32(j)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(j)))
	I = base.I32_wrap_i64(bH ^ bI)
	goto n
l:
	m.StepsLeft = b - 1
	a6 = Fn4724(m, d, 2611)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		w = f
		x = H
		y = r
		z = O
		A = q
		B = E
		C = 0
		goto b
	}
	af = a6
	goto m
o:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	J = base.B2i32(ag&32768 == 0)
	k = ag
	goto p
q:
	if J != 0 {
		s = f
		l = r
		goto u
	}
	K = f + 16
	goto r
s:
	m.StepsLeft = b - 1
	bb = Fn7463(m, K, d, i)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bc = m.G1
	if bc == ah {
		w = K
		x = I
		y = r
		z = J
		A = q
		B = k
		C = ah
		goto b
	}
	P = bb
	goto t
v:
	t = I
	p = J
	u = q
	am = k
	goto y
w:
	R = ai
	goto x
z:
	an = be
	goto A
B:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(n == 2) != 0 {
		goto R
	}
	ao = t
S:
	v = ao
	goto C
R:
	m.StepsLeft = b - 1
	bj = Fn4736(m, s, u, d, t)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		w = s
		x = t
		y = l
		z = p
		A = u
		B = k
		C = 2
		goto b
	}
	ao = bj
	goto S
D:
	L = s
	goto E
F:
	switch L {
	case 0:
		g = l
		goto a
	case 1:
	default:
		ap = l
		goto J
	}
	goto G
H:
	m.StepsLeft = b - 1
	bo = Fn7463(m, p, d, i)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		w = L
		x = v
		y = l
		z = p
		A = u
		B = k
		C = 3
		goto b
	}
	T = bo
	goto I
K:
	aq = 1
	if i == 0 {
		g = aq
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p+v<<3+8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	g = aq
	goto a
M:
	W = U
	goto N
O:
	m.StepsLeft = b - 1
	bv = Fn7463(m, W, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		w = W
		x = ar
		y = V
		z = as
		A = at
		B = au
		C = 4
		goto b
	}
	av = bv
	goto P
Q:
	m.G0 = j + 16
	m.StepsLeft = b
	return g
}
func Fn4871(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aT, aU, aV, aW, aX, f, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var r, B, an, S, C, ao, D, E, F, a7, a8, a9, ba, bb, bc, bd int32
	var n, be, bf, T, ap, bg, U, aq, bh, bi, G, g, bj, bk, V, ar int32
	var bl, as, bm, bn, H, at, au, av, bo, aw, ax, W, I, bp, ay, J int32
	var bq, br, bs, bt, bu, o, bv, bw, bx, by, bz, bA, K, X, Y, Z int32
	var aa, az, bB, bC, bD, bE, bF, bG, bH, aA, bI, bJ, ab, bK, aB, bL int32
	var bM, aC, bN, bO, bP, bQ, bR, bS, bT, p, bU, bV, bW, aD, bX, ac int32
	var bY, aE, ad, ae, bZ, af, b0, b1, aF, b2, c, b3, ag, j, aG, aH int32
	var l, d, aI, k, aJ, h, b4, L, b5, b6, b7, b8, aK, aL, aM, b9 int32
	var N, ah, ca, cb, cc, q, cd, O, ce, cf, cg, aN, aO, P, ch, ci int32
	var cj, Q, ck, cl, cm, aP, cn, aQ, co, R, ai, cp, cq, cr, aR, cs int32
	var aS, aj, ak, al, ct, am, cu, s, t, u, v, w, x, y, z, A int32
	var cv, cw, cx, cy, cz, cA, i, cB, cC, cD int32
	e = 0
	aT = m.G1
	if aT == 2 {
		goto f
	}
	r = l0
	B = e
	an = e
	S = e
	C = e
	ao = e
	D = e
	E = e
	F = e
g:
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	n = e
i:
	be = m.G1
	if be == 0 {
		goto j
	}
	G = an
	g = ao
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	W = G
	I = S
m:
	bp = m.G1
	ay = 0
	if base.B2i32(bp == ay)|base.B2i32(n == ay) != 0 {
		goto n
	}
	ac = r
o:
	bY = m.G1
	if bY == 0 {
		am = ac
		goto b
	}
	aE = ac
	ad = W
	ae = I
p:
	bZ = m.G1
	if bZ != 0 {
		goto q
	}
	af = 0
r:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	c = D
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	j = ad
	aG = ae
	aH = E
	l = F
v:
	d = af
	aI = B
	k = aG
	aJ = C
	h = aH
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	N = aI
	ah = aJ
y:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	q = N
A:
	cd = m.G1
	if cd != 0 {
		goto B
	}
	O = base.B2i32(q == 2)
C:
	ce = m.G1
	if ce == 0 {
		goto D
	}
	P = O
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 3) != 0 {
		goto F
	}
	Q = q
G:
	ck = m.G1
	if ck == 0 {
		goto H
	}
	R = Q
	ai = P
I:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 4) != 0 {
		goto J
	}
	aR = R
K:
	cs = m.G1
	if cs != 0 {
		goto L
	}
	aS = h + 1
M:
	aj = aR
	ak = ai
	al = aS
c:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	am = d
b:
	cu = m.G1
	if cu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 36
	aX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = aY
	B = a6
	an = aZ
	S = a0
	C = a1
	ao = a2
	D = a3
	E = a4
	F = a5
	goto g
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = A
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = z
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 36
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
	n = bd
	goto i
j:
	bf = m.G0
	T = 16
	ap = bf - T
	m.G0 = ap
	bg = m.G0
	U = bg - T
	m.G0 = U
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aq
	bh = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	m.StepsLeft = b - 1
	bi = Fn8587(m, bh)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + T
	G = base.B2i32(bi != 0)
	g = ap
	goto k
l:
	if G != 0 {
		aE = r
		ad = G
		ae = S
		goto p
	}
	bk = m.G0
	V = bk - 16
	m.G0 = V
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ar
	bl = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	as = Fn8604(m, bl)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto P
	}
	H = 0
Q:
	m.G0 = V + 16
	at = 0
	au = base.B2i32(H&1 == at)
	if au == at {
		goto R
	}
	m.StepsLeft = b - 1
	bo = Fn7944(m, H)
	a = m.M
	b = m.StepsLeft
	aw = au
	ax = bo
S:
	W = aw
	I = ax
	goto m
P:
	bm = *(*int32)(unsafe.Add(a, uint32(as+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+32)))
	H = bn
	goto Q
R:
	av = H << 8
	aw = av
	ax = av | 14
	goto S
n:
	J = 0
	bq = m.G1
	if bq == 2 {
		goto T
	}
	K = r
	X = I
	Y = J
	Z = J
	aa = 2769
	az = J
U:
	bB = m.G1
	if bB == 2 {
		goto V
	}
	aA = J
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	ab = az
Y:
	bK = m.G1
	aB = 0
	if base.B2i32(bK == aB)|base.B2i32(aA == aB) != 0 {
		goto Z
	}
	aC = K
aa:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bX = m.G1
	if bX == 1 {
		s = r
		t = B
		u = W
		v = I
		w = C
		x = D
		y = E
		z = F
		A = 0
		goto a
	}
	ac = aD
	goto o
T:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 24
	bu = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	by = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+20))
	K = bv
	X = bw
	Y = bx
	Z = by
	aa = bz
	az = bA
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
	p = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ab
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	aD = 0
	goto d
V:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aA = bH
	goto W
X:
	m.StepsLeft = b - 1
	bJ = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	ab = bJ
	goto Y
Z:
	m.StepsLeft = b - 1
	bL = Fn3842(m, K, X, Y, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto ac
	}
	aC = bL
	goto aa
ab:
	aD = aC
	goto d
q:
	af = aE
	goto r
s:
	m.StepsLeft = b - 1
	b1 = Fn4804(m, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b2 = m.G1
	if b2 == aF {
		s = af
		t = B
		u = ad
		v = ae
		w = C
		x = D
		y = E
		z = F
		A = aF
		goto a
	}
	c = b1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ag
	j = c + 12
	aG = ag
	aH = ag
	l = c + 20
	goto v
x:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&8192 == 0 {
		goto ad
	}
	b7 = base.B2i32(uint32(k) < uint32(int32(uint32(L)>>15)&127))
	if uint32(k) < uint32(int32(uint32(L)>>15)&127) {
		aL = j
		aM = b7
		goto e
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	b8 = *(*int32)(unsafe.Add(a, _consts[70]))
	if h != 0 {
		goto af
	}
	aK = 2
ag:
	am = aK
	goto b
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(d+aL)))
	N = b9
	ah = aM
	goto y
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b5 <= k {
		goto ae
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = b6
	aM = L
	goto e
af:
	aK = b8
	goto ag
z:
	m.StepsLeft = b - 1
	cb = Fn4857(m, d, N)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		s = d
		t = N
		u = j
		v = k
		w = ah
		x = c
		y = h
		z = l
		A = 2
		goto a
	}
	q = cb
	goto A
B:
	O = ah
	goto C
D:
	if O != 0 {
		aj = q
		ak = O
		al = h
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cf&32 != 0 {
		goto ah
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = cg
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(aN+d)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	P = aO
	goto E
ah:
	aN = j
	goto ai
F:
	m.StepsLeft = b - 1
	ci = Fn8778(m, 2, g)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		s = d
		t = q
		u = j
		v = k
		w = P
		x = c
		y = h
		z = l
		A = 3
		goto a
	}
	Q = ci
	goto G
H:
	cl = base.B2i32(Q&-3 == 0)
	if Q&-3 == 0 {
		aj = cl
		ak = P
		al = h
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aP = cm & 32
	if aP != 0 {
		goto aj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = cn
ak:
	co = *(*int32)(unsafe.Add(a, uint32(aQ+d)))
	R = co
	ai = aP
	goto I
aj:
	aQ = j
	goto ak
J:
	m.StepsLeft = b - 1
	cq = Fn4930(m, R)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		s = d
		t = R
		u = j
		v = k
		w = ai
		x = c
		y = h
		z = l
		A = 4
		goto a
	}
	aR = cq
	goto K
L:
	aS = h
	goto M
N:
	d = d + 4
	aI = aj
	k = k + 1
	aJ = ak
	h = al
	goto w
O:
	m.G0 = g + 16
	m.StepsLeft = b
	return am
}
func Fn4873(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aU, aV, aW, aX, aY, f, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var r, B, an, R, C, ao, D, E, F, a8, a9, ba, bb, bc, bd, be int32
	var n, bf, bg, S, ap, bh, T, aq, bi, bj, G, g, bk, bl, U, ar int32
	var bm, as, bn, bo, H, at, au, av, bp, aw, ax, V, I, bq, ay, J int32
	var br, bs, bt, bu, bv, o, bw, bx, by, bz, bA, bB, K, W, X, Y int32
	var Z, az, bC, bD, bE, bF, bG, bH, bI, aA, bJ, bK, aa, bL, aB, bM int32
	var bN, aC, bO, bP, bQ, bR, bS, bT, bU, p, bV, bW, bX, aD, bY, ab int32
	var bZ, aE, ac, ad, b0, ae, b1, b2, aF, b3, c, b4, af, j, aG, aH int32
	var l, d, aI, k, aJ, h, b5, L, b6, b7, b8, b9, aK, aL, aM, ca int32
	var N, ag, cb, cc, cd, q, ce, O, cf, cg, ch, aN, aO, P, ci, cj int32
	var ck, ah, cl, aP, cm, aQ, cn, aR, co, Q, ai, cp, cq, cr, aS, cs int32
	var aT, aj, ak, al, ct, am, cu, s, t, u, v, w, x, y, z, A int32
	var cv, cw, cx, cy, cz, cA, i, cB, cC, cD int32
	e = 0
	aU = m.G1
	if aU == 2 {
		goto f
	}
	r = l0
	B = e
	an = e
	R = e
	C = e
	ao = e
	D = e
	E = e
	F = e
g:
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	n = e
i:
	bf = m.G1
	if bf == 0 {
		goto j
	}
	G = an
	g = ao
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	V = G
	I = R
m:
	bq = m.G1
	ay = 0
	if base.B2i32(bq == ay)|base.B2i32(n == ay) != 0 {
		goto n
	}
	ab = r
o:
	bZ = m.G1
	if bZ == 0 {
		am = ab
		goto b
	}
	aE = ab
	ac = V
	ad = I
p:
	b0 = m.G1
	if b0 != 0 {
		goto q
	}
	ae = 0
r:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	c = D
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	j = ac
	aG = ad
	aH = E
	l = F
v:
	d = ae
	aI = B
	k = aG
	aJ = C
	h = aH
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	N = aI
	ag = aJ
y:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	q = N
A:
	ce = m.G1
	if ce != 0 {
		goto B
	}
	O = base.B2i32(q == 2)
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	P = O
E:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(n == 3) != 0 {
		goto F
	}
	ah = q
G:
	cl = m.G1
	if cl == 0 {
		goto H
	}
	Q = ah
	ai = P
I:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 4) != 0 {
		goto J
	}
	aS = Q
K:
	cs = m.G1
	if cs != 0 {
		goto L
	}
	aT = h + 1
M:
	aj = aS
	ak = ai
	al = aT
c:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	am = d
b:
	cu = m.G1
	if cu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 36
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = aZ
	B = a7
	an = a0
	R = a1
	C = a2
	ao = a3
	D = a4
	E = a5
	F = a6
	goto g
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = A
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = z
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 36
	m.StepsLeft = b
	return 0
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	n = be
	goto i
j:
	bg = m.G0
	S = 16
	ap = bg - S
	m.G0 = ap
	bh = m.G0
	T = bh - S
	m.G0 = T
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aq
	bi = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	m.StepsLeft = b - 1
	bj = Fn8587(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + S
	G = base.B2i32(bj != 0)
	g = ap
	goto k
l:
	if G != 0 {
		aE = r
		ac = G
		ad = R
		goto p
	}
	bl = m.G0
	U = bl - 16
	m.G0 = U
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ar
	bm = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	as = Fn8604(m, bm)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto P
	}
	H = 0
Q:
	m.G0 = U + 16
	at = 0
	au = base.B2i32(H&1 == at)
	if au == at {
		goto R
	}
	m.StepsLeft = b - 1
	bp = Fn7944(m, H)
	a = m.M
	b = m.StepsLeft
	aw = au
	ax = bp
S:
	V = aw
	I = ax
	goto m
P:
	bn = *(*int32)(unsafe.Add(a, uint32(as+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	H = bo
	goto Q
R:
	av = H << 8
	aw = av
	ax = av | 14
	goto S
n:
	J = 0
	br = m.G1
	if br == 2 {
		goto T
	}
	K = r
	W = I
	X = J
	Y = J
	Z = 2769
	az = J
U:
	bC = m.G1
	if bC == 2 {
		goto V
	}
	aA = J
W:
	bJ = m.G1
	if bJ == 0 {
		goto X
	}
	aa = az
Y:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(aA == aB) != 0 {
		goto Z
	}
	aC = K
aa:
	bO = m.G1
	if bO == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bY = m.G1
	if bY == 1 {
		s = r
		t = B
		u = V
		v = I
		w = C
		x = D
		y = E
		z = F
		A = 0
		goto a
	}
	ab = aD
	goto o
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+20))
	K = bw
	W = bx
	X = by
	Y = bz
	Z = bA
	az = bB
	goto U
ac:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aa
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
	aD = 0
	goto d
V:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aA = bI
	goto W
X:
	m.StepsLeft = b - 1
	bK = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	aa = bK
	goto Y
Z:
	m.StepsLeft = b - 1
	bM = Fn3842(m, K, W, X, Y, Z, aa)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ac
	}
	aC = bM
	goto aa
ab:
	aD = aC
	goto d
q:
	ae = aE
	goto r
s:
	m.StepsLeft = b - 1
	b2 = Fn4804(m, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b3 = m.G1
	if b3 == aF {
		s = ae
		t = B
		u = ac
		v = ad
		w = C
		x = D
		y = E
		z = F
		A = aF
		goto a
	}
	c = b2
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = af
	j = c + 12
	aG = af
	aH = af
	l = c + 20
	goto v
x:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&8192 == 0 {
		goto ad
	}
	b8 = base.B2i32(uint32(k) < uint32(int32(uint32(L)>>15)&127))
	if uint32(k) < uint32(int32(uint32(L)>>15)&127) {
		aL = j
		aM = b8
		goto e
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	b9 = *(*int32)(unsafe.Add(a, _consts[70]))
	if h != 0 {
		goto af
	}
	aK = 2
ag:
	am = aK
	goto b
e:
	ca = *(*int32)(unsafe.Add(a, uint32(d+aL)))
	N = ca
	ag = aM
	goto y
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b6 <= k {
		goto ae
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = b7
	aM = L
	goto e
af:
	aK = b9
	goto ag
z:
	m.StepsLeft = b - 1
	cc = Fn4857(m, d, N)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		s = d
		t = N
		u = j
		v = k
		w = ag
		x = c
		y = h
		z = l
		A = 2
		goto a
	}
	q = cc
	goto A
B:
	O = ag
	goto C
D:
	if O != 0 {
		aj = q
		ak = O
		al = h
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cg&32 != 0 {
		goto ah
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = ch
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(aN+d)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	P = aO
	goto E
ah:
	aN = j
	goto ai
F:
	m.StepsLeft = b - 1
	cj = Fn8778(m, 2, g)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		s = d
		t = q
		u = j
		v = k
		w = P
		x = c
		y = h
		z = l
		A = 3
		goto a
	}
	ah = cj
	goto G
H:
	aP = ah & -3
	if aP != 0 {
		aj = aP
		ak = P
		al = h
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aQ = cm & 32
	if aQ != 0 {
		goto aj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = cn
ak:
	co = *(*int32)(unsafe.Add(a, uint32(aR+d)))
	Q = co
	ai = aQ
	goto I
aj:
	aR = j
	goto ak
J:
	m.StepsLeft = b - 1
	cq = Fn4930(m, Q)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		s = d
		t = Q
		u = j
		v = k
		w = ai
		x = c
		y = h
		z = l
		A = 4
		goto a
	}
	aS = cq
	goto K
L:
	aT = h
	goto M
N:
	d = d + 4
	aI = aj
	k = k + 1
	aJ = ak
	h = al
	goto w
O:
	m.G0 = g + 16
	m.StepsLeft = b
	return am
}
func Fn4874(m *base.Module, l0 int32) int32 {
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
	cX = *(*int32)(unsafe.Add(a, _consts[45]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[48]))
	bc = *(*int32)(unsafe.Add(a, _consts[45]))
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
	bk = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn9085(m, at, L, I)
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
	dB = *(*int32)(unsafe.Add(a, _consts[71]))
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
	bs = Fn9833(m, o, br)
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
	dW = *(*int32)(unsafe.Add(a, _consts[46]))
	dX = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = dX
	az = dW
	goto al
am:
	m.StepsLeft = b - 1
	dZ = Fn7526(m, ay, S, ax, az)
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
	ed = *(*int32)(unsafe.Add(a, _consts[45]))
	if ed == 0 {
		goto aq
	}
ar:
	bD = 2
	V = bD
	w = base.B2i32(l == bD)
	goto M
aq:
	U = *(*int32)(unsafe.Add(a, _consts[48]))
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
	eA = Fn3613(m)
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
	eD = *(*int32)(unsafe.Add(a, _consts[51]))
	if eD <= bI {
		aG = 0
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[47])))
	aG = eE
k:
	bK = aG
	goto j
aw:
	m.StepsLeft = b - 1
	eQ = Fn4805(m, l, W)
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
	fc = Fn3613(m)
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
	ff = *(*int32)(unsafe.Add(a, _consts[51]))
	if ff <= bR {
		aM = 0
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bR<<4)+uint32(_consts[47])))
	aM = fg
m:
	bT = aM
	goto l
aC:
	fs = *(*int32)(unsafe.Add(a, _consts[45]))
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
	bY = *(*int32)(unsafe.Add(a, _consts[48]))
	bZ = *(*int32)(unsafe.Add(a, _consts[45]))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn9085(m, aP, ad, aa)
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
	Fn9729(m)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto bA
	}
	goto by
bz:
	m.StepsLeft = b - 1
	cd = Fn9833(m, n, 61)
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
	aR = *(*int32)(unsafe.Add(a, _consts[71]))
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
	gp = Fn9841(m, n, aS, aQ)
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
	Fn3992(m, ai, 16845264, cj)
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
	g0 = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	g1 = Fn9839(m, B)
	a = m.M
	b = m.StepsLeft
	g2 = *(*int32)(unsafe.Add(a, _consts[46]))
	aZ = g1
	a0 = g2
	a1 = g0
	goto bT
bU:
	m.StepsLeft = b - 1
	g4 = Fn7526(m, a1, B, aZ, a0)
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
	hi = *(*int32)(unsafe.Add(a, _consts[45]))
	if hi == 0 {
		goto bX
	}
bY:
	goto aO
bX:
	al = *(*int32)(unsafe.Add(a, _consts[48]))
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
	ho = Fn4805(m, ak, j)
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
	hr = Fn4930(m, d)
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
	hL = Fn3064(m, 2, ao)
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
func Fn4970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cf, cg, ch, ci, cj, r, ck, cl, cm, cn, co, cp, cq, cr, P int32
	var o, ap, aq, a0, a1, a2, v, cs, ct, cu, cv, cw, cx, cy, d, cz int32
	var a3, a4, cA, ar, w, x, cB, a5, cC, cD, c, cE, cF, E, cG, a6 int32
	var cH, cI, a7, cJ, as, cK, y, cL, a8, cM, cN, cO, cP, cQ, a9, cR int32
	var cS, Q, ba, cT, cU, cV, cW, cX, cY, cZ, bb, c0, c1, bc, F, c2 int32
	var c3, at, bd, c4, au, be, av, c5, bf, c6, c7, aw, c8, c9, da, db int32
	var dc, dd, de, bg, df, dg, dh, bh, di, k, dj, bi, dk, dl, dm, dn int32
	var do, ax, dp, dq, dr, R, ay, bj, ds, dt, du, dv, dw, dx, dy, bk int32
	var dz, dA, az, dB, bl, bm, dC, dD, bn, dE, dF, dG, dH, dI, dJ, dK int32
	var aA, dL, dM, dN, bo, dO, l, dP, dQ, dR, dS, aB, dT, dU, dV, S int32
	var dW, z, dX, dY, dZ, d0, d1, G, d2, d3, d4, d5, d6, q, aC, aD int32
	var H, bp, d7, d8, d9, ea, eb, ec, ed, aE, ee, A, ef, eg, bq, br int32
	var bs, T, U, eh, aF, bt, ei, bu, ej, ek, el, bv, em, bw, bx, by int32
	var V, W, en, bz, eo, ep, bA, bB, bC, eq, er, es, et, eu, ev, I int32
	var ew, ex, ey, bD, ez, p, eA, eB, X, bE, eC, Y, eD, eE, eF, eG int32
	var eH, aG, eI, eJ, eK, n, J, bF, eL, eM, eN, eO, eP, eQ, eR, Z int32
	var eS, B, eT, eU, bG, bH, K, L, bI, eV, aH, bJ, eW, bK, eX, eY int32
	var eZ, bL, e0, bM, e1, aa, e2, bN, e3, e4, N, ab, ac, e5, e6, e7 int32
	var aI, aJ, aK, aL, e8, e9, fa, fb, fc, fd, aM, fe, ff, fg, fh, fi int32
	var fj, s, bO, fk, ad, fl, fm, fn, fo, fp, aN, fq, fr, fs, t, O int32
	var bP, ft, fu, fv, fw, fx, fy, fz, aO, fA, C, fB, fC, bQ, bR, bS int32
	var ae, af, fD, aP, bT, fE, bU, fF, fG, fH, bV, fI, bW, fJ, bX, fK int32
	var fL, ag, ah, fM, bY, fN, fO, bZ, b0, b1, fP, fQ, fR, fS, fT, fU int32
	var aQ, fV, fW, fX, fY, fZ, f0, b2, b3, f1, f2, f3, b4, f4, f5, ai int32
	var f6, aj, f7, f8, f9, ga, gb, ak, gc, gd, ge, gf, al, aR, b5, aS int32
	var gg, gh, gi, gj, gk, gl, gm, aT, gn, gp, b6, am, gq, b7, gr, gs int32
	var an, gt, aU, gu, aV, gv, gw, aW, aX, aY, gx, gy, b8, gz, gA, gB int32
	var b9, ca, cb, cc, gC, gD, gE, gF, gG, gH, ao, gI, gJ, gK, cd, gL int32
	var aZ, gM, gN, gO, ce, gP, e, f, g, h, i, j, gQ, gR, gS, gT int32
	var gU, gV, u, gW, gX, gY int32
	_ = gy
	D = 0
	cf = m.G1
	if cf == 2 {
		goto q
	}
	P = l0
	o = l1
	ap = l2
	aq = l3
	a0 = D
	a1 = D
	a2 = D
	v = D
r:
	cs = m.G1
	if cs == 2 {
		goto s
	}
	d = D
t:
	cz = m.G1
	if cz == 0 {
		goto u
	}
	ar = a0
	w = a1
	x = a2
v:
	cB = m.G1
	a5 = 0
	if base.B2i32(cB == a5)|base.B2i32(d == a5) != 0 {
		goto w
	}
	c = P
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	E = ar
z:
	cG = m.G1
	if E != 0 {
		goto A
	}
	a6 = 1
B:
	if a6 != 0 {
		goto C
	}
	y = E
D:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
	k = w
F:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	l = v
H:
	dP = m.G1
	if dP == 0 {
		goto I
	}
J:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	aB = y
L:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
	S = aB
N:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 6) != 0 {
		goto O
	}
	p = S
P:
	eA = m.G1
	eB = m.G1
	if eB != 0 {
		goto Q
	}
	X = base.B2i32(o&-3 == 0)
R:
	if X != 0 {
		goto S
	}
	bE = 1
T:
	if bE != 0 {
		goto U
	}
V:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto W
	}
	s = base.B2i32(ap&-3 == 0)
X:
	if s != 0 {
		goto Y
	}
	bO = 1
Z:
	if bO != 0 {
		goto aa
	}
ab:
	fZ = m.G1
	f0 = m.G1
	if f0 != 0 {
		goto ac
	}
	b2 = base.B2i32(aq&-3 == 0)
ad:
	if b2 != 0 {
		goto ae
	}
	b3 = 1
af:
	if b3 != 0 {
		goto ag
	}
ah:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(d == 10) != 0 {
		goto ai
	}
	ai = p
aj:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 11) != 0 {
		goto ak
	}
	aZ = c
al:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(d == 12) != 0 {
		goto am
	}
	ce = aZ
an:
	gP = m.G1
	if gP == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 32
	cj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	cl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	co = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	P = ck
	o = cr
	ap = cl
	aq = cm
	a0 = cn
	a1 = cp
	a2 = co
	v = cq
	goto r
a:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = j
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = i
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 32
	m.StepsLeft = b
	return 0
s:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	d = cy
	goto t
u:
	a3 = m.G0
	a4 = a3 - 16
	m.G0 = a4
	cA = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = a3
	w = cA
	x = a4
	goto v
w:
	m.StepsLeft = b - 1
	cC = Fn5068(m, P, 16831967)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		e = P
		f = o
		g = ar
		h = w
		i = v
		j = 0
		goto a
	}
	c = cC
	goto x
y:
	cF = *(*int32)(unsafe.Add(a, _consts[72]))
	E = cF
	goto z
A:
	a6 = cG
	goto B
C:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 1) != 0 {
		goto ap
	}
	as = E
aq:
	cK = m.G1
	if cK == 0 {
		goto ar
	}
as:
	y = as
	goto D
ap:
	m.StepsLeft = b - 1
	cI = Fn7938(m, 16861172, 12)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cJ = m.G1
	if cJ == a7 {
		e = c
		f = o
		g = E
		h = w
		i = v
		j = a7
		goto a
	}
	as = cI
	goto aq
ar:
	*(*int32)(unsafe.Add(a, _consts[72])) = as
	goto as
E:
	a8 = 0
	cM = m.G1
	if cM == 2 {
		goto at
	}
	Q = w
	ba = a8
au:
	cT = m.G1
	if cT == 2 {
		goto av
	}
	bb = a8
aw:
	c0 = m.G1
	if c0 == 0 {
		goto ax
	}
	F = ba
ay:
	c2 = m.G1
	if c2 == 0 {
		goto az
	}
	av = Q
aA:
	c5 = m.G1
	bf = 0
	if base.B2i32(c5 == bf)|base.B2i32(bb == bf) != 0 {
		goto aB
	}
aC:
	c7 = m.G1
	if c7 == 0 {
		goto aD
	}
	aw = av
g:
	c8 = m.G1
	if c8 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	di = m.G1
	if di == 1 {
		e = c
		f = o
		g = y
		h = w
		i = v
		j = 2
		goto a
	}
	k = bh
	goto F
at:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(a9)))
	cS = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	Q = cR
	ba = cS
	goto au
aF:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = av
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = F
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	bh = 0
	goto h
av:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bb = cZ
	goto aw
ax:
	c1 = m.G0
	bc = c1 - 16
	m.G0 = bc
	F = bc
	goto ay
az:
	if Q == 0 {
		goto aG
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Q+68)))
	at = c3 & 16777215
	bd = base.B2i32(255 < uint32(at))
	if bd == 0 {
		goto aH
	}
	be = bd
aI:
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	av = be
	goto aA
aG:
	aw = 2
	goto g
aH:
	c4 = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	au = Fn3086(m, c4, at)
	a = m.M
	b = m.StepsLeft
	if au != 2 {
		aw = au
		goto g
	}
	be = au
	goto aI
aB:
	m.StepsLeft = b - 1
	Fn4012(m, 16795137, F)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.G0 = F + 16
	bh = aw
	goto h
G:
	bi = 0
	dk = m.G1
	if dk == 2 {
		goto aJ
	}
	R = 16957631
	ay = 1
	bj = bi
aK:
	ds = m.G1
	if ds == 2 {
		goto aL
	}
	bk = bi
aM:
	dz = m.G1
	if dz == 0 {
		goto aN
	}
	az = bj
aO:
	dB = m.G1
	bl = 0
	if base.B2i32(dB == bl)|base.B2i32(bk == bl) != 0 {
		goto aP
	}
	bn = R
aQ:
	dE = m.G1
	if dE == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dO = m.G1
	if dO == 1 {
		e = c
		f = o
		g = y
		h = k
		i = v
		j = 3
		goto a
	}
	l = bo
	goto H
aJ:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(ax)))
	dq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	R = dp
	ay = dq
	bj = dr
	goto aK
aS:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bm
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = R
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	bo = 0
	goto i
aL:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bk = dy
	goto aM
aN:
	dA = *(*int32)(unsafe.Add(a, _consts[5]))
	az = dA
	goto aO
aP:
	bm = 0
	m.StepsLeft = b - 1
	dC = Fn7551(m, az, R, ay, bm)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aS
	}
	bn = dC
	goto aQ
aR:
	bo = bn
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	goto J
K:
	m.StepsLeft = b - 1
	dR = Fn8624(m, c, y, 2, x)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		e = c
		f = o
		g = y
		h = k
		i = l
		j = 4
		goto a
	}
	aB = dR
	goto L
M:
	m.StepsLeft = b - 1
	dU = Fn7233(m)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		e = c
		f = o
		g = aB
		h = k
		i = l
		j = 5
		goto a
	}
	S = dU
	goto N
O:
	z = 0
	dX = m.G1
	if dX == 2 {
		goto aT
	}
	q = S
	aC = z
	aD = z
	H = z
	bp = z
aU:
	d7 = m.G1
	if d7 == 2 {
		goto aV
	}
	aE = z
aW:
	ee = m.G1
	if ee != 0 {
		goto aX
	}
	A = base.B2i32(q == 0)
aY:
	ef = m.G1
	if ef == 0 {
		goto aZ
	}
	bs = z
	T = H
	U = A
a0:
	eh = m.G1
	if eh == 0 {
		goto a1
	}
a2:
	ei = m.G1
	bu = 0
	if base.B2i32(ei == bu)|base.B2i32(aE == bu) != 0 {
		goto a3
	}
a4:
	ek = m.G1
	if ek == 0 {
		goto a5
	}
a6:
	el = m.G1
	if el == 0 {
		goto a7
	}
	V = T
	W = U
b:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(aE == 1) != 0 {
		goto a8
	}
a9:
	ep = m.G1
	if ep == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ez = m.G1
	if ez == 1 {
		e = c
		f = o
		g = S
		h = k
		i = l
		j = 6
		goto a
	}
	p = bD
	goto P
aT:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 20
	d1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	d3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	q = d2
	aC = d3
	aD = d4
	H = d6
	bp = d5
	goto aU
k:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = bC
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bA
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	bD = 0
	goto j
aV:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aE = ed
	goto aW
aX:
	A = bp
	goto aY
aZ:
	if A != 0 {
		V = H
		W = A
		goto b
	}
	if q&3 != 0 {
		V = H
		W = A
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(q)))
	if eg&31 != 12 {
		V = H
		W = A
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q+16)))
	br = bq & -2
	bs = br
	T = bq
	U = br
	goto a0
a1:
	aF = bs
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 18079868 {
		goto a6
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aF+52)))
	if bt != 0 {
		aF = bt
		goto bb
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn4018(m, U, 18079868)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		bA = T
		bB = U
		bC = 0
		goto k
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	bv = q + 20
	if T&1 != 0 {
		goto bc
	}
	em = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = em
bd:
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx+236))) = aC
	if aD != 0 {
		goto be
	}
	by = 2
bf:
	*(*int32)(unsafe.Add(a, uint32(bx+260))) = by
	bD = q
	goto j
bc:
	bw = bv
	goto bd
be:
	by = 0
	goto bf
a8:
	m.StepsLeft = b - 1
	Fn4019(m, q, 16828144)
	a = m.M
	b = m.StepsLeft
	bz = 1
	eo = m.G1
	if eo == bz {
		bA = V
		bB = W
		bC = bz
		goto k
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	X = o
	goto R
S:
	bE = eA
	goto T
U:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(d == 7) != 0 {
		goto bg
	}
bh:
	goto V
bg:
	Y = 0
	eD = m.G1
	if eD == 2 {
		goto bi
	}
	n = p
	J = Y
	bF = Y
bj:
	eL = m.G1
	if eL == 2 {
		goto bk
	}
	Z = Y
bl:
	eS = m.G1
	if eS != 0 {
		goto bm
	}
	B = base.B2i32(n == 0)
bn:
	eT = m.G1
	if eT == 0 {
		goto bo
	}
	K = J
	L = B
	bI = Y
bp:
	eV = m.G1
	if eV == 0 {
		goto bq
	}
br:
	eW = m.G1
	bK = 0
	if base.B2i32(eW == bK)|base.B2i32(Z == bK) != 0 {
		goto bs
	}
bt:
	eY = m.G1
	if eY == 0 {
		goto bu
	}
bv:
	eZ = m.G1
	if eZ == 0 {
		goto bw
	}
	aa = n
bx:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(Z == 1) != 0 {
		goto by
	}
bz:
	e4 = m.G1
	if e4 == 0 {
		goto l
	}
	N = aa
	ab = K
	ac = L
c:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(Z == 2) != 0 {
		goto bA
	}
bB:
	e7 = m.G1
	if e7 == 0 {
		goto bC
	}
l:
	fh = m.G1
	if fh == 1 {
		e = c
		f = X
		g = p
		h = k
		i = l
		j = 7
		goto a
	}
	goto bh
bi:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aG)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	n = eI
	J = eK
	bF = eJ
	goto bj
d:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = aL
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aI
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aJ
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	goto l
bk:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	Z = eR
	goto bl
bm:
	B = bF
	goto bn
bo:
	if B != 0 {
		N = n
		ab = J
		ac = B
		goto c
	}
	if n&3 != 0 {
		N = n
		ab = J
		ac = B
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(n)))
	if eU&31 != 12 {
		N = n
		ab = J
		ac = B
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n+16)))
	bH = bG & -2
	K = bG
	L = bH
	bI = bH
	goto bp
bq:
	aH = bI
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == 18079868 {
		goto bv
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aH+52)))
	if bJ != 0 {
		aH = bJ
		goto bD
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn4018(m, L, 18079868)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		aI = n
		aJ = K
		aK = L
		aL = 0
		goto d
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	bL = n + 20
	if K&1 != 0 {
		goto bE
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = e0
bF:
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	aa = e1
	goto bx
bE:
	bM = bL
	goto bF
by:
	m.StepsLeft = b - 1
	Fn6360(m, aa)
	a = m.M
	b = m.StepsLeft
	bN = 1
	e3 = m.G1
	if e3 == bN {
		aI = aa
		aJ = K
		aK = L
		aL = bN
		goto d
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn4019(m, N, 16828144)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		aI = N
		aJ = ab
		aK = ac
		aL = 2
		goto d
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	s = X
	goto X
Y:
	bO = fi
	goto Z
aa:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 8) != 0 {
		goto bG
	}
bH:
	goto ab
bG:
	ad = 0
	fl = m.G1
	if fl == 2 {
		goto bI
	}
	t = p
	O = ad
	bP = ad
bJ:
	ft = m.G1
	if ft == 2 {
		goto bK
	}
	aO = ad
bL:
	fA = m.G1
	if fA != 0 {
		goto bM
	}
	C = base.B2i32(t == 0)
bN:
	fB = m.G1
	if fB == 0 {
		goto bO
	}
	bS = ad
	ae = O
	af = C
bP:
	fD = m.G1
	if fD == 0 {
		goto bQ
	}
bR:
	fE = m.G1
	bU = 0
	if base.B2i32(fE == bU)|base.B2i32(aO == bU) != 0 {
		goto bS
	}
bT:
	fG = m.G1
	if fG == 0 {
		goto bU
	}
bV:
	fH = m.G1
	if fH == 0 {
		goto bW
	}
	ag = ae
	ah = af
e:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(aO == 1) != 0 {
		goto bX
	}
bY:
	fO = m.G1
	if fO == 0 {
		goto bZ
	}
m:
	fY = m.G1
	if fY == 1 {
		e = c
		f = s
		g = p
		h = k
		i = l
		j = 8
		goto a
	}
	goto bH
bI:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 12
	fp = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(aN)))
	fr = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	t = fq
	O = fs
	bP = fr
	goto bJ
n:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = b1
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = t
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bZ
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 12
	goto m
bK:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	aO = fz
	goto bL
bM:
	C = bP
	goto bN
bO:
	if C != 0 {
		ag = O
		ah = C
		goto e
	}
	if t&3 != 0 {
		ag = O
		ah = C
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(t)))
	if fC&31 != 12 {
		ag = O
		ah = C
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(t+16)))
	bR = bQ & -2
	bS = bR
	ae = bQ
	af = bR
	goto bP
bQ:
	aP = bS
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 18079868 {
		goto bV
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aP+52)))
	if bT != 0 {
		aP = bT
		goto b0
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn4018(m, af, 18079868)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		bZ = ae
		b0 = af
		b1 = 0
		goto n
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	bV = t + 20
	if ae&1 != 0 {
		goto b1
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = fI
b2:
	fJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = fJ + 256
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	fL = fK | 16
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(fL)
	goto m
b1:
	bW = bV
	goto b2
bX:
	m.StepsLeft = b - 1
	Fn4019(m, t, 16828144)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fN = m.G1
	if fN == bY {
		bZ = ag
		b0 = ah
		b1 = bY
		goto n
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	b2 = s
	goto ad
ae:
	b3 = fZ
	goto af
ag:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(d == 9) != 0 {
		goto b3
	}
b4:
	goto ah
b3:
	m.StepsLeft = b - 1
	Fn7238(m, p)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		e = c
		f = s
		g = p
		h = k
		i = l
		j = 9
		goto a
	}
	goto b4
ai:
	b4 = 1
	m.StepsLeft = b - 1
	f4 = Fn7239(m, p, 2, c, b4)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == b4 {
		e = c
		f = s
		g = p
		h = k
		i = l
		j = 10
		goto a
	}
	ai = f4
	goto aj
ak:
	aj = 0
	f7 = m.G1
	if f7 == 2 {
		goto b5
	}
	al = c
	aR = aj
	b5 = aj
	aS = aj
b6:
	gg = m.G1
	if gg == 2 {
		goto b7
	}
	aT = aj
b8:
	gn = m.G1
	if gn == 0 {
		goto b9
	}
	am = b5
ca:
	gq = m.G1
	b7 = 0
	if base.B2i32(gq == b7)|base.B2i32(aT == b7) != 0 {
		goto cb
	}
	an = al
cc:
	gt = m.G1
	if gt != 0 {
		goto cd
	}
	aU = base.B2i32(an == 0)
ce:
	gu = m.G1
	if gu == 0 {
		goto cf
	}
	aW = an
	aX = aU
	aY = aS
cg:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aT == 1) != 0 {
		goto ch
	}
ci:
	gA = m.G1
	if gA == 0 {
		goto cj
	}
f:
	gB = m.G1
	if gB == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gL = m.G1
	if gL == 1 {
		e = c
		f = s
		g = ai
		h = k
		i = l
		j = 11
		goto a
	}
	aZ = cd
	goto al
b5:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 16
	gb = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(ak)))
	gd = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = gc
	aR = gf
	b5 = gd
	aS = ge
	goto b6
p:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = cc
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = b9
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cb
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	cd = 0
	goto o
b7:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	aT = gm
	goto b8
b9:
	gp = m.G0
	b6 = gp - 16
	m.G0 = b6
	am = b6
	goto ca
cb:
	m.StepsLeft = b - 1
	gr = Fn5056(m, al)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		b9 = al
		ca = aR
		cb = aS
		cc = 0
		goto p
	}
	an = gr
	goto cc
cd:
	aU = aR
	goto ce
cf:
	if aU != 0 {
		goto f
	}
	aV = an + 16
	gv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if gv == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6532(m)
	a = m.M
	b = m.StepsLeft
	gw = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = aV
	aX = gw
	aY = am + 12
	goto cg
ch:
	m.StepsLeft = b - 1
	gy = Fn6535(m, aX, aY)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	gz = m.G1
	if gz == b8 {
		b9 = aW
		ca = aX
		cb = aY
		cc = b8
		goto p
	}
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	goto f
ck:
	m.G0 = am + 16
	cd = 2
	goto o
am:
	m.StepsLeft = b - 1
	gN = Fn4964(m, ai)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		e = aZ
		f = s
		g = ai
		h = k
		i = l
		j = 12
		goto a
	}
	ce = gN
	goto an
ao:
	m.G0 = x + 16
	m.StepsLeft = b
	return ce
}
func Fn5032(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aN, aO, aP, aQ, aR, H, aS, aT, aU, e, w, ae, aV, aW, aX int32
	var aY, aZ, a0, a1, d, a2, p, a3, I, J, k, q, a4, af, K, a5 int32
	var ag, a6, a7, r, ah, ai, c, L, a8, aj, a9, ba, bb, x, j, bc int32
	var ak, al, am, N, bd, be, bf, y, bg, bh, an, O, bi, bj, bk, l int32
	var bl, ao, ap, aq, ar, as, at, s, t, n, bm, o, u, v, bn, bo int32
	var bp, au, P, Q, bq, br, z, bs, bt, bu, R, A, B, bv, S, bw int32
	var bx, by, bz, bA, av, bB, bC, aw, ax, bD, bE, bF, bG, bH, bI, bJ int32
	var ay, bK, bL, T, az, U, V, bM, aA, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, aB, bV, bW, bX, bY, bZ, b0, C, b1, b2, b3, W, D, E, b4 int32
	var X, b5, b6, b7, b8, b9, aC, ca, cb, aD, aE, cc, cd, ce, cf, cg int32
	var ch, ci, aF, cj, ck, Y, aG, Z, aa, cl, aH, cm, cn, co, cp, cq int32
	var cr, cs, ct, aI, cu, cv, cw, cx, cy, cz, F, cA, cB, cC, aJ, ab int32
	var aK, cD, cE, cF, cG, cH, cI, cJ, cK, ac, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, aL, cT, cU, cV, cW, cX, cY, cZ, aM, c0, c1, c2, c3, c4 int32
	var c5, c6, f, g, h, i, c7, c8, c9, da, db, dc, ad, dd, de, df int32
	G = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	e = l0
	w = G
	ae = G
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	d = G
i:
	a2 = m.G1
	if a2 != 0 {
		goto j
	}
	p = base.B2i32(e == 0)
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	k = w
	q = p
m:
	a4 = m.G1
	if q != 0 {
		goto n
	}
	af = 1
o:
	K = 0
	a5 = m.G1
	if base.B2i32(a5 == K)|base.B2i32(d == K) != 0 {
		goto p
	}
	ag = K
q:
	if ag != 0 {
		goto r
	}
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	c = e
	L = q
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	x = k
	j = L
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	N = x
A:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	y = N
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	O = y
E:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	l = O
G:
	bl = m.G1
	if bl == 0 {
		goto H
	}
	ar = c
	as = l
	at = j
I:
	s = ar
	t = as
	n = at
b:
	bm = m.G1
	if bm == 0 {
		goto J
	}
	o = s
	u = t
	v = n
c:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	au = o
	P = u
	Q = v
N:
	bq = m.G1
	if bq == 0 {
		goto O
	}
	z = au
P:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	R = z
	A = P
	B = Q
T:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
V:
	bZ = m.G1
	if bZ == 0 {
		goto W
	}
	C = R
X:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
Z:
	b3 = m.G1
	if b3 == 0 {
		goto aa
	}
	W = C
	D = A
	E = B
ab:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 8) != 0 {
		goto ac
	}
ad:
	cy = m.G1
	if cy == 0 {
		goto ae
	}
	F = W
af:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 9) != 0 {
		goto ag
	}
ah:
	cC = m.G1
	if cC == 0 {
		goto ai
	}
	aJ = F
	ab = D
	aK = E
aj:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 10) != 0 {
		goto ak
	}
al:
	c6 = m.G1
	if c6 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 12
	aR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	aT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e = aS
	w = aU
	ae = aT
	goto g
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = i
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = f
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = h
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	m.StepsLeft = b
	return 0
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	d = a1
	goto i
j:
	p = ae
	goto k
l:
	if p != 0 {
		o = e
		u = w
		v = p
		goto c
	}
	if e&3 != 0 {
		o = e
		u = w
		v = p
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = I & 2048
	if J != 0 {
		o = e
		u = J
		v = I
		goto c
	}
	k = J
	q = base.B2i32(I&16415 != 16389)
	goto m
n:
	af = a4
	goto o
p:
	ag = af
	goto q
r:
	m.StepsLeft = b - 1
	Fn7563(m, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = e
		g = k
		h = q
		i = 0
		goto a
	}
	goto s
t:
	r = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if r == 0 {
		au = r
		P = k
		Q = q
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r+8)))
	ai = base.B2i32(ah < 0)
	if ah < 0 {
		R = r
		A = k
		B = ai
		goto T
	}
	c = r
	L = ai
	goto u
v:
	m.StepsLeft = b - 1
	Fn5015(m, c)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a9 = m.G1
	if a9 == aj {
		f = c
		g = k
		h = L
		i = aj
		goto a
	}
	goto w
x:
	bb = *(*int32)(unsafe.Add(a, uint32(c+96)))
	x = bb
	j = 0
	goto y
z:
	if x != 0 {
		s = c
		t = x
		n = j
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if ak != 0 {
		s = c
		t = ak
		n = j
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+8)))
	am = base.B2i32(al < 0)
	if al < 0 {
		W = c
		D = am
		E = j
		goto ab
	}
	N = am
	goto A
B:
	m.StepsLeft = b - 1
	be = Fn5033(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		f = c
		g = N
		h = j
		i = 2
		goto a
	}
	y = be
	goto C
D:
	bh = base.B2i32(0 <= y)
	if 0 <= y {
		s = c
		t = bh
		n = j
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if an != 0 {
		O = an
		goto E
	}
	m.StepsLeft = b
	return 6
F:
	m.StepsLeft = b - 1
	bj = Fn5034(m, c, 262144)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		f = c
		g = O
		h = j
		i = 3
		goto a
	}
	l = bj
	goto G
H:
	if l&-5 != 2 {
		aJ = c
		ab = l
		aK = j
		goto aj
	}
	ao = base.B2i32(l != 2)
	if l != 2 {
		s = c
		t = ao
		n = j
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ap != 0 {
		goto an
	}
	aq = 6
ao:
	ar = ap
	as = ao
	at = aq
	goto I
an:
	aq = 0
	goto ao
J:
	m.StepsLeft = b
	return n
K:
	m.StepsLeft = b - 1
	Fn4102(m, o)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		f = o
		g = u
		h = v
		i = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	br = *(*int32)(unsafe.Add(a, _consts[63]))
	z = br
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3992(m, z, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		f = z
		g = P
		h = Q
		i = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	S = 0
	bw = m.G1
	if bw == 2 {
		goto ap
	}
	aw = S
	ax = S
aq:
	bD = m.G1
	if bD == 2 {
		goto ar
	}
	ay = S
as:
	bK = m.G1
	if bK == 0 {
		goto at
	}
	U = aw
	V = ax
au:
	bM = m.G1
	aA = 0
	if base.B2i32(bM == aA)|base.B2i32(ay == aA) != 0 {
		goto av
	}
aw:
	bO = m.G1
	if bO == 0 {
		goto ax
	}
d:
	bY = m.G1
	if bY == 1 {
		f = R
		g = A
		h = B
		i = 6
		goto a
	}
	goto V
ap:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	bC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = bC
	ax = bB
	goto aq
ay:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = V
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = U
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	goto d
ar:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ay = bJ
	goto as
at:
	bL = m.G0
	T = bL - 16
	m.G0 = T
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = az
	U = az
	V = T
	goto au
av:
	m.StepsLeft = b - 1
	Fn8086(m, U)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ay
	}
	goto aw
ax:
	m.G0 = V + 16
	goto d
W:
	b0 = *(*int32)(unsafe.Add(a, _consts[63]))
	C = b0
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3992(m, C, 17968272, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = C
		g = A
		h = B
		i = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	X = 0
	b5 = m.G1
	if b5 == 2 {
		goto az
	}
	aD = X
	aE = X
aA:
	cc = m.G1
	if cc == 2 {
		goto aB
	}
	aF = X
aC:
	cj = m.G1
	if cj == 0 {
		goto aD
	}
	Z = aD
	aa = aE
aE:
	cl = m.G1
	aH = 0
	if base.B2i32(cl == aH)|base.B2i32(aF == aH) != 0 {
		goto aF
	}
aG:
	cn = m.G1
	if cn == 0 {
		goto aH
	}
e:
	cx = m.G1
	if cx == 1 {
		f = W
		g = D
		h = E
		i = 8
		goto a
	}
	goto ad
az:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aC)))
	cb = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = cb
	aE = ca
	goto aA
aI:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = Z
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	goto e
aB:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aF = ci
	goto aC
aD:
	ck = m.G0
	Y = ck - 16
	m.G0 = Y
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aG
	Z = aG
	aa = Y
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn8086(m, Z)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aI
	}
	goto aG
aH:
	m.G0 = aa + 16
	goto e
ae:
	cz = *(*int32)(unsafe.Add(a, _consts[63]))
	F = cz
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3992(m, F, 17968272, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		f = F
		g = D
		h = E
		i = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cE = m.G1
	if cE == 2 {
		goto aJ
	}
	ac = ab
aK:
	cL = m.G1
	cM = m.G1
	if cM == 2 {
		goto aL
	}
	aL = 0
aM:
	if base.B2i32(cL == 0)|base.B2i32(aL == 0) != 0 {
		goto aN
	}
aO:
	cU = m.G1
	if cU == 0 {
		goto aP
	}
aQ:
	c5 = m.G1
	if c5 == 1 {
		f = aJ
		g = ab
		h = aK
		i = 10
		goto a
	}
	goto al
aJ:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ac = cK
	goto aK
aR:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + aM
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ac
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + aM
	goto aQ
aL:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aL = cS
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4133(m, ac, 6, 10)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto aR
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5052(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, c, v, w, x, y, z, A, B, i int32
	var C, D, j, E, F, G, f, H, k, g, h, l, I, d, J, K int32
	var e, L, N, O, P, Q, R, n, S, T, U, V, W int32
	o = m.G1
	if o == 2 {
		goto c
	}
	c = l0
d:
	v = m.G1
	if v == 2 {
		goto e
	}
	i = 0
f:
	C = m.G1
	if C|c == 0 {
		goto g
	}
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(i == j) != 0 {
		goto h
	}
i:
	F = m.G1
	if F == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	c = u
	goto d
k:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(P))) = R + n
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + n
	m.StepsLeft = b
	return 0
e:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = B
	goto f
g:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn5053(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto k
	}
	goto i
j:
	G = m.G0
	f = G - 16
	m.G0 = f
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	if H != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn9848(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return 1
l:
	k = *(*int32)(unsafe.Add(a, _consts[45]))
	if k == 0 {
		goto m
	}
	d = k
n:
	if d == 0 {
		e = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[54]))
	if J != 0 {
		e = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn4537(m, K, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	L = Fn4447(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, L, c)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if l == 0 {
		e = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l+12)))
	d = I
	goto n
}
func Fn5155(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, bi, bj, bk, bl, bm, N, bn, bo, e, aC, bp, bq, br, bs, bt int32
	var bu, bv, c, bw, w, bx, aD, O, x, by, aE, P, bz, aF, bA, bB int32
	var p, bC, aG, aH, f, Q, bD, bE, aI, bF, y, bG, aJ, R, bH, bI int32
	var bJ, bK, z, bL, bM, bN, aK, S, aL, aM, aN, T, U, bO, aO, bP int32
	var bQ, bR, bS, bT, V, bU, aP, bV, bW, bX, bY, bZ, b0, b1, aQ, b2 int32
	var aR, b3, A, b4, aS, aT, b5, b6, k, b7, aU, aV, aW, b8, aX, b9 int32
	var ca, cb, cc, cd, ce, cf, W, cg, ch, ci, X, cj, Y, ck, q, r int32
	var cl, cm, cn, aY, Z, co, cp, B, cq, cr, cs, aa, C, ct, ab, cu int32
	var cv, cw, cx, cy, aZ, cz, cA, a0, a1, cB, cC, cD, cE, cF, cG, cH int32
	var a2, cI, cJ, ac, a3, ad, ae, cK, a4, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, a5, cT, cU, cV, cW, cX, cY, D, cZ, c0, c1, E, af, c2, ag int32
	var c3, c4, c5, c6, c7, ah, c8, c9, da, n, a6, a7, db, dc, dd, de int32
	var df, dg, dh, F, di, dj, dk, G, s, dl, a8, dm, dn, t, do, H int32
	var dp, dq, dr, I, ds, dt, a9, du, ai, dv, dw, dx, aj, ak, al, am int32
	var dy, dz, dA, dB, dC, dD, an, dE, dF, dG, dH, dI, ao, ba, dJ, dK int32
	var dL, ap, aq, dM, dN, dO, dP, dQ, dR, ar, dS, dT, dU, J, as, at int32
	var dV, dW, dX, dY, dZ, d0, d1, au, d2, bb, d3, d4, av, d5, bc, d6 int32
	var d7, bd, be, d8, d9, ea, eb, ec, ed, aw, ee, ef, eg, eh, ei, g int32
	var h, i, ej, ek, el, em, en, eo, ax, ep, eq, er int32
	var es, d, et, u, eu, ay, K, ev, ew, o, bf, bg, l, v, az, L int64
	var aA, bh, j int64
	_ = dt
	aB = 0
	bi = m.G1
	if bi == 2 {
		goto h
	}
	e = l0
	aC = aB
	d = 0
i:
	bp = m.G1
	if bp == 2 {
		goto j
	}
	c = aB
k:
	bw = m.G1
	if bw != 0 {
		goto l
	}
	w = base.B2i32(e == 0)
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	x = w
o:
	by = m.G1
	if x != 0 {
		goto p
	}
	aE = 1
q:
	P = 0
	bz = m.G1
	if base.B2i32(bz == P)|base.B2i32(c == P) != 0 {
		goto r
	}
	aF = P
s:
	if aF != 0 {
		goto t
	}
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	f = e
	Q = x
w:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(c == 1) != 0 {
		goto x
	}
	y = Q
y:
	bG = m.G1
	if bG == 0 {
		goto z
	}
	R = y
A:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(c == 2) != 0 {
		goto B
	}
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	z = R
E:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(c == 3) != 0 {
		goto F
	}
	u = d
G:
	bN = m.G1
	if bN == 0 {
		goto H
	}
	T = f
	U = z
	K = u
I:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(c == 4) != 0 {
		goto J
	}
	Y = T
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	q = Y
	r = U
	v = K
b:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(c == 5) != 0 {
		goto M
	}
N:
	cn = m.G1
	if cn == 0 {
		goto O
	}
	aY = q
	Z = r
	az = v
P:
	co = m.G1
	if co == 0 {
		goto Q
	}
	B = aY
R:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(c == 6) != 0 {
		goto S
	}
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
	aa = B
	C = Z
	L = az
V:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(c == 7) != 0 {
		goto W
	}
X:
	cX = m.G1
	if cX == 0 {
		goto Y
	}
	D = aa
Z:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(c == 8) != 0 {
		goto aa
	}
ab:
	c1 = m.G1
	if c1 == 0 {
		goto ac
	}
	E = D
	af = C
	aA = L
ad:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(c == 9) != 0 {
		goto ae
	}
af:
	dI = m.G1
	if dI == 0 {
		goto ag
	}
	ao = E
	ba = af
	bh = aA
ah:
	dJ = m.G1
	if dJ == 0 {
		goto ai
	}
	ap = ao
	aq = ba
aj:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(c == 10) != 0 {
		goto ak
	}
al:
	ei = m.G1
	if ei == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	es = *(*int64)(unsafe.Add(a, uint32(N)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = bn
	aC = bo
	d = es
	goto i
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = i
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = g
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = j
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 16
	m.StepsLeft = b
	return 0
j:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	c = bv
	goto k
l:
	w = aC
	goto m
n:
	if w != 0 {
		q = e
		r = w
		v = d
		goto b
	}
	aD = e & 3
	if aD != 0 {
		q = e
		r = aD
		v = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O&2048 != 0 {
		q = e
		r = O
		v = d
		goto b
	}
	x = base.B2i32(O&16415 != 16389)
	goto o
p:
	aE = by
	goto q
r:
	aF = aE
	goto s
t:
	m.StepsLeft = b - 1
	Fn7563(m, e)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		g = e
		h = x
		j = d
		i = 0
		goto a
	}
	goto u
v:
	p = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bC = base.B2i32(p == 0)
	if p == 0 {
		aY = p
		Z = bC
		az = d
		goto P
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p+8)))
	aH = base.B2i32(aG < 0)
	if aG < 0 {
		aa = p
		C = aH
		L = d
		goto V
	}
	f = p
	Q = aH
	goto w
x:
	m.StepsLeft = b - 1
	bE = Fn5016(m, f)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bF = m.G1
	if bF == aI {
		g = f
		h = Q
		j = d
		i = aI
		goto a
	}
	y = bE
	goto y
z:
	aJ = base.B2i32(y < 0)
	if y < 0 {
		E = f
		af = aJ
		aA = d
		goto ad
	}
	R = aJ
	goto A
B:
	m.StepsLeft = b - 1
	Fn5021(m, f, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = f
		h = R
		j = d
		i = 2
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	z = bK
	goto E
F:
	m.StepsLeft = b - 1
	et = Fn9717(m, z)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = f
		h = z
		j = d
		i = 3
		goto a
	}
	u = et
	goto G
H:
	aK = base.B2i32(0 <= u)
	if aK == 0 {
		goto an
	}
	aL = aK
ao:
	eu = int64(*(*int32)(unsafe.Add(a, uint32(f+56))))
	ay = u - eu
	aM = base.B2i32(2147483647 < uint64(ay+1073741824))
	if aM == 0 {
		goto ap
	}
	T = aM
	U = aL
	K = ay
	goto I
an:
	S = *(*int32)(unsafe.Add(a, _consts[61]))
	if S != 0 {
		ao = f
		ba = S
		bh = u
		goto ah
	}
	aL = S
	goto ao
ap:
	aN = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(ay)<<(uint(aN)%32) | aN
J:
	aO = 0
	bP = m.G1
	if bP == 2 {
		goto aq
	}
	o = K
	aP = aO
	bf = 0
ar:
	bV = m.G1
	if bV == 2 {
		goto as
	}
	aQ = aO
at:
	b2 = m.G1
	if b2 == 0 {
		goto au
	}
	A = aP
	l = bf
av:
	b4 = m.G1
	aS = 0
	if base.B2i32(b4 == aS)|base.B2i32(aQ == aS) != 0 {
		goto aw
	}
	k = A
ax:
	b7 = m.G1
	if b7 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cj = m.G1
	if cj == 1 {
		g = T
		h = U
		j = K
		i = 4
		goto a
	}
	Y = X
	goto K
aq:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 20
	bT = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bT)))
	ev = *(*int64)(unsafe.Add(a, uint32(V)))
	ew = *(*int64)(unsafe.Add(a, uint32(V)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(V)+8))
	o = ev
	aP = bU
	bf = ew
	goto ar
az:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(W))) = o
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(W)+12)) = l
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 20
	X = 0
	goto c
as:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aQ = b1
	goto at
au:
	if !(uint64(o+1073741824) <= 2147483647) {
		bg = o >> 63
		b3 = *(*int32)(unsafe.Add(a, _consts[16]))
		A = b3
		l = bg ^ o - bg
		goto av
	}
	aR = 1
	X = base.I32_wrap_i64(o)<<(uint(aR)%32) | aR
	goto c
aw:
	aT = 1
	m.StepsLeft = b - 1
	b5 = Fn3251(m, A, 2, aT)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == aT {
		goto az
	}
	k = b5
	goto ax
ay:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if aU&16384 != 0 {
		goto aA
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int64)(unsafe.Add(a, uint32(b8))) = l
	if 4294967296 <= uint64(l) {
		goto aB
	}
	aX = base.B2i32(base.I32_wrap_i64(l) != 0)
aC:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aX
aD:
	if o < 0 {
		goto aE
	}
aF:
	X = k
	goto c
aA:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = l
	if base.I32_wrap_i64(l) != 0 {
		goto aG
	}
	aV = 0
aH:
	if 4294967296 <= uint64(l) {
		goto aI
	}
	aW = aV
aJ:
	*(*int32)(unsafe.Add(a, uint32(k))) = aU&-16744449 | aW
	goto aD
aG:
	aV = 32768
	goto aH
aI:
	aW = 65536
	goto aJ
aB:
	aX = 2
	goto aC
aE:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b9 & -8193
	goto aF
L:
	m.StepsLeft = b
	return Y
M:
	m.StepsLeft = b - 1
	Fn4102(m, q)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = q
		h = r
		j = v
		i = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cp = *(*int32)(unsafe.Add(a, _consts[63]))
	B = cp
	goto R
S:
	m.StepsLeft = b - 1
	Fn3992(m, B, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		g = B
		h = Z
		j = az
		i = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ab = 0
	cu = m.G1
	if cu == 2 {
		goto aK
	}
	a0 = ab
	a1 = ab
aL:
	cB = m.G1
	if cB == 2 {
		goto aM
	}
	a2 = ab
aN:
	cI = m.G1
	if cI == 0 {
		goto aO
	}
	ad = a0
	ae = a1
aP:
	cK = m.G1
	a4 = 0
	if base.B2i32(cK == a4)|base.B2i32(a2 == a4) != 0 {
		goto aQ
	}
aR:
	cM = m.G1
	if cM == 0 {
		goto aS
	}
e:
	cW = m.G1
	if cW == 1 {
		g = aa
		h = C
		j = L
		i = 7
		goto a
	}
	goto X
aK:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = cA
	a1 = cz
	goto aL
aT:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ae
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ad
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	goto e
aM:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	a2 = cH
	goto aN
aO:
	cJ = m.G0
	ac = cJ - 16
	m.G0 = ac
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = a3
	ad = a3
	ae = ac
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn8086(m, ad)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto aT
	}
	goto aR
aS:
	m.G0 = ae + 16
	goto e
Y:
	cY = *(*int32)(unsafe.Add(a, _consts[63]))
	D = cY
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3992(m, D, 17968272, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		g = D
		h = C
		j = L
		i = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ag = 0
	c3 = m.G1
	if c3 == 2 {
		goto aU
	}
	n = E
	a6 = ag
	a7 = ag
aV:
	db = m.G1
	if db == 2 {
		goto aW
	}
	F = ag
aX:
	di = m.G1
	if di == 0 {
		goto aY
	}
	G = a6
	s = a7
aZ:
	dl = m.G1
	a8 = 0
	if base.B2i32(dl == a8)|base.B2i32(F == a8) != 0 {
		goto a0
	}
	t = G
a1:
	do = m.G1
	if do != 0 {
		goto a2
	}
	H = base.B2i32(s != 64)
a3:
	dp = m.G1
	if dp == 0 {
		goto a4
	}
	I = n
a5:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(F == 1) != 0 {
		goto a6
	}
a7:
	ai = I
f:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(F == 2) != 0 {
		goto a8
	}
a9:
	dx = m.G1
	if dx == 0 {
		goto ba
	}
bb:
	dH = m.G1
	if dH == 1 {
		g = E
		h = af
		j = aA
		i = 9
		goto a
	}
	goto af
aU:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	n = c8
	a6 = da
	a7 = c9
	goto aV
d:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = am
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ak
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	goto bb
aW:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	F = dh
	goto aX
aY:
	dj = *(*int32)(unsafe.Add(a, _consts[61]))
	dk = *(*int32)(unsafe.Add(a, uint32(n+24)))
	G = dk
	s = dj
	goto aZ
a0:
	m.StepsLeft = b - 1
	dm = Fn4098(m, 16868137, s, G)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		aj = n
		ak = G
		al = s
		am = 0
		goto d
	}
	t = dm
	goto a1
a2:
	H = s
	goto a3
a4:
	if H != 0 {
		ai = n
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if dq&131072 == 0 {
		ai = n
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, _consts[74]))
	I = dr
	goto a5
a6:
	m.StepsLeft = b - 1
	dt = Fn8499(m, t, I, 27)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	du = m.G1
	if du == a9 {
		aj = I
		ak = t
		al = H
		am = a9
		goto d
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4121(m, t)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aj = ai
		ak = t
		al = H
		am = 2
		goto d
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dK = *(*int32)(unsafe.Add(a, _consts[61]))
	dL = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	ap = dL
	aq = dK
	goto aj
ak:
	dN = m.G1
	if dN == 2 {
		goto bc
	}
	J = 16849298
	as = aq
	at = ap
bd:
	dV = m.G1
	if dV == 2 {
		goto be
	}
	au = 0
bf:
	d2 = m.G1
	bb = 0
	if base.B2i32(d2 == bb)|base.B2i32(au == bb) != 0 {
		goto bg
	}
	av = J
bh:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(au == 1) != 0 {
		goto bi
	}
bj:
	d7 = m.G1
	if d7 == 0 {
		goto bk
	}
bl:
	eh = m.G1
	if eh == 1 {
		g = ap
		h = aq
		j = bh
		i = 10
		goto a
	}
	goto al
bc:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(ar)))
	dT = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	J = dS
	as = dT
	at = dU
	goto bd
g:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = be
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	goto bl
be:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	au = d1
	goto bf
bg:
	m.StepsLeft = b - 1
	d3 = Fn4098(m, J, as, at)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		bd = J
		be = 0
		goto g
	}
	av = d3
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4121(m, av)
	a = m.M
	b = m.StepsLeft
	bc = 1
	d6 = m.G1
	if d6 == bc {
		bd = av
		be = bc
		goto g
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5172(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bU, bV, bW, bX, bY, t, bZ, b0, b1, b2, b3, o, aI, A, aJ int32
	var aK, b4, b5, b6, b7, b8, b9, ca, d, cb, cc, aL, aM, cd, B, p int32
	var u, ce, aN, cf, aO, X, cg, ch, ci, cj, ck, Y, cl, cm, cn, i int32
	var aP, aQ, co, cp, cq, cr, cs, ct, cu, Z, cv, cw, aR, aS, v, cx int32
	var C, q, cy, aT, cz, cA, aa, cB, cC, cD, aU, cE, aV, cF, aW, aX int32
	var cG, cH, cI, cJ, cK, cL, ab, cM, cN, cO, aY, cP, ac, cQ, l, cR int32
	var aZ, a0, cS, cT, cU, cV, cW, ad, cX, cY, cZ, D, ae, a1, c0, c1 int32
	var c2, c3, c4, c5, c6, a2, c7, c8, af, c9, a3, a4, da, db, a5, dc int32
	var dd, de, df, dg, dh, di, ag, dj, dk, dl, a6, a7, dm, c, dn, a8 int32
	var r, do, E, w, dp, F, dq, dr, ds, dt, du, G, dv, dw, dx, dy int32
	var ah, a9, ba, bb, dz, dA, dB, dC, dD, dE, dF, ai, dG, dH, aj, dI int32
	var H, I, ak, J, dJ, bc, dK, dL, K, dM, dN, bd, be, dO, dP, bf int32
	var dQ, bg, bh, dR, bi, bj, dS, dT, dU, dV, dW, dX, L, dY, dZ, d0 int32
	var bk, d1, N, d2, al, d3, d4, d5, d6, d7, am, d8, d9, ea, an, j int32
	var bl, eb, ec, ed, ee, ef, eg, eh, ao, ei, ej, ap, bm, O, ek, el int32
	var em, bn, en, eo, aq, ep, P, eq, er, bo, es, bp, et, bq, br, eu int32
	var ev, ew, ex, ey, ez, ar, eA, eB, eC, bs, eD, as, eE, bt, eF, eG int32
	var bu, eH, bv, at, n, eI, eJ, bw, Q, bx, by, eK, eL, eM, au, eN int32
	var R, eO, eP, bz, eQ, eR, eS, eT, eU, S, eV, eW, eX, eY, av, aw int32
	var x, bA, eZ, e0, e1, e2, e3, e4, e5, bB, e6, e7, ax, ay, e8, bC int32
	var e9, fa, bD, fb, fc, fd, fe, ff, fg, fh, T, fi, fj, fk, bE, fl int32
	var az, fm, U, fn, aA, fo, fp, fq, fr, fs, aB, ft, fu, fv, aC, k int32
	var bF, fw, fx, fy, fz, fA, fB, fC, aD, fD, fE, aE, bG, V, fF, fG int32
	var fH, bH, fI, fJ, aF, fK, W, fL, fM, bI, fN, bJ, fO, bK, bL, fP int32
	var fQ, fR, fS, fT, fU, aG, fV, fW, fX, bM, fY, bN, fZ, bO, bP, aH int32
	var f0, f1, f2, bQ, y, f3, bR, f4, f5, bS, bT, f6, e, f, g, h int32
	var f7, f8, f9, ga, gb, gc, z, gd, ge, gf int32
	s = 0
	bU = m.G1
	if bU == 2 {
		goto s
	}
	o = l0
	aI = s
	A = s
	aJ = s
	aK = s
t:
	b4 = m.G1
	if b4 == 2 {
		goto u
	}
	d = s
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	B = aI
	p = aJ
	u = aK
x:
	ce = m.G1
	if p != 0 {
		goto y
	}
	aN = 1
z:
	if aN != 0 {
		goto A
	}
	l = o
B:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	c = B
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
	E = l
	w = A
F:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	N = E
H:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	as = N
J:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	bu = as
L:
	eH = m.G1
	if eH == 0 {
		goto M
	}
	at = bu
	n = w
N:
	eI = m.G1
	eJ = m.G1
	if eJ != 0 {
		goto O
	}
	if n != 0 {
		U = at
		goto P
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	Q = bw
	bx = base.B2i32(0 <= bw)
Q:
	if bx != 0 {
		goto R
	}
	by = 1
S:
	if by != 0 {
		goto T
	}
	R = Q
U:
	eO = m.G1
	if eO == 0 {
		goto V
	}
W:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
	az = R
Y:
	fm = m.G1
	if fm == 0 {
		y = az
		goto d
	}
	U = az
P:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
	bN = U
aa:
	fZ = m.G1
	if fZ == 0 {
		goto ab
	}
	aH = bN
ac:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 8) != 0 {
		goto ad
	}
	bQ = aH
ae:
	y = bQ
d:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(d == 9) != 0 {
		goto af
	}
	bS = y
ag:
	bT = bS
ah:
	f6 = m.G1
	if f6 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 20
	bY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	o = bZ
	aI = b3
	A = b0
	aJ = b1
	aK = b2
	goto t
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = h
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = u
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 20
	m.StepsLeft = b
	return 0
u:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	d = ca
	goto v
w:
	cc = m.G0
	aL = cc - 16
	m.G0 = aL
	aM = o + 12
	cd = *(*int32)(unsafe.Add(a, uint32(aM)))
	B = aM
	p = cd
	u = aL
	goto x
y:
	aN = ce
	goto z
A:
	cf = m.G1
	aO = 0
	if base.B2i32(cf == aO)|base.B2i32(d == aO) != 0 {
		goto aj
	}
	ac = o
ak:
	cQ = m.G1
	if cQ == 0 {
		bT = ac
		goto ah
	}
	l = ac
	goto B
aj:
	X = 0
	cg = m.G1
	if cg == 2 {
		goto al
	}
	i = o
	aP = X
	aQ = X
am:
	co = m.G1
	if co == 2 {
		goto an
	}
	Z = X
ao:
	cv = m.G1
	if cv == 0 {
		goto ap
	}
	C = aP
	q = aQ
aq:
	cy = m.G1
	aT = 0
	if base.B2i32(cy == aT)|base.B2i32(Z == aT) != 0 {
		goto ar
	}
	aa = C
as:
	cB = m.G1
	if cB == 0 {
		goto at
	}
au:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(Z == 1) != 0 {
		goto av
	}
	aV = i
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		e = o
		f = B
		g = A
		h = 0
		goto a
	}
	ac = aY
	goto ak
al:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	cm = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i = cl
	aP = cn
	aQ = cm
	goto am
f:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aX
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = q
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	aY = 0
	goto e
an:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	Z = cu
	goto ao
ap:
	cw = m.G0
	aR = cw - 16
	m.G0 = aR
	if i == 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	v = i + 4
b:
	cx = *(*int32)(unsafe.Add(a, uint32(v)))
	C = cx
	q = aR
	goto aq
g:
	switch i {
	case 0:
		v = 18723972
		goto b
	default:
	case 2:
		goto ay
	case 6:
		goto az
	}
	if i&1 != 0 {
		goto aA
	}
	aS = 18725468
aB:
	v = aS
	goto b
az:
	v = 18723968
	goto b
ay:
	v = 18723964
	goto b
aA:
	aS = 18723900
	goto aB
ar:
	m.StepsLeft = b - 1
	cz = Fn8437(m, C)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aW = C
		aX = 0
		goto f
	}
	aa = cz
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	goto au
av:
	m.StepsLeft = b - 1
	cD = Fn7448(m, 16940056, q)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cE = m.G1
	if cE == aU {
		aW = aa
		aX = aU
		goto f
	}
	aV = cD
	goto aw
ax:
	m.G0 = q + 16
	aY = aV
	goto e
C:
	aZ = 2
	a0 = 0
	cS = m.G1
	if cS == aZ {
		goto aC
	}
	D = 16941830
	ae = aZ
	a1 = a0
aD:
	c0 = m.G1
	if c0 == 2 {
		goto aE
	}
	a2 = a0
aF:
	c7 = m.G1
	if c7 == 0 {
		goto aG
	}
	af = a1
aH:
	c9 = m.G1
	a3 = 0
	if base.B2i32(c9 == a3)|base.B2i32(a2 == a3) != 0 {
		goto aI
	}
	a5 = D
aJ:
	dc = m.G1
	if dc == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = 1
	dm = m.G1
	if dm == a7 {
		e = l
		f = B
		g = A
		h = a7
		goto a
	}
	c = a6
	goto D
aC:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	cY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	D = cX
	ae = cY
	a1 = cZ
	goto aD
aL:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a4
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = D
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	a6 = 0
	goto h
aE:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a2 = c6
	goto aF
aG:
	c8 = *(*int32)(unsafe.Add(a, _consts[5]))
	af = c8
	goto aH
aI:
	a4 = 0
	m.StepsLeft = b - 1
	da = Fn7551(m, af, D, ae, a4)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aL
	}
	a5 = da
	goto aJ
aK:
	a6 = a5
	goto h
E:
	if l == 0 {
		goto i
	}
	if l&3 != 0 {
		goto i
	}
	r = l + 4
c:
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	E = do
	w = r
	goto F
i:
	switch l {
	case 0:
		r = 18723972
		goto c
	default:
	case 2:
		goto aM
	case 6:
		goto aN
	}
	if l&1 != 0 {
		goto aO
	}
	a8 = 18725468
aP:
	r = a8
	goto c
aN:
	r = 18723968
	goto c
aM:
	r = 18723964
	goto c
aO:
	a8 = 18723900
	goto aP
G:
	F = 0
	dq = m.G1
	if dq == 2 {
		goto aQ
	}
	ah = E
	a9 = F
	ba = F
	bb = F
aR:
	dz = m.G1
	if dz == 2 {
		goto aS
	}
	ai = F
aT:
	dG = m.G1
	if dG == 0 {
		goto aU
	}
	H = ah
	I = a9
	ak = ba
	J = bb
aV:
	dJ = m.G1
	bc = 0
	if base.B2i32(dJ == bc)|base.B2i32(ai == bc) != 0 {
		goto aW
	}
	K = H
aX:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto aY
	}
	bd = base.B2i32(K == 2)
aZ:
	if bd != 0 {
		goto a0
	}
	be = 1
a1:
	if be != 0 {
		goto a2
	}
	bh = I
a3:
	dR = m.G1
	if dR == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d1 = m.G1
	if d1 == 1 {
		e = E
		f = c
		g = w
		h = 2
		goto a
	}
	N = bk
	goto H
aQ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(G)))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ah = dv
	a9 = dy
	ba = dw
	bb = dx
	goto aR
k:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bj
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bk = 0
	goto j
aS:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ai = dF
	goto aT
aU:
	dH = m.G0
	aj = dH - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	dI = Fn6055(m, ah)
	a = m.M
	b = m.StepsLeft
	H = dI
	I = 2
	ak = aj
	J = aj + 15
	goto aV
aW:
	m.StepsLeft = b - 1
	dK = Fn8429(m, H, J, 4643)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bi = H
		bj = 0
		goto k
	}
	K = dK
	goto aX
aY:
	bd = J
	goto aZ
a0:
	be = dM
	goto a1
a2:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ai == 1) != 0 {
		goto a5
	}
	bg = I
a6:
	bh = bg
	goto a3
a5:
	m.StepsLeft = b - 1
	dP = Fn7559(m, K)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dQ = m.G1
	if dQ == bf {
		bi = K
		bj = bf
		goto k
	}
	bg = dP
	goto a6
a4:
	m.G0 = ak + 16
	bk = bh
	goto j
I:
	al = 0
	d3 = m.G1
	if d3 == 2 {
		goto a7
	}
	an = c
	j = N
	bl = al
a8:
	eb = m.G1
	if eb == 2 {
		goto a9
	}
	ao = al
ba:
	ei = m.G1
	if ei == 0 {
		goto bb
	}
	bm = al
	O = bl
bc:
	ek = m.G1
	if ek == 0 {
		goto bd
	}
be:
	em = m.G1
	bn = 0
	if base.B2i32(em == bn)|base.B2i32(ao == bn) != 0 {
		goto bf
	}
	aq = j
bg:
	ep = m.G1
	if ep == 0 {
		goto bh
	}
bi:
	P = aq
bj:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(ao == 1) != 0 {
		goto bk
	}
	bp = P
bl:
	et = m.G1
	if et == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eD = m.G1
	if eD == 1 {
		e = N
		f = c
		g = w
		h = 3
		goto a
	}
	as = bs
	goto J
a7:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(am)))
	d9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = d8
	j = d9
	bl = ea
	goto a8
m:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = br
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = O
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	bs = 0
	goto l
a9:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ao = eh
	goto ba
bb:
	ej = m.G0
	ap = ej - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = j
	bm = base.B2i32(j == 0)
	O = ap
	goto bc
bd:
	if bm != 0 {
		goto n
	}
	if j&3 != 0 {
		goto n
	}
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if el&31 == 5 {
		P = j
		goto bj
	}
n:
	goto be
bf:
	m.StepsLeft = b - 1
	en = Fn6093(m, j, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bq = j
		br = 0
		goto m
	}
	aq = en
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aq
	goto bi
bk:
	m.StepsLeft = b - 1
	er = Fn7632(m, an, P)
	a = m.M
	b = m.StepsLeft
	bo = 1
	es = m.G1
	if es == bo {
		bq = P
		br = bo
		goto m
	}
	bp = er
	goto bl
bm:
	m.G0 = O + 16
	bs = bp
	goto l
K:
	bt = 1
	m.StepsLeft = b - 1
	eF = Fn7564(m, c, 16944777, bt)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == bt {
		e = as
		f = c
		g = w
		h = 4
		goto a
	}
	bu = eF
	goto L
M:
	bv = *(*int32)(unsafe.Add(a, uint32(p+24)))
	at = bv
	n = base.B2i32(bv != 2)
	goto N
O:
	Q = at
	bx = n
	goto Q
R:
	by = eI
	goto S
T:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 5) != 0 {
		goto bn
	}
	au = Q
bo:
	eN = m.G1
	if eN == 0 {
		y = au
		goto d
	}
	R = au
	goto U
bn:
	m.StepsLeft = b - 1
	eL = Fn7564(m, c, 17968313, 8)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		e = Q
		f = c
		g = n
		h = 5
		goto a
	}
	au = eL
	goto bo
V:
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	goto W
X:
	bz = 0
	eQ = m.G1
	if eQ == 2 {
		goto bp
	}
	av = c
	aw = 16905765
	x = u
	bA = bz
bq:
	eZ = m.G1
	if eZ == 2 {
		goto br
	}
	bB = bz
bs:
	e6 = m.G1
	if e6 == 0 {
		goto bt
	}
	ay = bA
bu:
	e8 = m.G1
	bC = 0
	if base.B2i32(e8 == bC)|base.B2i32(bB == bC) != 0 {
		goto bv
	}
	bD = x
bw:
	fb = m.G1
	if fb == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fl = m.G1
	if fl == 1 {
		e = R
		f = c
		g = n
		h = 6
		goto a
	}
	az = bE
	goto Y
bp:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 16
	eU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(S)))
	eW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(S)+12))
	av = eV
	aw = eW
	x = eX
	bA = eY
	goto bq
by:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(T))) = av
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 16
	bE = 0
	goto o
br:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bB = e5
	goto bs
bt:
	e7 = m.G0
	ax = e7 - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = x
	ay = ax
	goto bu
bv:
	m.StepsLeft = b - 1
	e9 = Fn7439(m, av, aw, x)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		goto by
	}
	bD = e9
	goto bw
bx:
	m.G0 = ay + 16
	bE = bD
	goto o
Z:
	aA = 0
	fo = m.G1
	if fo == 2 {
		goto bz
	}
	aC = c
	k = U
	bF = aA
bA:
	fw = m.G1
	if fw == 2 {
		goto bB
	}
	aD = aA
bC:
	fD = m.G1
	if fD == 0 {
		goto bD
	}
	bG = aA
	V = bF
bE:
	fF = m.G1
	if fF == 0 {
		goto bF
	}
bG:
	fH = m.G1
	bH = 0
	if base.B2i32(fH == bH)|base.B2i32(aD == bH) != 0 {
		goto bH
	}
	aF = k
bI:
	fK = m.G1
	if fK == 0 {
		goto bJ
	}
bK:
	W = aF
bL:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(aD == 1) != 0 {
		goto bM
	}
	bJ = W
bN:
	fO = m.G1
	if fO == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fY = m.G1
	if fY == 1 {
		e = U
		f = c
		g = n
		h = 7
		goto a
	}
	bN = bM
	goto aa
bz:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	fu = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = ft
	k = fu
	bF = fv
	goto bA
q:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = bL
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = V
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 12
	bM = 0
	goto p
bB:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aD = fC
	goto bC
bD:
	fE = m.G0
	aE = fE - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = k
	bG = base.B2i32(k == 0)
	V = aE
	goto bE
bF:
	if bG != 0 {
		goto r
	}
	if k&3 != 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(k)))
	if fG&31 == 5 {
		W = k
		goto bL
	}
r:
	goto bG
bH:
	m.StepsLeft = b - 1
	fI = Fn6093(m, k, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		bK = k
		bL = 0
		goto q
	}
	aF = fI
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	goto bK
bM:
	m.StepsLeft = b - 1
	fM = Fn7632(m, aC, W)
	a = m.M
	b = m.StepsLeft
	bI = 1
	fN = m.G1
	if fN == bI {
		bK = W
		bL = bI
		goto q
	}
	bJ = fM
	goto bN
bO:
	m.G0 = V + 16
	bM = bJ
	goto p
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bP = base.B2i32(0 <= bO)
	if 0 <= bO {
		y = bP
		goto d
	}
	aH = bP
	goto ac
ad:
	m.StepsLeft = b - 1
	f1 = Fn7564(m, c, 17968312, 9)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		e = aH
		f = c
		g = n
		h = 8
		goto a
	}
	bQ = f1
	goto ae
af:
	bR = 1
	m.StepsLeft = b - 1
	f4 = Fn7564(m, c, 16940973, bR)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == bR {
		e = y
		f = c
		g = n
		h = 9
		goto a
	}
	bS = f4
	goto ag
ai:
	m.G0 = u + 16
	m.StepsLeft = b
	return bT
}
func Fn5284(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bb, bc, bd, be, bf, f, bg, bh, bi, bj, bk, bl, bm, bn, g int32
	var G, av, aw, z, ax, H, h, bo, bp, bq, br, bs, bt, bu, l, bv int32
	var bw, ay, bx, by, az, I, A, e, bz, bA, J, bB, aA, ae, bC, bD int32
	var bE, bF, bG, K, bH, bI, bJ, bK, L, af, aB, aC, bL, bM, bN, bO int32
	var bP, bQ, bR, aD, bS, bT, bU, ag, ah, bV, aE, bW, bX, aF, bY, bZ int32
	var b0, b1, b2, b3, b4, N, b5, b6, b7, aG, b8, i, b9, ai, O, aj int32
	var ca, n, P, Q, c, cb, R, cc, aH, aI, aJ, cd, ce, aK, B, S int32
	var T, cf, aL, cg, ch, aM, ci, ak, cj, ck, cl, cm, cn, co, cp, cq int32
	var al, cr, cs, ct, cu, cv, cw, cx, cy, aN, cz, cA, cB, cC, cD, cE int32
	var cF, aO, cG, cH, cI, cJ, cK, cL, cM, d, U, o, am, cN, cO, aP int32
	var an, ao, aQ, V, cP, aR, C, p, D, cQ, aS, cR, cS, E, cT, cU int32
	var cV, aT, ap, aU, q, cW, cX, aq, cY, aV, ar, as, aW, cZ, F, c0 int32
	var c1, W, c2, aX, aY, aZ, a0, X, Y, Z, aa, ab, ac, ad, c3, c4 int32
	var c5, c6, c7, c8, c9, da, at, db, dc, dd, de, df, dg, dh, di, a1 int32
	var dj, dk, dl, dm, dn, do, dp, a2, dq, dr, ds, dt, du, dv, dw, a3 int32
	var a4, a5, a6, a7, a8, a9, dx, dy, au, dz, dA, dB, r, s, t, u int32
	var v, w, x, y, dC, dD, dE, dF, dG, dH, j, dI, dJ, dK int32
	var ba, dL int64
	k = 0
	bb = m.G1
	if bb == 2 {
		goto f
	}
	g = l0
	G = l1
	av = k
	aw = k
	z = k
	ax = k
	H = k
	h = k
g:
	bo = m.G1
	if bo == 2 {
		goto h
	}
	l = k
i:
	bv = m.G1
	if bv == 0 {
		goto j
	}
	I = av
	A = aw
	e = ax
k:
	bz = m.G1
	if bz == 0 {
		goto l
	}
	J = I
m:
	bB = m.G1
	aA = 0
	if base.B2i32(bB == aA)|base.B2i32(l == aA) != 0 {
		goto n
	}
	i = A
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	n = g
	P = J
	Q = z
	c = H
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	B = P
	S = i
	T = Q
s:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	ak = n
w:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	cM = m.G1
	if cM == 0 {
		goto z
	}
	d = ak
	U = B
	o = S
	am = T
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	C = am
	p = e
	D = h
C:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
	E = U
E:
	cT = m.G1
	if cT == 0 {
		goto F
	}
	aY = d
	aZ = o
	a0 = C
G:
	X = aY
	Y = E
	Z = aZ
	aa = a0
	ab = p
	ac = c
	ad = D
d:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(l == 4) != 0 {
		goto H
	}
I:
	dw = m.G1
	if dw == 0 {
		goto J
	}
	a3 = X
	a4 = Y
	a5 = Z
	a6 = aa
	a7 = ab
	a8 = ac
	a9 = ad
K:
	dx = m.G1
	if dx == 0 {
		goto L
	}
	au = a3
M:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(l == 5) != 0 {
		goto N
	}
O:
	dB = m.G1
	if dB == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 32
	bf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = bg
	G = bn
	av = bh
	aw = bi
	z = bj
	ax = bk
	H = bl
	h = bm
	goto g
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = y
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = x
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 32
	m.StepsLeft = b
	return 0
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	l = bu
	goto i
j:
	bw = m.G0
	ay = bw - 16
	m.G0 = ay
	bx = *(*int32)(unsafe.Add(a, uint32(g+12)))
	by = *(*int32)(unsafe.Add(a, uint32(g+4)))
	az = bx + by
	I = base.B2i32(az <= 0)
	A = az
	e = ay
	goto k
l:
	if I != 0 {
		X = g
		Y = I
		Z = A
		aa = z
		ab = e
		ac = H
		ad = h
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	J = bA
	goto m
n:
	ae = 0
	bC = m.G1
	if bC == 2 {
		goto Q
	}
	L = J
	af = A
	aB = ae
	aC = ae
R:
	bL = m.G1
	if bL == 2 {
		goto S
	}
	aD = ae
T:
	bS = m.G1
	if bS == 0 {
		goto U
	}
	ag = aB
	ah = aC
V:
	bV = m.G1
	aE = 0
	if base.B2i32(bV == aE)|base.B2i32(aD == aE) != 0 {
		goto W
	}
	aF = L
X:
	bY = m.G1
	if bY == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = m.G1
	if b8 == 1 {
		r = g
		s = J
		t = A
		u = z
		v = e
		w = H
		x = h
		y = 0
		goto a
	}
	i = aG
	goto o
Q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	bI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bH
	af = bI
	aB = bK
	aC = bJ
	goto R
Z:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ag
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	aG = 0
	goto e
S:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aD = bR
	goto T
U:
	bT = *(*int32)(unsafe.Add(a, _consts[46]))
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = bU
	ah = bT
	goto V
W:
	m.StepsLeft = b - 1
	bW = Fn7526(m, ag, L, af, ah)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto Z
	}
	aF = bW
	goto X
Y:
	aG = aF
	goto e
p:
	ai = *(*int32)(unsafe.Add(a, uint32(i+12)))
	O = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(O+56)))
	if aj^2147483647 < ai {
		a3 = O
		a4 = aj
		a5 = i
		a6 = z
		a7 = e
		a8 = ai
		a9 = h
		goto K
	}
	ca = *(*int32)(unsafe.Add(a, uint32(O+48)))
	n = O
	P = aj
	Q = base.B2i32(ca == 0)
	c = ai
	goto q
r:
	if Q == 0 {
		goto aa
	}
	aH = Q
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	aI = i + 16
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	cd = base.B2i32(aJ&32 == 0)
	if aJ&32 == 0 {
		goto ac
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = ce
ad:
	B = aK
	S = cd
	T = aH
	goto s
aa:
	R = *(*int32)(unsafe.Add(a, uint32(n+60)))
	cc = base.B2i32(R < P+c)
	if R < P+c {
		d = n
		U = cc
		o = i
		am = R
		goto A
	}
	aH = R
	goto ab
ac:
	aK = aI
	goto ad
t:
	m.StepsLeft = b - 1
	Fn5050(m, B, c, n)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cg = m.G1
	if cg == aL {
		r = n
		s = B
		t = S
		u = T
		v = e
		w = c
		x = h
		y = aL
		goto a
	}
	goto u
v:
	aM = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aM
	ci = *(*int32)(unsafe.Add(a, uint32(aM)))
	ak = ci
	goto w
x:
	ck = m.G1
	if ck == 2 {
		goto ae
	}
	al = G
af:
	cr = m.G1
	cs = m.G1
	if cs == 2 {
		goto ag
	}
	aN = 0
ah:
	if base.B2i32(cr == 0)|base.B2i32(aN == 0) != 0 {
		goto ai
	}
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
al:
	cL = m.G1
	if cL == 1 {
		r = ak
		s = B
		t = S
		u = T
		v = e
		w = c
		x = h
		y = 2
		goto a
	}
	goto y
ae:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	al = cq
	goto af
am:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aO
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = al
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aO
	goto al
ag:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aN = cy
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4133(m, al, 6, 10)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cO = *(*int32)(unsafe.Add(a, _consts[48]))
	ba = *(*int64)(unsafe.Add(a, uint32(cO+192)))
	aP = d + 152
	dL = *(*int64)(unsafe.Add(a, uint32(aP)))
	if ba != dL {
		goto an
	}
ao:
	ao = d + 132
	aQ = ao
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ao != V {
		goto aq
	}
ar:
	if V != ao {
		X = d
		Y = U
		Z = o
		aa = am
		ab = e
		ac = c
		ad = h
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+56)))
	C = o + 16
	p = aR + c
	D = aR
	goto C
an:
	*(*int64)(unsafe.Add(a, uint32(aP))) = ba
	an = d + 132
	*(*int32)(unsafe.Add(a, uint32(d+136))) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = an
	goto ao
aq:
	cP = *(*int32)(unsafe.Add(a, uint32(V+16)))
	if cP == 2 {
		aQ = V
		goto ap
	}
	goto ar
D:
	aS = 1
	m.StepsLeft = b - 1
	cR = Fn4536(m, p, aS)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == aS {
		r = d
		s = U
		t = o
		u = C
		v = p
		w = c
		x = D
		y = 3
		goto a
	}
	E = cR
	goto E
F:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if cU&32 != 0 {
		goto as
	}
	aT = C
at:
	if c != 0 {
		goto au
	}
av:
	ap = d + 52
	aU = d + 48
	q = *(*int32)(unsafe.Add(a, uint32(aU)))
	if D != 0 {
		goto aw
	}
ax:
	cX = m.G0
	aq = cX - 16
	m.G0 = aq
	if q == 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, _consts[48]))
	if cY != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn9848(m, q)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = aq + 16
	*(*int32)(unsafe.Add(a, uint32(d+60))) = p
	aX = d + 56
	*(*int32)(unsafe.Add(a, uint32(aX))) = p
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = E
	aY = aX
	aZ = ap
	a0 = q
	goto G
as:
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	aT = cV
	goto at
au:
	base.MemoryCopy(m, E, aT, c)
	goto av
aw:
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	base.MemoryCopy(m, E+c, cW+q, D)
	goto ax
ay:
	aV = *(*int32)(unsafe.Add(a, _consts[45]))
	if aV == 0 {
		goto az
	}
	F = aV
aA:
	if F == 0 {
		W = F
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[54]))
	if c0 != 0 {
		W = F
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(F+328)))
	m.StepsLeft = b - 1
	Fn4537(m, c1, q)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	c2 = Fn4447(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, c2, q)
	a = m.M
	b = m.StepsLeft
	goto c
az:
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ar
	as = 0
	if ar == as {
		W = as
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if aW == 0 {
		W = as
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	F = cZ
	goto aA
H:
	c4 = m.G1
	if c4 == 2 {
		goto aB
	}
	at = G
aC:
	db = m.G1
	dc = m.G1
	if dc == 2 {
		goto aD
	}
	a1 = 0
aE:
	if base.B2i32(db == 0)|base.B2i32(a1 == 0) != 0 {
		goto aF
	}
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
aI:
	dv = m.G1
	if dv == 1 {
		r = X
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 4
		goto a
	}
	goto I
aB:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	at = da
	goto aC
aJ:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + a2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = at
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + a2
	goto aI
aD:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a1 = di
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4133(m, at, 6, 10)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aJ
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dy = *(*int32)(unsafe.Add(a, _consts[63]))
	au = dy
	goto M
N:
	m.StepsLeft = b - 1
	Fn3992(m, au, 16883169, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		r = au
		s = a4
		t = a5
		u = a6
		v = a7
		w = a8
		x = a9
		y = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a2, a3, a4, a5, a6, g, a7, a8, a9, ba, bb, bc, bd, be, ax int32
	var c, I, J, x, y, z, A, bf, bg, bh, bi, bj, bk, bl, h, bm int32
	var K, bn, ay, X, L, N, az, aA, aB, aC, aD, aE, i, l, aF, n int32
	var f, e, o, bo, Y, bp, bq, br, aG, aH, aI, aJ, Z, aa, bs, aK int32
	var aL, bt, bu, bv, bw, bx, aM, by, bz, O, aN, bA, bB, bC, bD, bE int32
	var bF, bG, aO, bH, bI, P, bJ, aP, ab, bK, bL, B, bM, aQ, bN, aR int32
	var bO, bP, bQ, bR, bS, bT, aS, bU, bV, bW, aT, bX, ac, bY, Q, ad int32
	var bZ, aU, R, d, b0, b1, aV, aW, b2, ae, af, b3, aX, b4, b5, ag int32
	var b6, b7, b8, aY, S, b9, T, U, ca, cb, cc, V, cd, ce, ah, C int32
	var D, E, F, G, H, cf, aZ, ai, cg, ch, ci, a0, aj, ak, W, al int32
	var am, an, ao, cj, ck, cl, ap, cm, a1, aq, ar, as, at, au, av, aw int32
	var cn, co, cp, p, q, r, s, t, u, v, w, cq, cr, cs, ct, cu int32
	var cv, j, cw, cx, cy int32
	k = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	ax = l0
	c = l1
	I = k
	J = k
	x = k
	y = k
	z = k
	A = k
h:
	bf = m.G1
	if bf == 2 {
		goto i
	}
	h = k
j:
	bm = m.G1
	if bm != 0 {
		goto k
	}
	K = base.B2i32(c == 0)
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	aA = K
	aB = I
	aC = J
	aD = x
	aE = y
	i = z
	l = A
n:
	aF = aA
	n = aB
	f = aC
	e = aD
	o = aE
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo != 0 {
		goto p
	}
	Y = n & 8192
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	Z = Y
	aa = n
s:
	bs = m.G1
	aK = 0
	if base.B2i32(bs == aK)|base.B2i32(h == aK) != 0 {
		goto t
	}
	ac = Z
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	Q = ac
	ad = aa
b:
	bZ = m.G1
	if bZ == 0 {
		goto w
	}
	R = Q
	d = ad
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	af = R
z:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	ag = af
D:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	aY = ag
F:
	S = aY
G:
	b9 = m.G1
	if b9 == 0 {
		goto H
	}
	T = f
	U = o
I:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	V = S
K:
	cd = m.G1
	if cd == 0 {
		goto L
	}
	ah = V
	C = d
	D = T
	E = e
	F = U
	G = i
	H = l
c:
	cf = m.G1
	if cf == 0 {
		goto M
	}
	ai = ah
N:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
	a0 = D
P:
	aj = ai
	ak = C
	W = a0
	al = E
	am = F
	an = G
	ao = H
Q:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
	ap = aj
S:
	cm = m.G1
	if cm == 0 {
		goto T
	}
	aq = ap
	ar = ak
	as = W
	at = al
	au = am
	av = an
	aw = ao
d:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 6) != 0 {
		goto U
	}
V:
	cp = m.G1
	if cp == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	ax = a7
	c = be
	I = a8
	J = a9
	x = ba
	y = bb
	z = bc
	A = bd
	goto h
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = w
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = v
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 32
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
	h = bl
	goto j
k:
	K = ax
	goto l
m:
	if K != 0 {
		ah = K
		C = I
		D = J
		E = x
		F = y
		G = z
		H = A
		goto c
	}
	ay = c & 3
	if ay != 0 {
		ah = ay
		C = I
		D = J
		E = x
		F = y
		G = z
		H = A
		goto c
	}
	X = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L&31 - 7
	switch N {
	case 0:
	default:
		aq = N
		ar = L
		as = X
		at = x
		au = y
		av = z
		aw = A
		goto d
	case 13:
		aj = N
		ak = L
		W = X
		al = x
		am = y
		an = z
		ao = A
		goto Q
	}
	az = 0
	aA = N
	aB = L
	aC = X
	aD = az
	aE = az
	i = c + 12
	l = c + 20
	goto n
p:
	Y = aF
	goto q
r:
	if Y == 0 {
		goto X
	}
	aG = base.B2i32(uint32(f) < uint32(int32(uint32(n)>>15)&127))
	if uint32(f) < uint32(int32(uint32(n)>>15)&127) {
		Q = i
		ad = aG
		goto b
	}
	aH = aG
Y:
	aI = base.B2i32(1073741823 < uint32(e))
	if aI == 0 {
		goto Z
	}
	Z = aI
	aa = aH
	goto s
X:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if bq <= f {
		aH = n
		goto Y
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = br
	ad = n
	goto b
Z:
	aJ = 1
	m.StepsLeft = b
	return e<<(uint(aJ)%32) | aJ
t:
	aL = 0
	bt = m.G1
	if bt == 2 {
		goto aa
	}
	O = e
	aN = aL
ab:
	bA = m.G1
	if bA == 2 {
		goto ac
	}
	aO = aL
ad:
	bH = m.G1
	if bH == 0 {
		goto ae
	}
	P = aN
af:
	bJ = m.G1
	aP = 0
	if base.B2i32(bJ == aP)|base.B2i32(aO == aP) != 0 {
		goto ag
	}
	B = P
ah:
	bM = m.G1
	if bM == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bX = m.G1
	if bX == 1 {
		p = Z
		q = aa
		r = f
		s = e
		t = o
		u = i
		v = l
		w = 0
		goto a
	}
	ac = aT
	goto u
aa:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(aM)))
	bz = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	O = by
	aN = bz
	goto ab
aj:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = O
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = P
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	aT = 0
	goto e
ac:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aO = bG
	goto ad
ae:
	bI = *(*int32)(unsafe.Add(a, _consts[16]))
	P = bI
	goto af
ag:
	ab = 1
	m.StepsLeft = b - 1
	bK = Fn3251(m, P, ab, ab)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == ab {
		goto aj
	}
	B = bK
	goto ah
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ&16384 != 0 {
		goto ak
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = O
	aR = 1
al:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = aR
	aT = B
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ&-16744449 | 32768
	aR = O
	goto al
v:
	m.StepsLeft = b
	return ac
w:
	aU = *(*int32)(unsafe.Add(a, uint32(Q+o)))
	R = base.B2i32(aU&255 == 14)
	d = aU
	goto x
y:
	if R != 0 {
		ag = R
		goto D
	}
	b1 = base.B2i32(d == 0)
	if d == 0 {
		ae = b1
		goto f
	}
	aV = d & 3
	if aV != 0 {
		ae = aV
		goto f
	}
	aW = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b2&31 == 20 {
		S = aW
		goto G
	}
	ae = aW
f:
	af = ae
	goto z
A:
	m.StepsLeft = b - 1
	Fn3995(m, d, 20)
	a = m.M
	b = m.StepsLeft
	aX = 1
	b4 = m.G1
	if b4 == aX {
		p = af
		q = d
		r = f
		s = e
		t = o
		u = i
		v = l
		w = aX
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	b7 = Fn7931(m, d)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		p = ag
		q = d
		r = f
		s = e
		t = o
		u = i
		v = l
		w = 2
		goto a
	}
	aY = b7
	goto F
H:
	T = f + 1
	U = o + 4
	goto I
J:
	m.StepsLeft = b - 1
	cb = Fn5396(m, S)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = S
		q = d
		r = T
		s = e
		t = U
		u = i
		v = l
		w = 3
		goto a
	}
	V = cb
	goto K
L:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = V
	n = ce
	f = T
	e = V + e
	o = U
	goto o
M:
	aZ = base.B2i32(c&255 != 14)
	if c&255 != 14 {
		aq = aZ
		ar = C
		as = D
		at = E
		au = F
		av = G
		aw = H
		goto d
	}
	ai = aZ
	goto N
O:
	m.StepsLeft = b - 1
	ch = Fn7931(m, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		p = ai
		q = C
		r = D
		s = E
		t = F
		u = G
		v = H
		w = 4
		goto a
	}
	a0 = ch
	goto P
R:
	m.StepsLeft = b - 1
	ck = Fn5396(m, W)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		p = aj
		q = ak
		r = W
		s = al
		t = am
		u = an
		v = ao
		w = 5
		goto a
	}
	ap = ck
	goto S
T:
	a1 = 1
	m.StepsLeft = b
	return ap<<(uint(a1)%32) | a1
U:
	m.StepsLeft = b - 1
	Fn3995(m, c, 20)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		p = aq
		q = ar
		r = as
		s = at
		t = au
		u = av
		v = aw
		w = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6066(m *base.Module, l0 int32) int32 {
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
	bM = Fn4462(m, W, 8, F)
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
	cl = Fn4462(m, aa, 8, K)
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
	Fn6061(m, n, c)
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
	cH = Fn8624(m, n, 3329, aY, d)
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
	Fn3992(m, T, 16803589, 0)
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
	Fn3992(m, al, 16994543, am)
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
	Fn3995(m, p, 2)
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
func Fn6189(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bI, bJ, bK, bL, bM, n, bN, bO, bP, bQ, bR, bS, y, z, aQ int32
	var g, ar, as, bT, bU, bV, bW, bX, bY, bZ, h, b0, b1, Q, b2, aR int32
	var b3, b4, at, b5, b6, R, b7, b8, b9, ca, cb, cc, aS, cd, ce, S int32
	var au, cf, cg, ch, ci, cj, ck, cl, cm, aT, cn, co, aU, cp, cq, cr int32
	var cs, ct, cu, cv, aV, cw, cx, cy, aW, aX, cz, d, cA, T, cB, aY int32
	var aZ, a0, av, cC, U, cD, cE, cF, cG, cH, V, cI, cJ, cK, cL, e int32
	var a1, a2, W, cM, cN, cO, cP, cQ, cR, cS, o, cT, cU, a3, cV, A int32
	var p, cW, a4, cX, a5, cY, cZ, q, c0, a6, c1, aw, a7, ax, X, c2 int32
	var c3, a8, c4, Y, c5, Z, ay, c6, c7, c8, B, C, c9, da, db, aa int32
	var dc, dd, de, df, a9, ba, bb, dg, dh, az, di, dj, dk, D, E, F int32
	var G, dl, dm, dn, do, dp, dq, ab, dr, ds, dt, bc, du, bd, dv, dw int32
	var ac, dx, dy, dz, dA, dB, dC, be, dD, dE, ad, aA, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, bf, dN, dO, bg, dP, dQ, dR, dS, dT, dU, dV, bh int32
	var dW, dX, dY, bi, dZ, c, d0, d1, bj, bk, bl, aB, d2, ae, d3, d4 int32
	var d5, d6, d7, af, d8, d9, ea, eb, f, bm, bn, ag, ec, ed, ee, ef int32
	var eg, eh, ei, r, ej, ek, bo, el, H, s, em, bp, en, bq, eo, ep int32
	var t, eq, br, er, aC, bs, aD, ah, es, et, bt, eu, ai, ev, aj, aE int32
	var ew, ex, ey, I, J, ez, eA, eB, ak, eC, eD, eE, eF, bu, bv, bw int32
	var eG, eH, aF, eI, eJ, eK, K, L, N, O, eL, eM, eN, eO, eP, eQ int32
	var al, eR, eS, eT, bx, eU, by, eV, bz, eW, eX, aG, bA, eY, eZ, aH int32
	var bB, e0, aI, e1, aJ, u, v, bC, bD, bE, aK, aL, bF, am, P, e2 int32
	var e3, an, e4, e5, e6, ao, ap, e7, e8, aq, e9, fa, fb, aM, aN, aO int32
	var aP, fc, bG, bH, i, j, k, l, fd, fe, ff, fg, fh, fi, w, fj int32
	var fk, fl int32
	x = 0
	bI = m.G1
	if bI == 2 {
		goto m
	}
	y = l0
	z = l1
	aQ = x
	g = x
	ar = x
	as = x
n:
	bT = m.G1
	if bT == 2 {
		goto o
	}
	h = x
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	Q = aQ
r:
	b2 = m.G1
	aR = 0
	if base.B2i32(b2 == aR)|base.B2i32(h == aR) != 0 {
		goto s
	}
	at = Q
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	R = at
v:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	d = R
x:
	cA = m.G1
	if cA != 0 {
		goto y
	}
	T = base.B2i32(d == 0)
z:
	cB = m.G1
	if cB == 0 {
		goto A
	}
	av = T
B:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	bd = av
D:
	dv = m.G1
	if dv == 0 {
		goto E
	}
	ac = bd
F:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	c = g
H:
	d0 = m.G1
	if d0 == 0 {
		goto I
	}
	aB = ac
J:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	by = aB
L:
	eV = m.G1
	if eV == 0 {
		goto M
	}
	am = by
	P = c
d:
	e2 = m.G1
	if e2 == 0 {
		goto N
	}
	an = am
O:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
Q:
	e6 = m.G1
	if e6 == 0 {
		goto R
	}
	ao = an
	ap = P
e:
	e7 = m.G1
	if e7 == 0 {
		goto S
	}
	aq = ao
T:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 6) != 0 {
		goto U
	}
V:
	fb = m.G1
	if fb == 0 {
		goto W
	}
	aM = aq
	aN = z
	aO = ar
	aP = as
f:
	fc = m.G1
	if fc == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	bO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = bN
	z = bS
	aQ = bO
	g = bP
	ar = bQ
	as = bR
	goto n
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = l
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = as
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 24
	m.StepsLeft = b
	return 0
o:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	h = bZ
	goto p
q:
	b1 = *(*int32)(unsafe.Add(a, _consts[75]))
	Q = b1
	goto r
s:
	m.StepsLeft = b - 1
	b3 = Fn6074(m, z, Q)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = y
		j = Q
		k = g
		l = 0
		goto a
	}
	at = b3
	goto t
u:
	if at != 0 {
		b6 = *(*int32)(unsafe.Add(a, _consts[76]))
		R = b6
		goto v
	}
	m.StepsLeft = b
	return 2
w:
	b8 = m.G1
	if b8 == 2 {
		goto Y
	}
	S = y
	au = R
Z:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto aa
	}
	aT = 0
ab:
	if base.B2i32(cf == 0)|base.B2i32(aT == 0) != 0 {
		goto ac
	}
	aU = S
ad:
	cp = m.G1
	if cp == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = 1
	cz = m.G1
	if cz == aX {
		i = y
		j = R
		k = g
		l = aX
		goto a
	}
	d = aW
	goto x
Y:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aS)))
	ce = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	S = cd
	au = ce
	goto Z
af:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = S
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = au
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aW = 0
	goto g
aa:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aT = cm
	goto ab
ac:
	m.StepsLeft = b - 1
	cn = Fn8484(m, S, au, 2)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto af
	}
	aU = cn
	goto ad
ae:
	aW = aU
	goto g
y:
	T = y
	goto z
A:
	if T != 0 {
		am = T
		P = g
		goto d
	}
	aY = d & 3
	if aY != 0 {
		am = aY
		P = g
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = base.B2i32(aZ&31 != 5)
	if aZ&31 != 5 {
		am = a0
		P = g
		goto d
	}
	av = a0
	goto B
C:
	U = 0
	cD = m.G1
	if cD == 2 {
		goto ag
	}
	e = d
	a1 = U
	a2 = U
	W = U
ah:
	cM = m.G1
	if cM == 2 {
		goto ai
	}
	o = U
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	A = a1
	p = a2
al:
	cW = m.G1
	if A != 0 {
		goto am
	}
	a4 = 1
an:
	if a4 != 0 {
		goto ao
	}
	ax = A
	X = W
ap:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(o == 1) != 0 {
		goto aq
	}
	Y = ax
ar:
	c5 = m.G1
	if c5 == 0 {
		goto as
	}
	Z = Y
	ay = X
h:
	c6 = m.G1
	if c6 == 0 {
		goto at
	}
	B = Z
	C = ay
au:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(o == 2) != 0 {
		goto av
	}
	aa = e
aw:
	dc = m.G1
	if dc == 0 {
		goto ax
	}
ay:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(o == 3) != 0 {
		goto az
	}
aA:
	df = m.G1
	if df == 0 {
		goto aB
	}
	a9 = aa
	ba = B
	bb = C
aC:
	dg = m.G1
	if dg == 0 {
		goto aD
	}
	az = a9
aE:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(o == 4) != 0 {
		goto aF
	}
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	du = m.G1
	if du == 1 {
		i = av
		j = d
		k = g
		l = 2
		goto a
	}
	bd = bc
	goto D
ag:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(V)))
	cJ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e = cI
	a1 = cL
	a2 = cJ
	W = cK
	goto ah
b:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = G
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = D
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = F
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	bc = 0
	goto i
ai:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	o = cS
	goto aj
ak:
	cU = m.G0
	a3 = cU - 16
	m.G0 = a3
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	A = base.B2i32(uint32(cV&532676608) < 12582912)
	p = a3
	goto al
am:
	a4 = cW
	goto an
ao:
	cX = m.G1
	a5 = 0
	if base.B2i32(cX == a5)|base.B2i32(o == a5) != 0 {
		goto aI
	}
	q = A
aJ:
	c0 = m.G1
	if c0 == 0 {
		goto aK
	}
	a7 = W
aL:
	ax = q
	X = a7
	goto ap
aI:
	m.StepsLeft = b - 1
	cY = Fn4284(m, e)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		D = e
		E = A
		F = W
		G = 0
		goto b
	}
	q = cY
	goto aJ
aK:
	a6 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	c1 = base.B2i32(a6 != 1)
	if a6 != 1 {
		Z = q
		ay = c1
		goto h
	}
	m.StepsLeft = b - 1
	aw = Fn3564(m, q)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		Z = q
		ay = aw
		goto h
	}
	a7 = aw
	goto aL
aq:
	m.StepsLeft = b - 1
	c3 = Fn7614(m, e)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	c4 = m.G1
	if c4 == a8 {
		D = e
		E = ax
		F = X
		G = a8
		goto b
	}
	Y = c3
	goto ar
as:
	if Y == 0 {
		a9 = e
		ba = Y
		bb = X
		goto aC
	}
	m.G0 = p + 16
	bc = e
	goto i
at:
	c7 = *(*int32)(unsafe.Add(a, _consts[77]))
	c8 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	B = c8
	C = c7
	goto au
av:
	m.StepsLeft = b - 1
	da = Fn7659(m, e)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		D = e
		E = B
		F = C
		G = 2
		goto b
	}
	aa = da
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3992(m, C, 16996306, p)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		D = aa
		E = B
		F = C
		G = 3
		goto b
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	dh = *(*int32)(unsafe.Add(a, _consts[3]))
	az = dh
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3992(m, az, 16867912, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		D = az
		E = ba
		F = bb
		G = 4
		goto b
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dw = *(*int32)(unsafe.Add(a, _consts[76]))
	ac = dw
	goto F
G:
	dy = m.G1
	if dy == 2 {
		goto aM
	}
	ad = z
	aA = ac
aN:
	dF = m.G1
	dG = m.G1
	if dG == 2 {
		goto aO
	}
	bf = 0
aP:
	if base.B2i32(dF == 0)|base.B2i32(bf == 0) != 0 {
		goto aQ
	}
	bg = ad
aR:
	dP = m.G1
	if dP == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dZ = m.G1
	if dZ == 1 {
		i = ac
		j = d
		k = g
		l = 3
		goto a
	}
	c = bi
	goto H
aM:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 8
	dC = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(be)))
	dE = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ad = dD
	aA = dE
	goto aN
aT:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = aA
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	bi = 0
	goto j
aO:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bf = dM
	goto aP
aQ:
	m.StepsLeft = b - 1
	dN = Fn8484(m, ad, aA, 2)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aT
	}
	bg = dN
	goto aR
aS:
	bi = bg
	goto j
I:
	d1 = base.B2i32(c == 0)
	if c == 0 {
		ao = d1
		ap = c
		goto e
	}
	bj = c & 3
	if bj != 0 {
		ao = bj
		ap = c
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = base.B2i32(bk&31 != 5)
	if bk&31 != 5 {
		ao = bl
		ap = c
		goto e
	}
	aB = bl
	goto J
K:
	ae = 0
	d3 = m.G1
	if d3 == 2 {
		goto aU
	}
	f = c
	bm = ae
	bn = ae
	ag = ae
aV:
	ec = m.G1
	if ec == 2 {
		goto aW
	}
	r = ae
aX:
	ej = m.G1
	if ej == 0 {
		goto aY
	}
	H = bm
	s = bn
aZ:
	em = m.G1
	if H != 0 {
		goto a0
	}
	bp = 1
a1:
	if bp != 0 {
		goto a2
	}
	aD = H
	ah = ag
a3:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(r == 1) != 0 {
		goto a4
	}
	ai = aD
a5:
	ev = m.G1
	if ev == 0 {
		goto a6
	}
	aj = ai
	aE = ah
k:
	ew = m.G1
	if ew == 0 {
		goto a7
	}
	I = aj
	J = aE
a8:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(r == 2) != 0 {
		goto a9
	}
	ak = f
ba:
	eC = m.G1
	if eC == 0 {
		goto bb
	}
bc:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(r == 3) != 0 {
		goto bd
	}
be:
	eF = m.G1
	if eF == 0 {
		goto bf
	}
	bu = ak
	bv = I
	bw = J
bg:
	eG = m.G1
	if eG == 0 {
		goto bh
	}
	aF = bu
bi:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(r == 4) != 0 {
		goto bj
	}
bk:
	eK = m.G1
	if eK == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eU = m.G1
	if eU == 1 {
		i = aB
		j = d
		k = c
		l = 4
		goto a
	}
	by = bx
	goto L
aU:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 16
	d7 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(af)))
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(af)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	f = d8
	bm = eb
	bn = d9
	ag = ea
	goto aV
c:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = O
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(al))) = K
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = N
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 16
	bx = 0
	goto l
aW:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	r = ei
	goto aX
aY:
	ek = m.G0
	bo = ek - 16
	m.G0 = bo
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	H = base.B2i32(uint32(el&532676608) < 12582912)
	s = bo
	goto aZ
a0:
	bp = em
	goto a1
a2:
	en = m.G1
	bq = 0
	if base.B2i32(en == bq)|base.B2i32(r == bq) != 0 {
		goto bm
	}
	t = H
bn:
	eq = m.G1
	if eq == 0 {
		goto bo
	}
	bs = ag
bp:
	aD = t
	ah = bs
	goto a3
bm:
	m.StepsLeft = b - 1
	eo = Fn4284(m, f)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		K = f
		L = H
		N = ag
		O = 0
		goto c
	}
	t = eo
	goto bn
bo:
	br = *(*int32)(unsafe.Add(a, uint32(t+12)))
	er = base.B2i32(br != 1)
	if br != 1 {
		aj = t
		aE = er
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn3564(m, t)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		aj = t
		aE = aC
		goto k
	}
	bs = aC
	goto bp
a4:
	m.StepsLeft = b - 1
	et = Fn7614(m, f)
	a = m.M
	b = m.StepsLeft
	bt = 1
	eu = m.G1
	if eu == bt {
		K = f
		L = aD
		N = ah
		O = bt
		goto c
	}
	ai = et
	goto a5
a6:
	if ai == 0 {
		bu = f
		bv = ai
		bw = ah
		goto bg
	}
	m.G0 = s + 16
	bx = f
	goto l
a7:
	ex = *(*int32)(unsafe.Add(a, _consts[77]))
	ey = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	I = ey
	J = ex
	goto a8
a9:
	m.StepsLeft = b - 1
	eA = Fn7659(m, f)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		K = f
		L = I
		N = J
		O = 2
		goto c
	}
	ak = eA
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3992(m, J, 16996306, s)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		K = ak
		L = I
		N = J
		O = 3
		goto c
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	eH = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = eH
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn3992(m, aF, 16867912, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		K = aF
		L = bv
		N = bw
		O = 4
		goto c
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bz = d + 16
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eW&32 != 0 {
		goto bq
	}
	aG = bz
br:
	bA = c + 16
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eY&32 != 0 {
		goto bs
	}
	aH = bA
bt:
	bB = 12
	e0 = *(*int32)(unsafe.Add(a, uint32(c+bB)))
	aI = e0 + aH
	e1 = *(*int32)(unsafe.Add(a, uint32(d+bB)))
	aJ = e1 + aG
	u = aH
	v = aG
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aJ) <= uint32(v) {
		aM = u
		aN = v
		aO = aI
		aP = aJ
		goto f
	}
	if uint32(aI) <= uint32(u) {
		aM = u
		aN = v
		aO = aI
		aP = aJ
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bE = 1
	if bC != 47 {
		goto bv
	}
	aK = 0
bw:
	if bD != 47 {
		goto bx
	}
	aL = 0
by:
	if aK == aL {
		u = u + bE
		v = v + bE
		goto bu
	}
	if uint32(aL) < uint32(aK) {
		goto bz
	}
	bF = 3
bA:
	m.StepsLeft = b
	return bF
bq:
	eX = *(*int32)(unsafe.Add(a, uint32(bz)))
	aG = eX
	goto br
bs:
	eZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	aH = eZ
	goto bt
bv:
	aK = bC
	goto bw
bx:
	aL = bD
	goto by
bz:
	bF = -1
	goto bA
N:
	e3 = *(*int32)(unsafe.Add(a, _consts[0]))
	an = e3
	goto O
P:
	m.StepsLeft = b - 1
	Fn3992(m, an, 16856551, 0)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		i = an
		j = d
		k = P
		l = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	e8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = e8
	goto T
U:
	m.StepsLeft = b - 1
	Fn3992(m, aq, 16856551, 0)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		i = aq
		j = d
		k = ap
		l = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if uint32(aM) < uint32(aO) {
		goto bB
	}
	bG = 1
bC:
	if uint32(aN) < uint32(aP) {
		goto bD
	}
	bH = bG
bE:
	m.StepsLeft = b
	return bH
bB:
	bG = -1
	goto bC
bD:
	bH = 3
	goto bE
}
func Fn6296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aT, aU, aV, aW, aX, C, aY, aZ, a0, c, V, W, a1, a2, a3 int32
	var a4, a5, a6, a7, X, a8, a9, Y, Z, f, ba, bb, D, k, aa, u int32
	var bc, g, bd, v, l, d, ab, ac, ad, ae, w, af, ag, ah, ai, aj int32
	var ak, al, i, n, am, be, an, ao, bf, bg, E, F, bh, ap, G, bi int32
	var bj, bk, bl, bm, o, bn, bo, bp, bq, br, x, y, z, p, aq, bs int32
	var bt, bu, bv, bw, bx, by, H, bz, bA, ar, bB, bC, j, as, bD, bE int32
	var at, au, bF, bG, I, bH, bI, bJ, J, K, L, bK, N, bL, bM, bN int32
	var av, aw, ax, ay, az, bO, bP, bQ, bR, bS, bT, q, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, O, b5, b6, b7 int32
	var P, aA, aB, b8, b9, e, h, aC, aD, aE, aF, Q, R, r, A, aG int64
	var aH, s, S, aI, aJ, aK, T, aL, aM, aN, aO, B, U, aP, aQ, aR int64
	var aS int64
	_ = bL
	t = 0
	aT = m.G1
	if aT == 2 {
		goto g
	}
	c = l0
	V = t
	W = t
h:
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	X = t
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	Z = t
	f = V
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	E = c
	F = W
n:
	bh = m.G1
	ap = 0
	if base.B2i32(bh == ap)|base.B2i32(X == ap) != 0 {
		goto o
	}
a:
	bY = m.G1
	if bY == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = aY
	V = aZ
	W = a0
	goto h
r:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(O))) = E
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = F
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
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
	X = a7
	goto j
k:
	a9 = m.G0
	Y = a9 - 16
	m.G0 = Y
	Z = base.B2i32(l2 == 0)
	f = Y
	goto l
m:
	if Z != 0 {
		goto a
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+240))))
	if bb&2048 == 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	D = base.I32_wrap_i64(P)
	k = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if k == 0 {
		goto s
	}
	u = 0
	if P < 0 {
		i = u
		n = u
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if D != bc {
		i = u
		n = 0
		goto b
	}
	g = base.I32_wrap_i64(int64(uint64(P) >> 32))
	bd = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if bd-k < g {
		i = u
		n = 0
		goto b
	}
	aA = 0
	aB = 1
	v = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if v <= 0 {
		goto t
	}
	if g < v {
		goto u
	}
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(c+60))))
	b9 = int64(*(*int32)(unsafe.Add(a, uint32(c+56))))
	l = k + v
	d = v
	e = b8
	h = b9
c:
	if d < g {
		goto v
	}
	B = e
	U = h
	ak = d
w:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = ak
	aP = 2147483647
	if uint64(aP) <= uint64(B) {
		goto x
	}
	aQ = B
y:
	*(*uint32)(unsafe.Add(a, uint32(c+60))) = uint32(aQ)
	aR = 2147483647
	if uint64(aR) <= uint64(U) {
		goto z
	}
	aS = U
A:
	al = base.I32_wrap_i64(aS)
	*(*int32)(unsafe.Add(a, uint32(c+56))) = al
	i = al
	n = base.B2i32(B == 0)
b:
	am = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if D == am {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	an = 0
	if base.B2i32(be == an)&n == an {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if i == ao {
		goto a
	}
	if base.B2i32(l3 == 0)&base.B2i32(ao < i) != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+148)))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	E = bf
	F = D
	goto n
s:
	aa = 0
	i = aa
	n = aa
	goto b
t:
	l = k
	d = 0
	e = aA
	h = aB
	goto c
u:
	l = k
	d = 0
	e = aA
	h = aB
	goto c
v:
	if (g-d)&1 != 0 {
		goto B
	}
	ad = l
	Q = e
	R = h
	ae = d
C:
	if d != g-1 {
		goto D
	}
	aN = Q
	aO = R
E:
	B = aN
	U = aO
	ak = g
	goto w
B:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ab != 9 {
		goto F
	}
	aE = e
	aF = (h-1)&-8 + 8
G:
	ac = 1
	ad = l + ac
	Q = aE
	R = aF + 1
	ae = d + ac
	goto C
F:
	if e != 0 {
		goto H
	}
	aC = h
I:
	if ab == 32 {
		goto J
	}
	aD = aC
K:
	aE = aD
	aF = h
	goto G
H:
	aC = e
	goto I
J:
	aD = e
	goto K
D:
	w = ad
	af = g - ae
	r = Q
	A = R
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ag == 9 {
		goto M
	}
	if r != 0 {
		goto N
	}
	aG = A
O:
	if ag == 32 {
		goto P
	}
	aH = aG
Q:
	s = aH
	S = A
R:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if ah != 9 {
		goto S
	}
	T = s
	aL = S&-8 + 8
T:
	ai = 2
	aM = aL + 1
	aj = af - ai
	if aj != 0 {
		w = w + ai
		af = aj
		r = T
		A = aM
		goto L
	}
	aN = T
	aO = aM
	goto E
M:
	s = r
	S = (A-1)&-8 + 8
	goto R
N:
	aG = r
	goto O
P:
	aH = r
	goto Q
S:
	aI = S + 1
	if s != 0 {
		goto U
	}
	aJ = aI
V:
	if ah == 32 {
		goto W
	}
	aK = aJ
X:
	T = aK
	aL = aI
	goto T
U:
	aJ = s
	goto V
W:
	aK = s
	goto X
x:
	aQ = aP
	goto y
z:
	aS = aR
	goto A
o:
	G = 0
	bi = m.G1
	if bi == 2 {
		goto Y
	}
	x = E
	y = F
	z = 16905141
	p = f
	aq = G
Z:
	bs = m.G1
	if bs == 2 {
		goto aa
	}
	H = G
ab:
	bz = m.G1
	if bz == 0 {
		goto ac
	}
	j = aq
	as = G
ad:
	bD = m.G1
	if bD == 0 {
		goto ae
	}
af:
	bE = m.G1
	at = 0
	if base.B2i32(bE == at)|base.B2i32(H == at) != 0 {
		goto ag
	}
	I = p
ah:
	bH = m.G1
	if bH == 0 {
		goto ai
	}
	J = x
	K = y
	L = z
aj:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(H == 1) != 0 {
		goto ak
	}
d:
	bN = m.G1
	if bN == 0 {
		goto al
	}
e:
	bX = m.G1
	if bX == 1 {
		goto r
	}
	goto a
Y:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	br = *(*int32)(unsafe.Add(a, uint32(o)+16))
	x = bn
	y = bo
	z = bp
	p = bq
	aq = br
	goto Z
f:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = az
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	goto e
aa:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	H = by
	goto ab
ac:
	bA = m.G0
	ar = bA - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	bB = Fn8727(m)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	j = ar
	as = base.B2i32(bC == 2)
	goto ad
ae:
	if as != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	goto af
ag:
	au = 0
	m.StepsLeft = b - 1
	bF = Fn3999(m, au, x, y, z, p)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		av = x
		aw = y
		ax = z
		ay = p
		az = au
		goto f
	}
	I = bF
	goto ah
ai:
	bI = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	bJ = *(*int32)(unsafe.Add(a, _consts[10]))
	J = bJ
	K = j + 12
	L = bI
	goto aj
ak:
	N = 1
	m.StepsLeft = b - 1
	bL = Fn8711(m, L, J, N, K)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == N {
		av = J
		aw = K
		ax = L
		ay = I
		az = N
		goto f
	}
	goto d
al:
	m.G0 = j + 16
	goto e
p:
	m.G0 = f + 16
	goto q
}
func Fn6426(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aD, aE, aF, aG, aH, l, aI, aJ, aK, aL, aM, ac, ad, ae, N int32
	var h, aN, aO, aP, aQ, aR, aS, aT, i, aU, aV, O, af, aW, x, P int32
	var ag, Q, ah, aX, R, ai, aj, S, aY, j, d, b, y, aZ, ak, k int32
	var n, a0, z, a1, al, a2, a3, A, B, a4, am, a5, a6, an, a7, f int32
	var T, a8, a9, o, C, D, ba, bb, ao, bc, E, bd, be, bf, ap, bg int32
	var bh, U, aq, ar, V, bi, as, at, bj, F, p, G, bk, bl, bm, W int32
	var bn, bo, bp, X, Y, Z, aa, bq, br, H, bs, bt, bu, ab, e, au int32
	var av, aw, bv, bw, ax, bx, I, J, by, bz, bA, ay, az, aA, aB, bB int32
	var aC, K, L, bC, q, r, s, t, u, v, bD, bE, bF, bG, bH, bI int32
	var w, bJ, bK, bL int32
	var bM, bN int64
	g = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	ac = g
	ad = g
	ae = g
	N = g
	h = g
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	i = g
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	d = ac
	b = ad
	y = ae
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	k = y
	n = N
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	z = n
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	A = d
	B = k
p:
	a4 = m.G1
	am = 0
	if base.B2i32(a4 == am)|base.B2i32(i == am) != 0 {
		goto q
	}
	an = A
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	f = an
	T = B
d:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	o = T
	C = z
	D = h
u:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	E = C
w:
	bd = m.G1
	if bd == 0 {
		goto x
	}
	U = f
	aq = o
	ar = E
	V = D
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	F = U
	p = aq
	G = ar
A:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	W = F
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	X = W
	Y = p
	Z = G
	aa = V
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	H = b
G:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	bu = m.G1
	if bu == 0 {
		goto J
	}
	ab = X
	e = H
	au = Y
	av = Z
	aw = aa
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	I = ab
	J = au
M:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	ay = I
O:
	az = ay
	aA = e
	aB = J
P:
	bB = m.G1
	if bB != 0 {
		goto Q
	}
	aC = base.B2i32(1 < az)
R:
	K = aA
	L = aC
c:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = aM
	ad = aI
	ae = aJ
	N = aK
	h = aL
	goto f
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = v
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	m.StepsLeft = c
	return 0
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	i = aT
	goto h
i:
	aV = m.G0
	O = aV - 32
	m.G0 = O
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = af
	aW = *(*int32)(unsafe.Add(a, uint32(af+8)))
	x = 0
	P = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ag & 2147418113
	if Q == 858980353 {
		j = x
		goto b
	}
	if Q == 1145307137 {
		j = x
		goto b
	}
	if ag&2 == 0 {
		goto T
	}
	aj = P
	S = Q
U:
	if S == 858980353 {
		j = x
		goto b
	}
	if S == 1145307137 {
		j = x
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aj-4)))
	j = aY
b:
	d = j
	b = O
	y = base.B2i32(j == 0)
	goto j
T:
	ah = P
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ah-4)))
	R = aX & -4
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if ai&2 == 0 {
		ah = R
		goto V
	}
	aj = R
	S = ai & 2147418113
	goto U
k:
	if y != 0 {
		X = d
		Y = y
		Z = N
		aa = h
		goto E
	}
	ak = d & 3
	k = ak
	n = ak - 1
	goto l
m:
	switch n {
	case 0:
		ab = d
		e = b
		au = k
		av = n
		aw = h
		goto K
	default:
	case 2:
		U = d
		aq = k
		ar = n
		V = h
		goto y
	}
	z = base.B2i32(d&255 == 14)
	goto n
o:
	if z == 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	a3 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(a3)
	A = b + 12
	B = b + 28
	goto p
W:
	if k != 0 {
		f = d
		T = k
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = base.B2i32(al&31 != 20)
	if al&31 != 20 {
		f = d
		T = a2
		goto d
	}
	goto X
q:
	m.StepsLeft = c - 1
	a5 = Fn6423(m, A, B)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		q = A
		r = b
		s = B
		t = z
		u = h
		v = 0
		goto a
	}
	an = a5
	goto r
s:
	K = b
	L = 0
	goto c
t:
	a9 = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	o = f + 20
	C = b + 12
	D = b + 28
	goto u
v:
	m.StepsLeft = c - 1
	bb = Fn6423(m, C, D)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bc = m.G1
	if bc == ao {
		q = f
		r = b
		s = o
		t = C
		u = D
		v = ao
		goto a
	}
	E = bb
	goto w
x:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if be&1 != 0 {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = bf
Z:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = b
	L = base.B2i32(bg&2 == 0) & base.B2i32(E == bh) & base.B2i32(1 < E)
	goto c
Y:
	ap = o
	goto Z
z:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(as)
	at = U & -4
	bM = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bj = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj
	F = b + 12
	p = as
	G = b + 28
	goto A
B:
	m.StepsLeft = c - 1
	bl = Fn6423(m, F, G)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		q = F
		r = b
		s = p
		t = G
		u = V
		v = 2
		goto a
	}
	W = bl
	goto C
D:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
	if bp&4 != 0 {
		K = b
		L = p
		goto c
	}
	az = W
	aA = b
	aB = p
	goto P
F:
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	H = br
	goto G
H:
	m.StepsLeft = c - 1
	Fn3992(m, H, 16845341, 0)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		q = X
		r = H
		s = Y
		t = Z
		u = aa
		v = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bw)
	ax = ab & -4
	bN = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bN
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bx
	I = e + 12
	J = e + 28
	goto M
N:
	m.StepsLeft = c - 1
	bz = Fn6423(m, I, J)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		q = I
		r = e
		s = J
		t = av
		u = aw
		v = 4
		goto a
	}
	ay = bz
	goto O
Q:
	aC = aB
	goto R
S:
	m.G0 = K + 32
	m.StepsLeft = c
	return L
}
func Fn6433(m *base.Module, l0 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, _consts[43]))
	J = bb
	goto ab
ac:
	m.StepsLeft = b - 1
	bd = Fn3062(m, J, D)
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
	br = *(*int32)(unsafe.Add(a, _consts[78]))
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
	bu = Fn7938(m, 16832075, 3)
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
	*(*int32)(unsafe.Add(a, _consts[78])) = K
	goto aj
s:
	al = c ^ -1
	if x&1 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	by = Fn7944(m, x)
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
	bA = Fn3064(m, an, E)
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
	Fn8430(m, e)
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
	bK = Fn3076(m, d, e)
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
	bP = *(*int32)(unsafe.Add(a, _consts[79]))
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
	bS = Fn7938(m, 16787291, 4)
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
	*(*int32)(unsafe.Add(a, _consts[79])) = R
	goto aw
Q:
	au = 0
	av = base.B2i32(v&1 == au)
	if av == au {
		goto ax
	}
	m.StepsLeft = b - 1
	bW = Fn7944(m, v)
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
	bY = Fn3064(m, az, s)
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
	Fn3074(m, d, g, T)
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
func Fn6570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	E = 18073836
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
	bY = Fn4473(m, ad, aa, ab, E)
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
	Fn6544(m, t, e, ag, c)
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
	if H == 18073836 {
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
	Fn4018(m, G, 18073836)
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
	cL = Fn4149(m, 3641, an, 3642, w)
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
	Fn3992(m, N, 16896166, 0)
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
	Fn4019(m, c, 16858555)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[61]))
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
	dt = Fn9834(m, B, 16825621)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, _consts[61]))
	if dt == 0 {
		aw = a3
		goto aN
	}
	U = a3
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4094(m, U, B)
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
	Fn4095(m, aw, ax)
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
	d4 = Fn4093(m, V, az)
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
	Fn4121(m, aB)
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
func Fn6976(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var y, aX, aY, aZ, a0, a1, r, a2, a3, a4, a5, a6, a7, c, b, an int32
	var ao, q, n, a8, a9, ba, bb, bc, bd, be, z, bf, s, ae, bg, t int32
	var e, af, f, A, bh, bi, ap, o, ag, bj, bk, aq, B, ar, as, at int32
	var au, bl, bm, av, bn, bo, aw, ax, L, C, N, p, bp, ay, bq, az int32
	var br, bs, aA, bt, bu, aB, ah, u, bv, bw, aC, aD, O, aE, aF, bx int32
	var by, aG, bz, aH, D, bA, aI, aJ, v, w, aK, aL, aM, bB, bC, E int32
	var bD, bE, F, aN, ai, aj, aO, bF, bG, aP, ak, aQ, al, aR, aS, aT int32
	var aU, aV, aW, h, i, j, g, k, l, bH, P, G, H, I, J, K int32
	var bI, bJ, Q, bK, bL, bM, R, S, T, U, V, W, bN, bO, am, bP int32
	var bQ, bR, X, Y, Z, aa, ab, ac, ad, bS, bT, bU, bV, bW, bX, x int32
	var bY, bZ, b0 int32
	y = 0
	aX = m.G1
	if aX == 2 {
		goto e
	}
	c = l0
	b = l1
	an = y
	ao = y
	q = y
	n = y
f:
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	z = y
h:
	bf = m.G1
	if bf == 0 {
		goto i
	}
	s = an
	ae = ao
j:
	bg = m.G1
	if bg == 0 {
		goto k
	}
	L = s
	C = ae
	N = q
	p = n
l:
	bp = m.G1
	if p != 0 {
		goto m
	}
	ay = 1
n:
	if ay != 0 {
		goto o
	}
	ah = L
	u = N
p:
	bv = m.G1
	bw = m.G1
	if bw != 0 {
		goto q
	}
	aC = 127
	aD = int32(uint32(ah)>>22) & aC
	O = aD
	aE = base.B2i32(aD != aC)
r:
	if aE != 0 {
		goto s
	}
	aF = 1
t:
	if aF != 0 {
		goto u
	}
	D = O
v:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	aS = c
	aT = b
	aU = D
	aV = C
	aW = u
x:
	h = aS
	i = aT
	j = aU
	g = aV
	k = aW
	l = p
a:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	P = h
	G = i
	H = j
	I = g
	J = k
	K = l
c:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	Q = P
A:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(z == 2) != 0 {
		goto B
	}
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	R = Q
	S = G
	T = H
	U = I
	V = J
	W = K
d:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	am = R
F:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(z == 3) != 0 {
		goto G
	}
H:
	bR = m.G1
	if bR == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = a2
	b = a7
	an = a3
	ao = a4
	q = a5
	n = a6
	goto f
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ad
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ac
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	m.StepsLeft = d
	return 0
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	z = be
	goto h
i:
	s = base.B2i32(c == b)
	ae = 6
	goto j
k:
	if s != 0 {
		h = c
		i = b
		j = s
		g = ae
		k = q
		l = n
		goto a
	}
	t = 0
	if b == t {
		h = c
		i = b
		j = s
		g = t
		k = q
		l = n
		goto a
	}
	if b&3 != 0 {
		h = c
		i = b
		j = s
		g = t
		k = q
		l = n
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e&31 != 6 {
		h = c
		i = b
		j = e
		g = t
		k = q
		l = n
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&131072 == 0 {
		P = c
		G = b
		H = e
		I = t
		J = q
		K = n
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		P = c
		G = b
		H = e
		I = t
		J = f
		K = n
		goto c
	}
	A = f + 16
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bh&32 != 0 {
		goto J
	}
	ap = A
K:
	if ap == 0 {
		P = c
		G = b
		H = e
		I = A
		J = f
		K = n
		goto c
	}
	if e&131072 == 0 {
		R = c
		S = b
		T = e
		U = A
		V = f
		W = n
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if o == 0 {
		R = c
		S = b
		T = e
		U = A
		V = f
		W = o
		goto d
	}
	ag = o + 16
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bj&32 != 0 {
		goto L
	}
	aq = ag
M:
	if aq == 0 {
		R = c
		S = b
		T = e
		U = ag
		V = f
		W = o
		goto d
	}
	B = 0
	ar = 65536
	if c&3 != 0 {
		goto N
	}
	as = af & ar
O:
	if c != 0 {
		goto P
	}
	at = 0
Q:
	if e&ar != at {
		h = c
		i = b
		j = e
		g = B
		k = f
		l = o
		goto a
	}
	au = 72
	bl = *(*int32)(unsafe.Add(a, uint32(c+au)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+au)))
	if bl != bm {
		h = c
		i = b
		j = e
		g = B
		k = f
		l = o
		goto a
	}
	av = 12
	bn = *(*int32)(unsafe.Add(a, uint32(f+av)))
	bo = *(*int32)(unsafe.Add(a, uint32(o+av)))
	if bn != bo {
		h = c
		i = b
		j = e
		g = B
		k = f
		l = o
		goto a
	}
	aw = 127
	ax = int32(uint32(af)>>22) & aw
	L = e
	C = B
	N = ax
	p = base.B2i32(ax != aw)
	goto l
J:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = bi
	goto K
L:
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	aq = bk
	goto M
N:
	as = B
	goto O
P:
	at = as
	goto Q
m:
	ay = bp
	goto n
o:
	bq = m.G1
	az = 0
	if base.B2i32(bq == az)|base.B2i32(z == az) != 0 {
		goto R
	}
	aA = N
S:
	bt = m.G1
	if bt != 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = bu
U:
	ah = aB
	u = aA
	goto p
R:
	m.StepsLeft = d - 1
	br = Fn3567(m, c)
	a = m.M
	d = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		X = c
		Y = b
		Z = L
		aa = C
		ab = N
		ac = p
		ad = 0
		goto b
	}
	aA = br
	goto S
T:
	aB = L
	goto U
q:
	O = ah
	aE = p
	goto r
s:
	aF = bv
	goto t
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(z == 1) != 0 {
		goto V
	}
	aH = O
W:
	D = aH
	goto v
V:
	m.StepsLeft = d - 1
	by = Fn3567(m, b)
	a = m.M
	d = m.StepsLeft
	aG = 1
	bz = m.G1
	if bz == aG {
		X = c
		Y = b
		Z = O
		aa = C
		ab = u
		ac = p
		ad = aG
		goto b
	}
	aH = by
	goto W
w:
	if D != u {
		h = c
		i = b
		j = D
		g = C
		k = u
		l = p
		goto a
	}
	aI = 6
	aJ = 12
	v = *(*int32)(unsafe.Add(a, uint32(c+aJ)))
	w = *(*int32)(unsafe.Add(a, uint32(b+aJ)))
	if v == w {
		h = v
		i = w
		j = D
		g = aI
		k = u
		l = p
		goto a
	}
	aK = 16
	aL = v + aK
	aM = w + aK
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if bB&32 != 0 {
		goto X
	}
	E = aL
Y:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if bD&32 != 0 {
		goto Z
	}
	F = aM
aa:
	if E == F {
		h = v
		i = w
		j = E
		g = aI
		k = F
		l = p
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if aN != 0 {
		goto ab
	}
ac:
	al = 0
ad:
	if al != 0 {
		goto ae
	}
	aR = 6
af:
	aS = al
	aT = w
	aU = E
	aV = aR
	aW = F
	goto x
X:
	bC = *(*int32)(unsafe.Add(a, uint32(aL)))
	E = bC
	goto Y
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(aM)))
	F = bE
	goto aa
ab:
	ai = E
	aj = F
	aO = aN
ag:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	aP = bF - bG
	if aP != 0 {
		al = aP
		goto ad
	}
	ak = 1
	aQ = aO - ak
	if aQ != 0 {
		ai = ai + ak
		aj = aj + ak
		aO = aQ
		goto ag
	}
	goto ac
ae:
	aR = 0
	goto af
y:
	m.StepsLeft = d
	return g
z:
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = bJ
	goto A
B:
	m.StepsLeft = d - 1
	Fn3992(m, Q, 16832422, 0)
	a = m.M
	d = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		X = Q
		Y = G
		Z = H
		aa = I
		ab = J
		ac = K
		ad = 2
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	am = bO
	goto F
G:
	m.StepsLeft = d - 1
	Fn3992(m, am, 16832422, 0)
	a = m.M
	d = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		X = am
		Y = S
		Z = T
		aa = U
		ab = V
		ac = W
		ad = 3
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aR, aS, aT, aU, aV, k, aW, aX, aY, aZ, a0, t, u, ac, ad int32
	var l, a1, a2, a3, a4, a5, a6, a7, n, a8, a9, R, e, f, ba, ae int32
	var bb, bc, v, bd, w, be, bf, af, x, y, bg, S, bh, bi, bj, bk int32
	var bl, g, bm, bn, bo, bp, bq, br, T, z, A, B, ag, ah, bs, bt int32
	var bu, bv, bw, bx, by, U, bz, bA, V, ai, bB, bC, bD, C, D, W int32
	var bE, aj, ak, bF, bG, c, bH, bI, al, E, F, X, bJ, am, an, ao int32
	var bK, ap, aq, ar, as, bL, at, bM, bN, au, av, aw, ax, bO, bP, bQ int32
	var bR, bS, bT, h, bU, bV, bW, ay, az, bX, o, bY, bZ, b0, b1, G int32
	var H, I, b2, b3, b4, aA, aB, J, aC, aD, b5, Y, b6, b7, b8, b9 int32
	var ca, cb, p, cc, cd, ce, cf, cg, i, aE, aF, aG, aH, ch, ci, cj int32
	var ck, cl, cm, cn, aI, co, cp, j, aJ, cq, Z, q, aa, K, cr, aK int32
	var aL, cs, ct, aM, cu, aN, cv, cw, cx, ab, cy, cz, cA, cB, cC, cD int32
	var r, cE, cF, cG, aO, cH, aP, cI, aQ, L, N, O, P, Q, cJ, cK int32
	var cL, cM, cN, cO, s, cP, cQ, cR int32
	d = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	t = l0
	u = l1
	ac = l2
	ad = d
	l = d
i:
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	n = d
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	e = ac
	f = ad
m:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(n == ae) != 0 {
		goto n
	}
	v = u
o:
	bd = m.G1
	if bd != 0 {
		goto p
	}
	w = base.B2i32(v != 2)
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	x = w
	y = v
s:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	o = y
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	G = x
	H = f
	I = l
w:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
	aA = G
y:
	aB = aA
	J = o
	aC = H
	aD = I
z:
	b5 = m.G1
	if b5 != 0 {
		goto A
	}
	Y = J + 20
B:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(n == 3) != 0 {
		goto C
	}
	aP = J
D:
	cI = m.G1
	if cI == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = aW
	u = a0
	ac = aX
	ad = aY
	l = aZ
	goto i
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = Q
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = P
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	m.StepsLeft = b
	return 0
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	n = a7
	goto k
l:
	a9 = m.G0
	R = a9 - 32
	m.G0 = R
	e = R
	f = R + 12
	goto m
n:
	m.StepsLeft = b - 1
	bb = Fn7041(m, t, u, f)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		L = t
		N = u
		O = f
		P = l
		Q = 0
		goto a
	}
	v = bb
	goto o
p:
	w = t
	goto q
r:
	if w != 0 {
		aB = w
		J = v
		aC = f
		aD = l
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, _consts[80]))
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = af
	x = af
	y = bf
	goto s
t:
	S = 0
	bh = m.G1
	if bh == 2 {
		goto F
	}
	T = x
	z = y
	A = 6
	B = 424
	ag = S
	ah = S
G:
	bs = m.G1
	if bs == 2 {
		goto H
	}
	U = S
I:
	bz = m.G1
	if bz == 0 {
		goto J
	}
	C = T
	D = ag
	W = ah
K:
	bE = m.G1
	aj = 0
	if base.B2i32(bE == aj)|base.B2i32(U == aj) != 0 {
		goto L
	}
	c = C
M:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if c&3 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&31 != 26 {
		goto b
	}
	if E&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E & -131078
	an = E
	ao = al
O:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	ap = an
	aq = ao
	ar = base.B2i32(bK&64 == 0)
P:
	if ar != 0 {
		goto Q
	}
	as = 1
R:
	if as != 0 {
		goto S
	}
T:
	bN = m.G1
	if bN == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	az = 1
	bX = m.G1
	if bX == az {
		L = x
		N = y
		O = f
		P = l
		Q = az
		goto a
	}
	o = ay
	goto u
F:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = bm
	z = br
	A = bn
	B = bo
	ag = bp
	ah = bq
	goto G
d:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ax
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = W
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	ay = 0
	goto c
H:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	U = by
	goto I
J:
	bA = m.G0
	V = bA - 16
	m.G0 = V
	ai = 12
	bB = *(*int32)(unsafe.Add(a, uint32(T+28)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+ai)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+328)))
	C = bD
	D = V
	W = V + ai
	goto K
L:
	ak = 1
	m.StepsLeft = b - 1
	bF = Fn4459(m, C, z, A, ak, B, W)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == ak {
		au = C
		av = A
		aw = B
		ax = 0
		goto d
	}
	c = bF
	goto M
N:
	ap = A
	aq = B
	ar = z
	goto P
b:
	F = int32(uint32(al-12) >> 2)
	X = 127
	bJ = base.B2i32(uint32(F) < uint32(X))
	if uint32(F) < uint32(X) {
		goto V
	}
	am = X
W:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = am<<19 | 1610612736
	an = bJ
	ao = F
	goto O
V:
	am = F
	goto W
Q:
	as = bH
	goto R
S:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(U == 1) != 0 {
		goto X
	}
Y:
	goto T
X:
	m.StepsLeft = b - 1
	Fn4460(m, c)
	a = m.M
	b = m.StepsLeft
	at = 1
	bM = m.G1
	if bM == at {
		au = c
		av = ap
		aw = aq
		ax = at
		goto d
	}
	goto Y
U:
	m.G0 = D + 16
	ay = c
	goto c
v:
	base.MemoryFill(m, o+12, int32(0), int32(408))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = b1
	H = bZ
	I = b0
	goto w
x:
	m.StepsLeft = b - 1
	b3 = Fn7042(m, o, G, H, I)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		L = G
		N = o
		O = H
		P = I
		Q = 2
		goto a
	}
	aA = b3
	goto y
A:
	Y = aB
	goto B
C:
	b7 = m.G1
	if b7 == 2 {
		goto Z
	}
	i = Y
	aE = d
	aF = d
	aG = d
	aH = d
aa:
	ch = m.G1
	if ch == 2 {
		goto ab
	}
	aI = 0
ac:
	co = m.G1
	if co == 0 {
		goto ad
	}
	Z = aE
	q = aF
	aa = aG
	K = aH
ae:
	cr = m.G1
	aK = 0
	if base.B2i32(cr == aK)|base.B2i32(aI == aK) != 0 {
		goto af
	}
	aM = K
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cH = m.G1
	if cH == 1 {
		L = Y
		N = J
		O = aC
		P = aD
		Q = 3
		goto a
	}
	aP = aO
	goto D
Z:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 20
	cb = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	i = cc
	aE = cg
	aF = cd
	aG = ce
	aH = cf
	goto aa
ai:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aL
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Z
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	aO = 0
	goto e
ab:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aI = cn
	goto ac
ad:
	cp = m.G0
	j = cp - 16
	m.G0 = j
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aJ
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cq
	Z = j + 8
	q = j
	aa = aJ
	K = j + 12
	goto ae
af:
	aL = 0
	m.StepsLeft = b - 1
	cs = Fn7129(m, i, -1, aL, K, Z)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto ai
	}
	aM = cs
	goto ag
ah:
	if aM != 0 {
		ab = aa
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aN < 0 {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if cv == cw+cx {
		goto g
	}
	ab = 0
f:
	m.G0 = q + 16
	aO = ab
	goto e
g:
	ab = base.B2i32(aN != -1)
	goto f
E:
	m.G0 = e + 32
	if aP != 0 {
		goto aj
	}
	aQ = 0
ak:
	m.StepsLeft = b
	return aQ
aj:
	aQ = 6
	goto ak
}
func Fn7141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, ao, ap, aq, s, ar, as, at, au, av, aw, e, h, p, d int32
	var Q, q, ax, ay, az, aA, aB, aC, aD, g, aE, y, aF, aG, z, aH int32
	var Y, aI, aJ, R, aK, A, aL, Z, aM, t, B, aN, aO, aa, aP, w int32
	var aQ, aR, C, aS, aT, aU, S, aV, c, f, ab, ac, D, aW, ad, aX int32
	var E, F, aY, aZ, ae, a0, a1, a2, af, ag, T, a3, ah, G, u, a4 int32
	var ai, a5, H, r, a6, a7, a8, I, a9, ba, bb, J, bc, bd, be, K int32
	var bf, bg, L, x, bh, bi, N, bj, bk, bl, U, bm, O, V, aj, W int32
	var ak, bn, bo, X, bp, bq, br, al, P, bs, i, j, k, l, n, o int32
	var bt, bu, bv, bw, bx, by, v, bz, bA, bB int32
	am = m.G1
	if am == 2 {
		goto d
	}
	e = l0
	h = l1
	p = l2
	d = l3
	Q = l4
	q = 1
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	g = 0
g:
	aE = m.G1
	if aE != 0 {
		goto h
	}
	y = base.B2i32(Q&65536 == 0)
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	z = y
k:
	aH = m.G1
	Y = 0
	if base.B2i32(aH == Y)|base.B2i32(g == Y) != 0 {
		goto l
	}
	R = z
m:
	aK = m.G1
	if aK != 0 {
		goto n
	}
	A = base.B2i32(R != 10)
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	t = A
	B = q
q:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	w = h
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	C = p
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	S = e
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
	c = S
	f = w
	ab = C
	ac = t
	D = B
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	E = ab
	F = ac
A:
	aY = m.G1
	if aY|E == 0 {
		goto B
	}
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
	af = F
D:
	ag = E
	T = af
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	G = ag
	u = T
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	H = G
	r = D
I:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	I = H
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	J = I
M:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	K = J
O:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	L = K
	x = r
b:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	N = L
R:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
	U = c
T:
	bm = m.G1
	if bm == 0 {
		goto U
	}
	O = U
	V = f
	aj = N
	W = u
	ak = x
V:
	bn = m.G1
	if bn == 0 {
		goto W
	}
	X = aj
X:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 7) != 0 {
		goto Y
	}
	al = W
Z:
	P = al
c:
	bs = m.G1
	if bs == 0 {
		goto aa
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
	s = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+4))
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	e = ar
	h = as
	p = at
	d = au
	Q = av
	q = aw
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = o
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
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
	g = aD
	goto g
h:
	y = Q
	goto i
j:
	if y != 0 {
		O = e
		V = h
		aj = p
		W = y
		ak = q
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e+20)))
	z = aG
	goto k
l:
	m.StepsLeft = b - 1
	aI = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, h, d, e)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		i = e
		j = h
		k = p
		l = z
		n = q
		o = 0
		goto a
	}
	R = aI
	goto m
n:
	A = R
	goto o
p:
	if A != 0 {
		c = e
		f = h
		ab = p
		ac = A
		D = q
		goto y
	}
	Z = 1
	aM = base.B2i32(q == 0)
	if q == 0 {
		P = Z
		goto c
	}
	t = Z
	B = aM
	goto q
r:
	m.StepsLeft = b - 1
	aO = Fn7104(m, e, p, h, d)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aP = m.G1
	if aP == aa {
		i = e
		j = h
		k = p
		l = t
		n = B
		o = aa
		goto a
	}
	w = aO
	goto s
t:
	if w == 0 {
		P = t
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+20)))
	C = aR
	goto u
v:
	m.StepsLeft = b - 1
	aT = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, w, d, e)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		i = e
		j = w
		k = C
		l = t
		n = B
		o = 2
		goto a
	}
	S = aT
	goto w
x:
	if S != 13 {
		P = t
		goto c
	}
	m.StepsLeft = b
	return 0
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	E = base.B2i32(ad != aX)
	F = ad
	goto A
B:
	aZ = base.B2i32(uint32(f) < uint32(d))
	if uint32(f) < uint32(d) {
		goto ab
	}
	ae = 0
ac:
	ag = aZ
	T = ae
	goto E
ab:
	ae = F
	goto ac
C:
	m.StepsLeft = b - 1
	a1 = Fn7101(m, f, d, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		i = c
		j = f
		k = E
		l = F
		n = D
		o = 3
		goto a
	}
	af = a1
	goto D
F:
	ah = f + T
	G = base.B2i32(uint32(d) <= uint32(ah))
	u = ah
	goto G
H:
	if G != 0 {
		L = G
		x = D
		goto b
	}
	ai = c + 20
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	H = a5
	r = ai
	goto I
J:
	m.StepsLeft = b - 1
	a7 = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, f, d, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		i = c
		j = f
		k = H
		l = u
		n = r
		o = 4
		goto a
	}
	I = a7
	goto K
L:
	ba = base.B2i32(I != 13)
	if I != 13 {
		L = ba
		x = r
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	J = bb
	goto M
N:
	m.StepsLeft = b - 1
	bd = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, u, d, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		i = c
		j = f
		k = J
		l = u
		n = r
		o = 5
		goto a
	}
	K = bd
	goto O
P:
	bg = base.B2i32(K != 10)
	if K != 10 {
		L = bg
		x = r
		goto b
	}
	m.StepsLeft = b
	return 1
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = bi
	goto R
S:
	m.StepsLeft = b - 1
	bk = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, f, d, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		i = c
		j = f
		k = N
		l = u
		n = x
		o = 6
		goto a
	}
	U = bk
	goto T
U:
	m.StepsLeft = b
	return base.B2i32(U != 0)
W:
	bo = *(*int32)(unsafe.Add(a, uint32(O+16)))
	X = bo
	goto X
Y:
	m.StepsLeft = b - 1
	bq = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, d, O)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		i = O
		j = V
		k = X
		l = W
		n = ak
		o = 7
		goto a
	}
	al = bq
	goto Z
aa:
	m.StepsLeft = b
	return P
}
func Fn7315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aE, aF, aG, aH, aI, q, aJ, aK, aL, aM, aN, aO, c, R, al int32
	var n, am, o, aP, aQ, aR, aS, aT, aU, aV, d, aW, an, S, u, v int32
	var E, aX, F, G, w, aY, ao, aZ, ap, a0, a1, a2, aq, H, a3, ar int32
	var as, T, I, e, a4, x, at, U, V, W, a5, au, a6, a7, av, aw int32
	var a8, X, a9, ax, J, f, p, ba, bb, bc, K, bd, L, ay, az, Y int32
	var y, z, be, N, Z, aa, bf, bg, bh, ab, bi, bj, O, bk, bl, P int32
	var ac, ad, ae, af, bm, r, A, B, C, D, bn, bo, bp, Q, ag, ah int32
	var ai, aj, bq, br, bs, ak, aA, aB, aC, aD, bt, bu, bv, g, h, i int32
	var j, k, l, bw, bx, by, bz, bA, bB, s, bC, bD, bE int32
	t = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	c = l0
	R = l1
	al = t
	n = t
	am = t
	o = t
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	d = t
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	u = R
	v = al
	E = am
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	G = u
	w = v
k:
	aY = m.G1
	if w != 0 {
		goto l
	}
	ao = 1
m:
	if ao != 0 {
		goto n
	}
	H = G
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	T = H
	I = w
	e = o
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	V = T
	W = n
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	av = V
	aw = W
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	J = av
	f = I
	p = aw
y:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	K = J
A:
	bd = m.G1
	if bd == 0 {
		goto B
	}
	Y = K
	y = p
	z = e
C:
	be = m.G1
	if be == 0 {
		goto D
	}
	aa = Y
E:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
G:
	bh = m.G1
	if bh == 0 {
		goto H
	}
	ab = aa
I:
	bi = m.G1
	if bi|z&1 == 0 {
		goto J
	}
	O = f
K:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	P = c
	ac = ab
	ad = O
	ae = y
	af = z
c:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	r = P
	A = ac
	B = ad
	C = ae
	D = af
b:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	Q = r
	ag = A
	ah = B
	ai = C
	aj = D
R:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
T:
	bs = m.G1
	if bs == 0 {
		goto U
	}
	ak = Q
	aA = ag
	aB = ah
	aC = ai
	aD = aj
V:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(d == 7) != 0 {
		goto W
	}
X:
	bv = m.G1
	if bv == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aJ
	R = aO
	al = aK
	n = aL
	am = aM
	o = aN
	goto e
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = l
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = k
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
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
	d = aV
	goto g
h:
	an = m.G0
	S = an - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = R
	u = base.B2i32(c == 0)
	v = an
	E = S
	goto i
j:
	if u != 0 {
		r = c
		A = u
		B = v
		C = n
		D = o
		goto b
	}
	if c&3 != 0 {
		r = c
		A = u
		B = v
		C = n
		D = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		r = c
		A = F
		B = v
		C = n
		D = o
		goto b
	}
	G = F
	w = base.B2i32(F&16415 != 16389)
	goto k
l:
	ao = aY
	goto m
n:
	aZ = m.G1
	ap = 0
	if base.B2i32(aZ == ap)|base.B2i32(d == ap) != 0 {
		goto Z
	}
aa:
	a1 = m.G1
	if a1 != 0 {
		goto ab
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = a2
ac:
	H = aq
	goto o
Z:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = c
		h = G
		i = w
		j = n
		k = o
		l = 0
		goto a
	}
	goto aa
ab:
	aq = G
	goto ac
p:
	if H&31 != 12 {
		Q = c
		ag = H
		ah = w
		ai = n
		aj = o
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	T = as
	I = as
	e = ar
	goto q
r:
	x = T
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = base.B2i32(x == 18080124)
	if x == 18080124 {
		av = x
		aw = at
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if U != 0 {
		x = U
		goto ad
	}
	V = U
	W = at
	goto s
t:
	m.StepsLeft = b - 1
	Fn4018(m, I, 18080124)
	a = m.M
	b = m.StepsLeft
	au = 1
	a6 = m.G1
	if a6 == au {
		g = c
		h = V
		i = I
		j = W
		k = e
		l = au
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	X = c + 20
	if e&1 != 0 {
		goto ae
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	ax = a9
af:
	J = ax
	f = X
	p = E + 12
	goto y
ae:
	ax = X
	goto af
z:
	m.StepsLeft = b - 1
	bb = Fn7501(m, J, p)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = c
		h = J
		i = f
		j = p
		k = e
		l = 2
		goto a
	}
	K = bb
	goto A
B:
	if K == 0 {
		goto ag
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33554431 < uint32(L) {
		P = c
		ac = L
		ad = f
		ae = p
		af = e
		goto c
	}
	if L&31 != 12 {
		ak = c
		aA = L
		aB = f
		aC = p
		aD = e
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = ay & -2
	Y = az
	y = az
	z = ay
	goto C
ag:
	P = 2
	ac = K
	ad = f
	ae = p
	af = e
	goto c
D:
	N = Y
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 18080124 {
		ab = N
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if Z != 0 {
		N = Z
		goto ah
	}
	aa = Z
	goto E
F:
	m.StepsLeft = b - 1
	Fn4018(m, y, 18080124)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = c
		h = aa
		i = f
		j = y
		k = z
		l = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	O = bj
	goto K
L:
	m.StepsLeft = b - 1
	Fn7506(m, O)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		g = c
		h = ab
		i = O
		j = y
		k = z
		l = 4
		goto a
	}
	goto M
N:
	m.G0 = E + 16
	m.StepsLeft = b
	return P
O:
	m.StepsLeft = b - 1
	Fn4102(m, r)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		g = r
		h = A
		i = B
		j = C
		k = D
		l = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn4019(m, Q, 16796388)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		g = Q
		h = ag
		i = ah
		j = ai
		k = aj
		l = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn4019(m, ak, 16796388)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		g = ak
		h = aA
		i = aB
		j = aC
		k = aD
		l = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7325(m *base.Module, l0 int32, l1 int32) int32 {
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
	bh = *(*int32)(unsafe.Add(a, _consts[81]))
	S = bh
	F = aw
	goto l
m:
	m.StepsLeft = b - 1
	bj = Fn6074(m, c, S)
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
	bo = base.B2i32(H == 18080124)
	if H == 18080124 {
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
	Fn4018(m, q, 18080124)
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
	if U == 18080124 {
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
	Fn4018(m, r, 18080124)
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
	W = 4109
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
	bX = Fn4499(m, X)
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
	b0 = Fn4152(m)
	a = m.M
	b = m.StepsLeft
	at = b0
	goto ae
af:
	m.StepsLeft = b - 1
	b2 = Fn8126(m, W, ao, as, ap, 0, at)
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
	Fn4019(m, d, 16796388)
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
	Fn4019(m, c, 16796388)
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
func Fn7331(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aA, aB, aC, aD, aE, p, aF, aG, aH, aI, aJ, aK, c, N, ah int32
	var l, ai, n, aL, aM, aN, aO, aP, aQ, aR, d, aS, aj, O, s, t int32
	var C, aT, D, E, u, aU, ak, aV, al, aW, aX, aY, am, F, aZ, an int32
	var ao, P, G, e, a0, v, ap, Q, R, S, a1, aq, a2, a3, ar, as int32
	var a4, T, a5, at, H, f, o, a6, a7, a8, U, a9, I, ba, J, au int32
	var av, V, w, x, bb, K, W, X, bc, bd, be, Y, bf, bg, L, bh int32
	var bi, Z, aa, ab, ac, bj, y, z, A, B, bk, bl, bm, ad, ae, af int32
	var ag, bn, bo, bp, aw, ax, ay, az, bq, br, bs, g, h, i, j, k int32
	var bt, bu, bv, bw, bx, by, q, bz, bA, bB int32
	r = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	c = l0
	N = l1
	ah = r
	l = r
	ai = r
	n = r
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	d = r
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	s = N
	t = ah
	C = ai
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	E = s
	u = t
k:
	aU = m.G1
	if u != 0 {
		goto l
	}
	ak = 1
m:
	if ak != 0 {
		goto n
	}
	F = E
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	P = F
	G = u
	e = n
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	R = P
	S = l
s:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	ar = R
	as = S
w:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	H = ar
	f = G
	o = as
y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	U = H
A:
	a9 = m.G1
	if a9 != 0 {
		goto B
	}
	I = base.B2i32(U == 0)
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	V = I
	w = o
	x = e
E:
	bb = m.G1
	if bb == 0 {
		goto F
	}
	X = V
G:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
I:
	be = m.G1
	if be == 0 {
		goto J
	}
	Y = X
K:
	bf = m.G1
	if bf|x&1 == 0 {
		goto L
	}
	L = f
M:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
O:
	Z = Y
	aa = L
	ab = w
	ac = x
c:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	y = Z
	z = aa
	A = ab
	B = ac
b:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	ad = y
	ae = z
	af = A
	ag = B
T:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
V:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	aw = ad
	ax = ae
	ay = af
	az = ag
X:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
Z:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aF
	N = aK
	ah = aG
	l = aH
	ai = aI
	n = aJ
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = k
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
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
	d = aR
	goto g
h:
	aj = m.G0
	O = aj - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = N
	s = base.B2i32(c == 0)
	t = aj
	C = O
	goto i
j:
	if s != 0 {
		y = s
		z = t
		A = l
		B = n
		goto b
	}
	if c&3 != 0 {
		y = s
		z = t
		A = l
		B = n
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&2048 != 0 {
		y = D
		z = t
		A = l
		B = n
		goto b
	}
	E = D
	u = base.B2i32(D&16415 != 16389)
	goto k
l:
	ak = aU
	goto m
n:
	aV = m.G1
	al = 0
	if base.B2i32(aV == al)|base.B2i32(d == al) != 0 {
		goto ab
	}
ac:
	aX = m.G1
	if aX != 0 {
		goto ad
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	am = aY
ae:
	F = am
	goto o
ab:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = E
		h = u
		i = l
		j = n
		k = 0
		goto a
	}
	goto ac
ad:
	am = E
	goto ae
p:
	if F&31 != 12 {
		ad = F
		ae = u
		af = l
		ag = n
		goto T
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ao = an & -2
	P = ao
	G = ao
	e = an
	goto q
r:
	v = P
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = base.B2i32(v == 18080124)
	if v == 18080124 {
		ar = v
		as = ap
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if Q != 0 {
		v = Q
		goto af
	}
	R = Q
	S = ap
	goto s
t:
	m.StepsLeft = b - 1
	Fn4018(m, G, 18080124)
	a = m.M
	b = m.StepsLeft
	aq = 1
	a2 = m.G1
	if a2 == aq {
		g = R
		h = G
		i = S
		j = e
		k = aq
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = c + 20
	if e&1 != 0 {
		goto ag
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	at = a5
ah:
	H = at
	f = T
	o = C + 12
	goto y
ag:
	at = T
	goto ah
z:
	m.StepsLeft = b - 1
	a7 = Fn7501(m, H, o)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		g = H
		h = f
		i = o
		j = e
		k = 2
		goto a
	}
	U = a7
	goto A
B:
	I = U
	goto C
D:
	if I != 0 {
		Z = I
		aa = f
		ab = o
		ac = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33554431 < uint32(J) {
		Z = J
		aa = f
		ab = o
		ac = e
		goto c
	}
	if J&31 != 12 {
		aw = J
		ax = f
		ay = o
		az = e
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	V = av
	w = av
	x = au
	goto E
F:
	K = V
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 18080124 {
		Y = K
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if W != 0 {
		K = W
		goto ai
	}
	X = W
	goto G
H:
	m.StepsLeft = b - 1
	Fn4018(m, w, 18080124)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = X
		h = f
		i = w
		j = x
		k = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	L = bg
	goto M
N:
	m.StepsLeft = b - 1
	Fn7506(m, L)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = Y
		h = L
		i = w
		j = x
		k = 4
		goto a
	}
	goto O
P:
	m.G0 = C + 16
	m.StepsLeft = b
	return c
Q:
	m.StepsLeft = b - 1
	Fn4102(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		g = y
		h = z
		i = A
		j = B
		k = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		g = ad
		h = ae
		i = af
		j = ag
		k = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		g = aw
		h = ax
		i = ay
		j = az
		k = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var o, c, k, ag, G, H, ah, I, J, bc, bd, be, bf, bg, bh, bi int32
	var p, bj, bk, K, ai, q, L, bl, aj, N, bm, bn, bo, bp, bq, i int32
	var br, bs, bt, bu, bv, bw, O, r, s, t, ak, al, bx, by, bz, bA int32
	var bB, bC, bD, P, bE, bF, Q, am, bG, bH, bI, u, v, R, bJ, an int32
	var ao, bK, bL, g, bM, bN, ap, w, x, S, bO, aq, ar, as, bP, at int32
	var au, av, aw, bQ, ax, bR, bS, ay, az, aA, aB, bT, bU, bV, bW, bX int32
	var bY, j, bZ, b0, b1, aC, b2, b, b3, aD, aE, b4, aF, aG, b5, b6 int32
	var aH, b7, aI, T, y, z, A, b8, aJ, aK, B, C, b9, aL, ca, cb int32
	var aM, cc, aN, D, cd, aO, aP, ce, cf, U, cg, aQ, V, aR, ch, ci int32
	var cj, aS, aT, aU, E, W, aV, ck, aW, F, X, cl, cm, cn, co, cp int32
	var cq, Y, cr, cs, l, aX, n, ct, cu, cv, Z, aa, ab, ac, ad, ae int32
	var af, cw, cx, cy, cz, cA, cB, f, cC, cD, cE int32
	h = 0
	aY = m.G1
	if aY == 2 {
		goto i
	}
	o = l0
	c = l1
	k = l2
	ag = h
	G = h
	H = h
	ah = h
	I = h
	J = h
j:
	bc = m.G1
	if bc == 2 {
		goto k
	}
	p = h
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	q = ag
	L = ah
n:
	bl = m.G1
	aj = 0
	if base.B2i32(bl == aj)|base.B2i32(p == aj) != 0 {
		goto o
	}
	b = G
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	T = q
	y = H
	z = I
	A = J
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	B = T
	C = y
t:
	b9 = m.G1
	if C != 0 {
		goto u
	}
	aL = 1
v:
	if aL != 0 {
		goto w
	}
	D = B
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	aQ = D
z:
	V = aQ
	aR = C
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	E = k
	W = V
	aV = aR
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	F = W
	X = aV
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
G:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(p == 2) != 0 {
		goto H
	}
a:
	co = m.G1
	if co == 0 {
		goto I
	}
b:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 36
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
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = a3
	c = bb
	k = a4
	ag = a5
	G = a6
	H = a7
	ah = a8
	I = a9
	J = ba
	goto j
c:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = af
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 36
	m.StepsLeft = d
	return 0
k:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	p = bi
	goto l
m:
	bk = m.G0
	K = bk - 16
	m.G0 = K
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ai
	q = ai
	L = K
	goto n
o:
	N = 0
	bm = m.G1
	if bm == 2 {
		goto K
	}
	O = q
	r = o
	s = 8197
	t = 24
	ak = N
	al = N
L:
	bx = m.G1
	if bx == 2 {
		goto M
	}
	P = N
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	u = O
	v = ak
	R = al
P:
	bJ = m.G1
	an = 0
	if base.B2i32(bJ == an)|base.B2i32(P == an) != 0 {
		goto Q
	}
	g = u
R:
	bM = m.G1
	bN = m.G1
	if bN != 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if g&3 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w&31 != 26 {
		goto d
	}
	if w&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = w & -131078
	ar = w
	as = ap
T:
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	at = ar
	au = as
	av = base.B2i32(bP&64 == 0)
U:
	if av != 0 {
		goto V
	}
	aw = 1
W:
	if aw != 0 {
		goto X
	}
Y:
	bS = m.G1
	if bS == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b2 = m.G1
	if b2 == 1 {
		Z = k
		aa = q
		ab = G
		ac = H
		ad = I
		ae = J
		af = 0
		goto c
	}
	b = aC
	goto p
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
	O = br
	r = bw
	s = bs
	t = bt
	ak = bu
	al = bv
	goto L
g:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aB
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = R
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	aC = 0
	goto f
M:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	P = bD
	goto N
O:
	bF = m.G0
	Q = bF - 16
	m.G0 = Q
	am = 12
	bG = *(*int32)(unsafe.Add(a, uint32(O+28)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+am)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+328)))
	u = bI
	v = Q
	R = Q + am
	goto P
Q:
	ao = 1
	m.StepsLeft = d - 1
	bK = Fn4459(m, u, r, s, ao, t, R)
	a = m.M
	d = m.StepsLeft
	bL = m.G1
	if bL == ao {
		ay = u
		az = s
		aA = t
		aB = 0
		goto g
	}
	g = bK
	goto R
S:
	at = s
	au = t
	av = r
	goto U
d:
	x = int32(uint32(ap-12) >> 2)
	S = 127
	bO = base.B2i32(uint32(x) < uint32(S))
	if uint32(x) < uint32(S) {
		goto aa
	}
	aq = S
ab:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aq<<19 | 1610612736
	ar = bO
	as = x
	goto T
aa:
	aq = x
	goto ab
V:
	aw = bM
	goto W
X:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(P == 1) != 0 {
		goto ac
	}
ad:
	goto Y
ac:
	m.StepsLeft = d - 1
	Fn4460(m, g)
	a = m.M
	d = m.StepsLeft
	ax = 1
	bR = m.G1
	if bR == ax {
		ay = g
		az = at
		aA = au
		aB = ax
		goto g
	}
	goto ad
Z:
	m.G0 = v + 16
	aC = g
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	aD = 12
	aE = b + aD
	*(*int64)(unsafe.Add(a, uint32(aE))) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(c+aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b4
	aF = 16
	aG = c + aF
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b5&32 != 0 {
		goto ae
	}
	aH = aG
af:
	*(*int32)(unsafe.Add(a, uint32(b+aF))) = aH
	b7 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	T = 1
	y = aI
	z = b7
	A = base.B2i32(uint32(aI&532676608) < 12582912)
	goto r
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = b6
	goto af
s:
	if A != 0 {
		V = T
		aR = y
		goto A
	}
	aJ = 127
	aK = int32(uint32(y)>>22) & aJ
	B = aK
	C = base.B2i32(aK != aJ)
	goto t
u:
	aL = b9
	goto v
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(p == 1) != 0 {
		goto ag
	}
	aN = B
ah:
	D = aN
	goto x
ag:
	m.StepsLeft = d - 1
	cb = Fn3567(m, c)
	a = m.M
	d = m.StepsLeft
	aM = 1
	cc = m.G1
	if cc == aM {
		Z = k
		aa = B
		ab = b
		ac = C
		ad = z
		ae = A
		af = aM
		goto c
	}
	aN = cb
	goto ah
y:
	aO = 0
	if D < aO {
		U = aO
		goto h
	}
	aP = D & 16777215
	ce = *(*int32)(unsafe.Add(a, _consts[51]))
	if ce <= aP {
		U = 0
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aP<<4)+uint32(_consts[47])))
	U = cf
h:
	cg = *(*int32)(unsafe.Add(a, uint32(U+12)))
	aQ = cg
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = V + (z - k)
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ci | cj&1073741824
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aS & -1073741825
	aT = 0
	aU = base.B2i32(c&3 != aT)
	E = aU | base.B2i32(c == aT)
	W = aS
	aV = aU
	goto C
D:
	aW = 0
	if base.B2i32(E == aW)&base.B2i32(W < aW) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	F = b & 3
	X = base.B2i32(b == 0)
	goto E
F:
	if X != 0 {
		goto a
	}
	if F != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = d - 1
	Fn4466(m, c, b)
	a = m.M
	d = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		Z = E
		aa = F
		ab = b
		ac = X
		ad = z
		ae = A
		af = 2
		goto c
	}
	goto a
I:
	if E == 0 {
		goto ai
	}
aj:
	cq = m.G0
	Y = cq - 16
	m.G0 = Y
	cr = *(*int32)(unsafe.Add(a, _consts[45]))
	if cr == 0 {
		goto ak
	}
al:
	m.G0 = Y + 16
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l&131072 != 0 {
		n = l
		goto e
	}
	if b == 0 {
		n = l
		goto e
	}
	if F != 0 {
		n = l
		goto e
	}
	aX = l | 131072
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	n = aX
e:
	ct = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ct|n&262144 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n | 262144
	goto b
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cp | 4096
	goto aj
ak:
	cs = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cs
	goto al
J:
	if o == 0 {
		goto am
	}
an:
	m.G0 = L + 16
	m.StepsLeft = d
	return b
am:
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv & -262145
	goto an
}
func Fn7707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bx = Fn8586(m, bw)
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
	bR = Fn4744(m, l, H)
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
	bX = Fn4744(m, y, Z)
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
	cd = *(*int32)(unsafe.Add(a, _consts[82]))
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
	cg = Fn7938(m, 16786084, 9)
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
	*(*int32)(unsafe.Add(a, _consts[82])) = ac
	goto al
z:
	A = 1
	i = c + 28
	goto A
B:
	aL = 1
	m.StepsLeft = b - 1
	cl = Fn3476(m, g, 18725476, aL, i)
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
	Fn4005(m, 17976384, j)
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
	Fn3992(m, af, 17976384, ag)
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
	Fn7823(m, P, h, 10)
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
	Fn8600(m, D, aj, aj)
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
func Fn7796(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bP, bQ, bR, bS, bT, g, bU, bV, bW, bX, bY, bZ, b0, c, aH int32
	var aI, aJ, aK, ad, ae, b1, b2, b3, b4, b5, b6, b7, i, b8, b9, aL int32
	var aM, ca, j, k, B, r, cb, cc, af, C, l, cd, aN, aO, ag, D int32
	var ce, aP, ah, cf, aQ, cg, ch, E, ci, aR, aS, cj, ck, ai, aT, cl int32
	var aU, aV, aW, aj, cm, aX, ak, al, cn, aY, F, G, s, co, am, cp int32
	var cq, cr, cs, ct, n, cu, cv, cw, cx, cy, cz, an, H, I, J, aZ int32
	var a0, cA, cB, cC, cD, cE, cF, cG, ao, cH, cI, ap, a1, cJ, cK, cL int32
	var K, L, aq, cM, a2, a3, cN, cO, d, cP, cQ, a4, N, O, ar, cR int32
	var a5, a6, a7, cS, a8, a9, ba, bb, cT, bc, cU, cV, bd, be, bf, bg int32
	var cW, cX, cY, cZ, c0, c1, o, c2, c3, c4, bh, bi, c5, t, c6, bj int32
	var bk, P, bl, as, at, au, c7, bm, Q, c8, av, c9, da, db, dc, dd int32
	var p, de, df, dg, dh, di, dj, aw, R, S, T, bn, bo, dk, dl, dm int32
	var dn, do, dp, dq, ax, dr, ds, ay, bp, dt, du, dv, U, V, az, dw int32
	var bq, br, dx, dy, e, dz, dA, bs, W, X, aA, dB, bt, bu, bv, dC int32
	var bw, bx, by, bz, dD, bA, dE, dF, bB, bC, bD, bE, dG, dH, dI, dJ int32
	var dK, dL, q, dM, dN, dO, bF, dP, Y, dQ, bG, bH, Z, aB, aa, aC int32
	var aD, dR, dS, dT, u, dU, dV, dW, bI, bJ, ab, bK, bL, dX, dY, dZ int32
	var bM, aE, d0, bN, bO, d1, d2, ac, d3, d4, d5, aF, d6, aG, v, w int32
	var x, y, z, A, d7, d8, d9, ea, eb, ec, h, ed, ee, ef int32
	f = 0
	bP = m.G1
	if bP == 2 {
		goto l
	}
	c = l0
	aH = f
	aI = f
	aJ = f
	aK = f
	ad = f
	ae = f
m:
	b1 = m.G1
	if b1 == 2 {
		goto n
	}
	i = f
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	j = aH
	k = aI
	B = aJ
	r = aK
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	af = B
	C = ad
	l = ae
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	ag = k
	D = af
u:
	ce = m.G1
	if D != 0 {
		goto v
	}
	aP = 1
w:
	ah = 0
	cf = m.G1
	if base.B2i32(cf == ah)|base.B2i32(i == ah) != 0 {
		goto x
	}
	aQ = ah
y:
	if aQ != 0 {
		goto z
	}
	E = ag
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	aU = E
	aV = D
C:
	aW = aU
	aj = aV
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	F = aW
	G = aj
	s = C
F:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	t = j
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	P = t
	bl = F
	as = G
	at = s
	au = l
J:
	c7 = m.G1
	if c7 == 0 {
		goto K
	}
	Q = bl
L:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(i == 2) != 0 {
		goto M
	}
	Y = P
N:
	dQ = m.G1
	if dQ == 0 {
		goto O
	}
	bH = Q
P:
	Z = Y
	aB = bH
	aa = as
	aC = at
	aD = au
Q:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	u = aB
S:
	dU = m.G1
	dV = m.G1
	if dV != 0 {
		goto T
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = 127
	bJ = int32(uint32(dW)>>22) & bI
	ab = bJ
	bK = base.B2i32(bJ != bI)
U:
	if bK != 0 {
		goto V
	}
	bL = 1
W:
	if bL != 0 {
		goto X
	}
	aE = ab
Y:
	d0 = m.G1
	if d0 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bU
	aH = b0
	aI = bV
	aJ = bW
	aK = bX
	ad = bY
	ae = bZ
	goto m
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = A
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
	m.StepsLeft = b
	return 0
n:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	i = b7
	goto o
p:
	b9 = m.G0
	aL = b9 - 16
	m.G0 = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	j = ca
	k = aM
	B = aM & 8192
	r = aL
	goto q
r:
	if B != 0 {
		P = j
		bl = k
		as = B
		at = ad
		au = ae
		goto J
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = 1
	C = base.B2i32(uint32(k&532676608) < 12582912)
	l = cc
	goto s
t:
	if C != 0 {
		aW = k
		aj = af
		goto D
	}
	aN = 127
	aO = int32(uint32(k)>>22) & aN
	ag = aO
	D = base.B2i32(aO != aN)
	goto u
v:
	aP = ce
	goto w
x:
	aQ = aP
	goto y
z:
	m.StepsLeft = b - 1
	cg = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		v = j
		w = ag
		x = D
		y = C
		z = l
		A = 0
		goto a
	}
	E = cg
	goto A
B:
	aR = 0
	if E < aR {
		ai = aR
		goto d
	}
	aS = E & 16777215
	cj = *(*int32)(unsafe.Add(a, _consts[51]))
	if cj <= aS {
		ai = 0
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aS<<4)+uint32(_consts[47])))
	ai = ck
d:
	aT = ai + 12
	cl = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = aT
	aV = cl
	goto C
E:
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aX
	ak = aj + l + 16
	al = 24
	cn = base.B2i32(uint32(al) < uint32(ak))
	if uint32(al) < uint32(ak) {
		goto aa
	}
	aY = al
ab:
	F = aY
	G = cn
	s = aX
	goto F
aa:
	aY = ak
	goto ab
G:
	am = 0
	cp = m.G1
	if cp == 2 {
		goto ac
	}
	an = s
	H = j
	I = 5
	J = F
	aZ = am
	a0 = am
ad:
	cA = m.G1
	if cA == 2 {
		goto ae
	}
	ao = am
af:
	cH = m.G1
	if cH == 0 {
		goto ag
	}
	K = an
	L = aZ
	aq = a0
ah:
	cM = m.G1
	a2 = 0
	if base.B2i32(cM == a2)|base.B2i32(ao == a2) != 0 {
		goto ai
	}
	d = K
aj:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if d&3 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N&31 != 26 {
		goto b
	}
	if N&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N & -131078
	a6 = N
	a7 = a4
al:
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	a8 = a6
	a9 = a7
	ba = base.B2i32(cS&64 == 0)
am:
	if ba != 0 {
		goto an
	}
	bb = 1
ao:
	if bb != 0 {
		goto ap
	}
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bi = 1
	c5 = m.G1
	if c5 == bi {
		v = j
		w = F
		x = G
		y = s
		z = l
		A = bi
		goto a
	}
	t = bh
	goto H
ac:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 24
	ct = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	an = cu
	H = cz
	I = cv
	J = cw
	aZ = cx
	a0 = cy
	goto ad
f:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bg
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aq
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	bh = 0
	goto e
ae:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ao = cG
	goto af
ag:
	cI = m.G0
	ap = cI - 16
	m.G0 = ap
	a1 = 12
	cJ = *(*int32)(unsafe.Add(a, uint32(an+28)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+a1)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+328)))
	K = cL
	L = ap
	aq = ap + a1
	goto ah
ai:
	a3 = 1
	m.StepsLeft = b - 1
	cN = Fn4459(m, K, H, I, a3, J, aq)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == a3 {
		bd = K
		be = I
		bf = J
		bg = 0
		goto f
	}
	d = cN
	goto aj
ak:
	a8 = I
	a9 = J
	ba = H
	goto am
b:
	O = int32(uint32(a4-12) >> 2)
	ar = 127
	cR = base.B2i32(uint32(O) < uint32(ar))
	if uint32(O) < uint32(ar) {
		goto as
	}
	a5 = ar
at:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a5<<19 | 1610612736
	a6 = cR
	a7 = O
	goto al
as:
	a5 = O
	goto at
an:
	bb = cP
	goto ao
ap:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ao == 1) != 0 {
		goto au
	}
av:
	goto aq
au:
	m.StepsLeft = b - 1
	Fn4460(m, d)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cU = m.G1
	if cU == bc {
		bd = d
		be = a8
		bf = a9
		bg = bc
		goto f
	}
	goto av
ar:
	m.G0 = L + 16
	bh = d
	goto e
I:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(t+16))) = uint8(bj)
	bk = t + 12
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	Z = t
	aB = bk
	aa = G
	aC = s
	aD = l
	goto Q
K:
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bm
	Q = bm
	goto L
M:
	av = 0
	c9 = m.G1
	if c9 == 2 {
		goto aw
	}
	aw = Q
	R = P
	S = 8197
	T = 24
	bn = av
	bo = av
ax:
	dk = m.G1
	if dk == 2 {
		goto ay
	}
	ax = av
az:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
	U = aw
	V = bn
	az = bo
aB:
	dw = m.G1
	bq = 0
	if base.B2i32(dw == bq)|base.B2i32(ax == bq) != 0 {
		goto aC
	}
	e = U
aD:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto aE
	}
	bs = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if e&3 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W&31 != 26 {
		goto c
	}
	if W&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W & -131078
	bu = W
	bv = bs
aF:
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	bw = bu
	bx = bv
	by = base.B2i32(dC&64 == 0)
aG:
	if by != 0 {
		goto aH
	}
	bz = 1
aI:
	if bz != 0 {
		goto aJ
	}
aK:
	dF = m.G1
	if dF == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dP = m.G1
	if dP == 1 {
		v = P
		w = Q
		x = as
		y = at
		z = au
		A = 2
		goto a
	}
	Y = bF
	goto N
aw:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 24
	dd = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	df = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(p)+16))
	di = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aw = de
	R = dj
	S = df
	T = dg
	bn = dh
	bo = di
	goto ax
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bE
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = az
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 24
	bF = 0
	goto g
ay:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ax = dq
	goto az
aA:
	ds = m.G0
	ay = ds - 16
	m.G0 = ay
	bp = 12
	dt = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+bp)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+328)))
	U = dv
	V = ay
	az = ay + bp
	goto aB
aC:
	br = 1
	m.StepsLeft = b - 1
	dx = Fn4459(m, U, R, S, br, T, az)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == br {
		bB = U
		bC = S
		bD = T
		bE = 0
		goto h
	}
	e = dx
	goto aD
aE:
	bw = S
	bx = T
	by = R
	goto aG
c:
	X = int32(uint32(bs-12) >> 2)
	aA = 127
	dB = base.B2i32(uint32(X) < uint32(aA))
	if uint32(X) < uint32(aA) {
		goto aM
	}
	bt = aA
aN:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bt<<19 | 1610612736
	bu = dB
	bv = X
	goto aF
aM:
	bt = X
	goto aN
aH:
	bz = dz
	goto aI
aJ:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(ax == 1) != 0 {
		goto aO
	}
aP:
	goto aK
aO:
	m.StepsLeft = b - 1
	Fn4460(m, e)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dE = m.G1
	if dE == bA {
		bB = e
		bC = bw
		bD = bx
		bE = bA
		goto h
	}
	goto aP
aL:
	m.G0 = V + 16
	bF = e
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(Y+20))) = 0
	bG = Y + 12
	*(*int64)(unsafe.Add(a, uint32(bG))) = 0
	bH = bG
	goto P
R:
	m.StepsLeft = b - 1
	dS = Fn7529(m, Z, c)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		v = Z
		w = aB
		x = aa
		y = aC
		z = aD
		A = 3
		goto a
	}
	u = dS
	goto S
T:
	ab = Z
	bK = aa
	goto U
V:
	bL = dU
	goto W
X:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(i == 4) != 0 {
		goto aQ
	}
	bM = ab
aR:
	aE = bM
	goto Y
aQ:
	m.StepsLeft = b - 1
	dY = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		v = ab
		w = u
		x = aa
		y = aC
		z = aD
		A = 4
		goto a
	}
	bM = dY
	goto aR
Z:
	bN = 0
	if aE < bN {
		ac = bN
		goto i
	}
	bO = aE & 16777215
	d1 = *(*int32)(unsafe.Add(a, _consts[51]))
	if d1 <= bO {
		ac = 0
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bO<<4)+uint32(_consts[47])))
	ac = d2
i:
	d3 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if d3 != 1 {
		goto j
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+71))))
	if d4&1 != 0 {
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(u)))
	aF = d5 & -3145729
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch int32(uint32(d6)>>20)&3 - 1 {
	case 0:
		goto aS
	case 1, 2:
		goto aT
	default:
		aG = aF
	}
k:
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
j:
	m.G0 = r + 16
	m.StepsLeft = b
	return u
aT:
	aG = aF | 2097152
	goto k
aS:
	aG = aF | 1048576
	goto k
}
func Fn7849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aO, aP, aQ, aR, aS, f, aT, aU, aV, aW, aX, aY, aZ, a0, c int32
	var e, ai, B, aj, p, k, l, a1, a2, a3, a4, a5, a6, a7, n, a8 int32
	var a9, P, C, q, ba, ak, D, al, Q, R, S, T, bb, am, bc, bd int32
	var E, be, bf, an, d, r, ao, bg, F, bh, ap, aq, G, H, bi, ar int32
	var bj, bk, as, bl, at, I, bm, au, av, aw, bn, bo, U, bp, bq, br int32
	var ax, J, K, L, bs, bt, bu, V, bv, bw, ay, az, aA, N, W, bx int32
	var g, X, by, bz, j, bA, bB, bC, Y, bD, o, aB, aC, bE, bF, Z int32
	var aD, bG, bH, aE, aF, aG, aa, ab, aH, bI, bJ, aI, ac, aJ, ad, ae int32
	var O, af, ag, ah, aK, bK, bL, bM, aL, aM, bN, aN, s, bO, t, u int32
	var v, w, x, y, z, A, bP, bQ, bR, bS, bT, bU, h, bV, bW, bX int32
	i = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	c = l0
	e = l1
	ai = i
	B = i
	aj = i
	p = i
	k = i
	l = i
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	n = i
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	C = ai
	q = aj
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	S = C
	T = B
l:
	bb = m.G1
	am = 0
	if base.B2i32(bb == am)|base.B2i32(n == am) != 0 {
		goto m
	}
	E = e
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	an = S
p:
	d = E
	r = an
	ao = T
q:
	bg = m.G1
	if bg != 0 {
		goto r
	}
	F = r & 3145728
s:
	bh = m.G1
	if bh == 0 {
		goto t
	}
	G = r
	H = F
u:
	bi = m.G1
	if G != 0 {
		goto v
	}
	ar = 1
w:
	if ar != 0 {
		goto x
	}
	I = H
y:
	bm = m.G1
	if bm == 0 {
		goto z
	}
	J = G
	K = I
	L = p
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
	V = K
C:
	bv = m.G1
	if bv == 0 {
		goto D
	}
	az = J
E:
	aA = az
	N = V
	W = L
F:
	bx = m.G1
	if bx == 0 {
		goto G
	}
	g = d
	X = aA
H:
	by = m.G1
	if by == 0 {
		goto I
	}
	j = X
J:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 3) != 0 {
		goto K
	}
	Y = l
L:
	bD = m.G1
	if bD == 0 {
		goto M
	}
	ae = c
	O = j
	af = N
	ag = W
	ah = k
N:
	aK = 0
	bK = m.G1
	if base.B2i32(bK == aK)|base.B2i32(n == 4) != 0 {
		goto O
	}
	aL = ae
P:
	if aL == O {
		goto Q
	}
	aM = aK
R:
	bN = m.G1
	if bN != 0 {
		goto S
	}
	aN = aM
T:
	s = aN
b:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 32
	aS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aT
	e = a0
	ai = aU
	B = aV
	aj = aW
	p = aX
	k = aY
	l = aZ
	goto f
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = A
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = z
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 32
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
	n = a7
	goto h
i:
	a9 = m.G0
	P = a9 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = e
	C = base.B2i32(e == 0)
	q = P
	goto j
k:
	if C != 0 {
		Q = C
		R = B
		goto c
	}
	ak = e & 3
	if ak != 0 {
		Q = ak
		R = B
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	al = base.B2i32(D&31 == 5)
	if D&31 == 5 {
		d = e
		r = D
		ao = al
		goto q
	}
	Q = D
	R = al
c:
	S = Q
	T = R
	goto l
m:
	m.StepsLeft = b - 1
	bc = Fn6093(m, e, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		t = c
		u = e
		v = S
		w = T
		x = p
		y = k
		z = l
		A = 0
		goto a
	}
	E = bc
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	an = bf
	goto p
r:
	F = ao
	goto s
t:
	if F != 0 {
		aA = r
		N = F
		W = p
		goto F
	}
	ap = 127
	aq = int32(uint32(r)>>22) & ap
	G = base.B2i32(aq != ap)
	H = aq
	goto u
v:
	ar = bi
	goto w
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(n == 1) != 0 {
		goto V
	}
	at = H
W:
	I = at
	goto y
V:
	m.StepsLeft = b - 1
	bk = Fn3567(m, d)
	a = m.M
	b = m.StepsLeft
	as = 1
	bl = m.G1
	if bl == as {
		t = c
		u = d
		v = G
		w = H
		x = p
		y = k
		z = l
		A = as
		goto a
	}
	at = bk
	goto W
z:
	au = d + 16
	av = 0
	if I < av {
		U = av
		goto d
	}
	aw = I & 16777215
	bn = *(*int32)(unsafe.Add(a, _consts[51]))
	if bn <= aw {
		U = 0
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aw<<4)+uint32(_consts[47])))
	U = bo
d:
	bp = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bq&32 != 0 {
		goto X
	}
	ax = au
Y:
	J = ax
	K = U
	L = bp
	goto A
X:
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = br
	goto Y
B:
	m.StepsLeft = b - 1
	bt = Fn7539(m, J, L, K)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		t = c
		u = d
		v = J
		w = K
		x = L
		y = k
		z = l
		A = 2
		goto a
	}
	V = bt
	goto C
D:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = V | bw&-3145729
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	az = ay
	goto E
G:
	g = 0
	X = base.B2i32(N == 3145728)
	goto H
I:
	if X != 0 {
		s = g
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	j = bz
	goto J
K:
	m.StepsLeft = b - 1
	bB = Fn3601(m, c, j)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		t = c
		u = g
		v = j
		w = N
		x = W
		y = k
		z = l
		A = 3
		goto a
	}
	Y = bB
	goto L
M:
	o = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if o <= 0 {
		s = g
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB < o {
		s = g
		goto b
	}
	aC = c + 16
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bE&32 != 0 {
		goto Z
	}
	Z = aC
aa:
	aD = j + 16
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bG&32 != 0 {
		goto ab
	}
	aE = aD
ac:
	aF = aB + Z
	aG = aF - o
	if o != 0 {
		goto ad
	}
ae:
	ad = 0
af:
	if ad != 0 {
		s = g
		goto b
	}
	ae = ad
	O = aG
	af = o
	ag = aF
	ah = Z
	goto N
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	Z = bF
	goto aa
ab:
	bH = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bH
	goto ac
ad:
	aa = aG
	ab = aE
	aH = o
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aI = bI - bJ
	if aI != 0 {
		ad = aI
		goto af
	}
	ac = 1
	aJ = aH - ac
	if aJ != 0 {
		aa = aa + ac
		ab = ab + ac
		aH = aJ
		goto ag
	}
	goto ae
O:
	m.StepsLeft = b - 1
	bL = Fn7108(m, Y, ah, O, ag)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		t = ae
		u = g
		v = O
		w = af
		x = ag
		y = ah
		z = Y
		A = 4
		goto a
	}
	aL = bL
	goto P
Q:
	aM = af
	goto R
S:
	aN = g
	goto T
U:
	m.G0 = q + 16
	m.StepsLeft = b
	return s
}
func Fn8028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bC, bD, bE, bF, bG, r, bH, bI, bJ, bK, bL, c, B, d, aC int32
	var aD, bM, bN, bO, bP, bQ, bR, bS, e, bT, bU, aE, s, t, bV, aF int32
	var ab, bW, aG, aH, bX, bY, bZ, b0, b1, ac, b2, b3, b4, G, ad, aI int32
	var b5, b6, b7, b8, b9, ca, cb, aJ, cc, cd, aK, x, ce, aL, aM, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, ae, cp, cq, cr, cs, ct, cu int32
	var aN, cv, y, cw, H, cx, cy, cz, cA, cB, af, cC, cD, cE, I, aO int32
	var aP, cF, cG, cH, cI, cJ, cK, cL, aQ, cM, cN, J, ag, K, cO, aR int32
	var aS, cP, cQ, cR, cS, cT, cU, cV, cW, cX, ah, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, z, c6, aT, aU, aV, c7, aW, ai, f, c8, c9, da, aj int32
	var aX, db, dc, ak, dd, aY, al, de, aZ, df, dg, A, dh, a0, a1, di int32
	var dj, dk, L, N, dl, O, dm, dn, do, dp, dq, P, dr, ds, dt, du int32
	var Q, a2, a3, am, dv, dw, dx, dy, dz, dA, dB, an, dC, dD, a4, dE int32
	var R, C, dF, a5, ao, dG, dH, S, dI, ap, dJ, dK, T, dL, aq, dM int32
	var dN, a6, a7, dO, a8, a9, ba, dP, dQ, dR, dS, dT, dU, U, dV, dW int32
	var dX, bb, dY, bc, D, E, dZ, d0, V, d1, d2, d3, d4, d5, ar, d6 int32
	var d7, d8, W, bd, be, d9, ea, eb, ec, ed, ee, ef, bf, eg, eh, X int32
	var as, Y, ei, bg, bh, ej, ek, el, em, en, eo, ep, eq, er, at, es int32
	var et, eu, ev, ew, bi, bj, au, ex, bk, ey, ez, eA, eB, eC, av, eD int32
	var bl, eE, eF, eG, eH, eI, eJ, eK, bm, eL, bn, eM, Z, eN, bo, bp int32
	var eO, eP, g, eQ, bq, br, bs, eR, bt, eS, eT, eU, eV, eW, eX, eY int32
	var aw, eZ, e0, e1, ax, e2, bu, ay, e3, i, j, k, l, n, e4, e5 int32
	var e6, e7, e8, e9, u, fa, fb, fc int32
	var bv, fd, fe, F, h, ff, fg, bw, bx, v, fh, by, bz, az, aA, aB int64
	var fi, fj, w, bA, bB, o, p, q int64
	_, _ = cP, ej
	aa = 0
	bv = 0
	bC = m.G1
	if bC == 2 {
		goto j
	}
	c = l0
	B = l1
	d = l2
	aC = aa
	aD = aa
	F = bv
	h = bv
k:
	bM = m.G1
	if bM == 2 {
		goto l
	}
	e = aa
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	s = aC
	t = aD
o:
	bV = m.G1
	if t != 0 {
		goto p
	}
	aF = 1
q:
	ab = 0
	bW = m.G1
	if base.B2i32(bW == ab)|base.B2i32(e == ab) != 0 {
		goto r
	}
	aG = ab
s:
	if aG != 0 {
		goto t
	}
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	y = B
w:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	v = F
y:
	c2 = m.G1
	if c2 == 0 {
		goto z
	}
A:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	z = d
C:
	c6 = m.G1
	if c6 == 0 {
		goto D
	}
	ai = y
	f = t
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	al = ai
G:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	A = al
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	N = c
K:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	bc = N
M:
	D = bc
	E = A
b:
	dZ = m.G1
	if dZ|z == 0 {
		ay = 2
		goto d
	}
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
	az = h
O:
	ew = m.G1
	if ew == 0 {
		goto P
	}
	au = D
	aB = v
Q:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
	bu = au
S:
	ay = bu
d:
	e3 = m.G1
	if e3 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 36
	bG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fd = *(*int64)(unsafe.Add(a, uint32(r)+20))
	fe = *(*int64)(unsafe.Add(a, uint32(r)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bH
	B = bL
	d = bI
	aC = bJ
	aD = bK
	F = fd
	h = fe
	goto k
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = n
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = q
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 36
	m.StepsLeft = b
	return 0
l:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	e = bS
	goto m
n:
	bU = m.G0
	aE = bU - 16
	m.G0 = aE
	s = aE
	t = base.B2i32(d == 2)
	goto o
p:
	aF = bV
	goto q
r:
	aG = aF
	goto s
t:
	aH = 0
	bX = m.G1
	if bX == 2 {
		goto U
	}
	G = s
	ad = d
	aI = aH
V:
	b5 = m.G1
	if b5 == 2 {
		goto W
	}
	aJ = aH
X:
	cc = m.G1
	if cc == 0 {
		goto Y
	}
	x = aI
Z:
	ce = m.G1
	aL = 0
	if base.B2i32(ce == aL)|base.B2i32(aJ == aL) != 0 {
		goto aa
	}
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
e:
	cs = m.G1
	if cs == 1 {
		i = c
		j = B
		k = d
		l = t
		p = F
		q = h
		n = 0
		goto a
	}
	goto u
U:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	G = b2
	ad = b3
	aI = b4
	goto V
ad:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = x
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto e
W:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aJ = cb
	goto X
Y:
	cd = m.G0
	aK = cd - 16
	m.G0 = aK
	x = aK
	goto Z
aa:
	aM = 1
	m.StepsLeft = b - 1
	Fn8227(m, x, ad, aM)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == aM {
		goto ad
	}
	goto ab
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(G))) = ff
	ci = base.I32_div_s(ch, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_s(ci)
	m.G0 = x + 16
	goto e
v:
	m.StepsLeft = b - 1
	cu = Fn8029(m, c, B)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cv = m.G1
	if cv == aN {
		i = c
		j = B
		k = d
		l = t
		p = F
		q = h
		n = aN
		goto a
	}
	y = cu
	goto w
x:
	H = 0
	cx = m.G1
	if cx == 2 {
		goto ae
	}
	I = H
	aO = H
	aP = H
af:
	cF = m.G1
	if cF == 2 {
		goto ag
	}
	aQ = H
ah:
	cM = m.G1
	if cM == 0 {
		goto ai
	}
	ag = aO
	K = aP
aj:
	cO = m.G1
	aR = 0
	if base.B2i32(cO == aR)|base.B2i32(aQ == aR) != 0 {
		goto ak
	}
al:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c1 = m.G1
	if c1 == 1 {
		i = c
		j = y
		k = d
		l = t
		p = F
		q = h
		n = 2
		goto a
	}
	v = bx
	goto y
ae:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(af)+8))
	I = cC
	aO = cE
	aP = cD
	goto af
an:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aS
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = I
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	bx = 0
	goto f
ag:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aQ = cL
	goto ah
ai:
	cN = m.G0
	J = cN - 16
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	ag = J + 8
	K = J
	goto aj
ak:
	aS = 0
	m.StepsLeft = b - 1
	cP = Fn9709(m, aS, 1000000000, ag)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto an
	}
	goto al
am:
	fg = *(*int64)(unsafe.Add(a, uint32(K)+8))
	bw = base.I64_div_u_s(fg, int64(1000000000))
	if I != 0 {
		goto ao
	}
ap:
	m.G0 = K + 16
	bx = bw
	goto f
ao:
	*(*int64)(unsafe.Add(a, uint32(I))) = bw
	goto ap
z:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	goto A
B:
	m.StepsLeft = b - 1
	c4 = Fn4148(m, c, 4404, s, 4405, y)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = c
		j = y
		k = d
		l = t
		p = v
		q = h
		n = 3
		goto a
	}
	z = c4
	goto C
D:
	aT = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+180)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV&8192 != 0 {
		goto aq
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = c7
ar:
	ai = aW
	f = aT
	goto E
aq:
	aW = int32(uint32(aV)>>15) & 127
	goto ar
F:
	if ai == 0 {
		goto as
	}
	aX = f + 160
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	dc = db & 127
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(dc)
	ak = c + 16
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd | 2
	aY = ak
at:
	al = aY
	goto G
as:
	c9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	da = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aj = c9 & (da ^ -1)
	if aj != 0 {
		aY = aj
		goto at
	}
	D = c
	E = aj
	goto b
H:
	aZ = 1
	m.StepsLeft = b - 1
	df = Fn8012(m, f, aZ)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == aZ {
		i = c
		j = al
		k = z
		l = f
		p = v
		q = h
		n = 4
		goto a
	}
	A = df
	goto I
J:
	if A == 0 {
		goto au
	}
av:
	dj = *(*int32)(unsafe.Add(a, uint32(f+248)))
	if dj != 0 {
		goto aw
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f+244)))
	L = dk
ax:
	if L == 2 {
		D = L
		E = A
		goto b
	}
	N = L
	goto K
au:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	di = base.B2i32(a0&(a1^-1)&10 == 0)
	if a0&(a1^-1)&10 == 0 {
		D = di
		E = A
		goto b
	}
	goto av
aw:
	L = 2
	goto ax
L:
	O = 0
	dm = m.G1
	if dm == 2 {
		goto ay
	}
	Q = N
	a2 = O
	a3 = O
	am = O
az:
	dv = m.G1
	if dv == 2 {
		goto aA
	}
	an = O
aB:
	dC = m.G1
	if dC == 0 {
		goto aC
	}
	R = a2
	C = a3
aD:
	dF = m.G1
	a5 = 0
	if base.B2i32(dF == a5)|base.B2i32(an == a5) != 0 {
		goto aE
	}
	S = R
aF:
	dI = m.G1
	if dI != 0 {
		goto aG
	}
	ap = base.B2i32(S != 10)
aH:
	dJ = m.G1
	if dJ == 0 {
		goto aI
	}
	T = S
aJ:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(an == 1) != 0 {
		goto aK
	}
	a6 = T
aL:
	a7 = a6
aM:
	dO = m.G1
	if dO == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dY = m.G1
	if dY == 1 {
		i = N
		j = A
		k = z
		l = f
		p = v
		q = h
		n = 5
		goto a
	}
	bc = bb
	goto M
ay:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(P)))
	ds = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	du = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = dr
	a2 = du
	a3 = ds
	am = dt
	goto az
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ba
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a9
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bb = 0
	goto g
aA:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	an = dB
	goto aB
aC:
	dD = m.G0
	a4 = dD - 16
	m.G0 = a4
	dE = *(*int32)(unsafe.Add(a, _consts[83]))
	R = dE
	C = a4
	goto aD
aE:
	ao = 0
	m.StepsLeft = b - 1
	dG = Fn8761(m, Q, R, ao, ao)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		a8 = R
		a9 = am
		ba = ao
		goto h
	}
	S = dG
	goto aF
aG:
	ap = am
	goto aH
aI:
	if ap != 0 {
		a7 = S
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	dK = *(*int32)(unsafe.Add(a, _consts[84]))
	T = dK
	goto aJ
aK:
	aq = 1
	m.StepsLeft = b - 1
	dM = Fn8624(m, Q, T, aq, C)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == aq {
		a8 = T
		a9 = ap
		ba = aq
		goto h
	}
	a6 = dM
	goto aL
aN:
	m.G0 = C + 16
	bb = a7
	goto g
N:
	V = 0
	d1 = m.G1
	if d1 == 2 {
		goto aO
	}
	W = V
	bd = V
	be = V
aP:
	d9 = m.G1
	if d9 == 2 {
		goto aQ
	}
	bf = V
aR:
	eg = m.G1
	if eg == 0 {
		goto aS
	}
	as = bd
	Y = be
aT:
	ei = m.G1
	bg = 0
	if base.B2i32(ei == bg)|base.B2i32(bf == bg) != 0 {
		goto aU
	}
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ev = m.G1
	if ev == 1 {
		i = D
		j = E
		k = z
		l = f
		p = v
		q = h
		n = 6
		goto a
	}
	az = bz
	goto O
aO:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 12
	d5 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	W = d6
	bd = d8
	be = d7
	goto aP
aX:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bh
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(at))) = W
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 12
	bz = 0
	goto i
aQ:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bf = ef
	goto aR
aS:
	eh = m.G0
	X = eh - 16
	m.G0 = X
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	as = X + 8
	Y = X
	goto aT
aU:
	bh = 0
	m.StepsLeft = b - 1
	ej = Fn9709(m, bh, 1000000000, as)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aX
	}
	goto aV
aW:
	fh = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	by = base.I64_div_u_s(fh, int64(1000000000))
	if W != 0 {
		goto aY
	}
aZ:
	m.G0 = Y + 16
	bz = by
	goto i
aY:
	*(*int64)(unsafe.Add(a, uint32(W))) = by
	goto aZ
P:
	aA = az - v
	bi = base.B2i32(2147483647 < uint64(aA+1073741824))
	if bi != 0 {
		au = bi
		aB = aA
		goto Q
	}
	bj = 1
	ay = base.I32_wrap_i64(aA)<<(uint(bj)%32) | bj
	goto d
R:
	bk = 0
	ey = m.G1
	if ey == 2 {
		goto a0
	}
	w = aB
	bl = bk
	bA = 0
a1:
	eE = m.G1
	if eE == 2 {
		goto a2
	}
	bm = bk
a3:
	eL = m.G1
	if eL == 0 {
		goto a4
	}
	Z = bl
	o = bA
a5:
	eN = m.G1
	bo = 0
	if base.B2i32(eN == bo)|base.B2i32(bm == bo) != 0 {
		goto a6
	}
	g = Z
a7:
	eQ = m.G1
	if eQ == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e2 = m.G1
	if e2 == 1 {
		i = au
		j = E
		k = z
		l = f
		p = aB
		q = az
		n = 7
		goto a
	}
	bu = ax
	goto S
a0:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 20
	eC = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eC)))
	fi = *(*int64)(unsafe.Add(a, uint32(av)))
	fj = *(*int64)(unsafe.Add(a, uint32(av)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	w = fi
	bl = eD
	bA = fj
	goto a1
a9:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = w
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(aw)+12)) = o
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 20
	ax = 0
	goto c
a2:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bm = eK
	goto a3
a4:
	if !(uint64(w+1073741824) <= 2147483647) {
		bB = w >> 63
		eM = *(*int32)(unsafe.Add(a, _consts[16]))
		Z = eM
		o = bB ^ w - bB
		goto a5
	}
	bn = 1
	ax = base.I32_wrap_i64(w)<<(uint(bn)%32) | bn
	goto c
a6:
	bp = 1
	m.StepsLeft = b - 1
	eO = Fn3251(m, Z, 2, bp)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == bp {
		goto a9
	}
	g = eO
	goto a7
a8:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if bq&16384 != 0 {
		goto ba
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(eR))) = o
	if 4294967296 <= uint64(o) {
		goto bb
	}
	bt = base.B2i32(base.I32_wrap_i64(o) != 0)
bc:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bt
bd:
	if w < 0 {
		goto be
	}
bf:
	ax = g
	goto c
ba:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = o
	if base.I32_wrap_i64(o) != 0 {
		goto bg
	}
	br = 0
bh:
	if 4294967296 <= uint64(o) {
		goto bi
	}
	bs = br
bj:
	*(*int32)(unsafe.Add(a, uint32(g))) = bq&-16744449 | bs
	goto bd
bg:
	br = 32768
	goto bh
bi:
	bs = 65536
	goto bj
bb:
	bt = 2
	goto bc
be:
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eS & -8193
	goto bf
T:
	m.G0 = s + 16
	m.StepsLeft = b
	return ay
}
func Fn8292(m *base.Module, l0 int32, l1 int32) int32 {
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
	bj = Fn8293(m, c, d)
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
	bn = Fn8216(m, c)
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
	br = *(*int32)(unsafe.Add(a, _consts[85]))
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	L = bs
	n = br
	q = v + 12
	goto C
i:
	switch d {
	case 0:
		z = 18723972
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
	az = 18725468
ab:
	z = az
	goto d
Z:
	z = 18723968
	goto d
Y:
	z = 18723964
	goto d
aa:
	az = 18723900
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
	bM = Fn8636(m, N, Y, Z, aa, ab, aC)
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
	b2 = Fn8293(m, r, d)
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
	Fn3992(m, ag, 16995466, ah)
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
	cC = Fn8214(m, d)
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
	cG = Fn8218(m, C)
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
	cZ = Fn8225(m, R)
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
	Fn7563(m, f)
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
	c7 = Fn8213(m, f)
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
	Fn4466(m, f, g)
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
	Fn4102(m, f)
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
	du = Fn8231(m, aq)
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
func Fn8531(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, a9, ba, bb, bc, bd, j, be, bf, bg, bh, bi, bj, bk, y, h int32
	var au, ab, av, ac, w, bl, bm, bn, bo, bp, bq, br, i, bs, bt, aw int32
	var bu, z, e, bv, ax, bw, ay, bx, by, ad, bz, A, bA, az, bB, aA int32
	var B, ae, bC, af, bD, bE, F, bF, G, bG, aB, ag, ah, H, aC, aD int32
	var aE, aF, g, f, ai, aG, c, aH, bH, bI, bJ, d, x, bK, k, aj int32
	var I, l, bL, aI, bM, bN, bO, bP, J, bQ, K, bR, C, bS, bT, bU int32
	var bV, bW, L, bX, bY, bZ, b0, N, aJ, aK, aL, b1, b2, b3, b4, b5 int32
	var b6, b7, aM, b8, b9, ak, aN, aO, aP, aQ, aR, ca, O, cb, aS, P int32
	var aT, Q, cc, aU, cd, aV, aW, aX, aY, aZ, ce, al, am, cf, a0, cg int32
	var ch, ci, cj, ck, cl, cm, cn, R, co, cp, cq, cr, a1, cs, S, ct int32
	var a2, cu, cv, cw, T, cx, cy, an, cz, a3, cA, U, cB, cC, cD, cE int32
	var a4, D, ao, cF, a5, a6, a7, ap, aq, ar, as, V, at, cG, E, W int32
	var X, Y, Z, aa, cH, cI, cJ, n, o, p, q, r, s, t, cK, cL int32
	var cM, cN, cO, cP, u, cQ, cR, cS int32
	var a8 int64
	v = 0
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	y = l0
	h = l1
	au = v
	ab = v
	av = v
	ac = v
	w = v
i:
	bl = m.G1
	if bl == 2 {
		goto j
	}
	i = v
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	z = au
	e = av
m:
	bv = m.G1
	if z != 0 {
		goto n
	}
	ax = 1
o:
	if ax != 0 {
		goto p
	}
	A = z
q:
	bA = m.G1
	if bA == 0 {
		goto r
	}
	B = ab
	ae = ac
s:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	F = ae
u:
	bF = m.G1
	if bF != 0 {
		goto v
	}
	G = base.B2i32(F&-3 == 0)
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	aD = G
	aE = A
	aF = B
	g = F
	f = w
y:
	ai = aD
	aG = h
	c = aE
	aH = aF
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto A
	}
	d = aG
	x = aH
B:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	I = ai
	l = x
D:
	bL = m.G1
	if l != 0 {
		goto E
	}
	aI = 1
F:
	if aI != 0 {
		goto G
	}
H:
	bO = m.G1
	if bO == 0 {
		goto I
	}
	J = I
J:
	bQ = m.G1
	if bQ == 0 {
		goto K
	}
	K = J
L:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 3) != 0 {
		goto M
	}
N:
	a1 = K
O:
	cs = m.G1
	if cs != 0 {
		goto P
	}
	S = e + 16
Q:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	U = S
U:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
W:
	cD = m.G1
	if cD == 0 {
		goto X
	}
	a4 = U
Y:
	D = a4
	ao = l
Z:
	cF = m.G1
	if cF == 0 {
		goto aa
	}
	a6 = d
	a7 = c
ab:
	ap = D
	aq = a6
	ar = a7
	as = ao
	V = g
	at = f
c:
	cG = m.G1
	if cG == 0 {
		goto ac
	}
	E = ap
	W = aq
	X = ar
	Y = as
	Z = V
	aa = at
b:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 6) != 0 {
		goto ad
	}
ae:
	cJ = m.G1
	if cJ == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 28
	bd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = be
	h = bk
	au = bf
	ab = bg
	av = bh
	ac = bi
	w = bj
	goto i
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = t
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 28
	m.StepsLeft = b
	return 0
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	i = br
	goto k
l:
	bt = m.G0
	aw = bt - 32
	m.G0 = aw
	bu = *(*int32)(unsafe.Add(a, _consts[86]))
	z = bu
	e = aw
	goto m
n:
	ax = bv
	goto o
p:
	bw = m.G1
	ay = 0
	if base.B2i32(bw == ay)|base.B2i32(i == ay) != 0 {
		goto ag
	}
	ad = z
ah:
	bz = m.G1
	if bz == 0 {
		goto ai
	}
aj:
	A = ad
	goto q
ag:
	m.StepsLeft = b - 1
	bx = Fn7938(m, 16874210, 7)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		n = y
		o = h
		p = z
		q = ab
		r = ac
		s = w
		t = 0
		goto a
	}
	ad = bx
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[86])) = ad
	goto aj
r:
	az = h + 20
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	B = az
	ae = aA
	goto s
t:
	af = 1
	m.StepsLeft = b - 1
	bD = Fn8624(m, y, A, af, e)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == af {
		n = y
		o = h
		p = A
		q = B
		r = ae
		s = w
		t = af
		goto a
	}
	F = bD
	goto u
v:
	G = y
	goto w
x:
	if G != 0 {
		ap = G
		aq = h
		ar = A
		as = B
		V = F
		at = w
		goto c
	}
	aB = 6
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	ah = ag + 16
	H = *(*int32)(unsafe.Add(a, uint32(ah)))
	aC = base.B2i32(H == ah)
	if H == ah {
		ap = ag
		aq = h
		ar = H
		as = aC
		V = aB
		at = w
		goto c
	}
	aD = ag
	aE = H
	aF = aC
	g = aB
	f = h + 20
	goto y
A:
	bI = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	d = bJ
	x = base.B2i32(bI == 10)
	goto B
C:
	if x != 0 {
		D = ai
		ao = x
		goto Z
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if k == 0 {
		E = k
		W = d
		X = c
		Y = x
		Z = g
		aa = f
		goto b
	}
	if k&3 != 0 {
		E = k
		W = d
		X = c
		Y = x
		Z = g
		aa = f
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if aj&2048 != 0 {
		E = k
		W = d
		X = c
		Y = aj
		Z = g
		aa = f
		goto b
	}
	I = k
	l = base.B2i32(aj&16415 != 16389)
	goto D
E:
	aI = bL
	goto F
G:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 2) != 0 {
		goto ak
	}
al:
	goto H
ak:
	m.StepsLeft = b - 1
	Fn7563(m, I)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		n = I
		o = d
		p = c
		q = l
		r = g
		s = f
		t = 2
		goto a
	}
	goto al
I:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a8
	bP = *(*int32)(unsafe.Add(a, _consts[45]))
	J = bP
	goto J
K:
	if J != 0 {
		a1 = J
		goto O
	}
	K = e + 12
	goto L
M:
	C = 0
	bS = m.G1
	if bS == 2 {
		goto am
	}
	N = K
	aJ = C
	aK = C
	aL = C
an:
	b1 = m.G1
	if b1 == 2 {
		goto ao
	}
	aM = C
ap:
	b8 = m.G1
	if b8 == 0 {
		goto aq
	}
	aS = C
	P = aJ
	aT = aK
	Q = aL
ar:
	cc = m.G1
	if cc == 0 {
		goto as
	}
	am = aT
at:
	cf = m.G1
	a0 = 0
	if base.B2i32(cf == a0)|base.B2i32(aM == a0) != 0 {
		goto au
	}
d:
	ch = m.G1
	if ch == 0 {
		goto av
	}
e:
	cr = m.G1
	if cr == 1 {
		n = K
		o = d
		p = c
		q = l
		r = g
		s = f
		t = 3
		goto a
	}
	goto N
am:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = bX
	aJ = b0
	aK = bY
	aL = bZ
	goto an
aw:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(R))) = N
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	goto e
ao:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aM = b7
	goto ap
aq:
	b9 = m.G0
	ak = b9 - 16
	m.G0 = ak
	aN = *(*int32)(unsafe.Add(a, _consts[48]))
	aO = *(*int32)(unsafe.Add(a, _consts[45]))
	if aO != 0 {
		O = aO
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aP
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if aR == aQ {
		O = aQ
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	O = ca
f:
	cb = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	aS = base.B2i32(O != cb)
	P = ak
	aT = O
	Q = aN
	goto ar
as:
	if aS == 0 {
		goto ax
	}
	aW = *(*int32)(unsafe.Add(a, _consts[45]))
	if aW != 0 {
		al = aW
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	if aZ == aY {
		al = aY
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	al = ce
g:
	am = al
	goto at
ax:
	aU = Q + 48
	cd = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cd + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	*(*int32)(unsafe.Add(a, uint32(N))) = aV
	goto d
au:
	m.StepsLeft = b - 1
	Fn9085(m, am, Q, N)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aw
	}
	goto d
av:
	m.G0 = P + 16
	goto e
P:
	S = a1
	goto Q
R:
	a2 = 1
	m.StepsLeft = b - 1
	Fn8523(m, c, a2, S)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == a2 {
		n = S
		o = d
		p = c
		q = l
		r = g
		s = f
		t = 4
		goto a
	}
	goto S
T:
	cw = *(*int32)(unsafe.Add(a, _consts[45]))
	if cw == 0 {
		goto ay
	}
az:
	U = e + 16
	goto U
ay:
	T = *(*int32)(unsafe.Add(a, _consts[48]))
	cx = *(*int32)(unsafe.Add(a, uint32(T+184)))
	cy = *(*int32)(unsafe.Add(a, uint32(T+44)))
	if cx == cy {
	}
	an = T + 48
	cz = *(*int32)(unsafe.Add(a, uint32(an)))
	a3 = cz - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = a3
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a3
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if cA == 0 {
		goto aA
	}
aB:
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(T+44))) = 0
	goto aB
V:
	m.StepsLeft = b - 1
	Fn8524(m, U)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		n = U
		o = d
		p = c
		q = l
		r = g
		s = f
		t = 5
		goto a
	}
	goto W
X:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = cE
	goto Y
aa:
	a5 = base.B2i32(d != D+16)
	if d != D+16 {
		ai = D
		aG = a5
		c = d
		aH = ao
		goto z
	}
	a6 = a5
	a7 = d
	goto ab
ac:
	m.G0 = e + 32
	m.StepsLeft = b
	return V
ad:
	m.StepsLeft = b - 1
	Fn4102(m, E)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		n = E
		o = W
		p = X
		q = Y
		r = Z
		s = aa
		t = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bw, bx, by, bz, bA, h, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var c, d, e, S, aB, T, g, aC, f, bK, bL, bM, bN, bO, bP, bQ int32
	var i, bR, bS, aD, U, E, bT, aE, V, aF, n, j, bU, aG, ai, bV int32
	var aH, bW, bX, aI, bY, bZ, b0, aj, aJ, b1, aK, b2, aL, W, b3, aM int32
	var b4, b5, b6, b7, b8, aN, b9, ca, ak, al, cb, cc, cd, ce, cf, cg int32
	var ch, am, ci, cj, z, ck, aO, cl, cm, an, cn, aP, co, cp, aQ, cq int32
	var aR, aS, cr, aT, aU, cs, ct, cu, cv, cw, cx, aV, cy, cz, cA, aW int32
	var cB, X, cC, cD, Y, cE, cF, cG, cH, cI, F, cJ, cK, cL, cM, cN int32
	var G, A, aX, aY, ao, cO, cP, cQ, cR, cS, cT, cU, Z, cV, cW, aZ int32
	var cX, cY, ap, o, cZ, aa, c0, a0, c1, c2, ab, c3, c4, ac, c5, c6 int32
	var a1, c7, aq, c8, c9, da, ar, as, at, db, a2, dc, dd, de, au, av int32
	var aw, ax, ay, df, dg, dh, di, dj, dk, H, dl, dm, dn, do, dp, B int32
	var dq, dr, ad, ds, a3, dt, du, dv, dw, dx, dy, dz, p, dA, dB, dC int32
	var dD, dE, dF, dG, a4, dH, a5, dI, dJ, dK, a6, dL, dM, a7, a8, dN int32
	var dO, dP, dQ, dR, dS, a9, dT, dU, dV, dW, dX, ba, dY, k, dZ, d0 int32
	var bb, bc, bd, I, ae, J, C, be, d1, bf, d2, d3, bg, d4, K, d5 int32
	var d6, d7, D, L, N, O, P, Q, R, d8, d9, ea, bh, af, bi, bj int32
	var bk, bl, bm, eb, ec, bn, az, bo, bp, bq, br, bs, bt, aA, ag, bu int32
	var ed, ee, ah, ef, eg, eh, bv, ei, q, r, s, t, u, v, w, x int32
	var ej, ek, el, em, en, eo, l, ep, eq, er int32
	_ = dc
	y = 0
	bw = m.G1
	if bw == 2 {
		goto k
	}
	c = l0
	d = l1
	e = l2
	S = l3
	aB = y
	T = y
	g = y
	aC = y
	f = y
l:
	bK = m.G1
	if bK == 2 {
		goto m
	}
	i = y
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	U = aB
	E = aC
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	n = U
	j = T
r:
	bU = m.G1
	if n != 0 {
		goto s
	}
	aG = 1
t:
	ai = 0
	bV = m.G1
	if base.B2i32(bV == ai)|base.B2i32(i == ai) != 0 {
		goto u
	}
	aH = ai
v:
	if aH != 0 {
		goto w
	}
x:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	W = c
B:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	X = W
D:
	cC = m.G1
	if cC == 0 {
		goto E
	}
F:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	dp = m.G1
	if dp == 0 {
		goto b
	}
	B = X
I:
	dq = m.G1
	if dq == 0 {
		goto J
	}
	ad = n
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
	k = g
M:
	dZ = m.G1
	if dZ == 0 {
		goto N
	}
	bc = d
	bd = e
	I = ad
	ae = f
O:
	J = bc
	C = bd
	be = j
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = m.G1
	if d1 == 0 {
		goto Q
	}
	K = be
R:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
T:
	d7 = m.G1
	if d7 == 0 {
		goto U
	}
	D = B
	L = J
	N = C
	O = I
	P = K
	Q = k
	R = ae
c:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(i == 6) != 0 {
		goto V
	}
W:
	ea = m.G1
	if ea == 0 {
		goto X
	}
	bh = D
	af = L
	bi = N
	bj = O
	bk = P
	bl = Q
	bm = R
Y:
	eb = m.G1
	if eb == 0 {
		goto Z
	}
	bn = bj
aa:
	az = bh
	bo = af
	bp = bi
	bq = bn
	br = bk
	bs = bl
	bt = bm
ab:
	aA = bo
	ag = bp
	bu = bq
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = m.G1
	if ed == 0 {
		goto ad
	}
	ah = bu
ae:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 7) != 0 {
		goto af
	}
ag:
	eh = m.G1
	if eh == 0 {
		goto ah
	}
b:
	ei = m.G1
	if ei == 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
k:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 36
	bA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bB
	d = bJ
	e = bC
	S = bD
	aB = bE
	T = bF
	g = bG
	aC = bH
	f = bI
	goto l
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = x
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = w
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 36
	m.StepsLeft = b
	return
m:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	i = bQ
	goto n
o:
	bS = m.G0
	aD = bS - 16
	m.G0 = aD
	U = base.B2i32(c == 0)
	E = aD
	goto p
q:
	if U != 0 {
		D = c
		L = d
		N = e
		O = U
		P = T
		Q = g
		R = f
		goto c
	}
	aE = c & 3
	if aE != 0 {
		D = c
		L = d
		N = e
		O = aE
		P = T
		Q = g
		R = f
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = V & 2048
	if aF != 0 {
		D = c
		L = d
		N = e
		O = aF
		P = V
		Q = g
		R = f
		goto c
	}
	n = base.B2i32(V&16415 != 16389)
	j = V
	goto r
s:
	aG = bU
	goto t
u:
	aH = aG
	goto v
w:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		q = c
		r = d
		s = e
		t = n
		u = j
		v = g
		w = f
		x = 0
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn3400(m, c)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bY = m.G1
	if bY == aI {
		q = c
		r = d
		s = e
		t = n
		u = j
		v = g
		w = f
		x = aI
		goto a
	}
	goto z
A:
	switch d {
	case 0:
	case 1:
		B = c
		goto I
	default:
		bh = c
		af = d
		bi = e
		bj = n
		bk = j
		bl = g
		bm = f
		goto Y
	}
	b0 = m.G0
	aj = b0 - 16
	m.G0 = aj
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aJ
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	aK = Fn8604(m, b1)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto ak
	}
	aL = 0
al:
	m.G0 = aj + 16
	W = aL
	goto B
ak:
	b2 = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	aL = b2
	goto al
C:
	aM = 0
	b4 = m.G1
	if b4 == 2 {
		goto am
	}
	ak = W
	al = aM
an:
	cb = m.G1
	if cb == 2 {
		goto ao
	}
	am = aM
ap:
	ci = m.G1
	if ci == 0 {
		goto aq
	}
	z = ak
ar:
	ck = m.G1
	aO = 0
	if base.B2i32(ck == aO)|base.B2i32(am == aO) != 0 {
		goto as
	}
	an = al
at:
	cn = m.G1
	if an != 0 {
		goto au
	}
	aP = 1
av:
	if aP != 0 {
		goto aw
	}
	aS = z
ax:
	cr = m.G1
	if cr == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cB = m.G1
	if cB == 1 {
		q = W
		r = d
		s = e
		t = n
		u = j
		v = g
		w = f
		x = 2
		goto a
	}
	X = aW
	goto D
am:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ak = b9
	al = ca
	goto an
f:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aU
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = z
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	aW = 0
	goto e
ao:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	am = ch
	goto ap
aq:
	m.StepsLeft = b - 1
	cj = Fn7929(m, ak)
	a = m.M
	b = m.StepsLeft
	z = cj
	goto ar
as:
	m.StepsLeft = b - 1
	cl = Fn7671(m, z)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aT = al
		aU = 0
		goto f
	}
	an = cl
	goto at
au:
	aP = cn
	goto av
aw:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(am == 1) != 0 {
		goto az
	}
	aR = z
aA:
	aS = aR
	goto ax
az:
	m.StepsLeft = b - 1
	cp = Fn7658(m, z)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cq = m.G1
	if cq == aQ {
		aT = an
		aU = aQ
		goto f
	}
	aR = cp
	goto aA
ay:
	aW = aS
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	goto F
G:
	Y = 0
	cE = m.G1
	if cE == 2 {
		goto aB
	}
	G = 16898882
	A = E
	aX = Y
	aY = Y
	ao = Y
aC:
	cO = m.G1
	if cO == 2 {
		goto aD
	}
	Z = Y
aE:
	cV = m.G1
	if cV == 0 {
		goto aF
	}
	ap = aX
	o = aY
aG:
	cZ = m.G1
	if cZ == 0 {
		goto aH
	}
	aa = ap
aI:
	c0 = m.G1
	a0 = 0
	if base.B2i32(c0 == a0)|base.B2i32(Z == a0) != 0 {
		goto aJ
	}
	ab = aa
aK:
	c3 = m.G1
	if c3 == 0 {
		goto aL
	}
	ac = ao
aM:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(Z == 1) != 0 {
		goto aN
	}
	aq = A
aO:
	c8 = m.G1
	if c8 == 0 {
		goto aP
	}
	ar = G
	as = aq
	at = ab
aQ:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(Z == 2) != 0 {
		goto aR
	}
g:
	de = m.G1
	if de == 0 {
		goto aS
	}
h:
	do = m.G1
	if do == 1 {
		q = X
		r = d
		s = e
		t = n
		u = j
		v = g
		w = f
		x = 3
		goto a
	}
	goto H
aB:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 20
	cI = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	cK = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = cJ
	A = cN
	aX = cK
	aY = cL
	ao = cM
	goto aC
d:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ay
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ax
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	goto h
aD:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	Z = cU
	goto aE
aF:
	cW = m.G0
	aZ = cW - 16
	m.G0 = aZ
	m.StepsLeft = b - 1
	cX = Fn8727(m)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	ap = base.B2i32(cY&-3 == 0)
	o = aZ
	goto aG
aH:
	if ap != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	aa = o + 8
	goto aI
aJ:
	m.StepsLeft = b - 1
	c1 = Fn8829(m, aa)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		au = G
		av = A
		aw = aa
		ax = ao
		ay = 0
		goto d
	}
	ab = c1
	goto aK
aL:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = c4
	goto aM
aN:
	m.StepsLeft = b - 1
	c6 = Fn3999(m, 0, ab, ac, G, A)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	c7 = m.G1
	if c7 == a1 {
		au = G
		av = A
		aw = ab
		ax = ac
		ay = a1
		goto d
	}
	aq = c6
	goto aO
aP:
	c9 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aq
	da = *(*int32)(unsafe.Add(a, _consts[10]))
	ar = c9
	as = da
	at = o + 12
	goto aQ
aR:
	a2 = 1
	m.StepsLeft = b - 1
	dc = Fn8711(m, ar, as, a2, at)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == a2 {
		au = ar
		av = as
		aw = at
		ax = ac
		ay = 2
		goto d
	}
	goto g
aS:
	m.G0 = o + 16
	goto h
J:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = dr
	goto K
L:
	a3 = 0
	dt = m.G1
	if dt == 2 {
		goto aT
	}
	p = ad
aU:
	dA = m.G1
	if dA == 2 {
		goto aV
	}
	a4 = a3
aW:
	dH = m.G1
	if dH != 0 {
		goto aX
	}
	a5 = base.B2i32(p == 0)
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
a0:
	dK = m.G1
	a6 = 0
	if base.B2i32(dK == a6)|base.B2i32(a4 == a6) != 0 {
		goto a1
	}
	a7 = p
a2:
	a8 = a7
a3:
	dN = m.G1
	if dN == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dY = m.G1
	if dY == 1 {
		q = B
		r = d
		s = e
		t = ad
		u = j
		v = g
		w = f
		x = 4
		goto a
	}
	k = ba
	goto M
aT:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	p = dz
	goto aU
a5:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	a9 = 4
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + a9
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = p
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + a9
	ba = 0
	goto i
aV:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	a4 = dG
	goto aW
aX:
	a5 = a3
	goto aY
aZ:
	if a5 != 0 {
		goto j
	}
	if p&3 != 0 {
		goto j
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if dJ&31 == 7 {
		a8 = p
		goto a3
	}
j:
	goto a0
a1:
	m.StepsLeft = b - 1
	dL = Fn6095(m, p, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto a5
	}
	a7 = dL
	goto a2
a4:
	ba = a8
	goto i
N:
	d0 = base.B2i32(k == 2)
	if k == 2 {
		az = B
		bo = d
		bp = e
		bq = d0
		br = j
		bs = k
		bt = f
		goto ab
	}
	bb = 0
	bc = bb
	bd = bb
	I = k + 12
	ae = k + 20
	goto O
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if bf&8192 == 0 {
		goto a6
	}
	if uint32(int32(uint32(bf)>>15)&127) <= uint32(C) {
		goto b
	}
	bg = I
a7:
	d4 = *(*int32)(unsafe.Add(a, uint32(J+bg)))
	K = d4
	goto R
a6:
	d2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d2 <= C {
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	bg = d3
	goto a7
S:
	m.StepsLeft = b - 1
	Fn9037(m, B, K, S)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		q = B
		r = J
		s = C
		t = I
		u = K
		v = k
		w = ae
		x = 5
		goto a
	}
	goto T
U:
	J = J + 4
	C = C + 1
	be = K
	goto P
V:
	m.StepsLeft = b - 1
	Fn4102(m, D)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		q = D
		r = L
		s = N
		t = O
		u = P
		v = Q
		w = R
		x = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ec = base.B2i32(af <= 0)
	if af <= 0 {
		goto b
	}
	bn = ec
	goto aa
ad:
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = ee
	goto ae
af:
	m.StepsLeft = b - 1
	Fn9037(m, az, ah, S)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		q = az
		r = aA
		s = ag
		t = ah
		u = br
		v = bs
		w = bt
		x = 7
		goto a
	}
	goto ag
ah:
	bv = aA - 1
	if bv != 0 {
		aA = bv
		ag = ag + 4
		bu = ah
		goto ac
	}
	goto b
ai:
	m.G0 = E + 16
	goto aj
}
func Fn8853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, _consts[87]))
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
	bl = Fn9839(m, j)
	a = m.M
	b = m.StepsLeft
	k = as
	L = bl
	goto ao
ap:
	m.StepsLeft = b - 1
	bn = Fn7542(m, j, L)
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
	br = Fn6086(m, O, q, J)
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
	P = *(*int32)(unsafe.Add(a, _consts[89]))
	if P != 0 {
		c = P
		goto a
	}
	Q = P
	goto t
u:
	m.StepsLeft = b - 1
	bH = Fn7938(m, 16855439, 5)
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
	*(*int32)(unsafe.Add(a, _consts[89])) = s
	c = s
	goto a
y:
	R = *(*int32)(unsafe.Add(a, _consts[90]))
	if R != 0 {
		c = R
		goto a
	}
	S = R
	goto z
A:
	m.StepsLeft = b - 1
	bM = Fn7938(m, 16836934, 4)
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
	*(*int32)(unsafe.Add(a, _consts[90])) = t
	c = t
	goto a
E:
	T = *(*int32)(unsafe.Add(a, _consts[91]))
	if T != 0 {
		c = T
		goto a
	}
	U = T
	goto F
G:
	m.StepsLeft = b - 1
	bR = Fn7938(m, 16778505, 5)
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
	*(*int32)(unsafe.Add(a, _consts[91])) = u
	c = u
	goto a
K:
	V = *(*int32)(unsafe.Add(a, _consts[92]))
	if V != 0 {
		c = V
		goto a
	}
	W = V
	goto L
M:
	aC = 4
	m.StepsLeft = b - 1
	bW = Fn7938(m, 16785617, aC)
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
	*(*int32)(unsafe.Add(a, _consts[92])) = v
	c = v
	goto a
Q:
	X = *(*int32)(unsafe.Add(a, _consts[88]))
	if X != 0 {
		c = X
		goto a
	}
	Y = X
	goto R
S:
	m.StepsLeft = b - 1
	b1 = Fn7938(m, 16837328, 6)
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
	*(*int32)(unsafe.Add(a, _consts[88])) = w
	c = w
	goto a
W:
	Z = *(*int32)(unsafe.Add(a, _consts[93]))
	if Z != 0 {
		c = Z
		goto a
	}
	aa = Z
	goto X
Y:
	m.StepsLeft = b - 1
	b6 = Fn7938(m, 16837871, 8)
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
	*(*int32)(unsafe.Add(a, _consts[93])) = ab
	goto ab
ac:
	ca = m.G1
	if ca == 2 {
		goto aw
	}
	x = d
	y = 16866738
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
	cq = Fn7939(m, y)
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
	Fn8497(m, x)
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
	cv = Fn8500(m, x, A, ad)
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
	cJ = Fn7944(m, c)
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
	C = 16837880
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
	c1 = Fn7939(m, C)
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
	Fn8497(m, B)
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
	c6 = Fn8500(m, B, E, aj)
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
func Fn9098(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a8, a9, ba, bb, bc, i, bd, be, bf, bg, bh, d, c, ah, ai int32
	var aj, bi, bj, bk, bl, bm, bn, bo, j, bp, bq, ak, al, S, f, g int32
	var br, am, r, bs, bt, an, bu, s, bv, ao, t, u, ap, bw, aq, v int32
	var T, bx, ar, k, by, bz, bA, bB, bC, w, bD, bE, bF, bG, x, as int32
	var at, au, bH, bI, bJ, bK, bL, bM, bN, av, bO, bP, U, aw, ax, ay int32
	var az, aA, bQ, y, bR, aB, z, aC, A, bS, aD, bT, aE, aF, aG, aH int32
	var aI, bU, V, W, bV, aJ, bW, bX, bY, bZ, b0, b1, b2, b3, B, b4 int32
	var b5, b6, b7, X, Y, b8, aK, b9, aL, aM, ca, aN, Z, aO, aP, aQ int32
	var C, D, E, F, cb, aR, cc, cd, ce, G, cf, cg, aa, ch, aS, ci int32
	var h, e, l, n, cj, aT, ck, aU, aV, cl, aW, ab, aX, aY, aZ, H int32
	var I, J, K, cm, cn, co, ac, L, o, a0, cp, a1, cq, a2, a3, cr int32
	var a4, a5, a6, a7, ad, ae, af, ag, cs, ct, cu, N, O, P, Q, R int32
	var cv, cw, cx, cy, cz, cA, p, cB, cC, cD int32
	q = 0
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	d = l0
	c = l1
	ah = q
	ai = q
	aj = q
j:
	bi = m.G1
	if bi == 2 {
		goto k
	}
	j = q
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	S = ah
	f = ai
	g = aj
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	r = S
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	s = r
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	v = s
	T = g
t:
	bx = m.G1
	ar = 0
	if base.B2i32(bx == ar)|base.B2i32(j == ar) != 0 {
		goto u
	}
v:
	X = v
	Y = T
d:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	C = d
	D = c
	E = X
	F = Y
x:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	h = C
	e = D
	l = E
	n = F
a:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	H = h
	I = e
	J = l
	K = n
C:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
E:
	co = m.G1
	if co == 0 {
		goto b
	}
	ac = H
	L = I
	o = J
	a0 = K
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	ad = ac
	ae = L
	af = o
	ag = a0
H:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
b:
	cu = m.G1
	if cu == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d = bd
	c = be
	ah = bf
	ai = bh
	aj = bg
	goto j
c:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = R
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	m.StepsLeft = b
	return
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	j = bo
	goto l
m:
	bq = m.G0
	ak = bq - 16
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = al
	f = ak
	g = base.B2i32(al&532676608 == 0)
	goto n
o:
	if g != 0 {
		ac = d
		L = c
		o = S
		a0 = g
		goto F
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	r = base.B2i32(am == 0)
	goto p
q:
	if r != 0 {
		h = d
		e = c
		l = r
		n = g
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	an = bt & 1
	if an != 0 {
		h = d
		e = c
		l = an
		n = g
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[45]))
	s = bu
	goto r
s:
	if s != 0 {
		X = s
		Y = g
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	t = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	u = base.B2i32(t == 0)
	if t == 0 {
		h = d
		e = c
		l = t
		n = u
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bw = base.B2i32(ap == 0)
	if ap == 0 {
		h = d
		e = c
		l = bw
		n = u
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[45]))
	if aq != 0 {
		X = aq
		Y = u
		goto d
	}
	v = f + 4
	T = u
	goto t
u:
	k = 0
	by = m.G1
	if by == 2 {
		goto L
	}
	x = v
	as = k
	at = k
	au = k
M:
	bH = m.G1
	if bH == 2 {
		goto N
	}
	av = k
O:
	bO = m.G1
	if bO == 0 {
		goto P
	}
	aB = k
	z = as
	aC = at
	A = au
Q:
	bS = m.G1
	if bS == 0 {
		goto R
	}
	W = aC
S:
	bV = m.G1
	aJ = 0
	if base.B2i32(bV == aJ)|base.B2i32(av == aJ) != 0 {
		goto T
	}
e:
	bX = m.G1
	if bX == 0 {
		goto U
	}
f:
	b7 = m.G1
	if b7 == 1 {
		N = d
		O = c
		P = v
		Q = T
		R = 0
		goto c
	}
	goto v
L:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	bE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bD
	as = bG
	at = bE
	au = bF
	goto M
V:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	goto f
N:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	av = bN
	goto O
P:
	bP = m.G0
	U = bP - 16
	m.G0 = U
	aw = *(*int32)(unsafe.Add(a, _consts[48]))
	ax = *(*int32)(unsafe.Add(a, _consts[45]))
	if ax != 0 {
		y = ax
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if aA == az {
		y = az
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	y = bQ
g:
	bR = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	aB = base.B2i32(y != bR)
	z = U
	aC = y
	A = aw
	goto Q
R:
	if aB == 0 {
		goto W
	}
	aF = *(*int32)(unsafe.Add(a, _consts[45]))
	if aF != 0 {
		V = aF
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aG
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if aI == aH {
		V = aH
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	V = bU
h:
	W = V
	goto S
W:
	aD = A + 48
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bT + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	goto e
T:
	m.StepsLeft = b - 1
	Fn9085(m, W, A, x)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto V
	}
	goto e
U:
	m.G0 = z + 16
	goto f
w:
	aK = 16
	b9 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aL = *(*int32)(unsafe.Add(a, uint32(b9+aK)))
	aM = aL + 520
	ca = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(c+aK))) = ca
	*(*int32)(unsafe.Add(a, uint32(aM))) = c
	aN = aL + 524
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Z | aO
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP
	aQ = 0
	C = aP
	D = base.B2i32(Z&96 != aQ)
	E = aO
	F = base.B2i32(Z&20351 != aQ)
	goto x
y:
	m.StepsLeft = b - 1
	Fn9096(m, E, C, F, D)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cc = m.G1
	if cc == aR {
		N = C
		O = D
		P = E
		Q = F
		R = aR
		goto c
	}
	goto z
A:
	ce = *(*int32)(unsafe.Add(a, _consts[45]))
	if ce != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[48]))
	cf = *(*int32)(unsafe.Add(a, uint32(G+184)))
	cg = *(*int32)(unsafe.Add(a, uint32(G+44)))
	if cf == cg {
	}
	aa = G + 48
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	aS = ch - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aS
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aS
	ci = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ci == 0 {
		goto X
	}
Y:
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(G+44))) = 0
	goto Y
B:
	aT = 16
	ck = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(ck+aT)))
	aV = aU + 520
	cl = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e+aT))) = cl
	*(*int32)(unsafe.Add(a, uint32(aV))) = e
	aW = aU + 524
	ab = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = ab | aX
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY
	aZ = 0
	H = aY
	I = base.B2i32(ab&96 != aZ)
	J = aX
	K = base.B2i32(ab&20351 != aZ)
	goto C
D:
	m.StepsLeft = b - 1
	Fn9096(m, J, H, K, I)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		N = H
		O = I
		P = J
		Q = K
		R = 2
		goto c
	}
	goto E
G:
	a1 = 16
	cq = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	a3 = a2 + a1
	cr = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(L+a1))) = cr
	*(*int32)(unsafe.Add(a, uint32(a3))) = L
	a4 = a2 + 20
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = o | a5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6
	a7 = 0
	ad = a6
	ae = a5
	af = base.B2i32(o&96 != a7)
	ag = base.B2i32(o&20351 != a7)
	goto H
I:
	m.StepsLeft = b - 1
	Fn9096(m, ae, ad, ag, af)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		N = ad
		O = ae
		P = af
		Q = ag
		R = 3
		goto c
	}
	goto b
J:
	m.G0 = f + 16
	goto K
}
func Fn9218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = l1
	H = l2
	as = k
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
		u = K
		H = J
		as = at
		goto m
	}
	N = K
	v = J
	A = at
n:
	if 24 <= uint32(t) {
		goto o
	}
	Q = v
	B = A
p:
	if Q == 0 {
		l = B
		goto d
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l1+l2-8)))
	l = (aX ^ B) * 5871781006564002453
	goto d
l:
	N = l1
	v = l2
	A = k
	goto n
o:
	f = N
	O = v
	au = A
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
		f = f + P
		O = w
		au = av
		goto q
	}
	Q = w
	B = av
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
func Fn9253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bj, bk, bl, bm, bn, c, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, i, f, O, aL, aM, q, r, s, t, C, D, bz, bA, bB int32
	var bC, bD, bE, bF, P, bG, aN, j, Q, bH, aO, ah, bI, aP, k, R int32
	var bJ, bK, u, E, F, g, ai, aQ, aR, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, bL, aS, aT, bM, bN, aU, aV, aW, aX, aY, aZ, a0, S int32
	var bO, v, w, a1, a2, a3, a4, at, bP, x, a5, T, G, h, H, au int32
	var a6, bQ, a7, U, V, W, X, Y, Z, aa, bR, a8, bS, bT, bU, bV int32
	var bW, bX, bY, a9, bZ, b0, b1, b2, b3, b4, b5, ba, b6, b7, av, b8 int32
	var bb, bc, b9, ca, cb, cc, cd, ce, cf, cg, bd, ch, ci, cj, ck, cl int32
	var be, cm, cn, I, aw, y, z, l, A, ab, n, o, co, p, ac, B int32
	var J, K, ad, L, N, ae, af, ag, cp, cq, cr, bf, bg, bh, ax, ay int32
	var cs, ct, bi, az, aA, cu, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var cv, cw, cx, cy, cz, cA, d, cB, cC, cD int32
	_ = b9
	e = 0
	bj = m.G1
	if bj == 2 {
		goto f
	}
	i = l0
	f = l1
	O = l2
	aL = e
	aM = e
	q = e
	r = e
	s = e
	t = e
	C = e
	D = e
g:
	bz = m.G1
	if bz == 2 {
		goto h
	}
	P = e
i:
	bG = m.G1
	if bG == 0 {
		goto j
	}
	j = aL
	Q = aM
k:
	bH = m.G1
	if bH == 0 {
		goto l
	}
	ah = Q
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	k = j
	R = ah
o:
	bJ = m.G1
	if bJ == 0 {
		goto p
	}
	ao = R
	ap = q
	aq = r
	ar = s
	as = t
q:
	bL = m.G1
	aS = 0
	if base.B2i32(bL == aS)|base.B2i32(P == aS) != 0 {
		goto r
	}
	aU = k
s:
	aV = i
	aW = ao
	aX = ap
	aY = aq
	aZ = ar
	a0 = as
	S = aU
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	v = aV
	w = S
	a1 = aW
	a2 = aX
	a3 = aY
	a4 = aZ
	at = a0
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	U = v
	V = w
	W = a1
	X = a2
	Y = a3
	Z = a4
	aa = at
d:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(P == 1) != 0 {
		goto x
	}
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	I = U
	aw = V
	y = W
	z = X
	l = Y
	A = Z
	ab = aa
	n = C
	o = D
e:
	co = m.G1
	if co == 0 {
		goto A
	}
	B = I
	J = aw
	K = y
	ad = z
	L = l
	N = A
	ae = ab
	af = n
	ag = o
a:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(P == 2) != 0 {
		goto B
	}
	bf = B
C:
	bg = J
	bh = K
	ax = N
	ay = bf
D:
	cs = m.G1
	if cs == 0 {
		goto E
	}
	bi = bg
F:
	az = ay
	aA = bi
G:
	cu = m.G1
	if cu == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 44
	bn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = bo
	f = by
	O = bp
	aL = bq
	aM = br
	q = bs
	r = bt
	s = bu
	t = bv
	C = bw
	D = bx
	goto g
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aK
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aJ
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 44
	m.StepsLeft = b
	return
h:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	P = bF
	goto i
j:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	j = aN
	Q = base.B2i32(aN == -1)
	goto k
l:
	if Q != 0 {
		U = i
		V = j
		W = Q
		X = q
		Y = r
		Z = s
		aa = t
		goto d
	}
	aO = base.B2i32(1073741823 <= uint32(j))
	if 1073741823 <= uint32(j) {
		U = i
		V = j
		W = aO
		X = q
		Y = r
		Z = s
		aa = t
		goto d
	}
	ah = aO
	goto m
n:
	if j != 0 {
		v = i
		w = j
		a1 = ah
		a2 = q
		a3 = r
		a4 = s
		at = t
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	k = aP
	R = base.B2i32(aP == 0)
	goto o
p:
	if R != 0 {
		aj = R
		ak = q
		al = r
		am = s
		an = t
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k+4)))
	u = *(*int32)(unsafe.Add(a, uint32(k+8)))
	E = bK - u
	F = k + u
	g = (-12 - F) & 3
	ai = base.B2i32(uint32(E) < uint32(g))
	if uint32(E) < uint32(g) {
		aj = F
		ak = g
		al = E
		am = u
		an = ai
		goto c
	}
	aQ = base.B2i32(uint32(E-g) < 4)
	if uint32(E-g) < 4 {
		aj = F
		ak = g
		al = aQ
		am = u
		an = ai
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+8))) = g + u + 4
	aR = F + 12
	aV = aR
	aW = F
	aX = g
	aY = aQ
	aZ = u
	a0 = ai
	S = g + aR
	goto t
c:
	ao = aj
	ap = ak
	aq = al
	ar = am
	as = an
	goto q
r:
	aT = 4
	m.StepsLeft = b - 1
	bM = Fn9181(m, i, aT, aT)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		aB = i
		aC = k
		aD = ao
		aE = ap
		aF = aq
		aG = ar
		aH = as
		aI = C
		aJ = D
		aK = 0
		goto b
	}
	aU = bM
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	m.StepsLeft = b
	return
w:
	x = w << 2
	a5 = 4
	T = x + a5
	G = *(*int32)(unsafe.Add(a, uint32(f+a5)))
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h == 0 {
		B = v
		J = w
		K = G
		ad = h
		L = T
		N = x
		ae = at
		af = C
		ag = D
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h+8)))
	au = H + h + 12
	if au != G+x {
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(a7+(x-H)) < uint32(T) {
		I = v
		aw = w
		y = G
		z = h
		l = T
		A = x
		ab = a7
		n = H
		o = au
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = H + 4
	az = G
	aA = w
	goto G
J:
	a6 = h + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	I = v
	aw = a6
	y = G
	z = h
	l = T
	A = x
	ab = bQ
	n = H
	o = au
	goto e
x:
	a8 = 0
	bS = m.G1
	if bS == 2 {
		goto K
	}
	a9 = a8
L:
	bZ = m.G1
	if bZ == 2 {
		goto M
	}
	ba = a8
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	av = a9
P:
	b8 = m.G1
	bb = 0
	if base.B2i32(b8 == bb)|base.B2i32(ba == bb) != 0 {
		goto Q
	}
R:
	cb = m.G1
	if cb == 0 {
		goto S
	}
T:
	be = 1
	cm = m.G1
	if cm == be {
		aB = U
		aC = V
		aD = W
		aE = X
		aF = Y
		aG = Z
		aH = aa
		aI = C
		aJ = D
		aK = be
		goto b
	}
	goto y
K:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	a9 = bY
	goto L
U:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + bd
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = av
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + bd
	goto T
M:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ba = b5
	goto N
O:
	b7 = *(*int32)(unsafe.Add(a, _consts[94]))
	av = b7
	goto P
Q:
	bc = 1
	m.StepsLeft = b - 1
	b9 = Fn9813(m, 17002014, 33, bc, av)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == bc {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	p = (0 - o) & 3
	ac = ab - n
	if uint32(ac) < uint32(p) {
		B = I
		J = p
		K = y
		ad = z
		L = l
		N = A
		ae = ac
		af = n
		ag = o
		goto a
	}
	if uint32(ac-p) < uint32(l) {
		B = I
		J = p
		K = y
		ad = z
		L = l
		N = A
		ae = ac
		af = n
		ag = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z+8))) = l + n + p
	bg = p
	bh = y
	ax = A
	ay = p + o
	goto D
B:
	m.StepsLeft = b - 1
	cq = Fn9181(m, B, L, 4)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aB = B
		aC = J
		aD = K
		aE = ad
		aF = L
		aG = N
		aH = ae
		aI = af
		aJ = ag
		aK = 2
		goto b
	}
	bf = cq
	goto C
E:
	if ax != 0 {
		goto V
	}
W:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = ct
	goto F
V:
	base.MemoryCopy(m, ay, bh, ax)
	goto W
H:
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(f+4))) = az
	*(*int32)(unsafe.Add(a, uint32(aA<<2+az))) = O
	goto I
}
func Fn9494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bs, bt, bu, bv, bw, q, bx, by, bz, bA, bB, bC, bD, c, D int32
	var r, s, aK, t, y, bE, bF, bG, bH, bI, bJ, bK, E, bL, F, bM int32
	var P, bN, at, bO, G, bP, Q, aL, aM, i, aN, aO, e, R, aP, au int32
	var bQ, f, bR, aQ, bS, bT, bU, bV, bW, bX, bY, aR, bZ, aS, aT, b0 int32
	var b1, aU, b2, b3, aV, b4, b5, aW, aX, b6, b7, b8, av, b9, aY, ca int32
	var cb, cc, cd, ce, cf, cg, H, ch, u, ci, aZ, S, a0, aw, ax, ay int32
	var cj, a1, z, a2, d, a3, ck, v, az, cl, cm, I, cn, T, a4, a5 int32
	var a6, j, A, B, a7, co, U, cp, cq, a8, cr, J, cs, V, a9, aA int32
	var aB, ct, ba, k, bb, g, W, cu, bc, bd, cv, aC, aD, be, bf, bg int32
	var X, aE, cw, bh, K, cx, Y, bi, bj, bk, w, L, C, bl, cy, Z int32
	var cz, cA, cB, N, cC, aa, bm, bn, bo, ab, ac, ad, ae, af, cD, bp int32
	var l, n, h, o, p, cE, O, ag, ah, ai, aj, cF, bq, aF, cG, cH int32
	var aG, aH, aI, br, aJ, cI, cJ, cK, ak, al, am, an, ao, ap, aq, ar int32
	var cL, cM, cN, cO, cP, cQ, x, cR, cS, cT int32
	as = 0
	bs = m.G1
	if bs == 2 {
		goto h
	}
	c = l0
	D = l1
	r = l2
	s = l3
	aK = as
	t = 1
	y = as
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	E = as
k:
	bL = m.G1
	if bL != 0 {
		goto l
	}
	F = base.B2i32(D == 0)
m:
	bM = m.G1
	if bM == 0 {
		goto n
	}
	P = D
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	aM = P
	i = s
	aN = F
	aO = t
q:
	e = aM
	R = aN
	aP = aO
	au = y
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = m.G1
	if bQ != 0 {
		goto s
	}
	f = i - e
t:
	bR = m.G1
	aQ = 0
	if base.B2i32(bR == aQ)|base.B2i32(E == aQ) != 0 {
		goto u
	}
	u = au
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aw = e
	ax = R
	ay = f
x:
	cj = m.G1
	if cj == 0 {
		l = aw
		n = i
		h = ax
		o = ay
		p = u
		goto a
	}
	a1 = aw
	z = i
	a2 = ax
	d = ay
	a3 = u
y:
	ck = m.G1
	if ck == 0 {
		goto z
	}
	a5 = a1
	a6 = z
	j = a2
	A = a3
A:
	B = a5
	a7 = a6
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co != 0 {
		goto C
	}
	U = j - B
D:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(E == 1) != 0 {
		goto E
	}
	J = U
F:
	cs = m.G1
	if cs == 0 {
		goto G
	}
	aA = B
	aB = J
H:
	ct = m.G1
	if ct == 0 {
		ab = aA
		ac = aB
		ad = j
		ae = d
		af = A
		goto d
	}
	ba = aA
	k = aB
	bb = j
	g = d
	W = A
I:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	bj = ba
	bk = k
	w = bb
	L = W
K:
	C = bj
	bl = bk
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy != 0 {
		goto M
	}
	Z = w - C
N:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(E == 2) != 0 {
		goto O
	}
	N = Z
P:
	cC = m.G1
	if cC == 0 {
		goto Q
	}
	bn = C
	bo = N
R:
	ab = bn
	ac = bo
	ad = w
	ae = g
	af = L
d:
	cD = m.G1
	if cD != 0 {
		goto S
	}
	bp = 0
T:
	l = ab
	n = ac
	h = bp
	o = ae
	p = af
a:
	cE = m.G1
	if cE == 0 {
		goto U
	}
	O = l
	ag = n
	ah = h
	ai = o
	aj = p
e:
	cF = m.G1
	if cF == 0 {
		goto V
	}
	aG = c
	aH = r
	aI = ag
	br = ah
	aJ = ai
W:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(E == 3) != 0 {
		goto X
	}
Y:
	cK = m.G1
	if cK == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 28
	bw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	by = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bx
	D = bD
	r = by
	s = bz
	aK = bB
	t = bA
	y = bC
	goto i
c:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ar
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = aq
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 28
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
	E = bK
	goto k
l:
	F = aK
	goto m
n:
	if F != 0 {
		ba = D
		k = s
		bb = F
		g = t
		W = y
		goto I
	}
	P = base.B2i32(D != 18097488)
	goto o
p:
	if P != 0 {
		a1 = P
		z = s
		a2 = F
		d = t
		a3 = y
		goto y
	}
	at = 4
	bO = base.B2i32(t == 0)
	if t == 0 {
		l = bO
		n = s
		h = at
		o = t
		p = y
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	bP = *(*int32)(unsafe.Add(a, uint32(s+4)))
	Q = bP + G
	aL = base.B2i32(uint32(Q) <= uint32(G))
	if uint32(Q) <= uint32(G) {
		l = G
		n = Q
		h = at
		o = aL
		p = y
		goto a
	}
	aM = G
	i = Q
	aN = at
	aO = aL
	goto q
s:
	f = aP
	goto t
u:
	bS = m.G1
	if bS == 2 {
		goto aa
	}
	aR = 0
ab:
	bZ = m.G1
	aS = 0
	if base.B2i32(bZ == aS)&base.B2i32(aS <= f) != 0 {
		goto ac
	}
	b9 = m.G1
	aY = 0
	if base.B2i32(b9 == aY)|base.B2i32(aR == aY) != 0 {
		goto ad
	}
ae:
	cb = m.G1
	if cb == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ch = m.G1
	if ch == 1 {
		ak = c
		al = e
		am = r
		an = i
		ao = R
		ap = f
		aq = au
		ar = 0
		goto c
	}
	u = H
	goto v
ag:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	H = 0
	goto b
aa:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aR = bY
	goto ab
ac:
	aT = 0
	if f == aT {
		av = aT
		goto g
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[95]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[96]))))
	if aU == 0 {
		goto ah
	}
	if f == 1 {
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[95]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b3+aU<<4)+uint32(_consts[96]))))
	if aV == 0 {
		goto ai
	}
	if f == 2 {
		goto f
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[95]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b5+aV<<4)+uint32(_consts[96]))))
	if aW == 0 {
		goto aj
	}
	if f == 3 {
		goto f
	}
	aX = 4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[95]))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+aW<<(uint(aX)%32))+uint32(_consts[96]))))
	if b8 == 0 {
		av = aX
		goto g
	}
f:
	av = 0
g:
	H = av
	goto b
ah:
	H = 1
	goto b
ai:
	H = 2
	goto b
aj:
	H = 3
	goto b
ad:
	m.StepsLeft = b - 1
	Fn9752(m, 16950944, 16908732, 365, 16856241)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ag
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if u == 0 {
		goto ak
	}
	aZ = 4
	S = e + u
	a0 = base.B2i32(uint32(S) < uint32(i))
	if uint32(S) < uint32(i) {
		e = S
		R = aZ
		aP = a0
		au = u
		goto r
	}
	aw = S
	ax = aZ
	ay = a0
	goto x
ak:
	O = 4
	ag = i
	ah = R
	ai = f
	aj = u
	goto e
z:
	v = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if v == 18097500 {
		goto al
	}
	az = 0
am:
	cl = base.B2i32(d == 0)
	if d == 0 {
		l = cl
		n = z
		h = az
		o = d
		p = v
		goto a
	}
	cm = base.B2i32(v == 18097500)
	if v == 18097500 {
		l = cm
		n = z
		h = az
		o = d
		p = v
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	cn = *(*int32)(unsafe.Add(a, uint32(z+4)))
	T = cn + I
	a4 = base.B2i32(uint32(T) <= uint32(I))
	if uint32(T) <= uint32(I) {
		ab = I
		ac = a4
		ad = T
		ae = d
		af = v
		goto d
	}
	a5 = I
	a6 = a4
	j = T
	A = v
	goto A
al:
	az = 8
	goto am
C:
	U = a7
	goto D
E:
	m.StepsLeft = b - 1
	cq = Fn9236(m, A, B, U)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cr = m.G1
	if cr == a8 {
		ak = c
		al = B
		am = r
		an = U
		ao = j
		ap = d
		aq = A
		ar = a8
		goto c
	}
	J = cq
	goto F
G:
	if J == 0 {
		goto an
	}
	V = B + J
	a9 = base.B2i32(uint32(V) < uint32(j))
	if uint32(V) < uint32(j) {
		B = V
		a7 = a9
		goto B
	}
	aA = V
	aB = a9
	goto H
an:
	O = 0
	ag = J
	ah = j
	ai = d
	aj = A
	goto e
J:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bd == bc {
		goto ao
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	aC = cv
	aD = bd - 1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	bf = 0
	if be < bf {
		goto aq
	}
	bg = 1
	if aD != 0 {
		aC = aC + bg
		aD = aD - bg
		goto ap
	}
aq:
	X = base.B2i32(bf <= be)
ar:
	if X != 0 {
		goto as
	}
	aE = bc
at:
	if X != 0 {
		l = X
		n = k
		h = aE
		o = g
		p = W
		goto a
	}
	cw = base.B2i32(g == 0)
	if g == 0 {
		l = cw
		n = k
		h = aE
		o = g
		p = W
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+336)))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	cx = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Y = cx + K
	bi = base.B2i32(uint32(Y) <= uint32(K))
	if uint32(Y) <= uint32(K) {
		ab = K
		ac = bi
		ad = Y
		ae = g
		af = bh
		goto d
	}
	bj = K
	bk = bi
	w = Y
	L = bh
	goto K
ao:
	X = 1
	goto ar
as:
	aE = 16
	goto at
M:
	Z = bl
	goto N
O:
	m.StepsLeft = b - 1
	cA = Fn9236(m, L, C, Z)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ak = c
		al = C
		am = r
		an = Z
		ao = w
		ap = g
		aq = L
		ar = 2
		goto c
	}
	N = cA
	goto P
Q:
	if N == 0 {
		goto au
	}
	aa = C + N
	bm = base.B2i32(uint32(aa) < uint32(w))
	if uint32(aa) < uint32(w) {
		C = aa
		bl = bm
		goto L
	}
	bn = aa
	bo = bm
	goto R
au:
	O = 0
	ag = N
	ah = w
	ai = g
	aj = L
	goto e
S:
	bp = ad
	goto T
U:
	m.StepsLeft = b
	return h
V:
	bq = 4
	aF = *(*int32)(unsafe.Add(a, uint32(r+bq)))
	cG = *(*int32)(unsafe.Add(a, uint32(c+172)))
	cH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aG = aF - cG
	aH = cH - aF
	aI = c + bq
	br = aF
	aJ = c + 276
	goto W
X:
	m.StepsLeft = b - 1
	Fn9226(m, aI, aJ, aG, aH, 169)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		ak = aG
		al = O
		am = aH
		an = aI
		ao = br
		ap = aJ
		aq = aj
		ar = 3
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b
	return O
}
func Fn9513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, ba, bb, bc, bd, be, h, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var e, i, f, c, x, am, an, y, ao, bo, bp, bq, br, bs, bt, bu int32
	var z, bv, bw, ap, bx, b, A, q, by, aq, bz, bA, ar, as, at, au int32
	var bB, u, B, av, H, aw, ax, ay, az, aA, r, aB, aC, aD, aE, aF int32
	var I, J, K, bC, aG, bD, bE, bF, bG, bH, bI, bJ, aH, bK, bL, bM int32
	var bN, bO, bP, bQ, aI, bR, bS, s, L, bT, aJ, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, aK, b2, b3, b4, b5, b6, aL, b7, b8, N, O, C, P int32
	var b9, aM, ca, aN, aO, aP, aQ, aR, aS, n, v, w, t, cb, aT, cc int32
	var aU, cd, aV, ce, aW, cf, Q, aX, D, R, S, aY, T, U, V, cg int32
	var E, ch, ci, cj, ck, cl, j, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var F, W, X, Y, Z, aa, ab, aZ, ac, cv, cw, cx, cy, cz, cA, cB int32
	var a0, cC, a1, o, a2, cD, cE, ad, a3, a4, G, cF, a5, cG, cH, a6 int32
	var g, cI, cJ, cK, cL, cM, cN, cO, cP, k, cQ, cR, cS, a7, cT, a8 int32
	var cU, ae, af, ag, ah, ai, aj, ak, al, cV, cW, cX, cY, cZ, c0, l int32
	var c1, c2, c3 int32
	var a9, c4, c5, c6, c7, c8, c9, da int64
	_ = bU
	p = 0
	ba = m.G1
	if ba == 2 {
		goto g
	}
	e = l0
	i = l1
	f = l2
	c = l3
	x = p
	am = p
	an = p
	y = p
	ao = p
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	z = p
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	b = am
	A = an
	q = ao
l:
	by = m.G1
	aq = 0
	if base.B2i32(by == aq)|base.B2i32(z == aq) != 0 {
		goto m
	}
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	I = x
	J = A
	K = y
p:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(z == 1) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	N = I
	O = J
	C = K
	P = q
c:
	b9 = m.G1
	if b9 != 0 {
		goto t
	}
	aM = 4
	ca = *(*int32)(unsafe.Add(a, uint32(c+aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(ca+C<<2-aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	aP = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	aQ = aO
	aR = aP
	aS = aO + aP
u:
	n = N
	v = aQ
	w = aR
	t = aS
a:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	D = e
	R = f
	S = c
	aY = n
	T = v
	U = t
	V = w
w:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(z == 2) != 0 {
		goto x
	}
	a8 = D
y:
	cU = m.G1
	if cU == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 36
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+32))
	e = bf
	i = bg
	f = bh
	c = bi
	x = bn
	am = bj
	an = bk
	y = bl
	ao = bm
	goto h
b:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = al
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ah
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 36
	m.StepsLeft = d
	return 0
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	z = bu
	goto j
k:
	bw = m.G0
	ap = bw + -64
	m.G0 = ap
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	b = ap
	A = e + 156
	q = bx
	goto l
m:
	m.StepsLeft = d - 1
	Fn9256(m, A, q, c)
	a = m.M
	d = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		ae = e
		af = f
		ag = c
		ah = x
		ai = A
		aj = y
		ak = q
		al = 0
		goto b
	}
	goto n
o:
	if f == 0 {
		goto A
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	u = *(*int32)(unsafe.Add(a, uint32(e+172)))
	B = bB - u
	av = 0
	H = base.B2i32(i == av)
	if H == av {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az != 0 {
		N = B
		O = u
		C = az
		P = H
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	n = B
	v = u
	w = aA
	t = aA - u
	goto a
d:
	I = aD
	J = aE
	K = aF
	goto p
C:
	r = 0
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = base.B2i32(aB == r)
	if aB == r {
		n = r
		v = aC
		w = q
		t = r
		goto a
	}
	aD = r
	aE = aC
	aF = r
	goto d
A:
	if i == 0 {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 0 {
		aD = x
		aE = ar
		aF = y
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(i+12)))
	at = i + 8
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	n = au
	v = as
	w = at
	t = as + au
	goto a
B:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw != 0 {
		N = B
		O = u
		C = aw
		P = H
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(i+8)))
	n = B
	v = ax
	w = ay
	t = ax + ay
	goto a
q:
	aG = 0
	bD = m.G1
	if bD == 2 {
		goto D
	}
	aH = aG
E:
	bK = m.G1
	if bK == 2 {
		goto F
	}
	aI = aG
G:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	L = aH
I:
	bT = m.G1
	aJ = 0
	if base.B2i32(bT == aJ)|base.B2i32(aI == aJ) != 0 {
		goto J
	}
K:
	bW = m.G1
	if bW == 0 {
		goto L
	}
M:
	aL = 1
	b7 = m.G1
	if b7 == aL {
		ae = e
		af = f
		ag = c
		ah = I
		ai = J
		aj = K
		ak = q
		al = aL
		goto b
	}
	goto r
D:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aH = bJ
	goto E
N:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + aK
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = L
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + aK
	goto M
F:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aI = bQ
	goto G
H:
	bS = m.G0
	s = bS - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 2929
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16869390
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 16908651
	*(*int32)(unsafe.Add(a, uint32(s))) = 16971399
	L = s
	goto I
J:
	m.StepsLeft = d - 1
	bU = Fn9808(m, 18692992, 17010848, L)
	a = m.M
	d = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto N
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aQ = O
	aR = P
	aS = C
	goto u
v:
	aT = e + 28
	cc = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cc + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t - n
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = 0
	if f != 0 {
		goto O
	}
	Q = aV
	aX = aV
P:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(c)))
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c5
	D = b + 32
	R = b + 24
	S = b + 16
	aY = Q
	T = aU
	U = b + 8
	V = cd
	goto w
O:
	ce = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(e+172)))
	Q = aW - cf
	aX = ce - aW
	goto P
x:
	E = 0
	ch = m.G1
	if ch == 2 {
		goto Q
	}
	F = V
	W = T
	X = D
	Y = i
	Z = R
	aa = S
	ab = U
	aZ = E
	ac = E
R:
	cv = m.G1
	if cv == 2 {
		goto S
	}
	a0 = E
T:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	o = aZ
	a2 = E
V:
	cD = m.G1
	if cD == 0 {
		goto W
	}
X:
	cF = m.G1
	a5 = 0
	if base.B2i32(cF == a5)|base.B2i32(a0 == a5) != 0 {
		goto Y
	}
	a6 = o
Z:
	g = a6
aa:
	cI = m.G1
	if cI == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cT = m.G1
	if cT == 1 {
		ae = D
		af = R
		ag = S
		ah = aY
		ai = T
		aj = U
		ak = V
		al = 2
		goto b
	}
	a8 = a7
	goto y
Q:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 36
	cl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	co = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = cm
	W = cu
	X = co
	Y = cp
	Z = cq
	aa = cr
	ab = cs
	aZ = ct
	ac = cn
	goto R
ac:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = o
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 36
	a7 = 0
	goto e
S:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	a0 = cB
	goto T
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	o = a1
	a2 = base.B2i32(a1 == 0)
	goto V
W:
	if a2 != 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(o+8)))
	a3 = cE - ad
	a4 = o + ad
	G = (-12 - a4) & 3
	if uint32(a3) < uint32(G) {
		goto f
	}
	if !(uint32(a3-G) < 44) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = G + ad + 44
		g = G + (a4 + 12)
		goto aa
	}
f:
	goto X
Y:
	m.StepsLeft = d - 1
	cG = Fn9181(m, F, 44, 4)
	a = m.M
	d = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ac
	}
	a6 = cG
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(ac)
	cJ = 16
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cJ)
	c7 = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = da
	a7 = g
	goto e
z:
	m.G0 = b - -64
	m.StepsLeft = d
	return a8
}
func Fn9537(m *base.Module, l0 int32, l1 int32) {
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
	Fn9537(m, e, D)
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
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16852152
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16908651
	*(*int32)(unsafe.Add(a, uint32(t))) = 16855720
	aq = t
	goto Z
aa:
	m.StepsLeft = b - 1
	ce = Fn9808(m, 18692992, 17010848, aq)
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
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16908651
	*(*int32)(unsafe.Add(a, uint32(u))) = 16825304
	aw = u
	goto ak
al:
	m.StepsLeft = b - 1
	cL = Fn9808(m, 18692992, 17010848, aw)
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
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 16903749
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 16908651
	*(*int32)(unsafe.Add(a, uint32(v))) = 16958864
	ax = v
	goto av
aw:
	m.StepsLeft = b - 1
	di = Fn9808(m, 18692992, 17010848, ax)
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
func Fn9613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, an, ao, q int32
	var r, S, T, F, G, H, I, ap, aq, ar, as, at, au, av, j, aw int32
	var ax, J, c, s, ay, U, az, aA, aB, aC, aD, aE, aF, aG, t, g int32
	var k, l, n, o, p, aH, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ int32
	var aR, aS, u, K, L, N, O, P, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var V, a1, a2, W, a3, a4, a5, a6, a7, a8, a9, ba, i, bb, bc, bd int32
	var X, Y, be, Q, bf, v, bg, bh, bi, w, bj, bk, bl, Z, bm, bn int32
	var R, bo, bp, bq, br, aa, ab, bs, x, y, z, A, B, C, D, E int32
	var bt, bu, bv, bw, bx, by, e, bz, bA, bB int32
	f = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	q = l0
	r = l1
	S = l2
	T = f
	F = f
	G = f
	H = f
	I = f
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	j = f
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	c = S
	s = T
h:
	ay = m.G1
	U = 0
	if base.B2i32(ay == U)|base.B2i32(j == U) != 0 {
		goto i
	}
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	t = q
	g = r
	k = s
	l = F
	n = G
	o = H
	p = I
l:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	Q = t
n:
	bf = m.G1
	if bf != 0 {
		goto o
	}
	v = Q + 2
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	w = v
r:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	Z = w
v:
	bm = m.G1
	if bm == 0 {
		goto w
	}
	R = Z
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
B:
	br = m.G1
	if br != 0 {
		goto C
	}
	aa = 0
D:
	ab = aa
E:
	bs = m.G1
	if bs == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	q = ah
	r = ao
	S = ai
	T = aj
	F = ak
	G = al
	H = am
	I = an
	goto d
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = E
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 32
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
	j = av
	goto f
g:
	ax = m.G0
	J = ax - 32
	m.G0 = J
	c = J
	s = J + 4
	goto h
i:
	m.StepsLeft = b - 1
	Fn9631(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		x = q
		y = r
		z = s
		A = F
		B = G
		C = H
		D = I
		E = 0
		goto a
	}
	goto j
k:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = aG
	g = 6
	k = aB
	l = aC
	n = aD
	o = aE
	p = aF
	goto l
m:
	aI = m.G1
	if aI == 2 {
		goto G
	}
	u = t
	K = p
	L = k
	N = l
	O = n
	P = o
H:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto I
	}
	V = 0
J:
	if base.B2i32(aT == 0)|base.B2i32(V == 0) != 0 {
		goto K
	}
	W = u
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	be = m.G1
	if be == Y {
		x = t
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = Y
		goto a
	}
	Q = X
	goto n
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = aN
	K = aS
	L = aO
	N = aP
	O = aQ
	P = aR
	goto H
N:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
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
	V = a0
	goto J
K:
	m.StepsLeft = b - 1
	a1 = Fn9594(m, u, L, N, O, P, K)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto N
	}
	W = a1
	goto L
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[97])))
	X = a4
	goto b
o:
	v = Q
	goto p
q:
	switch v {
	case 0:
	case 1:
		Z = v
		goto v
	default:
		goto B
	case 3:
		ab = g
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	w = bi
	goto r
s:
	m.StepsLeft = b - 1
	Fn3992(m, w, 16995805, c)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		x = w
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	R = bn
	goto x
y:
	m.StepsLeft = b - 1
	Fn3992(m, R, 16861837, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		x = R
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aa = g
	goto D
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
}
func Fn9614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, an, ao, q int32
	var r, S, T, F, G, H, I, ap, aq, ar, as, at, au, av, j, aw int32
	var ax, J, c, s, ay, U, az, aA, aB, aC, aD, aE, aF, aG, t, g int32
	var k, l, n, o, p, aH, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ int32
	var aR, aS, u, K, L, N, O, P, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var V, a1, a2, W, a3, a4, a5, a6, a7, a8, a9, ba, i, bb, bc, bd int32
	var X, Y, be, Q, bf, v, bg, bh, bi, w, bj, bk, bl, Z, bm, bn int32
	var R, bo, bp, bq, br, aa, ab, bs, x, y, z, A, B, C, D, E int32
	var bt, bu, bv, bw, bx, by, e, bz, bA, bB int32
	f = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	q = l0
	r = l1
	S = l2
	T = f
	F = f
	G = f
	H = f
	I = f
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	j = f
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	c = S
	s = T
h:
	ay = m.G1
	U = 0
	if base.B2i32(ay == U)|base.B2i32(j == U) != 0 {
		goto i
	}
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	t = q
	g = r
	k = s
	l = F
	n = G
	o = H
	p = I
l:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	Q = t
n:
	bf = m.G1
	if bf != 0 {
		goto o
	}
	v = Q + 2
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	w = v
r:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	Z = w
v:
	bm = m.G1
	if bm == 0 {
		goto w
	}
	R = Z
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
B:
	br = m.G1
	if br != 0 {
		goto C
	}
	aa = 0
D:
	ab = aa
E:
	bs = m.G1
	if bs == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	q = ah
	r = ao
	S = ai
	T = aj
	F = ak
	G = al
	H = am
	I = an
	goto d
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = E
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 32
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
	j = av
	goto f
g:
	ax = m.G0
	J = ax - 32
	m.G0 = J
	c = J
	s = J + 4
	goto h
i:
	m.StepsLeft = b - 1
	Fn9631(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		x = q
		y = r
		z = s
		A = F
		B = G
		C = H
		D = I
		E = 0
		goto a
	}
	goto j
k:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = aG
	g = 6
	k = aB
	l = aC
	n = aD
	o = aE
	p = aF
	goto l
m:
	aI = m.G1
	if aI == 2 {
		goto G
	}
	u = t
	K = p
	L = k
	N = l
	O = n
	P = o
H:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto I
	}
	V = 0
J:
	if base.B2i32(aT == 0)|base.B2i32(V == 0) != 0 {
		goto K
	}
	W = u
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	be = m.G1
	if be == Y {
		x = t
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = Y
		goto a
	}
	Q = X
	goto n
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = aN
	K = aS
	L = aO
	N = aP
	O = aQ
	P = aR
	goto H
N:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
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
	V = a0
	goto J
K:
	m.StepsLeft = b - 1
	a1 = Fn9594(m, u, L, N, O, P, K)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto N
	}
	W = a1
	goto L
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[98])))
	X = a4
	goto b
o:
	v = Q
	goto p
q:
	switch v {
	case 0:
	case 1:
		Z = v
		goto v
	default:
		goto B
	case 3:
		ab = g
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	w = bi
	goto r
s:
	m.StepsLeft = b - 1
	Fn3992(m, w, 16995805, c)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		x = w
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	R = bn
	goto x
y:
	m.StepsLeft = b - 1
	Fn3992(m, R, 16861837, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		x = R
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aa = g
	goto D
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
}
